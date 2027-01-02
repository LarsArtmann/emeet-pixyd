//go:build linux

package main

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

func (d *Daemon) setDeviceState(
	ctx context.Context,
	configBytes, commitBytes []byte,
	mutator stateMutator,
) error { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	hidDev, circuitOpen := d.hidSendGuard()

	if hidDev == nil {
		return errorfamily.WrapInfrastructuref(
			pixy.ErrPIXYNotConnected,
			"device.set_state_nodevice",
			"setDeviceState (no device)",
		)
	}

	if circuitOpen {
		return errorfamily.WrapInfrastructuref(pixy.ErrPIXYNotConnected, "device.set_state_circuit", "setDeviceState")
	}

	err := hidDev.Send(configBytes)
	if err != nil {
		d.recordHIDSendFailure(ctx)

		return errorfamily.Wrap(err, errorfamily.Classify(err), "device.set_state_config", "setDeviceState send config")
	}

	select {
	case <-ctx.Done():
		return errorfamily.Wrap(ctx.Err(), errorfamily.Classify(ctx.Err()), "device.set_state_ctx", "setDeviceState")
	case <-time.After(hidCommandSleepMs * time.Millisecond):
	}

	err = hidDev.Send(commitBytes)
	if err != nil {
		// Deliberately NOT recordHIDSendFailure: commit failures must not
		// re-probe mid config+commit sequence — they accrue to the breaker
		// instead (the realistic breaker trigger; see simulator tests).
		d.mu.Lock()
		d.hidFailCount++

		recordHIDFailure(ctx)
		d.mu.Unlock()
		d.broadcastStateChanged()

		return errorfamily.Wrap(err, errorfamily.Classify(err), "device.set_state_commit", "setDeviceState send commit")
	}

	d.mu.Lock()
	d.resetHIDFailCountLocked()
	mutator(d)
	d.saveStateOrLog("failed to save state")
	d.mu.Unlock()
	d.broadcastStateChanged()

	return nil
}

func (d *Daemon) setTracking(ctx context.Context, mode pixy.CameraState) error {
	err := d.writeTracking(ctx, mode)
	if err != nil {
		return err
	}

	// A track/idle write racing the firmware's privacy-trap transition is
	// ACKed but silently dropped (hardware-evidenced, privacy_trap.go).
	// When the head just arrived in the trap zone, re-assert the mode once
	// past the transition window so the user's click always lands.
	if mode != pixy.StatePrivacy && d.privacyTrapArmed() {
		d.schedulePrivacyTrapReassert(ctx, mode)
	}

	return nil
}

func (d *Daemon) writeTracking(ctx context.Context, mode pixy.CameraState) error {
	return d.setDeviceState(
		ctx,
		pixyConfig(hidInterfaceTracking, cameraHIDByte(mode)),
		pixyCommit(hidInterfaceTracking),
		func(d *Daemon) { //nolint:contextcheck // gauge-only write, nothing ctx-dependent
			d.state.Camera = pixy.DesiredCameraMode(mode)
			d.cameraReassertPending = false

			// Clear the gauge in the same success path so it cannot stick at 1
			// once the retry lands (TODO #361 / issue #54).
			recordCameraReassertPending(false)

			if mode == pixy.StatePrivacy {
				d.lastFrame.Clear()
			}
		},
	)
}

func (d *Daemon) setAudio(ctx context.Context, mode pixy.AudioMode) error {
	return d.setDeviceState(
		ctx,
		pixyConfig(hidInterfaceAudio, audioHIDByte(mode)),
		pixyCommit(hidInterfaceAudio),
		func(d *Daemon) { d.state.Audio = mode },
	)
}

