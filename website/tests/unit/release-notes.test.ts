// @vitest-environment happy-dom
import type { APIContext } from "astro";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { GET } from "../../src/pages/release-notes.xml.ts";
import { siteConfig } from "../../src/data/config.ts";

// /release-notes.xml derives the whole feed from CHANGELOG.md at module init,
// so the tests read the same file and rebuild the expected releases with the
// same line rules (dated `## [X.Y.Z] - YYYY-MM-DD` headings, undated sections
// skipped) instead of hand-typed version lists.
const changelog = readFileSync(
  resolve(process.cwd(), "..", "CHANGELOG.md"),
  "utf8",
);

interface ChangelogRelease {
  version: string;
  date: string;
  body: string;
}

const SECTION_HEADING =
  /^## \[(?<version>[^\]]+)\](?:\s*-\s*(?<date>\d{4}-\d{2}-\d{2}))?\s*$/u;
const MARKDOWN_LINK = /\[(?<text>[^\]]+)\]\((?<url>[^)\s]+)\)/u;
const UNESCAPED_AMPERSAND = /&(?!(?:amp|lt|gt|quot|#\d+|#x[0-9a-fA-F]+);)/u;
const PINNED_VERSION = "0.5.0";

function readChangelogReleases(): ChangelogRelease[] {
  const releases: ChangelogRelease[] = [];
  let current: ChangelogRelease | undefined;

  for (const line of changelog.split("\n")) {
    const match = SECTION_HEADING.exec(line);
    if (match?.groups) {
      current = undefined;
      if (match.groups.date) {
        current = {
          version: match.groups.version,
          date: match.groups.date,
          body: "",
        };
        releases.push(current);
      }
      continue;
    }

    if (current) current.body += `${line}\n`;
  }

  return releases;
}

const releases = readChangelogReleases();

// Arrange once for all cases: invoke the endpoint exactly like Astro would and
// parse the result with a real XML parser so well-formedness is proven by the
// parser, not by string greps.
const response = await GET({} as APIContext);
const body = await response.text();
const parsed = new DOMParser().parseFromString(body, "application/xml");
const items = Array.from(parsed.getElementsByTagName("item"));
const channel = parsed.getElementsByTagName("channel")[0];
if (!channel) throw new Error("/release-notes.xml rendered no <channel> element");

const pinnedSection = releases.find(
  (release) => release.version === PINNED_VERSION,
);
if (!pinnedSection) {
  throw new Error(`expected a [${PINNED_VERSION}] section in CHANGELOG.md`);
}
const pinnedItem = items.find(
  (item) => textOf(item, "title") === `${siteConfig.name} ${PINNED_VERSION}`,
);
if (!pinnedItem) {
  throw new Error(`expected a ${PINNED_VERSION} item in the feed`);
}
const pinnedDescription = textOf(pinnedItem, "description");
const rawDescriptions = Array.from(
  body.matchAll(/<item>([\s\S]*?)<\/item>/gu),
).map(
  (match) => /<description>([\s\S]*?)<\/description>/u.exec(match[1])?.[1],
);
const markdownLink = MARKDOWN_LINK.exec(pinnedSection.body);
if (!markdownLink?.groups) {
  throw new Error(`expected a Markdown link in the [${PINNED_VERSION}] section`);
}

function childElement(parent: Element, tag: string): Element {
  const child = Array.from(parent.children).find(
    (node) => node.tagName === tag,
  );
  if (!child) throw new Error(`expected a <${tag}> child of <${parent.tagName}>`);
  return child;
}

function textOf(parent: Element, tag: string): string {
  return childElement(parent, tag).textContent ?? "";
}

function itemElement(index: number): Element {
  const item = items[index];
  if (!item) throw new Error(`expected an item at position ${index}`);
  return item;
}

describe("/release-notes.xml", () => {
  it("responds 200 with Content-Type application/rss+xml; charset=utf-8 and a byte-identical body on every call", async () => {
    const repeat = await GET({} as APIContext);

    expect(repeat.status).toBe(200);
    expect(repeat.headers.get("Content-Type")).toBe(
      "application/rss+xml; charset=utf-8",
    );
    expect(await repeat.text()).toBe(body);
  });

  it("parses as well-formed XML with an rss 2.0 document element and exactly one channel", () => {
    expect(parsed.querySelector("parsererror")).toBeNull();
    expect(parsed.documentElement.tagName).toBe("rss");
    expect(parsed.documentElement.getAttribute("version")).toBe("2.0");
    expect(parsed.getElementsByTagName("channel")).toHaveLength(1);
  });

  it("renders one item per dated changelog section, in file order, skipping undated sections", () => {
    const newestDate = releases.map((release) => release.date).toSorted().at(-1);

    expect(releases.length).toBeGreaterThan(0);
    expect(items).toHaveLength(releases.length);
    expect(items.map((item) => textOf(item, "title"))).toEqual(
      releases.map((release) => `${siteConfig.name} ${release.version}`),
    );
    for (const release of releases) {
      expect(release.version).toMatch(/^\d+\.\d+\.\d+$/u);
    }
    expect(releases[0]?.date).toBe(newestDate);
    expect(
      items.some((item) => textOf(item, "title").includes("Unreleased")),
    ).toBe(false);
  });

  it("titles, links, guids and pubDates every item after its changelog heading", () => {
    for (const [index, release] of releases.entries()) {
      const releaseUrl = `${siteConfig.github}/releases/tag/v${release.version}`;
      const expectedPubDate = new Date(
        `${release.date}T00:00:00Z`,
      ).toUTCString();
      const item = itemElement(index);

      expect(textOf(item, "title")).toBe(
        `${siteConfig.name} ${release.version}`,
      );
      expect(textOf(item, "link")).toBe(releaseUrl);
      expect(textOf(item, "guid")).toBe(releaseUrl);
      expect(childElement(item, "guid").getAttribute("isPermaLink")).toBe(
        "true",
      );
      expect(textOf(item, "pubDate")).toBe(expectedPubDate);
    }
  });

  it("describes the channel with the site metadata, English language and the newest pubDate", () => {
    const self = childElement(channel, "atom:link");

    expect(textOf(channel, "title")).toBe(`${siteConfig.name} release notes`);
    expect(textOf(channel, "link")).toBe(`${siteConfig.siteUrl}/changelog/`);
    expect(textOf(channel, "description")).toBe(siteConfig.description);
    expect(textOf(channel, "language")).toBe("en");
    expect(textOf(channel, "lastBuildDate")).toBe(
      textOf(itemElement(0), "pubDate"),
    );
    expect(self.getAttribute("rel")).toBe("self");
    expect(self.getAttribute("type")).toBe("application/rss+xml");
    expect(self.getAttribute("href")).toBe(
      `${siteConfig.siteUrl}/release-notes.xml`,
    );
  });

  it(`flattens the ${PINNED_VERSION} description: headings become lines and Markdown links become text (url)`, () => {
    const descriptionLines = pinnedDescription.split("\n");
    const headings = pinnedSection.body
      .split("\n")
      .map((line) => /^### (.+)$/u.exec(line)?.[1])
      .filter((heading): heading is string => heading !== undefined);

    expect(headings.length).toBeGreaterThan(0);
    for (const heading of headings) {
      expect(descriptionLines).toContain(`${heading.trim()}:`);
    }

    expect(pinnedDescription).toContain(
      `${markdownLink.groups?.text} (${markdownLink.groups?.url})`,
    );
    expect(body).not.toContain("](https://");
  });

  it("escapes every ampersand in the raw body as an XML entity and the parser decodes it back", () => {
    const linked = `${markdownLink.groups?.text} (${markdownLink.groups?.url})`;

    expect(body).not.toMatch(UNESCAPED_AMPERSAND);
    expect(pinnedDescription).toContain(linked);
    expect(body).toContain(linked.replaceAll("&", "&amp;"));

    const angleBracketRelease = releases.find((release) =>
      release.body.includes("<"),
    );
    if (angleBracketRelease) {
      const index = releases.indexOf(angleBracketRelease);
      expect(textOf(itemElement(index), "description")).toContain("<");
      expect(rawDescriptions[index]).toContain("&lt;");
    }
  });
});
