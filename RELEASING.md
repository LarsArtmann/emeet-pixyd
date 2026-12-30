# RELEASING.md — Release Runbook

How to cut a release of emeet-pixyd. The human act is exactly one step: **cut the
annotated tag** (auto-tagging is deliberately deleted). Everything mechanical
after the tag push is automated by `.github/workflows/release.yml` and
`.goreleaser.yaml`, and the website rebuilds itself once the release is out.

The pipeline was adopted 2026-11-07 (first release through it: v0.6.0). Source
plan: `docs/planning/2026-11-07_06-48_SUPERB-release-pipeline-hardening.md`.
The notes mechanism changed 2026-12-13 (first release through it: v0.7.0): the
GitHub Release body is the tag's `CHANGELOG.md` section.

---

## 1. Version scheme — three shapes, one contract

| Build source          | `--version` renders                      | Set by                                                        |
| --------------------- | ---------------------------------------- | ------------------------------------------------------------- |
| GoReleaser release    | `v0.6.0` (the tag)                       | `-X main.buildVersion=v{{ .Version }}` in `.goreleaser.yaml`  |
| `nix build` / NixOS   | git commit SHA (`<rev>`, `-dirty` aware) | `flake.nix` `version = self.rev or self.dirtyRev or "dev"`    |
| `go build` / `go run` | `dev`                                    | `main.go` `var buildVersion = "dev"` default                  |

**The update checker's contract** (`update.go`, doc comment at the top):

- Release binaries (`vX.Y.Z`) are compared **numerically** (semver cores) against
  the latest GitHub release tag. The `v`/`V` prefix is stripped before parsing.
- Nix builds (bare git SHA) are resolved via the **GitHub compare API** — only a
  commit strictly behind the release tag counts.
- `dev` builds can never be compared and **never touch the network**.
- Off switch: `EMEET_PIXYD_UPDATE_CHECK=off` / `hardware.emeet-pixy.updateCheck = false`.

The `v` prefix in the ldflags template is LOAD-BEARING for the numeric channel —
never change `-X main.buildVersion=v{{ .Version }}` to a bare `{{ .Version }}`.

Surfaces that render the version: `emeet-pixyd --version`, the `version` socket
command (appends update-available info), `/api/status` `version` field, Waybar
tooltip, web panel footer.

## 2. Pre-tag checklist (all must be green)

Run the local gates below as one command with `scripts/pre-tag-check.sh`: it executes each CI/runbook gate in order and prints a PASS/FAIL/SKIP matrix (`--list` prints the gate table, `--fast` skips the nix and race-suite gates, `--only <gate>` runs one gate).

1. **CHANGELOG curated** — `[Unreleased]` content moved into
   `[X.Y.Z] - YYYY-MM-DD`, the `[Unreleased]` placeholder (three `Nothing yet.`
   categories) left behind, headline items first in each subsection. The
   heading date is written on tag day: a dated section is announced at once by
   the website's changelog page and `/release-notes.xml`, so never date a
   section you are not about to tag (a `[0.7.0]` heading dated 2026-12-04 was
   announcing a release that did not exist on the live feed by 2026-12-13). If
   the tag is cut later than the curation, move the date first.

   The same change records the release for the packages themselves
   (`TestPackaging_ReleaseFactsMatchTheChangelog` fails the `verify` job at
   the tag otherwise): a new first entry in `packaging/changelog.yaml`
   (`semver` as `<X.Y.Z>-1`, the version the packages carry; `date`; a few
   user-facing notes; it becomes Debian's
   `changelog.Debian.gz` and the rpm `%changelog`) and a new first
   `<release>` line in
   `packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml`. A release that
   adds or changes commands also updates `packaging/man/emeet-pixyd.1`
   (`TestPackaging_ManPageListsEveryCommand` fails otherwise). The packages
   ship the manual pages as `gzip -9n` archives: GoReleaser's before hook runs
   `scripts/compress-man-pages.sh` into the ignored `packaging/man/dist/`, so
   edit only the `.1` sources. Check the metadata and the manual page with the
   tools CI uses:
   ```bash
   nix shell nixpkgs#appstream -c appstreamcli validate --no-net --pedantic \
     packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml
   nix shell nixpkgs#groff -c groff -man -ww -Tutf8 packaging/man/emeet-pixyd.1 > /dev/null
   ```
   Keep every note under 80 columns and a plain YAML scalar: nfpm reads the
   file when GoReleaser builds the packages, and a ": " inside an unquoted
   note fails every package with `mapping values are not allowed in this
   context` (the v0.8.0 prep hit it on 2026-12-30; only the snapshot build
   saw it). `TestPackaging_ChangelogParsesAsYAML` reads the file as nfpm
   does, `TestPackaging_ChangelogNotesFitLintianWidth` keeps the width, and
   `TestPackaging_InitialUploadOverrideTracksTheEntries` keeps a lintian
   override exactly as long as it applies (the
   `initial-upload-closes-no-bugs` line left with the second entry, 0.8.0).
