//go:build linux

package main

import (
	"context"
	"encoding/json/v2"
	"strings"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

type waybarJSON struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
	Model   string `json:"model,omitzero"`
	Battery string `json:"battery,omitzero"`
	// UnsupportedHint is additive (ADR 2026-09-28): absent when no
	// unsupported EMEET device was recognized, so existing consumers keep
	// parsing unchanged.
	UnsupportedHint string `json:"unsupportedHint,omitzero"`

	// CameraReassertPending is additive (TODO #361 / GitHub issue #54):
	// absent while no camera write is being retried, so existing consumers
	// keep parsing unchanged.
	CameraReassertPending bool `json:"cameraReassertPending,omitzero"`

	// Degraded is additive (TODO #270): absent while the daemon runs
	// healthy, so existing consumers keep parsing unchanged.
	Degraded bool `json:"degraded,omitzero"`

	// Auto is additive (TODO #333): the auto-management mode as the stored
	// string (off, full, tracking-only, privacy-only).
	Auto string `json:"auto,omitzero"`

	// Update is additive (TODO #354): the newer upstream release known to
	// the update checker, absent while this is the newest release or
	// before the first check (same shape as /api/status `update`).
	Update *UpdateInfo `json:"update,omitzero"`

	// Pan and Tilt are additive (TODO #333): the position the daemon can
	// vouch for, in degrees. Nil while it has none: a guessed 0 is never
	// printed, unknown means omitted.
	Pan  *int `json:"pan,omitzero"`
	Tilt *int `json:"tilt,omitzero"`
}

const tooltipInitSize = 64

type waybarCameraInfo struct {
	icon  string
	class string
	text  string
}

//nolint:gochecknoglobals
var waybarCameraStates = map[pixy.CameraState]waybarCameraInfo{
	pixy.StateTracking: {icon: "\uf030", class: string(pixy.StateTracking), text: "CAM"},
	pixy.StatePrivacy:  {icon: "\uf011", class: string(pixy.StatePrivacy), text: "OFF"},
	pixy.StateIdle:     {icon: "\uf03d", class: string(pixy.StateIdle), text: "IDLE"},
	pixy.StateOffline:  {icon: "\uf00d", class: string(pixy.StateOffline), text: "---"},
}

func (d *Daemon) waybarOutput(ctx context.Context) string {
	s := d.snapshot()

	// The bar is a human surface: collapse to offline when no video node is
	// present (pixy.DisplayCameraState — the single source of the rule).
	// The machine surface (/api/status) keeps camera=intent + online=false.
	camera := pixy.DisplayCameraState(s.Online, s.Camera)

	info := waybarCameraStates[camera]
	class := waybarClass(s, camera)

	// Battery line (TODO #139) appears only when the device answers the
	// official HID battery queries; waybar output stays stable otherwise.
	// A reading additionally tags the class with charging/discharging so
	// user CSS can style the two states (ChargeSta semantics: {1,2}=charging).
	battery := ""

	reading, ok := d.powerStatus(ctx)

	if ok {
		battery = reading.String()

		stateClass := "discharging"
		if reading.Charging {
			stateClass = "charging"
		}

		class += " " + stateClass
	}

	// Position belief (TODO #333): the same reported position the /api PTZ
	// operations build on, omitted while the daemon has none.
	pan, tilt := d.waybarPosition(ctx, s.Device)

	out := waybarJSON{
		Text:    info.icon + " " + info.text,
		Tooltip: waybarTooltip(s, camera, battery),
		Class:   "custom-camera " + class,
		Model:   string(s.Model),
		Battery: battery,

		UnsupportedHint: s.UnsupportedHint,

		CameraReassertPending: s.CameraReassertPending,

		Degraded: len(s.DegradedReasons) > 0,

		Auto:   string(s.Auto),
		Update: s.Update,
		Pan:    pan,
		Tilt:   tilt,
	}

	data, err := json.Marshal(out)
	if err != nil {
		return `{"text":"?","tooltip":"json marshal error","class":"custom-camera offline"}`
	}

	return string(data)
}

// waybarClass is the module's CSS class: the camera state plus one suffix
// per condition a user style may target.
func waybarClass(s statusSnapshot, camera pixy.CameraState) string {
	class := waybarCameraStates[camera].class

	if s.InCall {
		class += " in-call"
	}

	// Pending re-assert (TODO #361 / GitHub issue #54): tag the class so
	// user CSS can style the window in which the desired camera mode may
	// not be on the hardware yet.
	if s.CameraReassertPending {
		class += " reassert-pending"
	}

	// Degraded daemon (TODO #270): tag the class so user CSS can style a
	// bar whose daemon misses optional capabilities (the same conditional
	// suffix slot as " in-call" and " reassert-pending").
	if len(s.DegradedReasons) > 0 {
		class += " degraded"
	}

	return class
}

// waybarTooltip is the multi-line summary the bar shows on hover.
func waybarTooltip(s statusSnapshot, camera pixy.CameraState, battery string) string {
	var tooltip strings.Builder
	tooltip.Grow(tooltipInitSize)
	tooltip.WriteString("EMEET PIXY")

	if s.Model != "" {
		tooltip.WriteString(" (")
		tooltip.WriteString(string(s.Model))
		tooltip.WriteString(")")
	}

	tooltip.WriteString(": ")
	tooltip.WriteString(string(camera))
	tooltip.WriteString("\nAudio: ")
	tooltip.WriteString(string(s.Audio))
	tooltip.WriteString("\nAuto: ")
	tooltip.WriteString(s.Auto.String())

	if s.InCall {
		tooltip.WriteString("\nIn call: yes")
	}

	// Pending camera write (TODO #361 / GitHub issue #54): one short line
	// while a device-appear camera write is still being retried, so the
	// tooltip explains why the state may not match the mode just clicked.
	if s.CameraReassertPending {
		tooltip.WriteString("\nCamera write pending")
	}

	// Unsupported-device hint (ADR 2026-09-28): one short line in the
	// tooltip so a C960 owner immediately sees WHY the camera shows offline.
	if s.UnsupportedHint != "" {
		tooltip.WriteString("\nUnsupported: ")
		tooltip.WriteString(unsupportedHintShort(s.UnsupportedHint))
	}

	// Update notice: one short line while a newer upstream release is known.
	if s.Update != nil {
		tooltip.WriteString("\nUpdate available: ")
		tooltip.WriteString(s.Update.Version)
	}

	// Degraded daemon (TODO #270): one line per degraded dependency so the
	// tooltip explains which optional capability is missing; wording mirrors
	// the web banner's fix hint.
	for _, reason := range s.DegradedReasons {
		tooltip.WriteString("\nDegraded: ")
		tooltip.WriteString(reason)
		tooltip.WriteString(" (")
		tooltip.WriteString(degradedFixHint(reason))
		tooltip.WriteString(")")
	}

	if battery != "" {
		tooltip.WriteString("\nBattery: ")
		tooltip.WriteString(battery)
	}

	return tooltip.String()
}

// waybarPosition returns the pan and tilt the daemon can vouch for, in
// degrees. Both are nil while it has no position belief: a guessed 0 is never
// printed, unknown means omitted.
func (d *Daemon) waybarPosition(ctx context.Context, videoDev string) (*int, *int) {
	position, known := d.reportedPTZ(ctx, videoDev)
	if !known {
		return nil, nil
	}

	return &position.Pan, &position.Tilt
}
