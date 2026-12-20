//go:build linux

package main

import (
	"bytes"
	"encoding/json/v2"
	"log/slog"
	"net/http"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
)

// writeJSON encodes v as JSON and writes it with the given status and
// content type. Buffers before writing headers so a failed encode doesn't
// commit a success status.
func writeJSON(
	w http.ResponseWriter,
	status int,
	contentType string,
	v any,
) error { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	var buf bytes.Buffer

	err := json.MarshalWrite(&buf, v)
	if err != nil {
		return errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"http.encode_json",
			"encode "+contentType+" response (status %d)",
			status,
		)
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)

	if _, writeErr := buf.WriteTo(w); writeErr != nil {
		slog.Debug("JSON response write failed", "status", status, "err", writeErr)
	}

	return nil
}

// writeProblem writes the HTTP API's error body: a Problem document.
func writeProblem(w http.ResponseWriter, problem *Problem) error {
	return writeJSON(w, problem.Status, problemContentType, problem)
}

// respondWithProblem writes an error body and debug-logs a failed write: the
// client is usually gone by then, so there is nothing left to report to.
func respondWithProblem(w http.ResponseWriter, problem *Problem) {
	if err := writeProblem(w, problem); err != nil {
		slog.Debug("problem response write failed", "err", err)
	}
}

//nolint:gochecknoglobals // the four headers the hand-rolled middleware set before httputil, unchanged
var securityHeadersConfig = func() httputil.SecurityHeadersConfig {
	cfg := httputil.DefaultSecurityHeadersConfig()
	cfg.ReferrerPolicy = "no-referrer"
	cfg.ContentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
		"style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
		"connect-src 'self'; frame-ancestors 'none'"

	return cfg
}()

// newHTTPMiddlewareStack builds the named replacement for the hand-rolled
// chain above; the first entry is the outermost wrapper.
func newHTTPMiddlewareStack(
	logger *slog.Logger,
) (*httputil.MiddlewareStack, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	if err := securityHeadersConfig.Validate(); err != nil {
		return nil, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"http.middleware_stack",
			"validate security headers config",
		)
	}

	stack := httputil.NewMiddlewareStack()

	for _, entry := range []struct {
		name       string
		middleware httputil.Middleware
	}{
		{httputil.MiddlewareRecovery, httputil.Recovery(logger)},
		{"request_id", httputil.RequestID(httputil.DefaultRequestIDConfig())},
		{"logging", httputil.Logging(logger)},
		{"security_headers", httputil.SecurityHeaders(securityHeadersConfig)},
	} {
		if err := stack.Add(entry.name, entry.middleware); err != nil {
			return nil, errorfamily.Wrapf(
				err,
				errorfamily.Classify(err),
				"http.middleware_stack",
				"add %q middleware",
				entry.name,
			)
		}
	}

	if err := stack.Validate(); err != nil {
		return nil, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"http.middleware_stack",
			"validate middleware stack",
		)
	}

	return stack, nil
}
