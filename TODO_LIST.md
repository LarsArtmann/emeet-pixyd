# emeet-pixyd — TODO List

**Updated:** 2026-12-05 (library adoption plan executed: #207-#209, #212-#213 DONE and pruned to CHANGELOG; #211 narrowed to its remainder; new rows #218-#219)

**Previous:** 2026-12-04 (library utilization review follow-up harvested from `docs/planning/2026-12-04_18-05_pareto-library-adoption-follow-up-plan.md`; sources `docs/review/libs/`; new rows #207-#217) — executed 2026-12-05: #207 DONE (go-datastar/static serve + vendorHash sync landed, `static_test.go`, headless Chromium pass); #208 DONE (`WriteTimeout: 0`, deadline blocks removed; outlive-30s test became `TestHTTPServerConfig_HasNoWriteTimeout` on the real server config + `TestSSEEndpoint_HandlerExitsOnClientDisconnect` on broadcaster subscriber count); #209 DONE (httputil root adopted, hand-rolled middleware deleted after `stack_contract_test.go` parity for SSE flush/health/status/snapshot — MJPEG frames untested by the stack, needs hardware → #219; `server_timing`/`endpoints`: DO NOT ADOPT, recorded); #212 DONE (`sse_datastartest_test.go`; legacy `readSSELine` tests kept → #218); #213 DONE (report hygiene)

**Previous:** 2026-12-04 (Piko Dual `328f:0101` registered as PIXY-family on static evidence — GitHub issue #26, ADR `docs/adr/2026-12-04_piko-dual-pixy-family-classification.md`; new row #206 tracks the hardware verification)

**Previous:** 2026-11-07b (type-safety sweep executed per `docs/planning/2026-11-07_07-16_pareto-type-safety-and-layout-plan.md`: DesiredCameraMode compile-time intent split (T3, save-side normalization deleted — the load shim STAYS as the v1 wire migration), DisplayCameraState collapse single-source (T1), USBProductID (T2), TrackModePref + DegradedReason (T4), PresetMap.Set (T5), additive batteryPercent/batteryCharging in /api/status (T6); review finding I8 (AxisValues merge) rejected; deferred rows recorded in ROADMAP — findings I1–I7 landed, rows pruned to CHANGELOG at the next release)

**Previous:** 2026-11-07 (PR triage: #19 + #12 merged via the local CI-parity battery — GitHub Actions creates no runs repo-wide since 2026-11-05, see #204; #203 placeholder-hash gate guard from the PR #18 external report)

**Previous:** 2026-11-05b (TODO sweep: #195–#199 + #201 executed and pruned to CHANGELOG — controllable contract pins, write-side intent guard, Compose tree pins, website CI hardening + dependency sweep (24→0 npm alerts), watchdog-stall pin, benchmark verdict (#178 perf-neutral); #200 re-statused BLOCKED — needs a graphical session + screen reader / physical devices)

**Previous:** 2026-11-05 (docs-health AUDIT sweep: all DONE rows pruned — completed work lives in `CHANGELOG.md`; every open item from the annotated status reports verified against code and harvested; new rows #196–#201; #186 deleted — its vmTest default-port pin was verified green 2026-10-31 but the row never flipped)

**Previous:** 2026-10-31 (Pareto plan `docs/planning/2026-10-31_14-33_SUPERB-v05-release-first-pareto-plan.md` fully executed: #184–#188, #173, #174, #179, #181-chunk-2, #192–#195 DONE, v0.5.0 cut — those rows now live in `CHANGELOG.md`)

**Previous:** 2026-10-31 (arch review `2026-10-31_14-17` harvested #190–#193)

**Previous:** 2026-10-20 (Pareto plan P1/P2/P5/P6/P8 executed + CI unblocked; #177/#180/#181-chunk-1/#178-baseline resolved in-session)

**Previous:** 2026-10-01b (state/split-brain remediation: camera intent decoupled from connectivity (ADR `2026-10-01_camera-intent-vs-connectivity`, schema v2), `syncState` under `hidMu`, `powerStatus` negative cache, ghost `ProcessInspector` retired, metrics `online` gauge, lock-contract table — see `CHANGELOG.md` [0.5.0])

**Previous:** 2026-10-01 (PIXY attached — first wired session: privacy-trap bug reproduced, root-caused optically, and FIXED; BatteryProbe run: battery/charge/target-track/func/ver/device-ver heads time out, motor-speed/pos + device-mode + SN answer 32-byte echo frames, motor echo rewrites iface→0x63, V1 `09 01 01 01` answers constant 0x02 (0x03 in the trap) — full #166 checklist still open)

**Previous:** 2026-09-19 (shipped #167 pull early-abort, #171 `preset pull --dry-run`, #169 collision property test, #168 simulator knobs + speed-query duality, #170 dprint vendored into the devShell — details in `CHANGELOG.md` [0.5.0]; #172 evaluated: trigger NOT met — still 3 production GET families, the 4th is speed readback and lands with #138/#166)

> Completed work lives in `CHANGELOG.md` — it does NOT live here. Long-term ideas, design-heavy items, "decided won't-do" decisions, and open questions live in `ROADMAP.md`. This file is **open work only**: each row is the remainder, not the history.

---

## Status Legend

- ◻ OPEN — bounded, ready to implement; nothing shipped yet
- 🔶 PARTIAL — core shipped (see CHANGELOG); remainder named in the row
- 🚫 BLOCKED — waiting on an external unblock (hardware, decision, secret, person)

---

## Blocked (highest impact — needs an external unblock)

| #   | Status     | Task                                                                                              | Impact | Effort | Evidence                                                       |
| --- | ---------- | ------------------------------------------------------------------------------------------------- | ------ | ------ | -------------------------------------------------------------- |
| 129 | 🚫 BLOCKED | Retake online web UI screenshots (live MJPEG, tracking active) + panel crop + video poster        | MED    | S      | `website/public/screenshots/`; report `2026-08-17_18-53` §a.4. UPDATE 2026-09-19: offline-state shots re-captured (`webui-panel.png` 1440×1600, `webui-viewport.png` 1440×900) and deployed; only the ONLINE (PIXY-attached) retake remains, bundle with #166 hardware session |
| 154 | 🚫 BLOCKED | Close issue #6 once @zutto confirms the PIXY 2K on real hardware                                  | HIGH   | S      | report `2026-09-17_17-34` c1/f2                                |
| 156 | 🚫 BLOCKED | Branch protection: require go-test/nix/website workflows on master (GitHub settings, Lars only)   | MED    | S      | report `2026-09-17_17-34` f16                                  |
| 166 | 🚫 BLOCKED | Hardware-verification bundle — one wired session closes #138/#139/#140/#141/#150 + #129                           | HIGH   | M      | checklist below; `integration_hardware_test.go`                |
| 200 | 🚫 BLOCKED | Execute the accessibility + real-device checklists; flip the two 🟡 FEATURES rows — needs a graphical session with Orca running against the daemon UI (this host is tty-only: no Orca, no at-spi), NVDA/VoiceOver machines for the other readers, and physical phone/iPad for the responsive matrix | MED | M | `docs/accessibility-audit.md`; FEATURES 🟡 rows; plan `2026-09-28_23-53` M18 |
| 204 | ✅ DONE (2026-11-07) | GitHub Actions creates no runs repo-wide since 2026-11-05 23:25 UTC — RESOLVED without intervention: runs flow again (verified 2026-11-07: dozens of green runs across all four workflows, incl. the first tag release 42349405669); root cause never surfaced (transient GitHub-side). Original evidence kept below for the pattern. | MED | S | `gh run list --branch master` 2026-11-07: green Go tests/Nix/Website/Release runs; v0.6.0 release chain executed end to end. WAS: zero runs 2026-11-05→06, only GitGuardian/CodeRabbit check-runs |
| 206 | 🚫 BLOCKED | Hardware-verify the Piko Dual (`328f:0101`, GitHub issue #26) — registered as PIXY-family on static evidence only (ADR `2026-12-04_piko-dual-pixy-family-classification.md`); on a real Piko Dual confirm: HID mode writes land (idle/tracking/privacy), V4L2 PTZ moves + limits (PIXY: pan ±150°, tilt ±90°, zoom 100–150), audio/gesture writes, battery + identity GETs answer; demote the PID if a surface contradicts the classification | HIGH | S | `internal/pixy/model.go`; reporter @eagleusb offered hardware time in GitHub issue #26 |

### #166 bundle checklist (run in one wired session)

- Run `TestIntegration_BatteryProbe` — battery/charge verdict → #139 — **PARTIAL 2026-10-01: dev-0x00 heads (battery/charge) and target-track/func/ver/devver all time out; motor-speed/pos, device-mode, SN answer echo frames with mostly-zero payloads**
- Pin `MotorType` + `DefaultPosMode` enum values, motor iface echo (0x63 vs 0x03), response bytes 4..7 → #150 — **PARTIAL 2026-10-01: motor-pos echo rewrites the queried 0x03 iface to 0x63 on the wire; response [4..7] = `00 0X 00 0X` (NOT the assumed zero-reserved dword)**
- Pin speed unit + real hardware limit → #138 clamp at command layer + web slider max — **PARTIAL 2026-10-01: GET_MOTOR_SPEED answers payload `0x20` (=32) — unit still unknown**
- Decode the V1 mode-query semantics: `09 01 01 01` (= CMD_SET_DEVICE_MODE head, we SendRecv it as a GET) answers 0x02 constantly, 0x03 in the privacy-trap state — do NOT trust `sync`/reconcile mode reads until decoded
- Decide panel honesty for the transient trap cover (lens covered while believed=tracking at tilt ≤ −85): re-assert fix hides the window, but a slow far-travel + fast click could still show Track with a black feed
- Preset slot-count sweep + response-shape pin (mode-only GET vs full SET-echo) → #141
- Live round-trip: `preset push` → `preset pull` → values match
- Optional (Lars's Q3): Windows usbmon capture of the official app to settle `MotorType`
- Retake online screenshots → #129

---

## TODO

| #   | Status     | Task                                                                                         | Impact | Effort | Evidence                                                  |
| --- | ---------- | -------------------------------------------------------------------------------------------- | ------ | ------ | --------------------------------------------------------- |
| 138 | 🔶 PARTIAL | Hardware-verify speed unit + limit; then clamp at command layer + set web slider max         | MED    | S      | `motor.go`; shipped `81955d5`                             |
| 139 | 🔶 PARTIAL | Hardware verdict: does the wired PIXY answer the battery/charge heads at all?                | MED    | S      | `power.go`; ADR `2026-09-19_battery-polling-on-demand-ttl` |
| 140 | 🔶 PARTIAL | Hardware-confirm tracking variants; decide whether reconcile re-asserts variant after power cycles | MED | S   | `internal/pixy/v2head.go`; `TestTargetTrackModeWireValues` |
| 141 | 🔶 PARTIAL | Hardware: slot count + response shape; if mode-only, SET-echo acquisition needs Lars's Q1 call | LOW/MED | S   | `commands.go`, `motor.go`; shipped `db4943e`              |
| 148 | 🔶 PARTIAL | Send the staged innoextract 6.6.1 upstream PR (Lars's call)                                  | MED    | S      | `tools/inno661/UPSTREAM.md`                               |
| 150 | 🔶 PARTIAL | Pin `MotorType` + `DefaultPosMode` values (static decode exhausted; hardware/usbmon only)    | HIGH   | M      | `internal/pixy/v2head.go`; map doc §3.5a                  |
| 172 | ◻ OPEN     | Extract a shared V2 query helper (trigger: 4th GET family lands — evaluated 2026-09-19: NOT met, identity/power/preset are 3; 4th = speed readback, gated on #138/#166) | LOW | M | `identity.go`, `power.go`, `motor.go`                     |
| 176 | 🔶 PARTIAL (config wired, INERT until NixOS switch) | Gate the auto-commit daemon on a green pre-commit build (kills the red-at-HEAD class: bad commits land mid-session and every later session pays the diagnosis tax) | HIGH | M | Config landed in SystemNix (`7ca1bd708` doc + `d0862d746` gate config: hold-not-discard journal WARN, GOWORK=off, go_1_27 mkBefore toolchain trap documented). NOT ACTIVE on the host — needs the SystemNix switch (Lars Q1). Note: the gate cannot prevent heuristic file sweeps anyway (observed 6+ pma sweeps 2026-10-31 — stage+commit-in-one-call remains the working countermeasure) |
| 182 | 🚫 BLOCKED | Make `sync` reconcile `Speeds`/`TrackMode` (re-read hardware) — blocked on #166 pinning the readback: the motor-speed GET payload unit is unknown and the mode query is unreliable, so a readback would risk clobbering good intent | LOW | S | `device.go` `syncStateLocked` (M13); ADR `2026-10-01_camera-intent-vs-connectivity` |
| 183 | 🔶 PARTIAL (wired, deploy-pending) | SystemNix wrapper: wire `hardware.emeet-pixy.port = ports.emeet-pixyd` + bump this repo's lock there + runbook note — cross-repo, needs Lars's go-ahead | HIGH | S | Wiring landed locally in SystemNix (`d0862d746` port wiring, `7ca1bd708` runbook note; upstream option exists since v0.5.0 — `version` field proof). NOT pushed, NOT switched: input still locked pre-tag; float-vs-pin is Lars Q2. No action available in this repo |
| 202 | ◻ OPEN | buildflow findings-gate debt: 25 × `go-file-too-large` (stream.go, ptz.go, handlers.go, internal/pixy/pixy.go, …) + 3 × `cmd-directory` (flat single-binary root layout is deliberate) leave error findings that fail every full `buildflow` run now that step failures no longer abort the pipeline first — Lars's call: refactor slices, size-threshold policy, or curated skip | MED | M | buildflow full run 2026-11-05 (surfaced after the format-check/flaky-test/vendorHash repairs; `buildflow -s file-size-check --format finding`) |
| 203 | ◻ OPEN | Extend the projects-management-automation build gate with a nix vendorHash placeholder check (reject `sha256-AAA…=` intermediates in flake.nix/package.nix) — the current go build/vet gate cannot catch the sweep (it landed as 612e42f on 2026-11-01 and stayed broken until c4be084 repaired it 2026-11-06); cross-repo: gate config lives in SystemNix, needs Lars's go-ahead there. Suggested by an external contributor in PR #18 | MED | S | AGENTS.md placeholder-hazards gotcha; PR #18 (closed obsolete); report `docs/status/2026-11-06_00-12_buildflow-recovery-hermetic-format-check-flaky-test-vendorhash.md` |
| 205 | ✅ DONE (2026-12-05) | Landing-page download button (big CTA linking the stable `/releases/latest/download/emeet-pixyd_linux_amd64.tar.gz` URL beside the NixOS quick-start) — trigger recorded 2026-11-07 with the release pipeline adoption; website session owns it — DONE: accent download CTA first in the hero button row (`HeroSection.astro`), Get Started demoted to outline, new `download` icon in `Icon.astro`/`types.ts`; website build verified | LOW | S | README "Download a Release"; ROADMAP won't-do rows; release assets verified live on v0.6.0 |
| 210 | 🚫 BLOCKED (owner decision) | CSRF protection on the 19 unauthenticated `POST /api/*` actions: `httputil.CSRFMiddleware` + token header on every DataStar request, or accept the loopback exposure and record it as a known limit (plan M10) | HIGH | M | no handler checks `Origin`/`Sec-Fetch-Site`/`Host` (`handlers.go:488-506`); needs Lars's ruling. UPDATE 2026-12-05: still pending Lars's ruling; applying the default (middleware) stays deferred, the loopback exposure stays a documented limit, and when approved the middleware is `httputil.CSRFMiddleware` added to `newHTTPMiddlewareStack` (`http.go`) |
| 211 | ✅ DONE (2026-12-05) | go-error-family remainder: `WithContext` at hidraw/identity/motor/socket, `IsRetryable` log split in `uevent.go`, `Config.Validate` reports all invalid fields, and the 31 hand-written family/code/status/exit assertions migrated to `errorfamilytest` (`errorfamily_test.go`, `subprocess_timeout_test.go`, `update_test.go`, `watchdog_stall_test.go`, `internal/pixy/config_test.go`) | MED | S | `docs/review/libs/go-error-family.md` gaps 1-3, 9 |
| 214 | ◻ OPEN | File the seven upstream library feedback items after re-verification (httputil `Unwrap()` + `text/event-stream`, go-datastar `broadcast` deadline, go-htmx missing tag, go-business-rules sub-module tags/version drift, go-etag Range) and link them from the index (plan M22) | LOW | S | `docs/review/libs/index.html` section 05 |
| 215 | ✅ DONE (2026-12-05) | Small cleanups: stale "HTTP + HTMX" label in the 2026-05-03 architecture diagram; `Cache-Control: immutable` for `/static/` on release builds; narrow `ROADMAP.md:67` to heartbeat only; record the go-idempotency/go-business-rules rejections in ROADMAP (plan M21, M23) — DONE: d2 label now "HTTP + DataStar (SSE)"; `staticCacheControl(buildVersion)` helper (dev keeps `max-age=604800`, release appends `, immutable`) used by `cachingFS` + `serveDatastarJS`, both branches pinned by `TestStaticCacheControl`; ROADMAP:67 dropped the `LastEventID` replay half (go-sse review: level-triggered stream); two Won't-do rows added from the lib reviews | LOW | S | `docs/architecture-understanding/2026-05-03_02-38_current.d2:188`; `docs/review/libs/go-etag.md` |
| 216 | 🚫 BLOCKED (needs hardware or the app's class table) | Hardware-verify the product-line classification of the four app-classified fixed-lens models (C60E 4K, C980 Pro, Nova, Nova 4K): confirm against the vendor app or a device that they have no motor surface | HIGH | S | GitHub issues #45/#46; research note: the vendor app's device type equals the USB PID except `0x1760` which maps to `0x00EF`; `internal/pixy/model.go` fixed-UVC registry |
| 217 | 🚫 BLOCKED (needs a device owner's `emeet-pixyd device` report) | Drop the "Experimental" label from the Piko Dual (`328f:0101`) and add the Piko (`00c8`) / Piko+ (`00c7`) PIXY-family registrations once a device owner reports `emeet-pixyd device` output (blocked by issue #45); the Piko Dual hardware verification itself stays with #206 — cross-reference it, do not duplicate it | MED | S | README "Supported Devices" + `website/src/content/docs/getting-started/supported-devices.mdx` Experimental labels; issues #45, #206 |
| 218 | ✅ DONE (2026-12-05) | The four `sse_test.go` stream tests assert through `datastartest` (elements, signals, script) and `readSSELine` is deleted; the last caller in `stack_contract_test.go` reads its first line inline | LOW | S | `sse_test.go`; `sse_datastartest_test.go` |
| 219 | 🚫 BLOCKED (needs hardware) | Manual browser pass of the MJPEG stream with a device attached. UPDATE 2026-12-05: MJPEG framing is now pinned without hardware by `TestHandleStream_FramesFromFFmpeg` (scripted `ffmpeg` on `PATH`: 200 + `multipart/x-mixed-replace` + `no-store`) and the 503 no-ffmpeg path by `TestHandleStream_NoFFmpeg`; what remains needs a real camera and the httputil stack under a browser | LOW | S | `stream_test.go`; `stack_contract_test.go`; #129, #166 hardware sessions |

---

All completed work lives in `CHANGELOG.md` (`[Unreleased]` carries the post-v0.5.0 work; `[0.5.0]` carries the release). Design decisions and open questions live in `ROADMAP.md` — #116 (structured command types), #123 (multi-word preset names), the NixOS `extraProductIds` option, and hint surfacing (#173, shipped) have recommendation ADRs (`docs/adr/2026-09-18_*.md`, `docs/adr/2026-09-28_*.md`) awaiting Lars's decision.

> Historical ranked backlogs (e.g. `docs/status/archive/2026-09-19_14-00_harvest-and-fix-on-sight-sweep.md` §f) are fully harvested into this file + ROADMAP; the reports themselves are annotated and archived.
