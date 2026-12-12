# Pareto Plan: Library Adoption Follow-ups (from the 2026-12-04 utilization review)

**Created:** 2026-12-04 18:05 CET
**Sources:** `docs/review/libs/*.md` (ten reports) + `docs/review/libs/index.html`; `docs/status/2026-12-04_17-47_library-utilization-review-ten-libraries-written-nothing-adopted.md`; `TODO_LIST.md` (conflict check: no overlap with rows 138-206; carry-over rows listed in M26).
**Consumer commit at planning time:** `0d43285`
**Principle:** nothing is deleted until its replacement passes the full gate battery. Every medium task ends green (build, vet, race tests, lint 0 issues) before the next starts. No HID write path changes in this plan.

## The question: what delivers the result?

The review found that the daemon re-implements three things the fleet already maintains (the DataStar JS bundle, the HTTP middleware chain, SSE test parsing) and has two real gaps (no panic recovery, no origin check on the action endpoints). The result is: adopt those, expand go-error-family, record the seven rejections, and leave everything else alone.

### 1% that delivers 51% (about 15 of 1,297 minutes)

| Fine tasks | What | Why it carries the result |
| --- | --- | --- |
| F2.3, F2.4 | Serve `go-datastar/static.Bytes()` at the `datastar.js` route instead of the hand-downloaded v1.0.2 file | The single highest-value change: a pinned, tested, upgradable bundle replaces an orphaned file two releases behind. Zero dependencies. |

### 4% that delivers 64% (about 65 minutes cumulative)

| Fine tasks | Added value |
| --- | --- |
| F2.1, F2.2, F2.5, F2.6 | Dependency added, templ version confirmed unmoved, `?v=` keyed on `static.Version`, header test. The bundle is now a `go get` bump instead of a manual download. |

### 20% that delivers 80% (about 300 minutes cumulative)

| Medium / fine tasks | Added value |
| --- | --- |
| F2.7-F2.9, M3 | Bundle swap finished, built in Nix, browser-verified. |
| M4 | Server stream-safe: `WriteTimeout: 0`, two deadline-clear blocks gone, pinned by tests. Correct with or without httputil. |
| M5, F6.1-F6.4, F7.1, F7.7 | httputil on the module path, stack builder with fatal `Validate()`, panic recovery live on the real server. |

### The other 80%

| Medium tasks | What they add |
| --- | --- |
| M1, M7-M9 | Old middleware deleted only after the new chain passes the streaming and contract tests. |
| M10, M11 | CSRF on the action endpoints (owner gate) and the httpspec contract test. |
| M12-M16 | go-error-family to the max: structured error context, library test helpers, two small cleanups. |
| M17-M19 | DataStar-aware SSE test assertions. |
| M20-M24 | Report hygiene, living docs, upstream feedback, changelog. |
| M25, M26 | Full gate battery, status report, carry-over triage. |

## Guard rails (no verschlimmbessern)

- `go.mod` templ must stay `v0.3.1100` after every `go get` (go-sse v0.7.0 and go-datastar v0.7.0 require exactly that; master requires v0.3.1118). If it moves, stop: regenerate `*_templ.go` and bump `templPinned` together or revert.
- `vendorHash` is changed in BOTH `flake.nix` and `package.nix`, only from a real `nix build` mismatch, never a placeholder.
- The old middleware in `http.go`/`middleware.go` is deleted in M7 only after F6.6 (header parity test) is green; M9 can revert M7 on any stream regression.
- `WriteTimeout: 0` ships only with F4.6 (handler exits on client disconnect). Without that test the change is a goroutine leak.
- `/api/status` field names, `/api/health` body and 503 semantics, and the `camera`/`online`/`controllable` contract do not change.
- No CSP nonce (DataStar needs `'unsafe-eval'` and injects scripts), no CORS, no compression, no global `Timeout`, no rate limiting. These are decided rejections, not open items.
- No retry, no idempotency layer, no rules engine on any HID path.
- Pull requests stay small: one medium task is one commit; M7 is its own revertable commit.

## Decision gates

