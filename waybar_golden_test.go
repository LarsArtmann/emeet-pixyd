//go:build linux

package main

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// withoutPosition keeps the position belief empty so the goldens stay
// hermetic: without the stub, reportedPTZ would run v4l2-ctl against a
// camera node and the tests would depend on attached hardware.
func withoutPosition(d *Daemon) {
	withFailingParsePTZ()(d)
}

func TestWaybarGoldenJSON(t *testing.T) {
	t.Parallel()

	trackingText := "\uf030 CAM"
	privacyText := "\uf011 OFF"
	idleText := "\uf03d IDLE"
	offlineText := "\uf00d ---"

	tests := []struct {
		name     string
		camera   pixy.DesiredCameraMode
		inCall   bool
		expected waybarJSON
	}{
		{
			name: "tracking_not_in_call", camera: pixy.DesiredTracking, inCall: false,
			expected: waybarJSON{
				Text: trackingText, Tooltip: "EMEET PIXY: tracking\nAudio: nc\nAuto: full",
				Class: "custom-camera tracking", Auto: "full",
			},
		},
		{
			name: "tracking_in_call", camera: pixy.DesiredTracking, inCall: true,
			expected: waybarJSON{
				Text:    trackingText,
				Tooltip: "EMEET PIXY: tracking\nAudio: nc\nAuto: full\nIn call: yes",
				Class:   "custom-camera tracking in-call", Auto: "full",
			},
		},
		{
			name: "privacy_not_in_call", camera: pixy.DesiredPrivacy, inCall: false,
			expected: waybarJSON{
				Text: privacyText, Tooltip: "EMEET PIXY: privacy\nAudio: nc\nAuto: full",
				Class: "custom-camera privacy", Auto: "full",
			},
		},
		{
			name: "privacy_in_call", camera: pixy.DesiredPrivacy, inCall: true,
			expected: waybarJSON{
				Text:    privacyText,
				Tooltip: "EMEET PIXY: privacy\nAudio: nc\nAuto: full\nIn call: yes",
				Class:   "custom-camera privacy in-call", Auto: "full",
			},
		},
		{
			name: "idle_not_in_call", camera: pixy.DesiredIdle, inCall: false,
			expected: waybarJSON{
				Text: idleText, Tooltip: "EMEET PIXY: idle\nAudio: nc\nAuto: full",
				Class: "custom-camera idle", Auto: "full",
			},
		},
		{
			name: "idle_in_call", camera: pixy.DesiredIdle, inCall: true,
			expected: waybarJSON{
				Text:    idleText,
				Tooltip: "EMEET PIXY: idle\nAudio: nc\nAuto: full\nIn call: yes",
				Class:   "custom-camera idle in-call", Auto: "full",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := testDaemonWithState(t, tc.camera, tc.inCall)
			withoutPosition(d)

			output := d.waybarOutput(t.Context())

			expectedJSON, err := json.Marshal(tc.expected)
			if err != nil {
				t.Fatalf("marshal expected: %v", err)
			}

			if output != string(expectedJSON) {
				t.Errorf("golden JSON mismatch:\nwant: %s\ngot:  %s", expectedJSON, output)
			}
		})
	}

	// Offline DISPLAY is a connectivity observation, not an intent value:
	// these goldens pin the collapse branch (no video node), which is how
	// the bar actually renders an unplugged camera. The intent passed to
	// the daemon is the default and must not leak into the output.
	for _, tc := range []struct {
		name     string
		inCall   bool
		expected waybarJSON
	}{
		{
			name:   "offline_not_in_call",
			inCall: false,
			expected: waybarJSON{
				Text: offlineText, Tooltip: "EMEET PIXY: offline\nAudio: nc\nAuto: full",
				Class: "custom-camera offline", Auto: "full",
			},
		},
		{
			name:   "offline_in_call",
			inCall: true,
			expected: waybarJSON{
				Text:    offlineText,
				Tooltip: "EMEET PIXY: offline\nAudio: nc\nAuto: full\nIn call: yes",
				Class:   "custom-camera offline in-call", Auto: "full",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := newTestDaemon(t, pixy.DesiredPrivacy, "", "", withInCall(tc.inCall))
			withoutPosition(d)

			output := d.waybarOutput(t.Context())

			expectedJSON, err := json.Marshal(tc.expected)
			if err != nil {
				t.Fatalf("marshal expected: %v", err)
			}

			if output != string(expectedJSON) {
				t.Errorf("golden JSON mismatch:\nwant: %s\ngot:  %s", expectedJSON, output)
			}
		})
	}
}

func TestWaybarModelInTooltipAndJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		model         pixy.Model
		wantTooltip   string
		wantModelJSON string
	}{
		{
			name:          "original_pixy",
			model:         pixy.ModelOriginal,
			wantTooltip:   "EMEET PIXY (PIXY): ",
			wantModelJSON: "PIXY",
		},
		{
			name:          "pixy_2k",
			model:         pixy.Model2K,
			wantTooltip:   "EMEET PIXY (PIXY 2K): ",
			wantModelJSON: "PIXY 2K",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := testDaemonWithState(t, pixy.DesiredTracking, false)
			d.model = tc.model

			var out waybarJSON

			if err := json.Unmarshal([]byte(d.waybarOutput(t.Context())), &out); err != nil {
				t.Fatalf("unmarshal waybar JSON: %v", err)
			}

			if !strings.Contains(out.Tooltip, tc.wantTooltip) {
				t.Errorf("tooltip = %q, want containing %q", out.Tooltip, tc.wantTooltip)
			}

			if out.Model != tc.wantModelJSON {
				t.Errorf("model field = %q, want %q", out.Model, tc.wantModelJSON)
			}
		})
	}
}

func TestWaybarModelOmittedWhenUnknown(t *testing.T) {
	t.Parallel()

	d := testDaemonWithState(t, pixy.DesiredIdle, false)

	out := decodeWaybar(t, d)

	if _, present := out["model"]; present {
		t.Errorf("model field present for unknown model, want omitted: %v", out["model"])
	}
}

// TestWaybarBatteryClass pins the charging/discharging class tag (TODO #139
// remainder): a battery reading appends the ChargeSta-derived state class so
// user CSS can style it; no reading leaves the class untouched.
func TestWaybarBatteryClass(t *testing.T) {
	t.Parallel()

	d, sim := newSimulatorDaemon(t, pixy.DesiredTracking)

	var out waybarJSON

	if err := json.Unmarshal([]byte(d.waybarOutput(t.Context())), &out); err != nil {
		t.Fatalf("unmarshal waybar JSON: %v", err)
	}

	if !strings.Contains(out.Class, "discharging") || out.Battery != "87% (discharging)" {
		t.Errorf("discharging output = class %q battery %q, want discharging class + 87%%", out.Class, out.Battery)
	}

	sim.state.mu.Lock()
	sim.state.chargeSta = 2 // the second official charging value must tag identically
	sim.state.mu.Unlock()

	d.powerCache.Invalidate()

	out = waybarJSON{}
	if err := json.Unmarshal([]byte(d.waybarOutput(t.Context())), &out); err != nil {
		t.Fatalf("unmarshal waybar JSON: %v", err)
	}

	if !strings.Contains(out.Class, "charging") {
		t.Errorf("charging output class = %q, want charging tag", out.Class)
	}

	if strings.Contains(out.Class, "discharging") {
		t.Errorf("charging output class = %q, must not also tag discharging", out.Class)
	}
}

// TestWaybarGoldenJSON_Degraded pins the TODO #270 additive Waybar shape:
// degraded adds the boolean flag, a class tag, and one tooltip line per
// degraded dependency, reasons sorted like the /api reasons array. The
// healthy goldens above prove the healthy output stays byte-identical.
func TestWaybarGoldenJSON_Degraded(t *testing.T) {
	t.Parallel()

	d := testDaemonWithState(t, pixy.DesiredTracking, false)
	withoutPosition(d)
	d.markDegraded(ExternalDepReason(v4l2ctl))
	d.markDegraded(degradedSocketAccept)

	output := d.waybarOutput(t.Context())

	expected := waybarJSON{
		Text: "\uf030 CAM",
		Tooltip: "EMEET PIXY: tracking\nAudio: nc\nAuto: full\n" +
			"Degraded: extdep:v4l2-ctl (install v4l2-ctl, then restart the daemon)\n" +
			"Degraded: socket-accept (restart fixes it)",
		Class:    "custom-camera tracking degraded",
		Degraded: true,
		Auto:     "full",
	}

	expectedJSON, err := json.Marshal(expected)
	if err != nil {
		t.Fatalf("marshal expected: %v", err)
	}

	if output != string(expectedJSON) {
		t.Errorf("golden JSON mismatch:\nwant: %s\ngot:  %s", expectedJSON, output)
	}
}

// TestWaybarDegradedFlagOnlyWhenDegraded pins the flag omission while
// healthy and the class tag while degraded.
func TestWaybarDegradedFlagOnlyWhenDegraded(t *testing.T) {
	t.Parallel()

	healthy := decodeWaybar(t, testDaemonWithState(t, pixy.DesiredTracking, false))
	if _, present := healthy["degraded"]; present {
		t.Errorf("healthy waybar JSON must omit degraded, got: %v", healthy["degraded"])
	}

	degradedDaemon := testDaemonWithState(t, pixy.DesiredTracking, false)
	degradedDaemon.markDegraded(degradedWebServer)

	degraded := decodeWaybar(t, degradedDaemon)

	if flag, ok := degraded["degraded"].(bool); !ok || !flag {
		t.Errorf("degraded waybar JSON must carry degraded=true, got: %v", degraded["degraded"])
	}

	class, ok := degraded["class"].(string)
	if !ok || !strings.Contains(class, " degraded") {
		t.Errorf("degraded waybar class must carry the degraded tag, got: %v", degraded["class"])
	}
}

