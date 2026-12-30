//go:build linux

package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// NNTin/emeet-pixyd#8: `gesture-off` answered "gesture off", and the next sync
// logged `state sync: gesture changed believed=false actual=true`. On the
// wired PIXY (version word 0x2004, hardware-verified 2026-12-29) the old
// config+commit pair on iface 0x04 names two GET heads and changes nothing;
// the framed single report pixy.GestureRecogSetReport does. The simulator
// models both behaviours, so these tests fail on the old write.

// simulatorWithGestureOn returns a simulator daemon whose camera starts the
// way a factory PIXY does: palm gesture enabled, and the daemon believing it.
func simulatorWithGestureOn(t *testing.T) (*Daemon, *pixySimulator) {
	t.Helper()

	d, sim := newSimulatorDaemon(t, pixy.DesiredPrivacy)

	sim.state.mu.Lock()
	sim.state.gesture = true
	sim.state.mu.Unlock()

	d.mu.Lock()
	d.state.Gesture = true
	d.mu.Unlock()

	return d, sim
}

// TestGesture_LegacyConfigCommitPairIsIgnoredByTheCamera reproduces the
// issue's log line with the write the daemon used to send.
func TestGesture_LegacyConfigCommitPairIsIgnoredByTheCamera(t *testing.T) {
	t.Parallel()

	d, sim := simulatorWithGestureOn(t)
	ctx := context.Background()

	d.hidMu.Lock()
	err := d.setDeviceState(
		ctx,
		pixyConfig(hidInterfaceGesture, hidByteIdle),
		pixyCommit(hidInterfaceGesture),
		func(d *Daemon) { d.state.Gesture = false },
	)
	d.hidMu.Unlock()

	if err != nil {
		t.Fatalf("legacy gesture write: %v", err)
	}

	if !sim.Gesture() {
		t.Fatal("simulator: the legacy pair switched gesture off; the wired firmware does not")
	}

	if result := d.syncState(ctx); result.IsError() {
		t.Fatalf("sync: %s", result.String())
	}

	if !d.daemonGesture() {
		t.Error("after sync: believed gesture=false, want the camera's true (believed=false actual=true)")
	}
}

// TestGesture_SurvivesSyncAndReappearThroughTheAPI walks off, on and the
// toggle through the HTTP API and checks, after each, that sync and a device
// re-appear reconcile keep the value and that the camera holds it.
func TestGesture_SurvivesSyncAndReappearThroughTheAPI(t *testing.T) {
	t.Parallel()

	d, sim := simulatorWithGestureOn(t)
	server := apiServer(t, d)

	steps := []struct {
		path        string
		wantMessage string
		want        bool
	}{
		{"/api/gesture-off", respGestureOff, false},
		{"/api/gesture-on", respGestureOn, true},
		{"/api/gesture", respGestureOff, false},
		{"/api/gesture", respGestureOn, true},
	}

	for _, step := range steps {
		result := callAPI(t, server, http.MethodPost, step.path, nil, "")
		if result.status != http.StatusOK {
			t.Fatalf("POST %s: status %d, body %s", step.path, result.status, result.text())
		}

		var action Action

		result.decode(t, &action)

		if action.Message != step.wantMessage {
			t.Errorf("POST %s: message %q, want %q", step.path, action.Message, step.wantMessage)
		}

		if got := sim.Gesture(); got != step.want {
			t.Fatalf("POST %s: camera gesture=%v, want %v", step.path, got, step.want)
		}

		if sync := callAPI(t, server, http.MethodPost, "/api/sync", nil, ""); sync.status != http.StatusOK {
			t.Fatalf("POST /api/sync after %s: status %d, body %s", step.path, sync.status, sync.text())
		}

		var status Status

		callAPI(t, server, http.MethodGet, "/api/status", nil, "").decode(t, &status)

		if status.Gesture != step.want {
			t.Errorf("after %s + sync: /api/status gesture=%v, want %v", step.path, status.Gesture, step.want)
		}

		d.hidMu.Lock()
		d.reconcileOnDeviceAppear(context.Background())
		d.hidMu.Unlock()

		if got := d.daemonGesture(); got != step.want {
			t.Errorf("after %s + re-appear reconcile: gesture=%v, want %v", step.path, got, step.want)
		}
	}
}

func (d *Daemon) daemonGesture() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.state.Gesture
}