2. **Read the notes the release page will show** —
   `scripts/release-notes.sh CHANGELOG.md X.Y.Z` prints exactly what
   `release.yml` hands to GoReleaser as `--release-notes`. A tag without a
   section fails the release job before anything is published.
3. **CI green at HEAD on master** — `gh run list --branch master --limit 5`;
   Go tests (incl. the GoReleaser `validate` job), Nix, and Website build
   (incl. `lint-workflows`) all green. Red master forbids tagging. CI also
   proves what a local run cannot: the pinned linter under the runner's Go
   patch release, govulncheck against a fresh database, the fuzz loop.
4. **Local snapshot build passes**, with the real notes:
   ```bash
   scripts/release-notes.sh CHANGELOG.md 0.8.0 > "${TMPDIR:-/tmp}/release-notes.md"
   GOWORK=off goreleaser release --snapshot --clean --skip=publish --skip=sign \
     --release-notes="${TMPDIR:-/tmp}/release-notes.md"
   ```
   Gotcha: `--snapshot --skip=publish` does **NOT** skip signing (cosign runs
   locally only when installed; in CI the validate job must pass `--skip=sign`
   explicitly because cosign is only installed in the release job).

   The snapshot also builds the native packages. Look at one of each format
   before a tag (lintian, Debian's policy checker, is not in nixpkgs and runs
   only in the CI validate job):
   ```bash
   nix shell nixpkgs#dpkg nixpkgs#rpm -c sh -c '
     dpkg-deb -I dist/emeet-pixyd_linux_amd64.deb
     dpkg-deb --fsys-tarfile dist/emeet-pixyd_linux_amd64.deb \
       | tar -xO ./usr/share/doc/emeet-pixyd/changelog.Debian.gz | zcat
     rpm -qp --changelog dist/emeet-pixyd_linux_armv7.rpm
     rpm -qp --recommends dist/emeet-pixyd_linux_armv7.rpm'
   tar --use-compress-program=unzstd -xOf dist/emeet-pixyd_linux_arm64.pkg.tar.zst .PKGINFO
   ```
