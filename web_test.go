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
			name:   "status JSON shape",
			path:   "/api/status",
			status: http.StatusOK,
			contains: []string{
				`"camera":"privacy"`, `"online":false`, `"controllable":false`, `"inCall":false`, `"version":"dev"`,
			},
			lacks: []string{`"battery"`},
		},
	})
}

func TestWeb_AutoToggleOff(t *testing.T) {
	t.Parallel()
	daemon, server := newOfflineWebServer(t)

	postOK(t, server.URL+"/ui/auto")

	if isAuto := readAutoMode(daemon); !isAuto.IsOff() {
		t.Errorf("expected auto=off after toggle, got %q", isAuto)
	}
}

func TestWeb_AutoToggleOn(t *testing.T) {
	t.Parallel()
	daemon := newIntegrationDaemon(t)
	daemon.state.AutoMode = pixy.AutoOff
	server := newTestWebServer(t, daemon)

	postOK(t, server.URL+"/ui/auto")

	if isAuto := readAutoMode(daemon); isAuto.IsOff() {
		t.Errorf("expected auto!=off after toggle, got %q", isAuto)
	}
}

func TestWeb_AutoToggleRoundTrip(t *testing.T) {
	t.Parallel()
	daemon, server := newOfflineWebServer(t)

	postOK(t, server.URL+"/ui/auto")

	if !readAutoMode(daemon).IsOff() {
		t.Fatal("first toggle should turn auto off")
	}

	postOK(t, server.URL+"/ui/auto")

	if readAutoMode(daemon).IsOff() {
		t.Fatal("second toggle should turn auto back on")
	}
}

func TestWeb_GestureToggleEndpoint(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/ui/gesture")
}

func TestWeb_GestureToggleReturnsPanel(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)

	body := postOK(t, server.URL+"/ui/gesture")
	assertContains(t, body, "status-panel", "gesture response is panel fragment")
}

func TestWeb_TrackEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/ui/track")
}

func TestWeb_IdleEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/ui/idle")
}

func TestWeb_PrivacyEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/ui/privacy")
}

func TestWeb_TogglePrivacyEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/ui/toggle-privacy")
}

func TestWeb_CenterEndpointNoDevice(t *testing.T) {
	t.Parallel()
	testWebEndpointReturnsOK(t, "/ui/center")
}

func TestWeb_ProbeEndpoint(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)

	body := postOK(t, server.URL+"/ui/probe")
	assertContains(t, body, "status-panel", "probe returns panel")
}

func TestWeb_IndexContainsCameraButtons(t *testing.T) {
	t.Parallel()

	_, server := newDeviceWebServer(t)
	html := getPage(t, server.URL+"/", http.StatusOK)

	for _, endpoint := range []string{
		`/ui/track`,
		`/ui/idle`,
		`/ui/privacy`,
		`/ui/audio/nc`,
		`/ui/gesture`,
		`/ui/auto`,
		`/ui/center`,
		`/ui/sync`,
		`/ui/probe`,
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
		{
			name: "index shows online", path: "/", status: http.StatusOK,
			contains: []string{"Online"},
			lacks:    []string{"Offline"},
		},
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
			"preset-section", "preset-chip", "/ui/preset/load/home", "/ui/preset/delete/wide",
			"preset-name-input", "3/16",
		},
	}})
}

func TestWeb_PresetRejectsInvalidName(t *testing.T) {
	t.Parallel()

	daemon := newDaemonWithDevice(t)
	srv := newTestWebServer(t, daemon)

	longName := strings.Repeat("a", pixy.MaxPresetNameLength+1)

	tests := []struct {
		name       string
		verb       string
		preset     string
		wantStatus int
	}{
		{name: "save rejects over max length name", verb: "save", preset: longName, wantStatus: http.StatusBadRequest},
		{name: "load rejects over max length name", verb: "load", preset: longName, wantStatus: http.StatusBadRequest},
		{
			name:       "delete rejects over max length name",
			verb:       "delete",
			preset:     longName,
			wantStatus: http.StatusBadRequest,
		},
		{name: "push rejects over max length name", verb: "push", preset: longName, wantStatus: http.StatusBadRequest},
		{name: "load rejects escaped NUL name", verb: "load", preset: "bad%00name", wantStatus: http.StatusBadRequest},
		{
			name:       "delete rejects escaped NUL name",
			verb:       "delete",
			preset:     "bad%00name",
			wantStatus: http.StatusBadRequest,
		},
		{name: "push rejects escaped NUL name", verb: "push", preset: "bad%00name", wantStatus: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			resp := post(t, srv.URL+"/ui/preset/"+tc.verb+"/"+tc.preset, "application/json", nil)
			defer resp.Body.Close()

			assertStatusCode(t, resp, tc.wantStatus)
		})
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
		resp := post(t, srv.URL+"/ui/preset/"+verb+"/testpreset", "application/json", strings.NewReader("{}"))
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
	resp := post(t, srv.URL+"/ui/preset/save/testpreset", "application/json", strings.NewReader("{}"))
	resp.Body.Close()
	assertStatusCode(t, resp, http.StatusOK)

	d.mu.RLock()
	_, exists := d.state.Presets["testpreset"]
	d.mu.RUnlock()

	if !exists {
		t.Fatal("preset not saved in daemon state after POST /ui/preset/save")
	}

	// Load
	resp = post(t, srv.URL+"/ui/preset/load/testpreset", "application/json", strings.NewReader("{}"))
	resp.Body.Close()
	assertStatusCode(t, resp, http.StatusOK)

	// Delete
	resp = post(t, srv.URL+"/ui/preset/delete/testpreset", "application/json", strings.NewReader("{}"))
	resp.Body.Close()
	assertStatusCode(t, resp, http.StatusOK)

	d.mu.RLock()
	_, exists = d.state.Presets["testpreset"]
	d.mu.RUnlock()

	if exists {
		t.Error("preset should be deleted from daemon state after POST /ui/preset/delete")
	}
}

func TestWeb_PTZEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path   string
		body   string
		status int
	}{
		{"/ui/ptz/", "", http.StatusBadRequest},
		{"/ui/ptz/pan", "", http.StatusBadRequest},
		{"/ui/ptz/pan", `{"pan":10}`, http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			testPTZEndpoint(t, tc.path, tc.body, tc.status)
		})
	}
}

func TestWeb_StreamNoDevice(t *testing.T) {
	t.Parallel()
	testGETEndpoint503(t, "/api/stream")
}

func TestWeb_POSTEndpointsRejectGET(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)
	endpoints := []string{
		"/ui/track",

		"/ui/idle",

		"/ui/privacy",

		"/ui/toggle-privacy",

		"/ui/audio/nc",

		"/ui/gesture",

		"/ui/auto",

		"/ui/center",

		"/ui/sync",

		"/ui/probe",
	}
	assertEndpointsReturnNonOK(t, server.URL, "GET", endpoints)
}

func TestWeb_GETEndpointsRejectPOST(t *testing.T) {
	t.Parallel()
	_, server := newOfflineWebServer(t)
	endpoints := []string{"/", "/panel", "/api/snapshot", "/api/stream", "/api/status"}
	assertEndpointsReturnNonOK(t, server.URL, "POST", endpoints)
}
