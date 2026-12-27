# httputil: add Unwrap() to ResponseRecorder and compressWriter

`http.ResponseController` reaches per-connection deadlines and other extended
writer features by type-asserting the writer and then walking its `Unwrap()`
chain. Neither `ResponseRecorder` (used by `Logging`) nor `compressWriter`
(used by `Compression`) implements `Unwrap()`, and both embed the
`http.ResponseWriter` interface, so no method outside their explicit method
sets is reachable. A handler behind these middlewares cannot clear a server
write deadline with `http.NewResponseController(w).SetWriteDeadline(...)`: the
call returns `http.ErrNotSupported` even when the real connection supports it.
Streaming handlers (SSE, MJPEG) that must outlive a server `WriteTimeout`
therefore fail, and consumers are forced to set `WriteTimeout: 0` on the whole
server instead of keeping the cap on non-streaming routes.

## Version examined

`github.com/larsartmann/httputil` v1.9.1 (module cache copy)

## Evidence

`recorder.go` defines the complete method set of `ResponseRecorder`; there is
no `Unwrap`:

    recorder.go:74    type ResponseRecorder struct {
    recorder.go:75        http.ResponseWriter
    recorder.go:88    func (r *ResponseRecorder) Status() int { return r.status }
    recorder.go:91    func (r *ResponseRecorder) WroteHeader() bool { return r.wrote }
    recorder.go:95    func (r *ResponseRecorder) HeaderSnapshot() http.Header {
    recorder.go:110   func (r *ResponseRecorder) WriteHeader(code int) {
    recorder.go:120   func (r *ResponseRecorder) Write(b []byte) (int, error) {
    recorder.go:137   func (r *ResponseRecorder) Flush() {
    recorder.go:143   func (r *ResponseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
    recorder.go:152   func (r *ResponseRecorder) Push(target string, opts *http.PushOptions) error {

The embedded field is the `http.ResponseWriter` interface (line 75), so
deadline setters on the concrete writer are not promoted. `Logging` wraps
every request in this recorder:

    logging.go:16     rec := NewResponseRecorder(resp)
    logging.go:49     rec := NewResponseRecorder(resp)

`compressWriter` has the same gap. Its methods are `Write`,
`compressWriteError`, `writeClassified`, `streamClassified`, `writeBuffered`,
`startCompressAndStream`, `flushPlainAndStream`, `Hijack`, `shouldCompress`,
`Close`, `Flush`, `maybeSniffContentType` and `beginPlainResponse`; it embeds
`responseWrapper`, which itself embeds only the interface
(`wrapper.go:12-17`):

    compress_writer.go:18     type compressWriter struct {
    compress_writer.go:19         responseWrapper
    compress_writer.go:197    func (w *compressWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
    compress_writer.go:259    func (w *compressWriter) Flush() {

A package-wide search for `func (...) Unwrap()` over non-test files at v1.9.1
returns no match, so no other wrapper in the root module repairs the chain
either.

## Suggestion

Add to both types:

    func (r *ResponseRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
    func (w *compressWriter) Unwrap() http.ResponseWriter    { return w.ResponseWriter }

`responseWrapper` stores the wrapped writer as its embedded `ResponseWriter`
field (`wrapper.go:12-17`), so `compressWriter` can return `w.ResponseWriter`
the same way. Document that `http.ResponseController` now passes through both
middlewares.

## Reproduction or test sketch

    type deadlineWriter struct{ http.ResponseWriter }
    func (w deadlineWriter) SetWriteDeadline(time.Time) error { return nil }

    h := Logging(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(time.Minute))
        // v1.9.1: err is http.ErrNotSupported; expected after the fix: nil
    }))
    h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))

The same handler behind `Compression` fails the same way through
`compressWriter`.

State: READY TO FILE
