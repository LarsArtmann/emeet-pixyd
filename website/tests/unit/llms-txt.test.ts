import type { APIContext } from "astro";
import { getCollection } from "astro:content";
import { describe, expect, it } from "vitest";
import { GET } from "../../src/pages/llms.txt.ts";
import { siteConfig } from "../../src/data/config.ts";

// /llms.txt derives everything from the `docs` collection at module init, so
// the tests do the same: both sides read the same collection and the
// expectations below are computed, never hand-typed page lists.
const docs = await getCollection("docs");

// Arrange once for all cases: invoke the endpoint exactly like Astro would.
const response = await GET({} as APIContext);
const text = await response.text();
const lines = text.split("\n");
const bulletLines = lines.filter((line) => line.startsWith("- ["));
const headings = lines.filter((line) => line.startsWith("## "));

type Doc = (typeof docs)[number];

/** The exact bullet the endpoint must render for a docs entry. */
const bulletFor = (doc: Doc): string =>
  `- [${doc.data.title}](${siteConfig.siteUrl}/${doc.id}/): ${doc.data.description ?? ""}`;

/** Maps each rendered bullet back to the id of the entry that produced it. */
const idByBullet = new Map<string, string>(
  docs.map((doc) => [bulletFor(doc), doc.id]),
);

const escapeRegExp = (value: string): string =>
  value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

describe("/llms.txt", () => {
  it("responds 200 with Content-Type text/plain; charset=utf-8", () => {
    expect(response.status).toBe(200);
    expect(response.headers.get("Content-Type")).toBe(
      "text/plain; charset=utf-8",
    );
  });

  it("opens with the site name as an H1, a blank line and a blockquote of the site description", () => {
    expect(lines.slice(0, 3)).toEqual([
      `# ${siteConfig.name}`,
      "",
      `> ${siteConfig.description}`,
    ]);
  });

  it("lists every documentation page exactly once", () => {
    const expectedBullets = docs.map(bulletFor);

    expect(bulletLines).toHaveLength(docs.length);
    expect(new Set(bulletLines).size).toBe(docs.length);
    expect([...bulletLines].toSorted()).toEqual(expectedBullets.toSorted());
  });

  it("has more than one page and only absolute bullet URLs under the site URL ending in a slash", () => {
    expect(docs.length).toBeGreaterThan(1);

    for (const bullet of bulletLines) {
      const match = bullet.match(/^- \[[^\]]+\]\((?<url>[^)]+)\):/);
      if (!match?.groups) throw new Error(`unparseable bullet: ${bullet}`);
      const { url } = match.groups;

      expect(url.startsWith("http://") || url.startsWith("https://")).toBe(
        true,
      );
      expect(url.startsWith(`${siteConfig.siteUrl}/`)).toBe(true);
      expect(url.endsWith("/")).toBe(true);
    }
  });

  it("starts the sections with Getting started and ends them with Optional", () => {
    expect(headings.length).toBeGreaterThan(0);
    expect(headings[0]).toBe("## Getting started");
    expect(headings[headings.length - 1]).toBe("## Optional");
  });

  it("lists the changelog only under Optional", () => {
    const changelog = docs.find((doc) => doc.id === "changelog");
    if (!changelog) throw new Error("expected a docs entry with id 'changelog'");
    const changelogBullet = bulletFor(changelog);

    const optionalIndex = lines.indexOf("## Optional");
    expect(optionalIndex).toBeGreaterThan(-1);

    expect(lines.slice(optionalIndex)).toContain(changelogBullet);
    expect(lines.slice(0, optionalIndex)).not.toContain(changelogBullet);
  });

  it("follows every section heading with a blank line and at least one bullet", () => {
    const headingIndexes = lines
      .map((line, index) => (line.startsWith("## ") ? index : -1))
      .filter((index) => index !== -1);

    expect(headingIndexes).toHaveLength(headings.length);
    for (const index of headingIndexes) {
      expect(lines[index + 1]).toBe("");
      expect(lines[index + 2]?.startsWith("- [")).toBe(true);
    }
  });

  it("sorts the bullets within each section by page id", () => {
    const sectionBlocks = text.split("\n\n").filter((block) =>
      block.startsWith("## "),
    );
    expect(sectionBlocks).toHaveLength(headings.length);

    for (const block of sectionBlocks) {
      const bullets = block
        .split("\n")
        .filter((line) => line.startsWith("- ["));
      const ids: string[] = [];
      for (const bullet of bullets) {
        const id = idByBullet.get(bullet);
        if (id === undefined) {
          throw new Error(
            `bullet not derived from the docs collection: ${bullet}`,
          );
        }
        ids.push(id);
      }

      expect(ids).toEqual(ids.toSorted((a, b) => a.localeCompare(b)));
    }
  });

  it("ends with exactly one trailing newline and no two consecutive blank lines", () => {
    expect(text.endsWith("\n")).toBe(true);
    expect(text.endsWith("\n\n")).toBe(false);
    expect(
      lines.some((line, index) => line === "" && lines[index + 1] === ""),
    ).toBe(false);
  });

  it("contains no stray prose: every line is the H1, the blockquote, a heading, a bullet or blank", () => {
    const allowedLine = new RegExp(
      `^(# ${escapeRegExp(siteConfig.name)}` +
        `|> ${escapeRegExp(siteConfig.description)}` +
        `|## .+` +
        `|- \\[[^\\]]+\\]\\([^)]+\\): .*)$`,
    );

    const contentLines = lines.filter((line) => line !== "");
    expect(contentLines.length).toBeGreaterThan(0);
    for (const line of contentLines) {
      expect(line).toMatch(allowedLine);
    }
  });
});
