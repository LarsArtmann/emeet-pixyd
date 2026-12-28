# Status: native Linux packages shipped and lintian-clean in CI; website fixes verified; one CI step repaired, waiting for its proof

- **Report time:** 2026-12-21 01:14 CET (Monday)
- **HEAD at report time:** `d75fb98` (`git rev-parse --short HEAD`; working tree clean before this report was written). `master` is 12 commits ahead of `origin/master` (`bacc7d5`); nobody pushed after 2026-12-20 21:05 CET.
- **Session covered:** the packaging session's compaction transcripts start 2026-12-20 03:36 CET; the plan record is dated 19:20; the session ran to 2026-12-21 01:14 with four context compactions and three interruptions for length.
- **Task:** "How can we better package this project for more Linux Distros e.g. PI? While leveraging Nix and maybe GoReleaser-Wizard?" followed by "break this down into multiple actionable steps, execute and verify them one at a time".
- **Trigger:** a non-NixOS user on a Raspberry Pi 3 and 4 asked how to install (LinkedIn, 2026-12-19), which fired ROADMAP's demand gate for native packages.
- **Execution record:** `docs/planning/2026-12-20_19-20_SUPERB-native-linux-packages-plan.md` (outcome tree, decisions, verification log, lintian tag table).
- **Sibling report:** `docs/status/2026-12-21_00-24_openapi-contract-live-contract-tests-green-validate-job-red.md` covers the OpenAPI work of the concurrently running session and named the red `validate` job; this report owns that job.

## Scope line

**Verified in this session, with fresh command output** (logs under `/home/lars/.cache/emeet-pixyd-packaging/`):

| What | Command or artifact | Result |
| --- | --- | --- |
| GoReleaser snapshot with the real notes, last run 2026-12-20 20:41 CET | `GOWORK=off goreleaser release --snapshot --clean --skip=publish --skip=sign` (`snapshot5.log`) | exit 0; the `before` hook ran; deb `Version: 0.7.0~SNAPSHOT-<sha>-1`, `changelog.Debian.gz` opens with `emeet-pixyd (0.7.0-1) unstable; urgency=medium`, rpm changelog `Lars Artmann <git@lars.software> - 0.7.0-1`, Arch `pkgver = 0.7.0-1` |
| Compressed manual pages in that snapshot | `file`, `od -tx1 -N10`, `dpkg-deb -c`, `rpm -qpl`, `tar -tvf` on all nine packages | `gzip compressed data, max compression`; header `1f 8b 08 00 00 00 00 00 02 03`; `emeet-pixyd.1.gz` and `emeet-pixy.1.gz` listed in every deb, rpm and Arch package, mode 0644 |
| CI on `bacc7d5` (runs 50675359436 Go tests, 50675359349 Website build, 50675359375 Nix) | `gh run view --job 156368539495 --log`, `gh api …/actions/jobs/156368539495` | `test` job success; `validate` job: "Snapshot build", "Install the Debian package like a user would" and "Inspect the rpm and Arch packages" success, last step "Run the arm binaries under qemu-user" failure; Website build success; Nix success |
| lintian on the built deb, in that CI step | lintian `2.129.0ubuntu2.2`, `--no-cfg --fail-on warning --display-info dist/emeet-pixyd_linux_amd64.deb` (`ci-validate-clean.log`) | step success (under `set -euo pipefail` it reached `apt-get remove`); lintian printed no tag between `appstreamcli`'s "Validation was successful" and the remove output; the log's single `E:` line (1338) is apt's qemu message of the last step; the deb was `0.0.0~SNAPSHOT-bacc7d5-1` |
| Website in CI on `bacc7d5` | `ci-website-full.log` | `check-drift all-source: OK (173 checked)`, `check-drift links: OK (898 checked)`, Playwright `38 passed (19.3s)` |
| Repaired qemu step, 2026-12-21 00:56 CET | step body run with stubbed `apt-cache` (exit 100) and `sudo`, emulators from `nix shell nixpkgs#qemu` (`run-qemu-step.sh`, `qemu-step.log`) | exit 0; `qemu-aarch64` and `qemu-arm` (qemu 11.1.2) both report the amd64 `--version` |
| Ubuntu 26.04 package facts | archive `Packages` index and the `qemu-user` `.deb` (`dpkg-deb -c`) | `qemu-user-binfmt` is 1.7 KB and `Provides: qemu-user-static`; `qemu-user` ("static binaries", 14.7 MB) ships `usr/bin/qemu-aarch64`, `usr/bin/qemu-arm` and no `-static` name |
| Lint, whole module | `GOWORK=off golangci-lint run --timeout 10m ./...` (`lint.log`), last run 2026-12-20 21:04 CET | `0 issues.` |
| Race suite and vet | `GOWORK=off go test -race -count=1 ./...`, `go vet ./...` (`race.log`), last run 2026-12-20 20:56 CET | `ok` for the root package (28.1 s), `internal/devicetables`, `internal/pixy`; vet exit 0 |
| Packaging pins | `go test -race -run 'TestPackaging_\|TestGoreleaser_' .` | 12 tests pass, among them `TestPackaging_ManPageArchivesMeetDebianPolicy`, `…ChangelogNotesFitLintianWidth`, `…InitialUploadOverrideTracksTheEntries` |
| Workflow and format gates, 2026-12-21 01:10 CET | `actionlint` on both workflows; `nix build .#checks.x86_64-linux.format --no-link` (last run 2026-12-20 20:54 CET); `dprint check` (01:10 CET) | actionlint exit 0; format check exit 0; `dprint check` exit 20 on `tests/webui/pnpm-lock.yaml` alone (see d6) |
| GoReleaser-Wizard | `result/bin/goreleaser-wizard validate` from this repo's root | config valid, workflow valid, "Main directory not found" (it expects a `cmd/` layout this repo deliberately lacks) |

