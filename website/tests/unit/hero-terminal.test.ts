// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// hero-terminal.js is a classic non-module script: the IIFE upgrades every
// [data-terminal] as soon as it is evaluated. Every test therefore mounts the
// fixture first and then runs the source verbatim with `new Function`. (The
// path is joined via node:path because Vite statically rewrites
// `new URL("<literal>", import.meta.url)` into a non-file asset URL.)
const source = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/hero-terminal.js",
  ),
  "utf8",
);

// Mirrors the markup of src/components/TerminalCard.astro.
const INSTALL_CODE = "pixyd install";
const CONTROL_CODE = "pixyd control --watch";

interface TerminalOptions {
  readonly selectedTab?: "install" | "control" | "none";
  readonly withTabs?: boolean;
  readonly withPanels?: boolean;
  readonly withCopyButton?: boolean;
  readonly withStatus?: boolean;
  readonly withCode?: boolean;
}

function terminalHtml(options: TerminalOptions = {}): string {
  const selectedTab = options.selectedTab ?? "install";
  const withTabs = options.withTabs ?? true;
  const withPanels = options.withPanels ?? true;
  const withCopyButton = options.withCopyButton ?? true;
  const withStatus = options.withStatus ?? true;
  const withCode = options.withCode ?? true;
  const selected = (id: string): string =>
    `aria-selected="${selectedTab === id ? "true" : "false"}"`;
  const panelBody = (code: string): string =>
    withCode
      ? `<pre tabindex="0"><code>${code}</code></pre>`
      : `<pre tabindex="0">${code}</pre>`;
  const controls = [
    '  <div role="tablist" aria-label="Install and control emeet-pixyd">',
    ...(withTabs
      ? [
          `    <button type="button" role="tab" id="terminal-tab-install" data-terminal-tab="install" ${selected("install")} aria-controls="terminal-panel-install">Install</button>`,
          `    <button type="button" role="tab" id="terminal-tab-control" data-terminal-tab="control" ${selected("control")} aria-controls="terminal-panel-control">Control</button>`,
        ]
      : []),
    "  </div>",
    ...(withCopyButton
      ? [
          '  <button type="button" data-terminal-copy aria-label="Copy the commands of the selected tab: Copy">Copy</button>',
        ]
      : []),
    ...(withStatus ? ['  <span aria-live="polite" data-terminal-copy-status></span>'] : []),
  ];
  const panels = withPanels
    ? [
        `  <div role="tabpanel" id="terminal-panel-install" data-terminal-panel="install" aria-labelledby="terminal-tab-install">${panelBody(INSTALL_CODE)}</div>`,
        `  <div role="tabpanel" id="terminal-panel-control" data-terminal-panel="control" aria-labelledby="terminal-tab-control">${panelBody(CONTROL_CODE)}</div>`,
      ]
    : [];
  return [
    '<div class="terminal" data-terminal>',
    ...controls,
    ...panels,
    "</div>",
  ].join("\n");
}

interface MountedTerminal {
  readonly root: HTMLElement;
  readonly tabs: HTMLButtonElement[];
  readonly panels: HTMLElement[];
  readonly copyButton: HTMLButtonElement | null;
  readonly status: HTMLElement | null;
}

function mountTerminal(options: TerminalOptions = {}): MountedTerminal {
  document.body.innerHTML = terminalHtml(options);
  const root = document.querySelector("[data-terminal]");
  if (!(root instanceof HTMLElement)) {
    throw new Error("fixture terminal was not mounted");
  }
  const copyButton = root.querySelector("[data-terminal-copy]");
  const status = root.querySelector("[data-terminal-copy-status]");
  return {
    root,
    tabs: Array.from(
      root.querySelectorAll<HTMLButtonElement>('[role="tab"][data-terminal-tab]'),
    ),
    panels: Array.from(
      root.querySelectorAll<HTMLElement>('[role="tabpanel"][data-terminal-panel]'),
    ),
    copyButton: copyButton instanceof HTMLButtonElement ? copyButton : null,
    status: status instanceof HTMLElement ? status : null,
  };
}

function tabAt(mounted: MountedTerminal, index: number): HTMLButtonElement {
  const tab = mounted.tabs[index];
  if (!tab) {
    throw new Error(`fixture tab ${index} was not mounted`);
  }
  return tab;
}

function panelAt(mounted: MountedTerminal, index: number): HTMLElement {
  const panel = mounted.panels[index];
  if (!panel) {
    throw new Error(`fixture panel ${index} was not mounted`);
  }
  return panel;
}

