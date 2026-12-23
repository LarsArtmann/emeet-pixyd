//go:build linux

package main

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

const v4l2ctl = "v4l2-ctl"

// parsePTZValueErrStr is the prefix used by parsePTZValue when it returns
// a wrapped error. Lives in ptz.go because that's the only file that
// constructs the error.
const parsePTZValueErrStr = "invalid PTZ value"

// v4l2UnitsPerDegree is the V4L2 internal unit: 1 degree = 3600 V4L2 units.
const v4l2UnitsPerDegree = 3600

type ptzAxisInfo struct {
	Range      pixy.Range
	Label      string
	Unit       string
	V4L2Ctrl   string
	Multiplier int
}

//nolint:gochecknoglobals
var ptzAxes = map[pixy.Axis]ptzAxisInfo{
	pixy.AxisPan: {
		Range: pixy.PanRange, Label: "Pan", Unit: "\u00b0",
		V4L2Ctrl: "pan_absolute", Multiplier: v4l2UnitsPerDegree,
	},
	pixy.AxisTilt: {
		Range: pixy.TiltRange, Label: "Tilt", Unit: "\u00b0",
		V4L2Ctrl: "tilt_absolute", Multiplier: v4l2UnitsPerDegree,
	},
	pixy.AxisZoom: {
		Range: pixy.ZoomRange, Label: "Zoom", Unit: "%",
		V4L2Ctrl: "zoom_absolute", Multiplier: 1,
	},
}

// ptzUnit is the unit a position value is shown in for one axis. Zoom is
// shown in percent of the wide end (100 = 1x): that is what the wire value
// is, where a multiplier label would rest on unverified UVC semantics.
func ptzUnit(axis string) string {
	return ptzAxes[pixy.Axis(axis)].Unit
}

// ptzAxisOrder defines the deterministic order for V4L2 control listing.
//
//nolint:gochecknoglobals
var ptzAxisOrder = []pixy.Axis{pixy.AxisPan, pixy.AxisTilt, pixy.AxisZoom}

// v4l2CtrlToAxis maps V4L2 control names back to PTZ axis names.
//
//nolint:gochecknoglobals
var v4l2CtrlToAxis = buildCtrlToAxis()

func buildCtrlToAxis() map[string]pixy.Axis {
	m := make(map[string]pixy.Axis, len(ptzAxes))
	for axis, info := range ptzAxes {
		m[info.V4L2Ctrl] = axis
	}

	return m
}

func ptzAxisValid(axis pixy.Axis) bool {
	_, ok := ptzAxes[axis]

	return ok
}

func (d *Daemon) v4l2Set(
	ctx context.Context,
	dev, ctrl, value string,
) error { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	ctx, cancel := context.WithTimeout(ctx, v4l2CommandTimeout)
	defer cancel()

	err := d.deps.commander.Run(ctx, v4l2ctl, "-d", dev, "--set-ctrl="+ctrl+"="+value)
	if err != nil {
		return errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"ptz.v4l2_set",
			"v4l2Set %s=%s on %s",
			ctrl,
			value,
			dev,
		)
	}

	return nil
}

// v4l2GetCtrlList returns the comma-separated list of V4L2 control names for v4l2-ctl --get-ctrl.
func v4l2GetCtrlList() string {
	ctrls := make([]string, 0, len(ptzAxisOrder))
	for _, axis := range ptzAxisOrder {
		ctrls = append(ctrls, ptzAxes[axis].V4L2Ctrl)
	}

	return strings.Join(ctrls, ",")
}

