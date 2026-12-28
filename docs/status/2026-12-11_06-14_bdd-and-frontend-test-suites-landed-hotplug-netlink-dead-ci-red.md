# Status report: BDD suites and frontend tests landed across daemon and website, hotplug fast path confirmed dead, CI red on three causes

**Created:** 2026-12-11 06:14 CET (`date` run at 06:14:26, report written until about 07:00)
**Scope:** the task "Make sure we have SUPERB bdd-testing coverage! As well as superb frontend testing!", run as a manager session: one item per Z.ai subagent, max four in flight, single verification commands run by the manager. This report covers the continuation session of 2026-12-10 20:30 to 2026-12-11 07:00 and the state its handoff summary described. It reports this session's work and what the session noticed. Nothing else in the project was audited.

## Scope line: what this report verified, and what it did not

**Verified at report time (repository root unless noted, HEAD `f22f809` at 06:52, working tree clean at that moment):**

- `git rev-parse --short HEAD` printed `087b994` at 06:20 and `f22f809` at 06:52. `git rev-list --left-right --count @{u}...HEAD` printed `0 23` at 06:20: 23 local commits not pushed.
- `nix develop -c bash -c 'GOWORK=off go test -count=1 -coverprofile=/tmp/emeet-cover2.out ./...'` at 06:23: `ok` for all three packages. Coverage from `go tool cover -func`: root **81.3%**, `internal/devicetables` **95.2%**, `internal/pixy` **97.9%**, **total 83.1%**. No race detector in this run.
- Ginkgo spec counts by verbose dry run (`go test -v -count=1 -run '^Test' <pkg> -args -ginkgo.dry-run`) at about 06:58: root **269**, `internal/pixy` **375**, `internal/devicetables` **81**, 725 in total. The root count includes the two in-flight files of section b).
- `cd website && pnpm exec vitest run` at 06:42: **9 files, 182 tests passed**.
- `cd tests/webui && pnpm test` at 06:31: **6 files, 89 tests passed**.
- `erraudit ./... --type-aware --enforce-go-error-family --enforce-samber-oops --enforce-generic-return` at about 02:50: **exit 2, 5 violations** (d4).
- Live kernel check at 06:38: a probe in `/tmp` (stdlib `syscall`, netlink `NETLINK_KOBJECT_UEVENT`, group 1) listened while `sudo sh -c 'echo add > /sys/class/mem/null/uevent'` ran. It captured one frame: `"add@/devices/virtual/mem/null\x00ACTION=add\x00DEVPATH=/devices/virtual/mem/null\x00SUBSYSTEM=mem\x00SYNTH_UUID=0\x00MAJOR=1\x00MINOR=3\x00DEVNAME=null\x00DEVMODE=0666\x00SEQNUM=117975\x00"`. Fields are NUL separated. The probe directory was trashed afterwards.
- CI, read back at 06:20 with `gh run list --limit 14` and `gh run view <id> --log-failed` (details in d2): latest push 2026-12-10T23:05:12Z, "Website build" failure, "Go tests" failure, "Nix" success, "Release" success. CI Go is `go1.27.4` ("Successfully set up Go version 1.27"). Local `nix develop -c go version` prints `go1.27.4` too.
- `nix develop -c golangci-lint run --timeout 30m .` (root package only) at about 01:10: `0 issues.` Later worker runs of the same command: `0 issues` at about 05:10, then `1` issue in `daemon_lifecycle_spec_test.go:567` caused by a worker's edit in progress.

