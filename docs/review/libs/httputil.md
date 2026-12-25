# Library utilization review: httputil in emeet-pixyd

Usage sections re-verified 2026-12-25.

**Verdict: ADOPT (root module, partial chain: Recovery, RequestID, Logging, SecurityHeaders). `server_timing`: DO NOT ADOPT. `endpoints`: DO NOT ADOPT.**

The daemon runs a real `net/http` server on `127.0.0.1:8090` with a browser UI, SSE and MJPEG, so httputil applies. It hand-rolls exactly the four pieces the library's loopback recipe ships (security headers, a status-recording logging middleware, a request ID middleware, `chain`) and is missing the fifth, panic recovery. Adoption of the browser-facing extras (CORS, CSRF, nonce, rate limit, compression) is mostly not worthwhile for a loopback daemon, with one exception worth a decision: any web page open in the user's browser can POST to the unauthenticated action endpoints today, and `CSRFMiddleware` is the library's answer. One verified blocker has to be handled first: the library's `ResponseRecorder` has no `Unwrap`, so the daemon's per-stream `SetWriteDeadline` trick stops working through `Logging`.

## Versions reviewed

| Item | Value |
| --- | --- |
| Review date | 2026-12-04 |
| Consumer | `github.com/LarsArtmann/emeet-pixyd` at `fa6807a` |
| Consumer dependency on httputil | none (root, `server_timing`, `endpoints` all absent from `go.mod`) |
| Library latest tag | `v1.9.1`, commit `3dcfac1`, 2026-11-28 |
| Library HEAD | `9d6ced0`, 2026-11-28 (`endpoints/v0.2.0-17-g9d6ced0`) |
| `server_timing` latest tag | `server_timing/v1.0.3`, commit `192539f`, 2026-10-24 |
| `endpoints` latest tag | `endpoints/v0.2.0`, commit `3dcfac1`, 2026-11-28 |
| `testdata/otelinterop` | test-only module, not importable, N/A |

History: this repo imported `httputil.Chain` from 2026-05-24 (`6d1cd75`) and lost it on 2026-06-21 (`54007aa`) when cqrs-htmx was removed ahead of the DataStar migration. No decision against the library was recorded; the dependency simply left with the framework. The archived status note of 2026-06-05 claiming "fully adopts the httputil library" overstated it: only `Chain` was ever used.

## Library surface

| Module path | Latest tag | Purpose | Consumer status |
| --- | --- | --- | --- |
| `github.com/larsartmann/httputil` | v1.9.1 | Middleware (Recovery, RequestID, Logging, Timeout, SecurityHeaders, Nonce, CORS, CSRF, KeyedRateLimit, Compression, Decompression, MaxBodySize, Metrics, Language), `Chain`/`Compose`/`MiddlewareStack`, `ResponseRecorder`, health handlers, `Server` | Not a dependency; hand-rolled subset. ADOPT |
| `github.com/larsartmann/httputil/httpspec` | v1.9.1 (package of root) | Behavioral spec suite for tests (`Run`, `Expect*`) | Not used. Optional once root is adopted |
| `github.com/larsartmann/httputil/server_timing` | server_timing/v1.0.3 | W3C `Server-Timing` header, zero deps | Not used. DO NOT ADOPT |
| `github.com/larsartmann/httputil/endpoints` | endpoints/v0.2.0 | Route registry plus content-negotiated `GET /endpoints` listing, zero deps | Not used. DO NOT ADOPT |

Root module dependency cost at v1.9.1: `justinas/nosurf`, `go-etag/server` (+ `entitytag`), `golang.org/x/time`; `go-error-family` v0.12.0 is already a direct dependency of the daemon. Both `vendorHash` values in `flake.nix` and `package.nix` must be updated with the adoption.

## Current usage in emeet-pixyd

ADOPTED since the review (2026-12-25 verification): `github.com/larsartmann/httputil v1.9.1` is a direct dependency in `go.mod`, and recommendations 1, 2 and 4 of the adoption plan are implemented (WriteTimeout 0, `NewMiddlewareStack` chain with Recovery, `httpspec`-free but library-built request IDs). The hand-rolled `chain`, `statusRecorder`, `loggingMiddlewareFactory` and `requestIDMiddleware` are deleted.

Service shape: unchanged, browser application on loopback with two streaming routes (`GET /ui/events` SSE since the 2026-12-20 move off `/api/*`, `GET /api/stream` MJPEG).

