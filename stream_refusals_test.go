//go:build linux

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/httputil"
)

// TestStreamRefusals_AreTheHandlerAnswers keeps the getStream document and
// the handler in sync: every refusal the handler answers in a reachable test
// scenario is in streamRefusals, every entry of streamRefusals is in the
// description, and the codes the shared capture retired are not.
func TestStreamRefusals_AreTheHandlerAnswers(t *testing.T) { //nolint:paralleltest // t.Setenv PATH
	description := streamDescription()

	documented := map[string]bool{}

	for _, refusal := range streamRefusals {
		code := problemFor(refusal.err).Code
		documented[code] = true

		if !strings.Contains(description, "`"+code+"`") {
			t.Errorf("getStream description does not name %s", code)
		}
	}

	for _, retired := range []string{"stream.in_use", "stream.retry_cooldown"} {
		if strings.Contains(description, retired) {
			t.Errorf("getStream description still names the retired %s", retired)
		}
	}

	answered := make([]string, 0, len(streamRefusals))

	offline := newIntegrationDaemon(t)
	answered = append(answered, streamAnswerCode(t, offline))

	privacy := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev)
	answered = append(answered, streamAnswerCode(t, privacy))

	withDyingFFmpeg(t)

	answered = append(answered, streamAnswerCode(t, newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)))

	withNoFFmpeg(t)

	answered = append(answered, streamAnswerCode(t, newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)))

	for _, code := range answered {
		if !documented[code] {
			t.Errorf("the handler answered %s, which streamRefusals does not document", code)
		}
	}

	want := []string{"stream.no_device", "stream.privacy", "stream.no_first_frame", "stream.ffmpeg_missing"}
	if strings.Join(answered, ",") != strings.Join(want, ",") {
		t.Errorf("answered codes = %v, want %v", answered, want)
	}
}

// streamAnswerCode runs one stream request and returns the refusal code.
func streamAnswerCode(t *testing.T, d *Daemon) string {
	t.Helper()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/stream", http.NoBody)

	(&webServer{daemon: d}).handleStream(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("stream answered %d, want 503", recorder.Code)
	}

	body := recorder.Body.String()

	for _, refusal := range append(streamRefusals, streamRefusal{err: errStreamNoFrame}) {
		if code := problemFor(refusal.err).Code; strings.Contains(body, `"code":"`+code+`"`) {
			return code
		}
	}

	return "unknown:" + body
}

// TestViewerController_ReachesThroughTheRecorder pins why viewerController
// exists: the logging middleware wraps the connection in an
// httputil.ResponseRecorder without Unwrap, and a controller of the recorder
// itself cannot set the write deadline that aborts a stalled viewer.
func TestViewerController_ReachesThroughTheRecorder(t *testing.T) {
	t.Parallel()

	writer := newStalledWriter()
	recorder := &httputil.ResponseRecorder{ResponseWriter: writer}

	if err := http.NewResponseController(recorder).SetWriteDeadline(time.Now()); err == nil {
		t.Log("the recorder now supports deadlines itself; viewerController may unwrap less")
	}

	if err := viewerController(recorder).SetWriteDeadline(time.Now()); err != nil {
		t.Fatalf("viewerController(recorder).SetWriteDeadline: %v", err)
	}

	if writer.writeDeadline().IsZero() {
		t.Error("the deadline did not reach the connection behind the recorder")
	}
}
