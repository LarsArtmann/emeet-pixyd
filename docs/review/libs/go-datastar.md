# Library review: larsartmann/go-datastar

Usage sections re-verified 2026-12-25.

**Verdict: ADOPT, partial.** emeet-pixyd does not use go-datastar at all today; it drives the upstream SDK directly and hand-rolls the three things the library packages: a 70-line fan-out hub, a 56 KB self-hosted `datastar.js` with no update mechanism, and line-by-line SSE assertions in tests. go-datastar is NOT a wrapper of the upstream SDK but a reimplementation on `go-sse`, so a full swap of the SDK is a rewrite with no functional gain for this daemon; the `static` and `datastartest` sub-modules, however, are drop-in wins that work alongside the existing SDK.

## Versions reviewed

| Item | Value |
| --- | --- |
| Review date | 2026-12-04 |
| Consumer commit | `fa6807a` |
| Consumer dependency (direct) | `github.com/starfederation/datastar-go v1.2.2` (go.mod) |
| Consumer dependency on go-datastar | none |
| Library root `github.com/larsartmann/go-datastar` | tag `v0.7.0` (2026-11-07), HEAD commit `e445198` (2026-11-28) |
| Sub-module `broadcast` | `broadcast/v0.7.0` (2026-11-07) |
| Sub-module `datastartest` | `datastartest/v0.7.0` (2026-11-07) |
| Sub-module `static` | `static/v0.8.0` (2026-11-17), commit `f909928` |
| Upstream SDK version the library wraps | none. It does not import `starfederation/datastar-go`; it is an independent protocol implementation on `github.com/larsartmann/go-sse v0.7.0` (root go.mod). README states wire-format parity against upstream v1.2.2 |
| Embedded JS client in `static` | DataStar client v1.0.4 (sha256 pinned in `static/static.go`, checked by a test) |
| JS client shipped by consumer | `static/datastar.js` header says `// Datastar v1.0.2` (file dated 2026-08-02) |

Version alignment: consumer SDK v1.2.2 is the version the library claims parity with (library README, upstream check dated 2026-11-07), so the wire format is the same on both sides. The consumer's JS runtime (1.0.2) is two client releases behind the library's embedded bundle (1.0.4).

## Library surface

| Module path | Latest tag | Purpose | Consumer status |
| --- | --- | --- | --- |
| `github.com/larsartmann/go-datastar` (root) | `v0.7.0` | Patches as values (`NewElementsPatch`, `NewSignalsPatch`, `NewScriptPatch`), `Response` fluent writer, `ReadSignals`, `ScriptHandler()`, `ScriptTagVersioned(path)`, `ETagFor`, `Version()` | Not used; equivalent surface already covered by upstream SDK except script serving |
| `github.com/larsartmann/go-datastar/static` | `v0.8.0` | Embedded `datastar.js` v1.0.4, `Bytes()`, `Version`, `VersionIsValid`; zero deps; Renovate-managed bundle bumps | Not used; consumer vendors its own copy at `/home/lars/projects/emeet-pixyd/static/datastar.js` |
| `github.com/larsartmann/go-datastar/broadcast` | `v0.7.0` | `NewBroadcaster(opts...)` fan-out of `datastar.Patch` values; is an `http.Handler`; heartbeat (15s default, `WithHeartbeatDisabled`), `WithReplayCapacity`, `WithStore`, `SubscriberCount`, `OnDrop` via go-sse | Not used; replaced in spirit by hand-written `Broadcaster` in `sse.go` |
| `github.com/larsartmann/go-datastar/datastartest` | `v0.7.0` | `Collect`, `CollectPost`, `CollectN`, `CollectWithTimeout`, `ReadEvents`, `FindElement`, `FindSignals`, `FindScript`, `RequireElements`, `RequireSignals`, `RequireScript`, `WithDatastarSignals` | Not used; tests parse SSE with `bufio.ReadString('\n')` |

Dependency cost of each sub-module (read from their go.mod): `static` pulls in nothing else. `datastartest` requires the root module, `go-sse v0.7.0` and `go-sse/ssetest v0.5.0`; `go-sse v0.7.0` requires `a-h/templ v0.3.1100`, the consumer's pinned version, so no templ regeneration, and the root module's indirect `go-branded-id v0.7.1` raises the consumer's direct `v0.7.0` by one patch. Its `replace` directives are ignored for external consumers, so every module resolves from the proxy at its published tag (all tagged at review time). `broadcast` requires the root module and `go-sse`. All are at `go 1.27` (`static` is `go 1.26`), matching the consumer's `go 1.27`.

## Current usage in emeet-pixyd

All DataStar server code lives in the root package on the upstream SDK.

