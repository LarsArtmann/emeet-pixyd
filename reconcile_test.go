//go:build linux

package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestReconcile_FreshStateReassertsBelievedCamera pins the fresh-install
// semantics after the wired-firmware mode query turned out to be
// untrustworthy (TODO #166): the daemon's believed camera mode (the privacy
// default on a fresh install) is written to hardware instead of adopting a
// mode from a query that can lie while the lens is open.
func TestReconcile_FreshStateReassertsBelievedCamera(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, "/dev/video0", "/dev/hidraw0", withSim)
	d.persistedIntent.Store(false)

	if hw := sim.Tracking(); hw == pixy.StatePrivacy {
		t.Fatalf("test setup: hardware already in privacy, want different (got %q)", hw)
	}

	d.reconcileOnDeviceAppear(context.Background())

	if camera := readCameraState(d); camera != pixy.StatePrivacy {
		t.Errorf("camera after fresh reconcile = %q, want %q (belief kept)", camera, pixy.StatePrivacy)
	}

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Errorf("hardware camera = %q, want %q (fresh reconcile re-asserts belief)", got, pixy.StatePrivacy)
	}

	if writes := len(sim.SentReports()); writes != 2 {
		t.Errorf("fresh reconcile wrote %d HID reports, want 2 (camera config+commit)", writes)
	}
}

// TestReconcile_PersistedModeReasserted pins the persistence semantics:
// when a state file existed and the hardware is at a different mode
// (power cycle / replug resets to boot default), the persisted mode is
// re-asserted so privacy survives reboots.
func TestReconcile_PersistedModeReasserted(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, "/dev/video0", "/dev/hidraw0", withSim)
	d.persistedIntent.Store(true)

	if hw := sim.Tracking(); hw == pixy.StatePrivacy {
		t.Fatalf("test setup: hardware already in privacy, want different (got %q)", hw)
	}

	d.reconcileOnDeviceAppear(context.Background())

	if camera := readCameraState(d); camera != pixy.StatePrivacy {
		t.Errorf("believed camera after reconcile = %q, want %q (persisted mode must win)", camera, pixy.StatePrivacy)
	}

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Errorf("hardware camera after reconcile = %q, want %q (re-asserted)", got, pixy.StatePrivacy)
	}
}

// TestReconcile_ReassertsEvenWhenHardwareLooksMatching pins the fix for the
// split-brain where a "matching" query result suppressed the write: the
// SET_DEVICE_MODE word (09 01 01 01) is a privacy flag, not a mode (decoded
// on hardware 2026-12-22), so it can never justify skipping the re-assert.
// The write is idempotent and must happen even when the simulator agrees.
func TestReconcile_ReassertsEvenWhenHardwareLooksMatching(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredIdle, "/dev/video0", "/dev/hidraw0", withSim)
	d.persistedIntent.Store(true)

	d.reconcileOnDeviceAppear(context.Background())

	if writes := len(sim.SentReports()); writes != 2 {
		t.Errorf("reconcile wrote %d HID reports, want 2 (camera config+commit always re-asserted)", writes)
	}

	if got := sim.Tracking(); got != pixy.StateIdle {
		t.Errorf("hardware camera = %q, want %q", got, pixy.StateIdle)
	}

	for _, q := range sim.Queries() {
		if len(q) >= 2 && q[0] == cameraConfigPrefix && q[1] == hidInterfaceTracking {
			t.Errorf("reconcile queried the unreliable V1 mode readback: %x", q)
		}
	}
}