// setGesture switches the camera's palm gesture with the single framed
// report pixy.GestureRecogSetReport (`09 04 02 00 | 00 02 00 02 | 02 <0|1>`).
//
// It does NOT ride setDeviceState: the legacy config+commit pair on iface
// 0x04 (`09 04 01 00 ...` then `09 04 01 04`) names two GET heads
// (CMD_GET_WB_FINE_TUNE, CMD_GET_OBJECT_TRACK), so the camera answered it and
// changed nothing, and the next sync read gesture back as on (fork issue
// NNTin/emeet-pixyd#8, hardware-verified 2026-12-29). The camera persists the bit across mode
// writes and a power cycle, so sync keeps adopting the read.
//
// LOCK CONTRACT: caller holds d.hidMu (sendV2Set).
func (d *Daemon) setGesture(ctx context.Context, enabled bool) error {
	err := d.sendV2Set(ctx, "setGesture", pixy.GestureRecogSetReport(enabled))
	if err != nil {
		return err
	}

	d.mu.Lock()
	d.state.Gesture = enabled
	d.saveStateOrLog("failed to save state")
	d.mu.Unlock()
	d.broadcastStateChanged()

	return nil
}

func (d *Daemon) centerCamera(
	ctx context.Context,
) error { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	videoDev := d.videoDevice()

	if videoDev == "" {
		return errorfamily.WrapInfrastructuref(pixy.ErrPIXYNotConnected, "camera.center_nodevice", "centerCamera")
	}

	// Fixed order, so a failure names a deterministic axis.
	home := pixy.HomePTZ()

	for _, axis := range ptzAxisOrder {
		info := ptzAxes[axis]
		val, _ := home.Get(axis)

		err := d.deps.v4l2Set(ctx, videoDev, info.V4L2Ctrl, strconv.Itoa(val*info.Multiplier))
		if err != nil {
			return errorfamily.Wrapf(
				err,
				errorfamily.Classify(err),
				"camera.center_v4l2",
				"centerCamera %s=%d",
				info.V4L2Ctrl,
				val,
			)
		}
	}

	return nil
}

func (d *Daemon) videoDevice() string {
	d.mu.RLock()
	dev := d.videoDev
	d.mu.RUnlock()

	return dev
}

// cameraIsPrivacy reports whether the user's desired camera mode is privacy.
// Media endpoints refuse to serve frames while it is set: privacy means the
// lens is covered, and a hardware hiccup must not turn into a streamed room.
func (d *Daemon) cameraIsPrivacy() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.state.Camera == pixy.DesiredPrivacy
}

// devicePresence is a runtime connectivity snapshot. It is observed, never
// persisted: Online means the video node exists (frames can be produced),
// Controllable means the HID node exists (vendor commands can be delivered).
// Keeping this separate from pixy.CameraState is the whole point — the
// camera mode is user intent, presence is a fact about the hardware.
type devicePresence struct {
	Online       bool
	Controllable bool
	VideoDev     string
	HidrawDev    string
}

// presence snapshots connectivity under d.mu (acquire → copy → release).
func (d *Daemon) presence() devicePresence {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.presenceLocked()
}

// presenceLocked is presence for callers already holding d.mu.
func (d *Daemon) presenceLocked() devicePresence {
	return devicePresence{
		Online:       d.videoDev != "",
		Controllable: d.hidrawDev != "",
		VideoDev:     d.videoDev,
		HidrawDev:    d.hidrawDev,
	}
}

// statusSnapshot is the canonical, lock-consistent view of the daemon that
// every status surface (CLI, Waybar, web panel, health, /api/status) reads
// from — one place where the field set is defined, so a surface cannot drift
// from the others. Camera is desired intent (DesiredCameraMode);
// Online/Controllable are the connectivity observation. Each surface chooses
// its own projection: the human surfaces collapse to offline with
// pixy.DisplayCameraState, the machine surfaces project with .CameraState()
// and report Online separately.
type statusSnapshot struct {
	Camera          pixy.DesiredCameraMode
	Online          bool
	Controllable    bool
	Audio           pixy.AudioMode
	Gesture         bool
	InCall          bool
	Auto            pixy.AutoMode
	Device          string
	Model           pixy.Model
	Error           string
	LastSynced      time.Time
	Presets         []string
	TrackMode       string
	Speeds          pixy.SpeedValues
	UnsupportedHint string // why a recognized-but-unsupported EMEET device is not controllable ("" when unset)

	// CameraReassertPending is true while a device-appear camera-mode write
	// failed and autoManage is still retrying it (TODO #361 / issue #54);
	// see d.cameraReassertPending.
	CameraReassertPending bool

	// Update is the newer upstream release observed by the update checker
	// (nil = none known; see update.go).
	Update *UpdateInfo

	// Firmware is the camera-firmware verdict observed by the firmware
	// checker (nil = no verdict: check off, model without a public manifest,
	// or unknown firmware word; see firmware.go).
	Firmware *FirmwareInfo

	DegradedReasons []string
}

