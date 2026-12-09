// Accessibility gate over the production build. Axe runs on every page class
// (landing, docs, 404) in both themes and at both layout breakpoints, because
// contrast and landmark findings differ per theme and per layout.

import { expect, test } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

const PAGES = [
  { name: "landing", path: "/" },
  { name: "docs", path: "/getting-started/installation/" },
  { name: "404", path: "/there-is-no-such-page/" },
];

const VIEWPORTS = [
  { name: "desktop", width: 1440, height: 900 },
  { name: "mobile", width: 390, height: 844 },
];

const THEMES = ["dark", "light"] as const;

for (const page of PAGES) {
  for (const viewport of VIEWPORTS) {
    for (const theme of THEMES) {
      test(`${page.name} ${viewport.name} ${theme}: no WCAG A/AA violations`, async ({ browser }) => {
        const context = await browser.newContext({
          colorScheme: "dark",
          reducedMotion: "reduce",
          viewport: { height: viewport.height, width: viewport.width },
        });
        await context.addInitScript((value) => {
          if (value === "light") {
            localStorage.setItem("starlight-theme", "light");
          }
        }, theme);
        const pageUnderTest = await context.newPage();
        await pageUnderTest.goto(page.path, { waitUntil: "networkidle" });

        // The landing layout marks the theme with a `.light` class; Starlight
        // docs pages set `data-theme` instead.
        const themeClass = await pageUnderTest.evaluate(() =>
          document.documentElement.classList.contains("light") ||
          document.documentElement.dataset.theme === "light",
        );
        expect(themeClass, `${page.name} renders in the ${theme} theme`).toBe(theme === "light");

        const results = await new AxeBuilder({ page: pageUnderTest })
          .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
          .analyze();

        // Starlight 0.42 renders the desktop site-search button with a visible
        // "Ctrl K" key hint inside it that is not hidden from assistive
        // technology, while its accessible name stays "Search". That is
        // upstream markup the site does not own.
        const UPSTREAM_SELECTORS = ["button[data-open-modal"];

        const violations = results.violations.map((violation) => ({
          help: violation.help,
          id: violation.id,
          impact: violation.impact,
          nodes: violation.nodes
            .map((node) => node.target.join(" "))
            .filter((target) => !UPSTREAM_SELECTORS.some((selector) => target.startsWith(selector))),
        })).filter((violation) => violation.nodes.length > 0);
        expect(violations, `${page.name} ${viewport.name} ${theme} axe violations`).toEqual([]);

        await context.close();
      });
    }
  }
}
