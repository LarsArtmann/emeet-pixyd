<!-- title: Split-brain race: initial /api/events patch skips badge/preview, so page-render vs SSE state drift stays stale -->
## Symptom

The page server-renders the header badge and preview stage from the status at request time. On `/api/events` connect, `handleEvents` patches only `#status-panel` (`handlers.go:322`) and computes `lastPreview` from that status without sending `deviceBadge` or `previewStage` (`handlers.go:326`). If the daemon state changes between the page render and the SSE subscription, the initial event can carry a panel that says `privacy` while the browser still has the previously rendered live preview/badge, and the level-triggered broadcaster does not replay the missed change. The preview stays stale until a later broadcast or reload.

## Root cause (source)

`handlers.go:315-343`:

```go
ch := s.daemon.broadcaster.Subscribe()
...
status := s.getWebStatusWithPTZ(request.Context())
if err := sse.PatchElementTempl(statusPanel(status)); err != nil {
	return
}

lastPreview := previewKeyOfStatus(status)
for {
	...
	if key := previewKeyOfStatus(refreshed); key != lastPreview {
		if !patchDeviceStage(sse, refreshed) {
			return
		}
		lastPreview = key
	}
}
```

The initial patch assumes the page DOM already matches `status`; that is not guaranteed when state changes between HTTP page render and the SSE connection.

## Design

- [ ] Send `deviceBadge` + `previewStage` on the initial SSE patch as well, or carry the rendered preview key in the page/SSE handshake and reconcile on mismatch
- [ ] Verify the MJPEG `<img>` is not reloaded on identical morphs (idiomorph skips unchanged attributes; test in a real browser)
- [ ] Add a test that mutates camera/online state between page render and SSE connect and asserts badge/preview are corrected

## To verify

- New Go spec covers page-render -> state-change -> SSE initial patch without stale preview
- Existing SSE event-count tests are updated deliberately if the initial event grows
- Browser check confirms no stream reload when stage content is unchanged

💘 Generated with Crush
