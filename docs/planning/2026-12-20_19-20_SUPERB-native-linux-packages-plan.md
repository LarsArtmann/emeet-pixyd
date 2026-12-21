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
| 4. Satisfy the distribution tooling: lintian at warning level, manual pages, AppStream metadata, changelog | WRITTEN | every finding of the last CI lintian run has a fix (table below), and the tags the new files meet were read in lintian's own source (2.122 to 2.144); `appstreamcli validate --pedantic` passes; `groff -man -ww` is silent. The lintian run itself is pending in CI (see Open) |
| 5. Pin the packages to the tree so they cannot drift                                                     | DONE   | `TestPackaging_ManPageListsEveryCommand`, `…ManPageListsEveryEnvironmentVariable`, `…ManPageArchivesMeetDebianPolicy`, `…ReleaseFactsMatchTheChangelog`, `…MetaInfoMatchesUdevRules`, `…ChangelogNotesFitLintianWidth`, `…InitialUploadOverrideTracksTheEntries` (the release-fact pin was proven to fail on a planted defect) |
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

### Tags the first fixes would have met (read in lintian's source, 2.122 to 2.144)

Lintian is not in nixpkgs and no container runtime runs here, so the checks below were read instead of run (`lib/Lintian/Check/Debian/Changelog.pm`, `Documentation/Manual.pm`, `Udev.pm`, `tags/<letter>/<tag>.tag`).

| Tag and severity                                        | Condition                                                                                                        | What the packages do now                                                                                   |
| ------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `E: uncompressed-manual-page`, `E: poor-compression-in-manual-page` | a manual page that is not a `gzip -9n` archive                                                              | `scripts/compress-man-pages.sh` (GoReleaser `before` hook) writes `packaging/man/dist/*.1.gz` for all three formats |
| `W: wrong-name-for-changelog-of-native-package`         | a version without a Debian revision makes the package native, and native packages ship `changelog.gz`           | `release: 1` in the `nfpms` block: deb `X.Y.Z-1`, rpm release 1, Arch `pkgver X.Y.Z-1`                     |
| `W: changelog-not-compressed-with-max-compression`      | the changelog is not gzip at level 9                                                                            | not met: nfpm writes `changelog.Debian.gz` with `gzip.BestCompression` (line 542 of `deb/deb.go`)         |
| `W: initial-upload-closes-no-bugs`                      | one changelog entry in revision 1 and no `Closes`                                                               | an override line in `packaging/debian/lintian-overrides`; a Go pin removes it with the second entry       |
| `W: debian-changelog-line-too-long`                     | a line of the latest entry from 80 columns                                                                       | `TestPackaging_ChangelogNotesFitLintianWidth`                                                               |
| `W: appstream-metadata-validation-failed`               | `appstreamcli validate-tree` fails                                                                              | not met: validation passes in `--pedantic` mode                                                            |
| `W: bad-whatis-entry`, `groff-message`                  | `lexgrog` or `man --warnings` complains about the page                                                          | not met locally: both silent on the `.1.gz` archives                                                        |
| `W: package-contains-timestamped-gzip`                  | a `.gz` in the package stores a time after the changelog entry                                                 | not met: `gzip -n` leaves the manual pages' timestamp at zero and nfpm writes the changelog without one; both headers read `00 00 00 00` |

## Decisions

