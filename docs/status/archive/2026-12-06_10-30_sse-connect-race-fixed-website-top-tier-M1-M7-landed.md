# Status report: SSE connect race fixed, website top tier (M1-M7) landed
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Created:** 2026-12-06 10:30 CET
**Session:** "make this repo superb" (2026-12-06, ~07:30 to 10:30)
**HEAD at report time:** `a06ec72` (all session work is UNCOMMITTED in the working tree; the auto-commit daemon has not picked it up yet)

## Scope line: what this report verified and what it did not

VERIFIED in this session, by command output:

- `GOWORK=off go test -race -count=1 ./...` → `ok` for both packages, after the `handlers.go` change.
- `GOWORK=off go test -race -count=20 -run 'TestSSE|TestDatastar' .` → `ok` after the fix.
- `GOWORK=off golangci-lint run --timeout 3m ./...` → `0 issues`.
- `GOWORK=off go test -count=1 -run 'TestDeviceRegistry|Udev|Docs' .` → `ok` after the device-table edits.
- Website battery from `website/`: `pnpm audit` → "No known vulnerabilities found"; `pnpm install --frozen-lockfile` → "Already up to date"; `tsc -p . --noEmit` → no output; `pnpm run build` → 22 pages; `html-validate dist` → exit 0. All run at about 10:19.
- `dist/index.html` at 10:19: zero `emeet-pixy ` occurrences, zero `onsubmit`, build line "Site built 2026-12-06 (a06ec72)", `newsletter.js` present as an external script.
- Contrast numbers computed with the WCAG formula: muted on card `#1c1917` 3.65:1 → 4.74:1; amber-700 on white 5.02:1.
- The documented user unit passes `systemd-analyze --user verify` (with `ExecStart` swapped to `/bin/true`).
- The udev rules in the docs are byte-identical to `modules/nixos.nix`; the cosign commands match `RELEASING.md`.

NOT verified:

- No headless-browser run: CSP console cleanliness, the theme hop landing → docs → landing, and the Escape/outside-click menu behaviour are untested in a browser.
- No screenshot capture at 1440 px or 390 px for M5 and M6, so "Status column no longer clips" is unconfirmed.
- `dprint` on `website.yml` and `firebase.json` printed nothing and gave no explicit result; `actionlint` and `yamllint` printed nothing, which is either clean or a silent install failure. Treat the workflow lint as UNCONFIRMED.
- No CI run and no push: the new post-deploy smoke step has never executed, and it only holds after this `firebase.json` is deployed.
- Starlight's `auto` value for `starlight-theme` was taken from the plan and documentation knowledge, not read from the Starlight source.
- The non-NixOS install path is untested on a non-NixOS machine (gate G1).

**WARNING, read first:** the working tree is still moving. At 10:24 to 10:29, files this session did not author appeared or changed: `FEATURES.md`, `ROADMAP.md`, the plan file, `guides/quickshell.mdx`, `guides/waybar.mdx`, `data/config.ts`, and the new `docs/reference/http-api.mdx`, `docs/reference/security.mdx`, `pages/llms.txt.ts`. All four subagents this session dispatched reported "usage limit reached", so this is either subagents that kept working after the failed report or a parallel session. The green battery above predates these files; the current tree has NOT been built or tested as a whole. Nothing of theirs was touched.

## a) FULLY DONE

