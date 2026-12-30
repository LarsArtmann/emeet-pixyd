import { readFileSync } from "node:fs";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// scripts/release-info.mjs fires main() at import time without awaiting it,
// so every case re-imports the script with vi.resetModules and drives it
// through mocked fs and fetch. The real src/data/release.json is never read
// or touched: readFile and writeFile are mocked and the tests stay offline.
// The on-disk file is no fixture: the website workflow refreshes it from the
// GitHub API before this suite runs, so it carries the live release. v0.8.0
// (2026-12-30) shipped the first armv7 tarball, and a case that asserted the
// committed file lacks it failed the post-release website build.
const { readFile, writeFile } = vi.hoisted(() => ({
  readFile: vi.fn<(path: unknown, encoding: unknown) => Promise<string>>(),
  writeFile: vi.fn<(path: unknown, data: unknown) => Promise<void>>(),
}));

vi.mock("node:fs/promises", () => ({ readFile, writeFile }));

const CONFIG_FIXTURE =
  'export const siteConfig = { github: "https://github.com/LarsArtmann/emeet-pixyd" } as const;\n';

const ARMV7_ASSET = "emeet-pixyd_linux_armv7.tar.gz";
const ARMV7_SIZE = 3_000_000;

// A release without the armv7 tarball: every release before 0.8.0.
const RELEASE_FIXTURE = {
  tag_name: "v0.7.0",
  published_at: "2026-12-20T18:30:00Z",
  assets: [
    { name: "emeet-pixyd_linux_arm64.tar.gz", size: 4_000_000 },
    { name: "checksums.txt", size: 194 },
    { name: "emeet-pixyd_linux_amd64.tar.gz", size: 5_000_000 },
  ],
};
// A release that ships the armv7 tarball: 0.8.0 on.
const RELEASE_FIXTURE_WITH_ARMV7 = {
  tag_name: "v0.8.0",
  published_at: "2026-12-30T00:41:40Z",
  assets: [...RELEASE_FIXTURE.assets, { name: ARMV7_ASSET, size: ARMV7_SIZE }],
};
const REPO_FIXTURE = { stargazers_count: 42 };
const API_BASE = "https://api.github.com/repos/LarsArtmann/emeet-pixyd";

const fetchMock = vi.fn<(input: unknown, init?: unknown) => Promise<Response>>();
const consoleErrorLines: string[] = [];
const exitCodes: unknown[] = [];

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status });
}

/** Runs the script to completion: fresh import, then drains the un-awaited main(). */
async function runScript(): Promise<void> {
  vi.resetModules();
  await import("../../scripts/release-info.mjs");
  for (let tick = 0; tick < 25; tick += 1) {
    await new Promise((resolve) => setTimeout(resolve, 0));
  }
}

