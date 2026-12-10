import { describe, it, expect, beforeEach } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

const LEGEND_MARKUP =
  '<div id="shortcut-legend" hidden><button id="legend-close" type="button">Close</button></div>' +
  '<button id="shortcut-fab" type="button" aria-label="Show keyboard shortcuts">?</button>';

const VISIBLE_LEGEND_MARKUP = LEGEND_MARKUP.replace(
  '<div id="shortcut-legend" hidden>',
  '<div id="shortcut-legend">',
);

const FAB_MARKUP =
  '<button id="shortcut-fab" type="button" aria-label="Show keyboard shortcuts">?</button>';

function runApp(): void {
  new Function(appSource)();
}

function legend(): HTMLElement {
  return document.getElementById("shortcut-legend") as HTMLElement;
}

function fab(): HTMLButtonElement {
  return document.getElementById("shortcut-fab") as HTMLButtonElement;
}

function closeButton(): HTMLButtonElement {
  return document.getElementById("legend-close") as HTMLButtonElement;
}

/** Clicks an element the way a user's pointer would. */
function click(element: HTMLElement): void {
  element.dispatchEvent(new MouseEvent("click", { bubbles: true }));
}

describe("Shortcut legend", () => {
  beforeEach(() => {
    document.body.innerHTML = LEGEND_MARKUP;

    runApp();
  });

  it("starts hidden with the floating button reporting aria-expanded false", () => {
    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
  });

  it("opens from the floating button and reports its state", () => {
    click(fab());

    expect(legend().hidden).toBe(false);
    expect(fab().getAttribute("aria-expanded")).toBe("true");
  });

  it("closes again from a second click on the floating button and reports its state", () => {
    click(fab());
    expect(legend().hidden).toBe(false);

    click(fab());

    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
  });

  it("closes a visible legend from the close button and updates the floating button's state", () => {
    click(fab());
    expect(legend().hidden).toBe(false);

    click(closeButton());

    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
  });

  it("keeps an already hidden legend hidden and throws nothing when the close button is clicked", () => {
    expect(() => {
      click(closeButton());
    }).not.toThrow();

    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
  });

  it("closes a legend that starts visible with one click on the floating button", () => {
    document.body.innerHTML = VISIBLE_LEGEND_MARKUP;

    runApp();
    expect(legend().hidden).toBe(false);

    click(fab());

    expect(legend().hidden).toBe(true);
    expect(fab().getAttribute("aria-expanded")).toBe("false");
  });

  it("loads without throwing when the page has no legend, and the button click does nothing harmful", () => {
    document.body.innerHTML = FAB_MARKUP;

    runApp();

    expect(() => {
      click(fab());
    }).not.toThrow();
    expect(fab().getAttribute("aria-expanded")).toBe("false");
  });

  it("hides the legend from the close button without throwing when there is no floating button", () => {
    document.body.innerHTML = LEGEND_MARKUP.replace(FAB_MARKUP, "");

    runApp();

    expect(() => {
      click(closeButton());
    }).not.toThrow();
    expect(legend().hidden).toBe(true);
  });
});