- Import: `/home/lars/projects/emeet-pixyd/handlers.go:20` (`github.com/starfederation/datastar-go/datastar`).
- Persistent SSE endpoint `/api/events`: `handlers.go:252-283`. Clears the global 30s write deadline (`handlers.go:257`), `datastar.NewSSE` (`:260`), sends the full panel on connect with `sse.PatchElementTempl(statusPanel(status))` (`:265`), then subscribes to the daemon hub (`:268-269`) and re-renders and re-patches the full panel on every notification (`:271-282`).
- Hub: `/home/lars/projects/emeet-pixyd/sse.go:15-69`. `Broadcaster` is a map of `chan struct{}` with buffer 8; `Broadcast()` is a level-triggered "refresh" ping with no payload. Sole caller: `Daemon.broadcastStateChanged` at `/home/lars/projects/emeet-pixyd/main.go:280-282`.
- Action handlers (12 routes): `datastar.NewSSE` + full-panel `PatchElementTempl` at `handlers.go:330-332` (`action`), `:374-376` (`handleAudio`), `:455-459` (`patchPresetResult`), `:573-575` (`handleSpeed`), `:592-594` (`handleTrackingVariant`).
- PTZ success path: `sse.MarshalAndPatchSignals(status.PTZValues)` at `handlers.go:421`; error path falls back to full panel at `handlers.go:413-418`.
- Signals inbound: `datastar.ReadSignals` at `handlers.go:400` (`pixy.PTZValues`) and `:557` (`speedSignals`).
- Toasts: `sendToastScript` builds `window.__showToast(...)` and calls `sse.ExecuteScript` at `handlers.go:299-315`; shared helper `patchPanel` at `handlers.go:289-297`; `actionToast` at `handlers.go:336`.
- JS runtime: `//go:embed static` at `handlers.go:59`, served through `cachingFS` under `GET /static/` at `handlers.go:482` with `Cache-Control: public, max-age=604800` (`/home/lars/projects/emeet-pixyd/middleware.go:16-19`). Script tag with `?v=<buildVersion>` at `/home/lars/projects/emeet-pixyd/templates.templ:142`.
- Client attributes: `data-init="@get('/api/events', {openWhenHidden: true})"` on `<body>` (`templates.templ:90`), `data-signals` object form (`:247`), `data-bind` (`:423`, `:490`, `:540`), `data-on:input__debounce.300ms` (`:492`, `:542`), `data-indicator`/`data-class:btn-loading="$loading"` (`:200-201` and 9 more sites), `data-style` radar (`:380-382`), `data-text` (`:494`, `:544`).
- Tests: `/home/lars/projects/emeet-pixyd/sse_test.go` uses `readSSELine` + `strings.Contains`/`HasPrefix` (`:20-30`, `:71-83`, `:125-137`, `:208`); hub behaviour tests at `:248-330`; toast test at `:334`; `datastar_fuzz_test.go:15-61` fuzzes `ReadSignals`; attribute pins in `web_golden_test.go:272` (`TestWebPanel_DataStarAttributes`).
- Documented patterns: `/home/lars/projects/emeet-pixyd/AGENTS.md:125-139` and `:184`.

## Gaps and opportunities

### 1. Self-hosted `static/datastar.js` has no version or update mechanism (P1, S, low risk)

What: the bundle was downloaded by hand on 2026-08-02 (v1.0.2) and is tracked only by git. No header/version test exists in the consumer; nothing flags that the runtime is behind. The `?v=` cache buster uses the daemon build version, not the bundle version, so it works but is unrelated to the JS content.

Why it matters: every JS bump is a manual download with a manual check; the CSP `'unsafe-eval'` requirement and the expression semantics are dictated by this file.

Proposed change: add `github.com/larsartmann/go-datastar/static v0.8.0` (zero transitive deps; its go.mod has a single `go` directive). Delete `static/datastar.js`; in `handlers.go` build an `fs.FS` that maps `datastar.js` to `static.Bytes()` (or register a separate `GET /static/datastar.js` route serving `static.Bytes()`), and pin the version with a one-line test: `strings.Contains(string(static.Bytes()[:40]), static.Version)` (the library already runs the same test). Switch the `?v=` value for the script tag to `static.Version` (`templates.templ:142`). Bundle upgrades then become a `go get` bump, which the library's Renovate custom manager proposes from upstream client releases.

Risk: client jumps 1.0.2 to 1.0.4 (minor protocol-compatible releases; library pins parity with upstream SDK v1.2.2). Verify with the existing browser golden tests. Nix `vendorHash` must be updated in both `flake.nix` and `package.nix`.

### 2. `static` alone does not give ETag; `ScriptHandler` lives in the root module (P2, S, low risk)

What: `datastar.ScriptHandler()` (`go-datastar/script_handler.go:37`) serves the embedded bundle with a sha256 ETag and `Cache-Control: public, max-age=86400`; `ScriptTagVersioned("/datastar.js")` appends `?v=<static.Version>`; `ETagFor` is exported.

Why it matters: the consumer's `cachingFS` sends no ETag, so a cached copy is never revalidated within its 7 day max-age.

