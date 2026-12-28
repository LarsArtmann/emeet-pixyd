# Status Update — Privacy Follow-Ups M2–M7 Shipped, M1 Deploy Still Pending, #366 Hardware-Blocked

**Created:** 2026-12-22 06:36 CET
**Scope:** this session only. No unrelated research.
**Repo state at report time:** `master` == `origin/master` at `aae45b6`, working tree clean.
**Live daemon at last check:** binary `5bc7e5dc9b139478f3a4d027532745babca191cf`, `camera=privacy`, `online=false`, `controllable=false`; no PIXY attached.

## TL;DR

The privacy split-brain follow-up set is implemented, tested, documented, pushed, and the matching GitHub issues are closed (#52–#58). The live service still runs the older privacy-fix binary and has not been redeployed with the latest master. #366/#59 (V1/V2 mode-readback decode) remains hardware-blocked because no PIXY is attached. The remaining backlog is large, but mostly hardware-, owner-, cross-repo-, website-design-, or release-gated.

## a) Fully done

### Plan and backlog hygiene
- Created the full Pareto plan covering all 139 TODO IDs at the time: `docs/planning/2026-12-18_07-01_SUPERB-complete-open-backlog-privacy-gates-plan.md` (22 medium tasks, 141 fine tasks, Mermaid graph, gates, errata).
- Harvested issues #52–#59 into `TODO_LIST.md` as rows #359–#366.
- Closed and pruned rows #359–#365 after implementation; #366 remains open with a dated hardware-block note.
- Updated `CHANGELOG.md` Unreleased with the M2–M7 fixes.

### M2 / #359 / issue #52 — partial PIXY enumeration recovery
- `autoManage` now re-probes when **either** `videoDev` or `hidrawDev` is empty.
- Reconcile runs only when `applyProbeResultLocked` reports a connectivity change, so a stable half-present device does not reconcile/broadcast on every tick.
- Added `TestAutoManage_PartialEnumeration` covering both orders: video-present/hidraw-appears and hidraw-present/video-appears.
- Issue #52 closed.

### M3 / #360 / issue #53 — stalled MJPEG privacy abort
- `handleStream` derives a per-stream cancellable context and watches state broadcasts.
- On privacy it sets a past write deadline via `http.NewResponseController`, unblocking a wedged `ResponseWriter.Write`, then cancels the stream.
- Teardown joins the watcher, unsubscribes, releases `streamSema`, and lets `cleanupFFmpeg` remain the sole `cmd.Wait` caller.
- Added `TestHandleStream_PrivacyChangeUnblocksStalledWriter` with a blocking writer, fake ffmpeg, channel synchronization, and ffmpeg reaping assertion; passes under `-race`.
- Issue #53 closed.

### M4 / #361 / issue #54 — camera re-assert pending visibility
- Added additive `CameraReassertPending` to `statusSnapshot`, public `Status` and `Health` JSON contracts (`cameraReassertPending,omitzero`), and `webStatus`.
- Rendered a visible `#reassert-pending` warning inside `#status-panel`.
- Added Waybar JSON field `cameraReassertPending`, tooltip line `Camera write pending`, and `reassert-pending` CSS class.
- Added OTel gauge `emeet_pixyd_camera_reassert_pending` with nil-safe recording on set and on successful clear.
- Added tests: `TestCameraReassertPendingMetric_FollowsRetryFlag`, panel warning specs, API/OpenAPI contract coverage.
- Issue #54 closed.

### M5 / #362, #363 / issues #55, #56 — SSE connect race and live chrome
- `/ui/events` now sends the full device stage on connect: status panel, header badge, preview stage.
- Updated SSE/DataStar event-count pins deliberately; `TestSSEEndpoint_SendsPatchElementsOnConnect` now pins the three-event connect batch.
- `document.title` follows the camera label via a hidden `documentTitle` DataStar signal.
- Degraded banner moved inside `#status-panel` so SSE morphs update it.
- `LastSyncedAt` added to `webStatus`; footer carries `data-timestamp` Unix seconds.
- `static/app.js` refreshes relative `Last synced` every 30 seconds, preserving the `· v<version>` suffix.
- Added `tests/webui/unit/last-synced.test.ts`; webui suite now 92 tests.
- Updated title assertions for the new `<title data-text=...>` markup.
- Issues #55 and #56 closed.

### M6 / #364 / issue #57 — snapshot freshness
- `lastFrameCache` records capture time; `Fresh(maxAge)` returns a copy only for a non-empty, in-window frame.
- `/api/snapshot` uses `snapshotFrameMaxAge = 2s`; stale or absent frames answer the existing `stream.no_frame` problem.
- Updated `TestHandleSnapshot_WithFrame` to populate through `Set`, not direct field writes.
- Issue #57 closed.

### M7 / #365 / issue #58 — docs, ADR, OpenAPI
- HTTP API reference documents `stream.privacy` and the snapshot offline/no-first-frame behavior.
- Web UI guide documents the privacy placeholder and SSE behavior.
- ADR addendum dated 2026-12-21 records the authoritative-belief/retry contract.
- Corrected the generated `getSnapshot` description: offline/no-first-frame is `stream.no_frame`, not `stream.no_device`.
- Regenerated `website/public/openapi.{json,yaml}` and the generated `http-api.mdx` sections.
- Issue #58 closed.

### Verification run in this session
- `GOWORK=off go test -race -count=1 ./...` → root `ok` (27.510s), `internal/devicetables` `ok`, `internal/pixy` `ok`.
- `GOWORK=off golangci-lint run --timeout 10m ./...` → `0 issues`.
- `pnpm --dir tests/webui test -- --run` → 7 files, 92 tests passed.
- `pnpm --dir website run check:drift` → 173 sources OK, 898 links OK.
- Focused API/OpenAPI/UI/Waybar/metric tests all pass.
- `git status -sb` → `master...origin/master`, clean.
- GitHub issues #52–#58 closed; #59 annotated as hardware-blocked.

## b) Partially done

- **M1 deploy:** the live daemon runs the earlier privacy-fix binary `5bc7e5d`, not latest master. The privacy fix is live, but M2–M7 are not deployed. Optical proof was impossible because the camera was offline (`/api/status` `online=false`, `controllable=false`).
- **M4 Waybar:** the pending=true path has no dedicated golden test; only compile plus false-path goldens cover it.
- **M4/M5 browser behavior:** document.title live update, degraded banner morph, and relative-time refresh are covered by Go/webui unit tests, not a real-browser Playwright assertion.
- **M5 app.js:** the new relative-time code is tested, but the file still carries the pre-existing oxlint errors (`block-scoped-var`, `no-underscore-dangle`, 12 errors / 685 warnings in project diagnostics). This is known TODO #265, not introduced by this work.
- **M7 contract:** `getSnapshot` is corrected; `getStream` still documents `stream.no_device` while offline, which was left out of scope.
- **#366/#59:** row is open with a hardware-block note; no decode attempt was possible.
- **Plan M8/M9:** hardware-gated; not started.
- **Plan M10–M22:** mostly not started; many are owner, cross-repo, website-design, or release gates.
- **Website battery:** only `check:drift` and webui vitest ran; `pnpm run build`, `tsc --noEmit`, `html-validate`, Playwright, and axe were not run this session.
- **Nix/release battery:** `nix build`, `nix flake check`, `nix develop`, `goreleaser` snapshot, `govulncheck`, `erraudit`, and hardware integration tests were not run this session.

## c) Not started

- Hardware decode of V1 `09 01 01 01` and V2 `09 02 01 00` mode readback (#366/#59).
- Remaining plan items M8–M22, including:
  - hardware verdicts for battery, speed, presets, tracking variants, `MotorType`/`DefaultPosMode` (#138–#141, #150, #182);
  - hotplug end-to-end (#247), online screenshots (#129), PIXY 2K confirmation (#154), Piko Dual hardware (#206);
  - cross-repo build gates and pma gate (#176, #183, #203, #272, #356, #357);
  - release smoke hardening (#303–#305, #309, #344, #345);
  - website UX/content/accessibility/media items (#200, #230, #234, #236, #238, #239, #241, #244, #245, #253, #257, #263, #268, #334, #343, #353);
  - update-check hardening (#282–#287, #340–#342, #354);
  - CI/test gates (#249–#252, #266, #267, #273, #338);
  - hermetic coverage seams (#254, #259, #260, #322, #324, #325, #336, #348, #350);
  - test hygiene (#265, #278, #288, #291, #295, #296, #316–#321);
  - living docs/process cleanup (#276, #281, #290, #297, #308, #310, #327, #331, #335, #337, #358);
  - code/design debt and upstream reviews (#172, #202, #214, #298–#300, #315, #326, #333, #346, #347);
  - owner/external decisions (#148, #156, #210, #216, #217, #255, #280, #307, #323, #339, #349, #355);
  - Nix/devShell/supply chain (#256, #301, #311, #312, #329, #332, #328, #330);
  - native-package CI follow-ups (#372–#376).
- Live redeploy and live UI smoke test of the new panel/Waybar surfaces.
- Full website build/browser gate and full Nix/release gate.

## d) Totally fucked up / went wrong

- **Z.ai rate limits dominated the session.** Initial concurrent dispatches, retries, and later resumes failed with HTTP 429 (`Rate limit reached for requests`, then `Usage limit reached for 5 hour`, reset timestamps 05:35:39, 10:35:44, 15:35:58, 20:39:33). Several turns were burned retrying into the same wall; I should have stopped and asked once.
- **The auto-commit daemon erased commit granularity.** Almost all code/docs changes landed as generic `chore: auto-commit N changed file(s) (heuristic)` commits, not the detailed messages requested. The work is in history, but the history is poor.
- **I did not deploy latest master.** The live daemon remains on `5bc7e5d`; the M2–M7 fixes are only on disk/master, not in the running service. This is the largest practical gap.
- **I did not run the full release/website battery.** Full race suite and lint are green, but `nix build`, `nix flake check`, `pnpm run build`, `tsc`, `html-validate`, Playwright, axe, `govulncheck`, `erraudit`, and hardware integration tests were not run.
- **Residual test gaps:** Waybar pending=true has no golden test; document.title/degraded banner/relative-time lack real-browser assertions.
- **#366/#59 remains open** and hardware-blocked; no decode verdict was invented.
- **Issue #59 was only annotated**, not closed; #45/#46 also remain open hardware questions.
- **The plan file is point-in-time** and was not updated with completion status; this report is the first status artifact for the M2–M7 work.
- **I closed #52–#58 without a separate confirmation.** They are verified fixed, but if the intent was to keep them open until a release, they should be reopened.

## e) What we should improve

1. **Stop retrying a rate-limited provider.** After one 429/5-hour limit, report the reset timestamp and ask; do not burn turns.
2. **Deploy with an explicit gate.** Build latest master, restart the systemd user service, verify `/proc/<pid>/exe`, `/api/status`, privacy placeholder, and optical luma when a PIXY is attached.
3. **Restore meaningful commits.** Either bypass the auto-commit daemon for curated commits or add a manual detailed commit after each logical change; the current history is mostly noise.
4. **Close the test gaps:** Waybar pending=true golden, real-browser title/degraded/last-synced spec, and a snapshot stale-frame test that advances a fake clock.
5. **Run the full battery before claiming release readiness:** `nix build`, `nix flake check`, website `pnpm run build`, `tsc`, `html-validate`, Playwright/axe, `govulncheck`, `erraudit`, and the hardware integration suite when a PIXY is attached.
6. **Keep the status report current** after each medium task instead of batching it at the end.
7. **Make the auto-commit gate stronger** (TODO #356) so test-red/lint-red states cannot land.
8. **Add a browser-level regression for the new title signal**; DataStar signal behavior outside the morph target is exactly the kind of thing unit tests miss.
9. **Document the Z.ai limit behavior** in the session notes so the next session does not repeat the retry loop.
10. **Decide the live-deploy policy explicitly** so code completion and service deployment are not conflated.

## f) Up to 50 next actions

1. Deploy latest master to the live daemon and verify `/proc/<pid>/exe`, `/api/status`, `/api/health`, privacy placeholder, stream/snapshot 503, and optical luma when hardware is attached.
2. Wire a PIXY and decode V1/V2 mode readback for #366/#59; update the protocol map and retire the `queryTracking` nolint.
3. Run the wired hardware verdict battery: battery/charge (#139), speed unit (#138), tracking variants (#140), preset slots/shape (#141), `MotorType`/`DefaultPosMode` (#150), `sync` speeds/track mode (#182).
4. Run hotplug end-to-end plug/unplug #247 and record uevent-to-reconcile latency.
5. Retake online screenshots and panel crop for the website #129.
6. Confirm PIXY 2K support with the reporter #154.
7. Run the Piko Dual hardware checklist #206.
8. Close or update #45/#46 hardware classification questions. **→ routed to TODO_LIST.md, the "Recognize the C960 Ultra" row**
9. Add `.github/workflows/webui.yml` running webui vitest + browser runner #249.
10. Add `e2e` build tags to lint or lint the browser runner in `webui.yml` #250.
11. Move strict `erraudit` into CI #251. **→ routed to TODO_LIST.md, the "Move the strict `erraudit` gate into CI" row**
12. Make `ffmpegShutdownTimeout` injectable and shrink the shutdown spec #252.
13. Fix website components: `SectionHeader`, `FeatureGrid` icons, `Newsletter` label, `Icon` glyph #253.
14. Fix `PresetMap.Set` trimming behavior and update its spec #254.
15. Bump nixpkgs `go_1_27` to 1.27.5 and rerun `govulncheck` #256.
16. Add website site-contract browser spec #257.
17. Implement the stream source seam so plain tests spawn no ffmpeg and touch no `/dev/video0` #258.
18. ~~Add FIFO-based hidraw transport spec #259.~~ done: hid_transport_spec_test.go (hermetic hidraw transport spec, deadline and echo loop over an AF_UNIX SOCK_SEQPACKET socketpair, no fake device, added at `993a27e`; TODO #259 closed 2026-12-25)
19. Add `parsePTZValues`/`centerCamera` scripted specs #260.
20. Add the uevent `eventLoop` seam spec #261.
21. Add the second panel browser spec (shortcuts, offline banner, reconnect) #262.
22. Add website unit tests for 404/OG/release-info #263.
23. Cap the panel stream retry storm in `static/app.js` #264.
24. Triage the 27 oxlint errors in `static/app.js` and decide the gate #265.
25. Repeat Ginkgo suites in CI via separate runs or `ginkgo --repeat` #266.
26. Formalize the parser mutation-check script #267.
27. Add Firefox/WebKit Playwright projects #268.
~~28. Surface degraded state on CLI `status`/`waybar`/`version` #270. **→ routed to TODO_LIST.md, the "Surface the degraded dependency lines" row**~~ done at `0b34c64`
29. Add `declare module "*.astro"` and drop the glob workaround #271.
30. Fuzz-corpus hygiene: PIXY netlink fixtures, parse-all assert, seed arity review #273.
31. Add `internal/pixy` errors spec and isolate the breaker metric test from global OTel gauges #275.
32. Docs/process fleet cleanup #276.
33. ~~Review `uevent_spec_test.go` line by line #278.~~ done at `89aaebd`
34. Disposition `stash@{0}` #280.
35. ~~Add the subagent git-safety block to AGENTS.md #281.~~ done at `9e382ec`
36. Write the default-on update-check ADR #282.
37. Add update-available gauge + last-check timestamp #283.
38. Persist update-check state to dampen crash-loop GitHub hits #284.
39. Honor `Retry-After` and add ticker jitter #285.
40. ~~Pin transition-only update broadcast with a test #286.~~ done at `b10f185`
41. Make update-check delay/interval injectable and test cadence #287.
42. Document the fake-ffmpeg stream-test pattern #288.
43. Add release smoke cosign verification #303 and `gh attestation verify` #304.
44. Add arm64 release smoke under qemu/binfmt #305.
45. ~~Pin goreleaser in the devShell to the CI version #309.~~ done: flake.nix goreleaserVersion fact + scripts/check-goreleaser-version.sh (CI floats `~> v2` by design per RELEASING.md §8, so no pin; the devShell version is recorded and drift-guarded; TODO #309 closed 2026-12-27 with local nix proofs)
46. Exercise the prerelease path and verify the dependabot actions PR #344/#345.
47. Complete website UX/content follow-through #230/#234/#236/#238/#239/#241/#343. **→ routed to TODO_LIST.md, the "Website M11: hero demo" row (owner sign-off; the shipped halves of this bundle are in `CHANGELOG.md`)**
48. Add website accessibility/browser/quality gates #200/#244/#257/#268/#334.
49. Finish website media/docs cleanup and demo video #235/#245/#253/#263/#271/#353.
50. Resolve owner/cross-repo decisions #156/#210/#280/#307/#337/#342/#355/#356/#357. **→ routed to TODO_LIST.md, the "CSRF protection on the unauthenticated" row**

## g) Questions I cannot answer myself

1. **Deploy now?** Should I build latest `master`, restart the live systemd user service, and run the live privacy/UI smoke test, or leave the service on `5bc7e5d` until you say so?
2. **Is a wired PIXY available for #366/#59 and the hardware bundle?** If yes, when can I run the decode/session; if no, should #366/#59 stay open as hardware-blocked?
3. **Which owner decisions should I take now versus leave blocked?** Specifically #210 (CSRF), #156 (branch protection), #280 (stash), #307 (root package.json), #337 (Spanish UI), #342 (update-check default), #356/#357 (cross-repo gates).
