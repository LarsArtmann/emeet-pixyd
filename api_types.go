//go:build linux

package main

import "github.com/LarsArtmann/emeet-pixyd/internal/pixy"

// Status is the daemon's state: the body of GET /api/status and the `status`
// member of every action response.
//
// The field names are a stable public interface chosen by status-bar and
// desktop-shell widget authors (Quickshell, DankMaterialShell, or any HTTP
// client): existing fields are never renamed or removed, new ones are only
// added. GET /api/status answers 200 while the daemon runs, even with the
// camera unplugged, so a client tells "daemon down" (connection refused) from
// "camera offline" (`online` false) without parsing error bodies.
type Status struct {
	Camera       pixy.CameraState `json:"camera"       doc:"Desired camera mode (the user's intent). Connectivity is reported separately by online and controllable."         enum:"idle,tracking,privacy"`
	Device       string           `json:"device"       doc:"Video device path of the camera (for example /dev/video0); empty while offline."`
	Model        string           `json:"model"        doc:"Recognized model (PIXY, PIXY 2K, Piko Dual or a fixed-lens EMEET webcam); empty when no EMEET device is present."`
	Online       bool             `json:"online"       doc:"True while the video node exists, i.e. frames are possible."`
	Controllable bool             `json:"controllable" doc:"True while the HID node exists, i.e. vendor commands can be delivered."`
	InCall       bool             `json:"inCall"       doc:"True while another process has the camera open."`
	Auto         pixy.AutoMode    `json:"auto"         doc:"Automatic camera-management strategy."                                                                            enum:"off,full,tracking-only,privacy-only"`
	Audio        pixy.AudioMode   `json:"audio"        doc:"Microphone noise-cancellation mode."                                                                              enum:"nc,live,original"`
	Gesture      bool             `json:"gesture"      doc:"True while hand-gesture control is enabled."`
	// Battery is additive (2026-11-07): the legacy display string. Absent
	// means the device answered no battery query.
	Battery string `json:"battery,omitzero" doc:"Battery readout as the panel shows it (for example \"80% (charging)\"); absent when the device answered no battery query."`
	// BatteryPercent and BatteryCharging are the machine-readable split of
	// Battery, added the same day, so bar widgets can style the charging state
	// without parsing. Absent means the device answered no battery query.
	BatteryPercent  int      `json:"batteryPercent,omitzero"  doc:"Battery charge in percent; absent when the device answered no battery query."                            maximum:"100" minimum:"0"`
	BatteryCharging bool     `json:"batteryCharging,omitzero" doc:"True while the battery is charging; absent when the device answered no battery query."`
	Version         string   `json:"version"                  doc:"Version of the running daemon (\"dev\" for unreleased builds)."`
	Degraded        bool     `json:"degraded"                 doc:"True while an optional capability is unavailable; see reasons."`
	Reasons         []string `json:"reasons,omitempty"        doc:"Why the daemon is degraded, one entry per unavailable capability; absent while everything is available."`
	// UnsupportedHint is additive (ADR 2026-09-28) and absent while nothing
	// is recognized on the bus.
	UnsupportedHint string `json:"unsupportedHint,omitempty" doc:"Why a recognized EMEET device is not controllable (fixed-lens webcam or unknown product ID) and how to opt in; absent while nothing is recognized."`
	// Update is additive and absent while the daemon runs the newest release
	// or before the first check.
	Update *UpdateInfo `json:"update,omitempty" doc:"Newer release found by the daily update check; absent while this is the newest release or before the first check."`
	// Firmware is additive (TODO #383) and absent while no verdict exists:
	// the check is off (EMEET_PIXYD_FIRMWARE_CHECK, default off), the model
	// has no public vendor manifest, or the camera's firmware word is
	// unknown.
	Firmware *FirmwareInfo `json:"firmware,omitempty" doc:"Camera-firmware verdict from the daily vendor manifest check; absent while the check is off or no verdict exists. The daemon never flashes; updates are applied with the EMEET STUDIO app."`
	// TrackMode, Speeds and Presets are additive (2026-12-19): the fields the
	// web panel already showed, now part of the machine contract.
	TrackMode pixy.TrackModePref `json:"trackMode"         doc:"Tracking target in effect: which subject the camera follows while tracking (face until it was set once)." enum:"none,face,halfbody,fullbody"`
	Speeds    *MotorSpeeds       `json:"speeds,omitempty"  doc:"Configured motor speeds; absent while no speed was ever set."`
	Presets   []string           `json:"presets,omitempty" doc:"Names of the saved presets, sorted; absent when none are saved."`
	// CameraReassertPending is additive (TODO #361 / GitHub issue #54): it
	// is true while a camera-mode write is still being retried, so
	// a client knows the desired mode may not be on the hardware yet.
	CameraReassertPending bool `json:"cameraReassertPending,omitzero" doc:"True while a camera-mode write is still being retried (after the device appeared, a video stream started or a call started; the daemon keeps re-asserting the desired mode); absent once the write succeeded."`
}