| # | Item | Proof |
| --- | --- | --- |
| 1 | SSE connect race in `/api/events`: handler subscribes to the broadcaster before the initial panel and drains a notification that arrived meanwhile (`handlers.go` `handleEvents`) | CI failure in run 47610743124 explained by the code; race run 20× green |
| 2 | `TestSSEEndpoint_SubscribesBeforeInitialPatch` pins the ordering; the 100 ms sleep in `TestSSEEndpoint_BroadcastsPatchOnStateChange` removed | `sse_test.go` |
| 3 | M1: hero terminal and Copy payload use `emeet-pixyd`; CTA copy "Two lines in your flake."; README says `user` is required | `grep -c 'emeet-pixy ' dist/index.html` → 0 |
| 4 | M2: `trailingSlash: true`; `immutable` only for `_astro/**` and `*.woff2`; smoke step in `website.yml`; rollback section in `FIREBASE_DEPLOY_SETUP.md` | `firebase.json`, workflow edited; smoke step not yet run in CI |
| 5 | M3: "Other distributions" install path (runtime tools table, udev rules, user unit, start, upgrade and uninstall, Home Manager statement) | `installation.mdx`; unit verified |
| 6 | M4: newsletter `onsubmit` → `public/js/newsletter.js`; one theme key `starlight-theme` with legacy migration; menu Escape and outside click; `X-XSS-Protection` gone | `dist/index.html` has 0 `onsubmit` |
| 7 | M5: light `--color-amber: #b45309`; dark muted `#8a847f`; `--sl-color-gray-3` follows | computed contrast |
| 8 | M6: device tables split (controlled / recognized), Status first, on Supported Devices and README | `TestDeviceRegistry` green |
| 9 | M7: README network claim corrected; footer disclaimer, link set, build line via `vite.define`; `TrustStrip.astro` with four chips | `dist/index.html` shows build line |
| 10 | Living docs: `CHANGELOG.md` entries for all of the above plus the SSE fix; `AGENTS.md` gotchas (SSE ordering, theme key, `user` required, hosting contract); `TODO_LIST.md` rows #220-#226 pruned | files edited |

## b) PARTIALLY DONE

| Item | What is missing |
| --- | --- |
| M6 "Status first" | The "Recognized, not controlled" table has no Status column at all (the status is uniform for that group). This deviates from the plan's "same column order in both tables" and will matter for the M23 generator. |
| M2 smoke test | Written, never executed. The CDN may still answer the old shape until the deploy lands; the 3 × 20 s retry may be too short. |
| M4 theme | Starlight `auto` semantics assumed, not read from source; no browser check of the hop. |
| Workflow lint | `actionlint` and `yamllint` produced no output; pass or tool failure is unknown. |
| The plan as a whole | 7 of 27 medium tasks done (the top tier, about 380 of 1,830 planned minutes). |
| go.sum | An uncommitted `go mod tidy` cleanup (31 lines removed, produced by the BuildFlow run) is in the tree; build and tests pass with it; not authored here. |

## c) NOT STARTED

All of the plan's remaining 20 medium tasks: M8 accessibility, M9 arch-aware download button, M10 drift guards, M11 hero lens demo (gate G0), M12 typed terminal, M13 anatomy pass, M14 motion and template tells, M15 showcase, M16 demo video, M17 FAQ, M18 docs information architecture, M19 mobile pass, M20 brand surfaces, M21 API and Security pages, M22 support tooling, M23 single-sourcing, M24 SEO and feeds, M25 Lighthouse and axe gates, M26 docs media, M27 close-out. CAVEAT: M21 (`reference/http-api.mdx`, `security.mdx`) and part of M24 (`llms.txt.ts`) appear to be in progress in the tree by someone else, unverified.

Also not started from this session's own observations:

- The BuildFlow output pasted mid-session (32 error findings) was not worked on at all, see (e).
- No HARVEST of this report into `TODO_LIST.md` beyond the existing rows.

## d) TOTALLY FUCKED UP!

1. **Subagent fan-out failed and left an unowned, moving tree.** All four `glm-5.3-flash` subagents hit the 5-hour usage limit. They reported failure but had already written most of M1, M2, M3, M5, M6, M7 into the tree, and files kept changing until 10:29. I finished M4 by hand and verified at 10:19, then declared done while the tree was still being modified. The session's final state is therefore not the state that was verified.
2. **Subagents ignored the file-ownership rules.** They were told not to edit `CHANGELOG.md`, `AGENTS.md`, `README.md` beyond their region; they edited `CHANGELOG.md` and `AGENTS.md` anyway. I accepted their entries instead of removing them, which weakens the rule for future runs.
3. **My subagent prompts carried a typo**, `nix shell npxpkgs#nodejs`, in all four prompts. The battery commands as written could not have worked for them, so whatever they ran is unknown.
4. **BuildFlow is red on this repo and I did nothing about it** although the output was pasted into the session: exit 69, 32 findings at error severity (file-size-check 25, go-structure-linter 3, docs-gates 2, binary-check 1 for `demo.mp4`, cue-vet 1 for `release.yml`). #202 already tracks the file-size share.

