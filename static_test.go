//go:build linux

package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	static "github.com/larsartmann/go-datastar/static"
)

// wantDatastarVersion is the pinned upstream DataStar client version the
// daemon must serve; it must match the library module's pin so the served
// bundle and the wire-format expectations can never drift apart silently.
const wantDatastarVersion = "1.0.4"

// DataStar JS bundles are immutable per version — a week of browser caching
// keeps reloads cheap without risking a stale client after an upgrade deploy.
// Tests run as the "dev" build, so the served header is this dev variant; on
// release builds (buildVersion != "dev") staticCacheControl appends
// ", immutable" — pinned by TestStaticCacheControl in middleware_test.go.
const wantDatastarCacheControl = "public, max-age=604800"

// TestStaticDatastarBundle asserts the DataStar JS bundle served by the daemon
// matches the pinned library module: the pin agrees on the version, and
// GET /static/datastar.js returns a byte-identical bundle with immutable-asset
// caching headers.
func TestStaticDatastarBundle(t *testing.T) {
	t.Parallel()

	t.Run("version", func(t *testing.T) {
		t.Parallel()

		if static.Version != wantDatastarVersion {
			t.Errorf("static.Version = %q, want %q", static.Version, wantDatastarVersion)
		}

		// The minified bundle starts with a header comment naming its version
		// ("// Datastar v1.0.4"), so the pin must appear in the first bytes.
		bundle := static.Bytes()

		head := string(bundle[:min(300, len(bundle))])
		if !strings.Contains(head, static.Version) {
			t.Errorf("bundle header %q does not contain version %q", head, static.Version)
		}
	})

	t.Run("route", func(t *testing.T) {
		t.Parallel()

		// Serving a static file never touches hardware, but the repo rule is
		// to inject noops for every HID/V4L2 dependency so test daemons stay
		// hardware-independent on machines with real devices.
		d := newTestDaemon(
			t,
			pixy.DesiredPrivacy,
			"",
			"",
			withNoopTracking(),
			withNoopAudio(),
			withNoopV4L2(),
			withNoopParsePTZ(),
		)
		mux := newWebMux(&webServer{daemon: d})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/static/datastar.js", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /static/datastar.js status = %d, want %d (body: %.200s)",
				rec.Code, http.StatusOK, rec.Body.String())
		}

		if !bytes.Equal(rec.Body.Bytes(), static.Bytes()) {
			t.Errorf("served bundle length = %d, want embedded library bundle length %d",
				rec.Body.Len(), len(static.Bytes()))
		}

		if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/javascript") {
			t.Errorf("Content-Type = %q, want prefix %q", contentType, "text/javascript")
		}

		if cacheControl := rec.Header().Get("Cache-Control"); cacheControl != wantDatastarCacheControl {
			t.Errorf("Cache-Control = %q, want %q", cacheControl, wantDatastarCacheControl)
		}
	})
}
