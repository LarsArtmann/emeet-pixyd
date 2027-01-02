//go:build linux

package main

import (
	"context"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// countTrackingConfigs counts 9-byte config reports for the tracking
// interface carrying the given mode byte (commits are 4 bytes).
func countTrackingConfigs(sim *pixySimulator, modeByte byte) int {
	count := 0

	for _, report := range sim.SentReports() {
		if len(report) == hidMinLen &&
			report[0] == cameraConfigPrefix && report[1] == hidInterfaceTracking &&
			report[8] == modeByte {
			count++
		}
	}

	return count
}

func waitForCondition(t *testing.T, condition func() bool, msg string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		if condition() {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal(msg)
}

// trapReassertDrainMargin is the drain ceiling on top of the re-assert delay.
// Once its timer fires, a re-assert performs at most one idle write, the
// 200ms inter-report sleep, and one mode write, so a goroutine still pending
// past delay+margin has leaked into the next test rather than being slow.
const trapReassertDrainMargin = 2 * time.Second

// waitTrapReassertsDone blocks until every scheduled privacy-trap re-assert
// goroutine for this daemon has finished, bounded by the re-assert delay plus
// margin. It reports false when a goroutine is still pending at the bound:
// such a goroutine would drive the daemon's per-daemon HID opener against
// fixtures the test has already torn down.
func waitTrapReassertsDone(d *Daemon) bool {
	done := make(chan struct{})

	go func() {
		d.trapReasserts.Wait()
		close(done)
	}()

	bound := d.trapReassertDelay + trapReassertDrainMargin

	select {
	case <-done:
		return true
	case <-time.After(bound):
		return false
	}
}

// waitForTrapReasserts is the testing.TB form of waitTrapReassertsDone: it
// fails the test by name instead of leaving the leaked goroutine's
// cross-test interference silent.
func waitForTrapReasserts(tb testing.TB, d *Daemon) {
	tb.Helper()

	if !waitTrapReassertsDone(d) {
		tb.Errorf("privacy-trap re-assert goroutine still pending after %v: "+
			"a leaked goroutine drives the per-daemon HID opener into the next test (cross-test interference)",
			d.trapReassertDelay+trapReassertDrainMargin)
	}
}

// lastTrackingConfigIndex returns the index of the last 9-byte config
// report for the tracking interface carrying the given mode byte, or -1.
func lastTrackingConfigIndex(sim *pixySimulator, modeByte byte) int {
	last := -1

	for i, report := range sim.SentReports() {
		if len(report) == hidMinLen &&
			report[0] == cameraConfigPrefix && report[1] == hidInterfaceTracking &&
			report[8] == modeByte {
			last = i
		}
	}

	return last
}

// TestSetTracking_ReassertsModeAfterTrapRace pins the core fix: a track
// write issued while the privacy-trap window is armed gets ONE deferred
// re-assert, and the re-assert bounces through idle — the sequence that
// clears the firmware's poisoned mode state — before re-entering tracking.
func TestSetTracking_ReassertsModeAfterTrapRace(t *testing.T) {
	t.Parallel()

	d, sim := newArmedTrapDaemon(t, 30*time.Millisecond)

	if err := d.setTracking(context.Background(), pixy.StateTracking); err != nil {
		t.Fatalf("setTracking: %v", err)
	}

	bounceComplete := func() bool {
		return countTrackingConfigs(sim, hidByteIdle) == 1 &&
			lastTrackingConfigIndex(sim, hidByteTracking) > lastTrackingConfigIndex(sim, hidByteIdle) &&
			sim.Tracking() == pixy.StateTracking
	}

	waitForCondition(t, bounceComplete,
		"expected the idle bounce to complete and tracking to stick")

	if got := countTrackingConfigs(sim, hidByteTracking); got != 2 {
		t.Errorf("tracking config writes = %d, want 2 (original + re-assert)", got)
	}

	if idleAt, trackAt := lastTrackingConfigIndex(sim, hidByteIdle),
		lastTrackingConfigIndex(sim, hidByteTracking); idleAt > trackAt {
		t.Errorf("bounce order wrong: idle config at %d after tracking config at %d", idleAt, trackAt)
	}

	if got := sim.Tracking(); got != pixy.StateTracking {
		t.Errorf("simulator mode after re-assert = %s, want tracking", got)
	}

	if got := readCameraState(d); got != pixy.StateTracking {
		t.Errorf("believed mode after re-assert = %s, want tracking", got)
	}

	waitForTrapReasserts(t, d)
}

// TestHandleShutdown_DrainsInFlightTrapReassert pins #192: shutdown waits
// for a pending privacy-trap re-assert before saving state — by the time
// handleShutdown returns, the idle bounce and the mode re-write have both
// landed on the device, never been cut off mid-HID-write.
func TestHandleShutdown_DrainsInFlightTrapReassert(t *testing.T) {
	t.Parallel()

	d, sim := newArmedTrapDaemon(t, 30*time.Millisecond)

	if err := d.setTracking(context.Background(), pixy.StateTracking); err != nil {
		t.Fatalf("setTracking: %v", err)
	}

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	d.handleShutdown(cancel, nil)

	if got := countTrackingConfigs(sim, hidByteTracking); got != 2 {
		t.Errorf("tracking config writes after shutdown = %d, want 2 (shutdown must drain the re-assert)", got)
	}

	if got := countTrackingConfigs(sim, hidByteIdle); got != 1 {
		t.Errorf("idle bounce writes after shutdown = %d, want 1 (drained re-assert bounces through idle)", got)
	}
}

// TestSetTracking_NoReassertOutsideTrapWindow: without an armed trap window
// a mode write goes out exactly once — the re-assert never fires for normal
// clicks.
func TestSetTracking_NoReassertOutsideTrapWindow(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredIdle, testVideoDev, testHIDDev,
		withSim, withTrapReassertDelay(30*time.Millisecond))

	if err := d.setTracking(context.Background(), pixy.StateTracking); err != nil {
		t.Fatalf("setTracking: %v", err)
	}

	time.Sleep(150 * time.Millisecond)

	if got := countTrackingConfigs(sim, hidByteTracking); got != 1 {
		t.Errorf("tracking config writes = %d, want exactly 1 (no trap armed)", got)
	}
}

// TestSetTracking_ReassertSkippedAfterIntentChange: when the user's intent
// moves on before the re-assert fires (privacy clicked meanwhile), the stale
// re-assert is dropped instead of fighting the newer command.
func TestSetTracking_ReassertSkippedAfterIntentChange(t *testing.T) {
	t.Parallel()

	d, sim := newArmedTrapDaemon(t, 250*time.Millisecond)

	if err := d.setTracking(context.Background(), pixy.StateTracking); err != nil {
		t.Fatalf("setTracking(tracking): %v", err)
	}

	if err := d.setTracking(context.Background(), pixy.StatePrivacy); err != nil {
		t.Fatalf("setTracking(privacy): %v", err)
	}

	// The re-assert fires 500ms after the tracking write — by then the
	// privacy write (>=200ms config+commit) has completed and belief moved on.
	time.Sleep(1200 * time.Millisecond)

	if got := countTrackingConfigs(sim, hidByteTracking); got != 1 {
		t.Errorf("tracking config writes = %d, want 1 (re-assert must be skipped)", got)
	}

	if got := countTrackingConfigs(sim, hidByteIdle); got != 0 {
		t.Errorf("idle bounce writes = %d, want 0 (re-assert must be skipped)", got)
	}

	if got := countTrackingConfigs(sim, hidBytePrivacy); got != 1 {
		t.Errorf("privacy config writes = %d, want 1", got)
	}

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Errorf("simulator mode = %s, want privacy", got)
	}
}