- **GoReleaser `nfpms` for `.deb`, `.rpm` and Arch.** One source tree, three formats, built on the tag that already publishes the tarballs. Alpine is not built: without a systemd user session the unit is useless there; it is a candidate when someone asks.
- **GoReleaser-Wizard is a reference and a validator, not a generator.** Its daemon template carries no `nfpms` block despite its README, and `generate` would replace a tuned config with a generic one. Used: `goreleaser-wizard validate` as a last gate (config valid, workflow valid; its "Main directory not found" finding expects a `cmd/` layout this repo deliberately lacks, see the flat-layout ADR).
- **The helper tools are `Recommends`, never `Depends`.** The daemon degrades by omission and reports each missing tool at startup.
- **The package changelog is curated, like the release notes.** `packaging/changelog.yaml` carries user-facing notes per release, and `TestPackaging_ReleaseFactsMatchTheChangelog` fails the tag's `verify` job when a release forgets its entry.
- **Docs and website land before the release that publishes the files.** The website and the install guide already describe the packages. The hero never links an asset the latest release lacks: until the next tag, its armv7 button leads to the build instructions (`landing.spec.ts`, "download button").
- **A Home Manager module is deferred, not dropped.** It is the right next Nix step for non-NixOS users (TODO_LIST #373).
- **`release: 1` in the `nfpms` block.** Without it the deb version has no Debian revision, which reads as a Debian-native package, and lintian then wants `changelog.gz` instead of the `changelog.Debian.gz` nfpm writes. With it the deb is `X.Y.Z-1`, the rpm release is 1 and Arch's `pkgver` is `X.Y.Z-1`; the package changelog entries are named `<X.Y.Z>-1` and the release smoke check greps that form.
- **Manual pages are compressed at package time, not committed as archives.** The `.1` sources stay reviewable text; `scripts/compress-man-pages.sh` produces the `gzip -9n` archives GoReleaser packages, and a Go test runs the hook and checks the header (no name, no timestamp, maximum compression) against the source page.
- **One lintian override is temporary.** `initial-upload-closes-no-bugs` applies to a first upload to Debian, which never happens here; the line stays exactly as long as the package changelog has one entry, and a Go test says so.

## Verification log (2026-12-20 and 2026-12-21)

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
| Whole-module lint, race tests, hermetic format check                                             | `golangci-lint run ./...` 0 issues; `go test -race -count=1 ./...` exit 0; `nix build .#checks.x86_64-linux.format --no-link` exit 0 |
| Snapshot with `release: 1`                                                                    | exit 0; deb `Version: 0.7.0~SNAPSHOT-<sha>-1`; `changelog.Debian.gz` opens with `emeet-pixyd (0.7.0-1) unstable; urgency=medium`; rpm changelog `Lars Artmann <git@lars.software> - 0.7.0-1`; Arch `pkgver = 0.7.0-1` |
| Release smoke check, run locally against the built changelog                                  | matches `v0.7.0`, `v0.8.0` and `v0.8.0-rc1`; rejects a version the changelog lacks                              |
| Compressed manual pages in the snapshot                                                        | `file`: `gzip compressed data, max compression`; header `1f 8b 08 00 00 00 00 00 02 03`; `.1.gz` listed in every deb, rpm and Arch package; `lexgrog` and `man --warnings` silent on the archives |
| CI on `bacc7d5`, the first pushed state (runs 50675359436, 50675359349, 50675359375, 2026-12-20 21:22 CET) | `Go tests`: `test` job success, `validate` job failure only at its last step; lintian 2.129.0ubuntu2.2 on the built `.deb` (version `0.0.0~SNAPSHOT-bacc7d5-1`) printed no tag at error, warning or info level, `appstreamcli` printed "Validation was successful", the rpm and Arch inspection passed; the qemu step failed because `qemu-user-static` has no installation candidate on the Ubuntu 26.04 runner. `Website build` success with 38 browser checks; `Nix` success |
| The repaired qemu steps (2026-12-21)                                                                | first repair (ask `apt-cache show qemu-user-static`) failed its CI run on `14d7db6` (run 50700662723): `apt-cache show` answers 0 for the virtual name. Second repair: install `qemu-user-static` and fall back to `qemu-user-binfmt`, then take the emulator names from `command -v`. Both the validate step and the release smoke step ran exit 0 locally in both runner generations (stubbed `sudo`, nixpkgs' qemu 11.1.2, a 24.04 stub with `-static` names); `actionlint` exit 0. Not run in CI yet |
| CI on `14d7db6` (run 50700662723, 2026-12-21 01:24 CET)                                      | `test` job success, `validate` job failure at the qemu step only (lintian, the deb install and the rpm and Arch inspection success again); `Website build` success |

## Errata found while executing

- `packaging/changelog.yaml` is a top-level YAML list. nfpm v2.49.1 (GoReleaser 2.20.6, the CI version) rejects a `name`/`entries` map with `cannot unmarshal !!map into chglog.ChangeLogEntries`. nfpm writes no Arch changelog, so the rpm and Arch packages ship `CHANGELOG.md` as a document.
- The AppStream component id must be reverse domain name (`io.github.larsartmann.emeet-pixyd`, also the file name) and needs a `<developer>` element; `appstreamcli --pedantic` reported both.
- A `<TabItem>` tag indented under a list item broke the MDX build of the install guide. The tags sit at column 0 now (TODO_LIST #375 reports it upstream).
- The landing page scrolled sideways at 390 px: the longer package command in the install card widened the grid track. The card carries `min-w-0`; the command scrolls inside its box.
- The hero sent a 64-bit ARM visitor without client hints (a `Linux aarch64` user agent) to the amd64 file, because `aarch64` does not match `/arm/i`. Found by the new browser test; Android and Apple Silicon user agents count as 64-bit now.
- `cmd | head -n 1 | grep -q` under `set -euo pipefail` fails a workflow step with 141 when the early-exit reader cuts the writer. The package assertions capture into a variable and match with a here-string.
- The release smoke check grepped the changelog for `(X.Y.Z)`, which the `X.Y.Z-1` entries made fail on every tag; it matches the revision now, and the fix was proven against stable, rc and absent versions.
- Uncompressed manual pages would have failed the validate job as lintian errors, not as the warnings the earlier findings suggested. Nothing local could say so (lintian is in no package set here), so the check's source was read before the next push.
- `ubuntu-latest` is Ubuntu 26.04, where `qemu-user-static` is a virtual package and the static emulators are `qemu-aarch64` and `qemu-arm` in `qemu-user`. `apt-cache show qemu-user-static` answers 0 there, so it cannot decide which name to use; a step should install whichever package apt has and take the names from `command -v`.

## Open after this plan

- TODO_LIST #372: install the `.rpm` and the Arch package in CI (Fedora and Arch containers). Until then FEATURES keeps "Native Linux Packages" partial.
- TODO_LIST #373: Home Manager module.
- TODO_LIST #374: cut the next release, so the published assets match the website and the install guide.
- TODO_LIST #375: report the MDX mis-slice upstream.
- TODO_LIST #376: read the first `validate` run after the next push. The qemu step and its twin in the release smoke job were repaired on 2026-12-21: Ubuntu 26.04 renamed the emulators (`qemu-user-binfmt` provides the old name, `qemu-user` ships `qemu-aarch64` and `qemu-arm`), and both steps now install whichever package apt has and take the emulator names from `command -v` (the `apt-cache show` repair failed run 50700662723). Both runner generations are proven locally only; the smoke job's proof is the next tag.
- The live install guide (deployed from `bacc7d5`) names `.deb`, `.rpm` and Arch downloads that v0.7.0 does not carry: `releases/latest/download/<package>` answers 404 until the next tag (TODO_LIST #374). The hero has a fallback; the guide does not.
- Lintian on the final files is observed now: run 50675359436 printed no tag at error, warning or info level on `bacc7d5`. The check's source was read first (table above); every prediction held.