// parsePTZValues reads the camera position over v4l2-ctl. A nil error
// guarantees every axis is inside its hardware range, so a position that
// leaves this function is one the camera accepts; a failed or incomplete
// read returns an error and no position.
func (d *Daemon) parsePTZValues(ctx context.Context, dev string) (pixy.PTZValues, error) {
	ctx, cancel := context.WithTimeout(ctx, v4l2CommandTimeout)
	defer cancel()

	out, err := d.deps.commander.Output(
		ctx, v4l2ctl, "-d", dev,
		"--get-ctrl="+v4l2GetCtrlList(),
	)
	if err != nil {
		return pixy.PTZValues{}, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"ptz.read_failed",
			"reading the camera position from %s",
			dev,
		)
	}

	ptz := pixy.PTZValues{}
	found := make(map[pixy.Axis]bool, len(ptzAxes))

	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		key, rawVal, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		v, parseErr := strconv.Atoi(strings.TrimSpace(rawVal))
		if parseErr != nil {
			continue
		}

		axis, known := v4l2CtrlToAxis[strings.TrimSpace(key)]
		if !known {
			continue
		}

		info := ptzAxes[axis]
		ptz = ptz.Set(axis, info.Range.Clamp(v/info.Multiplier))
		found[axis] = true
	}

	var missing []string

	for _, axis := range ptzAxisOrder {
		if !found[axis] {
			missing = append(missing, string(axis))
		}
	}

	if len(missing) > 0 {
		return pixy.PTZValues{}, errorfamily.Newf(
			errorfamily.Transient,
			"ptz.read_incomplete",
			"the camera did not report its %s position",
			strings.Join(missing, ", "),
		)
	}

	return ptz, nil
}

func (d *Daemon) handlePTZCommand(ctx context.Context, parts []string) CommandResult {
	if len(parts) < minCmdParts {
		return okResult(fmt.Sprintf("usage: %s <value>", parts[0]))
	}

	axis := pixy.Axis(parts[0])

	info, ok := ptzAxes[axis]
	if !ok {
		return errResultMsg("unknown PTZ axis: " + string(axis))
	}

	val, relative, parseErr := parsePTZValue(parts[1])
	if parseErr != nil {
		return errResult(string(axis), invalidPTZValue(axis, info.Range, parts[1]))
	}

	d.mu.RLock()
	videoDev := d.videoDev
	d.mu.RUnlock()

	if videoDev == "" {
		return errResult(string(axis), errDeviceNotFound)
	}

	// Every move needs the current position: a relative one adds to it, an
	// absolute one keeps the other two axes in the cache. A relative move
	// refuses to guess when the position is unknown.
	base, known := d.currentPTZ(ctx, videoDev)

	if relative {
		if !known {
			return errResult(string(axis), relativePositionUnknown(axis, info.Range, parts[1]))
		}

		current, _ := base.Get(axis)
		val = current + val
	}

	val = info.Range.Clamp(val)

	// Wired motor speeds (TODO #138): re-assert the persisted speed for this
	// axis so the move happens at the user's configured speed. Best-effort —
	// a missing/failing HID path must not block the V4L2 move itself.
	d.reassertSpeeds(ctx, axis)

	// Arriving in the bottom tilt zone triggers the firmware's privacy-trap
	// cover while tracking/idle — arm the race protection so mode writes
	// issued next get re-asserted past the transition (privacy_trap.go).
	if axis == pixy.AxisTilt && val <= privacyTrapTilt {
		d.armPrivacyTrap()
	}

	v4l2Err := d.deps.v4l2Set(
		ctx,
		videoDev,
		info.V4L2Ctrl,
		strconv.Itoa(val*info.Multiplier),
	)
	if v4l2Err != nil {
		return errResult(string(axis), v4l2Err)
	}

	// The cache carries the commanded position from here on: the panel shows
	// the target at once instead of a reading taken while the motor travels,
	// and a following relative move builds on it. Without a known base the
	// other axes are still unknown: they are read now (the moved axis was not
	// travelling before this write), and when the camera stays unreadable the
	// cache stays invalid until the readback supplies a full position.
	if known {
		d.ptzCache.Set(base.Set(axis, val), ptzCacheTTL)
	} else if read, err := d.deps.parsePTZ(ctx, videoDev); err == nil {
		d.ptzCache.Set(read.Clamp().Set(axis, val), ptzCacheTTL)
	} else {
		slog.Debug("camera position read failed after the move", "device", videoDev, "error", err)
		d.ptzCache.Invalidate()
	}

	d.schedulePTZReadback(ctx, videoDev, axis)

	d.broadcastStateChanged()

	return okResult(fmt.Sprintf("%s set to %d", axis, val))
}