// TestSetTracking_ReassertRechecksIntentUnderHIDLock: a privacy command that
// holds hidMu while the re-assert timer fires must win. The re-assert reads
// the belief only after it got hidMu, so it sees privacy and writes nothing;
// a check before the lock would bounce to idle and write tracking, opening
// the lens the user just covered (review on LarsArtmann/emeet-pixyd#64).
func TestSetTracking_ReassertRechecksIntentUnderHIDLock(t *testing.T) {
	t.Parallel()

	d, sim := newArmedTrapDaemon(t, 50*time.Millisecond)

	if err := d.setTracking(context.Background(), pixy.StateTracking); err != nil {
		t.Fatalf("setTracking(tracking): %v", err)
	}

	// Stand in for a privacy command that holds hidMu across the moment the
	// re-assert timer fires and records privacy before releasing it.
	d.hidMu.Lock()
	time.Sleep(200 * time.Millisecond)

	privacyErr := d.setTracking(context.Background(), pixy.StatePrivacy)
	d.hidMu.Unlock()

	if privacyErr != nil {
		t.Fatalf("setTracking(privacy): %v", privacyErr)
	}

	waitForTrapReasserts(t, d)

	if got := countTrackingConfigs(sim, hidByteIdle); got != 0 {
		t.Errorf("idle bounce writes = %d, want 0 (re-assert must see privacy)", got)
	}

	if got := countTrackingConfigs(sim, hidByteTracking); got != 1 {
		t.Errorf("tracking config writes = %d, want 1 (only the original command)", got)
	}

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Errorf("simulator mode = %s, want privacy", got)
	}
}

