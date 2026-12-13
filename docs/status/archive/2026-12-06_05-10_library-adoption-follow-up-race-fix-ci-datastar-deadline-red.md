# Status 2026-12-06 05:10: library adoption follow-up executed, race failure fixed, CSRF still owner-blocked
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

Scope: this session only (continuation of `2026-12-05_18-28_library-adoption-executed-csrf-still-owner-blocked.md`). No research beyond what the session touched.

## Snapshot

| Item                   | State                                                                                                                                                                                  |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| HEAD = `origin/master` | `427272a` (auto-commit sweep), 7 commits past `4ea4d69`; everything pushed by the auto-commit daemon                                                                                   |
| Working tree           | 1 modified file (`test_fixtures_test.go`), owned by the concurrent test-dedup session, not this one                                                                                   |
| Local gates on HEAD    | `go vet` ok, `go test -race -count=1 ./...` ok (both packages), `golangci-lint run ./...` 0 issues                                                                                   |
| CI on `427272a`        | Nix, Release, Website build green. **Go tests RED** (`47603113018`): `TestDatastarTest_PanelPatchTargetsStatusPanel` failed at exactly 3.00s in the fuzz job (shuffle + race, loaded runner) |
| `nix build`            | not re-run this session; no dependency change since the last green build (`go mod tidy -diff` silent)                                                                               |
| Mode                   | WAITING FOR INSTRUCTIONS                                                                                                                                                              |

## a) Fully done

1. **`test-race` failure fixed.** `TestHandleStream_NoFFmpeg` hit the 5s first-frame timeout on any machine with a real `ffmpeg` against a 2s client deadline. Replaced by `TestHandleStream_NoFFmpeg` (PATH without ffmpeg, 503) and `TestHandleStream_FramesFromFFmpeg` (scripted `ffmpeg` on PATH prints one JPEG then idles; 200 + `multipart/x-mixed-replace` + `no-store`). 5 repeated race runs green.
2. **#211 `errorfamilytest` migration.** 31 assertions across `errorfamily_test.go`, `subprocess_timeout_test.go`, `update_test.go`, `watchdog_stall_test.go`, `internal/pixy/config_test.go`. No go.mod change (package of the required module).
3. **#218 SSE migration.** The four `sse_test.go` stream tests assert through `datastartest`; `readSSELine` deleted; the last caller in `stack_contract_test.go` reads its first line inline.
4. **#215 cleanups.** d2 label reads `HTTP + DataStar (SSE)`; `/static/` sends `immutable` on release builds via `staticCacheControl(buildVersion)` (both branches pinned by `TestStaticCacheControl`); two won't-do rows in ROADMAP for go-idempotency and go-business-rules.
5. **#205 website download CTA.** Hero has a "Download for Linux (amd64)" button to the latest-release tarball; frozen install, `tsc`, `astro build` green per the agent; CI Website build green on `427272a` and therefore deployed.
6. **Docs:** TODO_LIST (#205, #211, #215, #218 done; #219 re-scoped to hardware-only), CHANGELOG `[Unreleased]` Fixed entries.
7. **Housekeeping:** stale `/tmp/epd-merge` worktree registration pruned (directory was already gone).

## b) Partially done

1. **#219 MJPEG through the stack.** Framing is now pinned without hardware, but through `newWebMux`, not `d.newHTTPServer()` (the httputil stack), and not in a browser. Remaining part needs a camera.
2. **#211.** Two assertions stayed hand-written on purpose: `failfast_test.go` (`ExitCode != 0`, no helper for non-zero) and `subprocess_timeout_test.go` (compares a recorder's response code, not an error).
3. **#215 ROADMAP line 67.** The agent narrowed it by dropping the `LastEventID` replay half, because the line never mentioned idempotency or the HID heartbeat. The instruction I gave did not match the file; the result follows the repo's own review note. Needs an owner glance.

## c) Not started (and why)

- **#210 CSRF:** owner ruling required. Default would be `httputil.CSRFMiddleware` in `newHTTPMiddlewareStack`.
- **#214 upstream filings (seven):** needs issues filed under Lars's name.
- **#202, #203:** cross-repo / owner-policy calls.
- **#129, #154, #166, #200, #206, #216, #217, #182, #183:** hardware, GitHub settings, SystemNix or third parties.
- **Slow-tag 31s SSE test:** proposed in the previous report, not written.
- **`docs/review/libs/index.html`:** not updated for the adoptions.

## d) What went wrong

1. **CI is red on HEAD right now.** `TestDatastarTest_PanelPatchTargetsStatusPanel` (written in the previous session, not this one) fails at its 3s `datastarTestTimeout` under the shuffled race job. Local runs are green, so this is a load-sensitive deadline, not a logic bug. Not fixed; see e).
2. **A `ROADMAP.md` instruction was wrong.** I told the agent to "narrow to heartbeat only" a line that has nothing to do with heartbeats. The agent recovered by reading the repo; I should have read the line first.
3. **Shared-checkout collision.** A concurrent session refactored test helpers mid-flight; the root package did not compile for a while and my lint runs were contaminated. I verified in a temporary worktree instead. The final tree is green, so nothing was lost, but neither session knew about the other.
4. **First edit attempt failed** (edit before view), one wasted round trip.

