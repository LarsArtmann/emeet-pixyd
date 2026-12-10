import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));

export default async function (): Promise<void> {
  execFileSync("pnpm", ["exec", "astro", "sync"], { cwd: root, stdio: "inherit" });
  // Vitest makes Vite run Astro in dev mode, which reads `.astro/`, but `astro
  // sync` writes only `node_modules/.astro/`; mirror the build store so tests
  // see the current content without a prior `astro dev` run.
  mkdirSync(new URL(".astro/", root), { recursive: true });
  copyFileSync(
    new URL("node_modules/.astro/data-store.json", root),
    new URL(".astro/data-store.json", root),
  );
}