beforeEach(() => {
  readFile.mockResolvedValue(CONFIG_FIXTURE);
  writeFile.mockResolvedValue(undefined);
  fetchMock.mockImplementation(async (input) => {
    const url = String(input);
    return url === `${API_BASE}/releases/latest` ? jsonResponse(RELEASE_FIXTURE) : jsonResponse(REPO_FIXTURE);
  });
  consoleErrorLines.length = 0;
  exitCodes.length = 0;
  vi.spyOn(console, "log").mockImplementation(() => {});
  vi.spyOn(console, "error").mockImplementation((...parts: unknown[]) => {
    consoleErrorLines.push(parts.map((part) => String(part)).join(" "));
  });
  vi.spyOn(process, "exit").mockImplementation((code?: string | number | null) => {
    exitCodes.push(code);
    return undefined as never;
  });
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("release-info.mjs", () => {
  it("writes the latest release as tag, date, star count and a sorted asset size map", async () => {
    await runScript();

    expect(readFile, "the repo coordinates come from src/data/config.ts").toHaveBeenCalledWith(
      "src/data/config.ts",
      "utf-8",
    );
    expect(fetchMock.mock.calls.map((call) => String(call[0])).toSorted(), "both the repo and the latest release are fetched").toEqual([
      API_BASE,
      `${API_BASE}/releases/latest`,
    ]);
    expect(writeFile, "exactly one write, to src/data/release.json").toHaveBeenCalledTimes(1);
    const [path, payload] = writeFile.mock.calls[0] ?? [];
    expect(path).toBe("src/data/release.json");
    expect(payload, "the landing reads tag, date, stars and asset sizes").toBe(
      JSON.stringify(
        {
          tag: "0.7.0",
          date: "2026-12-20",
          stars: 42,
          assets: {
            "checksums.txt": 194,
            "emeet-pixyd_linux_amd64.tar.gz": 5_000_000,
            "emeet-pixyd_linux_arm64.tar.gz": 4_000_000,
          },
        },
        null,
        2,
      ) + "\n",
    );
  });

  it("lists exactly the assets of the release: without armv7 the hero keeps its fallback", async () => {
    await runScript();

    const payload = writeFile.mock.calls[0]?.[1];
    expect(payload, "the script wrote exactly once").toBeTypeOf("string");
    const written = JSON.parse(String(payload)) as { assets: Record<string, number> };

    expect(ARMV7_ASSET in written.assets, "the written assets map has no armv7 key").toBe(false);
    // HeroSection.astro probes the armv7 asset with `armv7Asset in
    // release.assets` and falls back to the build-from-source anchor; pin that
    // the key it checks is exactly the key a release may lack.
    const hero = readFileSync(new URL("../../src/components/HeroSection.astro", import.meta.url), "utf8");
    expect(hero).toContain(`const armv7Asset = '${ARMV7_ASSET}';`);
    expect(hero).toContain("armv7Asset in release.assets");
  });

  it("carries the armv7 tarball into the assets map once a release ships it", async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      return url === `${API_BASE}/releases/latest`
        ? jsonResponse(RELEASE_FIXTURE_WITH_ARMV7)
        : jsonResponse(REPO_FIXTURE);
    });

    await runScript();

    const written = JSON.parse(String(writeFile.mock.calls[0]?.[1])) as {
      tag: string;
      assets: Record<string, number>;
    };
    expect(written.tag).toBe("0.8.0");
    expect(written.assets[ARMV7_ASSET], "the hero links this key to the tarball").toBe(ARMV7_SIZE);
    expect(Object.keys(written.assets), "sorted, like every release file").toEqual([
      "checksums.txt",
      "emeet-pixyd_linux_amd64.tar.gz",
      "emeet-pixyd_linux_arm64.tar.gz",
      ARMV7_ASSET,
    ]);
  });

  it("keeps the previous file and exits zero when the API answers a failure status", async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      return url === `${API_BASE}/releases/latest` ? jsonResponse("rate limited", 403) : jsonResponse(REPO_FIXTURE);
    });

    await runScript();

    expect(writeFile, "no write happens on an API failure").not.toHaveBeenCalled();
    expect(consoleErrorLines, "the failure names the kept file and the status").toEqual([
      "release-info: keeping src/data/release.json (GET /repos/LarsArtmann/emeet-pixyd/releases/latest answered 403)",
    ]);
    expect(exitCodes, "the script exits zero: the deploy keeps the stale file").toEqual([]);
  });

  it("keeps the previous file when the release API answers malformed JSON", async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url === `${API_BASE}/releases/latest`) {
        return {
          ok: true,
          status: 200,
          json: async () => JSON.parse('{"tag_name":'),
        } as unknown as Response;
      }
      return jsonResponse(REPO_FIXTURE);
    });

    await runScript();

    expect(writeFile, "no write happens on malformed JSON").not.toHaveBeenCalled();
    expect(consoleErrorLines[0], "the parse error is logged, not fatal").toContain("keeping src/data/release.json");
    expect(exitCodes).toEqual([]);
  });

  it("keeps the previous file when the release payload is missing required fields", async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      return url === `${API_BASE}/releases/latest`
        ? jsonResponse({ tag_name: "v9.9.9", published_at: "2026-01-01T00:00:00Z" })
        : jsonResponse(REPO_FIXTURE);
    });

    await runScript();

    expect(writeFile, "a release without an assets list is not written").not.toHaveBeenCalled();
    expect(consoleErrorLines[0]).toContain("release has no assets list");
    expect(exitCodes).toEqual([]);
  });

  it("exits non-zero only when writing the refreshed file itself fails", async () => {
    writeFile.mockRejectedValue(new Error("disk full"));

    await runScript();

    expect(exitCodes, "the write failure is the one fatal path").toEqual([1]);
    expect(String(consoleErrorLines.at(-1)), "the write error reaches stderr").toContain("disk full");
  });
});
