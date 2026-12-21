# emeet-pixyd — Roadmap

**Updated:** 2026-12-06 (Nix-side bar-widget configuration candidate added; the Waybar item drops the shipped charging/discharging classes)
**Purpose:** Long-term direction and raw ideas **not yet refined into actionable tasks**. When an idea here becomes bounded and estimable, it graduates to `TODO_LIST.md`. When it is rejected, it moves to [Decisions (won't-do)](#decisions-wont-do) below.

> This is the project's living roadmap. The older `docs/SUPERB_ROADMAP.md` (archived 2026-06-05, metrics now stale) is retained only as a historical snapshot — read this file for current direction.

---

## Product vision

emeet-pixyd aims to be the **zero-touch Linux companion** for the EMEET PIXY: plug it in and the camera does the right thing (tracking when you're in a call, privacy when you're not), with a polished local web UI, full CLI/socket control, first-class NixOS integration, and no cloud dependency. Everything below either extends that vision or hardens what already ships.

The daemon is mature: 71/73 features `FULLY_FUNCTIONAL` (see `FEATURES.md`), build/test/lint/nix gates green. Roadmap work is therefore **enrichment and hardening**, not gap-filling.

---

## Themes & raw ideas

### Error handling (build on go-error-family)

go-error-family is adopted at the boundaries that matter (HTTP status derivation, CLI exit codes, daemon-init logging). These are incremental enhancements, not commitments:

- Expand `errorfamily.LogError()` beyond the single daemon-init site to the remaining `slog.Error` call sites that flow through classified sentinels (`state.go`, `process.go`, `uevent.go`, `socket.go`).
- Register `MessageTemplate ` s for key error codes to enable structured user-facing messages at CLI/API boundaries.
- Adopt `errorfamily.HTTPHandler()` for the JSON-shaped endpoints (`/api/health`, `/api/snapshot`) — they currently use plain `http.Error`.
- Adopt `errorfamilytest.Assert*` helpers to cut classification-test boilerplate.
- Surface error-family counts in Prometheus (errors by family) and consider per-family error budgets.
- Write an ADR capturing the scoped-adoption decision (why DataStar handlers and the circuit breaker stay outside classification).
- Error-wrapping consistency audit: not every `fmt.Errorf` site uses `%w`; `%v` breaks `errors.Is` chains and therefore classification (flagged in `2026-07-23_21-00` §c).
- Wire the erraudit STRICT gate into CI (it is the documented gate per AGENTS.md erraudit state, but only golangci runs in CI today; needs the tool on the CI runner).
- Distill an error-code taxonomy (`<area>.<snake_case>` families) into `docs/DOMAIN_LANGUAGE.md` so consumers can match on codes without reading `errorfamily.go`.
- Pin `errors.Is` propagation through `errorfamily.Compose` trees with a unit test (the Compose path is used at real call sites; the Is-chain is currently pinned only for single wraps).

### Build & release hardening

- SBOM generation in the GoReleaser release pipeline (`sboms: artifacts: archive` + syft install step) — deliberately deferred when GoReleaser was adopted (2026-11-07): checksums + keyless cosign signature + SLSA provenance already cover integrity, and syft adds CI surface without a known consumer; revisit if a downstream asks.
- nfpm `.deb`/`.rpm` packages — done (2026-12-20; the demand trigger fired on 2026-12-19, when a Raspberry Pi user asked for an install without Nix): `.deb`, `.rpm` and Arch packages ship for amd64, arm64 and armv7 with every release, built from `packaging/`. The follow-ups live in TODO_LIST (Fedora and Arch install runs in CI, a Home Manager module).
- Distribution repositories (an AUR package, a Fedora COPR, a Ubuntu PPA, Debian itself) — demand-gated: triggers on the first request from a user who does not want to download a file by hand; the native packages already have the shape those repositories want.
- Package polish backlog (harvested 2026-12-21 from `docs/status/2026-12-21_01-14_*.md` §f): a "Distribution packages" docs page (apt, dnf and pacman commands, file names per architecture, verifying a download with `cosign verify-blob` and `gh attestation verify`), the three package formats offered on the landing page once a release carries them, `Vcs-Browser` and `Vcs-Git` in the deb control fields, and a written won't-do for Snap and Flatpak (a systemd user unit and udev rules have no meaning there).
- Retroactive v0.5.0 binaries — decided NO (2026-11-07, G5): v0.6.0 supersedes and the pipeline now publishes assets on every tag; revisit only if someone explicitly needs a v0.5 binary.
- `install.sh` curl-pipe script — demand-gated (2026-11-07): triggers on reported copy-paste friction with the two `wget` lines in the installation guide; the manual download + `sha256sum -c` flow stays the documented path until then.
- Tag protection rule on `v*` — skipped (2026-11-07, G3): single-maintainer repo; this is a GitHub repo-settings action for Lars (admin), not a code change.
- Red-release fix-forward drill in a fork (throwaway tag through the full verify → release → smoke chain) — trigger: before the first release whose breakage would matter (real downstream consumers exist).
- Post-first-release `.goreleaser.yaml` prune — re-read the config against three real release outputs and delete anything proven unused (calendar note in RELEASING.md §9).
- Flake version-contract check candidate: a flake check that runs `nix run .#emeet-pixyd -- --version` and asserts the store rev — pins the nix ldflags wiring cheaply (no dependency change); evaluate eval/build-time cost before adopting.
- Add a CI guard that fails if the go-modules FOD references store paths (regression test for the committed-binary-poisoning class of bug — the go-branded-id incident is fixed upstream, but the class is not).
- Extend the NixOS vmTest: fake sysfs + actually start the daemon inside the VM (the vmTest itself is green since 2026-09-19; this is the deeper extension — it would exercise device recognition end to end).
- Nix-side bar-widget configuration (candidate, assessed 2026-12-06): the NixOS module covers `enable`/`user`/`port`/`auto`/`defaultAudio`/`debug`/`updateCheck`, while `EMEET_PIXYD_POLL_INTERVAL`, `EMEET_PIXYD_DEBOUNCE_COUNT` and `EMEET_PIXYD_EXTRA_PRODUCT_IDS` are reachable only through a raw `serviceConfig.Environment` list (evaluated against the locked nixpkgs: list entries can add variables but render before the module's own single line, so they cannot override it); the Waybar module config and the DankMaterialShell plugin exist only as copy-paste in the docs (no `programs.waybar` snippet, and the plugin is not shipped as files or a flake output); there is no Home Manager module. Smallest step: the three module options. Highest-value step: shipping the plugin as a flake output, which makes the documented Home Manager snippet a one-liner.
- `nix flake update` cadence / automation (Renovate or a scheduled update job).
- art-dupl accepted-clone baseline (if the tool supports one) so the 2 documented-accepted groups (commit-failure strike, preset lock routing) stop re-flagging in every sweep (`2026-09-28_23-47` b2).

### Web presence

- Demo-video refresh (HyperFrames): tracking, shutter, Waybar and terminal scenes, captions, a product poster; real camera footage waits for a hardware session (TODO #129).
- Lighthouse budgets (`lighthouserc.json` and a CI step) once a quiet baseline exists; axe already runs on the built pages as part of the website checks.
- Real screenshots in the web UI, quick-start and Waybar guides once a camera is online (the current crops come from an offline capture).
- A first report from a non-NixOS distribution for the native packages or the systemd install path (G1; Raspberry Pi users asked for the packages on 2026-12-19, no report back yet).
- Embed the site font in the OpenGraph cards once the fonts are pinned packages (ruling of 2026-12-08 in the website plan).

### Observability & UX (lower-priority enhancements)

- OpenTelemetry **tracing** (not just metrics) — e.g. trace PTZ command latency.
- SSE heartbeat (prevent proxy idle kills) — the `LastEventID` replay half was dropped (go-sse review 2026-12-04): the stream is level-triggered (every reconnect gets the full panel), so there is nothing to replay. Scope the heartbeat to the DataStar implementation in use when picked up (prefer `go-datastar/broadcast` over raw go-sse).
- HTTP panic-recovery middleware.
- Camera diagnostics endpoint (full V4L2 control dump).
- PTZ patrol/sweep mode; configurable home position.
- `koanf` layered config (file + env, replacing env-only).
- Extend Waybar output: auto mode and pan/tilt values as JSON fields (model, battery level and the charging/discharging classes ship; the battery/charge answers still need hardware verification, `TODO_LIST.md` #166). Waybar slot-occupancy (per-slot pull results in the bar JSON) is a **won't-do candidate** — toast/panel coverage suffices (`12-05` §f 40).
- Per-slot `preset pull` outcome in the web UI — render occupied/empty/pulled per slot beyond the one-line toast (`12-05` §f 22).
- Identity-query TTL cache — `sn`/`ver`/`devver`/`func` re-query on every `device` call today; a short TTL (power-cache pattern) would bound the cost.
- Per-component health registry — a `map[string]func() error` walked by the health handler (the stealable samber/do idea, pairs with the `degraded` dimension).
- Document the five-layer health model (systemd watchdog → `/api/health` → `/api/status` → metrics → degradation-by-omission) in `monitoring.mdx`; the D2 diagram already exists in `docs/architecture-understanding/`.
- `/api/health`: expose the breaker trip reason + last-trip timestamp (the gauge exists since #194; the human-readable reason does not).
- Split the presence dimension on `emeet_pixyd_camera_state` (online/controllable labels) for cleaner alerting.

### EMEET STUDIO research offshoots (intel worth keeping alive)

These came out of the 2026-09 official-app reverse-engineering (`docs/emeet-studio-official-app-comparison.md`, `tools/emhid/`, `tools/inno661/`). None are scheduled; they graduate to TODO_LIST when a demand signal appears:

- **elink wireless protocol documentation** — ~90 command families from the Mac strings; community value for PIXY-Wireless owners.
- **EMEETLINK 5.8.5 (dead end, recorded 2026-09-19)** — downloaded + MD5-verified under `~/specimens/emeet-link/`: a different product line (conference-audio tooling, zero PIXY motor surface). Kept for the record only; do not re-download.
- **`EMVideoInput.dll`/`.plugin` inspection** — the official app's OBS↔app pipe vs our MJPEG stream; architecture depth.
- **usbmon cross-validation** — LARGELY RESOLVED statically (2026-09-19): the Beta.25 speed-query send site (`0x14017ecad`) computes the `mergeType(3,3)` = `0x63` dev byte at send time (literal `(dev<<5)|func` helper at `0x140179c30`), and every parser masks the echo with `& 0x1F` — the `0x63` routing is not 2.0.3-only and both echo forms validate. Remaining (optional): usbmon confirmation for the NON-motor families if the wired device ever behaves oddly.
- **`hidCmdSend`-style bounded retry** in our HID layer (the official impl retries with w4=50) + `hidCmdSend` retry-semantics decoding.
- **Privacy-trigger-time semantics** — the official app exposes a configurable privacy trigger delay; semantics unknown.
- **Motor-speed env default** — `#138` shipped the `speed` command plus persistence (`state.json` carries `speeds`, re-asserted on every move path and on device re-appear); the remaining follow-through is an `EMEET_PIXYD_MOTOR_SPEED` env default + real-unit clamping once the unit/limit is hardware-verified (#166).
- **`GET_DEVICE_MODE` authoritative query** — switch mode reads to the official head (`09 02 01 00`) or document why the empirical SET-head query stays (probe now exercises it).
- **`GET_FUNC_STA` bitfield decode** — turn the raw `func=` hex in `device` output into capability-gated UI.
- **`FuzzParseV2Response`** — parser-security parity with the uevent fuzzer once framing is hardware-pinned.
- **`EMEET_PIXYD_EXTRA_PRODUCT_IDS` env override — IMPLEMENTED (2026-09-28)**: shipped as `EMEET_PIXYD_EXTRA_PRODUCT_IDS` (comma-separated hex, additive over the static registry, extra outranks the fixed-UVC classification, display `PIXY (PID 0x…)`). Companion: the probe now recognizes known fixed-lens EMEET webcams (C960 family/C950/C970/S600L, verified public PIDs) plus unknown `328f` products and logs an actionable hint (`pixy.UnsupportedDeviceHint`) — recognized devices never receive vendor HID bytes and get no udev rules. The original "YAGNI until a third model appears" gate was met by an explicit user request for broader EMEET device support.
- **PIXY Wireless support — awaiting hardware/PID**: EMEET's wireless AI PTZ camera (uses EMEET STUDIO II, per emeet.com) is the likely next PIXY-family device; no USB product ID is publicly known yet. The elink wireless protocol intel (~90 command families from the Mac strings, see the research offshoot above) plus the new `EMEET_PIXYD_EXTRA_PRODUCT_IDS` opt-in mean a wired-session PID report could enable control before any release. Until then it surfaces as "unknown EMEET device" with the report/opt-in hint.
- **Device-DISAPPEAR reconcile semantics** — only device-appear is handled today; what should belief/state do on unplug (clean reset vs keep-last)?
- **hidraw-side fixed-EMEET recognition** — the multi-device registry classifies via video4linux/sysfs PRODUCT only; a fixed-lens EMEET cam that also exposes a hidraw node is not recognized there. Either extend recognition to the hidraw path or record video-only as the deliberate decision (`2026-09-28_23-48` f6).
- **udev snippet doc for extra-ID devices** — users who onboard a PIXY variant via `EMEET_PIXYD_EXTRA_PRODUCT_IDS` currently get no `/dev` permissions story; a documented optional udev snippet (with the explicit tradeoff that the default stays no-rules) closes the gap without widening the shipped rules (`2026-09-28_23-48` f13).
- **`preset pull` (hardware → state), TODO #141 — IMPLEMENTED (2026-09-19, evidence-corrected)**: the inverse of `preset push`: sweep hardware motor slots into named software presets. Static decode (map doc §3.5a) shows the GET (`09 63 01 17` + slot byte) answers **mode-only** (one byte @8) in the Beta.25 build, while slot positions ride the `SET_MOTOR_PRESET_POS_MODE` echo (`[slot][mode][pan][tilt][zoom]`, floats gated on mode==1, min 0x16) — the original design's "GET returns mode@8 + floats" was a mis-attribution to the power-on-default parser. Shipped: `preset pull` queries slots `1..8` (the assumed cap), parses BOTH evidenced shapes via `pixy.ParseMotorPresetPosResponse`, stores full-shape occupied slots as additive `hw-<slot>` presets (rounded, clamped, never overwriting user names), counts mode-only slots as "set (position not exposed)", and gained a web Pull button (`POST /api/preset/pull`). Residual for the #166 hardware session: pin the real slot count and which response shape the wired firmware answers (a 2.0.3-era firmware may answer the GET with the full shape).

---

## Needs a design decision before it can be estimated

These are too design-heavy to be a TODO yet. Capture the decision (preferably as an ADR), then promote to `TODO_LIST.md`.

- **Structured command types** (former TODO #116): replace `handleCommand(string) string` + `strings.Fields` dispatch with typed command structs. High value (type safety, multi-word args) but high effort and touches the whole command surface. **ADR written** (`docs/adr/2026-09-18_structured-command-types.md`, recommends incremental typed registry) — awaiting Lars's decision.
- **Multi-word preset names via CLI** (former TODO #123): the web UI handles them, but CLI `strings.Fields` dispatch silently truncates at the first space. **ADR written** (`docs/adr/2026-09-18_multi-word-preset-names.md`, recommends join-remaining-parts; pinning test proves the bug live) — awaiting Lars's decision; the ~6-line implementation lands immediately after.
- **Re-assert AUDIO after power cycles too** — the reconcile (TODO #137, shipped) re-asserts the persisted camera mode but deliberately adopts audio/gesture from hardware; that boundary is documented. Changing it is a product decision, not a bug.
- **Unsupported-hint surfacing (web UI/Waybar)** — recommendation ADR written (`docs/adr/2026-09-28_unsupported-hint-surfacing.md`, recommends short label + tooltip via a typed `webStatus` field) — awaiting Lars's decision; gates TODO #173.
- **NixOS `extraProductIds` option** — recommendation ADR written (`docs/adr/2026-09-28_nixos-extra-product-ids.md`, recommends a list option over the raw env var, env stays the wire format) — awaiting Lars's decision.
- **Erraudit debt policy** — SUPERSEDED 2026-09-29 by the construction migration (Lars directive: accept nothing, make the error system superb): all error construction now goes through `go-error-family` (coded sentinels + family-inheriting wraps), default-mode erraudit reports 0 violations, and the buildflow gate is green again — the `//nolint:erraudit` sweep this ADR recommended is no longer needed. The 21 residual maximal-audit advisories carry reasoned function-level directives (see AGENTS.md erraudit state).

---

## Open questions (need a human answer, not a task)

- **Dependency-bump ownership for `website/`:** should bumps be dependabot-only (local sessions never bump; they `git sync` first)? This is the root-cause fix for the lockfile-conflict class (`2026-09-17_14-26` g2). Related: should the auto-commit daemon also push, or is manual `git sync` cadence intentional?
- **`/tmp` research raw materials — RESOLVED in practice (2026-09-19)**: the lost specimens were re-acquired from the Wayback Machine (CDX urlkey query + `id_` snapshot fetch — the durable re-acquisition recipe for any vendor-pulled file). Durable home: `~/specimens/emeet-studio/` (Beta.25 Win installer + full extraction); distilled derived data is committed (`tools/emhid/cmdtable.json` + `x64_heads.json`, `tools/inno661/data/parsed*.json`); the regeneration pipeline is `tools/emhid/extract_x64.py` (verified byte-identical). Residual: the 2.0.3 Mac installer and the Beta.25 Mac pkg are still un-re-acquired (first Wayback attempt 404'd; alternate snapshot forms untried) — only needed for a same-version parser cross-check, nothing is blocked on it.
- **Is the `buildflow --fix --semantic` daemon intentional?** It aggressively reverts in-flight edits during failed builds (see `2026-07-28_15-24` §g.2). If intentional, future sessions should work in a temp checkout; if not, killing it removes real churn. (Operational, not a code task.)
- **Push cadence:** sessions keep accumulating local commits while origin CI rots and dependabot diverges (`2026-09-17_14-26` §e4, `2026-09-17_17-34` f19). Should the daemon push per task, or is a manual cadence intentional?

---

## Decisions (won't-do)

Rejected ideas with rationale. Kept here so they are not re-proposed. (Former TODO items #79/#85/#86/#96/#98, plus the go-error-family scope decisions.)

| Idea                                                    | Decision           | Rationale                                                                                                                                                                                                                             |
| ------------------------------------------------------- | ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Remove `prometheus/client_golang` (#79/#96)             | Won't-do           | The OTel Prometheus exporter depends on it transitively; `promhttp.Handler()` is required for `/metrics`. Verified via `go mod graph`.                                                                                                |
| Move `main.go` → `cmd/emeet-pixyd/main.go` (#85)        | Won't-do           | This is a single-binary daemon with no subcommands by design. Root `main.go` is a defensible layout; the move would churn `flake.nix`/`package.nix`/CI for no behavior change. BuildFlow flags it, but it is a convention, not a bug. |
| Decompose the `Daemon` struct (#86)                     | Won't-do           | ~17 fields is manageable for a single-binary hardware daemon; splitting adds indirection without clarity.                                                                                                                             |
| Move `SSEEvent` to `internal/pixy` (#98)                | Won't-do           | `SSEEvent` is a transport-layer DTO; it belongs in `sse.go`, not the domain package.                                                                                                                                                  |
| Classify DataStar action handlers via go-error-family   | Won't-do           | DataStar SSE patches need HTTP 200 + a patch-elements/toast payload to render errors in-panel. Returning 4xx/5xx + JSON would break the UI.                                                                                           |
| Replace the HID circuit breaker with `IsRetryable()`    | Won't-do           | The existing `hidCircuitBreakerThreshold = 3` + re-probe logic is more nuanced than a binary retry flag.                                                                                                                              |
| Move `toastType` to `internal/pixy`                     | Done-differently   | `toastType` already lives in `web_types.go`; `SSEEvent` stays in `sse.go` (transport DTO).                                                                                                                                            |
| Convert keyboard shortcuts to `data-on:keydown__window` | Won't-do (for now) | The DataStar-native form needs awkward templ expression escaping and the PTZ arrow-key logic reads slider values; the ~80 lines of `app.js` work and are testable. Revisit only if `app.js` grows again.                                                                                             |
| Docker/Homebrew/Scoop packaging                          | Won't-do           | Linux-only daemon with a NixOS module as the primary install path; container/package-manager formats add CI surface with no known consumer (the native `.deb`/`.rpm`/Arch packages have shipped since 2026-12-20; this row is about containers and third-party stores).                                                                                                    |
| CHANGELOG.md inside release tarballs                     | Won't-do           | The curated changelog lives on the release page (linked from the release header); the tarball carries README + LICENSE only — archiving CHANGELOG duplicates an artifact users already get.                                                                                                                        |
| Unify the 4 camera-state view structs (webStatus/statusResponse/healthResponse/statusSnapshot) | Deferred (trigger-gated) | 2026-11-07 data-model review D2: the offline-collapse rule is single-sourced in `pixy.DisplayCameraState`, so the views can't drift on that rule anymore. Unify only when a 5th display surface appears — until then each view keeps exactly the fields its transport wants. |
| God-struct decomposition sketch (`hidTransport`/`streamServer`/`callDetector`) + DI interfaces | Deferred (trigger-gated) | 2026-11-07 review + layout ADR `docs/adr/2026-11-07_flat-layout-modularization-gate.md`: real sub-packages need this first; worthless without a second consumer. Trigger: a NAMED second consumer of one of those seams appears (go-modularize gate 2) — the desired-mode typing (DesiredCameraMode et al.) is the prep. |
| Cosmetic `cmd/`+`internal/daemon/` move                  | Deferred (Lars's call) | Root-listing noise vs churn; the flat-layout ADR documents the trade. Move only if Lars calls it.                                                                                                                                   |
| Adopt `go-idempotency` for command dedup                 | Won't-do           | No at-least-once delivery surface (`docs/review/libs/go-idempotency.md` 2026-12-04): every command is a level-set absolute write, auto-manage is edge-triggered with debounce, and neither the Unix socket (one command, one reply, no retry) nor the DataStar client carries a command ID a dedup store could key on. The `Store` backend obligation plus the mandatory-key contract would protect zero real double-executions, and the only non-idempotent operations (toggles, CLI `rel` PTZ moves) are made unsafe, not safe, by key-based dedup. HID commands deliberately get no retry/idempotency. |
| Adopt `go-business-rules` for validation                 | Won't-do           | No rule set benefits from severity-graded, listener-observed validation runs (`docs/review/libs/go-business-rules.md` 2026-12-04): the daemon's rule-like logic is typed Go value validation (fail-fast with typed sentinel errors) plus stateful hardware timing (debounce counters, circuit breaker, privacy trap), neither of which the library models. Adopting would add a dependency, a second error style beside `go-error-family`, and a possible `GOEXPERIMENT=jsonv2` build constraint for no functional gain. |
