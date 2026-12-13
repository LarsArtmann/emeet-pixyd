# Status report: website plan execution, two tracks, landing redesign mid-flight
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Created:** 2026-12-07 02:43 CET
**Scope:** execution of `docs/planning/2026-12-06_05-36_SUPERB-website-funnel-proof-and-docs-plan.md` (27 medium tasks, 184 fine tasks, 1,830 minutes) after the owner's "get this all done" of 2026-12-06, run as a subagent manager (Z.ai `glm-5.3-flash` and `glm-5.4`, one file per prompt, at most four in flight).

## Scope line: what this report verified, and what it did not

**Verified at report time (commands run from the repository root unless noted, exit status in brackets):**

- `git rev-parse --short HEAD` prints `7cde85e` (2026-12-07 02:28). The working tree holds one uncommitted file, `website/src/components/TerminalCard.astro`, which is the fix for the broken landing build (see d1).
- `GOWORK=off go build ./...` [0], `GOWORK=off go vet ./...` [0], `GOWORK=off go test -count=1 -run 'TestDeviceRegistry|TestWebsiteDocs' .` [0, `ok`] at 02:04.
- From `website/`: `pnpm run build` [0, `25 page(s) built`, `Complete!`] at 02:35 with the TerminalCard fix in place; `pnpm exec html-validate dist` [0]; `node scripts/check-drift.mjs tables` (`OK (50 checked)`), `commands` (`OK (105 checked)`), `links` (`OK (832 checked)`); `actionlint .github/workflows/*.yml` [0].
- Live checks against https://emeet-pixyd.lars.software on 2026-12-06: hosting contract at 10:55 (`/getting-started/installation/` 200, slash-less 301 to the slash form, one `_astro` asset `immutable`, `/js/header.js` `must-revalidate`), new pages at 20:55 (`/getting-started/`, `/reference/http-api/`, `/reference/security/`, `/llms.txt`, `/release-notes.xml` with 8 items, `/diagrams/architecture-light.svg`, `/manifest.json`, `/icons/icon-192.png` all 200).
- CI on origin: run `47678778347` (Website build) and `47678778282` (Go tests) green for commit `854338f` of 2026-12-06 14:43.
- `git rev-list --left-right --count @{u}...HEAD` prints `0 5`: five local commits are not pushed.
- `grep -c '^| 2[2-4][0-9] | ◻ OPEN' TODO_LIST.md` prints `20`: rows #227 to #246 are still open.

**NOT verified here:**

- The full `go test -race ./...` and `golangci-lint run ./...` were not re-run after 2026-12-06 14:00. Later commits added my `IDsScript`, two test changes, and another session's Ginkgo suite files (`main_suite_test.go`, `internal/pixy/pixy_suite_test.go`, `internal/devicetables/devicetables_suite_test.go`) with `go.mod` changes. The last green CI run covers none of them.
- `pnpm exec tsc -p . --noEmit` FAILS (exit 1) on `website/vitest.config.ts` (`'test' does not exist in type 'UserConfig'`), a file another session added. This is the "Typecheck (strict tsc)" gate of the website workflow, so the next push fails the build job until it is fixed (see d2).
- The new landing (lens, tabbed terminal, how-it-works timeline, comparison table, feature rows) has no screenshot review yet. It builds; nobody has looked at it. Dark and light, 1440 px and 390 px, reduced motion and keyboard-only walks are all open.
- The scripts `hero-lens.js`, `hero-terminal.js` and `device-check.js` were checked with `node --check` and `tsc` only, never executed in a browser.
- Lighthouse, axe, the demo video, and every hardware dependent item (G1 non-NixOS install report, G3 camera footage) were not attempted.
- CI for the five unpushed commits does not exist yet.

## Context: two sessions, one tree

