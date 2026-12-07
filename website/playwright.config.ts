// E2E tests run against the production build in dist/ served by `astro preview`, never the dev
// server, so they exercise what ships. CI forces retries and a fresh preview; on NixOS set
// PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH to a system Chromium, since Playwright's own cannot run.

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
    launchOptions: {
      executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH,
    },
  },

  // One browser on purpose: responsive specs set their own viewport.
  projects: [
    {
      name: "chromium",
      use: {
        browserName: "chromium",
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
