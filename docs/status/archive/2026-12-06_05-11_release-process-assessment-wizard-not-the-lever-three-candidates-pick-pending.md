# Release process assessed: the wizard is not the lever, three small candidates wait for a pick
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

Written 2026-12-06 05:43 against `emeet-pixyd` at `git rev-parse --short HEAD` = `427272a`
(master). The auto-commit daemon commits this tree continuously, so HEAD moves without
notice. A second session is active in the same checkout while this report is written:
`docs/status/2026-12-06_05-10_library-adoption-follow-up-race-fix-ci-datastar-deadline-red.md`
and `docs/planning/2026-12-06_05-36_SUPERB-website-funnel-proof-and-docs-plan.md` appeared
during the report. Neither was read. Nothing below was checked against that session's work.

**Session question:** "Should we improve the way we release things? E.g. via
`/home/lars/projects/GoReleaser-Wizard/`?" Exploration mode: assess and recommend, build
nothing. One exception under the owner's on-sight rule for stale docs: three doc lines were
corrected (a6).

**Self-review in three lines**

- Forgotten: clean up the probe binary when the probe ended; re-run the second exit-code
  battery before writing "pass"; say where the wizard verdict gets recorded.
- Could have been better: two statements in the delivered answer were written from memory
  or inference. Both are corrected in (d1) and (d2).
- Still to improve: three candidates in this repo (e1 to e3), gated on the three questions
  in (g).

## Scope

**Verified in this session, by command:**

- emeet-pixyd release setup, read line by line: `.goreleaser.yaml` (74 lines),
  `.github/workflows/release.yml` (135 lines), `.github/workflows/nix.yml`, `RELEASING.md`
  (186 lines), the release rows of `ROADMAP.md` (35-43, 139-140) and `TODO_LIST.md`,
  `modules/nixos.nix:88-150`, `README.md:151-190`,
  `website/src/content/docs/getting-started/installation.mdx`.
- `GOWORK=off goreleaser check`, local GoReleaser `GitVersion: 2.20.1`, `GoVersion:
  go1.27.4`: "1 configuration file(s) validated", real exit 0, 0 deprecation lines. The
  2026-12-05 run went through `tail`, so its exit code was not the tool's; re-run with a
  captured code between 05:27 and 05:43.
- GitHub state. `gh release list`: v0.6.0 is Latest (2026-11-07), then v0.5.0, v0.4.0.
  `git ls-remote --tags origin`: remote tags end at `v0.6.0` (re-read 05:28).
  `gh run list --workflow release.yml`: 12 of 12 runs `success` (read 2026-12-05 ~21:40),
  latest `success` 2026-12-06T03:24:48Z on master (re-read 05:28). `gh release view v0.6.0`
  and `gh api repos/LarsArtmann/emeet-pixyd/releases/tags/v0.6.0`: 2 tarballs,
  `checksums.txt`, the cosign bundle; downloads amd64 32, arm64 5, checksums 20, bundle 3.
  `gh repo view`: 11 stars, 6 forks. The bodies of v0.6.0 and v0.5.0 were read.
- `CHANGELOG.md:1-62`: `[Unreleased]` has 12 entries, `[0.7.0] - 2026-12-04` has 16 (15
  Added, 1 Changed), and no `v0.7.0` tag exists. The cut commit "docs: cut v0.7.0
  changelog" ran in CI at 2026-12-04T23:08:04Z.
- v0.7.0 notes simulation, 2026-12-05 ~21:45. `git log v0.6.0..HEAD --format=%s` is 70
  commits (39 chore, 16 feat, 5 refactor, 5 docs, 1 test, 3 unprefixed, 1 merge). After
  the filters in `.goreleaser.yaml:33-40`, 24 subjects remain: 5 refactor, 16 feat (14 of
  them "feat: recognize the EMEET … webcam"), 3 unprefixed.
- GoReleaser-Wizard at `32a1e70`, tree clean (re-read 05:28). Read: README, FEATURES.md,
  AGENTS.md, ROADMAP.md, `cmd/goreleaser-wizard/templates/embedded.go:1-348`,
  `generators/goreleaser.go`, `releasecheck_cmd.go`,
  `internal/domain/releasecheck/questions.go` and `verdict.go`,
  `releasecheck/collect.go:1-170` and `:388-538`, its `.github/workflows/*.yml` (grep),
  and its report `docs/status/2026-12-01_20-02_jev-release-check-implemented-…md`
  (lines 1-20 and 50-140).
