import { defineConfig } from "@playwright/test";

// No webServer here on purpose: the daemon under test is a simulated one
// started by the Go test TestWebUIE2E, never a developer's real daemon.
const baseURL = process.env.WEBUI_BASE_URL;
if (!baseURL) {
  throw new Error(
    "WEBUI_BASE_URL is not set. Run the suite through Go so it targets a simulated daemon: " +
      "go test -tags=e2e -run '^TestWebUIE2E$' .",
  );
}

export default defineConfig({
  testDir: "./e2e",
  workers: 1,
  fullyParallel: false,
  forbidOnly: Boolean(process.env.CI),
  retries: 0,
  reporter: "list",
  use: {
    baseURL,
    trace: "retain-on-failure",
    launchOptions: {
      executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH,
    },
  },
});