**Evidence from worker runs that I did NOT repeat at report time (timestamps are the workers'):**

- Root Ginkgo suite under `-race`: 236 of 236 specs passed, race-clean, 13.66 s (worker run, about 05:40); 234 of 234, 8.5 s (another worker, about 03:00). The tree has changed since (two in-flight files), so "race-clean" is NOT proven for `f22f809`.
- Daemon web UI browser suite (`go test -tags=e2e -run '^TestWebUIE2E$'`): 12 of 12 Playwright tests passed at about 21:30, with a PATH shim logging 13 ffmpeg invocations, all naming the fake device path, none naming `/dev/video`.
- Website browser suite: 23 of 23 passed against a fresh build at the handoff of the previous session. Not run since.
- Each website unit file: `tsc -p . --noEmit` exit 0 and a mutation proof reported by its worker. My own `tsc` run at 00:57 exited 0, before `data.test.ts` and `components.test.ts` existed.

**NOT verified here:**

- No CI run exists for the current tree. All 23 unpushed commits are untested in CI.
- Whole-module lint (`golangci-lint run ./...`), `nix build .#emeet-pixyd`, `nix build .#checks.x86_64-linux.format`, `nix fmt` check, `dprint check`, `go vet ./...` for the whole module: not re-run after the four production edits of this session (`handlers.go`, `commander.go`, `uevent.go`, and `main.go` in flight). The last whole-module lint and nix build passed at the handoff of the previous session, before these edits.
- The coverage gate in CI (70%) and the fuzz target list assertion were not exercised.
- `html-validate`, `check:drift` and the website page-count floor were not re-run.
- The hotplug defect (d1) is proven for the frame format only. I did not observe the running daemon missing a real PIXY hotplug event. The claim "the listener never signals" follows from the captured frame format plus reading `parseUevent`; a plug/unplug on hardware was not attempted.
- The six stdlib vulnerabilities were read from the CI log only. `govulncheck` was not run locally.
- Lint verdicts of workers came from the default golangci cache (the AGENTS.md note asks for a cleared cache; `rm` is forbidden and nobody used a fresh `GOLANGCI_LINT_CACHE` for the final verdicts except one worker).

## Context

- The session started from a handoff: Ginkgo v2.35.0 and gomega v1.44.0 as direct dependencies, bootstraps for three suites, eight spec files in `internal/pixy`, two in `internal/devicetables`, four journey specs in the root package, a Vitest and a Playwright setup for `website/`, and a separate pnpm project `tests/webui/` for the daemon panel's `static/app.js`. Total coverage stood at 79.5% at the handoff (75.2% at task start; both numbers from the handoff summary, not re-measured).
- Z.ai cut two workers with its five-hour limit at about 22:15 on 2026-12-10 (reset 07:29:30). Both files were already on disk. I verified them and resumed the workers on request; both finished later.
- A concurrent session kept editing the same repository (website rework, `internal/devicetables`), and the auto-commit daemon committed every intermediate state and pushed until 00:05. One worker's spec file (`uevent_spec_test.go`) was written on top of another worker's seam by that concurrent session and then reviewed instead of overwritten.
- Machine load stayed between 55 and 166 (`uptime` at 06:23: `load average: 142.39, 166.66, 165.68`). Wall times in this report are inflated by that.

## Self-review: what I forgot, what I could have done better, what I can still improve

**What I forgot**

1. CI. I did not look at CI for about ten hours while the auto-commit daemon pushed every intermediate state. Three unrelated red causes piled up unnoticed (d2), and I learned of the CI content-store bug from CI history after a worker had already fixed it locally.
2. The documented gates. `AGENTS.md` states the strict `erraudit` gate reports 0 violations. I carried that claim for hours until a worker contradicted it; my own run then confirmed 5 violations (d4).
3. The final gates after production edits: whole-module lint, nix build, format check, vet. Four production files changed in this session and none of those gates was re-run on the result.
4. The docs that the task owes: `AGENTS.md`, `CHANGELOG.md`, `FEATURES.md`, `TODO_LIST.md` are untouched.
5. The CI wiring the new suites need: `webui.yml`, the coverage gate (still 70% while the total is 83.1%), the `e2e` lint tag.
6. The wire format. My brief for the hotplug spec told the worker that kernel frames use the newline shape "that `parseUevent` expects". That encoded the production bug into the brief. The worker checked the kernel source and caught it. Lesson: verify an external wire format live before briefing a spec against it.
7. The user's rule "never give a subagent a numbered list". My first six prompts carried numbered coverage lists and numbered verification steps. Later prompts were written in prose.
8. A stray message: I sent "no action needed" to a finished worker by mistake (wrong label), costing one quota call.
9. The plain-test hazard. I closed the real-camera gap only for the browser runner. About 20 plain test files still build daemons on `testVideoDev = "/dev/video0"`; on a machine that has that node, `go test ./...` opens the physical camera through ffmpeg for the stream and snapshot tests.

**What I could have done better**

- Check CI first, then every hour. Every red step had a one-line cause in the log.
- Trim the slow spec earlier. The exhaustive render sweep cost each full-suite race run 200 to 360 seconds for about five hours, and every worker paid it during verification. The trimmed version runs in 1.4 seconds and proves the same boundary.
- Run the hotplug probe at the start of the seam work. It took two minutes and turned a "by inspection" finding into a confirmed defect.
- Verify workers' "lint clean" claims with one clean-cache run per wave instead of trusting default-cache verdicts.
- Queue the production-seam items (runner, uevent, stream, hidraw, V4L2) before more page-level specs. They found three real defects; the page-level specs found one.

**What I can still improve**

- Everything in sections c) and f), starting with the parser fix, the push, and CI green.
- The remaining uncovered production seams: the real hidraw transport (`SendRecv` 19.4%), `parsePTZValues` (30%), `centerCamera` (33%), `writeFrames` (36%, spec in flight), the uevent re-probe branch of `eventLoop` (50%).
- A manager brief template that forces: prose instead of numbered lists, a live check of any external format, one clean-cache lint verdict, and the CI read-back after each wave.

