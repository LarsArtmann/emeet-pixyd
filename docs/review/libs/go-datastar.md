# Library review: larsartmann/go-datastar

Usage sections re-verified 2026-12-25.

**Verdict: ADOPT, partial.** emeet-pixyd drives the upstream SDK directly and keeps its own fan-out hub, so the go-datastar root module is not adopted (it is a reimplementation on `go-sse`, not a wrapper of the upstream SDK, and a full swap of the SDK is a rewrite with no functional gain for this daemon), and `broadcast` is not adopted either. The `static` and `datastartest` sub-modules, however, are drop-in wins that work alongside the existing SDK, and both are adopted and implemented: `go-datastar/static` v0.8.0 serves the embedded client bundle and `go-datastar/datastartest` v0.7.0 replaces line-by-line SSE assertions in tests (see the usage section).

## Versions reviewed

| Item | Value |
| --- | --- |
| Review date | 2026-12-04 |
| Consumer commit | `fa6807a` |
| Consumer dependency (direct) | `github.com/starfederation/datastar-go v1.2.2` (go.mod) |
| Consumer dependency on go-datastar | `github.com/larsartmann/go-datastar/static v0.8.0` and `github.com/larsartmann/go-datastar/datastartest v0.7.0` (direct, go.mod); the root module rides along as `v0.7.0` indirect |
| Library root `github.com/larsartmann/go-datastar` | tag `v0.7.0` (2026-11-07), HEAD commit `e445198` (2026-11-28) |
| Sub-module `broadcast` | `broadcast/v0.7.0` (2026-11-07) |
| Sub-module `datastartest` | `datastartest/v0.7.0` (2026-11-07) |
| Sub-module `static` | `static/v0.8.0` (2026-11-17), commit `f909928` |
| Upstream SDK version the library wraps | none. It does not import `starfederation/datastar-go`; it is an independent protocol implementation on `github.com/larsartmann/go-sse v0.7.0` (root go.mod). README states wire-format parity against upstream v1.2.2 |
| Embedded JS client in `static` | DataStar client v1.0.4 (sha256 pinned in `static/static.go`, checked by a test) |
| JS client shipped by consumer | DataStar client v1.0.4, served from `static.Bytes()` of `go-datastar/static` v0.8.0 (`serveDatastarJS`, `handlers.go:508-516`); the previously vendored `static/datastar.js` (v1.0.2, downloaded by hand on 2026-08-02) is deleted |

Version alignment: consumer SDK v1.2.2 is the version the library claims parity with (library README, upstream check dated 2026-11-07), so the wire format is the same on both sides. The consumer's JS runtime is now the library's own embedded bundle (client v1.0.4 via `static.Bytes()`), so there is no client version drift.

## Library surface

| Module path | Latest tag | Purpose | Consumer status |
| --- | --- | --- | --- |
| `github.com/larsartmann/go-datastar` (root) | `v0.7.0` | Patches as values (`NewElementsPatch`, `NewSignalsPatch`, `NewScriptPatch`), `Response` fluent writer, `ReadSignals`, `ScriptHandler()`, `ScriptTagVersioned(path)`, `ETagFor`, `Version()` | Indirect only (`v0.7.0` via `datastartest`); not used in production code |
| `github.com/larsartmann/go-datastar/static` | `v0.8.0` | Embedded `datastar.js` v1.0.4, `Bytes()`, `Version`, `VersionIsValid`; zero deps; Renovate-managed bundle bumps | ADOPTED; `serveDatastarJS` writes `static.Bytes()` on `GET /static/datastar.js` and the script tag keys `?v=` on `static.Version` |
| `github.com/larsartmann/go-datastar/broadcast` | `v0.7.0` | `NewBroadcaster(opts...)` fan-out of `datastar.Patch` values; is an `http.Handler`; heartbeat (15s default, `WithHeartbeatDisabled`), `WithReplayCapacity`, `WithStore`, `SubscriberCount`, `OnDrop` via go-sse | Not used; replaced in spirit by hand-written `Broadcaster` in `sse.go` |
| `github.com/larsartmann/go-datastar/datastartest` | `v0.7.0` | `Collect`, `CollectPost`, `CollectN`, `CollectWithTimeout`, `ReadEvents`, `FindElement`, `FindSignals`, `FindScript`, `RequireElements`, `RequireSignals`, `RequireScript`, `WithDatastarSignals` | ADOPTED, test-only; `MustReadNEvents`/`Require*` in `sse_test.go`, `sse_coalesce_test.go`, `zoom_web_test.go` |

