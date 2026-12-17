//go:build linux

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func newStreamDaemon(t *testing.T) (*Daemon, *httptest.Server) {
	t.Helper()

	d := newTestDaemon(t, pixy.DesiredTracking, "/dev/video0", "/dev/hidraw7")
	server := newTestWebServer(t, d)

	return d, server
}

func getStream(t *testing.T, url string) *http.Response {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return doGet(t, ctx, url)
}

func TestHandleStream_SemaphoreFull(t *testing.T) {
	t.Parallel()

	d, server := newStreamDaemon(t)

	// Fill the semaphore
	d.streamSema <- struct{}{}
	defer func() { <-d.streamSema }()

	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)
}

func TestHandleStream_NoDevice(t *testing.T) {
	t.Parallel()

	d := newIntegrationDaemon(t)
	server := newTestWebServer(t, d)

	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)
}

// fakeFFmpegScript prints one minimal JPEG frame, then idles until killed.
const fakeFFmpegScript = `#!/bin/sh
printf '\377\330\377\340\003\030\120\057\377\331'
while :; do sleep 1; done
`

// withFakeFFmpeg puts a scripted ffmpeg first on PATH, so the stream tests
// never depend on a real ffmpeg or a real /dev/video0 being present.
func withFakeFFmpeg(t *testing.T) {
	t.Helper()

	binDir := t.TempDir()
	scriptPath := filepath.Join(binDir, ffmpegBin)

	writeErr := os.WriteFile(scriptPath, []byte(fakeFFmpegScript), 0o700)
	if writeErr != nil {
		t.Fatalf("write fake ffmpeg: %v", writeErr)
	}

	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func withNoFFmpeg(t *testing.T) {
	t.Helper()

	t.Setenv("PATH", t.TempDir())
}

func TestHandleStream_NoFFmpeg(t *testing.T) { //nolint:paralleltest // t.Setenv PATH
	withNoFFmpeg(t)

	_, server := newStreamDaemon(t)

	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)
}

func TestHandleStream_FramesFromFFmpeg(t *testing.T) { //nolint:paralleltest // t.Setenv PATH
	withFakeFFmpeg(t)

	_, server := newStreamDaemon(t)

	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusOK)

	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "multipart/x-mixed-replace; boundary=frame") {
		t.Errorf("Content-Type = %q, want multipart/x-mixed-replace", ct)
	}

	cc := resp.Header.Get("Cache-Control")
	if cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
}

func TestHandleStream_RefusedInPrivacyMode(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "/dev/video0", "/dev/hidraw7")
	server := newTestWebServer(t, d)

	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)

	if body := getBody(t, resp); !strings.Contains(body, "privacy") {
		t.Errorf("stream refusal body = %q, want privacy explanation", body)
	}

	select {
	case <-d.streamSema:
		t.Error("stream semaphore held after privacy refusal")
	default:
	}
}

func TestHandleSnapshot_RefusedInPrivacyMode(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "/dev/video0", "/dev/hidraw7")
	d.lastFrame.Set([]byte{0xFF, 0xD8, 0x42, 0xFF, 0xD9})
	server := newTestWebServer(t, d)

	resp := getStream(t, server.URL+"/api/snapshot")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)
}

func TestSetTracking_PrivacyClearsCachedFrame(t *testing.T) {
	t.Parallel()

	sim, withSim := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withSim)
	d.lastFrame.Set([]byte{0xFF, 0xD8, 0x42, 0xFF, 0xD9})

	result := d.handleCommand(t.Context(), cmdPrivacy)
	if result.IsError() {
		t.Fatalf("privacy command failed: %s", result.String())
	}

	if got := sim.Tracking(); got != pixy.StatePrivacy {
		t.Fatalf("hardware camera = %q, want %q", got, pixy.StatePrivacy)
	}

	if frame := d.lastFrame.Get(); len(frame) != 0 {
		t.Errorf("lastFrame kept %d bytes after entering privacy, want cleared", len(frame))
	}
}

func TestHandleSnapshot_NoFrame(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, "/dev/video0", "/dev/hidraw7")
	server := newTestWebServer(t, d)

	resp := getStream(t, server.URL+"/api/snapshot")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)
}

func TestHandleSnapshot_WithFrame(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, "/dev/video0", "/dev/hidraw7")
	d.lastFrame.data = []byte{0xFF, 0xD8, 0x42, 0xFF, 0xD9}
	webSrv := &webServer{daemon: d}
	mux := newWebMux(webSrv)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	resp := getStream(t, server.URL+"/api/snapshot")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	ct := resp.Header.Get("Content-Type")
	if ct != "image/jpeg" {
		t.Errorf("Content-Type = %q, want image/jpeg", ct)
	}

	cc := resp.Header.Get("Cache-Control")
	if cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
}