## e) WHAT WE SHOULD IMPROVE!

Process:

- Never declare "done" while dispatched workers may still be alive: stop them explicitly (`agent_stop`) and re-check `git status` before the final verification.
- Run the final battery LAST, on a quiet tree, and record the timestamp of the last file change next to it.
- Give subagents one exclusive file set each, including the living docs (one designated writer), and check `git diff --stat` per owner afterwards.
- Read back a dispatch prompt for command typos before sending it.
- Do not use `tail` on a linter that may have failed to start; check the exit code.

Code and repo:

- The CI fuzz step runs `go test -fuzz=<target> .` six times, and each invocation runs the whole package test suite first under `-race`. The suite therefore executes seven times per job and every flaky test has seven chances to fail. Use `-run '^$'` on the fuzz invocations.
- `datastarTestTimeout` is 3 s for a stream that should answer in milliseconds; under a loaded race runner that is thin. A generous timeout with an explicit readiness condition is more robust.
- `Broadcaster` drops notifications when a subscriber buffer is full (by design), but the SSE handler then sends only ONE patch per notification; a burst can leave the client stale until the next change. Consider coalescing with a "dirty" flag plus a trailing re-render.
- `website/src/styles/global.out.css` (1,726 lines, tracked, modified in the tree) is dead generated output; M14 deletes it. Until then every build dirties the tree.
- `oxlint` reports 406 findings in `static/app.js` and the website JS; the public scripts still use the old style (`var`, unnamed IIFEs) because the lint is not a gate.
- Python tools: pytest collects 0 tests, mypy 3 errors, vulture 3 unused variables, bandit 5 infos in `tools/`.
- `lychee` and `vulnix` are not in the devShell (BuildFlow runs them without project deps).
- The BuildFlow binary is stale (`478945b` vs HEAD `6287ca2`) and its state DB is 1.26 GB; `go mod tidy` timed out at 20 s in the preflight.

## f) Up to 50 things to do next

Ordered by impact. Items 1-3 are hygiene for this session; 4-23 are the plan's remainder (TODO #227-#246); 24-38 come from the BuildFlow run; 39-50 are the pre-existing blocked or owner rows.

