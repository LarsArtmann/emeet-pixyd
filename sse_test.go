//go:build linux

package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/datastartest"
	"github.com/starfederation/datastar-go/datastar"
)

// openSSEStream opens a GET connection to /ui/events on the given server
// and registers a cleanup hook to close the body.
func openSSEStream(t *testing.T, server *httptest.Server) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/ui/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /ui/events: %v", err)
	}

	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

func TestSSEEndpoint_SendsPatchElementsOnConnect(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := newTestWebServer(t, d)

	resp := openSSEStream(t, server) //nolint:bodyclose // closed via t.Cleanup in openSSEStream

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	wantContentType := "text/event-stream"
	if got := resp.Header.Get("Content-Type"); !strings.Contains(got, wantContentType) {
		t.Errorf("Content-Type = %q, want %q", got, wantContentType)
	}

	events := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, events, 3)

	// The typed accessors only see content if the wire format parsed
	// ("data: elements <html>"), so this subsumes the old line-prefix check.
	// Connect sends three patches: status panel first, then the device badge
	// and preview stage (the page HTML can be stale by connect time).
	panel := events[0]
	datastartest.RequireEventType(t, panel, "datastar-patch-elements")
	datastartest.RequireElementsContains(t, panel, "", "outer", "status-panel")

	badge := events[1]
	datastartest.RequireEventType(t, badge, "datastar-patch-elements")
	datastartest.RequireElementsContains(t, badge, "", "outer", `id="device-badge"`)

	stage := events[2]
	datastartest.RequireEventType(t, stage, "datastar-patch-elements")
	datastartest.RequireElementsContains(t, stage, "", "outer", `id="preview"`)
}

func TestSSEEndpoint_PTZReturnsPatchSignals(t *testing.T) {
	t.Parallel()

	_, withSim := withPixySimulator()
	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		"/dev/video0",
		"/dev/hidraw7",
		withSim,
		withNoopParsePTZ(),
		withSeededPTZCache(),
	)
	server := newTestWebServer(t, d)

	ctx, cancel := context.WithTimeout(t.Context(), datastarTestTimeout)
	defer cancel()

	// POST to PTZ endpoint with valid signals — should get patch-signals, not patch-elements.
	resp := doSSE(t, ctx, server, http.MethodPost, "/ui/ptz/pan", strings.NewReader(`{"pan":50}`))

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	events := datastartest.MustReadNEvents(t, resp.Body, 1)
	datastartest.RequireEventCount(t, events, 1)

	signalPatch := events[0]
	datastartest.RequireEventType(t, signalPatch, "datastar-patch-signals")

	// The signals payload should carry the pan value as JSON, not panel HTML.
	if !strings.Contains(string(signalPatch.SignalsJSON()), `"pan":50`) {
		t.Errorf("signals JSON = %s, want pan signal", signalPatch.SignalsJSON())
	}

	if strings.Contains(string(signalPatch.SignalsJSON()), "status-panel") {
		t.Error("PTZ success response should use signals, not panel HTML")
	}
}

func TestSSEEndpoint_BroadcastsPatchOnStateChange(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := newTestWebServer(t, d)

	resp := openSSEStream(t, server) //nolint:bodyclose // closed via t.Cleanup in openSSEStream

	// Consume the three on-connect patches (status panel, device badge,
	// preview stage; each event plus its data lines) so the read below
	// sees only the broadcast patch.
	initial := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, initial, 3)
	datastartest.RequireEventType(t, initial[0], "datastar-patch-elements")

	// The handler subscribes before its initial patch, so the broadcast below
	// cannot fall into a gap (pinned by TestSSEEndpoint_SubscribesBeforeInitialPatch).
	d.broadcastStateChanged()

	done := make(chan struct{})

	var (
		broadcastEvents []datastartest.Event
		readErr         error
	)

	go func() {
		defer close(done)

		// ReadNEvents (not Must*) so failures surface on the test goroutine
		// below instead of t.Fatal from this helper goroutine.
		broadcastEvents, readErr = datastartest.ReadNEvents(resp.Body, 1)
	}()

	select {
	case <-done:
		if readErr != nil {
			t.Fatalf("read broadcast patch event: %v", readErr)
		}

		datastartest.RequireEventCount(t, broadcastEvents, 1)
		datastartest.RequireEventType(t, broadcastEvents[0], "datastar-patch-elements")
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for broadcast patch event")
	}
}