// TestSetTracking_PrivacyWriteNeverReasserts: entering privacy is never
// racing the trap cover — the deferred re-assert applies to uncovering
// writes only.
func TestSetTracking_IdleReassertSkipsBounce(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev,
		withSim, withTrapReassertDelay(30*time.Millisecond))

	d.armPrivacyTrap()

	if err := d.setTracking(context.Background(), pixy.StateIdle); err != nil {
		t.Fatalf("setTracking(idle): %v", err)
	}

	waitForCondition(t,
		func() bool { return countTrackingConfigs(sim, hidByteIdle) == 2 },
		"expected the idle re-assert write")

	waitForTrapReasserts(t, d)

	if got := countTrackingConfigs(sim, hidByteTracking); got != 0 {
		t.Errorf("tracking config writes = %d, want 0 (idle re-assert needs no bounce)", got)
	}
}

func TestSetTracking_PrivacyWriteNeverReasserts(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev,
		withSim, withTrapReassertDelay(30*time.Millisecond))

	d.armPrivacyTrap()

	if err := d.setTracking(context.Background(), pixy.StatePrivacy); err != nil {
		t.Fatalf("setTracking(privacy): %v", err)
	}

	time.Sleep(150 * time.Millisecond)

	if got := countTrackingConfigs(sim, hidBytePrivacy); got != 1 {
		t.Errorf("privacy config writes = %d, want exactly 1", got)
	}
}

// TestHandleCommand_TrackDuringTrapSchedulesReassert covers the full command
// routing: the web UI's POST /ui/track lands in handleCommand, whose
// hidMu-scoped write must not deadlock against the re-assert goroutine taking
// hidMu afterwards.
func TestHandleCommand_TrackDuringTrapSchedulesReassert(t *testing.T) {
	t.Parallel()

	d, sim := newArmedTrapDaemon(t, 500*time.Millisecond)

	result := d.handleCommand(context.Background(), cmdTrack)
	if result.IsError() {
		t.Fatalf("track command failed: %v", result)
	}

	bounceComplete := func() bool {
		return countTrackingConfigs(sim, hidByteIdle) == 1 &&
			lastTrackingConfigIndex(sim, hidByteTracking) > lastTrackingConfigIndex(sim, hidByteIdle) &&
			sim.Tracking() == pixy.StateTracking
	}

	waitForCondition(t, bounceComplete,
		"expected the re-assert bounce through the full command path")

	waitForTrapReasserts(t, d)
}