- Live probe, 2026-12-05 ~21:52. `GOWORK=off go build -o /tmp/gw-bin/goreleaser-wizard
  ./cmd/goreleaser-wizard` succeeded with the default caches. Run inside emeet-pixyd:
  `validate` exit 1, `validate --project-only` exit 1, `release-check --offline` exit 0.
  `git status --short | wc -l` was 32 before and after; no `.goreleaser.yaml.backup`.
  Outputs are quoted in (a3).
- `gh run list -R LarsArtmann/GoReleaser-Wizard`: every master `CI` run since
  2026-12-01T09:53Z is `failure` (6 runs; the last `success` is 2026-12-01T07:46Z).
  `gh run view 47564893007 --log-failed`: `TestTemplateEscaper_EscapeShell` and
  `TestTemplateEscaper_EscapeJSON` empty-string cases in `internal/validation`, plus one
  `FAIL` in `cmd/goreleaser-wizard`. `gh release list` there: v0.3.0 (2026-11-04) is the
  newest by date, and v0.2.0 carries the "Latest" label.
- `goreleaser release --help` (2.20.1) lists `--release-notes` ("… will skip GoReleaser
  changelog generation"), `--release-notes-tmpl`, `--release-header`,
  `--release-header-tmpl`, `--release-footer`, `--release-footer-tmpl`. `goreleaser check
  --help` has no `--strict` flag.
- `grep -n -E '^(go|toolchain) ' go.mod`: `go 1.27`, no `toolchain` line.
- `mkdir /run/emeet-pixyd-probe-<pid>` as this user: "Permission denied", exit 1.
- `rg -n emeet-pixyd /home/lars/projects/SystemNix/flake.nix`: line 396 is
  `url = "github:LarsArtmann/emeet-pixyd?ref=master"`.
- The doc fix is in HEAD through auto-commit `1d0aa3c` (2026-12-06 00:37:59 +0100,
  "chore: auto-commit 51 changed file(s) (heuristic)"); `git show HEAD:<file> | grep`
  finds the three lines. Website battery re-run at 05:27 with captured exit codes:
  `pnpm exec tsc -p . --noEmit` exit 0, `pnpm run build` exit 0 (22 pages, CSP patched
  22/22), `pnpm exec html-validate dist` exit 0. The rendered
  `dist/getting-started/installation/index.html` and `dist/contributing/index.html` carry
  "Go 1.27+"; the stale sentence occurs 0 times.

**Not verified, and why:**

- No Go test, lint, `nix build`, `templ generate`, erraudit or fuzz run: this session
  changed no Go, Nix or templ file.
- `pnpm audit` and `pnpm install --frozen-lockfile` were not run: the change is prose in
  two `.mdx` files and touches no dependency.
- The release pipeline was not exercised: no snapshot build, no tag. The assessment is
  read-only.
- `--release-notes` was checked for existence only. Whether the `release.header` and
  `release.footer` from `.goreleaser.yaml` still apply next to it, and whether
  `release.name_template` can read an environment variable, are untested.
- The non-NixOS first-run failure is inferred from `os.MkdirAll(StateDir)` at
  `state.go:112`, `main.go:269` and `socket.go:31`, the default `/run/emeet-pixyd`, and the
  `/run` permission probe on this host. It was not run on a non-NixOS machine. hidraw
  permissions on other distributions were not checked.
- `quick-start.mdx:34` was seen through `rg` only; the page was not read.
- Wizard work I did not read (for example the `WizardNixPin` state and the Forgejo issue
  sync) is quoted from its own 2026-12-01 report, not re-checked.
- `goreleaser check` exit behaviour on deprecations is untested; this config has none.
- The Astro build prints `[WARN] [content] The collection "i18n" does not exist or is
  empty`. Noticed in the 05:27 run, not investigated.
- Why GitHub labels the wizard's v0.2.0 "Latest" was not investigated (one wrong `gh` JSON
  field guess, then dropped).
- Overall CI health, the files that were dirty at session start, and the concurrent
  session's work are out of scope and were not looked at.
