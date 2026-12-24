# ADR: Default-On Daily Update Check

**Date:** 2026-12-24
**Status:** Accepted

## Context

The daemon knows its own build version (`buildVersion`) and, since the update checker in `update.go`, compares it against the newest upstream release once a day. The checker (`runUpdateChecker`, started in `Run()`) performs its first check 30 seconds after startup (after `READY=1`), then every 24 hours. Two version channels must both work:

| Build source | `buildVersion` value | Comparison |
| ------------------------------------ | ---------------------------- | ------------------------------------------------------------ |
| GoReleaser release builds | release tag, for example `v0.6.0` | numeric tag comparison in-process (`isNewerRelease`) |
| Nix flake builds (`flake.nix`, `self.rev` / `self.dirtyRev`) | git commit SHA, possibly `-dirty` | GitHub compare API (`fetchReleaseCompare`), counts only `status == "behind"` with `behind_by > 0` |
| Bare `go build` | `dev` | none; the check is skipped before any fetch (`checkForUpdate` returns early) |

### What leaves the machine

The daemon sends exactly one kind of request: an HTTP GET, with no request body, to one of two GitHub API endpoints on `api.github.com` under the `LarsArtmann/emeet-pixyd` repository:

- `https://api.github.com/repos/LarsArtmann/emeet-pixyd/releases/latest` (tag channel and the first step of both channels)
- `https://api.github.com/repos/LarsArtmann/emeet-pixyd/compare/<release-tag>...<running-commit-SHA>` (flake-build channel; the URL carries the running build's commit SHA)

The code sets one header explicitly: `Accept: application/vnd.github+json`. It sets no `User-Agent` header, so the Go `net/http` default (of the form `Go-http-client/1.1`) is sent. Responses are read up to 1 MiB with a 10-second client timeout.

Nothing else is transmitted. The request carries no body, so no device serial number, no camera state, no state file contents and no user identifier are sent. The only user-derived data in the request is what the URL itself contains: the repository path and, on the flake channel, the commit SHA the operator's build was made from (information the operator already publishes when using a public flake).

Failures are transient by classification: a non-200 answer, timeout or decode error is debug-logged, the last known verdict is kept, and the next check happens on the next daily tick.

## Decision

The check is ON by default. An operator opts out in one of two ways:

- Set the environment variable `EMEET_PIXYD_UPDATE_CHECK=off` (`internal/pixy/config.go`, default `true`).
- Set `updateCheck = false` in the NixOS module (`modules/nixos.nix`), which translates to `EMEET_PIXYD_UPDATE_CHECK = "off"` in the unit's environment.

Either way the checker goroutine returns before its first timer fires, so a disabled check never touches the network.

## Privacy tradeoff

Once a day, GitHub sees a request from the operator's IP address. That request is the entire report: the daemon does not send a payload describing the camera, the device or the user. The only information the request carries about the installation is the running build version, and only implicitly, through the URL: the tag channel compares versions locally and sends nothing version-specific, while the flake channel's compare URL contains the running commit SHA. We accept this daily, single-request contact with GitHub as the price of keeping users on current releases, and we keep the opt-out one variable away.

## Alternatives considered

### Default off, opt-in only

Rejected. A check nobody enables protects nobody; the population that most needs an update notice (people who installed once and forgot) is exactly the population that will not hunt for a flag. The opt-out levers above cover the privacy-sensitive case.

### A systemd timer or other external checker

Rejected. It would move the check out of the daemon into a second unit or script, splitting one behaviour across two packages and two configuration surfaces (the NixOS module would need a second knob), and the timer would not have the daemon's build version at hand without duplicating the two-channel comparison logic outside `update.go`.

### A package-manager channel (rely on the distro to notify)

Rejected. The project ships native packages (`.deb`, `.rpm`, Arch) and a Nix flake, each with its own update story, and none of them reaches every user. A package manager also tells the user about the package it knows, not about the release behind it. The in-daemon notice links directly to the project's own release page regardless of install method.

## Consequences

### What the user sees

- Web panel footer: an "update available" link (`templates.templ`, `href` is the release page URL from the feed).
- `/api/status`: an additive `update` object (`version`, `url`), omitted entirely while no newer release is known or before the first check.
- CLI: `emeet-pixyd version` appends an update hint with the newer tag and its URL (`commands.go`).
- Waybar tooltip: one extra line "Update available: <tag>" (`waybar.go`).
- Two OTel gauges, recorded at every completed check and re-recorded per metrics tick: `emeet_pixyd_update_available` (1 when a newer release is known) and `emeet_pixyd_update_last_check_timestamp_seconds` (Unix seconds of the last completed check, 0 before the first one).
- Verdict changes broadcast over SSE, so an open panel shows the notice without a reload.

### What the daemon never does

It installs nothing. It does not download a release, does not replace its own binary, does not restart itself and does not prompt interactively. The notice is a link to the project's GitHub release page; the update happens only when the operator acts on it.

### What remains the owner's responsibility

Updating the daemon (or turning the notice off) is the operator's job: pulling the new release through their package manager or flake, restarting the systemd user unit, and deciding whether the daily request to GitHub is acceptable in their environment.

## Supply-chain note

The worst a tampered or spoofed API answer can do is produce a wrong notice: a wrong tag string and a wrong URL shown in the footer, the CLI hint, the Waybar tooltip and the status object. The notice is a link, not a download; the daemon never fetches or executes anything from the answer. The URL the surfaces show comes from the release feed's own `html_url` field (the project's GitHub release page), and a feed entry without both `tag_name` and `html_url` is rejected as incomplete, so a malformed answer cannot surface an unusable notice.