| Gate | Before | Default if unanswered | Unblock |
| --- | --- | --- | --- |
| G0 | M10 | CSRF deferred (row stays OPEN, exposure documented) | Owner: adopt `httputil.CSRFMiddleware` or accept |
| G0 | M17-M19 | `datastartest` chosen over `ssetest` (it depends on ssetest and knows elements, signals, scripts) | Owner confirms, or flips to ssetest |
| G1 | M5 | M3 and M4 green | automated |
| G2 | M10, M11 | M9 green with the new chain | automated |
| G3 | M24 | M10-M23 green | automated |

## Execution graph

```mermaid
flowchart TD
    M1[M1 Decision gate record] --> M2[M2 go-datastar/static serve]
    M2 --> M3[M3 vendorHash + nix build + browser pass]
    M3 --> M4[M4 WriteTimeout 0 + deadline blocks removed]
    M4 --> G1{G1 green}
    G1 --> M5[M5 httputil v1.9.1 on module path]
    M5 --> M6[M6 stack builder + Validate fatal]
    M6 --> M7[M7 switch main.go, delete old middleware]
    M7 --> M8[M8 middleware tests rewritten]
    M8 --> M9[M9 SSE MJPEG contract through new chain]
    M9 --> G2{G2 green}
    G2 -->|revert M7| M6
    G2 --> M10[M10 CSRF, owner gate]
    G2 --> M11[M11 httpspec contract test]
    M2 --> M12[M12 error context hidraw]
    M12 --> M13[M13 error context identity motor socket]
    M13 --> M14[M14 errorfamilytest part 1]
    M14 --> M15[M15 errorfamilytest part 2]
    M15 --> M16[M16 IsRetryable + Validate Compose]
    M2 --> M17[M17 datastartest dependency]
    M17 --> M18[M18 SSE test element assertions]
    M18 --> M19[M19 SSE test signal script assertions]
    M19 --> M20[M20 report citation prefixes + verdict wording]
    M16 --> M20
    M20 --> M21[M21 TODO_LIST AGENTS ROADMAP FEATURES]
    M10 --> M22[M22 upstream feedback filings]
    M11 --> M22
    M21 --> M23[M23 d2 label + immutable cache]
    M22 --> M23
    M23 --> G3{G3 green}
    G3 --> M24[M24 CHANGELOG + website docs]
    M24 --> M25[M25 full gate battery + status report]
    M25 --> M26[M26 carry-over triage]
```

## Comprehensive plan (medium granularity, 26 tasks, 1,297 minutes)

Sorted by importance, then impact over effort. Customer value: what a user of the daemon notices.

