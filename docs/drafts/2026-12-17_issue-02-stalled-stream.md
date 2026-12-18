<!-- title: Split-brain: stalled MJPEG client can pin streamSema, ffmpeg and the camera indefinitely -->
## Symptom

A paused/stalled client receiving `/api/stream` can leave `writeFrames` blocked inside `responseWriter.Write` (`stream.go:321`). The server has no `WriteTimeout` by design (`httpWriteTimeoutDisabled` in `main.go`), so the handler cannot reach its privacy check at the top of the loop (`stream.go:294`) or return on cancellation while blocked. `cleanupFFmpeg` never runs, `ffmpeg` stays blocked writing its pipe, and `streamSema` stays acquired, so every new viewer gets `503 [infrastructure:stream.in_use] stream already in use`.

Observed live on the old binary during the 2026-12-17 investigation: an `ffmpeg` PID stayed 20+ minutes in `anon_pipe_write`, ignored `SIGTERM`, and only `SIGKILL` released it; `curl /api/stream` meanwhile answered 503.

## Root cause (source)

`stream.go:279-335`:

```go
for {
	select {
	case <-ctx.Done():
		return
	default:
	}

	if s.daemon.cameraIsPrivacy() {
		return
	}

	frame, frameErr := extractJPEGFrame(br, &buf)
	...
	s.daemon.lastFrame.Set(frame)
	...
	_, writeErr := responseWriter.Write(frame)
	if writeErr != nil {
		return
	}
```

The privacy check only runs between frames; while `Write` blocks on a slow client it is unreachable. `extractJPEGFrame` can likewise block on a stalled ffmpeg pipe after the first-frame timeout window.

## Design

- [ ] Give each stream handler a cancelable context that is canceled when the daemon enters privacy (or on every state broadcast/state-change notification), so a blocked writer's connection/handler is torn down promptly
- [ ] Ensure `cleanupFFmpeg` runs on that cancellation and that `streamSema` is released
- [ ] Consider a bounded write/cancel strategy for MJPEG distinct from the SSE `WriteTimeout: 0` requirement
- [ ] Add a test with a blocking `ResponseWriter` that flips privacy and asserts handler exit, ffmpeg cleanup and semaphore release

## To verify

- New blocked-writer privacy test passes under `-race`
- Repeated stalled-client reproduction no longer leaves ffmpeg or `streamSema` held
- Existing SSE/MJPEG contract tests stay green

💘 Generated with Crush
