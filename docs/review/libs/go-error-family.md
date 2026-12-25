# Library utilization review: go-error-family

Usage sections re-verified 2026-12-25.

Verdict: **USED, EXPAND**. Construction and boundary mapping are at ceiling: every error in the
repo is built through the library (39 sentinels, 131 wraps, 9 `Compose`), stdlib defaults are
registered, and `ExitCode`/`HTTPStatus`/`LogError` drive all three daemon exit paths and the HTTP
error paths. What is left on the table is the enrichment layer (error context, `errorfamilytest`,
`WrapOnce`, templates) and a small amount of structured diagnostics for hidraw/state-dir failures.
The four other sub-modules (`bridge`, `diagnose/git`, `diagnose/postgres`, `agent`) do not apply.

## Versions reviewed

Review date: 2026-12-04. Consumer commit: `fa6807a`.

| Item | Version | Commit | Date |
| --- | --- | --- | --- |
| Consumer `go.mod` requirement | `github.com/larsartmann/go-error-family v0.12.0` | - | - |
| Library root, latest tag | `v0.12.0` | `a5ce32c` | 2026-10-14 |
| Library `HEAD` (master, untagged; no public Go API change since v0.12.0) | - | `1600c18` | 2026-11-24 |
| Sub-module `agent` | `agent/v0.2.5` | - | - |
| Sub-module `bridge` | `bridge/v0.3.4` | - | - |
| Sub-module `diagnose` | `diagnose/v0.2.6` | - | - |
| Sub-module `diagnose/git` | `diagnose/git/v0.5.4` | - | - |
| Sub-module `diagnose/postgres` | `diagnose/postgres/v0.5.4` | - | - |
| Sub-module `examples` | `examples/v0.3.2` | - | - |

The consumer is on the latest root tag. No bump is available.

## Library surface

| Module path | Latest tag | Purpose | Consumer status |
| --- | --- | --- | --- |
| `github.com/larsartmann/go-error-family` | v0.12.0 | Families, constructors, `Classify`/`ExitCode`/`HTTPStatus`, `HandleError`, templates, `LogError`, `HTTPHandler`, `WrapOnce`, `Registry` | USED (partially: enrichment and template APIs unused) |
| `.../errorfamilytest` (sub-package of root, same version) | v0.12.0 | `AssertFamily`, `AssertCode`, `AssertRetryable`, `AssertContext`, `AssertContextMissing`, `AssertExitCode`, `AssertHTTPStatus` | NOT USED |
| `.../diagnose` | v0.2.6 | `Runner`, `RuleSpec`, `FilesystemRule`, `NetworkRule`, structured `Fix{Summary, Command}` | NOT USED |
| `.../diagnose/git` | v0.5.4 | `GitRule` for repo/merge/remote errors | N/A (no git in the daemon) |
| `.../diagnose/postgres` | v0.5.4 | `PostgresRule` (`pg_isready`, TCP) | N/A (no database) |
| `.../agent` | v0.2.5 | `DebugAgent` root-cause analysis protocol, experimental | NOT USED, DO NOT ADOPT |
| `.../bridge` | v0.3.4 | Integration with `samber/oops` (`Wrap`, `AutoWrap`, `InferFamily`) | N/A (oops is not a dependency) |
| `.../examples` | v0.3.2 | Runnable demos (`cmd/cli`, `cmd/http`, `cmd/custom_rule`, `cmd/bridge`, `checkout`) | N/A (documentation only) |

## Current usage in emeet-pixyd

All paths are relative to `/home/lars/projects/emeet-pixyd`. Counts are `grep` hit counts over non-website Go files, including tests.