5. **`GOWORK=off goreleaser check`** — config lint.
6. Optional but recommended: `GOWORK=off go test -race -count=1 ./...` locally
   (CI's `verify` job re-runs it at the tag).

## 3. Cut the release

```bash
VERSION=0.8.0   # the version whose CHANGELOG.md section is curated

# 1. The curation is committed and the tree is clean
git status --short

# 2. Annotated tag — headline features, not every commit
git tag -a "v${VERSION}" -m "Release v${VERSION} — <tagline>

Key changes:
- <headline 1>
- <headline 2>
- <headline 3>"

# 3. Verify the tag points where you think
git tag --points-at HEAD
git show "v${VERSION}:go.mod" | head -3

# 4. Push master first, then the tag
git push origin master
git push origin "v${VERSION}"
```

Tag message convention (matches v0.4.0/v0.5.0): first line
`Release vX.Y.Z — <one-line identity>`, blank line, `Key changes:` + a handful
of user-facing bullets.

A tag push triggers, in order:

1. **`verify`** — `go vet` + `go test -race -count=1` at the tagged commit.
2. **`release`** — `scripts/release-notes.sh` extracts the tag's `CHANGELOG.md`
   section (a missing section fails here, with nothing published); GoReleaser
   builds linux amd64, arm64, and armv7, archives (`README` + `LICENSE`), the
   native `.deb`/`.rpm`/Arch packages for the same three architectures (built
   from the udev rules, the user unit, and the maintainer script under
   `packaging/`), `checksums.txt`, a keyless cosign bundle, and creates the
   GitHub Release with that section as its body (header linked to the
   changelog at the tag, install one-liners and verify instructions in the
   footer); then `attest-build-provenance` attests every tarball and package
   that `checksums.txt` lists.
3. **`smoke`** — downloads the just-published amd64, arm64, and armv7 tarballs
   and the amd64 `.deb`, `sha256sum -c` verifies them, runs the amd64
   tarball's `--version`, installs the `.deb` with apt and checks the installed
   `emeet-pixy --version`, and runs both arm binaries under qemu-user, each
   asserted equal to the tag. It also runs lintian (`--fail-on warning`) on
   the published amd64 `.deb`, the same check the `validate` job applies to
   the snapshot: the tag build is a second build of the same package config,
   so a lintian regression must surface on the published asset too, even
   though the smoke job runs after publication and cannot unpublish. (A
   smoke failure is a red X *after* a completed
   publish — benign, fix-forward.)
4. **`Nix`** — nix.yml also triggers on `v*` tags, proving the flake builds at
   the exact release commit.
5. **`Website build`** — `website.yml` runs again when the `Release` run
   succeeds (`workflow_run`): it refreshes the release facts (version, tarball
   sizes) and deploys, so the download button, the changelog page and the
   release feed show the new version without a manual deploy.

## 4. Post-tag verification

```bash
gh run watch <release-run-id>   # or gh run list --workflow release.yml
gh release view v0.8.0          # 3 tarballs, 9 packages, checksums.txt, its cosign bundle and the two openapi-v0.8.0 documents; body = the CHANGELOG section
```

End-to-end proof (the `smoke` job automates the first half; do the signature
and attestation parts once per release until the smoke job covers them):

```bash
cd "$(mktemp -d)"
base="https://github.com/LarsArtmann/emeet-pixyd/releases/download/v0.8.0"
curl -fsSL -O "${base}/checksums.txt" -O "${base}/emeet-pixyd_linux_amd64.tar.gz"
sha256sum -c checksums.txt --ignore-missing
tar -xzf emeet-pixyd_linux_amd64.tar.gz && ./emeet-pixyd --version   # want: emeet-pixyd v0.8.0

# Signature of the checksums file (cosign, keyless via GitHub OIDC)
nix shell nixpkgs#cosign -c cosign verify-blob checksums.txt \
  --bundle checksums.txt.bundle.json \
  --certificate-identity-regexp '^https://github\.com/LarsArtmann/emeet-pixyd/\.github/workflows/release\.yml@refs/tags/' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com'

# Build provenance (SLSA): the subject is a TARBALL, never checksums.txt
gh attestation verify emeet-pixyd_linux_amd64.tar.gz --repo LarsArtmann/emeet-pixyd \
  --signer-workflow LarsArtmann/emeet-pixyd/.github/workflows/release.yml \
  --source-ref refs/tags/v0.8.0
gh attestation verify emeet-pixyd_linux_arm64.tar.gz --repo LarsArtmann/emeet-pixyd \
  --signer-workflow LarsArtmann/emeet-pixyd/.github/workflows/release.yml \
  --source-ref refs/tags/v0.8.0

# Native packages: one per format, version and architecture as expected
# (the smoke job does the real apt install on its runner)
curl -fsSL -O "${base}/emeet-pixyd_linux_amd64.deb" -O "${base}/emeet-pixyd_linux_armv7.rpm"
nix shell nixpkgs#dpkg -c dpkg-deb --field emeet-pixyd_linux_amd64.deb Version          # want: 0.8.0
nix shell nixpkgs#rpm -c rpm -qp --queryformat '%{version} %{arch}\n' \
  emeet-pixyd_linux_armv7.rpm                                                       # want: 0.8.0 armv7hl
```

`gh attestation verify checksums.txt` answers 404 by design: the checksums file
is signed, not attested. The strict form (`--signer-workflow`, `--source-ref`)
was proven against the published v0.6.0 attestation (the same command with
`refs/tags/v0.5.0` fails).

Archives and native packages are version-less (`emeet-pixyd_linux_amd64.tar.gz`,
`emeet-pixyd_linux_armv7.deb`), so stable `/releases/latest/download/…` URLs
always work.

## 5. Mutability rules

- **Tags are immutable.** Once pushed (and once the Go module proxy notices —
  irrelevant for a binary-only repo, but the discipline holds), a tag is never
  moved, re-cut, or deleted. A bad release is **fix-forward**: cut vX.Y.Z+1.
- The **GitHub Release object** (notes text, draft state) is not the tag and MAY
  be edited/redrafted after the fact.
- Never re-point an existing tag at a different commit to "fix" artifacts.

## 6. Prerelease (rc) channel

`release.prerelease: auto` in `.goreleaser.yaml`: any tag carrying a pre-release
suffix (`v0.7.0-rc.1`, `-beta.2`) is automatically marked **pre-release** on
GitHub and is excluded from the "Latest" designation — update checker and
`/releases/latest` URLs keep pointing at the last stable.

rc cut process: same as §3 but tag `vX.Y.Z-rc.N`. The notes are those of the
`X.Y.Z` section (`release-notes.sh` falls back to the base version), so cut an
rc only after that section is curated. An rc is the cheap way to prove a
changed release pipeline (notes path, `prerelease: auto`) with nothing at
stake. Verify the release page shows the pre-release badge. When the rc is
blessed, cut the final `vX.Y.Z` tag (rc tags are never mutated into finals).

Measured on 2026-12-30 with a snapshot under
`GORELEASER_CURRENT_TAG=v0.8.0-rc.1` (the rc channel itself is still
unexercised: v0.6.0 to v0.8.0 all shipped as finals): GoReleaser stamps an rc
into the packages as `0.8.0~rc.1-1` and into `--version` as `v0.8.0-rc.1`,
while the Debian changelog keeps the `0.8.0-1` line of
`packaging/changelog.yaml`, so the smoke job's `--version` compare and its
changelog grep both pass for an rc tag.

## 7. Gotchas (each one bit a real session)

- **`GOWORK=off` for every Go/goreleaser command** — a parent `go.work` exists
  that does not include this project.
- **Snapshot ≠ publish-skip for signing** — `--skip=publish` alone still runs
  the cosign step; the validate job passes `--skip=sign` too.
- **Linux-only by construction** — `GOOS=darwin go build ./...` fails on the
  Linux-only error-family wrappers (`undefined: Wrapf` in `internal/pixy`), the
  uevent netlink listener, and hidraw. Linux amd64, arm64, and armv7 are the
  shipped targets; there is intentionally no darwin build.
- **`nfpm` scripts are file paths, never inline text** — the three package
  formats share `packaging/reload-udev.sh` (nfpm opens the file). Arch needs
  `archlinux.scripts.postupgrade` set explicitly: pacman calls `post_upgrade`
  on upgrades and `post_install` only on a fresh install.
- **`.ConventionalExtension` carries the dot** — `{{ .ConventionalExtension }}`
  already renders `.deb`, so a literal dot in front of it produces
  `emeet-pixyd_linux_amd64..deb`.
- **`overrides.<format>.fields` is not a key** — `goreleaser check` rejects it;
  deb control fields live under the top-level `deb.fields`.
- **lintian is not in nixpkgs** — the `.deb` policy check runs in the CI
  validate job (Ubuntu runner). Locally, inspect with
  `nix shell nixpkgs#dpkg nixpkgs#rpm` (`dpkg-deb -I`/`-c`/`-e`,
  `rpm -qpi`/`-qp --recommends`).
- **Single-tag assumption** — GoReleaser runs on tag pushes only and reads
  `GORELEASER_CURRENT_TAG` from that single tag; do not add multi-tag
  (changelog-per-module) setups here.
- **`GOWORK` env is set at the workflow level** in release.yml; don't remove it
  to "simplify" — CI would inherit the runner's (absent) workspace state.
- **Auto-commit daemon** may sweep intermediate states into `chore:` commits
  while you work; its gate (go build + vet) holds broken builds, not a failing
  test or a lint finding, and nix/website breakage only surfaces at their own
  gates. Run a new test in the same step that writes it.
- **A package changelog note is a plain YAML scalar** — nfpm parses
  `packaging/changelog.yaml` when GoReleaser builds the packages; a ": "
  inside an unquoted note fails every package with `mapping values are not
  allowed in this context`, and a " #" would cut the note at the comment
  sign. `TestPackaging_ChangelogParsesAsYAML` reads the file as nfpm does
  (the v0.8.0 prep reached the snapshot build with one).
- **The website suite runs after the release refresh** — the `Website build`
  workflow rewrites `src/data/release.json` from the GitHub API in its build
  job BEFORE `pnpm exec vitest run`, so on the first run after a release that
  file carries the new release. A unit test must never assert its content:
  `release-info.test.ts` asserted the committed file lacks the armv7 tarball,
  the first post-release run of v0.8.0 (52648206400) failed there and the
  deploy job was skipped until `d70839b` made the case fixture-only.
- **The notes come from the changelog, not from commits** — the history is
  mostly `chore: auto-commit` sweeps, so commit-derived notes were uncurated;
  there is no top-level GoReleaser `changelog:` block to tune. The only
  `changelog:` key is the `nfpms` one, and it names `packaging/changelog.yaml`:
  the per-release history inside the packages.
- **`packaging/changelog.yaml` is a top-level list** — nfpm (v2.49.1 in
  GoReleaser 2.20.6; the config still builds on 2.20.7, snapshot-verified
  2026-12-28) parses the file as entries directly; a `name:`/`entries:`
  map fails the build with `cannot unmarshal !!map into
  chglog.ChangeLogEntries`. nfpm writes no changelog into the Arch package
  (`.CHANGELOG` is never produced), so the rpm and Arch packages ship
  `CHANGELOG.md` as a document instead.
- **`release: 1` keeps the packages conventional** — nfpm's `release` is the
  Debian revision (`0.8.0-1`), the rpm `Release`, and Arch's `pkgrel` (nfpm
  folds it into `pkgver`). A deb without the revision reads as a Debian-native
  package, which ships `changelog.gz`, not the `changelog.Debian.gz` these
  packages carry; the entries of `packaging/changelog.yaml` are therefore
  named `<X.Y.Z>-1`.
