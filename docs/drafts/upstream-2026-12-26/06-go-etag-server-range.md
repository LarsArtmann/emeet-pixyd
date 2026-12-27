# go-etag/server: no Range, If-Range or Last-Modified handling

The server middleware covers only the ETag family: it generates an ETag from
the response body and answers `If-None-Match` with 304. It has no byte-range
serving, no `If-Range` arbitration between validators, no `Accept-Ranges`
advertisement and no `Last-Modified` generation. Consumers that need
resumable or ranged responses cannot use the middleware for those requests
and must fall back to net/http's `ServeContent`, which does all four.

## Version examined

`github.com/larsartmann/go-etag/server` v0.6.2 (the version emeet-pixyd pins
indirectly in `go.sum`), cross-checked against v0.7.0, the newest version in
the module cache.

## Evidence

The complete header vocabulary of the middleware is three constants:

    config.go:11    headerContentLength = "Content-Length"
    config.go:12    headerETag          = "ETag"
    config.go:13    headerIfNoneMatch   = "If-None-Match"

and the package doc states the same scope:

    doc.go:2    // from response body content and handles If-None-Match conditional requests
    doc.go:3    // with 304 Not Modified responses.

A search for `Range`, `If-Range`, `Accept-Ranges`, `Content-Range` and
`Last-Modified` over every non-test `*.go` file of the module returns zero
matches at v0.6.2 (grep exit status 1, no output). The identical search at
v0.7.0 also returns zero matches, so the newer tag does not close the gap
either.

## Suggestion

Two honest options:

1. Document Range serving as out of scope and point consumers with ranged
   payloads at `http.ServeContent`, which composes fine with an ETag set by
   middleware.
2. Add `Last-Modified` generation (from a caller-supplied modtime, since the
   middleware only sees bytes) and `If-Range` handling that picks between the
   ETag and the date validator. Serving 206 partial bodies needs a different
   model than the buffering middleware, so a minimal version would answer
   ranged requests with the full 200 body and document that, rather than
   pretend Range support.

## Reproduction or test sketch

Wrap a 1000 byte handler in the middleware and send
`Range: bytes=0-99`: the response is 200 with the full body and no
`Accept-Ranges` header, where `http.ServeContent` returns 206 with
`Content-Range: bytes 0-99/1000`. The same request carrying a stale
`If-Range` validator is ignored today; whichever option the maintainers pick
deserves a pinning test next to the existing conditional tests.

State: READY TO FILE
