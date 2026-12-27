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

All paths are relative to `/home/lars/projects/emeet-pixyd`. Counts are `grep` hit counts over non-test Go files (2026-12-25). Since the review, gaps 1 and 2 below were implemented: `WithContext` is used at the wrap sites and `errorfamilytest` replaced the hand-rolled assertions.

- Registry: `errorfamily.go:23` calls `errorfamily.RegisterStdlibDefaults(errorfamily.DefaultRegistry)` under a `sync.Once`. AGENTS.md (Error handling bullet) forbids registry entries for project sentinels and forbids bare `errors.New`/`fmt.Errorf`/`errors.Join` in production code (`errorfamily.Compose` for joins).
- Sentinels: `errorfamily.NewRejection` x32, `NewTransient` x12, `NewInfrastructure` x12. Examples: `errors.go:74-98`, `stream.go:43-49`, `hid.go`, `internal/pixy/pixy.go`, `internal/pixy/config.go`. The Orchestration family is now used once, for the API's internal-error Problem sentinel (`errAPIInternalServerError`, `api_errors.go:78`); Conflict and Corruption remain unused (0 hits).
- Wraps: `errorfamily.Wrap` x23, `Wrapf` x33, `WrapInfrastructuref` x11, `WrapTransientf` x13, always with the family chosen via `errorfamily.Classify(err)` to match the cause; `Wrap`+`Classify` dominates the device paths (`hid.go`, `identity.go`, `motor.go`, `socket.go`, `stream.go`). 28 trailing `//nolint:erraudit` directives mark functions whose wraps inherit the family.
- Enrichment (new since the review): `WithContext`/`WithContextf` attach structured context at the wrap sites in `hid.go` (`device`, `report_head`), `identity.go`, `motor.go`, `socket.go` and `update.go`.
- Inherited-family helper: `internal/pixy/wrap.go:20,29` (`pixy.Wrap`/`pixy.Wrapf`, nil-safe, family via `errorfamily.Classify`).
- Joins: `errorfamily.Compose` at `auto.go:60`, `hid.go:185`, `internal/pixy/ipc.go:37`, `internal/pixy/config.go:280`.
- Exit boundaries: `main.go:595-601` (`LogError` + `os.Exit(errorfamily.ExitCode(err))` for both `NewDaemon` and `Run` failures) and `exitWithDaemonError` (`main.go:503-510`, stderr one-liner + `ExitCode`). The client-side path `runClientCommand` (`cli_exit.go:15`) parses the family exit code from the daemon's `[family:code]` output line (pinned by `cli_exit_test.go`).
- HTTP boundary: `errorfamily.HTTPStatus` x8 across non-test files, for example `handlers.go:466,492` (`http.Error(w, err.Error(), errorfamily.HTTPStatus(err))`), `api_errors.go:201,210` and `api.go:1071` (the JSON API's Problem documents carry the family's status). Input-validation responses in `handlers.go` (`:382`, `:435`, `:442`, `:449`, `:572`, `:620`) use literal `http.StatusBadRequest`.
- `Code(err)`/`ExitCode` on library values: exercised in `errorfamily_test.go` and `internal/pixy/config_test.go:289-291`.
- Tests: `errorfamilytest` is adopted (gap 2 implemented): `AssertFamily`/`AssertCode`/`AssertExitCode` in `errorfamily_test.go` and `internal/pixy/config_test.go`. `IsRetryable` remains unused in production; no production use of `HandleError*`, `HTTPHandler`, `WrapOnce`, `RegisterTemplate`/`TemplateForCode`, `Family.RetryPolicy`, `NewRegistry`/`Registry.Clone`, `RegisterClassifier`, or the `bridge`/`diagnose`/`agent` sub-modules.

## Gaps and opportunities

Paths below are relative to the repo root unless absolute.

### 1. Error context is never attached (P2, effort M, risk low) (RESOLVED, see the usage section)