## a) FULLY DONE

Committed by the auto-commit daemon (no manual commits).

| Item | What landed | Evidence |
| --- | --- | --- |
| E2E runner isolated from hardware | `webui_e2e_test.go`: video path under `t.TempDir()`, probe stub pinned to that path and the simulator HID, doc comment states the isolation contract | Go E2E run 12 of 12 at about 21:30; ffmpeg shim log: 13 invocations, 0 naming `/dev/video` |
| Vitest content-store setup | `website/tests/global-setup.ts` (19 lines), `globalSetup` entry in `website/vitest.config.ts`: runs `astro sync`, mirrors the build data store into `.astro/` | Fresh-checkout simulation without `.astro/` (worker, about 21:00): 6 files, 76 tests passed. The CI failure it fixes is read back from run `48621655925` |
| Tracking-variant patch no longer resets PTZ | `handlers.go:597` uses `getWebStatusWithPTZ`; regression spec `http_actions_spec_test.go:278-298` | RED then GREEN reported by the worker; root suite green afterwards |
| Deadline kills classify as Transient again | `commander.go`: `Run` and `Output` return `ctx.Err()` when the context ended; comment explains why | RED then GREEN (both specs failed with the bare kill error first); focused suite 11 of 11 race-clean; `commander.go` at 100% |
| Subprocess runner specs | `commander_spec_test.go`, 11 specs, real benign processes only | Focused 11 of 11 race-clean at about 03:50; root package lint 0 issues |
| Hotplug listener seam and specs | `uevent.go`: `ueventConn` interface and `forwardUevents(ctx, conn, ch)`, loop moved unchanged; `uevent_spec_test.go`, 18 specs | Focused 18 of 18 race-clean, 25 of 25 repeated runs; whole suite 236 of 236 race-clean 13.66 s; 8 of 8 hand-written mutants killed in two runs; `forwardUevents` 94.7%, `logUeventReadError` 100% |
| Templ write-failure contract, then made fast | `web_render_errors_spec_test.go`, 18 specs (sampled offsets plus a binary-search boundary per component) | Race run of the file: 297.9 s before, 1.38 s after; whole suite 234 of 234 race-clean in 8.5 s |
| Daemon lifecycle specs | `daemon_lifecycle_spec_test.go`, 11 specs plus the plain helper `TestExitHelper` | Worker runs: 7 of 7 full race suites green for its specs; `Run` 0 to 81.5%, `handleShutdown` 0 to 85.7%, `exitWithDaemonError` 100% |
| Website unit tests, new | `llms-txt` (10), `data` (27), `release-notes` (7), `components` (72) in `website/tests/unit/` | 9 files, 182 tests passed at 06:42 (my run); each file mutation-proven by its worker |
| Daemon panel browser spec | `tests/webui/e2e/panel.spec.ts`, 12 tests | 12 of 12 in two runs at about 21:30 |
| From before the handoff | ginkgo and gomega in `go.mod`, `vendorHash` in `package.nix` and `flake.nix`, three suite bootstraps, `helpers_test.go`, `cli_socket` (35), `http_status` (28), `http_actions` (41 with the new spec), `web_ui` (72) root specs, eight `internal/pixy` spec files (375 specs, 97.9%), two `internal/devicetables` spec files (81 specs, 95.2%), five website unit files, two website browser specs (23 tests), six `tests/webui` unit files, `.gitignore` entries for Playwright debris | Verified at the handoff: `nix build .#emeet-pixyd` and `.#checks.x86_64-linux.lint` passed there. Counts confirmed today by dry run and by `pnpm test` in `tests/webui` |