- **lintian requires `set -e` in a shell maintainer script**
  (`maintainer-script-ignores-errors` fires without it, and the validate job
  fails on warnings). `packaging/reload-udev.sh` runs its body in a subshell
  so the errexit stays local: rpm concatenates scriptlets into one shell and
  pacman sources the `.INSTALL` functions, where a bare `set -e` would leak
  into other packages' scripts.
- **AppStream metadata has two hard rules** — the component `<id>` must be a
  reverse domain name (`io.github.larsartmann.emeet-pixyd`, also the file
  name) and `metadata_license` must be one of the permissive documentation
  licences (`CC0-1.0`; a plain `MIT` fails validation).
  `appstreamcli validate --no-net --pedantic` is the gate and runs in the CI
  validate job.
- **A `.deb` must satisfy lintian at warning level** — the validate job runs
  `lintian --fail-on warning`: symlinks are relative (`emeet-pixy ->
  emeet-pixyd`), the binary ships with a `changelog.Debian.gz`, and the
  overrides in `packaging/debian/lintian-overrides` are
  `statically-linked-binary` (a static Go binary is the point) and
  `maintainer-script-calls-systemctl`; `initial-upload-closes-no-bugs` left
  with the second changelog entry (0.8.0).
- **Manual pages ship as `gzip -9n` archives** — lintian reports
  `uncompressed-manual-page` and `poor-compression-in-manual-page` as errors
  (Debian Policy 12.1). GoReleaser's `before` hook runs
  `scripts/compress-man-pages.sh`, which writes the ignored
  `packaging/man/dist/` from the `packaging/man/*.1` sources;
  `TestPackaging_ManPageArchivesMeetDebianPolicy` runs the hook and checks
  the archives' header and content.