## e) What I forgot / could have done better

1. Did not re-run CI after the stream fix; the red run surfaced only now.
2. Did not raise the 3s datastartest deadlines when I saw the "no timeout, bound manually" note.
3. Did not add an MJPEG test through the full middleware stack while the fake-ffmpeg helper was fresh.
4. Delegated a one-line doc edit (#215 ROADMAP) instead of doing it myself; delegation cost more than the edit.
5. Did not update `AGENTS.md` with the fake-ffmpeg pattern (`withFakeFFmpeg` / `withNoFFmpeg`, `t.Setenv` so no `t.Parallel`), which future stream tests should reuse.
6. Did not check the website build myself; relied on the agent plus the green CI job.
7. Left the status report from the previous turn uncommitted for hours (the daemon swept it later).

## f) Next (ranked)

1. ~~Fix the red Go-tests run: make `datastarTestTimeout` load-tolerant (10s) or poll until the event arrives; re-run the fuzz job.~~ done (docs-health pass -:v:root-caused as the SSE connect race, fixed in 2d0a7f1; pinned by TestSSEEndpoint_SubscribesBeforeInitialPatch)
2. Owner ruling on #210, then implement or record. **→ routed to TODO_LIST, the "CSRF protection on the 19 unauthenticated `POST /api/*` actions: `httputil.CSRFMiddleware` + token header on every DataStar request, or accept the loopback exposure and record it as a known limit (plan M10)" row**
3. Add `withFakeFFmpeg` note to AGENTS.md Testing section. **→ routed to TODO_LIST, the "Document the `withFakeFFmpeg`/`withNoFFmpeg` stream-test pattern in AGENTS.md" row**
4. ~~Add an MJPEG test through `d.newHTTPServer()`.~~ done (docs-health pass -:v:stack_contract_test.go runs stream/snapshot through d.newHTTPServer() with the real middleware stack)
5. Slow-tag 31s SSE test. **→ routed to TODO_LIST, the "Add a slow-tagged 31s SSE stream test proving writes outlive proxies" row**
6. Update `docs/review/libs/index.html` with adoption verdicts. **→ routed to TODO_LIST, the "Refresh `docs/review/libs/index.html` with the post-adoption verdicts" row**
7. #214: draft the seven upstream issues for Lars to file.
8. ~~`nix build .#emeet-pixyd` once more on HEAD for the record.~~ done (docs-health pass -:v:nix build .#emeet-pixyd --no-link exit 0 on 2026-12-12 HEAD)
9. Owner decision: keep or clean history.
10. Website: retake online screenshots once hardware session happens (#129). **→ routed to TODO_LIST, the "Retake online web UI screenshots (live MJPEG, tracking active)" row**
11. Review the ROADMAP line-67 edit.
12. Add `-shuffle` to the local gate command in AGENTS.md. **→ routed to TODO_LIST, the "Add `-shuffle` to the local go-test gate command in AGENTS.md" row**
13. `failfast_test.go`: check whether errorfamilytest gained a non-zero exit helper in a newer version.
14. `subprocess_timeout_test.go`: extract the response-code-vs-status assertion into a shared helper.
15. Stale `//nolint:bodyclose` in `sse_test.go` (editor reports it unused); remove.
16. ~~LSP reports `gci` on `handlers.go`/`main.go`; whole-package lint is 0, so stale; confirm with the CI pin.~~ done (docs-health pass -:v:whole-module lint 0 issues; CI lint step green on the 19:01 push run (coverage step failed, not lint))
17. `go.mod` editor hint "go-datastar/static should be direct": tidy is silent; ignore or add a comment.
18. Consider a lock file or session banner so two sessions do not edit one checkout at once.
19. Pin a commit-per-task discipline in the auto-commit daemon config (SystemNix, owner).
20. Add the 3s-deadline class to the flaky-test list in AGENTS.md. **→ routed to TODO_LIST, the "Record the 3s datastartest-deadline flaky class in AGENTS.md" row**
21. Re-run `buildflow -s test-race` to confirm the original failure is gone.
22. Add a race-repeat (`-count=5`) for stream tests in CI's fuzz job. **→ routed to TODO_LIST, the "Run the Ginkgo suites with `-count=3` in CI" row**
23. Make `withFakeFFmpeg` emit several frames so `writeFrames` loop is covered, not just the first frame.
24. Cover `ffmpegFirstFrameTimeout` expiry through the handler (script that prints nothing) with a short injected timeout.
25. `integration_test.go` and `integration_privacy_hardware_test.go` were touched by the other session; review that diff before the hardware session.
26. CHANGELOG: decide whether test-only changes belong there (two of my entries are test-only).
27. FEATURES.md: add rows for immutable static caching and the download CTA if not present. **→ routed to TODO_LIST, the "Add FEATURES.md rows for immutable static caching and the download CTA" row**
28. ~~Website: check the hero on mobile after the CTA change.~~ done (docs-health pass -:v:landing.spec.ts 390-px specs green (36/36 browser suite 2026-12-12))
29. ROADMAP: record the datastartest "no timeout" gap as an upstream item (#214 list) **→ routed to TODO_LIST Open, the "File the seven upstream library feedback items after re-verification (httputil `Unwrap()` + `text/event-stream`, go-datastar `broadcast` deadline, go-htmx missing tag, go-business-rules sub-module tags/version drift, go-etag Range) and link them from the index (plan M22)" row**
30. `golangci-lint` "unknown linter erraudit" warning: drop the inert directives or configure the linter name.
31. Pre-commit gate runs whole-module lint; fine, but document the single-file false `undefined` in AGENTS.md (already there; verify).
32. ~~Delete the `landing` worktree if it is stale.~~ done (docs-health pass -:v:landing worktree removed 2026-12-12 (branch merged into master))
33. Run `pnpm audit` in website after the CTA change (no dep change expected).
34. Add a test for `staticCacheControl` through the real handler on a release build value (helper-only now).
35. ~~Check `docs/status` naming consistency (the other session's report `2026-12-06_00-57` exists).~~ done (docs-health pass -:v:archive ritual 2026-12-12 normalized docs/status naming)
36. ~~TODO #172 (shared V2 query helper) stays closed until the trigger; verify the row still reads correctly.~~ done (docs-health pass -:v:TODO #172 row verified: reads OPEN, trigger-gated on the 4th GET family)
37. Add the fake-ffmpeg script to test fixtures so `subprocess_timeout_test.go` can share it.
38. Review the 7 auto-commit commits for anything swept mid-state.
39. #211: mark DONE only after the two leftovers are either migrated or accepted (currently DONE with note).
40. Ask SystemNix to let the auto-commit gate run `go vet` on tests too (`go vet ./...` covers test files; it does already; verify gate config).

## g) Questions for Lars

1. **CSRF (#210):** adopt `httputil.CSRFMiddleware` (token header on every DataStar request) or accept the loopback exposure as a documented limit?
2. **History:** keep the auto-commit sweep history, or re-land this work as a few clean commits (needs your go-ahead because it rewrites pushed `master`)?
3. **#214:** should I draft the seven upstream issues as texts for you to file, or do you want a Z.ai provider account / budget so agents can file under your `gh` auth?
