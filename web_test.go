//go:build linux

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func newTestWebServer(t *testing.T, daemon *Daemon) *httptest.Server {
	t.Helper()

	webSrv := &webServer{daemon: daemon}
	mux := newWebMux(webSrv)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

func TestWeb_PagesWithoutDevice(t *testing.T) {
	t.Parallel()

	_, server := newOfflineWebServer(t)

	assertPages(t, server.URL, []pageExpectation{
		{
			name: "index is HTML with offline badge", path: "/", status: http.StatusOK,
			contains: []string{"<!doctype html>", "EMEET PIXY", "status-panel", "Offline", "Camera offline"},
		},
		{
			name: "panel fragment", path: "/panel", status: http.StatusOK,
			contains: []string{"status-panel", "Track", "Privacy", "Noise Cancel", "privacy", "gesture"},
			lacks:    []string{"preset-section"},
		},
		{
			name: "snapshot has no frame", path: "/api/snapshot", status: http.StatusServiceUnavailable,
			contains: []string{"no frame available"},
		},
		{
			name: "health is offline", path: "/api/health", status: http.StatusServiceUnavailable,
			contains: []string{`"status":"offline"`, `"version":"dev"`},
		},
		{name: "unknown route", path: "/api/nonexistent", status: http.StatusNotFound},
		{
			name: "status JSON shape", path: "/api/status", status: http.StatusOK,
			contains: []string{`"camera":"privacy"`, `"online":false`, `"controllable":false`, `"inCall":false`, `"version":"dev"`},
			lacks:    []string{`"battery"`},
		},
	})
}

func TestWeb_AutoToggleOff(t *testing.T) {
	t.Parallel()
	daemon, server := newOfflineWebServer(t)

	postPage(t, server.URL+"/api/auto", http.StatusOK)

	if isAuto := readAutoMode(daemon); !isAuto.IsOff() {
		t.Errorf("expected auto=off after toggle, got %q", isAuto)
	}
}

func TestWeb_AutoToggleOn(t *testing.T) {
	t.Parallel()
	daemon := newIntegrationDaemon(t)
	daemon.state.AutoMode = pixy.AutoOff
	server := newTestWebServer(t, daemon)

	postPage(t, server.URL+"/api/auto", http.StatusOK)

	if isAuto := readAutoMode(daemon); isAuto.IsOff() {
		t.Errorf("expected auto!=off after toggle, got %q", isAuto)
	}
}

func TestWeb_AutoToggleRoundTrip(t *testing.T) {
	t.Parallel()
	daemon, server := newOfflineWebServer(t)

	postPage(t, server.URL+"/api/auto", http.StatusOK)

	if !readAutoMode(daemon).IsOff() {
		t.Fatal("first toggle should turn auto off")
	}

	postPage(t, server.URL+"/api/auto", http.StatusOK)

	if readAutoMode(daemon).IsOff() {
		t.Fatal("second toggle should turn auto back on")
	}
}

func TestWeb_GestureToggleEndpoint(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/api/gesture")
}

func TestWeb_GestureToggleReturnsPanel(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)

	body := postPage(t, server.URL+"/api/gesture", http.StatusOK)
	assertContains(t, body, "status-panel", "gesture response is panel fragment")
}

func TestWeb_TrackEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/api/track")
}

func TestWeb_IdleEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/api/idle")
}

func TestWeb_PrivacyEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/api/privacy")
}

func TestWeb_TogglePrivacyEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/api/toggle-privacy")
}

func TestWeb_CenterEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/api/center")
}

func TestWeb_ProbeEndpoint(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)

	body := postPage(t, server.URL+"/api/probe", http.StatusOK)
	assertContains(t, body, "status-panel", "probe returns panel")
}

func TestWeb_IndexContainsCameraButtons(t *testing.T) {
	t.Parallel()

	_, server := newDeviceWebServer(t)
	html := getPage(t, server.URL+"/", http.StatusOK)

	for _, endpoint := range []string{
		`/api/track`,
		`/api/idle`,
		`/api/privacy`,
		`/api/audio/nc`,
		`/api/gesture`,
		`/api/auto`,
		`/api/center`,
		`/api/sync`,
		`/api/probe`,
	} {
		if !strings.Contains(html, endpoint) {
			t.Errorf("index HTML missing endpoint %q", endpoint)
		}
	}

	assertContains(t, html, "data-on:click", "index page")
	assertNotContains(t, html, "hx-post", "index page")

	for _, banned := range []string{`aria-label="ariaLabel"`} {
		assertNotContains(t, html, banned, "index page")
	}
}