- **A dated heading is a public announcement** — the website renders every
  dated `CHANGELOG.md` section (changelog page and feed) on its next deploy;
  date a section only in the commit that immediately precedes its tag.
- **`ubuntu-latest` is Ubuntu 26.04, which renamed the qemu user emulators** —
  `qemu-user-static` has no installation candidate there (a virtual package
  that `qemu-user-binfmt` provides), and the static emulators ship in
  `qemu-user` as `qemu-aarch64` and `qemu-arm`. The smoke job installs
  `qemu-user-static` and falls back to `qemu-user-binfmt` when apt has no
  candidate, then takes the emulator names from `command -v`
  (`apt-cache show qemu-user-static` answers 0 for the virtual name there, so
  it is no existence probe); its twin in the validate job is the proof on
  every push.
- **A `verify` failure at the tag can be a test flake** — the tag is immutable
  (section 5) but the workflow run is not: `gh run rerun <run-id> --failed`
  re-runs `verify`, and when it passes `release` and `smoke` continue from the
  same tag. Read the log first (`gh run view --job <job-id> --log`): a rerun
  is justified only by a test-isolation flake (the suite green overall, one
  test red on shared process state). A real failure is a fix-forward
  (`vX.Y.Z+1`). The first `verify` of v0.7.0 failed this way: a parallel
  Ginkgo suite and the plain `ConfigFromEnv` tests shared the process
  environment (the suite is serial since).

