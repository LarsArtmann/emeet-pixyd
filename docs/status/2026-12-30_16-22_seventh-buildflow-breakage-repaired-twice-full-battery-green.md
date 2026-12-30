# Status report: seventh BuildFlow breakage — repaired twice in one day, full battery green on the triple lock bump

**Report time:** 2026-12-30 16:22 CET (`date`).
**Commit this report describes:** `c86b280` (`git rev-parse --short HEAD` at report time), master, 4 commits ahead of `origin/master` (the daemon pushes lag CI; nothing of this session has a CI verdict yet).

## Scope line

**Verified in this session (command or artifact given):**

- Round-6 repair (14:38-14:47): `git show b3e0d98`/`40b9e1a` read in full; five files restored to the CI-proven `76c0528` blobs, proven with `git hash-object` (`75a9203` flake.nix, `0c61090` .golangci.yml, `bc05fe9`/`c2ae956`/`8a8cc44` website trio); `GOWORK=off go test -race -count=1 ./...` ok (37.5s); `GOWORK=off golangci-lint run --timeout 10m ./...` 0 issues; `nix flake check --no-build --all-systems` all passed; `nix build .#emeet-pixyd` ok (vendor hash fine, the preflight staleness warning was mtime-only); `nix build .#checks.x86_64-linux.format` ok; both VM tests ok (1m14s); `nix develop --command templ --version` v0.3.1100.
- Round-7 detection (15:27): `nix develop` FAILED with "does not provide attribute 'devShells.x86_64-linux.default'" on a tree that was green 20 minutes earlier; `pgrep -af buildflow` found PID 3085650 mid-run (started 15:32:19, launched from the owner's fish shell on `pts/29`, parent `sshd-session`); damage commits `ec1f0a5` (website trio, 15:26:54) and `e1a2d43` (flake trio + nixpkgs `c4761e97` → `0a961f2`, 15:29:02) read in full.
- Round-7 repair (15:50-16:15), AFTER the double-confirm watcher saw the process exit (15:49:25): same five files restored to the same green blobs (hash-proven again); `nix eval --raw .#devShells.x86_64-linux.default.name` ok, so the `goreleaserVersion` fact (v2.20.7) survives the nixpkgs advance; `templ --version` v0.3.1100; `GOWORK=off go test -count=1 -run 'TestNix|TestGenerated' .` ok; `GOWORK=off go test -race -count=1 -shuffle=on ./...` EXIT=0 with zero `DATA RACE` lines (log kept at `/tmp/race-round3.log`); lint 0 issues; flake check --all-systems, `nix build .#emeet-pixyd`, format check, `vmTest`, `vmTestHomeManager` — all ok sequentially.
- Tree at report time: `git diff 76c0528 HEAD --stat` = AGENTS.md, TODO_LIST.md (this session's bookkeeping), the concurrent session's status report, and `flake.lock` (the PROVEN triple bump) — nothing else.

**NOT verified here (and why):**

- **No CI verdict on any repaired commit**: `origin/master` lags 4 commits; the daemon's push cadence (39-53 commits behind for most of 2026-12-26, TODO #272) means the green claims above are LOCAL only. Read `gh run list` against the pushed SHA later.
- **The round-2 race-suite failure is unresolved by name**: the first battery re-run after the round-7 repair failed while I ran three heavy nix builds in parallel; the failure name was cut by `tail -5`, the plain suite and the solo `-shuffle=on` race re-run both passed, so I attribute it to self-inflicted load (the documented `TestSSEEndpoint_BurstCoalescesIntoOnePanelPatch` class) — but I cannot PROVE which test failed.
- **The exact number of buildflow invocations today is inferred, not observed**: three command lines seen (14:07 the pasted exit-69 run, ~15:26 the run whose test-race the owner pasted, 15:32:19 the one I watched to exit); whether the 15:32 run mutated anything is unknown (no commits after `e1a2d43`, tree clean at 15:49).
- `erraudit strict` was not re-run this session; the website battery (frozen-lockfile install, tsc, build, Playwright) was not run — the website files were RESTORED, not tested; `docs-gates freshness --audit-all` was not re-run.
- `dprint check -- website/pnpm-workspace.yaml` could not run: `nix develop` was broken when attempted (15:27) and after the repair I did not re-run it — the file is hash-identical to the CI-green blob, which is the stronger proof, but the fifth-check discipline was skipped, not satisfied.

## a) FULLY DONE

| # | What | Evidence | Scope |
| --- | --- | --- | --- |
| a1 | Sixth occurrence (14:07 run) fully repaired | flake.nix argument, .golangci.yml exclusions+comments, website trio restored to `76c0528` green blobs, hash-proven | 5 files |
| a2 | Round-6 battery green end to end | race suite, lint 0, flake check --all-systems, build, format, both VMs, devShell templ pin | nix + go |
| a3 | Seventh occurrence detected within 3 minutes of landing | the `nix develop` failure during bookkeeping verification; PID found via `pgrep -af buildflow`; repair deliberately DEFERRED until the mutator exited (watcher, double-confirm) | process discipline |
| a4 | Seventh occurrence fully repaired | same playbook; `ec1f0a5`/`e1a2d43` damage reversed; battery green again | 5 files |
| a5 | **The triple lock bump is proven and KEPT** | home-manager `92be9b82`, treefmt-nix `92832c14`, nixpkgs `0a961f2`: flake check --all-systems, build, format, both VMs, lint, race suite — all pass; `goreleaserVersion` fact intact; TODO #376's flake.lock half CLOSED as proven | `flake.lock` |
| a6 | Bookkeeping landed | TODO #376 rewritten (lock half done, website half still parked); AGENTS.md carries sixth + seventh occurrence notes | docs |
| a7 | `templates_templ.go`, `go.mod`, `go.sum`, `package.nix` checked UNTOUCHED this time | templ header v0.3.1100; hash spot-checks; the round-6 `go.sum` rewrite was net-zero | damage triage |

## b) PARTIALLY DONE

| # | What | Missing |
| --- | --- | --- |
| b1 | TODO #376 | website half open: astro `^7.5.5` + canvaskit `0.43.1` have been re-applied and reverted THREE times; the full website battery (incl. Playwright) never ran |
| b2 | CI proof of the repaired tree | everything local-green; zero commits pushed with a verdict; `origin/master` 4 behind |
| b3 | docs-gates cadence | RED at report time per the 14:29 sibling report (16 unarchived reports vs threshold 15, oldest 19 days vs 21); noticed, not acted on — docs-health owns the archive ritual |
| b4 | The fifth check (`dprint check` on the workspace file) | skipped twice (broken devShell, then not re-run); covered only transitively by the blob-hash proof |

## c) NOT STARTED

- Fixing BuildFlow itself: the deadnix step deleting used-through-`inputs@` arguments, the golangci-lint auto-configure re-adding templ path exclusions and stripping explanatory comments, pnpm-update re-applying parked bumps. Seven occurrences; the guard tests catch it, nothing prevents it.
- A repo-side drift guard pinning `website/package.json` pins (typescript `~7.0.2`, canvaskit `0.42.0`) so a pnpm-update re-application fails a Go test immediately, like `TestNixFlake_OutputsPatternNamesEveryInput` does for the flake.
- Rebuilding the stale BuildFlow binary (built at `4ce7f37`, HEAD `abdaa32`; the standing doctor warning).
- The AGENTS.md 220-line diet (243+ lines; my two occurrence notes made line 173 longer, not shorter).
- The `docs/status/README.md` index + `scripts/docs-index-check.sh` (this repo has NEITHER — the status-report skill's index steps are structurally N/A here; second report in a row to note it).

## d) TOTALLY FUCKED UP

- **The loop itself.** Seven foreign BuildFlow full-run breakages (three in 36 hours, two today), always the same signature, and the owner is RE-RUNNING the identical command from an SSH shell — every run will re-damage this repo until BuildFlow is fixed or the steps are skipped here. The guard tests convert each strike into a red test instead of a silent corrupt tree, which is why nothing broken reached a push — but the repair loop is manual, and this session spent two full batteries on it.
- **My round-2 race run**: I started it in the background and immediately ran three heavy nix builds in the foreground, then lost the failure name to `tail -5`. Self-inflicted load, unproven attribution, wasted one full suite run. Sequencing mistake, documented as a lesson in AGENTS.md.
- **Nothing in the product is fucked**: the repaired tree is byte-identical to CI-proven `76c0528` except the proven lock and the two doc rows.

## e) WHAT WE SHOULD IMPROVE

1. **Prevention over repair**: add the destructive steps (`deadnix` auto-fix, `golangci-lint-auto-configure`, `pnpm-update`) to this repo's `.buildflow.yml` `skip_steps` (with rationale, per the findings-gate convention) OR fix them upstream — either ends the loop; the guard tests alone do not.
2. **Script the recovery**: the playbook is prose in AGENTS.md (survey → wait for the process → restore green blobs → hash-prove → battery); a `scripts/buildflow-repair.sh` with the four known blob hashes and the battery would cut a 40-minute incident to 10.
3. **Pin the green blobs somewhere machine-readable** (the repair script above needs them; today they live in commit messages and AGENTS.md prose).
4. **Run the battery sequentially**: race suite and nix builds never concurrently (today's lesson, now in AGENTS.md).
5. **Archive the status reports** (cadence gate) before the threshold drifts further.
6. **Shrink AGENTS.md**: the occurrence history is the biggest single line; extract to `docs/buildflow-breakage-playbook.md`, keep a pointer.
7. **Push/watch discipline**: with the daemon lagging, decide whether repaired trees should get an explicit push so CI proves them the same day.

## f) Up to 50 things to get done next

Top 10 first (this session's direct output); the rest are grounded brainstorm from this session's observations — most are ROADMAP fuel, and docs-health HARVEST must route them accordingly.

| # | Item | Why | Size |
| --- | --- | --- | --- |
| 1 | Skip or fix BuildFlow's destructive steps for this repo | ends the 7-occurrence loop | S |
| 2 | Push (or prompt the daemon's push) and watch CI on `c86b280`+ | local-green is not a CI verdict | S |
| 3 | Run the full website battery and LAND astro `^7.5.5` + canvaskit `0.43.1` | third re-application pending; ends the revert cycle | M |
| 4 | File the deadnix-used-through-`inputs@` defect upstream in BuildFlow | root cause #1 | M |
| 5 | File the golangci-lint-auto-configure templ-exclusion/comment defect upstream | root cause #2 | M |
| 6 | Write `scripts/buildflow-repair.sh` (restore + hash-prove + battery) | cut incident cost | S |
| 7 | Add the website pin-drift guard test | catches pnpm-update strikes like the flake guard does | S |
| 8 | Archive the 16 live status reports per the ritual | docs-gates cadence red | M |
| 9 | Rebuild + reinstall BuildFlow (`nix run .#reinstall` in `~/projects/BuildFlow`) | stale binary, standing warning | S |
| 10 | Re-run `erraudit strict` on the repaired tree | the 0-violation gate unproven this session | S |
| 11 | Shrink AGENTS.md under the 220-line advisory (extract occurrence history) | standing doctor/go-structure finding | M |
| 12 | Create `docs/status/README.md` + `scripts/docs-index-check.sh` or record the deviation permanently | skill steps N/A twice in a row | S |
| 13 | Clear the 11 website npm-audit advisories (TODO #377) | domutils high pair etc., build-time only | M |
| 14 | Decide `baseline` entries for the tools/ findings (bandit B404/B603/B607, mypy 3, vulture 3) | detect-only noise every run | S |
| 15 | Baseline or fix the `md-go-validator` 7 illustrative-Go findings (`// skip-validate` markers) | docs/drafts + archived reports | S |
| 16 | Investigate statix "repeated keys at flake.nix:226" once | unexplained in two sessions | S |
| 17 | Baseline the nix-checker line-149 false positive (dprint plugin `hash … or (throw)`) | known load-bearing pattern | S |
| 18 | Baseline the statix `nix/vendor-hash.nix` "syntax error" (deliberately not nix) | standing noise | S |
| 19 | go-structure-linter: encode the flat-layout acceptance as config with rationale | 10 findings every run | S |
| 20 | art-dupl 33 test-duplication findings: triage once with the deduplicate-code skill | accepted? unknown | M |
| 21 | jscpd 4 webui/website duplications: dedupe or baseline | small, concrete | S |
| 22 | branching-flow 62 struct-size findings: accept-with-rationale or split the 3 worst (Daemon 39 fields, firmware manifest 29) | noise vs signal | M |
| 23 | oxlint 2709 findings on `static/app.js`: scope a config or exclude, once | pure noise today | S |
| 24 | library-policy: resolve the encoding/json v2 question (adopt or suppress with rationale) | recurring warning | M |
| 25 | library-policy: httputil/endpoints Registry adoption decision | recurring warning | M |
| 26 | library-policy: prometheus exporter question (ROADMAP has a won't-do — suppress in config) | recurring warning | S |
| 27 | go-humanize-linter api.go:952: hand-fix the word-series join or adopt gohumanize | one concrete finding | S |
| 28 | binary-check: baseline the two `webui-*.avif` findings beside the demo.mp4 one | same class as BC001 | S |
| 29 | Re-run `docs-gates freshness --audit-all` and clear what it names | gate red, never drilled this session | M |
| 30 | Dependabot: enumerate the open alerts (the push URL printed twice) | unknown backlog | S |
| 31 | Trash the 204 MB scratch (`website/dist/` 99 MB, `~/.cache/emeet-pixyd-release/` 105 MB) | disk, no cleanup date | S |
| 32 | AGENTS.md: fix the stale "3 moderate" audit sentence to match TODO #377's 11 | sibling report's finding, still true | S |
| 33 | RELEASING.md §7: add the prevention step for the release-info website failure (sibling report's item 1) | known release weak point | S |
| 34 | Watch the next `TestSSEEndpoint_BurstCoalescesIntoOnePanelPatch` under load: consider a load-aware skip | flaky under oversubscription, twice documented | S |
| 35 | Decide the nixpkgs bump cadence: today's `0a961f2` came in via BuildFlow — adopt `nix flake update` on purpose instead | bumps should be deliberate | S |
| 36 | Record the 2026-12-30 green blob set (`75a9203`/`0c61090` + website trio) in the repair script/ADR | machine-readable green anchor | S |
| 37 | Consider `--build-mode=verify` (no fixes) as the default invitation for this repo | `--fix` on a foreign repo is the hazard | S |
| 38 | Re-check `TestWebsiteDemo_TracksMatchTheSchemaDuration` siblings after any future demo re-render | release-adjacent, unchanged today | S |
| 39 | Sweep TODO_LIST for rows closed by today's lock proof (housekeeping pass) | docs-health territory | S |
| 40 | After CI lands: archive this report's local-green claims with run IDs | close the loop | S |
| 41 | gitleaks + codespell + markdown-lint on-demand runs (three skipped tools, never run lately) | coverage gaps | S |
| 42 | `nix flake show` discovery degradation: re-verify BuildFlow's nix targets discovery post-repair | its run discovered 0 packages | S |
| 43 | Evaluate `TestGeneratedGolangciYMLHasNoTemplPathExclusions` message: point to the recovery script | DX nicety | S |
| 44 | Confirm no other session holds uncommitted work in this repo before future repairs | today's concurrent report writer | S |
| 45 | `website/pnpm-workspace.yaml` `minimumReleaseAgeExclude`: prune entries for versions no longer resolvable | accreted auto-entries | S |
| 46 | Add the battery order to AGENTS.md as a fixed sequence (race SOLO first, then nix, then VMs) | today's lesson, generalized | S |
| 47 | Package `docs/review/libs` re-review triggers are due when deps bumped — check after any deliberate `nix flake update` | library-deep-dive policy | M |
| 48 | Verify `nix build .#checks.x86_64-linux.vmTest{,HomeManager}` in CI still green on the triple bump (local proof only so far) | CI parallel proof | S |
| 49 | Reconsider whether `home-manager` should be read via `inputs.home-manager` instead of `inputs@` so deadnix can't see it as unused | structural immunity to the defect | S |
| 50 | Same trick for the `goreleaserVersion` fact if deadnix ever eats it again (it did once, 2026-12-28) | structural immunity | S |

## g) Three questions I cannot answer myself

1. **BuildFlow strategy**: do you want me to (a) add the destructive steps to this repo's `.buildflow.yml` skip list, (b) go fix BuildFlow upstream (deadnix-arg + golangci-configure defects) before touching anything here, or (c) keep re-running `--fix --build-mode=full` and accept the repair loop? You re-ran the exact command twice today — if that was intentional with a known cost, I will stop treating it as an incident.
2. **The website bumps**: should I run the full website battery once and LAND astro `^7.5.5` + canvaskit `0.43.1` for good (one medium session, ends the three-time revert cycle), or do you want them to stay parked until something else forces the move?
3. **docs-gates cadence is red** (16 live reports vs threshold 15, oldest 19 days vs 21): archive the 15 oldest now via the ritual, or is a threshold change / explicit acceptance what you want?