// TestSSEEndpoint_PrivacyChangePatchesDeviceStage pins the live privacy
// transition: the header badge and preview stage are outside #status-panel,
// so a broadcast that flips privacy must also morph them; otherwise clicking
// Privacy leaves the live image streaming next to an active Privacy card.
func TestSSEEndpoint_PrivacyChangePatchesDeviceStage(t *testing.T) {
	t.Parallel()

	_, withSim := withPixySimulator()
	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		testVideoDev,
		testHIDDev,
		withSim,
		withNoopParsePTZ(),
	)
	server := newTestWebServer(t, d)

	resp := openSSEStream(t, server) //nolint:bodyclose // closed via t.Cleanup in openSSEStream

	// Consume the three on-connect patches (status panel, device badge,
	// preview stage) so the reads below see only the privacy-flip broadcast.
	initial := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, initial, 3)

	d.mu.Lock()
	d.state.Camera = pixy.DesiredPrivacy
	d.mu.Unlock()
	d.broadcastStateChanged()

	events := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, events, 3)

	datastartest.RequireElementsContains(t, events[0], "", "outer", `<div id="status-panel"`)
	datastartest.RequireElementsContains(t, events[1], "", "outer", `id="device-badge"`)
	datastartest.RequireElementsContains(t, events[1], "", "outer", "Online")
	datastartest.RequireElementsContains(t, events[2], "", "outer", `id="preview"`)
	datastartest.RequireElementsContains(t, events[2], "", "outer", "Privacy mode: lens covered")

	if strings.Contains(events[2].Elements(), `id="preview-img"`) {
		t.Error("privacy stage patch still contains the live preview image")
	}
}

// TestHTTPServerConfig_HasNoWriteTimeout pins the server invariant behind the
// SSE and MJPEG streams: WriteTimeout must stay at 0. A global write deadline
// would cut every persistent stream, and the per-handler deadline-clearing
// workarounds were removed, so nothing else would rescue them.
func TestHTTPServerConfig_HasNoWriteTimeout(t *testing.T) {
	t.Parallel()

	if httpWriteTimeoutDisabled != 0 {
		t.Fatalf("httpWriteTimeoutDisabled = %v, want 0", httpWriteTimeoutDisabled)
	}

	d := testDaemonNoDevice(t)
	server := d.newHTTPServer()

	if server.WriteTimeout != 0 {
		t.Errorf("http.Server.WriteTimeout = %v, want 0", server.WriteTimeout)
	}

	if server.ReadHeaderTimeout <= 0 {
		t.Errorf("http.Server.ReadHeaderTimeout = %v, want > 0 (slowloris protection)", server.ReadHeaderTimeout)
	}
}

// TestSSEEndpoint_SubscribesBeforeInitialPatch pins the ordering that makes
// broadcasts lossless: once a client can read its initial patch, the handler
// must already be subscribed. Otherwise a state change landing between the
// initial patch and the subscription never reaches that client.
func TestSSEEndpoint_SubscribesBeforeInitialPatch(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := newTestWebServer(t, d)

	resp := openSSEStream(t, server) //nolint:bodyclose // closed via t.Cleanup in openSSEStream

	datastartest.MustReadNEvents(t, resp.Body, 1)

	if got := d.broadcaster.SubscriberCount(); got != 1 {
		t.Fatalf("broadcaster subscribers after initial patch = %d, want 1", got)
	}
}