## 8. Supply-chain posture

- **Cosign keyless** (sigstore, GitHub OIDC) signs `checksums.txt`; the bundle
  lands as `checksums.txt.bundle.json` next to it. Verify per §4 — the identity
  regexp is pinned to THIS workflow path at tag refs.
- **Provenance**: `actions/attest-build-provenance` with
  `subject-checksums: ./dist/checksums.txt` — the attestation's subjects are
  the files that file lists (every tarball and native package), which is why
  `gh attestation verify <tarball>` works and
  `gh attestation verify checksums.txt` answers 404 (the checksums file is
  cosign-signed, not attested). Verify per §4.
- **GoReleaser version: floating `~> v2` (deliberate).** The `validate` job in
  `go-test.yml` runs on every master push and PR and continuously proves the
  config against the latest v2 release (drift guard), while dependabot's
  github-actions ecosystem does NOT cover the `version:` input — an exact pin
  would rot silently until a tag-time failure. Re-decide only if the validate
  job ever proves insufficient.
- **Local GoReleaser: the devShell's.** `nix develop` ships `pkgs.goreleaser` (the
  `goreleaserVersion` fact in `flake.nix` records what the locked nixpkgs
  provides, 2.20.7 at the 2026-12-28 lock), and `scripts/pre-tag-check.sh`
  starts with the `goreleaser-version` gate, which runs
  `scripts/check-goreleaser-version.sh`: it reads `release.yml`'s `version:`
  input and proves the GoReleaser on PATH satisfies it before any other
  GoReleaser gate runs.
- SBOM: deliberately deferred (trigger + rationale in ROADMAP).

## 9. After the release

- Read the published release body once (`gh release view vX.Y.Z`): it is the
  tag's `CHANGELOG.md` section, so a wording fix belongs in the changelog of
  the next release, or as an edit of the Release notes (the Release object is
  mutable, §5).
- Wait for the `Website build` run that follows the `Release` run, then check
  that the landing page's download button, `/changelog/` and
  `/release-notes.xml` show the new version.
- Re-read `.goreleaser.yaml` against the real output once per release — prune
  anything the real output proves unused. Done after v0.8.0 (2026-12-30): every
  block showed in the published packages (the man pages as `gzip -9n` archives,
  the per-format contents and `recommends`, `deb.fields.Bugs`, `rpm.buildhost`,
  the Arch `.INSTALL` with `post_upgrade`, the header and footer of the release
  body, the cosign bundle), so nothing was pruned; `prerelease: auto` is the one
  path no release has exercised (§6).
- The `smoke` job green is the consumability proof — no manual download needed
  unless you want the signature and attestation checks of §4.