- Counts stamped 2026-12-05 (70 commits, 24 subjects, 28 days since the tag) were not
  recomputed; more auto-commits have landed since.

## Verdict in one paragraph

The release mechanics here are already past what GoReleaser-Wizard generates, so adopting
its output would be a regression (table below). What is worth improving is small and lives
in this repo: the release page content (v0.6.0 regressed against the hand-written v0.5.0
and v0.7.0 would regress the same way), the smoke job (no signature, attestation or arm64
check), and the tarball (a non-NixOS user cannot install it as the docs describe). SBOM,
`.deb`/`.rpm` and auto-tag stay as ROADMAP decides; 37 tarball downloads for v0.6.0 in 28
days does not change that. The wizard is worth a second look at its v0.4.0, for
`release-check` only. v0.7.0 is cut but untagged, so the first two candidates could land
before it.

| Area          | Wizard GitHub output (`templates/embedded.go`)                                                   | emeet-pixyd today                                                                                       |
| ------------- | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| Actions       | floating `@v4`/`@v5`/`@v6` (135, 140, 156, 159), `version: latest` (161)                          | SHA-pinned (`release.yml:30-103`)                                                                       |
| Permissions   | workflow-wide `contents`, `packages`, `id-token` write (125-128); checkout keeps its credentials | `contents: read` at the top, write only in `release` (`release.yml:11-12, 74-77`); `persist-credentials: false` (85) |
| Signing       | installs cosign (154-156), emits no `signs:` section                                              | keyless cosign (`.goreleaser.yaml:65-73`) and SLSA attestation (`release.yml:102-105`)                  |
| Gates         | one `release` job (130-164): no test, no smoke                                                    | `validate`, `verify`, `release`, `smoke`                                                                |
| Build         | no `flags`, no `ldflags` (21-45)                                                                  | `-trimpath`, `-s -w`, `-X main.buildVersion=v{{ .Version }}` (14-18)                                    |
| Workspace     | no `GOWORK`                                                                                       | `GOWORK: off` (`release.yml:19`)                                                                        |
| Archives      | versioned names (49); CHANGELOG inside (58)                                                        | version-less (21); README and LICENSE only (22-24)                                                      |
| Release notes | exact-prefix filters `^docs:`, `^test:`, `^chore:` (69-75)                                         | scope-tolerant filters tuned on v0.6.0 output (29-40)                                                   |

---

## a) FULLY DONE

1. **Release-pipeline assessment, read-only.** Every file above the line was read; the
   config lints clean under GoReleaser 2.20.1; the workflow history is green. No file was
   changed by the assessment.
2. **Wizard assessment.** Its templates, generators, `release-check` command, verdict
   policy and collector were read; its CI state and releases were read from GitHub. Result:
   the table above. Its GitHub template also lags its own `.github/workflows/release.yml`,
   which is SHA-pinned like this repo.
3. **Live wizard probe against this repo**, built from `32a1e70` into `/tmp`:

   ```text
   $ goreleaser-wizard validate            (exit 1)
   ✅ GoReleaser configuration: Valid
   ✅ GitHub Actions workflow: Valid
   ❌ Project structure: Invalid
   ❌ Errors:
     • Main directory not found

   $ goreleaser-wizard validate --project-only   (exit 1)
   ❌ GoReleaser configuration: Not found
   ℹ️  GitHub Actions workflow: Not found
   ❌ Project structure: Invalid
   ❌ Errors:
     • Main directory not found

   $ goreleaser-wizard release-check --offline   (exit 0)
   Release check: emeet-pixyd
     since v0.6.0 (2026-11-07, 28 days ago): 70 commits, 30 informative, 39 auto-commit noise
     changelog: ## [Unreleased], 12 entries

   No verdict: ran offline; drop --offline and set TYPESAFE_API_KEY to judge the changes
   ```

   The `validate` verdict is a false positive: this repo's main package sits at the root
   and `builds[0]` has no `main:` key, which defaults to `.`. The wizard's own report of
   2026-12-01 (§8.4) lists the default `main: .` case as unhandled.
4. **v0.7.0 notes simulation.** 24 raw subjects would be published under the current
   filters, while a curated `[0.7.0]` section of 16 entries already exists in
   `CHANGELOG.md:31-57`.
