//go:build linux

package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// Hardware-evidenced privacy trap on the wired PIXY (2026-10-01 session, see
// integration_privacy_hardware_test.go): arriving at tilt <= -85° while in
// tracking or idle covers the lens (mean frame luma drops to ~7-24 vs ~130+
// open). The cover is positional — leaving the tilt zone re-opens the lens.
// The failure users see: a tracking/idle write landing within ~1.5-3s of the
// arrival is ACKed but silently dropped, AND it poisons the mode interface:
// every later tracking write stays dropped while parked in the zone (a
// privacy→track bounce does not help). An idle write always clears the
// poison, and tracking sticks again afterwards — so the re-assert bounces
// through idle.
const (
	// privacyTrapTilt is the tilt angle at (or below) which the trap engages.
	privacyTrapTilt = -85

	// privacyTrapDangerWindow is the measured upper bound of the firmware's
	// drop-and-poison window after physical arrival at privacyTrapTilt (the
	// header comment's ~1.5-3s). The firmware reports no position, so when
	// the head actually arrives is unknowable; privacyTrapArmWindow adds
	// the worst travel the daemon itself assumes on top of this window.
	privacyTrapDangerWindow = 3 * time.Second
)

// defaultTrapReassertDelay re-sends the commanded camera mode this long
// after the original write, safely past the measured ~1.5-3s transition
// window. Each daemon carries it as trapReassertDelay, so tests shorten it
// per daemon instead of swapping a package-level var.
const defaultTrapReassertDelay = 3 * time.Second

// privacyTrapArmWindow is how long a tilt command into the trap zone keeps
// the race protection armed. It is derived from the daemon's own travel
// assumptions so the two cannot drift: ptzReadbackDelay before the first
// readback, ptzSettleTimeout as the travel budget, then the measured danger
// window. On the wired firmware the V4L2 readback answers the commanded
// target within ~100ms of the SET and never an intermediate value
// (hardware-measured 2026-12-23, TODO #382), so it confirms the write
// landed rather than where the head is; the window must therefore cover the
// whole assumed travel itself, and the re-arm in applyPTZReadback only
// extends it on a firmware that does report travel.
const privacyTrapArmWindow = ptzReadbackDelay + ptzSettleTimeout + privacyTrapDangerWindow

// armPrivacyTrap records that the head just moved into the trap zone. Mode
// writes issued while armed get one deferred re-assert (see setTracking).
func (d *Daemon) armPrivacyTrap() {
	d.mu.Lock()
	d.trapArmedUntil = time.Now().Add(privacyTrapArmWindow)
	d.mu.Unlock()
}

// privacyTrapArmed reports whether a trap transition may still be in flight.
func (d *Daemon) privacyTrapArmed() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return time.Now().Before(d.trapArmedUntil)
}

// schedulePrivacyTrapReassert re-sends a camera mode whose write may have
// been eaten by the firmware's privacy-trap transition. Skipped when the
// believed mode has moved on (the user changed intent meanwhile) — only the
// still-current command is re-asserted.
func (d *Daemon) schedulePrivacyTrapReassert(ctx context.Context, mode pixy.CameraState) {
	reassertCtx := context.WithoutCancel(ctx)

	// Captured before the goroutine starts, so the timer reads one stable
	// value even while a newer construction replaces the daemon's state.
	delay := d.trapReassertDelay

	d.trapReasserts.Go(func() {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-reassertCtx.Done():
			return
		case <-timer.C:
		}

		d.hidMu.Lock()
		defer d.hidMu.Unlock()

		// Read the belief only under hidMu: a privacy command holds hidMu for
		// its write and its state update, so a check before the lock could
		// pass, then wait out that command and open the lens it just covered.
		d.mu.RLock()
		believed := d.state.Camera.CameraState()
		d.mu.RUnlock()

		if believed != mode {
			slog.Debug("privacy trap re-assert skipped, intent changed",
				"commanded", mode, "believed", believed)

			return
		}

		// Tracking re-enters via an idle bounce: a tracking write eaten by
		// the trap transition poisons the mode interface (later tracking
		// writes stay dropped while parked — even a privacy→track bounce
		// fails), but an idle write always clears the poison and tracking
		// sticks again afterwards. Hardware recovery matrix rounds A-D,
		// integration_privacy_hardware_test.go.
		if mode == pixy.StateTracking {
			bounceErr := d.writeTracking(reassertCtx, pixy.StateIdle)
			if bounceErr != nil {
				slog.Warn("privacy trap idle bounce failed", "error", bounceErr)

				return
			}

			select {
			case <-reassertCtx.Done():
				return
			case <-time.After(hidCommandSleepMs * time.Millisecond):
			}
		}

		err := d.writeTracking(reassertCtx, mode)
		if err != nil {
			slog.Warn("privacy trap re-assert failed", "mode", mode, "error", err)

			return
		}

		slog.Info("privacy trap re-asserted camera mode", "mode", mode)
	})
}