| # | Task | Tier | Impact | Effort | Customer value | Depends on |
| --- | --- | --- | --- | --- | --- | --- |
| M1 | Record owner rulings (CSRF, test helper) in TODO_LIST rows | 80% | LOW | 30 | none | nothing |
| M2 | Adopt `go-datastar/static v0.8.0`: serve `static.Bytes()`, `?v=` on `static.Version`, header test, delete `static/datastar.js` | 1% + 4% | HIGH | 90 | bundle no longer two releases stale | M1 |
| M3 | `vendorHash` sync, `nix build`, browser pass on client 1.0.4 | 20% | HIGH | 45 | upgrade path proven | M2 |
| M4 | `WriteTimeout: 0`, remove two deadline-clear blocks, add outlive-30s and disconnect tests | 20% | HIGH | 60 | streams never cut at 30 s | M3 |
| M5 | `httputil v1.9.1` on the module path, `vendorHash` sync | 20% | MED | 45 | enables recovery | M4 |
| M6 | `newHTTPMiddlewareStack(logger)`: Recovery, RequestID, Logging, SecurityHeaders; `Validate()` fatal; header parity test | 20% | HIGH | 90 | panic gives a 500 and a log line instead of a dropped connection | M5 |
| M7 | Switch `main.go` to the new stack; delete `chain`, `statusRecorder`, both middleware funcs, `requestIDMiddleware`, globals | 80% | MED | 60 | none directly; about 100 lines of hand-rolled plumbing gone | M6 |
| M8 | Rewrite `middleware_test.go`; add recovery, request-id-in-log, logging attribute tests | 80% | MED | 75 | none directly | M7 |
| M9 | Prove SSE, MJPEG, snapshot, `/api/health` through the new chain | 80% | HIGH | 45 | no UI regression | M8 |
| M10 | CSRF middleware + DataStar header wiring (G0, owner gate) | 80% | HIGH | 100 | a web page can no longer drive the camera | M9 |
| M11 | `httpspec.Run` contract test on the composed handler | 80% | LOW | 45 | none directly | M9 |
| M12 | `WithContext` at the hidraw open/read/write wrap sites (`hid.go`) | 80% | MED | 45 | errors name the device path | M2 |
| M13 | `WithContext` at identity head, motor axis, socket path wrap sites | 80% | MED | 45 | errors name the command head and socket path | M12 |
| M14 | Migrate `errorfamily_test.go` and `failfast_test.go` assertions to `errorfamilytest` | 80% | LOW | 60 | none directly | M13 |
| M15 | Migrate `update_test.go` and `subprocess_timeout_test.go` assertions | 80% | LOW | 60 | none directly | M14 |
| M16 | `IsRetryable` log split in `uevent.go`; `Config.Validate` reports all fields | 80% | LOW | 30 | one config error shows every bad field | M15 |
| M17 | `datastartest v0.7.0` dependency (G0), templ check, `vendorHash` | 80% | MED | 30 | none directly | M2 |
| M18 | `sse_test.go`: typed events and element/selector assertions | 80% | MED | 75 | none directly | M17 |
| M19 | `sse_test.go`: signal and script assertions, bounded waits, delete `readSSELine` | 80% | MED | 60 | none directly | M18 |
| M20 | Library-relative citations get repo prefixes; verdict wording normalized; go-sse tag trigger added | 80% | LOW | 45 | none directly | M16, M19 |
| M21 | Harvest into TODO_LIST, AGENTS.md, ROADMAP, FEATURES | 80% | MED | 45 | none directly | M20 |
| M22 | File the seven upstream feedback items (after re-verification) | 80% | LOW | 60 | none directly (fleet gains) | M10, M11 |
| M23 | Stale "HTTP + HTMX" d2 label; `immutable` cache header on release builds | 80% | LOW | 30 | marginal | M21, M22 |
| M24 | CHANGELOG, FEATURES status, website docs check (DataStar client version, CSRF note) | 80% | MED | 60 | users read what changed | M23 |
| M25 | Full gate battery and status report | 80% | MED | 60 | release confidence | M24 |
| M26 | Carry-over triage: #202, #205, #172, #203, #148, #176, #183 (verify open, classify, do #205) | 80% | LOW | 60 | landing-page download button | M25 |

## Detailed breakdown (fine granularity, 138 tasks, each at most 12 minutes)

Sorted by medium task, then in execution order. Every task ends with the files saved; "gates" means `GOWORK=off go build ./... && GOWORK=off go vet ./...` inside `nix develop` unless stated.

