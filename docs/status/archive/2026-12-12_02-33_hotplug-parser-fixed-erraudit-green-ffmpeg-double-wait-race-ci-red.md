# Status report: netlink parser fixed on the captured wire shape, erraudit gate green again, ffmpeg double-Wait race root-caused, master red on my lint line and docs-navigation
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Created:** 2026-12-12 02:33 CET (`date` run at 02:33:03; session ran 2026-12-11 ~16:41 to 2026-12-12 02:33)
**Scope:** the continuation of the BDD/frontend task, run hands-on by this session (no subagents dispatched for code). It covers: the hotplug parser fix (f1 of the 2026-12-11 06:14 report), the erraudit gate repair (f9), the go1.27.5 CI investigation (f4), and the verification runs of the in-flight worker files from the previous session. It reports this session's work and what it noticed. Nothing else in the project was audited.

## Scope line: what this report verified, and what it did not

**Verified at report time (repository root unless noted, HEAD `6685603`, working tree has ONE modified file: the shortened `main.go` directive, uncommitted at 02:33):**

- `git log`: the auto-commit daemon committed and pushed all session work: `uevent.go` 17:29, `uevent_test.go` 17:33, `uevent_spec_test.go` 17:51, `uevent_fuzz_test.go` 18:12, `handlers.go` 18:57, `internal/devicetables/devicetables.go` 19:10, spec constants + `main.go` 19:20/20:14. The fuzz corpus fixture (`testdata/fuzz/FuzzParseUevent/netlink-captured-frame`) is committed (tree clean before my last edit).
- `nix develop -c env GOWORK=off go test -count=1 -run 'TestParseUevent|TestIsRelevantUevent' .` → `ok 0.014s` (10 old cases + 8 new: netlink wire shape, the captured frame, header-only, mixed separators, NULs only, header without `@`).
- Hotplug Ginkgo specs focused: 20 of 271 specs SUCCESS with `-race` (0.418s). The table now feeds the kernel wire shape through `ueventFrame` (NUL-separated, trailing NUL) and keeps one sysfs newline entry plus the exact captured frame as entries.
- `FuzzParseUevent -fuzztime 25s`: PASS after one correction; 526,988 execs, 139 interesting corpus entries. The corpus fixture failed its first run (`wrong number of values in corpus entry: 6, want 5`) and was fixed to the 5-value signature.
- Strict `erraudit` gate: **exit 0, 0 violations** (was 5). Fixes: `handlers.go` `serveDatastarJS` debug-logs the ignored write; the three `devicetables` marker errors now carry `startToken`/`endToken`; `main.go:248` carries a reasoned trailing directive on the panic line.
- Master CI read-back (run set at 22:20Z, commit `6685603`): **Nix ✓** (my uevent/devicetables changes build in the sandbox), **Release ✓**, **Go tests ✗** at step "Lint": `main.go:248:1: File is not properly formatted (golines)` — my `//nolint:erraudit` comment was longer than the configured 120 columns. Shortened in the working tree, NOT lint-verified yet.
- **Website build ✗** at step "Browser checks": the same three `docs-navigation.spec.ts` tests as at 14:40 (`:42` sidebar link, `:152` search, plus the code-copy one), each `expect(locator).toBeVisible() failed`. Vitest inside the same run: 182/182 passed — the content-store fix works in CI.
- The root-suite race run: **270 of 271 specs pass, 1 fails, DATA RACE reproducible 2 of 2 runs** (`/tmp/root-race-1212.log` holds the trace). Failing spec: "ffmpeg shutdown / when the process ignores SIGTERM / kills it after the shutdown timeout and reaps it without hanging", timed out at 12.005s. Trace: two goroutines inside `os/exec.(*Cmd).Wait()` on the same `Cmd` — `cleanupFFmpeg`'s spawned waiter (`stream.go:96`) and the inline `cmd.Wait()` in the shutdown-timeout branch (`stream.go:110`), both reached from `stream_frames_spec_test.go:423`.
- `internal/devicetables` suite: PASSED under `-race` in the same run — the marker-message changes and the re-anchored spec constants are verified together.
- go1.27.5 CI resolution root-caused from the run log: `Setup go version spec 1.27`, `check-latest: false`, then **`Found in cache @ /opt/hostedtoolcache/go/1.27.4/x64`** — setup-go satisfied the spec from the runner's cached toolchain and never consulted the manifest, which HAS 1.27.5 since 2026-12-09 (verified via `gh api repos/actions/go-versions/releases`: tag `1.27.5-48338844906`, linux-x64 tarball present; confirmed independently against the live `versions-manifest.json`).
- `nix eval nixpkgs#go_1_27.version` → `1.27.4` (registry at `a349d4b`): nixpkgs has not shipped 1.27.5 yet, so the nix-built binary cannot move today.

