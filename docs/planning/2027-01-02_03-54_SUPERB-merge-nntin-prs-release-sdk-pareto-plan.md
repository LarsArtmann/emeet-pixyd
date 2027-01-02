# SUPERB — merge NNTin's PRs, release, lock the API: a Pareto plan for the whole open backlog

**Created:** 2027-01-02 03:54 CET
**Request:** "READ, UNDERSTAND, RESEARCH, REFLECT … MAKE SURE TO CREATE A VERY COMPREHENSIVE PLAN FIRST! Split the TODOs into small tasks 30–100 min each … THEN BREAK DOWN … into even smaller TODOs, max 12 min each … What are the 20% that deliver 80%? the 4% that deliver 64%? the 1% that deliver 51%? … WRITE YOUR PLAN … into an .md FILE with a mermaid.js execution graph at `docs/planning/` … git status & git commit … & git push."
**Trigger:** Tin opened the upstream PRs on 2027-01-01 13:09 UTC — **#63** "feat(stream): serve every MJPEG viewer from one shared capture (FrameHub) + stop-reason fix" and **#64** "fix(tracking,gesture): re-assert camera mode once video streams; framed gesture write (stacked on #63)" — exactly what the owner asked him for on 2026-12-30 and what the 2027-01-01 decisions (merge FrameHub, gesture fix now, Pact FFI for contract reception) were about to port by hand.
**Tree at planning time:** `01830d8` (master, even with origin); `AGENTS.md` and `TODO_LIST.md` carry this session's decision records.
**Principle:** **Merge, don't re-write.** The two arrived PRs carry hardware-verified fixes for master's three biggest defects. The plan's first move is to get CI to run on them, review them against the repo's own pins, and merge with Tin's authorship intact. Nothing here rewrites what already works, frames a SET that no hardware verified, or restructures `TODO_LIST.md` (this file is the snapshot; the list stays the living source).

## Scope line

**Verified at planning time:**

- PR #63: 2 commits, +2167/−295, 22 files, `MERGEABLE`, base `master`, head `orchestrator/emeet-pixyd-5/upstream-framehub`. PR #64: 8 commits, +3363/−438, 46 files, `MERGEABLE`, base `master` (stacked on #63, so it carries #63's commits until #63 lands), head `orchestrator/emeet-pixyd-5/upstream-tracking-gesture`. Both by `nntin-bot`, not drafts, no review decision (`gh pr view 63/64 --json …`).
- **No GitHub Actions check exists on either PR**: `statusCheckRollup` holds only CodeRabbit, DontMergeMeYet and GitGuardian (all SUCCESS). The repo's three workflows have not started. Fork-PR approval is the hypothesis, not a confirmed cause.
- Open issues: #59 (`queryTracking` tech debt), #46 (C960 Ultra), #45 (Piko / Piko+) — `gh issue list`.
- `TODO_LIST.md`: 55 open rows, read in full this session; `ROADMAP.md` lines 1–80.
- Master facts read this session: the gesture write is still the config+commit pair (`device.go:119-130`), every V2 SET goes out unframed (`motor.go` `sendV2Set` callers; no `V2FramedReport` in non-test code), the stream slot is held by a stalled no-close viewer (`stream.go:165-290`).

**NOT verified at planning time:**

- The PR diffs themselves — sized, not read; reading them IS M02 and M03.
- Why the workflows did not start.
- Per-row openness against `CHANGELOG.md`/code: the list was verified by the 2026-12-30 sweep; this session's corrections are in the errata below and nothing else was re-grepped.
- Nothing was built, tested or merged for this plan.

## Step 0 — errata (stale backlog entries found while planning)

| Row / artifact                  | Correction                                                                                                                                                                                                                                                                                   |
| ------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| TODO #398                       | said "port the fixes now with attribution" — superseded at 13:09 UTC by the PRs' arrival; the action is review + merge (a merge keeps the author). Row corrected in this commit.                                                                                                             |
| TODO #368                       | the gesture half is fixed inside PR #64 (pending merge); the audio half stays open.                                                                                                                                                                                                         |
| TODO #140                       | premise shift: the fork's hardware evidence says the camera honoured the gesture SET only framed, and master's tracking-variant SET goes out unframed too — past "variant" observations may never have reached the camera. Fold into the #399 verdicts.                                     |
| TODO #166 checklist             | gains the framed-SET verdicts (fork TODO #396) and the streaming-coupled tracking fact (fork #13 = our PR #64).                                                                                                                                                                              |
| GitHub issue #59                | still OPEN although the #166 checklist records "queryTracking deleted, #59 resolved" on 2026-12-22 → close with evidence (M27).                                                                                                                                                              |
| `docs/status/2026-12-31_20-43_*` | its §g Q1 is answered (upstream-first), Q2 is moot, Q3 is decided (Pact FFI) — annotate (M22).                                                                                                                                                                                              |
| `AGENTS.md` NNTin bullet       | said "PORTED … with attribution" — corrected in this commit to review-and-merge, plus the fork-PR CI-approval fact.                                                                                                                                                                         |

## Step 1 — Pareto breakdown

