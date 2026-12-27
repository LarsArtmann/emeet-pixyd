//go:build linux

package main

import (
	"strconv"
	"strings"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// formatSpeed renders a persisted motor speed for HTML attributes: shortest
// exact form, no trailing zeros (templ renders it into data-signals and
// value attributes).
func formatSpeed(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}

type webStatus struct {
	pixy.PTZValues

	Camera       pixy.CameraState
	Audio        pixy.AudioMode
	Gesture      bool
	InCall       bool
	Auto         pixy.AutoMode
	Online       bool
	Controllable bool
	Device       string
	Model        string
	Error        string
	LastSynced   string
	// LastSyncedAt is the raw snapshot sync time behind LastSynced (TODO #363
	// / issue #56): the footer renders it as a data-timestamp Unix-seconds
	// attribute so client-side relative time can refresh the label. json:"-"
	// keeps it out of any JSON boundary; the display string stays the
	// server-rendered fallback.
	LastSyncedAt time.Time `json:"-"`
	Toast        string
	ToastType    toastType
	Version      string
	PresetNames  []string
	Battery      string // "" when the device does not answer battery queries
	// BatteryPercent/BatteryCharging are the machine-readable split of the
	// legacy display string, carried additive into /api/status (zero values
	// omit at the JSON boundary). Populated from the same powerStatus read.
	BatteryPercent  int
	BatteryCharging bool
	TrackMode       string // active tracking variant (none/face/halfbody/fullbody)
	Speeds          pixy.SpeedValues
	// UnsupportedHint explains a recognized-but-unsupported EMEET device
	// ("" = nothing to show). Long-form text; space-constrained surfaces
	// render unsupportedHintShort of it.
	UnsupportedHint string

	// CameraReassertPending is true while a device-appear camera write is
	// still being retried (TODO #361 / issue #54); carried additive from the
	// status snapshot into /api/status and /api/health.
	CameraReassertPending bool

	// Update is the newer upstream release observed by the update checker
	// (nil = none known). The footer renders a small notice linking to it.
	Update *UpdateInfo

	// Firmware is the camera-firmware verdict observed by the firmware
	// checker (nil = no verdict; see firmware.go). The status panel renders
	// its notice line only while an update is available.
	Firmware *FirmwareInfo

	Degraded        bool     // daemon-level degradation (dead listener, accept ceiling)
	DegradedReasons []string // stable reason keys (see degraded.go)
}

// toastType is a branded type for toast notification kinds (success, info, error).
type toastType string

const (
	toastTypeSuccess toastType = "success"
	toastTypeInfo    toastType = "info"
	toastTypeError   toastType = "error"
)

// unsupportedHintShort reduces the long-form CLI/log hint to a one-line
// label for space-constrained surfaces (web panel, Waybar tooltip): the
// clause before the first colon carries device + verdict ("EMEET C960
// (USB product ID 0x003f) is recognized but not controllable"); the full
// why-and-how text stays available in the panel tooltip and the CLI/log.
func unsupportedHintShort(hint string) string {
	if short, _, found := strings.Cut(hint, ":"); found {
		return short
	}

	return hint
}
