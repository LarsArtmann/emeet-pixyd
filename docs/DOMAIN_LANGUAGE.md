# Domain Language

A **Ubiquitous Language** for **emeet-pixyd** — shared across users, developers,
and AI agents. Inspired by Domain-Driven Design (DDD).

Every term below means the **same thing** to everyone who reads it. The daemon
code (`internal/pixy/`) is the source of truth for these definitions.

## Glossary

| Term             | Definition                                                                                                                                                                                                        | Context / Where used                                                                         |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| PIXY              | The EMEET PIXY dual-camera AI webcam (USB `328f:00c0`) and its 2K variant (`328f:0118`). The hardware this daemon was built on.                                                                                    | Product name, udev rules, probing                                                             |
| Piko Dual         | The EMEET Piko Dual AI webcam (USB `328f:0101`), a PIXY Family member. Classified from the official app's device matrix; hardware verification pending (#206).                                                     | `pixy.ModelPikoDual`, model.go                                                                |
| PIXY Family       | Devices speaking the reverse-engineered PIXY HID protocol — the only devices the daemon controls: PIXY, PIXY 2K, Piko Dual.                                                                                        | `pixy.FamilyPIXY`, model.go                                                                   |
| Fixed UVC Webcam | A fixed-lens EMEET webcam (C960 family, C950, C970, S600L) driven entirely by the kernel's standard UVC driver; recognized for clear messaging, never sent vendor HID bytes.                                      | `pixy.FamilyFixedUVC`, probe.go                                                              |
| Device Profile   | What the daemon knows about an EMEET product: display model + family. Resolved from the static registry, then extra IDs, then the fixed-UVC registry.                                                             | `pixy.DeviceProfile`, `ResolveProductID`                                                     |
| Extra Product ID | A user-configured USB product ID (`EMEET_PIXYD_EXTRA_PRODUCT_IDS`) treated as a PIXY-family variant; displays as `PIXY (PID 0x…)`.                                                                                | `pixy.Config.ExtraProductIDs`                                                                |
| Daemon           | The long-running `emeet-pixyd` background service.                                                                                                                                                                | systemd unit, lifecycle                                                                      |
| Call             | A video call or camera session. Detected when any process opens `/dev/video*`.                                                                                                                                    | Auto-management, call detection                                                              |
| In-Call          | State where the camera device is open by a non-daemon process.                                                                                                                                                    | `State.InCall`, auto.go                                                                      |
| Tracking         | Camera actively following faces via the on-device AI.                                                                                                                                                             | `CameraState`, HID                                                                           |
| Privacy          | Camera lens physically blocked by the hardware shutter.                                                                                                                                                           | `CameraState`, HID                                                                           |
| Idle             | Camera powered on but not tracking and not blocked.                                                                                                                                                               | `CameraState`                                                                                |
| Offline          | No PIXY video device detected — a **connectivity observation**, not a camera mode. Never persisted as user intent; surfaced as a display value (`camera=offline` on the CLI line) and via `Online=false`.         | `CameraState` (display only), `devicePresence.Online`                                        |
| Intent           | The user's **desired** camera mode (`idle`/`tracking`/`privacy`) — the only thing `State.Camera` holds. Survives unplug/replug because connectivity is observed separately.                                       | `State.Camera`, `CameraState.ValidDesired()`, ADR `2026-10-01_camera-intent-vs-connectivity` |
| Connectivity     | Whether the hardware is present: `Online` = video node exists (frames possible), `Controllable` = HID node exists (vendor commands deliverable). Observed at runtime, never persisted.                            | `devicePresence`, `presence()`, `/api/status`                                                |
| PTZ              | Pan / Tilt / Zoom — the motorized camera position axes.                                                                                                                                                           | `Axis`, `PTZValues`, ptz.go                                                                  |
| Preset           | A named, saved PTZ position that can be recalled later.                                                                                                                                                           | `PresetMap`, state.json                                                                      |
| Snapshot         | A single still JPEG frame captured from the live stream.                                                                                                                                                          | `/api/snapshot`, stream.go                                                                   |
| Debounce         | N consecutive polling cycles required before a state transition is committed.                                                                                                                                     | `DebounceCount`, auto.go                                                                     |
| Probe            | Scan sysfs (`/sys/class/video4linux`, `/sys/class/hidraw`) to find the PIXY.                                                                                                                                      | `probeDevices()`, probe.go                                                                   |
| Unsupported Hint | The actionable message emitted when an EMEET device is recognized but not controllable (fixed UVC or unknown PID): why, plus the opt-in or report path.                                                           | `pixy.UnsupportedDeviceHint`, device/probe cmds                                              |
| Hotplug          | USB plug/unplug event detected via netlink uevent, triggering a re-probe.                                                                                                                                         | uevent.go                                                                                    |
| Reconcile        | Aligning belief and hardware when the device (re)appears: fresh installs (no persisted intent) adopt hardware; otherwise the persisted camera mode is re-asserted.                                                | `reconcileOnDeviceAppear`, `persistedIntent`, device.go                                      |
| HID              | Human Interface Device protocol over `/dev/hidraw*` used for camera control.                                                                                                                                      | hid.go                                                                                       |
| Config + Commit  | The two-phase HID write: a 9-byte config report followed by a 4-byte commit report.                                                                                                                               | hid.go, 200ms inter-report delay                                                             |
| V2 Head          | The official single-report command frame: `[0x09, iface, category, cmd]` — no commit pair. Motor sets route the iface byte to `0x63`.                                                                             | `internal/pixy/v2head.go`, motor.go                                                          |
| Motor Slot       | A hardware preset position stored in the camera's motor MCU (not in state.json); mirrors of named presets land here via `preset push`, and sweeps land back as `hw-N` presets via `preset pull`.                  | `preset push`/`pull`, motor.go                                                               |
| Circuit Breaker  | HID failure tracker: 3 consecutive failures trigger a device re-probe.                                                                                                                                            | device.go                                                                                    |
| Tracking Variant | The tracking target mode: `none`, `face`, `halfbody`, or `fullbody`. Persisted in state.json; the web picker shows the persisted variant.                                                                         | `pixy.TargetTrackMode`, tracking cmd                                                         |
| Battery Surface  | The battery/charge readout (command, status, Waybar, web row); degrades by omission when the device doesn't answer.                                                                                               | `battery` cmd, waybar.go, TTL cache                                                          |
| Early Abort      | The `preset pull` stop condition: the sweep ends after 3 consecutive unreadable slots (one success resets the counter); the summary names the truncation so a partial sweep is never mistaken for a complete one. | `presetPullMaxConsecutiveFailures`, commands.go                                              |
| Dry Run          | The report-only `preset pull --dry-run` mode: identical slot queries and accounting, but nothing is stored, persisted, or broadcast.                                                                              | `preset pull --dry-run`, commands.go                                                         |
| PipeWire Source  | The PIXY microphone as a PipeWire audio source, switched via `wpctl`.                                                                                                                                             | process.go, `SourceID`                                                                       |
| Waybar           | Status-bar integration producing JSON for a custom Waybar module.                                                                                                                                                 | waybar.go                                                                                    |

