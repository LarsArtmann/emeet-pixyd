# ADR: Classify the EMEET Piko Dual as a PIXY-Family Device

**Date:** 2026-12-04
**Status:** Accepted
**Context:** GitHub issue #26 reports the EMEET Piko Dual as USB `328f:0101` (`lsusb`: `EMEET EMEET Piko Dual`). The official EMEET STUDIO app handles its Piko and PikoDual device classes through the same HID control surface it uses for the Pixy (`docs/emeet-studio-official-app-comparison.md`, section 2.2). The daemon must decide what to do when the device is plugged in. Nobody on the project has the hardware yet.

## Options

### Option A — Recognize only (fixed-UVC style)

Rejected. The Piko Dual is a motorized AI PTZ camera, not a fixed-lens webcam. Labeling it "fixed UVC camera, nothing to automate" would be a false classification shown to the user as fact, and the owner would have to opt in by hand to get any control.

### Option B — Static PIXY classification, no opt-in needed — DECIDED

Register `0x0101` in the PIXY-family registry with model name `Piko Dual`, and add it to the NixOS udev rules. Every surface then treats it exactly like the PIXY and the PIXY 2K.

### Option C — Leave it to `EMEET_PIXYD_EXTRA_PRODUCT_IDS`

Rejected as the only path. It works, but it ships a worse default: a known device shows as "unknown EMEET device" until the user finds the env var. It stays available as the fallback lever (see below).

## Decision

Option B. Static registration on two pieces of evidence: the official app's device matrix (shared HID control surface) and the community PID report in #26. The registry is the right place because `ResolveProductID` already gives static PIXY-family entries the highest priority.

## Consequences

- The support is **not hardware-verified**. Docs and changelog say so; the registry comment points here.
- Every surface degrades safely if the classification is wrong: a failed HID write is logged, V4L2 PTZ either works or logs a failure, and no other device is affected (the ID is specific).
- If reports contradict the classification, the fallback is to demote the PID: remove it from `pixyFamilyProfiles` and the udev alternation, keep it recognized, and tell #26 to use the extra-IDs opt-in.