- This session executed the plan as a manager: 107 subagent dispatches between 2026-12-06 08:30 and 2026-12-07 02:35. Nine failed with `Usage limit reached for 5 hour` (three quota windows: 09:46, about 14:15, about 23:40); six of those had finished their edit before failing and were verified by me, three were re-dispatched.
- A second session worked in the same tree the whole time. It landed M4 (newsletter script, shared theme key) and M7 (trust strip, footer disclaimer, build line), polished M3, pruned TODO rows #220 to #226, wrote three status reports, and later started a Ginkgo migration and a vitest, Playwright and axe setup (`website/tests/`, `website/vitest.config.ts`, `tests/webui/`, `tests/unit/`). Its intentions were not coordinated with this session; the plan's Rulings table records a work split that the other session may never have read.
- The auto-commit daemon committed every few minutes ("chore: auto-commit N changed file(s) (heuristic)") and lagged behind on pushes. Commit `2d0a7f1` carries my M21, M24 and M26 files under a message that describes only M1 to M7.

## a) FULLY DONE

| Task | What landed | Evidence |
| --- | --- | --- |
| M1 Hero and CTA honesty | Hero terminal says `emeet-pixyd`; "Two lines in your flake." names `enable` and `user`; README and AGENTS say `user` is required | Commit `2d0a7f1`; live HTML 2026-12-06 10:55: `emeet-pixy ` count 0 |
| M2 Hosting | `trailingSlash: true`; `immutable` only for `**/_astro/**` and `**/*.woff2`; smoke step in the deploy job; rollback runbook corrected (two invented commands replaced by the console path and `hosting:clone`, confirmed against firebase-tools 15.35.0 help) | Live header check 2026-12-06 10:55; CI run `47678778347` green with both smoke steps |
| M3 Other distributions | Udev rule and systemd user unit derived from the module, start, upgrade, uninstall, Home Manager note | `systemd-analyze --user verify` clean; commit `2d0a7f1`; still "tested on NixOS only" (G1) |
| M4 Landing JavaScript (other session) | Newsletter popup as an external script under the hash CSP; one theme key shared with Starlight; `X-XSS-Protection` dropped | Commit `2d0a7f1`; builds; behavior not re-tested by this session |
| M5 Light mode and contrast | `--color-amber: #b45309` in light mode; dark muted `#78716c` to `#8a847f`; Starlight gray-3 follows | Computed ratios 5.39, 4.97, 4.74 to 1 on page, card and elevated backgrounds; commit `2d0a7f1` |
| M6 Device tables | Split into "PIXY family (controlled)" and "Recognized, not controlled" on the docs page and in the README | `TestDeviceRegistry_DocsListEveryModel` green; commit `2d0a7f1` |
| M7 Trust block (other session) | README network claim corrected (this session), disclaimer, footer links, build line, four trust chips | Commit `2d0a7f1`; live page shows the four chips and "Site built 2026-12-06 (a06ec72)" |
| M10 Drift guards | `website/scripts/check-drift.mjs` (tables, commands, links), `pnpm run check:drift`, CI step `Drift guards`, Go test `TestWebsiteDocs_*` (go.mod version, every command word), AGENTS.md battery line | All three modes OK (50, 105, 832 checked); Go pins `ok` at 02:04; one real dead link found and fixed (`/getting-started/troubleshooting/`) |
| M21 Reference pages | `/reference/http-api/` and `/reference/security/`, sidebar group Reference, duplicated tables in four guides replaced by links | Live 200 at 20:55; security page states plainly that POST endpoints check no request origin |
| M23 Single-sourcing | Changelog page renders `CHANGELOG.md`; deploy grep reads the newest heading; device tables and `device-ids.js` generated by `go generate ./internal/devicetables` from the Go registry; `TestDeviceRegistry_GeneratedTablesCurrent` (three parallel subtests); AGENTS.md bullet | `go generate` exit 0 with no change; test `ok`; live changelog page carries `[Unreleased]` |

Also complete inside partial tasks: M24's description (150 characters), breadcrumb JSON-LD, `llms.txt`, RSS feed with head link and footer links; M26's three diagrams (light and dark SVG) and the manifest with PNG icons; M22's debug bundle, five-layer health section and camera checker (generated data, script, UI); M9's `release.json`, `release-info.mjs` and CI step.

Plan coverage: 10 of 27 medium tasks done (615 of 1,830 planned minutes, 34 percent), 13 partial, 4 not started.

## b) PARTIALLY DONE