// invalidPTZValue explains a value that is neither a number nor a relative
// step, and names the accepted forms.
func invalidPTZValue(axis pixy.Axis, limits pixy.Range, value string) error {
	return errorfamily.WrapRejectionf(
		ErrInvalidValue,
		"ptz.parse_error",
		"cannot read %q as a %s value; use %d to %d, or rel+N / rel-N for a step from the current position",
		value,
		axis,
		limits.Min,
		limits.Max,
	)
}

// ptzReadbackDelay is the time before the first hardware readback after a
// move; the motor needs it to get going.
const ptzReadbackDelay = 500 * time.Millisecond

const (
	// ptzSettleInterval is the gap between readbacks while the hardware has
	// not reached the commanded position yet.
	ptzSettleInterval = 500 * time.Millisecond
	// ptzSettleTimeout bounds that wait; past it the last reading is taken
	// as the position.
	ptzSettleTimeout = 8 * time.Second
)

// currentPTZ is the position a command builds on when it needs to know where
// the camera is: a relative move, a preset save, or the other axes of an
// absolute move. The cached position wins while it is fresh, because right
// after a move it is the position the daemon commanded and a hardware read
// taken while the motor still travels would be wrong. Otherwise the hardware
// is read and cached. known is false when neither is available; callers must
// then refuse rather than act on a guessed position.
func (d *Daemon) currentPTZ(ctx context.Context, videoDev string) (pixy.PTZValues, bool) {
	if cached, fresh := d.ptzCache.Get(); fresh {
		return cached, true
	}

	read, err := d.deps.parsePTZ(ctx, videoDev)
	if err != nil {
		return pixy.PTZValues{}, false
	}

	read = read.Clamp()
	d.ptzCache.Set(read, ptzCacheTTL)

	return read, true
}

// reportedPTZ is the best position the daemon can vouch for: the cached
// position while it is fresh, otherwise a hardware read. When the read
// fails, the last position it had stands in, because a position that was
// true once is closer to the truth than a made-up one. known is false only
// when the daemon never had a position: a caller that reports positions to a
// machine must then say so instead of inventing one. A failed read is never
// cached, so the next call tries the hardware again.
func (d *Daemon) reportedPTZ(ctx context.Context, videoDev string) (pixy.PTZValues, bool) {
	if cached, fresh := d.ptzCache.Get(); fresh {
		return cached, true
	}

	read, err := d.deps.parsePTZ(ctx, videoDev)
	if err != nil {
		slog.Debug("camera position read failed", "device", videoDev, "error", err)

		// The zero value is never a cached position (a zoom of 0 is outside
		// the hardware range), so it means nothing was ever read.
		if last, _ := d.ptzCache.Get(); last != (pixy.PTZValues{}) {
			return last, true
		}

		return pixy.PTZValues{}, false
	}

	read = read.Clamp()
	d.ptzCache.Set(read, ptzCacheTTL)

	return read, true
}

// displayedPTZ is the position the web panel shows: reportedPTZ, and the home
// position while the daemon has none. A slider needs a value inside its
// range; the panel is the only surface allowed that placeholder, and every
// such value stays inside the hardware range.
func (d *Daemon) displayedPTZ(ctx context.Context, videoDev string) pixy.PTZValues {
	position, known := d.reportedPTZ(ctx, videoDev)
	if !known {
		return pixy.HomePTZ()
	}

	return position
}

// relativePositionUnknown explains a refused relative move: what was asked,
// why it was refused, and how to proceed without a readable position.
func relativePositionUnknown(axis pixy.Axis, limits pixy.Range, value string) error {
	return errorfamily.WrapTransientf(
		ErrPTZPositionUnknown,
		"ptz.relative_position_unknown",
		"cannot apply %s %s because the current %s position could not be read; "+
			"use an absolute value from %d to %d",
		axis,
		value,
		axis,
		limits.Min,
		limits.Max,
	)
}

