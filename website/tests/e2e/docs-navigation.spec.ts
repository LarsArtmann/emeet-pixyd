// Reader behaviour over the docs area of the production build: the sidebar,
// the mobile docs navigation, the "On this page" table of contents, the
// previous/next pagination, Pagefind search, the code copy buttons, the
// per-page feedback link and the way back from the 404 page. Each test names
// one user-visible behaviour.

import { expect, test, type Page } from "@playwright/test";

const INSTALLATION = "/getting-started/installation/";
const DESKTOP = { width: 1440, height: 900 } as const;
const MOBILE = { width: 390, height: 844 } as const;

function docsSidebar(page: Page) {
  return page.getByRole("navigation", { name: "Main" });
}

function docsPane(page: Page) {
  // The mobile docs navigation is a popover pane that the header button opens.
  return page.locator("#starlight__sidebar");
}

function mobileMenuButton(page: Page) {
  // The header button carries no accessible name (upstream markup: only an
  // aria-hidden hamburger icon), so it is found by its invoker attribute.
  return page.locator('button[popovertarget="starlight__sidebar"]');
}

test.describe("docs sidebar", () => {
  test.use({ viewport: DESKTOP });

  test("the sidebar lists the documentation sections and marks the open page as the current page", async ({ page }) => {
    await page.goto(INSTALLATION);

    const sidebar = docsSidebar(page);
    for (const section of ["Getting Started", "Guides", "Architecture", "Reference", "Community"]) {
      await expect(sidebar.getByText(section, { exact: true })).toBeVisible();
    }
    await expect(sidebar.getByRole("link", { name: "Installation" })).toHaveAttribute("aria-current", "page");
    await expect(sidebar.getByRole("link", { name: "Quick Start" })).not.toHaveAttribute("aria-current", /.*/);
  });

  test("following a sidebar link navigates to that page and moves the current-page mark", async ({ page }) => {
    await page.goto(INSTALLATION);

    await docsSidebar(page).getByRole("link", { name: "Quick Start" }).click();
    await expect(page).toHaveURL(/\/getting-started\/quick-start\/$/);

    await expect(docsSidebar(page).getByRole("link", { name: "Quick Start" })).toHaveAttribute("aria-current", "page");
    await expect(docsSidebar(page).getByRole("link", { name: "Installation" })).not.toHaveAttribute("aria-current", /.*/);
  });

  test("a collapsible sidebar group expands and collapses from the keyboard", async ({ page }) => {
    await page.goto(INSTALLATION);

    const sidebar = docsSidebar(page);
    const summary = sidebar.locator("summary").filter({ hasText: "Control" });
    const group = summary.locator("xpath=..");
    const autoModes = sidebar.getByRole("link", { name: "Auto Modes" });
    await expect(autoModes).toBeVisible();

    await summary.focus();
    await page.keyboard.press("Enter");
    await expect(group).not.toHaveAttribute("open", "");
    await expect(autoModes).toBeHidden();

    await page.keyboard.press("Enter");
    await expect(group).toHaveAttribute("open", "");
    await expect(autoModes).toBeVisible();
  });
});

test.describe("mobile docs navigation", () => {
  test.use({ viewport: MOBILE });

  test("the header button opens the docs navigation and a link inside it navigates and closes it", async ({ page }) => {
    await page.goto(INSTALLATION);

    const pane = docsPane(page);
    await expect(pane).toBeHidden();

    const menuButton = mobileMenuButton(page);
    await menuButton.click();
    await expect(pane).toBeVisible();

    await pane.getByRole("link", { name: "Quick Start" }).click();
    await expect(page).toHaveURL(/\/getting-started\/quick-start\/$/);
    await expect(docsPane(page)).toBeHidden();
  });

  test("Escape closes the docs navigation and returns focus to the header button", async ({ page }) => {
    await page.goto(INSTALLATION);

    const menuButton = mobileMenuButton(page);
    await menuButton.click();
    await expect(docsPane(page)).toBeVisible();

    await page.keyboard.press("Escape");
    await expect(docsPane(page)).toBeHidden();
    await expect(menuButton).toBeFocused();
  });
});

