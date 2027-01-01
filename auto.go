//go:build linux

package main

import (
	"context"
	"log/slog"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

func (d *Daemon) handleCallStart(
	ctx context.Context,
	camera pixy.DesiredCameraMode,
	autoMode pixy.AutoMode,
) {
	d.mu.Lock()
	d.state.InCall = true
	d.mu.Unlock()

	var errs []error

	log := slog.With("auto_mode", autoMode)

	if autoMode.ActivatesTracking() && (camera == pixy.DesiredPrivacy || camera == pixy.DesiredIdle) {
		trackErr := d.deps.setTracking(ctx, pixy.StateTracking)
		if trackErr != nil {
			log.Error("failed to activate tracking", "error", trackErr)
			recordAutoError(ctx, "track")

			errs = append(errs, errorfamily.Wrap(trackErr, errorfamily.Classify(trackErr), "auto.track", "tracking"))
		}
	} else if mode, ok := streamReassertMode(camera); ok {
		// The call app streams video now, and the firmware tracks only
		// while it streams (NNTin/emeet-pixyd#12): write the believed mode again so a
		// tracking choice made without a stream takes effect.
		reassertErr := d.deps.setTracking(ctx, mode)
		if reassertErr != nil {
			log.Warn("failed to re-assert the camera mode for the call", "mode", mode, "error", reassertErr)
			recordAutoError(ctx, "track")
			// InCall is set now, so call start does not run again during
			// this call: autoManage's retry writes the believed mode instead.
			d.setCameraReassertPending(true) //nolint:contextcheck // gauge-only write, nothing ctx-dependent

			errs = append(
				errs,
				errorfamily.Wrap(
					reassertErr,
					errorfamily.Classify(reassertErr),
					"auto.reassert_mode",
					"re-assert camera mode",
				),
			)
		}
	}

	if autoMode.ActivatesAudio() {
		audioErr := d.deps.setAudio(ctx, pixy.AudioNC)
		if audioErr != nil {
			log.Error("failed to set audio mode", "error", audioErr)
			recordAutoError(ctx, "audio")

			errs = append(errs, errorfamily.Wrap(audioErr, errorfamily.Classify(audioErr), "auto.audio", "audio"))
		}
	}

	if autoMode.SwitchesSource() {
		src, srcErr := d.deps.findSource(ctx)
		if srcErr == nil {
			d.deps.setSource(ctx, src)
			log.Info("set PipeWire default source to PIXY", "id", src.Get())
		} else {
			log.Error("failed to find PIXY audio source", "error", srcErr)
			recordAutoError(ctx, "source")

			errs = append(errs, errorfamily.Wrap(srcErr, errorfamily.Classify(srcErr), "auto.source", "source"))
		}
	}

	d.mu.Lock()
	d.autoError = errorfamily.Compose(errs...)
	d.mu.Unlock()

	d.broadcastStateChanged()
	d.deps.notify(ctx, "EMEET PIXY", "Camera activated — "+autoMode.String()+" mode")
}

func (d *Daemon) handleCallEnd(ctx context.Context, autoMode pixy.AutoMode) {
	d.mu.Lock()
	d.state.InCall = false
	d.mu.Unlock()

	var autoErr error

	log := slog.With("auto_mode", autoMode)

	if autoMode.ActivatesPrivacy() {
		privacyErr := d.deps.setTracking(ctx, pixy.StatePrivacy)
		if privacyErr != nil {
			log.Error("failed to enter privacy mode", "error", privacyErr)
			recordAutoError(ctx, "privacy")

			autoErr = errorfamily.Wrap(privacyErr, errorfamily.Classify(privacyErr), "auto.privacy", "privacy")
		}

		d.deps.notify(ctx, "EMEET PIXY", "Camera privacy mode — physically disabled")
	} else {
		d.deps.notify(ctx, "EMEET PIXY", "Call ended")
	}

	d.mu.Lock()
	d.autoError = autoErr
	d.mu.Unlock()

	d.broadcastStateChanged()
}

func (d *Daemon) autoManage(ctx context.Context) {
	d.hidMu.Lock()
	defer d.hidMu.Unlock()

	d.mu.RLock()
	videoDev := d.videoDev
	hidrawDev := d.hidrawDev
	autoMode := d.state.AutoMode
	d.mu.RUnlock()

	if videoDev == "" || hidrawDev == "" {
		d.mu.Lock()
		presenceChanged := d.applyProbeResultLocked(d.deps.probeDevices(d.config.ExtraProductIDs))
		videoDev = d.videoDev
		d.mu.Unlock()
		d.broadcastStateChanged()

		if videoDev == "" {
			return
		}

		// The re-probe found a node it had been missing: run the same
		// reconcile the startup and uevent paths run, instead of trusting
		// the probe alone (which leaves a power-cycled camera on its boot
		// mode). autoManage already holds hidMu, so this is the locked path.
		// A probe that reports the same half-present device again (video
		// node there, HID node still missing) reconciles nothing: the device
		// has not appeared, and a per-tick reconcile would retry a write that
		// cannot reach hardware and broadcast on every poll.
		if presenceChanged {
			d.reconcileOnDeviceAppear(ctx)
		}
	} else {
		// A device-appear camera write can fail transiently while USB
		// re-enumerates; retry until a write succeeds (clears the flag),
		// even with auto management off.
		d.retryPendingCameraReassert(ctx)
	}

	if autoMode.IsOff() {
		return
	}

	inUse := d.deps.isCameraInUse(videoDev)

	d.mu.Lock()

	debounceCount := d.config.DebounceCount
	if inUse {
		d.debounceIdle = 0

		d.debounceInUse++
		if d.debounceInUse > debounceCount {
			d.debounceInUse = debounceCount
		}
	} else {
		d.debounceInUse = 0

		d.debounceIdle++
		if d.debounceIdle > debounceCount {
			d.debounceIdle = debounceCount
		}
	}

	debounceInUse := d.debounceInUse
	debounceIdle := d.debounceIdle
	inCall := d.state.InCall
	camera := d.state.Camera
	autoMode = d.state.AutoMode
	d.mu.Unlock()

	changed := false

	log := slog.With("auto_mode", autoMode)

	if inUse && !inCall && debounceInUse >= debounceCount {
		log.Info("camera in use, activating")
		d.handleCallStart(ctx, camera, autoMode)

		changed = true
	}

	if !inUse && inCall && debounceIdle >= debounceCount {
		log.Info("camera released")
		d.handleCallEnd(ctx, autoMode)

		changed = true
	}

	if changed {
		d.mu.Lock()
		d.saveStateOrLog("failed to save state after auto-manage")
		d.mu.Unlock()
	} else {
		d.mu.Lock()
		d.autoError = nil
		d.mu.Unlock()
	}

	d.mu.RLock()
	updateMetrics(d.state, d.videoDev != "", d.hidFailCount >= hidCircuitBreakerThreshold) //nolint:contextcheck
	d.mu.RUnlock()
}
