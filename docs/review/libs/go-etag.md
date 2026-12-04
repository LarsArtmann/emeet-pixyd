# Library review: go-etag in emeet-pixyd

**Verdict: DO NOT ADOPT**

go-etag is a well-built RFC 7232 server middleware plus a conditional-GET client transport, but emeet-pixyd serves a loopback-only, single-user UI whose cacheable assets are already handled by the standard library and whose dynamic endpoints are either live streams or tiny, cheap JSON blobs. The library would add a dependency and a response-buffering layer for byte savings that are irrelevant on localhost, and it does not cover the one thing the daemon lacks (Range requests). The existing `Cache-Control: max-age=604800` plus `?v=<version>` cache-busting on static assets is the right design and should stay.

## Versions reviewed

| Item | Value |
| --- | --- |
| Review date | 2026-12-04 |
| Consumer commit | `fa6807a` (github.com/LarsArtmann/emeet-pixyd) |
| Consumer dependency version | none (`go.mod` has no `go-etag` module, direct or indirect) |
| Library HEAD | `be01b8a`, 2026-11-22 15:01:57 +0100 |
| Library latest root tag | `v0.7.1` (commit `24ae842`, 2026-11-18) |
| `client` latest tag | `client/v0.6.2` |
| `entitytag` latest tag | `entitytag/v0.6.2` |
| `metrics` latest tag | `metrics/v0.6.2` |
| `server` latest tag | `server/v0.6.2` |

## Library surface

| Module path | Latest tag | Purpose | Consumer status |
| --- | --- | --- | --- |
| `github.com/larsartmann/go-etag` (root, package `etag`) | v0.7.1 | Deprecated type-alias shim for `server`; removed in v1.0.0 | DO NOT ADOPT |
| `github.com/larsartmann/go-etag/server` (package `etag`) | server/v0.6.2 | Buffers GET/HEAD bodies, computes an ETag, answers `If-None-Match` with 304; `Skip`, `SkipIfPresent`, hooks | DO NOT ADOPT |
| `github.com/larsartmann/go-etag/client` (package `etagclient`) | client/v0.6.2 | `http.RoundTripper` that stores ETagged bodies, sends `If-None-Match`, rebuilds 304 as 200 | NOT APPLICABLE |
| `github.com/larsartmann/go-etag/entitytag` | entitytag/v0.6.2 | Entity-tag value type: parse, strength, strong/weak comparison; re-exported by `server` | NOT APPLICABLE |
| `github.com/larsartmann/go-etag/metrics` | metrics/v0.6.2 | Atomic counters (`Counters.Attach`, `Snapshot`, `HitRatio`) for the server hooks | NOT APPLICABLE |

