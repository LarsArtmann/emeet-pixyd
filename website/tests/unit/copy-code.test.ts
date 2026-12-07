// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// Copy-code.js is a classic non-module script: it grabs #copy-btn and wires its
// click handler as soon as it is evaluated. Every test therefore mounts the
// button fixture and stubs navigator.clipboard (happy-dom ships none) first,
// then runs the source verbatim with `new Function`. (The path is joined via
// node:path because Vite statically rewrites `new URL("<literal>",
// import.meta.url)` into a non-file asset URL.)
const source = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/copy-code.js",
  ),
  "utf8",
);

// Mirrors the first lines of the hero terminal's plain text.
const HERO_CODE = [
  "# Start the daemon",
  "emeet-pixyd",
  "",
  "# Check status",
  "emeet-pixyd status",
].join("\n");

const writeText = vi.fn();

function loadCopyCode(): void {
  new Function(source)();
}

function mountCopyButton(code?: string): HTMLButtonElement {
  document.body.innerHTML = `<button id="copy-btn" type="button"${
    code === undefined ? "" : ` data-code="${code}"`
  }>Copy</button>`;
  const btn = document.getElementById("copy-btn");
  if (!(btn instanceof HTMLButtonElement)) {
    throw new Error("fixture button was not mounted");
  }
  return btn;
}

async function click(btn: HTMLButtonElement): Promise<void> {
  btn.dispatchEvent(new MouseEvent("click", { bubbles: true }));
  // Flush the async click handler before the assertions.
  await vi.advanceTimersByTimeAsync(0);
}

beforeEach(() => {
  document.body.innerHTML = "";
  vi.useFakeTimers();
  writeText.mockReset();
  Object.defineProperty(navigator, "clipboard", {
    value: { writeText },
    configurable: true,
  });
});

afterEach(() => {
  vi.useRealTimers();
});

describe("Hero code copy button", () => {
  it("loads without throwing when the page has no copy button", () => {
    expect(() => loadCopyCode()).not.toThrow();
  });

  it("writes the code to the clipboard and confirms", async () => {
    const btn = mountCopyButton(HERO_CODE);
    loadCopyCode();

    await click(btn);

    expect(writeText).toHaveBeenCalledExactlyOnceWith(HERO_CODE);
    expect(btn.textContent).toBe("Copied!");
    expect(btn.classList.contains("text-success")).toBe(true);
  });

  it("goes back to Copy two seconds after a successful copy", async () => {
    const btn = mountCopyButton(HERO_CODE);
    loadCopyCode();

    await click(btn);
    await vi.advanceTimersByTimeAsync(2000);

    expect(btn.textContent).toBe("Copy");
    expect(btn.classList.contains("text-success")).toBe(false);
  });

  it("reports Failed when the clipboard refuses and recovers after two seconds", async () => {
    const btn = mountCopyButton(HERO_CODE);
    writeText.mockRejectedValueOnce(new Error("clipboard denied"));
    loadCopyCode();

    await click(btn);

    expect(writeText).toHaveBeenCalledWith(HERO_CODE);
    expect(btn.textContent).toBe("Failed");
    expect(btn.classList.contains("text-success")).toBe(false);

    await vi.advanceTimersByTimeAsync(2000);

    expect(btn.textContent).toBe("Copy");
    expect(btn.classList.contains("text-success")).toBe(false);
  });

  it("copies an empty string when the button carries no data-code", async () => {
    const btn = mountCopyButton();
    loadCopyCode();

    await click(btn);

    expect(writeText).toHaveBeenCalledWith("");
    expect(btn.textContent).toBe("Copied!");
    expect(btn.classList.contains("text-success")).toBe(true);
  });

  it("ends on a single Copy label when clicked again while a revert is pending", async () => {
    const btn = mountCopyButton(HERO_CODE);
    loadCopyCode();

    await click(btn);
    await vi.advanceTimersByTimeAsync(1000);
    await click(btn);
    await vi.advanceTimersByTimeAsync(2000);

    expect(writeText).toHaveBeenCalledTimes(2);
    expect(writeText).toHaveBeenLastCalledWith(HERO_CODE);
    expect(btn.textContent).toBe("Copy");
    expect(btn.classList.contains("text-success")).toBe(false);
  });
});
