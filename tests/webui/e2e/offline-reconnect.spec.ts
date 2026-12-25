/*
 * Panel behaviour when the camera device itself disappears and returns, the
 * stream retry backoff under a dead stream, and the privacy keyboard shortcut,
 * exercised in a real browser.
 *
 * The Go runner TestWebUIE2E (webui_e2e_test.go, build tag `e2e`) wraps the
 * daemon's handler with a test-only route, POST /__test/presence, that flips
 * the pinned probeDevices stub and runs the same re-probe-and-reconcile path a
 * hotplug uevent runs. That route exists only in the runner's test binary.
 *
 * The daemon and its state outlive every test, and this file runs BEFORE
 * panel.spec.ts (alphabetical file order), so every test here restores the
 * state it changed: device online and camera mode idle.
 */

import type { Locator, Page, Response as ServerResponse } from "@playwright/test";
import { expect, test } from "@playwright/test";

const LIVE_UPDATE_TIMEOUT = 20_000;

// /api/stream request arithmetic for the 8s observation window, derived from
// static/app.js and the page's connect sequence:
//   1. the server-rendered preview <img src="/api/stream">,
//   2. the SSE initial patch re-renders the preview stage and the fresh img
//      node fetches /api/stream again (measured 65ms after load in a trace),
//   3. scheduled retries carry ?ts and fire at least STREAM_RETRY_INITIAL_MS
//      = 3000ms after the last error, doubled per attempt (6000ms next), so
//      the second retry cannot fire before 3000 + 6000 = 9000ms after the
//      last error, beyond the 8s window: at most one retry lands inside.
const STREAM_OBSERVATION_WINDOW_MS = 8_000;
const MAX_STREAM_REQUESTS_IN_WINDOW = 3;

const MODES = {
  Idle: { camera: "idle", endpoint: "/ui/idle" },
  Privacy: { camera: "privacy", endpoint: "/ui/privacy" },
} as const;
type ModeName = keyof typeof MODES;

interface CameraStatus {
  camera: string;
  controllable: boolean;
  online: boolean;
}

function deviceBadge(page: Page): Locator {
  return page.locator("#device-badge");
}

function modeCard(page: Page, name: ModeName): Locator {
  return page.getByRole("button", { exact: true, name });
}

async function readCameraStatus(page: Page): Promise<CameraStatus> {
  const response = await page.request.get("/api/status");
  expect(response.ok()).toBe(true);
  return (await response.json()) as CameraStatus;
}

async function expectLiveUpdates(page: Page): Promise<void> {
  const indicator = page.getByRole("status");
  await expect(indicator).toHaveClass(/\bconnected\b/u, { timeout: LIVE_UPDATE_TIMEOUT });
  await expect(indicator).toHaveAttribute("aria-label", "Live updates connected");
}

async function setDevicePresence(page: Page, online: boolean): Promise<void> {
  const response = await page.request.post("/__test/presence", { data: { online } });
  expect(
    response.ok(),
    `POST /__test/presence {"online":${online}} is accepted by the runner-only hook`,
  ).toBe(true);
}

function isStreamUrl(url: string): boolean {
  return new URL(url).pathname === "/api/stream";
}

async function expectActiveMode(
  page: Page,
  name: ModeName,
  response: ServerResponse,
): Promise<void> {
  expect(response.ok()).toBe(true);
  const card = modeCard(page, name);
  await expect(card).toHaveClass(/\bactive\b/u, { timeout: LIVE_UPDATE_TIMEOUT });
  await expect(card).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".mode-card.active")).toHaveCount(1);
  const status = await readCameraStatus(page);
  expect(status.camera).toBe(MODES[name].camera);
}

async function pressModeKey(page: Page, key: string, name: ModeName): Promise<void> {
  const posted = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      new URL(response.url()).pathname === MODES[name].endpoint,
  );
  await page.keyboard.press(key);
  await expectActiveMode(page, name, await posted);
}

