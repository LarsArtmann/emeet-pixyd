<!-- title: Silent camera re-assert retry window: UI can say Privacy while the hardware write is still failing -->
## Symptom

If the device-appear camera write fails (`reassertCameraModeLocked` at `device.go:490`), the daemon only logs an error and sets `cameraReassertPending=true` (`device.go:445`). `autoManage` retries every tick (`auto.go:126`, `device.go:451`), but nothing surfaces the pending mismatch in `/api/status`, `/api/health`, the web UI, Waybar or metrics. During the retry window the UI keeps highlighting Privacy while the physical lens may still be open, and only the journal reveals it.

## Root cause (source)

`device.go:449-467`:

```go
func (d *Daemon) retryPendingCameraReassert(ctx context.Context) {
	d.mu.RLock()
	pending := d.cameraReassertPending
	hidraw := d.hidrawDev
	d.mu.RUnlock()

	if !pending || hidraw == "" {
		return
	}

	if err := d.reassertCameraModeLocked(ctx); err != nil {
		slog.Debug("reconcile: camera re-assert retry failed", "error", err)

		return
	}

	slog.Info("reconcile: camera mode re-asserted on retry")
}
```

The flag exists only in memory under `d.mu` and is not projected into `statusSnapshot`, degraded reasons or metrics. The server-side media guard (`stream.privacy`) prevents remote frames, but physical privacy is still unverified until the write succeeds.

## Design

- [ ] Expose the pending/mismatch state as a degraded reason or additive status field (decide public contract carefully) and a web banner/toast plus Waybar tooltip indicator
- [ ] Add a metric/counter for re-assert attempts, failures and pending duration
- [ ] Rate-limit repeated retry failure logs while keeping the first failure loud with mode/device context
- [ ] Clear the surfaced state on successful write and test both directions

## To verify

- Unit test drives failed reconcile -> status/health shows mismatch/pending -> retry success clears it
- `/api/status` contract and widget docs updated if a field is added
- Race suite + lint green

💘 Generated with Crush