// TestWaybarAutoFieldPresent pins the TODO #333 auto key: the stored
// auto-management mode rides along as its string value.
func TestWaybarAutoFieldPresent(t *testing.T) {
	t.Parallel()

	d := testDaemonWithState(t, pixy.DesiredTracking, false)
	withoutPosition(d)

	out := decodeWaybar(t, d)

	auto, ok := out["auto"].(string)
	if !ok || auto != string(pixy.AutoFull) {
		t.Errorf("auto field = %v, want %q", out["auto"], pixy.AutoFull)
	}
}

// TestWaybarPanTiltPresentWhenKnown pins the TODO #333 position keys while
// the daemon has a position belief, including a legitimate pan/tilt of 0:
// known means the values are printed even when they are zero.
func TestWaybarPanTiltPresentWhenKnown(t *testing.T) {
	t.Parallel()

	d := testDaemonWithState(t, pixy.DesiredTracking, false)
	d.ptzCache.Set(pixy.PTZValues{Pan: 12, Tilt: -7, Zoom: pixy.ZoomDefault}, ptzCacheTTL)

	out := decodeWaybar(t, d)

	pan, ok := out["pan"].(float64)
	if !ok || int(pan) != 12 {
		t.Errorf("pan field = %v, want 12", out["pan"])
	}

	tposition, ok := out["tilt"].(float64)
	if !ok || int(tposition) != -7 {
		t.Errorf("tilt field = %v, want -7", out["tilt"])
	}

	zeroPosition := testDaemonWithState(t, pixy.DesiredTracking, false)
	zeroPosition.ptzCache.Set(pixy.PTZValues{Pan: 0, Tilt: 0, Zoom: pixy.ZoomDefault}, ptzCacheTTL)

	zeroOut := decodeWaybar(t, zeroPosition)

	if zero, ok := zeroOut["pan"].(float64); !ok || zero != 0 {
		t.Errorf("pan field = %v, want 0 (known zero is printed, not omitted)", zeroOut["pan"])
	}
}

// TestWaybarPanTiltAbsentWhenUnknown pins the TODO #333 refusal rule: with
// no position belief the daemon omits pan and tilt instead of guessing 0.
func TestWaybarPanTiltAbsentWhenUnknown(t *testing.T) {
	t.Parallel()

	d := testDaemonWithState(t, pixy.DesiredTracking, false)
	withoutPosition(d)

	out := decodeWaybar(t, d)

	for _, key := range []string{"pan", "tilt"} {
		if _, present := out[key]; present {
			t.Errorf("%s field present without a position belief, want omitted: %v", key, out[key])
		}
	}
}

// TestWaybarUpdateField pins the TODO #354 additive update object: present
// with exactly the version and url keys while the update checker knows a
// newer release, omitted entirely otherwise (same rule as the tooltip line).
func TestWaybarUpdateField(t *testing.T) {
	t.Parallel()

	withUpdate := testDaemonWithState(t, pixy.DesiredTracking, false)
	withoutPosition(withUpdate)
	withUpdate.updates.set(&UpdateInfo{
		Version: "v0.9.0",
		URL:     "https://github.com/LarsArtmann/emeet-pixyd/releases/tag/v0.9.0",
	})

	updateOut := decodeWaybar(t, withUpdate)

	updateObj, ok := updateOut["update"].(map[string]any)
	if !ok {
		t.Fatalf("update field = %v, want an object", updateOut["update"])
	}

	if version, ok := updateObj["version"].(string); !ok || version != "v0.9.0" {
		t.Errorf("update.version = %v, want %q", updateObj["version"], "v0.9.0")
	}

	wantURL := "https://github.com/LarsArtmann/emeet-pixyd/releases/tag/v0.9.0"
	if url, ok := updateObj["url"].(string); !ok || url != wantURL {
		t.Errorf("update.url = %v, want %q", updateObj["url"], wantURL)
	}

	if len(updateObj) != 2 {
		t.Errorf("update object carries %d keys (%v), want exactly version and url", len(updateObj), updateObj)
	}

	withoutUpdate := testDaemonWithState(t, pixy.DesiredTracking, false)
	withoutPosition(withoutUpdate)

	noUpdateOut := decodeWaybar(t, withoutUpdate)

	if _, present := noUpdateOut["update"]; present {
		t.Errorf("update field present without a known release, want omitted: %v", noUpdateOut["update"])
	}
}