Coverage history of this task: 75.2% at start, 79.5% at the handoff, 82.1% at 01:00, 83.1% at 06:23.

## b) PARTIALLY DONE

| Item | Works now | Open | Blocker | Effort |
| --- | --- | --- | --- | --- |
| Shutdown hygiene (worker `zoe`) | Analysis complete; design approved: `Run()` only wires kernel signals, an unexported `run(sigs)` holds the body and the resource release, in-process specs inject their own signal channel, child-process specs keep real-signal coverage | Production edit, spec rework, verification, report. `daemon_lifecycle_spec_test.go` stood at 13 specs by grep at 06:58 with no report | None. The worker reported at about 05:50 and is running | M |
| MJPEG frame-pump spec (worker `hank`) | `stream_frames_spec_test.go` exists with 33 specs by grep at 06:58 | No report, no verification seen. Whole-suite race run not repeated on a tree containing it | None. Worker running | M |
| Docs-navigation browser spec (worker `bella`) | `website/tests/e2e/docs-navigation.spec.ts` exists | No report. My `pnpm test` in `website/` at 06:31 ran the browser suite without the Chromium path and failed; it may have disturbed this worker's preview on port 4321 | None. Worker running | M |
| BDD coverage | Total 83.1%, 725 Ginkgo specs in three suites | CI gate still 70%; remaining seams at 19 to 50% (see f) | None | M |
| Frontend testing | 182 website unit tests, 89 panel unit tests, 12 panel browser tests, 23 website browser tests | No CI job for `tests/webui`; one website browser spec in flight; site-contract spec not started | None | M |
| CI | Nix and Release green on the last push | Go tests and Website build red (d2); 23 commits unpushed | Owner decision on pushing (g1) | S |

## c) NOT STARTED

| Item | Why not |
| --- | --- |
| Fix `parseUevent` for NUL-separated frames | Found at 05:40, confirmed at 06:38; the instruction was to write this report and wait |
| Push the 23 local commits | Pushing needs an explicit request |
| `.github/workflows/webui.yml` (panel unit tests and the Go browser runner in CI) | Not dispatched yet; slots were spent on defect fixes |
| Coverage gate 70 to 80 in `go-test.yml:66` | Waiting for the final tree |
| `e2e` in `.golangci.yml` `run.build-tags` | Not dispatched |
| Repair the `erraudit` gate (5 violations) | `main.go` was being edited by another worker; queued behind it |
| Go 1.27.5 toolchain bump for the six stdlib CVEs | Read from CI at 06:25; nixpkgs availability not checked |
| Docs: `AGENTS.md`, `CHANGELOG.md`, `FEATURES.md`, `TODO_LIST.md` | Planned as the last wave; HARVEST of this report is pending too |
| Website site-contract browser spec | Serial with the in-flight browser spec (both build into `dist/`) |
| `internal/pixy/errors_spec_test.go` | Not dispatched |
| Stream source seam, hermetic hidraw transport spec, V4L2 scripted-commander spec | Not dispatched |

## d) TOTALLY FUCKED UP

**d1. The netlink hotplug listener has never worked. Severity: medium, latent. Confirmed live.**
`parseUevent` (`uevent.go:26`) splits frames on `\n`, the shape of a sysfs `uevent` file. Real kernel frames are NUL separated: the probe captured `add@/devices/virtual/mem/null\x00ACTION=add\x00...\x00SUBSYSTEM=mem\x00...`. The first token has no `=`, and the only `Cut` on `=` yields the key `add@/devices/...\x00ACTION`, so `Action`, `Subsys` and `DevPath` stay empty, `isRelevantUevent` is always false, and the channel never receives a signal. Root cause: a parser written for the sysfs shape was reused for the netlink socket; the fuzz target and the existing tests feed newline frames only (not checked individually). Mitigation today: the 2 second poll loop re-probes devices, so hotplug still happens with up to about 2 seconds plus debounce delay. Nobody noticed because the poll masks it. The 18 new specs pin the newline shape and therefore pass. Fix: split on NUL (tolerate both), switch the spec frames to the captured wire shape, add the captured frame as a regression case.

