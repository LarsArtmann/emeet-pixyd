//go:build linux

package main

import (
	"bufio"
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// streamReassertDrainMargin is how long past streamModeReassertTimeout the
// test cleanup waits for a stream-triggered camera-mode write.
const streamReassertDrainMargin = 2 * time.Second

// withStreamReassert wires the production streaming hook, which test
// daemons leave unset (deps.streamLive).
func withStreamReassert() testDaemonOption {
	return func(d *Daemon) { d.deps.streamLive = d.reassertCameraModeForStream }
}

// closeTestFrameHub ends the test daemon's captures, so none goes live (and
// starts a camera-mode write) after the test.
func closeTestFrameHub(d *Daemon) {
	d.frameHub().Close()
}

// waitForStreamReasserts drains the camera-mode writes live captures started.
func waitForStreamReasserts(tb testing.TB, d *Daemon) {
	tb.Helper()

	done := make(chan struct{})

	go func() {
		d.streamReasserts.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(streamModeReassertTimeout + streamReassertDrainMargin):
		tb.Errorf("stream camera-mode write still pending after %v",
			streamModeReassertTimeout+streamReassertDrainMargin)
	}
}

func TestStreamReassertMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		camera pixy.DesiredCameraMode
		want   pixy.CameraState
		ok     bool
	}{
		{camera: pixy.DesiredTracking, want: pixy.StateTracking, ok: true},
		{camera: pixy.DesiredIdle, want: pixy.StateIdle, ok: true},
		{camera: pixy.DesiredPrivacy, want: pixy.StatePrivacy, ok: false},
	}

	for _, tt := range tests {
		mode, ok := streamReassertMode(tt.camera)
		if ok != tt.ok || (ok && mode != tt.want) {
			t.Errorf("streamReassertMode(%s) = %s, %v; want %s, %v", tt.camera, mode, ok, tt.want, tt.ok)
		}
	}
}

// TestStream_LiveCaptureWritesTrackingOnTheSimulator pins NNTin/emeet-pixyd#12 end to
// end: the PIXY firmware tracks only while it streams, so a tracking choice
// made without a stream does nothing until it is written again. Opening
// /api/stream must make the daemon send the tracking config+commit pair once
// frames flow, through the real setTracking and the protocol-validating
// simulator.
func TestStream_LiveCaptureWritesTrackingOnTheSimulator(t *testing.T) {
	t.Parallel()

	sim, simOpt := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev,
		simOpt, withLoopingStreamSource(), withStreamReassert())
	server := newTestWebServer(t, d)

	trackingByte := cameraHIDByte(pixy.StateTracking)
	if idx := lastTrackingConfigIndex(sim, trackingByte); idx != -1 {
		t.Fatalf("tracking was written before any stream (report %d)", idx)
	}

	resp := openStreamRequest(t, server) //nolint:bodyclose // closed in its cleanup
	assertStatusCode(t, resp, http.StatusOK)
	readUntilContains(t, resp.Body, []byte("Content-Type: image/jpeg"))

	eventually(t, "the live stream re-asserts tracking", func() bool {
		return lastTrackingConfigIndex(sim, trackingByte) >= 0
	})

	waitForStreamReasserts(t, d)

	if camera := readCameraState(d); camera != pixy.StateTracking {
		t.Errorf("believed camera = %s after the re-assert, want tracking", camera)
	}
}

func TestReassertCameraModeForStream_WritesTheBelievedMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		camera  pixy.DesiredCameraMode
		hidraw  string
		written []pixy.CameraState
	}{
		{
			name:    "tracking",
			camera:  pixy.DesiredTracking,
			hidraw:  testHIDDev,
			written: []pixy.CameraState{pixy.StateTracking},
		},
		{name: "idle", camera: pixy.DesiredIdle, hidraw: testHIDDev, written: []pixy.CameraState{pixy.StateIdle}},
		{name: "privacy is left alone", camera: pixy.DesiredPrivacy, hidraw: testHIDDev, written: nil},
		{name: "no HID node", camera: pixy.DesiredTracking, hidraw: "", written: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var written []pixy.CameraState

			d := newTestDaemon(t, tt.camera, testVideoDev, tt.hidraw, withCaptureTrackingSlice(&written))

			d.reassertCameraModeForStream()
			d.streamReasserts.Wait()

			if !slices.Equal(written, tt.written) {
				t.Errorf("written = %v, want %v", written, tt.written)
			}
		})
	}
}

// TestHandleCallStart_ReassertsTheBelievedModeForTheCall pins the call half
// of NNTin/emeet-pixyd#12: a call app streams video, so call start writes the believed
// tracking or idle mode again when auto mode did not just activate tracking.
func TestHandleCallStart_ReassertsTheBelievedModeForTheCall(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		camera  pixy.DesiredCameraMode
		auto    pixy.AutoMode
		written []pixy.CameraState
	}{
		{
			name: "tracking stays tracking", camera: pixy.DesiredTracking, auto: pixy.AutoFull,
			written: []pixy.CameraState{pixy.StateTracking},
		},
		{
			name: "privacy activates tracking once", camera: pixy.DesiredPrivacy, auto: pixy.AutoFull,
			written: []pixy.CameraState{pixy.StateTracking},
		},
		{
			name: "idle under privacy-only stays idle", camera: pixy.DesiredIdle, auto: pixy.AutoPrivacyOnly,
			written: []pixy.CameraState{pixy.StateIdle},
		},
		{
			name: "privacy under privacy-only is left alone", camera: pixy.DesiredPrivacy, auto: pixy.AutoPrivacyOnly,
			written: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var written []pixy.CameraState

			d := testAutoDaemon(t, withCaptureTrackingSlice(&written), withNoopAudio(), withFindSource("42"))

			d.handleCallStart(context.Background(), tt.camera, tt.auto)

			if !slices.Equal(written, tt.written) {
				t.Errorf("written = %v, want %v", written, tt.written)
			}
		})
	}
}

