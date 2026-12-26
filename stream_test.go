//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func newStreamDaemon(t *testing.T) (*Daemon, *httptest.Server) {
	t.Helper()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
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

// withLoopingStreamSource injects the in-process MJPEG source behind the
// openStream seam, so the real handler code pumps frames without an ffmpeg
// process, a PATH stand-in, or a device path.
func withLoopingStreamSource() testDaemonOption {
	return func(d *Daemon) {
		d.deps.openStream = func(ctx context.Context, _ string) (*bufio.Reader, func(), error) {
			reader, stop := newLoopingMJPEGSource(ctx, [][]byte{testJPEGFrame})

			return reader, stop, nil
		}
	}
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

// TestHandleStream_FramesFromStreamSource pins the happy path of the stream
// seam end to end: the injected source's frames flow through the real handler
// onto the wire, the pump caches the latest frame, and the snapshot endpoint
// serves it — with no ffmpeg process at all. The production exec path stays
// covered against fake ffmpeg binaries by the privacy-abort test, the spawn
// cooldown test, and the silent-ffmpeg bound test.
func TestHandleStream_FramesFromStreamSource(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withLoopingStreamSource())
	server := newTestWebServer(t, d)

	// The stream body is read past the response headers, so this request
	// carries its own context: getStream cancels when it returns, which
	// would kill the body read at once.
	streamCtx, streamCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer streamCancel()

	request, reqErr := http.NewRequestWithContext(streamCtx, http.MethodGet, server.URL+"/api/stream", http.NoBody)
	if reqErr != nil {
		t.Fatalf("new stream request: %v", reqErr)
	}

	resp, doErr := server.Client().Do(request)
	if doErr != nil {
		t.Fatalf("GET /api/stream: %v", doErr)
	}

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

	received := make([]byte, 1024)
	if _, readErr := io.ReadFull(resp.Body, received); readErr != nil {
		t.Fatalf("read streamed bytes: %v", readErr)
	}

	if !bytes.Contains(received, testJPEGFrame) {
		t.Error("streamed body did not carry the fixture frame")
	}

	snapshot := getStream(t, server.URL+"/api/snapshot")
	defer snapshot.Body.Close()

	assertStatusCode(t, snapshot, http.StatusOK)

	frame, bodyErr := io.ReadAll(snapshot.Body)
	if bodyErr != nil {
		t.Fatalf("read snapshot body: %v", bodyErr)
	}

	if string(frame) != string(testJPEGFrame) {
		t.Errorf("snapshot body = %x, want the latest pumped frame %x", frame, testJPEGFrame)
	}
}

func TestHandleStream_RefusedInPrivacyMode(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev)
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

	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev)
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

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	server := newTestWebServer(t, d)

	resp := getStream(t, server.URL+"/api/snapshot")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)
}

func TestHandleSnapshot_WithFrame(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	d.lastFrame.Set([]byte{0xFF, 0xD8, 0x42, 0xFF, 0xD9})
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

// stalledWriter is the client end of a wedged stream: its first Write blocks
// until SetWriteDeadline hands it a deadline, and it fails like the transport
// does once that deadline is in the past. With the server-wide WriteTimeout
// disabled, this is the only thing that can end a stalled stream write.
type stalledWriter struct {
	header http.Header

	writeEntered chan struct{}
	enterOnce    sync.Once
	abortWrite   chan struct{}
	abortOnce    sync.Once

	mu       sync.Mutex
	status   int
	deadline time.Time
	writeErr error
}

func newStalledWriter() *stalledWriter {
	return &stalledWriter{
		header:       make(http.Header),
		writeEntered: make(chan struct{}),
		abortWrite:   make(chan struct{}),
	}
}

func (w *stalledWriter) Header() http.Header { return w.header }

func (w *stalledWriter) WriteHeader(status int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.status = status
}

// Write wedges the stream pump the way a slow client does and reports the
// transport failure a past write deadline produces.
func (w *stalledWriter) Write(_ []byte) (int, error) {
	w.enterOnce.Do(func() { close(w.writeEntered) })

	<-w.abortWrite

	err := fmt.Errorf("stalled stream write aborted: %w", os.ErrDeadlineExceeded)

	w.mu.Lock()
	w.writeErr = err
	w.mu.Unlock()

	return 0, err
}

func (w *stalledWriter) Flush() {}

// SetWriteDeadline unblocks the wedged Write and records when it was set, so
// the test can tell a past privacy deadline from any other release.
func (w *stalledWriter) SetWriteDeadline(deadline time.Time) error { //nolint:unparam // ResponseController contract
	w.mu.Lock()
	w.deadline = deadline
	w.mu.Unlock()

	w.abortOnce.Do(func() { close(w.abortWrite) })

	return nil
}

func (w *stalledWriter) writeEnteredStream() <-chan struct{} { return w.writeEntered }

func (w *stalledWriter) streamStatus() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.status
}

