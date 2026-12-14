# Status: BuildFlow findings gate closed (baseline adopted), docs wave landed, gates green

**Scope — what this report VERIFIED:** full `buildflow` run exit 0 with `findings gate green … suppressed=38` (`/tmp/buildflow-final.log`, run 04:32–04:37 CET); `docs-gates run .` 10/10 PASS run twice (before and after the report §h append); root Ginkgo suite `TestMainSuite` (271 specs) green under `-race` after the last Go edit; `go vet ./...` clean; bare `erraudit lint ./...` reports ZERO Go findings (the `legacy_as` class is gone); `buildflow config lint` clean; baseline holds 4 rule_accepts + 1 pinned finding, survived a `dprint fmt` reformat (`buildflow baseline list`); targeted steps re-run individually (`erraudit`, `file-size-check`, `go-structure-linter`, `binary-check` — all 0 error findings). **NOT verified:** the website battery (build/audit/tsc/e2e — green earlier in this session-span per the 00-28 report, not re-run after docs-only edits); hardware tests (no PIXY attached, `-tags=integration` compiles via vet only); CI (nothing pushed — master's devicetables red is still live until the push lands); the `vulture` 3 findings and `oxlint` 2297 warnings the buildflow summary prints (pre-existing, non-error, not drilled); baseline finding-ID stability across file edits (accepted risk, see §c). Pin: **`df7d52d`** (2026-12-13 04:44, pma sweep of the docs wave; tree clean).

**Session span covered:** the continuation that started mid-findings-cleanup after the interrupted session (unverified `errors.AsType` edits, unapplied sentinel widening, undrilled findings tools) through the green full buildflow run and the docs wave. The earlier half of the session-span (workflow restructure, hermetic fonts, docs ritual, 26 archives) is in the 00-28 report; §d here keeps its one honest disaster visible.

## a) Fully done

- **erraudit `legacy_as` → 0.** Three `errors.As(&exitErr)` sites migrated to `errors.AsType[*exec.ExitError]` (`commander_spec_test.go` ×2, `daemon_lifecycle_spec_test.go:506`). The migration the interrupted session left behind did not compile (`declared and not used: exitErr` — the old `var` + `&exitErr` form used the binding, the new one did not); fixed by STRENGTHENING the assertions (`Expect(exitErr.ExitCode()).To(Equal(1))` — `false` exits 1, so the exit-code passthrough is now pinned, not just the type). Fourth finding applied: `uevent_spec_test.go:48` sentinel widened to the `error` interface (matches the AGENTS.md sentinel convention). Verified: build, vet, full root suite under `-race`, bare erraudit.
- **file-size-check (34 errors) dispositioned.** Not binaries — the fleet 350-line Go-file norm flagging the whole codebase (358–1554 lines: command router 921, protocol simulator 1554, HID/evidence specs). Disposition: `buildflow baseline add file-size-check:go-file-too-large` (rule_accept) + the `baseline:` key wired in `.buildflow.yml` with the full rationale (the norm postdates the codebase; splitting is tracked debt, not gate noise). Verified 34 → 0 by toggle test (key out: 34, key in: 0). The underlying refactor-vs-threshold decision stays with Lars — TODO_LIST row 202 updated with the interim-policy note (single atomic edit, no sed).
- **go-structure-linter (3 errors) dispositioned.** The three error/critical rules are exactly the documented flat single-binary root layout: `cmd-directory`, `root-main-go`, `root-package-files` (the flagged file is `ratelimit.go` — a legitimate committed `package main` file that was MISSING from the AGENTS.md architecture table; row added). Baseline rule_accepts for all three (every new root package-main file would otherwise re-fail the gate by design). Real fixes on the side: `*.ttf binary` in `.gitattributes` (the committed OG font — diff/merge corruption guard). The remaining info-level findings recorded as heuristic misfires, not fixed on purpose: README "Quick Start" IS the installation section (renaming the sales-page heading for a linter is reader-hostile), and the 4 `testdata-directory` infos flag Go test SOURCES — moving them into `testdata/` would take them out of compilation.
- **The "+1 tool" identified.** `binary-check` rule `BC001` (error) on `website/public/demo.mp4` (1.49 MB, NUL-byte detected, git-tracked). Path excludes in `.buildflow.yml` cannot reach this step — it scans git-tracked state, not the file tree — so the single finding is PINNED in the baseline (`binary-check:BC001:39c1d060035b8909`) while any NEW tracked binary still fails the gate. Verified total 34+3+1 = suppressed 38 in the gate line — exact match, no residue.
- **Full buildflow run green.** Exit 0 (5m21s), `findings gate green: all remaining findings accepted via baseline suppressed=38`; remaining ⚠ lines are non-error/previously-dispositioned (oxlint 2297 warnings, pnpm-audit 3 accepted-moderate, vulnix 21, vulture 3).
- **Docs wave.** CHANGELOG `[Unreleased]`: 4 Fixed (devicetables marker-message test drift + `go:generate` `-ids` arithmetic, integration-tag compile break, AsType/sentinel modernization) + 3 Changed (workflow split per fleet CUE policy, hermetic website fonts, BuildFlow adoption config). AGENTS.md: `ratelimit.go` architecture row + 4 Gotchas bullets (hermetic fonts incl. the `unicodeRange`-must-be-an-array trap; css-what@8.1.0 breaks the astro build + accepted audit risk; BuildFlow baseline mechanics incl. fail-open warning; pma watched-repo sed-race lesson). `dprint fmt` clean; `buildflow config lint` clean.
- **Closing report extended and gates re-verified.** §h (continuation) appended to `docs/status/2026-12-13_00-28_*.md`; `docs-gates run .` all 10 gates PASS after every docs edit (run three times total this continuation).
- **Final sweep.** Root suite + vet green on the final tree; pma daemon swept everything (tree clean at `df7d52d`); 33 commits ahead, NOT pushed (never push without the owner's word).

## b) Partially done

- **Delivery of the whole fix stack (33 commits ahead, pusher stalled).** Everything is committed and locally verified, but master's CI red (devicetables marker specs, run 49013576184) stays red until the push lands, and the CI read-back (#279) cannot start. The pma pusher has been stalled across the whole session-span; this is now the single delivery bottleneck for everything else.
- **TODO_LIST row 202 (file-size debt).** Interim policy (baseline accept) in place and documented; the actual decision — refactor slices vs threshold policy vs permanent accept — is open with Lars by design. Not "done" until that ruling lands.
- **css-what / pnpm-audit acceptance.** The 3 moderate advisories are accepted with recorded rationale (AGENTS.md bullet, closing report §h + §g3); owner confirmation pending. `pnpm audit` is therefore 3-moderate, not 0 — deliberate.
- **Docs-health skill feedback.** Three session-span lessons belong in the docs-health SKILL (archive dir is `docs/status/archive/` — the skill's wording pushed a wrong first attempt; strict routes need the FULL row title; never multi-step sed a watched file — use the writer). The project-specific halves are recorded in AGENTS.md; the skill-general halves are NOT yet committed to the SKILLS repo (cross-repo, deliberately not done mid-session).

## c) Not started

- **v0.7.0 release runbook** (#277): gated on push + green master + hardware hotplug verification (#247). Untouched.
- **Hardware verification of the V2 query surfaces** (#166) and the optical privacy-trap matrix: untouched this continuation (no device attached).
- **CSRF ruling** (#210): untouched, owner decision.
- **Baseline finding-ID stability probe:** whether `binary-check:BC001:<hash>` survives a re-render of `demo.mp4` (the hash looks content-derived). If it changes, the finding resurfaces for review — arguably correct behavior, but nobody has verified which it is. One-line experiment, not run.
- **erraudit bare-run scope:** bare `erraudit lint ./...` scans `website/.astro/.prerender/**` (9 build-artifact findings; buildflow's exclude covers the gate but bare runs still END in `violations found`). A repo-level ignore or scope arg would make bare runs meaningful again. Not started (tool/arg question, not a repo defect).
- **docs-health SKILL improvements** (see §b): not started in the SKILLS repo.

## d) Totally fucked up (kept honest)

- **The pma-race TODO_LIST corruption (session-span, recovered).** Multi-step sed surgery on TODO_LIST raced the pma commit sweep and multiplied a 14-row block 209× (3135 lines, committed as `615e837`). Recovered from `git show <clean>:TODO_LIST.md` + one atomic block write; lesson now in AGENTS.md (watched-repo rule: writer tools / whole-file writes only; open-rows TODO_LIST is ~210–230 lines — longer means corruption). The corrupt commit remains in history — visible, unreverted, harmless.
- **The interrupted session handed over a RED tree.** It stopped after applying the AsType edits WITHOUT running build/vet/tests — the tree failed `go vet` (`declared and not used`) and nobody knew. This continuation's step 1 was supposed to be a verification pass and instead found a compile error. The standing rule (test after every change) was violated at the interruption point; the fix cost minutes, the risk was silent-red-overnight.
- **The "+1 tool" stayed unidentified for half a session.** The findings-gate message named 3 of 4 tools; the fourth was guessed at (`file-size` binaries, screenshots) and never drilled. One `--format finding` sweep over candidate steps identified it (`binary-check`) in minutes. Guessing instead of enumerating wasted a session boundary.
- **`buildflow baseline add` prints a stale note** ("no baseline is configured … the findings gate does not consult this file yet") even when the `baseline:` key IS wired — the note contradicted the verified behavior (34→0 toggle). Minor tool bug, worked around by verification; worth an upstream report (see §f).

## e) What we should improve

- **Verify immediately after every edit — no exceptions at interruption boundaries.** The red-tree handoff (§d) is entirely this. A session that cannot verify must SAY the tree is unverified and in what state.
- **Enumerate before guessing.** `buildflow -s <step> --format finding` over the candidate list is minutes-cheap and turns "+1 unnamed tool" into a named finding with a rule ID. The drill-first order should be: list → drill → THEN decide fix vs baseline vs record.
- **Disposition taxonomy for fleet-default findings.** This session converged on it and it worked: (1) real defect → fix now; (2) deliberate documented deviation → baseline rule_accept + rationale in config + debt row; (3) heuristic misfire → record, leave info-level; (4) tool quirk → verify around it, report upstream. Write it down where the next session finds it (done: `.buildflow.yml` comments + AGENTS.md; could be one notch more generic for the fleet).
- **Cross-repo lessons need a same-session home.** The docs-health skill feedback (§b) sat in report prose because the SKILLS repo edit was ruled out of scope mid-session. Decide: either skill-repo edits are in scope for fleet-tool sessions, or a standing TODO row owns them — right now they live nowhere actionable.
- **Baseline hygiene is a new maintenance surface.** The gate is fail-open (corrupt baseline suppresses NOTHING — good), but nothing lints `.buildflow-baseline.json` staleness (rule removed upstream, finding hash drift). A periodic `buildflow baseline list` + step re-run belongs in the docs-gates cadence or the fleet review routine.

## f) Next (ranked; items 1–10 are actions, 11+ are the ranked older stack — brainstorm, ROADMAP fuel)

1. ~~**Push the 33 commits and read back CI** (#279): master's devicetables red must flip green; then check go-test, nix, website, release-validate, actionlint jobs. Owner says when.~~ done at `480a480`
2. **Ruling on the 350-line debt** (#202): refactor slices vs raised `max_file_size` vs keep the permanent rule_accept. Baseline stays until Lars decides.
3. **Confirm the css-what accepted risk** (g3): keep 3 moderate build-only advisories + green build, or reinstate the override and accept the broken satteri build until css-select moves.
4. ~~**v0.7.0 tag** (#277) after 1 lands: pre-tag gates per RELEASING.md; still wants #247 hardware hotplug verification first.~~ done — tag `v0.7.0` cut at `c7a5bae` and the release published on 2026-12-14 on the owner's order, before the #247 hardware pass (that row stays open)
5. **File the buildflow upstream nits found this session** (verify-before-filing gate applies): `baseline add` stale "not configured" note despite a wired key; bare `erraudit` scanning `website/.astro` build artifacts with no repo-level ignore.
6. **Probe the baseline finding-ID stability** (§c): re-render `demo.mp4` (or touch the file) → does `binary-check:BC001:<hash>` change? Pin the answer in AGENTS.md.
7. **Commit the docs-health skill feedback** to the SKILLS repo (archive-dir wording, full-title routes, sed-race rule) — three small SKILL.md edits, one commit.
8. **Hardware session** (#166, #247): V2 query surfaces on the wired firmware + hotplug plug/unplug verification; unblocks the tag (#277) and the `sync` reconcile question (#182's blocker).
9. **Add baseline staleness to a review cadence** (§e): `buildflow baseline list` + one targeted step re-run per docs-gates cycle, or a flake check — pick the cheapest honest form.
10. **`oxlint` warning backlog on the website** (2297 warnings, non-gating): mostly `sort-keys`/`capitalized-comments` in `astro.config.mjs` per the live diagnostics; a one-shot config-or-fix pass would shrink the noise the buildflow summary prints.
11. Dependabot PR order for the website deps (owner call, pending from the earlier session-span).
12. SystemNix wrapper switch for the port wiring (#183, deploy-pending, float-vs-pin is Lars Q2).
13. CSRF decision (#210) — still the highest-severity open security question (19 unauthenticated POSTs, loopback-only today).
14. Website screenshots refresh against a live daemon (#129, current shots show offline state).
15. `IsRetryable` for the `acceptUnixLoop` retry logging (#350, LOW).
16. Upstream library feedback items after re-verification (#214, seven items).
17. golangci-lint pin watch: next Go patch release that bumps stdlib export data needs the pin bumped the same day (AGENTS.md bullet; CI adopts patches silently since `check-latest: true`).
18. `pnpm audit` re-check when css-select ships css-what ^8.1.0 (close the accepted-risk window).
19. Keep an eye on `MinimumReleaseAgeExclude` growth (pnpm auto-adds entries; dprint owns the file's formatting).
20. Multi-device registry: next product ID lands as ONE PR from a fresh branch (stacked-PR gotcha stands).
21. `TestResolveProductID` maintainability ceiling: keep new PIDs out of named cases (registry-driven test owns them).
22. Consider `buildflow diff` in the pre-push routine (findings introduced by the 33 commits vs baseline) — cheap extra assurance before the tag.
23. ROADMAP sweep: the won't-do rows (kardianos, templ-components, CSRF-by-default…) deserve a re-read once #210 rules — half of them cite it.
24. Fleet census rerun trigger: this repo adopted BuildFlow baselines this session — if other repos hit the same 42-error findings-gate trip, the disposition taxonomy (§e) is the fleet answer; share it.
25. ~~CHANGELOG `[Unreleased]` is getting release-shaped: when the tag cuts, the section header moves — no drift between it and RELEASING.md's pre-tag gates.~~ done at `815eaf4`
26. `vulture` 3 findings (buildflow ⚠ line): never drilled, presumably Python-side (tools/) — 10-minute triage whenever someone is in there anyway.
27. Website `minimumReleaseAge` policy: 24h default means fresh releases land a day late; fine today, revisit only if a security release ever needs same-day adoption.
28. The 00-28 report's live status: it and this report overlap deliberately (continuation pattern); when the push lands, both get annotated DONE in one docs-health pass, not two.

*(28 items — the ranked stack below #10 is the existing TODO_LIST/ROADMAP state restated for one-stop reading; every row cite in 1–9 is already in TODO_LIST. No new TODO_LIST rows were minted this report: items 1–9 either cite existing rows (#279, #202, #277, #247, #210) or are this session's genuinely new observations (5–7, 9) which stay report-local until the owner picks them up.)*

## g) QUESTIONS (cannot figure out myself)

1. **Push:** 33 commits ahead (every fix incl. the master-CI devicetables red fix, the workflow restructure, the fonts, the baseline). Push now (pma kick or manual), or wait for the daemon to unstall itself? Everything CI-shaped is blocked on this one yes.
2. **The 350-line ruling (row 202):** refactor slices toward the fleet norm, raise `max_file_size` in `.buildflow.yml`, or keep the permanent rule_accept? The baseline made runs green either way — this is now purely a code-health policy call, and I will not move 34 cohesive modules without it.
3. **css-what:** confirm the accepted-risk record (3 moderate advisories, build-time-only, nothing served), or reinstate the override and carry the broken astro build until upstream ships css-what ^8.1.0?
