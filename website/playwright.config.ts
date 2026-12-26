// E2E tests run against the production build in dist/ served by `astro preview`, never the dev
// server, so they exercise what ships. CI forces retries and a fresh preview; on NixOS set
// PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH to a system Chromium, since Playwright's own cannot run.
//
// Three projects: `pnpm exec playwright test` runs all of them (CI's proof for the other
// engines); select a subset locally without editing this file via --project, e.g.
//   pnpm exec playwright test --project=chromium
// (repeat the flag to combine: --project=chromium --project=firefox).

import { defineConfig } from "@playwright/test";

const HOST = "127.0.0.1";
const PORT = 4321;
const BASE_URL = `http://${HOST}:${PORT}/`;

export default defineConfig({
  testDir: "./tests/e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI
    ? [["github"], ["html", { open: "never" }]]
    : "list",
  outputDir: "./test-results",

  use: {
    baseURL: BASE_URL,
    trace: "retain-on-failure",
  },

  // The executable-path override is Chromium-only and lives in the chromium project on purpose:
  // Playwright does not read PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH itself (verified in
  // playwright-core 1.66.1), and a global launchOptions override would point firefox/webkit at
  // the Chromium binary wherever the variable is set (NixOS). CI leaves the variable unset, so
  // all three engines use their downloaded builds. Responsive specs set their own viewport.
  projects: [
    {
      name: "chromium",
      use: {
        browserName: "chromium",
        viewport: { width: 1280, height: 720 },
        launchOptions: {
          executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH,
        },
      },
    },
    {
      name: "firefox",
      use: {
        browserName: "firefox",
        viewport: { width: 1280, height: 720 },
      },
    },
    {
      name: "webkit",
      use: {
        browserName: "webkit",
        viewport: { width: 1280, height: 720 },
      },
    },
  ],

  webServer: {
    // `--ignore-lock` keeps the preview a plain foreground child. Without it, Astro backgrounds
    // the server whenever an AI agent is detected, so this command exits at once and Playwright
    // aborts with "exited early" (or, losing that race, never stops the detached server).
    command: `pnpm exec astro preview --host ${HOST} --port ${PORT} --ignore-lock`,
    url: BASE_URL,
    timeout: 120_000,
    // CI must test the build it just produced; locally a running preview is reused.
    reuseExistingServer: !process.env.CI,
  },
});