// MotorSpeeds are the persisted per-axis motor speeds. A speed that is absent
// (0) means "no preference": the firmware default stays in effect for that
// axis and the daemon does not re-send a speed before moves.
type MotorSpeeds struct {
	Pan  float64 `json:"pan,omitzero"  doc:"Speed of the pan motor; absent when none is configured."  maximum:"10000" minimum:"0"`
	Tilt float64 `json:"tilt,omitzero" doc:"Speed of the tilt motor; absent when none is configured." maximum:"10000" minimum:"0"`
	Zoom float64 `json:"zoom,omitzero" doc:"Speed of the zoom motor; absent when none is configured." maximum:"10000" minimum:"0"`
}

// Health is the liveness body of GET /api/health: 200 while the camera is
// online, 503 while it is offline. Clients that must tell a stopped daemon
// from an offline camera read GET /api/status instead.
type Health struct {
	Status   string           `json:"status"            doc:"ok while the video node exists; offline answers 503."                                                    enum:"ok,offline"`
	Camera   pixy.CameraState `json:"camera"            doc:"Desired camera mode (the user's intent)."                                                                enum:"idle,tracking,privacy"`
	Version  string           `json:"version"           doc:"Version of the running daemon (\"dev\" for unreleased builds)."`
	Degraded bool             `json:"degraded"          doc:"True while an optional capability is unavailable; see reasons."`
	Reasons  []string         `json:"reasons,omitempty" doc:"Why the daemon is degraded, one entry per unavailable capability; absent while everything is available."`
	// CameraReassertPending is additive (TODO #361 / GitHub issue #54): it
	// is true while a camera-mode write is still being retried.
	CameraReassertPending bool `json:"cameraReassertPending,omitzero" doc:"True while a camera-mode write is still being retried (after the device appeared, a video stream started or a call started; the daemon keeps re-asserting the desired mode); absent once the write succeeded."`
}

// PTZPosition is a camera position: pan and tilt in degrees, zoom in percent.
type PTZPosition struct {
	Pan  int `json:"pan"  doc:"Horizontal position in degrees; 0 is centered."               maximum:"150" minimum:"-150"`
	Tilt int `json:"tilt" doc:"Vertical position in degrees; positive tilts up, 0 is level." maximum:"90"  minimum:"-90"`
	Zoom int `json:"zoom" doc:"Zoom level in percent; 100 is the wide end."                  maximum:"150" minimum:"100"`
}

// Action is the body of every command: the outcome plus the daemon state
// after the command ran, so a client updates its view from one call.
type Action struct {
	Message string       `json:"message"       doc:"Human-readable outcome, the same text the CLI prints."`
	Status  Status       `json:"status"        doc:"The daemon state after the command."`
	PTZ     *PTZPosition `json:"ptz,omitempty" doc:"Camera position after the move; present only on operations that move the camera."`
}