func TestWeb_PagesWithDevice(t *testing.T) {
	t.Parallel()

	_, server := newDeviceWebServer(t)

	assertPages(t, server.URL, []pageExpectation{
		{name: "index shows online", path: "/", status: http.StatusOK, contains: []string{"Online"}, lacks: []string{"Offline"}},
		{
			name: "panel is DataStar markup", path: "/panel", status: http.StatusOK,
			contains: []string{`id="status-panel"`},
			lacks:    []string{"hx-trigger=", "hx-get="},
		},
		{name: "health is ok", path: "/api/health", status: http.StatusOK, contains: []string{`"status":"ok"`}},
	})
}

func TestWeb_PanelShowsPresetsWhenOnline(t *testing.T) {
	t.Parallel()

	daemon, server := newDeviceWebServer(t)
	daemon.state.Presets = map[string]pixy.PTZValues{
		"home":    {Pan: 0, Tilt: 0, Zoom: 100},
		"wide":    {Pan: 30, Tilt: -10, Zoom: 120},
		"closeup": {Pan: -20, Tilt: 5, Zoom: 140},
	}

	assertPages(t, server.URL, []pageExpectation{{
		name: "panel lists presets", path: "/panel", status: http.StatusOK,
		contains: []string{
			"preset-section", "preset-chip", "/api/preset/load/home", "/api/preset/delete/wide",
			"preset-name-input", "3/16",
		},
	}})
}

func TestWeb_PresetSaveRejectsInvalidName(t *testing.T) {
	t.Parallel()

	daemon := newDaemonWithDevice(t)
	srv := newTestWebServer(t, daemon)

	longName := strings.Repeat("a", pixy.MaxPresetNameLength+1)

	resp := post(t, srv.URL+"/api/preset/save/"+longName, "application/json", nil)
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusBadRequest)
}

func TestWeb_PresetActionRejectsInvalidName(t *testing.T) {
	t.Parallel()

	daemon := newDaemonWithDevice(t)
	srv := newTestWebServer(t, daemon)

	verbs := map[string]bool{"load": true, "delete": true, "push": true}
	badNames := []string{
		strings.Repeat("a", pixy.MaxPresetNameLength+1),
		"bad%00name", // escaped NUL decodes to a control character inside {name}
	}

	for verb := range verbs {
		for _, name := range badNames {
			resp := post(t, srv.URL+"/api/preset/"+verb+"/"+name, "application/json", nil)
			assertStatusCode(t, resp, http.StatusBadRequest)
			resp.Body.Close()
		}
	}
}

func TestWeb_PresetActionAcceptsValidName(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		testVideoDev,
		testHIDDev,
		withConfig(t.TempDir()),
		withNoopV4L2(),
		withSeededPTZCache(),
	)
	srv := newTestWebServer(t, d)

	for _, verb := range []string{"load", "delete", "push"} {
		resp := post(t, srv.URL+"/api/preset/"+verb+"/testpreset", "application/json", strings.NewReader("{}"))
		assertStatusCode(t, resp, http.StatusOK)
		resp.Body.Close()
	}
}

func TestWeb_PresetSaveLoadDelete(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		testVideoDev,
		testHIDDev,
		withConfig(t.TempDir()),
		withNoopV4L2(),
		withSeededPTZCache(),
	)
	srv := newTestWebServer(t, d)

	// Save
	resp := post(t, srv.URL+"/api/preset/save/testpreset", "application/json", strings.NewReader("{}"))
	resp.Body.Close()
	assertStatusCode(t, resp, http.StatusOK)

	d.mu.RLock()
	_, exists := d.state.Presets["testpreset"]
	d.mu.RUnlock()

	if !exists {
		t.Fatal("preset not saved in daemon state after POST /api/preset/save")
	}

	// Load
	resp = post(t, srv.URL+"/api/preset/load/testpreset", "application/json", strings.NewReader("{}"))
	resp.Body.Close()
	assertStatusCode(t, resp, http.StatusOK)

	// Delete
	resp = post(t, srv.URL+"/api/preset/delete/testpreset", "application/json", strings.NewReader("{}"))
	resp.Body.Close()
	assertStatusCode(t, resp, http.StatusOK)

	d.mu.RLock()
	_, exists = d.state.Presets["testpreset"]
	d.mu.RUnlock()

	if exists {
		t.Error("preset should be deleted from daemon state after POST /api/preset/delete")
	}
}
