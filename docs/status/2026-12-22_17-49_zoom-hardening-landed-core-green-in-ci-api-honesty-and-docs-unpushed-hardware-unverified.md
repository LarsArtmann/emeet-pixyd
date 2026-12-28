# Status Update: Zoom Hardening Landed, Core Green in CI, API Honesty and Docs Unpushed, Hardware Unverified

**Created:** 2026-12-22 17:49 CET
**Scope:** this session only (the zoom hardening work and what I noticed while doing it). No unrelated research, by instruction.
**Repo state at report time:** `master` at `8f62f9f` (2026-12-22 13:26:49 CET), working tree clean, **16 commits ahead of `origin/master` (`d546244`, 11:22:03 CET)**, 15 files, +218/-84.
**Live daemon at report time:** pid 3526980 runs `/nix/store/csr1jvv1h3278nkvf1rpy5w4dpxh3ng5-emeet-pixyd-5bc7e5dc9b139478f3a4d027532745babca191cf/bin/emeet-pixyd` (commit `5bc7e5d`, older than master). The zoom hardening is NOT live.
**Hardware:** no PIXY attached (`lsusb` shows no `328f` device).

## Scope line: what this report verified, and what it did not

**Verified in this session, with the artifact named:**

| Claim | Evidence |
| --- | --- |
| Full race suite green on the final code | `nix develop --command bash -c 'GOWORK=off go test -race -count=1 ./...'` (background job 086, ~13:05 CET): `ok` root 27.014s, `internal/devicetables` 1.092s, `internal/pixy` 1.267s, `TEST_EXIT=0`. Build and vet passed in the same job. Ran before the last doc-only edit (`quick-start.mdx`); the doc drift pins were re-run after it (`-run "TestWebsite\|TestChangelog\|TestFeatures\|TestReleaseNotes\|TestDeviceTables\|TestDeviceRegistry\|TestNix\|TestOpenAPI\|TestPackaging"`: `ok` 0.289s). |
| Lint clean on a clean cache | `~/.cache/golangci-lint` trashed, then `GOWORK=off golangci-lint run --timeout 10m ./...` (job 08C, ~13:20 CET): `0 issues.`, `LINT_EXIT=0`. |
| Strict error audit clean | `erraudit ./... --type-aware --enforce-go-error-family --enforce-samber-oops --enforce-generic-return`: `No violations found!` (~13:00 CET, before the `quick-start.mdx` edit, which touches no Go). |
| Templates and formatting in canonical form | `templ fmt` + `templ generate` produce no diff; `nix fmt`: `formatted 151 files (0 changed)`. |
| Web UI unit suite | `tests/webui`: `corepack pnpm test`: 7 files, **102 passed** (10 new keyboard-zoom cases). |
| Website builds with the changed pages | `corepack pnpm run build`: 26 pages, exit 0 (re-run at 13:27 after the quick-start edit). `check:drift`: `all-source: OK (174 checked)`, `links: OK (898 checked)`. |
| Flake evaluates and the package builds | `nix flake check --no-build`: `all checks passed`; `nix build .#emeet-pixyd --no-link`: exit 0 (job 090, ~13:25 CET). No stray `result` link. |
| Mutation check has teeth | Nine fixes broken one at a time, nine caught, sources restored byte for byte (sha256 against the pre-mutation snapshot). `git log -S'MUT-ORIG'` is empty and every mutated line in `HEAD` is the original: **no mutant ever reached a commit**. |
| Core of the work is on origin and green in CI | `git show origin/master:ptz.go` carries `readbackPTZ`, `currentPTZ`, `ptzUnit`; `gh run list --limit 8`: `Go tests` success (run 51033186150, 7m54s) and `Nix` success (run 51033186280) on the master push at 11:23 CET. |
| `flake.nix` repair is on origin | `git show origin/master:flake.nix \| grep -c "sha256-AAA"` = 0. |

**NOT verified here, and why:**