Proposed change (optional, only if the root module is already being added for item 4): `mux.Handle("GET /datastar.js", datastar.ScriptHandler())` and replace the script tag with `templ.Raw(datastar.ScriptTagVersioned("/datastar.js"))`. Pulls the root module (plus `go-sse`, `go-error-family` which is already a consumer dependency, `golang.org/x/mod`, `go-branded-id`).

Risk: low. If item 4 is WONT, stay with item 1 alone and accept no ETag.

### 3. `datastartest` would replace hand-rolled SSE parsing in tests (P2, S, low risk)

What: `datastartest.ReadEvents(r io.Reader) ([]Event, error)`, `MustReadEvents(tb, r)`, `FindElement(events, selector)`, `FindSignals`, `FindScript`, `RequireElements(tb, evt, wantSelector, wantMode, wantHTML)`, `RequireSignals(tb, evt, wantJSON)`, `RequireScript(tb, evt, wantJS)`. `Collect*`/`CollectPost*` take an `http.Handler` and build their own request; they parse the same wire format the upstream SDK emits, so they work against the existing handlers without changing production code.

Why it matters: `readSSELine` assumes one `data:` line per event and will mis-parse multi-line element patches (the panel HTML is emitted as multiple `data: elements ` lines by the upstream SDK). Assertions on selector/mode (`#status-panel`, `morph`) and on the decoded signals JSON are currently absent; `datastartest` gives them in one call. Test-only dependency, no production impact.

Proposed change: rewrite the four assertions in `sse_test.go:51-140`, `:334-374`, `:419-475` with `MustReadEvents` + `FindElement`/`FindSignals`/`FindScript` + `Require*`; add a selector assertion that patches target `#status-panel`. Do not adopt `Collect*` for `/api/events` (it is a long-lived stream; keep `openSSEStream`).

Risk: low. Adds `go-sse` and `go-sse/ssetest` to the test graph; Nix `vendorHash` update required once (shared with item 1/4).

### 4. `broadcast` does NOT replace `sse.go` cleanly today (WONT)

What `broadcast.Broadcaster` is: a payload-carrying fan-out of `datastar.Patch` values that is itself the `http.Handler` (`broadcast/broadcaster.go:199-233`): it subscribes, optionally replays, starts a heartbeat goroutine, and writes events until the request context is done. It requires the root go-datastar module (patch types are its payload) and go-sse.

Why it does not fit as-is:

- Design mismatch: the consumer hub is a level-triggered notification (`chan struct{}`), and each subscriber re-renders the panel from live state (`handlers.go:276-279`). A `broadcast.Broadcaster` is edge-triggered: the producer must render a patch at the call site, and `broadcastStateChanged` (`main.go:280`) is called from many places without HTTP or render context. Migration means an EventBridge (state change to `ElementsFromTempl`) plus a decision on toast delivery on the shared stream.
- Initial state: the consumer sends the current panel on connect before subscribing (`handlers.go:263-266`), which cannot go stale for this single-process daemon. `Broadcaster.ServeHTTP` sends nothing on connect unless a replay store is configured; replay is pointless for a "current state" panel.
- Write deadline: `Broadcaster.ServeHTTP` does not clear the server `WriteTimeout` (30s at `main.go:105`); `sse.NewStream` only sets headers (`go-sse@v0.7.0/stream.go:83`). The consumer's explicit `SetWriteDeadline(time.Time{})` at `handlers.go:257` has no hook inside the library handler, so it would need a wrapper `ResponseWriter` or per-route deadline handling.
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

1. Adopt `github.com/larsartmann/go-datastar/static v0.8.0`: serve `static.Bytes()` in place of `static/datastar.js`, add the header-equals-`static.Version` test, key the script tag's `?v=` on `static.Version` (`templates.templ:142`), update `vendorHash` in both `flake.nix` and `package.nix` (P1).
2. Adopt `github.com/larsartmann/go-datastar/datastartest v0.7.0` in tests only: replace `readSSELine` string matching in `sse_test.go` with `MustReadEvents` + `RequireElements`/`RequireSignals`/`RequireScript` (P2).
3. If the root module enters the graph through item 2 anyway, add `datastar.ScriptHandler()` at `GET /datastar.js` with `ScriptTagVersioned` for ETag plus cache headers (P2, optional).
4. Do not adopt `broadcast`; keep `/home/lars/projects/emeet-pixyd/sse.go` (WONT).
5. Do not swap the upstream SDK for the go-datastar root module (WONT).
6. Update `AGENTS.md` "DataStar UI patterns" and "External libraries" after steps 1-2 (P3).

Re-review trigger: go-datastar reaches v1.0.0 or adds a way to clear the write deadline or an initial-snapshot hook in `broadcast.Broadcaster.ServeHTTP`; the consumer needs per-subscriber SSE content or reconnect replay; upstream `datastar-go` releases a breaking wire change; or `static` falls more than one upstream client release behind.
- The next go-sse tag that drops the exact `templ v0.3.1100` requirement re-opens the root-SDK swap question: master already requires `templ v0.3.1118`, while the consumer pins `templ v0.3.1100` (`go.mod:6`).