5. **Answer delivered in chat.** Ranked recommendation: not the wizard; three candidates
   (release page, smoke job, tarball); decision ask "1, 1+2, 1+2+3, or none". No answer
   received yet.
6. **Doc side fix, three lines.** `website/src/content/docs/getting-started/installation.mdx:14`
   "Go 1.26+" to "Go 1.27+"; same file, line 72, "The Nix build does this automatically."
   to "The Nix build compiles the committed generated files as-is, so it never regenerates
   them."; `website/src/content/docs/contributing.mdx:11` "Go 1.26+" to "Go 1.27+". Basis:
   `go.mod` `go 1.27`; both nix derivations use the committed `*_templ.go` and run no
   generate step (AGENTS.md, verified by `rg -n templ flake.nix package.nix`). Evidence:
   in HEAD via `1d0aa3c`; the website battery passes with real exit codes (Scope).
7. **This report.**

## b) PARTIALLY DONE

1. **Release page candidate.** Known: the defect and its evidence (d8), and that
   `--release-notes` exists. Open: the workflow step that extracts the tagged section, the
   header and footer behaviour next to it, the tag-pinned link, the NixOS line, the title
   tagline, the runbook sync. Blocker: (g) question 1. Effort: M.
2. **Smoke candidate.** Known: what is missing (d10). Open: the three checks and a real
   tag to prove them on. Blocker: the pick; proof needs a release or a fork drill. Effort: S.
3. **Tarball candidate.** Known: the gap and its evidence (d9). Open: whether the path is
   first-class at all, then the files and the docs. Blocker: (g) question 2. Effort: M.
4. **Corrections to the delivered answer.** Both are corrected in (d1) and (d2). The chat
   text itself cannot be edited. A third nit: the "Build" table cell in the chat answer
   said "binaries report `dev`, update checker off" under the wizard column; that is what
   an emeet-pixyd binary built from the wizard config would do, not what the wizard's own
   binaries do. Effort: none.
5. **Diagnosis of the wizard's false positive on this repo.** Done here (a3). Open: it is
   an item of the wizard repo and was not written there. Blocker: (g) question 3. Effort: S.
6. **HARVEST of (f) into `TODO_LIST.md` and `ROADMAP.md`.** Not run. The user asked for a
   report and then a wait, and 20 of the 32 rows are gated on (g). Blocker: the answers.
   Effort: M.

## c) NOT STARTED

1. Building any of the three candidates. Blocked on (g) questions 1 and 2. Still wanted:
   undecided.
2. A ROADMAP "Build & release hardening" row recording the wizard evaluation. Blocked on
   (g) question 3.
3. A CHANGELOG `[Unreleased]` "Docs hygiene" bullet for the three corrected lines. Not
   written because `CHANGELOG.md` carried another session's uncommitted edits at the time.
   It belongs to the HARVEST pass.
4. AGENTS.md. Nothing enduring came out of this session; update it only if a pipeline
   change lands (notes source, smoke coverage).
5. The wizard-side rows (f26 to f32). Other repo, not touched.
6. The `v0.7.0` tag. Owner act, not this session's task. Noted because the changelog has
   been cut since 2026-12-04 and 12 more entries sit in `[Unreleased]` on top of it.

## d) TOTALLY FUCKED UP

Caused in this session:

1. **Wrong flag name in the delivered answer.** I recommended feeding the notes "via
   `--release-notes-file`". GoReleaser 2.20.1 names the flag `--release-notes`
   (`goreleaser release --help`), and I presented the design as "Fix:" before checking it.
   Severity: low, nothing was built, but a workflow edit from that text would have failed.
   Root cause: flag name from memory. Mitigation: corrected here (f1).
2. **Over-stated cause for `release-check`.** I wrote that it "assumes everything
   unreleased sits under `[Unreleased]`". The code (`collect.go:402-443`) reads exactly one
   section: `[Unreleased]` when it has bullets, otherwise the newest versioned section
   newer than the tag. It does handle a cut-ahead section while `[Unreleased]` is empty. It
   never merges the two, and this repo now has 12 and 16 entries across them, so the 16 are
   invisible to it. Severity: low. Root cause: inferred the implementation from one output
   line instead of reading the function. Mitigation: corrected here (f27).
