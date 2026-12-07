// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { beforeEach, describe, expect, it, vi } from "vitest";

// header.js is a classic non-module script: it queries the DOM and attaches
// its listeners as soon as it is evaluated. Every test therefore renders the
// real Header.astro markup, prepares the stubs the script touches, and then
// runs the source verbatim with `new Function`.
// (The path is joined via node:path because Vite statically rewrites
// `new URL("<literal>", import.meta.url)` into a non-file asset URL.)
const source = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/header.js",
  ),
  "utf8",
);

const THEME_KEY = "starlight-theme";

let systemPrefersDark = false;
let themeChangeListeners: Array<(event: { matches: boolean }) => void> = [];

function fakeMediaQueryList(): MediaQueryList {
  return {
    matches: systemPrefersDark,
    addEventListener: (
      _type: string,
      listener: (event: { matches: boolean }) => void,
    ) => {
      themeChangeListeners.push(listener);
    },
  } as unknown as MediaQueryList;
}

function changeSystemPreference(dark: boolean): void {
  systemPrefersDark = dark;
  for (const listener of themeChangeListeners) listener({ matches: dark });
}

function renderHeader(): void {
  document.body.innerHTML = `
    <header role="banner">
      <nav aria-label="Main navigation">
        <div>
          <a href="/">eMeet Pixyd</a>
          <button id="nav-toggle" aria-label="Toggle navigation" aria-expanded="false" aria-controls="nav-links">
            <span class="menu-icon"></span>
            <span class="close-icon hidden"></span>
          </button>
          <div id="nav-links">
            <button id="theme-toggle" aria-label="Toggle light/dark mode">
              <span class="theme-icon-light"></span>
              <span class="theme-icon-dark hidden"></span>
            </button>
            <a href="/getting-started/installation/" class="nav-link">Docs</a>
            <a href="https://github.com/emeet-pixyd" class="nav-link">GitHub</a>
          </div>
        </div>
      </nav>
    </header>
  `;
}

function loadHeader(): void {
  new Function(source)();
}

function byId(id: string): HTMLElement {
  const element = document.getElementById(id);
  if (!(element instanceof HTMLElement)) {
    throw new Error(`#${id} is missing from the fixture`);
  }
  return element;
}

function firstWithin(root: ParentNode, selector: string): Element {
  const element = root.querySelector(selector);
  if (!element) throw new Error(`\`${selector}\` is missing from the fixture`);
  return element;
}

function click(element: Element): void {
  element.dispatchEvent(new MouseEvent("click", { bubbles: true }));
}

function pressEscape(): void {
  document.dispatchEvent(
    new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
  );
}

function expectShown(element: Element, shown: boolean): void {
  expect(element.classList.contains("hidden")).toBe(!shown);
}

beforeEach(() => {
  localStorage.clear();
  document.documentElement.className = "";
  document.body.innerHTML = "";
  systemPrefersDark = false;
  themeChangeListeners = [];
  vi.spyOn(window, "matchMedia").mockImplementation(fakeMediaQueryList);
  renderHeader();
});

