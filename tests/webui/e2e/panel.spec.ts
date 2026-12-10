import { expect, test } from "@playwright/test";

declare global {
  interface Window {
    __events: string[];
  }
}

test.describe("explore2", () => {
  test("interact", async ({ page }) => {
    const t0 = Date.now();
    const stamp = (): string => `${Date.now() - t0}ms`;
    const problems: string[] = [];
    page.on("console", (m) => {
      if (m.type() !== "error") return;
      const url = m.location().url;
      const known = /\/(favicon\.ico|api\/stream)(\?|$)/.test(url);
      console.log(stamp(), "CONSOLE", known ? "KNOWN" : "OTHER", m.text(), url);
      if (!known) problems.push(`${m.text()} (${url})`);
    });
    page.on("pageerror", (e) => {
      console.log(stamp(), "PAGEERROR", e.message);
      problems.push(`pageerror ${e.message}`);
    });
    await page.goto("/");
    console.log(stamp(), "goto done");
    await expect(page.getByRole("status")).toHaveClass(/connected/, { timeout: 20000 });
    console.log(stamp(), "connected");
    const track = page.getByRole("button", { name: "Track", exact: true });
    const trackResp = page.waitForResponse((r) => r.request().method() === "POST" && new URL(r.url()).pathname === "/api/track");
    await track.click();
    console.log(stamp(), "track resp", (await trackResp).status());
    await expect(track).toHaveClass(/\bactive\b/);
    console.log(stamp(), "track active", await (await page.request.get("/api/status")).text());
    await page.keyboard.press("?");
    await expect(page.locator("#shortcut-legend")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.locator("#shortcut-legend")).toBeHidden();
    console.log(stamp(), "legend ok");
    const panBefore = await page.locator("#slider-pan").inputValue();
    const panReq = page.waitForRequest((r) => r.method() === "POST" && new URL(r.url()).pathname === "/api/ptz/pan");
    await page.keyboard.press("ArrowRight");
    console.log(stamp(), "pan", panBefore, "->", await page.locator("#slider-pan").inputValue());
    console.log(stamp(), "pan req", (await panReq).postData());
    await expect(page.locator("#slider-pan")).toHaveValue(String(Number(panBefore) + 5));

    const gesture = page.getByRole("switch", { name: "Gesture Control" });
    const before = await gesture.getAttribute("aria-checked");
    const gestureResp = page.waitForResponse((r) => r.request().method() === "POST" && new URL(r.url()).pathname === "/api/gesture");
    await gesture.click();
    console.log(stamp(), "gesture resp", (await gestureResp).status());
    await expect(gesture).toHaveAttribute("aria-checked", before === "true" ? "false" : "true");
    console.log(stamp(), "gesture", before, "->", await gesture.getAttribute("aria-checked"), await (await page.request.get("/api/status")).text());
    await expect(gesture).toHaveClass(before === "true" ? /\btoggle\b(?!.*\bon\b)/ : /\bon\b/);
    console.log(stamp(), "gesture class", await gesture.getAttribute("class"));

    const switches = page.getByRole("switch");
    console.log(stamp(), "switch count", await switches.count());
    for (const name of ["Track", "Idle", "Privacy"]) {
      console.log(stamp(), "button", name, await page.getByRole("button", { name, exact: true }).count());
    }
    console.log(stamp(), "switch auto", await page.getByRole("switch", { name: /Auto Mode/ }).count(), "gesture exact", await page.getByRole("switch", { name: "Gesture Control", exact: true }).count());
    console.log(stamp(), "switch enabled", await switches.evaluateAll((els) => els.map((el) => (el as HTMLButtonElement).disabled)));
    await page.getByRole("switch", { name: /Auto Mode/ }).click();
    console.log(stamp(), "auto after click", await page.getByRole("switch", { name: "Auto Mode", exact: true }).count());
    console.log(stamp(), "PROBLEMS", JSON.stringify(problems));
  });

  test("snapshot", async ({ page }) => {
    const t0 = Date.now();
    const stamp = (): string => `${Date.now() - t0}ms`;
    await page.goto("/");
    console.log(stamp(), "goto done");
    const resp = page.waitForResponse((r) => new URL(r.url()).pathname === "/api/snapshot");
    await page.getByRole("button", { name: "Take snapshot" }).click();
    console.log(stamp(), "snap resp", (await resp).status());
    const toast = page.locator("#toast-container .toast");
    await expect(toast).toHaveText(["Snapshot unavailable"], { timeout: 3000 });
    console.log(stamp(), "toast", JSON.stringify(await toast.evaluateAll((els) => els.map((el) => [el.textContent, el.className]))));
    await expect(toast).toHaveCount(0, { timeout: 10000 });
    console.log(stamp(), "toast gone");
  });

  test("variants", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("button", { name: "Track", exact: true }).click();
    const variants = page.getByRole("group", { name: "Tracking variant" });
    await expect(variants).toBeVisible();
    await expect(variants.getByRole("button")).toHaveCount(4);
    const resp = page.waitForResponse((r) => r.request().method() === "POST" && new URL(r.url()).pathname === "/api/tracking/face");
    await variants.getByRole("button", { name: "Face", exact: true }).click();
    console.log("face resp", (await resp).status());
    await expect(variants.getByRole("button", { name: "Face", exact: true })).toHaveClass(/\bactive\b/);
    console.log("face ok");
  });

  test("offline", async ({ page }) => {
    test.setTimeout(260_000);
    const t0 = Date.now();
    const stamp = (): string => `${Date.now() - t0}ms`;
    await page.addInitScript(() => {
      window.__events = [];
      document.addEventListener("datastar-fetch", (e) => {
        const detail = (e as CustomEvent<{ type?: string }>).detail;
        window.__events.push(`${Math.round(performance.now())}:${detail?.type ?? "none"}`);
      });
    });
    page.on("console", (m) => {
      if (m.type() === "error") console.log(stamp(), "CONSOLE", m.text(), m.location().url);
    });
    page.on("pageerror", (e) => console.log(stamp(), "PAGEERROR", e.message));
    page.on("requestfailed", (r) => {
      if (r.url().includes("/api/events")) console.log(stamp(), "REQFAILED", r.url(), r.failure()?.errorText);
    });
    await page.goto("/");
    const banner = page.locator("#offline-banner");
    console.log(stamp(), "banner before block", await banner.isVisible(), await banner.getAttribute("style"));
    await expect(page.getByRole("status")).toHaveClass(/connected/, { timeout: 20000 });
    await page.route("**/api/events*", (route) => {
      console.log(stamp(), "ROUTE", route.request().url());
      return route.abort();
    });
    await page.reload();
    console.log(stamp(), "reload done; banner", await banner.isVisible(), await banner.getAttribute("style"));
    await expect(banner).toBeVisible({ timeout: 30000 });
    console.log(stamp(), "BANNER VISIBLE", JSON.stringify(await banner.textContent()), await page.getByRole("status").getAttribute("class"));
    await page.waitForFunction(() => window.__events.some((e) => e.endsWith("retries-failed")), null, { timeout: 230_000 });
    console.log(stamp(), "RETRIES FAILED; banner", await banner.isVisible(), await banner.getAttribute("style"), "indicator", await page.getByRole("status").getAttribute("class"));
    await page.waitForTimeout(2000);
    console.log(stamp(), "EVENTS", JSON.stringify(await page.evaluate(() => window.__events)));
  });
});