// TestReconcile_QueryFailureStillReassertsCamera pins the direct cause of the
// 2026-12-17 privacy split-brain: at USB re-enumeration the mode query timed
// out, reconcile returned early, and the lens stayed open while the daemon
// and UI claimed privacy. A failed query must never skip the camera write.
func TestReconcile_QueryFailureStillReassertsCamera(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, "/dev/video0", "/dev/hidraw0", withSim)
	d.persistedIntent.Store(true)

	sim.sendRecvErr = errors.New("simulated query failure")

	d.reconcileOnDeviceAppear(context.Background())

	if camera := readCameraState(d); camera != pixy.StatePrivacy {
		t.Errorf("camera after failed query = %q, want %q (belief kept)", camera, pixy.StatePrivacy)
	}

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Errorf("hardware camera = %q after failed query, want %q (write must still occur)", got, pixy.StatePrivacy)
	}

	for _, q := range sim.Queries() {
		if len(q) >= 2 && q[0] == cameraConfigPrefix && q[1] == hidInterfaceTracking {
			t.Errorf("reconcile queried the unreliable V1 mode readback: %x", q)
		}
	}
}

// TestReconcile_RetriesFailedCameraWriteOnAutoManage pins the transient-failure
// path: a write that fails while USB is still settling marks the camera
// re-assert pending, and autoManage retries it on a later tick even with auto
// management off, until hardware matches belief.
func TestReconcile_RetriesFailedCameraWriteOnAutoManage(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, "/dev/video0", "/dev/hidraw0", withSim, withAutoOff())
	d.persistedIntent.Store(true)

	sim.commitErr = errors.New("simulated transient commit failure")

	d.reconcileOnDeviceAppear(context.Background())

	if got := sim.Tracking(); got == pixy.StatePrivacy {
		t.Fatalf("test setup: hardware reached privacy despite injected commit failure")
	}

	d.mu.RLock()
	pending := d.cameraReassertPending
	d.mu.RUnlock()

	if !pending {
		t.Fatal("cameraReassertPending = false after failed reconcile write, want true")
	}

	sim.commitErr = nil

	d.autoManage(context.Background())

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Errorf("hardware camera after retry = %q, want %q (retried on autoManage)", got, pixy.StatePrivacy)
	}

	d.mu.RLock()
	pending = d.cameraReassertPending
	d.mu.RUnlock()

	if pending {
		t.Error("cameraReassertPending = true after successful retry, want false")
	}
}

// TestReconcile_VideoOnlyDeviceDoesNotPanic pins the half-present state
// (video node there, HID node still missing) that the auto-manager's
// re-probe reaches: the daemon then holds no HID device, and the
// audio/gesture adoption queries must report an absent device instead of
// dereferencing nil, which crashed the polling loop before 2026-12-19.
func TestReconcile_VideoOnlyDeviceDoesNotPanic(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")

	d.reconcileOnDeviceAppear(context.Background())

	if camera := readCameraState(d); camera != pixy.StatePrivacy {
		t.Errorf("camera after video-only reconcile = %q, want %q (belief kept)", camera, pixy.StatePrivacy)
	}

	if _, err := d.queryAudio(context.Background()); !errors.Is(err, pixy.ErrHIDDeviceNotAvailable) {
		t.Errorf("queryAudio without a HID device = %v, want ErrHIDDeviceNotAvailable", err)
	}

	if _, err := d.queryGesture(context.Background()); !errors.Is(err, pixy.ErrHIDDeviceNotAvailable) {
		t.Errorf("queryGesture without a HID device = %v, want ErrHIDDeviceNotAvailable", err)
	}
}

// TestAutoManage_HalfPresentDeviceReconcilesOnlyOnChange pins the trigger of
// the tick's reconcile: a node that was missing appears (reconcile runs, and
// lastSyncedAt moves), but a probe that reports the same half-present device
// again reconciles nothing, so a device whose HID node never arrives is not
// re-reconciled and re-broadcast on every poll.
func TestAutoManage_HalfPresentDeviceReconcilesOnlyOnChange(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "", "", withVideoOnlyProbe(), withAutoOff())

	d.autoManage(context.Background())

	first := readLastSyncedAt(d)

	if first.IsZero() {
		t.Fatal("lastSyncedAt unset after the video node appeared: the tick did not reconcile")
	}

	d.autoManage(context.Background())

	if got := readLastSyncedAt(d); !got.Equal(first) {
		t.Errorf("lastSyncedAt moved from %v to %v on an unchanged probe: the tick reconciled again", first, got)
	}

	if camera := readCameraState(d); camera != pixy.StatePrivacy {
		t.Errorf("camera = %q after two ticks, want %q", camera, pixy.StatePrivacy)
	}
}