Verified from source at HEAD: `server` handles `If-None-Match` and `If-Match` only (`server/etag.go`, `server/entity_tag.go`); there is no `Range`, `If-Range`, `Accept-Ranges`, or `Last-Modified` generation anywhere in non-test server code (`Content-Range` appears only in the client's header-freshening exclusion list). It buffers up to `MaxBufferSize` (default 1 MiB) and passes larger or flushed responses through without an ETag.

## Current usage in emeet-pixyd

- Server: `http.Server` with `Addr` from config, default `127.0.0.1:8090` (`internal/pixy/pixy.go:26`), handler is `chain(securityHeaderMiddleware, loggingMiddleware, requestIDMW)(mux)` (`main.go:201-215`). No compression middleware, no conditional-request handling anywhere in the repo (grep for `ETag`, `If-None-Match`, `Range` over `*.go` finds only unrelated PTZ `Range` type hits).
- Static assets: three embedded files (`static/datastar.js` 56 KB, `static/app.js` 9.5 KB, `static/style.css` 32 KB) served by `http.FileServer(http.FS(staticFS))` behind `cachingFS` (`handlers.go:482`, `handlers.go:59-60`). `cachingFS` sets `Cache-Control: public, max-age=604800` (`middleware.go:11-22`, constant at `handlers.go:27`). `embed.FS` reports a zero modification time, so `http.ServeContent` emits no `Last-Modified` and no validators; freshness relies entirely on max-age plus the `?v=<buildVersion>` query cache-buster in the template (`templates.templ:88`, `templates.templ:142-143`).
- `/` and `/panel`: templ-rendered HTML with live state, no cache headers (`handlers.go:140-143`, `handlers.go:242-245`).
- `/api/status`: JSON built from a daemon snapshot plus TTL-cached battery/PTZ reads, written through `writeJSON` (`handlers.go:211-237`), which sets only `Content-Type` (`http.go:38-63`). No `Cache-Control`, no ETag. Documented as the bar-widget contract (README "Status API").
- `/api/health`: same `writeJSON` path, status 200/503 (`handlers.go:145-162`).
- `/api/snapshot`: last MJPEG frame written whole with `Content-Type: image/jpeg` and `Cache-Control: no-store` (`stream.go:50-64`); the UI fetches it with a `?ts=` cache-buster (`static/app.js:205`).
- `/api/stream`: multipart MJPEG, `no-store`, handler clears the write deadline and flushes (`stream.go:253-258`).
- `/api/events`: DataStar SSE, flushes (`handlers.go:250-286`).
- Only outbound HTTP client: the daily GitHub release check (`update.go:104`).

## Gaps and opportunities

| What | Why it matters (or not) | Proposed change | Effort | Risk | Priority |
| --- | --- | --- | --- | --- | --- |
| Static assets have no ETag or `Last-Modified` | After 7 days the browser re-downloads about 98 KB over loopback, once. The `?v=` buster already forces a fresh URL on every release. Not worth a dependency. | None. Optionally raise `staticCacheMaxAge` to `max-age=31536000, immutable` since URLs are version-stamped. | S | Low: `buildVersion == "dev"` builds would pin unversioned assets for a year, so gate it on a non-dev version or leave as is. | P3 |
| `/api/status` has no ETag, widgets always get a full body | Body is a few hundred bytes; generating it is an in-memory snapshot read. A 304 saves no meaningful CPU or bytes on loopback, and typical widget clients (curl-based Waybar/Quickshell) do not send `If-None-Match`. Hashing every response with FNV adds work for zero gain. | None. If a widget author ever asks, add `etag.New` with `Skip` for everything except `/api/status` and `/panel` rather than wrapping the mux. | S-M | Medium: the middleware buffers bodies and must sit inside the chain without breaking the SSE/MJPEG paths; a `Skip` mistake would buffer the stream. | WONT |
| `/api/snapshot` has no validator | The frame changes continuously and the endpoint is `no-store` by design; an ETag would require hashing a 50-200 KB JPEG per request to occasionally save one transfer of data the browser will not cache anyway. | None. Keep `no-store` plus the `?ts=` buster. | S | None | WONT |
| Range requests on snapshot | Browsers do not range-request a `<img>` JPEG; the library does not implement Range at all. | None (out of library scope). | N/A | N/A | N/A |
| Client transport for outbound calls | The daemon makes one GitHub API GET per day; a conditional cache would save a single sub-KB response per day and keep a body in memory. | None. | S | None | WONT |
| `metrics` module | Only meaningful alongside the server middleware. The daemon already exports OTel/Prometheus metrics (`metrics.go`). | None. | N/A | N/A | N/A |
| Middleware-chain interaction | `loggingMiddleware` wraps the writer in `statusRecorder` with `Unwrap` (`http.go:59-73`, `http.go:95-113`); go-etag is Hijack/Flush aware so it would work, but it would add a second wrapper and a 1 MiB buffer per request on a daemon that also streams video. | None. | N/A | N/A | N/A |

## Recommendation

1. No action: do not add `github.com/larsartmann/go-etag` (root, `server`, `client`, `entitytag`, `metrics`) to `go.mod`.
2. Optional, independent of the library: consider `Cache-Control: public, max-age=31536000, immutable` for `/static/` when `buildVersion` is a release, because asset URLs already carry `?v=`. Leave unchanged for dev builds.
3. Keep `no-store` on `/api/snapshot` and `/api/stream`; do not add validators there.
4. Re-review trigger: (a) the daemon gains a non-loopback listen mode or a reverse-proxy deployment where bandwidth or a CDN matters, (b) a bar-widget consumer requests conditional `/api/status` polling, (c) go-etag ships a Range/`Last-Modified` server feature that the daemon then needs, or (d) the root module reaches v1.0.0 and the consumer re-evaluates the fleet-wide library policy.