test.describe("on this page", () => {
  test.use({ viewport: DESKTOP });

  test("the table of contents lists the page's headings in document order", async ({ page }) => {
    await page.goto(INSTALLATION);

    const toc = page.getByRole("navigation", { name: "On this page" });
    await expect(toc.getByRole("heading", { name: "On this page" })).toBeVisible();

    const tocHrefs = await toc
      .getByRole("link")
      .evaluateAll((links) => links.map((link) => link.getAttribute("href") ?? ""));
    const headingIds: string[] = await page.evaluate(() =>
      [...document.querySelectorAll("main h1[id], main h2[id], main h3[id]")].map((heading) => `#${heading.id}`),
    );
    expect(tocHrefs).toEqual(headingIds);
  });

  test("activating a table of contents entry scrolls the heading into view and updates the URL hash", async ({ page }) => {
    await page.goto(INSTALLATION);

    const entry = page
      .getByRole("navigation", { name: "On this page" })
      .getByRole("link", { name: "Install", exact: true });
    await entry.click();
    await expect(page).toHaveURL(/\/getting-started\/installation\/#install$/);
    await expect(page.locator("#install")).toBeInViewport();
  });
});

test.describe("previous and next", () => {
  test.use({ viewport: DESKTOP });

  test("the pagination links at the bottom lead to the adjacent pages", async ({ page }) => {
    await page.goto(INSTALLATION);

    const next = page.getByRole("link", { name: /^Next/ });
    await expect(page.getByRole("link", { name: /^Previous/ })).toHaveAttribute("href", "/getting-started/");
    await expect(next).toHaveAttribute("href", "/getting-started/quick-start/");
    await expect(next).toContainText("Quick Start");

    await next.click();
    await expect(page).toHaveURL(/\/getting-started\/quick-start\/$/);
    await expect(page.getByRole("link", { name: /^Previous/ })).toHaveAttribute("href", INSTALLATION);
  });
});

test.describe("search", () => {
  test.use({ viewport: DESKTOP });

  test("the keyboard shortcut opens search, a term from one page shows it and activating it navigates", async ({ page }) => {
    await page.goto(INSTALLATION);

    await page.keyboard.press("Control+k");
    const dialog = page.getByRole("dialog", { name: "Search" });
    await expect(dialog).toBeVisible();

    const input = dialog.getByPlaceholder("Search");
    await expect(input).toBeVisible();
    // "authelia" appears on exactly one docs page.
    await input.fill("authelia");
    const result = dialog.getByRole("link", { name: "Monitoring & Health Checks", exact: true });
    await expect(result).toBeVisible();

    await result.click();
    await expect(page).toHaveURL(/\/guides\/monitoring\/$/);
  });

  test("the search button opens search and the typed term surfaces its page", async ({ page }) => {
    await page.goto(INSTALLATION);

    const searchButton = page.getByRole("button", { name: "Search", exact: true });
    await expect(searchButton).toBeEnabled();
    await searchButton.click();

    const dialog = page.getByRole("dialog", { name: "Search" });
    const input = dialog.getByPlaceholder("Search");
    await expect(input).toBeVisible();
    // "breaker" appears on exactly one docs page.
    await input.fill("breaker");
    const result = dialog.getByRole("link", { name: "Prometheus Metrics", exact: true });
    await expect(result).toBeVisible();

    await result.click();
    await expect(page).toHaveURL(/\/guides\/metrics\/$/);
  });
});

test.describe("code copy", () => {
  test.use({ viewport: DESKTOP });

  test("the copy button puts the shown code on the clipboard and reports the copied state", async ({ page, browserName }) => {
    await stubClipboard(page, browserName === "chromium");
    await page.goto(INSTALLATION);
    await page.getByRole("tab", { name: "Other distributions" }).click();

    // Two tabs carry this command block today; scope to the visible one — the
    // panel the reader is looking at after clicking the tab.
    const block = page
      .locator('[role="tabpanel"]:not([hidden]) figure')
      .filter({ hasText: "sudo udevadm control" });
    await expect(block).toHaveCount(1);
    const copyButton = block.getByRole("button", { name: "Copy to clipboard" });
    const expected = ((await copyButton.getAttribute("data-code")) ?? "").replaceAll("\u007f", "\n");

    await copyButton.click();
    // The same user-visible fact on every engine: the copy action recorded
    // exactly the code shown. Firefox and WebKit reject Playwright's clipboard
    // permissions (`Unknown permission: clipboard-read` / `clipboard-write`),
    // so the shared assertion reads the stub's record, not a real clipboard.
    const copied = await page.evaluate(
      () => (window as unknown as WindowWithCopied).__copied[(window as unknown as WindowWithCopied).__copied.length - 1] ?? "",
    );
    expect(copied, "the clipboard holds the code shown").toBe(expected);
    await expect(block.locator("[aria-live]")).toContainText("Copied!");
    await expect(block.getByText("Copied!")).toBeVisible();
    // Chromium additionally proves the write reached the real browser
    // clipboard (the stub delegates to it there and its permissions are
    // granted below).
    if (browserName === "chromium") {
      const clipboard = await page.evaluate(() => navigator.clipboard.readText());
      expect(clipboard, "the real clipboard holds the code shown").toBe(expected);
    }
  });
});

test.describe("report a problem link", () => {
  test.use({ viewport: DESKTOP });

  test("every docs page ends with a GitHub new-issue link that carries the page path", async ({ page }) => {
    const paths = [
      "/getting-started/installation/",
      "/getting-started/quick-start/",
      "/guides/auto-modes/",
      "/reference/security/",
      "/troubleshooting/",
    ];
    for (const path of paths) {
      await page.goto(path);
      const link = page.getByRole("link", { name: "Report a problem on this page" });
      await expect(link).toBeVisible();

      const href = await link.getAttribute("href");
      expect(href, `GitHub new-issue URL on ${path}`).toMatch(
        /^https:\/\/github\.com\/LarsArtmann\/emeet-pixyd\/issues\/new\?/,
      );
      const issue = new URL(href as string);
      expect(issue.searchParams.get("labels")).toBe("documentation");
      expect(issue.searchParams.get("body"), `page path carried on ${path}`).toContain(path);
    }
  });
});

test.describe("not found page", () => {
  test.use({ viewport: DESKTOP });

  test("the 404 page offers a working way back to the docs", async ({ page }) => {
    await page.goto("/this-path-does-not-exist/");

    const backLink = page.getByRole("link", { name: "Start here" });
    await expect(backLink).toBeVisible();
    await backLink.click();

    await expect(page).toHaveURL(/\/getting-started\/$/);
    await expect(page.getByRole("heading", { level: 1, name: "Start here" })).toBeVisible();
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
