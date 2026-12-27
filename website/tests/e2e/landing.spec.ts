// Behaviour checks on the production build: keyboard operability, the hero
// terminal, the lens illustration states, the theme toggle, the mobile menu,
// and the no-JavaScript fallback. Each test names one user-visible behaviour.

import { expect, test } from "@playwright/test";

const LANDING = "/";
const DESKTOP = { width: 1440, height: 900 } as const;
const MOBILE = { width: 390, height: 844 } as const;

async function lensState(page: import("@playwright/test").Page, id: string): Promise<string> {
  return page.locator(`[data-lens-id="${id}"]`).evaluate((element) =>
    [...element.classList].find((name) => name.startsWith("lens--") && name !== "lens--interactive") ?? "",
  );
}

test.describe("keyboard", () => {
  test.use({ viewport: DESKTOP, colorScheme: "dark" });

  test("the first Tab reaches a visible skip link that moves focus to the main content", async ({ page }) => {
    await page.goto(LANDING);

    await page.keyboard.press("Tab");
    const skipLink = page.locator('a[href="#main-content"]');
    await expect(skipLink).toBeFocused();
    const box = await skipLink.boundingBox();
    expect(box, "the skip link is visible once focused").not.toBeNull();
    expect(box!.width).toBeGreaterThan(20);
    expect(box!.height).toBeGreaterThan(20);

    await page.keyboard.press("Enter");
    await expect(page).toHaveURL(/#main-content$/);
    await expect(page.locator("#main-content")).toBeFocused();
  });

  test("every focused element shows a focus indicator", async ({ page }) => {
    await page.goto(LANDING);

    const withoutIndicator: string[] = [];
    for (let press = 0; press < 90; press += 1) {
      await page.keyboard.press("Tab");
      const state = await page.evaluate(() => {
        const element = document.activeElement;
        if (!(element instanceof HTMLElement) || element === document.body) {
          return null;
        }
        const style = getComputedStyle(element);
        // While the inner controls of a media element (play, timeline, mute,
        // fullscreen) are tabbed through, the browser keeps focus on the host
        // element and draws its own ring inside its closed shadow tree, where
        // no author style and no computed style can be read.
        const browserOwned = element.matches("video, audio");
        const outlineWidth = Number.parseFloat(style.outlineWidth) || 0;
        const outlineVisible = style.outlineStyle !== "none" && style.outlineStyle !== "hidden" && outlineWidth > 0;
        const shadowVisible = style.boxShadow !== "none";
        return {
          browserOwned,
          label: `${element.tagName.toLowerCase()}${element.id ? "#" + element.id : ""}:${(element.textContent ?? "").trim().slice(0, 40)}`,
          outlineVisible,
          shadowVisible,
        };
      });
      if (!state) {
        break;
      }
      if (!state.browserOwned && !state.outlineVisible && !state.shadowVisible) {
        withoutIndicator.push(state.label);
      }
    }
    expect(withoutIndicator, "focused elements without a visible focus indicator").toEqual([]);
  });

  test("the FAQ answers open and close from the keyboard", async ({ page }) => {
    await page.goto(LANDING);

    const secondQuestion = page.locator("#faq details").nth(1);
    await expect(secondQuestion).not.toHaveAttribute("open", "");
    await secondQuestion.locator("summary").focus();
    await page.keyboard.press("Enter");
    await expect(secondQuestion).toHaveAttribute("open", "");
    await page.keyboard.press("Space");
    await expect(secondQuestion).not.toHaveAttribute("open", "");
  });
});

test.describe("hero terminal", () => {
  test.use({ viewport: DESKTOP });

  test("arrow keys switch tabs and show only the matching panel", async ({ page }) => {
    await page.goto(LANDING);

    const tabs = page.locator("[data-terminal-tab]");
    await expect(tabs).toHaveCount(3);
    await tabs.first().focus();

    await page.keyboard.press("ArrowRight");
    await expect(tabs.nth(1)).toBeFocused();
    await expect(tabs.nth(1)).toHaveAttribute("aria-selected", "true");
    await expect(page.locator("[data-terminal-panel]:not([hidden])")).toHaveCount(1);
    await expect(page.locator("[data-terminal-panel]:not([hidden])")).toHaveAttribute(
      "data-terminal-panel",
      (await tabs.nth(1).getAttribute("data-terminal-tab")) as string,
    );

    await page.keyboard.press("End");
    await expect(tabs.last()).toBeFocused();
    await page.keyboard.press("Home");
    await expect(tabs.first()).toBeFocused();
  });

  test("Copy copies the selected tab and announces it", async ({ page, browserName }) => {
    await stubClipboard(page, browserName === "chromium");

    await page.goto(LANDING);
    await page.locator("[data-terminal-tab]").nth(2).click();
    await page.locator("[data-terminal-copy]").click();
    await expect(page.locator("[data-terminal-copy]")).toHaveText("Copied");
    await expect(page.locator("[data-terminal-copy-status]")).toHaveText("Copied");

    const selectedCode = await page
      .locator("[data-terminal-panel]:not([hidden]) code")
      .evaluate((element) => element.textContent ?? "");
    expect(selectedCode).toContain("emeet-pixyd");

    // The same user-visible fact on every engine: the copy action recorded
    // exactly the code shown. Firefox and WebKit reject Playwright's clipboard
    // permissions (`Unknown permission: clipboard-read` / `clipboard-write`),
    // so the shared assertion reads the stub's record, not a real clipboard.
    const copied = await page.evaluate(
      () => (window as unknown as WindowWithCopied).__copied[(window as unknown as WindowWithCopied).__copied.length - 1] ?? "",
    );
    expect(copied).toBe(selectedCode);

    // Chromium additionally proves the write reached the real browser
    // clipboard (the stub delegates to it there and its permissions are
    // granted below).
    if (browserName === "chromium") {
      const clipboard = await page.evaluate(() => navigator.clipboard.readText());
      expect(clipboard).toBe(selectedCode);
    }
  });
});

test.describe("lens illustration", () => {
  test.use({ viewport: DESKTOP });

  test("the hero lens tracks the pointer and returns to idle", async ({ page }) => {
    await page.goto(LANDING);

    const lens = page.locator('[data-lens-id="hero"]');
    await expect.poll(() => lensState(page, "hero")).toBe("lens--idle");

    const box = (await lens.boundingBox())!;
    await page.mouse.move(box.x + box.width * 0.75, box.y + box.height * 0.3);
    await expect.poll(() => lensState(page, "hero")).toBe("lens--tracking");
    await expect
      .poll(() => page.locator('[data-lens-id="hero"] [data-lens-pan]').textContent())
      .toMatch(/^pan \+[1-9]\d*deg$/);

    await page.mouse.move(box.x + box.width * 2, box.y + box.height * 2);
    await expect.poll(() => lensState(page, "hero")).toBe("lens--idle");
    await expect
      .poll(() => page.locator('[data-lens-id="hero"] [data-lens-pan]').textContent())
      .toBe("pan 0deg");
  });

  test("the how-it-works lens follows the step nearest the viewport centre", async ({ page }) => {
    await page.goto(LANDING);

    const centerOf = async (id: string) => {
      await page.evaluate((stepId) => {
        const step = document.getElementById(stepId);
        if (!step) {
          return;
        }
        const rectangle = step.getBoundingClientRect();
        window.scrollTo(0, window.scrollY + rectangle.top - (window.innerHeight - rectangle.height) / 2);
      }, id);
    };

    await centerOf("how-step-2");
    await expect.poll(() => lensState(page, "how")).toBe("lens--tracking");
    await centerOf("how-step-3");
    await expect.poll(() => lensState(page, "how")).toBe("lens--privacy");
    await centerOf("how-step-4");
    await expect.poll(() => lensState(page, "how")).toBe("lens--idle");
  });
});

test("the theme toggle switches the theme and reports its state", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto(LANDING);

  const root = page.locator("html");
  const toggle = page.locator("#theme-toggle");
  await expect(root).not.toHaveClass(/light/);
  await expect(toggle).toHaveAttribute("aria-pressed", "false");

  await toggle.click();
  await expect(root).toHaveClass(/light/);
  await expect(toggle).toHaveAttribute("aria-pressed", "true");

  await page.reload();
  await expect(root).toHaveClass(/light/);
  await toggle.click();
  await expect(root).not.toHaveClass(/light/);
});

