# Status 2026-12-04 11:58 — issue #26 Piko Dual (PR #28 green, NOT merged) + EMEET product fan-out (paused)
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Session:** 2026-12-04 05:29 → 11:58 CET. Manager session for "add issue #26 in a PR and merge it, then one PR per other EMEET product", driving `zai/glm-5.3-flash` and `zai/glm-5.4` subagents with targeted prompts.

## Scope line — what this report VERIFIED and what it did NOT

**Verified at report time (11:58 CET), each with the command it rests on:**

| Claim                                                                              | Command / artifact (all run 11:55–11:58 CET unless noted)                                                                                                                                                                                                                                                  |
| ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| master is clean at `196decb`, in sync with `origin/master`, nothing landed on it   | `git status -sb` → `## master...origin/master`, empty `git status --short`                                                                                                                                                                                                                                   |
| PR #28 is OPEN, `MERGEABLE`, `mergeStateStatus: CLEAN`, head `20382829`           | `gh pr view 28 --json state,mergeable,mergeStateStatus,headRefOid,commits,additions,deletions,changedFiles`                                                                                                                                                                                                |
| PR #28: 2 commits, 23 files, +147 / −42                                            | same `gh pr view` call                                                                                                                                                                                                                                                                                      |
| Every check on PR #28 head `2038282` is green                                      | `gh pr checks 28` → `test pass 11m3s`, `build pass 1m12s` (Nix), `build pass 26s` (website), `lint-workflows pass 11s`, `validate pass 28s`, CodeRabbit / GitGuardian / DontMergeMeYet pass                                                                                                                 |
| CI has been green on that head since 09:56:20 CET                                  | `gh run list --branch feat/piko-dual` → Go tests run created `08:45:13Z`, updated `08:56:20Z`, `success`; Nix `08:46:29Z`; Website `08:45:43Z`; Release `08:45:49Z`                                                                                                                                       |
| Local gates on the tree that became `5a68ecc`                                       | in the worktree (≈09:05 CET): `GOWORK=off go build ./... && GOWORK=off go vet ./...` exit 0; `GOWORK=off go test -race -count=1 ./...` → `ok` ×2 packages (16.996s / 1.102s); clean-cache `golangci-lint run` (v2.15.0) → `0 issues.`; `gofumpt -l` on changed Go files → empty                     |
| CodeRabbit's only 2 findings are on `5a68ecc` and are addressed by `2038282`       | `gh api repos/LarsArtmann/emeet-pixyd/pulls/28/comments` (2 rows, both `commit 5a68ecc7`) and `.../reviews` (1 `COMMENTED` on `5a68ecc7`); no review on `2038282`                                                                                                                                           |
| Worktree state                                                                      | `git worktree list`: `piko-dual` @ `2038282` (0 dirty, pushed), `c960-ultra` @ `2038282` (0 dirty, **not pushed**, no commits)                                                                                                                                                                              |
| Issue #26 is OPEN with 1 comment (Lars's "gonna run a AI Agent on this")           | `gh issue view 26 --json state,comments`                                                                                                                                                                                                                                                                    |
| nextd still holds my claim of `LarsArtmann/emeet-pixyd#26` (parked)                 | `nextd claim` at 05:29:25 CET (`date -d @1796358565`); `nextd query --repo LarsArtmann/emeet-pixyd` no longer lists #26                                                                                                                                                                                   |
| Subagent outcomes                                                                   | `agent_status`: `research-github-web` finished (67 tool calls, $0.04); `impl-piko-dual` finished; `research-linuxhw` **failed** (77 tool calls, $0.02); `research-studio-binary` **failed** (64 tool calls, $0.04)                                                                                          |
| Failure cause of the two research agents                                            | their reports: `retry error: too many requests: Usage limit reached for 5 hour. Your limit will reset at 2026-12-04 18:30:27` (timezone not stated by the provider)                                                                                                                                        |
| 47 linux-hardware.org device pages for vendor `328f` exist in the failed agent's scratch | `ls /tmp/devpages` → `002c` … `2015`, 47 files, 7.4–15.3 KB each                                                                                                                                                                                                                                     |
| `usb.ids` (linux-usb.org copy saved by that agent) has no `328f` entry              | `rg -c -i '328f' /tmp/usb_ids_lu` → no match (file header: "Maintained by Stephen J. Gowdy")                                                                                                                                                                                                                 |
| CI lint pin vs local lint                                                          | `.github/workflows/go-test.yml:51` → `version: v2.14.0`; host `golangci-lint version` → `v2.15.0 built with go1.27.4`                                                                                                                                                                                       |

**NOT verified here (and why):**

