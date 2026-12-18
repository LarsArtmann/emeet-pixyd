<!-- title: Missing freshness: /api/snapshot can serve an old cached frame indefinitely while online with no active stream -->
## Symptom

`GET /api/snapshot` returns `lastFrameCache.Get()` whenever the device is online and not in privacy (`stream.go:53-71`). The cache is cleared on device removal (`probe.go:374`) and now on entering privacy (`device.go:97`), but it has no age/TTL check and is only refreshed while an MJPEG viewer is actively pumping frames. After a stream ends (or after the camera is moved/room changes with no viewer), `/api/snapshot` can serve an arbitrarily old image while `online=true` and return 200.

Observed rounding out the 2026-12-17 incident: the old daemon kept serving the pre-replug cached JPEG bytes long after the stream stalled and hardware state changed.

## Root cause (source)

`stream.go:53-61`:

```go
func (s *webServer) handleSnapshot(responseWriter http.ResponseWriter, _ *http.Request) {
	if s.daemon.videoDevice() != "" && s.daemon.cameraIsPrivacy() {
		http.Error(responseWriter, errStreamPrivacy.Error(), errorfamily.HTTPStatus(errStreamPrivacy))
		return
	}

	frame := s.daemon.lastFrame.Get()
	if len(frame) == 0 {
		...
	}
```

`lastFrameCache` stores only `data []byte` plus a mutex (`cache.go:15-42`); it has no timestamp or max age.

## Design

- [ ] Record capture time with the cached frame and reject/flag frames older than a defined TTL (or capture a fresh frame for snapshot)
- [ ] Decide whether stale frame should return 503 `stream.no_frame`/new error or trigger a one-shot capture
- [ ] Add tests for fresh frame -> stale after TTL, and no-stream idle snapshot behavior

## To verify

- Unit test advances time past TTL and asserts snapshot refuses stale data
- Snapshot still works with an active stream and the documented contract stays accurate
- Race suite green

💘 Generated with Crush
