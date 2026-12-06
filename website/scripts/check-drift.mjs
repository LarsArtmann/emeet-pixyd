import { existsSync } from "node:fs";
import { readdir, readFile } from "node:fs/promises";
import { dirname, join, relative as relativePath, resolve, sep } from "node:path";

const DIST = "dist";
const CONTENT = join("website", "src", "content");
const README = "README.md";
const COMMANDS_GO = "commands.go";
const PTZ_GO = "ptz.go";
const PIXY_DIR = join("internal", "pixy");
const FLAGS = ["--version", "-h", "--help"];
const MODES = ["links", "tables", "commands", "all-source"];

const ATTRIBUTE_RE = /\b(?:href|src)="(\/[^"]*)"/g;
const CELL_SEPARATOR_RE = /(?<!\\)\|/;
const SEPARATOR_CELL_RE = /^:?-+:?$/;
const COMMAND_RE = /emeet-pixyd?\s+([A-Za-z0-9][A-Za-z0-9_-]*)/g;
const INLINE_CODE_RE = /(`+)(.+?)\1(?!`)/g;
const FENCE_RE = /^(\s*)(```+|~~~+)(.*)$/;
// Fenced blocks with one of these info strings (or none) may hold shell commands.
const SHELL_LANGS = new Set(["", "bash", "sh", "shell", "console", "zsh"]);
// Text that may precede a command on a shell line: a prompt or a separator.
const SHELL_PROMPT_RE = /(?:\$|#|&&|\|\||;|\|)$/;
const COMMENT_LINE_RE = /^#\s*emeet-pixyd?\s/;

// A fence opened by `line`, or null when the line is not a fence. The fence is
// identified by its character and length so that only a fence of the same kind
// and at least the same length closes it.
function parseFence(line, open) {
  const match = FENCE_RE.exec(line);
  if (!match) return null;
  const [, , marker, info] = match;
  const char = marker[0];
  if (open) {
    if (char !== open.char || marker.length < open.length || info.trim() !== "") {
      return null;
    }
    return { ...open, closed: true };
  }
  if (char === "`" && info.includes("`")) return null;
  return { char, length: marker.length, info: info.trim(), closed: false };
}

// The repository root: the script lives in website/scripts/.
const ROOT = resolve(dirname(process.argv[1]), "..", "..");

async function findFiles(dir, extension, base = dir) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await findFiles(full, extension, base)));
    } else if (entry.name.endsWith(extension)) {
      files.push(displayPath(base, full));
    }
  }
  return files.toSorted();
}

// A forward-slash display path of `file` relative to `from`.
function displayPath(from, file) {
  return relativePath(from, file).split(sep).join("/");
}

function stripSuffix(path) {
  return path.replace(/[?#].*$/, "");
}

function pathResolves(path) {
  if (path === "/") return true;
  if (path.endsWith("/")) return existsSync(join(DIST, path, "index.html"));
  return (
    existsSync(join(DIST, path)) ||
    existsSync(join(DIST, path + ".html"))
  );
}

async function checkLinks() {
  const files = await findFiles(DIST, ".html");
  const findings = [];
  let checked = 0;

  for (const file of files) {
    const html = await readFile(join(DIST, file), "utf-8");
    const seen = new Set();
    for (const [, raw] of html.matchAll(ATTRIBUTE_RE)) {
      const path = stripSuffix(raw);
      if (seen.has(path)) continue;
      seen.add(path);
      checked++;
      if (!pathResolves(path)) {
        findings.push(`${file}: ${path}`);
      }
    }
  }

  return { findings, checked };
}

function splitCells(line) {
  const cells = line.split(CELL_SEPARATOR_RE);
  if (cells.length > 0 && cells[0].trim() === "") cells.shift();
  if (cells.length > 0 && cells[cells.length - 1].trim() === "") cells.pop();
  return cells.map((cell) => cell.trim());
}

function isSeparatorRow(cells) {
  return cells.length > 0 && cells.every((cell) => SEPARATOR_CELL_RE.test(cell));
}

function checkTableBlock(file, lines, start) {
  const rows = lines.map((text, i) => ({ text, line: start + i, cells: splitCells(text) }));
  const [header] = rows;
  const problems = [];
  const second = rows[1];

  if (!second || !isSeparatorRow(second.cells)) {
    const found = rows.slice(1).find((row) => isSeparatorRow(row.cells));
    problems.push(
      found
        ? `separator row on line ${found.line} is not directly under the header`
        : "missing separator row under the header",
    );
  }

  for (const row of rows.slice(2)) {
    if (isSeparatorRow(row.cells)) {
      problems.push(`second separator row on line ${row.line}`);
    }
  }

  const headerCount = header.cells.length;
  for (const row of rows) {
    if (row === second && isSeparatorRow(row.cells)) continue;
    if (row.cells.length !== headerCount) {
      problems.push(
        `row on line ${row.line} has ${row.cells.length} cells, header has ${headerCount}`,
      );
    }
  }

  return problems.map((reason) => `${file}:${start + 1}: ${reason}`);
}

async function checkFileTables(file) {
  const text = await readFile(join(ROOT, file), "utf-8");
  const lines = text.split("\n");
  const findings = [];
  let checked = 0;
  let block = [];
  let blockStart = 0;
  let fence = null;

  const flush = () => {
    if (block.length > 0) {
      checked++;
      findings.push(...checkTableBlock(file, block, blockStart));
    }
    block = [];
  };

  for (const [i, line] of lines.entries()) {
    const parsed = parseFence(line, fence);
    if (parsed) {
      fence = parsed.closed ? null : parsed;
      flush();
      continue;
    }
    if (fence) {
      flush();
      continue;
    }
    if (line.trimStart().startsWith("|")) {
      if (block.length === 0) blockStart = i;
      block.push(line);
    } else {
      flush();
    }
  }
  flush();

  return { findings, checked };
}

async function checkTables() {
  const dir = join(ROOT, CONTENT);
  const files = [
    ...(await findFiles(dir, ".mdx")).map((file) => join(dir, file)),
    join(ROOT, README),
  ];
  const findings = [];
  let checked = 0;

  for (const file of files) {
    const result = await checkFileTables(displayPath(ROOT, file));
    findings.push(...result.findings);
    checked += result.checked;
  }

  return { findings, checked };
}

// String constants of a Go file: `name Type = "value"` and `name = "value"`.
function goStringConstants(source) {
  const constants = new Map();
  for (const [, name, value] of source.matchAll(/^\s*(\w+)\s*(?:\w+\s*)?=\s*"([^"]*)"/gm)) {
    constants.set(name, value);
  }
  return constants;
}

// The command words the router in commands.go accepts: the `cmd` constants
// plus the PTZ axis names (pan, tilt, zoom) routed through the ptzAxes table.
async function readAcceptedCommands() {
  const constants = new Map();
  const pixyDir = join(ROOT, PIXY_DIR);
  for (const file of await findFiles(pixyDir, ".go")) {
    if (file.endsWith("_test.go")) continue;
    for (const [name, value] of goStringConstants(
      await readFile(join(pixyDir, file), "utf-8"),
    )) {
      constants.set(name, value);
    }
  }

  const resolveValue = (name, literal, owner, constant) => {
    if (literal !== undefined) return literal;
    if (owner === "pixy" && constants.has(constant)) return constants.get(constant);
    throw new Error(`cannot resolve ${name} in ${COMMANDS_GO}`);
  };

  const source = await readFile(join(ROOT, COMMANDS_GO), "utf-8");
  const words = new Set();

  for (const [, name, literal, owner, constant] of source.matchAll(
    /^\s*(cmd\w+)\s*=\s*(?:"([^"]*)"|string\((\w+)\.(\w+)\))/gm,
  )) {
    words.add(resolveValue(name, literal, owner, constant));
  }

  const tableSource = await readFile(join(ROOT, PTZ_GO), "utf-8");
  const tableStart = tableSource.indexOf("ptzAxes = map");
  if (tableStart < 0) throw new Error(`ptzAxes table not found in ${PTZ_GO}`);
  const table = tableSource.slice(tableStart);
  const tableEnd = table.search(/\n}/);
  for (const [, constant] of table.slice(0, tableEnd).matchAll(/pixy\.(\w+):\s*\{/g)) {
    if (!constants.has(constant)) {
      throw new Error(`cannot resolve PTZ axis pixy.${constant}`);
    }
    words.add(constants.get(constant));
  }

  if (words.size < 10) {
    throw new Error(`only ${words.size} command words collected from ${COMMANDS_GO}`);
  }

  return words;
}

function scanCode(file, text, onSegment) {
  let fence = null;
  const lines = text.split("\n");
  for (const [i, line] of lines.entries()) {
    const parsed = parseFence(line, fence);
    if (parsed) {
      fence = parsed.closed ? null : parsed;
      continue;
    }
    if (fence) {
      onSegment(line, i + 1, fence.info);
      continue;
    }
    for (const [, , code] of line.matchAll(INLINE_CODE_RE)) {
      onSegment(code, i + 1, null);
    }
  }
}

async function checkCommands() {
  const accepted = await readAcceptedCommands();
  const dir = join(ROOT, CONTENT);
  const files = await findFiles(dir, ".mdx");
  const findings = [];
  let checked = 0;

  for (const file of files) {
    const shown = displayPath(ROOT, join(dir, file));
    const text = await readFile(join(dir, file), "utf-8");
    const seen = new Set();
    scanCode(shown, text, (code, line, lang) => {
      // Inside a fenced block only shell lines are scanned, so that prose in
      // QML, JSON, JS, Go or Nix samples is not taken for a command.
      const shellBlock = lang !== null;
      if (shellBlock && !SHELL_LANGS.has(lang)) return;
      for (const match of code.matchAll(COMMAND_RE)) {
        const word = match[1];
        if (!/^[A-Za-z0-9_-]+$/.test(word)) continue;
        if (shellBlock) {
          const trimmed = code.trimStart();
          const before = code.slice(0, match.index).trimEnd();
          const leading = code.slice(0, match.index).trim();
          if (leading !== "" && !SHELL_PROMPT_RE.test(leading)) continue;
          if (before.endsWith("#") && !COMMENT_LINE_RE.test(trimmed)) continue;
        }
        checked++;
        if (accepted.has(word) || FLAGS.includes(word)) continue;
        const finding = `${shown}:${line}: emeet-pixyd ${word}`;
        if (!seen.has(finding)) {
          seen.add(finding);
          findings.push(finding);
        }
      }
    });
  }

  return { findings, checked };
}

function report(mode, result) {
  if (result.findings.length === 0) {
    console.log(`check-drift ${mode}: OK (${result.checked} checked)`);
    return false;
  }
  result.findings.forEach((finding, i) => {
    console.log(`${i + 1}. ${finding}`);
  });
  console.log(`check-drift ${mode}: ${result.findings.length} problem(s)`);
  return true;
}

async function run(mode) {
  switch (mode) {
    case "links":
      return checkLinks();
    case "tables":
      return checkTables();
    case "commands":
      return checkCommands();
    case "all-source": {
      const tables = await checkTables();
      const commands = await checkCommands();
      return {
        findings: [...tables.findings, ...commands.findings],
        checked: tables.checked + commands.checked,
      };
    }
    default:
      throw new Error(`unknown mode "${mode}", expected one of: ${MODES.join(", ")}`);
  }
}

async function main() {
  const mode = process.argv[2] ?? "all-source";
  const failed = report(mode, await run(mode));
  process.exit(failed ? 1 : 0);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});

// links: internal href/src targets resolve to files in dist
// tables: MDX and README tables have one separator row and equal cell counts
// commands: documented emeet-pixyd <word> calls exist in commands.go
