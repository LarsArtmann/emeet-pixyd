# Status Report — 2027-01-02 12:43 CET — PR #66 (IPC read-to-EOF) merged; master red repaired

**Session scope:** review, verify, merge external PR #66 (issue #65, `SendCommand` reply truncation) + master repair after the parallel session's commits went red in CI. Written at 12:43 CET on the state of `bb63577` (HEAD, 4 commits unpushed), `d9809f1` (origin/master).

## Summary

PR #66 from `@muhammadrauf786` was verified against source, proven with the local battery, approved with disclosure, and merged with a merge commit keeping the contributor's authorship on all three commits (closes #65). The one gap (untested over-cap branch) was closed by pushing a test commit to the PR branch before merging. Bookkeeping landed (CHANGELOG, TODO #402, AGENTS.md). Separately, master went red on the 09:07 push from the parallel session's work — a stale `nix/vendor-hash.nix` (pact-go dependency bump) plus six un-linted framehub findings — both repaired locally and pushed by the daemon's 11:39 wave. **At report time the Go tests run on that push (53292124302) has been `in_progress` for 64+ minutes** (normally 4-6), and the parallel session has since produced four more unpushed commits, one carrying the known damage-trio signature (`.golangci.yml` + `flake.nix` + `.gitignore` together with a `flake.lock` and website deps bump).

## Timeline (all times CET, 2027-01-02)

