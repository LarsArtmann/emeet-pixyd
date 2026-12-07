// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { beforeEach, describe, expect, it, vi } from "vitest";

// theme-init.js is a classic non-module script: it reads localStorage and the
// system color scheme and touches <html> as soon as it is evaluated. Every
// test therefore seeds localStorage, points matchMedia at a fake system
// preference, and then runs the source verbatim with `new Function`.
// (The path is joined via node:path because Vite statically rewrites
// `new URL("<literal>", import.meta.url)` into a non-file asset URL.)
const source = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/theme-init.js",
  ),
  "utf8",
);

const THEME_KEY = "starlight-theme";
const LEGACY_KEY = "theme";

let systemPrefersDark = false;

function systemMediaQueryList(): MediaQueryList {
  return { matches: systemPrefersDark } as unknown as MediaQueryList;
}

function loadThemeInit(): void {
  new Function(source)();
}

beforeEach(() => {
  localStorage.clear();
  document.documentElement.className = "";
  systemPrefersDark = false;
  vi.spyOn(window, "matchMedia").mockImplementation(systemMediaQueryList);
});

describe("Theme initialization", () => {
  it("adds the light class when nothing is stored and the system prefers light", () => {
    loadThemeInit();

    expect(document.documentElement.classList.contains("light")).toBe(true);
    expect(localStorage.getItem(THEME_KEY)).toBeNull();
    expect(localStorage.getItem(LEGACY_KEY)).toBeNull();
  });

  it("adds no light class when nothing is stored and the system prefers dark", () => {
    systemPrefersDark = true;
    loadThemeInit();

    expect(document.documentElement.classList.contains("light")).toBe(false);
    expect(localStorage.getItem(THEME_KEY)).toBeNull();
  });

  it.each([
    ["light", true],
    ["dark", false],
  ] as const)(
    "honors an explicit %s choice regardless of the system",
    (stored, systemDark) => {
      localStorage.setItem(THEME_KEY, stored);
      systemPrefersDark = systemDark;
      loadThemeInit();

      expect(document.documentElement.classList.contains("light")).toBe(
        stored === "light",
      );
      expect(localStorage.getItem(THEME_KEY)).toBe(stored);
    },
  );

  it.each([
    { system: "dark", dark: true },
    { system: "light", dark: false },
  ])("follows a $system system when the visitor stored auto", ({ dark }) => {
    localStorage.setItem(THEME_KEY, "auto");
    systemPrefersDark = dark;
    loadThemeInit();

    expect(document.documentElement.classList.contains("light")).toBe(!dark);
  });

  it.each([
    { system: "dark", dark: true },
    { system: "light", dark: false },
  ])(
    "treats an unknown stored value as dark on a $system system",
    ({ dark }) => {
      localStorage.setItem(THEME_KEY, "banana");
      systemPrefersDark = dark;
      loadThemeInit();

      expect(document.documentElement.classList.contains("light")).toBe(false);
      expect(localStorage.getItem(THEME_KEY)).toBe("banana");
    },
  );

  it("migrates a legacy choice when starlight-theme is not set yet", () => {
    localStorage.setItem(LEGACY_KEY, "light");
    systemPrefersDark = true;
    loadThemeInit();

    expect(localStorage.getItem(THEME_KEY)).toBe("light");
    expect(localStorage.getItem(LEGACY_KEY)).toBeNull();
    expect(document.documentElement.classList.contains("light")).toBe(true);
  });

  it("keeps the explicit choice when a legacy key is also present", () => {
    localStorage.setItem(THEME_KEY, "dark");
    localStorage.setItem(LEGACY_KEY, "light");
    systemPrefersDark = false;
    loadThemeInit();

    expect(document.documentElement.classList.contains("light")).toBe(false);
    expect(localStorage.getItem(THEME_KEY)).toBe("dark");
    expect(localStorage.getItem(LEGACY_KEY)).toBeNull();
  });

  it("running it twice yields the same class and the same keys", () => {
    localStorage.setItem(LEGACY_KEY, "dark");
    systemPrefersDark = false;
    loadThemeInit();
    const classNameAfterFirstRun = document.documentElement.className;
    const themeAfterFirstRun = localStorage.getItem(THEME_KEY);
    const legacyAfterFirstRun = localStorage.getItem(LEGACY_KEY);

    loadThemeInit();

    expect(document.documentElement.className).toBe(classNameAfterFirstRun);
    expect(localStorage.getItem(THEME_KEY)).toBe(themeAfterFirstRun);
    expect(localStorage.getItem(LEGACY_KEY)).toBe(legacyAfterFirstRun);
    expect(themeAfterFirstRun).toBe("dark");
    expect(legacyAfterFirstRun).toBeNull();
  });

  it.each([
    { stored: "no", explicit: null, legacy: "light" },
    { stored: "an explicit dark", explicit: "dark", legacy: "light" },
    { stored: "no", explicit: null, legacy: "auto" },
  ])(
    "never leaves the legacy key behind ($stored choice, $legacy legacy)",
    ({ explicit, legacy }) => {
      if (explicit !== null) localStorage.setItem(THEME_KEY, explicit);
      localStorage.setItem(LEGACY_KEY, legacy);
      loadThemeInit();

      expect(localStorage.getItem(LEGACY_KEY)).toBeNull();
    },
  );
});