function requireCopyButton(mounted: MountedTerminal): HTMLButtonElement {
  if (!mounted.copyButton) {
    throw new Error("fixture copy button was not mounted");
  }
  return mounted.copyButton;
}

function requireStatus(mounted: MountedTerminal): HTMLElement {
  if (!mounted.status) {
    throw new Error("fixture status element was not mounted");
  }
  return mounted.status;
}

function loadHeroTerminal(): void {
  new Function(source)();
}

function click(element: HTMLElement): void {
  element.dispatchEvent(new MouseEvent("click", { bubbles: true }));
}

function pressKey(element: Element, key: string): KeyboardEvent {
  const event = new KeyboardEvent("keydown", {
    key,
    bubbles: true,
    cancelable: true,
  });
  element.dispatchEvent(event);
  return event;
}

function expectOnlySelected(
  mounted: MountedTerminal,
  selected: HTMLButtonElement,
): void {
  for (const tab of mounted.tabs) {
    const isSelected = tab === selected;
    expect(tab.getAttribute("aria-selected")).toBe(isSelected ? "true" : "false");
    expect(tab.tabIndex).toBe(isSelected ? 0 : -1);
  }
}

function expectOnlyVisiblePanel(mounted: MountedTerminal, visible: HTMLElement): void {
  for (const panel of mounted.panels) {
    expect(panel.hasAttribute("hidden")).toBe(panel !== visible);
  }
}

// happy-dom (>= 21) serves a built-in Clipboard through a prototype getter on
// navigator; the stub below shadows it, and is configurable so the
// no-clipboard-API test can replace it with `undefined` instead.
const writeText = vi.fn<(text: string) => Promise<void>>();

beforeEach(() => {
  vi.useFakeTimers();
  document.body.innerHTML = "";
  writeText.mockReset();
  writeText.mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", {
    value: { writeText },
    configurable: true,
  });
});

afterEach(() => {
  vi.useRealTimers();
});