Dependency cost of each sub-module (read from their go.mod): `static` pulls in nothing else. `datastartest` requires the root module, `go-sse v0.7.0` and `go-sse/ssetest v0.5.0`; `go-sse v0.7.0` requires `a-h/templ v0.3.1100`, the consumer's pinned version, so no templ regeneration, and the root module's indirect `go-branded-id v0.7.1` raises the consumer's direct `v0.7.0` by one patch. Its `replace` directives are ignored for external consumers, so every module resolves from the proxy at its published tag (all tagged at review time). `broadcast` requires the root module and `go-sse`. All are at `go 1.27` (`static` is `go 1.26`), matching the consumer's `go 1.27`.

## Current usage in emeet-pixyd

All DataStar server code lives in the root package on the upstream SDK. Since the review, recommendations 1 and 2 below were implemented: `static` v0.8.0 and `datastartest` v0.7.0 are direct dependencies in `go.mod` (the root module rides along as `v0.7.0` indirect).

- Imports: `handlers.go:20` (`github.com/starfederation/datastar-go/datastar`), `handlers.go:19` (`github.com/larsartmann/go-datastar/static`); `datastartest` appears in test files only (`sse_test.go:17`, `sse_coalesce_test.go`, `zoom_web_test.go`).
- Persistent SSE endpoint `GET /ui/events` (the DataStar transport moved off `/api/*` on 2026-12-20): `handlers.go:206` (`handleEvents`). There is NO per-handler write-deadline clear anymore: `http.Server.WriteTimeout` is 0 server-wide (`httpWriteTimeoutDisabled`, `main.go:138`), and an abandoned client ends the handler via `sse.Context().Done()` (`handlers.go:240`, pinned by `TestSSEEndpoint_HandlerExitsOnClientDisconnect`). The handler sends the full panel on connect (`handlers.go:225`), corrects the device badge and preview stage via `patchDeviceStage` (`handlers.go:109`), drains pre-subscribe broadcasts (`handlers.go:223`, `drainBroadcasts`), then re-renders and re-patches the panel on every notification with preview-stage coalescing (`handlers.go:243-258`).
- Hub: `sse.go` (78 lines). `Broadcaster` is a map of `chan struct{}` with buffer 8 (`sseSubscriberBuffer`, `sse.go:9`); `Broadcast()` is a level-triggered non-blocking "refresh" ping with no payload (`sse.go:62`); `SubscriberCount` at `sse.go:53`. Sole caller: `Daemon.broadcastStateChanged` at `main.go:377-379`.
- Action handlers (the `POST /ui/...` route table, `handlers.go:554-575`): `datastar.NewSSE` plus the shared full-panel `patchPanel` (`handlers.go:266-273`) and `sendToastScript` (`handlers.go:295-311`). Drivers: `action` (`handlers.go:327`, the NewSSE site), `handleAudio` (`handlers.go:350`), `handlePTZ` (`handlers.go:390`), `handleSpeed` (`handlers.go:635`), `handleTrackingVariant` (`handlers.go:654`), `patchPresetResult` (`handlers.go:477`), `handlePresetSave` (`handlers.go:487`), `handlePresetPull` (`handlers.go:501`). Toast text and type come from the `actionToasts` table (`handlers.go:50`) via `actionToast` (`handlers.go:332`), never hardcoded.
- PTZ success path: `sse.MarshalAndPatchSignals(status.PTZValues)` at `handlers.go:417`; the panel is patched too, and the error path answers `http.Error` with `errorfamily.HTTPStatus` (`handlers.go:466`).
- Signals inbound: `datastar.ReadSignals` at `handlers.go:434` (`pixy.PTZValues`) and `handlers.go:619` (`speedSignals`).
- JS runtime: the vendored `static/datastar.js` is GONE, replaced by the adopted `go-datastar/static` bundle: `serveDatastarJS` writes `static.Bytes()` on `GET /static/datastar.js` (`handlers.go:508-516`) with `Cache-Control` from `staticCacheControl` (`middleware.go:15-22`; `public, max-age=604800, immutable` in release builds, plain max-age for dev). The script tag keys `?v=` on `static.Version` (`templates.templ:115`); `static_test.go:39-49` pins that `static.Version` matches the bundle header. `//go:embed static` at `handlers.go:61` still serves `app.js`/`style.css` through `cachingFS` under `GET /static/` (`handlers.go:530`).
- Client attributes: `data-init="@get('/ui/events', {openWhenHidden: true})"` on `<body>` (`templates.templ:91`), per-key signals in object form so HTML lowercasing cannot mangle them (`templates.templ:169` `documentTitle`, `:276` PTZ and speeds; pinned by `TestWebPanel_PerKeySignalNamesSurviveHTMLLowercasing`), bare `data-bind` (`:457`, `:529`, `:580`), `data-on:input__debounce.300ms` (`:531`, `:582`), `data-indicator`/`data-class:btn-loading="$loading"` (`:297` and more), `data-style` radar (`:414-416`), `data-text` (`:533`, `:584`).
- Tests: `datastartest` replaced the hand-rolled `readSSELine` parsing: `MustReadNEvents`/`RequireEventCount`/`RequireEventType`/`RequireElementsContains` in `sse_test.go:58-70`, `sse_coalesce_test.go:64-77` and `zoom_web_test.go`; `datastar_fuzz_test.go` still fuzzes `ReadSignals`; attribute pins live in `web_golden_test.go` (`TestWebPanel_DataStarAttributes`) and `web_ui_spec_test.go:138`.
- Documented patterns: the "DataStar signal naming" bullet and the "JSON API and its contract" bullet in `AGENTS.md`.

