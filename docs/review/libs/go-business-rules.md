# Library review: go-business-rules

**Verdict: DO NOT ADOPT.** emeet-pixyd does not depend on `github.com/LarsArtmann/go-business-rules/v2` and has no rule set that benefits from severity-graded, listener-observed validation runs. The daemon's rule-like logic is split between typed Go value validation (fail-fast with typed sentinel errors) and stateful hardware timing (debounce counters, circuit breaker, privacy trap), and neither half is something the library models. Adopting would add a dependency, a second error style beside `go-error-family`, and a possible `GOEXPERIMENT=jsonv2` build constraint for no functional gain.

## Versions reviewed

| Item                      | Value                                                                |
| ------------------------- | -------------------------------------------------------------------- |
| Review date               | 2026-12-04                                                           |
| Consumer commit           | `fa6807a` (emeet-pixyd)                                              |
| Consumer dependency       | none (`go.mod` has no `go-business-rules` entry, direct or indirect) |
| Library latest tag        | `v2.2.1` (2026-11-04)                                                |
| Library HEAD              | `75a1a8c` (2026-11-23), 7 commits past `v2.2.1`                      |
| `adapters/cqrslite` tag   | none (untagged sub-module, local `replace` to root)                  |
| `listeners/otel` tag      | none (untagged sub-module, local `replace` to root)                  |
| `examples/sse` tag        | none (untagged example sub-module)                                   |

Source read: `README.md`, `FEATURES.md`, `CHANGELOG.md` (Unreleased + 2.2.0), `TODO_LIST.md`, `ROADMAP.md`, `go-business-rules/doc.go`, `go-business-rules/rule.go`, `go-business-rules/validator.go`, `adapters/cqrslite/adapter.go`, `listeners/otel/adapter.go`, all four `go.mod` files. `go doc` was not run; the API below is taken from source.

## Library surface

| Module path                                                  | Latest tag | Purpose                                                                                                                        | Consumer status |
| ------------------------------------------------------------ | ---------- | ------------------------------------------------------------------------------------------------------------------------------ | --------------- |
| `github.com/LarsArtmann/go-business-rules/v2` (root)         | v2.2.1     | Severity-aware validation: `Rule`, ~35 builders (`InRange`, `NotEmpty`, `OneOf[T]`, `When`, `Custom`), `ValidatorBuilder.Build/Stream` | DO NOT ADOPT    |
| `github.com/LarsArtmann/go-business-rules/adapters/cqrslite` | none       | Publishes `RuleEvaluated` / `ValidationCompleted` as go-cqrs-lite domain events (`NewBusListener`)                             | N/A             |
| `github.com/LarsArtmann/go-business-rules/listeners/otel`    | none       | `New(opts...) (Listener, error)`: rule failures and run duration as OTel spans and metrics                                    | N/A             |
| `github.com/LarsArtmann/go-business-rules/examples/sse`      | none       | Demo: validation events streamed to a Datastar UI over SSE                                                                      | N/A             |

Facts that shape the decision:

- The library is a validator, not a rules engine. Despite the name there is no CQRS or event sourcing in the root module; `adapters/cqrslite` only forwards validation events to a separate event bus.
- Root has one runtime dependency (`go-finding v1.15.1`, for the `Severity` alias). `adapters/cqrslite` pulls in go-cqrs-lite plus about 30 indirect modules.
- `errors.go` and `go-business-rules/validation_result.go` import `encoding/json/v2`; the README still states `GOEXPERIMENT=jsonv2` is required. emeet-pixyd dropped that flag from its flake and docs (`/home/lars/projects/emeet-pixyd/CHANGELOG.md:176`) and imports `encoding/json/v2` natively on Go 1.27 (`state.go:6`, `http.go:7`), so the experiment is not a build blocker; the DO NOT ADOPT verdict rests on fit alone.
- `go-business-rules/doc.go:135` reports `Version = "2.2.0"` while the tag is `v2.2.1` (cosmetic drift).
- Untagged sub-modules cannot be consumed by version through the module proxy without a pseudo-version.
- ROADMAP lists as not implemented: async rules, validation groups, `Priority()`, short-circuit on `Critical`.

## Current usage in emeet-pixyd

All paths are under `/home/lars/projects/emeet-pixyd/`.

| Rule area | Where it lives | Shape |
| --- | --- | --- |
| Auto-manage mode capabilities | `internal/pixy/pixy.go:225-254` (`IsOff`, `ActivatesTracking`, `ActivatesAudio`, `ActivatesPrivacy`, `SwitchesSource`) | Pure boolean methods on a branded enum |
| Auto-manage transitions | `auto.go:160-170` (`inUse && !inCall && debounceInUse >= debounceCount`), effects in `auto.go:11-80` | Stateful transitions with side effects (HID writes, notify, PipeWire) |
| Debounce | `auto.go:131-146` | Two saturating counters under `d.mu`, threshold `Config.DebounceCount` |
| Camera intent vs connectivity | `internal/pixy/pixy.go:135` (`DisplayCameraState`), `probe.go` (`applyProbeResultLocked` never touches intent) | Typed state, no validation |
| Privacy trap | `privacy_trap.go:22,33,42,49,60`; armed at `ptz.go:193,248`; consumed at `device.go:83-84` | Time-window state (`trapArmedUntil`), deferred goroutine re-assert |
| HID circuit breaker | `main.go:100` (`hidCircuitBreakerThreshold = 3`), `circuitbreaker.go:22,33,39` | Mutable counter with metrics and re-probe side effects |
| PTZ range clamping | `internal/pixy/pixy.go:434` (`PTZValues.Clamp`), `:491` (`Range.Clamp`), call sites `commands.go:505,567`, `ptz.go:241` | Clamps silently; out-of-range is not an error |
| PTZ value parsing | `ptz.go:259` (`parsePTZValue`), speed bound `ptz.go:300,327` | Returns `go-error-family` wrapped errors |
| Preset name validation | `internal/pixy/pixy.go:533-560` (`ValidatePresetName`), `:598` (`PresetMap.Set`); call sites `commands.go:491,601`, `handlers.go:437,462` | Sequential checks, typed sentinel `ErrInvalidPresetName` with op codes |
| Config validation | `internal/pixy/config.go:203-232` (`Config.Validate`), called at `main.go:113` | Sequential checks, first error returned, typed sentinels |
| State and enum validity | `internal/pixy/pixy.go:82,113,159,215,337,397` | Boolean `Valid()` methods |

