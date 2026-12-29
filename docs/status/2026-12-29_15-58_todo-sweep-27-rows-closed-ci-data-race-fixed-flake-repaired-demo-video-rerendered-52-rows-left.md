# Status Update: TODO Sweep Under the Manager Model, 27 Rows Closed; the CI Data Race Fixed at the Root; a Foreign BuildFlow Run Repaired; the Demo Video Re-rendered; 52 Rows Left, All Owner-, Hardware- or Trigger-bound

**Created:** 2026-12-29 15:58 CET
**Scope:** this session only (2026-12-28 about 12:50 to 2026-12-29 16:05 CET): the manager run over `TODO_LIST.md` (z.ai `glm-5.3-flash` subagents, one item each, single commands run by the manager), the two CI incidents found on the way, and what was noticed in passing.
**Repo state at report time:** `master` at `a7b8109`, 21 auto-commits ahead of `origin/master` (`bb07aea`, pushed 2026-12-28 23:22 UTC); working tree clean except the README badge edit of 16:04 (the auto-commit daemon commits it).
**Report describes HEAD:** `a7b8109`.
**Machine:** shared box, 32 cores; load average 45 to 170 for most of the session (other sessions' builds, a `nix flake update`, other repos' BuildFlow runs). Never quiet for the eight minutes a shuffle battery needs, except briefly around 15:15 CET on 12-28 (load 17).

## Scope line: what this report verified, and what it did not

**Verified in this session, with the artifact named** (logs under `/home/lars/.cache/emeet-pixyd/`: `go-sweep-1.log`, `go-sweep-2.log`, `go-sweep-3.log`, `nix-proof7.log`, `nix-proof8.log`, `nix-proof9.log`, `shuffle-battery-1.log`, `shuffle-battery-2.log`, `battery-4.log`, `race-hunt/`, `ci-race/`, `docs-gates-2.log`, `docs-gates-3.log`; scripts `book/nix-proof7.sh`, `book/nix-proof8.sh`, `book/nix-proof9.sh`, `book/go-sweep.sh`):

- Go: `go vet ./...` clean, `golangci-lint run ./...` "0 issues.", erraudit strict "No violations found!", `go test -count=1 -race ./internal/...` ok, root package `-race` ok in the runs named in b) (sweep-2: ok 42.8 s; sweep-3: one run red on the load-sensitive SSE test only, one run ok; ten further runs between 00:00 and 02:00 CET: eight ok, three of them red on that one test only, no race report in any).
- Ginkgo: "Ran 299 of 299 Specs" (`TestMainSuite`), 407 (`TestPixySuite`), 81 (`TestDevicetablesSuite`).
- Nix (proof9, after the repair): `nix flake check --no-build --all-systems` exit 0, `nix build .#emeet-pixyd --no-link` exit 0, format check exit 0, devShell facts (GoReleaser 2.20.7, templ v0.3.1100, Go 1.27.5), `dprint check` zero drift, `vmTest` exit 0 (76 s), `vmTestHomeManager` exit 0 (51 s) on the bumped home-manager input. Proof7 (before): `govulncheck` "No vulnerabilities found.", full GoReleaser snapshot exit 0 in 50 s.
- CI on origin, read with `gh run view`: `1c95ddd` (2026-12-28 13:55 UTC) green on Go tests, Nix and Website build; `bb07aea` (23:22 UTC) green on all three, including the step "Lighthouse CI (deterministic budgets)", "Test with coverage", `validate`, `validate-rpm`, `validate-arch`, `validate-deb-trixie`, `lint-workflows`, `deploy` and the two post-deploy smoke steps.
- The race reports of the two red CI runs (52293671192 on `7350a59`, 52242582138 on `661eb66`): both name the package-level `hidrawOpen` (read in `(*hidrawDevice).Send` / `SendRecv`, written by `newUeventHIDSeam` and `newHidPair`).
- The demo video: `ffprobe` 1920x1080, 30 fps, H.264, 38.000 s, 2,587,412 B, one video stream, no audio; four frames viewed (title 2.2 s, tracking 10.8 s, web panel 22.0 s, terminal 33.4 s).
- Pins proven with teeth in this session: `TestNixFlake_OutputsPatternNamesEveryInput` (fails on a dropped `home-manager,`), `TestNixFiles_CarryNoPlaceholderHash`'s hash guard (caught a comment and a base32 dodge), `TestWebsiteDemo_TracksMatchTheSchemaDuration` (fails on PT25S against 38 s chapters), `TestTestFilesNeverWritePackageVariables` (fails on `probeCount`, `probeState` and a field write, worker's proof lines quoted in its report), the devShell's GoReleaser fact (a stale fact throws).
- `docs-gates run .`: all gates PASS after every booking.

