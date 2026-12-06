import { readFile, writeFile } from "node:fs/promises";

const CONFIG_PATH = "src/data/config.ts";
const OUTPUT_PATH = "src/data/release.json";
const API_BASE = "https://api.github.com";

const GITHUB_URL_RE = /github:\s*["']([^"']+)["']/;

function parseRepoUrl(raw) {
  const url = new URL(raw.replace(/\/+$/, ""));
  const segments = url.pathname.replace(/^\/+|\/+$/g, "").split("/");
  const owner = segments[0];
  const repo = segments[1];
  if (url.hostname !== "github.com" || !owner || !repo) {
    throw new Error(`unexpected GitHub URL in ${CONFIG_PATH}: ${raw}`);
  }
  return { owner, repo };
}

async function readRepo() {
  const config = await readFile(CONFIG_PATH, "utf-8");
  const match = config.match(GITHUB_URL_RE);
  if (!match) throw new Error(`no siteConfig.github URL found in ${CONFIG_PATH}`);
  return parseRepoUrl(match[1]);
}

function authToken() {
  return process.env.GITHUB_TOKEN || process.env.GH_TOKEN || "";
}

async function getJson(path, token) {
  const headers = { Accept: "application/vnd.github+json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  const response = await fetch(API_BASE + path, { headers });
  if (!response.ok) {
    throw new Error(`GET ${path} answered ${response.status}`);
  }
  return response.json();
}

function buildReleaseInfo(release, repo) {
  if (typeof release?.tag_name !== "string") throw new Error("release has no tag_name");
  if (typeof release?.published_at !== "string") throw new Error("release has no published_at");
  if (!Array.isArray(release.assets)) throw new Error("release has no assets list");
  if (typeof repo?.stargazers_count !== "number") throw new Error("repo has no stargazers_count");

  const assets = {};
  const names = release.assets.map((asset) => asset?.name).toSorted();
  for (const name of names) {
    if (typeof name !== "string") throw new Error("asset without name");
    const asset = release.assets.find((candidate) => candidate.name === name);
    if (typeof asset.size !== "number") throw new Error(`asset ${name} has no size`);
    assets[name] = asset.size;
  }

  return {
    tag: release.tag_name.replace(/^v/, ""),
    date: release.published_at.slice(0, 10),
    stars: repo.stargazers_count,
    assets,
  };
}

async function main() {
  let release;
  try {
    const { owner, repo } = await readRepo();
    const token = authToken();
    const base = `/repos/${owner}/${repo}`;
    const [latestRelease, repoInfo] = await Promise.all([
      getJson(`${base}/releases/latest`, token),
      getJson(base, token),
    ]);
    release = buildReleaseInfo(latestRelease, repoInfo);
  } catch (error) {
    console.error(`release-info: keeping ${OUTPUT_PATH} (${error.message})`);
    return;
  }

  await writeFile(OUTPUT_PATH, JSON.stringify(release, null, 2) + "\n");
  console.log(`release-info: wrote ${OUTPUT_PATH} (${release.tag}, ${release.stars} stars)`);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
