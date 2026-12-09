export interface FaqItem {
  question: string;
  answer: string;
}

export const faq: FaqItem[] = [
  {
    question: "Does it work with Zoom, Teams, Meet, OBS and the browser?",
    answer:
      "Yes. The daemon does not integrate with any app; it simply checks every two seconds whether some other process holds the camera open, so Zoom, Teams, Google Meet, OBS and browser tabs all count as a call. One limit: a process whose file descriptors the daemon cannot read is invisible to the scan, so an app that hides them looks like nobody is using the camera. Sandboxed apps such as Flatpak were not tested.",
  },
  {
    question: "Does it need root or a kernel driver?",
    answer:
      "No. It runs as a systemd user service under your own login and talks to the camera through hidraw and V4L2, which the kernel already provides, so there is no kernel module. The only privileged step is a one-time udev rule that gives the user at the console access to the camera nodes; the NixOS module installs it for you.",
  },
  {
    question: "Which Linux distributions does it run on?",
    answer:
      "On NixOS you enable a single module option and get the binary, the udev rule and the user service. For other distributions with a systemd user session, each release ships static binaries for x86_64 and aarch64 plus a documented systemd unit. That non-NixOS path is derived from the NixOS setup and is still waiting for a first report from another distribution, so expect rough edges there.",
  },
  {
    question: "Does it send anything over the network?",
    answer:
      "No telemetry, usage reporting or analytics. The only outbound traffic is a check for a new GitHub release, made once 30 seconds after startup and then daily, which is on by default. Turn it off with `EMEET_PIXYD_UPDATE_CHECK=off`, or `updateCheck = false` on NixOS. The web panel listens on `127.0.0.1` only, so it is not reachable from other machines.",
  },
  {
    question: "Which cameras are supported?",
    answer:
      "The EMEET PIXY and PIXY 2K are fully supported, and the Piko Dual is experimental because its product ID comes from the vendor's device matrix and was not verified on real hardware. Sixteen fixed-lens EMEET webcams such as the C960 and S600 are recognized by name but left to the standard kernel driver, since the daemon has nothing to automate on them. An unlisted PIXY variant can be added with `EMEET_PIXYD_EXTRA_PRODUCT_IDS`.",
  },
  {
    question: "What happens when I unplug the camera, or start without it?",
    answer:
      "The daemon keeps running and keeps the camera mode you asked for, while the status shows the camera as offline. When the camera reappears, the daemon checks the hardware and re-applies that mode, so a privacy setting survives a power cycle of the camera. Nothing is sent to any other device while the camera is away.",
  },
  {
    question: "How is this different from EMEET STUDIO or setting controls with v4l2-ctl?",
    answer:
      "EMEET STUDIO, the vendor app, exists for Windows and macOS only. `v4l2-ctl` changes standard UVC controls, which is fine for exposure but knows nothing about face tracking, the privacy shutter, audio switching or calls. emeet-pixyd is a small headless daemon that speaks the same wire protocol as the vendor app and switches the camera automatically when a call starts and ends.",
  },
  {
    question: "How do I remove it?",
    answer:
      "On NixOS, set `hardware.emeet-pixy.enable = false` or drop the module, then rebuild your system. From the release tarball, run `systemctl --user disable --now emeet-pixyd.service`, then delete `~/.config/systemd/user/emeet-pixyd.service`, `/etc/udev/rules.d/70-emeet-pixy.rules` and `~/.local/bin/emeet-pixyd`. Its state lives in a runtime directory (`$XDG_RUNTIME_DIR/emeet-pixyd` for the tarball, `/run/emeet-pixyd` under the NixOS module) and goes away on its own at reboot.",
  },
];