// schedulePTZReadback corrects the cached position with what the hardware
// reports once the move is done (hardware may round or clamp differently
// than the command). The commanded position stays cached while the motor
// travels, so the panel never shows an intermediate reading; the hardware
// reading replaces it as soon as the moved axes report the target or stop
// changing. Only the axes in moved are compared: the others may be
// travelling on their own (face tracking moves pan and tilt).
//
// A newer move supersedes the readback: each one carries the generation of
// the move it belongs to and is dropped once that changes.
func (d *Daemon) schedulePTZReadback(ctx context.Context, videoDev string, moved ...pixy.Axis) {
	generation := d.ptzMoveGen.Add(1)
	expected, commanded := d.ptzCache.Get()

	if len(moved) == 0 {
		moved = ptzAxisOrder
	}

	readbackCtx := context.WithoutCancel(ctx)

	go d.readbackPTZ(readbackCtx, generation, videoDev, expected, commanded, moved)
}

// readbackPTZ samples the hardware until the move has settled and applies
// the reading to the cache. It is the goroutine body of schedulePTZReadback;
// ctx is already detached from the request that issued the move.
func (d *Daemon) readbackPTZ(
	ctx context.Context,
	generation uint64,
	videoDev string,
	expected pixy.PTZValues,
	commanded bool,
	moved []pixy.Axis,
) {
	wait := time.NewTimer(ptzReadbackDelay)
	defer wait.Stop()

	deadline := time.Now().Add(ptzSettleTimeout)

	var (
		sample  pixy.PTZValues
		sampled bool
	)

	for {
		select {
		case <-ctx.Done():
			return
		case <-wait.C:
		}

		if d.ptzMoveGen.Load() != generation {
			return
		}

		read, err := d.deps.parsePTZ(ctx, videoDev)
		if d.ptzMoveGen.Load() != generation {
			return
		}

		if err != nil {
			slog.Debug(
				"PTZ readback failed; the commanded position stays cached",
				"device", videoDev,
				"error", err,
			)

			return
		}

		read = read.Clamp()

		atTarget := commanded && movedAxesEqual(read, expected, moved)
		stopped := sampled && movedAxesEqual(read, sample, moved)

		// The first reading ends the readback when nothing was commanded to
		// compare it with; otherwise the target or a stop ends it.
		if atTarget || stopped || (!sampled && !commanded) {
			d.applyPTZReadback(read)

			return
		}

		sample, sampled = read, true

		if time.Now().After(deadline) {
			d.applyPTZReadback(sample)

			return
		}

		// Still travelling: the commanded position remains what the panel
		// shows, so keep it fresh for the next sample.
		if commanded {
			d.ptzCache.Set(expected, ptzCacheTTL)
		}

		wait.Reset(ptzSettleInterval)
	}
}

// movedAxesEqual reports whether a and b agree on every axis in moved.
func movedAxesEqual(a, b pixy.PTZValues, moved []pixy.Axis) bool {
	for _, axis := range moved {
		av, _ := a.Get(axis)
		bv, _ := b.Get(axis)

		if av != bv {
			return false
		}
	}

	return true
}

// applyPTZReadback makes a settled hardware reading the cached position and
// tells the clients.
func (d *Daemon) applyPTZReadback(actual pixy.PTZValues) {
	d.ptzCache.Set(actual, ptzCacheTTL)

	// Re-arm the privacy-trap window when the reading sits in the trap
	// zone. On the wired firmware the readback echoes the commanded target
	// about ptzReadbackDelay after the SET, so it confirms the write
	// landed rather than the head's position; the re-arm stays because it
	// extends the window on a firmware that does report travel (see
	// privacyTrapArmWindow).
	if tilt, _ := actual.Get(pixy.AxisTilt); tilt <= privacyTrapTilt {
		d.armPrivacyTrap()
	}

	d.broadcastStateChanged()
}