test.describe("mobile navigation", () => {
  test.use({ viewport: MOBILE });

  test("the menu opens, closes on Escape and hands focus back", async ({ page }) => {
    await page.goto(LANDING);

    const toggle = page.locator("#nav-toggle");
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-expanded", "true");
    await expect(page.locator("#nav-links .nav-link").first()).toBeVisible();

    await page.keyboard.press("Escape");
    await expect(toggle).toHaveAttribute("aria-expanded", "false");
    await expect(toggle).toBeFocused();
  });

  test("the how-it-works lens is hidden and its steps stay readable", async ({ page }) => {
    await page.goto(LANDING);
    await expect(page.locator('[data-lens-id="how"]')).toBeHidden();
    for (const step of [1, 2, 3, 4]) {
      await expect(page.locator(`#how-step-${step}`)).toBeVisible();
    }
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow, "the page scrolls horizontally").toBeLessThanOrEqual(0);
  });
});

const ARM32_AGENT = "Mozilla/5.0 (X11; Linux armv7l; rv:128.0) Gecko/20100101 Firefox/128.0";
const ARM64_AGENT = "Mozilla/5.0 (X11; Linux aarch64; rv:128.0) Gecko/20100101 Firefox/128.0";

async function visitAs(page: import("@playwright/test").Page, userAgent: string): Promise<void> {
  // Client hints would report the runner's real architecture, so the page has
  // to read the user agent string this test sets.
  await page.addInitScript((agent) => {
    Object.defineProperty(Navigator.prototype, "userAgent", { value: agent, configurable: true });
    Object.defineProperty(Navigator.prototype, "userAgentData", { value: undefined, configurable: true });
  }, userAgent);
  await page.goto(LANDING);
}

