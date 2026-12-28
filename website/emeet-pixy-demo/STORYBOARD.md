---
format: 1920x1080
duration: 38s
fps: 30
message: "A great AI webcam, dumb on Linux — until emeet-pixyd gives Linux every feature, automatically."
arc: Hook → Problem → Tracking → Privacy → Panel → Waybar → CLI → CTA
audience: Linux users owning an EMEET PIXY
mode: autonomous
---

# Demo video (TODO #235 refresh, 2026-12-28)

Second generation of the board. The first (25 s, August 2026) reconstructed the
lost original four-scene cut; this one extends the same arc to eight scenes and
recreates the daemon's CURRENT surfaces from source: `templates.templ` +
`static/style.css` (web panel), `waybar.go` (widget text/class/tooltip), and
`commands.go` (the CLI words and responses). Scene captions are burned in as a
lower bar — the on-screen text is the narration; the video stays unnarrated,
no audio track. Fonts are the site's own (Space Grotesk + JetBrains Mono,
shipped locally under `assets/fonts/`), identity stays violet `#8b5cf6` on
near-black `#0d0a09`. The web-panel scene deliberately uses the real panel's
own cool-blue palette (`#5b8def` accent, green active states) inside the card.

Every scene is a `clip` with a visible lower caption (track: captions):
the caption text doubles as the WebVTT cue text in `website/public/demo-captions.vtt`.

## Scene 1 — Title / hook (0–4.5 s)

- caption: `emeet-pixyd — every EMEET PIXY feature, on Linux`
- copy: eyebrow `EMEET PIXY × LINUX`; H1 `A great AI webcam.` / violet
  `Dumb on Linux.`; sub `The vendor ships software for Windows and macOS only.`
- motion: staggered rise-in (eyebrow → line 1 → line 2 → sub); background glow
  breathes across the whole video (finite yoyo).

## Scene 2 — Problem (4.5–8.5 s)

- caption: `Face tracking, privacy shutter, noise cancelling — locked on Linux`
- copy: H2 `Everything smart about it, locked away.`; three dark cards
  (Face Tracking / Privacy Shutter / Noise Cancelling), each with a red mono
  `× unavailable`; red-outlined mono badge `WINDOWS & macOS ONLY`.
- motion: cards pop in staggered; badge brightens last.

## Scene 3 — Face tracking (8.5–13 s)

- caption: `Face tracking on Linux — face, halfbody and fullbody variants`
- scene: recreated camera viewport (violet-on-dark, scanlines) with a violet
  corner-bracket face box (`face 98%` label) travelling a smooth two-axis path
  (x and y ease independently so the path curves). Under the viewport, the
  real panel's tracking-variant segmented control: None / **Face** / Half Body /
  Full Body — the variants the daemon accepts via `tracking <variant>`.
- viewport label: `TRACKING · FACE`.

## Scene 4 — Privacy shutter (13–17 s)

- caption: `Hardware privacy shutter — the lens physically closes`
- scene: the same viewport geometry (continuity with scene 3); label
  `PRIVACY` in red; an iris/shutter closes — a dark aperture circle scales over
  the lens while four violet blade seams fade in and settle; then the REAL
  panel placeholder state appears over black: eye-off icon +
  `Privacy mode: lens covered` (exact copy from `templates.templ`).

## Scene 5 — Web panel (17–24.5 s)

- caption: `The web panel at 127.0.0.1:8090 — modes, audio, PTZ, presets`
- scene: recognizable but simplified recreation of the CURRENT panel, read
  from `templates.templ` + `static/style.css` and shown in the panel's real
  palette (bg `#0a0c10`, surfaces `#13161d`, accent `#5b8def`, active green
  `#4cc88a`):
  - header: lens icon + `EMEET PIXY`, green SSE dot, `Online` badge;
  - preview viewport with green `LIVE` dot, violet face glow, `Snapshot` chip;
  - Position card: PTZ radar (rings, crosshair, violet dot at pan/tilt) +
    Pan/Tilt/Zoom sliders with degree/percent readouts (`42°`, `18°`, `120%`)
    that tick while the dot drifts; zoom ring grows with the zoom tick;
    `Center` button with kbd `C`; `Presets` label with `2/16` count, `Pull`
    button and chips `desk` / `shelf`;
  - mode cards exactly as shipped: `Track / Follows movement` (active, green,
    kbd `T`), `Idle / Standing by` (`I`), `Privacy / Lens covered` (`P`);
  - tracking-variant segmented bar (None / **Face** / Half Body / Full Body);
  - Audio card: segmented `Noise Cancel` (active) / `Live` / `Original`;
  - Settings card: `Gesture Control` toggle (flips on mid-scene) and
    `Auto Mode` toggle ON with the real `FULL` mini badge;
  - footer: `Sync` / `Probe` ghost buttons, model `PIXY 2K`.
- no fake features: every element exists in the shipped panel; version strings
  and battery (state-dependent) are omitted.

## Scene 6 — Waybar module (24.5–28.5 s)

- caption: `A Waybar module — the camera state in your status bar`
- scene: dark top-bar strip; the widget as `waybar.go` really emits it:
  tracking state ` CAM` (Nerd Font camera glyph, violet chip) with its hover
  tooltip card — `EMEET PIXY (PIXY 2K): tracking / Audio: nc / Auto: full` and
  `class: custom-camera tracking`; mid-scene it switches to privacy: ` OFF`
  (red chip), tooltip `…: privacy`, `class: custom-camera privacy`.

## Scene 7 — Terminal (28.5–34 s)

- caption: `The CLI — track, presets and the waybar feed`
- scene: terminal card typing three REAL commands, one per line, exactly as
  `commands.go` accepts them, with the real responses:
  - `$ emeet-pixyd track` → `tracking on`
  - `$ emeet-pixyd preset load desk` → `preset "desk" loaded: pan=0 tilt=20 zoom=100`
  - `$ emeet-pixyd waybar` → the real JSON shape:
    `{"text":" CAM","tooltip":"EMEET PIXY (PIXY 2K): tracking\nAudio: nc\nAuto: full","class":"custom-camera tracking","model":"PIXY 2K","auto":"full"}`
- typed with a caret; outputs fade in per line; the JSON wraps like a real
  terminal.

## Scene 8 — Outro / CTA (34–38 s)

- caption: `Free and open source — emeet-pixyd.lars.software`
- copy: H1 `Linux gets every feature.` (`every feature` violet) /
  `Automatically.`; violet chip `emeet-pixyd.lars.software`.
