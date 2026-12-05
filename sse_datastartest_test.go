//go:build linux

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/datastartest"
)

const datastarTestTimeout = 3 * time.Second

// TestDatastarTest_PanelPatchTargetsStatusPanel verifies the streamed patch
// triggered by a state-change broadcast morphs the #status-panel element.
func TestDatastarTest_PanelPatchTargetsStatusPanel(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := newTestWebServer(t, d)

	ctx, cancel := context.WithTimeout(t.Context(), datastarTestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /api/events: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	// Drain the initial on-connect patch so the handler is subscribed to the
	// broadcaster before the state change is triggered.
	datastartest.MustReadNEvents(t, resp.Body, 1)

	d.broadcastStateChanged()

	events := datastartest.MustReadNEvents(t, resp.Body, 1)
	datastartest.RequireEventCount(t, events, 1)

	patch := events[0]
	datastartest.RequireEventType(t, patch, "datastar-patch-elements")
	// PatchElementTempl sends no selector dataline (empty = the client merges
	// by the root element's id) and the default "outer" mode, which DataStar
	// implements as an idiomorph morph of #status-panel.
	datastartest.RequireElementsContains(t, patch, "", "outer", `<div id="status-panel"`)
}

// TestDatastarTest_SignalPatch verifies the PTZ endpoint answers a successful
// slider update with a signals-only patch carrying the PTZ axes.
func TestDatastarTest_SignalPatch(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		"/dev/video0",
		"/dev/hidraw7",
		withNoopV4L2(),
		withSeededPTZCache(),
	)
	server := newTestWebServer(t, d)

	ctx, cancel := context.WithTimeout(t.Context(), datastarTestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, server.URL+"/api/ptz/pan", strings.NewReader(`{"pan":50}`),
	)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("POST /api/ptz/pan: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	events := datastartest.MustReadEvents(t, resp.Body)
	datastartest.RequireEventCount(t, events, 1)

	signalPatch := events[0]
	datastartest.RequireEventType(t, signalPatch, "datastar-patch-signals")

	var got pixy.PTZValues
	if err := signalPatch.UnmarshalSignals(&got); err != nil {
		t.Fatalf("unmarshal signals: %v", err)
	}

	if got.Pan != 50 {
		t.Errorf("pan signal = %v, want 50", got.Pan)
	}

	if !strings.Contains(string(signalPatch.SignalsJSON()), `"tilt":`) {
		t.Errorf("signals JSON should contain tilt: %s", signalPatch.SignalsJSON())
	}

	if !strings.Contains(string(signalPatch.SignalsJSON()), `"zoom":`) {
		t.Errorf("signals JSON should contain zoom: %s", signalPatch.SignalsJSON())
	}
}

// TestDatastarTest_ToastScript verifies a web action on a device-less daemon
// answers with an execute-script patch that calls the toast helper.
func TestDatastarTest_ToastScript(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := newTestWebServer(t, d)

	ctx, cancel := context.WithTimeout(t.Context(), datastarTestTimeout)
	defer cancel()

	events := collectPostEvents(t, ctx, server, "/api/sync")
	if len(events) < 2 {
		t.Fatalf("events = %d, want panel patch + script; got %s", len(events), datastartest.EventsString(events))
	}

	script := events[len(events)-1]
	datastartest.RequireEventType(t, script, "datastar-patch-elements")

	if !script.IsScript() {
		t.Fatalf("expected script patch, got %s", datastartest.EventsString(events))
	}

	if !strings.Contains(script.ScriptContent(), "__showToast") {
		t.Errorf("script = %q, want __showToast call", script.ScriptContent())
	}

	for _, evt := range events[:len(events)-1] {
		datastartest.RequireNotScript(t, evt)
	}
}

// collectPostEvents POSTs to path on server and returns every DataStar event
// in the SSE response. The caller owns the returned events; the body is closed here.
func collectPostEvents(t *testing.T, ctx context.Context, server *httptest.Server, path string) []datastartest.Event {
	t.Helper()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+path, http.NoBody)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want %d", path, resp.StatusCode, http.StatusOK)
	}

	return datastartest.MustReadEvents(t, resp.Body)
}
