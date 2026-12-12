# Status report: f-list executed end to end — ffmpeg race fixed race-clean, CI toolchain un-frozen, docs trio root-caused in a real browser, whole-module gates green — master push stalled 22h
> **Live remainder:** none — superseded by 2026-12-12_19-46_flist-executed-push-stall-found-self-review.md; its forward-looking items live in TODO_LIST rows #247–#278 and the 19:46 report.
{{unwrap}}
> **Live remainder:** none — superseded by 2026-12-12_19-46_flist-executed-push-stall-found-self-review.md; its forward-looking items live in TODO_LIST rows #247–#278 and the 19:46 report.
{{/unwrap}}

**Created:** 2026-12-12 17:43 UTC (session ran 2026-12-12 ~02:15–17:43 UTC, continuing `docs/status/2026-12-12_02-33_*.md` under the standing execute-and-verify instruction)
**Scope:** execution and verification of items 1–6 of the 02:33 report's f-list plus the docs wave (f16–f18): the `cleanupFFmpeg` double-Wait fix, `check-latest` on all setup-go steps, a live-browser root-cause of the three red `docs-navigation.spec.ts` checks, lifecycle + whole-module gates, CHANGELOG/AGENTS/FEATURES and the HARVEST of both 2026-12-11/12 reports into TODO_LIST rows #247–#278. No hardware was touched; the g questions 1–2 of the 02:33 report are resolved by implementation.

## Verified (all local, machine load moderate; one command per claim)

- `cleanupFFmpeg` rewritten (`stream.go`): the spawned goroutine is the single `cmd.Wait()` owner; the shutdown-timeout branch `Kill()`s and waits on the reaper's `done` channel with a bounded 5s grace (`ffmpegKillGrace`), logging and abandoning a process that never dies. Full root suite under `-race`: **`ok` — 271/271 Ginkgo specs, zero DATA RACE** (`nix develop -c env GOWORK=off go test -count=1 -race -run '^TestMainSuite$' .`, 38m wall under load; the previously failing "process ignores SIGTERM" spec passes and the 13 lifecycle specs ran inside the same suite).
- `check-latest: true` added to all four setup-go steps (`go-test.yml`; `release.yml` ×3); `actionlint` clean over every workflow.
- The `main.go:248` directive shortening lint-verified: whole-module `golangci-lint run ./...` = **0 issues** (fresh-cache root-package run also 0 issues).
- The docs-navigation trio root-caused with seven live-browser probes against a fresh `dist/` + system Chromium 158, and fixed in the spec (no product defect): (1) Starlight's sidebar `<nav aria-label="Main">` is a ZERO-HEIGHT box — `toBeVisible` on it can never pass; the assertion now checks the `aria-current` mark in both directions; (2) the Pagefind result link is named by the page title `Monitoring & Health Checks` — `exact: true` on `Monitoring & Health` matched nothing; (3) the Expressive Code copy button sits in the INACTIVE "Other distributions" tab panel (`display:none` parent, plus EC's `@media (scripting: none)` hide) — the spec now clicks the tab first. Verified: `docs-navigation.spec.ts` **13/13**, full browser suite **36/36**, website vitest **182/182**, `tests/webui` **89/89** — all on one tree.
- Whole-module gates on the final tree: `go vet ./...` OK, `golangci-lint run ./...` 0 issues, strict `erraudit` **0 violations** (exit 0), `nix build .#emeet-pixyd --no-link` EXIT 0, `nix build .#checks.x86_64-linux.format` EXIT 0.
- Docs wave landed: CHANGELOG `[Unreleased]` gains the four Fixed entries (netlink parser, ffmpeg race, erraudit gate, docs trio) + the setup-go Changed entry + the 23→36 browser-checks count fix; AGENTS.md gains the MJPEG-shutdown Key behavior, the Ginkgo-suite Testing bullet (suite entry `TestMainSuite`, not Describe names), the setup-go toolcache gotcha, the uevent wire-shape gotcha, the erraudit panic-line anchor + ≤40-column directive style, and the browser-suite DOM facts; FEATURES gains a Test Infrastructure section (3 green rows, Summary 89→92 features); TODO_LIST harvests both reports into rows **#247–#278** (hardware hotplug #247, coverage gate #248, webui.yml #249, e2e lint tag #250, erraudit-into-CI #251, spec-timeout injection #252, website components #253, PresetMap.Set #254, dependabot #255, nixpkgs 1.27.5 #256, plus the quality/CI/docs long tail).

## NOT verified / blocked

- **The auto-commit daemon has not pushed since 2026-12-11 20:14 (`6685603`)**: this tree sits **10 commits ahead of origin**, `git fetch` confirmed, and `journalctl -u projects-management-automation` shows commits landing fleet-wide with ZERO push lines for 6+ hours (the heuristic-fallback WARNs commit fine; the push step never logs). **Master CI therefore still shows the old red set** — the check-latest → govulncheck green, the lint green and the docs-suite green are locally proven but NOT yet CI-proven. A manual push was deliberately not made (no explicit ask). TODO #272 carries the diagnosis.
- Dependabot PR dispositions (#255): still the owner's call. Updated fact: the docs-trio diagnosis was OUR spec defects, not Starlight 0.43 DOM changes — the "hold Starlight until diagnosed" reason is gone.
- Real-hardware hotplug verification (#247): unchanged, needs the PIXY.

## g) Questions for the owner

1. **The pma push stall (#272)**: 10 commits verified-and-committed but unpushed for 22h (fleet-wide). Say "push" and this repo's CI read-back completes, or point at the SystemNix fix; until then master's red set is stale, not real.
2. **Dependabot #255**: merge the go_modules group ×9 and Starlight 0.43.2 once master is green again? Both hold no known landmine now.

## Handoff state

- Working tree clean; daemon commits through `87d13f1`. Everything on the 02:33 report's f-list items 1–6 and 16–18 is DONE; items 7–50 live as TODO_LIST rows #247–#278 with evidence citations.
- Kill the leftover `astro preview` on :4321 (background job `002`) before the next full `pnpm test:e2e` run if Playwright complains about a reused server.