| Fine | Medium | Task | Min |
| --- | --- | --- | --- |
| F1.1 | M1 | Ask owner for CSRF and test-helper rulings; write defaults in TODO_LIST rows | 12 |
| F1.2 | M1 | Add TODO_LIST rows 207-216 with status per ruling | 10 |
| F1.3 | M1 | Note rulings in this plan's errata section | 8 |
| F2.1 | M2 | `go get github.com/larsartmann/go-datastar/static@v0.8.0` (nix develop, GOWORK=off) | 10 |
| F2.2 | M2 | Confirm `go.mod` templ still v0.3.1100 and no indirect added; stop if moved | 5 |
| F2.3 | M2 | Add `GET /static/datastar.js` route serving `static.Bytes()` with the JS content type | 12 |
| F2.4 | M2 | Mount route in `newWebMux`; keep `cachingFS` for the other assets | 10 |
| F2.5 | M2 | `templates.templ`: `?v=` uses `static.Version`; run `templ generate` | 12 |
| F2.6 | M2 | Test: bundle first line contains `static.Version` | 8 |
| F2.7 | M2 | Test: route answers 200, JS content type, 7-day cache header | 12 |
| F2.8 | M2 | Delete `static/datastar.js`; fix AGENTS.md mentions of the file | 8 |
| F2.9 | M2 | Gates | 8 |
| F3.1 | M3 | `nix build .#emeet-pixyd`, read `got:` hash, set in BOTH nix files | 15 |
| F3.2 | M3 | `nix build` green | 10 |
| F3.3 | M3 | Browser pass: panel loads, slider moves, toast, SSE indicator, with 1.0.4 | 12 |
| F3.4 | M3 | `GOWORK=off go test -race -count=1 ./...` incl. web golden tests | 8 |
| F4.1 | M4 | `main.go`: `httpWriteTimeout` becomes 0 with an explanatory name | 5 |
| F4.2 | M4 | Remove deadline-clear block in `handlers.go` `handleEvents` | 5 |
| F4.3 | M4 | Remove deadline-clear block in `stream.go` | 5 |
| F4.4 | M4 | Rewrite the `handleEvents` comment (why no write timeout) | 5 |
| F4.5 | M4 | Test: SSE stream open for 31 s still delivers a patch | 12 |
| F4.6 | M4 | Test: stream handler returns after client disconnect (no leak) | 12 |
| F4.7 | M4 | Adapt `TestSSEEndpoint_SurvivesServerWriteTimeout` to the new invariant | 8 |
| F4.8 | M4 | Race tests | 8 |
| F5.1 | M5 | `go get github.com/larsartmann/httputil@v1.9.1` | 10 |
| F5.2 | M5 | Review `go.mod` diff (nosurf, go-etag/server, x/time); templ unchanged | 8 |
| F5.3 | M5 | Gates | 5 |
| F5.4 | M5 | `vendorHash` sync from a real `nix build` mismatch, both files | 12 |
| F5.5 | M5 | `nix build` green | 10 |
| F6.1 | M6 | Read httputil docs for Recovery, RequestID, Logging, SecurityHeaders, NewMiddlewareStack | 12 |
| F6.2 | M6 | `SecurityHeadersConfig` mirroring the four current headers, CSP string, `ReferrerPolicy: no-referrer` | 12 |
| F6.3 | M6 | `newHTTPMiddlewareStack(logger)` in `http.go`, next to the old chain | 12 |
| F6.4 | M6 | `Validate()` at startup; fatal on error | 8 |
| F6.5 | M6 | `Logging(slog.Default())` wired | 8 |
| F6.6 | M6 | Test: headers through the new stack equal the old values byte for byte | 12 |
| F6.7 | M6 | Test: `Validate()` rejects Recovery not outermost and duplicate names | 5 |
| F6.8 | M6 | golangci-lint on changed files; refresh `//nolint` | 8 |
| F6.9 | M6 | gofumpt | 5 |
| F7.1 | M7 | `main.go`: use the new stack | 10 |
| F7.2 | M7 | Delete `chain` | 5 |
| F7.3 | M7 | Delete `statusRecorder` and its methods | 5 |
| F7.4 | M7 | Delete `loggingMiddlewareFactory` | 5 |
| F7.5 | M7 | Delete `securityHeadersMiddleware` | 5 |
| F7.6 | M7 | Delete `requestIDMiddleware` and the three globals | 5 |
| F7.7 | M7 | Gates | 5 |
| F7.8 | M7 | Full tests; list every failure for M8 | 12 |
| F8.1 | M8 | Rewrite header tests in `middleware_test.go` against the stack | 12 |
| F8.2 | M8 | Request ID test: generated when absent, echoed when present, present in log line | 12 |
| F8.3 | M8 | Panic recovery test: 500 plus slog record | 12 |
| F8.4 | M8 | Logging test: method, path, status, duration attributes | 12 |
| F8.5 | M8 | Delete the obsolete timestamp-format pin | 5 |
| F8.6 | M8 | Race tests | 10 |
| F9.1 | M9 | Test: SSE through the stack, initial panel then patch | 12 |
| F9.2 | M9 | Test: MJPEG first frame through the stack | 10 |
| F9.3 | M9 | Test: snapshot bytes and `/api/health` body/503 unchanged | 10 |
| F9.4 | M9 | Manual: daemon running, stream open 35 s, panel live | 8 |
| F10.1 | M10 | Read `CSRFConfig` defaults for loopback plain HTTP | 10 |
| F10.2 | M10 | Add `CSRFMiddleware` to the stack after logging | 8 |
| F10.3 | M10 | Expose the token to the page (templ) | 12 |
| F10.4 | M10 | Attach the token header to every DataStar request (`static/app.js` or inline init) | 12 |
| F10.5 | M10 | Exempt the SSE GET and `/api/waybar` | 8 |
| F10.6 | M10 | Test: POST without token answers 403 | 10 |
| F10.7 | M10 | Test: POST with token answers 200 and patches | 8 |
| F10.8 | M10 | Browser pass: all 19 actions work | 12 |
| F10.9 | M10 | Website troubleshooting note for widgets posting to the API | 10 |
| F11.1 | M11 | Read `httpspec.Run` and `Expect*` | 8 |
| F11.2 | M11 | Contract test with a healthy fake daemon | 12 |
| F11.3 | M11 | Filter specs that conflict with the 503 health contract | 8 |
| F11.4 | M11 | Run | 5 |
| F12.1 | M12 | List the wrap sites in `hid.go` | 10 |
| F12.2 | M12 | Add `WithContextf` (device path, report head) at each | 12 |
| F12.3 | M12 | Tests: errors carry the expected context keys | 12 |
| F12.4 | M12 | Gates | 5 |
| F13.1 | M13 | `identity.go` wrap sites | 10 |
| F13.2 | M13 | `motor.go` axis context | 10 |
| F13.3 | M13 | `socket.go` path context | 10 |
| F13.4 | M13 | Tests | 10 |
| F13.5 | M13 | Gates | 5 |
| F14.1 | M14 | Read `errorfamilytest` helpers | 10 |
| F14.2 | M14 | Migrate first half of `errorfamily_test.go` | 12 |
| F14.3 | M14 | Migrate second half | 12 |
| F14.4 | M14 | Migrate `failfast_test.go` | 12 |
| F14.5 | M14 | Run | 5 |
| F15.1 | M15 | Migrate `update_test.go` | 12 |
| F15.2 | M15 | Migrate `subprocess_timeout_test.go` | 12 |
| F15.3 | M15 | Remaining hand-written assertions (grep) | 12 |
| F15.4 | M15 | Run + lint | 5 |
| F16.1 | M16 | `uevent.go:108`: log level from `IsRetryable` | 8 |
| F16.2 | M16 | Test for both levels | 8 |
| F16.3 | M16 | `Config.Validate` aggregates via `errorfamily.Compose`; test | 10 |
| F17.1 | M17 | `go get github.com/larsartmann/go-datastar/datastartest@v0.7.0` | 10 |
| F17.2 | M17 | templ still v0.3.1100; note `go-branded-id` v0.7.1 | 5 |
| F17.3 | M17 | `vendorHash` sync, both files | 12 |
| F18.1 | M18 | Read datastartest API (`MustReadEvents`, `FindElement`, `RequireElements`) | 10 |
| F18.2 | M18 | First `sse_test.go` test on `MustReadEvents` | 12 |
| F18.3 | M18 | Second test | 12 |
| F18.4 | M18 | Third test | 12 |
| F18.5 | M18 | Add selector assertion: patches target `#status-panel`, mode morph | 10 |
| F18.6 | M18 | Run | 5 |
| F19.1 | M19 | `RequireSignals` for PTZ slider patches | 12 |
| F19.2 | M19 | `RequireScript` for the toast | 12 |
| F19.3 | M19 | Replace event-wait sleeps with bounded reads | 12 |
| F19.4 | M19 | Delete `readSSELine` and dead helpers | 5 |
| F19.5 | M19 | Race tests | 5 |
| F20.1 | M20 | Repo-prefix library citations, reports 1-5 | 12 |
| F20.2 | M20 | Repo-prefix library citations, reports 6-10 | 12 |
| F20.3 | M20 | Verdict wording in go-datastar.md and go-sse.md matches the index | 8 |
| F20.4 | M20 | Add "next go-sse tag" trigger to go-sse.md and go-datastar.md | 5 |
| F20.5 | M20 | Citation check over all ten reports | 5 |
| F21.1 | M21 | TODO_LIST: prune done rows, add remainder rows | 12 |
| F21.2 | M21 | AGENTS.md: lines 48, 127, 184 and the review bullet shrunk to verdicts | 12 |
| F21.3 | M21 | ROADMAP: go-idempotency and go-business-rules next to existing won't-do; line 67 narrowed to heartbeat | 10 |
| F21.4 | M21 | FEATURES.md rows for the adoptions | 8 |
| F22.1 | M22 | httputil: `ResponseRecorder`/`compressWriter` lack `Unwrap()`; re-verify at HEAD, file | 12 |
| F22.2 | M22 | httputil: `text/event-stream` missing from `DefaultIncompressibleTypes()`; file | 12 |
| F22.3 | M22 | go-datastar: `broadcast.ServeHTTP` deadline and empty-on-connect; file | 8 |
| F22.4 | M22 | go-htmx: missing tag; check repo TODO first, comment there | 5 |
| F22.5 | M22 | go-business-rules: untagged sub-modules, `doc.go:135` version drift, README JSON v2 note; file | 8 |
| F22.6 | M22 | go-etag: no Range/`Last-Modified`; file as a question, not a demand | 8 |
| F22.7 | M22 | Record filed issue links in `docs/review/libs/index.html` section 05 | 5 |
| F23.1 | M23 | Fix "HTTP + HTMX" in `docs/architecture-understanding/2026-05-03_02-38_current.d2:188` | 8 |
| F23.2 | M23 | `Cache-Control: immutable` for `/static/` when `buildVersion` is a release; test | 12 |
| F23.3 | M23 | If M2 was declined: sha256 pin test for `static/datastar.js` | 5 |
| F24.1 | M24 | CHANGELOG entries for every landed medium task | 12 |
| F24.2 | M24 | FEATURES.md status flip for landed rows | 8 |
| F24.3 | M24 | Website docs: no hard-coded DataStar client version; CSRF note if M10 landed | 12 |
| F24.4 | M24 | Release notes draft | 12 |
| F24.5 | M24 | Decide version bump (new dependencies: minor) | 8 |
| F25.1 | M25 | `GOWORK=off go test -race -count=1 ./...` | 12 |
| F25.2 | M25 | `GOWORK=off golangci-lint run --timeout 2m ./...` 0 issues | 12 |
| F25.3 | M25 | `nix build`, `nix fmt` check, `dprint fmt` check | 12 |
| F25.4 | M25 | Website battery: audit, frozen lockfile, tsc, build, html-validate | 12 |
| F25.5 | M25 | Status report in `docs/status/` | 12 |
| F26.1 | M26 | Verify #202, #205, #172, #203, #148, #176, #183 are still open | 12 |
| F26.2 | M26 | Classify each: doable here, owner-gated, cross-repo | 12 |
| F26.3 | M26 | Implement #205 landing-page download button; website battery | 25 |
| F26.4 | M26 | Record outcomes in TODO_LIST | 8 |

