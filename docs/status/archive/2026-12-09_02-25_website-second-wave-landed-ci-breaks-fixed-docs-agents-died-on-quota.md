# Status report: website second wave landed, three CI breaks fixed, docs agents died on quota
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Created:** 2026-12-09 02:25 CET
**Scope:** execution of the "Next things" list of `docs/status/2026-12-07_02-43_website-plan-two-tracks-landing-redesign-mid-flight.md` (50 items), one session, 2026-12-08 12:00 to 2026-12-09 02:25. Go code untouched except two test files of another session (see d3).

## Scope line: what this report verified, and what it did not

**Verified at report time (repository root unless noted, exit status in brackets):**

- `git rev-parse --short HEAD` prints `4b10cbb`; `git rev-list --left-right --count @{u}...HEAD` prints `0 0` at 02:17. Three uncommitted files remain at 02:25 (the fixes of d1 and d2); the auto-commit daemon commits them.
- `GOWORK=off go test -race -count=1 ./...` at 2026-12-08 21:50: `ok` for all three packages (`.`, `internal/devicetables`, `internal/pixy`). `GOWORK=off golangci-lint run --timeout 15m ./...`: `0 issues.` (after the fixes of d3).
- From `website/` at 02:15: `pnpm run build` [0, `26 page(s) built`, `CSP fix: patched 25/26`], `pnpm exec html-validate dist` [0], `pnpm exec tsc -p . --noEmit` [0], `pnpm run check:drift` (`OK (156 checked)`, `OK (895 checked)`).
- `nix build .#emeet-pixyd --no-link` [0] at 02:24 with the new `vendorHash` in both files. `actionlint .github/workflows/website.yml` [0].
- Page-count floor recomputed locally: `floor 26 built 26` (CI failed earlier with `expected at least 27, got 26`, see d1).
- Headless Chromium (nixpkgs 158, Playwright from `website/node_modules`) against `astro preview`, built tree of 2026-12-08 16:49: landing at 1440 and 390, dark and light, reduced motion; docs pages dark and light; the 404 page. Measured: no horizontal overflow at either width, one `h1` per page, no broken in-page anchor, no image without alt text. Landing height 7,397 CSS px at 1440 and 11,073 at 390.
- Behaviour checks that PASSED in the same run (27 of 29 at 16:49): skip link first in tab order, keyboard reaches FAQ summaries and footer links, terminal tabs by click and ArrowRight, Copy puts the selected tab on the clipboard and announces "Copied", hero lens pan readout follows the pointer, theme toggle both ways, FAQ opens with Enter, mobile menu opens, closes on anchor choice and on Escape with focus returned, every terminal panel visible without JavaScript.
- axe (wcag2a, wcag2aa, wcag21a, wcag21aa, best-practice) at 14:40, before the fixes of that afternoon: landing had `aria-required-children` (critical) and one contrast finding; docs pages had five kinds.

**NOT verified here:**

- The axe run and the two behaviour checks that failed at 16:49 (`lens: step 2 puts the lens into tracking`, `keyboard: every focused element has a visible outline`) were NOT re-run after the last edits (TerminalCard restructure, contrast fixes, lens step rewrite). The preview server was stopped at 02:15 and not restarted. Treat "axe clean" as unproven.
- CI for `4b10cbb` is RED: "Website build" and "Nix" failed (d1, d2). The fixes are uncommitted and unpushed; no CI run exists for them. "Go tests" and "Release" are green for `4b10cbb`.
- The three docs agents (docs-media, docs-callouts, docs-trivia) died on the Z.ai five-hour limit (reset 2026-12-09 01:22) without a report. Their edits ARE in the tree and the build is green with them, but nobody reviewed them line by line: callouts on 13 pages, `why-this-exists.mdx`, crops in `web-ui.mdx`, the `<details>` wrapper in `quickshell.mdx`, moved sections in `waybar.mdx`, `metrics.mdx`, `presets.mdx`, `contributing.mdx`, `architecture/overview.mdx`. Four pages still have no callout (`monitoring`, `quickshell`, `waybar`, `web-ui`).
- The waybar "pill mock" (F26.2) and the README pointer lines (item 41) were not confirmed done; the agents died before reporting.
- Lighthouse, the demo video, screenshots with an online camera, the non-NixOS install report: not attempted.
- No screenshot was taken after the mobile-pass edits of 14:02 for desktop light, the FAQ, the CTA and the footer at 390 px.