// Preset is a named, saved camera position.
type Preset struct {
	Name     string      `json:"name"     doc:"The preset's name, unique among the saved presets."`
	Position PTZPosition `json:"position" doc:"The saved camera position."`
}

// PresetList is the body of GET /api/preset.
type PresetList struct {
	Presets []Preset `json:"presets" doc:"The saved presets, sorted by name; an empty list when none are saved."`
	Limit   int      `json:"limit"   doc:"Maximum number of presets the daemon stores."`
}

// MovePan, MoveTilt and MoveZoom are the request bodies of the per-axis
// absolute moves. The property is named after the axis (the shape the web
// panel always posted) and is required, as every plain field is in Huma; the
// ranges are the hardware limits. Its name must match exactly, the way the
// codec binds it: a case variant such as Pan is refused instead of counting
// as the property and decoding to the zero value, which moved the axis to 0.
type MovePan struct {
	Pan int `json:"pan" doc:"Target pan position in degrees; 0 is centered." maximum:"150" minimum:"-150"`
}

type MoveTilt struct {
	Tilt int `json:"tilt" doc:"Target tilt position in degrees; positive tilts up, 0 is level." maximum:"90" minimum:"-90"`
}

type MoveZoom struct {
	Zoom int `json:"zoom" doc:"Target zoom level in percent; 100 is the wide end." maximum:"150" minimum:"100"`
}

// MotorSpeedPan, MotorSpeedTilt and MotorSpeedZoom are the request bodies of
// the per-axis motor-speed writes. The property is named after the slider
// signal the web panel posts (speedPan, speedTilt, speedZoom) and follows the
// same exact-name rule as the moves above: a case variant is refused instead
// of writing the zero value.
type MotorSpeedPan struct {
	SpeedPan float64 `json:"speedPan" doc:"Motor speed for the pan axis. The unit is not hardware-verified; 0 clears the preference." maximum:"10000" minimum:"0"`
}

type MotorSpeedTilt struct {
	SpeedTilt float64 `json:"speedTilt" doc:"Motor speed for the tilt axis. The unit is not hardware-verified; 0 clears the preference." maximum:"10000" minimum:"0"`
}

type MotorSpeedZoom struct {
	SpeedZoom float64 `json:"speedZoom" doc:"Motor speed for the zoom axis. The unit is not hardware-verified; 0 clears the preference." maximum:"10000" minimum:"0"`
}

// bodyInput wraps a request body as an operation input. Huma maps an input
// struct's fields to path, query and header parameters unless one of them is
// named Body: that one is the request body.
type bodyInput[B any] struct {
	Body B
}

// Inputs of the operations addressed by path or query parameters.
type audioModeInput struct {
	Mode pixy.AudioMode `doc:"Noise-cancellation mode to select." enum:"nc,live,original" path:"mode"`
}

type trackingVariantInput struct {
	Variant pixy.TrackModePref `doc:"Tracking target to select." enum:"none,face,halfbody,fullbody" path:"variant"`
}

type autoModeInput struct {
	Mode pixy.AutoMode `doc:"Automatic camera-management strategy to select." enum:"off,full,tracking-only,privacy-only" path:"mode"`
}

type presetNameInput struct {
	Name string `doc:"Name of the preset. 1 to 32 characters without whitespace; path separators and control characters are rejected." maxLength:"32" minLength:"1" path:"name" pattern:"^\\S+$"`
}

type presetPullInput struct {
	DryRun bool `doc:"Sweep the hardware slots and report what would be stored, without storing anything." query:"dryRun"`
}

// Outputs. Huma serializes the Body field and uses Status for the response
// status (zero meaning the operation's default).
type statusOutput struct {
	Body Status
}

type healthOutput struct {
	Status int
	Body   Health
}

type ptzOutput struct {
	Body PTZPosition
}

type presetListOutput struct {
	Body PresetList
}

type actionOutput struct {
	Body Action
}
