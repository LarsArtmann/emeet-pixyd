// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { beforeEach, describe, expect, it } from "vitest";

// device-check.js is a classic non-module script: the IIFE grabs #device-check
// and #device-check-result, requires the generated registry
// window.emeetDeviceIds (evaluated by device-ids.js), and wires its input
// handler as soon as it is evaluated. Every test therefore mounts the page
// fixture and evaluates the production registry first, then runs the source
// verbatim with `new Function`. (The paths are joined via node:path because
// Vite statically rewrites `new URL("<literal>", import.meta.url)` into a
// non-file asset URL.)
const deviceCheckSource = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/device-check.js",
  ),
  "utf8",
);
const deviceIdsSource = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/device-ids.js",
  ),
  "utf8",
);

// Mirrors the markup of src/content/docs/getting-started/supported-devices.mdx.
const DEVICE_CHECK_HTML = [
  '<input type="text" id="device-check" class="device-check-input" placeholder="Bus 001 Device 004: ID 328f:00c0" autocomplete="off" spellcheck="false" aria-label="Paste your lsusb line" aria-describedby="device-check-result" />',
  '<p id="device-check-result" role="status" aria-live="polite"></p>',
].join("\n");

interface AnswerCase {
  title: string;
  line: string;
  expected: string;
}

// Ids and answers below come from the generated registry in
// public/js/device-ids.js (the same data the page ships).
const ANSWER_TABLE: AnswerCase[] = [
  {
    title: "recognises a PIXY pasted from lsusb output",
    line: "Bus 003 Device 002: ID 328f:00c0 EMEET PIXY",
    expected: "328f:00c0 is the PIXY: fully controlled by emeet-pixyd.",
  },
  {
    title: "reports the Piko Dual as experimental, not yet hardware-verified",
    line: "Bus 001 Device 005: ID 328f:0101 EMEET Piko Dual",
    expected:
      "328f:0101 is the Piko Dual: controlled as experimental, not yet hardware-verified.",
  },
  {
    title: "recognises the EMEET C960 as a fixed-lens webcam",
    line: "Bus 001 Device 003: ID 328f:003f EMEET C960 Webcam",
    expected:
      "328f:003f is the EMEET C960: recognized, but it is a fixed-lens webcam; the standard UVC driver is all it needs.",
  },
  {
    title: "recognises the EMEET C950 as a fixed-lens webcam",
    line: "Bus 001 Device 004: ID 328f:002c EMEET C950 Webcam",
    expected:
      "328f:002c is the EMEET C950: recognized, but it is a fixed-lens webcam; the standard UVC driver is all it needs.",
  },
  {
    title:
      "admits it does not know a well-formed EMEET id that is missing from the registry",
    line: "Bus 001 Device 006: ID 328f:ffff EMEET Future Thing",
    expected:
      "328f:ffff is an EMEET device emeet-pixyd does not know: it is logged as an unknown EMEET device. See the last row of the table above.",
  },
  {
    title: "points out when a line carries no EMEET device id at all",
    line: "Bus 001 Device 001: ID 1d6b:0003 Linux Foundation 3.0 root hub",
    expected: "No EMEET device ID (328f:xxxx) in that line.",
  },
];

function runDeviceIds(): void {
  new Function(deviceIdsSource)();
}

function runDeviceCheck(): void {
  new Function(deviceCheckSource)();
}

function loadPage(): void {
  document.body.innerHTML = DEVICE_CHECK_HTML;
  runDeviceIds();
  runDeviceCheck();
}

function inputElement(): HTMLInputElement {
  const input = document.getElementById("device-check");
  if (!(input instanceof HTMLInputElement)) {
    throw new Error("fixture input was not mounted");
  }
  return input;
}

function resultElement(): HTMLElement {
  const result = document.getElementById("device-check-result");
  if (!(result instanceof HTMLElement)) {
    throw new Error("fixture result element was not mounted");
  }
  return result;
}

function paste(line: string): void {
  const input = inputElement();
  input.value = line;
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

beforeEach(() => {
  document.body.innerHTML = "";
  Reflect.deleteProperty(window, "emeetDeviceIds");
});

describe("Device check helper", () => {
  it.each(ANSWER_TABLE)("$title", ({ line, expected }: AnswerCase) => {
    loadPage();

    paste(line);

    expect(resultElement().textContent).toBe(expected);
  });

  it("loads without throwing and binds nothing when the input, the result element or the registry is missing", () => {
    // No input; the result element and the registry are in place.
    document.body.innerHTML =
      '<p id="device-check-result" role="status" aria-live="polite">stale</p>';
    runDeviceIds();
    expect(() => runDeviceCheck()).not.toThrow();
    expect(resultElement().textContent).toBe("stale");

    // No result element; typing must not throw either.
    document.body.innerHTML =
      '<input type="text" id="device-check" aria-label="Paste your lsusb line" />';
    runDeviceIds();
    expect(() => runDeviceCheck()).not.toThrow();
    paste("Bus 003 Device 002: ID 328f:00c0 EMEET PIXY");
    expect(document.getElementById("device-check-result")).toBeNull();

    // No registry; typing must leave the result element untouched.
    document.body.innerHTML = DEVICE_CHECK_HTML;
    Reflect.deleteProperty(window, "emeetDeviceIds");
    expect(() => runDeviceCheck()).not.toThrow();
    resultElement().textContent = "stale";
    paste("Bus 003 Device 002: ID 328f:00c0 EMEET PIXY");
    expect(resultElement().textContent).toBe("stale");
  });

  it("clears the result when the pasted value is emptied or whitespace-only", () => {
    loadPage();
    const pixyLine = "Bus 003 Device 002: ID 328f:00c0 EMEET PIXY";

    paste(pixyLine);
    expect(resultElement().textContent).not.toBe("");

    paste("");
    expect(resultElement().textContent).toBe("");

    paste(pixyLine);
    expect(resultElement().textContent).not.toBe("");

    paste("   ");
    expect(resultElement().textContent).toBe("");
  });

  it("normalises upper-case and short ids, answering about 328f:00c0 for 328F:C0", () => {
    loadPage();

    paste("328F:C0");

    expect(resultElement().textContent).toBe(
      "328f:00c0 is the PIXY: fully controlled by emeet-pixyd.",
    );
  });

  it("answers only the first id when a line contains two EMEET ids", () => {
    loadPage();

    paste(
      "Bus 001 Device 005: ID 328f:0101 EMEET Piko Dual\n" +
        "Bus 001 Device 004: ID 328f:00c0 EMEET PIXY",
    );

    expect(resultElement().textContent).toBe(
      "328f:0101 is the Piko Dual: controlled as experimental, not yet hardware-verified.",
    );
  });

  it("does not match an id run into further hex characters, as in 328f:00c0ff", () => {
    loadPage();

    paste("328f:00c0ff");

    expect(resultElement().textContent).toBe(
      "No EMEET device ID (328f:xxxx) in that line.",
    );
  });
});