After 2026-12-20 21:05 CET only workflows and Markdown changed; the race suite and lint were not re-run on those later trees (no Go file changed).

**NOT verified here:**

- The repaired qemu step has not run in CI. It needs a push, which this session must not do.
- `release.yml` never ran on the packaging files: no tag was cut since they exist. Its smoke job is `actionlint`-clean and its Ubuntu 26.04 branch has a local stub run, nothing more.
- The `.rpm` and Arch packages were inspected (metadata, file list), never installed.
- No package ran on a Raspberry Pi or on a real armv7 or arm64 system. The arm binaries answered `--version` under qemu-user only.
- lintian ran on a snapshot deb (`0.0.0~SNAPSHOT-bacc7d5-1`) at warning and info level, not at pedantic level, and not on a tag build.
- The lintian severities in the plan's tag table were read from lintian 2.122 and 2.144 sources; the CI runner's 2.129 was only observed through its output.
- The OpenAPI work of the other session was not reviewed here.

## What was forgotten or caught late

Radically honest list, in the order it happened:

1. **The manual pages shipped uncompressed.** The first closing summary called the packages "lintian-clean, DONE". `uncompressed-manual-page` and `poor-compression-in-manual-page` are lintian *errors* (read in lintian's source afterwards, 2026-12-20 20:20 CET). Fixed with `scripts/compress-man-pages.sh` and a Go pin.
2. **`initial-upload-closes-no-bugs`** (warning: one changelog entry in revision 1, no `Closes`) was not on my radar until the same source reading. Fixed with a temporary override and a Go pin that retires it.
3. **The release smoke grep broke on my own `release: 1` change** (`(X.Y.Z)` no longer matches `(X.Y.Z-1)`). Caught by my verification script, fixed, proven against stable, rc and absent versions.
4. **The qemu step assumed the Ubuntu 24.04 package name.** `ubuntu-latest` is Ubuntu 26.04 since the `ubuntu26/20261214.36` image, and `qemu-user-static` has no installation candidate there. Nobody could see it locally; it failed on the first pushed run and left `master` red. Repaired on 2026-12-21, unproven in CI.
5. **Two living-doc counts went stale with my own tests**: FEATURES said 36 browser checks (38 since the download-button specs), fixed 2026-12-21 01:05 CET.
6. **I reported "22 unpushed commits" and later "48" without noticing that someone else pushes**; `origin/master` moved to `bacc7d5` at 21:05 CET and CI ran.
7. **I did not read the sibling status report (written 00:24 CET) before my last summary**; it had the `validate` diagnosis 20 minutes earlier.
8. Small ones: test constants landed in a `var` block first; the wizard validator was run from the wrong directory once (it ignores its path argument); the new `.gitignore` line duplicates the generic `dist/` rule; my smoke-grep test script had a wrong expectation for the rc case.

## a) FULLY DONE

| # | Work | Evidence | Files |
| --- | --- | --- | --- |
| 1 | armv7 (`GOARM=7`) built beside amd64 and arm64; `.deb`, `.rpm` and Arch packages for all three on every release | snapshot exit 0; CI `validate` job "Snapshot build" success on `bacc7d5` (run 50675359436) | `.goreleaser.yaml` |
| 2 | The packages carry what the NixOS module provisions: udev rules, systemd user unit, relative `emeet-pixy` symlink, `gzip -9n` manual pages, AppStream metadata, per-release changelog, Debian revision (`release: 1`), maintainer scripts under `set -e` | `dpkg-deb -c` and `rpm -qpl` listings of the snapshot; `file` on the archives | `packaging/` (rules, unit, `man/*.1`, metainfo, `changelog.yaml`, `debian/`), `scripts/compress-man-pages.sh` |
| 3 | The `.deb` passes lintian at warning level and shows no tag at info level in CI | step "Install the Debian package like a user would" success on `bacc7d5`; lintian printed no tag in the job log | `packaging/debian/lintian-overrides` (two lines) |
| 4 | AppStream metadata valid under `appstreamcli validate --no-net --pedantic`, in CI and locally | "Validation was successful" in the job log | `packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml` |
| 5 | Drift pins: rules, unit, man page contents (commands, variables), release facts, modalias list, manual page archives, changelog line width, override lifetime, packaging sources | 12 `TestPackaging_*` and `TestGoreleaser_*` tests pass | `packaging_drift_test.go` |
| 6 | CI proves the install path on every push: apt install and remove, `systemd-analyze`, `udevadm verify`, `appstreamcli`, `man`, lintian, rpm and Arch inspection | six of the job's seven steps success on `bacc7d5` | `.github/workflows/go-test.yml` `validate` job |
| 7 | Website: MDX `<TabItem>` build break fixed, 390 px overflow fixed, hero falls back to build instructions when the release lacks armv7, 64-bit ARM detection fixed, download-button browser tests, docs-navigation spec updated | Website build success on `bacc7d5` and `87d9242`, 38 browser checks, drift guards OK | `website/src/components/{CTASection,HeroSection}.astro`, `website/tests/e2e/{landing,docs-navigation}.spec.ts`, `installation.mdx` |
| 8 | Living docs: CHANGELOG, FEATURES, ROADMAP, TODO_LIST, AGENTS, glossary, RELEASING, plan record | `TestFeaturesSummary_MatchesRows`, `TestChangelog_ReleaseHeadingsAreDateOrdered`, `TestWebsiteDocs_*` pass | the named files |
| 9 | GoReleaser-Wizard assessed: reference and validator, not a generator (its template has no `nfpms` block; `generate` would replace the tuned config) | `validate` output; README read | plan record, Decisions |
| 10 | Release smoke check matches the `X.Y.Z-1` changelog form | local run against the built changelog: `v0.7.0`, `v0.8.0`, `v0.8.0-rc1` match, `0.9.0` rejected | `.github/workflows/release.yml` |

## b) PARTIALLY DONE

| # | Work | Works now | Open | Blocker | Effort |
| --- | --- | --- | --- | --- | --- |
| 1 | Green `Go tests` workflow on `master` | `test` job success; `validate` job green through the rpm and Arch inspection | the repaired qemu step must pass once in CI (TODO_LIST #376) | a push; this session must not push | S |
| 2 | Release smoke job on the published packages | written, `actionlint`-clean, Ubuntu 26.04 branch proven locally with stubs | never executed; the tag-time changelog grep and the package smoke exist only as code | the next tag (#374) | S after the tag |
| 3 | "Native Linux Packages" feature | deb proven by apt, lintian, `appstreamcli`, `man` in CI | rpm and Arch are inspected, not installed; FEATURES keeps PARTIAL | TODO_LIST #372 | M |
| 4 | Website package path | install guide, CTA and hero describe the packages; hero has a fallback | `.deb`, `.rpm` and Arch downloads named by the live guide answer 404 until the next release | TODO_LIST #374 | S (tag) |
| 5 | lintian coverage of the packages | warning and info level in CI on every push | pedantic level never displayed; Debian's own lintian (2.122 in trixie) never ran | nothing | S to M |

## c) NOT STARTED

| Work | Why not | Still wanted? |
| --- | --- | --- |
| Home Manager module for non-NixOS Home Manager users (TODO_LIST #373) | deferred in the plan; new public option names deserve their own pass | yes, next Nix step |
| Installing the `.rpm` and the Arch package in CI (TODO_LIST #372) | out of this pass; needs Fedora and Arch containers | yes, closes b3 |
| Distribution repositories: APT repo, AUR, COPR, PPA | ROADMAP bullet, demand-gated; needs the owner's accounts and signing identity | owner call (question 2) |
| On-hardware verification on a Raspberry Pi 3 and 4 | no hardware in this session; qemu-user answered `--version` only | yes (question 3) |
| Upstream report of the Starlight/MDX mis-slice (TODO_LIST #375) | fix landed; the report is an external action this session must not take unsupervised | yes |
| Alpine `.apk` | declined: without a systemd user session the unit is useless there | only on demand |
| Post-install hint in all three formats (enable the user unit, re-login for `uaccess`) | idea from this session, not built | yes, small UX win |
| Man page and AppStream metadata in the Nix package | the nix derivation does not install them; the three install paths diverge there | yes, parity item |

## d) TOTALLY FUCKED UP

| # | What is broken | Severity | Root cause | Mitigation |
| --- | --- | --- | --- | --- |
| d1 | `Go tests` workflow red on every push to `master` since 2026-12-20 21:14 CET (`87d9242`, `bacc7d5`): `validate` job, step "Run the arm binaries under qemu-user", `E: Package 'qemu-user-static' has no installation candidate` | no user impact; a red workflow hides new regressions | the step named the Ubuntu 24.04 package; `ubuntu-latest` is Ubuntu 26.04 (`ubuntu26/20261214.36`), where `qemu-user-static` is virtual and the static emulators are `qemu-aarch64`/`qemu-arm` in `qemu-user` | repaired in the tree (unpushed): the step asks `apt-cache show qemu-user-static` which name to use; local stub run exit 0 |
| d2 | The same defect sat in `release.yml`: the next tag would have failed its smoke job | a release would have stopped after publishing (smoke runs after `release`) | same | repaired the same way; proof is the next tag |
| d3 | The live install guide (deployed from `bacc7d5`) tells users to download `.deb`, `.rpm` and Arch files that v0.7.0 does not carry: `releases/latest/download/<package>` answers 404 | user-facing: a Pi owner following the guide today hits a dead download | docs and website landed before the release that publishes the files; only the hero got a fallback | cut the next release (#374), or add a visible "ships with the next release" note until then |
| d4 | My first closing summary claimed "lintian-clean packages" for a deb that lintian had never read and that carried two error-level findings | trust: a claim ahead of its evidence | no local lintian, and I summarized before reading its source | corrected the same evening; CI on `bacc7d5` proved the corrected package clean |
| d5 | `master` was red before this session's fixes landed (`ded639f`): lintian findings, a `golines` finding in the OpenAPI work, the MDX build break | was blocking a clean release | three independent causes | all three green on `bacc7d5` (the `golines` one is the other session's fix) |
| d6 | `dprint check` exits 20 on `tests/webui/pnpm-lock.yaml` (quote style) | cosmetic; not a CI gate, not this session's file | lockfile regenerated without dprint, or not excluded in `dprint.json`; not investigated | none; named here for the owner of that file |

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Suggested fix |
| --- | --- | --- | --- |
| e1 | lintian cannot run on this host (in no package set, no container runtime) | two error-level findings and one warning were found only by reading source; the real run came a day later, in CI | keep lintian in CI on every push (done); add a Debian trixie lintian pass in a container job; or allow one container runtime on the host |
| e2 | apt package names are written from memory | d1 and d2: two red workflows for one renamed package | check the runner image's `*Readme.md` or the archive's `Packages` index before a step depends on a package (now in AGENTS.md) |
| e3 | Ubuntu-only workflow steps have no local proof | defects surface only after a push | run each step body locally with stubbed `apt-cache`/`sudo` and nixpkgs tools, as done for the qemu step; keep the extracted step under `~/.cache` |
| e4 | "Clean" was claimed for a checker that had not run | over-claiming in a summary | label such results "reasoned from source" until the run exists (the plan record does now) |
| e5 | Docs and website for a feature can go live before the feature's release | d3: a public page with dead downloads | either cut the release first and deploy the docs with it, or gate the package copy on `release.json` carrying the assets (the hero already does) |
| e6 | The nix derivation and the native packages install different file sets | three install paths, two device-access contracts on paper, one in CI | install the man page and the AppStream metadata from `packaging/` in `package.nix`, and pin the parity with a test |
| e7 | `packaging/changelog.yaml` repeats one commit SHA for all three notes | a reader cannot trace a note to its change | cite the real feature commits, or drop the `commit` field where it adds nothing |
| e8 | The package changelog has one entry (0.7.0-1) for a version that was never packaged | a small fiction until the 0.8.0 entry lands | accept for one release; from 0.8.0 on every packaged release has its entry |
| e9 | This session needed four compactions; the lintian source reading ran inline | context pressure, three interruptions | hand such a source-reading sweep to a subagent with a written question list (the first attempt was interrupted with the session) |
| e10 | The auto-commit daemon sweeps intermediate states (known) | history is `chore: auto-commit` noise; a release-fact pin had to be written against noise | accepted; the curated changelog and release notes are the answer, as documented |

## f) Next things to get done

Ranked by impact. "Tracked" names the TODO_LIST row; the rest is new unless marked as roadmap fuel.

| # | Task | Impact | Effort | Category | Tracked |
| --- | --- | --- | --- | --- | --- |
| 1 | Push `master` and read the first `validate` run: the repaired qemu step must pass | Critical | S | CI | #376 |
| 2 | Cut v0.8.0: curate `[Unreleased]`, date the heading in the commit before the tag, add the `0.8.0-1` entry to `packaging/changelog.yaml` and the `<release>` line to the metainfo | Critical | M | Release | #374, shared with #369 |
| 3 | Close the live 404 window of d3: the release, or a visible "ships with the next release" note on the install guide | High | S | Documentation | #374 |
| 4 | Install the `.rpm` and the Arch package in CI (container jobs on Fedora and Arch), then flip "Native Linux Packages" to functional | High | M | CI | #372 |
| 5 | Build a tag-shaped snapshot in the `validate` job (temporary annotated tag, `goreleaser release --snapshot`) and run the release smoke checks against it, so tag-time paths are proven before a tag | High | S | CI | new |
~~| 6 | Run lintian on the tag build in the smoke job too, not only on the snapshot **→ routed to TODO_LIST.md, the "Release smoke job: run lintian on the published" row** | High | S | CI | new |~~ done at `fcbfbb1` (the smoke job lints the published .deb)
| 7 | Install the man page and the AppStream metadata in the nix package; pin the parity with a test | Medium | S | Feature | new |
| 8 | Print a post-install hint in all three formats: enable the user unit, re-login once for `uaccess` | Medium | S | UX | new |
| 9 | Run lintian once with `--pedantic` and once from a Debian trixie container; record or override what it reports | Medium | M | Quality | new |
| 10 | Add a Go pin that the release smoke grep's pattern matches the `packaging/changelog.yaml` entry (today only a cached script proves it) | Medium | S | Quality | new |
| 11 | Home Manager module (`homeManagerModules.default`) | Medium | M | Feature | #373 |
| 12 | Verify the armv7 and arm64 packages on a Raspberry Pi 3 and 4, or a Pi OS rootfs under qemu | Medium | L | Quality | new (question 3) |
| 13 | APT repository on GitHub Pages (signed, `aptly` or `reprepro`) so Debian users get updates | Medium | L | Feature | ROADMAP (question 2) |
| 14 | AUR package and COPR project for Arch and Fedora users | Medium | M | Feature | ROADMAP (question 2) |
| 15 | Add a `cosign verify-blob` and `gh attestation verify` walkthrough to the install guide so users can check a download | Medium | S | Documentation | new |
| 16 | Cite the real feature commits in `packaging/changelog.yaml`, or drop the `commit` field | Low | S | Cleanup | new |
| 17 | Drop the redundant `/packaging/man/dist/` line from `.gitignore` (the generic `dist/` rule covers it) | Low | S | Cleanup | new |
| 18 | Exclude or format `tests/webui/pnpm-lock.yaml` for dprint (owner of that file) | Low | S | Cleanup | new, not this session's file |
| 19 | Report the Starlight/MDX mis-slice upstream | Low | S | Community | #375 |
| 20 | State in ROADMAP why Snap and Flatpak are not targets (systemd user unit, udev) | Low | S | Documentation | new |
| 21 | Add a "Distribution packages" docs page: apt, dnf and pacman commands, file names per architecture, how to verify checksums | Medium | M | Documentation | new |
| 22 | Let the landing page offer the three package formats beside the tarball once the release carries them | Medium | S | Website | new |
| 23 | Re-run the race suite and lint on the tree that is pushed with the qemu repair (only workflows and Markdown changed since the last run) | Medium | S | Quality | new |
| 24 | Add `Vcs-Browser` and `Vcs-Git` to the deb control fields | Low | S | Packaging | new |
| 25 | Check that the postinst's `udevadm control --reload` works on Raspberry Pi OS's udev (needs item 12) | Medium | S | Quality | blocked by 12 |
| 26 | After the release, confirm the hero shows real sizes for armv7 and the fallback branch is dead code | Low | S | Website | new |
| 27 | Add the rpm and Arch package of each release to the SLSA attestation consumer walkthrough (`gh attestation verify <file>`) | Low | S | Documentation | new |
| 28 | Archive or annotate this report and the sibling report once their open items are harvested | Low | S | Documentation | docs-health ritual |

## g) Questions I cannot answer myself

1. **The next release.** The live install guide names package downloads that 404 until v0.8.0 exists (d3), and the OpenAPI session wants the same release for its contract (its question 1). Do you cut the tag once the pushed `validate` job is green, and should I prepare it (curate `[Unreleased]`, date the heading, add the `packaging/changelog.yaml` entry and the metainfo release line)? I did not prepare it because dating the heading is a public announcement and the tag is yours.
2. **Distribution reach beyond GitHub Release files.** An APT repository, an AUR package and a COPR project would put emeet-pixyd behind `apt`, `pacman` and `dnf` upgrades. They need your accounts, namespaces and a signing key I must not choose: which of the three do you want, and under which identity?
3. **Real hardware.** The arm packages ran under qemu-user only. Is there a Raspberry Pi 3 or 4 I can use for an on-hardware install test, or should we ask the LinkedIn user who runs a Pi 3 and 4 to try the packages right after the release?

## Addendum (2026-12-21 01:45 CET)

Written in the same session because `master` was pushed again at 01:24 CET (`14d7db6`) and CI ran on the first repair of the qemu step:

- Run 50700662723 on `14d7db6`: `test` job success, `validate` job failure at the same step ("Run the arm binaries under qemu-user"); the deb install with lintian, `appstreamcli` and `man`, and the rpm and Arch inspection passed again; `Website build` success. The failure text is unchanged (`E: Package 'qemu-user-static' has no installation candidate`, `ci-validate-failed2.log`).
- Cause: the first repair asked `apt-cache show qemu-user-static`, which answers 0 for the virtual name on that runner, so the step installed the name that has no candidate. A probe I could not run locally and assumed from apt's documented messages.
- Second repair, in the tree at 01:45 (unpushed): both steps install `qemu-user-static` and fall back to `qemu-user-binfmt` when apt has no candidate, then take the emulator names from `command -v`. The validate step and the release smoke step each ran exit 0 locally in both runner generations (stubbed `sudo`, nixpkgs' qemu 11.1.2, `~/.cache/emeet-pixyd-packaging/run-qemu-step2.sh` and `qemu-*-step-*.log`); `actionlint` and `dprint check` on the workflows exit 0.
- d1 and d2 stay open until a push proves the second repair (TODO_LIST #376, f1). Nothing else in this report changed.
- Harvest of section (f): f5 to f10 became TODO_LIST #377 to #381; f15, f20, f21, f22 and f24 became one ROADMAP bullet ("Package polish backlog"); every other item names its existing row.