- What: no error carries `ErrorContext()`. Device paths, command heads and axes are folded into the message with `%s`/`%x` (`hid.go:127,139,163,186`, `identity.go:70,80,96`, `motor.go:120`).
- Why it matters: `LogError` (`/home/lars/projects/go-error-family/log.go:45-71`) emits `family`, `code`, `retryable`, `exit_code` and every context key as a structured `context.*` attribute. Today the daemon exit log gets four attributes and a blob message. Context also powers `diagnose` rules and `AssertContext`.
- Proposed change: at the 6-8 highest-value wrap sites (hidraw path, command head, axis, socket path) attach `.WithContext("path", h.path)` / `.WithContextf("axis", ...)` via `errors.AsType[*errorfamily.Error]` or by switching those sites to `Wrap*` constructors, which return `*Error`. The existing `slog` call sites that log `err` with extra keys can then drop the duplicated keys.
- Why only P2: the message already contains the values, so nothing is lost today; this is structured-log quality, not a defect. Do it incrementally when touching a file, not as a sweep.

### 2. Hand-rolled test assertions instead of `errorfamilytest` (P2, effort S, risk none)

- What: `errorfamily_test.go` re-implements `AssertFamily`, `AssertHTTPStatus`, `AssertExitCode` inline 34 times.
- Why it matters: the sub-package ships in the same module at v0.12.0 (no new dependency) and gives failure messages for free; it also removes the temptation to assert on the `[family:code]` string prefix.
- Proposed change: replace the inline `t.Errorf` blocks in `errorfamily_test.go`, `failfast_test.go:38` and the family assertions in `update_test.go`/`subprocess_timeout_test.go` with `errorfamilytest.AssertFamily/AssertCode/AssertHTTPStatus/AssertExitCode/AssertRetryable`.
- Note: `errorfamilytest` is a normal package (imports `testing`), so it must stay out of non-test files. The repo rule "no `init()`" is unaffected.

### 3. `IsRetryable`/`RetryPolicy` are unused in production (P3, effort S, risk low) (RESOLVED, see the usage section)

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

1. (P2, S) Replace hand-written family/code/status assertions in `errorfamily_test.go`, `failfast_test.go`, `update_test.go`, `subprocess_timeout_test.go` with `errorfamilytest` helpers. No dependency change. (RESOLVED, see the usage section)
2. (P2, M) Attach `WithContext`/`WithContextf` at the hidraw path, identity head, motor axis and socket path wrap sites (`hid.go`, `identity.go`, `motor.go`, `socket.go`), so `LogError` emits structured `context.*` fields. (RESOLVED, see the usage section)
3. (P3, S) In the uevent read loop (`uevent.go:108`), split log level on `errorfamily.IsRetryable(err)`. (RESOLVED, see the usage section)
4. (P3, M) After step 2, evaluate `diagnose.NewRunner(&diagnose.FilesystemRule{})` on the state-dir and hidraw startup failures; adopt only if it produces a useful `Fix`.
5. No action on `HTTPHandler`, `HandleError`, `WrapOnce`, `RetryPolicy`, `bridge`, `agent`, `diagnose/git`, `diagnose/postgres`.

Re-review trigger: a new root tag after v0.12.0 (check `CHANGELOG.md` for `HTTPHandler` response shaping or context ergonomics), a new dependency on `samber/oops` (would make `bridge` applicable), or the CLI gaining a flag surface with distinct user-facing failure modes.

## Re-evaluation 2026-12-26: diagnose.NewRunner(FilesystemRule{})