**NOT verified here:**

- The shortened `main.go` directive has NOT been through golangci-lint (the fix is a one-line shortening; the tree holds it uncommitted).
- The shutdown-hygiene lifecycle specs (`daemon_lifecycle_spec_test.go`, 13 specs) were NOT run by this session; only the `Run → signal.Notify/Stop → d.run(sigs)` seam was read and confirmed present in `main.go`, and `signal.Reset` confirmed absent from all test files.
- The double-Wait race exists at HEAD; the whole-module lint, `nix build` locally, format check, and the website suite were NOT run locally this session (nix build and vitest are green in CI on the same commits).
- govulncheck was NOT run locally; the six stdlib findings are still open while CI stays on the cached 1.27.4.
- No hardware was touched: the parser fix is proven against the captured frame, not against a real PIXY plug/unplug.

## Context

- This session picked up the 2026-12-11 06:14 report and executed its f-list top items hands-on: f1 (parseUevent), f9 (erraudit), f4 (toolchain investigation), f5/f2 verification.
- The auto-commit daemon swept every finished edit to master within minutes of the edit (17:29 through 20:14), so all intermediate states of this session's work are public history; the daemon's build gate (go build + vet) passed on each, and CI's Nix job stayed green throughout.
- Machine load was 142–166 for most of the session (`uptime` at 02:33: `load average: 142.94, 132.81, 154.59`). The two root-suite race runs cost 11m19s and 15m32s wall for ~24s of actual test time.
- A concurrent session is still active on the website (dependabot PRs for Starlight 0.43.2 and a go_modules minor-and-patch group of 9 updates are open; their CI runs are red with the same master causes).

## Self-review: what I forgot, what I could have done better, what I can still improve

**What I forgot**

1. Lint before the daemon sweeps. My `//nolint:erraudit` directive on `main.go:248` exceeded golines' 120 columns; the daemon pushed it and master's Lint step went red. I only shortened it two hours later, after reading the CI log.
2. The message-pinning specs. I changed the three devicetables error texts first and grepped for pinning tests second — the grep found `unpairedMarkersMessage` asserting the exact old substring, which would have failed. Constants updated in the same breath, but the order was luck, not discipline.
3. The fuzz corpus signature. I hand-wrote 6 values into a 5-parameter corpus file; the first fuzz run failed on it and cost a 3m39s round trip.
4. Machine-load checks before long runs: both race runs launched without a fresh `uptime`, and each burned 10+ minutes of wall time for 24 seconds of test time.
5. The lifecycle and frame-pump verifications sat unstarted until the end of the session; the race discovery would have happened hours earlier had the frame-pump spec been run right after orientation.

**What I could have done better**

- Treat every edit as already-on-master: run the file's lint (a root-package `golangci-lint` pass is 1–2 minutes) before moving to the next item, because the daemon makes "I'll verify at the end" equivalent to "master will carry it unverified".
- Read `cleanupFFmpeg` when I verified the frame-pump file landed: the double-Wait was visible by inspection once the spec name ("process ignores SIGTERM") pointed at the timeout branch; the trace confirmed what a 30-second read would have suggested.
- Check setup-go's inputs before archaeology: `check-latest: false` in the workflow inputs explained the stale 1.27.4 immediately once read.
- Keep the directive style short from the start: "deliberate, see doc comment" carries the why; the 120-column budget is enforced by golines, not by judgment.

**What I can still improve**

- The cleanupFFmpeg fix, the `check-latest` change, and the docs-navigation diagnosis are designed and scoped but not executed (b/c below).
- The verification loop for the remaining in-flight worker files (lifecycle specs) is one command long and still unrun.

## a) FULLY DONE

Committed by the auto-commit daemon (no manual commits); master CI's Nix and Release jobs green on the same commits.