| Task | Works now | What remains | Effort |
| --- | --- | --- | --- |
| M8 Accessibility | Comparison cells are text; copy button always visible with a live region; sections visible without JavaScript; comparison header cells have `scope` | Keyboard-only walk of the new landing; mobile wrapper `tabindex` and region name; touch check of the lens | S |
| M9 Download button | amd64 or arm64 detection with user-agent fallback; version, size and stars from `release.json`; CI refresh step | "Verify the download" anchor target does not exist yet (`#verify-the-download`); captures | S |
| M11 Hero demo | `HeroLens.astro` (barrel, glass, reticle, six blades) and `hero-lens.js` (pointer tracking with `requestAnimationFrame`, step driven state with `IntersectionObserver`); hero uses it | Visual review at 1440 and 390, dark and light, reduced motion; light mode closed-shutter contrast | S |
| M12 Typed terminal | Three tabs (NixOS, tarball, control), keyboard tabs, copy of the selected tab, no-JS fallback (all panels visible); no typing animation (ruling) | Browser test; the tab data duplicates the helpers of `hero-code.ts` until that file is deleted | S |
| M13 Anatomy | Feature grid in three tiers; how-it-works as a sticky lens plus timeline; section heads left aligned; section padding `py-16 md:py-20` | `Header.astro` anchors, `WhySection.astro`, `CTASection.astro`, `Sections.astro` order, removal of the use cases section | M |
| M14 Motion and template tells | One hero entrance (`.hero-enter`), no scroll reveal, no badge, no metrics row, no eyebrow | Arrows in CTA and showcase; one radius and one shadow token; dead code (item 10 of section f) | M |
| M15 Showcase | Two crops cut from the panel screenshot (`webui-modes.webp`, `webui-audio-settings.webp`); PTZ crop impossible while the camera is offline | `ShowcaseSection.astro` rewrite (crops, captions, honest note, video attributes), delete dead images | S |
| M17 FAQ and story | Eight code-verified answers in `faq.ts`; `FaqSection.astro` with native `details` and the for and skip lists; honest comparison table; requirements line in the hero | Wire FaqSection into the page; reverse-engineering block in Why; `why-this-exists.mdx`; `FAQPage` JSON-LD | M |
| M18 Docs information architecture | Start here page, sidebar reorder, install tabs, Troubleshooting under Getting Started | Callout pass on the pages without callouts (F18.7) | M |
| M22 Support tooling | Debug bundle, five layers diagram, camera checker | `PageFeedback.astro` through the Starlight Footer override | S |
| M24 SEO and feeds | Description, breadcrumbs, `llms.txt`, RSS | Landing JSON-LD (`softwareVersion`, `screenshot`, `featureList`, `sameAs`) | S |
| M25 Gates | `data-cta` on the three hero calls to action | `data-cta` elsewhere; Lighthouse budgets; axe (another session started a Playwright and axe setup, state unknown) | M |
| M26 Docs media | Three diagrams embedded, manifest and icons | Screenshots in web-ui, quick-start and waybar; QML collapsed; trivia moved to contributing and architecture pages | M |

## c) NOT STARTED

| Task | Planned | Why not started | Still wanted? |
| --- | --- | --- | --- |
| M16 Demo video | Tracking, shutter, Waybar and terminal scenes in HyperFrames, captions, poster, JSON-LD | Last in the queue; needs the HyperFrames toolchain and several hours; G3 says real footage waits for hardware | Yes, as the last big item or in the next release |
| M19 Mobile pass | Two-column tiles, vertical timeline, stacked comparison, hero stacking, height under 7,500 CSS px | The rewritten components carry responsive classes, but nobody measured or looked at 390 px | Yes, right after the first visual review |
| M20 Brand surfaces | One OG card route, docs logo, custom 404 | Not reached | Yes |
| M27 Close-out | TODO rows, FEATURES, ROADMAP, CHANGELOG, AGENTS, capture matrix, post-deploy smoke, status report | Runs last by definition | Yes |

Also untouched from the plan: F18.7 callouts, F26.1 to F26.5 docs media, F22.5 page feedback, F25.2 to F25.5 Lighthouse and axe, F13.1 header anchors.