Executes recommendation 4 above (TODO #297). Verdict: **NOT ADOPT** — no added value for the daemon's startup failures; secondary reasons: API mismatch with the daemon's context vocabulary, wrong layer for device nodes, maintenance cost of an experimental sub-module. The `.../diagnose` row in the module table stays NOT USED and the top verdict line is unchanged.

All `diagnose@v0.2.6` paths below are into the module cache (`$GOMODCACHE/github.com/larsartmann/go-error-family/diagnose@v0.2.6/`).

- What the API does: `NewRunner(FilesystemRule{})` (`diagnose.go:160-162`) holds a rule list; `Runner.Run(ctx, err)` (`diagnose.go:174-182`) filters rules through `Applicable(err)`, runs survivors concurrently and returns `[]*DiagnosticResult` sorted by confidence (`diagnose.go:135-145`, `242-262`) — pure annotation, it never wraps or changes the error. `FilesystemRule` matches (`rules_filesystem.go:20-35`) an error that carries a context key `path|file|dir|directory|config_path|output_path` (read via `errors.AsType[errorfamily.Contextual]`, `helpers.go:10-27`) or whose go-error-family code contains `file|dir|path|config|permission` (`helpers.go:54-59`); it then probes live state — `os.Stat` (`rules_filesystem.go:59`), a `.write_test_<nanotime>` file created inside directories (`rules_filesystem.go:126-143`), `os.Open` on files (`rules_filesystem.go:145-156`) — and returns `Fix{Summary, Command}` shell suggestions (`mkdir -p`, `chmod 755/644`, `touch`; `rules_filesystem.go:100,114,120,122,134,152`).
- Why it produces nothing for the two failure classes it was evaluated for: hidraw opens (`hid.recv_open`/`hid.send_open`, `hid.go:175-178,134-138`) attach context keys `device`/`report_head` and their codes contain none of the matched substrings, so `Applicable` is false and `Run` returns nil (`diagnose.go:175-178`); same for the socket bind (`socket.listen`, `socket.go:45-51`, key `socket_path` is not in the rule's key whitelist, `diagnose.go:55-82`). The daemon's context vocabulary (`device`, `socket_path`, `report_head`, `axis`, `command`, `field`, `response_head`) shares zero keys with the rule.
- Why the state-dir failures get an answer worse than the error line: `state.ensure_dir` (`state.go:112-122`) and `socket.state_dir` (`socket.go:33-40`) ARE applicable via the `dir` code substring, but `resolvePath` finds no whitelisted key (the path lives in the message text, which the rule never reads), so `Run` returns `StatusUnknown` "No file path found in error context" at `ConfidenceNone` 0.1 (`rules_filesystem.go:41-51`; pinned by the library's own `TestFilesystemRuleRunNoPath`, `rules_test.go:86-96`). `config.state_dir_empty` (`internal/pixy/config.go:259`) is a config-validation sentinel with no filesystem path at all; its real fix (set `state_dir` in the config) is not a filesystem fix.
- Duplication where it could work: gap 1 above is RESOLVED, but with daemon-named keys, so its predicted unlock ("adoption therefore depends on gap 1") did not materialize. Making the rule fire would mean renaming/adding `path`/`dir` keys at five wrap sites in four files — and once the path is in context, `LogError` already emits it as a structured `context.*` attribute and the rendered `[family:code] message: cause` one-liner already carries path plus OS errno in the journal and on CLI stderr (`main.go:319-328` fatal path, `main.go:595-601` exit boundary, `cli_exit.go`). The marginal delta is one canned `Fix.Command` string, and the canned text would be wrong here: for a failed `os.MkdirAll` the rule suggests `mkdir -p` on the very directory the daemon just failed to create (`rules_filesystem.go:109-124`), and for hidraw the documented fix is the shipped udev rule (`packaging/70-emeet-pixy.rules`), not `chmod`. The daemon already owns an in-repo reason-to-fix-hint pattern (`degraded.go`) where four hint strings cost less than a new dependency.
- Wrong layer for device nodes: `FilesystemRule.Run` opens whatever path it resolves with `os.Open` (`rules_filesystem.go:145-156`); pointed at a busy hidraw node, the diagnosis itself opens the device — a side effect the daemon deliberately confines to its single open path behind `hidMu` and the circuit breaker.
- Maintenance cost and blast radius: `diagnose` is a separate Go module (`module github.com/larsartmann/go-error-family/diagnose`, own `go.mod` requiring root v0.12.0); nested modules are excluded from the root zip, which is why the extracted v0.12.0 module in the cache has no `diagnose/` directory — adoption adds a NEW require (`diagnose v0.2.6`), not a v0.12.0 feature. That API is stamped "Stability: experimental (v0.x). The API may change between minor versions" (`diagnose.go:5-6`), adding a version-skew line to watch on every bump. Blast radius of the rejected adoption: context-key redesign at five wrap sites plus a diagnose call site in `run()` (`main.go`, another worker's file) or a new slog-and-diagnose pattern at each wrap site; codes and families would stay unchanged.
- Re-review trigger: the daemon wanting a `doctor`-style user-facing fix surface (then implement it in-repo on `degraded.go` lines), `FilesystemRule` gaining configurable matching (a `RuleSpec` that reads message text or accepts daemon keys), a v1.x tag stabilizing the API, or the daemon adding `path`/`dir` context keys for its own structured-log reasons anyway (then the marginal cost drops to one call site and the `Fix` quality question can be revisited).
