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

// retargetClient builds a client whose transport retargets every request to
// server regardless of the original host: the tests hit the local server
// while the fetch functions keep their production URLs. Nothing global is
// swapped — the client is passed to the fetch functions explicitly.
func retargetClient(t *testing.T, server *httptest.Server) *http.Client {
	t.Helper()

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}

	transport := &retargetTransport{base: server.Client().Transport, target: serverURL}

	return &http.Client{Transport: transport, Timeout: updateFetchTimeout}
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

func TestFetchLatestReleaseFeed_Success(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusOK, `{"tag_name":"v0.8.0","html_url":"https://example.com/v0.8.0"}`)
	client := retargetClient(t, server)

	release, err := fetchLatestReleaseFeed(context.Background(), client)
	if err != nil {
		t.Fatalf("fetchLatestReleaseFeed: unexpected error: %v", err)
	}

	if release.TagName != "v0.8.0" || release.HTMLURL != "https://example.com/v0.8.0" {
		t.Errorf("release = %+v, want v0.8.0 + example URL", release)
	}
}

func TestFetchLatestReleaseFeed_HTTP403(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusForbidden, `{"message":"forbidden"}`)
	client := retargetClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background(), client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 403, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchLatestReleaseFeed_HTTP404(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusNotFound, `{"message":"not found"}`)
	client := retargetClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background(), client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 404, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchLatestReleaseFeed_HTTP429(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusTooManyRequests, `{"message":"rate limited"}`)
	client := retargetClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background(), client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 429, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchLatestReleaseFeed_HTTP500(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusInternalServerError, `{"message":"boom"}`)
	client := retargetClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background(), client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 500, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchLatestReleaseFeed_MalformedJSON(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusOK, `not-json{`)
	client := retargetClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background(), client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected decode error, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.decode")
}

func TestFetchLatestReleaseFeed_TransportError(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusOK, `{}`)
	client := retargetClient(t, server)
	server.Close()

	_, err := fetchLatestReleaseFeed(context.Background(), client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected transport error for a closed listener, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}

func TestFetchLatestReleaseFeed_ContextCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	server := newFeedJSONServer(t, http.StatusOK, `{}`)
	client := retargetClient(t, server)

	_, err := fetchLatestReleaseFeed(ctx, client)
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for a cancelled context, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}

func TestFetchReleaseCompare_Success(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusOK, `{"status":"behind","behind_by":5}`)
	client := retargetClient(t, server)

	compare, err := fetchReleaseCompare(context.Background(), client, "v0.6.0", strings.Repeat("ab12", 10))
	if err != nil {
		t.Fatalf("fetchReleaseCompare: unexpected error: %v", err)
	}

	if compare.Status != "behind" || compare.BehindBy != 5 {
		t.Errorf("compare = %+v, want behind by 5", compare)
	}
}

func TestFetchReleaseCompare_HTTP403(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusForbidden, `{"message":"rate limited"}`)
	client := retargetClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), client, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for 403, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchReleaseCompare_HTTP404(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusNotFound, `{"message":"not found"}`)
	client := retargetClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), client, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for 404, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchReleaseCompare_HTTP500(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusInternalServerError, `{"message":"boom"}`)
	client := retargetClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), client, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for 500, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")
}

func TestFetchReleaseCompare_MalformedJSON(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusOK, `{invalid`)
	client := retargetClient(t, server)

	_, err := fetchReleaseCompare(context.Background(), client, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected decode error, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.decode")
}

func TestFetchReleaseCompare_TransportError(t *testing.T) {
	t.Parallel()

	server := newFeedJSONServer(t, http.StatusOK, `{}`)
	client := retargetClient(t, server)
	server.Close()

	_, err := fetchReleaseCompare(context.Background(), client, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected transport error for a closed listener, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}

func TestFetchReleaseCompare_ContextDeadlineExceeded(t *testing.T) {
	t.Parallel()

	blocked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(blocked.Close)

	client := retargetClient(t, blocked)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	t.Cleanup(cancel)

	_, err := fetchReleaseCompare(ctx, client, "v0.6.0", strings.Repeat("ab12", 10))
	if err == nil {
		t.Fatal("fetchReleaseCompare: expected error for an expired deadline, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.fetch")
}