- **Piko Dual on real hardware.** Nobody in this session has the device. Every "it works" statement about `328f:0101` is classification from the official app's device matrix plus the reporter's `lsusb` line. Nothing more.
- **The tree of `2038282` locally.** That commit is docs-only (README, two MDX files, the glossary); I did not re-run `go test` on it. It rests on CI only.
- **The device-name column of the linux-hardware table below.** It comes from a heuristic regex I ran over the saved HTML (`rg -o '(HD Webcam|SmartCam|…)' | sort | uniq -c`), not from reading each page. Probe counts are the page's `Status (N)` figure, which matches the "N probes" convention of the existing registry comments but was not reconciled row by row.
- **5 of the GitHub-sourced PIDs from the `research-github-web` report.** I re-fetched 7 citations myself; `006d` (second source), `00e6`, `00eb`, `00b3`, `00f1` (second source) I did not open.
- **The EMEET STUDIO binary.** The `research-studio-binary` agent died before reporting; I only know it left a 152 MB disassembly in `/tmp`. No finding from it is in this report.
- **Stacked-PR squash-merge behaviour.** My merge plan for the remaining PRs assumes GitHub squash-merges a retargeted stacked branch correctly. Not tested in this repo.
- **The existing registry PIDs** (`003f`, `2013`, `007c`, `0073`, `002d`, `00ef`). Not re-verified; out of scope.
- **Anything unrelated to this session** (other open PRs, other TODO rows). Not looked at beyond the `gh pr list` output.

**Pinned commits:** master `196decb` (`git rev-parse --short HEAD`, 11:57 CET) · PR #28 head `2038282`.

---

## TL;DR

1. **PR #28 (Piko Dual, `328f:0101`) is implemented, reviewed, CI-green and NOT merged.** It has been mergeable since 09:56 CET. The first deliverable ("merge it") is open.
2. **Zero of the "other EMEET products" PRs exist.** One stacked worktree (`feat/c960-ultra`) was created and never used.
3. **Research: 1 of 3 agents delivered.** Two died on the z.ai 5-hour usage limit after 141 tool calls. I recovered 47 linux-hardware.org device pages from their `/tmp` scratch: EMEET has about **40 webcam PIDs across ~20 models**, 34 of them unregistered.
4. **My worst mistake:** I ended my turn waiting for subagent reports with a green PR in flight and no watcher on it. Two hours lost.
5. Fan-out is paused until you answer the 3 questions in (g).

---

## a) FULLY DONE

### A1 — Piko Dual support implemented and pushed (PR #28)

- **What:** `328f:0101` registered as a controllable PIXY-family device, model string `Piko Dual`.
- **Where:** https://github.com/LarsArtmann/emeet-pixyd/pull/28, branch `feat/piko-dual`, commits `5a68ecc` (feature, 09:08:38 CET) and `2038282` (wording fix, 09:45:07 CET).
- **Code:** `internal/pixy/model.go` (`ProductIDPikoDual`, `ModelPikoDual`, entry in `pixyFamilyProfiles`); `modules/nixos.nix` udev alternation `"00c0|0118|0101"` on both rules; `flake.nix` vmTest assertion follows.
- **Tests:** `internal/pixy/model_test.go` rows; `probe_video_test.go` `TestProbeVideo4linux_PikoDualFound` (asserts device path **and** model, no unsupported hint); `probe_hidraw_test.go` `TestProbeHidraw_PikoDualFound` + a `TestHasPixyProduct` row; `0101` seeds in `uevent_fuzz_test.go`.
- **Decision record:** `docs/adr/2026-12-04_piko-dual-pixy-family-classification.md` (Option B chosen: static PIXY classification; recognize-only and opt-in-only rejected with reasons).
- **Docs (11 files):** README (hero, "When NOT to use", device table, troubleshooting row), website `supported-devices.mdx` / `installation.mdx` / `quick-start.mdx` / `troubleshooting.mdx` / `architecture/hid-protocol.mdx`, `website/src/data/features.ts`, `docs/hid-protocol.md`, `docs/emeet-studio-official-app-comparison.md` §2.2, `CONTRIBUTING.md`, `AGENTS.md`, `FEATURES.md`, `docs/DOMAIN_LANGUAGE.md` (new `Piko Dual` term; `PIXY` and `PIXY Family` terms separated), `CHANGELOG.md` `[Unreleased]`.
- **Tracking:** `TODO_LIST.md` row **#206** (BLOCKED) — hardware verification checklist for the Piko Dual.
- **Wording after the fix:** every user-facing table says **Experimental**, never "Full".

### A2 — GitHub/web PID sweep delivered (`research-github-web`, flash, 67 tool calls)

Reported 11 candidate PIDs with quoted snippets; I re-fetched 7 of its citations myself (`gh api …/contents/<path>` with raw accept):