| Time | Event |
| --- | --- |
| ~05:56 | PR #66 opened by `muhammadrauf786` (3 commits, fork branch `fix-sendcommand-truncation-65`, `Closes #65`) |
| 07:16-08:14 | Parallel session commits framehub.go/framehub_test.go work and a go.mod/go.sum bump adding `pact-foundation/pact-go/v2 v2.9.2` (indirect; pulls cobra, afero, hashicorp/go-version, logutils, mousetrap, pflag, ulikunitz/xz) — TODO #400 Pact route |
| 07:23 | PR #66 MERGED on GitHub (`efd7a62`, merge commit), issue #65 CLOSED COMPLETED; approving review posted (CodeRabbit COMMENTED, LarsArtmann APPROVED) |
| 09:07 | Daemon pushes the wave; CI runs **Go tests FAILURE + Nix FAILURE** (53276233191 / 53276233333) on `503dec6`; Website build SUCCESS (my CHANGELOG entry is MDX-safe) |
| ~09:20-09:40 | Triage: Go job = lint-only failures in framehub files (exhaustruct `ownsSource`, golines ×2, nonamedreturns, wsl ×2 — the daemon's gate is build+vet and daemon commits bypass the pre-commit hook); Nix job = `go-modules` hash mismatch (`got: sha256-VvCY…P7ww=`, confirmed locally) |
| ~09:35-09:45 | Repairs: `nix/vendor-hash.nix` rewritten from the local nix roundtrip; framehub fixes (struct literal + 2 wsl blank lines + unnamed return + `golangci-lint fmt` for golines). Whole-module lint **0 issues**, full `-race -shuffle` suite green, `nix build --no-link .#emeet-pixyd` green, TestNix pins green |
| 09:44-10:05 | Watcher polls for the daemon's next push; times out after 20 min (push lag 3); session goes idle |
| 11:39 | Daemon pushes through `d9809f1` (all my repairs). Nix job **SUCCESS** (53292124137); Go tests job `in_progress` — **still running/hung at 12:43, 64+ min** |
| 12:43 | This report. Local HEAD `bb63577`, **4 unpushed commits** from the parallel session: `d29230c` (1 file), `081aa5b` (`.gitignore`, `.golangci.yml`, `flake.nix` — the damage-trio signature), `bb63577` (website package.json + pnpm-lock), `67e98a6` (flake.lock bump) |

## a) FULLY DONE

1. **PR #66 diagnosis verified against source** before trusting it: `SendCommand` (`internal/pixy/ipc.go`) did one `conn.Read` into 4096 bytes; daemon `serveUnixConn` (`socket.go:135-167`) writes ONE reply and closes — read-to-EOF is the correct contract; empty-reply `ipc.read` semantics preserved by the PR's explicit `len(data)==0` branch.
2. **PR branch battery** (temp worktree `~/.cache/emeet-pixyd-pr66/worktree`, since removed): `go build`, `go vet`, focused Control-socket Ginkgo specs, full `go test -race -count=1 -shuffle=on ./...` (all three packages green), whole-module golangci-lint 2.16.0 `--timeout 10m` = **0 issues**.
3. **Cap-exceeded spec added and pushed to the PR branch** (`629b3c5 test(ipc): pin the over-cap reply rejection`): a reply of `MaxConnResponseSize+1` must fail with `ipc.read` wrapping `ErrConnResponseTooLarge`; proven by a focus run that matches only that spec (Ginkgo fails a suite when focus matches nothing). `maintainerCanModify` was true; disclosed in the approving review.
4. **PR #66 merged with a merge commit** (`efd7a62`), authorship preserved: commits f08a046/d4d102b/892d24b are `muhammadrauf786`, 629b3c5 is `LarsArtmann`. Issue #65 auto-closed COMPLETED. Review posted with the `> [!NOTE]` Crush/GLM-5.3-flash disclosure, passed `check-draft` (0 FAIL).
5. **Bookkeeping landed**: CHANGELOG Unreleased Fixed entry (credits @muhammadrauf786, #66, #65), TODO_LIST row #402 + new `**Updated:**` header paragraph, AGENTS.md Key-behaviors bullet "Control-socket reply contract". Website build on the 09:07 push proves the CHANGELOG is MDX-safe.
6. **Master red repaired**: `nix/vendor-hash.nix` → `sha256-VvCY…P7ww=` (two independent measures: CI log + local roundtrip), framehub lint findings fixed mechanically; whole-module lint 0 issues, build/vet/TestNix pins/full race suite/nix build all green on the repaired tree; pushed at 11:39; **Nix job on that push: SUCCESS** (53292124137).
7. **Reachability analysis for the mirror bug**: the daemon reads commands with one 256-byte `SocketBufSize` read, but the longest possible CLI command is ~45 bytes (`MaxPresetNameLength = 32`) — recorded as LOW/S TODO #402 instead of blocking the PR.
8. **Housekeeping**: PR worktree removed; `git worktree list` clean of my artifacts.

## b) PARTIALLY DONE

1. **CI-green verdict for the repaired master**: Nix is green on `d9809f1`, but the Go tests job (53292124302) has been `in_progress` for 64+ min — either hung, starved, or queued. No green verdict yet; needs `gh run view`/`gh run rerun --failed` on next wake.
2. **Push lag management**: my repair sat local-only from ~09:40 to 11:39 (daemon wave) while origin/master showed the red 09:07 runs. The fixes are pushed now, but the newest 4 parallel-session commits are again unpushed at report time.
3. **Coverage of the newest parallel commits**: build OK and whole-module lint **0 issues** on the current tree (ran at 12:43), but the Go pins (`TestGeneratedGolangciYMLHasNoTemplPathExclusions`, `TestNixFlake_OutputsPatternNamesEveryInput`, `TestNix*`), flake eval, `d29230c`'s unknown file, and the `.gitignore` diff are NOT verified — and 081aa5b's file trio is the documented BuildFlow damage signature.
4. **TODO_LIST hygiene**: row #402 + header updated, but the "Updated" paragraph's claim "proven by … whole-module lint" refers to the PR branch battery; the master-repair battery is only in this report, not yet in the TODO header (next sweep's job).

## c) NOT STARTED

1. The four-check battery on `081aa5b`/`67e98a6`/`bb63577` (flake eval, TestNix/TestGenerated tests, templ version vs go.mod, `git log` of foreign files) and the full lock-bump battery (flake check `--all-systems`, build, both VM tests, whole-module lint) if the lock bump is kept.
2. Website proof battery for the bb63577 deps bump (pnpm audit, `--frozen-lockfile`, `tsc --noEmit`, build, html-validate, drift, unit, e2e).
3. Reading the `.gitignore` diff in 081aa5b and the unknown `d29230c` file.
4. Root-causing the hung Go tests job (new hang vs known load-starvation pattern).
5. Any PR #66 follow-up comment to the contributor (thanks/invite) — needs owner voice, not started.
6. `contracts/` (untracked, containing `pacts/`) — uninvestigated, deliberately untouched.

## d) TOTALLY FUCKED UP

Nothing destructive landed, and no data was lost — but these are honest failures:

1. **Master was publicly red for ~2.5 hours (09:07 → 11:39) while my verified fixes sat unpushed locally.** I treated the daemon as the only pusher and did not escalate; the owner doctrine treats red master as the emergency signal (the 2026-12-31 incident sat red for two days — today repeated the pattern at smaller scale).
2. **I merged into master without running the one-line `gh run list --branch master` check first** (the eighth-occurrence lesson names it exactly for this). I only looked at CI after my doc edits — by then the framehub lint breakage had already been committed (07:37/08:14) and pushed (09:07).
3. **I ran the whole-module lint on the PR worktree but never on the main checkout after syncing master** — the six lint findings were detectable in my own tree for over an hour before CI found them.
4. **My first `git merge origin/master` ran against a stale ref** and reported "Already up to date" — I caught it only via the follow-up ancestry check. Fetch-before-merge should have been the reflex.
5. **My watcher watched the wrong thing**: it waited for the push, not for the push's CI results, timed out at 20 min, and was never restarted. Nobody watched CI between 09:44 and 12:43; the hung Go tests job went unnoticed for its entire life so far.
6. **Session-start state ignored**: `git status` showed `M framehub.go` at session start (the parallel session's WIP) and I never acknowledged it in my plan — I worked in a shared tree with an active foreign session and got lucky that our files were disjoint.

## e) WHAT WE SHOULD IMPROVE

1. **Check `gh run list --branch master` before AND after any merge** — make it a hard step in the PR-merge procedure (AGENTS.md already says "before"; extend with "after", and act on red immediately).
2. **Lint the main checkout after every master sync**, not only the PR branch — the daemon's build+vet gate cannot see lint findings, and daemon commits bypass the pre-commit hook.
3. **Push policy for red-master repairs** — verified fixes for a red master should not wait on the daemon's wave; either tighten the daemon's push cadence or grant an explicit "push when master is red and the fix is locally proven" rule.
4. **Consider a daemon-side lint gate** (or a post-commit lint sweep that opens a TODO row): today's six framehub findings would have been caught at commit time instead of in CI.
5. **Watch CI, not just the push** — a watcher should end at "all runs on the pushed SHA are success", or the session must stay alive until then.
6. **Vendor-hash drift**: BuildFlow's nix-hash-fix does not repair placeholders, and nothing repairs a stale hash automatically after a go.sum change; a tiny script (run failed nix build → parse `got:` → rewrite `nix/vendor-hash.nix` → rebuild) would close the recurring 15-minute repair.
7. **Parallel-session coordination**: before editing shared-repo files, record what the other session last touched (`git log --since`) and avoid its files; on noticing foreign damage-trio signatures, report/stop rather than interleave.
8. **TODO_LIST size guard in AGENTS.md is stale** ("~210-230 lines" vs the actual 161 open-row file) — recalibrate so the corruption heuristic stays usable.
9. **Fork-PR CI**: no GitHub Actions ran on PR #66 (unapproved workflows). Research once whether the "Approve and run workflows" REST endpoint is available to the owner, so fork PRs get CI before merge instead of relying on the local battery.
10. **Hung-run detection**: 64+ min `in_progress` on a 4-6 min job went unnoticed; a cheap periodic `gh run list` check with a duration sanity bound would surface stuck jobs.

## f) Up to 50 things to get done next

**Immediate (this session's loose ends):**
1. Resolve the hung Go tests job 53292124302 (`gh run view`, `gh run rerun --failed` if hung) and get the green verdict for `d9809f1`.
2. Run the four-check battery on the unpushed damage-trio commit 081aa5b: `nix eval --raw .#devShells.x86_64-linux.default.name`, `GOWORK=off go test -count=1 -run 'TestNix|TestGenerated' .`, `grep templ: version templates_templ.go` vs go.mod, `git log -3 --stat`.
3. Read the 081aa5b diff in full (`.gitignore`, `.golangci.yml`, `flake.nix`) — restore from the last green blobs (`git hash-object` against `75a9203`/`0c61090` lineage) if it is the known regeneration damage.
4. Read `d29230c` (unknown single file) and judge it.
5. Decide the flake.lock bump (67e98a6): keep only after `nix flake check --no-build --all-systems`, `nix build .#emeet-pixyd`, format check, both VM tests, whole-module lint, race suite.
6. Run the website battery on bb63577 (pnpm audit → frozen-lockfile → tsc → build → html-validate → drift → unit → e2e) before it is pushed.
7. Verify `origin/master` fully green (Go tests + Nix + Website) once the hung run resolves.
8. Push (or let the daemon push) the four verified pending commits.
9. Re-run `git status` on next wake for new parallel-session artifacts; check `contracts/` intent.
10. Update the TODO_LIST "Updated" paragraph with the master-repair battery evidence when the wave lands.

**Directly seeded by this session:**
11. TODO #402: daemon-side command read — read-to-EOF or cap-and-refuse in `serveUnixConn` (mirror of #65's fix), including a simulator/spec.
12. TODO #401: upstream `httputil.ResponseRecorder.Unwrap()` fix, verify at v1.9.1 `recorder.go`, then a pin that retires the `viewerController` work-around.
13. TODO #400: Pact SDK + contract reception (in flight — coordinate, don't duplicate).
14. TODO #399: framed-SET audit on the wired PIXY (BLOCKED on hardware session; `docs/hardware-session-checklist.md`).
15. TODO #368: audio setter hardware verification (BLOCKED on hardware).
16. TODO #166: assumed motor values (MotorType 0/1/2, DefaultPosMode, speed unit, preset slot count) — hardware session.
17. TODO #206: Piko Dual hardware verification.
18. TODO #129: refresh website screenshots against a live daemon (current shots show offline).
19. Audit the pact-go transitive deps that entered go.mod (cobra, afero, hashicorp/*, ulikunitz/xz): govulncheck verdict + license/supply-chain note in the #400 ADR/STACK record.
20. Record the #400 Pact FFI decision as an ADR (docs/adr/) if not already present.

**Process improvements:**
21. Extend the AGENTS.md eighth-occurrence lesson: run `gh run list --branch master` after merges too.
22. Add "lint the main checkout after every master sync" to the merge procedure (watched-repo discipline).
23. Recalibrate the AGENTS.md TODO_LIST size guard (161-line reality vs 210-230 claim).
24. Vendor-hash auto-repair script (`got:` → `nix/vendor-hash.nix` → rebuild), with the placeholder hazard handled explicitly.
25. Daemon gate: evaluate adding golangci-lint to the auto-commit daemon's hold condition (cost: lint latency per sweep).
26. Push cadence: alert or auto-push when a local commit fixes a red origin/master (owner decision).
27. A `scripts/check-master-ci.sh` one-liner (run list against pushed SHA + duration sanity) for merge gates.
28. Research the fork-PR "Approve and run workflows" REST endpoint for pre-merge CI on external PRs.
29. Stuck-run watcher: flag `in_progress` runs beyond 3× their historical duration.
30. Move durable session evidence (PR battery transcript) from `~/.cache/emeet-pixyd-pr66/` into `docs/status/` attachments or drop deliberately.

**Repo/agent hygiene:**
31. Ask whether the stale worktrees `~/.cache/emeet-pixyd-pr-review/pr63` and `pr64` (another session's) can be removed.
32. Decide `contracts/` (gitignore, commit, or leave for the parallel session).
33. Keep the AGENTS.md IPC bullet in sync when #402 lands.
34. PR #66 contributor follow-up (thanks/invite) — owner voice via github-voice.
35. Consider documenting `MaxConnResponseSize` in the man page only if a user-visible failure mode emerges (currently client-internal; likely no-op).
36. Check `familyFromAnswer` tests still pass end-to-end after the fix (they do locally; keep the pin green in CI).
37. Sweep for other single-`Read` IPC patterns (readerServer in tests is fine; production paths: only `serveUnixConn` found — confirm with `rg 'conn.Read'`).
38. TODO_LIST row-count drift check on the next sweep (56 rows claimed).
39. Consider a CHANGELOG "Fixed" style lint: entries must name mechanism + verification (today's entry follows; keep it).
40. Track whether the daemon's next wave picks up all four pending commits cleanly (no partial-wave splits of the damage-trio repair).

**Background/known work (from the TODO_LIST rows seen this session):**
41. TODO #245/#262/#263-class website follow-ups still open per the header (verify current status before acting).
42. Watch the BuildFlow binary lag warning (rebuild in `~/projects/BuildFlow` when convenient).
43. Keep the erraudit strict gate at 0 (it was green this session via lint run; re-verify after the pact work lands).
44. Keep the golangci-lint CI pin aligned with the devShell (2.16.0 today — unchanged).
45. Watch Go patch releases (setup-go `check-latest: true` adoptions → export-data lint breaks).
46. Keep `minimumReleaseAgeExclude` handling in mind for the website deps bump (bb63577) — pnpm 11 auto-adds entries; dprint the workspace file.
47. After any `dprint`-relevant dep change: `nix develop --command dprint check -- website/pnpm-workspace.yaml`.
48. Verify the website deploy job stayed green on the CHANGELOG push (it did at 09:07; re-check after the deps bump deploys).
49. Optionally add the hung-run duration bound to `webui.yml`/`go-test.yml` (`timeout-minutes` audit).
50. Confirm no other session is mid-rebase in the main checkout before the next repair batch (the daemon has aborted rebases here twice).

## g) Questions I cannot answer myself

1. **Push policy**: when a red origin/master has a locally-proven fix sitting unpushed, may I push directly (or should the daemon's cadence be tightened)? Today that window was 2.5 hours of public red.
2. **The parallel session**: who/what is running it (pact-go + framehub + `contracts/pacts`), and is `081aa5b`'s `.golangci.yml`+`flake.nix`+`.gitignore` edit an expected artifact of that work — or should I repair it to the last green blobs on next wake? Should I stay out of `framehub.go`/`go.mod`/`flake.nix` until it finishes?
3. **Hung Go tests job 53292124302**: re-run it now on your click, or leave it and watch? (It gates the green verdict for the vendor-hash + framehub-lint push.)

---
*Evidence: PR https://github.com/LarsArtmann/emeet-pixyd/pull/66 (merged `efd7a62`), issue #65 (closed), runs 53276233191/53276233333 (red 09:07), 53292124137 (Nix green 11:39), 53292124302 (Go tests hung), commits `2f09002` (pact-go bump), `6b0a2ad` (vendor hash), `afce189`+`d9809f1` (framehub lint fixes), `081aa5b`/`bb63577`/`67e98a6`/`d29230c` (unpushed parallel work).*
