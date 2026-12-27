# Upstream feedback drafts, 2026-12-26 (TODO #214)

Re-verification of the seven feedback items from
`docs/review/libs/index.html` section 05 against the module cache copies of
the exact versions this repository pins (versions read from `go.mod` and
`go.sum`). Each draft quotes the lines it cites. Nothing here has been filed;
drafts only. Versions examined: `httputil` v1.9.1, `go-datastar/broadcast`
v0.7.0, `go-htmx` v0.1.0, `go-etag/server` v0.6.2 (cross-checked v0.7.0),
`go-sse` v0.7.0; `go-business-rules` is absent from the module cache.

| # | Item (library, symbol) | Draft | Verdict | Filing target | State |
| --- | --- | --- | --- | --- | --- |
| 1 | httputil: `ResponseRecorder` and `compressWriter` have no `Unwrap()`, so `http.ResponseController.SetWriteDeadline` fails through `Logging` and `Compression` | `01-httputil-unwrap.md` | CONFIRMED | `gh issue create --repo larsartmann/httputil` | READY TO FILE |
| 2 | httputil: `text/event-stream` missing from `DefaultIncompressibleTypes()` | `02-httputil-sse-incompressible.md` | CONFIRMED | `gh issue create --repo larsartmann/httputil` | READY TO FILE |
| 3 | go-datastar `broadcast`: `Broadcaster.ServeHTTP` never clears the write deadline and sends nothing on connect | `03-go-datastar-broadcast-stream-lifecycle.md` | CONFIRMED | `gh issue create --repo larsartmann/go-datastar` | READY TO FILE |
| 4 | go-htmx: no git tag although the README claims a v0.1.0 release | `04-go-htmx-missing-tag.md` | FIXED-UPSTREAM | none | WITHDRAWN (resolved upstream) |
| 5 | go-business-rules: three sub-modules untagged, `doc.go` reports 2.2.0 under tag v2.2.1, README asks for `GOEXPERIMENT=jsonv2` | `05-go-business-rules-tags-and-drift.md` | UNCLEAR | undecided | NEEDS OWNER DECISION |
| 6 | go-etag `server`: no Range, `If-Range` or `Last-Modified` on the server side | `06-go-etag-server-range.md` | CONFIRMED | `gh issue create --repo larsartmann/go-etag` | READY TO FILE |
| 7 | go-sse: master requires templ v0.3.1118 while v0.7.0 requires v0.3.1100 | `07-go-sse-templ-drift.md` | UNCLEAR | none | WITHDRAWN (not a defect) |

## Re-verify before filing (if the library moved on since the examined version)

- Items 1 and 2 (httputil): check the newest httputil tag, not v1.9.1. Grep the
  root package for `func (...) Unwrap()` over `recorder.go` and
  `compress_writer.go`, and for `event-stream` in `compress_content_type.go`.
  Both findings were verified absent at v1.9.1 only.
- Item 3 (go-datastar/broadcast): check the newest `broadcast` tag for a
  `SetWriteDeadline` call and any connect-time send in `Broadcaster.ServeHTTP`,
  and separately whether go-sse has since grown write-deadline handling in
  `Stream`. Verified at broadcast v0.7.0 on go-sse v0.7.0 only.
- Item 4 (go-htmx): already resolved at v0.1.0 (tag of 2026-12-06). If the
  README grows new version claims, check they are tagged, including the
  `static` and `htmxtest` sub-modules, which this pass did not check.
- Item 5 (go-business-rules): everything needs re-verification from a checkout
  or a proxy fetch; the module cache holds no copy and no version is pinned.
- Item 6 (go-etag/server): v0.7.0 was checked in this pass and still has no
  Range or `Last-Modified`; re-run the same grep on the next tag before filing.
- Item 7 (go-sse): read the next tag's `go.mod` templ requirement against what
  emeet-pixyd pins; any master-branch claim needs network access.
