<!-- title: Missing live updates: document title, degraded banner and relative Last synced stay stale until page reload -->
## Symptom

Several page-shell values are rendered once by `page()` and never patched by SSE:

- Browser tab title `<title>EMEET PIXY — { s.Camera }</title>` (`templates.templ:87`) keeps the old camera mode after privacy/tracking changes.
- The degraded banner (`templates.templ:111-116`) is only rendered if `s.Degraded` at page load; runtime degradation changes or clearing never update it live.
- Relative `Last synced` is computed server-side once with `humanize.Time` (`handlers.go:63-69`, used at `handlers.go:137`), so it only updates when a broadcast happens or the page reloads.

## Root cause (source)

`page()` includes the title and dashboard banner, while `handleEvents`/action handlers patch only `statusPanel`, `deviceBadge` and `previewStage`. There is no morph target for the degraded banner (it may not exist yet when the page is healthy), and no script updates `document.title` or client-side relative time.

## Design

- [ ] Patch a stable `#degraded-region` container on every broadcast/action instead of conditionally rendering a non-morphable banner
- [ ] Update `document.title` via a DataStar signal/script or patched title element when camera state changes
- [ ] Either emit a machine timestamp and format relative time client-side, or refresh it periodically/over SSE
- [ ] Add tests for title and degraded-banner live updates

## To verify

- Go SSE specs assert degraded-region patch on degradation change
- Browser/unit check shows tab title changes from tracking -> privacy without reload
- Relative time does not remain stuck after minutes without state broadcasts

💘 Generated with Crush