describe("Header theme toggle", () => {
  it("marks the toggle as pressed while the page is light", () => {
    document.documentElement.classList.add("light");
    loadHeader();

    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-light"), true);
    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-dark"), false);
    expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("true");
  });

  it("marks the toggle as not pressed while the page is dark", () => {
    document.documentElement.classList.add("dark");
    loadHeader();

    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-light"), false);
    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-dark"), true);
    expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("false");
  });

  it("switches the page to light and remembers it when clicked on a dark page", () => {
    document.documentElement.classList.add("dark");
    loadHeader();

    click(byId("theme-toggle"));

    expect(document.documentElement.classList.contains("light")).toBe(true);
    expect(localStorage.getItem(THEME_KEY)).toBe("light");
    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-light"), true);
    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-dark"), false);
    expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("true");
  });

  it("switches the page to dark and remembers it when clicked on a light page", () => {
    document.documentElement.classList.add("light");
    loadHeader();

    click(byId("theme-toggle"));

    expect(document.documentElement.classList.contains("light")).toBe(false);
    expect(localStorage.getItem(THEME_KEY)).toBe("dark");
    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-light"), false);
    expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-dark"), true);
    expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("false");
  });

  it("follows a system color-scheme change while the visitor has not stored a choice", () => {
    document.documentElement.classList.add("dark");
    systemPrefersDark = true;
    loadHeader();

    changeSystemPreference(false);
    expect(document.documentElement.classList.contains("light")).toBe(true);
    expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("true");

    changeSystemPreference(true);
    expect(document.documentElement.classList.contains("light")).toBe(false);
    expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("false");
  });

  it.each(["light", "dark"] as const)(
    "ignores a system color-scheme change once the visitor stored %s",
    (storedChoice) => {
      document.documentElement.classList.add("light");
      localStorage.setItem(THEME_KEY, storedChoice);
      loadHeader();

      changeSystemPreference(true);

      expect(document.documentElement.classList.contains("light")).toBe(true);
      expect(byId("theme-toggle").getAttribute("aria-pressed")).toBe("true");
      expectShown(firstWithin(byId("theme-toggle"), ".theme-icon-dark"), false);
    },
  );

  it("loads without throwing when the page has no theme toggle", () => {
    byId("theme-toggle").remove();

    expect(() => loadHeader()).not.toThrow();
  });
});

describe("Header mobile navigation menu", () => {
  it("loads without throwing when the page has no navigation toggle", () => {
    byId("nav-toggle").remove();

    expect(() => loadHeader()).not.toThrow();
  });

  it("opens the menu when the toggle is clicked", () => {
    loadHeader();

    click(byId("nav-toggle"));

    expect(byId("nav-links").classList.contains("open")).toBe(true);
    expectShown(firstWithin(byId("nav-toggle"), ".menu-icon"), false);
    expectShown(firstWithin(byId("nav-toggle"), ".close-icon"), true);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("true");
  });

  it("closes the menu when the toggle is clicked again", () => {
    loadHeader();
    click(byId("nav-toggle"));

    click(byId("nav-toggle"));

    expect(byId("nav-links").classList.contains("open")).toBe(false);
    expectShown(firstWithin(byId("nav-toggle"), ".menu-icon"), true);
    expectShown(firstWithin(byId("nav-toggle"), ".close-icon"), false);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("false");
  });

  it("closes the menu and moves focus back to the toggle when Escape is pressed while it is open", () => {
    loadHeader();
    click(byId("nav-toggle"));

    pressEscape();

    expect(byId("nav-links").classList.contains("open")).toBe(false);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(byId("nav-toggle"));
  });

  it("leaves the menu closed when Escape is pressed while it is closed", () => {
    loadHeader();

    pressEscape();

    expect(byId("nav-links").classList.contains("open")).toBe(false);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("false");
  });

  it("closes the menu when a click lands outside of it", () => {
    loadHeader();
    click(byId("nav-toggle"));

    click(document.body);

    expect(byId("nav-links").classList.contains("open")).toBe(false);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("false");
  });

  it("keeps the menu open when a click inside it is not on a link", () => {
    loadHeader();
    click(byId("nav-toggle"));

    click(byId("nav-links"));

    expect(byId("nav-links").classList.contains("open")).toBe(true);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("true");
  });

  it("closes the menu when a navigation link is clicked", () => {
    loadHeader();
    click(byId("nav-toggle"));

    click(firstWithin(byId("nav-links"), ".nav-link"));

    expect(byId("nav-links").classList.contains("open")).toBe(false);
    expect(byId("nav-toggle").getAttribute("aria-expanded")).toBe("false");
    expectShown(firstWithin(byId("nav-toggle"), ".close-icon"), false);
  });
});
