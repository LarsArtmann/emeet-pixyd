//go:build linux && e2e

package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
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

const webuiE2EReproduceCmd = "cd tests/webui && WEBUI_BASE_URL=... " +
	"pnpm exec playwright test --config=playwright.config.ts"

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
// the MJPEG stream can only ever answer 503 and no physical camera is opened,
// probed, or driven.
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

	_, withSimulator := withPixySimulator()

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

	// The default probeDevices scans real sysfs and could adopt the machine's
	// physical webcam via any re-probe (stream failure, `probe` command,
	// hotplug uevent); this stub pins every probe result to the fake node.
	d.deps.probeDevices = func([]pixy.USBProductID) probeResult {
		return probeResult{
			VideoDev:  fakeVideoDev,
			HidrawDev: testHIDDev,
			Model:     pixy.ModelOriginal,
		}
	}

	srv := httptest.NewServer(d.newHTTPServer().Handler)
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