## Context

- The report of 2026-12-07 listed 50 items. Item 1 (the vitest typecheck) was already fixed by another session before this one started (`tsc` exit 0 at 12:05, tree clean, `0 0`). Item 2 (TerminalCard fix committed) was done too.
- One session did the landing, the brand surfaces, the gates and the living docs by hand. Three Z.ai `glm-5.3-flash` subagents were dispatched for the docs track (one scope per agent, disjoint files, validation via `astro build --outDir /tmp/...`). All three hit the quota after about two hours; the tree keeps their edits.
- The session was suspended between 2026-12-08 22:17 and 2026-12-09 02:15; the auto-commit daemon committed and pushed meanwhile (`4b10cbb`).

## a) FULLY DONE

| Item | What landed | Evidence |
| --- | --- | --- |
| 4 Sections order and FAQ | `Sections.astro`: How it works, Features, Showcase, Why, Compare, FAQ, CTA; `FaqSection` wired; `UseCasesSection`, `sections.ts` deleted | `grep -c '<details' dist/index.html` = 8 |
| 5 Header | Anchor links (How it works, Features), Docs, GitHub, theme toggle, compact Download to `#install` | behaviour check `keyboard: header anchor link present` PASS |
| 10 Dead code | `animations.js`, `copy-code.js` and its unit test (it pinned the old hero text), `hero-code.ts`, `Card.astro`, `UseCasesSection.astro`, `global.out.css`, `webui-full.png`, `demo-poster.png`, `webui-panel.png`, `webui-viewport.png`, `sections.ts`; `ClientRouter` removed from the layout; `types.ts` pruned | build green, `tsc` 0, vitest 3 files 34 tests pass (12:17) |
| 11 Why | Left-aligned prose with the protocol facts (162, 108, 9-byte config plus commit, 200 ms, 64-byte frames), link to the HID protocol page, three fact tiles | screenshot `d-dark-why.jpg` reviewed |
| 12 CTA | `#install` block: one copyable snippet per install path, Download button with version, arm64 pointer, no arrows | screenshot reviewed |
| 9 Showcase | Video without traffic lights, `playsinline`, poster, two crops stacked and sized by source width, honest "no camera attached" note | screenshot reviewed |
| 13 Footer | `data-animate` removed | diff |
| 14 FAQ JSON-LD | `FAQPage` block from `faq.ts`, backticks stripped | build green |
| 15 Landing JSON-LD | `softwareVersion` (from `release.json`), `screenshot` (three), `featureList`, `sameAs`, `og:image` width, height and alt | build green |
| 9 (M9) Verify link | `### Verify the download` heading in `installation.mdx`; hero link points at it | anchor check: no broken in-page anchor |
| 33 `data-cta` | Header download, CTA download, terminal tabs | diff |
| 16 Mobile pass | Comparison table stacks below 768 px with column labels per cell; the how-it-works lens is hidden below `lg`; no horizontal overflow at 390 | screenshot `m-dark-compare.jpg` reviewed after the fix |
| 17 OG route | `src/pages/og/` deleted; `open-graph/[...route].ts` serves docs and `home`; logo on the card; title size steps down for long titles; duplicate `/og` route gone | `dist/open-graph/home.png` reviewed |
| 18 404 | `src/pages/404.astro`: message, search hint, four links, broken-link report link; `disable404Route: true` | screenshot reviewed; no route collision warning |
| 19 Docs logo | Starlight `logo` from `src/assets/docs-logo.svg` | built `docs-logo.BqrXpEmf.svg` |
| 25 Page feedback | `override/Footer.astro` renders the default footer plus "Report a problem on this page" with a prefilled issue (label `documentation`) | `grep -c` = 1 on the installation page |
| 37 Tokens | `rounded-lg` to `rounded-xl` everywhere, one `--shadow-card`; lens tokens `--color-lens-*` (dark in both themes) | screenshots light hero before and after |
| 24 (part) Plan rulings | Twelve ruling rows appended (no typing animation, IntersectionObserver, no RSS dependency, no `readingTime`, two crops, honest comparison, token markers, lens font ruling, mobile height, landing order, OG routes) | plan file |
| 40 Deploy runbook | Drift guard and both smoke tests described in `FIREBASE_DEPLOY_SETUP.md` | diff |
| 23 (part) FEATURES and ROADMAP | Three FEATURES rows (Landing Redesign, Website Drift Guards, Docs Reference and Feeds); ROADMAP "Web presence" rewritten to the five remaining items | diff |
| 31 Go gates | Full race tests and lint green after fixing two spec files of the other session (d3) | log above |
| 3 Proof battery between steps | Build, `html-validate`, `tsc`, drift check after every wave (not after every single file: two batch edits broke the build for minutes, d5) | see d5 |