- Registry: `errorfamily.go:23` calls `errorfamily.RegisterStdlibDefaults(errorfamily.DefaultRegistry)` under a `sync.Once`. AGENTS.md (Error handling bullet, line 83) forbids registry entries for project sentinels and forbids bare `errors.New`/`fmt.Errorf`/`errors.Join` in production code.
- Sentinels: `errorfamily.NewRejection` x15, `NewTransient` x13, `NewInfrastructure` x11. Examples: `errors.go:74-82`, `stream.go:27-43`, `hid.go:18-20`, `update.go:128,158`, `internal/pixy/pixy.go:47-61`, `internal/pixy/config.go:184-199`, `internal/pixy/v2head.go:47-56`. Unused families: Conflict, Corruption, Orchestration (0 hits each).
- Wraps: `errorfamily.Wrap` x88, `Wrapf` x24, `WrapInfrastructuref` x10, `WrapTransientf` x9. `Wrap`+`Classify` dominates (`hid.go:127-196`, `state.go:114-151`, `stream.go:326-420`, `ptz.go:85-278`, `device.go:39-60`). 21 functions carry a `//nolint:erraudit` directive because the family is inherited (`hid.go:113`, `motor.go:174`, `uevent.go:134`, and others).
- Inherited-family helper: `internal/pixy/wrap.go:20,29` (`pixy.Wrap`/`pixy.Wrapf`).
- Joins: `errorfamily.Compose` at `auto.go:60`, `hid.go:169`, `internal/pixy/ipc.go:37` and 6 more sites.
- Exit boundary: `main.go:503-504` (`NewDaemon` failure) and `main.go:508-509` (`Run` failure) call `errorfamily.LogError` then `os.Exit(errorfamily.ExitCode(err))`. The CLI path at `main.go:402-409` uses `ExitCode` but prints `"Error: %v\nIs emeet-pixyd running?\n"` by hand.
- HTTP boundary: `errorfamily.HTTPStatus(err)` x19, for example `handlers.go:438,464` (`http.Error(w, err.Error(), HTTPStatus(err))`) and `stream.go:54-247`. Input validation at `handlers.go:385,401,508,558` uses literal `http.StatusBadRequest` strings.
- `Code(err)`: `errorfamily_test.go:181,255` only. `IsRetryable`: `errorfamily_test.go:86` only. No production use.
- Tests: 34 assertions on `Classify`/`HTTPStatus`/`ExitCode` in `errorfamily_test.go`, all hand-written `if got != want { t.Errorf }` (`errorfamily_test.go:28-38,178-192`). Zero uses of `errorfamilytest`, zero of `ErrorFamily()`/`ErrorContext()`.
- Zero hits in the whole repo: `WithContext*`, `WithContextAny`, `WithCause`, `WithExitCode`, `WithHTTPStatus`, `WrapOnce`, `HandleError*`, `HTTPHandler`, `RegisterTemplate`/`TemplateForCode`, `Family.RetryPolicy`, `IsRetryable` (production), `NewRegistry`/`Registry.Clone`, `RegisterClassifier`.

## Gaps and opportunities

Paths below are relative to the repo root unless absolute.

### 1. Error context is never attached (P2, effort M, risk low)

- What: no error carries `ErrorContext()`. Device paths, command heads and axes are folded into the message with `%s`/`%x` (`hid.go:127,139,163,186`, `identity.go:70,80,96`, `motor.go:120`).
- Why it matters: `LogError` (`/home/lars/projects/go-error-family/log.go:45-71`) emits `family`, `code`, `retryable`, `exit_code` and every context key as a structured `context.*` attribute. Today the daemon exit log gets four attributes and a blob message. Context also powers `diagnose` rules and `AssertContext`.
- Proposed change: at the 6-8 highest-value wrap sites (hidraw path, command head, axis, socket path) attach `.WithContext("path", h.path)` / `.WithContextf("axis", ...)` via `errors.AsType[*errorfamily.Error]` or by switching those sites to `Wrap*` constructors, which return `*Error`. The existing `slog` call sites that log `err` with extra keys can then drop the duplicated keys.
- Why only P2: the message already contains the values, so nothing is lost today; this is structured-log quality, not a defect. Do it incrementally when touching a file, not as a sweep.

### 2. Hand-rolled test assertions instead of `errorfamilytest` (P2, effort S, risk none)

- What: `errorfamily_test.go` re-implements `AssertFamily`, `AssertHTTPStatus`, `AssertExitCode` inline 34 times.
- Why it matters: the sub-package ships in the same module at v0.12.0 (no new dependency) and gives failure messages for free; it also removes the temptation to assert on the `[family:code]` string prefix.
- Proposed change: replace the inline `t.Errorf` blocks in `errorfamily_test.go`, `failfast_test.go:38` and the family assertions in `update_test.go`/`subprocess_timeout_test.go` with `errorfamilytest.AssertFamily/AssertCode/AssertHTTPStatus/AssertExitCode/AssertRetryable`.
- Note: `errorfamilytest` is a normal package (imports `testing`), so it must stay out of non-test files. The repo rule "no `init()`" is unaffected.

### 3. `IsRetryable`/`RetryPolicy` are unused in production (P3, effort S, risk low)

- What: the daemon has exactly two loops that could branch on family: `uevent.go:108` (logs and retries every read error) and `socket.go:106` (fixed 100 ms accept retry).
- Why it does not matter much: both loops retry unconditionally by design ("runtime listener failures are never fatal", AGENTS.md), and HID retries are governed by the circuit breaker and the 200 ms config/commit protocol, where a generic retry policy would be wrong.
- Proposed change: optional. In the uevent loop, log `slog.Debug` for `IsRetryable(err)` and `slog.Error` otherwise. Do not introduce `RetryPolicy()`-driven backoff; there is no call site where it improves behavior.
- Should NOT: wiring `RetryPolicy()` into HID sends would bypass the circuit-breaker accounting that AGENTS.md requires every HID path to route through.

### 4. CLI boundary does not use `HandleError` or templates (P3, effort S, risk medium)

