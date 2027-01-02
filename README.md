<h1 align="center">
  emeet-pixyd
  <br>
  <sub>Auto-activation daemon for the EMEET PIXY dual-camera AI webcam</sub>
</h1>

<p align="center">
  <strong>A great AI webcam, dumb on Linux — until now. Works with the PIXY and PIXY 2K (Piko Dual experimental):</strong>
  <br>
  face tracking on call start · privacy mode on call end · audio switching · DataStar web UI
</p>

<p align="center">
  <a href="https://emeet-pixyd.lars.software">
    <img alt="Documentation" src="https://img.shields.io/badge/docs-emeet--pixyd.lars.software-8b5cf6?logo=astro">
  </a>
  <a href="https://emeet-pixyd.lars.software/#showcase">
    <img alt="Watch the 38s demo" src="https://img.shields.io/badge/watch_the_38s_demo-emeet--pixyd.lars.software-red?logo=youtube">
  </a>
  <br>
  <a href="https://github.com/LarsArtmann/emeet-pixyd/actions/workflows/go-test.yml">
    <img alt="Go tests" src="https://github.com/LarsArtmann/emeet-pixyd/actions/workflows/go-test.yml/badge.svg">
  </a>
  <a href="https://github.com/LarsArtmann/emeet-pixyd/actions/workflows/nix.yml">
    <img alt="Nix build" src="https://github.com/LarsArtmann/emeet-pixyd/actions/workflows/nix.yml/badge.svg">
  </a>
  <img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go">
  <img alt="Linux only" src="https://img.shields.io/badge/platform-Linux-FCC624?logo=linux">
  <a href="https://www.emeet.com">
    <img alt="EMEET PIXY" src="https://img.shields.io/badge/device-EMEET_PIXY-328f00?logo=usb">
  </a>
  <a href="LICENSE">
    <img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue.svg">
  </a>
</p>

---

## Why

The EMEET PIXY is a great dual-camera AI webcam — but on Linux, you're stuck manually enabling face tracking before calls, switching audio sources, and remembering to enable privacy mode when you're done. **emeet-pixyd automates all of that.**

It watches `/proc` to detect when a video call starts (Zoom, Teams, Google Meet, anything that opens the camera), then:

1. **Activates** face tracking + noise cancellation
2. **Switches** your PipeWire audio source to the PIXY microphone
3. When the call ends, enters **privacy mode** (lens physically blocked)

No setup per app. No browser extension. Works with anything that opens `/dev/video*`.