## d) TOTALLY FUCKED UP

| # | What is broken | Severity | Root cause | Mitigation |
| --- | --- | --- | --- | --- |
| d1 | The landing build was broken at local HEAD from 01:51 (commit `fef2be0`) until the fix landed in the working tree at about 02:34: `TypeError: Cannot read properties of undefined (reading 'replaceAll')` in `/index.html`, so `pnpm run build` exited 1 | High: HEAD did not build for 43 minutes; the daemon commits without a website gate | My TerminalCard prompt named `renderLineHtml(tab.lines)`; that function renders one line, the card passed all lines | Fix in `website/src/components/TerminalCard.astro` (`tab.lines.map(renderLineHtml).join("\n")`), build green at 02:35; the fix is the one uncommitted file at report time. If the daemon pushes before committing it, the website job goes red (deploy blocked, production untouched) |
| d2 | `pnpm exec tsc -p . --noEmit` fails on `website/vitest.config.ts(4,3)`: `'test' does not exist in type 'UserConfig'` | High: this is the strict typecheck gate of the website workflow; the next push fails CI and blocks every deploy until fixed | Another session added vitest 5 with a config key the imported `UserConfig` type does not know | Not mine to edit without the owner's word (question 3). A one-line fix (import the config helper from `vitest/config` or drop the key) |
| d3 | Z.ai five-hour usage limit hit three times (09:46, about 14:15, about 23:40): nine dispatches died mid-task | Medium: about nine hours of wall-clock lost across three resumes; six of the nine had finished their edits unreported | 107 dispatches of two models on one quota | Fewer, better specified items; verify before assuming a failed dispatch did nothing |
| d4 | Two sessions executed one plan in one tree with no handshake | Medium: duplicated analysis, one build break introduced by the other session's polish (an MDX autolink in `installation.mdx`, fixed), my work committed under a wrong message in `2d0a7f1`, and a BDD plus test-tooling migration landing between my pins | The plan's Rulings table was written after the other session had started and it never read it | Question 3 |
| d5 | Git history: more than 40 "chore: auto-commit N changed file(s) (heuristic)" commits in two days, no logical commits, pushes lagging (five unpushed at report time) | Medium: nothing in history explains what changed; a release tag cut now would have an unreadable log | The daemon commits every changed tree that passes `go build` and `go vet` | Owner decides whether to squash before the next tag (question 2) |
| d6 | The plan contained two false assumptions that broke the build when executed: `readingTime: true` (Starlight 0.42 has no such option) and HTML comment markers in MDX (MDX rejects `<!-- -->`) | Low: both fixed within minutes | Plan written from memory of the Starlight API and MDX syntax | Rulings recorded for the markers; the `readingTime` ruling is still unrecorded |
| d7 | The changelog page has two `h1` elements (page title plus the imported `# Changelog`, hidden with CSS) | Low: SEO and outline noise | The import renders the whole file | Strip the first heading at build time, or accept |
| d8 | CHANGELOG and TODO are stale for the second wave: about ten landed changes have no CHANGELOG line (device table generator, drift guards, diagrams, five layers, RSS wiring, camera checker, release info, landing redesign) and rows #227 to #246 all read OPEN while twelve are done or nearly done | Medium: the living docs lie about the state | Close-out (M27) not reached | Items 24 and 25 of section f |

Not broken, for the record: `power_test.go:295` "declared and not used" is a stale editor diagnostic; `go vet ./...` exits 0.

## e) WHAT WE SHOULD IMPROVE