// TestSSEEndpoint_ChangeBetweenSnapshotAndLoopIsDelivered pins the second
// half of the lossless-connect contract: a state change that lands after the
// initial panel read the daemon state, but before the handler waits for
// notifications, must still reach the client. Draining notifications after
// the initial patch swallowed exactly that change, so the client kept the
// stale panel until the next one.
func TestSSEEndpoint_ChangeBetweenSnapshotAndLoopIsDelivered(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		"/dev/video0",
		"/dev/hidraw7",
		withNoopV4L2(),
		func(daemon *Daemon) {
			changeState := sync.OnceFunc(func() {
				daemon.mu.Lock()
				daemon.state.Camera = pixy.DesiredPrivacy
				daemon.mu.Unlock()

				daemon.broadcastStateChanged()
			})

			// getWebStatusWithPTZ reads the daemon state first and asks for
			// the PTZ position only afterwards, so the change above lands
			// between that state snapshot and the handler's wait loop.
			daemon.deps.parsePTZ = func(context.Context, string) (pixy.PTZValues, error) {
				changeState()

				return pixy.PTZValues{Zoom: pixy.ZoomDefault}, nil
			}
		},
	)
	server := newTestWebServer(t, d)

	ctx, cancel := context.WithTimeout(t.Context(), datastarTestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/ui/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /ui/events: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	// Consume the three on-connect patches (status panel, device badge,
	// preview stage); the change below lands between the initial panel read
	// and the handler's wait loop, so the next event must carry it.
	initial := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, initial, 3)

	patch := datastartest.MustReadNEvents(t, resp.Body, 1)
	datastartest.RequireEventCount(t, patch, 1)
	datastartest.RequireEventType(t, patch[0], "datastar-patch-elements")

	if patch[0].Elements() == initial[0].Elements() {
		t.Error("the patch after the change repeats the initial panel; the client would keep the stale state")
	}
}

