import { describe, expect, it } from "vitest";
import type { APIContext } from "astro";
import { GET } from "../../src/pages/llms.txt.ts";

describe("llms.txt endpoint (node environment)", () => {
  it("returns 200 with project name", async () => {
    const response = await GET({} as APIContext);
    expect(response.status).toBe(200);
    const text = await response.text();
    expect(text).toContain("emeet-pixyd");
  });
});