- What: `main.go:402-409` prints `"Error: %v\nIs emeet-pixyd running?\n"`; `commands.go` builds `CommandError` strings (`errors.go:13-26`) for socket responses.
- Why it does not apply cleanly: the CLI is a socket client. The dominant failure is "daemon not running", which is the same message for every family, and socket command errors are user-facing strings rendered by `CommandResult.String()`, not process exits. `HandleError` would emit a different What/Why/Fix text per code, which would need roughly 40 `RegisterTemplate` entries to beat the current one-liner.
- Proposed change: none now. Revisit only if the CLI grows a real flag surface with distinct user-facing failure modes.

### 5. `HTTPHandler` not adopted (WONT)

- What: `handlers.go:438,464` write `http.Error(w, err.Error(), HTTPStatus(err))`.
- Why not: AGENTS.md scopes DataStar action handlers to "200 + SSE patch + toast" and `HTTPHandler` writes a JSON body `{family, code, message}` with no message unless a template is registered (`/home/lars/projects/go-error-family/http.go:65-99`). The MJPEG endpoints need plain-text bodies for ffmpeg/curl clients. The current use of `HTTPStatus` with custom writers is exactly the "custom response shape" pattern the library README recommends.

### 6. `WrapOnce` not needed (WONT)

- What: 0 uses; wrapping is always `Wrap`+`Classify`.
- Why not: `WrapOnce` returns the existing error unchanged when one is already classified, which would drop the per-layer codes (`hid.send_write` under `device.set_state_send`) that the repo relies on for log attribution. Double codes are intentional layering, not accidental double wrapping.

### 7. `diagnose` sub-module: marginal fit (P3, effort M, risk low)

- What: `diagnose.DefaultRunner()` (`/home/lars/projects/go-error-family/diagnose/diagnose.go:268`) runs `FilesystemRule` and `NetworkRule` concurrently against an error and returns confidence-sorted `Fix{Summary, Command}`.
- Possible use: at daemon startup, when `ensureStateDir` (`state.go:111-121`) or the hidraw open (`hid.go:163`) fails, run the `FilesystemRule` and log its `Fix` (for example "chmod" or "mkdir -p" suggestions) next to the `LogError` line.
- Why it is not stronger: `FilesystemRule.Applicable` requires either a context key `path`/`file`/`dir` (`diagnose/rules_filesystem.go:20-34`) or a code containing `file`, `dir`, `path`, `config`, `permission`. Gap 1 shows no error carries context today, and consumer codes such as `state.write_tmp` and `hid.recv_open` contain none of those substrings, so the rule would return `StatusUnknown` as-is. Adoption therefore depends on gap 1.
- Proposed change: defer. Only after gap 1 lands with a `path` context key, add a `Runner` limited to `FilesystemRule` on the two startup failure paths, behind the same `LogError` call. `NetworkRule` is irrelevant (loopback socket only).

### 8. Sub-modules that do not apply (WONT)

- `diagnose/postgres`, `diagnose/git`: the daemon has no database and no git operations.
- `bridge`: requires `samber/oops`, which is not a dependency and would add an enrichment layer the daemon does not need; the library ROADMAP itself records zero external consumers.
- `agent`: experimental v0.x analysis protocol for LLM-style root cause analysis; a single-binary webcam daemon has no consumer for `FixStep` output.
- `examples`: demos, not a library.

### 9. Unused families Conflict, Corruption, Orchestration (P3, effort S, risk low)

- What: all 39 sentinels are Rejection, Transient or Infrastructure.
- Assessment: mostly correct. One candidate: a state-file schema mismatch (`state.go:97`) is currently logged and tolerated, so no error exists to classify. Two-state clashes such as `errStreamInUse` (`stream.go:36`) could arguably be `Conflict` (409) rather than `Infrastructure` (503), but changing the status code is a client-visible behavior change with no consumer asking for it.
- Proposed change: none. Revisit `errStreamInUse` only if a web client starts branching on its status.

## Recommendation

1. (P2, S) Replace hand-written family/code/status assertions in `errorfamily_test.go`, `failfast_test.go`, `update_test.go`, `subprocess_timeout_test.go` with `errorfamilytest` helpers. No dependency change.
2. (P2, M) Attach `WithContext`/`WithContextf` at the hidraw path, identity head, motor axis and socket path wrap sites (`hid.go`, `identity.go`, `motor.go`, `socket.go`), so `LogError` emits structured `context.*` fields.
3. (P3, S) In the uevent read loop (`uevent.go:108`), split log level on `errorfamily.IsRetryable(err)`.
4. (P3, M) After step 2, evaluate `diagnose.NewRunner(&diagnose.FilesystemRule{})` on the state-dir and hidraw startup failures; adopt only if it produces a useful `Fix`.
5. No action on `HTTPHandler`, `HandleError`, `WrapOnce`, `RetryPolicy`, `bridge`, `agent`, `diagnose/git`, `diagnose/postgres`.

Re-review trigger: a new root tag after v0.12.0 (check `CHANGELOG.md` for `HTTPHandler` response shaping or context ergonomics), a new dependency on `samber/oops` (would make `bridge` applicable), or the CLI gaining a flag surface with distinct user-facing failure modes.