test.describe("Panel offline and reconnect", () => {
  test("takes the device offline and online again over SSE without a reload", async ({ page }) => {
    await page.goto("/");
    await expectLiveUpdates(page);
    await expect(deviceBadge(page)).toHaveText("Online", { timeout: LIVE_UPDATE_TIMEOUT });

    await setDevicePresence(page, false);

    await expect(deviceBadge(page)).toHaveText("Offline", { timeout: LIVE_UPDATE_TIMEOUT });
    await expect(deviceBadge(page)).toHaveClass(/header-badge-offline/u, {
      timeout: LIVE_UPDATE_TIMEOUT,
    });
    await expect(page.locator("#preview")).toContainText("Camera offline", {
      timeout: LIVE_UPDATE_TIMEOUT,
    });
    await expectLiveUpdates(page);
    const offline = await readCameraStatus(page);
    expect(
      offline,
      "GET /api/status reports the absent device while the panel already shows it",
    ).toMatchObject({ controllable: false, online: false });

    await setDevicePresence(page, true);

    await expect(deviceBadge(page)).toHaveText("Online", { timeout: LIVE_UPDATE_TIMEOUT });
    await expect(page.locator("#preview-img")).toHaveCount(1, { timeout: LIVE_UPDATE_TIMEOUT });
    await expectLiveUpdates(page);
    const restored = await readCameraStatus(page);
    expect(
      restored,
      "GET /api/status reports the returned device with its unchanged idle intent",
    ).toMatchObject({ camera: "idle", controllable: true, online: true });
  });

  // Item #262 expects the device-offline flip to also show the panel's offline
  // banner. The shipped panel has no device-offline banner: #offline-banner
  // ("Connection lost") is driven by the SSE connection state in
  // static/app.js (setSSEState), and a device-offline broadcast only patches
  // #device-badge and the preview stage (handlers.go patchDeviceStage). The
  // unit suite pins the banner to connection events only. Assertion kept as
  // the record of the expectation; see the defect report on TODO #262.
  test.fixme("shows the offline banner while the device is offline", async ({ page }) => {
    await page.goto("/");
    await expectLiveUpdates(page);
    const banner = page.locator("#offline-banner");
    await expect(banner).toBeHidden();

    await setDevicePresence(page, false);
    await expect(banner).toBeVisible({ timeout: LIVE_UPDATE_TIMEOUT });

    await setDevicePresence(page, true);
    await expect(banner).toBeHidden({ timeout: LIVE_UPDATE_TIMEOUT });
  });

  test("keeps /api/stream retries on the backoff schedule while the stream is down", async ({
    page,
  }) => {
    // Counting requests over a fixed wall-clock window is the measurement
    // this test makes (a retry rate), not a wait for state.
    const streamRequests: string[] = [];
    const streamStatuses: number[] = [];
    page.on("request", (request) => {
      if (isStreamUrl(request.url())) {
        streamRequests.push(request.url());
      }
    });
    page.on("response", (response) => {
      if (isStreamUrl(response.url())) {
        streamStatuses.push(response.status());
      }
    });

    const firstAnswer = page.waitForResponse((response) => isStreamUrl(response.url()));
    await page.goto("/");
    await expectLiveUpdates(page);

    const first = await firstAnswer;
    expect(
      first.status(),
      "the initial /api/stream request from the preview <img> is refused with 503 (the stream is down by construction in the runner)",
    ).toBe(503);

    await page.waitForTimeout(STREAM_OBSERVATION_WINDOW_MS);

    expect(
      streamRequests.length,
      `/api/stream requests over ${STREAM_OBSERVATION_WINDOW_MS}ms stay within the ${MAX_STREAM_REQUESTS_IN_WINDOW}-request backoff bound (got ${streamRequests.length}: ${streamRequests.join(", ")})`,
    ).toBeLessThanOrEqual(MAX_STREAM_REQUESTS_IN_WINDOW);
    expect(streamStatuses.length, "at least one /api/stream answer completed in the window").toBeGreaterThan(0);
    for (const [index, status] of streamStatuses.entries()) {
      expect(status, `/api/stream answer #${index + 1} is 503, never 200`).toBe(503);
    }
  });

  test("toggles privacy with the P key and returns to idle with the I key", async ({ page }) => {
    await page.goto("/");
    await expectLiveUpdates(page);
    await expect(deviceBadge(page)).toHaveText("Online", { timeout: LIVE_UPDATE_TIMEOUT });

    await pressModeKey(page, "i", "Idle");
    await pressModeKey(page, "p", "Privacy");

    const status = await readCameraStatus(page);
    expect(status, "GET /api/status reports the privacy intent after pressing P").toMatchObject({
      camera: "privacy",
      online: true,
    });
    await expect(page.locator("#preview")).toContainText("Privacy mode: lens covered", {
      timeout: LIVE_UPDATE_TIMEOUT,
    });
    await expect(
      deviceBadge(page),
      "the header device badge keeps reflecting presence, not camera mode",
    ).toHaveText("Online");

    await pressModeKey(page, "i", "Idle");
    const restored = await readCameraStatus(page);
    expect(restored, "GET /api/status reports idle again after pressing I").toMatchObject({
      camera: "idle",
      online: true,
    });
  });
});
