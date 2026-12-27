//go:build linux

package main

import (
	"encoding/json/v2"
	"net/http"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func decodeStatusResponse(t *testing.T, resp *http.Response) Status {
	t.Helper()

	var got Status

	if err := json.Unmarshal([]byte(getBody(t, resp)), &got); err != nil {
		t.Fatalf("decode /api/status: %v", err)
	}

	return got
}

func getWebStatus(t *testing.T, url string) Status {
	t.Helper()

	resp := get(t, url)
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusOK)

	return decodeStatusResponse(t, resp)
}

// TestWeb_StatusEndpointOffline pins the widget contract while the camera is
// unplugged: the endpoint must stay 200 (so a bar widget can tell "daemon
// down" from "camera offline") and report online=false.
func TestWeb_StatusEndpointOffline(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)

	got := getWebStatus(t, server.URL+"/api/status")

	if got.Online {
		t.Errorf("Online = true, want false for a daemon without a device")
	}

	if got.Camera != pixy.StatePrivacy {
		t.Errorf("Camera = %q, want %q", got.Camera, pixy.StatePrivacy)
	}

	if got.Device != "" {
		t.Errorf("Device = %q, want empty when offline", got.Device)
	}

	if got.Version != buildVersion {
		t.Errorf("Version = %q, want %q", got.Version, buildVersion)
	}

	if got.Auto != pixy.AutoFull {
		t.Errorf("Auto = %q, want %q", got.Auto, pixy.AutoFull)
	}

	if got.Audio != pixy.AudioNC {
		t.Errorf("Audio = %q, want %q", got.Audio, pixy.AudioNC)
	}
}

// TestWeb_StatusEndpointOnline pins the same contract with a device present:
// online=true and the device path echoed back for widget tooltips.

func TestWeb_StatusEndpointOnline(t *testing.T) {
	t.Parallel()
	_, server := newDeviceWebServer(t)

	got := getWebStatus(t, server.URL+"/api/status")

	if !got.Online {
		t.Errorf("Online = false, want true with a device present")
	}

	if got.Device != testVideoDev {
		t.Errorf("Device = %q, want %q", got.Device, testVideoDev)
	}
}

// TestWeb_StatusEndpointJSONShape guards the field names widget authors depend
// on. The battery key is omitted (not null) when the device does not answer
// battery queries.
func TestWeb_StatusEndpointJSONShape(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)

	body := getPage(t, server.URL+"/api/status", http.StatusOK)

	for _, want := range []string{
		`"camera":"privacy"`,
		`"online":false`,
		`"controllable":false`,
		`"inCall":false`,
		`"version":"dev"`,
	} {
		assertContains(t, body, want, "status JSON shape")
	}

	assertNotContains(t, body, `"battery"`, "battery omitted when unavailable")
}

func TestWeb_WebStatusOfflineNoDevice(t *testing.T) {
	t.Parallel()
	daemon := newIntegrationDaemon(t)
	webSrv := &webServer{daemon: daemon}
	status := webSrv.getWebStatus(t.Context())
	assertWebStatus(t, status)
}

func TestWeb_WebStatusOnlineWithDevice(t *testing.T) {
	t.Parallel()
	daemon := newDaemonWithDevice(t)
	daemon.state.Camera = pixy.DesiredTracking
	daemon.state.Audio = pixy.AudioLive
	daemon.state.Gesture = true
	daemon.state.InCall = true
	webSrv := &webServer{daemon: daemon}
	status := webSrv.getWebStatus(t.Context())

	assertWebStatusField(t, status, webStatusCheck{
		Camera: ptr(pixy.StateTracking),

		Audio: ptr(pixy.AudioLive),

		Gesture: new(true),

		Auto: ptr(pixy.AutoFull),

		InCall: new(true),

		Online: new(true),

		Device: new(testVideoDev),

		Zoom: new(100),
	})
}

func TestWeb_WebStatusAllCameraStates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		camera pixy.DesiredCameraMode
	}{
		{pixy.DesiredTracking},

		{pixy.DesiredPrivacy},

		{pixy.DesiredIdle},
	}
	for _, tc := range tests {
		t.Run(string(tc.camera), func(t *testing.T) {
			t.Parallel()
			daemon := newIntegrationDaemon(t)

			daemon.videoDev = testVideoDev

			daemon.state.Camera = tc.camera

			webSrv := &webServer{daemon: daemon}

			status := webSrv.getWebStatus(t.Context())

			if status.Camera != tc.camera.CameraState() {
				t.Errorf("expected camera=%s, got %s", tc.camera, status.Camera)
			}
		})
	}
}

func TestWeb_WebStatusAllAudioModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		audio pixy.AudioMode
	}{
		{pixy.AudioNC},

		{pixy.AudioLive},

		{pixy.AudioOriginal},
	}
	for _, tc := range tests {
		t.Run(string(tc.audio), func(t *testing.T) {
			t.Parallel()
			daemon := newIntegrationDaemon(t)

			daemon.state.Audio = tc.audio

			webSrv := &webServer{daemon: daemon}

			status := webSrv.getWebStatus(t.Context())

			if status.Audio != tc.audio {
				t.Errorf("expected audio=%s, got %s", tc.audio, status.Audio)
			}
		})
	}
}