## Gaps and opportunities

### 1. Self-hosted `static/datastar.js` has no version or update mechanism (P1, S, low risk) (RESOLVED, see the usage section)

What: the bundle was downloaded by hand on 2026-08-02 (v1.0.2) and is tracked only by git. No header/version test exists in the consumer; nothing flags that the runtime is behind. The `?v=` cache buster uses the daemon build version, not the bundle version, so it works but is unrelated to the JS content.

Why it matters: every JS bump is a manual download with a manual check; the CSP `'unsafe-eval'` requirement and the expression semantics are dictated by this file.

Proposed change: add `github.com/larsartmann/go-datastar/static v0.8.0` (zero transitive deps; its go.mod has a single `go` directive). Delete `static/datastar.js`; in `handlers.go` build an `fs.FS` that maps `datastar.js` to `static.Bytes()` (or register a separate `GET /static/datastar.js` route serving `static.Bytes()`), and pin the version with a one-line test: `strings.Contains(string(static.Bytes()[:40]), static.Version)` (the library already runs the same test). Switch the `?v=` value for the script tag to `static.Version` (`templates.templ:142`). Bundle upgrades then become a `go get` bump, which the library's Renovate custom manager proposes from upstream client releases.

Risk: client jumps 1.0.2 to 1.0.4 (minor protocol-compatible releases; library pins parity with upstream SDK v1.2.2). Verify with the existing browser golden tests. Nix `vendorHash` must be updated in both `flake.nix` and `package.nix`.

