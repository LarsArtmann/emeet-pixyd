# Library review: go-idempotency

**Verdict: DO NOT ADOPT.** emeet-pixyd has no at-least-once delivery surface: every command is a level-set absolute write (track/privacy/gesture on-off, clamped absolute PTZ, named preset), the auto-manage loop is already edge-triggered with debounce, and neither the Unix socket (one command, one reply, no retry) nor the DataStar browser client carries a client-supplied command ID that a dedup store could key on. The library would add a `Store` backend obligation plus a mandatory-key contract (400 on missing header) while protecting zero real double-executions; the only non-idempotent operations (toggles, CLI `rel` PTZ moves) are made unsafe, not safe, by key-based dedup.

## Versions reviewed

| Item                          | Value                                                                  |
| ----------------------------- | ---------------------------------------------------------------------- |
| Review date                   | 2026-12-04                                                             |
| Consumer commit               | `fa6807a` (`/home/lars/projects/emeet-pixyd`)                          |
| Consumer dependency           | none (`go.mod` does not require `github.com/larsartmann/go-idempotency`) |
| Library HEAD                  | `23255ca6b9f5a8e554bd1d21c488e08a53476aee`, 2026-11-28 (6 commits past `v0.6.0`) |
| Library latest tag (root)     | `v0.6.0` = `73a89d8`, 2026-11-18                                      |
| `idemtest` latest tag         | `idemtest/v0.1.1` = `4692227`, 2026-11-18 (own `go.mod`, requires root `v0.6.0`) |
| `middleware`                  | subpackage of the root module (no separate tag)                        |
| `contract`                    | subpackage of the root module (no separate tag)                        |

Both sides require `go 1.27` and both already pin `github.com/larsartmann/go-error-family v0.12.0`, so adoption would be dependency-free in practice.

## Library surface

| Module path                              | Latest tag     | Purpose                                                                                                                     | Consumer status |
| ---------------------------------------- | -------------- | --------------------------------------------------------------------------------------------------------------------------- | --------------- |
| `github.com/larsartmann/go-idempotency`  | `v0.6.0`       | `Store` interface (`Seen`, `Record`, `CheckAndRecord`), `ErrDuplicate` (Conflict/409), `ErrInvalidTTL`, `Forever`; deprecated in-memory `MemoryStore` with `WithClock` | DO NOT ADOPT   |
| `.../go-idempotency/middleware`          | (root `v0.6.0`) | `NewCommand(store, ttl, execute)` at-most-once dispatch wrapper; `HTTP(store, ttl, next)` adapter honoring `Idempotency-Key` (400 missing key, 409 duplicate, 503 store failure, plain-text bodies) | DO NOT ADOPT   |
| `.../go-idempotency/contract`            | (root `v0.6.0`) | `RunTests` / `RunTestsStrict` conformance suite for a consumer-written `Store` backend                                      | N/A (only meaningful with a custom backend) |
| `.../go-idempotency/idemtest`            | `idemtest/v0.1.1` | Test kit: `NewStore`, `Fail`, `NewRecorder`, `NewExecutions`, `NewPinnedClock`, drills (`RequireExactlyOnce`, `RequireOneWinner`, `RequireFailClosed`, `RequireAllowsAfterExpiry`), HTTP drills | N/A (test-only, follows the root decision) |

The library ships no production backend by design (ADR-001/ADR-003): `MemoryStore` is deprecated for dev/test only, restart durability is "table stakes", and a consumer must implement `Store` itself.

## What the daemon does today that the library addresses

The library's problem is receiver-side duplicate processing of retried commands. Relevant consumer facts:

- **Single dispatch path**: socket and HTTP both funnel into `handleCommand` (`/home/lars/projects/emeet-pixyd/commands.go:59`). Mutating commands serialize under `hidMu` (`commands.go:77-80`); V4L2 move paths under `v4l2Mu` (`commands.go:85`).
- **Socket has no retry semantics**: one connection carries exactly one command and one reply (`/home/lars/projects/emeet-pixyd/socket.go:122-159`, `serveUnixConn`). The only "retry" in the file is the accept loop (`socket.go:65`), which is not command delivery.
- **HTTP actions are absolute level-sets**: 20 `POST` routes (`/home/lars/projects/emeet-pixyd/handlers.go:488-506`) call `handleCommand` and always answer 200 with a DataStar SSE patch, errors rendered as toast (`handlers.go:318-333`). `track`/`idle`/`privacy`/`gesture on|off`/`auto on|off` write an explicit target mode (`commands.go:261-282`), so re-sending is a no-op at the device.
- **HID config+commit is itself idempotent**: `setDeviceState` (`/home/lars/projects/emeet-pixyd/device.go:16`) writes absolute config bytes plus a commit report, then mutates state and saves `state.json`. A duplicate write re-sends the same bytes (cost: one 200 ms sleep and one hidraw round trip).
- **PTZ**: the web endpoint sends a clamped absolute value per axis (`/home/lars/projects/emeet-pixyd/handlers.go:393-409`). Relative moves exist only via the CLI `rel` prefix (`/home/lars/projects/emeet-pixyd/ptz.go:257-260`).
- **Preset save** captures the current hardware PTZ readback under a validated name (`/home/lars/projects/emeet-pixyd/commands.go:490-525`); a repeat overwrites the same key with the same or a newer reading.
- **Auto-manage is edge-triggered with debounce**: transitions fire only on `inUse && !inCall` / `!inUse && inCall` after `DebounceCount` ticks (`/home/lars/projects/emeet-pixyd/auto.go:132-170`), which is already the correct dedup for a polling loop.
- **No command identifier anywhere**: no `Idempotency-Key` header, no client command ID in the socket frame, no request-ID keyed store (`X-Request-ID` at `/home/lars/projects/emeet-pixyd/http.go:137` is logging only).

