<!-- title: Tech debt: queryTracking is runtime-unused and the V1/V2 mode readback (#166) is still undecoded -->
## Symptom

After the 2026-12-17 fix, runtime camera control never adopts mode from the V1 query (`09 01 01 01`); `queryTracking` (`device.go:272`) is now only referenced by `integration_privacy_hardware_test.go:52` and carries `//nolint:unused`. The underlying hardware question from TODO #166 remains open: on the wired PIXY the V1 query answers constant `0x02` (`0x03` in the privacy-trap state) regardless of the real mode, and the official V2 `V2GetDeviceMode` (`internal/pixy/v2head.go:115`) is not wired or hardware-verified either.

## Root cause (source)

`device.go:267-279` keeps the helper for diagnostics only; `reconcileOnDeviceAppear`/`syncStateLocked` now always call `reassertCameraModeLocked` instead. There is no automated harness pinning what mode queries mean after tracking/idle/privacy/trap transitions, and no documented plan for removing the nolint or wiring V2 readback.

## Design

- [ ] Run a hardware capture session that logs V1 `09 01 01 01` and V2 `09 02 01 00` responses after every mode command and both privacy-trap states
- [ ] Decode the response bytes into a typed parser with tests, or formally decide readback remains write-only until later
- [ ] Replace/retire the `queryTracking` nolint by moving it into the integration harness or wiring the decoded V2 query into diagnostics
- [ ] Record the decision in TODO #166 / ADR and update `sync` docs if readback becomes trustworthy

## To verify

- Hardware diagnostic output attached to the issue/ADR
- Parser unit tests + simulator coverage for the decoded mode query
- `golangci-lint` stays at 0 without an `unused` suppression
- `sync`/reconcile tests pin the chosen readback policy

💘 Generated with Crush