// parsePTZValue parses a PTZ value string.
// Bare numbers are always absolute (including negatives like "-90").
// Relative mode requires an explicit "rel" prefix (e.g. "rel+10", "rel-5").
// Returns the integer value, whether it's relative, and any parse error.
func parsePTZValue(s string) (int, bool, error) {
	if rest, ok := strings.CutPrefix(s, "rel"); ok {
		v, err := strconv.Atoi(rest)
		if err != nil {
			return 0, false, errorfamily.Wrapf(
				err,
				errorfamily.Classify(err),
				"ptz.parse_rel",
				"%s %q",
				parsePTZValueErrStr,
				s,
			)
		}

		return v, true, nil
	}

	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"ptz.parse_abs",
			"%s %q",
			parsePTZValueErrStr,
			s,
		)
	}

	return v, false, nil
}

// minSpeedCmdParts is the minimum word count of `speed <axis> <value>`.
const minSpeedCmdParts = 3

// maxMotorSpeedSanity is a deliberately wide sanity bound for user-supplied
// motor speeds, NOT a hardware limit: the official protocol transmits the
// value verbatim as float32 and the real per-axis limit (reported by
// GetMotorSpeed) is unknown until the hardware session pins it (plan M27).
// The bound only rejects typos and absurd values before they reach the HID
// device; clamp to the real hardware limit here once it is verified.
const maxMotorSpeedSanity = 10_000

// handleSpeedCommand implements `speed <pan|tilt|zoom> <value>` — the HID
// motor-speed surface (TODO #138). Unlike PTZ, this bypasses V4L2 entirely
// and goes through the official V2 motor command family (motor.go).
//
// The value is passed through verbatim; the physical unit is assumed to be
// degrees/second but is not hardware-verified yet — the CLI response and
// web UI therefore avoid claiming a unit.
//
// On success the speed is persisted (TODO #138 wiring) and re-asserted onto
// the motor MCU before every later move of that axis (PTZ, preset
// load/push, center, device re-appear). A value of 0 is sent to the device
// but persists as "no preference" — zero never gates a move.
func (d *Daemon) handleSpeedCommand(ctx context.Context, parts []string) CommandResult {
	if len(parts) < minSpeedCmdParts {
		return errResultMsg(respSpeedUsage)
	}

	axis := pixy.Axis(parts[1])

	motor, ok := pixy.MotorTypeFromAxis(axis)
	if !ok {
		return errResultMsg(respSpeedUsage)
	}

	speed, err := strconv.ParseFloat(parts[2], 32)
	if err != nil || speed < 0 || speed > maxMotorSpeedSanity {
		return errResultMsg(fmt.Sprintf("invalid speed %q (want 0..%d)", parts[2], maxMotorSpeedSanity))
	}

	if err := d.setMotorSpeed(ctx, motor, float32(speed)); err != nil {
		return errResult("speed", err)
	}

	d.mu.Lock()
	d.state.Speeds = d.state.Speeds.Set(axis, float32(speed))
	d.saveStateOrLog("failed to save state")
	d.mu.Unlock()
	d.broadcastStateChanged()

	return okResult(fmt.Sprintf("motor speed set: %s %g", motor, speed))
}

// handleTrackingVariantCommand implements `tracking <none|face|halfbody|fullbody>`
// (TODO #140): the mode-aware tracking layer one level below the binary
// track/idle/privacy switch. The variant persists to state.json so the web
// picker shows the truth after a daemon restart. Whether the hardware
// retains the variant across power cycles — and therefore whether
// reconcile should re-assert it like the camera mode — is a hardware
// verification question (plan M27 / TODO #166).
func (d *Daemon) handleTrackingVariantCommand(ctx context.Context, parts []string) CommandResult {
	if len(parts) < minCmdParts {
		return errResultMsg(respTrackingUsage)
	}

	mode, ok := pixy.ParseTargetTrackMode(parts[1])
	if !ok {
		return errResultMsg(respTrackingUsage)
	}

	if err := d.setTargetTrack(ctx, mode); err != nil {
		return errResult("tracking", err)
	}

	d.mu.Lock()
	d.state.TrackMode = pixy.TrackModePrefFromTarget(mode)
	d.saveStateOrLog("failed to save state")
	d.mu.Unlock()
	d.broadcastStateChanged()

	return okResult("tracking variant: " + mode.String())
}