func TestAppendTrackingStreamNote(t *testing.T) {
	t.Parallel()

	const status = "camera=tracking"

	tests := []struct {
		name     string
		camera   pixy.DesiredCameraMode
		videoDev string
		hidraw   string
		inCall   bool
		want     bool
	}{
		{
			name:     "tracking without a stream",
			camera:   pixy.DesiredTracking,
			videoDev: testVideoDev,
			hidraw:   testHIDDev,
			want:     true,
		},
		{name: "idle", camera: pixy.DesiredIdle, videoDev: testVideoDev, hidraw: testHIDDev, want: false},
		{name: "offline", camera: pixy.DesiredTracking, videoDev: "", hidraw: testHIDDev, want: false},
		{name: "no HID node", camera: pixy.DesiredTracking, videoDev: testVideoDev, hidraw: "", want: false},
		{
			name:     "in a call",
			camera:   pixy.DesiredTracking,
			videoDev: testVideoDev,
			hidraw:   testHIDDev,
			inCall:   true,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := newTestDaemon(t, tt.camera, tt.videoDev, tt.hidraw, withInCall(tt.inCall))

			got := d.appendTrackingStreamNote(status)
			if has := strings.Contains(got, trackingNeedsStreamNote); has != tt.want {
				t.Errorf("note present = %v, want %v (status %q)", has, tt.want, got)
			}

			if !tt.want && got != status {
				t.Errorf("status changed without the note: %q", got)
			}
		})
	}
}

// TestAppendTrackingStreamNote_AbsentWhileCapturing: the daemon's own
// capture is a stream, so the note goes away while one runs.
func TestAppendTrackingStreamNote_AbsentWhileCapturing(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withLoopingStreamSource())

	sub, err := d.frameHub().Subscribe(t.Context())
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	defer d.frameHub().Unsubscribe(sub)

	if got := d.appendTrackingStreamNote("camera=tracking"); got != "camera=tracking" {
		t.Errorf("note shown while the daemon captures: %q", got)
	}
}

// errTestModeWrite is the failed camera-mode write the retry tests inject.
var errTestModeWrite error = errorfamily.NewTransient("test.mode_write", "injected camera-mode write failure")

func readReassertPending(d *Daemon) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.cameraReassertPending
}

// TestReassertCameraModeForStream_FailedWriteIsRetried: the streaming hook
// runs again only when a source (re)starts, so a failed write hands the mode
// to autoManage's retry, whose success writes it and clears the flag.
func TestReassertCameraModeForStream_FailedWriteIsRetried(t *testing.T) {
	t.Parallel()

	sim, simOpt := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, simOpt)
	d.deps.setTracking = func(context.Context, pixy.CameraState) error { return errTestModeWrite }

	d.reassertCameraModeForStream()
	d.streamReasserts.Wait()

	if !readReassertPending(d) {
		t.Fatal("a failed stream re-assert left no retry pending")
	}

	d.hidMu.Lock()
	d.retryPendingCameraReassert(context.Background())
	d.hidMu.Unlock()

	if got := sim.Tracking(); got != pixy.StateTracking {
		t.Errorf("simulator mode after the retry = %s, want tracking", got)
	}

	if readReassertPending(d) {
		t.Error("the retry succeeded but the flag is still set")
	}
}

// TestHandleCallStart_FailedReassertIsRetried: InCall is set at call start,
// so call start does not run again during the call; a failed re-assert must
// leave the retry to autoManage instead of being dropped.
func TestHandleCallStart_FailedReassertIsRetried(t *testing.T) {
	t.Parallel()

	d := testAutoDaemon(t, withNoopAudio(), withFindSource("42"))
	d.deps.setTracking = func(context.Context, pixy.CameraState) error { return errTestModeWrite }

	d.handleCallStart(context.Background(), pixy.DesiredTracking, pixy.AutoFull)

	if !readReassertPending(d) {
		t.Error("a failed call-start re-assert left no retry pending")
	}
}

// TestAppendTrackingStreamNote_ShownWhileTheCaptureStarts: a capture that
// has not delivered a frame is no stream yet, so the note stays.
func TestAppendTrackingStreamNote_ShownWhileTheCaptureStarts(t *testing.T) {
	t.Parallel()

	gate := make(chan struct{})
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	d.deps.openStream = func(context.Context, string) (*bufio.Reader, func(), error) {
		<-gate

		return nil, nil, errTestModeWrite
	}

	errs := make(chan error, 1)

	go func() {
		_, err := d.frameHub().Subscribe(t.Context())
		errs <- err
	}()

	eventually(t, "the capture starts", func() bool { return d.frameHub().Capturing() })

	if got := d.appendTrackingStreamNote("camera=tracking"); got != "camera=tracking\n"+trackingNeedsStreamNote {
		t.Errorf("note hidden while the capture still starts: %q", got)
	}

	close(gate)
	<-errs
}
