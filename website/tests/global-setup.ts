import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { fileURLToPath } from "node:url";

const rootUrl = new URL("..", import.meta.url);
const root = fileURLToPath(rootUrl);

export default async function (): Promise<void> {
  execFileSync("pnpm", ["exec", "astro", "sync"], { cwd: root, stdio: "inherit" });
  // Vitest runs Astro in dev mode, which reads `.astro/`, but `astro sync`
  // writes only `node_modules/.astro/`. Mirror the build store so tests see the
  // current content without a prior `astro dev` run.
  mkdirSync(new URL(".astro/", rootUrl), { recursive: true });
  copyFileSync(
    new URL("node_modules/.astro/data-store.json", rootUrl),
    new URL(".astro/data-store.json", rootUrl),
  );
}
