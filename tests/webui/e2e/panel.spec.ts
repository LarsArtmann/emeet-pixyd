/*
 * Web control panel, exercised in a real browser against the daemon's real HTTP stack.
 *
 * The Go runner TestWebUIE2E (webui_e2e_test.go, build tag `e2e`) starts a
 * hardware-independent daemon (simulated camera, V4L2 stubbed so there are no
 * video frames), points WEBUI_BASE_URL at it and runs this file through
 * Playwright. That daemon and its state outlive every test, so each test
 * reloads "/" and only trusts state it set itself.
 */

import { expect, test } from "@playwright/test";
import type {
  Locator,
  Page,
  Request as SentRequest,
  Response as ServerResponse,
} from "@playwright/test";

const LIVE_UPDATE_TIMEOUT = 20_000;
const PAN_STEP = 5;
const UNAVAILABLE_IN_THE_SIMULATION = /\/(?:favicon\.ico|api\/stream)(?:\?|$)/u;

const MODES = {
  Idle: { camera: "idle", endpoint: "/ui/idle" },
  Privacy: { camera: "privacy", endpoint: "/ui/privacy" },
  Track: { camera: "tracking", endpoint: "/ui/track" },
} as const;
type ModeName = keyof typeof MODES;

interface CameraStatus {
  camera: string;
  controllable: boolean;
  gesture: boolean;
  online: boolean;
}

function modeCard(page: Page, name: ModeName): Locator {
  return page.getByRole("button", { exact: true, name });
}

function isPostTo(request: SentRequest, pathname: string): boolean {
  return request.method() === "POST" && new URL(request.url()).pathname === pathname;
}

function postRequest(page: Page, pathname: string): Promise<SentRequest> {
  return page.waitForRequest((request) => isPostTo(request, pathname));
}

function postResponse(page: Page, pathname: string): Promise<ServerResponse> {
  return page.waitForResponse((response) => isPostTo(response.request(), pathname));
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

async function expectActiveMode(
  page: Page,
  name: ModeName,
  response: ServerResponse,
): Promise<void> {
  expect(response.ok()).toBe(true);
  const card = modeCard(page, name);
  await expect(card).toHaveClass(/\bactive\b/u);
  await expect(card).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".mode-card.active")).toHaveCount(1);
  const status = await readCameraStatus(page);
  expect(status.camera).toBe(MODES[name].camera);
}

async function chooseMode(page: Page, name: ModeName): Promise<void> {
  const posted = postResponse(page, MODES[name].endpoint);
  await modeCard(page, name).click();
  await expectActiveMode(page, name, await posted);
}

async function pressModeKey(page: Page, key: string, name: ModeName): Promise<void> {
  const posted = postResponse(page, MODES[name].endpoint);
  await page.keyboard.press(key);
  await expectActiveMode(page, name, await posted);
}

function trackProblems(page: Page): () => string[] {
  const problems: string[] = [];
  page.on("pageerror", (error) => problems.push(`page error: ${error.message}`));
  page.on("console", (message) => {
    if (message.type() !== "error") {
      return;
    }
    const source = message.location().url;
    if (UNAVAILABLE_IN_THE_SIMULATION.test(source)) {
      return;
    }
    problems.push(`console error: ${message.text()} (${source})`);
  });
  return () => problems;
}

/*
 * Stream-online specs. The runner keeps the stream DOWN by construction (the
 * production ffmpeg path finds no frames behind the fake video node);
 * POST /__test/stream is the runner-only hook that flips the daemon's test
 * stream source online with real JPEG frames. These specs run LAST in this
 * file, after every spec that pins the down-stream behaviour (and after the
 * whole offline-reconnect file, which Playwright runs first), and the final
 * one flips the source back off.
 */

async function setStreamSource(page: Page, online: boolean): Promise<void> {
  const response = await page.request.post("/__test/stream", { data: { online } });
  expect(
    response.ok(),
    `POST /__test/stream {"online":${online}} is accepted by the runner-only hook`,
  ).toBe(true);
}

async function expectPreviewRendered(page: Page): Promise<void> {
  const preview = page.locator("#preview-img");
  await expect(preview).toHaveCount(1);
  await expect
    .poll(
      async () => preview.evaluate((img) => (img as HTMLImageElement).naturalWidth),
      { timeout: LIVE_UPDATE_TIMEOUT },
    )
    .toBeGreaterThan(0);
}