## Entities

Objects with identity and lifecycle.

| Term   | Definition                                                                  | Identity / Lifecycle                                          |
| ------ | --------------------------------------------------------------------------- | ------------------------------------------------------------- |
| Daemon | The running process owning the device, web UI, socket, and polling loop.    | Started by systemd; runs until signal/shutdown                |
| State  | The persisted runtime state of the daemon (camera mode, audio, presets...). | Persisted in `state.json`; schema-versioned (`SchemaVersion`) |
| Preset | A named PTZ position saved in state, recalled by name.                      | Created/loaded/deleted by name; max 16 (`MaxPresets`)         |

## Value Objects

Immutable objects defined by their attributes.

| Term        | Definition                                                          | Type / Values                                                |
| ----------- | ------------------------------------------------------------------- | ------------------------------------------------------------ |
| CameraState | The operating mode of the camera lens/AI. `offline` is a display/connectivity value only — never persisted as intent (`ValidDesired()` excludes it). | `idle` \| `tracking` \| `privacy` \| `offline` (display) |
| AudioMode   | The microphone noise-cancellation strategy.                         | `nc` \| `live` \| `original`                                 |
| AutoMode    | The automatic camera-management strategy applied on call start/end. | `off` \| `full` \| `tracking-only` \| `privacy-only`         |
| Axis        | A PTZ axis name (branded type to prevent string mixing).            | `pan` \| `tilt` \| `zoom`                                    |
| PTZValues   | The pan/tilt/zoom position triple.                                  | `PTZValues{Pan, Tilt, Zoom int}`                             |
| Range       | An inclusive `[Min, Max]` limit for one PTZ axis, with `Clamp()`.   | Pan ±150°, Tilt ±90°, Zoom 100-150× (hardware-verified)      |
| PID         | Branded process ID (phantom-typed, prevents mixing with SourceID).  | `pixy.PID` — used in `/proc` scanning                        |
| SourceID    | Branded PipeWire source ID (phantom-typed).                         | `pixy.SourceID` — used in `wpctl` switching                  |
| Config      | Daemon configuration derived from environment variables.            | `StateDir`, `WebAddr`, `PollInterval`, `DebounceCount`, etc. |