func (w *stalledWriter) writeDeadline() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.deadline
}

func (w *stalledWriter) stalledWriteError() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.writeErr
}

// fakeFFmpegPidfileScript is the stalled-writer stand-in: it records its shell
// PID, prints two minimal JPEG frames — one feeds the handler's first-frame
// probe, the second lets the pump reach its part write — and idles until killed.
func fakeFFmpegPidfileScript(pidFile string) string {
	return `#!/bin/sh
echo $$ > ` + pidFile + `
printf '\377\330\377\340\003\030\120\057\377\331'
printf '\377\330\377\340\003\030\120\057\377\331'
while :; do sleep 1; done
`
}

// withPidfileFakeFFmpeg puts the pidfile-recording scripted ffmpeg first on
// PATH, so the privacy-abort test runs without a real ffmpeg or video node.
func withPidfileFakeFFmpeg(t *testing.T, pidFile string) {
	t.Helper()

	binDir := t.TempDir()
	scriptPath := filepath.Join(binDir, ffmpegBin)

	writeErr := os.WriteFile(scriptPath, []byte(fakeFFmpegPidfileScript(pidFile)), 0o700)
	if writeErr != nil {
		t.Fatalf("write pidfile fake ffmpeg: %v", writeErr)
	}

	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestHandleStream_PrivacyChangeUnblocksStalledWriter pins the privacy abort
// for a stream wedged on a slow client: with the server-wide WriteTimeout
// disabled, a mid-stream privacy flip must set a past write deadline that
// aborts the stalled write in place, return the handler with the stream
// semaphore released, and reap the ffmpeg behind the stream.
func TestHandleStream_PrivacyChangeUnblocksStalledWriter(t *testing.T) { //nolint:paralleltest // t.Setenv PATH
	pidFile := filepath.Join(t.TempDir(), "fake-ffmpeg.pid")
	withPidfileFakeFFmpeg(t, pidFile)

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	webSrv := &webServer{daemon: d}

	writer := newStalledWriter()

	handlerDone := make(chan struct{})
	go func() {
		defer close(handlerDone)

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/stream", http.NoBody)
		webSrv.handleStream(writer, request)
	}()

	// The stalled write proves the handler got as far as streaming: ffmpeg is
	// up, the broadcaster subscription is in place, and the pump is wedged in
	// its first part write.
	select {
	case <-writer.writeEnteredStream():
	case <-time.After(2 * time.Second):
		t.Fatal("stream never reached its first stalled write")
	}

	d.mu.Lock()
	d.state.Camera = pixy.DesiredPrivacy
	d.mu.Unlock()
	d.broadcastStateChanged()

	select {
	case <-handlerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("privacy broadcast did not unblock the stalled stream handler")
	}

	if status := writer.streamStatus(); status != http.StatusOK {
		t.Errorf("stream status before the stall = %d, want %d", status, http.StatusOK)
	}

	if writeErr := writer.stalledWriteError(); !errors.Is(writeErr, os.ErrDeadlineExceeded) {
		t.Errorf("stalled write error = %v, want os.ErrDeadlineExceeded", writeErr)
	}

	if deadline := writer.writeDeadline(); deadline.IsZero() || deadline.After(time.Now()) {
		t.Errorf("write deadline = %v, want the past deadline the privacy abort set", deadline)
	}

	select {
	case <-d.streamSema:
		t.Error("stream semaphore held after the privacy abort")
	default:
	}

	pidData, readErr := os.ReadFile(pidFile)
	if readErr != nil {
		t.Fatalf("read fake ffmpeg pid file: %v", readErr)
	}

	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(pidData)))
	if parseErr != nil {
		t.Fatalf("parse fake ffmpeg pid %q: %v", pidData, parseErr)
	}

	if probeErr := syscall.Kill(pid, 0); !errors.Is(probeErr, syscall.ESRCH) {
		t.Errorf("fake ffmpeg pid %d outlived the privacy abort: %v", pid, probeErr)
	}
}