### 2. `static` alone does not give ETag; `ScriptHandler` lives in the root module (P2, S, low risk)

What: `datastar.ScriptHandler()` (`go-datastar/script_handler.go:37`) serves the embedded bundle with a sha256 ETag and `Cache-Control: public, max-age=86400`; `ScriptTagVersioned("/datastar.js")` appends `?v=<static.Version>`; `ETagFor` is exported.

Why it matters: the consumer's `cachingFS` sends no ETag, so a cached copy is never revalidated within its 7 day max-age. The implemented route (`serveDatastarJS`) also sends no ETag, so this gap stays open.

Proposed change (optional, only if the root module is already being added for item 4): `mux.Handle("GET /datastar.js", datastar.ScriptHandler())` and replace the script tag with `templ.Raw(datastar.ScriptTagVersioned("/datastar.js"))`. Pulls the root module (plus `go-sse`, `go-error-family` which is already a consumer dependency, `golang.org/x/mod`, `go-branded-id`).

Risk: low. If item 4 is WONT, stay with item 1 alone and accept no ETag.

### 3. `datastartest` would replace hand-rolled SSE parsing in tests (P2, S, low risk) (RESOLVED, see the usage section)

What: `datastartest.ReadEvents(r io.Reader) ([]Event, error)`, `MustReadEvents(tb, r)`, `FindElement(events, selector)`, `FindSignals`, `FindScript`, `RequireElements(tb, evt, wantSelector, wantMode, wantHTML)`, `RequireSignals(tb, evt, wantJSON)`, `RequireScript(tb, evt, wantJS)`. `Collect*`/`CollectPost*` take an `http.Handler` and build their own request; they parse the same wire format the upstream SDK emits, so they work against the existing handlers without changing production code.

Why it matters: `readSSELine` assumes one `data:` line per event and will mis-parse multi-line element patches (the panel HTML is emitted as multiple `data: elements ` lines by the upstream SDK). Assertions on selector/mode (`#status-panel`, `morph`) and on the decoded signals JSON are currently absent; `datastartest` gives them in one call. Test-only dependency, no production impact.

Proposed change: rewrite the four assertions in `sse_test.go:51-140`, `:334-374`, `:419-475` with `MustReadEvents` + `FindElement`/`FindSignals`/`FindScript` + `Require*`; add a selector assertion that patches target `#status-panel`. Do not adopt `Collect*` for `/api/events` (it is a long-lived stream; keep `openSSEStream`).

Risk: low. Adds `go-sse` and `go-sse/ssetest` to the test graph; Nix `vendorHash` update required once (shared with item 1/4).

### 4. `broadcast` does NOT replace `sse.go` cleanly today (WONT)

What `broadcast.Broadcaster` is: a payload-carrying fan-out of `datastar.Patch` values that is itself the `http.Handler` (`broadcast/broadcaster.go:199-233`): it subscribes, optionally replays, starts a heartbeat goroutine, and writes events until the request context is done. It requires the root go-datastar module (patch types are its payload) and go-sse.

Why it does not fit as-is:

- Design mismatch: the consumer hub is a level-triggered notification (`chan struct{}`), and each subscriber re-renders the panel from live state (`handlers.go:276-279`). A `broadcast.Broadcaster` is edge-triggered: the producer must render a patch at the call site, and `broadcastStateChanged` (`main.go:280`) is called from many places without HTTP or render context. Migration means an EventBridge (state change to `ElementsFromTempl`) plus a decision on toast delivery on the shared stream.
- Initial state: the consumer sends the current panel on connect before subscribing (`handlers.go:206-235`), which cannot go stale for this single-process daemon. `Broadcaster.ServeHTTP` sends nothing on connect unless a replay store is configured; replay is pointless for a "current state" panel.
- Buffer semantics: the library default is 64 per subscriber (go-sse `DefaultSubscriberBuffer`) versus 8 today; with payload events, a slow client that drops events shows a stale panel until the next change, whereas today any single surviving ping restores full state. Gains: `OnDrop` observability, `SubscriberCount`, 15s heartbeat. The heartbeat is not needed: `TestSSEEndpoint_SurvivesServerWriteTimeout` (`sse_test.go:192`) pins the cleared-deadline path and clients reconnect anyway.

