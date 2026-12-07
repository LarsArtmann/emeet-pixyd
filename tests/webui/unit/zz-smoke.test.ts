import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

describe("app.js smoke", () => {
  it("loads and exposes __showToast", () => {
    console.log("import.meta.url =", import.meta.url, "| cwd =", process.cwd());
    document.body.innerHTML = `<div id="toast-container"></div>`;
    // Workaround: a literal `new URL("...", import.meta.url)` is rewritten by
    // Vite's asset-import-meta-url transform into an http:// URL, which
    // node:fs rejects ("The URL must be of scheme file"). Using a variable
    // base defeats the transform while resolving identically at runtime.
    const base = import.meta.url;
    new Function(
      readFileSync(new URL("../../../static/app.js", base), "utf8"),
    )();
    (window as unknown as { __showToast: (message: string, type: string) => void }).__showToast("hello", "error");
    const toast = document.querySelector("#toast-container .toast");
    expect(toast).not.toBeNull();
    expect(toast?.textContent).toBe("hello");
    expect(toast?.className).toContain("toast-error");
  });
});
