# Upstream issue draft (TODO #375): MDX mis-slices an indented `<TabItem>` into a bogus element name

Status: evidence verified 2026-12-26 in a scratch Astro project under `/tmp/starlight-mdx-repro` (own `node_modules`, exact website lockfile versions). Nothing has been filed. The website itself is unaffected since commit `ded639f` (2026-12-20), which moved the `installation.mdx` tag lines to column 0.

## Proposed title (under 72 characters)

    MDX: indented JSX flow tag compiles to a bogus element name

## Summary

In an MDX page, a `<Tabs>`/`<TabItem>` block whose `<TabItem>` lines are indented (two spaces, as a natural continuation of surrounding Markdown) mis-compiles: the MDX-to-JS compiler emits a module that references an element name made of unrelated source text (`TabItemlabelNixOS modulenix# flake`), which either fails the bundler with a PARSE_ERROR whose location points at an innocent line of the source page, or, with a larger page, fails prerender with `Invalid element name: "8f:0101"` (a string sliced out of an inline code span elsewhere on the page). Moving the same tag lines to column 0 makes the identical content build cleanly.

## Versions

Pinned in `website/pnpm-lock.yaml` (lockfileVersion 9.0) and installed for the repro with exact pins:

- astro 7.5.3
- @astrojs/starlight 0.42.10
- @astrojs/mdx 8.1.2
- @astrojs/markdown-satteri 0.4.6
- satteri 0.10.5 (native binary @bruits/satteri-linux-x64-gnu 0.10.5)
- Node v24.22.3 (nix shell nixpkgs#nodejs), pnpm 12.9.0 for the scratch install

Two side observations: `@mdx-js/mdx` is not part of this toolchain at all (zero occurrences in the lockfile), and the website's `node_modules` currently holds astro 7.5.2 while the lockfile pins 7.5.3; the repro ran against the pinned 7.5.3.

## Reproduction

Scratch project (one page, Starlight):

```sh
mkdir -p /tmp/starlight-mdx-repro/src/content/docs /tmp/starlight-mdx-repro/public
cd /tmp/starlight-mdx-repro
```

`package.json`:

```json
{
  "name": "starlight-mdx-repro",
  "version": "1.0.0",
  "private": true,
  "type": "module",
  "dependencies": {
    "@astrojs/markdown-satteri": "0.4.6",
    "@astrojs/mdx": "8.1.2",
    "@astrojs/starlight": "0.42.10",
    "astro": "7.5.3"
  }
}
```

`astro.config.mjs`:

```js
import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";

export default defineConfig({
  site: "https://example.com",
  integrations: [starlight({ title: "MDX Repro" })],
});
```

`src/content.config.ts`:

```ts
import { defineCollection } from "astro:content";
import { docsLoader } from "@astrojs/starlight/loaders";
import { docsSchema } from "@astrojs/starlight/schema";

const docs = defineCollection({
  loader: docsLoader(),
  schema: docsSchema(),
});

export const collections = { docs };
```

`src/content/docs/tabs.mdx`, the failing page (the smallest one found by bisection; 47 lines):

```mdx
---
title: Tabs repro
description: Minimal failing shape
---

import { Tabs, TabItem } from "@astrojs/starlight/components";

Intro.

<Tabs>
  <TabItem label="One">

Content one.

  </TabItem>
  <TabItem label="NixOS module">

Add the flake input and enable the module:

```nix
# flake.nix
inputs.emeet-pixyd.url = "github:LarsArtmann/emeet-pixyd";

# In your nixosConfiguration:
inputs.emeet-pixyd.nixosModules.default
```

Then in your configuration:

```nix
hardware.emeet-pixy = {
  enable = true;
  user = "your-username";     # your login user; the module defines no default
  auto = "full";             # off | full | tracking-only | privacy-only
  defaultAudio = "nc";       # nc | live | org
  debug = false;
};
```

That's it. The module installs:

- The daemon binary (`emeet-pixyd`)
- A CLI symlink (`emeet-pixy`)
- udev rules for PIXY hidraw + video4linux access
- A systemd user service (runs after PipeWire + graphical-session)
- All runtime dependencies in PATH (`v4l-utils`, `wireplumber`, `libnotify`, `ffmpeg`)
- A tmpfiles.d entry for `/run/emeet-pixyd`

  </TabItem>
</Tabs>
```

Build:

```sh
nix shell nixpkgs#nodejs -c node_modules/.bin/astro build
```

Fails with:

```text
[ERROR] [vite] ✗ Build failed in 330ms
[PARSE_ERROR] Expected `,` or `}` but found `Identifier`
    ╭─[ src/content/docs/tabs.mdx:8:41 ]
    │
 8 │     const { Fragment, TabItemlabelNixOS modulenix# flake } = _components;
    │           ┬                             ────┬────
    │           ╰──────────────────────────────── Opened here
    │                                             ╰────── `,` or `}` expected
  Location:
    /tmp/starlight-mdx-repro/src/content/docs/tabs.mdx:8:40
EXIT=1
```

Note two wrong things at once: the generated module contains the identifier `TabItemlabelNixOS modulenix# flake` (the `<TabItem>` tag fused with its `label` attribute value and with text from the fenced code block that follows it), and the reported source location is `tabs.mdx:8:40`, which is the one-line intro paragraph, 25 lines away from the indented tag at line 17.

The one-class-of-change flip that makes it pass: put every `<TabItem>` and `</TabItem>` line at column 0 (exactly what commit `ded639f` did for the real page):

```sh
sed -i -e 's|^  <TabItem|<TabItem|' -e 's|^  </TabItem>|</TabItem>|' src/content/docs/tabs.mdx
nix shell nixpkgs#nodejs -c node_modules/.bin/astro build   # EXIT=0, 1 page built
```