Extra fix not on the list, found by the browser run: **the CSP patch hashed a trimmed copy of every inline script, so the browser rejected the hash and blocked the script.** On docs pages this blocked Starlight's theme provider, the mobile sidebar and the search modal script; on the landing it blocked the download-architecture script. `scripts/fix-csp.mjs` now hashes the body byte for byte and skips JSON-LD blocks. After the fix the console shows no CSP violation on landing, docs and 404 (16:49 run). The same patch adds `tabindex="0"` to every table (axe `scrollable-region-focusable`). Whether production has the blocked scripts was not checked live.

## b) PARTIALLY DONE

| Item | Works now | What remains | Effort |
| --- | --- | --- | --- |
| 6, 7, 8 Visual, keyboard, script review | Screenshots of all sections at 1440 dark, hero at 1440 light, hero, how, features, compare, footer at 390 dark; 27 of 29 behaviour checks pass | Re-run after the last edits; the two failing checks (below); FAQ, CTA, footer at 390; everything at 390 light | S |
| 26, 27, 28 Docs media and trivia (agents) | Crops in `web-ui.mdx`; `<details>` in `quickshell.mdx`; "Performance notes" moved to `contributing.mdx`; "Metrics implementation" and "How presets are stored" on `architecture/overview.mdx`; "sixteen" on the Start here page | Line-by-line review of every agent edit; Waybar pill mock unconfirmed; the four anchors must exist in the built HTML (`performance-notes`, `metrics-implementation`, `how-presets-are-stored`) | S |
| 29 Callouts (agent) | 13 pages carry one callout each (`:::` count 2 per file) | Review wording for truth; `monitoring`, `quickshell`, `waybar`, `web-ui` have none | S |
| 44 Why page (agent) | `getting-started/why-this-exists.mdx` builds, 26 pages | Read it; sidebar entry and `order` not checked | S |
| 35 axe | Landing findings fixed in code: Copy button and live region moved out of the tablist; Newsletter button and CTA link contrast; docs sidebar current-page color (`--sl-color-text-invert: #2e1065`); malformed list on the installation page (d4) | Re-run axe; decide on the two Starlight-internal findings (search button `label-content-name-mismatch`, code block `landmark-unique`); no axe step in CI | M |
| 20, 21, 22 Living docs | FEATURES, ROADMAP, plan rulings, deploy runbook done | CHANGELOG lines for this wave; TODO rows #227 to #246 final statuses; AGENTS.md landing component map and motion rules | S |
| 41 README pointers | Not confirmed | Add up to three lines (Start here, HTTP API, Security) | S |

## c) NOT STARTED

| Item | Planned | Why not | Still wanted? |
| --- | --- | --- | --- |
| 43 Demo video (M16) | HyperFrames refresh | Needs the toolchain and hours; footage waits for hardware | Next release |
| 34 Lighthouse budgets | `lighthouserc.json` and a CI step | axe came first; a baseline needs a quiet machine | Yes |
| 38 Copy pass | H1, subhead, section leads | Not reached | Yes |
| 36 Changelog `h1` | Strip the imported heading at build time | Not reached | Yes |
| 39, 42 OG size check, WebM | - | OG size confirmed 1200 by 630 in the built file; WebM not done | Low |
| 45, 46, 48, 50 Capture matrix, release decision, squash decision, close-out report | - | Owner decisions or run last | Yes |
| 32, 47 Post-deploy smoke, push | - | Blocked on green CI first (d1, d2 uncommitted) | Yes, first thing |

## d) TOTALLY FUCKED UP