Verdict: the hand-written `sse.go` (70 lines, fully tested at `sse_test.go:248-330`) is the right design for a single global state panel. Reconsider only if the UI gains per-subscriber views or a need for Last-Event-ID replay.

### 5. Full SDK swap (upstream to go-datastar root) (WONT)

What: go-datastar root is a superset in API shape (`NewResponseFromHTTP`, `PatchElementsTempl`, `MarshalAndPatchSignals`, `ExecuteScript`, `ReadSignals`, same option names) but a different implementation on go-sse, not a wrapper. There is no upstream version embedded in it to "align"; parity is asserted by the library's wire-format tests against upstream v1.2.2.

Why not:

- No consumer need is unmet. The patch-as-value payoff (store, filter, replay, broadcast) is unused because item 4 is WONT.
- Losses: built-in SSE compression (gzip/Brotli/Zstd), first-party release cadence.
- Cost: 9 `NewSSE` sites in `handlers.go`, `sse.Context()` at `:274` (becomes request context), `ExecuteScript` changes from no-return to `error` (fine), a new transport dependency (`go-sse`), regression risk across 60+ web tests, and it makes the daemon depend on a v0.x library for its core UI loop.
- Minor gain only: `NotificationResponse` (`go-datastar/response.go:259`) sends a `{notification:{message,kind,time}}` signals patch instead of the `ExecuteScript("window.__showToast(...)")` at `handlers.go:299-315`. Switching would require a client-side watcher in `app.js`; the current script approach is CSP `'unsafe-eval'`-dependent but already accepted (`AGENTS.md:127`).

### 6. Documentation drift in the consumer (P3, S, no code)

`AGENTS.md:184` lists `datastar-go` as the only DataStar dependency and `:127` calls the JS runtime "self-hosted" without a version. After item 1, update both lines to name `go-datastar/static` and the pinned client version source.

## Recommendation

1. Adopt `github.com/larsartmann/go-datastar/static v0.8.0`: serve `static.Bytes()` in place of `static/datastar.js`, add the header-equals-`static.Version` test, key the script tag's `?v=` on `static.Version` (`templates.templ:142`), update `vendorHash` in both `flake.nix` and `package.nix` (P1). (RESOLVED, see the usage section)
2. Adopt `github.com/larsartmann/go-datastar/datastartest v0.7.0` in tests only: replace `readSSELine` string matching in `sse_test.go` with `MustReadEvents` + `RequireElements`/`RequireSignals`/`RequireScript` (P2). (RESOLVED, see the usage section)
3. If the root module enters the graph through item 2 anyway, add `datastar.ScriptHandler()` at `GET /datastar.js` with `ScriptTagVersioned` for ETag plus cache headers (P2, optional).
4. Do not adopt `broadcast`; keep `/home/lars/projects/emeet-pixyd/sse.go` (WONT).
5. Do not swap the upstream SDK for the go-datastar root module (WONT).
6. Update `AGENTS.md` "DataStar UI patterns" and "External libraries" after steps 1-2 (P3).

Re-review trigger: go-datastar reaches v1.0.0 or adds a way to clear the write deadline or an initial-snapshot hook in `broadcast.Broadcaster.ServeHTTP`; the consumer needs per-subscriber SSE content or reconnect replay; upstream `datastar-go` releases a breaking wire change; or `static` falls more than one upstream client release behind.
- The next go-sse tag that drops the exact `templ v0.3.1100` requirement re-opens the root-SDK swap question: master already requires `templ v0.3.1118`, while the consumer pins `templ v0.3.1100` (`go.mod:6`).
