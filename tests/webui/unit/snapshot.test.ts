import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const appSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), "../../../static/app.js"),
  "utf8",
);

const PINNED_TIME = new Date("2026-12-07T01:02:03Z");
const OBJECT_URL = "blob:mock-snapshot-url";
const EXPECTED_DOWNLOAD_NAME = "pixy-2026-12-07-01-02-03.jpg";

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

function snapshotButton(): HTMLElement {
  return document.getElementById("snapshot-btn") as HTMLElement;
}

function jpegBlob(): Blob {
  return new Blob([new Uint8Array([0xff, 0xd8, 0xff, 0xe0])], { type: "image/jpeg" });
}

function okResponse(blob: Blob): Response {
  return new Response(blob, { status: 200 });
}

async function flushClickHandler(): Promise<void> {
  await vi.advanceTimersByTimeAsync(0);
  await vi.advanceTimersByTimeAsync(0);
}

let fetchMock: ReturnType<typeof vi.fn>;
let createObjectURL: ReturnType<typeof vi.fn>;
let revokeObjectURL: ReturnType<typeof vi.fn>;
let clickedAnchors: HTMLAnchorElement[];

const originalAnchorClick = HTMLAnchorElement.prototype.click;

describe("Snapshot button", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(PINNED_TIME);
    document.body.innerHTML = "";
    document.body.innerHTML =
      '<button id="snapshot-btn"></button><div id="toast-container"></div>';

    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    createObjectURL = vi.fn(() => OBJECT_URL);
    revokeObjectURL = vi.fn();
    Object.defineProperty(URL, "createObjectURL", {
      value: createObjectURL,
      configurable: true,
    });
    Object.defineProperty(URL, "revokeObjectURL", {
      value: revokeObjectURL,
      configurable: true,
    });

    clickedAnchors = [];
    HTMLAnchorElement.prototype.click = vi.fn(function (this: HTMLAnchorElement) {
      clickedAnchors.push(this);
    }) as unknown as typeof HTMLAnchorElement.prototype.click;

    runApp();
  });

  afterEach(() => {
    delete (URL as unknown as { createObjectURL?: unknown }).createObjectURL;
    delete (URL as unknown as { revokeObjectURL?: unknown }).revokeObjectURL;
    HTMLAnchorElement.prototype.click = originalAnchorClick;
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it("loads without throwing when the page has no snapshot button", () => {
    document.body.innerHTML = '<div id="toast-container"></div>';

    expect(() => runApp()).not.toThrow();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("fetches the snapshot endpoint with the current time and flashes the button", async () => {
    fetchMock.mockResolvedValue(okResponse(jpegBlob()));

    snapshotButton().click();
    await flushClickHandler();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][0]).toBe(`/api/snapshot?ts=${PINNED_TIME.getTime()}`);
    expect(snapshotButton().classList.contains("flash")).toBe(true);
  });

  it("removes the flash class again after 400 ms", async () => {
    fetchMock.mockResolvedValue(okResponse(jpegBlob()));

    snapshotButton().click();
    expect(snapshotButton().classList.contains("flash")).toBe(true);

    await vi.advanceTimersByTimeAsync(400);

    expect(snapshotButton().classList.contains("flash")).toBe(false);
  });

  it("downloads a JPEG named after the capture time", async () => {
    fetchMock.mockResolvedValue(okResponse(jpegBlob()));

    snapshotButton().click();
    await flushClickHandler();

    expect(clickedAnchors).toHaveLength(1);
    expect(clickedAnchors[0].href).toBe(OBJECT_URL);
    expect(clickedAnchors[0].download).toBe(EXPECTED_DOWNLOAD_NAME);
  });

  it("removes the temporary download anchor from the document again", async () => {
    fetchMock.mockResolvedValue(okResponse(jpegBlob()));

    snapshotButton().click();
    await flushClickHandler();

    expect(document.querySelectorAll("a")).toHaveLength(0);
  });

  it("revokes the object URL after the download", async () => {
    fetchMock.mockResolvedValue(okResponse(jpegBlob()));

    snapshotButton().click();
    await flushClickHandler();

    expect(revokeObjectURL).toHaveBeenCalledTimes(1);
    expect(revokeObjectURL).toHaveBeenCalledWith(OBJECT_URL);
  });

  it("shows the success toast after saving the snapshot", async () => {
    fetchMock.mockResolvedValue(okResponse(jpegBlob()));

    snapshotButton().click();
    await flushClickHandler();

    expect(toasts()).toHaveLength(1);
    expect(toasts()[0].textContent).toBe("Snapshot saved");
    expect(toasts()[0].className).toBe("toast toast-success show");
  });

  it("shows the error toast and downloads nothing on an HTTP 503 response", async () => {
    fetchMock.mockResolvedValue(new Response("unavailable", { status: 503 }));

    snapshotButton().click();
    await flushClickHandler();

    expect(toasts()).toHaveLength(1);
    expect(toasts()[0].textContent).toBe("Snapshot unavailable");
    expect(toasts()[0].className).toBe("toast toast-error show");
    expect(clickedAnchors).toHaveLength(0);
    expect(document.querySelectorAll("a")).toHaveLength(0);
  });

  it("shows the error toast and downloads nothing when the blob is empty", async () => {
    fetchMock.mockResolvedValue(okResponse(new Blob([], { type: "image/jpeg" })));

    snapshotButton().click();
    await flushClickHandler();

    expect(toasts()).toHaveLength(1);
    expect(toasts()[0].textContent).toBe("Snapshot unavailable");
    expect(toasts()[0].className).toBe("toast toast-error show");
    expect(clickedAnchors).toHaveLength(0);
    expect(document.querySelectorAll("a")).toHaveLength(0);
  });

  it("shows the error toast without throwing when the fetch is rejected", async () => {
    fetchMock.mockRejectedValue(new TypeError("network down"));

    snapshotButton().click();
    await flushClickHandler();

    expect(toasts()).toHaveLength(1);
    expect(toasts()[0].textContent).toBe("Snapshot unavailable");
    expect(toasts()[0].className).toBe("toast toast-error show");
    expect(clickedAnchors).toHaveLength(0);
  });

  it("never creates an object URL on any failure path", async () => {
    fetchMock.mockResolvedValueOnce(new Response("unavailable", { status: 503 }));
    snapshotButton().click();
    await flushClickHandler();

    fetchMock.mockResolvedValueOnce(okResponse(new Blob([], { type: "image/jpeg" })));
    snapshotButton().click();
    await flushClickHandler();

    fetchMock.mockRejectedValueOnce(new TypeError("network down"));
    snapshotButton().click();
    await flushClickHandler();

    expect(createObjectURL).not.toHaveBeenCalled();
    expect(revokeObjectURL).not.toHaveBeenCalled();
    expect(clickedAnchors).toHaveLength(0);
    expect(showToast).toBeDefined();
  });
});
