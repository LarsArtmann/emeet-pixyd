# httputil: add text/event-stream to DefaultIncompressibleTypes()

The default incompressible content-type list covers images, video, audio and
pre-compressed archive formats but not `text/event-stream`. `Compression`
falls back to exactly this list when `CompressionConfig.IncompressibleTypes`
is nil, which is what the zero config sets, so SSE handlers behind the
middleware are not excluded from the compressible path. An event stream that
gets buffered or gzip-encoded breaks per-event flush timing on the client and
can hold events back until a buffer threshold is reached.

## Version examined

`github.com/larsartmann/httputil` v1.9.1 (module cache copy)

## Evidence

The full default list:

    compress_content_type.go:8     func DefaultIncompressibleTypes() []string {
    compress_content_type.go:10        "image/",
    compress_content_type.go:11        "video/",
    compress_content_type.go:12        "audio/",
    compress_content_type.go:13        "application/gzip",
    compress_content_type.go:14        "application/zip",
    compress_content_type.go:15        "application/pdf",
    compress_content_type.go:16        "application/x-rar",
    compress_content_type.go:17        "application/x-7z",
    compress_content_type.go:18        "application/x-compress",

`text/event-stream` is absent from the list and from the entire non-test root
package: a search for `event-stream` over non-test `*.go` files at v1.9.1
returns no match. The middleware wires the list in as the fallback:

    compression.go:299    skipTypes := cfg.IncompressibleTypes
    compression.go:300    if skipTypes == nil {
    compression.go:301        skipTypes = DefaultIncompressibleTypes()

and the zero config leaves the field nil, so the fallback is the default:

    compression.go:176        IncompressibleTypes: nil,

The field is documented as a prefix deny-list
(`compression.go:113-117`), and prefix matching happens in
`isCompressibleContentType` (`compress_content_type.go:22-34`): any content
type without a matching prefix in the list is treated as compressible.

## Suggestion

Add `"text/event-stream"` to the slice returned by
`DefaultIncompressibleTypes()`. Consider `"multipart/x-mixed-replace"` in the
same change: MJPEG streams are exactly as flush-driven and already-compressed
as SSE. Update the doc comment above the function
(`compress_content_type.go:5-7`) to mention event and multipart streams.

## Reproduction or test sketch

Serve a handler that sets `Content-Type: text/event-stream`, writes one event
and calls `Flush`, behind `Compression` with the zero config, using a request
with `Accept-Encoding: gzip`. At v1.9.1 the content type matches no skip
prefix, so the compressible path applies and what reaches the wire depends on
size and flush timing inside `compressWriter`; the desired behavior is
identity passthrough with no `Content-Encoding`. A cheaper unit test pins the
list itself: `DefaultIncompressibleTypes()` must contain
`"text/event-stream"`.

State: READY TO FILE