New here? The docs [Start here](https://emeet-pixyd.lars.software/getting-started/) page picks the right path for your machine.

## Who is this for?

- **Linux users with an EMEET PIXY** who want face tracking and privacy to "just work" on every call.
- **Remote workers** tired of manually enabling tracking before meetings and remembering privacy mode after.
- **NixOS users** who want a declarative, reproducible setup via a single module option.
- **Anyone else on Linux**, Raspberry Pi included: a native package for Debian, Ubuntu, Fedora, Arch, and their derivatives installs the daemon with its udev rules and systemd user unit.
- **Waybar / Quickshell users** who want live camera status (mode, in-call) in their bar.
- **Privacy-conscious users** who want a guaranteed physical lens block whenever no call is active.

## When NOT to use this

Skip this daemon if:

- You don't own a PIXY-family device — the automation targets the EMEET PIXY (`328f:00c0`), PIXY 2K (`328f:0118`), and Piko Dual (`328f:0101`, experimental). Other EMEET webcams (C960, C950, S600, …) are standard UVC cameras that the Linux kernel already drives completely; the daemon recognizes them and says so, but has nothing to automate. See [Supported Devices](#supported-devices). For general webcam tooling, reach for [webcamoid](https://webcamoid.github.io/) instead.
- You're on **macOS or Windows** — this is Linux-only by design (HID hidraw, V4L2, `/proc`, netlink uevents).
- The camera's own tracking toggle is enough for you — if you never forget to enable it, you don't need a daemon.
- You want **cloud or AI features** — everything runs locally and there is no telemetry; the only network activity is one daily GitHub release check, on by default and off with `hardware.emeet-pixy.updateCheck = false` (NixOS) or `EMEET_PIXYD_UPDATE_CHECK=off`.
- You need **multi-vendor webcam management** — this targets one device family. See [Related Tools](https://emeet-pixyd.lars.software/related-tools/) for general-purpose alternatives.

## Supported Devices

### PIXY family (controlled)

These devices speak the PIXY HID protocol and are fully automated:

<!-- emeet-pixyd:controlled-devices:start -->

| Status                                                                                                                       | Device          | USB ID      |
| ---                                                                                                                          | ---             | ---         |
| **Full support**: tracking, privacy, audio, PTZ, presets, battery                                                            | EMEET PIXY      | `328f:00c0` |
| **Full support**: same protocol as the original PIXY                                                                         | EMEET PIXY 2K   | `328f:0118` |
| **Experimental**: same protocol class as the PIXY (official EMEET STUDIO device matrix); PID from #26, not hardware-verified | EMEET Piko Dual | `328f:0101` |

<!-- emeet-pixyd:controlled-devices:end -->

### Recognized, not controlled

Every model below is a fixed-lens webcam that the standard UVC kernel driver handles completely: the daemon recognizes it by USB product ID and names it in the logs, never sends vendor HID bytes to it, and needs no udev rule for it.

<!-- emeet-pixyd:recognized-devices:start -->

| Device                        | USB ID                                                                                                        |
| ---                           | ---                                                                                                           |
| EMEET C960<br />EMEET C960 2K | `328f:003f` / `328f:006d` / `328f:007c` / `328f:008b` / `328f:00a3` / `328f:00e2` / `328f:0121` / `328f:2013` |
| EMEET C950<br />EMEET C970    | `328f:002c` / `328f:002d` / `328f:0073` / `328f:00ba`                                                         |
| EMEET S600L                   | `328f:00ef`                                                                                                   |
| EMEET C960 4K                 | `328f:0093` / `328f:00b6` / `328f:00ec`                                                                       |
| EMEET C960 AF                 | `328f:00a7` / `328f:00ed`                                                                                     |
| EMEET C950 4K                 | `328f:00b4`                                                                                                   |
| EMEET C965                    | `328f:003c`                                                                                                   |
| EMEET C970L                   | `328f:0034`                                                                                                   |
| EMEET S800                    | `328f:009b`                                                                                                   |
| EMEET Nova                    | `328f:0078` / `328f:2015`                                                                                     |
| EMEET Nova 4K                 | `328f:00af` / `328f:00eb`                                                                                     |
| EMEET C60E 4K                 | `328f:00a5` / `328f:00e5` / `328f:00f3`                                                                       |
| EMEET C980 Pro                | `328f:00b3` / `328f:00b7` / `328f:1912`                                                                       |
| EMEET S600                    | `328f:0050` / `328f:006e` / `328f:00ad` / `328f:00d2` / `328f:00e6`                                           |
| Other EMEET devices           | `328f:*`: **detected**, logged as "unknown EMEET device" with the product ID and next steps                   |

<!-- emeet-pixyd:recognized-devices:end -->

Run `lsusb | grep 328f` and match the ID against the tables; the daemon logs the same classification at startup.

**Own an unlisted PIXY variant?** Point the daemon at it without waiting for a release:

```bash
EMEET_PIXYD_EXTRA_PRODUCT_IDS=0x0119 emeet-pixyd   # comma-separated hex IDs
```

Extra IDs are treated as PIXY-family devices and show up as `PIXY (PID 0x…)` in logs and the UI.

## Comparison

| Approach                   | Auto call detection | Privacy on end | Audio switching | Hotplug | Linux-native |
| -------------------------- | :-----------------: | :------------: | :-------------: | :-----: | :----------: |
| **emeet-pixyd**            |          ✓          |       ✓        |        ✓        |    ✓    |      ✓       |
| Manual `v4l2-ctl` per call |                     |                |                 |         |      ✓       |
| EMEET STUDIO (official app) |          ✓          |                |        ✓        |         |              |
| webcamoid                  |                     |                |                 |         |      ✓       |

The differentiator is the first column: emeet-pixyd is the only option that detects calls by watching `/proc`, so it works with **any** app that opens the camera — no per-app setup, no browser extension.

### Not an OBS fork — and not trying to be

EMEET STUDIO, the official Windows/macOS app, is a **~350 MB OBS Studio fork**:
scenes, sources, transitions, a virtual camera, and ByteDance beauty filters ride
an embedded `libobs` (verified by disassembling the installer — see
[`docs/emeet-studio-official-app-comparison.md`](docs/emeet-studio-official-app-comparison.md)).
It also has **zero call awareness** — it never detects that you are in a call.

**If you want OBS, use OBS.** It is free, open source, and better at being OBS.

**If you want the PIXY's hardware-specific features to just work on Linux** —
tracking, the privacy shutter, audio modes, PTZ, presets — **use emeet-pixyd.**
It speaks the same wire protocol as the official app, headless, in a single
small binary, and automates what the official app leaves manual even on its
own platforms.

The two can coexist: point OBS at `/dev/video0` and let emeet-pixyd handle the
camera's intelligence underneath it.

## Features

| Feature                | Description                                                                                      |
| ---------------------- | ------------------------------------------------------------------------------------------------ |
| **Call detection**     | Scans `/proc/*/fd` for processes holding the video device — works with any app                   |
| **Auto-activate**      | Enables face tracking + noise cancellation when a call starts                                    |
| **Auto-privacy**       | Physically blocks the lens when the call ends                                                    |
| **Audio switching**    | Auto-switches PipeWire default source to PIXY on call start                                      |
| **Web UI**             | Dark-themed DataStar control panel with live MJPEG preview, PTZ sliders, and toast notifications |
| **Waybar integration** | JSON output for a custom Waybar module                                                           |
| **Status API**         | `GET /api/status` JSON for Quickshell / DankMaterialShell bar widgets                            |
| **JSON API**           | Every camera command as JSON under `/api`, published as an OpenAPI 3.1 contract for code generation and contract tests |
| **Hotplug**            | Netlink uevent listener detects USB plug/unplug, auto-re-probes                                  |
| **Prometheus metrics** | OTel-based metrics at `/metrics` for monitoring                                                  |
| **NixOS module**       | Systemd user service, udev rules, tmpfiles.d, two lines to enable                                |
| **Native packages**    | `.deb`, `.rpm`, and Arch packages for amd64, arm64, and armv7 (Raspberry Pi 2 and newer): daemon, udev rules, and the systemd user unit in one install |

The JSON API is published as an OpenAPI 3.1 document (`GET /openapi.json` or `/openapi.yaml`), so a typed client can be generated from it; the route table, the `GET /api/status` field contract and the error format are documented in the [HTTP API reference](https://emeet-pixyd.lars.software/reference/http-api/).

## Quick Start

### NixOS (recommended)

Add the flake input and enable the module:

```nix
# flake.nix
inputs.emeet-pixyd.url = "github:LarsArtmann/emeet-pixyd";

# In your nixosConfiguration:
inputs.emeet-pixyd.nixosModules.default
```

Then in your configuration:

```nix
hardware.emeet-pixy = {
  enable = true;
  user = "your-username";     # your login user; the module defines no default
  auto = "full";             # off | full | tracking-only | privacy-only
  defaultAudio = "nc";       # nc | live | org
  debug = false;
};
```

That's it. The module installs the daemon, udev rules, systemd user service, and all runtime dependencies. Both settings are needed: the module has no default for `user`, so `enable = true` alone fails evaluation.

### Native package (Debian, Fedora, Arch, Raspberry Pi)

Every release ships `.deb`, `.rpm`, and Arch packages for amd64 (`x86_64`), arm64 (`aarch64`), and armv7 (32-bit ARM, a Raspberry Pi 2 or newer). One install brings the daemon (`emeet-pixyd` plus the `emeet-pixy` symlink), the udev rules, and the systemd user unit:

```bash
sudo apt install ./emeet-pixyd_linux_arm64.deb              # Debian, Ubuntu, Raspberry Pi OS (arm64 file)
sudo dnf install ./emeet-pixyd_linux_amd64.rpm              # Fedora, RHEL, openSUSE
sudo pacman -U ./emeet-pixyd_linux_amd64.pkg.tar.zst        # Arch Linux, Manjaro
systemctl --user enable --now emeet-pixyd.service
```

Grab the file for your machine from [GitHub Releases](https://github.com/LarsArtmann/emeet-pixyd/releases/latest); the per-distribution steps are in the [installation guide](https://emeet-pixyd.lars.software/getting-started/installation/).

### Download a Release

Every release also ships static Linux binaries (amd64 + arm64 + armv7) as tarballs with checksums: grab one from [GitHub Releases](https://github.com/LarsArtmann/emeet-pixyd/releases/latest) — version-less archive names mean [direct latest-download URLs](https://github.com/LarsArtmann/emeet-pixyd/releases/latest/download/emeet-pixyd_linux_amd64.tar.gz) always work — verify it with `sha256sum -c checksums.txt --ignore-missing` (the checksums file itself carries a keyless [Cosign](https://docs.sigstore.dev/) signature and SLSA provenance; verify commands are on each release page), and extract — no runtime dependencies beyond `v4l-utils` and (for audio switching) `wireplumber`. The systemd user unit and the udev rules for this path are in the [installation guide](https://emeet-pixyd.lars.software/getting-started/installation/). Release maintainers: the cut process is documented in [RELEASING.md](RELEASING.md).

### Build from Source

```bash
git clone https://github.com/LarsArtmann/emeet-pixyd.git
cd emeet-pixyd
nix build    # or, with a Go ≥ 1.27.1 toolchain: go build -o emeet-pixyd .
```

## Usage

Run without arguments to start the daemon, or pass a command to communicate via Unix socket:

```
emeet-pixyd status               # Full status (camera, audio, gesture, PTZ, in-call, auto)
emeet-pixyd track                # Enable face tracking
emeet-pixyd idle                 # Set camera to idle
emeet-pixyd privacy              # Enable privacy mode
emeet-pixyd toggle-privacy       # Toggle privacy mode
emeet-pixyd center               # Center camera (pan=0, tilt=0, zoom=100)
emeet-pixyd audio [mode]         # Cycle or set audio mode (nc, live, org)
emeet-pixyd gesture-on           # Enable gesture control
emeet-pixyd gesture-off          # Disable gesture control
emeet-pixyd toggle-gesture       # Toggle gesture control
emeet-pixyd auto [mode]          # Set auto mode (off, full, tracking-only, privacy-only)
emeet-pixyd auto-on              # Enable full auto mode
emeet-pixyd auto-off             # Disable auto mode
emeet-pixyd toggle-auto          # Toggle auto mode
emeet-pixyd pan <value>          # Set pan (−150 to 150; or rel+/-N for relative)
emeet-pixyd tilt <value>         # Set tilt (−90 to 90; or rel+/-N for relative)
emeet-pixyd zoom <value>         # Set zoom (100 to 150; or rel+/-N for relative)
emeet-pixyd speed <axis> <value> # Set motor speed for PTZ moves (axis: pan, tilt, zoom)
emeet-pixyd tracking <variant>   # Set tracking variant (none, face, halfbody, fullbody)
emeet-pixyd battery              # Show battery/charge (omitted if the device doesn't answer)
emeet-pixyd preset save <name>   # Save current PTZ position as a named preset
emeet-pixyd preset load <name>   # Recall a saved preset
emeet-pixyd preset push <name>   # Mirror a saved preset into a hardware motor slot
emeet-pixyd preset pull          # Sweep hardware slots into hw-N presets (read-only)
emeet-pixyd preset pull --dry-run # Preview the sweep without storing anything
emeet-pixyd preset list          # List all saved presets
emeet-pixyd sync                 # Re-assert camera mode, sync audio/gesture from hardware
emeet-pixyd probe                # Re-detect device (video + hidraw)
emeet-pixyd device               # Show current video device path + model
emeet-pixyd waybar               # Output Waybar JSON
```

## Auto Modes

The daemon supports four auto-management strategies (full reference:
[emeet-pixyd.lars.software/guides/auto-modes](https://emeet-pixyd.lars.software/guides/auto-modes/)):

| Mode             | On call start                                               | On call end  |
| ---------------- | ----------------------------------------------------------- | ------------ |
| `full` (default) | Face tracking + noise cancellation + PipeWire source switch | Privacy mode |
| `tracking-only`  | Face tracking                                               | Privacy mode |
| `privacy-only`   | Nothing                                                     | Privacy mode |
| `off`            | — (manual mode, see [Manual Control](#manual-control))      | —            |

### Manual Control

`auto = off` disables the `/proc` call-detection monitor entirely: the daemon
never scans for processes using the camera, so whatever mode you set —
tracking, idle, or privacy — stays selected until you change it. No app needs
to hold the camera open to keep the mode selected, but the camera only follows
you while it streams video: the daemon's `/api/stream` (the web preview uses
it) starts following by itself when tracking is selected, and a program that
opens `/dev/video*` directly should send `emeet-pixyd track` once its stream
runs.

Your mode even survives reboots, replugs, and camera power cycles: the camera
resets itself to its boot default when it loses power, and the daemon detects
this on startup or hotplug and re-applies your persisted mode (so privacy
mode physically re-blocks the lens after a power cut). Audio and gesture
settings are adopted from the hardware on replug instead.

This is the right mode for headless or on-demand setups, e.g. a
[Home Assistant](https://www.home-assistant.io/) voice/vision assistant that
switches tracking/privacy on demand and grabs focused snapshots via FFmpeg:

```bash
emeet-pixyd auto-off         # or: EMEET_PIXYD_AUTO=off / NixOS: auto = "off"
emeet-pixyd track            # select tracking; the head follows while video streams
emeet-pixyd privacy          # physically block the lens when the assistant is idle
```

## Web UI

The daemon serves a dark-themed control panel at `http://127.0.0.1:8090` with:

- Live MJPEG camera preview (full-width hero)
- Camera mode cards (Track / Idle / Privacy) with SVG icons and keyboard shortcuts (T / I / P / C)
- Audio mode selector (Noise Cancel / Live / Original)
- PTZ sliders (pan ±150°, tilt ±90°, zoom 100–150×) with a spatial position radar
- Motor-speed sliders and a tracking-variant picker (face / half-body / full-body)
- Snapshot button to capture still frames
- Preset save/load/delete chips plus hardware-slot mirroring (`preset push` to slots, `preset pull` to sweep slots back)
- Camera model badge and battery row (shown when the device reports it)
- Gesture control and auto-mode toggles
- Toast notifications for state changes
- Live updates via SSE (Server-Sent Events)

## Configuration

### Environment Variables

All config is via environment variables (no CLI flags — `os.Args` is reserved for socket commands):

| Variable                     | Default            | Description                                                                                               |
| ---------------------------- | ------------------ | --------------------------------------------------------------------------------------------------------- |
| `EMEET_PIXYD_STATE_DIR`      | `/run/emeet-pixyd` | Runtime state directory (socket + state.json)                                                             |
| `EMEET_PIXYD_WEB_ADDR`       | `127.0.0.1:8090`   | Web UI listen address (localhost only)                                                                    |
| `EMEET_PIXYD_POLL_INTERVAL`  | `2s`               | Call detection polling interval (Go duration)                                                             |
| `EMEET_PIXYD_DEBOUNCE_COUNT` | `3`                | Consecutive polls before state change                                                                     |
| `EMEET_PIXYD_DEBUG`          | `false`            | Enable pprof endpoints at `/debug/pprof/`                                                                 |
| `EMEET_PIXYD_AUTO`           | `full`             | Auto mode: off (manual, no /proc monitoring), full, tracking-only, privacy-only (legacy: true/1, false/0) |
| `EMEET_PIXYD_DEFAULT_AUDIO`  | `nc`               | Default audio mode: nc, live, org                                                                         |
| `EMEET_PIXYD_EXTRA_PRODUCT_IDS` | *(empty)*       | Comma-separated hex USB product IDs treated as PIXY-family variants (e.g. `0x0119,01ab`)                  |
| `EMEET_PIXYD_UPDATE_CHECK`    | `on`               | Daily GitHub release check; shows a small update notice in the web panel footer, `/api/status`, CLI `version`, and the Waybar tooltip. Set `off` to keep the daemon fully offline |
| `EMEET_PIXYD_FIRMWARE_CHECK`  | `off`              | Daily vendor firmware-manifest check, notice only (one body-less `GET` per day, PIXY 2K only; the daemon never flashes) |

The API has no authentication, which is why the daemon binds loopback only; see the [Security](https://emeet-pixyd.lars.software/reference/security/) page before exposing it beyond localhost.

### NixOS Module Options

| Option                             | Type   | Default  | Description                             |
| ---------------------------------- | ------ | -------- | --------------------------------------- |
| `hardware.emeet-pixy.enable`       | bool   | `false`  | Enable the daemon                       |
| `hardware.emeet-pixy.user`         | string | required | User owning the runtime state directory; no default, set it to your login user |
| `hardware.emeet-pixy.port`         | port   | `8090`   | Web UI/API listen port (loopback-only)  |
| `hardware.emeet-pixy.auto`         | enum   | `"full"` | Auto-management strategy                |
| `hardware.emeet-pixy.defaultAudio` | enum   | `"nc"`   | Default audio mode                      |
| `hardware.emeet-pixy.debug`        | bool   | `false`  | Enable debug mode                       |
| `hardware.emeet-pixy.updateCheck`  | bool   | `true`   | Daily GitHub release check with an update notice (`EMEET_PIXYD_UPDATE_CHECK`) |

## Runtime Dependencies

The daemon integrates with these Linux tools (all provided by the NixOS module):

| Tool          | Purpose                           | Required            |
| ------------- | --------------------------------- | ------------------- |
| `v4l2-ctl`    | Pan/tilt/zoom control via V4L2    | Yes                 |
| `ffmpeg`      | MJPEG streaming in web UI         | For preview only    |
| `wpctl`       | PipeWire default source switching | For audio switching |
| `notify-send` | Desktop notifications             | Optional            |

## Architecture

```
main() → NewDaemon() → Run()
  ├── Unix socket listener    Command routing (status, track, privacy, PTZ, …)
  ├── HTTP server              Web UI + API + Prometheus /metrics
  ├── Polling ticker (2s)      /proc scanning → call detection + debounce
  ├── Netlink uevent listener  USB hotplug detection
  └── systemd sd_notify        READY=1 + WATCHDOG=1
```

### Source Layout

```
main.go             Entry point, daemon lifecycle, signal handling, status/waybar output
commands.go         Command routing (socket + CLI), PTZ/audio/auto/gesture handlers
handlers.go         HTTP routing, web handlers, toast propagation, PTZ axis lookup table
metrics.go          OTel metrics registration and updates
stream.go           MJPEG streaming, snapshot, JPEG frame extraction, checkDevice guard
middleware.go       Middleware variable assignments (implementations live in http.go)
sse.go              SSE-only: Broadcaster (thread-safe fan-out), per-client SSE, event helpers
http.go             HTTP helpers: writeJSON, middleware chain, security/request/logging middleware
ptz.go              PTZ logic: parsePTZValue, axis dispatch, V4L2 control via v4l2-ctl
hid.go              HID bidirectional communication (config/query over hidraw)
device.go           HID device state management: setDeviceState, setTracking/Audio/Gesture, centerCamera
process.go          /proc scanning for call detection, PipeWire, notifications
uevent.go           Netlink uevent listener for hotplug (context-cancellable)
uevent_linux.go     Low-level unix.Socket for netlink
auto.go             Auto-manage loop, call start/end, debounce logic
state.go            State persistence (JSON, atomic write via tmpfile + rename)
probe.go            Device probing (sysfs walks for video4linux + hidraw)
commander.go        CommandRunner interface (subprocess logging), realCommandRunner, noopCommandRunner
deps.go             Dependencies struct (CommandRunner + DI function pointers)
waybar.go           Waybar integration: waybarJSON struct, tooltip builder
web_types.go        webStatus struct shared between handlers and templates
errors.go           CommandError type, CommandResult, exported sentinel errors
cache.go            Named cache types: lastFrameCache, ptzCache (encapsulated mutex access)
templates.templ     HTML templates (compiled via templ generate)
internal/pixy/      Shared types: Config, State, CameraState, AudioMode, PID, SourceID, PTZ constants
static/             Frontend assets (DataStar, app.js, style.css) — go:embed
```

### Key Design Decisions

- **HID protocol**: Commands are 9-byte config reports followed by a commit report with a 200ms inter-report delay. Responses are 64-byte reads parsed by byte position. Newer V2 command families (`speed`, tracking variants, `battery`, `preset push`, identity queries) use single head-framed reports (`[0x09, iface, category, cmd]`) from the official protocol instead.
- **State persistence**: JSON file at `{StateDir}/state.json`, atomic write via `.tmp` + rename. Loaded state always wins over defaults.
- **Call detection**: Scans `/proc/*/fd` for processes holding the video device open, excluding self and descendants. Debounced (default 3 cycles × 2s = 6s).
- **Dependency injection**: All external interactions (HID, v4l2, PipeWire, notifications) are function fields on `Daemon`, enabling full test injectability without interfaces.
- **Branded types**: `PID` and `SourceID` use phantom-type branding to prevent mixing process IDs and PipeWire source IDs at compile time.

## Troubleshooting

| Problem                           | Solution                                                                                                                |
| --------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `PIXY not connected`              | Check USB connection, run `lsusb \| grep 328f`. Ensure udev rules are loaded.                                           |
| `Permission denied` on hidraw | Verify udev rules match vendor `328f`, product `00c0` (PIXY), `0118` (PIXY 2K), or `0101` (Piko Dual). Run `udevadm control --reload-rules`. |
| `v4l2-ctl: command not found`     | Install `v4l-utils` (provided by NixOS module).                                                                         |
| No audio switching                | Check `wpctl status` shows a PIXY source. `wpctl` must be in PATH.                                                      |
| Camera not detected after plug-in | Daemon auto-detects via netlink uevents. Check `emeet-pixyd probe` output.                                               |
| "recognized but not controllable: EMEET C960 …" | You have a fixed EMEET webcam, not a PIXY — the standard UVC driver already handles it; emeet-pixyd automates only the PIXY family. Nothing to fix. |
| "unknown EMEET device (USB product ID 0x…)" | Unregistered EMEET hardware. If it is a PIXY-family variant, set `EMEET_PIXYD_EXTRA_PRODUCT_IDS=0x<pid>`; otherwise open an issue with the ID. |
| Web UI shows "Camera in use"      | Another process (e.g., OBS, another browser tab) is holding `/dev/video*` open.                                         |
| Debounce too slow                 | Reduce `EMEET_PIXYD_DEBOUNCE_COUNT` (default 3) or `EMEET_PIXYD_POLL_INTERVAL` (default 2s).                            |

## Development

```bash
nix develop             # Enter dev shell (go, golangci-lint, templ)
nix build               # Build the daemon
templ generate           # Regenerate HTML templates after editing .templ

# Test (use GOWORK=off — parent go.work doesn't include this project)
GOWORK=off go test -race -count=1 ./...

# Lint
GOWORK=off golangci-lint run --timeout 2m ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full workflow (pre-commit lint gate, template regeneration, issue reporting).

## License

MIT — see [LICENSE](LICENSE).

---

<p align="center">
  <a href="https://emeet-pixyd.lars.software">Full documentation at emeet-pixyd.lars.software</a>
</p>
