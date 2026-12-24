# Security Policy

## Supported Versions

| Version          | Supported  |
| ---------------- | ---------- |
| v0.5.0 | ✅ Current |

Only the latest release receives security fixes. Please update to the latest
version before reporting issues found in older releases.

## Reporting a Vulnerability

Please do **not** open public issues for security problems. Report privately instead:
- **GitHub Security Advisory**: https://github.com/LarsArtmann/emeet-pixyd/security/advisories/new

### What to include

- Vulnerability type and severity
- Steps to reproduce
- Potential impact
- Proof of concept (if available)

### Response commitments

| Phase            | Timeline                    |
| ---------------- | --------------------------- |
| Initial response | Within 48 hours             |
| Triage           | Within 72 hours             |
| Disclosure       | Coordinated, within 90 days |

## Security Practices

- All changes are code-reviewed before merge
- Automated security scanning runs in CI
- Dependencies are kept up to date

### Outbound network calls

The daemon makes exactly one kind of outbound request, and only while the update check is on (the default):

- **Update check** (`update.go`): one `GET https://api.github.com/repos/LarsArtmann/emeet-pixyd/releases/latest` about 30 seconds after startup and then once a day, plus one `GET` of the GitHub compare API for builds that carry a git SHA instead of a release tag. The request carries Go's standard client headers and `Accept: application/vnd.github+json`; nothing about the camera or its serial number is sent. Development builds (`version` prints `dev`) skip the check before any request.
- The check only reads a version and a release URL and shows a link. It never downloads, verifies or installs anything: an update is always a manual download from the project's GitHub release page, so a tampered answer can at worst display a wrong link.

Everything else stays on the host: the web panel and the JSON API bind to `127.0.0.1`, the CLI talks to the daemon over a unix socket, and the camera is controlled over USB.

To run fully offline, set `EMEET_PIXYD_UPDATE_CHECK=off` (NixOS module: `hardware.emeet-pixy.updateCheck = false`).

---

_Maintained with [securitymd](https://github.com/LarsArtmann/securitymd). Last updated: 2026-11-01._
