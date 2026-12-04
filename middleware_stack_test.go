//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/httputil"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// legacyMiddlewareChain reproduces the hand-rolled chain that the httputil
// stack replaces: request ID outermost, then logging, then security headers.
func legacyMiddlewareChain(logger *slog.Logger, next http.Handler) http.Handler {
	return chain(requestIDMiddleware, loggingMiddlewareFactory(logger), securityHeadersMiddleware)(next)
}

// newStackHandler builds the httputil-based stack via newHTTPMiddlewareStack,
// failing the test if construction or validation errors.
func newStackHandler(t *testing.T, logger *slog.Logger, next http.Handler) http.Handler {
	t.Helper()

	stack, err := newHTTPMiddlewareStack(logger)
	if err != nil {
		t.Fatalf("newHTTPMiddlewareStack() error = %v", err)
	}

	return stack.Build(next)
}

// headerNames returns the set of header names present on h.
func headerNames(h http.Header) map[string]struct{} {
	names := make(map[string]struct{}, len(h))

	for name := range h {
		names[name] = struct{}{}
	}

	return names
}

// serveCapturingPanic serves req through h inside a recovering wrapper,
// returning the recorder and any panic value that escapes h.
func serveCapturingPanic(h http.Handler, req *http.Request) (rec *httptest.ResponseRecorder, recovered any) {
	defer func() {
		if r := recover(); r != nil {
			recovered = r
		}
	}()

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec, nil
}

func TestMiddlewareStack_HeaderParityWithLegacy(t *testing.T) {
	t.Parallel()

	wantSecurityHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
		"Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
			"style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
			"connect-src 'self'; frame-ancestors 'none'",
	}

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"get status", http.MethodGet, "/api/status"},
		{"post track", http.MethodPost, "/api/track"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inner := okHandler()
			legacy := legacyMiddlewareChain(discardLogger(), inner)
			stacked := newStackHandler(t, discardLogger(), inner)

			req := httptest.NewRequestWithContext(context.Background(), tt.method, tt.path, nil)

			legacyRec := httptest.NewRecorder()
			legacy.ServeHTTP(legacyRec, req)

			stackRec := httptest.NewRecorder()
			stacked.ServeHTTP(stackRec, req)

			if legacyRec.Code != http.StatusOK || stackRec.Code != http.StatusOK {
				t.Errorf("status codes = legacy %d, stack %d, want both %d", legacyRec.Code, stackRec.Code, http.StatusOK)
			}

			if got := legacyRec.Body.String(); got != "ok" {
				t.Errorf("legacy body = %q, want %q", got, "ok")
			}

			if got := stackRec.Body.String(); got != "ok" {
				t.Errorf("stack body = %q, want %q", got, "ok")
			}

			for key, want := range wantSecurityHeaders {
				legacyGot := legacyRec.Header().Get(key)
				if legacyGot != want {
					t.Errorf("legacy %s = %q, want %q", key, legacyGot, want)
				}

				stackGot := stackRec.Header().Get(key)
				if stackGot != want {
					t.Errorf("stack %s = %q, want %q", key, stackGot, want)
				}
			}

			if got := legacyRec.Header().Get("X-Request-ID"); got == "" {
				t.Error("legacy X-Request-ID is empty, want present and non-empty")
			}

			if got := stackRec.Header().Get("X-Request-ID"); got == "" {
				t.Error("stack X-Request-ID is empty, want present and non-empty")
			}

			// The replacement stack must not add headers the legacy chain
			// does not set. Date and Content-Length are transport-owned and
			// X-Request-ID is asserted separately above.
			legacyNames := headerNames(legacyRec.Header())

			for name := range headerNames(stackRec.Header()) {
				switch name {
				case "X-Request-ID", "Date", "Content-Length":
					continue
				}

				if _, found := legacyNames[name]; !found {
					t.Errorf("stack sets header %q that the legacy chain does not set", name)
				}
			}
		})
	}
}

