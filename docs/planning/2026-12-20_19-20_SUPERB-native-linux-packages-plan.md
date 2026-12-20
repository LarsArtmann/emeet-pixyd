# Native Linux packages for more distributions (Raspberry Pi first)

**Created:** 2026-12-20 19:20 CET
**Request:** "How can we better package this project for more Linux distros, e.g. Pi, while leveraging Nix and maybe GoReleaser-Wizard?" followed by "break this down into actionable steps, execute and verify them one at a time".
**Trigger:** a non-NixOS user on a Raspberry Pi 3 and 4 asked how to install (LinkedIn, 2026-12-19). That is the demand gate `ROADMAP.md` set for native packages on 2026-11-07.
**Tree at planning time:** `ded639f` (master, v0.7.0 released 2026-12-14).
**Principle:** one device-access contract for every install path. A native package ships exactly what the NixOS module provisions, and tests pin that equality, so the third install path cannot drift from the first two. Nothing counts as done until a real package tool reads the result.

## Outcome tree

**Outcome:** a user on Debian, Ubuntu, Raspberry Pi OS, Fedora, Arch or a derivative installs emeet-pixyd with one package command and gets the same camera access and service a NixOS user gets, on amd64, arm64 and armv7.

| Step                                                                                                     | State  | Evidence                                                                                                      |
| -------------------------------------------------------------------------------------------------------- | ------ | ------------------------------------------------------------------------------------------------------------- |
| 1. Build armv7 (`GOARM=7`) beside amd64 and arm64                                                        | DONE   | `dist/emeet-pixyd_linux_armv7.tar.gz`; `TestGoreleaser_*` pins the targets                                    |
| 2. Put the module's provisioning into package files (`packaging/`): udev rules, systemd user unit, scripts | DONE   | `TestPackaging_RulesFileIsTheNixOSModuleRules`, `TestPackaging_UnitIsTheInstallGuideUnit`, `…UnitDefaultsMatchDaemonDefaults` |
| 3. Build `.deb`, `.rpm` and Arch packages from them (`.goreleaser.yaml` `nfpms`)                         | DONE   | `GOWORK=off goreleaser release --snapshot --clean --skip=publish --skip=sign` exit 0; 9 packages per snapshot  |
| 4. Satisfy the distribution tooling: lintian at warning level, manual pages, AppStream metadata, changelog | DONE   | every finding of the last CI lintian run has a fix (table below); `appstreamcli validate --pedantic` passes; `groff -man -ww` is silent |
| 5. Pin the packages to the tree so they cannot drift                                                     | DONE   | `TestPackaging_ManPageListsEveryCommand`, `…ManPageListsEveryEnvironmentVariable`, `…ReleaseFactsMatchTheChangelog`, `…MetaInfoMatchesUdevRules` (each proven to fail on a planted defect) |
| 6. Let CI prove the install on every push                                                                | WRITTEN | `go-test.yml` validate job: apt install and remove, `appstreamcli`, `man`, lintian `--fail-on warning`, rpm and Arch inspection, arm binaries under qemu. The job has not run on these commits (see Open) |
| 7. Let the release smoke job repeat it on the published files                                            | WRITTEN | `release.yml` smoke job: checksums, the `.deb`, man page, metainfo, changelog version, arm binaries under qemu |
| 8. Make the path findable: install guide, landing page, hero                                             | DONE   | website battery green in a scratch build: 26 pages, drift guards, `html-validate`, 182 unit tests, 38 browser checks |
| 9. Record it: CHANGELOG, FEATURES, ROADMAP, TODO_LIST, AGENTS, glossary, RELEASING                        | DONE   | `TestFeaturesSummary_MatchesRows`, `TestChangelog_ReleaseHeadingsAreDateOrdered`, `TestPackaging_*`, `TestWebsiteDocs_*` |
| 10. A Home Manager module for non-NixOS Home Manager users                                                | OPEN   | TODO_LIST #373; new public option names deserve their own pass                                              |

### Lintian findings of the last CI run and their fixes

| Finding                                             | Fix                                                                                   |
| --------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `E: statically-linked-binary`                       | `packaging/debian/lintian-overrides` (a static Go binary is the point)                |
| `E: no-changelog` (non-native package)              | `packaging/changelog.yaml`, written as Debian `changelog.Debian.gz` and rpm `%changelog` |
| `W: no-manual-page` for `emeet-pixyd` and `emeet-pixy` | `packaging/man/emeet-pixyd.1`, `packaging/man/emeet-pixy.1`                          |
| `W: maintainer-script-ignores-errors` (postinst, postrm) | `packaging/reload-udev.sh` runs its body under `set -e` in a subshell              |
| `W: appstream-metadata-missing-modalias-provide`    | three `<modalias type="usb">` lines in the metainfo, pinned to the udev rules         |
| `W: absolute-symlink-in-top-level-folder`           | `emeet-pixy -> emeet-pixyd` (relative)                                                 |

