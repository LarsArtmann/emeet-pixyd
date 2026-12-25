//go:build linux && slow

package main

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/datastartest"
)

// TestSSEEndpoint_IdleStreamOutlivesProxyTimeout proves that an idle SSE
// stream on /ui/events stays usable well past a reverse proxy's typical 30 s
// idle read timeout: after the initial patches the daemon holds the
// connection open through a 31 s window with no traffic, closes nothing,
// and still delivers a real state change (POST /api/tracking/fullbody through
// the public JSON API) on the SAME connection within 5 s.
//
// What this does NOT prove: it cannot speak for a proxy in front of the
// daemon. A proxy that closes idle SSE connections is the proxy's policy;
// the daemon itself sets no write deadline and never closes idle subscribers
// (httpWriteTimeoutDisabled, pinned by TestHTTPServerConfig_HasNoWriteTimeout),
// and the DataStar client reconnects when a proxy does cut the stream.
func TestSSEEndpoint_IdleStreamOutlivesProxyTimeout(t *testing.T) {
	t.Parallel()

	simulator, withSim := withPixySimulator()
	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		testVideoDev,
		testHIDDev,
		withNoopV4L2(),
		withSim,
	)
	server := apiServer(t, d) // the real d.newHTTPServer() handler under httptest

	sseCtx, cancelSSE := context.WithCancel(t.Context())
	defer cancelSSE()

	sseRequest, err := http.NewRequestWithContext(sseCtx, http.MethodGet, server.URL+"/ui/events", http.NoBody)
	if err != nil {
		t.Fatalf("new SSE request: %v", err)
	}

	sseResponse, err := server.Client().Do(sseRequest)
	if err != nil {
		t.Fatalf("GET /ui/events: %v", err)
	}

	defer func() { _ = sseResponse.Body.Close() }()

	if sseResponse.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", sseResponse.StatusCode, http.StatusOK)
	}

	// Drain the three on-connect patches (status panel, device badge, preview
	// stage) so the handler is subscribed before the idle window starts.
	initialEvents := datastartest.MustReadNEvents(t, sseResponse.Body, 3)
	datastartest.RequireEventCount(t, initialEvents, 3)

	const idleWindow = 31 * time.Second
	// Slightly above the idle window: a healthy stream produces NO event here,
	// so the read is expected to block until the deadline fires. If it
	// completes instead, the server closed the stream or errored, both of
	// which fail the test.
	idleReadDone := make(chan error, 1)

	go func() {
		_, readErr := datastartest.ReadNEvents(sseResponse.Body, 1)
		idleReadDone <- readErr
	}()

	idleStart := time.Now()

	select {
	case readErr := <-idleReadDone:
		t.Fatalf("server closed or errored the idle stream after %s: %v", time.Since(idleStart), readErr)
	case <-time.After(idleWindow + 500*time.Millisecond):
		// Expected: the read is still blocked, so the stream survived the
		// idle window untouched.
	}

	observedIdle := time.Since(idleStart)
	t.Logf("idle duration observed: %s (target window %s)", observedIdle.Round(time.Millisecond), idleWindow)

	// Trigger ONE real state change through the public JSON API; the tracking
	// write lands on the in-process pixy simulator, so no hardware is touched.
	trackingCtx, cancelTracking := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelTracking()

	trackingRequest, err := http.NewRequestWithContext(trackingCtx, http.MethodPost, server.URL+"/api/tracking/fullbody", http.NoBody)
	if err != nil {
		t.Fatalf("new tracking request: %v", err)
	}

	trackingResponse, err := server.Client().Do(trackingRequest)
	if err != nil {
		t.Fatalf("POST /api/tracking/fullbody: %v", err)
	}

	defer func() { _ = trackingResponse.Body.Close() }()

	if trackingResponse.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/tracking/fullbody status = %d, want %d", trackingResponse.StatusCode, http.StatusOK)
	}

	if simulator.Tracking() != pixy.StateTracking {
		t.Fatalf("simulator tracking = %q, want %q", simulator.Tracking(), pixy.StateTracking)
	}

	// The broadcast must reach the SAME still-open connection within 5 s.
	patchCtx, cancelPatch := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelPatch()

	patchDone := make(chan error, 1)
	patchEvents := make(chan []datastartest.Event, 1)

	go func() {
		events, patchErr := datastartest.ReadNEvents(sseResponse.Body, 1)
		if patchErr != nil {
			patchDone <- patchErr

			return
		}
		patchEvents <- events
		patchDone <- nil
	}()

	select {
	case patchErr := <-patchDone:
		if patchErr != nil {
			t.Fatalf("read patch after idle window: %v", patchErr)
		}

		received := <-patchEvents
		if got := len(received); got != 1 {
			t.Fatalf("patch events = %d, want 1", got)
		}

		datastartest.RequireEventType(t, received[0], "datastar-patch-elements")
	case <-patchCtx.Done():
		t.Fatalf("no patch reached the still-open connection within 5s of POST /api/tracking/fullbody: %v", patchCtx.Err())
	}

	if got := len(patchEvents); got != 1 {
		t.Fatalf("patch events = %d, want 1", got)
	}

	datastartest.RequireEventType(t, patchEvents[0], "datastar-patch-elements")
}
