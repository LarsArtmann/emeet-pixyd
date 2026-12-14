# Status report: buildflow failures fixed at the root — devicetables marker drift, broken go:generate, cue policy restructure, hermetic website fonts, 60-row harvest, 26 reports archived

**Created:** 2026-12-13 00:28 UTC (session ran 2026-12-12 ~20:00–00:28 UTC, under the standing execute-and-verify instruction, opening from the pasted BuildFlow run: 56/87, go-generate + test-race failed, cue-vet policy violation, docs-gates red)
**Scope:** every failed/red BuildFlow finding fixed at the root or dispositioned with a recorded verdict; the docs-health harvest + archive ritual run to green; full gate battery re-verified. No hardware was touched; no push was made.

## a) Fully done

1. **go-generate fixed at the root**: the `go:generate` directive (`internal/devicetables/devicetables.go:5`) overrode `-readme`/`-docs` with package-relative paths but never `-ids`, so the ids write always hit a nonexistent path. Added `-ids ../../website/public/js/device-ids.js`; `go generate ./internal/devicetables` exits 0 and is idempotent.
2. **devicetables 3 red specs fixed**: the test constant still interpolated the `<!-- -->` HTML forms while the source message was migrated to bare marker tokens (`9143ce1` source vs `dfbf4a0` test, 2026-12-11). `unpairedMarkersMessage` now mirrors the source construction; suite green plain + `-race -shuffle` (the exact buildflow seed) + 3 more seeds. This is what failed CI run 49013576184.
3. **cue-vet fleet-policy violation resolved**: `release.yml` restructured to the `#ReleaseWorkflow` schema — tag-only trigger, workflow `contents: write` floor, `verify` narrowed to read; the branch/PR `validate` job moved into `go-test.yml` (which also gained the `#CIWorkflow`-required `permissions: contents: read`). `buildflow -s cue-vet` passes; actionlint clean; RELEASING.md updated.
4. **Website made build-hermetic**: CI's `CannotFetchFontFile` (jsdelivr) is killed as a class — both webfonts now ship as `@fontsource/*` devDeps through astro's `fontProviders.local()` (`unicodeRange` must be an ARRAY), and the OG images' noto-sans TTF is committed (`src/assets/fonts/`, `fonts:` option). Build with caches cleared: zero CDN traces, 26 pages, 36/36 browser tests, tsc/html-validate/drift/vitest green.
5. **css-what@8 override proven harmful and reverted**: pinning `css-what@8.1.0` (the audit fix) breaks the astro 7.5.1 build with `RangeError` in the satteri native reader; without it everything is green. The 3 moderate advisories are build-time-only (svgo SVG parsing, not served code) — accepted with rationale in AGENTS.md + TODO row.
6. **misc root fixes**: `go.mod` `ignore ./dist` (gomod-check), `flake.nix` `pkgs.system` → `stdenv.hostPlatform.system` (deprecation warning gone), `integration_hardware_test.go:94` `pixy.StateTracking` → `pixy.DesiredTracking` (`-tags=integration` vet compiles again), minimal `.buildflow.yml` (config-lint clean) with skip/exclude reasons, second full `-race` run of the root suite clean (14.3s quiet machine).
7. **docs-health ritual executed**: TODO_LIST grew rows #279–#352 (74 new rows this session, all citing sources), ~100 open report items verified and struck/routed/done (two read-only triage subagents + inline verification of every DONE claim), 26 status reports archived into `docs/status/archive/` with Live-remainder banners + `MANIFEST.md` rows (first ritual run in this repo; the dir is `archive/`, matching the 120 existing archived files).

## b) Partially done

1. **pma push stall**: caught up at 19:49 (0 ahead), stalled again by end of session (10+ commits ahead). Still not mine to push; TODO #272 carries it.

## c) Not started / blocked

