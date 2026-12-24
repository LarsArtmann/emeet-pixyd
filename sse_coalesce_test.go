//go:build linux

package main

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/datastartest"
)

const sseCoalesceBurstSize = 20

func TestSSEEndpoint_BurstCoalescesIntoOnePanelPatch(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(
		t,
		pixy.DesiredTracking,
		"/dev/video0",
		"/dev/hidraw7",
		withNoopV4L2(),
		func(daemon *Daemon) {
			modes := []pixy.DesiredCameraMode{pixy.DesiredTracking, pixy.DesiredPrivacy}

			publishBurst := sync.OnceFunc(func() {
				for i := range sseCoalesceBurstSize {
					daemon.mu.Lock()
					daemon.state.Camera = modes[i%len(modes)]
					daemon.mu.Unlock()
					daemon.broadcastStateChanged()
				}
			})

			daemon.deps.parsePTZ = func(context.Context, string) (pixy.PTZValues, error) {
				publishBurst()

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

	initial := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, initial, 3)
	datastartest.RequireElementsContains(t, initial[0], "", "outer", `<div id="status-panel"`)

	if !strings.Contains(initial[0].Elements(), "documentTitle:&#39;tracking&#39;") {
		t.Errorf("initial panel = %s, want the tracking state", datastartest.EventsString(initial))
	}

	burst := datastartest.MustReadNEvents(t, resp.Body, 3)
	datastartest.RequireEventCount(t, burst, 3)

	panelPatch := burst[0]
	datastartest.RequireEventType(t, panelPatch, "datastar-patch-elements")
	datastartest.RequireElementsContains(t, panelPatch, "", "outer", `<div id="status-panel"`)

	if panelPatch.Elements() == initial[0].Elements() {
		t.Error("the burst patch repeats the initial panel; the client would keep the stale state")
	}

	if !strings.Contains(panelPatch.Elements(), "documentTitle:&#39;privacy&#39;") {
		t.Errorf("burst panel patch = %q, want the latest burst state privacy", panelPatch.Elements())
	}

	for _, evt := range burst[1:] {
		if strings.Contains(evt.Elements(), `id="status-panel"`) {
			t.Errorf("burst produced a second panel patch: %s", datastartest.EventsString(burst))
		}
	}

	done := make(chan struct{})

	var extra []datastartest.Event

	go func() {
		defer close(done)

		extra, _ = datastartest.ReadNEvents(resp.Body, 1)
	}()

	select {
	case <-done:
		t.Fatalf("burst produced extra events after the coalesced patch: %s", datastartest.EventsString(extra))
	case <-time.After(2 * time.Second):
	}
}