| # | Pattern | Impact | Fix |
| --- | --- | --- | --- |
| e1 | Saving website changes without the proof battery | d1 | Run `pnpm run build` and `html-validate` after every landing component, before the next dispatch, not after a whole wave |
| e2 | Prompt specs written from memory of an API | d1; six "expected" values in verify lines were miscounts by me (149 vs 150 characters, 28 vs 32 spaces, 21 vs 23 slugs, 5 vs 6 matches, 39 vs 40 IDs) | Grep the real signature and count before writing a prompt; let subagents report the true number |
| e3 | Design work without eyes | The whole landing redesign is unreviewed | Screenshot after each component (the CDP script from the audit exists), 1440 and 390, dark and light |
| e4 | Rulings recorded late | Five rulings were written at 11:00; about ten later decisions exist only in this head | Append a ruling row the moment a decision is made |
| e5 | One item per prompt with a long shared preamble | About 600 tokens of preamble per dispatch, 107 times | Keep the one-item rule (the owner asked for it) but shorten the preamble to five lines |
| e6 | No claim protocol between sessions | d4 | First action of any plan execution: mark the claimed tasks in TODO_LIST or the plan, and re-read that claim before every medium task |
| e7 | The daemon gates Go only | d1 | Add `pnpm run build` to the daemon's hold gate for trees that touch `website/` (owner decision; lives in another repository) |
| e8 | Quota blind flying | d3 | Check the provider's usage before a large wave; stop dispatching new GLM-5.4 items when a limit was just hit |

## What did you forget? What could you have done better? What could you still improve?

**Forgot**
- The proof battery between landing components (d1).
- To wire FaqSection into the page after building it; it exists, the page does not show it (`grep -c '<details' dist/index.html` prints 0).
- To look at the result: no screenshot of any redesigned component.
- The CHANGELOG lines and TODO rows for everything after 14:00.
- The plan annotation for the later rulings.
- The "fourteen" in the Start here card: the registry has sixteen fixed-lens models in fourteen table rows; the FAQ already says sixteen.

**Could have done better**
- Split the work with the other session explicitly, in a file it reads, instead of a Rulings row written after the fact.
- Verified the `renderLineHtml` signature before writing the TerminalCard prompt.
- Kept verify expectations arithmetic-free ("print the count" instead of "expect 39").
- Loaded the design skills before the first landing dispatch; they shaped the briefs well, but only after the docs track was half done.
- Resisted the plan's two false API assumptions by checking Starlight's config schema and MDX comment syntax before dispatching.

**Can still improve**
- Visual quality of the lens, the sticky timeline and the terminal tabs: unknown until reviewed.
- Speed: the docs track took about 80 dispatches; several could have been merged into "one file, two related edits" items.
- The landing's copy: the H1 keeps an accent-free split sentence; section leads were written by subagents and deserve one copywriting pass.
- The report habit: this is the first status report from this session, written on request after 18 hours; one at each quota pause would have saved the next session the reconstruction.

## f) Next things to get done (50, ranked by impact)

