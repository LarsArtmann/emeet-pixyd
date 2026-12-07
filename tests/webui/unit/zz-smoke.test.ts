import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

describe("app.js smoke", () => {
  it("loads and exposes __showToast", () => {
    console.log("import.meta.url =", import.meta.url, "| cwd =", process.cwd());
    document.body.innerHTML = `<div id="toast-container"></div>`;
    const resolved = new URL("../../static/app.js", import.meta.url);
    console.log("resolved =", resolved.href, "| protocol =", resolved.protocol);
    new Function(
      readFileSync(resolved, "utf8"),
    )();
    (window as unknown as { __showToast: (message: string, type: string) => void }).__showToast("hello", "error");
    const toast = document.querySelector("#toast-container .toast");
    expect(toast).not.toBeNull();
    expect(toast?.textContent).toBe("hello");
    expect(toast?.className).toContain("toast-error");
  });
});
