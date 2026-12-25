# Library review: go-sse in emeet-pixyd

**Verdict: NOT ADOPTED, covered by `go-datastar/datastartest` (test-only).** The daemon's SSE fan-out is its own `Broadcaster` (`sse.go`) and the server-side SSE wire format is handled by the DataStar SDK; `go-sse` itself is not imported by any file of this module and `ssetest` (its test surface) is covered by the already-adopted `datastartest`.

emeet-pixyd carries a 70-line level-triggered notification hub (`sse.go`) plus the DataStar SDK (`datastar-go`, ADOPTED, see `docs/review/libs/go-datastar.md`) for the wire format. go-sse's runtime surface (wire writer, `Stream`, generic `Broadcaster`, `Last-Event-ID` replay) duplicates what the SDK plus the local hub already do, and its replay and filter features answer questions this daemon does not have. Its test harness (`ssetest`) is covered by `datastartest` (ADOPTED, test-only, `datastartest v0.7.0`), which itself depends on `ssetest`; the cross-library choice went to `datastartest`. For the one real gap in the daemon, an SSE heartbeat for proxies, the ROADMAP item is better resolved via `go-datastar/broadcast` (which wraps go-sse) than from go-sse directly, because mixing go-sse `Stream` writes with the SDK generator on one `ResponseWriter` is unsafe.

## Versions reviewed

| Item | Value |
| --- | --- |
| Review date | 2026-12-04 |
| Consumer commit | `fa6807a` (`github.com/LarsArtmann/emeet-pixyd`) |
| Consumer dependency on go-sse | transitive only, `// indirect` in `go.mod`: `github.com/larsartmann/go-sse v0.7.0`, `go-sse/sseparse v0.2.1`, `go-sse/ssetest v0.5.0` (all pulled in through `go-datastar/datastartest v0.7.0`) |
| Direct imports in this module | none (`grep -rn "larsartmann/go-sse" --include=*.go .` returns zero matches, no non-test and no test file) |
| Library HEAD | `d155665` 2026-11-28 (`v0.7.0-29-gd155665`) |
| Library latest tag | `v0.7.0` = `dc57a25`, 2026-11-04 |
| Sub-module `sseparse` | `sseparse/v0.2.1` = `f50aea0`, 2026-10-03 |
| Sub-module `ssetest` | `ssetest/v0.5.0` = `b7852a6`, 2026-10-11 (requires go-sse `v0.6.2`, one minor behind root) |
| Sibling (context only) | `go-datastar` HEAD `e445198` 2026-11-28; `broadcast/v0.7.0`, `datastartest/v0.7.0`; both depend on go-sse `v0.7.0` |

Note: the reviewed tag `v0.7.0` is 29 commits behind master; master differs in non-test Go files (15 files), so APIs cited below were checked against `v0.7.0` where it matters (`ssetest` `StreamReader` and `CollectN` are present at the tag).

## Library surface

| Module path | Latest tag | Purpose | Status in emeet-pixyd |
| --- | --- | --- | --- |
| `github.com/larsartmann/go-sse` | `v0.7.0` | SSE wire types (`Event`, `EventID`, `WriteEvent`), single connection (`Stream`, `Heartbeat`, `LastEventID`), generic `Broadcaster[T]` (`SubscribeFilter`, `Shutdown`, `Health`, `OnDrop`), `EventStore` + `Replay`/`ReplayFiltered`, `KeyedLines`/`JoinLines` helpers | NOT ADOPTED (not imported; redundant with the DataStar SDK and the in-repo `Broadcaster`) |
| `github.com/larsartmann/go-sse/sseparse` | `v0.2.1` | Zero-dependency WHATWG-conformant SSE parser (`ReadEvents`, `ReadNEvents`, `StreamReader.Next`, `Corpus`) | N/A (reached transitively through `ssetest`, via `datastartest`) |
| `github.com/larsartmann/go-sse/ssetest` | `v0.5.0` | Test harness: spins up a server for an `http.Handler`, returns typed events, assertions; re-exports `sseparse` | NOT ADOPTED, covered by `go-datastar/datastartest` (test-only; `datastartest` is adopted and wraps this) |

Evaluation note on protocol facts (not usage): go-sse's SSE framing, `Stream` write path, `Last-Event-ID` replay and `EventStore` were evaluated against the daemon's needs and rejected: the stream is level-triggered (full-panel snapshot on every (re)connect), so there is nothing to replay, and the wire format is owned by the DataStar SDK.

Dependencies a root adoption would add: `go-sse` `v0.7.0` requires `a-h/templ v0.3.1100`, the same version the daemon pins (`go.mod:6`), so no templ bump at the tagged release (master HEAD already requires `v0.3.1118`; a re-review after the next go-sse tag must re-check this). `ssetest` adds `go-sse v0.6.2` + `sseparse` + `go-branded-id` as test-only modules; `go-error-family v0.12.0` is already required. Since neither is adopted directly, no `vendorHash` change is needed beyond what `datastartest` already carries.

## Current state in emeet-pixyd (no go-sse usage)

