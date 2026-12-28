import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// The Lighthouse budgets are deterministic-only ON PURPOSE: the website build
// job runs on a shared CI runner where every timing metric (LCP, TBT, speed
// index, CLS, the performance score) swings run to run, so a budget on any of
// them would flap the deploy pipeline without saying anything about the code.
// This test keeps website/lighthouserc.json honest: an edit that adds a
// timing-family assertion, drops a deterministic one, or makes a budget
// unenforceable fails here before it can loosen determinism in CI.
// (The path is joined via node:path because Vite statically rewrites
// `new URL("<literal>", import.meta.url)` into a non-file asset URL.)
const config = JSON.parse(
  readFileSync(
    join(dirname(fileURLToPath(import.meta.url)), "../../lighthouserc.json"),
    "utf8",
  ),
) as {
  ci?: {
    collect?: { numberOfRuns?: number; url?: string[] };
    assert?: { assertions?: Record<string, unknown> };
    upload?: unknown;
  };
};

const assertions = config.ci?.assert?.assertions ?? {};

// Audit ids and category names whose values depend on machine load or
// scheduling rather than on the build output. Substring matching also catches
// derived variants (largest-contentful-paint-element, performance-budget,
// categories:performance, ...) — none of them may gate the build.
const timingFamilies = [
  "largest-contentful-paint",
  "first-contentful-paint",
  "cumulative-layout-shift",
  "total-blocking-time",
  "speed-index",
  "interactive",
  "first-meaningful-paint",
  "first-cpu-idle",
  "bootup-time",
  "mainthread-work-breakdown",
  "performance",
];

// The matrix the config promises: score-1 console errors plus the DOM size
// and the per-type byte weights, all fixed by the built output. errors-in-
// console is score-based in Lighthouse 13 (no numericValue); the rest carry
// numericValues that the budgets pin.
const deterministicAssertions = [
  "errors-in-console",
  "dom-size-insight",
  "resource-summary:document:size",
  "resource-summary:script:size",
  "resource-summary:stylesheet:size",
  "resource-summary:total:size",
];

describe("lighthouserc.json determinism guard", () => {
  it("never asserts a timing-metric family", () => {
    const offenders = Object.keys(assertions).filter((id) => {
      const normalized = id.toLowerCase();
      return timingFamilies.some(
        (family) =>
          normalized.includes(family) || normalized === `categories:${family}`,
      );
    });

    expect(offenders).toEqual([]);
  });

  it("still asserts the full deterministic matrix at error severity", () => {
    for (const id of deterministicAssertions) {
      const assertion = assertions[id];
      expect(assertion, `${id} is missing from the assertions`).toBeDefined();

      const [severity, options] = assertion as [string, Record<string, unknown>];
      expect(`${id} severity`).toBe(severity === "error" ? id : `${id} not error`);

      if (id === "errors-in-console") {
        expect(options.minScore).toBe(1);
      } else {
        expect(typeof options.maxNumericValue).toBe("number");
        expect(options.maxNumericValue as number).toBeGreaterThan(0);
        // The default "optimistic" aggregation would only check the smallest
        // page; "pessimistic" makes the budget bind on every collected URL.
        expect(options.aggregationMethod).toBe("pessimistic");
      }
    }
  });

  it("collects exactly one run over trailing-slash URLs and uploads nothing", () => {
    expect(config.ci?.collect?.numberOfRuns).toBe(1);

    const urls = config.ci?.collect?.url ?? [];
    expect(urls.length).toBeGreaterThanOrEqual(3);
    for (const url of urls) {
      expect(url.endsWith("/")).toBe(true);
    }

    // The site is static and self-hosted: no artifact upload may appear.
    expect(config.ci?.upload).toBeUndefined();
  });
});
