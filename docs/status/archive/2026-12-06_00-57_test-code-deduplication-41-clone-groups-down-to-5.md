# Status: test-code deduplication, 41 clone groups down to 5
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

Written 2026-12-06 00:57 against `emeet-pixyd` at `git rev-parse --short HEAD` = `edec4da`
(master). The auto-commit daemon commits this tree continuously, so HEAD moves
without notice; later edits in this session may sit in a newer auto-commit.

## Scope

**Verified in this session, by command:**

- `art-dupl --type-aware --sort total-tokens -t 5` (the skill's default): 0 actionable
  groups before and after; every group it found was in a test file.
- `art-dupl -t 5 --show-suppressed --no-actionability -j`: 41 groups at the start of the
  test pass, 5 at the end (both counts dumped to JSON and counted with `jq`).
- `GOWORK=off go test -race -count=1 ./...`: `ok` for both packages, after the last edit.
- `GOWORK=off golangci-lint run --timeout 4m ./...`: `0 issues`, after the last edit.
- `GOWORK=off go vet -tags=integration .`: no findings in any file this session touched.

**Not verified, and why:**

- The hardware tests (`-tags=integration`) were never run: no PIXY is attached. The
  privacy-trap suite is only type-checked.
- `integration_hardware_test.go:94` does not compile under `-tags=integration`
  (`DesiredCameraMode` compared with `StateTracking`). The file is unchanged from HEAD and
  was not touched; the integration-tagged suite has been unbuildable since the
  intent/connectivity type split.
- `nix build`, `nix flake check`, `erraudit`, the website checks and the fuzz targets were
  not run. Nothing in this session touched production code, Nix or the website.
- The scan ran once more only at the end; the 5 remaining groups were read by location, not
  re-read line by line.

## What was done

Production code had no clones at the default threshold, so all work is in `*_test.go`.

1. **Hand-rolled HTTP POSTs** (first pass): five tests in `motor_cmd_test.go`,
   `preset_pull_test.go` and `speed_wiring_test.go` now use the existing `post` and
   `assertStatusCode` helpers.
2. **`frameLuma` closure**: the four copies in `integration_privacy_hardware_test.go` are
   `lumaProbe` / `lumaProbeWithTilt` over a shared `captureLuma`.
3. **Shared fixtures** in the new `test_fixtures_test.go` (build tag `linux`):
   `newSimulatorDaemon`, `newFullPresetSimDaemon`, `runCommandOK`, `setPresets`,
   `openHIDBreaker`, `newOfflineWebServer`, `newDeviceWebServer`, `getPage`, `postOK`,
   `readAutoMode`, `doSSE`, `captureLogs`, `decodeWaybar`, `setModel`, `createEmptyFile`,
   `newHangingDaemon`, `newArmedTrapDaemon`, `newSpeedCaptureDaemon`,
   `seedTwoHardwareSlots`, `newFrozenWarnLimiter`. `requireHardwareDaemon`, `openLensTracking`
   and `litBaseline` live in the hardware test file.
4. **Table-driven**: page content without and with a device (`TestWeb_PagesWithoutDevice`,
   `TestWeb_PagesWithDevice`), `TestExtractJPEGFrame`, `TestProbeHidraw_PIXYFamilyVariants`,
   `TestSimulator_HandleConfig_RejectsMalformed`.
5. **Hand-rolled servers** replaced by the existing `newTestWebServer` in `stream_test.go`,
   `behavior_ptz_test.go` and `degraded_test.go`.
6. `CHANGELOG.md`: one "Test code deduplicated" bullet under Unreleased / Changed.

Behavior changes worth knowing, all in tests:

- `doSSE` and the existing `post` use `http.DefaultClient` with `context.Background`, where
  the replaced sites used `server.Client()` with `t.Context()`. The tests are plain
  `httptest.NewServer` over HTTP, so the client does not matter.
- `litBaseline` gives the timing-race and boundaries tests one dark-room retry that they did
  not have (they skipped straight away). Only reachable when the room is too dark.
- `TestExtractJPEGFrame` now also checks SOI/EOI markers on every successful case; before,
  only the minimal-frame case did.
- The Piko Dual probe case now creates `hidraw8` instead of `hidraw9`.
- Test names changed. Anything grepping for `TestWeb_IndexReturnsHTML`,
  `TestWeb_PanelHidesPresetsWhenOffline`, `TestExtractJPEGFrame_*`, `TestProbeHidraw_PIXY2KFound`
  or `TestSimulator_HandleConfig_InvalidPrefix` finds nothing now.

## a) Fully done

- Production-code clone scan: clean at the default threshold.
- Test-code clone scan: 41 groups down to 5.
- Lint 0 issues, race tests green, after the last edit.
- CHANGELOG bullet.

## b) Partially done

- **The last 5 clone groups.** All are two-to-ten statement test preambles:
  - `sse_datastartest_test.go:66` and `sse_test.go:68`: the same PTZ SSE test setup in two files.
  - `sse_datastartest_test.go:22` and `:116`: daemon + server + SSE context.
  - `speed_wiring_test.go:22` and `:224`: the state-dir restart setup.
  - `subprocess_timeout_test.go:72` and `:97`: hanging daemon + 100ms deadline.
  - `integration_privacy_hardware_test.go:283` and `:520`: two test bodies that both park
    the camera, which is the scenario, not boilerplate.
- **Hardware suite**: refactored but never executed (see Scope).

## c) Not started

- A CI gate pinning the accepted clone count, so a new group turns the build red.
- AGENTS.md note recording `test_fixtures_test.go` as the home for shared fixtures.
- TODO_LIST entry for the integration-tagged compile failure.
- Running the hardware suite on a real PIXY after this refactor.

## d) Totally fucked up

- **The integration-tagged test suite does not compile**: `integration_hardware_test.go:94`.
  Pre-existing, not from this session, and it means the optically verified privacy-trap
  tests cannot run until it is fixed. This is the one real problem found.
- **This session's own mistakes, all caught by `go vet` before they landed:**
  - A regex-driven rewrite dropped the `result` variable that two tests still used, and a
    follow-up rewrite dropped the command argument at nine call sites. Both were rebuilt from
    `git diff`.
  - Two non-raw Python replacement strings turned `\1` into a control character in
    `privacy_trap_test.go` and `ratelimit_test.go`. Delays and intervals were restored from
    the diff.
  - `newSimulatorDaemon` applied the simulator option after the caller's options, which
    silently replaced the captured V4L2 stub and failed two speed tests. The simulator
    option is now applied first.
  - Four import-removal and lint-fix loops ran on a wrong assumption each (a `vet: ` prefix,
    quotes in a parsed value, a `/` in a sed delimiter) before the simple fix.
  Lesson: scripted rewrites over test code need `go vet` after every step, and `\1` only in
    raw strings.

## e) What we should improve

1. Fix `integration_hardware_test.go:94` so the integration suite builds again.
2. Pin the accepted clone count (5) with `art-dupl baseline` + `check` in CI.
3. Keep one home for fixtures: `test_fixtures_test.go` now holds most of them, while `get`,
   `post`, `getBody`, `testWebEndpointReturnsOK` and `testGETEndpoint503` stay in
   `integration_test.go`, and `assertHTTPStatusOK` duplicates `assertStatusCode` in
   `test_assert_test.go`. Three homes is two too many.
4. Two helpers still return values that callers immediately discard (`limiter, _ :=
   newFrozenWarnLimiter`, `d, sim, _ := newSpeedCaptureDaemon`). Splitting them would read
   better than the blank identifiers.
5. `createEmptyFile` writes `0o600`; the replaced code used `os.Create` (`0o666` masked).
   Irrelevant for these tests, but it is a silent change.
6. Test names that double as documentation were folded into sub-tests. Acceptable, but a
   `go test -run` by old name finds nothing.

## f) Up to 50 things to get done next

Ordered by value for this session's scope; the later ones are ROADMAP fuel, not commitments.

1. ~~Fix `integration_hardware_test.go:94` (`DesiredCameraMode` vs `StateTracking`).~~ done (docs-health pass -:v:fixed 2026-12-12: integration_hardware_test.go:94 now compares pixy.DesiredTracking; go vet -tags=integration clean)
2. Run the integration suite on real hardware after this refactor.
3. Add `art-dupl baseline` + `check` to CI with the 5 accepted groups.
4. Collapse the two remaining SSE preamble groups into one shared helper.
5. Merge `assertHTTPStatusOK` into `assertStatusCode` (one fails, one errors: pick one).
6. Move the remaining HTTP helpers from `integration_test.go` into `test_fixtures_test.go`.
7. Split `newFrozenWarnLimiter` and `newSpeedCaptureDaemon` to remove the `_` returns. **→ routed to TODO_LIST, the "Split `newFrozenWarnLimiter`/`newSpeedCaptureDaemon` so callers drop the blank identifiers" row**
8. Add a short AGENTS.md note under Testing naming the fixture file and the
   "simulator option first" ordering rule.
9. Re-scan at `-t 4` and `-t 3` once, to see what sits just under the threshold. **→ routed to TODO_LIST, the "Re-run the clone scan at thresholds 4 and 3" row**
10. Re-read the 5 accepted groups and write the one-line acceptance rationale next to each.
11. Make `createEmptyFile` take a mode, or document why `0o600` is fine.
12. Check whether the website docs or the quickshell guide reference any renamed test.
13. Decide the CSRF middleware (TODO_LIST #210), still owner-blocked.
14. Hardware-verify the assumed HID values (TODO #166).
15. Take fresh web UI screenshots showing the online state (TODO #129).
16. Cut the pending release tag noted in the 2026-12-05 14:07 status report. **→ routed to TODO_LIST, the "Cut the annotated `v0.7.0` tag once master is green AND the hotplug fix is hardware-verified" row**
17. Bump the CI golangci-lint pin if the devShell lint version moved.
18. Run the fuzz targets once locally; they were not run here.
19. Run `nix build` once the tree is quiet, to confirm `vendorHash` is still right.
20. Confirm the auto-commit daemon did not commit a half-finished state during this session's
    broken intermediate steps (the build gate holds on `go build` + `go vet`, which should
    have caught them).
21. Sweep `*_test.go` for remaining `webSrv := &webServer{daemon: d}` hand-rolled servers.
22. Sweep `*_test.go` for remaining `d.mu.Lock(); d.state.X = ...; d.mu.Unlock()` triples. **→ routed to TODO_LIST, the "Sweep test files for remaining `d.mu.Lock` state-mutation triples" row**
23. Sweep `*_test.go` for remaining `http.NewRequestWithContext` + `Client().Do` pairs. **→ routed to TODO_LIST, the "Route remaining hand-rolled test HTTP requests through the shared post/get helpers" row**
24. Turn `TestWeb_PresetSaveRejectsInvalidName` and `TestWeb_PresetActionRejectsInvalidName` **→ routed to TODO_LIST, the "Table-drive the two web preset invalid-name rejection tests" row**
    into one table.
25. Turn the `TestSimulator_CircuitBreaker_*` pair that sets `sim.commitErr` into a table. **→ routed to TODO_LIST, the "Table-drive the simulator circuit-breaker tests" row**
26. Table-drive the three `TestWeb_WebStatusAll*` tests in `web_audio_test.go` (camera,
    audio, one shape).
27. Rename `web_audio_test.go`: it holds web status and endpoint-method tests too. **→ routed to TODO_LIST, the "Rename `web_audio_test.go` to match its web-status and endpoint-method content" row**
28. Add a test for the `litBaseline` retry path, or drop the retry again if it is unwanted. **→ routed to TODO_LIST, the "Add a test for the litBaseline dark-room retry path, or drop the retry" row**
29. Record the 5 accepted clone groups in the report under `docs/reviews/` for the next audit.
30. Check that the auto-committed intermediate states did not break `git bisect`.

## g) Questions I can not answer myself

1. **The two dark-room retries.** `litBaseline` now gives the timing-race and boundaries
   tests one `track` retry before skipping, which they did not have. Keep the uniform
   helper, or restore the skip-on-first-dark behaviour for those two tests?
2. **The other session's work.** While this ran, another session changed `handlers.go`,
   `middleware.go`, `sse_test.go`, the website and more, and the auto-commit daemon swept
   51 files into `1d0aa3c`. I edited `sse_test.go` and `stream_test.go` on top of those
   changes without knowing their intent. Should those two files get a second look from
   whoever owns that work?
3. **Test names.** Folding named tests into table rows lost names like
   `TestWeb_PanelHidesPresetsWhenOffline`. Is that acceptable, or should named tests stay
   separate and only true boilerplate be shared?

Not committed by this session: the auto-commit daemon picks the files up.