// handleEventsGoroutineCount returns how many goroutines are currently inside
// the SSE handler, according to the goroutine profile.
func waitSubscriberCount(t *testing.T, b *Broadcaster, want int) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for b.SubscriberCount() != want {
		if time.Now().After(deadline) {
			t.Fatalf("broadcaster subscribers = %d, want %d", b.SubscriberCount(), want)
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func TestSSEEndpoint_HandlerExitsOnClientDisconnect(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := httptest.NewServer(newWebMux(&webServer{daemon: d}))
	t.Cleanup(server.Close)

	// With WriteTimeout at 0 nothing on the server side ever ends the stream,
	// so request-context cancellation on client disconnect is the only thing
	// that lets the handler return. If it leaked, every reconnect would pile up
	// another goroutine and broadcaster subscriber forever.
	resp := openSSEStream(t, server)

	// Consume the whole initial event so the handler has subscribed before
	// the body is closed below.
	datastartest.MustReadNEvents(t, resp.Body, 1)

	waitSubscriberCount(t, d.broadcaster, 1)

	if err := resp.Body.Close(); err != nil {
		t.Fatalf("close sse body: %v", err)
	}

	waitSubscriberCount(t, d.broadcaster, 0)
}

func TestBroadcaster_SubscribeBroadcastReceive(t *testing.T) {
	t.Parallel()

	b := NewBroadcaster()
	ch := b.Subscribe()

	t.Cleanup(func() { b.Unsubscribe(ch) })

	b.Broadcast()

	select {
	case _, ok := <-ch:
		if !ok {
			t.Error("channel should not be closed")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for broadcast notification")
	}
}

func TestBroadcaster_UnsubscribeClosesChannel(t *testing.T) {
	t.Parallel()

	b := NewBroadcaster()
	ch := b.Subscribe()

	t.Cleanup(func() { b.Unsubscribe(ch) })

	b.Unsubscribe(ch)

	b.Broadcast()

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("channel should be closed after unsubscribe")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout: channel not closed after unsubscribe")
	}
}

func TestBroadcaster_NonBlockingDropOnFullBuffer(t *testing.T) {
	t.Parallel()

	b := NewBroadcaster()
	ch := b.Subscribe()

	t.Cleanup(func() { b.Unsubscribe(ch) })

	// Flood past the buffer capacity — must not block.
	for range sseSubscriberBuffer + 10 {
		b.Broadcast()
	}

	// Drain at least one event — proves the broadcaster survived.
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("timeout: no event received after flood")
	}
}

func BenchmarkBroadcasterBroadcast(b *testing.B) {
	broadcaster := NewBroadcaster()
	ch := broadcaster.Subscribe()

	b.Cleanup(func() { broadcaster.Unsubscribe(ch) })

	done := make(chan struct{})

	go func() {
		for range ch {
		}

		close(done)
	}()

	for b.Loop() {
		broadcaster.Broadcast()
	}

	broadcaster.Unsubscribe(ch)
	<-done
}

func TestSendToastScript(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     webStatus
		wantInBody string
	}{
		{
			name:       "success toast emits script event",
			status:     webStatus{Toast: "Tracking enabled", ToastType: toastTypeSuccess},
			wantInBody: `"Tracking enabled"`,
		},
		{
			name:       "error field overrides toast message and type",
			status:     webStatus{Toast: "Ignored", ToastType: toastTypeSuccess, Error: "Device offline"},
			wantInBody: `"Device offline"`,
		},
		{
			name:   "empty message produces no script event",
			status: webStatus{},
		},
		{
			name:       "special characters are safely quoted",
			status:     webStatus{Toast: `He said "hi" \n end`, ToastType: toastTypeInfo},
			wantInBody: `window.__showToast`,
		},
		{
			name:       "error type forces toastTypeError regardless of ToastType",
			status:     webStatus{Toast: "", Error: "HID timeout", ToastType: toastTypeSuccess},
			wantInBody: `"error"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /toast", func(w http.ResponseWriter, r *http.Request) {
				sse := datastar.NewSSE(w, r)
				sendToastScript(sse, &tc.status)
			})

			toastServer := httptest.NewServer(mux)
			t.Cleanup(toastServer.Close)

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, toastServer.URL+"/toast", nil)
			if err != nil {
				t.Fatalf("create request: %v", err)
			}

			resp, err := toastServer.Client().Do(req)
			if err != nil {
				t.Fatalf("GET /toast: %v", err)
			}

			defer func() { _ = resp.Body.Close() }()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}

			output := string(body)

			if tc.wantInBody == "" {
				if strings.Contains(output, "window.__showToast") {
					t.Error("expected no toast script for empty message")
				}

				return
			}

			if !strings.Contains(output, tc.wantInBody) {
				t.Errorf("SSE output missing %q\noutput: %s", tc.wantInBody, output)
			}

			if !strings.Contains(output, "window.__showToast") {
				t.Error("expected window.__showToast call in SSE output")
			}
		})
	}
}

func TestHandlePTZ_ErrorReturnsFullPanelPatch(t *testing.T) {
	t.Parallel()

	withFailingV4L2 := func(d *Daemon) {
		d.deps.v4l2Set = func(_ context.Context, _, _, _ string) error {
			return errors.New("v4l2-ctl: device or resource busy")
		}
	}

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		"/dev/video0",
		"/dev/hidraw7",
		withNoopParsePTZ(),
		withSeededPTZCache(),
		withFailingV4L2,
	)
	server := newTestWebServer(t, d)

	req, err := http.NewRequestWithContext(
		t.Context(), http.MethodPost, server.URL+"/ui/ptz/pan", strings.NewReader(`{"pan":50}`),
	)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("POST /ui/ptz/pan: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	output := string(body)

	if !strings.Contains(output, "datastar-patch-elements") {
		t.Error("error response should contain patch-elements (full panel)")
	}

	if strings.Contains(output, "datastar-patch-signals") {
		t.Error("error response should NOT contain patch-signals")
	}

	if !strings.Contains(output, "device or resource busy") {
		t.Errorf("error response should contain the error message\noutput: %s", output)
	}
}

func TestHandlePTZ_InvalidAxisReturns400(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := newTestWebServer(t, d)

	resp := doSSE(t, t.Context(), server, http.MethodPost, "/ui/ptz/invalid", strings.NewReader(`{}`))

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}
