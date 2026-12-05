//go:build linux

package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/httputil"
)

func TestSecurityMiddleware(t *testing.T) {
	t.Parallel()

	called := false
	inner := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		called = true
	})
	handler := httputil.SecurityHeaders(securityHeadersConfig)(inner)

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Error("inner handler was not called")
	}

	headers := []struct {
		key, want string
	}{
		{"Referrer-Policy", "no-referrer"},
		{"X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "DENY"},
		{
			"Content-Security-Policy",
			"default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'",
		},
	}
	for _, h := range headers {
		got := rec.Header().Get(h.key)
		if got != h.want {
			t.Errorf("%s = %q, want %q", h.key, got, h.want)
		}
	}
}

func TestSecurityMiddleware_NoExtras(t *testing.T) {
	t.Parallel()

	inner := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})
	handler := httputil.SecurityHeaders(securityHeadersConfig)(inner)

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	// securityHeadersConfig enables exactly these four headers; nothing
	// else (HSTS, Permissions-Policy, ...) may leak onto the response.
	wantKeys := []string{
		"Content-Security-Policy",
		"Referrer-Policy",
		"X-Content-Type-Options",
		"X-Frame-Options",
	}

	got := rec.Header()
	if len(got) != len(wantKeys) {
		t.Errorf("response has %d headers, want exactly %d: %v", len(got), len(wantKeys), got)
	}

	for _, key := range wantKeys {
		if got.Get(key) == "" {
			t.Errorf("expected security header %s missing", key)
		}
	}

	for _, key := range []string{"Strict-Transport-Security", "Permissions-Policy"} {
		if v := got.Get(key); v != "" {
			t.Errorf("%s = %q, want absent", key, v)
		}
	}
}

func runRequestIDMiddleware(t *testing.T, req *http.Request) string {
	t.Helper()

	var capturedID string

	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		capturedID = w.Header().Get("X-Request-ID")
	})
	h := httputil.RequestID(httputil.DefaultRequestIDConfig())(inner)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return capturedID
}

func TestRequestIDMiddleware_Generated(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	capturedID := runRequestIDMiddleware(t, req)

	// httputil generates a 32-char time-ordered hex ID, so we only pin
	// non-emptiness here; the legacy nanosecond-timestamp format is gone.
	if capturedID == "" {
		t.Error("X-Request-ID should be generated when not provided")
	}
}

func TestRequestIDMiddleware_Passthrough(t *testing.T) {
	t.Parallel()

	rid := "test-request-id-12345"

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	req.Header.Set("X-Request-ID", rid)
	capturedID := runRequestIDMiddleware(t, req)

	if capturedID != rid {
		t.Errorf("X-Request-ID = %q, want %q", capturedID, rid)
	}
}

func okHandler() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
}

// TestStaticCacheControl pins the Cache-Control decision for static assets:
// release builds may cache immutably (the assets are version-pinned), while
// the "dev" build keeps plain max-age so edited assets are re-fetched. The
// helper takes the version explicitly because flipping the package-level
// buildVersion in a parallel test would race with handlers that read it.
func TestStaticCacheControl(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		buildVersion string
		want         string
	}{
		{"dev build keeps plain max-age", "dev", "public, max-age=604800"},
		{"release build pins immutable", "v0.6.0", "public, max-age=604800, immutable"},
		{"dirty release build pins immutable", "v0.6.0-dirty", "public, max-age=604800, immutable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := staticCacheControl(tt.buildVersion); got != tt.want {
				t.Errorf("staticCacheControl(%q) = %q, want %q", tt.buildVersion, got, tt.want)
			}
		})
	}
}

func TestCachingFS(t *testing.T) {
	t.Parallel()

	cfs := cachingFS{handler: okHandler()}

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/static/test.js", nil)
	rec := httptest.NewRecorder()
	cfs.ServeHTTP(rec, req)

	// Tests run as the "dev" build (buildVersion == "dev"), so the end-to-end
	// header is the dev variant; both build variants are pinned by
	// TestStaticCacheControl above.
	cc := rec.Header().Get("Cache-Control")
	if cc != staticCacheControl(buildVersion) {
		t.Errorf("Cache-Control = %q, want %q", cc, staticCacheControl(buildVersion))
	}
}

func TestLoggingMiddleware_CapturesStatus(t *testing.T) {
	t.Parallel()

	var capturedStatus int

	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		capturedStatus = http.StatusNotFound
	})
	handler := httputil.Logging(slog.New(slog.DiscardHandler))(inner)

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if capturedStatus != http.StatusNotFound {
		t.Errorf("inner handler saw status %d, want %d", capturedStatus, http.StatusNotFound)
	}

	if rec.Code != http.StatusNotFound {
		t.Errorf("recorder status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestLoggingMiddleware_DefaultStatusOK(t *testing.T) {
	t.Parallel()

	inner := okHandler()
	handler := httputil.Logging(slog.New(slog.DiscardHandler))(inner)

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 when WriteHeader not called, got %d", rec.Code)
	}
}

func TestLoggingMiddleware_Flusher(t *testing.T) {
	t.Parallel()

	var flushed bool

	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		f, ok := w.(http.Flusher)
		if !ok {
			t.Error("responseWriter should implement http.Flusher")

			return
		}

		_, _ = w.Write([]byte("chunk"))

		f.Flush()

		flushed = true
	})

	handler := httputil.Logging(slog.New(slog.DiscardHandler))(inner)
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/stream", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !flushed {
		t.Error("Flush() should delegate to underlying ResponseWriter")
	}
}

func TestLoggingMiddleware_LogsRequestAttributes(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, nil))

	inner := okHandler()
	handler := httputil.Logging(logger)(inner)

	req := httptest.NewRequestWithContext(context.Background(), "GET", "/logged", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	logged := buf.String()
	for _, want := range []string{"method=GET", "path=/logged", "status=200", "duration="} {
		if !strings.Contains(logged, want) {
			t.Errorf("log output missing %q; got %q", want, logged)
		}
	}
}
