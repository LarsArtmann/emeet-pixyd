/// <reference types="vitest/config" />
import { getViteConfig } from "astro/config";

// Tests run in the default node environment so `astro:content` (endpoint
// handlers, components, the container API) resolves. A test that needs a
// DOM opts in per file with a `// @vitest-environment happy-dom` docblock.
export default getViteConfig({
  test: {
    // Syncs content and mirrors the build data store into `.astro/` before any
    // test file loads, since dev-mode Astro reads that directory.
    globalSetup: ["./tests/global-setup.ts"],
    include: ["tests/unit/**/*.test.ts"],
    restoreMocks: true,
  },
});
