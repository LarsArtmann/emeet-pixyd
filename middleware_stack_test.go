//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/httputil"
)

// The literals below are the exact values the hand-rolled middleware set
// before httputil replaced it; the public header contract must not drift.
const (
	wantContentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
		"style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
		"connect-src 'self'; frame-ancestors 'none'"
	wantXContentTypeOptions = "nosniff"
	wantXFrameOptions       = "DENY"
	wantReferrerPolicy      = "no-referrer"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// okBodyHandler writes a bare "ok" body with an implicit 200 status. It is
// defined locally so this file does not depend on helpers in
// middleware_test.go, which is rewritten independently.
func okBodyHandler() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
}

// newStackHandler builds the httputil-based stack via newHTTPMiddlewareStack,
// failing the test if construction or validation errors. Recovery is the
// outermost middleware of the built stack; the first entry added wraps
// everything else.
func newStackHandler(t *testing.T, logger *slog.Logger, next http.Handler) http.Handler {
	t.Helper()

	// newHTTPMiddlewareStack is defined in http.go. Linting this file alone
	// makes golangci-lint type-check it standalone and report the call below
	// as "undefined", even though whole-package vet, tests, and lint all pass.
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

// serveCapturingPanic serves req through handler inside a recovering wrapper,
// returning the recorder and any panic value that escapes handler.
func serveCapturingPanic(
	handler http.Handler,
	req *http.Request,
) (*httptest.ResponseRecorder, any) {
	var recovered any

	rec := httptest.NewRecorder()

	func() {
		defer func() {
			if r := recover(); r != nil {
				recovered = r
			}
		}()

		handler.ServeHTTP(rec, req)
	}()

	return rec, recovered
}

func TestMiddlewareStack_SecurityHeadersExact(t *testing.T) {
	t.Parallel()

	wantSecurityHeaders := map[string]string{
		"X-Content-Type-Options":  wantXContentTypeOptions,
		"X-Frame-Options":         wantXFrameOptions,
		"Referrer-Policy":         wantReferrerPolicy,
		"Content-Security-Policy": wantContentSecurityPolicy,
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

			stacked := newStackHandler(t, discardLogger(), okBodyHandler())

			req := httptest.NewRequestWithContext(context.Background(), tt.method, tt.path, nil)

			rec := httptest.NewRecorder()
			stacked.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			if got := rec.Body.String(); got != "ok" {
				t.Errorf("body = %q, want %q", got, "ok")
			}

			for key, want := range wantSecurityHeaders {
				if got := rec.Header().Get(key); got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}

			if got := rec.Header().Get("X-Request-ID"); got == "" {
				t.Error("X-Request-ID is empty, want present and non-empty")
			}

			// The stack must add no header beyond the four pinned security
			// headers and its own X-Request-ID. Content-Type, Date, and
			// Content-Length are transport-owned: the real net/http server sets
			// them (and Go 1.27's httptest.ResponseRecorder emulates Content-Type
			// sniffing on Write), so they do not originate in the stack.
			for name := range headerNames(rec.Header()) {
				switch name {
				case "X-Request-Id", "Content-Type", "Date", "Content-Length",
					"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy":
					continue
				}

				t.Errorf("stack sets unexpected header %q", name)
			}
		})
	}
}

func TestMiddlewareStack_RequestIDEcho(t *testing.T) {
	t.Parallel()

	stacked := newStackHandler(t, discardLogger(), okBodyHandler())

	t.Run("echoes incoming id", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"/api/status",
			nil,
		)
		req.Header.Set("X-Request-ID", "abc-123")

		rec := httptest.NewRecorder()
		stacked.ServeHTTP(rec, req)

		if got := rec.Header().Get("X-Request-ID"); got != "abc-123" {
			t.Errorf("X-Request-ID = %q, want %q", got, "abc-123")
		}
	})

	t.Run("generates distinct non-empty ids", func(t *testing.T) {
		t.Parallel()

		// The httputil default generator combines a timestamp, an atomic
		// monotonic counter, and a random tail, so back-to-back requests get
		// distinct IDs without any sleeping.
		firstReq := httptest.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"/api/status",
			nil,
		)

		first := httptest.NewRecorder()
		stacked.ServeHTTP(first, firstReq)

		secondReq := httptest.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"/api/status",
			nil,
		)

		second := httptest.NewRecorder()
		stacked.ServeHTTP(second, secondReq)

		firstID := first.Header().Get("X-Request-ID")
		secondID := second.Header().Get("X-Request-ID")

		if firstID == "" || secondID == "" {
			t.Errorf("generated IDs must be non-empty, got %q and %q", firstID, secondID)
		}

		if firstID == secondID {
			t.Errorf("generated the same ID twice: %q", firstID)
		}
	})
}

func TestMiddlewareStack_Recovery(t *testing.T) {
	t.Parallel()

	t.Run("ordinary panic becomes 500 and logs panic recovered", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		stacked := newStackHandler(
			t,
			slog.New(slog.NewTextHandler(&buf, nil)),
			http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
				panic(errors.New("boom"))
			}),
		)

		req := httptest.NewRequestWithContext(
			context.Background(),
			http.MethodPost,
			"/api/track",
			nil,
		)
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

		stacked := newStackHandler(
			t,
			slog.New(slog.NewTextHandler(&buf, nil)),
			http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
				panic(http.ErrAbortHandler)
			}),
		)

		req := httptest.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"/api/status",
			nil,
		)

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
			t.Error(
				"Validate() = nil error, want rejection when recovery is not the outermost middleware",
			)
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