Every failure the daemon reports to users or CLI exits with goes through `go-error-family` (`errorfamily.Wrap`, `Wrapf`, `Compose`, `errorfamily.ExitCode`). Tests for these rules are table-driven unit tests plus hardware integration tests (`integration_privacy_hardware_test.go`).

## Gaps and opportunities

| # | What | Why it matters, or why not | Proposed change | Effort | Risk | Priority |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Replace `Config.Validate` with a `ValidatorBuilder` | Against. The library's core value is severities (info/warning/error/critical) and listeners. Startup config is binary: one invalid field and the daemon must not start. The existing sentinels carry `go-error-family` codes used for exit codes; `ViolationError` does not. | None | S | Breaks error-family exit codes unless re-wrapped | WONT |
| 2 | Replace `ValidatePresetName` with `NotBlank` + `MaxLength` + `MatchesFunc` | Against. The current function returns distinct op codes (`preset.name_empty`, `preset.name_too_long`, `preset.name_char`) that tests and the CLI assert on. A rule set would produce generic violations needing re-mapping; `MaxLength` counts bytes or runes depending on builder, requiring verification. | None | S | Loses typed sentinel `ErrInvalidPresetName` | WONT |
| 3 | Use `InRange` for PTZ and speed bounds | Against. PTZ values are clamped, not rejected (`commands.go:505`), so there is no failure to report. The one hard bound (`speed < 0 \|\| speed > maxMotorSpeedSanity`, `ptz.go:327`) is a two-comparison inline check. | None | S | None gained | WONT |
| 4 | Model auto-manage decisions as `When` / `All` rules | Against. `auto.go:160-170` are guarded actions with side effects, not predicates. `When(name, condition bool, rule Rule)` only gates a check; it cannot express "perform HID write then notify then persist". Rules return `error`, and a successful transition has no error to return. | None | M | Loses readability of two boolean guards | WONT |
| 5 | Model debounce, circuit breaker, privacy trap as rules or `Stream` | Against. These are stateful timing policies (counters, deadlines, deferred goroutines). `Rule.Check()` is a stateless `func() error`; `Stream` is for concurrent I/O-bound checks, not scheduled hardware writes. `builders_time.go` compares a `time.Time` to a clock, which is not a debounce or arming window. | None | L | Would obscure lock discipline (`d.mu`, `d.hidMu`) | WONT |
| 6 | `listeners/otel` for rule metrics | Against. It instruments validation runs that the daemon would not have. The daemon already emits its own OTel gauges (`auto.go:185`, breaker gauge in `circuitbreaker.go:33`). Untagged module. | None | S | Extra dependency for zero signals | WONT |
| 7 | `adapters/cqrslite` to publish validation events | Against. The daemon has no event bus, no projections, no read models. Would add go-cqrs-lite and ~30 indirect modules to a single-binary daemon. | None | L | Large dependency and `vendorHash` churn | WONT |
| 8 | Aggregate all config errors instead of first-error | Mild genuine improvement, independent of the library. `config.go:203-232` stops at the first bad field; a user with two mistakes fixes them one restart at a time. `errorfamily.Compose` (already used in `auto.go:64`) can do this without any new dependency. | Collect each failure into `[]error`, return `errorfamily.Compose(errs...)`; keep the sentinels | S | Low; exit code of the composed error needs a test | P3 |
| 9 | Document the decision | The repo already records a precedent of declining a library feature as less expressive than local code (`ROADMAP.md:136`, circuit breaker vs `IsRetryable()`). | Add one line to `ROADMAP.md` or `docs/DOMAIN_LANGUAGE.md` noting that severity-graded validation was evaluated and rejected on 2026-12-04 | S | None | P3 |

Overall fit assessment: the library targets request-style validation where many independent checks run over one input and callers want to distinguish blocking from advisory findings. emeet-pixyd has about 25 validation checks in total, every one of them blocking, all returning typed errors, and the interesting "rules" are state machines with hardware timing that a validation library cannot represent. Plain typed Go is superior here: branded enums (`AutoMode`, `CameraState`, `Axis`) make invalid states hard to construct, and the compiler enforces what a rule list would defer to runtime.

## Recommendation

1. Do not add `github.com/LarsArtmann/go-business-rules/v2` or any sub-module to emeet-pixyd.
2. Optionally (P3, independent of the library): make `Config.Validate` report all invalid fields at once using `errorfamily.Compose` (`internal/pixy/config.go:203`).
3. Optionally (P3): record this decision in `ROADMAP.md` next to the existing circuit-breaker won't-do.

No other action.

Re-review trigger: the daemon gains a user-facing configuration surface with advisory findings (for example a web settings form that should warn without blocking), a configurable rule set that end users edit at runtime, or more than a handful of new independent validation checks. Also re-review if the library tags its sub-modules, drops `encoding/json/v2`, or ships the ROADMAP items async rules or validation groups in a form that models stateful timing.