go-sse is not used anywhere in this module. `grep -rn "larsartmann/go-sse" --include=*.go .` returns no matches: no non-test file and no test file imports any of `go-sse`, `go-sse/sseparse` or `go-sse/ssetest`. The only presence is as transitive `// indirect` requirements in `go.mod` (`go-sse v0.7.0`, `sseparse v0.2.1`, `ssetest v0.5.0`), pulled in through `go-datastar/datastartest v0.7.0`. What the daemon actually does:

- Fan-out hub: `/home/lars/projects/emeet-pixyd/sse.go:14-70` (the daemon's own `Broadcaster`, not go-sse's). It holds `map[chan struct{}]struct{}` under `sync.RWMutex`; `Subscribe` (`sse.go:27-35`) returns a `chan struct{}` with buffer 8 (`sse.go:9`); `Unsubscribe` (`sse.go:38-50`) is a linear scan that deletes and closes the channel; `Broadcast` (`sse.go:54-70`) snapshots the map under RLock and does a non-blocking send with `select`/`default`. Payload is a valueless "kick", not an event.
- Producer: `Daemon.broadcastStateChanged` (`/home/lars/projects/emeet-pixyd/main.go:280-282`), called from 22 production sites (`device.go:58,68,355,474`; `ptz.go:218,251,339,369`; `commands.go:198,346,358,520,569,584,868`; `auto.go:63,94,111`; `main.go:377`; `update.go:329`; `circuitbreaker.go:43`). Wired at `main.go:93-95,122`.
- Consumer endpoint: `handleEvents` (`/home/lars/projects/emeet-pixyd/handlers.go:250-284`), route `GET /api/events` (`handlers.go:485`). The SSE wire format is the DataStar SDK (`datastar-go`, ADOPTED): it creates `datastar.NewSSE` (`handlers.go:260`), sends the full panel with `sse.PatchElementTempl(statusPanel(status))` (`handlers.go:262-266`), subscribes to the local hub (`handlers.go:268-269`), and on every kick re-renders and sends the full panel (`handlers.go:271-284`). Exit is on `sse.Context().Done()` or channel close or a write error.
- Action handlers reuse the SDK generator for one-shot responses: `patchPanel` (`handlers.go:289-296`), `sendToastScript` via `ExecuteScript` (`handlers.go:299-313`), `MarshalAndPatchSignals` for PTZ (`handlers.go:424`), `ReadSignals` (`handlers.go:400,557`).
- Client: `data-init="@get('/api/events', {openWhenHidden: true})"` on `<body>` (`/home/lars/projects/emeet-pixyd/templates.templ:90`); connection indicator and offline banner live outside `#status-panel` (`templates.templ:98,106,152`). Client-side reconnect backoff is in `static/app.js:238-259`.
- Tests: `/home/lars/projects/emeet-pixyd/sse_test.go` (498 lines) hand-rolls `bufio` line reads (`readSSELine` at `sse_test.go:19-28`, `openSSEStream` at `sse_test.go:33-49`); assertions are `strings.Contains` on raw lines (`sse_test.go:63-88`); interleaved broadcast tests rely on fixed sleeps of 100 ms and 250 ms (`sse_test.go:159,211,215`); hub unit tests at `sse_test.go:248-305`; `BenchmarkBroadcasterBroadcast` at `sse_test.go:311-330`. The DataStar-aware typed assertions come from `datastartest` (the adopted test dependency), not from `ssetest` directly.
- Documented stance: `AGENTS.md:48` ("wire format handled by the DataStar SDK"), `AGENTS.md:88` (Broadcaster has its own lock, non-blocking sends), `AGENTS.md:127,137,139` (DataStar patterns). `FEATURES.md:69` lists SSE live updates as fully functional. `ROADMAP.md:67` lists "SSE heartbeat (prevent proxy idle kills) + `LastEventID` replay after reconnect" as a lower-priority enhancement.

## Gaps and opportunities

### 1. Replace the local `Broadcaster` with `sse.Broadcaster[T]`: NOT ADOPTED (WONT)

- What go-sse offers over the local hub (`go-sse/fanout.go`, `go-sse/fanout_lifecycle.go` at `v0.7.0`): generic payload, `SubscribeFilter`, `WithBufferSize`, `WithOnDrop`, `SubscriberCount`, `Health`, `OnSubscribe`/`OnUnsubscribe`, `Shutdown(ctx)` drain, O(1) `Unsubscribe` by channel pointer.
- Why not: the daemon broadcasts a coalescible "refresh" token, so the documented drop-on-full policy of both hubs is harmless by design (a dropped kick is covered by the next kick or by the full snapshot sent on reconnect). `SubscribeFilter` needs a payload to filter on; there is none. `Replay` needs ordered, ID-stamped events; kicks are not events. `Shutdown` drain of `struct{}` tokens has no value. O(n) `Unsubscribe` (`sse.go:42-48`) is irrelevant at n equal to a handful of browser tabs. The swap would add a dependency for zero behavior change.
- Effort: S. Risk: low. Priority: WONT.

### 2. `Last-Event-ID` replay (`EventStore`, `Replay`, `ReplayFiltered`): NOT ADOPTED (WONT)