func TestMiddlewareStack_RequestIDEcho(t *testing.T) {
	t.Parallel()

	legacy := legacyMiddlewareChain(discardLogger(), okHandler())
	stacked := newStackHandler(t, discardLogger(), okHandler())

	t.Run("echoes incoming id on both stacks", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/status", nil)
		req.Header.Set("X-Request-ID", "abc-123")

		legacyRec := httptest.NewRecorder()
		legacy.ServeHTTP(legacyRec, req)

		stackRec := httptest.NewRecorder()
		stacked.ServeHTTP(stackRec, req)

		if got := legacyRec.Header().Get("X-Request-ID"); got != "abc-123" {
			t.Errorf("legacy X-Request-ID = %q, want %q", got, "abc-123")
		}

		if got := stackRec.Header().Get("X-Request-ID"); got != "abc-123" {
			t.Errorf("stack X-Request-ID = %q, want %q", got, "abc-123")
		}
	})

	t.Run("generates distinct non-empty ids on both stacks", func(t *testing.T) {
		t.Parallel()

		// A short sleep between requests guarantees the legacy middleware's
		// UnixNano IDs differ; the httputil default generator is unique
		// across the process regardless.
		time.Sleep(time.Millisecond)

		firstReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/status", nil)

		legacyFirst := httptest.NewRecorder()
		legacy.ServeHTTP(legacyFirst, firstReq)

		stackFirst := httptest.NewRecorder()
		stacked.ServeHTTP(stackFirst, firstReq)

		time.Sleep(time.Millisecond)

		secondReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/status", nil)

		legacySecond := httptest.NewRecorder()
		legacy.ServeHTTP(legacySecond, secondReq)

		stackSecond := httptest.NewRecorder()
		stacked.ServeHTTP(stackSecond, secondReq)

		legacyFirstID := legacyFirst.Header().Get("X-Request-ID")
		legacySecondID := legacySecond.Header().Get("X-Request-ID")

		if legacyFirstID == "" || legacySecondID == "" {
			t.Errorf("legacy generated IDs must be non-empty, got %q and %q", legacyFirstID, legacySecondID)
		}

		if legacyFirstID == legacySecondID {
			t.Errorf("legacy generated the same ID twice: %q", legacyFirstID)
		}

		stackFirstID := stackFirst.Header().Get("X-Request-ID")
		stackSecondID := stackSecond.Header().Get("X-Request-ID")

		if stackFirstID == "" || stackSecondID == "" {
			t.Errorf("stack generated IDs must be non-empty, got %q and %q", stackFirstID, stackSecondID)
		}

		if stackFirstID == stackSecondID {
			t.Errorf("stack generated the same ID twice: %q", stackFirstID)
		}
	})
}

func TestMiddlewareStack_Recovery(t *testing.T) {
	t.Parallel()

	t.Run("ordinary panic becomes 500 and logs panic recovered", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		stacked := newStackHandler(t, slog.New(slog.NewTextHandler(&buf, nil)), http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			panic(errors.New("boom"))
		}))

		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/track", nil)
		rec := httptest.NewRecorder()
		stacked.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}

		if !strings.Contains(buf.String(), "panic recovered") {
			t.Errorf("log output %q does not mention %q", buf.String(), "panic recovered")
		}
	})

	// httputil.Recovery re-panics http.ErrAbortHandler unchanged so net/http's
	// own silent connection-abort path still applies. The panic is expected to
	// escape the stack, so it is served through a recovering wrapper and the
	// escaping value is asserted to be the sentinel.
	t.Run("ErrAbortHandler escapes the stack unchanged", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		stacked := newStackHandler(t, slog.New(slog.NewTextHandler(&buf, nil)), http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			panic(http.ErrAbortHandler)
		}))

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/status", nil)

		rec, recovered := serveCapturingPanic(stacked, req)

		recoveredErr, isError := recovered.(error)
		if !isError || !errors.Is(recoveredErr, http.ErrAbortHandler) {
			t.Fatalf("recovered value = %v, want http.ErrAbortHandler", recovered)
		}

		if rec.Code == http.StatusInternalServerError {
			t.Errorf("status = %d, want no 500 response for ErrAbortHandler", rec.Code)
		}

		if strings.Contains(buf.String(), "panic recovered") {
			t.Errorf("ErrAbortHandler must not be logged as recovered, got log %q", buf.String())
		}
	})
}

func TestMiddlewareStack_ValidateRejectsRecoveryNotOutermost(t *testing.T) {
	t.Parallel()

	t.Run("recovery not outermost", func(t *testing.T) {
		t.Parallel()

		logger := discardLogger()

		stack := httputil.NewMiddlewareStack()

		if err := stack.Add("logging", httputil.Logging(logger)); err != nil {
			t.Fatalf("Add(logging) error = %v", err)
		}

		if err := stack.Add(httputil.MiddlewareRecovery, httputil.Recovery(logger)); err != nil {
			t.Fatalf("Add(recovery) error = %v", err)
		}

		if err := stack.Validate(); err == nil {
			t.Error("Validate() = nil error, want rejection when recovery is not the outermost middleware")
		}
	})

	t.Run("duplicate name", func(t *testing.T) {
		t.Parallel()

		stack := httputil.NewMiddlewareStack()

		if err := stack.Add("logging", httputil.Logging(discardLogger())); err != nil {
			t.Fatalf("first Add(logging) error = %v", err)
		}

		if err := stack.Add("logging", httputil.Logging(discardLogger())); err == nil {
			t.Error("second Add(logging) = nil error, want duplicate-name rejection")
		}
	})
}
