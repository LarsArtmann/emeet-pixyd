import type { APIRoute } from "astro";
import { getCollection } from "astro:content";
import { siteConfig } from "../data/config";

// Renders `/llms.txt` following https://llmstxt.org: a plain-text Markdown
// index of every docs page so LLM tools can discover the documentation.
// The list is derived from the `docs` collection, so a new page shows up here
// without any change to this file.

/** Display heading for each top-level segment of a docs entry ID. */
const SECTION_HEADINGS: Record<string, string> = {
  "getting-started": "Getting started",
  guides: "Guides",
  architecture: "Architecture",
  reference: "Reference",
  contributing: "Contributing",
  troubleshooting: "Troubleshooting",
  "related-tools": "Related tools",
};

/** Segments that are always listed first, in this order. */
const FIRST_SECTIONS = ["getting-started"];
/** Segments that are always listed last (before `## Optional`), in this order. */
const LAST_SECTIONS = ["troubleshooting"];
/** Pages that are long reference material and belong under `## Optional`. */
const OPTIONAL_IDS = new Set(["changelog"]);

/** Turns an unknown segment slug such as `some-group` into `Some Group`. */
function headingFor(segment: string): string {
  const known = SECTION_HEADINGS[segment];
  if (known) return known;

  return segment
    .split("-")
    .map((word) => (word ? word[0].toUpperCase() + word.slice(1) : word))
    .join(" ");
}

/** Sort rank of a segment: pinned-first groups, then the rest, then pinned-last groups. */
function sectionRank(segment: string): number {
  const first = FIRST_SECTIONS.indexOf(segment);
  if (first !== -1) return first - FIRST_SECTIONS.length;

  const last = LAST_SECTIONS.indexOf(segment);
  if (last !== -1) return Number.MAX_SAFE_INTEGER - LAST_SECTIONS.length + last;

  return 0;
}

const collectionEntries = await getCollection("docs");

const entries = collectionEntries
  .map(({ id, data }) => ({
    id,
    title: data.title,
    description: data.description ?? "",
    segment: id.split("/")[0],
  }))
  .toSorted((a, b) => a.id.localeCompare(b.id));

const optionalEntries = entries.filter((entry) => OPTIONAL_IDS.has(entry.id));
const mainEntries = entries.filter((entry) => !OPTIONAL_IDS.has(entry.id));

const segments = [...new Set(mainEntries.map((entry) => entry.segment))].toSorted(
  (a, b) => sectionRank(a) - sectionRank(b) || headingFor(a).localeCompare(headingFor(b)),
);

function formatEntry(entry: (typeof entries)[number]): string {
  return `- [${entry.title}](${siteConfig.siteUrl}/${entry.id}/): ${entry.description}`;
}

/** An H2 heading followed by a blank line and the page list; empty when there are no pages. */
function formatSection(heading: string, sectionEntries: typeof entries): string {
  if (sectionEntries.length === 0) return "";

  return [`## ${heading}`, "", ...sectionEntries.map(formatEntry)].join("\n");
}

const lines = [
  `# ${siteConfig.name}`,
  "",
  `> ${siteConfig.description}`,
  "",
  ...segments.map((segment) =>
    formatSection(
      headingFor(segment),
      mainEntries.filter((entry) => entry.segment === segment),
    ),
  ),
  formatSection("Optional", optionalEntries),
];

export const GET: APIRoute = () => {
  const text = `${lines.filter(Boolean).join("\n\n")}\n`;

  return new Response(text, {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