func readLastSyncedAt(d *Daemon) time.Time {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.lastSyncedAt
}

// TestAutoOff_ManualCameraModeSurvivesTicks pins the guarantee issue #6
// asked for: with auto=off, the /proc monitor is skipped entirely and a
// manually-set camera mode survives any number of autoManage ticks.
func TestAutoOff_ManualCameraModeSurvivesTicks(t *testing.T) {
	t.Parallel()

	var monitorCalled bool

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		"/dev/video0",
		"/dev/hidraw0",
		withAutoOff(),
		withNoopTracking(),
		withNoopAudio(),
	)

	d.deps.isCameraInUse = func(string) bool {
		monitorCalled = true

		return true
	}

	for range 3 {
		d.autoManage(context.Background())
	}

	d.mu.RLock()
	camera := d.state.Camera
	inCall := d.state.InCall
	d.mu.RUnlock()

	if camera != pixy.DesiredTracking {
		t.Errorf("camera after 3 ticks with auto=off = %q, want %q", camera, pixy.StateTracking)
	}

	if inCall {
		t.Error("in_call became true with auto=off, want untouched")
	}

	if monitorCalled {
		t.Error("/proc camera-usage monitor ran with auto=off, want it skipped entirely")
	}
}

// TestStateRoundTrip_PreservedCameraMode pins the state.json round-trip:
// a manually-set camera mode and auto=off survive a daemon restart.
func TestStateRoundTrip_PreservedCameraMode(t *testing.T) {
	t.Parallel()

	stateDir := t.TempDir()

	first := newTestDaemon(t, pixy.DesiredTracking, "", "", withAutoOff())
	first.config.StateDir = stateDir
	first.state.Camera = pixy.DesiredTracking
	first.state.AutoMode = pixy.AutoOff

	first.mu.Lock()
	first.saveStateOrLog("save for round-trip")
	first.mu.Unlock()

	second := newTestDaemon(t, pixy.DesiredPrivacy, "", "")
	second.config.StateDir = stateDir

	second.persistedIntent.Store(second.loadState())

	if !second.persistedIntent.Load() {
		t.Fatal("loadState = false, want true (state file was just written)")
	}

	if second.state.Camera != pixy.DesiredTracking {
		t.Errorf("camera after restart = %q, want %q", second.state.Camera, pixy.StateTracking)
	}

	if !second.state.AutoMode.IsOff() {
		t.Errorf("auto mode after restart = %q, want %q", second.state.AutoMode, pixy.AutoOff)
	}

	if !second.persistedIntent.Load() {
		t.Error("loadState did not report persisted state")
	}
}

// TestDeviceCommandIncludesModel pins the `device` command surfacing the
// detected model next to the device paths (issue #6 support debugging).
func TestDeviceCommandIncludesModel(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredIdle, "/dev/video0", "/dev/hidraw0")
	setModel(d, pixy.Model2K)

	result := d.handleCommand(context.Background(), "device")

	if result.Err != nil {
		t.Fatalf("device command failed: %v", result.Err)
	}

	if want := "/dev/video0 /dev/hidraw0 PIXY 2K"; result.Message != want {
		t.Errorf("device output = %q, want %q", result.Message, want)
	}
}

// TestWebStatusCarriesModel pins the model surfacing in the web status.
func TestWebStatusCarriesModel(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredIdle, "/dev/video0", "")
	setModel(d, pixy.Model2K)

	status := (&webServer{daemon: d}).getWebStatus(t.Context())

	if status.Model != string(pixy.Model2K) {
		t.Errorf("webStatus.Model = %q, want %q", status.Model, pixy.Model2K)
	}
}