| Item | What landed | Evidence |
| --- | --- | --- |
| `parseUevent` accepts the real kernel wire format | `uevent.go`: separator normalized (`\n` → NUL) before splitting; `KEY=VALUE` fields fill Action/Subsys/DevPath; a non-`=` token parses as the `action@devpath` header and fills only the fields the pairs leave empty; doc comment names both shapes and pins the fixture locations | Focused hotplug suite 20/20 with `-race`; unit table 18 cases `ok`; fuzz 25s PASS (526,988 execs, 139 interesting entries) |
| Spec frames switched to the captured wire shape | `uevent_spec_test.go`: `ueventFrame` renders NUL-separated frames with the `action@devpath` header and trailing NUL; new entries: wire frame with header but no ACTION pair (signals), the exact captured frame (no signal, mem subsystem); the sysfs newline shape kept as a tolerated entry | Same focused run; the newline-only entries would not have signaled under the old parser fix semantics without the header branch |
| Captured kernel frame pinned as data | `capturedKernelUeventFrame` constant (2026-12-11 live probe of `NETLINK_KOBJECT_UEVENT` group 1 via `/sys/class/mem/null/uevent`) in `uevent_spec_test.go`, as a unit-table case, as a fuzz seed, and as the corpus fixture `testdata/fuzz/FuzzParseUevent/netlink-captured-frame` | Fixture parses under the fuzz corpus reader (after the 6→5 value fix); `TestParseUevent` case "captured kernel frame" green |
| Strict erraudit gate back to 0 violations | `handlers.go:486`: the datastar.js write error is debug-logged instead of discarded; `internal/devicetables`: the three marker errors now name `startToken`/`endToken` (context restored into the message); `main.go:248`: reasoned trailing directive on the panic line | `erraudit ./... --type-aware --enforce-…` exit 0, "Total Violations: 0" |
| Spec constants re-anchored to the new messages | `internal/devicetables/devicetables_spec_test.go`: `unpairedMarkersMessage`/`duplicatedMarkerMessage` moved into the marker-fixture `var` block; the unpaired message is now built from `markdownStart`/`markdownEnd`, so it pins the tokens too | `internal/devicetables` suite green under `-race` |
| go1.27.5 CI mystery root-caused | setup-go satisfies `go-version-file: go.mod`'s spec "1.27" from the runner's cached toolchain (`Found in cache @ …/go/1.27.4/x64`) and, with `check-latest: false`, never consults the manifest — which has had 1.27.5 since 2026-12-09 | Run-log lines quoted in the scope section; manifest verified two independent ways |
| CI website unit-test half is green | The vitest content-store fix (previous session) holds in CI: 9 files, 182 tests passed inside the 22:20Z website run | `gh run view 48888092881` |

## b) PARTIALLY DONE

| Item | Works now | Open | Blocker | Effort |
| --- | --- | --- | --- | --- |
| My golines fix on `main.go:248` | Directive shortened to ~107 columns in the working tree | Not lint-verified, not committed (daemon will sweep) | None | S |
| go1.27.5 toolchain move | Root cause known; the fix is `check-latest: true` (or an explicit pin) in the setup-go steps | Edit not applied; nix side pinned at nixpkgs `go_1_27` 1.27.4 until nixpkgs bumps | None for CI; nixpkgs release timing for nix | S |
| Shutdown hygiene verification | `Run → run(sigs)` seam confirmed present; `signal.Reset` confirmed gone from tests | The 13 lifecycle specs never executed by this session | None | S |
| MJPEG frame-pump spec (f5) | File landed 08:21 with 33 specs; 270/271 root specs pass | The one failing spec + DATA RACE: `cleanupFFmpeg` double `cmd.Wait()` (`stream.go:96` goroutine vs `stream.go:110` timeout branch). Fix designed, not written | None | M |
| CI green | Nix + Release green; vitest green | Go tests red (my lint line + the stale-toolchain vulncheck once Lint passes); Website red (docs-navigation trio) | None | M |
| Hotplug end-to-end | Parser proven at frame level on the captured bytes | Real PIXY plug/unplug never observed (needs hardware) | Hardware access | S |

## c) NOT STARTED

| Item | Why not |
| --- | --- |
| `cleanupFFmpeg` double-Wait fix | Trace captured at the very end; the design (timeout branch waits on the `done` channel after Kill, never calls `Wait` again) is written down here, code not touched |
| `check-latest: true` in setup-go steps | The investigation finished minutes before the report; the edit is one line |
| docs-navigation trio diagnosis | The CI failure text (`toBeVisible` on sidebar current-page mark, search modal, copy button) was read, no local reproduction attempted |
| Coverage gate 70→80, `webui.yml`, `e2e` lint tag, erraudit-into-CI | Unchanged from the previous report's c-list |
| Website component fixes (eyebrow, FeatureGrid icons, Newsletter label, Icon glyphs) | Unchanged |
| `PresetMap.Set` trim | Unchanged |
| `AGENTS.md` / `CHANGELOG.md` / HARVEST of both reports | Unchanged; the AGENTS erraudit claim is TRUE again as of this session (gate exit 0) |
| Dependabot PR dispositions (go_modules group of 9, Starlight 0.43.2) | Both open, both red with master's causes; owner decision |

