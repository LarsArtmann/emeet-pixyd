//go:build linux && e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"image"
	"image/jpeg"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

const (
	webuiE2ETimeout    = 10 * time.Minute
	webuiE2EWaitDelay  = 10 * time.Second
	webuiE2EDir        = "tests/webui"
	webuiE2EPkgFile    = "tests/webui/node_modules/@playwright/test/package.json"
	webuiE2EInstallCmd = "cd tests/webui && pnpm install"
	webuiE2EBaseURLEnv = "WEBUI_BASE_URL"
	webuiE2ERequireEnv = "REQUIRE_WEBUI_E2E"
)

// webuiE2EPresencePath is the test-only route the offline-reconnect spec posts
// to flip the simulated device between present and absent. It exists only in
// this test binary; the production daemon has no such route.
const webuiE2EPresencePath = "POST /__test/presence"

// webuiE2EStreamPath is the test-only route the stream-online panel specs post
// to flip the daemon's openStream seam between the production ffmpeg path (the
// default, down by construction against the fake video node) and an in-process
// looping MJPEG source. It exists only in this test binary.
const webuiE2EStreamPath = "POST /__test/stream"

const webuiE2EReproduceCmd = "cd tests/webui && WEBUI_BASE_URL=... " +
	"pnpm exec playwright test --config=playwright.config.ts"

// webuiE2EPreviewJPEG encodes a small solid-colour JPEG at test start: the
// preview <img> must decode real frame bytes, which the repo's marker-pair
// test JPEG fixture cannot provide (a browser rejects it as truncated).
func webuiE2EPreviewJPEG(t *testing.T) []byte {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, 16, 16))

	var encoded bytes.Buffer
	if encodeErr := jpeg.Encode(&encoded, picture, nil); encodeErr != nil {
		t.Fatalf("encode preview jpeg: %v", encodeErr)
	}

	return encoded.Bytes()
}

func skipOrFatal(t *testing.T, reason string) {
	t.Helper()

	if os.Getenv(webuiE2ERequireEnv) == "1" {
		t.Fatal(reason)
	}

	t.Skip(reason)
}