## Decisions

- **GoReleaser `nfpms` for `.deb`, `.rpm` and Arch.** One source tree, three formats, built on the tag that already publishes the tarballs. Alpine is not built: without a systemd user session the unit is useless there; it is a candidate when someone asks.
- **GoReleaser-Wizard is a reference and a validator, not a generator.** Its daemon template carries no `nfpms` block despite its README, and `generate` would replace a tuned config with a generic one. Used: `goreleaser-wizard validate` as a last gate (config valid, workflow valid; its "Main directory not found" finding expects a `cmd/` layout this repo deliberately lacks, see the flat-layout ADR).
- **The helper tools are `Recommends`, never `Depends`.** The daemon degrades by omission and reports each missing tool at startup.
- **The package changelog is curated, like the release notes.** `packaging/changelog.yaml` carries user-facing notes per release, and `TestPackaging_ReleaseFactsMatchTheChangelog` fails the tag's `verify` job when a release forgets its entry.
- **Docs and website land before the release that publishes the files.** The website and the install guide already describe the packages. The hero never links an asset the latest release lacks: until the next tag, its armv7 button leads to the build instructions (`landing.spec.ts`, "download button").
- **A Home Manager module is deferred, not dropped.** It is the right next Nix step for non-NixOS users (TODO_LIST #373).

## Verification log (2026-12-20)

| Gate                                                                                             | Result                                                                 |
| ------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------- |
| `GOWORK=off goreleaser check`                                                                    | exit 0                                                                 |
| GoReleaser snapshot with the real notes                                                          | exit 0; deb, rpm and Arch files inspected with `dpkg-deb`, `rpm`, `tar` |
| CI's rpm and Arch inspection script, run locally                                                 | exit 0                                                                 |
| `appstreamcli validate --no-net --pedantic` on the metainfo                                      | validation successful                                                  |
| `groff -man -ww` on both manual pages; `man --local-file` render check                            | no warnings; "emeet-pixyd track" renders                               |
| `actionlint` and `dprint check` on both workflows and the config                                 | exit 0                                                                 |
| Go drift pins (`TestPackaging_*`, `TestGoreleaser_*`, `TestWebsiteDocs_*`, `TestFeaturesSummary`) | pass; the release-fact pin fails on a planted stale date               |
| Website: build, `tsc --noEmit`, CSP patch, `html-validate`, drift guards, vitest, Playwright      | 26 pages; exit 0; 25/26 patched; exit 0; OK (173 and 898 checked); 182 passed; 38 passed |
| Whole-module lint, race tests, hermetic format check                                             | see the summary of the session that closed this plan                    |

## Errata found while executing

- `packaging/changelog.yaml` is a top-level YAML list. nfpm v2.49.1 (GoReleaser 2.20.6, the CI version) rejects a `name`/`entries` map with `cannot unmarshal !!map into chglog.ChangeLogEntries`. nfpm writes no Arch changelog, so the rpm and Arch packages ship `CHANGELOG.md` as a document.
- The AppStream component id must be reverse domain name (`io.github.larsartmann.emeet-pixyd`, also the file name) and needs a `<developer>` element; `appstreamcli --pedantic` reported both.
- A `<TabItem>` tag indented under a list item broke the MDX build of the install guide. The tags sit at column 0 now (TODO_LIST #375 reports it upstream).
- The landing page scrolled sideways at 390 px: the longer package command in the install card widened the grid track. The card carries `min-w-0`; the command scrolls inside its box.
- The hero sent a 64-bit ARM visitor without client hints (a `Linux aarch64` user agent) to the amd64 file, because `aarch64` does not match `/arm/i`. Found by the new browser test; Android and Apple Silicon user agents count as 64-bit now.
- `cmd | head -n 1 | grep -q` under `set -euo pipefail` fails a workflow step with 141 when the early-exit reader cuts the writer. The package assertions capture into a variable and match with a here-string.

## Open after this plan

- TODO_LIST #372: install the `.rpm` and the Arch package in CI (Fedora and Arch containers). Until then FEATURES keeps "Native Linux Packages" partial.
- TODO_LIST #373: Home Manager module.
- TODO_LIST #374: cut the next release, so the published assets match the website and the install guide.
- TODO_LIST #375: report the MDX mis-slice upstream.
- The CI `validate` job and the website workflow have not run on these commits: they exist only locally until the branch is pushed.
