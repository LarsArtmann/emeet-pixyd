# Pareto Plan: Complete Open Backlog (privacy split-brain follow-through + all open TODOs)

**Created:** 2026-12-18 07:01 CET
**Sources:** `TODO_LIST.md` (139 open/partial/blocked rows after harvesting issues #52-#59 as #359-#366), `ROADMAP.md`, the 2026-12-17 status report `docs/status/2026-12-17_12-45_privacy-split-brain-reconcile-sync-web-media-fixed.md`, recent plans/reports in `docs/planning/` and `docs/status/`, and the eight open issues #52-#59 (plus #45/#46 mapped to rows #217/#323).
**Consumer commit at planning time:** `f5375fc`
**Scope:** all 139 IDs in `TODO_LIST.md` (`129`-`366` as present), including blocked/owner-decision rows and the eight newly filed split-brain issues. One operational task (M1, deployment of the already-landed privacy fix) is added because the live service still runs the pre-fix binary.
**Principle:** close the live privacy correctness gap first, then remove the remaining split-brain windows, then make the proof/gates durable; never verschlimmbessern. Every task ends with its focused tests and the repo gates green, and no task is called done from logs alone.

## Errata / freshness corrections (read before trusting `TODO_LIST.md`)

- **#359-#366 were added 2026-12-18** from GitHub issues #52-#59; they were already open issues but absent from `TODO_LIST.md`. Open issue #45 maps to `#217`; #46 maps to `#323`; issue #6 maps to `#154` (no duplicate tasks added).
- **#275 partially moved on 2026-12-17:** `TestBreakerStateMetric_MirrorsAccounting` now stubs `deps.probeDevices` so a real PIXY cannot reset breaker strikes; the global OTel gauge isolation half remains open and is in M4/F4.5.
- **#166/#182/#59 refreshed:** since the 2026-12-17 fix, `reconcileOnDeviceAppear` and `syncStateLocked` never adopt camera mode from the V1 query (`09 01 01 01`); they re-assert persisted belief and retry via `cameraReassertPending`. Hardware decoding of V1/V2 readback and retiring the `queryTracking` nolint remain open in M8.
- **#249 wording drift:** the row says "89-check panel suite"; `tests/webui` currently reports 90 vitest checks (the 2026-12-17 stream-recovery test was added). M16/F16.1 reconciles the count when it writes the workflow.
- **#258 still open:** stream tests use scripted `withFakeFFmpeg`/`withNoFFmpeg`, but the injectable stream source seam and no-`/dev/video0` plain-test guarantee are not implemented yet (M3/F3.4).
- **#219 still hardware-blocked:** MJPEG framing is pinned with scripted ffmpeg; the browser/device pass remains in M3/F3.6, bundled with the wired hardware session.
- **Website plan carry-over:** the 2026-12-06 plan rows #220-#246 are closed or partial; only the open remainders are carried into M12-M14 (no re-dispatch of shipped work).

## 1) What delivers the result? (Pareto tiers)

Total planned effort: **1462 minutes (~24.4 h)** across **22 medium tasks** and **141 fine tasks** (fine max 12 min). Tiers are cumulative effort, rounded to the named Pareto slice:

- **1% → 51% (30 min, ~2.1%): M1.** Deploy the already-landed privacy fix. Until the live service restarts on the new binary, the server privacy guards, reactive preview and corrected reconcile/sync remain passive.
- **4% → 64% (+45 min, cumulative 75 min / ~5.1%): add M2.** Partial enumeration recovery is a tiny condition change that removes a whole split-brain class (video found, hidraw missing -> no HID recovery).
- **20% → 80% (+236 min, cumulative 311 min / ~21.3%): add M3-M6.** Close the remaining live split-brain windows: stalled MJPEG pins the camera/privacy transition; re-assert failures look green; UI chrome/initial SSE stay stale; stale snapshot cache and slow-proxy proof.
- **Remaining 80% (other half of 100%, 1151 min / ~78.7%): M7-M22.** Docs/contracts, hardware verification bundle, cross-repo/release gates, website/content, update-check hardening, CI/test seams, living docs, debt/upstream reviews, owner decisions, Nix/toolchain. Every one of the remaining open TODO rows is assigned here.

### Why those tasks are the 1% / 4% / 20%

- **M1** is the only task whose result is immediately visible to the household user: a privacy toggle that truly blocks the lens and refuses media on the live URL. It is 30 minutes of build+deploy+optical verification.
- **M2** is one boolean condition + tests; without it a partial USB enumeration leaves the daemon polling forever with no HID reconciliation (issue #52).
- **M3** removes the stalled-client/ffmpeg/semaphore pin (issue #53) that can make privacy changes ineffective while the hardware is still streaming.
- **M4** makes the remaining retry window honest (issue #54) and adds degraded observability (#270/#275).
- **M5** closes the page-render/SSE race (#55) and stale title/degraded/relative-time surfaces (#56/#314/#262).
- **M6** closes the stale snapshot cache (#57) and adds the slow-stream proxy proof (#289).

## 2) Comprehensive plan (medium granularity, 30-100 min each, ALL TODOs)

Sorted by importance/impact/effort/customer-value (order M1 -> M22). Effort is the sum of the fine tasks underneath. Customer value is what a user/operator of the daemon notices.

| # | Task | Tier | Impact | Effort | Customer value | TODOs covered | Depends on |
| --- | --- | --- | --- | ---: | --- | --- | --- |
| M1 | Deploy privacy split-brain fix and verify live behavior | 1% | CRITICAL | 30 min | Live server runs the new binary: privacy covers the lens, stream/snapshot refuse, UI shows the placeholder | ops (not a TODO row) | owner deploy gate |
| M2 | Partial PIXY enumeration recovery + hotplug eventLoop seam (#52/#261) | 4% | HIGH | 45 min | A replug that briefly enumerates video-only or inaccessible hidraw recovers automatically instead of stranding HID control | 261, 359 | nothing |
| M3 | Stalled MJPEG cancellation, stream source seam and retry storm (#53/#258/#219/#264) | 20% | HIGH | 72 min | Privacy toggle or stalled client cannot pin ffmpeg/semaphore/camera; stream tests become hermetic; retry storm capped | 219, 258, 264, 360 | nothing |
| M4 | Camera re-assert mismatch visibility + degraded observability (#54/#270/#275) | 20% | HIGH | 54 min | Users/operators see when privacy belief is not yet confirmed on hardware; degraded state reaches CLI/Waybar; metric tests isolated | 270, 275, 361 | M1 for live verification only |
| M5 | Reactive UI completeness + second panel browser spec (#55/#56/#314/#262) | 20% | HIGH | 70 min | No stale badge/preview/title/degraded footer; burst updates coalesce; browser spec covers panel interactions | 262, 314, 362, 363 | M4 (status fields for surface tests) |
| M6 | Snapshot freshness + slow-stream proof (#57/#289) | 20% | HIGH | 40 min | `/api/snapshot` cannot serve an arbitrary old frame while online; slow SSE writes stay covered by a tagged test | 289, 364 | nothing |
| M7 | Privacy docs/contract sync (issue #58) | remaining 80% | HIGH | 45 min | Website/API/ADR/TODO tell the truth about `stream.privacy`, privacy UI, authoritative reconcile/sync | 365 | M1, M2, M3, M4, M5, M6 |
| M8 | Mode readback decode + wired hardware bundle (#59/#166/#138/#139/#140/#141/#150/#182) | remaining 80% | HIGH | 92 min | Mode/speed/battery/preset/variant readback becomes hardware-pinned or explicitly write-only, with #166 closed | 138, 139, 140, 141, 150, 166, 182, 366 | G-HW (attached PIXY session) |
| M9 | External hardware confirmations, hotplug e2e and online screenshots (#129/#206/#154/#247) | remaining 80% | HIGH | 55 min | Supported-device, hotplug and website proof claims are confirmed on real hardware or remain clearly blocked | 129, 154, 206, 247 | G-HW |
| M10 | Cross-repo build gates + one-command pre-tag check (#176/#183/#203/#272/#356/#357) | remaining 80% | HIGH | 88 min | Bad commits and release mistakes are blocked by stronger gates; SystemNix deploy wiring is active or explicitly deferred | 176, 183, 203, 272, 356, 357 | G-OWNER / G-CROSSREPO |
| M11 | Release pipeline/smoke hardening (#303/#304/#305/#309/#344/#345) | remaining 80% | MED | 64 min | Release smoke jobs verify signatures/attestations/arm64; tooling pins and prerelease/dependabot paths proven | 303, 304, 305, 309, 344, 345 | M10 for release check script |
| M12 | Website UX/content follow-through (#230/#234/#236/#238/#239/#241/#343) | remaining 80% | MED | 84 min | Landing/docs content is owner-approved, accurate and install-friendly; remaining proof gaps close | 230, 234, 236, 238, 239, 241, 343 | G-WEBSITE (owner sign-off / gates G0/G4) |
| M13 | Website accessibility/browser/quality gates (#200/#244/#257/#268/#334) | remaining 80% | MED | 55 min | Accessibility, site-contract, cross-browser and Lighthouse budgets are gated or explicitly blocked | 200, 244, 257, 268, 334 | G-WEBSITE-GRAPHICAL for #200 |
| M14 | Website media/docs cleanup + demo video (#235/#245/#253/#263/#271/#353) | remaining 80% | MED | 78 min | Website remaining components/tests/docs media are finished; demo video refresh plan/execution advances | 235, 245, 253, 263, 271, 353 | G-HW for real footage, G-WEBSITE |
| M15 | Update-check hardening + privacy note (#282-#287/#340/#341/#342/#354) | remaining 80% | MED | 74 min | Update checks are documented, observable, polite to GitHub and exposed to Waybar | 282, 283, 284, 285, 286, 287, 340, 341, 342, 354 | nothing |
| M16 | CI/test gates (#249/#250/#251/#252/#266/#267/#273/#338) | remaining 80% | HIGH | 82 min | CI enforces webui browser tests, lint tags, erraudit, shuffle/repeat, mutation/fuzz hygiene and faster stream tests | 249, 250, 251, 252, 266, 267, 273, 338 | M3 for webui stream tests |
| M17 | Hermetic coverage seams (#254/#259/#260/#322/#324/#325/#336/#348/#350) | remaining 80% | MED | 80 min | Gap-heavy transport/PTZ/preset/fuzz paths gain deterministic tests; flaky/hardware-dependent tests become hermetic | 254, 259, 260, 322, 324, 325, 336, 348, 350 | nothing |
| M18 | Test hygiene sweep (#265/#278/#288/#291/#295/#296/#316-#321) | remaining 80% | LOW/MED | 66 min | Tests and review reports are honest, deduplicated, formatter-consistent and easier to trust | 265, 278, 288, 291, 295, 296, 316, 317, 318, 319, 320, 321 | nothing |
| M19 | Living docs/process cleanup + ROADMAP sweep (#276/#281/#290/#297/#308/#310/#327/#331/#335/#337/#358) | remaining 80% | LOW/MED | 68 min | Living docs, fleet notes, reports and roadmap stay consistent; stale process notes stop misleading sessions | 276, 281, 290, 297, 308, 310, 327, 331, 335, 337, 358 | nothing |
| M20 | Code/design debt + upstream reviews (#172/#202/#214/#298/#299/#300/#315/#326/#333/#346/#347) | remaining 80% | LOW/MED | 78 min | Design debt, upstream library feedback and small product/debt items are triaged or implemented without destabilizing the daemon | 172, 202, 214, 298, 299, 300, 315, 326, 333, 346, 347 | nothing |
| M21 | Owner/external decision dispositions (#148/#156/#210/#216/#217/#255/#280/#307/#323/#339/#349/#355) | remaining 80% | MED | 74 min | Owner-blocked decisions and external reports are explicitly dispositioned so the backlog stops pretending they are actionable | 148, 156, 210, 216, 217, 255, 280, 307, 323, 339, 349, 355 | G-OWNER |
| M22 | Nix/devShell/toolchain/supply chain (#256/#301/#311/#312/#329/#332/#328/#330) | remaining 80% | LOW | 68 min | Nix devShell/toolchain supply chain stays pinned, hermetic and easy to rebuild | 256, 301, 311, 312, 328, 329, 330, 332 | nothing |

## 3) Detailed plan (fine granularity, <=12 min each, ALL TODOs)

141 fine tasks, sorted in the same priority order as the medium plan. Every TODO ID in `TODO_LIST.md` (139/139) appears in at least one fine task; the `Covers` column is the audit trail.

| # | Task | Covers TODO | Impact | Effort | Customer value | Depends on |
| --- | --- | --- | --- | ---: | --- | --- |
| F1.1 | Confirm clean master, build new daemon binary (`nix build --no-link`), record commit | - | HIGH | 8 min | deployable artifact | none |
| F1.2 | Deploy/restart systemd user service with the new binary; verify `/proc/<pid>/exe` points at the new store path | - | CRITICAL | 8 min | live daemon runs fixed code | F1.1 |
| F1.3 | Live verify privacy placeholder (no img/snapshot), `/api/stream`+`/api/snapshot` 503 `stream.privacy`, optical luma covered | - | CRITICAL | 8 min | user-visible privacy contract proven | F1.2 |
| F1.4 | Record deploy evidence in status report/TODO and confirm rollback path | - | MED | 6 min | auditable deployment | F1.3 |
| F2.1 | Change `autoManage` to re-probe when `videoDev == "" \|\| hidrawDev == ""` with a bounded rate limit | 359 | HIGH | 12 min | partial device self-heals | none |
| F2.2 | Add AutoManage specs for video-only then hidraw and hidraw-only then video enumeration orders | 359 | HIGH | 12 min | regression protection for both orders | F2.1 |
| F2.3 | Add `run(sigs)`/eventLoop uevent seam spec for partial-device re-probe (#261) | 261 | MED | 11 min | hotplug branch covered | F2.2 |
| F2.4 | Run focused/race/lint/gofumpt and update TODO/AGENTS note | 359 | MED | 10 min | verified no regression | F2.3 |
| F3.1 | Add per-stream cancel context triggered by privacy/state change; cleanup ffmpeg and release `streamSema` | 360 | HIGH | 12 min | no pinned camera/sema | none |
| F3.2 | Add blocked `ResponseWriter` privacy-abort spec proving handler exit and semaphore release | 360 | HIGH | 12 min | stalled-writer bug pinned | F3.1 |
| F3.3 | Add mid-stream privacy abort + ffmpeg cleanup integration-style spec | 360 | HIGH | 12 min | active stream privacy proven | F3.2 |
| F3.4 | Implement injectable stream source seam so plain tests spawn no ffmpeg and touch no `/dev/video0`; wire browser online path | 258 | MED | 12 min | hermetic stream tests | F3.3 |
| F3.5 | Cap `app.js` stream retry storm (13 ffmpeg spawns/page) and add vitest coverage | 264 | MED | 12 min | less CPU/fork churn | F3.4 |
| F3.6 | Run manual browser MJPEG pass with device attached or record hardware-blocked evidence (#219) | 219 | LOW | 12 min | browser stream contract proven | F3.5 |
| F4.1 | Decide additive status/health contract for `cameraReassertPending`; project into `statusSnapshot`/`webStatus`/health | 361 | HIGH | 12 min | mismatch visible to surfaces | none |
| F4.2 | Add web banner/Waybar/CLI indicator for pending mismatch and clear on success; add specs | 361, 270 | HIGH | 12 min | operator sees false-green window | F4.1 |
| F4.3 | Add reassert attempt/failure/pending metrics and rate-limit retry logs | 361 | MED | 12 min | monitorable privacy invariant | F4.2 |
| F4.4 | Surface degraded state in `status`/`waybar`/`version` CLI paths with tests | 270 | MED | 10 min | degradation is not web-only | F4.3 |
| F4.5 | Isolate `TestBreakerStateMetric_MirrorsAccounting` from global OTel gauges; confirm Ginkgo suite time | 275 | LOW | 8 min | stable metric tests | F4.4 |
| F5.1 | Decide and implement initial `/api/events` device-stage patch (or handshake key) to close page-render/SSE race | 362 | HIGH | 12 min | no stale initial preview | M4 (status fields for surface tests) |
| F5.2 | Add page-render -> state-change -> SSE initial patch test; update event-count pins deliberately | 362 | HIGH | 12 min | race pinned | F5.1 |
| F5.3 | Patch stable `#degraded-region` and update `document.title` on camera changes with specs | 363 | MED | 12 min | chrome never stale | F5.2 |
| F5.4 | Emit machine timestamp and format relative `Last synced` client-side or refresh periodically | 363 | MED | 10 min | relative time stays honest | F5.3 |
| F5.5 | Coalesce burst SSE notifications into one trailing re-render with tests | 314 | MED | 12 min | fewer DOM morph storms | F5.4 |
| F5.6 | Add second panel browser spec: keyboard shortcuts, offline banner, reconnect flows | 262 | MED | 12 min | real-browser coverage | F5.5 |
| F6.1 | Add capture timestamp/TTL to `lastFrameCache` and configurable max age | 364 | MED | 10 min | cache carries freshness | none |
| F6.2 | Choose stale-snapshot response (503/new error or one-shot capture), update `handleSnapshot` and tests | 364 | HIGH | 12 min | no stale image served | F6.1 |
| F6.3 | Add slow-tagged 31s SSE stream test proving writes outlive proxies | 289 | LOW | 10 min | proxy-outlive proof | F6.2 |
| F6.4 | Race/lint verification and update TODO/docs for snapshot contract | 364 | MED | 8 min | contract documented | F6.3 |
| F7.1 | Update `website/src/content/docs/reference/http-api.mdx` with `stream.privacy` and privacy snapshot/stream rules | 365 | MED | 10 min | public API contract accurate | M1, M2, M3, M4, M5, M6 |
| F7.2 | Update `website/src/content/docs/guides/web-ui.mdx` with privacy placeholder and SSE stage reactivity | 365 | MED | 10 min | UI guide matches behavior | F7.1 |
| F7.3 | Add ADR addendum to camera-intent/connectivity for authoritative-belief reconcile/sync | 365 | MED | 8 min | decision record current | F7.2 |
| F7.4 | Update TODO #166/#182 notes and docs-health/live-report indexing for new issue rows | 365 | LOW | 8 min | backlog cross-links current | F7.3 |
| F7.5 | Run website doc drift tests, `pnpm build`/`tsc`/`html-validate` checks as far as local deps allow | 365 | MED | 9 min | docs build green | F7.4 |
| F8.1 | Write one wired hardware-session checklist/script covering V1 `09 01 01 01` and V2 `09 02 01 00` across modes/trap | 366, 166 | HIGH | 12 min | repeatable hardware evidence | G-HW (attached PIXY session) |
| F8.2 | Capture V1/V2 mode responses after track/idle/privacy and both trap states; log raw bytes | 366, 166 | HIGH | 12 min | readback evidence collected | F8.1 |
| F8.3 | Decode mode query with parser tests or decide write-only; retire/move `queryTracking` nolint | 366, 182 | HIGH | 12 min | debt removed, policy set | F8.2 |
| F8.4 | Hardware verdict battery/charge heads (#139) and document/ship omission if absent | 139 | MED | 10 min | battery surface honest | F8.3 |
| F8.5 | Hardware verdict speed unit/limit (#138); clamp command layer + web slider max if pinned | 138 | MED | 10 min | speed values bounded | F8.4 |
| F8.6 | Hardware-confirm tracking variants and decide reconcile re-assert policy (#140) | 140 | MED | 10 min | variant persistence honest | F8.5 |
| F8.7 | Hardware slot count/response shape (#141) and decide SET-echo acquisition | 141 | MED | 10 min | preset pull honest | F8.6 |
| F8.8 | Pin `MotorType` + `DefaultPosMode` from hardware/usbmon (#150) and update map doc §3.5a | 150 | HIGH | 8 min | motor command enums safe | F8.7 |
| F8.9 | Decide `sync` Speeds/TrackMode reconcile after readback verdict (#182); update TODO/issue #59/#166 | 182 | LOW | 8 min | sync scope closed | F8.8 |
| F9.1 | Check issue #6 / @zutto PIXY 2K confirmation and close or update #154 | 154 | MED | 10 min | PIXY 2K issue resolved | G-HW |
| F9.2 | Run Piko Dual #206 hardware checklist (HID modes, PTZ limits, audio/gesture, battery/identity) or update issue | 206 | HIGH | 12 min | experimental label decided | F9.1 |
| F9.3 | Run hotplug end-to-end plug/unplug #247 (uevent line + re-probe under 1s) | 247 | HIGH | 12 min | hotplug path proven | F9.2 |
| F9.4 | Retake online screenshots, panel crop and video poster in the wired session (#129) | 129 | MED | 12 min | website shows online camera | F9.3 |
| F9.5 | Run hardware tests (`-tags=integration`), record results, update FEATURES/issues/docs | - | MED | 9 min | evidence recorded | F9.4 |
| F10.1 | Prepare owner decision/activation note for pma pre-commit gate (#176) | 176 | HIGH | 10 min | gate activation unblocked | G-OWNER / G-CROSSREPO |
| F10.2 | Inspect pma push stall (#272) via journal/git log; report root cause or configuration fix | 272 | MED | 10 min | push reliability diagnosed | F10.1 |
| F10.3 | Extend pma gate config proposal for touched-package tests/lint/placeholder check (#356) | 356 | HIGH | 12 min | red commits stopped | F10.2 |
| F10.4 | Extend pma nix vendorHash placeholder check design (#203) | 203 | MED | 10 min | placeholder sweep blocked | F10.3 |
| F10.5 | Check SystemNix port wrapper/deploy status (#183) and update runbook/lock guidance | 183 | HIGH | 10 min | deployment path clear | F10.4 |
| F10.6 | Write one-command pre-tag check script wrapping existing gates/verdict matrix (#357) | 357 | MED | 12 min | release battery repeatable | F10.5 |
| F10.7 | Test pre-tag script, run doc/TODO updates and full verification note | 357 | MED | 12 min | script proven | F10.6 |
| F10.8 | Record cross-repo decisions/status in plan/report; keep build green | - | LOW | 12 min | traceable follow-through | F10.7 |
| F11.1 | Add cosign verify of downloaded bundle in release smoke job (#303) with safe failure path | 303 | MED | 12 min | release signature checked automatically | M10 for release check script |
| F11.2 | Add `gh attestation verify` to release smoke job (#304) or document token blocker | 304 | MED | 12 min | provenance checked automatically | F11.1 |
| F11.3 | Add arm64 tarball smoke under qemu/binfmt (#305) | 305 | LOW | 10 min | arm64 artifact functional | F11.2 |
| F11.4 | Pin goreleaser in flake devShell to CI version (#309) | 309 | LOW | 10 min | local/CI parity | F11.3 |
| F11.5 | Exercise prerelease auto path with rc or document deferred (#344); verify dependabot actions PR (#345) | 344, 345 | LOW | 10 min | release path proven | F11.4 |
| F11.6 | Run workflow lint/goreleaser check/snapshot and update docs | 303, 304 | MED | 10 min | pipeline unchanged/valid | F11.5 |
| F12.1 | Prepare owner sign-off packet for hero M11 gate G0 (#230) | 230 | MED | 12 min | design direction resolved | G-WEBSITE (owner sign-off / gates G0/G4) |
| F12.2 | Finish showcase AVIF/callouts and online retake plan (#234) | 234 | MED | 12 min | showcase shows real camera | F12.1 |
| F12.3 | Verify FAQ answers against code / gate G4 (#236) | 236 | HIGH | 12 min | marketing claims accurate | F12.2 |
| F12.4 | Decide mobile height target vs superseded ruling (#238) | 238 | LOW | 12 min | mobile scope closed | F12.3 |
| F12.5 | Decide OG font/truncation handling (#239) | 239 | LOW | 12 min | social cards consistent | F12.4 |
| F12.6 | Add reading time/last-updated line to docs (#241) | 241 | LOW | 12 min | docs freshness visible | F12.5 |
| F12.7 | Add quick-start binary-download fast path (#343) and run website battery | 343 | MED | 12 min | tarball path faster | F12.6 |
| F13.1 | Prep accessibility/real-device checklist execution or record graphical-session blocker (#200) | 200 | MED | 12 min | a11y rows dispositioned | G-WEBSITE-GRAPHICAL for #200 |
| F13.2 | Add Lighthouse CI budgets to website.yml (#244) | 244 | MED | 12 min | performance budgets gate | F13.1 |
| F13.3 | Write website site-contract browser spec (#257) | 257 | MED | 12 min | links/SEO/console checked | F13.2 |
| F13.4 | Add Firefox/WebKit Playwright projects (#268) | 268 | LOW | 10 min | browser compatibility | F13.3 |
| F13.5 | Consolidate website radius token (#334) and run unit/browser checks | 334 | LOW | 9 min | CSS token cleanup | F13.4 |
| F14.1 | Implement HyperFrames demo scenes refresh (tracking/shutter/Waybar/terminal) (#235) | 235 | MED | 12 min | current demo video | G-HW for real footage, G-WEBSITE |
| F14.2 | Update demo poster/captions/chapters/JSON-LD (#235) | 235 | MED | 12 min | video metadata accurate | F14.1 |
| F14.3 | Docs media/screenshots/quick-start + real manifest/icons (#245) | 245 | LOW | 12 min | docs visual proof | F14.2 |
| F14.4 | Fix website components (SectionHeader, FeatureGrid, Newsletter label, Icon) (#253) | 253 | MED | 12 min | component correctness/a11y | F14.3 |
| F14.5 | Add website unit tests for 404/OG/release-info (#263) | 263 | MED | 12 min | website logic covered | F14.4 |
| F14.6 | Add `*.astro` module declaration and drop glob workaround (#271) | 271 | LOW | 10 min | test typing cleaner | F14.5 |
| F14.7 | Document version update hint in cli-reference (#353); run website proof battery | 353 | LOW | 8 min | CLI docs complete | F14.6 |
| F15.1 | Write default-on update-check ADR (#282) and SECURITY.md outbound-call note (#340) | 282, 340 | MED | 12 min | phone-home tradeoff explicit | none |
| F15.2 | Add update-available gauge + last-check timestamp metric (#283) | 283 | MED | 12 min | update state observable | F15.1 |
| F15.3 | Persist last-check/verdict in state dir to dampen crash-loop hits (#284) | 284 | MED | 10 min | fewer GitHub hits | F15.2 |
| F15.4 | Honor Retry-After on 403/429 and add ticker jitter (#285) | 285 | LOW | 10 min | polite network behavior | F15.3 |
| F15.5 | Pin transition-only update broadcast with a test (#286) | 286 | LOW | 10 min | no spurious broadcasts | F15.4 |
| F15.6 | Make update delay/interval injectable + cadence tests; test fetch wrappers (#287/#341) | 287, 341 | MED | 10 min | update loop testable | F15.5 |
| F15.7 | Revisit default-ON vs opt-IN decision (#342); add additive Waybar update field (#354) | 342, 354 | LOW | 10 min | owner choice/widget parity | F15.6 |
| F16.1 | Add `.github/workflows/webui.yml` running vitest + browser runner (#249) | 249 | HIGH | 12 min | panel suite gated | M3 for webui stream tests |
| F16.2 | Add e2e build tag lint (#250) and move strict erraudit into CI (#251) | 250, 251 | HIGH | 12 min | lint debt/gate drift stopped | F16.1 |
| F16.3 | Make `ffmpegShutdownTimeout` injectable and shrink shutdown spec (#252) | 252 | MED | 12 min | faster race suite | F16.2 |
| F16.4 | Run Ginkgo suites repeated in CI via separate runs/ginkgo repeat (#266) | 266 | MED | 12 min | order dependence caught | F16.3 |
| F16.5 | Formalize parser mutation-check script (#267) | 267 | MED | 12 min | parser bug classes caught | F16.4 |
| F16.6 | Fuzz-corpus hygiene: PIXY netlink fixtures, parse-all assert, seed arity review (#273) | 273 | MED | 12 min | fuzz corpus trustworthy | F16.5 |
| F16.7 | Adopt seed-swept shuffle battery (#338) and run full CI-equivalent gates | 338 | MED | 10 min | flake resistance | F16.6 |
| F17.1 | Fix `PresetMap.Set` trim behavior + spec (#254) | 254 | MED | 10 min | latent preset bug closed | none |
| F17.2 | Add FIFO-based hidraw transport spec (#259) | 259 | MED | 12 min | transport coverage raised | F17.1 |
| F17.3 | Add scripted specs for `parsePTZValues`/`centerCamera` (#260) | 260 | MED | 12 min | PTZ code covered | F17.2 |
| F17.4 | Test or drop `litBaseline` dark-room retry (#322) | 322 | LOW | 10 min | hardware test hygiene | F17.3 |
| F17.5 | Derive uevent fuzz seed model allowlist from registry (#324) | 324 | MED | 10 min | seed drift stopped | F17.4 |
| F17.6 | Registry-drive probe_video/probe_hidraw per-model tests (#325) | 325 | LOW | 10 min | less test duplication | F17.5 |
| F17.7 | Remove duplicate camera parameter in test helpers (#336) | 336 | LOW | 8 min | cleaner test API | F17.6 |
| F17.8 | Migrate failfast assertions to errorfamilytest (#348) and evaluate IsRetryable accept loop (#350) | 348, 350 | LOW | 8 min | test helper parity | F17.7 |
| F18.1 | Triage 27 oxlint errors in `static/app.js` and decide gate (#265) | 265 | LOW | 10 min | JS lint baseline clear | nothing |
| F18.2 | Line-by-line review of `uevent_spec_test.go` (#278) | 278 | MED | 10 min | concurrent-session spec trusted | F18.1 |
| F18.3 | Document `withFakeFFmpeg`/`withNoFFmpeg` pattern (#288) and add `-shuffle` to AGENTS gate (#291) | 288, 291 | LOW | 8 min | testing docs current | F18.2 |
| F18.4 | Align `go-sse.md` verdict (#295) and rewrite libs reports usage sections (#296) | 295, 296 | LOW | 10 min | library review reports truthful | F18.3 |
| F18.5 | Split `newFrozenWarnLimiter`/`newSpeedCaptureDaemon` blank identifiers (#316) | 316 | LOW | 6 min | test ergonomics | F18.4 |
| F18.6 | Sweep `d.mu.Lock` mutation triples into setters (#317) | 317 | LOW | 8 min | test setup cleaner | F18.5 |
| F18.7 | Route remaining test HTTP requests through helpers (#318); table-drive preset rejection tests (#319) | 318, 319 | LOW | 8 min | test surface uniform | F18.6 |
| F18.8 | Table-drive breaker commitErr tests (#320); rename `web_audio_test.go` (#321) | 320, 321 | LOW | 6 min | test naming/table cleanup | F18.7 |
| F19.1 | Add domain/process notes and trash old `/tmp` probes; record fleet lessons (#276) | 276 | LOW | 10 min | environment/docs tidy | none |
| F19.2 | Add subagent git-safety block to AGENTS.md (#281) | 281 | MED | 8 min | delegation safety | F19.1 |
| F19.3 | Refresh libs index post-adoption (#290); evaluate diagnose.NewRunner (#297) | 290, 297 | LOW | 10 min | review/error tooling current | F19.2 |
| F19.4 | Record same-session ADR default (#308); fix docs-gates freshness drift names (#310) | 308, 310 | LOW | 10 min | docs gates clean | F19.3 |
| F19.5 | Add GOLANGCI cache note and erraudit PATH note to AGENTS (#327/#335) | 327, 335 | LOW | 8 min | tooling traps written down | F19.4 |
| F19.6 | Add supersession banner to old HTML report (#331); decide Spanish UI question (#337) | 331, 337 | LOW | 10 min | report/UI decision closed | F19.5 |
| F19.7 | ROADMAP build/release sweep after v0.7.0 (#358) | 358 | LOW | 12 min | roadmap pruned | F19.6 |
| F20.1 | Evaluate shared V2 query helper trigger (#172) | 172 | LOW | 10 min | avoid premature abstraction | none |
| F20.2 | Make buildflow file-size debt decision (#202) | 202 | MED | 10 min | threshold policy settled | F20.1 |
| F20.3 | Re-verify/file seven upstream library feedback items (#214) | 214 | LOW | 10 min | upstream debt visible | F20.2 |
| F20.4 | Run/record ten-library review across other Go services (#298) | 298 | LOW | 10 min | fleet pattern propagated | F20.3 |
| F20.5 | File buildflow placeholder-repair gap upstream (#299); pin treefmt/golangci contract (#300) | 299, 300 | LOW | 10 min | tooling regressions pinned | F20.4 |
| F20.6 | Clone scan thresholds 4/3 (#315); repo-ify mkdrafts.py (#326) | 315, 326 | LOW | 10 min | maintenance audit current | F20.5 |
| F20.7 | Add Waybar auto/pan/tilt fields (#333) | 333 | LOW | 10 min | bar widget richer | F20.6 |
| F20.8 | Re-review go-htmx (#346) and go-etag (#347) when triggers hit | 346, 347 | LOW | 8 min | library decisions current | F20.7 |
| F21.1 | Prepare/send innoextract 6.6.1 upstream PR decision packet (#148) | 148 | MED | 10 min | upstream contribution unblocked | G-OWNER |
| F21.2 | Branch protection + CSRF owner decision packets (#156/#210) | 156, 210 | HIGH | 10 min | security/repo settings decided | F21.1 |
| F21.3 | Fixed-lens classification hardware/app-table question (#216); Piko/Piko+ report (#217) | 216, 217 | MED | 10 min | device registry classifications closed | F21.2 |
| F21.4 | Dependabot PR dispositions (#255) and buildflow doctor tool dispositions (#339) | 255, 339 | MED | 10 min | dependency/tooling merge plan | F21.3 |
| F21.5 | Stash@{0} disposition (#280) and root package.json decision (#307) | 280, 307 | LOW | 8 min | repo hygiene decisions | F21.4 |
| F21.6 | C960 Ultra #323 classification (issue #46) | 323 | LOW | 8 min | fixed registry coverage | F21.5 |
| F21.7 | Verify/classify stale rows #202/#205/#172/#203/#148/#176/#183 (#349) | 349 | MED | 8 min | TODO backlog trustworthy | F21.6 |
| F21.8 | ROADMAP won't-do sweep after #210 (#355) | 355 | LOW | 10 min | roadmap decisions pruned | F21.7 |
| F22.1 | Watch nixpkgs for go_1_27 1.27.5, bump and run govulncheck (#256) | 256 | MED | 10 min | toolchain CVE surface reduced | none |
| F22.2 | Vendor dprint wasm plugins (#301) and extract shared vendorHash Nix file (#311) | 301, 311 | LOW | 10 min | hermetic/parity nix | F22.1 |
| F22.3 | Add lychee/vulnix to devShell (#312) | 312 | LOW | 10 min | BuildFlow deps present | F22.2 |
| F22.4 | Run nix flake check/vmTest locally before next push (#329) | 329 | MED | 10 min | Nix gate verified | F22.3 |
| F22.5 | Write WIF ADR for Firebase deploy SA key (#332) | 332 | LOW | 10 min | deploy-key risk addressed | F22.4 |
| F22.6 | Run buildflow --failed-only (#328) | 328 | LOW | 10 min | templ drift steps verified | F22.5 |
| F22.7 | Set up recurring buildflow binary rebuild job (#330) | 330 | LOW | 8 min | freshness advisory gone | F22.6 |

## 4) Execution graph

```mermaid
flowchart TD
    G_DEPLOY{Owner deploy gate} --> M1[M1 deploy + live verify]
    M1 --> G_LIVE{Live privacy verified}
    M2[M2 partial enum hotplug] --> M5
    M3[M3 stalled stream cancel/seam] --> M7
    M4[M4 mismatch visibility] --> M5
    M5[M5 reactive UI/browser] --> M7
    M6[M6 snapshot freshness/slow SSE] --> M7
    M1 --> M7[M7 privacy docs/contract sync]
    M2 --> M7
    G_HW{Wired PIXY hardware gate} --> M8[M8 mode readback + hardware bundle]
    G_HW --> M9[M9 hardware confirms/screenshots/hotplug]
    G_OWNER{Owner/cross-repo gates} --> M10[M10 cross-repo build gates + pre-tag]
    M10 --> M11[M11 release smoke pipeline]
    G_WEBSITE{Owner design/docs gates} --> M12[M12 website UX/content]
    M12 --> M13[M13 website a11y/browser/Lighthouse]
    M12 --> M14[M14 website media/demo video]
    M15[M15 update-check hardening] --> M20
    M3 --> M16[M16 CI/test gates]
    M16 --> M22[M22 nix/devShell/toolchain]
    M17[M17 hermetic coverage seams] --> M18[M18 test hygiene sweep]
    M19[M19 living docs/process cleanup] --> G_DONE{All gates green + report updated}
    G_DONE --> M20[M20 code/design debt + upstream reviews]
    G_DONE --> M21[M21 owner/external decisions]
    G_DONE --> M22
    M21 --> M22
```

## 5) Decision gates and guard rails (no verschlimmbessern)

| Gate | Blocks | Question | Default if unanswered |
| --- | --- | --- | --- |
| G-DEPLOY | M1 | Deploy the new privacy-fix binary to the live systemd service now? | Build and verify locally only; leave the service on the old binary and say so in the report. |
| G-HW | M8, M9 (and parts of M3/M14) | Is the wired PIXY attached for one hardware session? | Keep as blocked; do not write hardware verdicts from static guesses. |
| G-OWNER | M10, M21 | CSRF middleware, SystemNix gate/port, branch protection, package.json, stash, Spanish UI, update-check default, etc. | Prepare decision packets; do not silently implement owner decisions. |
| G-CROSSREPO | M10, M21 | SystemNix / pma / buildflow changes need edits in another repo with Lars's go-ahead. | Record the local half and the exact cross-repo patch/runbook; do not push another repo without approval. |
| G-WEBSITE | M12-M14 | Visual/design sign-off (hero G0, FAQ competitor naming G4, OG font ruling, mobile height target). | Use existing rulings; leave design-changing items pending, ship only factual fixes. |

- **Do not deploy from a dirty tree.** M1 verifies the exact commit and builds with `nix build --no-link`; never use a placeholder hash or hand-edit dependency files.
- **Do not weaken privacy to make a test pass.** Privacy guards must stay server-side; SSE and MJPEG changes must keep the broadcaster-first ordering and never add sleep-based waits.
- **Preserve existing lock order and shutdown rules:** `v4l2Mu` -> `hidMu`; only the `cleanupFFmpeg` goroutine calls `cmd.Wait()`; never add a second `Wait` or re-add `WriteTimeout`.
- **Every Go change is gofmt/gofumpt/gci-clean and has `GOWORK=off golangci-lint run ./...` = 0 issues in the same step** (watched-repo auto-commit discipline).
- **Website changes run the proof battery** (`pnpm install --frozen-lockfile`, `tsc -p . --noEmit`, `pnpm run build`, `html-validate dist`, `pnpm run check:drift`, unit + Playwright/axe as available); a failed/partial gate is named, never hidden.
- **Docs are point-in-time:** never rewrite old plans/status reports; add supersession banners where needed; update living docs (`AGENTS.md`, `TODO_LIST.md`, `FEATURES.md`, roadmap) in the task that changes behavior.
- **Commit/push hygiene:** stage only this session's changes, commit with a detailed message, push only when the user asked (this plan explicitly asks for commit + push).

## 6) Verification checklist for the plan

- [x] Read `TODO_LIST.md`, `ROADMAP.md`, recent planning/status artifacts before ranking.
- [x] All 139 TODO IDs (`129`-`366`) covered by at least one fine task; checked programmatically (141 fine tasks, 22 medium tasks).
- [x] Each medium task is 30-100 minutes; each fine task is at most 12 minutes.
- [x] New GitHub issues #52-#59 are represented as rows #359-#366 and mapped into the plan.
- [x] Stale/partial rows are recorded in Errata instead of being re-dispatched or silently dropped.
- [ ] Execute tier 1% (M1) only after the deploy gate answer; then 4% (M2), then 20% (M3-M6), then the remaining 80% in priority order.
- [ ] After each medium task: focused tests, then `GOWORK=off go test -race -count=1 ./...`, `GOWORK=off golangci-lint run --timeout 2m ./...`, `go vet`, and the relevant website/Nix checks; record evidence in the status report/TODO.

