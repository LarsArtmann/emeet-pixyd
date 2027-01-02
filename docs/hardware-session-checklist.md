# Wired hardware session checklist

One sitting at the desk with the EMEET PIXY attached closes every open TODO row that needs the real device. Work the sections top to bottom; one command block per row. Each section gives the commands, the expected observation, the decision rule, and the doc that takes the verdict. Verdict vocabulary: VERIFIED (observed on hardware), REFUTED (contradicted), ASSUMED (write down what remains). Evidence grades are the map doc §3.5a scale: `assumed` → `statically-evidenced-Beta.25` → `statically-evidenced-2.0.3` → `hardware-verified`.

## Safety

- ONE reader owns the hidraw fd. The daemon OR a test OR a scratch probe, never two: a competing reader steals reports and mispairs every answer. Drain until 200 ms of quiet before each write.
- Never flash firmware. The daemon's firmware check is display-only; keep it that way.
- Privacy trap: arriving at tilt ≤ −85° covers the lens and eats mode writes for up to 3 s. Park the head elsewhere (`emeet-pixyd tilt 0`) before any mode test.
- Restore privacy at the end and restart the service.

## Before you start

```bash
emeet-pixyd status                        # record the starting camera mode
emeet-pixyd device                        # firmware version word: the sn= line equals USB bcdDevice (0x2004 on the desk PIXY 4K)
# stop the daemon before every direct-HID section (go test opens the hidraw fd).
# unit name: check which applies on this host — the NixOS module installs
# systemd.user.services.emeet-pixyd, packaging ships emeet-pixyd.service.
systemctl --user stop emeet-pixyd
```

Go commands run inside `nix develop` with `GOWORK=off`. Daemon CLI sections need the daemon RUNNING again (`nix develop -c env GOWORK=off go run .` in a terminal, or the service). Sections marked "daemon stopped" must not run while it holds the fd.

## Row 399: framed-SET verdicts

Master sends every V2 SET unframed via `sendV2Set` (`motor.go`). Framed = insert the payload length twice as a big-endian u16 at bytes 4..7, payload at offset 8 (map doc §3.5a). Fork PR #9 proved this for the gesture SET alone: framed honored, the same payload unframed acked and ignored. The SETs to audit (heads from `internal/pixy/v2head.go`):

