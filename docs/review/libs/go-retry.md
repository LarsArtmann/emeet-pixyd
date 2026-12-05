# Library review: github.com/larsartmann/go-retry

Verdict: **DO NOT ADOPT**

`emeet-pixyd` has no bounded retry loop anywhere; every failure-recovery path is either a hardware-state machine (HID circuit breaker, privacy-trap re-assert), a fixed-cadence service loop (poll ticker, accept loop, update checker) or a single timed wait. The library would only replace hand-rolled backoff, and there is none to replace. Its default predicate retries `Transient` errors, which is exactly the class the daemon assigns to failed HID writes, so adopting it adds a silent auto-retry hazard on paths where blind retries are known to be harmful.

## Versions reviewed

| Item | Value |
| --- | --- |
| Review date | 2026-12-04 |
| Consumer commit | `fa6807a` (`/home/lars/projects/emeet-pixyd`) |
| Consumer dependency on `go-retry` | none (`go.mod` does not list it; `github.com/larsartmann/go-error-family v0.12.0` is present) |
| Library latest tag | `v0.9.0` (2026-10-27) |
| Library HEAD commit | `6aa255197f0f0152157aa188eee4207edd9c6d0d` (2026-11-29, "build: declare go 1.27 and move first-party dependencies to their go 1.27 tags") |
| Sub-module `tools` latest tag | none (no `tools/*` tags exist; module pins `actionlint` and `govulncheck` as Go tools) |

## Library surface

| Module path | Latest tag | Purpose | Consumer status |
| --- | --- | --- | --- |
| `github.com/larsartmann/go-retry` | v0.9.0 | Count-based retry loop with capped exponential backoff plus additive jitter, pluggable `IsRetryable`, `DelayFunc`, `OnRetry`/`OnExhausted` hooks, context cancel/deadline sentinels, built on `go-error-family`. Exports: `Do`, `DoWithValue[T]`, `AttemptFunc`, `ResultFunc[T]`, `Config`, `DefaultConfig`, `FromPolicy`, `Backoff`, `ComputeDelay`, `Option`, `WithIsRetryable`, `WithDelayFunc`, `WithOnRetry`, `WithExhausted`, `WithJitter`, `WithRandomSource`, `JitterAdditive`, `JitterNone`, `ErrExhausted`, `ErrCanceled`, `ErrDeadlineExceeded` (verified in `go-retry/retry.go`, `config.go`, `go-retry/options.go`). | Not used. DO NOT ADOPT. |
| `github.com/larsartmann/go-retry/tools` | none | Dev-tooling module (actionlint, govulncheck) for the library's own CI. No importable package. | Not applicable. |

Explicit non-features (FEATURES.md "WORTH_CONSIDERING", `go-retry/doc.go`): no circuit breaker, no bulkhead, no deadline-aware attempt budget (budget is `MaxAttempts` only), no perpetual/scheduled loop.

## Current usage in emeet-pixyd

No import of the library. Retry-like mechanisms that exist today, all hand-rolled and all with deliberate non-retry semantics:

| Site | Mechanism | Retry semantics |
| --- | --- | --- |
| `/home/lars/projects/emeet-pixyd/main.go:342` | Polling ticker, `d.config.PollInterval` (2s) drives `autoManage` and re-probing | Periodic re-evaluation, not a retry of a failed call |
| `/home/lars/projects/emeet-pixyd/circuitbreaker.go:27-46`, `/home/lars/projects/emeet-pixyd/main.go:100` | HID circuit breaker: first failure re-probes, threshold 3 trips `ErrPIXYNotConnected` | Immediate re-probe once, then no further HID sends until reset. Deliberately NOT a backoff retry |
| `/home/lars/projects/emeet-pixyd/device.go:36-60` | Config send, 200 ms sleep (`hidCommandSleepMs`, `hid.go:64`), commit send; config failure re-probes, commit failure only counts toward breaker | Single attempt each. No retry by design (comment at `device.go:49-51`) |
| `/home/lars/projects/emeet-pixyd/privacy_trap.go:68,100-112` | Deferred mode re-assert (3s timer, idle bounce: idle write, 200 ms, tracking write) | One stateful re-assert, gated by belief and trap window. Not a generic retry |
| `/home/lars/projects/emeet-pixyd/ptz.go:224-240` | `schedulePTZReadback`, single 500 ms timer then v4l2 readback | Single delayed read, no repeat on failure |
| `/home/lars/projects/emeet-pixyd/hid.go:205-225,325-345` | `hidResponseTimeout` per read; `queryHIDState` wraps `errNoHIDResponse`, `errUnrecognizedHIDResponse` as `Transient` (`hid.go:18-20`) | One attempt. Transient classification serves error reporting, not retry |
| `/home/lars/projects/emeet-pixyd/socket.go:62-110` | `acceptUnixLoop`: fixed 100 ms `acceptRetryDelay`, forever, degraded mark after 10 consecutive failures | Infinite fixed-delay loop, not bounded backoff |
| `/home/lars/projects/emeet-pixyd/uevent.go:101-110` | Netlink read loop logs and continues on read error | Infinite, no delay |
| `/home/lars/projects/emeet-pixyd/update.go:104-140,358-381` | `fetchJSON` with 10 s HTTP timeout, errors `Transient`; `runUpdateChecker` waits 30 s then checks every 24 h | Zero in-call retries; a failed check is retried at the next daily tick |
| `/home/lars/projects/emeet-pixyd/stream.go:273-290` | MJPEG frame loop, exits on extract error | No retry |
| `/home/lars/projects/emeet-pixyd/ratelimit.go:9-45` | `warnLimiter`, one log per key per interval | Log throttling only |