<!-- check-rows:ledger -->
| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Fix or coordinate `website/vitest.config.ts` so `pnpm exec tsc -p . --noEmit` passes again; until then every push fails the website job | Critical | S | Bug |
| 2 | Make sure the TerminalCard fix is committed before the daemon pushes; then confirm the website and Go workflows are green on master for the pushed commits | Critical | S | Bug |
| 3 | Run `pnpm run build`, `html-validate` and `check-drift` after every landing component before the next dispatch | Critical | S | Quality |
| 4 | `Sections.astro`: order How it works, Features, Showcase, Why, Compare, FAQ, CTA; import `FaqSection`; drop `UseCasesSection` | Critical | S | Feature |
| 5 | `Header.astro`: anchor links to the sections, compact Download, theme toggle, GitHub; add `id="how-it-features"` style anchors where missing | High | S | Feature |
| 6 | Visual review of the new landing at 1440 and 390, dark and light, reduced motion; fix what looks wrong | High | M | Quality |
| 7 | Keyboard-only and screen-reader walk of the landing (M8.6) | High | S | Quality |
| 8 | Browser test of `hero-lens.js`, `hero-terminal.js` and `device-check.js` in headless Chromium | High | S | Quality |
| 9 | `ShowcaseSection.astro`: video without traffic lights, the two crops with captions and the honest "no camera attached" note, `playsinline`, poster `fetchpriority="high"` | High | S | Feature |
| 10 | Dead code removal with `trash`: `animations.js`, `copy-code.js`, `hero-code.ts`, `Card.astro`, `UseCasesSection.astro`, `global.out.css`, `webui-full.png`, `demo-poster.png`; prune `sections.ts` and `types.ts`; drop `ClientRouter` from `LandingLayout.astro` | High | S | Cleanup |
| 11 | `WhySection.astro`: left-aligned prose, the reverse-engineering facts (162 commands mapped, 108 byte-identical, config and commit handshake), link to the HID protocol page | High | S | Feature |
| ~~12~~ | ~~`CTASection.astro`: closing block with one copyable install per path and the Download button; no arrows~~ done (docs-health pass -:v:CTASection.astro copyable install blocks + Download button shipped; Sections.astro renders it) | ~~High~~ | ~~S~~ | ~~Feature~~ |
| 13 | `Footer.astro`: remove the `data-animate` attribute | Medium | S | Cleanup |
| 14 | `FAQPage` JSON-LD matching the visible FAQ (F17.9) | Medium | S | Feature |
| 15 | Landing JSON-LD: `softwareVersion` from `release.json`, `screenshot`, `featureList`, `sameAs` (F24.2) | Medium | S | Feature |
| 16 | Mobile pass (M19): measure the page height at 390 px, stack the comparison, two-column feature tiles | High | M | Feature |
| 17 | One OG card route with the site font and a truncation check; delete the duplicate `/og` route; `og:image` width, height and alt (M20.1, M20.2) | Medium | M | Feature |
| 18 | Custom `404.astro` with message, search hint and four links (M20.5) | Medium | S | Feature |
| 19 | Starlight `logo` in `astro.config.mjs`, checked in dark and light (M20.4) | Medium | S | Feature |
| 20 | CHANGELOG lines for the second wave (M9, M10, M22, M23 generator, M24 feeds, M26 diagrams, landing redesign) | High | S | Documentation |
| 21 | TODO_LIST rows #227 to #246: final statuses, DONE rows pruned to CHANGELOG (M27.1) | High | S | Documentation |
| 22 | Plan annotation: the later rulings (no typing animation, IntersectionObserver instead of scroll-driven CSS, no RSS dependency, no `readingTime` option, two crops, honest comparison columns, token markers) | Medium | S | Documentation |
| 23 | FEATURES.md and ROADMAP.md: list the new website features, drop the absorbed "Web presence" rows (M27.2) | Medium | S | Documentation |
| 24 | AGENTS.md: landing component map (`HeroLens`, `TerminalCard`, `FaqSection`, `hero-tabs.ts`) and the motion rules | Medium | S | Documentation |
| 25 | `PageFeedback.astro` through the Starlight Footer override: "Report a problem on this page" with a prefilled issue (F22.5) | Medium | S | Feature |
| 26 | `web-ui.mdx`: the two crops with alt text; `quick-start.mdx`: one screenshot; `waybar.mdx`: a rendered mock of the JSON pill (M26.1, M26.2) | Medium | M | Documentation |
| 27 | `quickshell.mdx`: long QML inside `<details>`, a short snippet visible (F26.4) | Medium | S | Documentation |
| 28 | Move internal trivia: Waybar "Performance", metrics "Implementation Details", preset identifiers to contributing and architecture pages (F26.5) | Low | M | Documentation |
| 29 | Callout pass on the sixteen docs pages without callouts (F18.7) | Low | M | Documentation |
| 30 | Start here card: "fourteen" to "sixteen" fixed-lens models | Low | S | Documentation |
| 31 | Full `GOWORK=off go test -race -count=1 ./...` and `GOWORK=off golangci-lint run --timeout 10m ./...` on the final tree, including the other session's Ginkgo suites | High | M | Quality |
| 32 | Post-deploy smoke after the next push: landing renders, lens script loads, tabs work, RSS, `llms.txt`, diagrams 200, new `public/js` files served `must-revalidate` | High | S | Quality |
| 33 | `data-cta` attributes on the remaining calls to action (CTA section, header download, terminal tabs) (F25.1) | Low | S | Feature |
| 34 | Lighthouse: `lighthouserc.json` with budgets and a CI step; decide blocking or report-only for the first weeks (F25.2, F25.3) | Medium | M | Quality |
| 35 | axe on `dist`: finish or adopt the other session's Playwright setup; fix findings in scope (F25.4, F25.5) | Medium | M | Quality |
| 36 | Changelog page: strip the imported `# Changelog` heading at build time instead of hiding it (d7) | Low | S | Cleanup |
| 37 | `global.css`: one radius token and one shadow token; `rounded-xl` and `rounded-lg` still mix (F14.5) **→ routed to TODO_LIST, the "Consolidate the website radius scale into one token in global.css" row** | Low | S | Cleanup |
| 38 | Copy pass on the landing (copywriting skill): H1, subhead, section leads; remove the remaining em dashes in component copy | Medium | S | Documentation |
| 39 | Check the assumed OG image size in `Head.astro` (1200 by 630) against the real astro-og-canvas output | Low | S | Bug |
| 40 | `FIREBASE_DEPLOY_SETUP.md`: mention the two smoke steps and the drift guard in the runbook | Low | S | Documentation |
| 41 | README: point at "Start here", the HTTP API reference and the Security page where the README duplicates them | Low | S | Documentation |
| 42 | `demo.mp4`: confirm `preload="metadata"` and the poster priority; consider a WebM source | Low | S | Feature |
| 43 | Demo video refresh in HyperFrames (M16) or an explicit decision to move it to the next release | Medium | L | Feature |
| 44 | `why-this-exists.mdx` mirroring the README "Why" section with a sidebar entry (F17.8) | Low | S | Documentation |
| 45 | Capture matrix (1440 and 390, dark and light) as the close-out baseline (F27.5) | Low | S | Quality |
| 46 | Release decision: does the website work ship in the pending 0.7.0 or in 0.8.0 (the Unreleased block carries about twenty website entries) | Medium | S | Documentation |
| 47 | Push the local commits once item 1 is fixed; watch both workflow runs | High | S | Bug |
| 48 | Commit hygiene: decide whether the heuristic commits are squashed or left (d5) | Medium | M | Cleanup |
| 49 | HARVEST this list into `TODO_LIST.md` and `ROADMAP.md` (docs-health) so it does not die in this file | Medium | S | Documentation |
| 50 | Close-out status report (F27.7) after items 1 to 25 | Low | S | Documentation |

