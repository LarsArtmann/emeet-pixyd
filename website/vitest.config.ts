/// <reference types="vitest/config" />
import { getViteConfig } from "astro/config";

// Tests run in the default node environment so `astro:content` (endpoint
// handlers, components, the container API) resolves. A test that needs a
// DOM opts in per file with a `// @vitest-environment happy-dom` docblock.
export default getViteConfig({
  test: {
    include: ["tests/unit/**/*.test.ts"],
    restoreMocks: true,
  },
});