## Events

Things that happen in the domain.

| Event            | When it happens                                         | Effect                                          |
| ---------------- | ------------------------------------------------------- | ----------------------------------------------- |
| Call Start       | Camera device opened by a process (after debounce).     | Tracking + audio + source switch (per AutoMode) |
| Call End         | Camera device released (after debounce).                | Privacy mode (per AutoMode)                     |
| Hotplug (uevent) | USB add/remove for the PIXY.                            | Re-probe devices, update state                  |
| State Changed    | Any mutation to camera/audio/gesture/PTZ/in-call state. | Broadcast to all SSE clients, persist to disk   |

## Commands

Actions the system can perform (via Unix socket, CLI, or web UI).

| Command                  | Effect                                                                           |
| ------------------------ | -------------------------------------------------------------------------------- |
| track / idle / privacy   | Set camera mode via HID.                                                         |
| toggle-privacy           | Switch between tracking and privacy.                                             |
| center                   | Reset pan=0, tilt=0, zoom=100 via V4L2.                                          |
| pan/tilt/zoom \<value\>  | Set a PTZ axis (absolute, or `rel+/-N` for relative).                            |
| audio [mode]             | Set or cycle audio mode (NC → Live → Original → NC).                             |
| gesture-on / off         | Toggle hand-gesture control via HID.                                             |
| auto [mode]              | Set or report the auto-management strategy.                                      |
| preset save/load/delete  | Manage named PTZ presets.                                                        |
| preset push              | Mirror a named preset into a hardware motor slot (moves the physical camera).    |
| preset pull              | Sweep hardware motor slots back into `hw-N` presets (read-only on the hardware). |
| speed \<axis\> \<value\> | Set motor speed over HID (axis: pan, tilt, zoom).                                |
| tracking \<variant\>     | Set the tracking variant (face, halfbody, fullbody).                             |
| battery                  | Report battery/charge when the device answers.                                   |
| sync                     | Query hardware via HID, reconcile daemon state.                                  |
| probe                    | Re-scan sysfs for the PIXY.                                                      |
| status / device          | Report current state / device paths.                                             |
| waybar                   | Emit JSON for a Waybar module.                                                   |

## Bounded Contexts

| Context          | Description                                                                 | Boundary                              |
| ---------------- | --------------------------------------------------------------------------- | ------------------------------------- |
| Camera Control   | HID-driven lens/AI behavior (tracking, privacy, audio, gesture).            | hid.go, device.go                     |
| PTZ / Position   | V4L2-driven motor control (pan, tilt, zoom, presets, readback).             | ptz.go, v4l2 via `v4l2-ctl`           |
| Auto-Management  | Call detection + state transitions driven by `/proc` scanning and debounce. | auto.go, process.go                   |
| Web UI           | HTTP/DataStar/SSE presentation layer and user interactions.                 | handlers.go, templates.templ, static/ |
| Persistence      | Schema-versioned JSON state, atomic write, socket IPC.                      | state.go, socket.go                   |
| Device Discovery | sysfs probing and netlink hotplug.                                          | probe.go, uevent.go                   |

---

> **How to use this file:**
>
> - Keep terms concise — one clear sentence per definition
> - Update when new domain concepts emerge
> - Use these terms consistently in code, docs, and conversations
> - When in doubt about a word's meaning, check here first

## Anti-Language (words this repo deliberately does NOT use)

| Banned                            | Say instead                                  | Why                                                                                       |
| --------------------------------- | -------------------------------------------- | ----------------------------------------------------------------------------------------- |
| offline (persisted as intent)     | connectivity observation, `devicePresence.Online` | Glossary: offline is a connectivity observation, not a camera mode; `ValidDesired()` excludes it. |
| connectivity (persisted)          | runtime observation via `presence()`/`/api/status` | Glossary: Connectivity is observed at runtime, never persisted.                           |
| vendor hid (bytes to a fixed uvc camera) | standard UVC driver only                | Glossary: fixed UVC webcams are never sent vendor HID bytes.                              |
