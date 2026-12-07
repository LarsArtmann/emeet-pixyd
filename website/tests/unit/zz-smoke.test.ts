import type { APIContext } from "astro";
import { describe, expect, it } from "vitest";
import { GET } from "../../src/pages/llms.txt";

describe("smoke: unit test setup", () => {
  it("renders DOM through happy-dom", () => {
    document.body.innerHTML = `<p id="x">emeet-pixyd smoke</p>`;

    expect(document.getElementById("x")?.textContent).toBe("emeet-pixyd smoke");
  });

  it("serves llms.txt through the Astro content layer", async () => {
    // The handler is typed as APIRoute and ignores its context; Astro passes
    // an APIContext built from the request, so mirror that with an empty one.
    const response = await GET({} as APIContext);

    expect(response.status).toBe(200);
    expect(await response.text()).toContain("emeet-pixyd");
  });
});
