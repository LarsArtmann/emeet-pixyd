# Status: Privacy split-brain fixed (reconcile, sync, media guards, reactive web preview)

**Date:** 2026-12-17 12:45 CET
**Session scope:** user reported `https://emeet-pixyd.home.lan/` showing a live image and "Online" while highlighting Privacy mode. This report covers ONLY this session's investigation, fixes, tests and observations. Current tree is clean; all session changes landed through 11 auto-commit sweeps (`7eb08bf..3c5124e`).

**Scope line — what this report VERIFIED:**
- Live evidence captured before changes: `state.json` + `/api/status` said `camera=privacy`, `online=true`; `/api/snapshot` served a bright frame (mean luma 113/255); a running `ffmpeg` (PID 3333034, started 11:54:02) was blocked in `anon_pipe_write`; journal showed at 11:53:25 `partial PIXY device`, `reconcile: camera query failed, keeping persisted mode` with `hid.query_no_response`.
- Root causes traced in source: `reconcileOnDeviceAppear` returned early on query failure without writing camera mode; fresh installs and `sync` adopted camera mode from the untrusted V1 query (`09 01 01 01`, constant `0x02` on wired firmware, TODO #166); hotplug only reconciled on video-node transition; header badge + preview were outside `#status-panel` so SSE never morphed them; `/api/stream` + `/api/snapshot` had no privacy guard; `lastFrameCache` was not cleared when privacy was entered.
- Verification run: `GOWORK=off go test -count=1 ./...` green; `GOWORK=off go test -race -count=1 ./...` green (root 30.995s, devicetables 1.346s, pixy 2.020s); `GOWORK=off golangci-lint run --timeout 2m ./...` = **0 issues**; `go vet ./...` green; `gofumpt -l .` clean; `templ generate` no diff; `templ fmt` no change; docs drift tests (`TestFeatures|TestWebsite|TestStatic|TestWeb`, `TestDeviceRegistry|TestWebsite|TestFeatures|TestChangelog|TestReleaseNotes|TestNixFiles`) green; `tests/webui` vitest **90/90** passed.
- Live hardware verification after re-asserting privacy on the running daemon: direct `v4l2-ctl` frame mean normalized `0.655` while tracking vs `0.143` while privacy (lens covered). During the debugging window a blocked old-binary `ffmpeg` (SIGTERM ignored while stuck in pipe write) was force-killed with SIGKILL to release the stream semaphore.

**Scope line — what this report did NOT verify:**
- **The new binary is NOT deployed.** The running systemd service still executes `/nix/store/2wka7m5gjvrlxiy0axjk67g1w43qgq3w-emeet-pixyd-54a769a27d065012d11510453ea2b6d5e5098b8f/bin/emeet-pixyd` (old commit). Only source repo fixes + manual `emeet-pixyd privacy` were applied live.
- `nix build`, `nix flake check`, `nix fmt`, website build/Playwright e2e, `erraudit` strict, `govulncheck`, CI fuzz loop, `-tags=integration` hardware suites — none re-run this session.
- Hotplug eventLoop trigger change and mid-stream privacy abort have no dedicated new unit tests.
- `TODO_LIST.md` and the ADR were not updated; website API/web-ui docs were not updated beyond `cli-reference.mdx`.
- First manual live `privacy` write result was ambiguous (stale cached snapshot + blocked stream); later track/privacy optical check resolved hardware state, but the first reading was not fully re-diagnosed.

---

## a) FULLY DONE

| # | Item | Evidence |
|---|------|----------|
| a1 | Root-caused live split-brain: USB replug reset camera to boot default, reconcile mode query timed out and returned early, daemon/UI stayed privacy while lens open | journal 11:53:25; live snapshot bright; state/API privacy |
| a2 | Reconcile no longer queries/adopts V1 camera mode: always re-asserts believed camera mode (persisted intent or privacy default) | `device.go` `reassertCameraModeLocked`, `reconcileOnDeviceAppear` |
| a3 | Failed camera re-assert is retried: `cameraReassertPending` set on failure, cleared by successful `writeTracking`, retried in `autoManage` even with auto=off | `device.go`, `auto.go`, `main.go`; `TestReconcile_RetriesFailedCameraWriteOnAutoManage` |
| a4 | Hotplug reconcile triggers when device becomes fully present (video AND hidraw), not only when video node transitions | `main.go` eventLoop oldHidraw/newHidraw condition |
| a5 | `sync` stopped adopting camera mode from untrusted V1 query: re-asserts camera belief, adopts audio/gesture only | `device.go` `syncStateLocked`; rewritten simulator sync tests |
| a6 | Fresh-install reconcile now asserts believed camera mode instead of adopting from lying query | `TestReconcile_FreshStateReassertsBelievedCamera` |
| a7 | Privacy media guard: `/api/stream` + `/api/snapshot` answer 503 `stream.privacy` while privacy intent is active | `stream.go` `errStreamPrivacy`, `checkDevice`, `handleSnapshot` |
| a8 | Active stream loop checks privacy each frame and exits; entering privacy clears `lastFrameCache` in `writeTracking` mutator | `stream.go` `writeFrames`; `device.go`; `TestSetTracking_PrivacyClearsCachedFrame` |
| a9 | Snapshot ordering fixed: no-device still returns `no frame available`, device+privacy returns `stream.privacy` | `stream.go`; `http_status_spec_test.go` green |
| a10 | Reactive device stage: new `deviceBadge` + `previewStage` templates; header badge and preview are SSE/action-patched only when online/device/privacy key changes (`previewKey`) | `templates.templ`, generated `templates_templ.go`, `handlers.go` |
| a11 | Preview hides live `<img>` + snapshot button while privacy active, shows "Privacy mode: lens covered" placeholder | `templates.templ`; `web_ui_spec_test.go`; `http_actions_spec_test.go` |
| a12 | `app.js` stream recovery handles morph-created preview image via document capture listeners (`load`/`error` targeting `#preview-img`), with new vitest regression test | `static/app.js`; `tests/webui` 90/90 |
| a13 | New/updated tests: reconcile suite, simulator sync suite, SSE privacy stage patch, action stage morph, privacy stream/snapshot/setTracking tests, e2e panel spec additions | test files listed above; all run green |
| a14 | Test-hygiene fixes encountered on the hardware-bearing host: PTZ SSE tests wired to simulator + noop parsePTZ; breaker metric test stubs `probeDevices` so real PIXY cannot reset strikes | `sse_test.go`, `sse_datastartest_test.go`, `observability_test.go` |
| a15 | Docs/memory updated: CHANGELOG Unreleased Fixed entry; AGENTS reconcile/sync/lock-contract/privacy-media/testing notes; FEATURES rows; DOMAIN_LANGUAGE glossary/command row; README + website `cli-reference.mdx` sync wording; main help text | repo docs; docs drift tests green |
| a16 | Live camera re-asserted to privacy and optically verified covered (track mean 0.655 vs privacy mean 0.143); stale blocked old-binary ffmpeg killed to free stream semaphore | live `v4l2-ctl` measurements; process table |

## b) PARTIALLY DONE

| # | Item | Gap |
|---|------|-----|
| b1 | Deployment | New code is in git only; live systemd service still runs old store binary. Must rebuild and restart/deploy to get new UI/server guard/retry behavior live. |
| b2 | Docs coverage | Updated CHANGELOG/AGENTS/FEATURES/DOMAIN_LANGUAGE/README/cli-reference, but website `http-api.mdx` does not document `stream.privacy` or snapshot privacy guard; website web-ui docs do not describe the privacy placeholder; ADR `2026-10-01_camera-intent-vs-connectivity.md` not amended; `TODO_LIST.md` not updated. |
| b3 | Hotplug trigger test | Condition changed to `(oldVideo == "" || oldHidraw == "") && newVideo != "" && newHidraw != ""`, but no spec drives `eventLoop` through a video-first/hidraw-second or hidraw-first sequence (TODO #261 already notes eventLoop seam specs are missing). |
| b4 | Mid-stream privacy abort test | `writeFrames` now checks privacy between frames, but no test pushes an active stream, flips privacy, and asserts the handler exits/cleans ffmpeg. |
| b5 | Device-stage online transition test | Privacy transition is pinned (`TestSSEEndpoint_PrivacyChangePatchesDeviceStage`); online/offline device badge + stage morph via broadcast/probe is not directly pinned; unrelated-update gating only indirectly covered. |
| b6 | Retry-flag lifecycle | Test covers failure -> retry -> success and pending cleared on success; not covered: pending cleared by a user mode write, pending behavior across device removal/replug, or repeated commit failures tripping the breaker. |
| b7 | Browser e2e | Added `swaps the live preview for a privacy placeholder...` to `tests/webui/e2e/panel.spec.ts` and adjusted snapshot test ordering, but Playwright e2e was not run (no chromium invocation this session). |
| b8 | Website checks | `TestWebsite` Go drift test passed, but website `pnpm build`, `html-validate`, `tsc --noEmit`, and website vitest/Playwright were not run after the `cli-reference.mdx` table text edit. |
| b9 | Full build/lint gates | Race Go tests, golangci-lint, vet, gofumpt, templ checks green; `nix build`, `nix flake check`, `erraudit`, `govulncheck`, `-tags=integration` not run. |
| b10 | Live observation | The first manual privacy write happened while a blocked old-binary ffmpeg held the stream; snapshot stayed stale (old binary cached last frame). We killed ffmpeg and re-tested track vs privacy; the exact reason the first privacy print read bright (0.383) then later dark (0.143) was not fully isolated (likely stale frame/stream/auto-exposure, but not proven). |

## c) NOT STARTED

| # | Item | Why it matters |
|---|------|----------------|
| c1 | Deploy/rebuild new daemon binary and verify new UI + 503 privacy guards live | Live service still old code; user-facing fix not active until deploy |
| c2 | Expose `cameraReassertPending` / hardware mismatch as user-visible degraded/error state + metrics | Currently failures only log and retry; UI can show Privacy while hardware write is still failing |
| c3 | Cancel/terminate a stalled active stream when privacy activates | A blocked `responseWriter.Write` can pin ffmpeg/sema/camera indefinitely; privacy loop cannot check while blocked (observed with old binary stuck 20+ min in `anon_pipe_write`) |
| c4 | #166 decode of mode query semantics / V2 mode query verification | `queryTracking` now unused at runtime (kept for integration diagnostics); readback trust remains unresolved |
| c5 | Update `TODO_LIST.md` rows/notes and add new follow-up rows | Open work state not yet harvested into TODO_LIST |
| c6 | Update ADR with addendum for reconcile/sync "belief is authoritative" rule | Decision record currently says fresh installs adopt hardware / sync reconciles camera; stale |
| c7 | Website API docs for `stream.privacy` and media endpoints | Public HTTP API contract gained a new error code |
| c8 | Integration hardware suite run (`-tags=integration`) | Real PIXY privacy/optical + battery checks not rerun with new code |
| c9 | CI-style gates not run: nix build/flake, govulncheck, erraudit, fuzz loop, coverage floor | Release confidence gap |
| c10 | Playwright browser run for new privacy placeholder e2e test | Browser-level reactivity not proven in real browser this session |

## d) TOTALLY FUCKED UP

| # | Item | State |
|---|------|-------|
| d1 | No test/code regression was shipped red: final race suite, lint, vet, docs pins, vitest all green | Clean |
| d2 | **Live daemon is still the old binary** | Deployed state does NOT include this fix yet; only manual privacy re-assert restored current camera state |
| d3 | **Pre-existing stuck-stream flaw remains possible** | Old binary had an ffmpeg blocked in `anon_pipe_write` for ~20 minutes holding `streamSema`; new code checks privacy between frames but cannot abort a handler blocked inside `Write` to a paused/stalled client. UI removing `<img>` usually aborts the request, but non-browser/stalled clients can still pin it. |
| d4 | **Silent retry window risk** | If `setTracking` fails at device appear, `cameraReassertPending` retries but nothing surfaces to UI/health/metrics; for the retry window belief says privacy while hardware may still be open. Server media guard protects remote frames, but physical lens may be open with no alert. |
| d5 | **Mode readback still undecoded (#166)** | `queryTracking` kept only for integration diagnostics; real firmware still answers constant `0x02`; no V2 mode query wiring/verification yet |
| d6 | **Docs/report corpus partially stale** | TODO_LIST, ADR, website API/web-ui docs not updated; new status report not yet indexed/archived per docs-health ritual |

## e) WHAT WE SHOULD IMPROVE

1. **Surface failed camera re-asserts.** A log line + silent retry is not enough for a privacy-critical invariant. Add a degraded reason / status error / web banner / metric when `cameraReassertPending` is true, and clear it visibly on success.
2. **Make stream cancellation event-driven.** Add a per-stream cancel (subscriber/watch on state change or context derived from daemon) so entering privacy immediately kills ffmpeg and frees `streamSema`, even if the HTTP writer is blocked. Do not rely only on the browser removing `<img>`.
3. **Test the hotplug state machine, not only reconcile directly.** We changed eventLoop's trigger condition but did not add an eventLoop/uevent seam spec for partial enumeration order (video-only then hidraw, or hidraw-only then video).
4. **Test active stream privacy abort.** The current tests cover initial refusal and frame cache clearing, not mid-stream termination/ffmpeg cleanup.
5. **Test device-stage patch gating and online/offline transitions.** Privacy was pinned; online badge/stage broadcast and "no extra patches on unrelated updates" deserve explicit assertions.
6. **Update docs in the same change.** Website HTTP API (`stream.privacy`), web UI docs (privacy placeholder), ADR addendum, TODO_LIST notes should have been edited with the code, not left as follow-ups.
7. **Deploy discipline.** Verify live service binary/commit after a fix; `systemctl status` showing the old store hash was a signal we noticed only after manual debugging. Rebuild/restart should be part of the definition of done when a hardware bug is reported live.
8. **Hermetic tests on hardware hosts.** Two existing PTZ SSE tests and the breaker metric test failed only because real hardware was attached; we fixed those encountered but more specs still default to real `hidraw`/`parsePTZ`. Prefer simulator/noop defaults where no hardware is under test.
9. **Keep the unused `queryTracking` debt explicit.** Either keep it clearly marked integration-diagnostic-only (done) or fold it into a proper #166 decode test/tool; don't let it drift back into runtime adoption.
10. **Fresh-install semantics changed deliberately.** We changed first-run behavior from adopt-hardware to assert-privacy-default and save state. This is privacy-safe, but it is a product-visible behavior change; document it prominently and confirm with owner.

## f) UP TO 50 THINGS WE SHOULD GET DONE NEXT

| # | Next action | Priority |
|---|-------------|----------|
| f1 | Build & deploy/restart the daemon with the new binary; verify live UI shows privacy placeholder, `/api/stream` + `/api/snapshot` answer 503 in privacy, and no stale image | HIGH |
| f2 | Run `nix build --no-link`, `nix flake check --no-build`, `nix fmt` on the final tree | HIGH |
| f3 | Run `erraudit ./... --type-aware --enforce-go-error-family --enforce-samber-oops --enforce-generic-return` strict and `govulncheck ./...` | HIGH |
| f4 | Run `-tags=integration` hardware tests with PIXY attached (privacy optical + battery), verify no regression | HIGH |
| f5 | Add a test that flips privacy while a stream is active and asserts handler exits / ffmpeg cleanup / semaphore release | HIGH |
| f6 | Implement per-stream cancellation on privacy transition so a blocked writer cannot hold ffmpeg/sema indefinitely | HIGH |
| f7 | Surface `cameraReassertPending` as degraded/status/UI state (banner/toast/health), not only logs | HIGH |
| f8 | Add metric/counter for camera re-assert failures and pending duration; alert/log rate limiting | MED |
| f9 | Add eventLoop hotplug seam tests for video→hidraw and hidraw→video ordering | MED |
| f10 | Add tests for `handleEvents` device-stage online/offline broadcast patch and badge flip | MED |
| f11 | Add test proving unrelated broadcasts do not emit device-stage patches (previewKey gating) | MED |
| f12 | Add test for pending flag cleared by successful user mode command before autoManage retry | MED |
| f13 | Decide/document pending flag behavior when device disappears/reappears before retry success | MED |
| f14 | Add repeated-commit-failure retry test and verify circuit-breaker interaction | MED |
| f15 | Update `TODO_LIST.md`: amend #166/#182 notes; add rows for stream cancel, reassert status surface, hotplug tests, website docs | HIGH |
| f16 | Add addendum to `docs/adr/2026-10-01_camera-intent-vs-connectivity.md` for authoritative-belief reconcile/sync | MED |
| f17 | Update `website/src/content/docs/reference/http-api.mdx` with `stream.privacy` and snapshot/stream privacy behavior | MED |
| f18 | Update website web-ui guide with privacy placeholder/preview behavior | MED |
| f19 | Run website `pnpm build`, `tsc --noEmit`, `html-validate`, vitest + Playwright after doc/UI edits | MED |
| f20 | Run `tests/webui` Playwright e2e (or add CI workflow #249) to execute the new privacy placeholder spec | MED |
| f21 | Update `docs/status/README.md` live-report table / docs-gates cadence for this report if required | LOW |
| f22 | Re-run race + lint after any follow-up code change, exactly as a single clean step | MED |
| f23 | Add explicit test that `sync` error path (camera reassert failure) returns error / web error toast | MED |
| f24 | Add explicit `sync` test asserting no tracking `SendRecv` query in both simulator sync tests | LOW |
| f25 | Review `sync` double broadcast/save from `setTracking` + secondary adopt; simplify/test event counts | LOW |
| f26 | Add test that fresh reconcile saves state and marks persisted intent (new side effect) | LOW |
| f27 | Add partial-device test: video present + hidraw absent, reconcile sets pending, later hidraw appear retries | MED |
| f28 | Add `TestHandleStream_RefusedInPrivacyMode` assertion that ffmpeg is never spawned in privacy (scripted ffmpeg) | LOW |
| f29 | Add test for snapshot after privacy->tracking works again (no stale frame, fresh stream required) | LOW |
| f30 | Check `app.js` stream recovery when privacy toggled during a pending retry timer (clear timer / no leak) | MED |
| f31 | Add unit test for `previewKey` / handler action stage patch order with toast script last | LOW |
| f32 | Verify e2e snapshot test order-independence after adding `chooseMode Track` | LOW |
| f33 | Inspect auto-commit commit range for any red intermediate tree and confirm no placeholder hashes (`TestNixFiles` already green) | LOW |
| f34 | Revisit #166: decide whether to decode V1 mode query or wire/verify official V2 `V2GetDeviceMode` | HIGH |
| f35 | Add a hardware-session checklist to RELEASING/status docs for mode readback + hotplug verification | LOW |
| f36 | Consider exposing a CLI/status field `hardware_mismatch` or `camera_pending` for widgets/Waybar tooltip | MED |
| f37 | Add `/api/status` additive field if mismatch surfaced (would be a public contract change, document carefully) | LOW |
| f38 | Review `handleSnapshot`+`checkDevice` privacy guard duplication and share one helper/error path test | LOW |
| f39 | Confirm privacy guard behavior in `/api/health` (currently health only reflects online/degraded; decide if privacy should not degrade) | LOW |
| f40 | Test `writeTracking` mutator order: clearing `lastFrame` under `d.mu` race-tested (already race green); add explicit concurrent snapshot/privacy test if desired | LOW |
| f41 | Check blocked-stream cleanup path in `cleanupFFmpeg` after SIGKILL of stuck ffmpeg (logs/manual observation; add unit if possible) | MED |
| f42 | Clean up `/tmp/current-snap*.jpg` scratch files from debugging (outside repo, housekeeping) | LOW |
| f43 | Re-evaluate website/README sync wording once #166 decode lands (current wording is "re-assert camera, adopt audio/gesture") | LOW |
| f44 | Update `FEATURES.md` "Panel Browser Suite 89 checks" count if e2e count should reflect added test | LOW |
| f45 | Add stale-frame regression: entering privacy clears lastFrame even with active writeFrames feed | LOW |
| f46 | Consider a short timeout/cancel guard for stalled MJPEG clients (separate from `WriteTimeout: 0` SSE) | HIGH |
| f47 | Run CI fuzz loop targets once after Go changes (CI asserts fuzz list; no fuzz code touched) | LOW |
| f48 | Check coverage with CI command to ensure new branches stay above 80% floor | MED |
| f49 | Plan release notes/changelog section when next release is cut (Unreleased Fixed already has the entry) | LOW |
| f50 | Review whether privacy default assertion on fresh install should be documented in README/website quick-start (privacy lens covers on first start) | MED |

## g) ASK ME UP TO 3 QUESTIONS I CANNOT FIGURE OUT MYSELF

1. **Deployment:** Should I rebuild and deploy/restart the live NixOS/systemd service now with the new binary (so the new UI placeholder, 503 privacy guards, and retry behavior are actually live), or do you want to run your own deploy/switch flow and only inspect the repo changes first?
2. **Fresh-install and sync product semantics:** I changed both to treat daemon belief as authoritative for camera mode (fresh install asserts the privacy default onto hardware; `sync` pushes camera belief and only adopts audio/gesture) because the V1 readback lies on wired hardware (#166). Is that the permanent contract you want until #166 is decoded, or do you want `sync` to avoid touching camera mode entirely / report a warning instead?
3. **Privacy failure UX:** When a device-appear camera write fails and is being retried, should the daemon expose a user-visible degraded/error state (web banner/health/degraded reasons/Waybar), or is log-only retry acceptable for now? (I recommend surfacing it, but that is a product/interface decision.)
