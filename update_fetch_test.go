//go:build linux

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
)

// These tests exercise the wrapper functions fetchLatestReleaseFeed and
// fetchReleaseCompare through their only test-reachable seam: the package
// level updateHTTPClient. Overriding a package var is process-global state,
// so none of them may run in parallel.

// overrideUpdateHTTPClient points the wrappers at server: every request is
// retargeted to the test server's URL regardless of the original host.
func overrideUpdateHTTPClient(t *testing.T, server *httptest.Server) {
	t.Helper()

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}

	transport := &retargetTransport{base: server.Client().Transport, target: serverURL}
	previous := updateHTTPClient
	updateHTTPClient = &http.Client{Transport: transport, Timeout: updateFetchTimeout}

	t.Cleanup(func() { updateHTTPClient = previous })
}


type retargetTransport struct {
	base   http.RoundTripper
	target *url.URL
}

func (r *retargetTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	retargeted := req.Clone(req.Context())
	retargeted.URL.Scheme = r.target.Scheme
	retargeted.URL.Host = r.target.Host
	retargeted.Host = r.target.Host

	return r.base.RoundTrip(retargeted)
}

func newFeedJSONServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()

	return newJSONServer(t, status, body)
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_Success(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusOK, `{"tag_name":"v0.8.0","html_url":"https://example.com/v0.8.0"}`)
	overrideUpdateHTTPClient(t, server)

	release, err := fetchLatestReleaseFeed(context.Background())
	if err != nil {
		t.Fatalf("fetchLatestReleaseFeed: unexpected error: %v", err)
	}

	if release.TagName != "v0.8.0" || release.HTMLURL != "https://example.com/v0.8.0" {
		t.Errorf("release = %+v, want v0.8.0 + example URL", release)
	}
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_HTTP403(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusForbidden, `{"message":"forbidden"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 403, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_HTTP404(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusNotFound, `{"message":"not found"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 404, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_HTTP429(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusTooManyRequests, `{"message":"rate limited"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 429, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_HTTP500(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusInternalServerError, `{"message":"boom"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 500, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_MalformedJSON(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusOK, `not-json{`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected decode error, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.decode")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_TransportError(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusOK, `{}`)
	overrideUpdateHTTPClient(t, server)
	server.Close()

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected transport error for a closed listener, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchLatestReleaseFeed_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	server := newFeedJSONServer(t, http.StatusOK, `{}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(ctx)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for a cancelled context, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_Success(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusOK, `{"status":"behind","behind_by":5}`)
	overrideUpdateHTTPClient(t, server)

	compare, err := fetchReleaseCompare(context.Background(), "v0.6.0", strings.Repeat("ab12", 10))
	if err != nil {
		t.Fatalf("fetchReleaseCompare: unexpected error: %v", err)
	}

	if compare.Status != "behind" || compare.BehindBy != 5 {
		t.Errorf("compare = %+v, want behind by 5", compare)
	}
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_HTTP403(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusForbidden, `{"message":"rate limited"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for 403, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_HTTP404(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusNotFound, `{"message":"not found"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for 404, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_HTTP500(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusInternalServerError, `{"message":"boom"}`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for 500, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_MalformedJSON(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusOK, `{invalid`)
	overrideUpdateHTTPClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected decode error, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.decode")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_TransportError(t *testing.T) {
	server := newFeedJSONServer(t, http.StatusOK, `{}`)
	overrideUpdateHTTPClient(t, server)
	server.Close()

	_, err := fetchReleaseCompare(context.Background(), "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected transport error for a closed listener, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestFetchReleaseCompare_ContextDeadlineExceeded(t *testing.T) {
	blocked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(blocked.Close)
	overrideUpdateHTTPClient(t, blocked)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	t.Cleanup(cancel)

	_, err := fetchReleaseCompare(ctx, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for an expired deadline, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}