## Errata and verification (planning-time)

| Item | Finding |
| --- | --- |
| Rejections recorded in AGENTS.md | Already done in the review session; not a task |
| `index.html` title, adopt count, stale step 6 | Already fixed; not a task |
| Report location `docs/review/libs/` vs `docs/reviews/` | Kept as requested by the owner; not a task |
| Subagent model directive | Owner policy, not a repo task; excluded |
| Same review in other Go services | Out of this repo's scope; candidate for ROADMAP in each service |
| `static/datastar.js` v1.0.2, no test | Verified still present at planning time |
| `httputil` absent from `go.mod` | Verified |
| templ v0.3.1100 pinned | Verified at planning time |
| Carry-over rows 138-150, 176, 182, 183, 129, 154, 156, 166, 200, 206 | Hardware- or owner-blocked; not planned here beyond M26 triage |

## Rulings

(Owner answers recorded here as they arrive.)

**Applied defaults (recorded 2026-12-12; the living record is AGENTS.md "External libraries" + `docs/review/libs/`):** adopted `go-error-family` v0.12.0, `httputil` v1.9.1 root (Recovery/RequestID/Logging/SecurityHeaders), `go-datastar/static` v0.8.0, `go-datastar/datastartest` v0.7.0 (test-only); not adopted: `httputil/endpoints`, `httputil` server_timing, go-retry, go-idempotency, go-business-rules, go-etag, go-codec, go-htmx, the go-sse root; M10 CSRF deferred pending the owner ruling (TODO_LIST #210); M11 `httpspec.Run` contract test judged low value once `stack_contract_test.go` covered the real stack.