**d2. CI is red, with three unrelated causes, and nothing is pushed. Severity: high for trust in main.**
Read back at 06:20:
- "Go tests" run `48668907935` (push 23:05Z): step "Vulnerability check", `govulncheck` exit 3.
- "Go tests" run `48629311576` (19:32Z) and `48597396829` (16:48Z): step "Lint", 5 issues each, all in spec files that workers were still editing (`daemon_lifecycle_spec_test.go`: golines, unparam, wsl_v5 twice, noctx; `web_ui_spec_test.go`, `http_actions_spec_test.go`, `helpers_test.go`: gci, wsl_v5, embedlit, unparam). Root cause: the auto-commit daemon commits and pushes mid-edit states. Each was fixed by its worker within the hour.
- "Website build" run `48621655925` (18:53Z): step "Unit tests (vitest)", `llms-txt.test.ts` 3 failed (`expected 0 to be greater than 1`): CI has no dev content store. Fixed by the global setup.
- "Website build" run `48668907998` (23:05Z): step "Unit tests (vitest)", `release-notes.test.ts` 1 failed: the half-finished file of a worker cut by the quota. Fixed by the worker at about 01:00.
Mitigation: none of the fixes is pushed. No green run exists for the current tree.

**d3. Six Go standard library vulnerabilities; CI and dev shell are on go1.27.4. Severity: high, external.**
`GO-2026-7037` to `GO-2026-7052` in `net/http`, `net/http/internal/http2`, `mime/multipart`, `encoding/json/v2`; "Fixed in: go1.27.5". The same check passed at 18:53Z, so the database or the release moved between 18:53Z and 19:32Z. The daemon serves HTTP, so `net/http` findings apply. Root cause: toolchain one patch release behind. Mitigation: none yet.

**d4. The strict `erraudit` gate is red while `AGENTS.md` says 0 violations. Severity: low, but the doc lies.**
`main.go:247` (panic on the middleware stack error), `handlers.go:486` (`_, _ = responseWriter.Write(static.Bytes())`), `internal/devicetables/devicetables.go:257`, `:264`, `:273` (context loss: the marker tokens are not in the error message). None comes from this session. The gate is not in CI, so nothing caught the drift.

**d5. `Run` leaks its listener, a goroutine and its signal handlers. Severity: low in production, real in-process. Confirmed by a worker with a goroutine dump.**
After `eventLoop` returns, `Run` closes nothing: the Unix listener stays open, `acceptUnixLoop` stays blocked in `Accept`, and the `signal.Notify` channel stays registered. systemd exits the process right after, so users are unaffected. The lifecycle specs worked around it with `signal.Reset(syscall.SIGTERM)`, which unhooks Ginkgo's own SIGTERM handling for the rest of the run. Fix in flight (b).

**d6. Website component defects found by `components.test.ts`. Severity: low to medium. Not fixed, all in the concurrent session's rework.**
`SectionHeader.astro` declares `eyebrow` and never renders it. `FeatureGrid.astro` renders no icon at all (`Feature.icon` is unused in `src`). `Newsletter.astro` has no visible label, only `aria-label` and a placeholder. In `Icon.astro` the `github` glyph is a fill path drawn as a hairline outline, and `stream` and `video` have byte-identical markup. Tests assert what is true today and do not cover these points.

**d7. `AGENTS.md` carries stale claims. Severity: low.**
"Erraudit ... reports 0 violations" (d4). "`go.mod` requires Go 1.27.1" while `go.mod` says `go 1.27` and CI resolved 1.27.4. The Testing section describes neither Ginkgo suite nor the two pnpm test projects.

**d8. `CHANGELOG.md` anomalies. Severity: low.**
`0.2.0` is dated 2026-06-07 and sits after `0.3.0` (2026-05-21); no `v0.2.0` tag exists. A dated `0.7.0` section (2026-12-04) exists, the newest tag is `v0.6.0`. The release feed takes `releases[0]` for `lastBuildDate`, so its "newest" date is whatever comes first in the file.