// snapshot captures the canonical status view under a single read lock.
func (d *Daemon) snapshot() statusSnapshot {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var firmware *FirmwareInfo
	if verdict, computed := d.firmwareVerdictLocked(); computed {
		firmware = firmwareInfoFromVerdict(verdict)
	}

	return statusSnapshot{
		Camera:          d.state.Camera,
		Online:          d.videoDev != "",
		Controllable:    d.hidrawDev != "",
		Audio:           d.state.Audio,
		Gesture:         d.state.Gesture,
		InCall:          d.state.InCall,
		Auto:            d.state.AutoMode,
		Device:          d.videoDev,
		Model:           d.model,
		Error:           errStr(d.autoError),
		LastSynced:      d.lastSyncedAt,
		Presets:         d.state.Presets.SortedNames(),
		TrackMode:       d.state.TrackMode.Effective().String(),
		Speeds:          d.state.Speeds,
		UnsupportedHint: d.unsupportedHint,
		Update:          d.updates.get(),
		Firmware:        firmware,

		CameraReassertPending: d.cameraReassertPending,

		DegradedReasons: d.degradedReasonsSortedLocked(),
	}
}

// queryAudio reads the audio mode by riding the CMD_SET_MUSIC_MODE head
// (hardware-verified 2026-12-22: the answer echoes the head and carries the
// mode byte at offset 8).
func (d *Daemon) queryAudio(ctx context.Context) (pixy.AudioMode, error) {
	return queryHIDState(
		ctx, d.hidDevice(),
		[]byte{cameraConfigPrefix, hidInterfaceAudio, audioConfigMarker, 0x04},
		func(p hidResponse) pixy.AudioMode { return p.Audio },
	)
}

// queryGesture reads the palm gesture bit through the framed read head
// (`09 04 02 01 | 00 01 00 01 | 02`, answered `[type][enabled]`; the bit is
// payload byte 1, offset 9).
func (d *Daemon) queryGesture(ctx context.Context) (bool, error) {
	return queryHIDState(
		ctx, d.hidDevice(),
		pixy.V2FramedReport(pixy.V2GetGestureRecogSta, []byte{pixy.GestureTypePalm}),
		func(p hidResponse) bool { return p.Gesture },
	)
}

func (d *Daemon) hidDevice() HIDDevice {
	d.mu.RLock()
	dev := d.hidDev
	d.mu.RUnlock()

	return dev
}

// syncState reconciles audio/gesture from hardware and re-asserts the
// daemon's camera intent onto the device (the explicit `sync` command). HID
// access is serialized under d.hidMu: a multi-step open/write/read on the
// shared hidraw node racing another HID path could pair a response with the
// wrong request and be silently accepted (parseHIDResponse routes by the
// response's own byte).
func (d *Daemon) syncState(ctx context.Context) CommandResult {
	d.hidMu.Lock()
	defer d.hidMu.Unlock()

	return d.syncStateLocked(ctx)
}