| PID    | Name (as reported)             | Re-fetched by me                                                                                                                   | Result                                                                                                           |
| ------ | ------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `00f1` | SmartCam C960 Ultra            | `pEcKe86/bert-DGD8008` `crashboot_20260817.txt`                                                                                    | ✔ `idProduct=00f1`, `uvcvideo: Found UVC 1.00 device EMEET SmartCam C960 Ultra (328f:00f1)`; the cam also exposes a hidraw node |
| `0093` | SmartCam C960 4K               | `andrew-hill/unflicker` `README.md:293`                                                                                            | ✔ `C960 4K (328f:0093)`                                                                                          |
| `00e2` | SmartCam C960                   | same line                                                                                                                          | ✔ `EMEET SmartCam C960 (328f:00e2)`                                                                              |
| `0121` | SmartCam C960                   | `MikanXR/MikanTrack` `resources/calibration/webcam_table.json:65-67`                                                                | ✔ `vendorId 328f / productId 0121 / "EMEET SmartCam C960"`                                                        |
| `00ad` | SmartCam S600                  | `o-santi/nixos` `hosts/kunagisa/facter.json:1525-1526`; `impuls42/cam2mcp` `docs/emeet-s600.md`                                     | ✔ name confirmed; cam2mcp **measured** the S600: no pan/tilt, no privacy control, standard UVC only → fixed-lens |
| `009b` | SmartCam S800                  | `asokolsky/asokolsky.github.io` `hardware/duo/lsusb.md:13`                                                                          | ✔ `ID 328f:009b EMEET EMEET SmartCam S800` (one person's dump; fixed-lens **not** evidenced)                      |
| `00c7` | EMEET Piko+                    | `MikalaiKryvusha/KrinikCam` `researches/30_camera_controls_inventory.md:11`                                                         | ✔ `VID=12943 PID=199 (0x328F:0x00C7)` on Android; one repo only                                                  |
| `00ef` | S600L (already registered)     | `rakhbari/emeet-control` README                                                                                                     | ✔ PID + HID interface 4, usage page `0x0083` (fill-light control, not PIXY-class)                                |

### A3 — Recovered the linux-hardware.org device list from the dead agent's scratch

`/tmp/devpages/` holds 47 saved pages. PID, page `Status (N)`, regex-extracted name:

**Webcams (40 PIDs):**

| PID    | Name (regex-extracted)     | N  | Registry today            | Cross-reference                     |
| ------ | -------------------------- | -- | ------------------------- | ----------------------------------- |
| `002c` | HD Webcam C950             | 3  | — (C950 is `0073`)         |                                     |
| `002d` | HD Webcam C970             | 3  | **registered**            |                                     |
| `0034` | Nova WiFi                  | 10 | —                        | unclear: WiFi webcam? read the page |
| `003c` | SmartCam C965              | 1  | —                        |                                     |
| `003f` | HD Webcam eMeet C960       | 32 | **registered**            | registry comment says 31 probes     |
| `006d` | HD Webcam eMeet C960       | 63 | —                        | GitHub ×2 (R2)                      |
| `0073` | HD Webcam eMeet C950       | 24 | **registered**            |                                     |
| `0078` | Nova                       | 2  | —                        |                                     |
| `007c` | SmartCam C960 2K           | 5  | **registered**            |                                     |
| `008b` | HD Webcam C960             | 1  | —                        |                                     |
| `0093` | SmartCam C960 4K           | 7  | —                        | ✔ unflicker (me)                    |
| `009b` | SmartCam S800              | 2  | —                        | ✔ lsusb dump (me)                   |
| `00a3` | SmartCam C960 2K           | 1  | —                        |                                     |
| `00a5` | SmartCam C60E 4K           | 2  | —                        |                                     |
| `00a7` | SmartCam C960 AF           | 1  | —                        |                                     |
| `00ad` | SmartCam S600              | 6  | —                        | ✔ facter.json + cam2mcp (me)        |
| `00af` | SmartCam Nova 4K           | 9  | —                        | R2: one repo mislabels it S600      |
| `00b3` | SmartCam C980 Pro 4K       | 1  | —                        |                                     |
| `00b4` | SmartCam C950 4K           | 4  | —                        |                                     |
| `00b6` | SmartCam C960 4K           | 5  | —                        |                                     |
| `00b7` | SmartCam C980Pro           | 1  | —                        |                                     |
| `00ba` | SmartCam C950              | 1  | —                        |                                     |
| `00c0` | EMEET PIXY                 | 2  | **registered**            |                                     |
| `00c8` | **EMEET Piko**             | 1  | —                        | R2 found nothing; new finding       |
| `00d2` | SmartCam S600              | 4  | —                        |                                     |
| `00e2` | SmartCam C960              | 1  | —                        | ✔ unflicker (me)                    |
| `00e5` | SmartCam C60E 4K           | 1  | —                        |                                     |
| `00e6` | SmartCam S600              | 4  | —                        | dotfiles webcam.nix (R2)            |
| `00eb` | SmartCam Nova 4K           | 2  | —                        | camera_server.py (R2)               |
| `00ec` | SmartCam C960 4K           | 1  | —                        |                                     |
| `00ed` | SmartCam C960 AF           | 1  | —                        | R2: "EMEET USB webcam"              |
| `00f3` | SmartCam C60E 4K           | 2  | —                        | R2: unnamed                         |
| `0121` | SmartCam C960              | 1  | —                        | ✔ MikanTrack (me)                   |
| `1912` | HD Webcam eMeet C980 Pro   | 5  | —                        |                                     |
| `2013` | HD Webcam eMeet C960       | 33 | **registered**            | registry comment says 33 probes     |
| `2015` | eMeet Nova                 | 20 | —                        |                                     |

**Not on linux-hardware.org (GitHub or issue reports only):** `00c7` Piko+, `00f1` C960 Ultra, `0101` Piko Dual (issue #26), `00ef` S600L (registered), `0118` PIXY 2K (registered).

**Non-webcams on the same vendor ID (out of scope for a webcam daemon):** `004c` OfficeCore M1A, `007b` Adapter A350, `008f` Adapter A300, `1800` M2, `1930` Audio Adapter A200, `2001` Luna, `2005` M0.

**No public PID found anywhere:** PIXY Dual (`pixy_dual` may be the `00c0` hardware itself), PIXY Wireless, Nova 4K Dual, C63E 4K Dual, S630.

**Tally:** 34 unregistered webcam PIDs. By model: **14 new webcam models** (Piko, Piko+, Nova, Nova WiFi?, Nova 4K, C965, C960 4K, C960 AF, C960 Ultra, C950 4K, C60E 4K, C980 Pro, S600, S800) plus **extra enumerations of 3 registered models** (C950 ×2, C960 ×4, C960 2K ×1).

### A4 — Session plumbing

- Claimed the queue item (`nextd claim`, 05:29:25 CET) — still parked, correct until #26 is resolved.
- Isolated worktrees under `~/.cache/emeet-pixyd/worktrees/` so the auto-commit daemon never touches feature work: `piko-dual`, `c960-ultra`.
- Scratch outside the repo: `~/.cache/emeet-pixyd/agent/mdtable.py` (re-pads a markdown table to the widths it has at a git ref; used to undo 60 lines of re-alignment noise), `~/.cache/emeet-pixyd/agent/drafts/pr-piko-dual.md` (PR body, passes `check-draft.go --kind body-pr --ai-drafted`: 0 FAIL, 0 WARN).
- devShell built (`nix develop -c true`, exit 0) — never used afterwards.

---

## b) PARTIALLY DONE

### B1 — Merge PR #28

- **Works now:** everything; CI green since 09:56:20 CET, `mergeStateStatus CLEAN`.
- **Open:** the merge itself (`gh pr merge 28 --squash`), the closing comment for @eagleusb, `nextd done LarsArtmann/emeet-pixyd#26`.
- **Blocker:** none technical. Your "WAIT FOR INSTRUCTIONS".
- **Effort:** S (5 minutes, plus the decision in question g2).

### B2 — "Find all other EMEET products"

- **Works now:** the product universe is on the table (A2 + A3): ~20 webcam models, 40 PIDs.
- **Open:** per-PID verification (the names are regex output), fixed-lens evidence for S800 / C965 / C980 Pro / Nova models, the `00af` label, the `0034` "Nova WiFi" nature, `00c8` Piko and `00c7` Piko+ as PIXY-family candidates, and the binary-side confirmation that died with the agent.
- **Blocker:** none for the linux-hardware part (pages are on disk); the binary part needs a re-run.
- **Effort:** M (1–2 h with a subagent; most of it is local parsing).

### B3 — Fan-out "one PR per product"

- **Works now:** the pattern is proven once (PR #28), the worktree for the first follower exists.
- **Open:** all of it. 0 of ~17 PRs.
- **Blocker:** z.ai usage limit (resets 18:30 per the provider) for subagent work, your answers to (g), and my recommendation in E4 (single-source the device tables first, or each of 17 PRs edits 11 files).
- **Effort:** L.

### B4 — Research agents `research-linuxhw` and `research-studio-binary`

- **Works now:** nothing reported. Scratch is recoverable: 47 device pages, a usb.ids copy, two devicehunt/pidcodes pages (both 404), a 152 MB disassembly `/tmp/emeet.text.dis`.
- **Open:** the actual analysis (probe counts reconciled, HID/video interface layout per device, binary PID↔class mapping and Piko protocol gating).
- **Blocker:** usage limit; sessions are kept and can be resumed or moved to another model with `agent_send`.
- **Effort:** S to resume, M to re-run from scratch.

---

## c) NOT STARTED

| Item                                                                                 | Why not                                                                                                    | Still wanted? |
| ------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------- | ------------- |
| Closing comment on issue #26 for @eagleusb                                           | depends on the merge                                                                                       | yes           |
| `nextd done LarsArtmann/emeet-pixyd#26`                                              | depends on the merge                                                                                       | yes           |
| Any product PR beyond Piko Dual (14 models + 3 enumeration PRs)                      | research incomplete, fan-out paused                                                                        | yes           |
| Stacked-PR merge cascade with tree-hash verification                                 | no second PR yet                                                                                           | yes           |
| AGENTS.md memory updates from this session (E9)                                      | not done while work was in flight                                                                          | yes           |
| HARVEST of section (f) into `TODO_LIST.md` / `ROADMAP.md`                             | per status-report skill, after the session                                                                 | yes           |
| Roadmap refresh ("PIXY Wireless awaiting PID" → research result of today)            | not touched                                                                                                | yes           |
| Live check of the deployed website after merge (`website.yml` deploys on master)     | not merged yet                                                                                             | yes           |
| Release cut (`v0.7.0`) so Piko Dual owners get a binary                               | your call (RELEASING.md)                                                                                   | question      |
| Registry ↔ udev anti-drift test, registry-derived fuzz allowlist (E5, E6)            | identified, not built                                                                                      | yes           |
| Cleanup: trash `/tmp/emeet.text.dis` (152 MB) and the other `/tmp` scratch; remove worktrees at the end | session still open                                                                                   | yes           |

---

## d) TOTALLY FUCKED UP

### D1 — PR #28 sat green and unmerged for 2 hours (my fault, process)

- **What:** the explicit first deliverable was "add it in a PR and merge it". CI went green at 09:56:20 CET. At 11:58 CET the PR is still open.
- **Root cause:** I pushed the fix commit, created the next worktree, then ended my turn to wait for the two outstanding subagent reports. Nothing watched CI. This repo has `allow_auto_merge: false` and no branch protection, so no mechanism merges without me.
- **Severity:** no user harm, nothing broken. Pure schedule loss on the item you asked for first.
- **Fix:** E1.

### D2 — Two of three research agents died on the provider's usage limit, output unreported

- **What:** `research-linuxhw` (77 tool calls) and `research-studio-binary` (64 tool calls) failed with `Usage limit reached for 5 hour … reset at 2026-12-04 18:30:27`. Four hours of agent runtime, zero reportable output.
- **Root cause:** I dispatched three flash agents plus one GLM-5.4 agent in parallel without checking the budget window, and the prompts did not tell them to write findings to a results file as they went.
- **Mitigation done:** I read their `/tmp` scratch and recovered the 47 device pages (A3). The binary analysis is lost except for the disassembly dump.
- **Severity:** medium. It is the reason the fan-out has no verified product list yet.
- **Fix:** E2.

### D3 — I pushed an overclaim and a bot caught it, not me

- **What:** commit `5a68ecc` labelled the Piko Dual "**Full**" / "**Full support**" in the README and website tables while the support is unverified on hardware. This directly contradicts the repo rule "the daemon never claims capability it does not have", which I had quoted to the implementer.
- **Root cause:** my review read the diff for correctness of code and wording in prose, not the bold labels in the two tables.
- **Mitigation:** CodeRabbit flagged both (08:20:38Z). Fixed in `2038282` ("**Experimental**"). Not merged in the wrong state. Cost one extra 11-minute CI cycle.
- **Fix:** E7 (review checklist for product PRs).

### D4 — The implementer re-aligned three tables by hand and broke a separator row

- **What:** the first output re-padded the whole glossary table (70 changed lines for a 3-row change), widened the README and website device tables to fit one long row, and left a misaligned `| ----- |` separator in both.
- **Root cause:** my prompt said "keep tables column-aligned" without saying "do not re-align existing rows", and my first review did not look at padding.
- **Mitigation:** fixed in `2038282` with `mdtable.py`; the glossary diff is now 5 lines, the tables are back at their original widths.
- **Fix:** E7.

### D5 — Weak test accepted in the first review

- **What:** `TestProbeVideo4linux_PikoDualFound` initially asserted only the device path (via the shared helper), not the model. I approved it in my first pass and tightened it only in the second.
- **Fix:** E7.

### D6 — Not mine, noticed while reading the repo

- Dependabot PR #23 (`go_modules` bump) has a red `Nix` build (2026-12-03). Untouched.
- The editor's lint pane shows a permanent `golangci_lint_ls … context loading failed … Timeout exceeded` error on `go.mod` all session. The real gates (CLI lint, CI) are green. Tooling noise, not a code problem.
- CI pins golangci-lint `v2.14.0`; this host runs `v2.15.0`. Local parity held for this change (both green), but the pin no longer "tracks the devShell version" as AGENTS.md states.
- TODO numbers and GitHub issue numbers share the `#N` notation (`#206` is a TODO row, `#26` is an issue). I had to write "GitHub issue #26" in `TODO_LIST.md` to stay unambiguous.

---

## Self-review (brutal, the 12 questions)

1. **What did you forget?**
   - To merge when CI went green (D1).
   - To load the `verify-external-claims` skill before putting externally sourced PIDs into code. I re-fetched citations by instinct, not by the procedure.
   - To check the budget before a 4-agent fan-out (D2).
   - `TODO_LIST.md` and `features.ts` were missing from the first implementer prompt; I added both afterwards.
   - To tell the implementer not to re-align tables (D4).
   - To check CodeRabbit's review **before** declaring the PR ready (D3).
   - No closing loop for the reporter yet.
2. **Something stupid we do anyway?**
   - One new USB ID is written into **eleven** documentation files and **three** code/config places. Two thirds of PR #28 is repetition. Adding 14 models this way is ~17 PRs × 11 files of copy-paste.
   - `uevent_fuzz_test.go` hardcodes the list of known models, so every new model silently needs a third edit or the fuzz seeds fail. It did in PR #28; the implementer patched the list without being told.
   - Research prompts had no "write results to a file as you go" instruction.
3. **What could you have done better?**
   - Merged at 09:56.
   - Given the GLM-5.4 implementer the "experimental" label up front, or reviewed labels.
   - Used flash for the implementation (it is a checklist task) and GLM-5.4 for review only. The GLM-5.4 agent needed about two hours (≈05:45 → 07:51) for 14 tool calls.
   - Done the linux-hardware sweep myself with two commands instead of a 77-call agent: the vendor page list plus 47 `fetch` calls was always the shape of it.
   - Thought less about stacked-PR merge mechanics before there was a second PR.
4. **What could you still improve?** E1–E14 below. The two structural ones: single-source the device list (E4), registry-derived fuzz allowlist and udev anti-drift test (E5/E6).
5. **Did you lie to me?** No. The one false statement this session produced ("Full support" for Piko Dual) was in a pushed commit, is corrected on the PR head, and never reached master or a user. Everything in this report is either backed by a command in the scope line or labelled unverified.
6. **How can we be less stupid?** Mechanically: tests that tie registry, udev rules, fuzz allowlist and docs together, so a new PID is one line plus generated prose. Procedurally: never end a turn with a green PR unmerged; budget-check before fan-out; results files for research agents.
7. **Ghost systems?** None created. Pre-existing: ADR `2026-09-28_nixos-extra-product-ids.md` (declarative `extraProductIds` NixOS option) is still "Proposed", while the env var it wraps is documented everywhere. Not from this session; listed for completeness.
8. **Scope creep trap?** Mild. I added an ADR, a TODO row, a glossary term and one `features.ts` string beyond "register the PID". All four carry the honesty requirement of the repo; none changes behaviour. The heavy planning on merge mechanics cost my time, not the repo's.
9. **Did we remove something useful?** No removals. The AGENTS.md "PIXY 2K" bullet was generalised to "PIXY-family product IDs"; its content is preserved.
10. **Split brains created or found?**
    - **Created (in PR #28, inherent to the current design):** the PIXY-family PID set now lives in `pixyFamilyProfiles`, twice in `modules/nixos.nix`, and as a string literal in the `flake.nix` vmTest. Nothing asserts they agree.
    - **Created:** the fuzz model allowlist in `uevent_fuzz_test.go` duplicates the registry.
    - **Found (pre-existing, enlarged):** the supported-device table exists in `README.md` and `supported-devices.mdx`, the PID list in prose in 9 more files.
    - **Found:** glossary "PIXY" (the hardware) vs "PIXY Family" (the protocol). The implementer merged them; fixed by separating the terms and adding "Piko Dual".
11. **Tests — how are we doing?** Green (race, CI). Better: the three anti-drift tests in E5/E6/E8-b; a hidraw-path test for a Piko Dual whose `HID_NAME` lacks "EMEET"/"Pixy"/"PIXY" (the real `HID_NAME` is unknown; `probeHidraw` requires one of those substrings, so a Piko Dual reporting a bare "Piko Dual" name would be video-online but not controllable).
12. **Inherited claims re-verified?** Partly. Re-verified against source: 7 of R2's 12 citations; "run all Go tooling inside nix develop" (build/vet/race-test/lint all ran on the host with go1.27.4 + golangci-lint v2.15.0, so that note is no longer a hard requirement for those four commands); the CI lint pin (read `go-test.yml:51`). Not re-verified: the 5 remaining R2 citations, the existing registry PIDs, the regex-extracted names in A3.

---

## e) WHAT WE SHOULD IMPROVE

| #    | What is suboptimal                                                                                   | Impact                                                                                                    | Suggested fix                                                                                                                                                                                      |
| ---- | ---------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| E1   | Green PRs wait for me to look                                                                        | 2 h lost today on the item asked for first                                                                 | Before ending any turn with a PR in flight: `gh pr checks <n> --watch` in a background shell, or dispatch a "merge when green" subagent whose report wakes the session                            |
| E2   | Research agents can die and take everything with them                                               | 4 h of agent runtime lost today                                                                            | Budget-check before fan-out; every research prompt ends with "append findings to `<results file>` after each source"; keep results under `~/.cache/emeet-pixyd/agent/`, not `/tmp`               |
| E3   | Strong model on checklist work                                                                       | ≈2 h for a 23-file change                                                                                  | Implementer = flash + a reference commit ("do what `5a68ecc` did, for X"); GLM-5.4 only for review                                                                                              |
| E4   | Supported-device list copied into 11 files                                                           | Every product PR is ~11 files; 17 PRs ≈ 190 file edits of copy-paste, each a drift chance                 | **Before the fan-out:** one prep PR that single-sources the list — generate the README table and the website matrix from `internal/pixy` (a `go:generate` writer, or a Starlight data file), or at minimum an anti-drift test (E8-b) |
| E5   | Registry and udev alternation are two hands                                                          | A PIXY-family PID added to one and not the other = "controllable" without `/dev/hidraw` permission        | Test: every `pixyFamilyProfiles` key appears in both `ATTRS{idProduct}` alternations in `modules/nixos.nix` (parse the file)                                                                    |
| E6   | Fuzz allowlist hardcoded                                                                             | Hidden third edit per model; found only when seeds fail                                                   | Derive the allowlist from `pixy.ModelFromProductID`-style lookup instead of listing `Model` constants                                                                                             |
| E7   | No review checklist for product PRs                                                                  | D3, D4, D5 today                                                                                          | Checklist: label = "Experimental" unless hardware-verified; table rows added, padding untouched (`mdtable.py <file> origin/master`); test asserts the model; glossary: product term vs family term; read CodeRabbit before pushing on |
| E8   | External PIDs enter code without a stated evidence bar                                               | Wrong PID = wrong device gets vendor bytes (PIXY-family) or a wrong hint (fixed)                           | (a) Load `verify-external-claims` before the fan-out. (b) Each registry comment states source + count, and "single source" where true. (c) Optional anti-drift test: every registered PID appears in the README/website tables |
| E9   | Session lessons not written to memory                                                                | Next session re-learns them                                                                               | AGENTS.md Gotchas: CodeRabbit reviews every PR (read it before merge); host toolchain now runs build/vet/test/lint directly; worktree + stacked-branch pattern under `~/.cache/emeet-pixyd/worktrees/`; pre-commit hook runs inside worktrees although `core.hooksPath` is unset (origin of that hook not verified) |
| E10  | Piko Dual owners have no binary to test                                                              | Reporter cannot verify #26 easily                                                                         | After merge: release per RELEASING.md (your call) or point @eagleusb at `nix run github:LarsArtmann/emeet-pixyd`                                                                             |
| E11  | Log wording says "found PIXY device" for a Piko                                                      | Confusing journal line                                                                                    | "found PIXY-family device" (one-line change, bundle with the next PIXY-family PR)                                                                                                                 |
| E12  | `probeHidraw` name gate is PIXY-specific                                                             | A Piko/Piko+ whose `HID_NAME` lacks "EMEET"/"Pixy"/"PIXY" is found on video only                         | Add the real `HID_NAME` capture to the #206 checklist; relax or extend `isPixyName` once known                                                                                                    |
| E13  | Scratch left in `/tmp`                                                                               | 152 MB disassembly, 0-byte `/tmp/emeet.exe`, ~2 MB pages                                                    | `trash` them when the fan-out is done; worktrees removed with `git worktree remove`                                                                                                               |
| E14  | `.crushrc` pins LSP toolchains "until the host ships go ≥ 1.27"                                     | The host now ships go1.27.4; the lint pane errors all session                                             | Verify, then remove the pin or fix the LSP (separate small change)                                                                                                                                |

---

## f) Up to 50 things to get done next (ranked; a large N is a brainstorm, not a commitment list)

<!-- check-rows:ledger -->
| #   | Task                                                                                                             | Impact   | Effort | Category      |
| --- | ---------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| ~~1~~   | ~~Merge PR #28 (`gh pr merge 28 --squash` with explicit subject/body)~~ done (docs-health pass -:v:squash-merged as 48b1ebb, issue #26 auto-closed) | ~~Critical~~ | ~~S~~ | ~~Feature~~ |
| ~~2~~   | ~~Answer (g); resume the fan-out on an allowed provider or after 18:30~~ done (docs-health pass -:v:fan-out completed: 11 fixed-lens models + 3 enumeration commits landed) | ~~Critical~~ | ~~S~~ | ~~Process~~ |
| 3   | Comment on #26 for @eagleusb: link the merge, say "experimental", ask for `emeet-pixyd device`, `sync`, and `/sys/class/hidraw/*/device/uevent` output | High | S | Documentation |
| 4   | `nextd done LarsArtmann/emeet-pixyd#26` after the merge                                                          | High     | S      | Process       |
| 5   | Parse the 47 saved pages properly (name, probes, video/HID interfaces) into a results file — local, no network   | High     | S      | Feature       |
| 6   | Load `verify-external-claims`; re-verify every PID to be registered with ≥2 sources or label it "single source"   | High     | S      | Quality       |
| 7   | Decide and, if yes, build E4 (single-source device tables) **before** the fan-out                                | High     | M      | Architecture  |
| 8   | Resume `research-studio-binary` on a non-limited model (PID↔class mapping, Piko protocol gating)                 | High     | S      | Feature       |
| 9   | Read the `0034` "Nova WiFi" page: webcam with WiFi, or a PIXY-Wireless relative?                                 | High     | S      | Feature       |
| 10  | Resolve `00af` (Nova 4K vs S600) by reading the saved page                                                      | Medium    | S      | Feature       |
| 11  | PR: Piko `00c8` as PIXY-family experimental (waits on 8)                                                        | High     | S      | Feature       |
| 12  | PR: Piko+ `00c7` as PIXY-family experimental (waits on 8)                                                       | High     | S      | Feature       |
| 13  | PR: recognize C960 Ultra `00f1` (worktree `feat/c960-ultra` exists) **→ routed to TODO_LIST, the "Recognize the C960 Ultra (`00f1`) once a device owner reports its output" row** | Medium    | S      | Feature       |
| 14  | PR: recognize C960 4K `0093` `00b6` `00ec`                                                                       | Medium    | S      | Feature       |
| 15  | PR: recognize C960 AF `00a7` `00ed`                                                                              | Medium    | S      | Feature       |
| 16  | PR: recognize C950 4K `00b4`                                                                                     | Medium    | S      | Feature       |
| 17  | PR: recognize C965 `003c`                                                                                        | Medium    | S      | Feature       |
| 18  | PR: recognize C60E 4K `00a5` `00e5` `00f3`                                                                       | Medium    | S      | Feature       |
| 19  | PR: recognize C980 Pro `00b7` `1912` (and `00b3` "C980 Pro 4K")                                                  | Medium    | S      | Feature       |
| 20  | PR: recognize S600 `00ad` `00d2` `00e6`                                                                          | Medium    | S      | Feature       |
| 21  | PR: recognize S800 `009b` (fixed-lens evidence first)                                                           | Medium    | S      | Feature       |
| 22  | PR: recognize Nova `0078` `2015`                                                                                 | Medium    | S      | Feature       |
| 23  | PR: recognize Nova 4K `00af` `00eb` (waits on 10)                                                                | Medium    | S      | Feature       |
| 24  | PR: recognize "Nova WiFi" `0034` (waits on 9)                                                                    | Medium    | S      | Feature       |
| 25  | PR: C960 gains `006d` `008b` `00e2` `0121`                                                                       | Medium    | S      | Feature       |
| 26  | PR: C950 gains `002c` `00ba`; C960 2K gains `00a3`                                                               | Medium    | S      | Feature       |
| 27  | Test: registry ↔ udev alternation anti-drift (E5)                                                                | High     | S      | Quality       |
| 28  | Refactor: fuzz allowlist derived from the registry (E6)                                                          | Medium    | S      | Quality       |
| ~~29~~  | ~~Review checklist for product PRs, written into the fan-out prompts (E7)~~ done (docs-health pass -:v:checklist durably recorded in AGENTS.md product-ID bullet) | ~~Medium~~ | ~~S~~ | ~~Process~~ |
| 30  | Merge cascade for the stack with tree-hash verification; clean up worktrees at the end                           | High     | S      | Process       |
| 31  | Handle PID-less products per your answer: PIXY Dual, PIXY Wireless, Nova 4K Dual, C63E 4K Dual                   | Medium    | S      | Documentation |
| 32  | ROADMAP: replace "PIXY Wireless — no USB product ID is publicly known yet" with today's findings; add Piko family | Low      | S      | Documentation |
| 33  | #206 checklist: add `HID_NAME` capture and the `isPixyName` gate (E12)                                            | Medium    | S      | Documentation |
| ~~34~~  | ~~AGENTS.md memory updates (E9)~~ done (docs-health pass -:v:AGENTS.md PIXY-family + multi-device classification bullets landed) | ~~High~~ | ~~S~~ | ~~Documentation~~ |
| 35  | HARVEST this section into `TODO_LIST.md` / `ROADMAP.md` (docs-health HARVEST)                                     | Medium    | S      | Documentation |
| 36  | Log wording "found PIXY-family device" (E11)                                                                      | Low      | S      | Cleanup       |
| 37  | Verify the live website (`supported-devices`) after the master deploy                                              | Medium    | S      | Documentation |
| 38  | Release `v0.7.0` after the PIXY-family PRs land (your call)                                                       | High     | M      | Feature       |
| 39  | CI lint pin `v2.14.0` vs host `v2.15.0`: align, and fix the AGENTS.md sentence about the devShell version        | Low      | S      | Cleanup       |
| 40  | Fix or dismiss the `golangci_lint_ls` pane error / `.crushrc` pins (E14)                                          | Low      | S      | Cleanup       |
| ~~41~~  | ~~Trash `/tmp/emeet.text.dis`, `/tmp/emeet.exe`, `/tmp/devpages` when done (E13)~~ done (docs-health pass -:v:/tmp/emeet.text.dis, /tmp/emeet.exe, /tmp/devpages all absent) | ~~Low~~ | ~~S~~ | ~~Cleanup~~ |
| ~~42~~  | ~~Dependabot PR #23 red `Nix` build (vendorHash?) — not from this session, flagging only~~ done (docs-health pass -:v:dependabot groups merged (6fafbcc); Nix CI run 49013576214 success) | ~~Low~~ | ~~M~~ | ~~Bug~~ |

---

## g) 3 questions I cannot answer myself

**g1 — Subagent provider while z.ai is capped.** The provider said the 5-hour limit resets at `2026-12-04 18:30:27`. The owner directive names `zai/glm-5.3-flash`. Should I (a) wait for the reset and stay on z.ai, or (b) run the fan-out now on another provider from the available list (e.g. `hyper/glm-5.3-flash`, `gemini/gemini-3.6-flash`)? I cannot see your cost or subscription constraints for (b). What I tried: `agent_status` for the exact error text; nothing else can tell me which fallback you accept.

**g2 — Issue #26 lifecycle and the reporter.** The PR body says `Fixes: #26`, so merging auto-closes an external contributor's issue while the support is unverified on hardware. Two things only you can decide: may I post a comment to @eagleusb in your name (terse: merged, experimental, please run `emeet-pixyd device` / `sync` and paste the output plus `/sys/class/hidraw/*/device/uevent`)? And should #26 close on merge (my default, tracking moves to TODO #206) or stay open as "Refs #26" until he confirms?

**g3 — Products with no public PID.** PIXY Dual, PIXY Wireless, Nova 4K Dual and C63E 4K Dual exist in the official app's device list but have no USB ID anywhere I looked (linux-hardware.org, GitHub code search, web). A PR cannot register them. Do you want GitHub issues created per product ("report your `lsusb` line"), a ROADMAP note only, or nothing? Creating issues is outward communication in your name, so I will not decide that alone.

---

_This file is a point-in-time snapshot. Per the status-report skill: do not rewrite it later; annotate inline or append. Section (f) is the input for `docs-health` HARVEST._