## d) TOTALLY FUCKED UP

**d1. My lint line went red on master for ~4 hours. Severity: medium, self-inflicted.**
The `//nolint:erraudit // deliberate: the stack inputs are compile-time constants, …` comment on `main.go:248` exceeded golines' 120 columns; the daemon committed it at 19:20/20:14 and the 22:20Z Lint step failed on it. A one-line style rule ("directive reasons stay short, the doc comment carries the why") prevents a repeat. Fixed in the working tree, unverified at report time.

**d2. The double-Wait race shipped inside a "race-clean" claim. Severity: medium, caught before merge-proper.**
The frame-pump spec landed at 08:21 after a worker-era green claim, but the tree it was verified on predates the file; the first full-suite race run of THIS session found the DATA RACE in `cleanupFFmpeg` plus a 12s spec timeout. Root cause is production code (`stream.go`), not the spec: the shutdown-timeout branch calls `cmd.Wait()` while the goroutine spawned at `stream.go:96` may still be inside its own `Wait()`. `exec.Cmd.Wait` is not safe for concurrent callers. Nothing was broken on master by it (the spec fails, not the daemon), but the "race-clean" verdict chain keeps breaking at exactly this seam.

**d3. Order-of-operations on shared text. Severity: low, no damage.**
I rewrote three error messages before searching for their pinning tests. The grep found the spec constants before any test ran, so nothing failed — but the safe order is grep-first, and the codebase enforces it nowhere.

**d4. Hand-written fuzz corpus with the wrong arity. Severity: low.**
6 values in a 5-value corpus file; the fuzz binary rejected the fixture on first contact. The format contract (one line per fuzz parameter) is right there in the neighboring fixture I copied from — I added a string instead of replacing one.

**d5. Load-blind scheduling. Severity: low, pure waste.**
Two race runs at load 142–166 cost 27 wall-minutes for ~24s of test time; a `uptime` glance and a deferral (or a foreground wait) were both cheaper options I did not take.

## e) WHAT WE SHOULD IMPROVE

| Pattern | Impact | Fix |
| --- | --- | --- |
| Edits reach master before their gates run | My 120-column comment was master-red for hours | Run the touched file's lint immediately after each edit; treat the daemon push latency (~minutes) as the verification deadline |
| erraudit directives have no length convention | golines and the directive style fight over the same line | House rule: `//nolint:erraudit // <≤40 chars, see doc comment>`; reasons live in doc comments |
| "Race-clean" claims chained across tree changes | Two sessions in a row the verdict broke when the tree moved | Any inherited green claim is re-run on the exact HEAD before it is repeated in a report |
| setup-go's runner cache silently freezes the toolchain | Six stdlib CVEs stayed unpatched in CI for two days with a green-looking setup step | `check-latest: true`, or explicit `go-version` pins reviewed at each Go patch release |
| `cleanupFFmpeg` waits from two contexts | The timeout branch structurally invites the double-Wait | Single owner: the goroutine stays the only `Wait()` caller; the timeout branch `Kill()`s and then waits on the `done` channel with a bounded secondary timeout, logging if the process refuses to die |
| The 12s ffmpeg-shutdown spec | Every full-suite race run pays it, at this machine's load many times over | Make `ffmpegShutdownTimeout` injectable in the spec (it is a package constant today) and use a ~300ms fake in specs |
| Pinned message substrings in specs | Changing an error's wording silently breaks specs (or worse, they never notice) | The devicetables constants now build from the marker fixtures; apply the same "build the expectation from the production vocabulary" pattern to the next message-pin |

