import type { APIRoute } from "astro";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { siteConfig } from "../data/config";

// Renders `/release-notes.xml`: an RSS 2.0 feed with one item per released
// version of CHANGELOG.md. The feed is assembled by hand (no RSS library)
// from the same Keep a Changelog file that the `/changelog/` page shows.

interface Release {
  version: string;
  date: Date;
  body: string;
}

const SECTION_HEADING = /^## \[([^\]]+)\](?:\s*-\s*(\d{4}-\d{2}-\d{2}))?\s*$/;
const FEED_PATH = "/release-notes.xml";

/** Escapes the characters that are special in XML text and attribute values. */
function escapeXml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** Formats a date as an RFC 822 date string at midnight UTC, as RSS requires. */
function formatRfc822(date: Date): string {
  return date.toUTCString();
}

/**
 * Turns a changelog section into plain text: `### Added` becomes a sentence
 * line ("Added:") and Markdown links are reduced to `text (url)`.
 */
function formatDescription(body: string): string {
  return body
    .split("\n")
    .map((line) => {
      const heading = /^### (.+)$/.exec(line.trim());
      if (heading) return `${heading[1].trim()}:`;

      return line.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, "$1 ($2)");
    })
    .join("\n")
    .trim();
}

/** Splits CHANGELOG.md into its released versions; sections without a date are skipped. */
function readReleases(): Release[] {
  const changelog = readFileSync(
    resolve(process.cwd(), "..", "CHANGELOG.md"),
    "utf8",
  );
  const releases: Release[] = [];
  let current: Release | undefined;

  for (const line of changelog.split("\n")) {
    const match = SECTION_HEADING.exec(line);
    if (match) {
      current = undefined;
      if (match[2]) {
        current = {
          version: match[1],
          date: new Date(`${match[2]}T00:00:00Z`),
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

const releases = readReleases();
const newest = releases[0];

const items = releases.map((release) => {
  const releaseUrl = `${siteConfig.github}/releases/tag/v${release.version}`;

  return [
    "    <item>",
    `      <title>${escapeXml(`${siteConfig.name} ${release.version}`)}</title>`,
    `      <link>${escapeXml(releaseUrl)}</link>`,
    `      <guid isPermaLink="true">${escapeXml(releaseUrl)}</guid>`,
    `      <pubDate>${formatRfc822(release.date)}</pubDate>`,
    `      <description>${escapeXml(formatDescription(release.body))}</description>`,
    "    </item>",
  ];
});

const xml = [
  '<?xml version="1.0" encoding="UTF-8"?>',
  '<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">',
  "  <channel>",
  `    <title>${escapeXml(`${siteConfig.name} release notes`)}</title>`,
  `    <link>${escapeXml(`${siteConfig.siteUrl}/changelog/`)}</link>`,
  `    <description>${escapeXml(siteConfig.description)}</description>`,
  "    <language>en</language>",
  ...(newest ? [`    <lastBuildDate>${formatRfc822(newest.date)}</lastBuildDate>`] : []),
  "    <atom:link",
  '      rel="self"',
  '      type="application/rss+xml"',
  `      href="${escapeXml(`${siteConfig.siteUrl}${FEED_PATH}`)}"`,
  "    />",
  ...items.flat(),
  "  </channel>",
  "</rss>",
  "",
].join("\n");

export const GET: APIRoute = () => {
  return new Response(xml, {
    headers: { "Content-Type": "application/rss+xml; charset=utf-8" },
  });
};
