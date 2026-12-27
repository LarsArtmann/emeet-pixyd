// The per-page meta lines on docs pages: the build-injected reading-time line
// under the page title and Starlight's git-based last-updated date in the
// docs footer. Both are docs-only by design: the landing and the 404 page
// carry neither line.

import { expect, test } from "@playwright/test";

const DOCS_PAGES = [
  "/getting-started/quick-start/",
  "/guides/monitoring/",
];

const NON_DOCS_PAGES = ["/", "/there-is-no-such-page/"];

test.describe("docs page meta lines", () => {
  for (const path of DOCS_PAGES) {
    test(`${path} shows a reading time and the page's last-updated date`, async ({ page }) => {
      await page.goto(path);

      const readingTime = page.locator("p.reading-time");
      await expect(readingTime).toHaveText(/^\d+ min read$/);

      const lastUpdated = page.locator("footer .meta p");
      await expect(lastUpdated).toHaveText(/Last updated:.*\d{4}/);
      const time = lastUpdated.locator("time");
      await expect(time).toHaveCount(1);
      await expect(time).toHaveAttribute("datetime", /^\d{4}-\d{2}-\d{2}T/);
      await expect(time).toContainText(/\d{4}/);
    });
  }

  for (const path of NON_DOCS_PAGES) {
    test(`${path} carries neither line`, async ({ page }) => {
      await page.goto(path);

      await expect(page.locator("p.reading-time")).toHaveCount(0);
      await expect(page.locator("footer .meta p")).toHaveCount(0);
    });
  }
});