## Gaps and opportunities

| # | What                                                                 | Why it matters (or not)                                                                                                                                                                                                                                      | Proposed change                                                                                                                                 | Effort | Risk                                                                                      | Priority |
| - | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ | ------ | ----------------------------------------------------------------------------------------- | -------- |
| 1 | `middleware.HTTP` in front of the `POST /api/*` actions              | Not a gap. The adapter requires an `Idempotency-Key` header and returns 400 without it (`/home/lars/projects/go-idempotency/middleware/http.go:33-36`); the DataStar UI sends none, and the adapter replies with `http.Error` plain text 409/400/503, bypassing the SSE-patch-plus-toast contract (`handlers.go:318-333`). It would also reject a legitimate second click (privacy, then track, then privacy) unless the client minted a fresh key per click, at which point it deduplicates nothing. | None.                                                                                                                                                 | -      | Would break every UI action and the waybar/Quickshell contract if misapplied.             | WONT     |
| 2 | `middleware.NewCommand` around socket command dispatch              | Not a gap. `serveUnixConn` reads one command per connection and closes; the CLI prints the reply and exits. There is no at-least-once producer, so there is nothing to collapse. The protocol has no key field to carry a command ID.                         | None.                                                                                                                                                 | -      | Protocol change to the socket frame for no caller.                                         | WONT     |
| 3 | Dedup of the toggle commands (`toggle-privacy`, `toggle-gesture`, `toggle-auto`, bare `audio`) | These are the only non-idempotent commands (`commands.go:249-259`, `commands.go:306-314`, `commands.go:287`). Dedup does not make a toggle safe: a lost reply followed by a user-initiated second toggle is a distinct intent with a fresh key, so the library would pass it through and invert the state anyway. The correct fix, if ever wanted, is transport-level (client sends the absolute target, which the UI already does for track/idle/privacy). | None from this library. If double-toggles are ever reported, route the UI to the absolute `track`/`privacy` actions instead of `toggle-privacy`. | S      | None.                                                                                     | WONT     |
| 4 | Duplicate HID config+commit writes after a lost HTTP response        | Not a correctness gap: `setDeviceState` writes absolute bytes (`device.go:16-70`); a replay re-applies the same mode. Cost of a replay is one 200 ms sleep. Dedup would add a 409 path and a store dependency to save 200 ms on a rare event.                       | None.                                                                                                                                                 | -      | -                                                                                         | WONT     |
| 5 | Debounce / transition dedup in `autoManage`                          | Already solved by the edge-trigger plus `DebounceCount` counters (`auto.go:132-170`). `idemtest` drills target command dispatch, not polling transitions; a TTL claim store would be a worse fit (it would suppress legitimate re-transitions inside the TTL). | None.                                                                                                                                                 | -      | -                                                                                         | WONT     |
| 6 | No production `Store` backend available from the library             | Blocking for any adoption. `MemoryStore` is deprecated and loses claims on restart; the library's position is that restart durability is table stakes. emeet-pixyd persists only `state.json` under `/run` (`state.go:126-157`), so a consumer would have to write and maintain a file-backed `Store` plus run `contract.RunTests` on it, for the zero benefits above. | None.                                                                                                                                                 | M      | New persistence surface, new crash-consistency cases.                                     | WONT     |
| 7 | `idemtest` as a general test utility                                | Its entire API is scoped to `idempotency.Store` and `middleware` (`idemtest/drill.go`, `idemtest/http.go` assert 409/400/503). Nothing in emeet-pixyd's test suite is an `idempotency.Store`, so there is nothing to plug in.                                | None.                                                                                                                                                 | -      | -                                                                                         | WONT     |

No gap in the consumer is addressable by anything the library provides at `v0.6.0`.

## Recommendation

No action.

1. Keep `go-idempotency` out of `go.mod`; record it under "Rejected" in `AGENTS.md` with the one-line reason: commands are absolute level-sets, transports are not at-least-once, and the library ships no durable backend.
2. If double-toggle reports ever surface, prefer routing the web UI to the absolute `track`/`privacy` actions over `toggle-privacy` (`handlers.go:491`) rather than adding dedup.
3. Re-review only on a trigger that changes the delivery model: a client that retries commands automatically (background socket sender, queued remote-control bridge), a queue or event ingestion surface, or a relative/step command exposed over a retrying transport. A new library tag alone is not a trigger.
