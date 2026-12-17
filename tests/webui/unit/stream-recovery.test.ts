import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

const PINNED_TIME = new Date("2026-12-07T01:02:03Z");
const STREAM_SRC = "/api/stream";
const RECONNECTING_LABEL = "Reconnecting… (1/10)";
const UNAVAILABLE_LABEL = "Stream unavailable — reload page to retry";

function runApp(): void {
  new Function(appSource)();
}

function streamSrcAt(msAfterPin: number): string {
  return `${STREAM_SRC}?${PINNED_TIME.getTime() + msAfterPin}`;
}

function image(): HTMLImageElement {
  return document.getElementById("preview-img") as HTMLImageElement;
}

function fallback(): HTMLElement {
  return document.getElementById("preview-fallback") as HTMLElement;
}

function fallbackLabel(): HTMLElement {
  return fallback().querySelector("div:last-child") as HTMLElement;
}

/** Reports a stream error on the preview image. */
function fail(): void {
  image().dispatchEvent(new Event("error"));
}

/** Reports a successful stream load on the preview image. */
function succeed(): void {
  image().dispatchEvent(new Event("load"));
}

describe("Live preview error recovery", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(PINNED_TIME);
    document.body.innerHTML =
      '<img id="preview-img" src="/api/stream">' +
      '<div id="preview-fallback" style="display:none"><div>icon</div><div>placeholder</div></div>';

    runApp();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("loads without throwing when the page has no preview image", () => {
    document.body.innerHTML = "";

    expect(() => {
      runApp();
      vi.advanceTimersByTime(60000);
    }).not.toThrow();
  });

  it("recovers a preview image morphed in after app startup", () => {
    document.body.innerHTML = '<div id="preview"></div>';
    runApp();
    document.body.innerHTML =
      '<img id="preview-img" src="/api/stream">' +
      '<div id="preview-fallback" style="display:none"><div>icon</div><div>placeholder</div></div>';

    fail();

    expect(image().style.display).toBe("none");
    expect(fallback().style.display).toBe("flex");
    expect(fallbackLabel().textContent).toBe(RECONNECTING_LABEL);
  });

  it("shows Reconnecting… (1/10) and does not reload during the first three seconds", () => {
    fail();

    expect(image().style.display).toBe("none");
    expect(fallback().style.display).toBe("flex");
    expect(fallbackLabel().textContent).toBe(RECONNECTING_LABEL);

    vi.advanceTimersByTime(2999);
    expect(image().getAttribute("src")).toBe(STREAM_SRC);
    expect(image().style.display).toBe("none");
    expect(fallback().style.display).toBe("flex");
  });

  it("reconnects three seconds after the first error", () => {
    fail();

    vi.advanceTimersByTime(3000);

    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));
    expect(image().style.display).toBe("");
    expect(fallback().style.display).toBe("none");
  });

  it("waits six seconds after a second error and twelve after a third", () => {
    fail();
    vi.advanceTimersByTime(3000);
    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));

    fail();
    expect(fallbackLabel().textContent).toBe("Reconnecting… (2/10)");
    vi.advanceTimersByTime(5999);
    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));
    expect(image().style.display).toBe("none");
    vi.advanceTimersByTime(1);
    expect(image().getAttribute("src")).toBe(streamSrcAt(9000));

    fail();
    expect(fallbackLabel().textContent).toBe("Reconnecting… (3/10)");
    vi.advanceTimersByTime(11999);
    expect(image().getAttribute("src")).toBe(streamSrcAt(9000));
    vi.advanceTimersByTime(1);
    expect(image().getAttribute("src")).toBe(streamSrcAt(21000));
    expect(image().style.display).toBe("");
    expect(fallback().style.display).toBe("none");
  });

  it("doubles the retry delay up to thirty seconds and no further", () => {
    const delays = [3000, 6000, 12000, 24000, 30000, 30000];
    let lastSource = STREAM_SRC;
    let elapsed = 0;

    for (const [index, delay] of delays.entries()) {
      fail();
      expect(fallbackLabel().textContent).toBe(`Reconnecting… (${index + 1}/10)`);

      vi.advanceTimersByTime(delay - 1);
      expect(image().getAttribute("src")).toBe(lastSource);

      vi.advanceTimersByTime(1);
      elapsed += delay;
      lastSource = streamSrcAt(elapsed);
      expect(image().getAttribute("src")).toBe(lastSource);
      expect(image().style.display).toBe("");
      expect(fallback().style.display).toBe("none");
    }
  });

  it("counts the next error as 1 of 10 again after a successful load", () => {
    fail();
    vi.advanceTimersByTime(3000);
    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));
    succeed();

    fail();
    expect(fallbackLabel().textContent).toBe(RECONNECTING_LABEL);
    vi.advanceTimersByTime(2999);
    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));
    vi.advanceTimersByTime(1);
    expect(image().getAttribute("src")).toBe(streamSrcAt(6000));
  });

  it("ignores an error that arrives while a retry is already pending", () => {
    fail();
    fail();
    fail();

    expect(fallbackLabel().textContent).toBe(RECONNECTING_LABEL);
    vi.advanceTimersByTime(2999);
    expect(image().getAttribute("src")).toBe(STREAM_SRC);
    vi.advanceTimersByTime(1);
    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));
    expect(image().style.display).toBe("");
    expect(fallback().style.display).toBe("none");

    vi.advanceTimersByTime(600000);
    expect(image().getAttribute("src")).toBe(streamSrcAt(3000));
  });

  it("gives up with Stream unavailable after ten failed retries and never reloads again", () => {
    const delays = [3000, 6000, 12000, 24000, 30000, 30000, 30000, 30000, 30000, 30000];
    let elapsed = 0;

    for (const [index, delay] of delays.entries()) {
      fail();
      expect(fallbackLabel().textContent).toBe(`Reconnecting… (${index + 1}/10)`);
      vi.advanceTimersByTime(delay);
      elapsed += delay;
      expect(image().getAttribute("src")).toBe(streamSrcAt(elapsed));
    }
    expect(image().style.display).toBe("");
    expect(fallback().style.display).toBe("none");

    fail();
    expect(image().style.display).toBe("none");
    expect(fallback().style.display).toBe("flex");
    expect(fallbackLabel().textContent).toBe(UNAVAILABLE_LABEL);

    vi.advanceTimersByTime(600000);
    expect(image().getAttribute("src")).toBe(streamSrcAt(elapsed));
    expect(image().style.display).toBe("none");
    expect(fallback().style.display).toBe("flex");
  });
});
