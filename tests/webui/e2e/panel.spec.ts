import { expect, test } from "@playwright/test";

test.describe("explore", () => {
  test("dump", async ({ page }) => {
    const t0 = Date.now();
    const stamp = (): string => `${Date.now() - t0}ms`;
    page.on("console", (m) => console.log(stamp(), "CONSOLE", m.type(), m.text(), JSON.stringify(m.location())));
    page.on("pageerror", (e) => console.log(stamp(), "PAGEERROR", e.message));
    page.on("requestfailed", (r) => console.log(stamp(), "REQFAILED", r.url(), r.failure()?.errorText));
    page.on("response", (r) => {
      if (r.status() >= 400) console.log(stamp(), "RESP", r.status(), r.url());
    });
    page.on("request", (r) => {
      if (r.method() === "POST") console.log(stamp(), "POST", r.url(), r.postData());
    });
    await page.addInitScript(() => {
      const w = window as unknown as { events: string[] };
      w.events = [];
      document.addEventListener("datastar-fetch", (e) => {
        const detail = (e as CustomEvent<{ type?: string }>).detail;
        w.events.push(`${Math.round(performance.now())}:${detail?.type ?? "none"}`);
      });
    });
    await page.goto("/");
    console.log(stamp(), "TITLE", await page.title(), JSON.stringify(page.viewportSize()));
    const status = await page.request.get("/api/status");
    console.log(stamp(), "STATUS", status.status(), await status.text());
    const metrics = await page.evaluate(() => ({
      scrollWidth: document.documentElement.scrollWidth,
      clientWidth: document.documentElement.clientWidth,
      innerWidth: window.innerWidth,
      bodyScrollWidth: document.body.scrollWidth,
      overflow: Array.from(document.querySelectorAll("body *"))
        .map((el) => {
          const r = el.getBoundingClientRect();
          return { tag: el.tagName, cls: el.className, id: el.id, left: r.left, right: r.right };
        })
        .filter((x) => x.right > window.innerWidth + 0.5 || x.left < -0.5)
        .slice(0, 20),
    }));
    console.log(stamp(), "METRICS", JSON.stringify(metrics));
    const connected = await page.locator("#sse-indicator.connected").waitFor({ timeout: 20000 }).then(() => true, () => false);
    console.log(stamp(), "CONNECTED", connected);
    console.log(stamp(), "INDICATOR", await page.locator("#sse-indicator").getAttribute("class"), await page.locator("#sse-indicator").getAttribute("aria-label"));
    console.log(stamp(), "EVENTS", JSON.stringify(await page.evaluate(() => (window as unknown as { events: string[] }).events)));
    console.log(stamp(), "PANEL", (await page.locator("#status-panel").innerHTML()).slice(0, 6000));
    console.log(stamp(), "BADGE", await page.getByText("Online", { exact: true }).count());
    console.log(stamp(), "HEAD", (await page.content()).slice(0, 3000));

    await page.getByRole("button", { name: "Track", exact: true }).click();
    await expect(page.locator("button.mode-track")).toHaveClass(/active/);
    console.log(stamp(), "AFTER TRACK", await (await page.request.get("/api/status")).text());
    console.log(stamp(), "TOASTS", JSON.stringify(await page.locator("#toast-container .toast").allTextContents()));
    console.log(stamp(), "VARIANTS", await page.locator(".tracking-variants").isVisible());
    await page.getByRole("button", { name: "Face", exact: true }).click();
    await expect(page.locator(".tracking-variants .segment").nth(1)).toHaveClass(/active/);
    console.log(stamp(), "AFTER FACE", await (await page.request.get("/api/status")).text());

    await page.keyboard.press("i");
    await expect(page.locator("button.mode-idle")).toHaveClass(/active/);
    console.log(stamp(), "AFTER i", await (await page.request.get("/api/status")).text());
    console.log(stamp(), "VARIANTS after idle", await page.locator(".tracking-variants").count());
    await page.keyboard.press("p");
    await expect(page.locator("button.mode-privacy")).toHaveClass(/active/);
    console.log(stamp(), "AFTER p", await (await page.request.get("/api/status")).text());

    await page.keyboard.press("?");
    console.log(stamp(), "LEGEND hidden?", await page.locator("#shortcut-legend").getAttribute("hidden"), await page.locator("#shortcut-legend").isVisible());
    await page.keyboard.press("Escape");
    console.log(stamp(), "LEGEND after esc", await page.locator("#shortcut-legend").getAttribute("hidden"), await page.locator("#shortcut-legend").isVisible());

    console.log(stamp(), "PAN before", await page.locator("#slider-pan").inputValue(), await page.locator("#val-pan").textContent());
    const panResp = page.waitForResponse((r) => r.url().endsWith("/api/ptz/pan") && r.request().method() === "POST");
    await page.keyboard.press("ArrowRight");
    console.log(stamp(), "PAN after", await page.locator("#slider-pan").inputValue(), await page.locator("#val-pan").textContent());
    const pr = await panResp;
    console.log(stamp(), "PAN RESP", pr.status(), await pr.text());
    console.log(stamp(), "AFTER pan", await (await page.request.get("/api/status")).text());

    const gesture = page.getByRole("switch", { name: "Gesture Control" });
    console.log(stamp(), "GESTURE before", await gesture.getAttribute("aria-checked"));
    await gesture.click();
    console.log(stamp(), "GESTURE after", await gesture.getAttribute("aria-checked"));
    console.log(stamp(), "AFTER gesture", await (await page.request.get("/api/status")).text());

    const snapResp = page.waitForResponse((r) => r.url().includes("/api/snapshot"));
    const dl = page.waitForEvent("download", { timeout: 5000 }).then((d) => d.suggestedFilename(), () => "no-download");
    await page.locator("#snapshot-btn").click();
    const sr = await snapResp;
    console.log(stamp(), "SNAP RESP", sr.status(), await sr.text());
    console.log(stamp(), "DOWNLOAD", await dl);
    await page.locator("#toast-container .toast").first().waitFor();
    console.log(stamp(), "SNAP TOASTS", JSON.stringify(await page.locator("#toast-container .toast").allTextContents()), JSON.stringify(await page.locator("#toast-container .toast").evaluateAll((els) => els.map((el) => el.className))));

    console.log(stamp(), "SWITCHES", JSON.stringify(await page.getByRole("switch").evaluateAll((els) => els.map((el) => ({ label: el.getAttribute("aria-label"), labelledby: el.getAttribute("aria-labelledby"), checked: el.getAttribute("aria-checked") })))), await page.getByRole("switch").count());
    console.log(stamp(), "BUTTONS by role", JSON.stringify(await page.getByRole("button").evaluateAll((els) => els.map((el) => el.getAttribute("aria-label") ?? el.textContent?.trim()))));
    console.log(stamp(), "EVENTS end", JSON.stringify(await page.evaluate(() => (window as unknown as { events: string[] }).events)));
  });

  test("offline", async ({ page }) => {
    const t0 = Date.now();
    const stamp = (): string => `${Date.now() - t0}ms`;
    page.on("console", (m) => console.log(stamp(), "CONSOLE", m.type(), m.text(), JSON.stringify(m.location())));
    page.on("pageerror", (e) => console.log(stamp(), "PAGEERROR", e.message));
    await page.route("**/api/events", (route) => {
      console.log(stamp(), "ROUTE ABORT", route.request().url());
      return route.abort();
    });
    await page.goto("/");
    console.log(stamp(), "LOADED", await page.locator("#offline-banner").isVisible());
    try {
      await expect(page.locator("#offline-banner")).toBeVisible({ timeout: 30000 });
      console.log(stamp(), "BANNER VISIBLE", await page.locator("#offline-banner").textContent());
    } catch (err) {
      console.log(stamp(), "BANNER NOT VISIBLE", String(err).slice(0, 500));
    }
    console.log(stamp(), "INDICATOR", await page.locator("#sse-indicator").getAttribute("class"));
    await page.waitForTimeout(5000);
    console.log(stamp(), "BANNER after 5s", await page.locator("#offline-banner").isVisible());
  });
});