## Gaps and opportunities

| # | What | Why it matters (or not) | Proposed change | Effort | Risk | Priority |
| --- | --- | --- | --- | --- | --- |
| 1 | Update check has no in-call retry (`update.go:109-141`) | A single transient failure at the 30 s startup tick (network not yet up after boot, GitHub rate limit) leaves no verdict for 24 h. This is the one read-only, side-effect-free network path where retry is safe. | Wrap `fetchJSON` in `retry.Do` with `MaxAttempts: 3`, `InitialDelay: 1s`, `MaxDelay: 5s`, `JitterNone`, default `IsRetryable` (errors are already `Transient`). | S | Low. Adds a dependency plus `vendorHash` churn in `flake.nix` and `package.nix`. A 3-attempt, sub-10-s retry does not help an hourly rate limit or a 60 s DHCP delay, so the benefit is small. | P3 |
| 2 | HID writes (config+commit, V2 SETs, tracking/privacy mode) | Harmful to retry. Writes near tilt-bottom are ACKed but dropped and poison the mode interface (AGENTS.md "Privacy trap"). A retry loop would see success and re-send, or see a `Transient` write error and amplify breaker strikes (3 sends per user command would trip the breaker at threshold 3 on one command). | None. Keep single-attempt plus circuit breaker. If the library is ever adopted, HID paths must use `WithIsRetryable(func(error) bool { return false })` or stay outside it entirely, because the default predicate retries the `Transient` errors `hid.go:18-20` and `commander.go:17` produce. | none | n/a | WONT |
| 3 | HID read-only GETs (`queryHIDState`, V2 battery/speed queries) | Wired-firmware V2 queries "answer unreliably" and time out (AGENTS.md Testing section, TODO #166). Retrying a GET is side-effect-free, but each attempt holds `hidMu` and blocks user commands behind `hidResponseTimeout`; battery is already TTL-cached with shorter failure TTL (`power.go:42-55`). | None from this library. If flakiness becomes a measured problem, a single immediate re-query inside `queryHIDState` is cheaper than a dependency. | S | Low | WONT |
| 4 | Socket accept loop (`socket.go:62-110`) | Infinite service loop with degraded-mark semantics; `retry.Do` is bounded and would exit. Not a fit. | None | none | n/a | WONT |
| 5 | v4l2 / `wpctl` subprocess readback (`ptz.go:231`, `commander.go` 5 s timeouts) | Single delayed read, failures degrade by omission. No evidence of flakiness that justifies retries; a repeated `wpctl set-source` is a state write and should not be blindly repeated. | None | none | n/a | WONT |
| 6 | Circuit breaker | Not provided by the library (explicit non-goal, `go-retry/doc.go` and FEATURES.md). | Keep `circuitbreaker.go` | none | n/a | N/A |
| 7 | Daily/periodic scheduling (`update.go:373-381`, `main.go:342`) | Not provided by the library (count-based only). | Keep ticker loops | none | n/a | N/A |
| 8 | Dependency cost | Library requires `go 1.27` at HEAD, matching the daemon. It would be the only import for one call site (#1), and every bump forces a `vendorHash` update in two Nix files. | Weigh only if #1 is done | n/a | n/a | n/a |

## Recommendation

1. Do not add `github.com/larsartmann/go-retry` to `emeet-pixyd` now.
2. Keep HID writes single-attempt behind the circuit breaker; never route `device.go` config+commit, `motor.go` SETs, or `privacy_trap.go` re-asserts through a generic retry.
3. Optional, P3: if user reports show a missing update verdict after boot, either add a second startup check (for example 5 minutes after the first, plain `time.After` in `runUpdateChecker`, no dependency) or adopt go-retry v0.9.0 for `fetchJSON` only, as described in #1. Prefer the dependency-free variant unless a second legitimate call site appears.
4. Record the decision in `ROADMAP.md` if the project keeps dependency decisions there (not done in this review; only this report was written).

Re-review trigger: a second bounded-retry call site appears (for example a network or D-Bus client with `Retry-After` support, where `WithDelayFunc` is a real win); TODO #166 decodes the V2 query surface and shows GET timeouts are transient enough to warrant re-query; the library ships a perpetual-loop or circuit-breaker primitive; or the library reaches v1.0.
