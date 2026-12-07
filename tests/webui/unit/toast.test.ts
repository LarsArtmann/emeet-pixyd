import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

type ToastFn = (message: string, type?: string) => void;

function runApp(): void {
  new Function(appSource)();
}

function showToast(): ToastFn {
  return (window as unknown as { __showToast: ToastFn }).__showToast;
}

function container(): HTMLElement {
  return document.getElementById("toast-container") as HTMLElement;
}

function toasts(): HTMLElement[] {
  return Array.from(container().children) as HTMLElement[];
}

describe("Toast notifications", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    document.body.innerHTML = "";
    document.body.innerHTML = '<div id="toast-container"></div>';
    runApp();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("shows a toast with the requested type and message text", () => {
    showToast()("Saved", "error");

    const toast = toasts()[0];
    expect(toast).toBeDefined();
    expect(toast.className).toBe("toast toast-error show");
    expect(toast.textContent).toBe("Saved");
  });

  it("falls back to the success type when no type is given", () => {
    showToast()("Done");

    expect(toasts()[0].className).toBe("toast toast-success show");
  });

  it("falls back to the success type when the type is empty", () => {
    showToast()("Done", "");

    expect(toasts()[0].className).toBe("toast toast-success show");
  });

  it("stacks multiple toasts in the container in call order", () => {
    showToast()("first", "info");
    showToast()("second", "error");

    expect(toasts()).toHaveLength(2);
    expect(toasts()[0].textContent).toBe("first");
    expect(toasts()[1].textContent).toBe("second");
    expect(toasts()[0].className).toBe("toast toast-info show");
    expect(toasts()[1].className).toBe("toast toast-error show");
  });

  it("stays visible just before 2500 ms", () => {
    showToast()("wait for it");

    vi.advanceTimersByTime(2499);

    expect(toasts()).toHaveLength(1);
    expect(toasts()[0].className).toBe("toast toast-success show");
  });

  it("starts fading out at 2500 ms by dropping the show class", () => {
    showToast()("fading");

    vi.advanceTimersByTime(2500);

    expect(toasts()).toHaveLength(1);
    expect(toasts()[0].className).toBe("toast toast-success");
  });

  it("is removed from the DOM at 2800 ms", () => {
    showToast()("goodbye");

    vi.advanceTimersByTime(2500);
    expect(toasts()).toHaveLength(1);

    vi.advanceTimersByTime(300);
    expect(toasts()).toHaveLength(0);
    expect(container().children).toHaveLength(0);
  });

  it("does nothing when there is no toast container", () => {
    document.body.innerHTML = "";

    expect(() => showToast()("into the void")).not.toThrow();
    expect(document.body.children).toHaveLength(0);
  });

  it("inserts the message as text, not HTML", () => {
    showToast()("<b>hi</b>", "error");

    const toast = toasts()[0];
    expect(toast.textContent).toBe("<b>hi</b>");
    expect(toast.querySelector("b")).toBeNull();
    expect(toast.children).toHaveLength(0);
  });
});