**NOT verified here:**

- A quiet-box shuffle battery (load below about 40): never achieved. Every battery ran oversubscribed; see b).
- The exact variable of ONE `go test -race .` run that printed "race detected during execution of test" (about 01:50 CET on 12-29, before the five-globals refactor): only `tail -6` of that output was kept. The refactor is the reasoned fix for that class, not a proven fix for that run; no race report appeared in about ten runs after it.
- The website gates after the video refresh (build, html-validate, drift guard, 217 unit tests, 53 Playwright checks, `lhci autorun`): the worker's report, not re-run by the manager. CI on `bb07aea` re-ran all of them green.
- The video as a whole: four stills were viewed, not the 38 s playback.
- The lintian step in the release smoke job: linted by `lint-workflows` on origin, never executed (it runs on a tag push only).
- The globals refactor and `website_demo_drift_test.go` on CI: unpushed at report time (21 commits ahead).
- The claim that `/usr/bin/google-chrome` exists on the runner: proven by the green Lighthouse step on `bb07aea`.
- Everything before this session's context compaction is remembered, not re-run: the bookings of the first eighteen rows, the nixpkgs bump proofs (proof7) and the report harvest.

## a) FULLY DONE

| # | What | Evidence | Files |
| --- | --- | --- | --- |
| 1 | Twenty-seven TODO rows closed: #317 #336 (test clean-up passes), #391 (daily-check persistence helper), #392 (`v4l2-ctl` output fuzz target), #393 (degraded `version` lines), #394 (exact body property names), #395 (uevent no-op default in the test builder), #383 (firmware update check on every surface), #389 (distribution-packages docs), #343 (Quick Start fast path), #345 (SHA-pinned actions), #339 (BuildFlow doctor disposition), #328 (BuildFlow templ step trap), #275 (`internal/pixy` errors spec), #276 (three cross-project lessons), #241 (docs reading time), #310 (status-report drain), #256 (nixpkgs bump to Go 1.27.5), #234 (AVIF showcase crops with callouts), #301 (dprint plugins vendored), #244 (Lighthouse CI budgets), #372 #377 #378 #379 (package CI proofs), #396 (lintian on the published package), #235 (demo video) | `TODO_LIST.md` header line of 2026-12-28; one CHANGELOG bullet per row; `FEATURES.md` Summary 134 / 130 | `TODO_LIST.md`, `CHANGELOG.md`, `FEATURES.md`, `AGENTS.md`, `ROADMAP.md`, `docs/status/*.md` |
| 2 | CI data race fixed at the root: the package-level `hidrawOpen` seam is per-daemon state (`Daemon.hidrawOpenFn`, `withHIDRawOpener`), and the five other globals tests wrote (`buildVersion`, `updateHTTPClient`, `firmwareHTTPClient`, `privacyTrapReassertDelay`, `ueventWarnLimiter`) are per-daemon state too; `TestTestFilesNeverWritePackageVariables` fails on any test that assigns to, increments, takes the address of, or writes through a package-level variable | commits `0f56069` to `76468c3`, teeth-file removal `8f3a658`; "Test with coverage" green on `bb07aea`; Ginkgo suite green in every shuffle seed since, at load up to 158 | `hid.go`, `main.go`, `probe.go`, `update.go`, `firmware.go`, `privacy_trap.go`, `api.go`, `handlers.go`, `middleware.go`, `commands.go`, `update_persist.go`, 19 test files, `global_state_pin_test.go` |
| 3 | Flake repaired after a foreign BuildFlow `--fix` run (about 15:20 CET on 12-28, swept as `65b0e0b`): `home-manager,` restored in the `outputs` pattern (every nix command had failed with `function 'outputs' called with unexpected argument`), `.golangci.yml` back without templ path exclusions and with its comments, `templates_templ.go` regenerated by the pinned CLI (sha256 prefix `43c0899b3e86d8ce`), the `goreleaserVersion` fact restored and now evaluated by the devShell | proof9 all green; `TestNixFlake_OutputsPatternNamesEveryInput` (teeth proven); Nix workflow green on `bb07aea` | `flake.nix`, `.golangci.yml`, `templates_templ.go`, `nix_hashes_test.go`, `nix_outputs_pattern_test.go` |
| 4 | dprint plugins in SRI form, pinned by the guard test; every `pnpm-lock.yaml` excluded from dprint; the repo has zero dprint drift | `nix develop --command dprint check` exit 0 (proof8, proof9) | `flake.nix`, `dprint.json`, `nix_hashes_test.go` |
| 5 | Lighthouse CI with deterministic budgets in the website build job, blocking; a unit test fails on a timing-family assertion | step green on `bb07aea`; worker's negative control (budget lowered to 33000, exit 1) | `website/lighthouserc.json`, `website/tests/unit/lighthouserc-determinism.test.ts`, `.github/workflows/website.yml`, `website/package.json` |
| 6 | Demo video re-rendered: 38 s, eight scenes, captions and chapters as `<track>`s, new poster, `VideoObject` updated; a Go pin keeps the track files equal to the schema duration; deployed (the `bb07aea` deploy job and its live smoke test are green); the README badge now says 38s | `b0e3a50` (video), `ffprobe` facts above, four frames viewed, `TestWebsiteDemo_TracksMatchTheSchemaDuration` (teeth proven) | `website/emeet-pixy-demo/*`, `website/public/demo.mp4`, `website/public/screenshots/demo-poster.webp`, `website/public/demo-*.vtt`, `website/src/components/ShowcaseSection.astro`, `website/src/layouts/LandingLayout.astro`, `website_demo_drift_test.go`, `README.md` |
| 7 | The release smoke job lints the published `.deb` with the `validate` job's command and thresholds | `3dcd8ad`; actionlint and dprint clean; `lint-workflows` green on `bb07aea` | `.github/workflows/release.yml`, `RELEASING.md` |
| 8 | Inventory truth: Native Linux Packages, Container Install Jobs and the Lintian/trixie rows turned functional on the `1c95ddd` wave; two new rows (Global State Pin, PTZ Output Fuzz Target, Docs Reading Time among the session's additions); `ROADMAP.md` counts 130 of 134 | `TestFeaturesSummary_MatchesRows` green | `FEATURES.md`, `ROADMAP.md` |
| 9 | AGENTS.md carries the session's durable lessons: the seam race and the global-state rule, the three-occurrence BuildFlow gotcha with a four-command detection recipe, the vendored dprint wrapper and its bump protocol, the Lighthouse budgets rule, the demo video re-render protocol, the load-sensitivity of the one SSE test (corrected), the enforced GoReleaser fact | `docs-gates` PASS | `AGENTS.md` |
| 10 | Shuffle battery script prints the load at start and end and warns when the box was oversubscribed | `bash -n` ok; the NOTE line seen in three batteries | `scripts/shuffle-battery.sh` |
| 11 | Two cross-project lessons carried to crush-config (a fixer that removes "unused" Nix bindings; a parallel suite that swaps a package-level seam), on top of the three of row #276 | `references/lessons.md` 305 sections; its `docs-gates` PASS | `/home/lars/projects/crush-config/references/lessons.md` |

## b) PARTIALLY DONE

| # | What works now | What remains open | Blocker | Effort |
| --- | --- | --- | --- | --- |
| 1 | Shuffle battery: in the last four batteries (load 45 to 169) every seed that failed named ONE test, `TestSSEEndpoint_BurstCoalescesIntoOnePanelPatch`; no other test, no race report | An all-green ten-seed battery was never achieved: the box was oversubscribed each time (last: 3 of 10 seeds red, load 116 falling to 45) | A quiet box (load below about 40) for eight minutes | S (a rerun) |
| 2 | The one unexplained "race detected" run is addressed by class (five globals made per-daemon, pin in place) | The racing variable of that run is unknown; no race report in about ten runs since | Nothing; a longer `-race -count=N` run on a quiet box would settle it | S |
| 3 | The globals refactor, the drift pin and the README badge are committed locally | Not on origin: 21 commits ahead at report time | The auto-commit daemon's push wave (never push unasked) | S (wait) |
| 4 | Demo video is live | Real camera footage (hardware); the Waybar glyphs are inline SVG stand-ins (no Nerd Font in headless Chromium); the long `waybar` JSON line wraps unevenly in the terminal scene; the tracking scene is sparse (a small bracket on an empty viewport) | Hardware session for footage; a font decision for the glyphs | M |
| 5 | Lighthouse budgets pass on the first CI run | Budgets derive from one build (worst URL x 1.25); a growing site will trip them, by design | Nothing; re-baseline when it fires | S |
| 6 | Lintian in the release smoke job is written and linted | Never executed | The next tag push | S (wait) |
| 7 | The demo video's site gates were run by the worker and by CI on `bb07aea` | The manager viewed four stills, not the playback | Nothing | S |
| 8 | The 2026-12-28 header line of `TODO_LIST.md` summarises the session | The breakdown was wrong on the first write (fixed to 47 blocked, 5 partial) and will age with the next push | Nothing | S |

## c) NOT STARTED

All 52 remaining rows. None is implementable without the owner, the hardware or an external trigger:

- **Hardware (one wired session closes them, row #166):** #138 speed unit, #139 battery and charge heads, #140 tracking variants, #141 slot count and response shape, #150 `MotorType` and `DefaultPosMode`, #129 online screenshots; also #206 Piko Dual, #216 fixed-lens classification, #217 Piko labels, #219 MJPEG manual pass, #247 hotplug end to end, #322 dark-room retry, #368 audio and gesture setters, #154 issue #6.
- **Owner decisions:** #210 CSRF, #255 Dependabot dispositions, #307 root `package.json`, #337 Spanish UI, #342 update-check default, #370 API explorer, #280 stash, #148 innoextract PR, #156 branch protection, #200 accessibility and real-device checklists.
- **Owner sign-off on shipped website work:** #230 hero demo, #236 FAQ, #238 mobile pass, #239 OG cards, #245 docs media (needs the screenshots first).
- **Releases:** #374 the next release cut, #344 an rc tag, #303 and #304 attestation in the smoke job.
- **Cross-repo:** #183 SystemNix port wiring, #272 pma push stall, #356 auto-commit gate beyond `go build` + `go vet`, #203 nix placeholder check in that gate.
- **Upstream drafts:** #214 seven library items, #299 buildflow nix-hash-fix gap, #375 Starlight/MDX mis-slice, #326 `mkdrafts.py`.
- **Fleet and tools:** #298 ten-library review across services, #330 buildflow binary rebuild, #251 erraudit in CI (needs a read token), #182 `sync` of speeds and track mode (after #166), #367 EMEET link follow-up.
- **Triggers:** #172 (a fourth GET family), #323 (C960 Ultra), #346 (go-htmx tag), #347 (non-loopback deployment).

## d) TOTALLY FUCKED UP

1. **I wrote a wrong diagnosis into `AGENTS.md`.** After the first battery I recorded that the uevent re-probe spec and `TestAutoManage_DeviceAppearsRunsReconcile` failed from goroutine starvation under load. They failed because parallel specs swapped the `hidrawOpen` seam and another test's daemon wrote into their sockets. The rule "prove before writing it down" is in the global AGENTS.md; I corrected the note the next day, after the seam fix passed every seed at load 150.
2. **I lost the only race report of the session.** The one `-race` run that printed "race detected" was captured with `tail -6`. Eleven more runs and a five-globals refactor later the cause of that run is still not named.
3. **I slept in a tool call.** `sleep 100` to wait for the auto-commit daemon instead of ending the turn; the call was backgrounded and bought nothing.
4. **I reported an evidence hash before it existed.** The strike for the lintian smoke item cited `fcbfbb1`, an older commit, because the daemon had not yet committed the change; corrected to `3dcd8ad`.
5. **Two negative controls proved nothing on the first try.** The devShell fact check was "verified" by evaluating `.name`, which never forces the package list (fixed by forcing `nativeBuildInputs`); the first shuffle battery was read as "all seeds fail from load" (see 1).
6. **My first versions of two pins failed on the intact tree.** The outputs-pattern pin rejected `self`; the hash guard rejected my own comment because it contained `sha256-`. Both are the pins working, but I had not thought the cases through before writing.
7. **The TODO header's row breakdown was wrong on the first write** (37 and 46 instead of 47 and 5); fixed the same hour.
8. **Detection lag on the foreign BuildFlow run.** The flake was unusable from about 15:20 to 15:40 CET on 12-28; I found it through an unrelated test failure, not through a check. The daemon's gate is `go build` + `go vet` and does not see nix; the new Go pin closes that hole for one shape.
9. **README badge said "25s demo" for fourteen hours after the video became 38 s.** Found while writing this report; fixed at 16:04 CET.
10. **Small waste:** `nix hash convert` invoked with the wrong flags twice; a typo'd no-op command (`nix shell npx -c true`) left in a worker brief; one worker brief let the worker find the lintian apt line itself instead of pasting it.
11. **Not mine, recorded because it bit this repo:** the foreign BuildFlow `--fix` run deleted a pattern argument and a recorded fact, regenerated two generated files with different owners, and bumped an input. It happened before (2026-12-13, 2026-12-22); this was the widest of the three.

## e) WHAT WE SHOULD IMPROVE

1. **The auto-commit gate should run the cheap pins** (`TestNix*`, `TestGenerated*`, `TestTestFilesNeverWritePackageVariables`, a `nix eval` of the devShell name): rows #356 and #203 exist; this session produced the evidence (a broken flake rode into history and would have reached CI on the next wave had it not been found by accident).
2. **BuildFlow's "unused binding" fixer must not touch a Nix lambda pattern** (`inputs@{ ... }:` without `...`) or a recorded fact; and its `golangci-lint-auto-configure` and `templ-generate` steps should skip a repo whose contract tests disagree with their output. The upstream draft for #299 can carry both findings.
3. **The one load-sensitive SSE test needs a ruling, not a fix** (question 2). Until then the owner's local BuildFlow coverage step (`-shuffle`) goes red on this box whenever the load exceeds the core count.
4. **A race hunt on a quiet box**: `go test -race -count=20 .` once, to close d)2.
5. **`AGENTS.md` is 241 lines against the BuildFlow doctor's 220.** The session added about fifteen lines of durable context; a condensing pass (merge the three BuildFlow occurrences into one recipe, shorten the website bullets) is owed.
6. **The hyperframes pin (0.8.49) lags 0.9.65**; the video was rendered with the old CLI on purpose (determinism), so a bump needs a parity re-render.
7. **Push cadence:** 21 commits unpushed for about sixteen hours; CI proofs of real fixes wait on the wave.
8. **The video's Waybar glyphs**: a committed Nerd Font subset (about 2 MB) or keep the SVG stand-ins.
9. **Lighthouse budgets** will need a documented re-baseline the first time the site grows past a budget; the procedure is in `AGENTS.md`.
10. **The shuffle battery as a pre-tag gate** in `RELEASING.md`: run it below a load of about 40, or let CI run three seeds on a quiet runner.
11. **A lint for "test writes a package-level variable"** in BuildFlow or `cmdguard`'s linter set: the AST scan that found the five globals is forty lines (`/home/lars/.cache/emeet-pixyd/globalscan/main.go`) and generalizes to every Go repo.
12. **`docs/status` cadence:** this report is the fifteenth live report; the oldest (2026-12-11) is due for the archive ritual.

## Self-review, the twelve questions

- **What did I forget?** The README badge (fixed); a full log of the red race run (not recoverable); a quiet-box battery (not achievable); the playback of the video (not viewed); the `docs/DOMAIN_LANGUAGE.md` glossary was not re-read for the session's new terms (none of them is a domain term: pin, budget, budget guard, video chapter are tooling words).
- **What would a top-tier engineer refactor on sight?** The SSE coalescing test's shared deadline (one 3 s context for the initial read and the burst read); the `hidrawOpen`-class global state is gone; the `ueventWarnLimiter` threading through `probeDevices` as a parameter is a small API wart.
- **What could be removed?** `global_seam_pin_test.go` (replaced by `global_state_pin_test.go`); the old demo snapshots (replaced); the two `renders/` files from September (gitignored).
- **Did we make something worse?** `AGENTS.md` length; a test-red intermediate commit in history (the teeth-proof files were swept mid-flight: `git show <mid-flight>:hid.go` carries two probe variables for a few minutes).
- **Are impossible states unrepresentable?** The globals are per daemon now; the flake's outputs pattern is pinned; the video duration is pinned to its track files. Open: the mp4's real duration is not read by any test (no pure-Go mp4 parser).
- **What am I assuming?** That the five globals were the cause of the one race-detected run; that the chromium at `/usr/bin/google-chrome` stays on the runner image; that the daemon pushes in waves.
- **Split brains?** `goreleaserVersion` was documented in three places and evaluated in none (now evaluated); the demo duration lived in three files (now pinned).
- **Production-ready?** The daemon's behaviour did not change in this stretch (the refactors are test-isolation and nix plumbing); the CI race is fixed on origin.
- **What was cleaned up?** `.golangci.yml`, `templates_templ.go`, the flake, the lockfile drift, dprint drift, the README badge, five stale report arrows, two struck items.
- **In what order next?** Push (owner), then the release cut, then the hardware session; everything else is smaller.
- **How do we know it works together?** CI on `bb07aea` is green end to end; the unpushed refactor has local proof only.
- **What should be a plugin?** The globals scan as a linter; the shuffle battery's load note is in the script.

## f) Up to 50 things to get done next (ranked by impact)

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Let the daemon push the 21 commits (or push yourself): the globals refactor and the drift pin get their CI proof | Critical | S | Push |
| 2 | Rule on the SSE test's deadline on loaded boxes (question 2) | High | S | Decision |
| 3 | Answer whether the 12-28 15:20 BuildFlow run was yours, and when it next runs (question 3) | High | S | Decision |
| 4 | Kill or keep the eight-day-old headless Chromium, PID 70087 (question 1) | Medium | S | Decision |
| 5 | Cut the next release (TODO #374): exercises the lintian smoke step, publishes armv7 and the packages the site advertises | High | M | Release |
| 6 | Hardware-verification bundle: the one wired session that closes #138, #139, #140, #141 and #150 (TODO #166), then the online screenshots of TODO #129 | High | L | Hardware |
| 7 | Sign off the five website milestones: #230 #236 #238 #239, then #245 once screenshots exist | Medium | S | Decision |
| 8 | Extend the pma auto-commit gate with the cheap pins and a nix eval (TODO #356, #203) | High | M | Cross-repo |
| 9 | File the buildflow drafts (#299) with the "unused binding breaks a Nix pattern" finding and the fixer-skip proposal | Medium | S | Upstream |
| 10 | Run `go test -race -count=20 .` once on a quiet box to close the unexplained race | Medium | S | Verification |
| 11 | Run the ten-seed shuffle battery below load 40 and record the green run | Medium | S | Verification |
| 12 | Condense `AGENTS.md` to the doctor's 220 lines | Medium | S | Documentation |
| 13 | Archive the oldest status report with the ritual (manifest row, banner), this report being the fifteenth | Low | S | Documentation |
| 14 | Decide the CSRF question (TODO #210) | High | S | Decision |
| 15 | Decide the API explorer (TODO #370) | Medium | S | Decision |
| 16 | Decide the Spanish UI (TODO #337) | Medium | S | Decision |
| 17 | Decide the update-check default after real-world usage (TODO #342) | Medium | S | Decision |
| 18 | Disposition the Dependabot groups (TODO #255) | Medium | S | Decision |
| 19 | Disposition the root `package.json` stub (TODO #307) and the stash (TODO #280) | Low | S | Decision |
| 20 | Send the innoextract PR upstream (TODO #148) | Low | S | Upstream |
| 21 | Set branch protection (TODO #156) | Medium | S | Decision |
| 22 | Wire the SystemNix port (TODO #183) and resolve the pma push stall (TODO #272) | Medium | S | Cross-repo |
| 23 | File the seven library feedback drafts after re-verification (TODO #214) and the Starlight/MDX report (TODO #375) | Low | S | Upstream |
| 24 | Add cosign and attestation verification to the smoke job (TODO #303, #304) | Medium | S | Release |
| 25 | Move the strict erraudit gate into CI (TODO #251, needs a read token) | Medium | S | CI |
| 26 | Bump the hyperframes pin to 0.9.65 and re-render for parity | Low | M | Website |
| 27 | Commit a Nerd Font subset for the video's Waybar glyphs, or accept the SVG stand-ins in `STORYBOARD.md` | Low | S | Website |
| 28 | Tighten the terminal scene's wrapped `waybar` line and fill the tracking scene in the next video refresh | Low | S | Website |
| 29 | Re-baseline the Lighthouse budgets when a build trips one | Low | S | Website |
| 30 | Add the shuffle battery below load 40 to the pre-tag gates in `RELEASING.md` | Medium | S | Release |
| 31 | Turn the globals scan into a linter and offer it to BuildFlow (or `cmdguard`'s lint set) | Medium | M | Tooling |
| 32 | A pure-Go pin that reads the mp4's `mvhd` duration and compares it with the schema | Low | S | Quality |
| 33 | Rebuild the buildflow binary (TODO #330) so the freshness advisory stops | Low | S | Tooling |
| 34 | Run the ten-library review across the other Go services (TODO #298) | Low | L | Fleet |
| 35 | `repo`-ify `mkdrafts.py` so enumeration PRs get distinct subjects (TODO #326) | Low | S | Tooling |
| 36 | Follow up on the EMEET link request if it stays unanswered (TODO #367) | Low | S | Email |
| 37 | Execute the accessibility and real-device checklists (TODO #200) | Medium | M | Quality |
| 38 | Make `sync` reconcile speeds and track mode once #166 pins the readback (TODO #182) | Medium | S | Daemon |
| 39 | Device owners: Piko Dual (#206), fixed-lens models (#216), Piko labels (#217), issue #6 (#154) | Medium | S | Hardware |
| 40 | Re-run the library utilization reviews whose re-review triggers fired (the lists at the end of `docs/review/libs/*.md`) | Low | M | Fleet |
| 41 | Section (f) is harvested by construction: `docs-gates freshness` binds every item to a living `TODO_LIST.md` / `ROADMAP.md` row (PASS at 16:25 CET), so there is nothing new to route; strike what you decline | Low | S | Documentation |
| 42 | Annotate this report's open items inline when they close (the docs ritual) | Low | S | Documentation |

## g) Questions I can not answer myself

1. **The orphaned browser.** A Playwright headless Chromium (PID 70087, parent PID 1, started about 2026-12-21, cwd `/home/lars/.cache/altahq-ui-ux/closeout`) has run for eight days and took up to 50 percent of a core for most of that time. It belongs to another project of yours, so I left it. May I kill it, or is it there on purpose?
2. **The load-sensitive SSE test.** `TestSSEEndpoint_BurstCoalescesIntoOnePanelPatch` reads its initial patch and its three-event burst under one 3 s request deadline. It is the only test that fails when this box's load exceeds its 32 cores (3 of 10 seeds in the last battery), and your local BuildFlow coverage step runs shuffled tests here. Your `AGENTS.md` rule says never to widen such a deadline. Do you want it kept strict (a loaded box is not evidence, as documented now), or may its deadline scale with the load-to-core ratio so local runs stop going red for the environment?
3. **The foreign BuildFlow run.** On 2026-12-28 at about 15:20 CET a `buildflow --fix --build-mode=full` ran in this repo from another session: it deleted the `home-manager,` argument of the flake's `outputs` pattern and the `goreleaserVersion` fact, regenerated `.golangci.yml` and `templates_templ.go`, and bumped the `home-manager` input. Was that you (manually or scheduled), and when does it run again? If it is scheduled, should its fixers be told to leave `flake.nix`, `.golangci.yml` and `templates_templ.go` alone in this repo, or should I add a post-run guard script?

**Waiting for instructions.** Not done on purpose: any push, any release, any kill, the archive of older reports, and the three decisions of section (g). Section (f) needs no harvest: `docs-gates run .` is PASS at 16:25 CET with every item bound to a living row.