test.describe("Web control panel", () => {
  test("loads with the EMEET PIXY title, an Online badge and no horizontal overflow", async ({ page }) => {
    await page.goto("/");

    await expect(page).toHaveTitle(/^EMEET PIXY — /u);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("EMEET PIXY");
    await expect(page.locator("header .header-badge")).toHaveText("Online");
    await expectLiveUpdates(page);

    const layout = await page.evaluate(() => ({
      contentWidth: document.documentElement.scrollWidth,
      viewportWidth: window.innerWidth,
    }));
    expect(layout.contentWidth).toBeLessThanOrEqual(layout.viewportWidth);
  });

  test("connects to live updates and renders the status panel for an online camera", async ({ page }) => {
    await page.goto("/");

    await expectLiveUpdates(page);

    await expect(page.locator("#status-panel")).toBeVisible();
    await expect(page.locator("#status-panel .mode-card")).toHaveCount(3);
    await expect(page.locator("#status-panel")).toContainText("Position");
    const status = await readCameraStatus(page);
    expect(status).toMatchObject({ controllable: true, online: true });
  });

  test("makes the Track card the active card on click while the daemon reports tracking", async ({ page }) => {
    await page.goto("/");

    await chooseMode(page, "Track");
  });

  test("switches to Idle with the I key and to Privacy with the P key", async ({ page }) => {
    await page.goto("/");
    await chooseMode(page, "Track");

    await pressModeKey(page, "i", "Idle");
    await pressModeKey(page, "p", "Privacy");
  });

  test("offers the tracking variants while tracking and posts /ui/tracking/face for Face", async ({ page }) => {
    await page.goto("/");
    await chooseMode(page, "Track");

    const variants = page.getByRole("group", { name: "Tracking variant" });
    await expect(variants).toBeVisible();
    await expect(variants.getByRole("button")).toHaveCount(4);

    const face = variants.getByRole("button", { exact: true, name: "Face" });
    const posted = postResponse(page, "/ui/tracking/face");
    await face.click();

    const response = await posted;
    expect(response.ok()).toBe(true);
    await expect(face).toHaveClass(/\bactive\b/u);
  });

  test("shows the shortcut legend for ? and hides it for Escape", async ({ page }) => {
    await page.goto("/");
    const legend = page.locator("#shortcut-legend");
    const fab = page.getByRole("button", { name: "Show keyboard shortcuts" });
    await expect(legend).toBeHidden();

    await page.keyboard.press("?");
    await expect(legend).toBeVisible();
    await expect(fab).toHaveAttribute("aria-expanded", "true");

    await page.keyboard.press("Escape");
    await expect(legend).toBeHidden();
    await expect(fab).toHaveAttribute("aria-expanded", "false");
  });

  test("moves the pan slider five steps right with ArrowRight and posts the new value", async ({ page }) => {
    await page.goto("/");
    await expectLiveUpdates(page);

    const pan = page.locator("#slider-pan");
    const resting = Number(await pan.inputValue());

    const posted = postRequest(page, "/ui/ptz/pan");
    await page.keyboard.press("ArrowRight");

    await expect(pan).toHaveValue(String(resting + PAN_STEP));
    const body = (await posted).postDataJSON() as { pan: number };
    expect(body.pan).toBe(resting + PAN_STEP);
  });

  test("flips the gesture switch on click while the daemon reports the new gesture state", async ({ page }) => {
    await page.goto("/");
    const gesture = page.getByRole("switch", { exact: true, name: "Gesture Control" });
    const before = await gesture.getAttribute("aria-checked");
    expect(["true", "false"]).toContain(before);
    const after = before !== "true";

    const posted = postResponse(page, "/ui/gesture");
    await gesture.click();

    const response = await posted;
    expect(response.ok()).toBe(true);
    await expect(gesture).toHaveAttribute("aria-checked", String(after));
    const status = await readCameraStatus(page);
    expect(status.gesture).toBe(after);
  });

  test("shows the Snapshot unavailable toast when the camera has no frame to save", async ({ page }) => {
    await page.goto("/");
    await chooseMode(page, "Track");

    const snapshot = page.waitForResponse(
      (response) => new URL(response.url()).pathname === "/api/snapshot",
    );
    await page.getByRole("button", { name: "Take snapshot" }).click();

    const response = await snapshot;
    expect(response.status()).toBe(503);
    const toast = page.locator("#toast-container .toast", { hasText: "Snapshot unavailable" });
    await expect(toast).toHaveText(["Snapshot unavailable"]);
    await expect(toast).toHaveClass(/\btoast-error\b/u);
  });

  test("raises no page errors and no console errors while loading and interacting", async ({ page }) => {
    const problems = trackProblems(page);

    await page.goto("/");
    await expectLiveUpdates(page);
    await chooseMode(page, "Track");

    await page.keyboard.press("?");
    await expect(page.locator("#shortcut-legend")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.locator("#shortcut-legend")).toBeHidden();
    await pressModeKey(page, "p", "Privacy");

    const panPosted = postResponse(page, "/ui/ptz/pan");
    await page.keyboard.press("ArrowRight");
    const panResponse = await panPosted;
    expect(panResponse.ok()).toBe(true);

    const gesture = page.getByRole("switch", { name: "Gesture Control" });
    const wasChecked = await gesture.getAttribute("aria-checked");
    const gesturePosted = postResponse(page, "/ui/gesture");
    await gesture.click();
    const gestureResponse = await gesturePosted;
    expect(gestureResponse.ok()).toBe(true);
    await expect(gesture).not.toHaveAttribute("aria-checked", wasChecked ?? "");

    expect(problems()).toEqual([]);
  });

  test("exposes accessible names for the mode cards and both switches", async ({ page }) => {
    await page.goto("/");

    for (const name of ["Track", "Idle", "Privacy"] as const) {
      await expect(modeCard(page, name)).toBeEnabled();
    }
    await expect(page.getByRole("switch")).toHaveCount(2);
    const gesture = page.getByRole("switch", { exact: true, name: "Gesture Control" });
    await expect(gesture).toBeEnabled();
    await expect(page.getByRole("switch", { name: /^Auto Mode/u })).toBeEnabled();
  });

  test("swaps the live preview for a privacy placeholder while privacy is active", async ({ page }) => {
    await page.goto("/");

    await chooseMode(page, "Privacy");
    await expect(page.locator("#preview")).toContainText("Privacy mode: lens covered");
    await expect(page.locator("#preview-img")).toHaveCount(0);
    await expect(page.locator("#snapshot-btn")).toHaveCount(0);

    await chooseMode(page, "Track");
    await expect(page.locator("#preview-img")).toHaveCount(1);
  });

  test("shows the offline banner when live updates cannot reach the daemon", async ({ page }) => {
    await page.goto("/");
    const banner = page.getByRole("alert").filter({ hasText: "Connection lost" });
    await expect(banner).toBeHidden();

    await page.route("**/ui/events*", (route) => route.abort());
    await page.reload();

    await expect(banner).toBeVisible();
    await expect(page.getByRole("status")).toHaveClass(/\bdisconnected\b/u);
  });

  test("renders a loaded live preview image while the test stream source is online", async ({ page }) => {
    await setStreamSource(page, true);
    await page.goto("/");
    await expectLiveUpdates(page);

    await expectPreviewRendered(page);
  });

  test("saves a snapshot from the online stream with the Snapshot button", async ({ page }) => {
    await setStreamSource(page, true);
    await page.goto("/");
    await expectLiveUpdates(page);

    // /api/snapshot answers from the last pumped frame, so the preview must
    // have rendered a decoded frame before the button is pressed.
    await expectPreviewRendered(page);

    const snapshot = page.waitForResponse(
      (response) => new URL(response.url()).pathname === "/api/snapshot",
    );
    await page.getByRole("button", { name: "Take snapshot" }).click();

    const response = await snapshot;
    expect(response.status()).toBe(200);
    expect(response.headers()["content-type"]).toBe("image/jpeg");
    const frame = await response.body();
    expect(frame.length).toBeGreaterThan(2);
    expect(frame[0]).toBe(0xff);
    expect(frame[1]).toBe(0xd8);

    const toast = page.locator("#toast-container .toast", { hasText: "Snapshot saved" });
    await expect(toast).toHaveText(["Snapshot saved"]);
    await expect(toast).toHaveClass(/\btoast-success\b/u);

    await setStreamSource(page, false);
  });
});