// TestHandlePTZCommand_ArmsPrivacyTrap pins which moves arm the race window.
// Arming moves also pin the window's reach: it must last at least the
// worst-case travel the daemon assumes (ptzSettleTimeout) plus the measured
// danger window past the move itself, so a slow far travel cannot arrive
// after the protection expired.
func TestHandlePTZCommand_ArmsPrivacyTrap(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		cmd  string
		arm  bool
	}{
		{"tilt at trap boundary", "tilt -85", true},
		{"tilt below trap boundary", "tilt -90", true},
		{"tilt just above trap boundary", "tilt -84", false},
		{"tilt mid range", "tilt -20", false},
		{"pan move does not arm", "pan -100", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev,
				withCaptureV4L2(&[]v4l2Call{}), withNoopParsePTZ())

			moveStart := time.Now()

			if result := d.handleCommand(context.Background(), tc.cmd); result.IsError() {
				t.Fatalf("%s failed: %v", tc.cmd, result)
			}

			d.mu.RLock()
			armedUntil := d.trapArmedUntil
			d.mu.RUnlock()

			if got := d.privacyTrapArmed(); got != tc.arm {
				t.Errorf("privacyTrapArmed() after %q = %v, want %v", tc.cmd, got, tc.arm)
			}

			if !tc.arm {
				if !armedUntil.IsZero() {
					t.Errorf("trapArmedUntil after %q = %v, want zero (move must not arm)", tc.cmd, armedUntil)
				}

				return
			}

			worst := moveStart.Add(ptzReadbackDelay + ptzSettleTimeout + privacyTrapDangerWindow)

			if armedUntil.Before(worst) {
				t.Errorf("trapArmedUntil after %q = %v, want at least %v (worst-case travel + danger window)",
					tc.cmd, armedUntil, worst)
			}
		})
	}
}

// TestSchedulePTZReadback_RearmsTrapOnArrival: the delayed hardware readback
// re-arms the window when the head actually landed in the trap zone — slow
// travels from far positions keep the protection alive.
func TestSchedulePTZReadback_RearmsTrapOnArrival(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withNoopParsePTZ())

	d.deps.parsePTZ = func(_ context.Context, _ string) (pixy.PTZValues, error) {
		return pixy.PTZValues{Pan: 0, Tilt: -88, Zoom: pixy.ZoomDefault}, nil
	}

	d.schedulePTZReadback(context.Background(), testVideoDev)

	waitForCondition(t, d.privacyTrapArmed,
		"expected the readback to re-arm the trap window for tilt -88")
}

// TestPrivacyTrapArmedWindowExpiry pins that the armed state is a window,
// not a latch.
func TestPrivacyTrapArmedWindowExpiry(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withNoopParsePTZ())

	d.armPrivacyTrap()

	if !d.privacyTrapArmed() {
		t.Fatal("trap must be armed right after armPrivacyTrap")
	}

	setTrapArmedUntil(d, time.Now().Add(-time.Second))

	if d.privacyTrapArmed() {
		t.Error("trap must not stay armed past its window")
	}
}

// TestPrivacyTrapArmWindowCoversWorstCase pins that the armed window can
// never drop below the worst case the daemon itself assumes: the readback
// delay plus the settle timeout as the travel budget plus the measured
// danger window. Shrinking any factor without growing the window would let
// a slow far travel arrive after the protection expired.
func TestPrivacyTrapArmWindowCoversWorstCase(t *testing.T) {
	t.Parallel()

	worst := ptzReadbackDelay + ptzSettleTimeout + privacyTrapDangerWindow

	if privacyTrapArmWindow < worst {
		t.Errorf("privacyTrapArmWindow = %v, want at least %v (readback delay + travel budget + danger window)",
			privacyTrapArmWindow, worst)
	}
}

// TestWaitTrapReassertsDone_FalseWhileGoroutinePending pins the drain bound:
// a re-assert goroutine that never finishes reports false instead of blocking
// forever. Runs on a bare daemon so the canonical builder's drain cleanup
// cannot interfere with the deliberately stuck WaitGroup.
func TestWaitTrapReassertsDone_FalseWhileGoroutinePending(t *testing.T) {
	t.Parallel()

	d := &Daemon{}
	d.trapReasserts.Add(1)
	t.Cleanup(d.trapReasserts.Done)

	if waitTrapReassertsDone(d) {
		t.Error("waitTrapReassertsDone = true, want false while a re-assert goroutine never finishes")
	}
}