// syncStateLocked is syncState for callers that already hold d.hidMu.
//
// Camera mode is NEVER adopted from the SET_DEVICE_MODE word (the V1 head
// `09 01 01 01`, hardware-decoded 2026-12-22): the camera answers 0x02 in
// privacy and 0x03 in idle AND tracking alike, so the word is a privacy flag,
// not a three-way mode. Adopting it would report idle for every tracking
// session, and in the privacy-trap state it reports the configured mode while
// the firmware has covered the lens. Instead the believed camera mode
// (persisted intent, or the privacy default) is re-asserted onto the
// hardware. Audio and gesture are still read back and adopted.
//
// Coverage (M13): Speeds and TrackMode are NOT re-read either: the wired
// firmware's readback for those surfaces is still unverified (the motor-speed
// GET answers a payload whose unit is unknown), so trusting a readback would
// risk overwriting good persisted intent with garbage. They stay write-only
// intent until the hardware session pins the readback.
//
// LOCK CONTRACT: caller holds d.hidMu.
func (d *Daemon) syncStateLocked(ctx context.Context) CommandResult {
	hidDev, circuitOpen := d.hidSendGuard()

	if hidDev == nil {
		return errResult(cmdSync, pixy.ErrHIDDeviceNotAvailable)
	}

	if circuitOpen {
		return errResult(cmdSync, pixy.ErrPIXYNotConnected)
	}

	videoDev := d.videoDevice()

	if videoDev == "" {
		return errResult(cmdSync, pixy.ErrPIXYNotConnected)
	}

	if err := d.reassertCameraModeLocked(ctx); err != nil {
		return errResult(cmdSync, err)
	}

	audio, audioErr := d.queryAudio(ctx)
	gesture, gestureErr := d.queryGesture(ctx)

	d.mu.Lock()
	changed := d.adoptSecondaryStateLocked(audio, audioErr, gesture, gestureErr)
	d.lastSyncedAt = time.Now()

	if changed {
		d.saveStateOrLog("failed to save synced state")
		d.mu.Unlock()
		d.broadcastStateChanged()

		return okResult("synced (state updated from camera)")
	}

	d.mu.Unlock()

	return okResult("synced (no changes)")
}

// adoptSecondaryStateLocked applies queried audio and gesture values to
// daemon state, logging (but not propagating) query failures. It reports
// whether any value changed. Caller must hold d.mu.
func (d *Daemon) adoptSecondaryStateLocked(
	audio pixy.AudioMode,
	audioErr error,
	gesture bool,
	gestureErr error,
) bool {
	log := slog.With("device", d.hidrawDev)
	changed := false

	if audioErr == nil && audio.Valid() {
		if d.state.Audio != audio {
			log.Info("state sync: audio changed", "believed", d.state.Audio, "actual", audio)
			d.state.Audio = audio
			changed = true
		}
	} else if audioErr != nil {
		log.Warn("audio query failed", "error", audioErr)
	}

	if gestureErr == nil {
		if d.state.Gesture != gesture {
			log.Info("state sync: gesture changed", "believed", d.state.Gesture, "actual", gesture)
			d.state.Gesture = gesture
			changed = true
		}
	} else {
		log.Warn("gesture query failed", "error", gestureErr)
	}

	return changed
}

// reassertCameraModeLocked writes the daemon's believed camera mode onto the
// hardware. Belief is authoritative: the SET_DEVICE_MODE word (09 01 01 01)
// is a privacy flag (0x02 in privacy, 0x03 in idle AND tracking alike,
// hardware-decoded 2026-12-22), so it cannot tell whether the hardware
// already matches the believed mode. The write is idempotent.
//
// LOCK CONTRACT: caller holds d.hidMu.
func (d *Daemon) reassertCameraModeLocked(
	ctx context.Context,
) error { //nolint:erraudit // family-inheriting wraps; a per-function error type would add no errors.AsType consumer
	d.mu.RLock()
	mode := d.state.Camera.CameraState()
	d.mu.RUnlock()

	if err := d.setTracking(ctx, mode); err != nil {
		return errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"camera.reassert_mode",
			"re-assert camera mode %s",
			mode,
		)
	}

	return nil
}

// setCameraReassertPending records whether a camera-mode write must be
// retried by autoManage: a device-appear write (it can fail transiently while
// USB re-enumerates), or a re-assert for a video stream or a call start.
// Guarded by d.mu; a successful camera write clears it in writeTracking.
func (d *Daemon) setCameraReassertPending(pending bool) {
	d.mu.Lock()
	d.cameraReassertPending = pending
	d.mu.Unlock()

	recordCameraReassertPending(pending)
}

// retryPendingCameraReassert re-attempts a camera-mode write that failed when
// the device appeared. Caller holds d.hidMu; runs on the autoManage tick.
func (d *Daemon) retryPendingCameraReassert(ctx context.Context) {
	d.mu.RLock()
	pending := d.cameraReassertPending
	hidraw := d.hidrawDev
	d.mu.RUnlock()

	if !pending || hidraw == "" {
		return
	}

	if err := d.reassertCameraModeLocked(ctx); err != nil {
		slog.Debug("reconcile: camera re-assert retry failed", "error", err)

		return
	}

	slog.Info("reconcile: camera mode re-asserted on retry")
}

