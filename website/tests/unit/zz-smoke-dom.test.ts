// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";

describe("happy-dom docblock environment", () => {
  it("finds a DOM node", () => {
    document.body.innerHTML = `<p id="x">smoke-dom-ok</p>`;
    expect(document.getElementById("x")?.textContent).toBe("smoke-dom-ok");
  });
});