- Why not (evaluation note, not usage): the stream is level-triggered. Every (re)connection receives the full current panel (`handlers.go:262-266`), so a reconnecting client cannot miss state; there is nothing to replay. An event log would also need a store with retention and ID assignment, which the daemon has no use for beyond this. The ROADMAP item (`ROADMAP.md:67`) should be narrowed to heartbeat only.
- Effort: M if done. Risk: medium (new state, new failure path). Priority: WONT.

### 3. SSE heartbeat (`Stream.Heartbeat(ctx, interval)`): NOT ADOPTED from go-sse directly (P2 ROADMAP item)

- What (evaluation note): the daemon has no keep-alive frame on `/api/events`. Idle connections can be reaped by reverse proxies; the SDK (`datastar-go v1.2.2` `datastar/sse.go`) provides no heartbeat. The SDK generator has its own `sync.Mutex` (`sse.go:20` in the module cache copy) and go-sse `Stream` has a separate mutex (`stream.go:111-116`, `stream.go:246-277`), so running go-sse `Heartbeat` alongside `datastar.NewSSE` on the same `ResponseWriter` would be an unsynchronized double writer.
- Options: (a) migrate `handleEvents` writes to go-sse `Stream.SendLines("datastar-patch-elements", ...)`, which re-implements what `PatchElementTempl` does and forks the wire format away from the SDK used by the seven other handlers; (b) take `go-datastar/broadcast` (`WithHeartbeatInterval`, `WithHeartbeatDisabled`, `NewBroadcasterFromHub`), which is the designed composition of go-sse transport plus DataStar patch vocabulary, but requires adopting go-datastar as a second DataStar implementation next to `starfederation/datastar-go`; (c) a local ticker in `handleEvents` that writes `: heartbeat\n\n` through the SDK generator. Nothing in the SDK exposes a comment-frame write, so (c) would need direct access to the `ResponseWriter`, same double-writer problem.
- Recommendation: keep as a P2 ROADMAP item and resolve it together with any future migration to `go-datastar` (option b). Do not adopt go-sse alone for this. Effort: M. Risk: medium (wire-format regression on the one persistent stream).

### 4. `ssetest` for the daemon's SSE tests: NOT ADOPTED, covered by `go-datastar/datastartest`

- What `ssetest` offers (evaluation note): `CollectN(tb, handler, n)`, `CollectWithTimeout`, `NewStreamReader(r).Next()` / `MustReadNextEvent`, `RequireEventType`, `RequireDataContains`, `FindByType`, `FilterByType` (all present at `ssetest/v0.5.0`: `ssetest/collect.go:25-129`, `ssetest/compat.go:35-91`).
- Why not: `datastartest` (ADOPTED, test-only, `v0.7.0`) already provides the DataStar-aware equivalents (`RequireElements`, `RequireSignals`, `RequireScript`) and itself depends on `ssetest`, so adding `ssetest` directly would add nothing not already in the module graph. The cross-library choice was decided in the index report: pick ONE of the two, not both; the pick is `datastartest`. `sse_test.go` keeps its hand-rolled line reads (`sse_test.go:19-28`), which is accepted debt, not a go-sse adoption path.
- Effort: S if ever revisited. Risk: low (test-only). Priority: WONT (covered).

### 5. `sseparse` directly: N/A

- Everything it exports is re-exported by `ssetest`; the daemon has no non-HTTP SSE input to parse. It is reached transitively through `ssetest` via `datastartest`.

### 6. `Shutdown(ctx)` and `Health()` for daemon shutdown and metrics: NOT ADOPTED (WONT)

- The hub carries no buffered state, so draining is meaningless. Subscriber count as a metric would require a payload-free hub anyway; if wanted, a one-line `len(b.subscribers)` accessor on the local hub is cheaper than the dependency.

## Recommendation

1. Do not add `github.com/larsartmann/go-sse` (or any of its sub-modules) as a direct dependency. Keep `sse.go` and the DataStar SDK generator as they are. The `// indirect` entries in `go.mod` (`go-sse v0.7.0`, `sseparse v0.2.1`, `ssetest v0.5.0`) stay as they are; they come with `datastartest`.
2. SSE test assertions stay on `datastartest` (already adopted, test-only). Do not add `ssetest` directly.
3. Keep the heartbeat item from `ROADMAP.md:67`, drop the `LastEventID` replay half of that line (level-triggered snapshots make it unnecessary), and scope heartbeat to whichever DataStar implementation the daemon uses when it is picked up (prefer `go-datastar/broadcast` over raw go-sse).

## Re-review trigger

Re-run this review if either becomes true: (a) the DataStar SDK is ever replaced or a second one (`go-datastar`) is adopted next to it (go-sse would then arrive through `broadcast` and this verdict must be re-evaluated), or (b) a second SSE surface needs replay (`Last-Event-ID` / `EventStore`) that the in-repo `Broadcaster` does not provide (today the stream is level-triggered, so `Replay` answers nothing). Also re-check the templ requirement on the next go-sse tag: master already requires `templ v0.3.1118`, while the consumer pins `templ v0.3.1100` (`go.mod:6`).