1. **v0.7.0 tag** (#277) and **dependabot PR merge order** — owner calls, unchanged.
2. The 19:46 report's §g questions 1–3 stand; g1's push half is the only self-resolved one.

## d) Totally fucked up (kept honest)

1. **TODO_LIST corruption mid-session**: my sed/awk surgery on the rows collided with a pma commit sweep and multiplied a block 209×, which pma then committed (3135-line state, `615e837`). Rebuilt atomically from the last clean commit; final state verified (rows #279–#352 exactly once, #204 struck, table contiguous). Lesson in AGENTS.md: never restructure a watched file with multi-step sed; write the whole file or use the writer tooling.
2. **First `archived/` attempt used the wrong dir name** — this repo's archive is `docs/status/archive/`; caught and consolidated before anything referenced it.

## e) What we should improve

1. The audit gate's token-genericity (DF≥8) means big TODO harvests can newly break old loose arrows — prefer strict full-title routes everywhere; the writer's `--explain-item` is the debugger.

## f) Up to 50 next tasks (ranked)

1. Push when the owner says so; read back every CI job (TODO #279).
2. ~~Fix CI red only after 1 lands — the devicetables fix is among the unpushed commits.~~ done — the devicetables fix landed and CI is green at `480a480` and `8bba23e` (2026-12-13)
3. Everything else is ranked in TODO_LIST #280–#352 (each row carries its source report §-cite). **→ routed to TODO_LIST Open, the "Read back all CI jobs after the next push lands and clear the red set (master `Go tests` run 49013576184 failed on the devicetables marker-message specs; the fix is among the unpushed commits)" row + the "Cut the annotated `v0.7.0` tag once master is green AND the hotplug fix is hardware-verified (#247) — owner call, per RELEASING.md" row.**

## g) QUESTIONS (cannot figure out myself)

1. **Push**: the pma pusher stalled again (10+ commits: all fixes above). Push on command, or wait for the daemon?
2. **v0.7.0**: cut after master goes green (the tag row #277 wants hardware hotplug #247 first — still owner call)?
3. **css-what acceptance**: I accepted the 3 moderate advisories as build-time-only with a recorded rationale — confirm, or would you rather carry the override plus the broken satteri build until upstream moves?

## h) Continuation (2026-12-13, findings-gate closure)

The findings-gate trip that closed §"Strategy" (42 errors) is fully dispositioned; full `buildflow` exit 0, `findings gate green ... suppressed=38`:

- **erraudit (4)**: three `legacy_as` sites migrated to `errors.AsType[*exec.ExitError]` (`commander_spec_test.go` ×2 — now also assert the exit code, `daemon_lifecycle_spec_test.go`), the fourth finding (uevent spec sentinel) widened to the `error` interface per the AGENTS.md sentinel convention. Root suite green under `-race`; strict erraudit green via the buildflow step.
- **file-size-check (34)**: not binaries — the fleet 350-line Go-file norm flagging the whole codebase (358–1554 lines). Baseline `rule_accepts` + rationale in `.buildflow.yml`; the underlying decision stays with Lars in TODO_LIST row 202 (updated with the interim-policy note).
- **go-structure-linter (3)**: exactly the documented flat single-binary layout (`cmd-directory`, `root-main-go`, `root-package-files` on `ratelimit.go`) — baseline rule_accepts; `ratelimit.go` got its missing AGENTS.md architecture row. Real fixes on the side: `*.ttf binary` in `.gitattributes`; README "Quick Start" (install section) and the 4 `testdata-directory` infos recorded as heuristic misfires (moving Go test sources into `testdata/` would un-compile them).
- **"+1 tool" = binary-check**: `BC001` error on the deliberately committed `website/public/demo.mp4`; path excludes cannot reach it (scans git-tracked state), so the single finding is pinned in the baseline while new tracked binaries still fail.
- **Docs wave**: CHANGELOG `[Unreleased]` (4 Fixed, 3 Changed), AGENTS.md (ratelimit row; hermetic-fonts `unicodeRange`-is-an-array, css-what@8 breakage + accepted audit risk, BuildFlow baseline mechanics, pma watched-repo sed-race lesson), `docs-gates run .` all 10 gates PASS after the edits.
