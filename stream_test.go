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
	"slices"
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

// openStreamRequest opens /api/stream with a context of its own: the body is
// read past the response headers, so it must outlive the helper.
func openStreamRequest(t *testing.T, server *httptest.Server) *http.Response {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	request, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/stream", http.NoBody)
	if reqErr != nil {
		t.Fatalf("new stream request: %v", reqErr)
	}

	resp, doErr := server.Client().Do(request)
	if doErr != nil {
		t.Fatalf("GET /api/stream: %v", doErr)
	}

	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

// readUntilContains reads body until it has seen want, bounded by the request context.
func readUntilContains(t *testing.T, body io.Reader, want []byte) {
	t.Helper()

	var seen []byte

	chunk := make([]byte, 512)

	for !bytes.Contains(seen, want) {
		n, err := body.Read(chunk)
		seen = append(seen, chunk[:n]...)

		if err != nil {
			t.Fatalf("stream ended before %x arrived: %v", want, err)
		}
	}
}

// readUntilFrameAfter reads body until it carried a counted frame with an
// index above after, and reports that index. The hub drops frames by design
// (one frame per viewer, overwritten), so an exact index may never arrive:
// a frame captured after the caller's mark is what proves the viewer is
// still served.
func readUntilFrameAfter(t *testing.T, body io.Reader, after uint64) uint64 {
	t.Helper()

	var (
		seen    []byte
		scanned int
	)

	chunk := make([]byte, 512)

	for {
		for offset := scanned; offset+countedFrameLen <= len(seen); offset++ {
			if index, ok := countedIndex(seen[offset : offset+countedFrameLen]); ok && index > after {
				return index
			}
		}

		// A frame cut in half at the end of seen is completed by the next read.
		scanned = max(0, len(seen)-countedFrameLen+1)

		n, err := body.Read(chunk)
		seen = append(seen, chunk[:n]...)

		if err != nil {
			t.Fatalf("stream ended before a frame after %d arrived: %v", after, err)
		}
	}
}

// withScriptedStreamSource puts a scriptedSource behind the openStream seam.
func withScriptedStreamSource(source *scriptedSource) testDaemonOption {
	return func(d *Daemon) {
		d.deps.openStream = source.open
	}
}

// TestHandleStream_ConcurrentViewersShareOneCapture pins issue #4 through the
// real handler: three viewers stream at once, all get 200 and frames, and the
// capture source was opened once. A viewer leaving does not end the others.
func TestHandleStream_ConcurrentViewersShareOneCapture(t *testing.T) {
	t.Parallel()

	source := &scriptedSource{}
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withScriptedStreamSource(source))
	server := newTestWebServer(t, d)

	// openStreamRequest closes each body in its t.Cleanup.
	viewers := make([]*http.Response, 0, 3)
	for range 3 {
		viewers = append(viewers, openStreamRequest(t, server)) //nolint:bodyclose // closed in its cleanup
	}

	for _, resp := range viewers {
		assertStatusCode(t, resp, http.StatusOK)
		readUntilContains(t, resp.Body, []byte("Content-Type: image/jpeg"))
	}

	if opens := source.opens.Load(); opens != 1 {
		t.Errorf("source opened %d times for three viewers, want 1", opens)
	}

	_ = viewers[0].Body.Close()

	eventually(t, "the hub drops the closed viewer", func() bool {
		return d.frameHub().SubscriberCount() == len(viewers)-1
	})

	// The hub drops frames by design, so the next index may be replaced by
	// a newer one: any frame captured after the leaving viewer was dropped
	// proves the remaining viewer is still served.
	before := source.emitted.Load()

	readUntilFrameAfter(t, viewers[1].Body, before)

	if opens := source.opens.Load(); opens != 1 {
		t.Errorf("a leaving viewer restarted the capture (%d opens)", opens)
	}

	if maxLive := source.maxLive.Load(); maxLive != 1 {
		t.Errorf("sources alive at once = %d, want 1", maxLive)
	}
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

	// The source loops one frame; the hub sends it once and holds repeats
	// back. The part must arrive closed by the next boundary: a browser
	// renders a multipart part only once that boundary is there, so a part
	// left open would never show while the source repeats.
	partHeader := "Content-Type: image/jpeg\r\nContent-Length: " + strconv.Itoa(len(testJPEGFrame)) + "\r\n\r\n"
	wantPart := slices.Concat(
		[]byte(mjpegOpeningBoundary+partHeader),
		testJPEGFrame,
		[]byte(mjpegPartEnd),
	)
	readUntilContains(t, resp.Body, wantPart)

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

// TestHandleStream_StaticSourceRepeatsTheLastFrameMarked pins the keepalive:
// the hub sends only new frames, so a static source would leave a viewer with
// one part and then silence, which a browser never finishes loading. The last
// frame is re-sent every streamRepeatInterval, marked with mjpegRepeatHeader.
func TestHandleStream_StaticSourceRepeatsTheLastFrameMarked(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, withLoopingStreamSource())
	server := newTestWebServer(t, d)

	resp := openStreamRequest(t, server) //nolint:bodyclose // closed in its cleanup
	assertStatusCode(t, resp, http.StatusOK)

	repeatPart := slices.Concat(
		[]byte("Content-Type: image/jpeg\r\n"+mjpegRepeatHeader+": 1\r\nContent-Length: "+
			strconv.Itoa(len(testJPEGFrame))+"\r\n\r\n"),
		testJPEGFrame,
		[]byte(mjpegPartEnd),
	)

	start := time.Now()

	readUntilContains(t, resp.Body, repeatPart)

	if elapsed := time.Since(start); elapsed > streamRepeatInterval+2*time.Second {
		t.Errorf("the marked repeat took %v, want about %v", elapsed, streamRepeatInterval)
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

	if d.frameHub().Capturing() || d.frameHub().SubscriberCount() != 0 {
		t.Error("the hub captures or holds a viewer after the privacy refusal")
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
// viewer detached, and reap the ffmpeg behind the shared capture.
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

	setCameraMode(d, pixy.DesiredPrivacy)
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

	if d.frameHub().Capturing() || d.frameHub().SubscriberCount() != 0 {
		t.Error("the hub captures or holds a viewer after the privacy abort")
	}

	if !awaitCaptureReaped(d.frameHub()) {
		t.Fatal("the capture behind the stream was not reaped after the privacy abort")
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