## f) Next things (up to 50, ranked by impact)

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Lint-verify and land the shortened `main.go:248` directive (the only dirty file) | Critical | S | Bug |
| 2 | Fix `cleanupFFmpeg`: timeout branch `Kill()`s then waits on `done` with a bounded secondary timeout (log-and-abandon if the process refuses to die); never a second `Wait()`; re-run the frame-pump spec race-clean twice | Critical | M | Bug |
| 3 | `check-latest: true` on the setup-go steps in `go-test.yml` (and `release.yml` if it sets up Go), so CI tracks the manifest instead of the runner cache; confirm 1.27.5 + govulncheck green on the next push | Critical | S | Bug |
| 4 | Diagnose the docs-navigation trio locally with the system Chromium (`toBeVisible` on sidebar current-page mark, search modal, copy button); check whether Starlight 0.43.x changed those surfaces before "fixing" the spec | High | M | Bug |
| 5 | Run the daemon lifecycle specs (13) under `-race` and record the shutdown-hygiene verdict | High | S | Quality |
| 6 | Whole-module gates on the final tree: `golangci-lint run ./...` with a fresh `GOLANGCI_LINT_CACHE`, `go vet ./...`, format check, `nix build .#emeet-pixyd --no-link` | High | M | Quality |
| 7 | Real-hardware hotplug verification: plug/unplug the PIXY, confirm the `uevent` debug line and a re-probe within ~1s | High | S | Bug |
| 8 | Raise the coverage gate in `go-test.yml` from 70 to 80 | High | S | CI |
| 9 | Add `.github/workflows/webui.yml` (panel unit tests + the Go browser runner with `REQUIRE_WEBUI_E2E=1`) | High | M | CI |
| 10 | Add `e2e` to `.golangci.yml` build tags (or lint the browser runner in `webui.yml`) | Medium | S | CI |
| 11 | Move `erraudit` into CI (the gate drifted once and the doc lied for weeks; this session it is green again, keep it that way) | Medium | S | Process |
| 12 | Make `ffmpegShutdownTimeout` injectable and shrink the 12s shutdown spec | Medium | S | Quality |
| 13 | Website component fixes: `SectionHeader` eyebrow, `FeatureGrid` icons, `Newsletter` visible label, `Icon` github fill + duplicate `stream`/`video` | Medium | M | Bug |
| 14 | `PresetMap.Set` trims names | Medium | S | Bug |
| 15 | Decide the two open dependabot PRs (go_modules minor-and-patch ×9 incl. ginkgo/gomega; Starlight 0.43.2) — both red only with master's current causes | Medium | S | Process |
| 16 | `AGENTS.md`: Ginkgo suites and commands, both pnpm test projects, the browser runner env vars, the content-store setup, `run(sigs)`, the setup-go cache trap, the erraudit anchor lesson (panic findings anchor on the panic line, not the func declaration) | High | M | Documentation |
| 17 | `CHANGELOG.md` entries for the four behavior changes of this task (PTZ preservation, deadline classification, uevent parser, erraudit texts) plus the suites | High | S | Documentation |
| 18 | HARVEST this report and the 2026-12-11 06:14 report into `TODO_LIST.md`/`FEATURES.md`/`ROADMAP.md` | High | M | Documentation |
| 19 | Watch nixpkgs for `go_1_27` 1.27.5, then bump and re-run govulncheck locally | Medium | S | Bug |
| 20 | Record the setup-go cache lesson in crush-config `lessons.md` (runner cache satisfies `go-version-file` specs without `check-latest`) | Medium | S | Process |
| 21 | Record the erraudit anchor lesson (panic findings anchor on the panic line; `generic_return` on the func declaration) in the AGENTS erraudit notes | Medium | S | Documentation |
| 22 | Website site-contract browser spec (links, h1, lang, canonical, llms.txt, sitemap, OG images, console errors) | Medium | M | Quality |
| 23 | Stream source seam so no plain test spawns ffmpeg or touches `/dev/video0` (d9 of the previous report, still open) | Medium | M | Quality |
| 24 | Hermetic hidraw transport spec over a FIFO (`SendRecv` 19.4%) | Medium | M | Quality |
| 25 | `parsePTZValues`/`centerCamera` specs with a scripted commander (30%/33%) | Medium | S | Quality |
| 26 | Uevent re-probe branch of `eventLoop` spec through `run(sigs)` (50%) | Medium | S | Quality |
| 27 | `internal/pixy/errors_spec_test.go` | Low | S | Quality |
| 28 | Isolate `TestBreakerStateMetric_MirrorsAccounting` from global OTel gauges | Low | M | Quality |
| 29 | Second panel browser spec: keyboard shortcuts, offline/reconnect flows | Medium | M | Quality |
| 30 | Website unit tests for the 404 page, OpenGraph route, release info refresh | Medium | M | Quality |
| 31 | Cap the panel's stream retry storm (13 ffmpeg spawns per page load while the stream is down) | Low | S | Bug |
| 32 | Triage the 27 oxlint errors in `static/app.js`; decide whether oxlint is a gate | Low | S | Quality |
| 33 | Run Ginkgo suites with `-count=3` in CI | Medium | S | CI |
| 34 | Formalize the mutation-check script for the parsers (throwaway `/tmp` scripts so far) | Medium | M | Quality |
| 35 | Firefox/WebKit projects for the website browser suite | Low | M | Quality |
| 36 | Document "one worker builds website/dist at a time" in AGENTS.md | Low | S | Documentation |
| 37 | Add "spec", "journey spec", "browser runner" to `docs/DOMAIN_LANGUAGE.md` | Low | S | Documentation |
| 38 | Sort the release feed by date; derive `lastBuildDate` from the newest entry | Low | S | Bug |
| 39 | Correct the CHANGELOG 0.2.0 date/order anomaly | Low | S | Documentation |
| 40 | `declare module "*.astro"` in `website/src/env.d.ts` to drop the `import.meta.glob` workaround | Low | S | Quality |
| 41 | Show the degraded state on the CLI (`status`/`waybar`/`version`) | Medium | M | Feature |
| 42 | Check `journalctl -u projects-management-automation` for the push-gap question the previous report raised (the daemon clearly resumed pushing today, but the 00:05–16:08 gap is unexplained) | Low | S | Process |
| 43 | Trash the throwaway probes under `/tmp` from both sessions (`ueventprobe`, `uevent-scratch-repo`, `pixyd-lifecycle`, `emeet-website-ci-sim`, plus this session's `/tmp/root-race-1212.log` once harvested) | Low | S | Cleanup |
| 44 | Re-run `pnpm test` in `tests/webui` and the website browser suite locally after the docs-navigation fix | Medium | S | Quality |
| 45 | Consider a corpus-fixture CI assert (fuzz corpus entries parse) so arity mistakes fail fast in CI rather than in a local fuzz run | Low | S | CI |
| 46 | Add the PIXY-shaped netlink frame (video + hidraw add/remove) as additional corpus fixtures so the relevant-device path is pinned as data too | Low | S | Quality |
| 47 | Review `uevent_spec_test.go`'s sysfs-shape entries once more now that the wire shape is primary: decide whether the tolerated-shape support should eventually be narrowed (the sysfs file shape may have no real caller on the netlink path) | Low | S | Design |
| 48 | `FuzzReadSignals`/`FuzzHandleConfigAndCommit` seeds: check whether they suffer the same arity/format drift risk as the corpus fixture did | Low | S | Quality |
| 49 | Benchmark the trimmed hotplug spec set (focused run 0.418s is fine; confirm the full-suite time stayed ~13s) | Low | S | Quality |
| 50 | Cut the annotated `v0.7.0` tag once master is green and the hotplug fix is hardware-verified (owner call, per RELEASING.md) | High | S | Release |

## g) Questions I cannot answer myself

1. **`cleanupFFmpeg` semantics.** After the SIGKILL-on-timeout, the fix waits on the already-running `done` channel instead of calling `Wait()` again. If the process is in uninterruptible sleep and never reaps, my design logs a warning and abandons the goroutine (bounded secondary timeout). Is abandon-with-log acceptable, or do you want the cleanup restructured so the goroutine is the only `Wait` owner from the start (select on `done` vs a context, no fallback `Wait` at all)? My recommendation: goroutine-as-single-owner, because it deletes the second `Wait` call site entirely.
2. **setup-go policy.** `check-latest: true` makes CI track the actions/go-versions manifest at every run (nix stays on nixpkgs and may lag a few days behind each patch release). Alternatively pin `go-version: 1.27.5` explicitly and bump it by hand. I lean `check-latest: true` everywhere — which do you want?
3. **Dependabot dispositions.** Both open PRs (go_modules minor-and-patch group with 9 updates including ginkgo/gomega, and Starlight 0.42.10→0.43.2) are red only with master's current causes (my lint line, the stale-toolchain vulncheck, docs-navigation). Merge them once master is green, or hold Starlight until the docs-navigation trio is diagnosed in case 0.43 changed the sidebar/search/copy surfaces the failing specs assert on?

## Handoff state at 02:33

- Working tree: one modified file (`main.go`, the shortened directive), everything else committed and pushed by the daemon.
- Master CI at 22:20Z: Nix ✓, Release ✓, Go tests ✗ (Lint: the golines line; Vulnerability check would still hit the cached 1.27.4), Website ✗ (docs-navigation trio).
- The race trace lives in `/tmp/root-race-1212.log`; the failing spec is fully named in section b).
- Nothing was pushed by hand; no docs were touched besides this report.