- **CI on the last 16 commits.** They are unpushed. The API honesty change (`api.go`), two test files, the regenerated OpenAPI outputs and every doc edit of this session have never been through `Go tests`, `Nix` or `Website build`. Locally green only.
- **Anything on real hardware.** No PIXY attached. The settle timing (500 ms interval, 8 s cap), the `%` zoom label and the `preset push` zoom scale are assumptions (TODO #382, #166).
- **Flakiness of the new readback tests.** They use real timers. Green on four `-race` runs and the mutation runs; never under `-shuffle`, `-count>1` or deliberate load.
- **Website browser gates.** `pnpm test:e2e` (Playwright) and `html-validate dist` were not run this session; only build, drift guards and unit tests.
- **`goreleaser` snapshot and the fuzz loop** were not re-run on the final tree.
- **The live daemon's behaviour.** Only its binary path was read.
- **The failed `Nix` run on the dependabot branch** `go_modules/minor-and-patch-3afa93b54a` (seen in the run list at 17:45 CET). Not investigated.
- **The intent of the foreign edits** another session made (`website/pnpm-workspace.yaml`, `website/pnpm-lock.yaml`, `integration_privacy_hardware_test.go`). I did not touch or review them.
- **Which commit first carried the failing `TestPTZAxisUnit`** (see d-5). `git log -G` did not find the unit-label commit.
- **Whether an auto-push mechanism exists.** Not investigated; pushing is the owner's call.

## TL;DR

Zoom and its sibling axes no longer report a guess. A failed position read is an error, a relative step builds on the last commanded position, the settle readback never shows a mid-travel value, reads and recalls are clamped, and `GET /api/ptz` says "unknown" instead of inventing a home position. 47 new Go tests, 10 new vitest cases, a 9-for-9 mutation check, and every local gate is green.

Two things are not finished. The last 16 commits (the API honesty change and all docs) sit unpushed since 13:26 CET, so CI has not seen them. And nothing is verified on hardware: no PIXY was attached.

One thing went wrong that was not mine: a concurrent `buildflow --fix` from another session zeroed both `templPinned` hashes in `flake.nix`, the auto-commit daemon committed the placeholder, and `nix develop` was dead for about ten minutes until I restored the values.

## Self-review

### What I forgot

1. **`TestPTZAxisUnit` still expected `x` after I switched the zoom unit to `%`.** I found it only when a lint fix made me run the focused tests. Until `5078357` (11:14 CET) master carried a failing test, because the daemon's commit gate is `go build` + `go vet` only.
2. **I ran build and vet after the "polish" edits, not the tests.** Same root cause as 1: the suite that would have caught it was not run in the step that changed the constant.
3. **I wrote the API description before the test.** The `savePreset` description claimed the code `ptz.position_unknown`; the real answer is `preset.position_unknown`. Writing the pinning test exposed it.
4. **The mutation script had no `trap` restore and ran inside the watched tree.** Had a mutant compiled and the daemon swept in that window, master would carry a broken readback. It did not happen; it could have.
5. **The first draft of the script left `ptz.go` mutated** (`if true {` at line 436): I launched the run in the same batch as the write that failed. The tree was build-broken for about a minute.
6. **`FEATURES.md` still says "Last code-verified: 2026-12-14"**, although I re-verified and edited its rows today.
7. **Section (f) below is not harvested.** Only TODO #382 exists; the other items live in this file.
8. **The mutation harness lives in `/tmp`**, which is wiped; nothing reusable is committed.

### What I could have done better

- **Order: pin, then document.** Every claim in a description or guide should come from a test that already passes.
- **Mutate a scratch copy, never the working tree**, with `trap restore EXIT`, a sha256 gate before and after, and a compile check per mutant so "did not compile" is never reported as "survived". Three of nine mutants in my first proper run did not compile and I mislabeled the result "6 of 9".
- **Read a helper before replacing it.** Swapping `postPTZSignals` for `postZoomBody` to satisfy `bodyclose` sent the wrong body shape and broke the zoom web tests until `postZoomSignal` existed.
- **No `sed -i` renames in a watched repo.** The `readPosition` to `reportedPosition` rename left `errPTZPositionUnknown` behind for a minute and broke the build.
- **Two helpers only accept `CommandResult`** (`notError`, `expectError`); I misused them on `error` values twice before writing the checks inline.
- **Check the push state earlier.** I assumed the earlier "master == origin/master" still held. It has not since 11:22.

### What I can still improve

Items 5, 14 to 24 and 30 to 32 of section (f): deterministic readback tests, a visible "position unknown" state in the panel, observability for an unreadable camera, a committed mutation harness, a closing PTZ post helper, and the doc gaps.

## a) FULLY DONE

All items are committed on `master` by the auto-commit daemon. "Pushed" means the commit is in `origin/master` (`d546244`).

| # | What | Evidence | Where |
| --- | --- | --- | --- |
| a-1 | A failed or incomplete position read is an error (`ptz.read_failed`, `ptz.read_incomplete`, both Transient) and never a zero position; every parsed axis is clamped | `TestParsePTZValues_*` (4 tests) | `ptz.go`, `deps.go`; pushed |
| a-2 | A relative step builds on the last commanded position; with no known position it refuses with `ptz.relative_position_unknown`; an absolute move works regardless and reads the other axes once after the write | `TestZoomCommand_*` (9 tests) | `ptz.go`, `errors.go`; pushed |
| a-3 | Settle readback: polls until the moved axes reach the target or stop changing (8 s cap), never shows a mid-travel value, a newer move drops the older readback; `center` and `preset load` use it for all axes | `TestZoomReadback_*` (7), `TestCenterReadback_*`, `TestPresetLoadReadback_*` | `ptz.go`, `main.go` (`ptzMoveGen`); pushed |
| a-4 | `preset save` stores the commanded position or refuses with `preset.position_unknown`; `status` prints `pan=? tilt=? zoom=?` when the position is unknown | `TestPresetSaveZoom_*` (2), `TestStatusLine_*` (2) | `commands.go`, `device.go`; pushed |
| a-5 | Zoom labelled `%` (was `x`); sliders carry `aria-label` and `aria-valuetext`; holding a zoom key at the limit sends no request | `TestZoomUnit_IsShownInPercent`, `TestWebPanel_ZoomSliderShowsPercentAndItsName`, 10 vitest cases | `templates.templ`, `static/app.js`, `ptz.go`; pushed |
| a-6 | `GET /api/ptz` answers 503 `ptz.position_unknown` when online without a position; a move's `ptz` is omitted then; operation descriptions corrected; OpenAPI JSON, YAML and the reference page regenerated by the generator | `TestAPI_Zoom*`, `TestOpenAPI_*`, `TestAPI_*` green under `-race`; contract suite | `api.go`, `website/public/openapi.{json,yaml}`, `reference/http-api.mdx`; **local only** |
| a-7 | `flake.nix` `templPinned` hashes restored after the concurrent BuildFlow run zeroed them; devShell builds (`templ v0.3.1100`, `go1.27.4`, `golangci-lint 2.16.0`) | `nix develop --command ...` output; origin has 0 placeholders | `flake.nix`; pushed |
| a-8 | Lint findings fixed (two `bodyclose`, `gocognit`, `prealloc`, an always-POST parameter on `doSSE`) | clean-cache lint `0 issues` | test helpers; pushed and local |
| a-9 | Docs: `CHANGELOG.md` (Changed and Fixed), `FEATURES.md` rows, `TODO_LIST.md` (#382, checklist, Updated line), `AGENTS.md` (position belief in the PTZ bullet, the hash repeat in the flake gotcha), `docs/DOMAIN_LANGUAGE.md`, `docs/hid-protocol.md`, website guides `ptz-control`, `web-ui`, the `status` sample in `quick-start` | website build + drift guards green; doc pins green | **local only** |
| a-10 | Test count of the work: 47 Go tests (21 `zoom_test.go`, 9 `zoom_readback_test.go`, 12 `zoom_web_test.go`, 5 in `internal/pixy`) and 10 vitest cases | counted with `grep -c "^func Test"` | pushed and local |

## b) PARTIALLY DONE

| # | What works now | What remains open | Blocker | Effort |
| --- | --- | --- | --- | --- |
| b-1 | The zoom hardening in code and tests | Hardware verification: intermediate readings while the motor travels, travel time against the 8 s cap, exact echo of the commanded value, whether 100 to 150 is a percentage (#382) | No PIXY attached | S once attached |
| b-2 | The JSON API is honest about an unknown position | `GET /api/status` carries no position and no "known" flag; a bar widget needs a second request | none | M |
| b-3 | The CLI and the API both refuse instead of guessing | They name different codes for one failure: the CLI prints the call-site code (`preset.position_unknown`), the API the cause (`ptz.position_unknown`). That is the documented cause-code rule, but a user comparing both sees a mismatch | a one-line decision, not taken | S |
| b-4 | The panel never shows a value outside the range | When the position is unknown the sliders silently show home (100 %) with no hint that it is a placeholder | none | S |
| b-5 | Readback tests are green | They wait on real timers (500 ms steps); deterministic under load is unproven, and they cost seconds of the 27 s root suite | none | S to stress, M to make them deterministic |
| b-6 | Guides and reference are updated and build | `FEATURES.md` "Last code-verified" header not bumped; architecture overview has no position-belief paragraph; README and landing copy not checked for zoom claims | none | S |
| b-7 | TODO #382 tracks the hardware block | The other 40-odd items of section (f) are not in `TODO_LIST.md` or `ROADMAP.md` | this report was written under "wait for instructions" | S |
| b-8 | Mutation check passed 9 for 9 | The harness is in `/tmp`, has no `trap` restore, ran in the watched tree, and cannot tell "did not compile" from "survived" | none | M |

## c) NOT STARTED

| # | What | Why not | Priority |
| --- | --- | --- | --- |
| c-1 | Push the 16 local commits | I never push without the owner's word | **Critical**: CI has not seen the API change or the docs |
| c-2 | Redeploy the live daemon (runs `5bc7e5d`) | Host-level change; owner's call | High |
| c-3 | Observability for an unreadable camera: a metric, a rate-limited warning, a degraded reason | Not in the request; noticed as a gap while making reads honest | Medium |
| c-4 | Browser coverage for keyboard zoom and `aria-valuetext` (Playwright) | vitest covers the handler only; Playwright not run this session | Medium |
| c-5 | Fuzz target for the `v4l2-ctl` output parser | Not in the request | Medium |
| c-6 | Cross-repo guards: BuildFlow fixer, daemon commit gate, lesson in crush-config | Other repositories; needs the owner's direction | High |
| c-7 | `goreleaser` snapshot, website e2e, `html-validate`, fuzz loop on the final tree | Not run this session | Medium |

## d) TOTALLY FUCKED UP

| # | What is broken or was broken | Severity | Root cause | State |
| --- | --- | --- | --- | --- |
| d-1 | **16 commits unpushed for over four hours** (commits 11:33 to 13:26 CET, report at 17:49). The API honesty change, the regenerated contract and all docs exist only on this machine | Medium: nothing lost, but unshared and unproven in CI | Unknown why no push happened after 11:22; the push mechanism was not investigated | **Open** |
| d-2 | `flake.nix` carried a placeholder hash on master (`1f7a8a5`): `nix develop` dead from about 10:57 to 11:07 | High for anyone opening a shell in that window | A concurrent `buildflow --fix --build-mode=full` from another session re-derived two hashes at once and wrote `sha256-AAA...=` into `templPinned.src.hash` and the daemon vendor hash into `templPinned.vendorHash`, then exited. Second occurrence in nine days (`eeec82b`, 2026-12-13) | Fixed by me, pushed. **CI is blind to it**: neither `nix flake check --no-build` nor `nix build` builds `templPinned` |
| d-3 | `ptz.go` left mutated by my draft script (`if true {`, line 436); tree did not build for about a minute | Low: never committed | I launched the script in the same batch as a write that had failed, and its restore did not match the file | Fixed. `git log -S'if true {' -- ptz.go` is empty |
| d-4 | Master carried a failing `TestPTZAxisUnit` until `5078357` (11:14 CET) | Low: one unit test | I changed the unit without its test; the daemon gate is build and vet only | Fixed |
| d-5 | Build broken for about a minute by the typo `errPTZPositionUnknown` | Low: never committed | An unverified `sed -i` rename | Fixed |
| d-6 | Zoom web tests broken for a few minutes by a wrong request body | Low: never committed | Replaced a helper without reading its body shape | Fixed |
| d-7 | The live daemon runs `5bc7e5d`, behind master; the user of this machine does not have the zoom or privacy follow-ups of today | Medium | No redeploy since; known since the 06:36 report | **Open** |
| d-8 | The `Nix` workflow failed on dependabot branch `go_modules/minor-and-patch-3afa93b54a` | Unknown | Not investigated | **Open, not mine** |
| d-9 | Two sessions edited one watched repo at the same time; every commit is "chore: auto-commit N changed file(s)", so who changed what is unrecoverable from history | Medium, structural | No session locking; the commit daemon has one heuristic message for everyone | **Open** |

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Suggested fix |
| --- | --- | --- | --- |
| e-1 | The auto-commit gate cannot see test-red or nix-placeholder states | Two of today's bad states (d-2, d-4) reached master | Add `TestNixFiles_CarryNoPlaceholderHash` and `TestNixDaemonVendorHash_IsShared` to the daemon gate; run the focused test of any changed constant in the same step |
| e-2 | CI never builds `templPinned` | A broken devShell is invisible to every green check | A flake check that builds the pinned templ derivation |
| e-3 | BuildFlow's hash fixer writes placeholders as results | Two dead devShells in nine days | Restore re-derived hashes on exit (`trap` or journal rollback); never write `sha256-AAA...=` |
| e-4 | No guard against a `--fix` run in a repo with another session's dirty tree | Cross-session damage | A lock file or a "dirty tree" refusal |
| e-5 | Readback timers are hard-coded | Real-time tests, flake risk under load, slower suite | Inject delay, interval and timeout; fake clock in tests |
| e-6 | An unreadable camera is invisible at default log level (`slog.Debug`) | Users see home values and no explanation | Rate-limited warning, a counter, a degraded reason, a panel hint |
| e-7 | `postPTZSignals` returns an open body; `notError` and `expectError` take only `CommandResult` | Two lint findings and two misuses today | A closing post helper and `error`-typed require helpers |
| e-8 | Mutation checks are ad hoc | A good technique that leaves no reusable tool, run in a dangerous place | A committed harness on a scratch copy with restore trap and compile check |
| e-9 | The CLI and the API print different codes for one wrapped failure | Confusing when comparing surfaces | Decide once and write it into the error-handling rule |
| e-10 | "Pin, then document" is not a written rule here | One wrong claim in an API description today | Add to the AGENTS.md write discipline |

## f) Up to 50 things to get done next

Ranked by impact. Effort: S under 30 min, M 30 min to 2 h, L over 2 h. "Owner" marks an item that needs the owner's word.

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Push `master` (16 commits) and read the `Go tests`, `Nix` and `Website build` runs to green (owner) | Critical | S | Verification |
| 2 | Hardware session for #382: sample `zoom_absolute` every 100 ms during a 100 to 150 move; confirm intermediate readings, travel time under 8 s, exact echo; tune or record | Critical | S | Verification |
| 3 | Confirm the zoom scale's meaning from the EMEET STUDIO specimen (slider label strings under `~/specimens/emeet-studio/`) before trusting `%` | High | S | Research |
| 4 | Redeploy the live daemon so master's zoom and privacy fixes reach the running service (owner) | High | S | Deploy |
| 5 | Verify the `preset push` zoom scale and the `speed zoom` unit in the same hardware session (#166, #138, #141) | High | S | Verification |
| 6 | Stress the readback tests: `-count=20`, `-shuffle=on`, once under deliberate load; record the result | High | S | Quality |
| 7 | Make the readback timers injectable and convert `TestZoomReadback_*` to a fake clock | High | M | Quality |
| 8 | Add the nix placeholder and hash-sharing tests to the auto-commit gate (daemon repo) **→ routed to TODO_LIST.md, the "Extend the auto-commit gate beyond" row** | High | S | Build |
| 9 | Add a flake or CI check that builds `templPinned` | High | S | Build |
| 10 | Fix BuildFlow's hash fixer to restore what it re-derives on exit **→ routed to TODO_LIST.md, the "File the nix-hash-fix placeholder-repair gap upstream" row** | High | M | Build |
| 11 | Commit a mutation harness that runs on a scratch copy with a restore trap, a sha256 gate and a per-mutant compile check | Medium | M | Quality |
| 12 | Panel: show a visible "position unknown" hint instead of silent home placeholders | Medium | S | Feature |
| 13 | `GET /api/status`: additive `ptz` and `ptzKnown` fields with contract tests and regenerated document | Medium | M | Feature |
| 14 | Rate-limited warning after N consecutive position-read failures (`warnLimiter`) | Medium | S | Quality |
| 15 | OTel counter for failed position reads and a gauge for the unknown-position state | Medium | S | Feature |
| 16 | Degraded reason "camera position unreadable" in panel and health after N seconds | Medium | M | Feature |
| 17 | Protect sliders from the settle-broadcast morph while being dragged; add a browser spec | Medium | M | Bug risk |
~~| 18 | Fuzz target for the `v4l2-ctl` output parser; update the CI fuzz list **→ routed to TODO_LIST.md, the "Add a fuzz target for the" row** | Medium | S | Quality |~~ done at `0b34c64`
| 19 | Playwright panel spec: keyboard zoom at the limit sends nothing, held key steps, `aria-valuetext` is `120%` | Medium | S | Quality |
| 20 | Run `pnpm test:e2e` and `html-validate dist` on the final tree | Medium | S | Verification |
| 21 | Run `goreleaser release --snapshot` on the final tree | Medium | S | Verification |
| 22 | Investigate the failed `Nix` run on the dependabot Go modules branch | Medium | S | Build |
| 23 | Confirm the foreign `pnpm` and `integration_privacy_hardware_test.go` edits were intended and that `pnpm install --frozen-lockfile` passes | Medium | S | Verification |
| 24 | CLI exit codes for failed commands (#371) so scripts can detect the new refusals | Medium | S | Feature |
| 25 | Decide and document the CLI-versus-API code rule for wrapped failures | Low | S | Documentation |
~~| 26 | Waybar: add a position line to the tooltip | Low | S | Feature |~~ done: waybar.go waybarPosition (pan and tilt ride the Waybar JSON output, omitted while unknown; TODO #333 closed 2026-12-25 with the `auto`/`pan`/`tilt` fields; the tooltip text itself carries no position line)
| 27 | Replace `postPTZSignals` with a closing helper | Low | S | Cleanup |
| 28 | Add `error`-typed `requireNoError` and `requireError` helpers | Low | S | Cleanup |
| 29 | Track readback goroutines in a WaitGroup and stop them on shutdown | Low | S | Quality |
~~| 30 | Bump the `FEATURES.md` "Last code-verified" header to 2026-12-22 | Low | S | Documentation |~~ done: FEATURES.md "Last code-verified" header (now 2026-12-26, past the requested 2026-12-22)
| 31 | Architecture overview page: add the position-belief and readback model | Low | S | Documentation |
| 32 | Check README and landing copy for zoom claims against the new behaviour | Low | S | Documentation |
| 33 | OpenAPI: a second 503 example for `getPTZ` (`ptz.position_unknown`) beside the offline one | Low | S | Documentation |
| 34 | `status`: add a hint line when the position is unknown ("an absolute move works") | Low | S | Feature |
| 35 | Screen-reader check of the zoom slider (part of #200) **→ routed to TODO_LIST.md, the "Execute the accessibility + real-device checklists" row** | Low | S | Verification |
| 36 | Property test: N relative steps of k from a known base land on `clamp(base + N * k)` over random scripts | Low | S | Quality |
| 37 | Zoom slider on narrow screens: confirm the 50-step range is usable by touch | Low | S | Feature |
| 38 | Harvest this section into `TODO_LIST.md` and `ROADMAP.md` | Medium | S | Documentation |
| 39 | Record the cross-project lesson (concurrent `--fix` in a watched repo) in the crush-config lessons file | Low | S | Documentation |
| 40 | Archive ritual for `docs/status` when the live count passes the cadence threshold (11 live, 12 with this report) | Low | S | Documentation |
| 41 | Session locking or per-session branches so two sessions can share a watched repo | Medium | M | Build |
| 42 | Release: cut the next version once the work is pushed and hardware-verified (owner; `RELEASING.md`, `changelog.yaml`, metainfo release line) | High | M | Release |

## g) Questions I cannot answer myself

1. **Push.** `master` has been 16 commits ahead of `origin/master` since 11:22 CET, and I never push without your word. Push now, or is something supposed to push on its own that I should not preempt?
2. **Zoom scale.** Do you know from the official EMEET STUDIO app or the product page whether the 100 to 150 range is shown as a percentage or as a magnification such as 1.0x to 1.5x? I labelled it `%` from the control's value range alone. If you do not know, I will read the specimen's interface strings next.
3. **Live redeploy.** The running daemon is still `5bc7e5d`, so this machine does not have today's zoom or privacy follow-ups. Switch the system to today's master now, or hold until the hardware verification (#382) is done?

---

_Report written under "wait for instructions": no push, no commit, no deploy, no harvest was performed after it._