**d9. Plain tests can open a real camera. Severity: low, pre-existing.**
`testVideoDev = "/dev/video0"` (`main_test.go:16`) is used by about 20 plain test files with the real stream handler. On a machine with a real `/dev/video0`, `go test ./...` spawns ffmpeg on it.

**d10. `TestBreakerStateMetric_MirrorsAccounting` flaked once** in a baseline run of the previous session (global OTel gauges). Pre-existing, not touched.

## e) WHAT WE SHOULD IMPROVE

| Pattern | Impact | Fix |
| --- | --- | --- |
| Auto-commit pushes mid-edit states | Every red CI step in d2 came from this; CI signal is noise | Push on a debounce after a quiet period, or make the daemon skip pushes while a test file changed within the last N minutes; or add `[ci skip]`-style hold for spec files younger than their worker's run |
| No CI for the new suites | The panel unit tests and the browser runner can rot silently | Add `webui.yml` (f7) |
| Coverage gate at 70% with a real total of 83.1% | 13 points of slack hide regressions | Raise to 80 (f8) |
| A dead fast path beside a working poll loop | Split brain: two hotplug mechanisms, one of them dead for the product's whole life | Decide: fix the parser or delete the listener (g3) |
| Unverifiable external-format assumptions | The bug in d1 survived a fuzz target and all tests | Capture one real frame per external format and keep it as a fixture |
| Exhaustive sweeps in specs | Hours of extra verification time across all workers | Sample plus boundary search; keep exhaustive only below about 1,000 cases |
| Harness gaps | `newTestDaemon` leaves `ueventListener` nil (panics `eventLoop`) and points at `/dev/video0` | Default to `noopUeventListener{}`; add a stream source seam so no test needs a device path |
| Documented gates drift | `AGENTS.md` erraudit claim false since the httputil stack | Run each documented gate in the weekly check, or move `erraudit` into CI |
| Manager briefs with numbered lists and unchecked format claims | Workers followed the brief into a wrong wire shape | Prose briefs; "verify live before you pin" line in every brief |
| `website` `pnpm test` runs unit and browser suites together | Running it without the Chromium path fails on NixOS and collides with another worker's preview | Document; split the script or guard the browser half |
| Default-cache lint verdicts | Two false "0 issues" are documented for this repo | One verdict per wave with `GOLANGCI_LINT_CACHE` on a fresh directory |