// TestWebUIE2E serves a hardware-independent daemon on an ephemeral port and
// runs the Playwright specs in tests/webui against its real HTTP handlers and
// HID protocol. It is opt-in via `-tags=e2e`.
//
// Isolation contract: HID is the pixy simulator, V4L2 and PTZ readback are
// stubbed, and the probe dependency is pinned to a non-existent video node, so
// the MJPEG stream answers 503 by construction (the production ffmpeg exec
// path finds no frames behind the fake node) and no physical camera is
// opened, probed, or driven. The POST /__test/stream hook below is the one
// door out of that state: it swaps the openStream seam to an in-process JPEG
// source so the stream-online specs can see a live preview and a working
// snapshot endpoint.
//
// PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH may point at a system Chromium, because
// NixOS cannot run Playwright's downloaded browsers.
func TestWebUIE2E(t *testing.T) {
	t.Parallel()

	if _, statErr := os.Stat(webuiE2EPkgFile); statErr != nil {
		skipOrFatal(t, webuiE2EPkgFile+" is missing, run `"+webuiE2EInstallCmd+"`: "+statErr.Error())
	}

	if _, lookErr := exec.LookPath("pnpm"); lookErr != nil {
		skipOrFatal(t, "pnpm is not on PATH, install it first: "+lookErr.Error())
	}

	simulator, withSimulator := withPixySimulator()

	// A path under a temp dir can never name a real camera node: ffmpeg fails
	// fast on the missing input, yet the stream handler still runs its real
	// code path because the device string is non-empty.
	fakeVideoDev := filepath.Join(t.TempDir(), "video0")

	d := newTestDaemon(
		t,
		pixy.DesiredIdle,
		fakeVideoDev,
		testHIDDev,
		withSimulator,
		withNoopV4L2(),
		withNoopParsePTZ(),
	)

	// Item #258: test-only stream-source hook. The daemon's openStream seam
	// defaults to the production ffmpeg path — down by construction here, since
	// the fake video node yields no frames — which is exactly what the specs
	// that pin the down-stream behaviour must see. The stream-online specs
	// flip this atomic through POST /__test/stream below, and the seam then
	// serves a looping MJPEG stream built from a really encoded JPEG, so the
	// browser can decode the preview image and the snapshot endpoint answers
	// with valid frame bytes.
	streamOnline := &atomic.Bool{}

	previewJPEG := webuiE2EPreviewJPEG(t)

	d.deps.openStream = func(requestCtx context.Context, videoDev string) (*bufio.Reader, func(), error) {
		if !streamOnline.Load() {
			return startFFmpegStreamSource(requestCtx, videoDev)
		}

		reader, stop := newLoopingMJPEGSource(requestCtx, [][]byte{previewJPEG})

		return reader, stop, nil
	}

	// Item #262: test-only presence hook. The probe stub reads this flag, and
	// the /__test/presence route below flips it and then runs the same
	// re-probe-and-reconcile path the netlink uevent branch of eventLoop runs,
	// so a spec can take the panel offline and back without a reload and
	// without touching production code.
	devicePresent := &atomic.Bool{}
	devicePresent.Store(true)

	fakeProbe := func(present bool) probeResult {
		if !present {
			return probeResult{}
		}

		return probeResult{
			VideoDev:  fakeVideoDev,
			HidrawDev: testHIDDev,
			Model:     pixy.ModelOriginal,
		}
	}

	// The default probeDevices scans real sysfs and could adopt the machine's
	// physical webcam via any re-probe (stream failure, `probe` command,
	// hotplug uevent); this stub pins every probe result to the fake node.
	d.deps.probeDevices = func([]pixy.USBProductID) probeResult {
		return fakeProbe(devicePresent.Load())
	}

	mux := http.NewServeMux()
	mux.HandleFunc(webuiE2EStreamPath, func(responseWriter http.ResponseWriter, request *http.Request) {
		var payload struct {
			Online bool `json:"online"`
		}

		body, readErr := io.ReadAll(request.Body)
		if readErr != nil {
			http.Error(responseWriter, "stream hook: cannot read body", http.StatusBadRequest)

			return
		}

		if unmarshalErr := json.Unmarshal(body, &payload); unmarshalErr != nil {
			http.Error(responseWriter, `stream hook: body must be {"online": true|false}`, http.StatusBadRequest)

			return
		}

		streamOnline.Store(payload.Online)
		// The shared capture outlives a request, so end the one running from
		// the previous source: the next viewer starts on the new one.
		stopCaptureForTest(d.frameHub())

		if writeErr := writeJSON(responseWriter, http.StatusOK, "application/json", payload); writeErr != nil {
			slog.Debug("stream hook response write failed", "err", writeErr)
		}
	})
	mux.HandleFunc(webuiE2EPresencePath, func(responseWriter http.ResponseWriter, request *http.Request) {
		var payload struct {
			Online bool `json:"online"`
		}

		body, readErr := io.ReadAll(request.Body)
		if readErr != nil {
			http.Error(responseWriter, "presence hook: cannot read body", http.StatusBadRequest)

			return
		}

		if unmarshalErr := json.Unmarshal(body, &payload); unmarshalErr != nil {
			http.Error(responseWriter, `presence hook: body must be {"online": true|false}`, http.StatusBadRequest)

			return
		}

		devicePresent.Store(payload.Online)

		// The re-probe-and-reconcile path of the uevent branch in eventLoop,
		// with its exact lock order (v4l2Mu -> hidMu -> mu; the daemon's only
		// nested site). reconcileOnDeviceAppear re-asserts camera belief
		// through the simulator on a (re)appear, exactly as after a replug.
		// The daemon under test never runs eventLoop (no Run call), so this
		// handler is the only driver of that path in the browser suite.
		d.v4l2Mu.Lock()
		d.hidMu.Lock()
		d.mu.Lock()
		oldVideo, oldHidraw := d.videoDev, d.hidrawDev
		probe := d.deps.probeDevices(d.config.ExtraProductIDs)
		d.applyProbeResultLocked(probe)

		// applyProbeResultLocked rebuilds d.hidDev as a real hidraw device for
		// the fake node. This host has no such node (and the real ones belong
		// to the daemon), so put the protocol simulator back: the re-assert on
		// reappear must talk to the simulator, never to a /dev/hidraw* node.
		if payload.Online {
			d.hidDev = simulator
		}

		newVideo, newHidraw := d.videoDev, d.hidrawDev
		d.mu.Unlock()
		d.broadcastStateChanged()

		if (oldVideo == "" || oldHidraw == "") && newVideo != "" && newHidraw != "" {
			slog.Info("webui e2e: simulated device appeared, reconciling state")
			d.reconcileOnDeviceAppear(context.Background())
		}
		d.hidMu.Unlock()
		d.v4l2Mu.Unlock()

		if writeErr := writeJSON(responseWriter, http.StatusOK, "application/json", payload); writeErr != nil {
			slog.Debug("presence hook response write failed", "err", writeErr)
		}
	})
	mux.Handle("/", d.newHTTPServer().Handler)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(t.Context(), webuiE2ETimeout)
	defer cancel()

	env := append(os.Environ(), webuiE2EBaseURLEnv+"="+srv.URL)

	cmd := exec.CommandContext(ctx, "pnpm", "exec", "playwright", "test", "--config=playwright.config.ts")
	cmd.Dir = webuiE2EDir
	cmd.Env = env
	cmd.WaitDelay = webuiE2EWaitDelay

	out, runErr := cmd.CombinedOutput()

	t.Logf("playwright output:\n%s", out)

	if runErr != nil {
		t.Fatalf("playwright failed: %v\nreproduce: %s", runErr, webuiE2EReproduceCmd)
	}
}
