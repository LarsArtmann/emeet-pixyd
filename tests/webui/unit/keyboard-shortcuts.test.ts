import { describe, it, expect, beforeEach, vi, type Mock } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

const LEGEND_MARKUP = `
  <button id="shortcut-fab" aria-expanded="false">?</button>
  <div id="shortcut-legend" hidden>
    <button id="legend-close">Close</button>
  </div>
`;

const MODE_BUTTONS_MARKUP = `
  <button class="mode-track">Track</button>
  <button class="mode-idle">Idle</button>
  <button class="mode-privacy">Privacy</button>
`;

const CENTER_BUTTON_MARKUP = `
  <button aria-label="Center camera">Center</button>
`;

const SLIDERS_MARKUP = `
  <input type="range" id="slider-pan" min="-150" max="150" value="0">
  <input type="range" id="slider-tilt" min="-90" max="90" value="0">
  <input type="range" id="slider-zoom" min="100" max="150" value="100">
`;

const PAGE_MARKUP =
  LEGEND_MARKUP + MODE_BUTTONS_MARKUP + CENTER_BUTTON_MARKUP + SLIDERS_MARKUP;

const PAGE_WITHOUT_MODE_BUTTONS_MARKUP =
  LEGEND_MARKUP + CENTER_BUTTON_MARKUP + SLIDERS_MARKUP;

const PAGE_WITHOUT_CENTER_BUTTON_MARKUP =
  LEGEND_MARKUP + MODE_BUTTONS_MARKUP + SLIDERS_MARKUP;

const PAGE_WITHOUT_SLIDERS_MARKUP =
  LEGEND_MARKUP + MODE_BUTTONS_MARKUP + CENTER_BUTTON_MARKUP;

// happy-dom keeps one document for the whole file, so every runApp() would
// stack another keydown listener on document and one keypress would run the
// handler once per test so far. Record what each run adds and drop the
// previous run's document listeners before loading again.
const documentListeners: Array<{ type: string; listener: EventListener }> = [];

function runApp(): void {
  const originalAddEventListener = document.addEventListener.bind(document);
  document.addEventListener = ((
    type: string,
    listener: EventListener,
    options?: boolean | AddEventListenerOptions,
  ) => {
    documentListeners.push({ type, listener });
    return originalAddEventListener(type, listener, options);
  }) as typeof document.addEventListener;
  try {
    new Function(appSource)();
  } finally {
    document.addEventListener = originalAddEventListener;
  }
}

function loadPage(markup: string = PAGE_MARKUP): void {
  for (const { type, listener } of documentListeners) {
    document.removeEventListener(type, listener);
  }
  documentListeners.length = 0;
  document.body.innerHTML = markup;
  runApp();
}

function pressKey(key: string, target: EventTarget = document): KeyboardEvent {
  const event = new KeyboardEvent("keydown", {
    key,
    bubbles: true,
    cancelable: true,
  });
  target.dispatchEvent(event);
  return event;
}

function legend(): HTMLElement {
  return document.getElementById("shortcut-legend") as HTMLElement;
}

function fab(): HTMLElement {
  return document.getElementById("shortcut-fab") as HTMLElement;
}

function slider(axis: string): HTMLInputElement {
  return document.getElementById("slider-" + axis) as HTMLInputElement;
}

function sliderValues(): Record<string, string> {
  return {
    pan: slider("pan").value,
    tilt: slider("tilt").value,
    zoom: slider("zoom").value,
  };
}

function clickSpy(button: Element): Mock {
  const clicks = vi.fn();
  button.addEventListener("click", clicks);
  return clicks;
}

function inputSpy(element: Element): Mock {
  const inputs = vi.fn();
  element.addEventListener("input", inputs);
  return inputs;
}

