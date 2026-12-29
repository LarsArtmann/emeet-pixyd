//go:build linux

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func TestHandleCallEnd_ClearsInCall(t *testing.T) {
	t.Parallel()

	var notifyCalled bool

	d := testAutoDaemon(
		t,
		withInCall(true),
		withNotifyCalled(&notifyCalled),
	)

	d.handleCallEnd(context.Background(), pixy.AutoFull)

	assertInCall(t, d, false)

	if !notifyCalled {
		t.Error("expected notify to be called")
	}
}

func TestHandleCallEnd_PrivacyOnlyNoPrivacy(t *testing.T) {
	t.Parallel()

	d := testAutoDaemon(
		t,
		withInCall(true),
		func(d *Daemon) {
			d.state.Camera = pixy.DesiredTracking
		},
	)

	d.handleCallEnd(context.Background(), pixy.AutoOff)

	if camera := readCameraState(d); camera != pixy.StateTracking {
		t.Errorf("auto-off should not enter privacy, got %s", camera)
	}
}

func TestAutoManage_NoDevice_PreservesIntent(t *testing.T) {
	t.Parallel()

	if dev, _, _, _ := probeVideo4linux("/sys/class/video4linux", nil, nil); dev != "" {
		t.Skip("PIXY device physically connected — test requires no device")
	}

	d := newTestDaemon(t, pixy.DesiredPrivacy, "", "")
	d.autoManage(context.Background())

	// Connectivity is not intent: a missing device must not rewrite the
	// persisted desired mode.
	if camera := readCameraState(d); camera != pixy.StatePrivacy {
		t.Errorf("auto-manage clobbered intent: got %s, want privacy", camera)
	}
}

func TestAutoManage_AutoOff_NoAction(t *testing.T) {
	t.Parallel()

	// auto=off is the manual mode: the /proc usage monitor must not even
	// run (issue #6) — camera modes set via CLI/socket/web just persist.
	monitorCalled := false
	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev,
		withAutoOff(),
		func(d *Daemon) {
			d.deps.isCameraInUse = func(_ string) bool {
				monitorCalled = true

				return true
			}
		},
	)

	d.autoManage(context.Background())

	if monitorCalled {
		t.Error("auto=off must not scan /proc for camera usage")
	}

	assertInCall(t, d, false)
	camera := readCameraState(d)

	if camera != pixy.StatePrivacy {
		t.Errorf("camera state should not change with auto off, got %s", camera)
	}
}

func TestAutoManage_InUseNotEnoughDebounce(t *testing.T) {
	t.Parallel()

	d := testAutoDaemon(t, withCameraInUse(true))

	d.autoManage(context.Background())

	assertInCall(t, d, false)
	debounceInUse, _ := readDebounce(d)

	if debounceInUse != 1 {
		t.Errorf("expected debounceInUse=1, got %d", debounceInUse)
	}
}

func TestAutoManage_IdleTriggersCallEnd(t *testing.T) {
	t.Parallel()

	var notifyCalled bool

	d := testAutoDaemon(
		t,
		withInCall(true),
		withCameraInUse(false),
		withNotifyCalled(&notifyCalled),
		withDebounceCount(),
	)

	d.autoManage(context.Background())

	assertInCall(t, d, false)

	if !notifyCalled {
		t.Error("expected notify to be called")
	}
}

func TestAutoManage_DebounceResetsOnStateChange(t *testing.T) {
	t.Parallel()

	callCount := 0
	d := testAutoDaemon(t, func(d *Daemon) {
		d.deps.isCameraInUse = func(_ string) bool {
			callCount++

			return callCount <= 2
		}
		d.config.DebounceCount = 3
	})

	d.autoManage(context.Background())
	d.autoManage(context.Background())

	debounceInUse, debounceIdle := readDebounce(d)

	if debounceInUse != 2 {
		t.Errorf("expected debounceInUse=2, got %d", debounceInUse)
	}

	if debounceIdle != 0 {
		t.Errorf("expected debounceIdle=0, got %d", debounceIdle)
	}

	d.autoManage(context.Background())

	debounceInUse, debounceIdle = readDebounce(d)

	if debounceInUse != 0 {
		t.Errorf("expected debounceInUse=0 after flip, got %d", debounceInUse)
	}

	if debounceIdle != 1 {
		t.Errorf("expected debounceIdle=1 after flip, got %d", debounceIdle)
	}
}

//nolint:paralleltest
func TestAutoManage_UpdatesMetrics(t *testing.T) {
	d := testAutoDaemon(t)
	d.autoManage(context.Background())

	requireGaugeValue(t, "emeet_pixyd_auto_mode", 1)
	requireGaugeValue(t, "emeet_pixyd_in_call", 0)
}

func TestAutoManage_SavesStateAfterRun(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	d := newTestDaemon(
		t,
		pixy.DesiredPrivacy, testVideoDev, testHIDDev,
		withConfig(dir), withCameraInUse(true), withDebounceCount(),
	)

	d.autoManage(context.Background())

	data, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatalf("state file not created: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("state file is empty")
	}
}

func withCaptureTrackingSlice(captured *[]pixy.CameraState) testDaemonOption {
	return func(d *Daemon) {
		d.deps.setTracking = func(_ context.Context, s pixy.CameraState) error {
			*captured = append(*captured, s)

			return nil
		}
	}
}

func withDebounceCount() testDaemonOption {
	return func(d *Daemon) { d.config.DebounceCount = 1 }
}

func TestAutoManage_UsesMockedTrackingFn(t *testing.T) {
	t.Parallel()

	var trackingCalls []pixy.CameraState

	d := testAutoDaemon(
		t,
		withCameraInUse(true),
		withDebounceCount(),
		withCaptureTrackingSlice(&trackingCalls),
	)

	d.autoManage(context.Background())

	assertInCall(t, d, true)

	if len(trackingCalls) == 0 {
		t.Fatal("expected setTrackingFn to be called via auto-manage")
	}

	if trackingCalls[0] != pixy.StateTracking {
		t.Errorf("expected tracking call with StateTracking, got %s", trackingCalls[0])
	}
}

func TestAutoManage_UsesMockedAudioFn(t *testing.T) {
	t.Parallel()

	var audioCalls []pixy.AudioMode

	d := testAutoDaemon(t, func(d *Daemon) {
		d.deps.isCameraInUse = cameraInUseFn
		d.config.DebounceCount = 1
		d.deps.setAudio = func(_ context.Context, m pixy.AudioMode) error {
			audioCalls = append(audioCalls, m)

			return nil
		}
	})

	d.autoManage(context.Background())

	if len(audioCalls) == 0 {
		t.Fatal("expected setAudioFn to be called via auto-manage")
	}

	if audioCalls[0] != pixy.AudioNC {
		t.Errorf("expected audio call with AudioNC, got %s", audioCalls[0])
	}
}

func TestAutoManage_CallEndUsesMockedTrackingFn(t *testing.T) {
	t.Parallel()

	var trackingCalls []pixy.CameraState

	d := testAutoDaemon(
		t,
		withInCall(true),
		withCameraInUse(false),
		withDebounceCount(),
		withCaptureTrackingSlice(&trackingCalls),
	)

	d.autoManage(context.Background())

	assertInCall(t, d, false)

	if len(trackingCalls) == 0 {
		t.Fatal("expected setTrackingFn to be called on call end")
	}

	if trackingCalls[0] != pixy.StatePrivacy {
		t.Errorf("expected privacy call on call end, got %s", trackingCalls[0])
	}
}