describe("Install terminal", () => {
  it("loads without throwing when the page has no terminal", () => {
    document.body.innerHTML = "<p>No install terminal on this page</p>";

    expect(() => loadHeroTerminal()).not.toThrow();
  });

  it("leaves a terminal without tabs untouched", () => {
    const mounted = mountTerminal({ withTabs: false });

    loadHeroTerminal();

    expect(mounted.root.classList.contains("terminal--js")).toBe(false);
    expect(mounted.root.classList.contains("terminal")).toBe(true);
  });

  it("leaves a terminal without panels untouched", () => {
    const mounted = mountTerminal({ withPanels: false });

    loadHeroTerminal();

    expect(mounted.root.classList.contains("terminal--js")).toBe(false);
    expect(mounted.root.classList.contains("terminal")).toBe(true);
  });

  it("upgrades a healthy terminal and shows only the panel of the selected tab", () => {
    const mounted = mountTerminal();

    loadHeroTerminal();

    expect(mounted.root.classList.contains("terminal--js")).toBe(true);
    expectOnlySelected(mounted, tabAt(mounted, 0));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, 0));
  });

  it("selects the tab marked selected in the markup and does not move focus at load", () => {
    const mounted = mountTerminal({ selectedTab: "control" });
    tabAt(mounted, 0).focus();

    loadHeroTerminal();

    expectOnlySelected(mounted, tabAt(mounted, 1));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, 1));
    expect(document.activeElement).toBe(tabAt(mounted, 0));
  });

  it("selects the first tab when no tab is marked selected", () => {
    const mounted = mountTerminal({ selectedTab: "none" });

    loadHeroTerminal();

    expectOnlySelected(mounted, tabAt(mounted, 0));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, 0));
  });

  it("selects a clicked tab without moving focus", () => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    copyButton.focus();

    click(tabAt(mounted, 1));

    expectOnlySelected(mounted, tabAt(mounted, 1));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, 1));
    expect(document.activeElement).toBe(copyButton);
  });

  it.each([
    { key: "ArrowRight", from: 0, to: 1, because: "the next tab" },
    { key: "ArrowRight", from: 1, to: 0, because: "the first tab (wrap-around)" },
    { key: "ArrowLeft", from: 1, to: 0, because: "the previous tab" },
    { key: "ArrowLeft", from: 0, to: 1, because: "the last tab (wrap-around)" },
    { key: "Home", from: 1, to: 0, because: "the first tab" },
    { key: "End", from: 0, to: 1, because: "the last tab" },
  ])("moves selection and focus to $because on $key and prevents the default", ({ key, from, to }) => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    tabAt(mounted, from).focus();
    expect(document.activeElement).toBe(tabAt(mounted, from));

    const event = pressKey(tabAt(mounted, from), key);

    expect(event.defaultPrevented).toBe(true);
    expect(document.activeElement).toBe(tabAt(mounted, to));
    expectOnlySelected(mounted, tabAt(mounted, to));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, to));
  });

  it("ignores unrelated keys and keydowns from outside the tabs", () => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    tabAt(mounted, 0).focus();

    const onTab = pressKey(tabAt(mounted, 0), "a");
    const onCopyButton = pressKey(copyButton, "ArrowRight");

    expect(onTab.defaultPrevented).toBe(false);
    expect(onCopyButton.defaultPrevented).toBe(false);
    expectOnlySelected(mounted, tabAt(mounted, 0));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, 0));
    expect(document.activeElement).toBe(tabAt(mounted, 0));
  });

  it("copies the selected tab's commands and reports Copied, reverting after two seconds", async () => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    const status = requireStatus(mounted);

    click(copyButton);
    await vi.advanceTimersByTimeAsync(0);

    expect(writeText).toHaveBeenCalledExactlyOnceWith(INSTALL_CODE);
    expect(copyButton.textContent).toBe("Copied");
    expect(status.textContent).toBe("Copied");

    await vi.advanceTimersByTimeAsync(2000);

    expect(copyButton.textContent).toBe("Copy");
    expect(status.textContent).toBe("");
  });

  it("copies the commands of the tab selected last", async () => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);

    click(tabAt(mounted, 1));
    click(copyButton);
    await vi.advanceTimersByTimeAsync(0);

    expect(writeText).toHaveBeenCalledExactlyOnceWith(CONTROL_CODE);
    expect(copyButton.textContent).toBe("Copied");
  });

  it("reports the failure hint when the clipboard write rejects, reverting after two seconds", async () => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    const status = requireStatus(mounted);
    writeText.mockRejectedValue(new Error("clipboard write denied"));

    click(copyButton);
    await vi.advanceTimersByTimeAsync(0);

    expect(writeText).toHaveBeenCalledExactlyOnceWith(INSTALL_CODE);
    expect(copyButton.textContent).toBe("Press Ctrl+C");
    expect(status.textContent).toBe("Copy failed");

    await vi.advanceTimersByTimeAsync(2000);

    expect(copyButton.textContent).toBe("Copy");
    expect(status.textContent).toBe("");
  });

  it("reports the failure hint when there is no clipboard API", async () => {
    const mounted = mountTerminal();
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    const status = requireStatus(mounted);
    // Shadow the stub (and happy-dom's prototype getter) with `undefined`:
    // deleting would only remove the own property and reveal the built-in.
    Object.defineProperty(navigator, "clipboard", {
      value: undefined,
      configurable: true,
    });

    expect(() => click(copyButton)).not.toThrow();
    await vi.advanceTimersByTimeAsync(0);

    expect(writeText).not.toHaveBeenCalled();
    expect(copyButton.textContent).toBe("Press Ctrl+C");
    expect(status.textContent).toBe("Copy failed");

    await vi.advanceTimersByTimeAsync(2000);

    expect(copyButton.textContent).toBe("Copy");
    expect(status.textContent).toBe("");
  });

  it("reports the failure hint when the selected panel has no code element", async () => {
    const mounted = mountTerminal({ withCode: false });
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    const status = requireStatus(mounted);

    click(copyButton);
    await vi.advanceTimersByTimeAsync(0);

    expect(writeText).not.toHaveBeenCalled();
    expect(copyButton.textContent).toBe("Press Ctrl+C");
    expect(status.textContent).toBe("Copy failed");
  });

  it("still roves the tabs when the terminal has no copy button", () => {
    const mounted = mountTerminal({ withCopyButton: false });

    loadHeroTerminal();

    expect(mounted.root.classList.contains("terminal--js")).toBe(true);
    expectOnlySelected(mounted, tabAt(mounted, 0));

    click(tabAt(mounted, 1));

    expectOnlySelected(mounted, tabAt(mounted, 1));
    expectOnlyVisiblePanel(mounted, panelAt(mounted, 1));
  });

  it("still shows the copy button labels when the terminal has no status element", async () => {
    const mounted = mountTerminal({ withStatus: false });
    loadHeroTerminal();
    const copyButton = requireCopyButton(mounted);
    expect(mounted.status).toBeNull();

    click(copyButton);
    await vi.advanceTimersByTimeAsync(0);

    expect(copyButton.textContent).toBe("Copied");

    await vi.advanceTimersByTimeAsync(2000);

    expect(copyButton.textContent).toBe("Copy");
  });
});