| # | What is broken | Severity | Root cause | Mitigation |
| --- | --- | --- | --- | --- |
| d1 | CI "Website build" red on `4b10cbb`: `expected at least 27 HTML files (docs:24 + root pages:2 + 404), got 26` | High: every push fails the website job, deploy blocked | My new `src/pages/404.astro` is counted as a root page by the derived floor while the `+1` for the 404 stays | Fix uncommitted: the floor excludes `404.astro`; local recompute `floor 26 built 26`; `actionlint` 0. NOT yet proven in CI |
| d2 | CI "Nix" red on `4b10cbb`: `hash mismatch` for the go-modules derivation | High | Another session changed `go.mod`/`go.sum` (Ginkgo) on 2026-12-07 22:40; `vendorHash` in `flake.nix` and `package.nix` was not updated. Also `magic_nix_cache` reports a FlakeHub auth error in that job (not examined) | Fix uncommitted: `sha256-qgPDIOcW/P6QquXCtQLcOCxUhj9W/y/q/BYLAADWbY8=` in both files, `nix build` 0. NOT yet proven in CI |
| d3 | Go tree was red before this session touched it: `devicetables_spec_test.go` compared the end marker with the start marker and failed 3 specs; 4 lint findings (2 `golines`, 2 `modernize`) in the other session's spec files | High: "Go tests" would be red without them | The other session committed specs without running them | Fixed: the spec now asserts "end equals start with `:end` replaced by `:start`"; `strings.Cut`; `golines -w` on both files. Race tests and lint green. Those files were authored by another session: I changed them because they were red, nothing else |
| d4 | Installation page rendered a broken list: `<vices label="Other distributions ...">` inside a `<ul>` | Medium: the tab structure of the install page was broken markup (axe `list`) | `</TabItem>` and the next `<TabItem>` were indented by two spaces after a Markdown list, so MDX swallowed them into the list item | Dedented both lines; built HTML has no `<vices` |
| d5 | Two batch edits of mine broke the website build for minutes and the daemon committed one broken intermediate (`Sections.astro` without its leading `---`, written at 12:15) | Medium: a push in that window would have failed the website job | I wrote files with `write` and dropped the frontmatter fence twice (Sections.astro, override/Footer.astro); a `sed` and a Python heredoc fought each other over the same line | Both fixed within minutes; proof battery after each wave since |
| d6 | Three docs agents died on the Z.ai five-hour limit without a report | Medium: their edits are unreviewed | 107 dispatches the day before, three more on the same quota | Review their edits by hand (b); do not redispatch before 01:22 reset and preferably not in parallel waves |
| d7 | I deleted `TrustStrip.astro` by mistake in the dead-code sweep | Low, caught at once | Listed it in the same `trash` command without checking imports | Restored byte-identical from `git show HEAD:` (the file was unmodified) |
| d8 | I left an empty directory `website/src/pages/_t` in the tree from a debugging attempt | Low | Scratch | Removed with `rmdir` at 02:24 |

Not broken, for the record: the `demo.mp4` "requestfailed" line in the capture log is the browser cancelling its range probe when the context closes; a manual range request answers `206` with `video/mp4`.

## e) WHAT WE SHOULD IMPROVE

| # | Pattern | Impact | Fix |
| --- | --- | --- | --- |
| e1 | Pushing without CI-shaped checks | d1, d2 red on origin | Before any push: run the workflow's own steps locally (page floor, `actionlint`, `nix build`) when the touched files are in their scope |
| e2 | `write` without the frontmatter fence, twice | d5 | For `.astro` files prefer `edit` on existing content; after a `write` on `.astro`, `head -1` must be `---` |
| e3 | Quota-blind agent dispatch | d6 | One agent at a time for the docs track; check the provider's usage first; the reset time is 01:22 |
| e4 | No claim protocol between sessions | d2, d3 | A `go.mod` change must name its `vendorHash` follow-up in the same commit; specs must run before commit |
| e5 | CSP patch untested in a browser | silent production breakage of theme toggle and mobile sidebar | Add the Playwright console check (no CSP violation, no page error) as a CI step; the script exists in `/tmp/pixyd-capture/behavior.mjs` and should move into the repo |
| e6 | Mobile height target | 11,073 px at 390 | The 7,500 target predates three sections; ruling recorded. Measure again after the copy pass |
| e7 | Verification scripts live in `/tmp` | lost after reboot | Move `capture.mjs`, `behavior.mjs`, `axe.mjs` into `website/scripts/` as the capture matrix (item 45) |