describe("Keyboard shortcuts", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
  });

  it.each([
    { key: "t", name: "track", selector: ".mode-track" },
    { key: "i", name: "idle", selector: ".mode-idle" },
    { key: "p", name: "privacy", selector: ".mode-privacy" },
  ])(
    "switches to $name mode and prevents the default when the user presses $key",
    ({ key, selector }) => {
      loadPage();
      const clicks = clickSpy(document.querySelector(selector) as Element);

      const event = pressKey(key);

      expect(clicks).toHaveBeenCalledTimes(1);
      expect(event.defaultPrevented).toBe(true);
    },
  );

  it("starts tracking when the user presses T", () => {
    loadPage();
    const trackClicks = clickSpy(document.querySelector(".mode-track") as Element);
    const idleClicks = clickSpy(document.querySelector(".mode-idle") as Element);

    const event = pressKey("T");

    expect(trackClicks).toHaveBeenCalledTimes(1);
    expect(idleClicks).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(true);
  });

  it.each(["t", "i", "p"])(
    "does nothing and throws nothing when the user presses $key with no mode buttons",
    (key) => {
      loadPage(PAGE_WITHOUT_MODE_BUTTONS_MARKUP);
      const centerClicks = clickSpy(
        document.querySelector('[aria-label="Center camera"]') as Element,
      );

      const event = pressKey(key);

      expect(centerClicks).not.toHaveBeenCalled();
      expect(legend().hidden).toBe(true);
      expect(event.defaultPrevented).toBe(true);
    },
  );

  it("does not click a disabled mode button when the user presses t", () => {
    loadPage();
    const track = document.querySelector(".mode-track") as HTMLButtonElement;
    track.disabled = true;
    const clicks = clickSpy(track);

    const event = pressKey("t");

    expect(clicks).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(true);
  });

  it("clicks the Center camera button and prevents the default when the user presses c", () => {
    loadPage();
    const clicks = clickSpy(
      document.querySelector('[aria-label="Center camera"]') as Element,
    );

    const event = pressKey("c");

    expect(clicks).toHaveBeenCalledTimes(1);
    expect(event.defaultPrevented).toBe(true);
  });

  it("does nothing when the user presses c and there is no Center camera button", () => {
    loadPage(PAGE_WITHOUT_CENTER_BUTTON_MARKUP);
    const trackClicks = clickSpy(document.querySelector(".mode-track") as Element);

    const event = pressKey("c");

    expect(trackClicks).not.toHaveBeenCalled();
    expect(legend().hidden).toBe(true);
    expect(event.defaultPrevented).toBe(true);
  });

  it("does not click a disabled Center camera button when the user presses c", () => {
    loadPage();
    const center = document.querySelector(
      '[aria-label="Center camera"]',
    ) as HTMLButtonElement;
    center.disabled = true;
    const clicks = clickSpy(center);

    const event = pressKey("c");

    expect(clicks).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(true);
  });

  it("shows the hidden legend, prevents the default and expands the FAB when the user presses ?", () => {
    loadPage();

    const event = pressKey("?");

    expect(legend().hidden).toBe(false);
    expect(fab().getAttribute("aria-expanded")).toBe("true");
    expect(event.defaultPrevented).toBe(true);
  });

  it("hides the legend again and collapses the FAB when the user presses ? a second time", () => {
    loadPage();
    pressKey("?");

    const event = pressKey("?");

    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
    expect(event.defaultPrevented).toBe(true);
  });

  it("hides a visible legend without preventing the default when the user presses Escape", () => {
    loadPage();
    legend().hidden = false;
    fab().setAttribute("aria-expanded", "true");

    const event = pressKey("Escape");

    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
    expect(event.defaultPrevented).toBe(false);
  });

  it.each([
    { key: "ArrowLeft", axis: "pan", start: "0", value: "-5" },
    { key: "ArrowRight", axis: "pan", start: "0", value: "5" },
    { key: "ArrowUp", axis: "tilt", start: "0", value: "5" },
    { key: "ArrowDown", axis: "tilt", start: "0", value: "-5" },
    { key: "+", axis: "zoom", start: "100", value: "110" },
    { key: "=", axis: "zoom", start: "100", value: "110" },
    { key: "-", axis: "zoom", start: "120", value: "110" },
    { key: "_", axis: "zoom", start: "120", value: "110" },
  ])(
    "moves the $axis slider from $start to $value, fires one bubbling input event and prevents the default when the user presses $key",
    ({ key, axis, start, value }) => {
      loadPage();
      slider(axis).value = start;
      const inputs = inputSpy(slider(axis));

      const event = pressKey(key);

      expect(sliderValues()).toEqual({
        pan: "0",
        tilt: "0",
        zoom: "100",
        [axis]: value,
      });
      expect(inputs).toHaveBeenCalledTimes(1);
      const inputEvent = inputs.mock.calls[0][0] as Event;
      expect(inputEvent.bubbles).toBe(true);
      expect(inputEvent.target).toBe(slider(axis));
      expect(event.defaultPrevented).toBe(true);
    },
  );

  it.each([
    { key: "ArrowLeft", axis: "pan", start: "-150", expected: "-150" },
    { key: "+", axis: "zoom", start: "150", expected: "150" },
  ])(
    "never pushes the $axis slider outside its range when the user presses $key at the limit",
    ({ key, axis, start, expected }) => {
      loadPage();
      slider(axis).value = start;

      pressKey(key);

      expect(sliderValues()).toEqual({
        pan: "0",
        tilt: "0",
        zoom: "100",
        [axis]: expected,
      });
    },
  );

  it.each([
    { key: "ArrowLeft", axis: "pan", start: "-150" },
    { key: "ArrowRight", axis: "pan", start: "150" },
    { key: "ArrowUp", axis: "tilt", start: "90" },
    { key: "ArrowDown", axis: "tilt", start: "-90" },
    { key: "+", axis: "zoom", start: "150" },
    { key: "=", axis: "zoom", start: "150" },
    { key: "-", axis: "zoom", start: "100" },
    { key: "_", axis: "zoom", start: "100" },
  ])(
    "fires no input event when the user presses $key at the $axis limit, so the camera is not told to hold its position",
    ({ key, axis, start }) => {
      loadPage();
      slider(axis).value = start;
      const inputs = inputSpy(slider(axis));

      const event = pressKey(key);

      expect(inputs).not.toHaveBeenCalled();
      expect(slider(axis).value).toBe(start);
      expect(event.defaultPrevented).toBe(true);
    },
  );

  it.each([
    { key: "+", name: "zoom in", start: "100", steps: ["110", "120", "130", "140", "150"] },
    { key: "-", name: "zoom out", start: "150", steps: ["140", "130", "120", "110", "100"] },
  ])(
    "passes through every step of a $name key repeat and posts nothing once the end is reached",
    ({ key, start, steps }) => {
      loadPage();
      slider("zoom").value = start;
      const inputs = inputSpy(slider("zoom"));
      const last = steps[steps.length - 1];

      for (const value of steps) {
        pressKey(key);

        expect(slider("zoom").value).toBe(value);
      }
      expect(inputs).toHaveBeenCalledTimes(steps.length);

      pressKey(key);

      expect(slider("zoom").value).toBe(last);
      expect(inputs).toHaveBeenCalledTimes(steps.length);
    },
  );

  it.each(["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "+", "=", "-", "_"])(
    "prevents the default and throws nothing when the user presses $key with no sliders on the page",
    (key) => {
      loadPage(PAGE_WITHOUT_SLIDERS_MARKUP);

      const event = pressKey(key);

      expect(event.defaultPrevented).toBe(true);
    },
  );

  it.each(["INPUT", "TEXTAREA", "SELECT"])(
    "does nothing when the user presses keys while a $tag is the event target",
    (tag) => {
      loadPage();
      const field = document.createElement(tag);
      document.body.appendChild(field);
      const modeClicks = clickSpy(document.querySelector(".mode-track") as Element);
      const centerClicks = clickSpy(
        document.querySelector('[aria-label="Center camera"]') as Element,
      );
      const zoomInputs = inputSpy(slider("zoom"));

      const typed = ["t", "?", "-"].map((key) => pressKey(key, field));

      expect(modeClicks).not.toHaveBeenCalled();
      expect(centerClicks).not.toHaveBeenCalled();
      expect(zoomInputs).not.toHaveBeenCalled();
      expect(legend().hidden).toBe(true);
      expect(sliderValues()).toEqual({ pan: "0", tilt: "0", zoom: "100" });
      for (const event of typed) {
        expect(event.defaultPrevented).toBe(false);
      }
    },
  );

  it.each(["k", "Enter"])(
    "does nothing and does not prevent the default when the user presses $key",
    (key) => {
      loadPage();
      const modeClicks = clickSpy(document.querySelector(".mode-track") as Element);
      const centerClicks = clickSpy(
        document.querySelector('[aria-label="Center camera"]') as Element,
      );
      const zoomInputs = inputSpy(slider("zoom"));

      const event = pressKey(key);

      expect(modeClicks).not.toHaveBeenCalled();
      expect(centerClicks).not.toHaveBeenCalled();
      expect(zoomInputs).not.toHaveBeenCalled();
      expect(legend().hidden).toBe(true);
      expect(sliderValues()).toEqual({ pan: "0", tilt: "0", zoom: "100" });
      expect(event.defaultPrevented).toBe(false);
    },
  );
});