test.describe("download button", () => {
  test.use({ viewport: DESKTOP });

  test("a 64-bit ARM visitor gets the arm64 tarball and its size", async ({ page }) => {
    await visitAs(page, ARM64_AGENT);

    await expect(page.locator("#download-arch")).toHaveText("(arm64)");
    await expect(page.locator("#download-link")).toHaveAttribute("href", /emeet-pixyd_linux_arm64\.tar\.gz$/);
    await expect(page.locator("#download-verb")).toHaveText("Download");
    await expect(page.locator("#release-size-wrap")).toBeVisible();
  });

  test("a 32-bit ARM visitor is never sent to an asset the release lacks", async ({ page }) => {
    await visitAs(page, ARM32_AGENT);

    const link = page.locator("#download-link");
    await expect(page.locator("#download-arch")).toHaveText("(armv7)");
    const offered = (await link.getAttribute("data-armv7-href")) ?? "";
    await expect(link).toHaveAttribute("href", offered);
    if (offered.endsWith("_armv7.tar.gz")) {
      await expect(page.locator("#download-verb")).toHaveText("Download");
      await expect(page.locator("#release-size-wrap")).toBeVisible();
    } else {
      await expect(page.locator("#download-verb")).toHaveText("Get the source");
      await expect(page.locator("#release-size-wrap")).toBeHidden();
    }
  });
});

test.describe("without JavaScript", () => {
  test.use({ javaScriptEnabled: false, viewport: DESKTOP });

  test("all install panels, the navigation and the FAQ answers are readable", async ({ page }) => {
    await page.goto(LANDING);

    await expect(page.locator("[data-terminal-panel]")).toHaveCount(3);
    for (const panel of await page.locator("[data-terminal-panel]").all()) {
      await expect(panel).toBeVisible();
    }
    for (const link of await page.locator("#nav-links a").all()) {
      await expect(link).toBeVisible();
    }
    await expect(page.locator("#faq details[open]")).toHaveCount(1);
    await expect(page.locator("#download-link")).toHaveAttribute(
      "href",
      /releases\/latest\/download\/emeet-pixyd_linux_amd64\.tar\.gz$/,
    );
  });
});

type WindowWithCopied = Window & { __copied: string[] };

// Firefox and WebKit reject Playwright's clipboard permissions
// (`Unknown permission: clipboard-read` / `clipboard-write`), so the copy
// specs cannot use grantPermissions cross-browser. This stub replaces
// navigator.clipboard before any page script runs and records every write
// in window.__copied, which every engine can assert on; on Chromium it also
// delegates to the real clipboard (whose permissions Playwright grants) so
// that engine additionally proves the write reached it.
async function stubClipboard(page: import("@playwright/test").Page, delegateReal: boolean): Promise<void> {
  if (delegateReal) {
    await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  }
  await page.addInitScript((delegate) => {
    const copied: string[] = [];
    const real = navigator.clipboard;
    Object.defineProperty(window, "__copied", { value: copied, configurable: true });
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: {
        writeText: (text: string) => {
          copied.push(text);
          return delegate && real?.writeText ? real.writeText(text) : Promise.resolve();
        },
        readText: () =>
          delegate && real?.readText
            ? real.readText()
            : Promise.resolve(copied[copied.length - 1] ?? ""),
      },
    });
  }, delegateReal);
}