## g) Questions I can not answer myself

1. **Landing direction (gate G0).** The hero lens (reticle follows the pointer, six shutter blades close for privacy), the tabbed terminal and the sticky how-it-works timeline are built on the default "accent stays `#8b5cf6`". I cannot judge whether the result is what you want without your eyes on a screenshot, and I cannot take that decision for you: keep this direction, or name another?
2. **Push and history.** Local master is five commits ahead of origin, one of them breaks the strict typecheck gate (another session's `website/vitest.config.ts`). Should nothing be pushed until that is fixed (my default), and do you want the "chore: auto-commit" commits squashed into logical commits before the next release tag?
3. **The other session.** Is the session that is migrating Go tests to Ginkgo and adding vitest, Playwright and axe to `website/` still running on your instruction, and may I fix the one-line typecheck error in its `website/vitest.config.ts`, or must I leave its files alone?

## Verification log

| Time | Command | Result |
| --- | --- | --- |
| 02:04 | `GOWORK=off go build ./...` | exit 0 |
| 02:04 | `GOWORK=off go vet ./...` | exit 0 |
| 02:04 | `GOWORK=off go test -count=1 -run 'TestDeviceRegistry\|TestWebsiteDocs' .` | `ok` |
| 02:04 | `pnpm exec tsc -p . --noEmit` (website) | exit 1: one error, `vitest.config.ts(4,3)` |
| 02:04 and 02:12 | `pnpm run build` (website) | exit 1: `/index.html` `TypeError` in `renderLineHtml` |
| 02:35 | `pnpm run build` (website) with the TerminalCard fix | exit 0, 25 pages |
| 02:35 | `pnpm exec html-validate dist` | exit 0 |
| 02:35 | `node scripts/check-drift.mjs links` | `OK (832 checked)` |
| 02:04 | `node scripts/check-drift.mjs tables` and `commands` | `OK (50 checked)`, `OK (105 checked)` |
| 02:04 | `actionlint .github/workflows/*.yml` | exit 0 |
| 02:35 | `grep -c '<details' dist/index.html` | 0 (FaqSection not wired) |
