import { readdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { createHash } from "node:crypto";

const DIST = "dist";

const CHANGELOG_CONTAINER = '<div class="changelog-import">';

const STYLE_HASH_RE = / style-src 'self' 'unsafe-inline'(?: 'sha256-[^']+')+/g;

const INLINE_SCRIPT_RE =
  /<script(?![^>]*\btype\s*=\s*["']module["'])(?![^>]*\bsrc\s*=)([^>]*)>([\s\S]*?)<\/script>/g;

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

function sha256Base64(content) {
  return "sha256-" + createHash("sha256").update(content, "utf-8").digest("base64");
}

// The changelog page renders CHANGELOG.md as is, which puts the file's own
// title and two-line introduction under the page title. Cut everything from
// the container's start to the first release heading.
function stripChangelogPreamble(html) {
  const containerStart = html.indexOf(CHANGELOG_CONTAINER);
  if (containerStart === -1) {
    return html;
  }
  const contentStart = containerStart + CHANGELOG_CONTAINER.length;
  const firstRelease = html.indexOf("<h2", contentStart);
  if (firstRelease === -1) {
    throw new Error("changelog page: no release heading found inside the imported content");
  }
  return html.slice(0, contentStart) + "\n" + html.slice(firstRelease);
}

async function main() {
  const files = await findHtmlFiles(DIST);
  let patched = 0;

  for (const file of files) {
    const html = await readFile(file, "utf-8");
    let fixed = html.replace(STYLE_HASH_RE, " style-src 'self' 'unsafe-inline'");

    // Starlight lets wide tables scroll horizontally. A scrollable region
    // that cannot take focus is unusable from the keyboard, so every table
    // joins the tab order.
    fixed = fixed.replace(/<table(?![^>]*\btabindex)/g, '<table tabindex="0"');

    fixed = stripChangelogPreamble(fixed);

    const missingHashes = new Set();
    for (const [, attrs, body] of fixed.matchAll(INLINE_SCRIPT_RE)) {
      // Data blocks (JSON-LD) never execute, so they need no hash.
      if (/\btype\s*=\s*["'](application\/ld\+json|application\/json)["']/.test(attrs)) {
        continue;
      }
      if (!body.trim()) continue;
      // The browser hashes the script body byte for byte, leading newline
      // and indentation included. Hashing a trimmed copy produces a hash
      // the browser rejects, and the script is blocked.
      const hash = sha256Base64(body);
      missingHashes.add(`'${hash}'`);
    }

    if (missingHashes.size > 0) {
      const hashList = [...missingHashes].join(" ");
      fixed = fixed.replace(/script-src ('self'(?: 'sha256-[^']+')*)/, `script-src $1 ${hashList}`);
    }

    if (fixed !== html) {
      await writeFile(file, fixed);
      patched++;
    }
  }

  console.log(`CSP fix: patched ${patched}/${files.length} HTML files`);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