3. **Exit codes read through `tail`.** Three verification runs printed the exit status of
   `tail`, not of the tool: the first wizard `validate` (caught the same session: exit 1,
   not 0), the first website battery at 00:17 (claimed "pass" on the output text; re-run at
   05:27 with real codes: 0, 0, 0), and `goreleaser check` on 2026-12-05 (re-run before this report was written:
   exit 0). Severity: low, because every re-run confirmed the claim; the habit is the risk.
   Root cause: `cmd | tail; echo $?` without `pipefail`. Mitigation: none needed for the
   results; (e10).
4. **Unrequested edits during an exploration question.** Three doc lines were changed at
   ~00:15 under the owner's on-sight rule and swept into `1d0aa3c` with 50 files from the
   other session. History carries no attribution to this session. Severity: low and
   reversible by hand (the three lines are listed in a6); `git revert` would drag the other
   50 files. Root cause: my decision to apply the rule in exploration mode. Mitigation:
   disclosed in the chat answer and here.
5. **Probe artifacts left behind.** `/tmp/gw-bin/` (21 MB binary and four output files)
   stayed after the probe. At report time the directory was already gone; this session did
   not remove it and the cause is unknown. Four `/tmp/emeet-*.out` files were trashed before
   this report was written.
   Severity: none. Root cause: no end-of-probe cleanup step.
6. **Tooling slips.** One `xargs` command blocked by yolo mode, one `gh release view --json
   isLatest` field guess, one fleet-wide `rg` that returned mostly `GoReleaser-Wizard-plan`
   noise. About 3 of roughly 45 tool calls. Severity: none.

Noticed in this repo, not caused here (release scope only):

7. **v0.6.0 release page.** Title is the bare tag. The header links
   `blob/master/CHANGELOG.md` (`.goreleaser.yaml:46`), which moves with every curation.
   The body is a raw commit list with 40-character SHAs, including "chore(config)…",
   "chore(deps)…", "docs(todo)…", "docs+tests:…" and "plan:…". No NixOS input line; v0.5.0
   had one. Severity: medium, user-facing, and it is the "Latest" page until v0.7.0. Root
   cause: first release through `changelog.use: git` before the filters were tuned
   (`.goreleaser.yaml:34-36`); the structure, raw commits, is unchanged since. Mitigation:
   the header links the curated changelog; RELEASING.md §5 allows editing the Release
   object.