## What did you forget? What could you have done better? What could you still improve?

**Forgot**
- That CI counts the 404 as generated, and that the Nix job hashes the Go modules: both red on origin before I looked, about six hours after the push.
- To re-run axe and the behaviour checks after the last edits; I report them as unproven.
- CHANGELOG and TODO rows for this wave (again deferred to the end, again not reached).
- The AGENTS.md component map for the new landing files.
- That the other session's `copy-code.test.ts` pinned deleted code: deleting both was right, but I should have said so in the commit instead of leaving it to the daemon's heuristic message.

**Could have done better**
- Read `website.yml` before adding a page under `src/pages`.
- Reviewed every screenshot at both widths before moving on; the light-mode lens was nearly invisible until the second look.
- Dispatched one docs agent first, verified its output, then the other two.
- Kept the 50-item list as a checklist file in the repo so the next session does not reconstruct it from two reports.

**Can still improve**
- One Playwright script in `website/scripts/` that runs the behaviour checks, axe and the screenshot matrix in CI.
- A Lighthouse baseline from a quiet machine.
- The lens step logic now listens to scroll through `requestAnimationFrame`; it is unverified since the rewrite.
- The copy of the landing (H1, leads) has had no copywriting pass.

## f) Next things to get done (ranked by impact)

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Commit and push the two CI fixes (d1 floor step, d2 `vendorHash` in both files); watch "Website build" and "Nix" go green | Critical | S | Bug |
| 2 | Post-deploy smoke after that push: landing renders, lens and terminal scripts run without a CSP violation (the theme toggle on a docs page), RSS, `llms.txt`, diagrams, `/open-graph/home.png`, `/no-such-page/` shows the new 404, `/js/*.js` `must-revalidate` | Critical | S | Quality |
| 3 | Re-run the behaviour checks and axe on the built tree; fix what fails: `lens: step 2 puts the lens into tracking`, `keyboard: visible outline` (video element, skip link) | High | S | Bug |
| 4 | Review every edit of the three dead agents line by line (callouts for truth, the `<details>` wrapper, moved sections and their three anchors, `why-this-exists.mdx` sidebar entry) | High | S | Quality |
| 5 | CHANGELOG lines for this wave (landing redesign, CSP hash fix, 404, OG route, page feedback, drift floor, vendorHash, spec fix, docs media and callouts) | High | S | Documentation |
| 6 | TODO rows #227 to #246: final statuses, DONE rows pruned to CHANGELOG | High | S | Documentation |
| 7 | AGENTS.md: landing component map (`HeroLens`, `TerminalCard`, `FaqSection`, `hero-tabs.ts`, lens tokens), the CSP hashing rule, the page-floor rule (`404.astro` excluded), the `vendorHash` follow-up rule | High | S | Documentation |
| 8 | Move the Playwright checks (console clean, behaviour, axe) into `website/scripts/` and add a CI step; `npx playwright install chromium` in the job | High | M | Quality |
| 9 | Decide the two Starlight-internal axe findings (search button name, code block landmarks): override the components or document as accepted | Medium | S | Quality |
| 10 | Waybar pill mock in `waybar.mdx` if the agent did not land it | Medium | S | Documentation |
| 11 | README: up to three pointer lines (Start here, HTTP API, Security) | Medium | S | Documentation |
| 12 | Screenshots at 390 light and of FAQ, CTA, footer at 390; store the matrix under `docs/` or `website/` (F27.5) | Medium | S | Quality |
| 13 | Copy pass on the landing (H1, subhead, section leads) | Medium | S | Documentation |
| 14 | Changelog page: strip the imported `# Changelog` heading at build time | Low | S | Cleanup |
| 15 | Lighthouse: `lighthouserc.json` and a report-only CI step | Medium | M | Quality |
| 16 | Confirm `release.json` refresh in CI (it still says `0.6.0`; `0.7.0` is tagged since 2026-12-04) | Medium | S | Bug |
| 17 | `demo.mp4`: WebM source, `preload="metadata"` confirmed | Low | S | Feature |
| 18 | Demo video refresh (M16) or an explicit decision for the next release | Medium | L | Feature |
| 19 | Real screenshots with an online camera (web-ui, quick-start, waybar), TODO #129 | Low | M | Documentation |
| 20 | First report from a non-NixOS distribution (G1) | Low | - | External |
| 21 | Release decision: website work in the pending `0.8.0` or later (the Unreleased block carries about twenty website entries) | Medium | S | Documentation |
| 22 | Commit hygiene: squash the "chore: auto-commit" commits before the next tag, or leave them | Medium | M | Cleanup |
| 23 | HARVEST this list into `TODO_LIST.md` and `ROADMAP.md` so it does not die in this file | Medium | S | Documentation |
| 24 | Close-out status report after items 1 to 9 | Low | S | Documentation |