## f) Next things (up to 50, ranked by impact)

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Fix `parseUevent` to split NUL-separated netlink frames (tolerate newlines), switch the hotplug spec frames to the captured wire shape, add the captured frame as a regression case, refresh the fuzz seeds | Critical | S | Bug |
| 2 | Land and verify the in-flight shutdown hygiene item (`run(sigs)` seam, listener closed, `signal.Stop`, no `signal.Reset` in any spec) | Critical | M | Bug |
| ~~3~~ | ~~Get CI green: read back every job after the next push and fix what is still red~~ | ~~Critical~~ | ~~S~~ | ~~Bug~~ done — CI green at `480a480` and `8bba23e` on 2026-12-13 with every job read back (`Go tests`, `Nix`, `Website build`); the TODO row this pointed at is closed |
| ~~4~~ | ~~Move the toolchain to go1.27.5 (go.mod, nix `go_1_27`, CI) to clear `GO-2026-7037` to `GO-2026-7052`; re-run `govulncheck`~~ done (docs-health pass -:v:check-latest: true on all four setup-go steps; nixpkgs remainder tracked at TODO #256) | ~~Critical~~ | ~~M~~ | ~~Bug~~ |
| 5 | Land and verify the in-flight MJPEG frame-pump spec | High | S | Quality |
| 6 | Land and verify the in-flight docs-navigation browser spec | High | S | Quality |
| 7 | Add `.github/workflows/webui.yml`: `pnpm test` in `tests/webui`, then `go test -tags=e2e -run '^TestWebUIE2E$' .` with `REQUIRE_WEBUI_E2E=1` and `playwright install --with-deps chromium` | High | M | CI |
| 8 | Raise the coverage gate in `go-test.yml` from 70 to 80 | High | S | CI |
| 9 | Repair the strict `erraudit` gate: reasoned trailing directive or returned error at `main.go:247`, debug-log the ignored write at `handlers.go:486`, put the marker tokens into the three `devicetables` messages; re-run to 0 violations | High | S | Quality |
| 10 | Update `AGENTS.md`: Ginkgo suites and commands, both pnpm test projects, the browser runner and its env vars, the content-store setup, the `run(sigs)` seam, correct the erraudit and Go version claims | High | M | Documentation |
| 11 | Add `CHANGELOG.md` entries: the four behavior changes and the test suites | High | S | Documentation |
| ~~12~~ | ~~HARVEST this report into `TODO_LIST.md`, `FEATURES.md` and `ROADMAP.md`~~ done (docs-health pass -:v:harvest landed 2026-12-12: #247-#278 + #279; suites recorded in FEATURES Test Infrastructure) | ~~High~~ | ~~M~~ | ~~Documentation~~ |
| 13 | Add a stream source seam so no test spawns ffmpeg; point plain tests away from `/dev/video0`; let the browser suite see an online stream and test the snapshot success path | High | M | Quality |
| 14 | After fix 1: plug and unplug the PIXY and confirm the daemon logs a `uevent action=add subsys=video4linux` line and re-probes within one second | High | S | Bug |
| 15 | Write the website site-contract browser spec: crawl internal links, one `h1` per page, `lang`, canonical, `/llms.txt`, sitemap, `/release-notes.xml`, OpenGraph images, no console errors | High | M | Quality |
| 16 | Decide and act on the netlink listener (g3) | High | S | Design |
| 17 | Fix `SectionHeader.astro`: render `eyebrow` or drop the prop, then assert it in `components.test.ts` | Medium | S | Bug |
| 18 | Fix `FeatureGrid.astro`: render the feature icons or remove `Feature.icon` | Medium | S | Bug |
~~| 19 | Give `Newsletter.astro` a visible label | Medium | S | Bug |~~ done at `afde3c9`
| 20 | Fix the `Icon.astro` `github` glyph (fill) and the duplicated `stream`/`video` markup | Medium | S | Bug |
| 21 | Make `PresetMap.Set` trim names (latent bug pinned by a spec today) | Medium | S | Bug |
| 22 | Show the degraded state on the CLI (`status`, `waybar`, `version` carry nothing today) | Medium | M | Feature |
| 23 | Hermetic spec for the real hidraw transport over a FIFO (`Send` 40%, `SendRecv` 19.4%) | Medium | M | Quality |
| 24 | Spec for `parsePTZValues` and `centerCamera` with a scripted command runner (30% and 33%) | Medium | S | Quality |
| 25 | Spec for the uevent re-probe branch of `eventLoop` (50%) through the new `run(sigs)` seam | Medium | S | Quality |
| 26 | Cut the annotated `v0.7.0` tag (g2) | High | S | Release |
| 27 | Correct `CHANGELOG.md`: the `0.2.0` date or order, and the missing `v0.2.0` tag note | Medium | S | Documentation |
~~| 28 | Sort the release feed by date and derive `lastBuildDate` from the newest date | Low | S | Bug |~~ done at `46476d5`
| 29 | Add `declare module "*.astro"` to `website/src/env.d.ts` and replace the `import.meta.glob` workaround in `components.test.ts` | Low | S | Quality |
| 30 | `internal/pixy/errors_spec_test.go` for `Wrap`/`Wrapf` | Low | S | Quality |
| 31 | Add `e2e` to `.golangci.yml` build tags, or lint the browser runner in `webui.yml` | Medium | S | CI |
| 32 | Align the CI lint pin (v2.14.0) with the dev shell (v2.15.0) | Low | S | CI |
~~| 33 | Isolate `TestBreakerStateMetric_MirrorsAccounting` from global OTel gauges | Low | M | Quality |~~ done: resolved with TODO #275 on 2026-12-28, the test is serial and writes the gauge before it reads it (`tickBreakerGauge` in `observability_test.go`), so no other test can leave registry residue in between
| 34 | Add a second panel browser spec: keyboard shortcuts and the offline and reconnect flows in a real browser | Medium | M | Quality |
| 35 | Website unit tests for the 404 page, the OpenGraph route and the release info refresh | Medium | M | Quality |
| 36 | Triage the 27 `oxlint` errors in `static/app.js` (`block-scoped-var` on `label` and `fallback`, `no-underscore-dangle` on `__showToast`); decide whether oxlint is a gate | Low | S | Quality |
| 37 | Cap the panel's stream retry storm (13 ffmpeg spawns per page load while the stream is down) | Low | S | Bug |
| 38 | Run the Ginkgo suites with `-count=3` in CI (they take seconds now) to catch order dependence | Medium | S | CI |
| 39 | Formalize mutation checks for the hotplug and PTZ parsers (the 8-of-8 result came from a throwaway script in `/tmp`) | Medium | M | Quality |
| 40 | Add Firefox and WebKit projects to the website browser suite | Low | M | Quality |
| 41 | Document the rule "one worker builds `website/dist` at a time" in `AGENTS.md` | Low | S | Documentation |
| 42 | Add the terms "spec", "journey spec", "browser runner" to `docs/DOMAIN_LANGUAGE.md` | Low | S | Documentation |
~~| 43 | Default `ueventListener: noopUeventListener{}` in `newTestDaemon` (part of item 2) **→ routed to TODO_LIST.md, the "Default the test builder's uevent listener to the no-op" row** | Low | S | Quality |~~ done at `357fd41`
| 44 | Check `journalctl -u projects-management-automation` for the push gap (23 commits ahead after six hours) | Medium | S | Process |
| 45 | Move `erraudit` into CI or into a weekly gate so `AGENTS.md` cannot drift again | Medium | S | Process |
| 46 | Re-run the full gate set on the final tree: whole-module lint with a fresh cache, `go vet ./...`, `nix build .#emeet-pixyd --no-link`, the format check, `dprint check`, `html-validate`, `check:drift` | High | M | Quality |
~~| 47 | Trash the throwaway probes and scratch copies under `/tmp` (`ueventprobe`, `uevent-scratch-repo`, `pixyd-lifecycle`, `emeet-website-ci-sim`) | Low | S | Cleanup |~~ done: none of the four named probes exists under /tmp (checked 2026-12-27); TODO row #276's landed half records "the /tmp probes are gone" (2026-12-24)
| 48 | Record the two manager lessons (verify a wire format live before briefing; check CI every hour) in the crush-config `lessons.md` | Medium | S | Process |
| 49 | Add the captured kernel frame as a fixture file next to the fuzz seeds so the format is pinned as data | Medium | S | Quality |
| 50 | Review `uevent_spec_test.go` line by line: it was written by the concurrent session, reviewed but not authored by the seam worker | Medium | S | Quality |

## g) Questions I cannot answer myself

1. **Pushing.** `master` is 23 commits ahead of origin and every CI fix made in this session is among them. The auto-commit daemon last pushed at 00:05. The rules forbid me to push without an explicit request. Should I push `master` myself once the three in-flight workers report, or leave pushing to the daemon?
2. **Release.** `CHANGELOG.md` carries a dated `0.7.0` section (2026-12-04) and the newest tag is `v0.6.0`. Should the annotated `v0.7.0` tag be cut now, or after the hotplug parser fix (item 1) has landed and been verified on hardware? Releases stay manual per `RELEASING.md`, so this is your call.
3. **Hotplug design.** The netlink listener has never fired and the 2 second poll already re-probes devices. Fix the parser (instant hotplug, one more moving part and one more external format to maintain) or delete the listener and rely on polling (less code, about 2 seconds plus debounce latency)? My recommendation is to fix it, because the listener is now seam-tested and the fix is a few lines.

## Handoff state at 07:00

- Three workers still running: shutdown hygiene (`main.go`, `socket.go`, `daemon_lifecycle_spec_test.go`), MJPEG frame-pump spec (`stream_frames_spec_test.go`), docs-navigation browser spec (`website/tests/e2e/docs-navigation.spec.ts`). Their reports arrive on their own. No new work was dispatched after the instruction to wait.
- Todos not started: CI wiring, coverage gate, docs, final gate set, HARVEST.
- The report file is picked up by the auto-commit daemon. Nothing was committed or pushed by hand.