Tiers rank **leverage** (value per hour), not execution order. The order is M01 → M02 ∥ M03 → M04 → everything else.

### The 1% that delivers 51% — the merge event (≈ 30 minutes)

The owner approves the workflows on #63 and #64 (F001); #63 is merged, then #64 (F037–F039). In that half hour four defects leave master, none of which the backlog could remove any other way for less than days of work:

| Defect on master today                                                              | Fixed by        | Hardware evidence                |
| ---------------------------------------------------------------------------------- | --------------- | -------------------------------- |
| `gesture-on`/`gesture-off`/`toggle-gesture` silently do nothing (config+commit pair naming two GET heads) | #64 (fork #9)   | PIXY 4K word `0x2004`, 2026-12-29 |
| One MJPEG viewer at a time; a stalled no-close viewer holds the slot forever        | #63 FrameHub    | fork CI + `rpi4-pixyd`           |
| A viewer joining a capture that privacy cuts short gets `503 stream.shutdown`       | #63 (fork #11)  | seen on `rpi4-pixyd` 2026-12-29  |
| Tracking diverges: the firmware coerces it to idle while no UVC stream runs         | #64 (fork #13)  | person test 2026-12-30           |

The 1% is only legitimate because the fixes are already hardware-verified and reviewed on the fork; the next two tiers are what make the merge **safe and recorded**.

### The 4% that delivers 64% — proof and records (≈ 1 h 15 min cumulative)

- **CI proof where Actions stay blocked** (M01): fetch both heads, run the repo's own battery in a worktree — build/vet, whole-module lint, the root race suite with `-shuffle=on`, the two other Ginkgo suites, `nix flake check --no-build --all-systems`, `nix build`, both VM tests, OpenAPI drift, templ header, the browser runner.
- **Merge records** (M04): verify `nntin-bot` is the author on the merged commits; close #398 and #368's gesture half; reframe #399 (the builder now exists); update the AGENTS.md stream/HID bullets the PRs changed; one CI-parity battery on the merged master; confirm the three workflows are green on the merge SHA.

### The 20% that delivers 80% — reviewed, shipped, credited (≈ 6 h 30 min cumulative)

- **Review #63** (M02, 90 min): FrameHub's one-capture invariant, `cleanupFFmpeg` as the only `cmd.Wait()` caller, slow-viewer isolation, `streamSema` fate, cooldown interplay, privacy abort path, stop reason, the `__test/stream` seam, regenerated OpenAPI.
- **Review #64** (M03, 90 min): `V2FramedReport` and the gesture SET bytes against the fork's evidence, simulator honesty, the stream-start re-assert against `setTracking`'s scheduling rules and the privacy-trap re-assert, intent never adopted from hardware, lock contract, CHANGELOG credit.
- **Release v0.9.0** (M05, 100 min): FrameHub is a feature → minor; curated notes, package changelog + metainfo, pre-tag gates, tag, post-tag verification, website.
- **Tin** (M06, 30 min): reply with the merge + credit, ask him to re-pin the bridge to the release, ask whether his framing evidence covers the target-track and motor SETs.

### The other 80% to reach 100% (≈ 24 h 30 min, much of it owner- or hardware-bound)

M07–M27: Pact contract reception, the framed-SET audit, dependabot, the client SDK + policy, the wired hardware session, two owner-decision batches, website dependency hygiene, CI hardening, cross-repo pma gates, the dated EMEET follow-up, upstream filings, docs hygiene, accessibility, trigger rows, tech debt, release-smoke hardening, stale issues.

## Execution graph

```mermaid
flowchart TD
    subgraph T1["1% → 51%: the merge event"]
        F001["F001 owner approves workflows on #63 + #64"] --> M04a["M04 merge #63, then #64 (merge commits)"]
    end
    subgraph T2["4% → 64%: proof + records"]
        M01["M01 local CI battery on both heads"] --> M04b["M04 records: #398, #368, #399, AGENTS.md, CI parity"]
    end
    subgraph T3["20% → 80%: reviewed, shipped, credited"]
        M02["M02 review #63 FrameHub"] --> M04a
        M03["M03 review #64 tracking + gesture"] --> M04a
        M05["M05 release v0.9.0"]
        M06["M06 reply + credit Tin"]
    end
    subgraph T4["other 80% → 100%"]
        M07["M07 Pact contract reception"]
        M08["M08 framed-SET audit, code half"]
        M09["M09 dependabot #61 / #62"]
        M10["M10-M12 client SDK + API policy + ADR"]
        M13["M13 wired-session prep"] --> M14["M14 wired session (owner + camera)"]
        M15["M15 + M16 owner decisions"]
        M17["M17 website deps"]
        M18["M18 CI hardening"]
        M19["M19 cross-repo pma gates"]
        M20["M20 EMEET follow-up (by 2027-01-05)"]
        M21["M21 upstream filings"]
        M22["M22 docs hygiene"]
        M23["M23 accessibility + devices"]
        M24["M24 trigger rows"]
        M25["M25 tech debt + fleet"]
        M26["M26 release-smoke hardening"]
        M27["M27 stale issues"]
    end
    M04a --> M04b
    M04b --> M05
    M04b --> M06
    M04b --> M07
    M04b --> M08
    M04b --> M09
    M04b --> M10
    M08 --> M13
    M14 --> M25
    M05 --> M26
```