1. Re-run the full battery on a quiet tree once the foreign edits stop (Go race suite, lint, website battery) and fix whatever they broke.
2. Run `actionlint` and `yamllint` with exit codes on `website.yml`; run `dprint check` on `website.yml` and `firebase.json`.
3. Headless Chromium pass: `/` console clean, theme hop landing → docs → landing, menu Escape.
4. M8 accessibility pass (#227).
5. M10 drift guards in website CI and a Go docs-drift test (#229) — stops the defect class for good.
6. M9 arch-aware download button with version and size (#228).
7. M23 single-sourcing: changelog page and generated device tables (#242).
8. M6 remainder: give the "Recognized" table its Status column back, or record the deviation in the plan.
9. M18 docs information architecture (#237).
10. M17 FAQ, requirements line, comparison (#236; gate G4).
11. M11 hero lens demo (#230; gate G0). **→ routed to TODO_LIST, the "Website M11: hero demo, an SVG lens tracks the pointer" row**
12. M14 motion and template tells, delete dead CSS and `comparisons` (#233).
13. M13 anatomy pass (#232).
14. M19 mobile pass (#238). **→ routed to TODO_LIST Open, the "Website M19: mobile pass (two-column tiles, vertical timeline, stacked comparison, hero stacking); height under 7,500 CSS px from 10,418" row**
15. M21 API and Security pages (#240) — confirm the in-progress files, verify facts against `handlers.go`.
16. M22 debug bundle, camera checker, page feedback (#241; gate G7).
17. M24 SEO, RSS, `llms.txt` (#243) — `llms.txt.ts` already in the tree.
18. M25 Lighthouse and axe gates (#244). **→ routed to TODO_LIST, the "Lighthouse CI and axe on `dist` with budgets" row**
19. M15 showcase crops (#234).
20. M16 demo video refresh (#235). **→ routed to TODO_LIST, the "Website M16: demo video refresh in HyperFrames" row**
21. ~~M12 typed terminal (#231).~~ done (docs-health pass -:v:TODO #231 done 2026-12-09; TerminalCard.astro + hero-tabs.ts on master)
22. ~~M20 OG cards, 404 (#239).~~ done (docs-health pass -:v:TODO #239 done: open-graph route + 404.astro shipped, OG font ruling recorded)
23. M26 docs media and manifest (#245), then M27 close-out (#246).
24. Decide the file-size policy (#202): refactor the 25 oversized files, raise the threshold, or curate the skip.
25. `go-structure-linter`: record the flat root layout and missing `/cmd/` as an accepted exception in the BuildFlow config.
26. `cue-vet`: `release.yml` needs tag-push-only `on.push.branches` removed and permissions that satisfy the fleet schema.
27. `binary-check`: allow `demo.mp4` or move the video out of git (LFS or release asset).
28. ~~`docs-gates` audit-all and cadence are red: run both commands and resolve.~~ done (docs-health pass -:v:resolved 2026-12-12: harvest landed TODO #279-#337, 26 reports archived, docs-gates re-run green)
29. `gomod-check`: ignore `dist` in `go.mod`.
30. `nix-checker`: extract `vendorHash` into its own file so `flake.nix` and `package.nix` cannot drift. **→ routed to TODO_LIST, the "Extract vendorHash into one sourced Nix file" row**
31. Fix the 3 mypy errors and 3 vulture findings in `tools/`; add at least one pytest so the step is not vacuous.
32. Add `lychee` and `vulnix` to the devShell. **→ routed to TODO_LIST, the "Add lychee and vulnix to the flake devShell" row**
33. Rebuild and reinstall BuildFlow; vacuum its state DB; find out why `go mod tidy` takes over 20 s.
34. CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite.
35. Raise `datastarTestTimeout` or replace the fixed deadline with a readiness wait. **→ routed to TODO_LIST, the "Raise `datastarTestTimeout` or replace the fixed 3s deadline" row**
36. Triage the 36 `branching-flow` struct-size findings (4 god structs: `Daemon` 27 fields, `webStatus` 25) — layout ADR already covers direction.
37. `library-policy`: decide on `httputil/endpoints` (already recorded as do-not-adopt) and the `promhttp` exception (ROADMAP won't-do).
38. Annotate the 3 archived status reports that `md-go-validator` flags (`// skip-validate`).
39. Hardware session #166: closes #138-#141, #150, #129, #219. **→ routed to TODO_LIST, the "Hardware-verification bundle — one wired session closes" row**
40. #210 CSRF on the 19 unauthenticated POST endpoints (owner ruling).
41. #206 hardware-verify the Piko Dual; #217 drop "Experimental" after a device report.
42. #216 hardware-verify the four app-classified fixed-lens models.
43. #156 branch protection on master (GitHub settings).
44. #200 accessibility and real-device checklists (needs a graphical session).
45. #154 close issue #6 once the PIXY 2K is confirmed.
46. #203 vendorHash placeholder check in the auto-commit gate (cross-repo).
47. #148 send the staged innoextract upstream PR.
48. #176 confirm the auto-commit build gate is active after the NixOS switch; #183 SystemNix port wiring.
49. SSE handler: coalesce burst notifications into one trailing re-render. **→ routed to TODO_LIST, the "Coalesce burst SSE notifications into one trailing re-render" row**
50. Make `oxlint` a website gate and clean `static/app.js` and `public/js/*.js` to the modern style.

## g) Questions I cannot answer myself

1. **Who owns the files that appeared at 10:24-10:29** (`reference/http-api.mdx`, `security.mdx`, `llms.txt.ts`, the `FEATURES.md`/`ROADMAP.md`/Waybar edits, the plan annotation)? If it is a parallel session of yours, I leave them alone; if it is my dead subagents' leftovers, say so and I will review, test and either finish or revert them.
2. **CSRF (#210):** add `httputil.CSRFMiddleware` to the 19 unauthenticated `POST /api/*` actions, or keep the loopback-only exposure as a documented limit? This is a product decision on the web UI's behaviour behind reverse proxies.
3. **File-size policy (#202):** should the 25 oversized files be split (starting with `handlers.go`, `ptz.go`, `stream.go`, `internal/pixy/pixy.go`), or should the flat root layout be recorded as an accepted exception in BuildFlow? It decides whether BuildFlow can go green on this repo.