## g) Questions I can not answer myself

1. **Landing direction (gate G0, still open).** The landing is now complete in the default direction (dark lens, violet accent, tabbed terminal, sticky how-it-works timeline). Screenshots are in `/tmp/pixyd-shots/parts/` and will be lost on reboot. Keep this direction, or name another before I run the copy and Lighthouse passes on top of it?
2. **Files of the other session.** I changed two of its spec files (they were red: d3) and deleted its `copy-code.test.ts` together with the dead script it pinned. Is that session still running on your instruction, and do you want those changes kept?
3. **Push and history.** The two CI fixes are uncommitted on a tree whose origin is red. Should I push them as soon as the daemon commits (my default), and do you want the heuristic commits squashed before the next release tag?

## Verification log

| Time | Command | Result |
| --- | --- | --- |
| 12:05 | `pnpm exec tsc -p . --noEmit` | exit 0 (item 1 of the old list was already fixed) |
| 12:17, 12:33, 13:11, 13:32, 14:02, 14:22, 14:32, 14:39, 14:49 | `pnpm run build`, `html-validate`, `tsc`, `check:drift` | green after each wave; broken between 12:15 and 12:33 (d5) |
| 16:49 | behaviour checks (29) and axe (6 pages) | 27 PASS, 2 FAIL (lens step 2, outline); axe findings listed in b |
| 16:21 | `go test -race ./...`, `golangci-lint run` | 3 specs failed, 4 lint findings (d3) |
| 21:50 | `go test -race -count=1 ./...`, `golangci-lint run --timeout 15m ./...` | all `ok`, `0 issues.` |
| 02:15 | `pnpm run build`, `html-validate`, `tsc`, `check:drift` | 26 pages, all exit 0, `OK (156)`, `OK (895)` |
| 02:18 | `gh run list` for `4b10cbb` | Website build FAIL, Nix FAIL, Go tests OK, Release OK |
| 02:24 | `nix build .#emeet-pixyd --no-link`, `actionlint website.yml`, floor recompute | exit 0, 0, `floor 26 built 26` |

## Session 3 (2026-12-09, 12:40 to 14:50): remaining items executed and verified

Instruction: break the remainder down, execute and verify one step at a time. Origin was green at the start (all four workflows on `3addd29`).

### Done this session