Critical path: **F001 → M01 ∥ M02 ∥ M03 → M04 → M05**. Everything in the last tier is independent of it except M08 (needs #64's builder), M13 (needs M08's checklist) and M26 (needs a release to prove on).

## Step 2 — comprehensive plan (27 tasks, 30–100 min each, ALL open TODOs)

Sorted by importance: tier, then impact, then effort. **Who:** A agent · O owner · H owner at the camera · F fleet/other repo.

| ID  | Tier     | Task                                                                                                           | Covers (TODO #)                                                                                                  | Impact   | Effort | Who | Needs            |
| --- | -------- | -------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | -------- | ------ | --- | ---------------- |
| M01 | 4%       | Get CI to run on #63/#64: owner approval; independently the full local battery on both heads in worktrees       | 398                                                                                                              | Critical | 45     | O+A | F001             |
| M02 | 20%      | Review PR #63 (FrameHub + stop-reason) against the repo's pins; approve or request changes with line comments | 398                                                                                                              | Critical | 90     | A   | M01 heads fetched |
| M03 | 20%      | Review PR #64 (tracking re-assert + framed gesture write) against the repo's pins; approve or request changes | 398, 368 (gesture half), 399 (builder)                                                                           | Critical | 90     | A   | M02 (stacked)    |
| M04 | 1%/4%    | Merge #63 then #64 with merge commits; verify authorship; close/reframe rows; AGENTS.md facts; CI-parity battery | 398, 368 (gesture half), 399 (reframe)                                                                           | Critical | 45     | A   | M02, M03         |
| M05 | 20%      | Release v0.9.0: curated notes, package changelog + metainfo, pre-tag gates, tag, post-tag verification, website | routine (RELEASING.md)                                                                                           | Critical | 100    | O+A | M04              |
| M06 | 20%      | Close the loop with Tin: reply with merge + credit, ask for the bridge re-pin and the framing evidence           | 398 (credit half)                                                                                                 | High     | 30     | O+A | M04              |
| M07 | rest     | Pact contract reception, slice 1: committed bridge pact + `pact`-tagged provider test + `go-test.yml` job + vendorHash | 400 (slice 1)                                                                                                    | High     | 100    | A   | M04              |
| M08 | rest     | Framed-SET audit, code half: inventory of every `sendV2Set` caller, simulator strict-framing mode, map-doc column | 399, 140 (premise)                                                                                                | High     | 45     | A   | M04 (builder)    |
| M09 | rest     | Dependabot dispositions: run both batteries on #61 (website) and #62 (Go modules), merge or close with reasons | 255                                                                                                               | High     | 45     | A   | M04 (avoid conflicts) |
| M10 | rest     | Client SDK slice 2: `client/` sub-module, generated in the `TestGenerate_APIContract` run, drift test, example    | 400 (slice 2)                                                                                                     | High     | 100    | A   | M07              |
| M11 | rest     | Client SDK slice 3: `client/fakepixyd` with the bridge's provider states, state control API, README            | 400 (slice 3)                                                                                                     | High     | 100    | A   | M10              |
| M12 | rest     | API stability policy page + ADR "client SDK + consumer-contract reception"; ROADMAP/TODO close-out            | 400 (close)                                                                                                       | High     | 60     | A   | M10, M11         |
| M13 | rest     | Wired hardware session prep: one checklist file with exact commands for every open hardware row               | 129, 138, 139, 140, 141, 150, 166, 206, 219, 247, 322, 399 (verdicts), 368 (audio half)                       | High     | 60     | A   | M08              |
| M14 | rest     | Wired hardware session at the camera: execute the checklist, record verdicts, close rows, update map doc §3.5a | same rows as M13                                                                                                  | High     | 100    | H+A | M13, camera free  |
| M15 | rest     | Owner decision batch A (product/security, minutes each) + execute the chosen option                            | 210, 370, 342, 337, 239                                                                                           | High     | 30     | O+A | owner           |
| M16 | rest     | Owner decision batch B (website sign-offs + housekeeping)                                                      | 230, 236, 238, 280, 326, 307                                                                                      | Med      | 60     | O+A | owner           |
| M17 | rest     | Website dependency hygiene: astro bump with the full battery, npm audit advisories                             | 376, 377                                                                                                          | Med      | 100    | A   | —                |
| M18 | rest     | CI hardening: branch protection, fork-PR approval policy, erraudit strict gate (needs the owner token)         | 156, 251, (new: approval policy)                                                                                  | Med      | 60     | O+A | owner token     |
| M19 | rest     | Cross-repo pma: draft the placeholder-hash gate + test/lint gate extension, read the push-stall journal       | 203, 356, 272                                                                                                     | Med      | 60     | A→F | owner go-ahead   |
| M20 | rest     | EMEET link-request follow-up — dated: contact form around 2027-01-05 if the thread stays silent                 | 367                                                                                                               | Med      | 30     | O   | mailbox          |
| M21 | rest     | Upstream filings: re-verify at newest tags, file what still holds                                               | 148, 214, 299, 375                                                                                                | Low      | 100    | A+O | —                |
| M22 | rest     | Docs hygiene: annotate the 20:43 report, status-index ruling, gopls infos in `api.go`, TODO pointer             | (new), report hygiene                                                                                             | Low      | 60     | O+A | —                |
| M23 | rest     | Accessibility + real-device checklists (#200): scripts for Orca/graphical session, NVDA/VoiceOver, phone/iPad   | 200                                                                                                               | Med      | 100    | H+A | graphical session |
| M24 | rest     | Trigger rows: monthly 15-minute triage; execute when a trigger fires                                          | 154, 172, 216, 217, 323, 346, 347                                                                                 | Med      | 30     | A   | the world        |
| M25 | rest     | Tech debt + fleet: file-size policy ruling, `sync` Speeds/TrackMode after readback, buildflow rebuild job, rc exercise, fleet hand-off, SystemNix port | 202, 182, 330, 344, 298, 183                                                                       | Low      | 100    | O+A/F | M14 for #182   |
| M26 | rest     | Release-smoke hardening: cosign bundle verify + `gh attestation verify` in the smoke job (OIDC-elevated)        | 303, 304                                                                                                          | Low      | 60     | A   | M05 to prove on  |
| M27 | rest     | Stale-issue hygiene: close #59 with evidence, comment #45/#46 trigger status, plan close-out                    | (issues #59, #45, #46)                                                                                             | Low      | 30     | A   | —                |

Coverage check: all 55 open `TODO_LIST.md` rows appear in "Covers" (129 138 139 140 141 148 150 154 156 166 172 182 183 200 202 203 206 210 214 216 217 219 230 236 238 239 247 251 255 272 280 298 299 303 304 307 322 323 326 330 337 342 344 346 347 356 367 368 370 375 376 377 398 399 400) — 55 of 55.

## Step 3 — detailed breakdown (145 tasks, ≤ 12 min each, ALL of the above)

"Min" is hands-on time; a suite that runs longer is *launched and read* inside its slot (run it in the background, keep working). Sorted by parent importance.

| ID   | M   | Micro-task (≤ 12 min)                                                                                                                    | Impact   | Min | Who |
| ---- | --- | ---------------------------------------------------------------------------------------------------------------------------------------- | -------- | --- | --- |
| F001 | M01 | Owner: "Approve and run workflows" on #63 and #64 in the GitHub UI                                                                       | Critical | 2   | O   |
| F002 | M01 | Confirm Actions runs started (`gh pr checks 63`, `64`); if not, record the blocker in the PR thread                       | Critical | 5   | A   |
| F003 | M01 | `git fetch origin pull/63/head:pr-63 pull/64/head:pr-64`; two worktrees under `/tmp`                                      | Critical | 5   | A   |
| F004 | M01 | pr-63: `GOWORK=off go build ./... && GOWORK=off go vet ./...` (devShell go 1.27)                                                           | Critical | 10  | A   |
| F005 | M01 | pr-63: whole-module lint `GOWORK=off golangci-lint run --timeout 10m ./...`                                                              | Critical | 12  | A   |
| F006 | M01 | pr-63: root race suite `GOWORK=off go test -race -count=1 -shuffle=on .` (launch + read)                                                 | Critical | 12  | A   |
| F007 | M01 | pr-63: `internal/pixy` + `internal/devicetables` Ginkgo suites                                                                             | High     | 10  | A   |
| F008 | M01 | pr-63: `nix flake check --no-build --all-systems` + `nix build .#emeet-pixyd --no-link`                                                  | High     | 12  | A   |
| F009 | M01 | pr-63: `vmTest` + `vmTestHomeManager`                                                                                                     | High     | 12  | A   |
| F010 | M01 | pr-63: OpenAPI drift tests + `grep -n 'templ: version' templates_templ.go` vs go.mod                                                      | High     | 8   | A   |
| F011 | M01 | pr-63: browser runner `go test -tags=e2e -run '^TestWebUIE2E$' .` with `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH`                             | High     | 12  | A   |
| F012 | M01 | pr-64: build + vet + whole-module lint                                                                                                    | Critical | 12  | A   |
| F013 | M01 | pr-64: root race suite with `-shuffle=on` + both other Ginkgo suites                                                                      | Critical | 12  | A   |
| F014 | M01 | pr-64: flake check, `nix build`, both VM tests                                                                                            | High     | 12  | A   |
| F015 | M01 | pr-64: OpenAPI drift, templ header, browser runner                                                                                        | High     | 12  | A   |
| F016 | M02 | Read PR #63 body and every CodeRabbit comment in full (no slicing)                                                                        | Critical | 10  | A   |
| F017 | M02 | `gh pr diff 63`: `framehub.go` + `stream.go` (first half)                                                                                 | Critical | 12  | A   |
| F018 | M02 | `gh pr diff 63`: `api.go`, `cache.go`, `main.go`, OpenAPI, e2e, tests (second half)                                                        | Critical | 12  | A   |
| F019 | M02 | Checklist A: one capture at a time; `cleanupFFmpeg` stays the ONLY `cmd.Wait()` caller; reaper ends with the last viewer                   | Critical | 10  | A   |
| F020 | M02 | Checklist B: slow-viewer isolation (bounded queue, drop policy); `streamSema` fate; `allowStreamSpawn` cooldown interplay                  | Critical | 10  | A   |
| F021 | M02 | Checklist C: privacy path — `TestHandleStream_PrivacyChangeUnblocksStalledWriter`'s successor; entering privacy clears `lastFrameCache`  | Critical | 10  | A   |
| F022 | M02 | Checklist D: stop reason — `stream.shutdown` only for real shutdown; privacy names privacy; codes + families; OpenAPI examples real      | High     | 10  | A   |
| F023 | M02 | Checklist E: `POST /__test/stream` seam, `webui_e2e_test.go` changes, `static.Bytes()` route untouched                                   | High     | 8   | A   |
| F024 | M02 | Checklist F: `openapi.{json,yaml}` + `http-api.mdx` regenerated by the pinned generator (drift test on the branch)                       | High     | 8   | A   |
| F025 | M02 | Write the review: approve, or request changes with line comments                                                                           | Critical | 12  | A   |
| F026 | M03 | Read PR #64 body and every CodeRabbit comment in full                                                                                      | Critical | 10  | A   |
| F027 | M03 | `gh pr diff 64`: `device.go` + `internal/pixy` (`v2head.go`, gesture builders)                                                             | Critical | 12  | A   |
| F028 | M03 | `gh pr diff 64`: stream-start re-assert hook, `autoManage`/`syncState` changes                                                             | Critical | 12  | A   |
| F029 | M03 | `gh pr diff 64`: simulator, tests, docs (map doc §3.5a), CHANGELOG/TODO/FEATURES                                                          | High     | 12  | A   |
| F030 | M03 | Checklist G: `V2FramedReport` + `GestureRecogSetReport` bytes equal the evidence: head `09 04 02 00`, lengths `00 02 00 02`, payload `02 <0/1>`; framed read | Critical | 10  | A   |
| F031 | M03 | Checklist H: simulator ignores the legacy pair like the firmware; `gesture_sync_test.go` proves believed-vs-actual                            | Critical | 10  | A   |
| F032 | M03 | Checklist I: the re-assert vs `setTracking`'s scheduling rule (scheduling lives only there) and `schedulePrivacyTrapReassert`             | Critical | 12  | A   |
| F033 | M03 | Checklist J: intent is never adopted from hardware (ADR 2026-10-01) — the hook writes belief, reads no mode                                | Critical | 10  | A   |
| F034 | M03 | Checklist K: lock contract (`hidMu`) on new paths; no second `cmd.Wait()`; `TestTestFilesNeverWritePackageVariables` still green           | High     | 10  | A   |
| F035 | M03 | Checklist L: CHANGELOG entries credit the fork PRs; map-doc rows carry evidence grades                                                     | High     | 8   | A   |
| F036 | M03 | Write the review: approve, or request changes with line comments                                                                           | Critical | 12  | A   |
| F037 | M04 | Merge #63 with a merge commit (never squash)                                                                                               | Critical | 5   | A   |
| F038 | M04 | Re-check #64 against the new master; merge with a merge commit                                                                              | Critical | 10  | A   |
| F039 | M04 | `git log --format='%an %s'` on the merged range: `nntin-bot` is the author                                                                                 | Critical | 5   | A   |
| F040 | M04 | TODO rows: close #398; close #368's gesture half (audio half stays); reframe #399 (builder exists, verdicts remain)                         | High     | 12  | A   |
| F041 | M04 | AGENTS.md Key behaviors: framed gesture write, FrameHub streaming model, streaming-coupled tracking; fix the stream/HID bullets the PRs changed | High     | 12  | A   |
| F042 | M04 | CI-parity battery on the merged master (F004–F011 once more)                                                                               | Critical | 12  | A   |
| F043 | M04 | `gh run list` on the merge SHA: go-test, nix, webui green                                                                                    | High     | 5   | A   |
| F044 | M05 | Version decision: FrameHub is a feature → `0.9.0`; heading dated only in the prep commit                                                   | Critical | 5   | O   |
| F045 | M05 | Curate the `[0.9.0]` CHANGELOG section from the merged entries (user-facing, credit kept)                                                   | Critical | 12  | A   |
| F046 | M05 | `packaging/changelog.yaml` entry `0.9.0-1` (plain scalars, < 80 cols) + metainfo `<release>` line                                            | Critical | 10  | A   |
| F047 | M05 | Website docs the release changes: architecture overview (streaming model), HTTP API reference                                                 | High     | 12  | A   |
| F048 | M05 | `GOWORK=off go generate -run TestGenerate_APIContract .` if `api*.go` changed; commit canonical outputs                                       | High     | 8   | A   |
| F049 | M05 | `bash scripts/pre-tag-check.sh` (GoReleaser version first)                                                                                  | Critical | 12  | A   |
| F050 | M05 | GoReleaser snapshot under `GORELEASER_CURRENT_TAG=v0.9.0`, `--skip=publish --skip=sign`                                                     | Critical | 12  | A   |
| F051 | M05 | Owner: push the prep commit, cut the annotated tag `v0.9.0`                                                                                 | Critical | 5   | O   |
| F052 | M05 | Post-tag verification per `RELEASING.md` §4 (release run, checksums, cosign, SLSA, packages)                                                | Critical | 12  | A   |
| F053 | M05 | Website deploy + `release.json` refresh: landing page and feed show 0.9.0                                                                   | High     | 5   | A   |
| F054 | M06 | Draft the reply to Tin: merged #63/#64 with thanks and credit, v0.9.0, ask for the bridge re-pin, ask whether his framing evidence covers target-track/motor SETs | High     | 12  | A   |
| F055 | M06 | Owner sends it (LinkedIn) + a thank-you comment on both PRs                                                                                  | High     | 3   | O   |
| F056 | M06 | Comment on the fork's issues #4, #8, #10, #12 that the fixes are upstream                                                                     | Med      | 5   | O   |
| F057 | M07 | Read the bridge's pact and `internal/realpixyd` verifier for the provider-side shape                                                          | High     | 12  | A   |
| F058 | M07 | Add `//go:build pact` + `TestPact_ProviderReplaysBridgeContract` (provider states via `newTestDaemon`, camera-offline states only)           | High     | 12  | A   |
| F059 | M07 | Copy the consumer pact to `contracts/pacts/` with a README (no broker; regen rule)                                                            | High     | 8   | A   |
| F060 | M07 | `go-test.yml`: job installing `libpact_ffi`, running the pact-tagged test                                                                   | High     | 12  | A   |
| F061 | M07 | `go.mod`: add pact-go (cgo) → update `nix/vendor-hash.nix` via the mismatch procedure                                                         | High     | 12  | A   |
| F062 | M07 | `nix build .#emeet-pixyd --no-link` with the new hash; `TestNixFiles_CarryNoPlaceholderHash`                                                  | High     | 8   | A   |
| F063 | M07 | Teeth check: mutate one interaction in the pact, watch the provider test fail                                                                | High     | 8   | A   |
| F064 | M08 | Inventory table: every `sendV2Set` caller × framed/unframed × evidence                                                                      | High     | 10  | A   |
| F065 | M08 | Simulator: `strictFraming` mode that acks-and-ignores unframed SETs (default off until evidenced)                                            | High     | 12  | A   |
| F066 | M08 | Pin: in strict mode exactly the unevidenced callers are dropped                                                                             | High     | 10  | A   |
| F067 | M08 | Map doc §3.5a: a "framing" column with evidence grades                                                                                       | High     | 12  | A   |
| F068 | M08 | Fold the verdict rows into the #166 checklist (target-track, motor speed/pos/preset, preset push)                                             | High     | 8   | A   |
| F069 | M09 | Read PRs #61 (website) and #62 (Go modules) against the merged master                                                                        | High     | 10  | A   |
| F070 | M09 | Website battery on #61: frozen install, `tsc --noEmit`, build, `html-validate`, drift, unit                                                   | High     | 12  | A   |
| F071 | M09 | Go battery on #62: build, vet, lint, root race suite                                                                                         | High     | 12  | A   |
| F072 | M09 | Merge or close each with a comment; close TODO #255                                                                                           | High     | 8   | A   |
| F073 | M10 | ADR draft "client SDK + consumer-contract reception" (decision first)                                                                        | High     | 12  | A   |
| F074 | M10 | Scaffold `client/go.mod` (`github.com/LarsArtmann/emeet-pixyd/client`) + package doc                                                          | High     | 10  | A   |
| F075 | M10 | Add client generation to the `TestGenerate_APIContract` run (pinned oapi-codegen, all operations)                                            | High     | 12  | A   |
| F076 | M10 | Drift test: regenerate → `git diff --exit-code client/`                                                                                       | High     | 8   | A   |
| F077 | M10 | `client/example_test.go` against the test daemon                                                                                             | High     | 12  | A   |
| F078 | M11 | Port fake-pixyd provider states into `client/fakepixyd` (package + state handler)                                                            | High     | 12  | A   |
| F079 | M11 | Fake's state control API (constructor options, no HTTP control endpoint)                                                                      | High     | 12  | A   |
| F080 | M11 | Fake serves `/openapi.json` from the committed spec; a `check`-style compatibility helper                                                     | High     | 10  | A   |
| F081 | M11 | `client/README.md`: compatibility policy, versioning rides daemon tags                                                                       | High     | 12  | A   |
| F082 | M12 | Website page "API stability": additive-only, deprecation, stable field list                                                                   | High     | 12  | A   |
| F083 | M12 | Link it from the HTTP API reference and the Quickshell guide                                                                                  | Med      | 5   | A   |
| F084 | M12 | ROADMAP: client idea graduated; TODO #400 closes when M07 + M10–M12 land                                                                      | Med      | 5   | A   |
| F085 | M13 | Write the session checklist file: one command block per row (#129 #138 #139 #140 #141 #150 #166 #206 #219 #247 #322 #399, #368 audio half) | High     | 12  | A   |
| F086 | M13 | Pre-flight notes: `-tags=integration` targets, one-reader HID discipline, record the starting state, restore privacy afterwards | High     | 12  | A   |
| F087 | M13 | Verdict-table template: map doc §3.5a rows to fill                                                                                           | High     | 10  | A   |
| F088 | M14 | Session step 1: battery/charge heads + identity + SN/version verdicts (#139)                                                                 | High     | 12  | H+A |
| F089 | M14 | Step 2: framed-SET verdicts one by one (#399: target-track, speed, pos, preset, push) — write framed, read back                                 | High     | 12  | H+A |
| F090 | M14 | Step 3: speed unit + clamp limit (#138), slot count/shape (#141), `MotorType`/`DefaultPosMode` (#150)                                          | High     | 12  | H+A |
| F091 | M14 | Step 4: hotplug e2e — `uevent` debug line within ~1 s (#247); `litBaseline` retry (#322)                                                     | Med      | 12  | H+A |
| F092 | M14 | Step 5: manual browser MJPEG pass through the httputil stack (#219)                                                                          | Med      | 12  | H+A |
| F093 | M14 | Step 6: online screenshots (#129: panel, viewport, quick-start crops)                                                                        | Med      | 12  | H+A |
| F094 | M14 | Step 7, only with a Piko Dual at hand: #206 checks                                                                                            | Med      | 12  | H+A |
| F095 | M14 | Record verdicts: close/update rows, map doc §3.5a, FEATURES rows                                                                             | High     | 12  | A   |
| F096 | M15 | #210 CSRF: ruling — `httputil.CSRFMiddleware` + token header, or documented loopback limit                                                     | High     | 5   | O   |
| F097 | M15 | #370 API explorer: ruling                                                                                                                     | Low      | 3   | O   |
| F098 | M15 | #342 update-check default-ON: ruling (or "revisit later" with a date)                                                                         | Low      | 3   | O   |
| F099 | M15 | #337 Spanish UI: ruling                                                                                                                       | Low      | 3   | O   |
| F100 | M15 | #239 OG-card font: ruling                                                                                                                     | Low      | 3   | O   |
| F101 | M15 | If #210 is "yes": add the middleware to `newHTTPMiddlewareStack`, token on every DataStar request, tests, CHANGELOG             | High     | 12  | A   |
| F102 | M15 | Record the rulings in the rows; close or re-scope                                                                                             | Med      | 8   | A   |
| F103 | M16 | #230 M11 hero: owner design sign-off (gate G0)                                                                                               | Med      | 5   | O   |
| F104 | M16 | #236 M17 FAQ: spot-check every answer against the code (agent), then sign-off (gate G4)                                                       | Med      | 12  | A→O |
| F105 | M16 | #238 M19 mobile height: close as the superseded ruling (11,073 vs 7,500 CSS px)                                                                | Low      | 5   | O   |
| F106 | M16 | #280: owner re-reads stash@{0}, then `git stash drop`                                                                                         | Low      | 5   | O   |
| F107 | M16 | #326: `trash ~/.cache/emeet-pixyd/agent/mkdrafts.py`                                                                                          | Low      | 3   | A   |
| F108 | M16 | #307: delete the root `package.json` + its dependabot entry, or fill it honestly                                                              | Low      | 10  | A   |
| F109 | M17 | #376: re-apply astro `^7.5.5` + canvaskit-wasm `0.43.1`; `dprint fmt` the workspace file                                                      | Med      | 12  | A   |
| F110 | M17 | #376 battery part 1: frozen install, `tsc`, build, `html-validate`, drift, unit                                                               | Med      | 12  | A   |
| F111 | M17 | #376 battery part 2: Playwright (three engines) + Lighthouse CI                                                                               | Med      | 12  | A   |
| F112 | M17 | #377: `pnpm update` the audit packages; leave `css-what` alone                                                                                | Med      | 10  | A   |
| F113 | M17 | #377: audit → the 3 accepted `css-what` advisories; keep the AGENTS.md audit statement honest                                  | Med      | 8   | A   |
| F114 | M18 | #156: owner enables branch protection (require go-test, nix, website)                                                                        | Med      | 10  | O   |
| F115 | M18 | Fork-PR workflow approval: document the policy in AGENTS.md (approve known contributors)                                                      | Med      | 5   | O+A |
| F116 | M18 | #251: draft the erraudit-strict CI job (needs the owner token for the private repo)                                                           | Med      | 12  | A   |
| F117 | M18 | Add the job once the secret exists; verify on a run                                                                                            | Med      | 10  | A   |
| F118 | M19 | Draft the SystemNix change set: placeholder vendorHash gate (#203) + test/lint gate extension (#356)                                         | Med      | 12  | A   |
| F119 | M19 | #272: read `journalctl -u projects-management-automation` for push lines; note the evidence                                                  | Med      | 10  | A   |
| F120 | M19 | Owner go-ahead → apply in SystemNix, switch, observe one sweep                                                                               | Med      | 12  | O+F |
| F121 | M20 | #367: check the `partnership@` thread; if silent by 2027-01-05, send the same text via the contact form                                       | Med      | 10  | O   |
| F122 | M21 | #214: re-verify the seven library items at the newest tags; file the READY ones                                                               | Low      | 12  | A   |
| F123 | M21 | #148: confirm the staged innoextract PR state; the upstream PR is the owner's call                                                            | Low      | 10  | O   |
| F124 | M21 | #299: verify-before-filing at the current buildflow; file                                                                                      | Low      | 12  | A   |
| F125 | M21 | #375: re-check the Starlight/MDX mis-slice on newer Astro; file if still present                                                              | Low      | 12  | A   |
| F126 | M22 | Annotate the 20:43 report's §g non-destructively (Q1 answered, Q2 moot, Q3 decided)                                                            | Low      | 5   | A   |
| F127 | M22 | `docs/status` index: owner ruling; if yes, create `README.md` with the live rows                                                              | Low      | 12  | O+A |
| F128 | M22 | Triage the 16 gopls `infertypeargs` infos in `api.go`; apply only if lint-neutral                                                              | Low      | 12  | A   |
| F129 | M22 | `TODO_LIST.md` Updated block: point at this plan                                                                                               | Low      | 5   | A   |
| F130 | M23 | #200: script the Orca/graphical-session checklist (steps + evidence template)                                                                 | Med      | 12  | A   |
| F131 | M23 | #200: responsive-matrix checklist (phone/iPad) + NVDA/VoiceOver scripts                                                                      | Med      | 12  | A   |
| F132 | M23 | #200: owner executes with devices; record verdicts; flip the two 🟡 FEATURES rows                                                             | Med      | 12  | H+A |
| F133 | M24 | Monthly triage (15 min): #154 #172 #216 #217 #323 #346 #347 — check each trigger                                                              | Med      | 12  | A   |
| F134 | M24 | Execute any fired trigger (a #46 report → #323 registration + registry tests; a device owner → #217)                                         | Med      | 12  | A   |
| F135 | M25 | #202: owner ruling on the file-size debt policy; record it                                                                                     | Low      | 5   | O   |
| F136 | M25 | #182: after the readback verdicts, make `sync` reconcile `Speeds`/`TrackMode` — or close                                                      | Low      | 12  | A   |
| F137 | M25 | #330: recurring buildflow rebuild job (systemd timer or flake check)                                                                          | Low      | 12  | A   |
| F138 | M25 | #344: cut `v0.9.0-rc.1` first if the owner wants the rc path exercised                                                                       | Low      | 10  | O   |
| F139 | M25 | #298: hand the ten-library review to the other services' TODO lists                                                                          | Low      | 10  | A   |
| F140 | M25 | #183: SystemNix port wiring go-ahead                                                                                                           | Low      | 5   | O   |
| F141 | M26 | #303/#304: draft the OIDC-elevated smoke steps (cosign bundle verify, `gh attestation verify`)                                                | Low      | 12  | A   |
| F142 | M26 | Prove on the v0.9.0 artifacts; land or record the blocker                                                                                     | Low      | 12  | A   |
| F143 | M27 | Issue #59: `grep -rn queryTracking` (expect zero non-test hits), comment the evidence, close                                                   | Low      | 8   | A   |
| F144 | M27 | Issues #45/#46: comment the trigger status; keep open                                                                                          | Low      | 5   | A   |
| F145 | M27 | Plan close-out: fill the verification log, mark DONE tasks, add errata                                                                         | Low      | 12  | A   |

145 micro tasks for 27 medium tasks; every medium task has at least two.

## Decisions (so the next session does not re-derive them)

- **Merge, don't port.** The PRs exist; a merge keeps `nntin-bot` as commit author, which is the credit the owner asked for. The 2027-01-01 "port now with attribution" decision is superseded. Merge commits only — a squash would erase the authorship the credit depends on.
- **Order is #63 then #64.** #64 is stacked on #63 with base `master`; merging #64 first would silently carry #63's commits without their own review line.
- **CI proof has two roads.** Preferred: the owner approves the fork workflows. Fallback: the full local battery in worktrees (M01) — the repo's standing rule is to prove locally what CI would prove.
- **Release as `0.9.0`.** FrameHub is a feature (multi-client streaming), so semver says minor; the gesture fix rides along.
- **No interim stream mitigation.** FrameHub removes the single-slot design the interim fix would have patched.
- **Pact FFI (cgo) is accepted** for contract reception (owner, 2027-01-01); it costs a `vendorHash` change, planned in M07.
- **Frame only what hardware verified.** M08 adds a simulator mode and an inventory; it does not convert the other `sendV2Set` callers until the wired session (#399) proves each one.
- **This file is the snapshot; `TODO_LIST.md` stays the living source.** Rows were corrected where stale (errata), not restructured.

## Verification log

| Gate                                            | Result |
| ----------------------------------------------- | ------ |
| F001–F015 CI proof on #63/#64                   | open   |
| F025 / F036 reviews written                     | open   |
| F037–F043 merged, authorship, CI parity         | open   |
| F044–F053 release v0.9.0                        | open   |
| Everything after M05                            | open   |
