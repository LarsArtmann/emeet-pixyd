//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func newSimulatorDaemon(t *testing.T, mode pixy.DesiredCameraMode, opts ...testDaemonOption) (*Daemon, *pixySimulator) {
	t.Helper()

	sim, withSim := withPixySimulator()

	all := append([]testDaemonOption{withSim}, opts...)

	return newTestDaemon(t, mode, testVideoDev, testHIDDev, all...), sim
}

func runCommandOK(t *testing.T, d *Daemon, cmd string) CommandResult {
	t.Helper()

	result := d.handleCommand(t.Context(), cmd)
	if result.IsError() {
		t.Fatalf("%s failed: %s", cmd, result.String())
	}

	return result
}

func setPresets(d *Daemon, presets pixy.PresetMap) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state.Presets = presets
}

func openHIDBreaker(d *Daemon) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.hidFailCount = hidCircuitBreakerThreshold
}

func newFullPresetSimDaemon(t *testing.T) (*Daemon, *pixySimulator) {
	t.Helper()

	sim, withSim := withPixySimulator(withPresetFullResponses())

	return newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withSim), sim
}

func createEmptyFile(t *testing.T, name string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("create fake dev: %v", err)
	}

	return path
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer

	prev := slog.Default()

	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	return &buf
}

func decodeWaybar(t *testing.T, d *Daemon) map[string]any {
	t.Helper()

	var out map[string]any
	if err := json.Unmarshal([]byte(d.waybarOutput(t.Context())), &out); err != nil {
		t.Fatalf("unmarshal waybar JSON: %v", err)
	}

	return out
}

func setModel(d *Daemon, model pixy.Model) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.model = model
}

func setCameraMode(d *Daemon, mode pixy.DesiredCameraMode) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state.Camera = mode
}

func setAudioMode(d *Daemon, mode pixy.AudioMode) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state.Audio = mode
}

func setGestureEnabled(d *Daemon, enabled bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state.Gesture = enabled
}

func setHIDFailCount(d *Daemon, n int) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.hidFailCount = n
}

func setSpeeds(d *Daemon, speeds pixy.SpeedValues) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state.Speeds = speeds
}

func setTrackMode(d *Daemon, mode pixy.TrackModePref) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.state.TrackMode = mode
}

func setUnsupportedHint(d *Daemon, hint string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.unsupportedHint = hint
}

func setHIDDev(d *Daemon, dev HIDDevice) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.hidDev = dev
}

func setTrapArmedUntil(d *Daemon, until time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.trapArmedUntil = until
}

func newHangingDaemon(t *testing.T) *Daemon {
	t.Helper()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	d.deps.commander = hangCommander{}

	return d
}

func newArmedTrapDaemon(t *testing.T, delay time.Duration) (*Daemon, *pixySimulator) {
	t.Helper()

	withShortReassertDelay(t, delay)

	d, sim := newSimulatorDaemon(t, pixy.DesiredIdle)
	d.armPrivacyTrap()

	return d, sim
}

func newSpeedCaptureDaemon(t *testing.T) (*Daemon, *pixySimulator, *[]v4l2Call) {
	t.Helper()

	var v4l2Calls []v4l2Call

	d, sim := newSimulatorDaemon(t, pixy.DesiredTracking, withCaptureV4L2(&v4l2Calls))

	return d, sim, &v4l2Calls
}

func newSpeedDaemon(t *testing.T) (*Daemon, *pixySimulator) {
	t.Helper()

	d, sim := newSimulatorDaemon(t, pixy.DesiredTracking)

	return d, sim
}

func seedTwoHardwareSlots(t *testing.T, sim *pixySimulator) {
	t.Helper()

	seedHardwareSlot(t, sim, 1, 10, -5, 115)
	seedHardwareSlot(t, sim, 3, 20, 10, 130)
}

func newFrozenWarnLimiter(interval time.Duration) *warnLimiter {
	current := time.Date(2026, 9, 2, 12, 0, 0, 0, time.UTC)
	limiter := newWarnLimiter(interval)
	limiter.now = func() time.Time { return current }

	return limiter
}

func newFrozenWarnLimiterWithAdvance(interval time.Duration) (*warnLimiter, func(time.Duration)) {
	current := time.Date(2026, 9, 2, 12, 0, 0, 0, time.UTC)
	limiter := newWarnLimiter(interval)
	limiter.now = func() time.Time { return current }

	return limiter, func(d time.Duration) { current = current.Add(d) }
}

func doSSE(
	t *testing.T,
	ctx context.Context,
	server *httptest.Server,
	path string,
	body io.Reader,
) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+path, body)
	if err != nil {
		t.Fatalf("new POST request: %v", err)
	}

	if body != nil && body != http.NoBody {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}

	return resp
}
