<!-- title: Split-brain: partial PIXY enumeration (video present, hidraw missing) is never re-probed by autoManage -->
## Symptom

During USB enumeration/re-enumeration the PIXY can be visible as video-only for a while, or have a hidraw node that is still inaccessible. `autoManage` only re-probes when `videoDev == ""` (`auto.go:106-123`), so once `/dev/video0` exists the daemon never retries the missing or inaccessible HID half. The device stays in a partial state (`online=true`, `controllable=false`) with no automatic recovery until another uevent or a manual `probe`.

Observed on the 2026-12-17 replug in the journal at 11:53:25:

```text
partial PIXY device: hidraw found but no video model=PIXY hidraw=/dev/hidraw7
video device present but not accessible — install the udev rules (NixOS module) or add your user to the required group device=/dev/video0
```

## Root cause (source)

`auto.go:106`:

```go
if videoDev == "" {
	d.mu.Lock()
	d.applyProbeResultLocked(d.deps.probeDevices(d.config.ExtraProductIDs))
	videoDev = d.videoDev
	d.mu.Unlock()
	d.broadcastStateChanged()

	if videoDev == "" {
		return
	}
	d.reconcileOnDeviceAppear(ctx)
} else {
	d.retryPendingCameraReassert(ctx)
}
```

A present video node short-circuits the re-probe path even when `hidrawDev` is empty or the hidraw/video node is still permission-denied. The 2026-12-17 hotplug fix in `main.go` only triggers reconcile when both nodes are present on a uevent; it does not add a polling recovery path for a missed/coalesced uevent.

## Design

- [ ] Re-probe when `videoDev == ""` OR `hidrawDev == ""` (or `!presence.Controllable`) in `autoManage`, with rate limiting to avoid a sysfs scan every 2s forever
- [ ] Trigger reconcile once the partial device becomes fully controllable
- [ ] Decide whether the permission-denied warning should remain rate-limited but the probe should keep retrying
- [ ] Add eventLoop/autoManage seams tests for video-only -> hidraw arrival and hidraw-only -> video arrival

## To verify

- `TestAutoManage_PartialDeviceReprobesUntilControllable` covers both enumeration orders
- `TestAutoManage_PartialDeviceDoesNotSpamProbe` pins the rate limit
- Full race suite + lint green

💘 Generated with Crush