8. **Non-NixOS tarball path as documented.** `installation.mdx:18` ("no runtime installs
   needed") and `README.md` "Download a Release" present download, checksum, extract, run
   as an install. The archive holds the binary, README and LICENSE
   (`.goreleaser.yaml:22-24`). A non-root user cannot create the default state dir
   (`/run` probe: "Permission denied"; `os.MkdirAll` at `state.go:112`, `main.go:269`,
   `socket.go:31`), and hidraw access needs a udev rule that exists only in
   `modules/nixos.nix:95-101`. Severity: medium for that audience, none on NixOS. Root
   cause: NixOS-first packaging; the rule was never exported. Mitigation:
   `EMEET_PIXYD_STATE_DIR` and a hand-written rule, neither documented.
9. **Smoke job coverage.** `.github/workflows/release.yml:107-135` downloads the amd64
   tarball, checks its sha256 and runs `--version`. It does not verify the cosign bundle,
   the attestation, or the arm64 asset. RELEASING.md §4 still says "do the cosign part
   once per release until the smoke step also covers it". Severity: low to medium; the
   signature exists and nothing checks it automatically. Root cause: scope of the
   2026-11-07 adoption. Mitigation: the manual command in §4.
10. **Go-version phrasing.** `go.mod` says `go 1.27` and has no `toolchain` line. The
    README badge says "Go 1.27+"; `README.md:184`, `CONTRIBUTING.md:14` and AGENTS.md say
    "≥ 1.27.1"; the website said "1.26+" until `1d0aa3c`. Severity: low. Root cause: four
    hand-kept copies. Mitigation: none; (f24).
11. **Tag-time gates are thinner than master gates.** `verify` (`release.yml:54-68`) runs
    `go vet` and `go test -race` only. The templ-drift check, lint and govulncheck run in
    `go-test.yml` on master pushes and PRs; `nix.yml` runs on its own. RELEASING.md §2.2
    makes "CI green on master" a manual rule. Severity: low; the window is a tag pushed
    before master CI finishes. Root cause: design. Mitigation: the runbook rule.

Noticed in the other repo:

12. **GoReleaser-Wizard is not adoptable from here today.** Master CI is red on every run
    since 2026-12-01T09:53Z. `release-check` exists only on master (newest release v0.3.0,
    2026-11-04). `validate` reports this repo as "Main directory not found", exit 1.
    Severity: blocks any use beyond a read-only probe. Root cause: see its own 2026-12-01
    report (§7.5 names the red `internal/validation` package and a pin at an unpushed
    commit). Mitigation: none taken; it is that repo's work.

## e) WHAT WE SHOULD IMPROVE

| #   | Pattern that is suboptimal                                                                                      | Impact                                                                                                      | Fix                                                                                                                              |
| --- | --------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| e1  | Release notes are derived from commit subjects while a curated changelog exists. The weaker source ships.        | The page regressed from v0.5.0 to v0.6.0 and v0.7.0 would regress again (24 raw subjects).                  | Publish the tagged CHANGELOG section as the body; keep the verify footer (f1 to f8).                                               |
| e2  | The runbook owns a check the pipeline could own (manual cosign verify "until the smoke step also covers it").    | One manual step per release, skipped silently when forgotten.                                               | Move it into `smoke` (f10 to f13).                                                                                                |
| e3  | Install facts live only inside the Nix module: udev rule, state dir, unit. The tarball ships none of them.       | Non-NixOS users cannot install as documented.                                                                | Ship the files or declare the tarball advanced-only, and make the docs match (f18 to f20).                                         |
| e4  | One fact, four phrasings: the required Go version.                                                              | Readers cannot tell which is right; two docs pages were a full minor version off.                             | Single source and one phrasing (f24).                                                                                             |
| e5  | Tag-time gates cover less than master gates.                                                                    | A tag pushed early can publish a stale `_templ.go` or a broken flake build.                                   | Extend `verify` (f14); gate `release` on the Nix build (f15).                                                                     |
| e6  | The rc channel is documented (RELEASING.md §6) and has never been run: 5 releases, 0 rc tags.                   | The prerelease path is unproven the day it is needed.                                                        | One rc tag before it matters (f17).                                                                                               |
| e7  | The wizard's templates lag both this repo and the wizard's own workflow.                                         | Every new repo generated today starts behind.                                                                | Lift the shape in that repo (f29, f30).                                                                                           |
| e8  | An evaluation like this one leaves no trace unless it is harvested.                                              | The next session re-derives it.                                                                              | ROADMAP row after the decision (f21), then HARVEST (f23).                                                                         |
| e9  | The runbook starts at "pre-tag checklist"; whether a release is due and which bump it gets are unwritten.        | Two judgement steps live in a person's head (or in the go-release skill, phases 0 and 1).                     | Two lines in RELEASING.md (f9).                                                                                                   |
| e10 | Session process (mine): exit codes through pipes, flags from memory, causes inferred from output, no cleanup.   | Three re-runs and two corrections in one session.                                                            | `set -o pipefail` or `${PIPESTATUS[0]}`; `--help` before recommending a flag; read the function before naming a cause; trash at the end of a probe. |

## f) Next tasks (32 of up to 50; the rest would be padding)

Impact: Critical / High / Medium / Low. Effort: S under 30 min, M 30 min to 2 h, L over
2 h. Gate: the (g) question that decides the row. `repo:` marks rows whose fix lands
outside this repo.

| #   | Task                                                                                                                                                                                    | Impact     | Effort | Category      | Gate        |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------ | ------------- | ----------- |
| f1  | Feed the tagged CHANGELOG section as the release body with `goreleaser release --release-notes <file>`; prove header, notes and footer together in a local snapshot before editing `release.yml`. | High       | M      | Feature       | question 1  |
| f2  | Tag-pin the changelog link in `release.header` (`.goreleaser.yaml:46`, today `blob/master`).                                                                                             | Medium     | S      | Quality       | none        |
| f3  | Put the NixOS flake-input line back on the release page (footer), as v0.5.0 had it.                                                                                                     | Medium     | S      | Documentation | none        |
| f4  | Take the release title from the annotated tag's tagline (`release.name_template`); check template and environment support first.                                                        | Low        | S      | Feature       | question 1  |
| f5  | Rewrite the v0.6.0 release body by hand (allowed by RELEASING.md §5): the curated `[0.6.0]` section and the NixOS line instead of the raw list.                                         | Medium     | S      | Documentation | none        |
| f6  | Before the `v0.7.0` tag: read the notes the tag would publish (filter simulation as in Scope, or the extracted section once f1 lands) and tune.                                          | High       | S      | Quality       | none        |
| f7  | If raw commit notes stay: close the capitalized and unprefixed leak (3 of 24 lines). If curated notes win: retire `changelog.filters`.                                                    | Low        | S      | Cleanup       | question 1  |
| f8  | Sync RELEASING.md §3, §4 and §9 to whatever changes, and add "read the rendered notes" to the pre-tag checklist.                                                                         | Medium     | S      | Documentation | question 1  |
| f9  | RELEASING.md: write the two judgement steps it skips (is a release due; which bump), or point at go-release phases 0 and 1.                                                              | Low        | S      | Documentation | none        |
| f10 | Add `cosign verify-blob` with the pinned identity and issuer to `smoke`; drop the manual clause in RELEASING.md §4.                                                                      | Medium     | S      | Quality       | none        |
| f11 | Verify the SLSA attestation in `smoke` (`gh attestation verify` on `checksums.txt`, written by the release job before `smoke` starts).                                                     | Medium     | S      | Quality       | none        |
| f12 | Add an arm64 asset check to `smoke`: present, checksum matches, ELF machine is AArch64.                                                                                                 | Low        | S      | Quality       | none        |
| f13 | Single-source the cosign identity regexp (two copies today: `.goreleaser.yaml:59` and RELEASING.md §4; `smoke` would add a third).                                                        | Low        | S      | Quality       | none        |
| f14 | Extend tag-time `verify` beyond vet and race: the templ-drift check first (two prior incidents, AGENTS.md), then lint and govulncheck.                                                    | Medium     | S-M    | Quality       | none        |
| f15 | Gate the `release` job on the Nix build of the tagged commit (today `nix.yml` runs on its own; a red Nix run does not block the tarball).                                                | Low        | M      | Quality       | none        |
| f16 | `validate` job: fail on deprecation warnings. `goreleaser check` has no `--strict` in 2.20.1, so grep the output; first confirm its exit code on deprecations.                            | Low        | S      | Quality       | none        |
| f17 | Exercise the rc channel once (`vX.Y.Z-rc.1`): 0 rc tags in 5 releases. Adjacent to the ROADMAP fix-forward drill row.                                                                    | Low        | S      | Quality       | none        |
| f18 | Ship the udev rule, a tmpfiles.d line and an optional user unit as plain files in the archive, pinned against `modules/nixos.nix:95-105` (`TestDeviceRegistry_*` already pins the alternation).            | Medium     | M      | Feature       | question 2  |
| f19 | Docs: a "Non-NixOS install" section (rule path, `/run/emeet-pixyd` or `EMEET_PIXYD_STATE_DIR`, autostart) in `installation.mdx` and README "Download a Release"; correct "no runtime installs needed". Coordinates with the concurrent website/docs plan. | Medium     | S      | Documentation | question 2  |
| f20 | `quick-start.mdx:34` says "check … udev rules" without giving one; link to the rule once f18 or f19 lands. Read the page first (seen by `rg` only).                                        | Low        | S      | Documentation | question 2  |
| f21 | ROADMAP "Build & release hardening": record the wizard evaluation (not the lever here; revisit trigger: wizard v0.4.0) and every declined candidate.                                      | Medium     | S      | Documentation | question 3  |
| f22 | CHANGELOG `[Unreleased]`: one "Docs hygiene" bullet for the three corrected website lines.                                                                                               | Low        | S      | Documentation | none        |
| f23 | docs-health HARVEST of this section once (g) is answered (ledger with premise stamps; rows gated now stay out).                                                                           | Medium     | M      | Documentation | answers     |
| f24 | One Go-version phrasing everywhere: `go.mod` `go 1.27`, README badge "1.27+", `README.md:184`, `CONTRIBUTING.md:14`, AGENTS.md "≥ 1.27.1".                                                 | Low        | S      | Documentation | none        |
| f25 | RELEASING.md §9: say who consumes a release (tarball users, update notice) and that SystemNix pins `ref=master` (`flake.nix:396`), so a tag never gates the owner's machines.             | Low        | S      | Documentation | none        |
| f26 | (repo: GoReleaser-Wizard) `validate`: handle the implicit `main: .` (`builds[]` without `main`); this repo is a false positive, and it is one of the four open failures in that repo's 2026-12-01 report. | Medium     | S      | Bug           | question 3  |
| f27 | (repo: GoReleaser-Wizard) `release-check`: read both sections, or their union, when `[Unreleased]` and a cut-but-untagged version section both have content (`collect.go:402-443` reads one).                | Medium     | S-M    | Bug           | question 3  |
| f28 | (repo: GoReleaser-Wizard) `validate --project-only` prints "GoReleaser configuration: Not found" while the full `validate` calls it valid.                                                 | Low        | S      | Bug           | question 3  |
| f29 | (repo: GoReleaser-Wizard) Lift the GitHub template to the shape of its own release workflow: SHA pins, `signs:`, `ldflags` and `-trimpath`, `GOWORK=off`, `persist-credentials: false`, job-scoped permissions, optional verify and smoke jobs. | High       | L      | Feature       | question 3  |
| f30 | (repo: GoReleaser-Wizard) Template options: version-less archive names (stable `/latest/download/` URLs) and "exclude CHANGELOG from archives".                                             | Medium     | S-M    | Feature       | question 3  |
| f31 | (repo: GoReleaser-Wizard) Green master CI, document `release-check`, cut v0.4.0. Already that repo's open items (its 2026-12-01 report §6.1 and §6.6); cross-reference only.                | High       | M      | Bug           | question 3  |
| f32 | (repo: GoReleaser-Wizard) Find out why GitHub labels v0.2.0 "Latest" while v0.3.0 is newer by date.                                                                                       | Low        | S      | Bug           | question 3  |

## g) Questions (3)

1. **Release notes: which source, and before or after v0.7.0?** Tried: read both release
   pages, `.goreleaser.yaml`, and RELEASING.md. The repo states no preference beyond the
   header sentence "the curated summary lives in CHANGELOG.md". Options: (a) the curated
   CHANGELOG section as the body (my recommendation), (b) hand-written highlights as in
   v0.5.0, (c) keep raw commit subjects. And must it land before the `v0.7.0` tag?
2. **Is the non-NixOS tarball a first-class install path?** Tried: README, the
   installation page, the ROADMAP rows (NixOS module as "primary install path";
   Docker, Homebrew and Scoop won't-do; `.deb`/`.rpm` demand-gated), and the new download
   call-to-action (TODO #205). The repo presents the tarball as an install path and never
   says whether non-NixOS users are meant to run it as a service. First-class means f18 to
   f20; otherwise the docs should say "advanced, manual" and state the state-dir
   requirement.
3. **What do you want from the wizard for this repo?** Tried: its README and ROADMAP (a
   generator for new repos; no command ingests an existing config), and the live probe.
   Options: (a) nothing here; (b) adopt `release-check` only, after v0.4.0; (c) have this
   repo's pipeline shape ported into its templates. And should f26 to f32 be written into
   that repo's `TODO_LIST.md`, or stay in this report?

## Session log (CET)

| Time                 | What                                                                                                                                                                      |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 12-05 ~21:30 to 21:55 | Read both repos' release setup; `goreleaser check`; GitHub state; notes simulation; built the wizard from `32a1e70` into `/tmp` and ran `validate` and `release-check --offline` here. |
| 12-06 ~00:15         | Resumed on request; corrected three doc lines; first website battery (exit codes through `tail`); delivered the ranked answer with the decision ask.                       |
| 12-06 00:37:59       | Auto-commit `1d0aa3c` swept the doc fix with 50 other files.                                                                                                               |
| 12-06 05:11 onward    | This report: re-ran the website battery (05:27) and `goreleaser check` with real exit codes, read `collect.go:388-538`, refreshed HEAD, wizard and release facts, trashed temp files, wrote this file. |

HARVEST was not run and nothing was committed; the auto-commit daemon picks this file up.
Waiting for instructions.
