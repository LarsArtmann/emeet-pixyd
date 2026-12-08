# Pareto Plan: Website funnel, proof and docs (from the 2026-12-05 audit)

**Created:** 2026-12-06 05:36 CET
**Sources:** live-site audit of 2026-12-05 (every landing component, all 20 docs pages, built `dist`, captures at 1440 px and 390 px in dark and light, live response headers); `TODO_LIST.md` (conflict check: #129 and #219 stay blocked on hardware, #205 is DONE and is refined here, #217 is not planned); `ROADMAP.md` "Web presence" rows (all absorbed, see errata); previous plan `docs/planning/2026-12-04_18-05_pareto-library-adoption-follow-up-plan.md` (format, no task overlap).
**Consumer commit at planning time:** `427272a`
**Principle:** close the leaks before decorating. A visitor with a PIXY on Linux must land, understand in ten seconds, install on their distro, and trust the binary. Every website change ends with the proof battery (`pnpm audit` to 0, `pnpm install --frozen-lockfile`, `tsc -p . --noEmit`, `pnpm run build`, `html-validate dist`) before it is called done. `website/**` pushes to master deploy automatically, so one medium task is one logical change, saved complete.

## The question: what delivers the result?

The audit found four kinds of problem: the site teaches a command the tarball does not ship and stops the non-Nix install before device permissions (leaks), it never shows the product tracking or blocking anything (no demo), it states claims a buyer cannot check and one claim that is no longer true (trust), and nothing in CI would have caught eight documentation defects that were fixed on sight (drift). The result is measured by: the hero command works for a tarball user, the install page has a path for every distro, the page shows tracking and the shutter, the trust claims are verifiable from the repo, and the defect class fails the build.

### 1% that delivers 51% (about 25 of 1,830 minutes)

| Fine tasks | What | Why it carries the result |
| --- | --- | --- |
| F1.1 | `hero-code.ts`: `emeet-pixy` becomes `emeet-pixyd` (six lines) | The hero's "Download for Linux (amd64)" button leads to a shell where every command on the page fails with "command not found": `emeet-pixy` exists only as the Nix package's symlink (`package.nix:26`), release tarballs ship `emeet-pixyd` only (`.goreleaser.yaml:13`). |
| F2.1, F2.2 | `firebase.json`: `trailingSlash: true`; `immutable` only for `_astro/**` and `*.woff2` | Every internal link, the sitemap, canonical and OG URLs use `/path/` and live-verified 301s to the slash-less form: one redirect per docs navigation. Unhashed `public/` files (`js/*.js`, screenshots, `demo.mp4`, `og/*.png`) are cached immutable for a year, so the #129 screenshot retake and any script edit would never reach returning visitors. |

### 4% that delivers 64% (about 85 minutes cumulative)

| Fine tasks | Added value |
| --- | --- |
| F1.2 to F1.5 | "One option to enable." becomes true copy: `hardware.emeet-pixy.user` has no default (`modules/nixos.nix`), so the landing CTA and README now say what the module needs. |
| F2.3 to F2.6 | The smoke test asserts the new URL shape and cache headers, the deploy runbook gets its rollback section (ROADMAP row; `FIREBASE_DEPLOY_SETUP.md` has rotation but no rollback steps), and the AGENTS.md trap bullet is rewritten to the new rules. |

### 20% that delivers 80% (about 380 minutes cumulative)

| Medium tasks | Added value |
| --- | --- |
| M3 | "Other distributions": udev rules and a systemd user unit derived from `modules/nixos.nix:94-150`, with reload, upgrade, uninstall and a Home Manager statement. Today the tarball path ends at `./emeet-pixyd` and the device permission fix is buried in Troubleshooting, while the Download button targets exactly these users. |
| M4 | The newsletter popup is CSP-blocked (`Newsletter.astro:24` inline `onsubmit`, the CSP carries script hashes only): every visitor gets a console violation. The landing theme lives in `localStorage.theme`, the docs theme in Starlight's `starlight-theme`, so the choice resets on every hop. |
| M5 | `--color-amber` is not overridden in `:root.light`, so hero commands and step badges 3 and 4 are pale yellow on white; muted text on dark is about 4.1:1, below WCAG AA. |
| M6 | The compatibility table's Status column is clipped at the right edge on a 1440 px desktop, and the README copy carries the same shape. |
| M7 | `README.md:66` says "no network calls" while the default-on update check calls GitHub daily; no "not affiliated with EMEET" disclaimer exists anywhere; the footer cannot show when the site was built. |

### The other 80%

| Medium tasks | What they add |
| --- | --- |
| M8, M9, M10 | Screen-reader text, touch-visible Copy button, no-JS visibility; arch-aware download button with version and size; link, table and docs-vs-code guards in website CI. |
| M11 to M14 | The hero becomes the demo (lens tracks the pointer, shutter closes on the Privacy step), a typed terminal with install tabs, three feature rows, a timeline, one entrance sequence, template tells and dead code removed. |
| M15, M16 | Screenshots stop showing an offline camera; the demo video gains tracking, shutter, Waybar and terminal scenes with captions. |
| M17 | FAQ with verified answers, requirements line, comparison against real alternatives, the reverse-engineering block, who-is-this-for lists, `why-this-exists.mdx`. |
| M18, M19 | Docs "Start here" landing, install tabs, three guide groups, Troubleshooting moved, callouts; mobile layout under 7,500 CSS px. |
| M20 to M26 | OG cards, docs logo, 404; HTTP API and Security pages; debug bundle, camera checker, feedback; changelog and device tables single-sourced; SEO, RSS, `llms.txt`; Lighthouse and axe gates; docs media and manifest. |
| M27 | TODO rows, living docs, full battery, capture matrix, post-deploy smoke, status report. |

## What the audit found (remaining defects and their evidence)

| # | Finding | Evidence |
| --- | --- | --- |
| D1 | Hero commands use `emeet-pixy`; tarballs ship `emeet-pixyd` only | `website/src/data/hero-code.ts:18,25-29`; `package.nix:26`; `.goreleaser.yaml:13` |
| D2 | `/getting-started/installation/` answers 301 to the slash-less URL | live check 2026-12-05; `website/firebase.json` `trailingSlash: false`; sitemap lists slash URLs |
| D3 | `/favicon.svg` answers `immutable, max-age=31536000`; the same glob covers every unhashed `public/` file | live header check 2026-12-05; `website/firebase.json` cache block |
| D4 | Newsletter popup never opens; CSP violation in the console | `website/src/components/Newsletter.astro:24`; `website/scripts/fix-csp.mjs` hashes script bodies only |
| D5 | Landing theme and docs theme use different storage keys | `website/public/js/theme-init.js`, `header.js`; Starlight `starlight-theme` |
| D6 | Light mode: amber tokens unchanged; dark muted text about 4.1:1 | `website/src/styles/global.css` `:root.light` block; light capture 2026-12-05 |
| D7 | Comparison cells hold only `aria-hidden` SVGs; Copy button `opacity-0` until hover; `[data-animate]` sections `opacity: 0` without JS | `ComparisonSection.astro:30-34`; `HeroSection.astro:100`; `global.css` `[data-animate]` rule |
| D8 | Compatibility table Status column clipped on desktop | live capture 1440 px, 2026-12-05 |
| D9 | Mobile landing is 10,418 CSS px tall; hero terminal clips its comments | live capture 390 px, 2026-12-05 |
| D10 | "See it in action" shows two OFFLINE screenshots of different heights and says so | `ShowcaseSection.astro:15` |
| D11 | OG card: project name on black, purple side strip, about 40% empty; two routes build the doc images twice (`/og` 788 KB, `/open-graph` 692 KB) | `dist/og/home.png`; `website/src/pages/og/[...slug].ts`, `open-graph/[...route].ts` |
| D12 | Demo video is four text cards; poster repeats the H1 | `website/emeet-pixy-demo/snapshots/contact-sheet.jpg` |
| D13 | Landing palette and chrome are the stock kit (violet-500 on stone, card grid, ALL-CAPS mono eyebrows, arrows, traffic lights, pulsing badge, per-section fade) | `global.css` tokens; `SectionHeader.astro`, `FeatureGrid.astro`, `HeroSection.astro`, `animations.js` |
| D14 | Dead weight: `comparisons`, `global.out.css` (1,726 lines), `webui-full.png`, `demo-poster.png`, unused `CardGrid` import, `ClientRouter` on a one-page site | grep, 0 references each |
| D15 | No FAQ, no requirements line, no disclaimer; comparison is Manual and "Browser extension" (7 of 8 rows no, no, yes) | `website/src/data/sections.ts`; grep for "affiliat" returns nothing in README and `website/src` |
| D16 | Docs: no docs landing, Quick Start after the device matrix, Troubleshooting under Community, flat ten-item Guides, zero images in 20 pages, 4 pages with callouts | `astro.config.mjs:70-111`; grep over `website/src/content/docs` |
| D17 | API facts spread over four pages; no Security page; Troubleshooting has no debug bundle | `architecture/overview.mdx`, `quickshell.mdx`, `metrics.mdx`, `presets.mdx`, `troubleshooting.mdx` |
| D18 | Meta description about 250 characters; no RSS; no `llms.txt`; manifest has one SVG icon | `website/src/data/config.ts`; `dist` listing; `public/manifest.json` |
| D19 | Pre-deploy grep is hardcoded to `v0.5.0 (2026-10-31)` | `.github/workflows/website.yml:146` |
| D20 | No analytics, no Lighthouse or axe gate | `.github/workflows/website.yml` |

## Guard rails (no verschlimmbessern)

- The proof battery runs before any website task is called done: `pnpm audit` (0), `pnpm install --frozen-lockfile`, `pnpm exec tsc -p . --noEmit`, `pnpm run build`, `pnpm exec html-validate dist`.
- No inline event handlers (`on*=` attributes): the CSP is hash-based for script bodies only (`scripts/fix-csp.mjs`); the newsletter popup is the known casualty. New JS goes into `public/js/*.js` (after F2.2) or a bundled Astro `<script>`.
- Until M2 is deployed, no file under `public/` is replaced under its existing name: the live CDN caches it for a year.
- `trailingSlash` changes in `firebase.json` only. Astro's `trailingSlash` and `build.format` stay untouched in the same commit; the live site is checked after deploy (`/getting-started/installation/` 200, slash-less 301).
- `TestDeviceRegistry_DocsListEveryModel` and the udev pins require every model name verbatim in `README.md` and `supported-devices.mdx`; run `GOWORK=off go test -run TestDeviceRegistry .` after touching either table (file-list form when another session has the package mid-edit).
- Device tables are generated from the Go registry (M23), never hand-padded. The registry stays the single source of truth.
- A new dependency (`@astrojs/rss`, `@axe-core/cli`, the Lighthouse action) lands with its lockfile entry, its `pnpm-workspace.yaml` `minimumReleaseAgeExclude` entry, `dprint fmt` on that file, and a SHA or version pin.
- Daemon code and `go.mod` templ are out of scope. The tarball `emeet-pixy` symlink and a module default for `user` are owner gates (G2); the defaults are website-side fixes.
- The deploy job's pre-deploy grep is updated in the same commit as any change to `/changelog/` until M23 derives it.
- `demo.mp4` is never re-rendered without updating the `VideoObject` JSON-LD (`LandingLayout.astro`) in the same commit.
- Every number on the landing page is taken from the repo or the release API, never from memory.
- `docs/planning/` and `docs/status/` are point-in-time: annotate, never rewrite.

## Decision gates

| Gate | Before | Question | Default if unanswered | Unblock |
| --- | --- | --- | --- | --- |
| G0 | M11, M14, M20 | Hero direction: an SVG lens that tracks the pointer and a shutter that closes on the Privacy step; accent may leave `#8b5cf6`; eyebrows become sentence case | Build the lens demo after the two-pass design review; reduced motion and touch keep a static composition; accent stays `#8b5cf6` | Owner approves or names another direction |
| G1 | M3 | Testing the other-distributions path needs a non-NixOS machine or VM | Docs derived from the NixOS module and labeled so; unit text checked with `systemd-analyze --user verify` | A successful report from Arch, Fedora or Ubuntu |
| G2 | M1 | Should `hardware.emeet-pixy.user` get a default so "one option" becomes true? | Stays required; copy is corrected | Owner decides on a module default (daemon task) |
| G3 | M16, #129 | Real-camera footage and online screenshots need the PIXY attached (bundles with #166) | HyperFrames refresh and interim crops now; footage is swapped in after the hardware session | Hardware session happens |
| G4 | M17 | Naming EMEET STUDIO and `v4l2-ctl` on the landing page; the public "relates to EMEET STUDIO" page (ROADMAP row) | Only facts already public in the README; no public page | Owner's call |
| G5 | M24 | `@astrojs/rss` dependency for the release feed | Added behind the lockfile ritual | Owner rejects the dependency |
| G6 | M25 | Analytics | None; `data-cta` attributes only, GitHub and Firebase usage data are the signals | Owner picks a cookieless tool |
| G7 | M22 | Two static client scripts (camera checker, feedback) and `readingTime` | Added, no network, CSP-safe | Owner rejects |
| G8 | none | Formatter for `.mdx` and `.mjs` (ROADMAP row) | Nothing changes; markdown stays ungated | Owner picks dprint or prettier |
| G9 | every task | Local gates | Website battery green; Go pins green when Go files or pinned docs changed | Automated |

## Execution graph

```mermaid
flowchart TD
    M1[M1 hero command name and CTA honesty] --> M9[M9 download button arch and proof]
    M1 --> M10[M10 drift guards in CI]
    M2[M2 hosting fixes slash and cache] --> M4[M4 landing JS newsletter and theme]
    M2 --> M11[M11 hero lens and shutter demo]
    M2 --> M15[M15 showcase crops]
    M2 --> M16[M16 demo video refresh]
    M3[M3 other-distributions install path] --> M18[M18 docs information architecture]
    M4 --> M8[M8 accessibility pass]
    M5[M5 light mode and contrast] --> M11
    M6[M6 supported-devices tables] --> M10
    M6 --> M22[M22 support tooling]
    M6 --> M23[M23 single-sourcing]
    M7[M7 trust block] --> M27[M27 living docs and close-out]
    M8 --> M25[M25 measurement and quality gates]
    M9 --> M25
    M10 --> M25
    G0{G0 hero direction} --> M11
    M11 --> M12[M12 typed terminal and CTA hierarchy]
    M11 --> M13[M13 anatomy pass]
    M12 --> M13
    M13 --> M14[M14 motion and template tells]
    M13 --> M19[M19 mobile pass]
    M14 --> M19
    M14 --> M20[M20 brand surfaces]
    G3{G3 hardware session} --> M16
    G4{G4 competitor naming} --> M17[M17 FAQ comparison and story]
    M17 --> M24[M24 SEO and feeds]
    M18 --> M22
    M18 --> M23
    M18 --> M26[M26 docs media and manifest]
    M15 --> M26
    M20 --> M24
    G5{G5 RSS dependency} --> M24
    M19 --> M25
    G6{G6 analytics} --> M25
    M21[M21 API and Security pages] --> M27
    G7{G7 client scripts} --> M22
    M22 --> M27
    M23 --> M27
    M24 --> M27
    M25 --> M27
    M26 --> M27
    M27 --> G9{G9 all gates green}
    G9 -->|revert the failing task| M27
```

## Comprehensive plan (medium granularity, 27 tasks, 1,830 minutes)

Sorted by importance, then impact over effort. Customer value: what a visitor or a user of the daemon notices. Effort in minutes. Tier: cumulative share of the total minutes that carries the share of the result.

| # | Task | Tier | Impact | Effort | Customer value | Depends on |
| --- | --- | --- | --- | --- | --- | --- |
| M1 | Hero and CTA honesty: `emeet-pixy` becomes `emeet-pixyd` in the hero terminal; "One option to enable" replaced by copy that matches the module (`user` required) | 1% + 4% | HIGH | 40 | the first command a tarball user types works | nothing (G2) |
| M2 | Hosting fixes: `trailingSlash: true`; `immutable` only for `_astro/**` and `*.woff2`; smoke test asserts both; rollback section in the deploy runbook | 1% + 4% | HIGH | 45 | no redirect per click; edits and the #129 retake reach returning visitors | nothing |
| M3 | Other-distributions install path: udev rules and a systemd user unit derived from the module, reload, verify, upgrade, uninstall, Home Manager statement | 20% | HIGH | 75 | Arch, Fedora and Ubuntu users get past device permissions | nothing (G1) |
| M4 | Landing JS: newsletter popup as an external CSP-safe script; one theme key shared with Starlight; `X-XSS-Protection` dropped | 20% | MED | 60 | no CSP console error; theme choice survives landing to docs | M2 |
| M5 | Light mode and contrast: `--color-amber` override in `:root.light`; muted text at 4.5:1 or better on dark; Starlight gray-3 follows | 20% | MED | 40 | hero commands and step badges legible in light mode | nothing |
| M6 | Supported-devices tables: controlled and recognized tables, Status first, enumeration IDs collapsed; README table in the same shape | 20% | HIGH | 60 | "is my camera supported?" answered without horizontal scroll | nothing |
| M7 | Trust block: README "no network calls" corrected; not-affiliated disclaimer; footer link set; build line; four trust chips under the hero CTAs | 20% | MED | 60 | a buyer can check what the binary is and does | nothing |
| M8 | Accessibility pass: screen-reader text in comparison cells; Copy button visible on touch and focus with live feedback; sections visible without JS; mobile menu Escape and outside click | 80% | MED | 60 | works for keyboard, touch, screen readers and crawlers | M4 |
| M9 | Download button: amd64/arm64 detection; version, size and stars from a release file refreshed in CI; checksum and cosign verify link | 80% | MED | 60 | the right tarball on the first try, with proof | M1 |
| M10 | Drift guards: link check over `dist`, markdown table check, command-name check, and a Go test pinning docs to `go.mod` and `commands.go`, wired into website CI | 80% | MED | 75 | today's defect class fails the build next time | M1, M6 |
| M11 | Hero demo: SVG lens and reticle track the pointer; shutter closes when the Privacy step scrolls in; two-pass design review, reduced-motion and touch fallbacks | 80% | HIGH | 90 | the page shows what the product does | M2, M5 (G0) |
| M12 | Typed terminal with Nix and tarball tabs replacing the static block; hero CTA hierarchy (Download primary, camera check secondary, GitHub quiet) | 80% | MED | 65 | one obvious next step | M11 |
| M13 | Anatomy pass: header anchors and compact download; features in three rows; use cases cut; how-it-works timeline; Why section left-aligned; bottom CTA per install path | 80% | MED | 85 | the page reads as an argument | M11 |
| M14 | Motion and template tells: one hero entrance instead of per-section fades; eyebrows, arrows, traffic lights, pulsing badge and hover lifts removed; one radius and shadow; dead code deleted | 80% | MED | 75 | a quieter, distinct page with less code | M13 |
| M15 | Showcase interim without hardware: offline caption removed; three control crops with numbered callouts; equal heights; WebP and AVIF; dead assets deleted | 80% | MED | 60 | screenshots stop showing a dead camera | M2 |
| M16 | Demo video refresh in HyperFrames: tracking, shutter, Waybar and terminal scenes; product poster; captions and chapters; JSON-LD updated | 80% | MED | 85 | 25 seconds that show the promise | M2 (G3) |
| M17 | FAQ, requirements, comparison and story: eight verified answers; requirements line; EMEET STUDIO and manual `v4l2-ctl` as alternatives; reverse-engineering block; who-is-this-for lists; `why-this-exists.mdx` | 80% | HIGH | 85 | objections answered on the page | nothing (G4) |
| M18 | Docs information architecture: "Start here" landing with path cards; installation tabs; sidebar reordered into three guide groups; Troubleshooting moved; upgrade and uninstall; callout pass | 80% | MED | 70 | a first-time user finds their path in one click | M3 |
| M19 | Mobile pass: two-column feature tiles, vertical timeline, stacked comparison rows, hero stacking; height under 7,500 CSS px (baseline 10,418) | 80% | MED | 60 | readable on a phone | M13, M14 |
| M20 | Brand surfaces: redesigned OG cards from one route with the site font and a truncation check; docs logo; custom 404 | 80% | LOW | 60 | shared links look like the site; the 404 helps | M14 |
| M21 | Reference pages: HTTP API reference (`/api/status`, `/api/health`, `/metrics`, error strings) and a Security page; scattered tables replaced by links | 80% | MED | 85 | integrators and cautious users get one place | nothing |
| M22 | Support tooling: debug bundle and prefilled issue in Troubleshooting; five-layer health model in Monitoring; camera checker on Supported Devices; per-page feedback and reading time | 80% | MED | 65 | problems get reported with the right data | M6, M18 (G7) |
| M23 | Single-sourcing: changelog page renders `CHANGELOG.md`; device tables generated from the Go registry between markers with a drift test; deploy grep derived from the newest heading | 80% | MED | 75 | no more hand-copied drift | M6, M18 |
| M24 | SEO and feeds: description under 160 characters; richer JSON-LD (`softwareVersion`, `sameAs`, breadcrumbs); RSS; `llms.txt`; watch-releases link | 80% | LOW | 75 | found and cited correctly | M17, M20 (G5) |
| M25 | Measurement and quality gates: `data-cta` attributes; Lighthouse CI and axe on `dist` with budgets in `website.yml` | 80% | MED | 60 | regressions fail the build; the funnel becomes measurable | M8, M9, M10, M19 (G6) |
| M26 | Docs media and manifest: screenshots in quick-start, web-ui and waybar; D2 diagrams embedded as SVG; QML collapsed; internal trivia moved; real manifest and icons | 80% | LOW | 75 | docs stop being walls of text | M15, M18 |
| M27 | Living docs and close-out: TODO rows, FEATURES, ROADMAP, CHANGELOG, AGENTS; full battery; capture matrix; post-deploy smoke; status report | 80% | MED | 85 | the repo says what is true | everything |

Minutes by tier: 1% + 4% = 85 (M1, M2); 20% = 295 more (M3 to M7, cumulative 380 of 1,830); the other 80% = 1,450 (M8 to M27).

## Detailed breakdown (fine granularity, 184 tasks, each at most 12 minutes)

Sorted by medium task, then in execution order. Every medium task ends with its proof battery run unless the last row says otherwise. The 184 tasks exceed the 150-task guide of the skill because every task is capped at 12 minutes and all 1,830 minutes are covered.

| Fine | Medium | Task | Min |
| --- | --- | --- | --- |
| F1.1 | M1 | `website/src/data/hero-code.ts`: replace `emeet-pixy ` with `emeet-pixyd ` in the six command lines (the Copy payload is derived from the same lines) | 10 |
| F1.2 | M1 | `CTASection.astro`: "One option to enable." becomes "Two lines in your flake."; the subtitle names `enable` and `user` | 10 |
| F1.3 | M1 | `README.md` NixOS quick start and the `AGENTS.md` NixOS bullet: `user` is required when the module is enabled | 8 |
| F1.4 | M1 | Proof battery; `grep -c 'emeet-pixy ' website/dist/index.html` prints 0 | 8 |
| F1.5 | M1 | CHANGELOG `[Unreleased]` line | 4 |
| F2.1 | M2 | `website/firebase.json`: `"trailingSlash": true` | 5 |
| F2.2 | M2 | Replace the file-extension cache glob: `immutable` only for `**/_astro/**` and `**/*.woff2`; everything else keeps `must-revalidate`; comment states the reason | 10 |
| F2.3 | M2 | List `dist/pagefind` file names; include the directory only if every file name is content-hashed (default: leave it out) | 8 |
| F2.4 | M2 | `website.yml` smoke test: `/getting-started/installation/` 200, slash-less 301, one `_astro/*` asset carries `immutable`, `/js/header.js` does not | 12 |
| F2.5 | M2 | `FIREBASE_DEPLOY_SETUP.md`: rollback section (list hosting releases, redeploy the previous release), commands checked against the CLI help | 5 |
| F2.6 | M2 | `AGENTS.md` "Hosting-cache and URL-shape traps" bullet rewritten to the new rules; CHANGELOG line | 5 |
| F3.1 | M3 | Read `modules/nixos.nix:94-150`: the two udev rules, the unit's `after`, `wants`, `partOf`, `wantedBy`, env vars, `Type`, `Restart`, `WatchdogSec`, hardening options | 12 |
| F3.2 | M3 | `installation.mdx`: new "Other distributions" section, steps 1 and 2 (install to `~/.local/bin`, runtime tools table) | 12 |
| F3.3 | M3 | Step 3: `/etc/udev/rules.d/70-emeet-pixy.rules` with the two rules verbatim, `udevadm control --reload-rules && udevadm trigger`, replug | 12 |
| F3.4 | M3 | Step 4: `~/.config/systemd/user/emeet-pixyd.service`; confirm `EMEET_PIXYD_STATE_DIR=%t/emeet-pixyd` covers the socket and `state.json` so no root-owned `/run` path is needed | 12 |
| F3.5 | M3 | Step 5: `systemctl --user daemon-reload`, `enable --now emeet-pixyd.service`, `systemctl --user status`, `emeet-pixyd status` | 8 |
| F3.6 | M3 | "Upgrade" and "Uninstall" per path; "Home Manager" note (the flake exports `nixosModules.default` and an overlay only) | 8 |
| F3.7 | M3 | `systemd-analyze --user verify` on the unit text; proof battery; section labeled "derived from the NixOS module" (G1); CHANGELOG line | 11 |
| F4.1 | M4 | `Newsletter.astro`: remove the inline `onsubmit`; keep `target="popupwindow"`; add an id | 8 |
| F4.2 | M4 | New `website/public/js/newsletter.js`: `submit` listener opens the popup window with the same features | 10 |
| F4.3 | M4 | Load it with `<script is:inline src="/js/newsletter.js">` (valid after F2.2) | 5 |
| F4.4 | M4 | `theme-init.js` and `header.js`: read and write Starlight's `starlight-theme` key (`light`, `dark`, `auto` follows the system); drop the `theme` key; keep the `html.light` class | 12 |
| F4.5 | M4 | Check how Starlight's `starlight-theme-select` treats `auto`; keep or drop the landing's `prefers-color-scheme` listener to match | 8 |
| F4.6 | M4 | Headless Chromium pass: zero CSP console errors on `/`; theme choice survives landing to docs to landing; proof battery | 12 |
| F4.7 | M4 | `firebase.json`: drop `X-XSS-Protection`; CHANGELOG line | 5 |
| F5.1 | M5 | `global.css` `:root.light`: add `--color-amber` in the amber-700 range; check `--color-code-comment` on white | 8 |
| F5.2 | M5 | Dark `--color-text-muted` to a value of 4.5:1 or better on the card background (candidate `#837d78`); computed, not eyeballed | 10 |
| F5.3 | M5 | `starlight.css` `--sl-color-gray-3` follows the new value; check sidebar, inline code and "Last updated" text | 6 |
| F5.4 | M5 | Capture light and dark at 1440 and 390; read the hero commands and step badges 3 and 4; contrast-check every text and background token pair | 12 |
| F5.5 | M5 | CHANGELOG line | 4 |
| F6.1 | M6 | `supported-devices.mdx`: split the matrix into "PIXY family (controlled)" and "Recognized, not controlled"; Status first | 12 |
| F6.2 | M6 | Collapse enumeration IDs under the model name (second line in the cell); one shared sentence replaces the repeated "fixed UVC camera" | 12 |
| F6.3 | M6 | Keep "Other EMEET devices", "Check your device" and "Unlisted PIXY variant?" as they are | 8 |
| F6.4 | M6 | `GOWORK=off go test -run TestDeviceRegistry .` (file-list form if another session has the package mid-edit) | 5 |
| F6.5 | M6 | Capture at 1440 and 390: no horizontal scroll, Status fully readable | 11 |
| F6.6 | M6 | `README.md` device table: the same two tables and column order (one shape for the M23 generator); registry test again | 12 |
| F7.1 | M7 | `README.md:66`: "no network calls" becomes the accurate sentence (no telemetry; one daily GitHub release check by default; `updateCheck = false` or `EMEET_PIXYD_UPDATE_CHECK=off` stays offline) | 8 |
| F7.2 | M7 | `Footer.astro`: disclaimer line (independent project; not affiliated with, endorsed by, or sponsored by EMEET; trademarks belong to their owner) | 8 |
| F7.3 | M7 | `Footer.astro`: link set (Install, Supported devices, Troubleshooting, Changelog, Report a problem) | 10 |
| F7.4 | M7 | Build line in the footer (date and short SHA through `vite.define` in `astro.config.mjs`) | 12 |
| F7.5 | M7 | `TrustStrip.astro`: four chips under the hero CTAs (loopback-only, no telemetry, signed releases, no root) | 12 |
| F7.6 | M7 | Verify each chip against code (`internal/pixy` default web address, `update.go`, `.goreleaser.yaml`, no root calls); proof battery; CHANGELOG line | 10 |
| F8.1 | M8 | `ComparisonSection.astro`: visually hidden Yes, No and Partial beside each glyph; `scope="col"` on header cells | 10 |
| F8.2 | M8 | `HeroSection.astro` and `copy-code.js`: Copy button visible on `:focus-visible` and under `(hover: none)`; "Copied" announced through `aria-live` | 12 |
| F8.3 | M8 | `global.css` and `animations.js`: the hidden state becomes a class the script adds, so no-JS visitors and crawlers see every section | 12 |
| F8.4 | M8 | `header.js`: Escape and outside click close the mobile menu; focus returns to the toggle | 10 |
| F8.5 | M8 | Comparison wrapper: `tabindex="0"`, `role="region"`, accessible name on the scroll area | 6 |
| F8.6 | M8 | Keyboard-only walk of the landing page at 1440 and 390; proof battery; CHANGELOG line | 10 |
| F9.1 | M9 | `website/src/data/release.json` and `website/scripts/release-info.mjs`: tag, date, tarball sizes and stars from the GitHub API; committed fallback values | 12 |
| F9.2 | M9 | `website.yml`: run the script before `pnpm run build` (CI token, no rate limit) | 8 |
| F9.3 | M9 | `HeroSection.astro`: `navigator.userAgentData.getHighEntropyValues` with a UA fallback picks amd64 or arm64; href and label follow; `<noscript>` keeps amd64 | 12 |
| F9.4 | M9 | Button subline "vX and N MB" and the star count read from `release.json`; the live fetch leaves `HeroSection.astro` | 10 |
| F9.5 | M9 | "Verify (sha256 and cosign)" link beside the button, pointing at the installation page anchor | 8 |
| F9.6 | M9 | Proof battery; capture; CHANGELOG line | 10 |
| F10.1 | M10 | `website/scripts/check-drift.mjs`: every `href` and `src` starting with `/` in `dist/**/*.html` must resolve to a dist file; lists the broken ones | 12 |
| F10.2 | M10 | Same script, tables: exactly one separator row, directly under the header row, in `src/content/**/*.mdx` and `README.md` | 12 |
| F10.3 | M10 | Same script, commands: every `emeet-pixyd <word>` in the docs is a `cmd*` constant in `commands.go` | 12 |
| F10.4 | M10 | Go test `website_docs_drift_test.go`: the Go version in `installation.mdx` contains the `go.mod` directive; every `cmd*` constant appears in `cli-reference.mdx` | 12 |
| F10.5 | M10 | `package.json` script `"check:drift"`; `website.yml` build job step after html-validate | 7 |
| F10.6 | M10 | Run both on the current tree; fix what they find | 12 |
| F10.7 | M10 | `AGENTS.md` website battery names the two guards; CHANGELOG line | 8 |
| F11.1 | M11 | Design plan (tokens, composition, motion, reduced-motion and touch fallback) reviewed against the brief; outcome recorded under Rulings (G0) | 12 |
| F11.2 | M11 | `HeroLens.astro`: SVG lens (iris ring and PTZ-radar reticle) and shutter blades, server-rendered in the open state | 12 |
| F11.3 | M11 | Closed and open shutter states as CSS classes; `prefers-reduced-motion` keeps the static open lens | 10 |
| F11.4 | M11 | `public/js/hero-lens.js`: pointer tracking with `requestAnimationFrame` and easing; pan and tilt labels move within plus or minus 150 and 90 degrees; no-op on touch | 12 |
| F11.5 | M11 | `IntersectionObserver` on the Privacy step: the shutter closes in view and opens out of view | 12 |
| F11.6 | M11 | Hero layout: two columns from `lg` (text left, lens right), stacked below; H1, subhead and CTAs unchanged | 12 |
| F11.7 | M11 | Capture dark and light at 1440 and 390 and with reduced motion; keyboard focus unaffected | 12 |
| F11.8 | M11 | CHANGELOG line; `AGENTS.md` website notes list the new script | 8 |
| F12.1 | M12 | `hero-code.ts` becomes `hero-tabs.ts`: two tabs (Nix flake, tarball) sharing the token model; copy payloads are the real commands | 12 |
| F12.2 | M12 | `TerminalCard.astro`: `role="tablist"` buttons and the line renderer | 12 |
| F12.3 | M12 | `public/js/hero-terminal.js`: one typing pass per tab, pauses on hover and focus, off under reduced motion | 12 |
| F12.4 | M12 | Copy button copies the active tab's install command only | 10 |
| F12.5 | M12 | Hero CTA row: Download primary, "See if your camera works" secondary (to Supported devices), GitHub as an icon link; "Get Started" removed | 9 |
| F12.6 | M12 | Proof battery; capture; CHANGELOG line | 10 |
| F13.1 | M13 | `Header.astro`: anchor links (Features, How it works, Compare, FAQ) and a compact Download; `id` and `scroll-mt-24` on the sections | 12 |
| F13.2 | M13 | `features.ts` and `FeatureGrid.astro`: three rows (two lead cards, three secondary, three tertiary) | 12 |
| F13.3 | M13 | `UseCasesSection.astro` and `useCases` deleted; the OBS example moves into the secondary row | 8 |
| F13.4 | M13 | `HowItWorksSection.astro`: one timeline with four nodes and call-start and call-end markers; user-language captions instead of pseudo-code chips | 12 |
| F13.5 | M13 | `WhySection.astro`: left-aligned prose column with one crop image; link to `/architecture/hid-protocol/` | 12 |
| F13.6 | M13 | `CTASection.astro`: closing block with one copyable install per path and the Download button | 12 |
| F13.7 | M13 | Section padding `py-16 md:py-20`; dead min-heights removed | 6 |
| F13.8 | M13 | Full-page capture; proof battery; CHANGELOG line | 11 |
| F14.1 | M14 | `animations.js` and `global.css`: one hero entrance sequence (badge, H1, subhead, CTAs, lens or terminal); sections render visible | 12 |
| F14.2 | M14 | `SectionHeader.astro`: the ALL-CAPS mono eyebrow becomes a sentence-case label or is removed, per G0 | 8 |
| F14.3 | M14 | Arrow icons removed from secondary buttons and links; kept on the primary CTA | 6 |
| F14.4 | M14 | Traffic-light bars removed from the hero terminal and the video frame; the badge loses its pulsing dot | 10 |
| F14.5 | M14 | Cards: one radius token and one shadow token; `hover:-translate-y-0.5` removed from non-interactive cards | 10 |
| F14.6 | M14 | `global.css`: accent per G0 (default stays `#8b5cf6`); token table comment at the top | 8 |
| F14.7 | M14 | Delete `comparisons` and `ComparisonItem`, `src/styles/global.out.css`, the unused `CardGrid` and `Card` import, `ClientRouter` from `LandingLayout.astro` | 12 |
| F14.8 | M14 | Proof battery (prefetch still configured); capture; CHANGELOG line | 9 |
| F15.1 | M15 | `ShowcaseSection.astro`: the "camera offline state shown" caption removed; captions describe controls | 5 |
| F15.2 | M15 | Re-crop `webui-panel.png` into three details (mode cards, audio and presets, PTZ radar) | 12 |
| F15.3 | M15 | Numbered callouts on the details (SVG overlay or caption list) | 12 |
| F15.4 | M15 | Equal-height grid, `width` and `height` on every image, `<picture>` with WebP (AVIF when the encoder is in the devShell) | 12 |
| F15.5 | M15 | Delete `public/screenshots/webui-full.png` and `demo-poster.png` (0 references) | 5 |
| F15.6 | M15 | Video element: `playsinline`, poster `fetchpriority="high"`, `preload="metadata"` kept | 6 |
| F15.7 | M15 | Proof battery; capture; CHANGELOG line; #129 stays blocked for the online retake | 8 |
| F16.1 | M16 | `emeet-pixy-demo/STORYBOARD.md`: scenes for tracking, shutter, the Waybar pill and the terminal; the multi-device honesty line | 12 |
| F16.2 | M16 | `index.html`: tracking and shutter scenes with GSAP from the existing kit | 12 |
| F16.3 | M16 | `index.html`: Waybar and terminal scenes; the repeated hero title card becomes the two-beat "follows you, covers for you" | 12 |
| F16.4 | M16 | Render with the devShell Chromium; encode `demo.webm` (VP9) next to `demo.mp4` | 12 |
| F16.5 | M16 | New poster from a product scene under a new file name (`demo-poster-2.webp`, see F2.2) | 8 |
| F16.6 | M16 | `demo.vtt` captions and `<track kind="captions">`; chapter list with time links under the player | 12 |
| F16.7 | M16 | `LandingLayout.astro` `VideoObject` (`duration`, `uploadDate`, `contentUrl`); `ShowcaseSection.astro` source order webm, mp4 | 8 |
| F16.8 | M16 | README badge text; proof battery; CHANGELOG line | 9 |
| F17.1 | M17 | Verify each answer in code: `/proc` visibility for sandboxed apps (`process.go`), no display-server dependency, no root, HID write surface (`hid.go`), update check (`update.go`) | 12 |
| F17.2 | M17 | `website/src/data/faq.ts` and `FaqSection.astro`: eight `<details>` items | 12 |
| F17.3 | M17 | Requirements line under the hero subhead (Linux, systemd user session, PipeWire, v4l-utils; no macOS or Windows) | 6 |
| F17.4 | M17 | `sections.ts` `comparisonMatrix`: EMEET STUDIO, manual `v4l2-ctl`, emeet-pixyd; rows from the README comparison | 12 |
| F17.5 | M17 | Comparison subtitle: the "not an OBS fork" stance in two sentences, linking `/related-tools/` | 8 |
| F17.6 | M17 | Reverse-engineering block in the Why section (162 commands mapped, 108 byte-identical, config and commit handshake), linking `/architecture/hid-protocol/` | 12 |
| F17.7 | M17 | "Who is this for" and "When NOT to use this" lists beside the FAQ (ROADMAP row) | 8 |
| F17.8 | M17 | `why-this-exists.mdx` (ROADMAP row) mirroring the README "Why" section; sidebar entry | 10 |
| F17.9 | M17 | `FAQPage` JSON-LD matching the visible text; proof battery; CHANGELOG line | 5 |
| F18.1 | M18 | `getting-started/index.mdx` ("Start here"): four cards (NixOS, Other distributions, Is my camera supported?, Quick Start) | 12 |
| F18.2 | M18 | `astro.config.mjs` sidebar: Getting Started is Start here, Installation, Quick Start, Supported Devices, Troubleshooting | 8 |
| F18.3 | M18 | Sidebar: Guides becomes Control (6 pages), Integrations (2), Observability (2) | 12 |
| F18.4 | M18 | `installation.mdx`: Starlight `Tabs` (NixOS, Other distributions); the M3 section becomes the second tab | 12 |
| F18.5 | M18 | Upgrade and Uninstall per tab | 10 |
| F18.6 | M18 | `troubleshooting.mdx`: out of "Community"; "Still stuck?" block with issue and discussion links | 5 |
| F18.7 | M18 | Callout pass (ROADMAP row): `:::note`, `:::tip`, `:::caution` on the 16 pages that have none | 6 |
| F18.8 | M18 | Drift check (F10.1) after the moves; proof battery; page-count floor; CHANGELOG line | 5 |
| F19.1 | M19 | Feature grid under 640 px: two-column tiles (icon, title, one line); lead cards full width | 12 |
| F19.2 | M19 | Timeline vertical below `lg`, markers on the left rail | 10 |
| F19.3 | M19 | Comparison under 768 px: stacked rows (feature name, three labeled cells) instead of horizontal scroll | 12 |
| F19.4 | M19 | Hero under 480 px: lens or terminal after the CTAs; terminal comments hidden | 10 |
| F19.5 | M19 | Section padding and metric row on small screens | 6 |
| F19.6 | M19 | Capture 390 px dark and light; page height under 7,500 CSS px (baseline 10,418); CHANGELOG line | 10 |
| F20.1 | M20 | `open-graph/[...route].ts`: new design (logo mark, hook line, violet band, lens silhouette), `home` added to its pages, Space Grotesk font | 12 |
| F20.2 | M20 | Delete `src/pages/og/[...slug].ts`; `LandingLayout.astro` points at `/open-graph/home.png`; `og:image` width, height and alt; `og:site_name` | 10 |
| F20.3 | M20 | `override/Head.astro`: `twitter:image:alt` on docs pages | 5 |
| F20.4 | M20 | `astro.config.mjs` Starlight `logo` (square SVG mark); check dark and light | 10 |
| F20.5 | M20 | `src/pages/404.astro`: message, search hint, four links | 12 |
| F20.6 | M20 | Render every OG card; truncation check on the longest title (ROADMAP row); proof battery; CHANGELOG line | 11 |
| F21.1 | M21 | Read routes and JSON shapes: `handlers.go` routes, `webStatus` fields, `/api/health` bodies, metric names | 10 |
| F21.2 | M21 | `reference/http-api.mdx`: endpoint table (method, path, loopback-only, no auth) | 10 |
| F21.3 | M21 | Same page: `/api/status` field table and `curl` examples with real response shapes | 12 |
| F21.4 | M21 | Same page: `/api/health` 200 and 503, `/api/events` note, `/metrics`, error strings `[family:code] message` | 12 |
| F21.5 | M21 | Replace the duplicated tables in `quickshell.mdx`, `metrics.mdx`, `presets.mdx`, `overview.mdx` with links | 8 |
| F21.6 | M21 | `security.mdx` part 1: device access, write surface, network behaviour | 12 |
| F21.7 | M21 | `security.mdx` part 2: permissions, sandbox caveats, reverse proxy | 12 |
| F21.8 | M21 | Sidebar group "Reference"; facts review against code; proof battery; CHANGELOG line | 9 |
| F22.1 | M22 | `troubleshooting.mdx`: "Collect a debug bundle" (`journalctl --user -u emeet-pixyd`, `emeet-pixyd device`, debug run, `lsusb` filtered on `328f`, `v4l2-ctl --list-devices`) | 12 |
| F22.2 | M22 | "Report a problem" link with a prefilled issue title and body | 7 |
| F22.3 | M22 | `monitoring.mdx`: five-layer health model section linking the existing D2 diagram (ROADMAP row) | 12 |
| F22.4 | M22 | `supported-devices.mdx` and `public/js/device-check.js`: paste an `lsusb` line, the `328f:XXXX` id is matched against the list the M23 generator emits (hand list pinned by F10.3 until then) | 12 |
| F22.5 | M22 | `PageFeedback.astro` through the Starlight `Footer` override: "Was this helpful?" and "Report a problem on this page" (ROADMAP row) | 12 |
| F22.6 | M22 | `readingTime: true` in the Starlight config; CSP check for the new script; proof battery; CHANGELOG line | 10 |
| F23.1 | M23 | `changelog.mdx`: import `CHANGELOG.md` as markdown under a short intro; drop the top heading of the imported file | 11 |
| F23.2 | M23 | Links inside entries (relative repo paths become GitHub URLs); the drift check passes on `/changelog/` | 12 |
| F23.3 | M23 | `website.yml` deploy job: the hardcoded `grep -q "v0.5.0 (2026-10-31)"` becomes a grep for the newest `## [` heading read from `CHANGELOG.md` | 10 |
| F23.4 | M23 | Go generator (`//go:generate`) writing the device tables for `README.md` and `supported-devices.mdx` between marker comments | 12 |
| F23.5 | M23 | Markers in both files; generator output matches the M6 shape; `TestDeviceRegistry_*` green | 12 |
| F23.6 | M23 | Go test: generated sections are current (fails when the registry changes without regeneration) | 10 |
| F23.7 | M23 | `AGENTS.md` "Adding a product ID touches exactly" bullet names the generator; proof battery; CHANGELOG line | 8 |
| F24.1 | M24 | `config.ts`: description under 160 characters, leading with "EMEET PIXY on Linux" and the honest phrase "no kernel driver needed" | 10 |
| F24.2 | M24 | `LandingLayout.astro`: `softwareVersion` (from `release.json`), `screenshot`, `featureList`, `sameAs` | 12 |
| F24.3 | M24 | `override/Head.astro`: `BreadcrumbList` JSON-LD for docs pages from the sidebar tree | 12 |
| F24.4 | M24 | `pnpm add -D @astrojs/rss`: lockfile, `minimumReleaseAgeExclude` entry, `dprint fmt` on `pnpm-workspace.yaml`, `pnpm audit` to 0 | 12 |
| F24.5 | M24 | `src/pages/release-notes.xml.ts` (RSS over `CHANGELOG.md` versions); `<link rel="alternate">` and a footer link | 12 |
| F24.6 | M24 | `src/pages/llms.txt.ts`: docs index (title, description, URL) | 12 |
| F24.7 | M24 | Footer: RSS and "Watch, Releases only"; proof battery; CHANGELOG line | 5 |
| F25.1 | M25 | `data-cta` attributes on the landing CTAs (download, install-nix, install-tarball, github) | 8 |
| F25.2 | M25 | `lighthouserc.json`: four URLs; budgets performance 90, accessibility 95, best-practices 90, SEO 95 | 12 |
| F25.3 | M25 | `website.yml`: Lighthouse CI action pinned by commit SHA, `staticDistDir: dist` | 10 |
| F25.4 | M25 | `@axe-core/cli` devDependency (lockfile ritual); `axe dist --tags wcag2a,wcag2aa` step | 12 |
| F25.5 | M25 | Run both locally; fix findings inside this plan's scope; TODO rows for the rest | 10 |
| F25.6 | M25 | `AGENTS.md` website battery and CI notes; CHANGELOG line | 8 |
| F26.1 | M26 | `quick-start.mdx` and `web-ui.mdx`: the M15 detail crops with alt text; full panel figure in `web-ui.mdx` | 12 |
| F26.2 | M26 | `waybar.mdx`: a real bar screenshot, or a rendered mock of the JSON pill when no bar capture exists | 12 |
| F26.3 | M26 | `architecture/overview.mdx` and `call-detection.mdx`: existing D2 diagrams rendered to SVG and embedded | 12 |
| F26.4 | M26 | `quickshell.mdx`: long QML inside `<details>`, a short snippet visible | 8 |
| F26.5 | M26 | Internal trivia moved to contributing and architecture pages (Waybar "Performance", metrics "Implementation Details", presets identifiers) | 12 |
| F26.6 | M26 | `manifest.json`: `lang`, `id`, `scope`, `categories`; PNG 192 and 512 plus maskable, generated from `favicon.svg` | 12 |
| F26.7 | M26 | Proof battery; html-validate on `<details>`; CHANGELOG line | 7 |
| F27.1 | M27 | `TODO_LIST.md`: the #220 to #246 rows carry their final status | 12 |
| F27.2 | M27 | `FEATURES.md`, `ROADMAP.md` (absorbed rows dropped), `CHANGELOG.md`, `AGENTS.md` | 12 |
| F27.3 | M27 | Full battery: `pnpm audit`, `pnpm install --frozen-lockfile`, `tsc`, build, html-validate, drift guards | 10 |
| F27.4 | M27 | `GOWORK=off go test -run 'TestDeviceRegistry' .` plus the new docs test | 8 |
| F27.5 | M27 | Capture matrix (1440 and 390, dark and light) compared with the 2026-12-05 baseline | 12 |
| F27.6 | M27 | Post-deploy smoke: trailing slash, cache headers, OG card, `llms.txt`, RSS | 10 |
| F27.7 | M27 | Status report in `docs/status/`; annotate this plan | 12 |
| F27.8 | M27 | Final `git status` and `git push`; the tree is clean | 9 |

## Errata and verification (planning-time)

| Item | Correction |
| --- | --- |
| Fixed before planning (2026-12-05, auto-committed by the daemon) | `emeet-pixydd` (6x in `waybar.mdx`), the broken `/guides/architecture/` link in `ptz-control.mdx`, four junk dash rows in `supported-devices.mdx` and `README.md`, the `"lars"` default claim for `user` (the module has no default; snippets now set it), the misnamed CLI symlink. The Go version and the templ note in `installation.mdx` were fixed by a parallel session. Verified: `pnpm run build` (22 pages), `html-validate dist`, `TestDeviceRegistry` in isolation. None of these is planned again. |
| TODO #205 | DONE: the hero download button exists (uncommitted on 2026-12-05, committed since). M9 refines it. |
| TODO #129, #219 | BLOCKED on hardware: the online screenshots and the real-footage video stay out of this plan (M15 and M16 defaults need no hardware). |
| TODO #217 | BLOCKED on a device owner's report; the "Experimental" label stays as is. |
| ROADMAP "Web presence" | Every row is absorbed: landing mirrors and `why-this-exists.mdx` (M17), OG-card font and truncation check (M20), WebP screenshots (M15), video reshoot triggers and the honesty line (M16, G3), feedback links and reading time (M22), callouts (M18), deploy runbook rollback (M2), the public EMEET STUDIO page (G4), the formatter row (G8, default no change). |
| `FIREBASE_DEPLOY_SETUP.md` | `AGENTS.md` says it carries a rollback runbook; the file has rotation and cadence but no rollback section (grep 2026-12-06). F2.5 closes it. |
| CI run 47603113018 | Go tests, Fuzz job: `TestDatastarTest_PanelPatchTargetsStatusPanel` hit an SSE scan deadline. Daemon-side, unrelated to this plan. |
| Versions | The newest tag is `v0.6.0`; a status report of 2026-12-05 says the 0.7.0 changelog is cut and the tag is pending. This plan names no version; M9 reads it from the release file. |
| Fine-task cap | 184 tasks against the skill's 150 guide: with every task at 12 minutes or less and all 1,830 minutes covered, fewer rows would hide work. |

## Rulings

| Date | Ruling |
| --- | --- |
| 2026-12-06 | Execution split between the two sessions running this plan in the same tree: the landing-page track (M4, M7, M8 to M17, M19, M20) belongs to the session that landed the trust block and the landing JavaScript; the docs and reference track (M5, M6, M21, M18, M22 to M26, M16) belongs to the subagent-manager session. Before starting a task, each session checks `git status` for work already in the tree. |
| 2026-12-06 | F2.2: `firebase.json` is strict JSON, so the reason for the narrow immutable glob lives in the AGENTS.md hosting bullet and the CHANGELOG instead of a comment. F2.3: `dist/pagefind` stays out of the immutable rule because `pagefind.js`, `pagefind-ui.css` and the `wasm.*.pagefind` files are not content-hashed. |
| 2026-12-06 | F2.5: `hosting:releases:list` and `hosting:rollback` do not exist in firebase-tools 15.35.0 (checked against its help output); the runbook now leads with the console path and names the confirmed `hosting:clone` form. |
| 2026-12-06 | F5.2: the dark muted value is `#8a847f` (5.39, 4.97 and 4.74 to 1 on the page, card and elevated backgrounds) instead of the plan's `#837d78` candidate, which fails on the elevated background. |
| 2026-12-06 | M3: the intro sentence uses a Markdown link; an angle-bracket autolink (`<https://...>`) breaks the MDX build. |

| 2026-12-06 | M12: no typing animation in the hero terminal. Three tabs (NixOS, tarball, control), keyboard tabs, copy of the selected tab, no-JS fallback with every panel visible. |
| 2026-12-06 | M11: the hero lens tracks the pointer with `requestAnimationFrame` and the how-it-works lens is driven by an `IntersectionObserver` step state, not scroll-driven CSS animations (browser support, reduced-motion fallback). |
| 2026-12-06 | M24: the RSS feed is generated by `src/pages/release-notes.xml.ts` with no RSS dependency; the feed has a head link and two footer links. |
| 2026-12-06 | M18: Starlight 0.42 has no `readingTime` option (the plan assumed one); the option was dropped instead of working around it. |
| 2026-12-06 | M15: two crops from the panel screenshot (`webui-modes.webp`, `webui-audio-settings.webp`) stand in for the three control crops; the PTZ crop needs a camera that is online (TODO #129). |
| 2026-12-06 | M17: the comparison table has honest text columns ("By hand on Linux" and "With emeet-pixyd"), no yes and no cells and no "versus EMEET STUDIO" column (the vendor app does not run on Linux). |
| 2026-12-06 | M23: generated tables are bracketed by `<!-- emeet-pixyd:*:start/end -->` markers in Markdown and by `{/* ... */}` in MDX (MDX rejects HTML comments). |
| 2026-12-08 | M20: the OpenGraph cards keep the package default font. The site fonts come from Astro's experimental fonts provider, which only exposes hash-named cache files at build time, so a stable font file is not available without adding pinned fontsource packages (not done). The truncation check is a title-size step-down in `open-graph/[...route].ts`. |
| 2026-12-08 | M19: the 7,500 CSS px mobile height target was set before the FAQ, Why and How-it-works sections existed; the landing measures about 11,000 px at 390 px with them. The target is not met and is superseded by: no horizontal overflow, stacked comparison, the how-it-works lens hidden below `lg`. |
| 2026-12-08 | Landing order: How it works, Features, Showcase, Why, Compare, FAQ, CTA; the use-cases section is removed. The lens illustration stays dark in light mode (a real lens does too) through the `--color-lens-*` tokens. |
| 2026-12-08 | OG routes: `src/pages/og/` is deleted; `open-graph/[...route].ts` serves the docs pages and the `home` card. |

G0 to G8 run on their defaults until the owner decides; each decision is recorded here with its date, and the affected tasks change only after that.
