import { describe, it, expect, beforeEach } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

type SetSSEStateFn = (state: string) => void;

function runApp(): void {
  new Function(appSource)();
}

function setSSEState(): SetSSEStateFn {
  return (window as unknown as { setSSEState: SetSSEStateFn }).setSSEState;
}

function indicator(): HTMLElement {
  return document.getElementById("sse-indicator") as HTMLElement;
}

function banner(): HTMLElement {
  return document.getElementById("offline-banner") as HTMLElement;
}

function loadAppWithBothElements(): void {
  document.body.innerHTML =
    '<span id="sse-indicator"></span><div id="offline-banner"></div>';
  runApp();
}

function dispatchDatastar(detail?: Record<string, unknown>): void {
  document.dispatchEvent(
    detail === undefined
      ? new CustomEvent("datastar-fetch")
      : new CustomEvent("datastar-fetch", { detail }),
  );
}

describe("Live-update connection indicator", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
  });

  it("loads without throwing when the page has neither element", () => {
    expect(() => runApp()).not.toThrow();
  });

  it("turns green with an accessible label once data flows", () => {
    loadAppWithBothElements();

    setSSEState()("connected");

    expect(indicator().className).toBe("sse-indicator connected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates connected",
    );
    expect(banner().style.display).toBe("none");
  });

  it("turns red with an accessible label and shows the offline banner when disconnected", () => {
    loadAppWithBothElements();

    setSSEState()("disconnected");

    expect(indicator().className).toBe("sse-indicator disconnected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates disconnected",
    );
    expect(banner().style.display).toBe("flex");
  });

  it("falls back to the connecting label for any other state and hides the banner", () => {
    loadAppWithBothElements();

    setSSEState()("");

    // The script builds the class via string concatenation, so the empty
    // state leaves a trailing space after "sse-indicator".
    expect(indicator().className).toBe("sse-indicator ");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates connecting",
    );
    expect(banner().style.display).toBe("none");
  });

  it.each<{
    event: string;
    state: string;
    className: string;
    ariaLabel: string;
    bannerDisplay: string;
  }>([
    {
      event: "datastar-patch-elements",
      state: "connected",
      className: "sse-indicator connected",
      ariaLabel: "Live updates connected",
      bannerDisplay: "none",
    },
    {
      event: "datastar-patch-signals",
      state: "connected",
      className: "sse-indicator connected",
      ariaLabel: "Live updates connected",
      bannerDisplay: "none",
    },
    {
      event: "retrying",
      state: "disconnected",
      className: "sse-indicator disconnected",
      ariaLabel: "Live updates disconnected",
      bannerDisplay: "flex",
    },
    {
      event: "retries-failed",
      state: "disconnected",
      className: "sse-indicator disconnected",
      ariaLabel: "Live updates disconnected",
      bannerDisplay: "flex",
    },
    {
      event: "started",
      state: "connecting",
      className: "sse-indicator ",
      ariaLabel: "Live updates connecting",
      bannerDisplay: "none",
    },
  ])(
    "maps the $event event to the $state state",
    ({ event, className, ariaLabel, bannerDisplay }) => {
      loadAppWithBothElements();

      dispatchDatastar({ type: event });

      expect(indicator().className).toBe(className);
      expect(indicator().getAttribute("aria-label")).toBe(ariaLabel);
      expect(banner().style.display).toBe(bannerDisplay);
    },
  );

  it("ignores an unknown event type, leaving the previous state untouched", () => {
    loadAppWithBothElements();
    setSSEState()("connected");

    dispatchDatastar({ type: "something-unheard-of" });

    expect(indicator().className).toBe("sse-indicator connected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates connected",
    );
    expect(banner().style.display).toBe("none");
  });

  it("ignores an event without a detail, leaving the previous state untouched", () => {
    loadAppWithBothElements();
    setSSEState()("disconnected");

    dispatchDatastar();

    expect(indicator().className).toBe("sse-indicator disconnected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates disconnected",
    );
    expect(banner().style.display).toBe("flex");
  });

  it("ignores an event whose detail has no type, leaving the previous state untouched", () => {
    loadAppWithBothElements();
    setSSEState()("disconnected");

    dispatchDatastar({});

    expect(indicator().className).toBe("sse-indicator disconnected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates disconnected",
    );
    expect(banner().style.display).toBe("flex");
  });

  it("still updates the indicator without throwing when the banner is missing", () => {
    document.body.innerHTML = '<span id="sse-indicator"></span>';
    runApp();

    expect(() => setSSEState()("disconnected")).not.toThrow();
    expect(indicator().className).toBe("sse-indicator disconnected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates disconnected",
    );
  });

  it("still shows the banner without throwing when the indicator is missing", () => {
    document.body.innerHTML = '<div id="offline-banner"></div>';
    runApp();

    expect(() => setSSEState()("disconnected")).not.toThrow();
    expect(banner().style.display).toBe("flex");
  });

  it("shows the banner when the connection drops after data flowed", () => {
    loadAppWithBothElements();

    dispatchDatastar({ type: "datastar-patch-elements" });
    expect(banner().style.display).toBe("none");

    dispatchDatastar({ type: "retrying" });

    expect(indicator().className).toBe("sse-indicator disconnected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates disconnected",
    );
    expect(banner().style.display).toBe("flex");
  });

  it("hides the banner again when data flows after a dropout", () => {
    loadAppWithBothElements();

    dispatchDatastar({ type: "retries-failed" });
    expect(banner().style.display).toBe("flex");

    dispatchDatastar({ type: "datastar-patch-signals" });

    expect(indicator().className).toBe("sse-indicator connected");
    expect(indicator().getAttribute("aria-label")).toBe(
      "Live updates connected",
    );
    expect(banner().style.display).toBe("none");
  });
});