| Item | What landed | Verification |
| --- | --- | --- |
| 3, 8, 9 | Browser checks moved into the project as Playwright suites (`website/tests/e2e/landing.spec.ts` 11 tests, `accessibility.spec.ts` 12 test runs), `pnpm test` / `test:unit` / `test:e2e` scripts, and two new steps in the `build` job of `website.yml` (vitest, `playwright install --with-deps chromium` + `playwright test`) | 23 of 23 pass, three runs in a row; `actionlint` and `tsc` clean |
| 3 | The two open failures were real and are fixed: `<main>` is now a focusable skip target with a visible (non-accent-on-accent) link; the video gets the site's focus ring. A lens failure no longer existed (the rewritten step logic holds) | Pinned by `the first Tab reaches a visible skip link`, `every focused element shows a focus indicator`, `the how-it-works lens follows the step nearest the viewport centre` |
| 9 | Axe finding 1 (Starlight's search button, visible "Ctrl K" not hidden from AT): accepted upstream markup, exempted by name in the suite with a comment. Finding 2 (code block landmarks) no longer appears | axe green on landing, docs, 404 in dark and light at 1440 and 390 |
| new | axe found a real contrast failure: the "Install guide" links (3.3:1 in dark) now use primary text colour | `landing desktop dark` axe run |
| 4 | Agent edits reviewed line by line: all 36 callouts on 16 pages are true against the code. Three defects fixed: the Contributing page required `GOEXPERIMENT=jsonv2`, which nothing in the Go code, Nix or CI sets (removed from the callout and four commands); the overview caution linked to Monitoring for a reverse proxy (now Security); the Start here page never linked the new "Why this exists" page (question row added) | `check:drift` OK (896 links) |
| new | FAQ: the subtitle said "Eight answers" for nine (count is derived now); the removal answer named the NixOS state directory for tarball users (now names both) | build, drift |
| 11 | README demo badge pointed at `/#demo`, an anchor the redesigned page no longer has; now `/#showcase` | `grep` |
| 14 | Changelog `h1` is stripped at build time (`fix-csp.mjs`), the CSS `display: none` rule is gone | `dist/changelog/index.html` has one `h1` and starts at `<h2>` |
| 5, 6, 7 | CHANGELOG (4 Added, 1 Changed, 5 Fixed entries), TODO rows #227-#246 (11 DONE, 8 PARTIAL with the remainder named, 1 OPEN: #235), AGENTS.md (landing component map, browser gate and its two named exemptions, CSP hashing rule, changelog strip rule, temp-output warning), `FIREBASE_DEPLOY_SETUP.md` (browser gate before deploy) | counts asserted by script |
| 13 | Copy pass over every landing heading and lead: no change needed | read |
| new | Two agent build outputs (`website/.tmp-agent-*-dist/`, about 350 files) had been committed by the daemon; deleted from the tree | `dprint check` no longer reports them |

### Item 16 resolved as not a bug

`release.json` says `0.6.0` because the latest GitHub Release IS `v0.6.0`. The `v0.7.0` tag exists but has no GitHub Release (`gh release list` shows v0.6.0 as Latest). The CI refresh is correct.

### Incident during this session

A scripted CHANGELOG edit went wrong twice while the auto-commit daemon was running: a mangled intermediate state was committed and pushed (`5f7b889`, `f916995`, `1abb929`). The file was rebuilt from the pre-edit commit (`854338f^`) and the ten new bullets inserted with a count assertion (247 + 10 = 257 bullets). History carries the broken intermediates; a squash before the next tag (item 22) removes them.

### Final battery (14:22, after the last edit)

`pnpm run build` 26 pages, `html-validate` clean, `check:drift` OK (156 sources, 896 links), `tsc --noEmit` clean, vitest 34 of 34, Playwright 23 of 23, `go test -run 'Drift|DeviceRegistry|Website|DeviceTables' ./...` all ok, `actionlint` clean. `dprint check` still reports two files this wave did not touch (`.github/dependabot.yml`, `tests/webui/pnpm-lock.yaml`).

### Still open

| # | Item | Priority | Size | Type |
| --- | --- | --- | --- | --- |
| 1, 2 | **Push and CI confirmation**: at 14:50 the local branch is 21 commits ahead of origin (the daemon commits but has not pushed since 02:45). I do not push unasked. After the push: confirm "Website build" green with the two new steps, then the post-deploy smoke (landing, a docs page theme toggle, `/#showcase`, `/no-such-page/`, RSS, `llms.txt`, `/open-graph/home.png`) | Critical | S | Bug |
| 10, 12, 15, 17, 18, 19, 20, 21, 22, 23, 24 | unchanged from the list above (Waybar pill mock did land; screenshots matrix, Lighthouse, WebM source, demo video, online screenshots, non-NixOS report, release decision, squash, harvest, final report) | as above | | |
| 25 | New TODO rows for the remainders named in the PARTIAL rows: Lighthouse CI (#244), reading time (#241), Quick Start screenshots (#245), AVIF and crop callouts (#234) | Medium | M | Documentation |

### Questions for the owner

1. Push the 21 commits (or let the daemon do it), then I run the post-deploy smoke.
2. Keep the landing direction (gate G0), the lens design sign-off (#230), and the FAQ code check (gate G4, #236)? I verified all nine answers against `AGENTS.md` and the install page.
3. Squash the auto-commit commits before the next tag, including the broken CHANGELOG intermediates?