// reconcileOnDeviceAppear aligns daemon belief and hardware when the device
// becomes reachable (daemon startup, hotplug re-appear, or the auto-manager
// noticing a device it had been missing).
//
// Power cycles and replugs reset the camera to its boot default (lens open),
// so the believed camera mode — persisted user intent, or the privacy default
// on a fresh install — is ALWAYS re-asserted onto the hardware. It is never
// adopted from hardware because the SET_DEVICE_MODE word is a privacy flag,
// not a mode (decoded 2026-12-22); trusting it would report idle for every
// tracking session. A failed write is retried on the autoManage
// tick (retryPendingCameraReassert).
//
// Audio and gesture adopt from hardware; the boot defaults are acceptable and
// carry no privacy dimension. Motor speeds are persisted intent too and are
// re-asserted best-effort. Nothing here is fatal. Callers hold d.hidMu.
func (d *Daemon) reconcileOnDeviceAppear(ctx context.Context) {
	if d.videoDevice() == "" {
		return
	}

	if setErr := d.reassertCameraModeLocked(ctx); setErr != nil {
		slog.Error("reconcile: failed to re-assert camera mode; will retry", "error", setErr)
		d.setCameraReassertPending(true) //nolint:contextcheck // gauge-only write, nothing ctx-dependent
	}

	// Persisted motor speeds are user intent too (TODO #138 wiring): a power
	// cycle resets the firmware, so re-assert them on every re-appear. With
	// no configured speeds this is a no-op. Best-effort: a failure logs and
	// moves are simply slower, never blocked.
	if speedErr := d.reassertSpeedsLocked(ctx, pixy.AxisPan, pixy.AxisTilt, pixy.AxisZoom); speedErr != nil {
		slog.Warn("reconcile: motor-speed re-assert failed", "error", speedErr)
	}

	audio, audioErr := d.queryAudio(ctx)
	gesture, gestureErr := d.queryGesture(ctx)

	d.mu.Lock()
	changed := d.adoptSecondaryStateLocked(audio, audioErr, gesture, gestureErr)
	d.lastSyncedAt = time.Now()

	if changed {
		d.saveStateOrLog("failed to save reconciled state")
	}
	d.mu.Unlock()

	d.broadcastStateChanged()
}

func (d *Daemon) getStatus(ctx context.Context) string {
	s := d.snapshot()

	if !s.Online {
		return fmt.Sprintf(
			"camera=%s audio=%s gesture=%v pan=%d tilt=%d zoom=%d in_call=%s auto=%s device=",
			pixy.DisplayCameraState(s.Online, s.Camera),
			s.Audio,
			s.Gesture,
			0,
			0,
			0,
			boolStr(s.InCall, "yes", "no"),
			s.Auto,
		)
	}

	// A position is reported only when the camera answered; "?" is honest
	// where a guessed 0 would be a real (and for zoom invalid) value.
	position := "pan=? tilt=? zoom=?"
	if ptz, known := d.currentPTZ(ctx, s.Device); known {
		position = fmt.Sprintf("pan=%d tilt=%d zoom=%d", ptz.Pan, ptz.Tilt, ptz.Zoom)
	}

	base := fmt.Sprintf(
		"camera=%s audio=%s gesture=%v %s in_call=%s auto=%s device=%s",
		pixy.DisplayCameraState(s.Online, s.Camera),
		s.Audio,
		s.Gesture,
		position,
		boolStr(s.InCall, "yes", "no"),
		s.Auto,
		s.Device,
	)

	// Battery is best-effort (TODO #139): the line appears only when the
	// wired device answers the official HID battery queries.
	reading, ok := d.powerStatus(ctx)

	return appendPowerLine(base, reading, ok)
}

func boolStr(b bool, ifTrue, ifFalse string) string {
	if b {
		return ifTrue
	}

	return ifFalse
}
