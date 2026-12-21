import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

const PINNED_TIME = new Date("2026-12-07T01:02:03Z");
const REFRESH_MS = 30000;
const TWO_MINUTES_AGO = "Last synced 2 minutes ago · v1.2.3";
const THREE_MINUTES_AGO = "Last synced 3 minutes ago · v1.2.3";

function runApp(): void {
  new Function(appSource)();
}

/** Unix-seconds timestamp `seconds` before the pinned time. */
function timestampSecondsAgo(seconds: number): string {
  return String(Math.floor(PINNED_TIME.getTime() / 1000) - seconds);
}

function lastSyncedSpans(): NodeListOf<HTMLElement> {
  return document.querySelectorAll(".last-synced");
}

describe("Relative Last synced refresher", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(PINNED_TIME);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("recomputes the relative label every thirty seconds and keeps the version suffix", () => {
    document.body.innerHTML =
      `<span class="last-synced" data-timestamp="${timestampSecondsAgo(150)}">` +
      `${TWO_MINUTES_AGO}</span>`;

    runApp();

    // The server text is already 2.5 minutes stale, so the first pass
    // normalizes it without changing the visible label.
    expect(lastSyncedSpans()[0].textContent).toBe(TWO_MINUTES_AGO);

    vi.advanceTimersByTime(REFRESH_MS);

    expect(lastSyncedSpans()[0].textContent).toBe(THREE_MINUTES_AGO);
  });

  it("leaves zero and non-numeric timestamps untouched", () => {
    document.body.innerHTML =
      `<span class="last-synced" data-timestamp="0">${TWO_MINUTES_AGO}</span>` +
      `<span class="last-synced" data-timestamp="not-a-number">${TWO_MINUTES_AGO}</span>`;

    runApp();
    vi.advanceTimersByTime(REFRESH_MS);

    expect(lastSyncedSpans()[0].textContent).toBe(TWO_MINUTES_AGO);
    expect(lastSyncedSpans()[1].textContent).toBe(TWO_MINUTES_AGO);
  });
});
