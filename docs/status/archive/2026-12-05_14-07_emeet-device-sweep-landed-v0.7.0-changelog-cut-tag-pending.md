# Status report: EMEET device sweep landed, v0.7.0 changelog cut, tag NOT cut
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Written:** 2026-12-05 14:07 CET
**Session span:** 2026-12-04 ~12:00 CET to 2026-12-05 14:07 CET
**Branch/HEAD:** `origin/master` = `6709632 docs: cut v0.7.0 changelog`, CI green (Go tests, Nix, Release `validate`)
**Mode:** WAITING FOR INSTRUCTIONS. Nothing below under "not started" is in flight.

## 0. One-paragraph summary

Issue #26 (Piko Dual) shipped as PR #28 and is merged. Fourteen further EMEET webcams are recognized on master, one commit each, all CI-green. A registry drift test now pins the udev rules, the flake assertion and both device tables to the registry. Three devices are deliberately not registered (Piko, Piko+, C960 Ultra) and are tracked as issues #45 and #46. The changelog is cut as `[0.7.0] - 2026-12-04` and every pre-tag gate passed; the annotated tag `v0.7.0` is **not** cut because the previous instruction was to wait.

## a) Fully done

| Item | Evidence |
| --- | --- |
| Piko Dual (`328f:0101`) support, experimental | PR #28 squash-merged as `48b1ebb`; issue #26 auto-closed, reporter @eagleusb asked for `status`/`battery` output; `nextd done` recorded |
| Registry single-source + drift test | PR #29 merged as `7ae161c` (`pixy.ProductIDs`, `TestDeviceRegistry_*`; CodeRabbit's substring finding fixed by whole-name match `8e614f8`) |
| linux-hardware.org PID sweep, mechanically parsed | 45 PIDs, 36 names, 8 non-webcams excluded; results in `~/.cache/emeet-pixyd/agent/research/emeet-pids.md` |
| Official-binary research (device classes) | `~/.cache/emeet-pixyd/agent/research/studio-device-classes.md`: app `DeviceType` = USB PID except `0x1760` -> `0x00EF`; HID support decided by interface/usage page, not a PID table; motorized-vs-fixed split NOT confirmed |
| New fixed-lens models landed on master | C960 4K `37b1a0b`, C960 AF `715156a`, C950 4K `555bcc5`, C965 `2f2f87a`, C970L `a1af725`, S800 `e677d90`, S600 `f0b424e`, Nova `cd7b997`, Nova 4K `1e08e66`, C60E 4K `42d124a`, C980 Pro `fcb6289` |
| Extra enumerations for existing models | C950 `25319b3` (`002c`, `00ba`), C960 `d23afc2` (`006d`, `008b`, `00e2`, `0121`), C960 2K `722737a` (`00a3`) |
| Registry-driven test | `TestResolveProductID_FixedUVCRegistry` iterates `fixedUVCProfiles` directly (landed inside `d23afc2`) |
| Docs sweep | `b7800d5`: FEATURES.md, AGENTS.md (multi-device bullet + new Gotchas bullet), DOMAIN_LANGUAGE.md (+`Enumeration` term), TODO_LIST.md (#216, #217) |
| Tracking issues | #45 Piko `00c8` / Piko+ `00c7`, #46 C960 Ultra `00f1`, both with provenance banner and evidence grading |
| Changelog cut | `6709632 docs: cut v0.7.0 changelog`, empty `[Unreleased]` placeholder behind |
| Pre-tag gates | `goreleaser check` ok; `goreleaser release --snapshot --clean --skip=publish --skip=sign` ok (20 s); CI green at `6709632` |
| Cleanup | All worktrees under `~/.cache/emeet-pixyd/worktrees/` removed; all landed branches deleted locally and on origin; `/tmp/emeet.text.dis` and `/tmp/emeet.exe` trashed |

Final PR ledger: merged = #28, #29. Closed-after-landing = #31, #32 (these two were squash-merged by GitHub before the switch), #33, #34, #35, #36, #37, #38, #39, #40, #41, #42, #43, #44, #47. Open and untouched: #23, #30 (dependabot).

## b) Partially done

- **Release v0.7.0**: everything up to the tag is done; tag, tag push, release-run watch, `gh release view`, tarball `--version` smoke and cosign verify are not.
- **Device classification evidence**: 11 new models are registered, but four (Nova, Nova 4K, C60E 4K, C980 Pro) are classified as fixed-lens by product line only. The caveat is in the changelog, FEATURES.md and the glossary; the README and `supported-devices.mdx` rows still say "fixed UVC camera" flatly.
- **PIXY-family candidates**: Piko, Piko+, C960 Ultra researched and filed, not registered.
- **Research artifacts**: both research notes live outside the repo in `~/.cache/emeet-pixyd/agent/research/`; TODO #216 cites them descriptively, so the evidence is not in version control.
- **Agent-driven workflow**: agents did the bulk (about 45 runs); the last four products, the C60E landing repair and the Nova rebuild were done by me with `addmodel.py`, against the "manager, not worker" rule, because Z.ai was out of budget.

## c) Not started

- Tag `v0.7.0` and the post-tag verification from `RELEASING.md` section 4.
- Release notes review: the GitHub Release is commit-derived, so it will show fourteen near-identical "recognize" commits.
- ROADMAP.md refresh (PIXY Wireless, Piko findings, motorized-vs-fixed open question).
- Staleness check of the other files that enumerate devices: `website/src/data/features.ts`, `docs/hid-protocol.md`, `docs/emeet-studio-official-app-comparison.md` section 2.2, `CONTRIBUTING.md`, `PRODUCT.md`, website `troubleshooting.mdx` and `changelog.mdx`. The drift test only pins README.md and `supported-devices.mdx`.
- Dependabot PRs #23 and #30.

## d) What went wrong

1. **PR #28 sat green and unwatched for about two hours** before it was merged.
2. **Stacked PRs on squash-merged bases conflicted every time.** Squash merges break ancestry, so after each merge the next PR was `DIRTY` in CHANGELOG and both device tables. I spent roughly 1.5 hours on sync merges (`sync.sh`) before switching to local squash-lands. Result: thirteen PRs (#33 to #44, #47) show **Closed**, not Merged, each with a "Landed on master as `<sha>` (squash)" comment. The history is linear and master CI is green, but the PR ledger is not what a reviewer expects.
3. **Three master commit subjects are inaccurate.** `25319b3`, `d23afc2` and `722737a` are titled "feat: recognize the EMEET C950 webcam", "…EMEET C960 webcam", "…EMEET C960 2K webcam" while the change adds enumerations to already-registered models. The PR titles were correct; the commit messages came from the draft generator. Already pushed; fixing means rewriting master.
4. **A refactor is hidden inside a feature commit.** `d23afc2` bundles the `TestResolveProductID_FixedUVCRegistry` test restructuring with the C960 enumerations.
5. **The Nova worktree was created before the S600 commit landed**, so three agents worked on a stale base; I rebuilt their edits by hand.
6. **My conflict resolver corrupted `model_test.go` twice** (duplicated struct fields, then a duplicated ID slice and a missing case terminator). Both were caught by tests before the push. In the same step `gofumpt -w *.go` reformatted the generated `templates_templ.go`; restored from master before the push.
7. **Z.ai budget ran out twice** (reset 2026-12-04 23:42, then 2026-12-05 04:51). Each time several agents died mid-task and I continued by hand.
8. **One `git restore` attempt was blocked by the hook** (it would have discarded agent edits). Correct block; I should have stashed.
9. **A changelog line was inserted twice** for C960 AF by my helper; fixed by a follow-up commit that squashed away.
10. **Several prompt facts were wrong**: column widths (26/67/125 versus the file's padded cells), an anchor row that had moved, a `goconst` rule that only fired at commit time (S600). Agents self-corrected each time; the prompts should have been generated from the files.
11. **The main checkout has uncommitted changes I did not make** (`go.mod`, `go.sum`, `internal/pixy/model_test.go`, earlier `handlers.go`, `http.go`, `middleware.go`). Another session is working there (library-adoption plan commits landed on master during my run). I did not touch them and avoided the main checkout for all my work.

## e) What to improve

- **Landing procedure**: one product per fresh branch off master, land, then the next. Stacking only works with merge commits or rebase-and-force-push, neither of which this repo uses. This is now written into AGENTS.md Gotchas.
- **Keep PRs merged, not closed**: either wait for CI on each retargeted PR (~14 min each) or allow `gh pr merge --squash` after a sync. Pick one and write it down.
- **Commit messages from the product spec**, not from a shared template, so enumerations, new models and PIXY-family devices get distinct subjects.
- **Changelog insertion at the bottom of the `Added` list** to avoid the adjacency conflict entirely.
- **Doc table wording for unverified classifications**: rows should say "Recognized (classification unverified)" for the four product-line models.
- **Move both research notes into `docs/research/`** so TODO #216 links real files.
- **Widen the drift test** to the other device-listing files, or stop listing devices there.
- **Prompts**: derive anchors, widths and lint constraints from the tree at dispatch time; include the goconst rule up front.
- **Agent budget**: check the Z.ai quota before a fan-out; have the script fallback ready (`addmodel.py` worked and is deterministic).
- **Read CodeRabbit before the first merge of the day**, it found a real weakness in #29.

## f) Next items

1. Cut the annotated tag `v0.7.0` at `6709632` (after your go-ahead).
2. Watch the release run; verify the Release has 2 tarballs, `checksums.txt`, `.bundle.json`, provenance.
3. Smoke: download the amd64 tarball, `sha256sum -c`, `./emeet-pixyd --version` prints `v0.7.0`.
4. `cosign verify-blob` on `checksums.txt` with the bundle.
5. Decide whether to rewrite the three inaccurate commit subjects (needs a master rewrite; default: leave, note in the release notes).
6. Edit the GitHub Release notes to group the fourteen device commits into one "Recognized webcams" bullet.
7. Soften README and `supported-devices.mdx` rows for Nova, Nova 4K, C60E 4K, C980 Pro.
8. Sort the PIDs inside the C960 row (`003f`, `2013`, `006d`... is not ascending).
9. Move `emeet-pids.md` and `studio-device-classes.md` into `docs/research/` and link them from TODO #216.
10. ~~Check and update `website/src/data/features.ts` for the new models.~~ **Superseded — superseded by TODO #242 (registry-generated tables + drift test, done 2026-12-09).**
11. Check `docs/hid-protocol.md` and `docs/emeet-studio-official-app-comparison.md` section 2.2 against the registry.
12. Check website `troubleshooting.mdx`, `changelog.mdx`, `CONTRIBUTING.md`, `PRODUCT.md` for stale device lists.
13. Extend `TestDeviceRegistry_DocsListEveryModel` to whichever of those files keep a device list.
14. ROADMAP.md: PIXY Wireless, Piko family, motorized-vs-fixed question, Nova 4K Dual / C63E 4K Dual (app PIDs `0x00FD`, `0x00E1`, no linux-hardware page).
15. TODO #216: decode the Qt resource QML (`PtzDeviceOptVM`, `isPixy`) or follow the `0x1760` switch at `/tmp` disassembly lines 1490215 and 1323069 (the disassembly is trashed; regenerate with `objdump -d -M intel -j .text` from the specimen).
16. TODO #217 / issue #45: Piko and Piko+ registration once a device owner reports output.
17. Issue #46: C960 Ultra classification. **→ routed to TODO_LIST, the "Recognize the C960 Ultra (`00f1`) once a device owner reports its output" row**
18. Check on @eagleusb's `status`/`battery` output for Piko Dual (#206) and drop "Experimental" when confirmed.
19. `0034` C970L and `0x2015`/`0x1912` enumerations: confirm against a second source (linux-hardware only).
20. Non-webcam EMEET PIDs (`004c`, `007b`, `008f`, `1800`, `1930`, `2001`, `2005`): make `UnsupportedDeviceHint` name them (speaker, adapter) instead of "unknown EMEET device".
21. `008f` Adapter A300 is a class-03 HID device: confirm the daemon never probes it as a camera.
22. Dependabot #23 and #30: review and merge.
23. Generate `modules/nixos.nix` udev alternation from the registry instead of pinning it by a test.
24. Same for the `flake.nix` vmTest assertion string.
25. `uevent_fuzz_test.go` model allowlist is still hand-maintained: derive it from the registry. **→ routed to TODO_LIST, the "Derive the uevent fuzz seeds' model allowlist from the pixy registry" row**
26. Fold `probe_video_test.go` / `probe_hidraw_test.go` per-model tests into a registry-driven loop like `TestResolveProductID_FixedUVCRegistry`. **→ routed to TODO_LIST, the "Fold probe_video/probe_hidraw per-model tests into a registry-driven loop" row**
27. ~~Split `TestResolveProductID` further if it grows (maintainability index 19 at the limit before the refactor).~~ **NOT-DO — standing AGENTS.md policy: new fixed-UVC IDs use the registry-driven TestResolveProductID_FixedUVCRegistry, never named cases.**
28. Add `Model...` constants for the remaining repeated model strings (Nova, Nova 4K, C960 4K, C960 AF, S600 enumerations use literals twice each).
29. Make `addmodel.py` a repo tool (`tools/addmodel/`) with the spec format documented, instead of a scratch script.
30. Record the "PIXY-family device add" checklist as a second spec kind (udev, flake, vmTest, ADR) once Piko lands.
31. Fix `mkdrafts.py` so enumeration PRs get their own commit subject. **→ routed to TODO_LIST, the "Fix or repo-ify mkdrafts.py so enumeration PRs get distinct commit subjects" row**
32. ~~Write the landing rule (fresh branch per PR, no stacking) into `CONTRIBUTING.md`.~~ done (docs-health pass -:v:landing rule recorded in AGENTS.md (fresh branch per product PR, no stacking))
33. Add a CI job or test that fails when README/MDX tables are mis-padded.
34. `EMEET_PIXYD_EXTRA_PRODUCT_IDS` docs: mention it is only for PIXY-family variants.
35. Update `docs/DOMAIN_LANGUAGE.md` Anti-Language with "unknown EMEET device (for a registered model)".
36. Re-run `nix flake check` locally once the machine load is normal (it was 29 during the session).
37. Shared Go build cache was trimmed mid-lint twice (`cache entry not found: bad checksum`): check what trims `/mnt/buildcache/go-build`.
38. Pre-commit hook failed spuriously on that cache corruption about ten times: add a retry or a cache-health check to `scripts/pre-commit`.
39. Archive this report per docs-health (HARVEST mode) once items are triaged.
40. Record in AGENTS.md that `GOLANGCI_LINT_CACHE=$(mktemp -d)` gives trustworthy verdicts. **→ routed to TODO_LIST, the "Add the `GOLANGCI_LINT_CACHE=$(mktemp -d)` trustworthiness note to AGENTS.md" row**
41. Trash `~/.cache/emeet-pixyd/agent/drafts/` and the helper scripts once the release is out, or keep them as tools.
42. Check the vmTest still asserts the right alternation after `00c8`/`00c7` ever land.
43. Confirm `website/src/content/docs/getting-started/installation.mdx` still matches the udev rule list.
44. Ask a Piko Dual owner (via #26) whether `preset push` works, since slot count is assumed.
45. Review the other session's uncommitted `go.mod`/`go.sum`/`model_test.go` changes in the main checkout before anyone else commits there.
46. ~~Re-check `docs/status/` for the previous report (`2026-12-04_11-58_...`) and mark it superseded by this one.~~ **Superseded — superseded 2026-12-12: the 11-58 report carries a Live remainder banner and sits in docs/status/archive/.**
47. Close #45/#46 or convert to PRs once evidence arrives.
48. After the tag: confirm the update checker offers `v0.7.0` from a `v0.6.0` install.
49. Add the four product-line-classified models to the troubleshooting page with a "tell us if it has a motor" note.
50. Re-run the full benchmark suite on a quiet machine if the registry growth matters (it does not; skip unless asked).

## g) Questions I cannot answer myself

1. **Cut `v0.7.0` now?** All gates are green at `6709632`. I held back only because the last instruction was "wait".
2. **Are "Closed, landed as `<sha>`" PRs acceptable,** or should I restore a merged-looking ledger in future by waiting for CI on each PR (~14 min each)? Rewriting the thirteen already-closed PRs is not possible without a history rewrite.
3. **The main checkout has uncommitted changes I did not make** (`go.mod`, `go.sum`, `internal/pixy/model_test.go`, plus `handlers.go`, `http.go`, `middleware.go` earlier). Is that your other session, and should I keep off master until it lands? Related: for the four product-line models, keep "fixed UVC camera" in the README rows or soften to "classification unverified"?
