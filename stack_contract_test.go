//go:build linux

package main

import (
	"bufio"
	"encoding/json/v2"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"
)

// startStackServer serves the daemon through d.newHTTPServer(), so every
// request passes the real httputil middleware stack (Recovery, request_id,
// Logging, SecurityHeaders) instead of the bare mux that newTestWebServer uses.
func startStackServer(t *testing.T, d *Daemon) stackServer {
	t.Helper()

	server := d.newHTTPServer()

	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on free port: %v", err)
	}

	go func() {
		_ = server.Serve(listener)
	}()

	t.Cleanup(func() { _ = server.Close() })

	return stackServer{Server: server, url: "http://" + listener.Addr().String()}
}

// stackServer is an *http.Server produced by d.newHTTPServer() together with
// the base URL of the free port it is serving on.
type stackServer struct {
	*http.Server

	url string
}

func getThroughStack(t *testing.T, server stackServer, path string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.url+path, nil)
	if err != nil {
		t.Fatalf("new GET request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}

	return resp
}

func readStackBody(t *testing.T, resp *http.Response) string {
	t.Helper()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return string(body)
}

func waitForSSEEvent(reader *bufio.Reader, event string) bool {
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return false
		}

		if strings.Contains(line, event) {
			return true
		}
	}
}

func TestStackContract_SSEStream(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := startStackServer(t, d)

	resp := getThroughStack(t, server, "/api/events")
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	if got := resp.Header.Get("X-Content-Type-Options"); got != wantXContentTypeOptions {
		t.Errorf("X-Content-Type-Options = %q, want %q", got, wantXContentTypeOptions)
	}

	if got := resp.Header.Get("X-Request-ID"); got == "" {
		t.Error("X-Request-ID is empty, want a generated request id")
	}

	reader := bufio.NewReader(resp.Body)

	firstEvent, readErr := reader.ReadString('\n')
	if readErr != nil {
		t.Fatalf("read first sse line: %v", readErr)
	}

	if !strings.Contains(firstEvent, "datastar-patch-elements") {
		t.Fatalf("first event = %q, want datastar-patch-elements", firstEvent)
	}

	// Let the handler subscribe to the broadcaster before publishing.
	time.Sleep(100 * time.Millisecond)

	d.broadcastStateChanged()

	found := make(chan bool, 1)

	go func() { found <- waitForSSEEvent(reader, "datastar-patch-elements") }()

	select {
	case ok := <-found:
		if !ok {
			t.Fatal("stream ended before a second datastar-patch-elements event")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no datastar-patch-elements event within 2s of broadcastStateChanged")
	}
}

func TestStackContract_HealthBodyUnchanged(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := startStackServer(t, d)

	resp := getStackUnavailable(t, server, "/api/health")

	body := readStackBody(t, resp)

	for _, want := range []string{`"status":"offline"`, `"version":"dev"`} {
		if !strings.Contains(body, want) {
			t.Errorf("health body %q does not contain %s", body, want)
		}
	}
}

func TestStackContract_StatusJSONFields(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := startStackServer(t, d)

	resp := getThroughStack(t, server, "/api/status")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var payload map[string]any
	if err := json.UnmarshalRead(resp.Body, &payload); err != nil {
		t.Fatalf("decode /api/status: %v", err)
	}

	wantKeys := []string{"camera", "online", "controllable", "model", "auto", "audio", "version"}

	for _, key := range wantKeys {
		if _, ok := payload[key]; !ok {
			t.Errorf("/api/status JSON lacks key %q; got keys %v", key, sortedKeys(payload))
		}
	}
}

// getStackUnavailable asserts the offline 503 and hands the open response to
// the caller, who reads the body or headers.
//
//nolint:bodyclose // ownership passes to the caller
func getStackUnavailable(t *testing.T, server stackServer, path string) *http.Response {
	t.Helper()

	resp := getThroughStack(t, server, path)
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusServiceUnavailable)
	}

	return resp
}

func sortedKeys(payload map[string]any) []string {
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

func TestStackContract_SnapshotHeaders(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	server := startStackServer(t, d)

	resp := getStackUnavailable(t, server, "/api/snapshot")

	if got := resp.Header.Get("X-Frame-Options"); got != wantXFrameOptions {
		t.Errorf("X-Frame-Options = %q, want %q", got, wantXFrameOptions)
	}
}