Simpler shapes were built and all PASS (so the report should not overclaim the trigger): two tabs with plain paragraphs; one tab ending in a plain or inline-code list; one fenced block then a list; two fenced blocks; a fenced block plus one paragraph plus a list. The smallest failing combination found needs the full sequence: fenced block, paragraph, fenced block, paragraph, list, and then the indented tag line that closes the tab.

A larger page reproduces a second, louder variant of the same mis-slice. With the full installation page (the original failing state of `website/src/content/docs/getting-started/installation.mdx`, recovered from `git show ded639f^`), the module compiles but prerender crashes:

```text
├─ /tabs/index.html [ERROR] Error: Invalid element name: "8f:0101"
    at sanitizeElementName (dist/.prerender/chunks/server_*.mjs:470:22)
```

and the generated chunk shows the third tab's opener compiled with that garbage name, nested inside the wrong parent (`_components.ul`, the list that closes the previous tab):

```js
createVNode(_components.ul, { children: [
    createVNode(Fragment$1, { "set:html": "..." }),
    createVNode("8f:0101", { label: "Other distributions (manual tarball)" }),
    "\n"
] }),
```

`"8f:0101"` is `"328f:0101"` (an inline code span in the page's intro paragraph) with its first two characters cut off: the source slice assigned to the tag name starts two characters into unrelated text.

The same failure reproduces WITHOUT Starlight (plain Astro + `@astrojs/mdx` only, page moved to `src/pages/`, import line removed):

```text
11 │     const { TabItem, TabItemlabelNixOS modulenix# flake, Tabs } = _components;
  Location:
    /tmp/starlight-mdx-repro/src/pages/tabs.mdx:11:39
```

## Actual behaviour

The MDX compiler emits invalid JavaScript (bogus destructured identifier) or a module that calls `createVNode` with a string element name sliced from unrelated page text; the build then fails with a PARSE_ERROR or a prerender `Invalid element name` error whose reported source line points at an innocent paragraph of the page, not at the indented tag that caused it.

## Expected behaviour

Either the page compiles (MDX permits indented JSX flow children the way it permits them at column 0), or the build fails with an error that points at the indented `<TabItem>` line and names a real tag.

## Hypothesis (mine, not verified in the compiler source)

The parser mishandles a JSX flow opener indented inside or right after Markdown container content (the list that closes the tab region): a two-character slice offset shifts, the tag node's name gets taken from a wrong source range, and that range drifts across neighboring constructs (attribute value, fence info string, inline code). The fused identifier in the compile-stage failure (`TabItem` + `label` + `NixOS module` + `nix` + `# flake`) and the 2-character-shortened `328f:0101` to `8f:0101` both look like the same off-by-two slicing.

## Where it lives (what I could and could not pin)

Verified call chain in the installed packages:

1. `@astrojs/mdx@8.1.2` `dist/vite-plugin-mdx.js` lines 33-75: the Vite `transform` for `.mdx` calls `mdxRenderer.process(...)` and wraps failures as `MDXError`; lines 80-84 map processor name `satteri` to the package `@astrojs/markdown-satteri`.
2. `@astrojs/markdown-satteri@0.4.6` `dist/mdx/create-processor.js`: line 5 imports `mdxToJs` from `satteri`; line 60 calls `mdxToJs(content, {...})` with the page text. This is the entry point that mis-compiles.
3. `satteri@0.10.5` `dist/compile.js` line 374 (`export function mdxToJs`) delegates to `mdxToJsFast`, the native napi binding (package.json optionalDependencies: `@bruits/satteri-linux-x64-gnu 0.10.5`, repository `github.com/bruits/satteri`).

The actual MDX parsing and JS emission run inside that native binary, so the exact mis-slicing function cannot be cited from `node_modules` sources; the JS layer only shuttles source and operations across the napi boundary.

Ruled out by experiment, not by reading: Starlight 0.42.10 and all of its remark/rehype/directive plugins (the PARSE_ERROR reproduces with the `mdx()` integration alone, no Starlight); Expressive Code and asides (the minimal page has neither); `@mdx-js/mdx` and micromark (not in this dependency tree). `@astrojs/mdx`'s own JavaScript is only forwarding and error wrapping.

## Filing checklist for the owner

1. Target repository: `withastro/astro`. Reasoning: the two packages in the failing path are Astro-scoped (`@astrojs/mdx`, `@astrojs/markdown-satteri`), the failure reproduces without Starlight, and Astro is the integrator that can route the fix to the compiler upstream (`bruits/satteri`, named in the satteri package.json repository field). Do NOT file against `mdx-js/mdx`: that package is not in this toolchain.
2. Re-verify on the newest versions before filing: `astro` latest 7.x, `@astrojs/mdx` latest 8.x (8.2.1 exists upstream), `@astrojs/markdown-satteri` 0.4.x/0.5.x (0.5.1 already appears in our lockfile as a transitive candidate), `satteri` 0.10.x/0.11.x (0.11.7 is already in our `.pnpm` store via another path). Rebuild the two pages above; if the indented variant builds, record the fixing version in TODO #375 and close it instead of filing.
3. Command that reproduces (after the scratch setup above): `nix shell nixpkgs#nodejs -c node_modules/.bin/astro build` on the indented `tabs.mdx`, then the `sed` flip and a second build for the passing control.
4. Attach both error outputs (PARSE_ERROR with the fused identifier and misleading location; prerender `Invalid element name: "8f:0101"` with the `createVNode` chunk line) and the compiled-chunk excerpt; they make the mis-attribution visible without any debugger.
