import { readdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

// The DIST_DIR override is for private one-worker-at-a-time builds; the
// default dist/ is the production contract (CI and Playwright build and
// serve it).
const DIST = process.env.DIST_DIR ?? "dist";

// The line comes from the RENDERED page because Astro 7's Markdown
// pipeline (Sätteri) has no remark hook left and the content layer keeps
// entries deferred, so entry.rendered is undefined to components.
const WORDS_PER_MINUTE = 220;
const MIN_MINUTES = 1;

// Starlight renders every docs page title with this id; pages without it
// (landing, 404) get no reading-time line. Astro may append a scoped-style
// class after the id, so the match cannot end at the quote.
const TITLE_RE = /<h1 id="_top"[^>]*>[\s\S]*?<\/h1>/;
const CONTENT_START = '<div class="sl-markdown-content">';
// The page-feedback div reuses the markdown-content class and carries an
// extra scoped-style class, so only the prefix is stable; the region ends
// where the "Report a problem" link begins (or at the docs footer).
const FEEDBACK_START = '<div class="sl-markdown-content page-feedback';
const FOOTER_START = "<footer";

const readingTimeLine = (minutes) => `<p class="reading-time">${minutes} min read</p>`;

export function countWords(html) {
  const prose = html
    .replace(/<!--[\s\S]*?-->/g, " ")
    .replace(/<(script|style)\b[\s\S]*?<\/\1>/gi, " ")
    .replace(/<[^>]+>/g, " ");
  return prose.split(/\s+/).filter((word) => word.length > 0).length;
}

export function readingMinutes(html) {
  return Math.max(MIN_MINUTES, Math.round(countWords(html) / WORDS_PER_MINUTE));
}

// The rendered words of a docs page: its markdown content region, not the
// title, header or footer chrome around it.
export function contentRegion(html) {
  const start = html.indexOf(CONTENT_START);
  if (start === -1) return "";
  const body = html.slice(start + CONTENT_START.length);
  const feedback = body.indexOf(FEEDBACK_START);
  if (feedback !== -1) return body.slice(0, feedback);
  const footer = body.indexOf(FOOTER_START);
  return footer === -1 ? body : body.slice(0, footer);
}

export function readingTimeForPage(html) {
  if (!TITLE_RE.test(html)) return undefined;
  return readingMinutes(contentRegion(html));
}

async function findHtmlFiles(dir) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await findHtmlFiles(full)));
    } else if (entry.name.endsWith(".html")) {
      files.push(full);
    }
  }
  return files;
}

async function main() {
  const files = await findHtmlFiles(DIST);
  let patched = 0;

  for (const file of files) {
    const html = await readFile(file, "utf-8");
    const minutes = readingTimeForPage(html);
    if (minutes === undefined) continue;
    const withLine = html.replace(TITLE_RE, (title) => title + readingTimeLine(minutes));
    if (withLine !== html) {
      await writeFile(file, withLine);
      patched++;
    }
  }

  console.log(`Reading time: added to ${patched}/${files.length} HTML files`);
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  main().catch((e) => {
    console.error(e);
    process.exit(1);
  });
}
