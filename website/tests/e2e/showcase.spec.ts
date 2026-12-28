// Showcase checks: each crop renders a <picture> with an AVIF source and a
// WebP fallback, carries one numbered badge per callout with a matching
// ordered legend, and the badges stay inside the figure box on desktop and
// mobile. Each test names one user-visible behaviour.

import { expect, test } from "@playwright/test";

const LANDING = "/#showcase";
const DESKTOP = { width: 1440, height: 900 } as const;
const MOBILE = { width: 390, height: 844 } as const;

const FIGURES = [
  { avif: "/screenshots/webui-modes.avif", labels: ["Track", "Idle", "Privacy"] },
  { avif: "/screenshots/webui-audio-settings.avif", labels: ["Microphone mode", "Gesture control", "Auto mode"] },
];

test.describe("showcase", () => {
  test.use({ viewport: DESKTOP });

  test("each figure serves an AVIF source with a WebP fallback", async ({ page }) => {
    await page.goto(LANDING);
    for (const figure of FIGURES) {
      const scope = page.locator("#showcase figure").filter({ has: page.locator(`img[src="${figure.avif.replace(".avif", ".webp")}"]`) });
      await expect(scope.locator('source[type="image/avif"]')).toHaveAttribute("srcset", figure.avif);
      const img = scope.locator("img");
      await expect(img).toHaveAttribute("decoding", "async");
      await expect(img).toHaveAttribute("loading", "lazy");
    }
  });

  for (const viewport of [{ name: "desktop", size: DESKTOP }, { name: "mobile", size: MOBILE }]) {
    test.describe(`badges at ${viewport.name} width`, () => {
      test.use({ viewport: viewport.size });

      test("badges match the callouts and stay inside their figure", async ({ page }) => {
      await page.goto(LANDING);

      const figures = page.locator("#showcase figure");
      await expect(figures).toHaveCount(FIGURES.length);

      for (let index = 0; index < FIGURES.length; index += 1) {
        const figure = figures.nth(index);
        const badges = figure.locator("[data-showcase-badge]");
        await expect(badges).toHaveCount(FIGURES[index].labels.length);

        const legend = figure.locator("ol li");
        await expect(legend).toHaveText(FIGURES[index].labels);

        const figureBox = await figure.boundingBox();
        expect(figureBox, "the figure has a rendered box").not.toBeNull();
        for (let badge = 0; badge < await badges.count(); badge += 1) {
          const box = await badges.nth(badge).boundingBox();
          expect(box, "the badge has a rendered box").not.toBeNull();
          expect(box!.x).toBeGreaterThanOrEqual(figureBox!.x);
          expect(box!.y).toBeGreaterThanOrEqual(figureBox!.y);
          expect(box!.x + box!.width).toBeLessThanOrEqual(figureBox!.x + figureBox!.width);
          expect(box!.y + box!.height).toBeLessThanOrEqual(figureBox!.y + figureBox!.height);
        }
      }
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
      });
    });
  }
});