- target-track `09 04 01 01` + `[mode u8][f32×3]` (13 bytes) — `setTargetTrack`
- motor speed `09 63 01 03` + `[motor u8][speed f32 LE]` — `setMotorSpeed`
- motor position `09 63 01 01` + `[motor u8][pos f32 LE]` — `setMotorPos`
- preset position `09 63 01 19` + `[slot u8]` — `setMotorPresetPos` (preset push's last step)
- gesture `09 04 02 00` + `[2, enabled]` — framed form already hardware-verified; use it as the control

Camera-mode writes are exempt (optical evidence since 2026-10-01). Unframed half, daemon running:

```bash
emeet-pixyd tracking face      # 09 04 01 01 unframed
emeet-pixyd speed pan 30       # 09 63 01 03 unframed
emeet-pixyd preset save demo
emeet-pixyd preset push demo   # 09 63 01 01 ×3 then 09 63 01 19, all unframed
```

Framed half, daemon stopped: no test in the tree sends raw framed SETs — a scratch probe is needed; `pixy.V2FramedReport` (the row's unblocked half) is the intended vehicle. Expected observations and the readback that proves each SET: gesture — GET `09 04 02 01` byte at offset 9 flips 0/1 (known-good); preset position — GET `09 63 01 17` + slot leaves the constant `20` or the SET echo carries `[slot][mode][pan][tilt][zoom]`, and `emeet-pixyd preset pull` lists `hw-<slot>`; motor position — the head visibly moves and `emeet-pixyd status` shows the new pan/tilt (V4L2 answers the commanded target within ~100 ms on this firmware); motor speed — behavioral, a pan move at speed 5 vs 120 differs visibly; target-track — optical only (GET_TARGET_TRACK is silent and the V1 word reads `03` in idle AND tracking), face-follow on vs off.

Decision: unframed honored → VERIFIED, keep `sendV2Set` for that head. Unframed ignored + framed honored → move that SET to `pixy.V2FramedReport`, make the simulator reject unframed payloads, close the row when all are moved. Nothing honored → ASSUMED, name the missing probe. Update map doc §3.5a per-head rows, TODO row 399, FEATURES.md (any behavior change).

## Row 139: battery/charge verdict

Daemon stopped. `TestIntegration_BatteryProbe` sends the read-only heads `09 00 00 02` (battery) and `09 00 00 06` (charge), never mutates state, restores privacy at the end.

```bash
nix develop -c env GOWORK=off go test -tags=integration -run TestIntegration_BatteryProbe -v .
```

Expected: so far both stay silent past 1.2 s (2026-10-01 and 2026-12-22). If one answers: 32-byte frame, head echo first, payload u8 percent at offset 8 (battery) or ChargeSta `{1,2}`=charging (charge). Decision: answered → close the row, wire the battery surfaces for real, record the payload grade `hardware-verified`. Silent again → record REFUTED for this firmware word in map doc §3.5a "Never answered" list and TODO row 139; surfaces stay degrade-by-omission. Cross-check while the daemon runs: `emeet-pixyd battery`.

## Row 138: speed unit and clamp limit

Daemon running. Both speed GETs answer value-less in this build (`09 63 01 03` + motor → 9 zero bytes; `09 03 01 13` + motor → constant `20`), so the unit is decided behaviorally:

```bash
emeet-pixyd speed pan 5
emeet-pixyd pan 60;  sleep 8   # time the travel
emeet-pixyd speed pan 120
emeet-pixyd pan -60; sleep 8   # compare travel time
```

Expected: the second move is faster, slower, or identical. Decision: observable difference → the speed SET reaches the motor; step the value up until motion stops increasing or the firmware ignores it — that value is the clamp limit and web slider max (unit: record which fits, deg/s is still an assumption). No difference at any value → unit and limit remain unknown — record ASSUMED, keep the command-layer sanity clamp. Update map doc §3.5a MotorSpeed rows, TODO row 138, FEATURES.md speed row.

## Row 141: preset slot count and answer shape

Daemon running. Slots 1..8 are the daemon's assumed cap (`maxHardwarePresetSlots`); the GET answers mode-only constant `20` so far, count unknown.

```bash
emeet-pixyd preset save home-a
emeet-pixyd preset push home-a
emeet-pixyd preset pull --dry-run    # report-only sweep, slots 1..8
emeet-pixyd preset pull
emeet-pixyd preset list              # live round-trip: hw-<slot> entries match
```

Expected: the pushed slot turns occupied (mode byte leaves `20`, or its SET echo carries the full `[slot][mode][pan][tilt][zoom]` shape) and pull reads it back. Then sweep past 8: slots 9..16 need a scratch probe sending GET head `09 63 01 17` + slot byte (daemon stopped; no tree test does this). Decision: highest slot that answers meaningfully → set `maxHardwarePresetSlots` to it. A captured SET echo with the full shape → pin that shape `hardware-verified`. GET stays constant `20` even after a successful push → mode-only confirmed, SET-echo acquisition stays Lars's Q1 call. Update map doc §3.5a PresetPosMode rows, TODO row 141, FEATURES.md preset row.

## Row 150: MotorType and DefaultPosMode values

Daemon stopped. `MotorType` 0/1/2 = pan/tilt/zoom is an assumption; readbacks carry no value, so pin it by motion: a scratch probe sends SET `09 63 01 03` + `[motorByte][f32 LE speed]` for motorByte 0, 1, 2 and you watch WHICH axis moves. `DefaultPosMode` rides `09 03 01 14` (power-on default): send the SET (answered 13 zero bytes on 2026-12-22), then unplug/replug power and watch where the head parks.

```bash
nix develop -c env GOWORK=off go test -tags=integration -run TestIntegration_BatteryProbe -v .   # read-only motor-head shape first
# scratch probe: motorByte 0/1/2 over 09 63 01 03, then 09 03 01 14, then replug
```

Expected: each motor byte moves exactly one axis; after replug the head parks at the written default. Decision: axis-per-byte observed → `MotorType` VERIFIED (only the constants change if the order differs). Park position matches the write → `DefaultPosMode` honored; semantics undecoded → ASSUMED with the usbmon fallback (official app capture, Lars's Q3). Update `internal/pixy/v2head.go` evidence comments, map doc §3.5a MotorType note, TODO row 150.

## Row 140: tracking variants reach the camera?

Daemon running. The variant SET is `09 04 01 01` + `[mode u8][f32×3]`; GET_TARGET_TRACK never answers and the V1 word reads `03` in idle AND tracking, so optics are the only readback.

```bash
emeet-pixyd tilt 0
emeet-pixyd tracking face      # point a face at the lens: does it follow?
emeet-pixyd tracking fullbody  # a body in frame: does it follow?
emeet-pixyd tracking halfbody  # a torso: does it follow?
emeet-pixyd idle
```

Expected per variant: the camera tracks that target class, or nothing changes. Decision: behavior changes per variant → the SET reaches the camera, close the row (record whether reconcile should re-assert the variant after power cycles). No change at any variant → the SET is likely dropped like the unframed gesture was — fold into row 399's framed audit, record ASSUMED, keep sync NOT re-reading TrackMode. Update map doc §3.5a TargetTrackMode rows, TODO row 140.

## Row 166: the bundle checklist

One session closes the bundle; every sub-item has a section here: battery/charge → row 139 (§ above); `MotorType` + `DefaultPosMode` + iface echo + bytes 4..7 → row 150; speed unit + limit → row 138; panel honesty for the transient trap cover (lens covered while believed=tracking at tilt ≤ −85) → row 322's optical suite gives the luma data, then decide the panel display; preset slot sweep + shape → row 141; live round-trip → row 141's block above; online screenshots → row 129. Already DONE and not re-run: V1 mode-query decode, zoom settle timing.

```bash
nix develop -c env GOWORK=off go test -tags=integration -run TestIntegration_TiltPrivacyTrap -v .   # trap-cover evidence for the panel decision, daemon stopped
```

Decision: every sub-item has a verdict in the table below → close row 166. Update TODO row 166 and its five sub-rows.

## Row 247: hotplug end-to-end

The daemon must RUN — stop the service, run it manually with debug, then plug and unplug the PIXY.

```bash
# terminal 1 (service stopped)
EMEET_PIXYD_DEBUG=1 nix develop -c env GOWORK=off go run .
# terminal 2 — plug the camera in, then unplug; watch timestamps
journalctl --user -t emeet-pixyd -f | grep --line-buffered uevent
```

Expected: the `uevent` debug line (action/subsys/devpath) fires from the netlink frame within ~1 s of plug AND unplug, and the re-probe lands within ~1 s (`emeet-pixyd status` flips online/controllable). Decision: both directions inside ~1 s → close the row; late or one-directional → record what fired and when. Update TODO row 247, FEATURES.md hotplug row.

## Row 322: litBaseline dark-room retry

The retry lives in the suite's own helper (`litBaseline`, `integration_privacy_hardware_test.go`): baseline luma < 60 → run `track`, wait, retry; still dark → skip with "too dark". Daemon stopped. Run the optical suite twice — once lit, once with the lights off:

```bash
nix develop -c env GOWORK=off go test -tags=integration -run 'TestIntegration_PrivacyTrapRecovery|TestIntegration_PrivacyTrapTimingRace|TestIntegration_PrivacyTrapBoundaries' -v .
```

Expected lit: baseline ≥ 60, no "baseline retry" step. Dark: the retry step logs, then either recovers (≥ 60) or the skip line. Decision: retry observed recovering → keep it, record the observation in TODO row 322 and close (it is hardware-only, no unit test can pin it). Retry never helps → drop it as dead code. Update TODO row 322.

## Row 219: manual browser MJPEG pass

Daemon running, camera NOT in privacy (privacy answers 503 on the stream). Then a real browser against the httputil stack:

```bash
emeet-pixyd idle
curl -sS -D - -o /dev/null --max-time 10 http://127.0.0.1:8090/api/stream || true
```

Expected from curl: `200`, `Content-Type: multipart/x-mixed-replace`, `Cache-Control: no-store` (exit 28 on max-time is the point). Expected in the browser at `http://127.0.0.1:8090/`: the preview decodes as moving video, the snapshot button returns a frame, no console errors. Decision: decoded frames + correct headers in the devtools network tab → close the row; frozen frame or a header/CSP miss → record it. Update TODO row 219, FEATURES.md streaming row.

## Row 129: online screenshots

Daemon running, tracking active, live MJPEG in the preview. The offline shots exist; only the ONLINE retake remains, into `website/public/screenshots/`.

```bash
emeet-pixyd track
# system chromium (NixOS: point at the system Chromium binary)
chromium --headless=new --window-size=1440,900  --screenshot=website/public/screenshots/webui-viewport.png http://127.0.0.1:8090/
chromium --headless=new --window-size=1440,1600 --screenshot=website/public/screenshots/webui-panel.png http://127.0.0.1:8090/
```

Expected: both shots show the panel with a live tracking preview (a black preview means the shot beat the first MJPEG frame — retake from a real browser capture). Then crop the panel image and take the video poster per the row. Decision: shots deployed → close the row. Update `website/public/screenshots/`, TODO row 129.

## Row 206: Piko Dual checks (only if such a device is at hand)

Daemon running first, then stopped for the suite. Piko Dual is `328f:0101`, classified from the app's device matrix, never hardware-verified.

```bash
lsusb | grep 328f:0101
emeet-pixyd device                       # Model line must say Piko Dual
nix develop -c env GOWORK=off go test -tags=integration -run 'TestIntegration_DeviceProbed|TestIntegration_HIDTrackingToggle|TestIntegration_AudioCycle|TestIntegration_PTZRoundTrip|TestIntegration_BatteryProbe' .
# V4L2 limits, daemon running: pan ±150, tilt ±90, zoom 100-150 (PIXY values — confirm or contradict)
```

Expected: every surface a PIXY has — mode writes, PTZ moves + limits, audio/gesture writes, battery + identity GETs. Decision: all surfaces work → keep the PIXY-family classification, drop the Experimental label. Any surface contradicts → demote the PID, record which one. No device at hand → leave the row open. Update TODO row 206, the Piko Dual ADR, map doc §3.5a with the new PID's answers.

## Row 368: audio mode setter — does the config+commit pair reach the camera?

Daemon running. The instrument is the daemon's own hardware readback: `sync` adopts audio from hardware (readback rides head `09 05 00 04`), so a write that did not land flips back.

```bash
emeet-pixyd audio nc
emeet-pixyd sync
emeet-pixyd status          # audio line
# repeat with live and org
```

Expected per row 368's evidence: the config+commit write is ineffective on word `0x2004` — after `sync`, status shows the hardware's real mode, not the one you set. Decision: status keeps the set mode after sync → the write lands, close the audio half. Status shows a different mode → REFUTED; the fix is the single-report form `09 05 00 03` payload `1/2/3` (mapping unknown — this session decides), like the gesture fix. Gesture half: already fixed in fork PR #9, rides upstream PRs #63/#64 (row 398) — not re-tested here. Update map doc §3.5a audio rows, TODO row 368.

## Record the verdicts

Fill one line per command head during the session; grade per map doc §3.5a scale.

| Row | Sent (head bytes) | Answered (bytes or timeout) | Verdict (VERIFIED / REFUTED / ASSUMED) | Evidence grade to write | Follow-up |
| --- | --- | --- | --- | --- | --- |
| 399 | `09 04 01 01` + mode+3×f32, unframed then framed | | | | |
| 399 | `09 63 01 03` + motor+speed f32, unframed then framed | | | | |
| 399 | `09 63 01 01` + motor+pos f32, unframed then framed | | | | |
| 399/141 | `09 63 01 19` + slot, echo shape | | | | |
| 399 | `09 04 02 00` + `[2,enabled]` framed (control) | | | | |
| 139 | `09 00 00 02` battery | | | | |
| 139 | `09 00 00 06` charge | | | | |
| 138 | `09 63 01 03` + motor — readback shape, then travel-time behavior | | | | |
| 141 | `09 63 01 17` + slot, slots 1..16 | | | | |
| 150 | `09 63 01 03` + motorByte 0/1/2 — which axis moves | | | | |
| 150 | `09 03 01 14` power-on default + replug park position | | | | |
| 140 | `09 04 01 01` variants face/fullbody/halfbody — optical | | | | |
| 368 | `09 05 00 04` readback after each audio write | | | | |
| — | `09 01 00 04` SN (version word, equal to bcdDevice) | | | | |

Close-out: update map doc §3.5a rows with the grades, tick the TODO rows, touch FEATURES.md where behavior changed, restart the service, and confirm `emeet-pixyd privacy` left the lens covered.
