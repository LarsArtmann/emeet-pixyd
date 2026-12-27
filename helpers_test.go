//go:build linux

package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specShortDir creates a spec-scoped directory directly under /tmp because
// Unix socket addresses must stay short, which GinkgoT().TempDir() paths are
// not guaranteed to be.
func specShortDir() string {
	GinkgoHelper()

	dir, err := os.MkdirTemp("/tmp", "pxd-")
	Expect(err).NotTo(HaveOccurred())

	DeferCleanup(os.RemoveAll, dir)

	return dir
}

// newSpecDaemon builds a behavior-spec daemon through the plain-test harness
// (suiteTB) with the V4L2 and parsePTZ stubs always enabled, so no spec can
// drive a physical camera through V4L2 unless a later option replaces them.
func newSpecDaemon(camera pixy.DesiredCameraMode, videoDev, hidrawDev string, opts ...testDaemonOption) *Daemon {
	GinkgoHelper()

	stubs := make([]testDaemonOption, 0, len(opts)+2)
	stubs = append(stubs, withNoopV4L2(), withNoopParsePTZ())

	daemon := newTestDaemon(suiteTB, camera, videoDev, hidrawDev, append(stubs, opts...)...)
	deferTrapReassertDrain(daemon)

	return daemon
}

// deferTrapReassertDrain drains the daemon's privacy-trap re-assert
// goroutines at spec end. The suite builders pass suiteTB, whose Cleanup only
// runs after the whole suite, so the drain must be registered as a
// DeferCleanup: a goroutine pending past spec end would read the
// package-level hidrawOpen seam right when a later spec swaps it (the
// order-dependent seam race).
func deferTrapReassertDrain(daemon *Daemon) {
	GinkgoHelper()

	DeferCleanup(func() {
		Expect(waitTrapReassertsDone(daemon)).To(BeTrue(),
			"privacy-trap re-assert goroutine still pending past delay+margin: "+
				"a leaked goroutine reads the hidrawOpen seam in the next spec (the seam race)")
	})
}

// specWebServer serves the daemon's real HTTP stack (middleware included) on
// a local test server. CloseClientConnections is registered after Close so
// its cleanup runs FIRST (DeferCleanup is LIFO): streaming responses such as
// SSE or MJPEG keep connections open and would otherwise block Close.
func specWebServer(daemon *Daemon) *httptest.Server {
	GinkgoHelper()

	server := httptest.NewServer(daemon.newHTTPServer().Handler)

	DeferCleanup(server.Close)
	// Runs before Close because DeferCleanup order is reversed.
	DeferCleanup(server.CloseClientConnections)

	return server
}

// specResponse captures the status, headers, and fully read body of a test
// server response so specs can assert without touching request plumbing.
type specResponse struct {
	Status int
	Header http.Header
	Body   string
}

// specRequest sends one request through the test server's client with the
// spec context, sets the Content-Type only when given, sends an empty body
// when none is given, and drains the response before returning it.
func specRequest(server *httptest.Server, method, path, contentType, body string) specResponse {
	GinkgoHelper()

	var payload io.Reader
	if body != "" {
		payload = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(GinkgoT().Context(), method, server.URL+path, payload)
	Expect(err).NotTo(HaveOccurred())

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := server.Client().Do(req)
	Expect(err).NotTo(HaveOccurred())

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	Expect(err).NotTo(HaveOccurred())

	return specResponse{Status: resp.StatusCode, Header: resp.Header, Body: string(respBody)}
}

// specGet performs a GET request without a body or Content-Type.
func specGet(server *httptest.Server, path string) specResponse {
	GinkgoHelper()

	return specRequest(server, http.MethodGet, path, "", "")
}

// specPost performs a POST request with a JSON Content-Type.
func specPost(server *httptest.Server, path, body string) specResponse {
	GinkgoHelper()

	return specRequest(server, http.MethodPost, path, "application/json", body)
}

// specSocketDaemon builds a hardware-independent daemon whose camera is the
// pixy simulator, binds its CLI control socket on a short-lived directory,
// and serves commands through the real accept loop until the spec ends. It
// returns the configuration so specs can address the control socket.
func specSocketDaemon() pixy.Config {
	GinkgoHelper()

	_, simulatorOption := withPixySimulator()

	daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulatorOption, withConfig(specShortDir()))

	listener, err := daemon.newUnixListener()
	Expect(err).NotTo(HaveOccurred())

	ctx, cancel := context.WithCancel(GinkgoT().Context())
	DeferCleanup(cancel)

	go daemon.acceptUnixLoop(ctx, listener)

	return daemon.config
}