| Piece | Where | What it does today |
| --- | --- | --- |
| Library dependency | `go.mod` | `github.com/larsartmann/httputil v1.9.1`, direct; `justinas/nosurf`, `go-etag/server`, `golang.org/x/time` ride along as indirect |
| Middleware chain | `http.go:73` (`newHTTPMiddlewareStack`), built in `NewDaemon` at `main.go:183` | `httputil.NewMiddlewareStack()` with `Recovery(logger)`, `RequestID(DefaultRequestIDConfig())`, `Logging(logger)`, `SecurityHeaders(securityHeadersConfig)`, in that order (Recovery outermost), then `Validate()`. Every `Add`/`Validate` failure is wrapped with code `http.middleware_stack`; `NewDaemon` re-wraps with `daemon.middleware_stack` and fails startup before any listener binds. Test-constructed daemons build lazily via `Daemon.httpMiddlewareStack()` (`main.go:260`), which panics on a build error (a programming error) |
| Security headers | `http.go:60` (`securityHeadersConfig`) | Built on `httputil.DefaultSecurityHeadersConfig()` with `ReferrerPolicy: "no-referrer"` and the pinned CSP string kept verbatim |
| Panic recovery | httputil `Recovery(logger)` in the stack | Adopted; gap 3 closed. No `RecoveryConfig.OnPanic` metrics hook |
| Request ID | httputil `RequestID(httputil.DefaultRequestIDConfig())` | Adopted; gap 4 closed. The old UnixNano echo middleware is gone |
| Access logging | httputil `Logging(logger)` | Adopted; the hand-rolled `statusRecorder` + `slog.Info("http request")` are gone. `writeJSON` (`http.go:18`) stays: the library has no JSON helper, and the JSON API needs Problem bodies |
| WriteTimeout | `main.go:138` (`httpWriteTimeoutDisabled = 0`), applied in `newHTTPServer` (`main.go:282`) | Gap 1 closed as prescribed: 0 server-wide, no per-handler deadline clears anywhere in the web handlers. The only remaining `SetWriteDeadline(time.Now())` is the MJPEG privacy abort that unblocks a wedged write on a slow client (`stream.go:201`); the Unix socket path keeps its own `net.Conn` deadline (`socket.go:157`) |
| Body size limit | `handlers.go:316`, `handlers.go:351` | `http.MaxBytesReader(w, r.Body, maxBodyBytes)` (1 KiB) in `action` and `handleSpeed`; `MaxBodySize` middleware not adopted |
| Static assets | `handlers.go:530`, `middleware.go:11-36` | `cachingFS` kept (hand-rolled): `Cache-Control` from `staticCacheControl`, `public, max-age=604800, immutable` in release builds; `datastar.js` served from the `go-datastar/static` bundle, others from `//go:embed static` |
| Health | `/api/health` | 200 or 503 plus `{status, camera, version, degraded, reasons}`; library health handlers still not adopted |
| Request metrics | none | `/metrics` exposes OTel domain metrics only; no per-request counters, `Metrics` middleware not adopted |
| Shutdown | `main.go:428` | `httpSrv.Shutdown` with a bounded context, after `sd_notify("STOPPING=1")` (`main.go:404`) |
| Listen failure | `main.go:396` | Non-fatal: logged and `markDegraded(degradedWebServer)` |
| Origin / host checks, CSRF | none | Still absent; the CSRF decision (TODO_LIST #210) is pending owner decision, unchanged |
| httpspec | not used | The optional contract test was not added |

## Capability matrix

| Capability | httputil module/func | Daemon today | Adopt? | Note |
| --- | --- | --- | --- | --- |
| Panic recovery | root `Recovery(logger)`, `RecoveryWithConfig` | none | yes | Only missing piece of the loopback core. Writes 500 with `slog` stack; re-panics `http.ErrAbortHandler` |
| Request ID | root `RequestID(cfg)`, `RequestIDFromContext` | `http.go:135` UnixNano string, not logged | yes | Time-ordered ID, propagated into the `Logging` line. Current middleware_test.go:73 pins the timestamp format and must change |
| Access logging | root `Logging(logger)` | `http.go:95` equivalent | yes, with blocker | Same attributes plus `client_ip` and `request_id`; logged via `context.WithoutCancel` so aborted streams still log. Blocker: no `Unwrap` on `ResponseRecorder` (see gap 1) |
| Chaining | root `Chain`, `NewMiddlewareStack().Add/Validate/Build` | `http.go:49` `chain` | yes | `Validate()` rejects Recovery not outermost and duplicate names; the hand-rolled `chain` has no check |
| Security headers | root `SecurityHeaders(cfg)` | `http.go:117` | yes | Config fields cover all four current headers plus the CSP string; `ReferrerPolicy` must be set to `no-referrer` to keep the pinned value |
| CSP nonce | root `Nonce(cfg)`, `NonceFromRequest`, `ProductionCSPWithNonce` | CSP with `'unsafe-inline' 'unsafe-eval'` | no | DataStar needs `'unsafe-eval'` (`static/datastar.js:405,413,647`), so the nonce only removes `'unsafe-inline'`. `sse.ExecuteScript` (`handlers.go:313`) injects `<script>` elements (`static/datastar.js:1021,1727`) and `datastar.js` contains no nonce handling, so toasts would be blocked under a nonce policy. Gain is small on loopback |
| CORS | root `CORS(cfg)` | none | no | UI is same-origin. Absent CORS headers are what stops other origins from reading `/api/status` and `/api/snapshot`; adding CORS only widens access |
| CSRF | root `CSRFMiddleware(csrf)`, `CSRFConfig` | none | partial | Loopback plain HTTP fits `CSRFConfig{}` (`Secure: false`). Real exposure exists (gap 2). Cost is wiring the token into every DataStar `@post` and the SSE headers |
| Rate limiting | root `KeyedRateLimiterMiddleware`, `KeyExtractorFromTrustedClientIP` | none (`ratelimit.go` is a log-warning limiter, unrelated) | no | One client on loopback means one shared bucket; a polling desktop widget would throttle the UI. The reverse proxy in front of any remote exposure is the right place |
| Compression | root `Compression(cfg)`, `IncompressibleTypes` | none | no | Static assets are 56 KB + 32 KB + 9.5 KB, loopback, cached 7 days. JPEG and `multipart/x-mixed-replace` are already compressed; `text/event-stream` is not in `DefaultIncompressibleTypes()` and would need adding. `compressWriter` also lacks `Unwrap` |
| Body size limit | root `MaxBodySize(n)`, `MaxBodySizeMiddleware` | `http.MaxBytesReader` in two handlers | no | Current placement is correct (only body-reading handlers); a global middleware would be equivalent. Requires go1.27.4+ build, which the daemon already uses |
| Request timeout | root `Timeout(d)` | server timeouts only | no | Global `Timeout` ends SSE and MJPEG; library forbids it on streaming routes. Handlers are already bounded by the 5s subprocess and first-frame timeouts |
| Health endpoints | root `RegisterHealth`, `HealthHandler`, `ReadyHandlerWithProbe` | `/api/health` with camera state | no | Fixed body `{"status":"up"|"down"}` on `/health*`; the daemon's path and body are a documented public contract. `ReadyHandlerWithProbe` could express 503-on-offline but adds nothing over `handlers.go:148-151` |
| go-health | not in httputil (guide only) | single dependency (the device) | no | Roll-up, caching and federation for a one-check daemon is overkill |
| Language negotiation | root `Language(cfg)` | English only, `<html lang="en">` (`templates.templ:79`) | N/A | No second locale exists |
| Request metrics | root `Metrics(cfg)` + `MetricsRecorder` | none; OTel domain metrics only | no | Would need an OTel adapter for a loopback daemon's request counts; journal lines already carry status and duration |
| Server lifecycle | root `NewServer`, `NewServerListener`, `Shutdown` | `http.Server` + `Shutdown` | no | `ServerConfig` does not expose `MaxHeaderBytes`; daemon's timeouts equal the defaults. No gain |
| ETag | go-etag `etag.New` (documented composition) | `?v=` versioned URLs, 7 day cache | no | Already solved; ETag would buffer GET bodies and must skip both streams |
| Server-Timing | `server_timing` module | none | no | Header is stamped at first write, so it never reaches an SSE or MJPEG client; remaining routes are sub-millisecond |
| Route listing | `endpoints` module | `handlers.go:481-520` | no | Publishes the attack surface on an unauthenticated daemon; all 30 registrations would need rewriting to `Registry.HandleFunc` with error returns |
| Behavioral specs | `httpspec.Run`, `Expect*` | `middleware_test.go`, `web_test.go` hand-written | partial | Free once root is a dependency (it is a package of the root module). Worth a test, not a driver |
| OTel panic hook | root `RecoveryConfig.OnPanic` | none | no | Daemon has OTel metrics, no traces; nothing to attach the span to |

Middleware ordering contract against an SSE + MJPEG server (from the library's `docs/integrations/streaming.md`, rows backed by tests): `Recovery` outermost, `RequestID`, `Logging`, `SecurityHeaders` are all safe on streams because they only buffer the status header and forward `Flush`. `Timeout` is excluded, `etag.New` would have to skip the two stream routes, `Compression` needs the SSE type excluded. The chain proposed below is exactly the library's streaming recipe minus CORS and Compression.

## Gaps and opportunities

### 1. `ResponseRecorder` has no `Unwrap`: `SetWriteDeadline` fails through `Logging` (RESOLVED, see the usage section)

Verified at v1.9.1: `httputil/recorder.go` defines `Status`, `WroteHeader`, `HeaderSnapshot`, `WriteHeader`, `Write`, `Flush`, `Hijack`, `Push` and nothing else. `ResponseRecorder` embeds the `http.ResponseWriter` interface, which does not promote `Unwrap`. A probe program wrapping a writer that implements `SetWriteDeadline` gave `nil` directly and `feature not supported` through `httputil.Logging`.

Effect on the daemon: the calls at `handlers.go:256` and `stream.go:190` would log a warning on every stream connect and leave the 30s `WriteTimeout` in place, so SSE and MJPEG would be cut after 30 seconds. The daemon's own `statusRecorder` (`http.go:91-93`) has `Unwrap`, which is why it works today.

- Proposed change: set `WriteTimeout: 0` in `newHTTPServer` (`main.go:212`), delete both `SetWriteDeadline` blocks, and keep `ReadTimeout`, `ReadHeaderTimeout`, `IdleTimeout`. This is what the library's streaming recipe prescribes. `handlers.go:273` already selects on `sse.Context().Done()`, and the MJPEG copy loop is bounded by the ffmpeg pipe and the first-frame timer.
- Alternative: mount `Logging` on a sub-handler that excludes `/api/events` and `/api/stream`. More structure for the same result.
- Loss: non-stream routes lose the 30s write cap. On a loopback listener this protects only against a stalled local client.
- Upstream feedback: add `Unwrap()` to `ResponseRecorder` and `compressWriter` (the `server_timing` module's `delegatingWriter` already has one).
- Effort: S. Risk: low. Priority: P1 (prerequisite for the adoption).

### 2. No CSRF or origin defense on unauthenticated hardware-control POSTs

Every `POST /api/...` route (`handlers.go:488-506`) toggles privacy, tracking, PTZ or presets with no auth, no `Origin` check, no `Sec-Fetch-Site` check and no `Host` check. The CSP at `http.go:122-127` is a response header and does not stop another page from issuing a simple `fetch` or form POST to `127.0.0.1:8090`; the request executes even though the response is unreadable. Drive-by camera control from any tab in the user's browser is therefore possible today, and DNS rebinding adds response readability.

- Proposed change: add `httputil.CSRFMiddleware(httputil.CSRFConfig{})` for the loopback case (`Secure: false` is the documented plain-HTTP loopback config), with `TrustedProxies` set when the documented reverse-proxy exposure is used. Wire the token into DataStar's request headers (the SDK merges a `headers` object, `static/datastar.js:719,929,977`) and add `Cache-Control: no-store` on `GET /` and `GET /panel`. GET routes are safe methods and need no token, so SSE and MJPEG are unaffected.
- Why it matters: it is the only library capability that closes an actual hole rather than replacing working code.
- Why it might be skipped: it touches every action endpoint and the UI, and it is undone by any non-browser local client (the CLI uses the Unix socket, so no break there).
- Effort: M. Risk: medium (UI breakage if the header is not applied to all DataStar requests). Priority: P2, owner decision.

### 3. No panic recovery (RESOLVED, see the usage section)

A handler panic today produces `net/http`'s stderr dump and a dropped connection, with no `slog` record and no 500. Handlers do device I/O with typed nils and locks; the daemon is long-lived under systemd.

- Proposed change: `httputil.Recovery(slog.Default())` outermost. Optionally count panics in `daemonMetrics` through `RecoveryConfig.OnPanic`.
- Effort: S. Risk: low. Priority: P2.

### 4. Request ID is generated but never used (RESOLVED, see the usage section)

`http.go:139` produces `UnixNano` (guessable, not sortable across reboots in a useful way) and the chain order at `main.go:210` puts `requestIDMW` inside `loggingMiddleware`, so the access log line never carries it. No handler reads it.

- Proposed change: `httputil.RequestID(httputil.DefaultRequestIDConfig())` placed outside `Logging` (library rule), which adds `request_id` to every request log line. Update `middleware_test.go:73` which pins the timestamp format.
- Effort: S. Risk: low. Priority: P2 (rides with the adoption).

### 5. Hand-rolled `chain`, `statusRecorder`, `loggingMiddlewareFactory`, `securityHeadersMiddleware` (RESOLVED, see the usage section)

About 110 lines in `http.go` and 28 in `middleware.go` duplicate `Chain`/`MiddlewareStack`, `NewResponseRecorder`, `Logging` and `SecurityHeaders`. Three package-level mutable vars (`middleware.go:22-28`) exist only as test seams.

- Proposed change: replace with `NewMiddlewareStack()` + `Add` + `Validate()` + `Build`, delete the globals, keep `writeJSON` (the library has no JSON helper) and `cachingFS`. Validate the error from `Validate()` at startup in `newHTTPServer` and treat it as fatal, since a broken chain is a programming error.
- Why it matters: one ordering contract, tested upstream under `-race` and fuzz, instead of a local copy. Gains are modest; the value is the ordering check plus the three items above.
- Effort: S. Risk: low (log line message changes from `http request` to `request`; `Referrer-Policy` must be set explicitly to `no-referrer` to keep `middleware_test.go:33-37` green). Priority: P2.

### 6. `httpspec` contract test

- Proposed change: once root is a dependency, add one test running `httpspec.Run(t, newHTTPServer(d).Handler)` with a healthy fake daemon, skipping specs that conflict with deliberate behavior (503 health while offline, pprof under debug).
- Effort: S. Risk: none (test only). Priority: P3.

### 7. Not adopted, by decision

| Capability | Decision | Reason |
| --- | --- | --- |
| CORS | no | Same-origin UI; absence is the protection |
| CSP nonce | no | DataStar needs `'unsafe-eval'` and injects un-nonced `<script>` elements for `ExecuteScript` |
| Rate limiting | no | Single loopback client; belongs in the reverse proxy |
| Compression | no | Loopback, versioned 7-day cache, streams need exclusion |
| `MaxBodySize` | no | Equivalent to the existing per-handler `MaxBytesReader` |
| `Timeout` | no | Forbidden on streaming routes; handlers already bounded |
| Health handlers, go-health | no | Different path and body; daemon's contract is documented publicly |
| `Language` | N/A | English only |
| `Metrics` middleware | no | Needs an OTel adapter for little value |
| `Server` wrapper | no | Hides `MaxHeaderBytes`; same timeouts |
| `server_timing` | no | Useless on streams, sub-millisecond elsewhere |
| `endpoints` | no | Publishes attack surface; 30 registrations to rewrite |

## Recommendation

1. P1: Switch `WriteTimeout` to 0 and remove the two `SetWriteDeadline` blocks (`handlers.go:255-258`, `stream.go:189-192`); add a test that an SSE handler runs longer than 30s against the real server config. Do this first; it is correct with or without the library and makes the chain stream-safe. (RESOLVED, see the usage section)
2. P2: Adopt `github.com/larsartmann/httputil v1.9.1`. Build the chain with `NewMiddlewareStack`: `Recovery(slog.Default())`, `RequestID(DefaultRequestIDConfig())`, `Logging(slog.Default())`, `SecurityHeaders(cfg)` with `ReferrerPolicy: "no-referrer"` and the current CSP string. Fail startup on `Validate()`. Delete `chain`, `statusRecorder`, `loggingMiddlewareFactory`, `securityHeadersMiddleware`, `requestIDMiddleware` and the three globals in `middleware.go`. Update `middleware_test.go`. Refresh both `vendorHash` values. (RESOLVED, see the usage section)
3. P2 (owner decision): Add `CSRFMiddleware(CSRFConfig{})` and wire the token into DataStar's request headers, to stop cross-site POSTs to the camera-control endpoints.
4. P3: Add an `httpspec.Run` contract test on the composed handler.
5. No action for `server_timing` and `endpoints`.
6. Feed back to the library: `ResponseRecorder` and `compressWriter` need `Unwrap()` so `http.ResponseController.SetWriteDeadline` passes through, and `text/event-stream` in `DefaultIncompressibleTypes()`.

Re-review triggers: a `httputil` release that adds `Unwrap` to `ResponseRecorder` (reconsider keeping the 30s `WriteTimeout`), a release with a CSP Report-Only mode or a Recovery `ErrorHandler` hook, the daemon gaining a second locale, the daemon binding to a non-loopback address or gaining native auth, or a DataStar release with CSP nonce support.
