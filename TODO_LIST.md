# emeet-pixyd — TODO List
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Updated:** 2026-12-09 (#227-#246 executed with verification: 11 DONE, 8 PARTIAL with the remainder named in the row, 1 OPEN (#235, demo video refresh); browser checks and axe now gate `website.yml`; post-deploy smoke in the close-out report). Previous: 2026-12-06b (#220-#226, the plan's top tier M1-M7, DONE and pruned to CHANGELOG; M3 stays "tested on NixOS only" until a non-NixOS report, gate G1). Previous: 2026-12-06 (website audit and Pareto plan `docs/planning/2026-12-06_05-36_SUPERB-website-funnel-proof-and-docs-plan.md`; new rows #220-#246, one per medium task; #129 and #219 unchanged, still blocked on hardware)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-12-05 (library adoption plan executed: #207-#209, #212-#213 DONE and pruned to CHANGELOG; #211 narrowed to its remainder; new rows #218-#219)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-12-04 (library utilization review follow-up harvested from `docs/planning/2026-12-04_18-05_pareto-library-adoption-follow-up-plan.md`; sources `docs/review/libs/`; new rows #207-#217) — executed 2026-12-05: #207 DONE (go-datastar/static serve + vendorHash sync landed, `static_test.go`, headless Chromium pass); #208 DONE (`WriteTimeout: 0`, deadline blocks removed; outlive-30s test became `TestHTTPServerConfig_HasNoWriteTimeout` on the real server config + `TestSSEEndpoint_HandlerExitsOnClientDisconnect` on broadcaster subscriber count); #209 DONE (httputil root adopted, hand-rolled middleware deleted after `stack_contract_test.go` parity for SSE flush/health/status/snapshot — MJPEG frames untested by the stack, needs hardware → #219; `server_timing`/`endpoints`: DO NOT ADOPT, recorded); #212 DONE (`sse_datastartest_test.go`; legacy `readSSELine` tests kept → #218); #213 DONE (report hygiene)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-12-04 (Piko Dual `328f:0101` registered as PIXY-family on static evidence — GitHub issue #26, ADR `docs/adr/2026-12-04_piko-dual-pixy-family-classification.md`; new row #206 tracks the hardware verification)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-11-07b (type-safety sweep executed per `docs/planning/2026-11-07_07-16_pareto-type-safety-and-layout-plan.md`: DesiredCameraMode compile-time intent split (T3, save-side normalization deleted — the load shim STAYS as the v1 wire migration), DisplayCameraState collapse single-source (T1), USBProductID (T2), TrackModePref + DegradedReason (T4), PresetMap.Set (T5), additive batteryPercent/batteryCharging in /api/status (T6); review finding I8 (AxisValues merge) rejected; deferred rows recorded in ROADMAP — findings I1–I7 landed, rows pruned to CHANGELOG at the next release)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-11-07 (PR triage: #19 + #12 merged via the local CI-parity battery — GitHub Actions creates no runs repo-wide since 2026-11-05, see #204; #203 placeholder-hash gate guard from the PR #18 external report)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-11-05b (TODO sweep: #195–#199 + #201 executed and pruned to CHANGELOG — controllable contract pins, write-side intent guard, Compose tree pins, website CI hardening + dependency sweep (24→0 npm alerts), watchdog-stall pin, benchmark verdict (#178 perf-neutral); #200 re-statused BLOCKED — needs a graphical session + screen reader / physical devices)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-11-05 (docs-health AUDIT sweep: all DONE rows pruned — completed work lives in `CHANGELOG.md`; every open item from the annotated status reports verified against code and harvested; new rows #196–#201; #186 deleted — its vmTest default-port pin was verified green 2026-10-31 but the row never flipped)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-10-31 (Pareto plan `docs/planning/2026-10-31_14-33_SUPERB-v05-release-first-pareto-plan.md` fully executed: #184–#188, #173, #174, #179, #181-chunk-2, #192–#195 DONE, v0.5.0 cut — those rows now live in `CHANGELOG.md`)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-10-31 (arch review `2026-10-31_14-17` harvested #190–#193)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-10-20 (Pareto plan P1/P2/P5/P6/P8 executed + CI unblocked; #177/#180/#181-chunk-1/#178-baseline resolved in-session)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-10-01b (state/split-brain remediation: camera intent decoupled from connectivity (ADR `2026-10-01_camera-intent-vs-connectivity`, schema v2), `syncState` under `hidMu`, `powerStatus` negative cache, ghost `ProcessInspector` retired, metrics `online` gauge, lock-contract table — see `CHANGELOG.md` [0.5.0])
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-10-01 (PIXY attached — first wired session: privacy-trap bug reproduced, root-caused optically, and FIXED; BatteryProbe run: battery/charge/target-track/func/ver/device-ver heads time out, motor-speed/pos + device-mode + SN answer 32-byte echo frames, motor echo rewrites iface→0x63, V1 `09 01 01 01` answers constant 0x02 (0x03 in the trap) — full #166 checklist still open)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
**Previous:** 2026-09-19 (shipped #167 pull early-abort, #171 `preset pull --dry-run`, #169 collision property test, #168 simulator knobs + speed-query duality, #170 dprint vendored into the devShell — details in `CHANGELOG.md` [0.5.0]; #172 evaluated: trigger NOT met — still 3 production GET families, the 4th is speed readback and lands with #138/#166)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
> Completed work lives in `CHANGELOG.md` — it does NOT live here. Long-term ideas, design-heavy items, "decided won't-do" decisions, and open questions live in `ROADMAP.md`. This file is **open work only**: each row is the remainder, not the history.
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
---
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
## Status Legend
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- ◻ OPEN — bounded, ready to implement; nothing shipped yet
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- 🔶 PARTIAL — core shipped (see CHANGELOG); remainder named in the row
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- 🚫 BLOCKED — waiting on an external unblock (hardware, decision, secret, person)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
---
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
## Blocked (highest impact — needs an external unblock)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| #   | Status     | Task                                                                                              | Impact | Effort | Evidence                                                       |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| --- | ---------- | ------------------------------------------------------------------------------------------------- | ------ | ------ | -------------------------------------------------------------- |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 129 | 🚫 BLOCKED | Retake online web UI screenshots (live MJPEG, tracking active) + panel crop + video poster        | MED    | S      | `website/public/screenshots/`; report `2026-08-17_18-53` §a.4. UPDATE 2026-09-19: offline-state shots re-captured (`webui-panel.png` 1440×1600, `webui-viewport.png` 1440×900) and deployed; only the ONLINE (PIXY-attached) retake remains, bundle with #166 hardware session |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 154 | 🚫 BLOCKED | Close issue #6 once @zutto confirms the PIXY 2K on real hardware                                  | HIGH   | S      | report `2026-09-17_17-34` c1/f2                                |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 156 | 🚫 BLOCKED | Branch protection: require go-test/nix/website workflows on master (GitHub settings, Lars only)   | MED    | S      | report `2026-09-17_17-34` f16                                  |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 166 | 🚫 BLOCKED | Hardware-verification bundle — one wired session closes #138/#139/#140/#141/#150 + #129                           | HIGH   | M      | checklist below; `integration_hardware_test.go`                |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 200 | 🚫 BLOCKED | Execute the accessibility + real-device checklists; flip the two 🟡 FEATURES rows — needs a graphical session with Orca running against the daemon UI (this host is tty-only: no Orca, no at-spi), NVDA/VoiceOver machines for the other readers, and physical phone/iPad for the responsive matrix | MED | M | `docs/accessibility-audit.md`; FEATURES 🟡 rows; plan `2026-09-28_23-53` M18 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| ~~204~~ | ~~✅ DONE (2026-11-07)~~ done (docs-health pass 2026-11-07) | ~~GitHub Actions creates no runs repo-wide since 2026-11-05 23:25 UTC — RESOLVED without intervention: runs flow again (verified 2026-11-07: dozens of green runs across all four workflows, incl. the first tag release 42349405669); root cause never surfaced (transient GitHub-side). Original evidence kept below for the pattern.~~ | ~~MED~~ | ~~S~~ | ~~`gh run list --branch master` 2026-11-07: green Go tests/Nix/Website/Release runs; v0.6.0 release chain executed end to end. WAS: zero runs 2026-11-05→06, only GitGuardian/CodeRabbit check-runs~~ |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 206 | 🚫 BLOCKED | Hardware-verify the Piko Dual (`328f:0101`, GitHub issue #26) — registered as PIXY-family on static evidence only (ADR `2026-12-04_piko-dual-pixy-family-classification.md`); on a real Piko Dual confirm: HID mode writes land (idle/tracking/privacy), V4L2 PTZ moves + limits (PIXY: pan ±150°, tilt ±90°, zoom 100–150), audio/gesture writes, battery + identity GETs answer; demote the PID if a surface contradicts the classification | HIGH | S | `internal/pixy/model.go`; reporter @eagleusb offered hardware time in GitHub issue #26 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
### #166 bundle checklist (run in one wired session)
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Run `TestIntegration_BatteryProbe` — battery/charge verdict → #139 — **PARTIAL 2026-10-01: dev-0x00 heads (battery/charge) and target-track/func/ver/devver all time out; motor-speed/pos, device-mode, SN answer echo frames with mostly-zero payloads**
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Pin `MotorType` + `DefaultPosMode` enum values, motor iface echo (0x63 vs 0x03), response bytes 4..7 → #150 — **PARTIAL 2026-10-01: motor-pos echo rewrites the queried 0x03 iface to 0x63 on the wire; response [4..7] = `00 0X 00 0X` (NOT the assumed zero-reserved dword)**
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Pin speed unit + real hardware limit → #138 clamp at command layer + web slider max — **PARTIAL 2026-10-01: GET_MOTOR_SPEED answers payload `0x20` (=32) — unit still unknown**
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Decode the V1 mode-query semantics: `09 01 01 01` (= CMD_SET_DEVICE_MODE head, we SendRecv it as a GET) answers 0x02 constantly, 0x03 in the privacy-trap state — do NOT trust `sync`/reconcile mode reads until decoded
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Decide panel honesty for the transient trap cover (lens covered while believed=tracking at tilt ≤ −85): re-assert fix hides the window, but a slow far-travel + fast click could still show Track with a black feed
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Preset slot-count sweep + response-shape pin (mode-only GET vs full SET-echo) → #141
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Live round-trip: `preset push` → `preset pull` → values match
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Optional (Lars's Q3): Windows usbmon capture of the official app to settle `MotorType`
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
- Retake online screenshots → #129
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
---
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
## TODO
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| #   | Status     | Task                                                                                         | Impact | Effort | Evidence                                                  |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| --- | ---------- | -------------------------------------------------------------------------------------------- | ------ | ------ | --------------------------------------------------------- |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 138 | 🔶 PARTIAL | Hardware-verify speed unit + limit; then clamp at command layer + set web slider max         | MED    | S      | `motor.go`; shipped `81955d5`                             |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 139 | 🔶 PARTIAL | Hardware verdict: does the wired PIXY answer the battery/charge heads at all?                | MED    | S      | `power.go`; ADR `2026-09-19_battery-polling-on-demand-ttl` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 140 | 🔶 PARTIAL | Hardware-confirm tracking variants; decide whether reconcile re-asserts variant after power cycles | MED | S   | `internal/pixy/v2head.go`; `TestTargetTrackModeWireValues` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 141 | 🔶 PARTIAL | Hardware: slot count + response shape; if mode-only, SET-echo acquisition needs Lars's Q1 call | LOW/MED | S   | `commands.go`, `motor.go`; shipped `db4943e`              |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 148 | 🔶 PARTIAL | Send the staged innoextract 6.6.1 upstream PR (Lars's call)                                  | MED    | S      | `tools/inno661/UPSTREAM.md`                               |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 150 | 🔶 PARTIAL | Pin `MotorType` + `DefaultPosMode` values (static decode exhausted; hardware/usbmon only)    | HIGH   | M      | `internal/pixy/v2head.go`; map doc §3.5a                  |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 172 | ◻ OPEN     | Extract a shared V2 query helper (trigger: 4th GET family lands — evaluated 2026-09-19: NOT met, identity/power/preset are 3; 4th = speed readback, gated on #138/#166) | LOW | M | `identity.go`, `power.go`, `motor.go`                     |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 176 | 🔶 PARTIAL (config wired, INERT until NixOS switch) | Gate the auto-commit daemon on a green pre-commit build (kills the red-at-HEAD class: bad commits land mid-session and every later session pays the diagnosis tax) | HIGH | M | Config landed in SystemNix (`7ca1bd708` doc + `d0862d746` gate config: hold-not-discard journal WARN, GOWORK=off, go_1_27 mkBefore toolchain trap documented). NOT ACTIVE on the host — needs the SystemNix switch (Lars Q1). Note: the gate cannot prevent heuristic file sweeps anyway (observed 6+ pma sweeps 2026-10-31 — stage+commit-in-one-call remains the working countermeasure) |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 182 | 🚫 BLOCKED | Make `sync` reconcile `Speeds`/`TrackMode` (re-read hardware) — blocked on #166 pinning the readback: the motor-speed GET payload unit is unknown and the mode query is unreliable, so a readback would risk clobbering good intent | LOW | S | `device.go` `syncStateLocked` (M13); ADR `2026-10-01_camera-intent-vs-connectivity` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 183 | 🔶 PARTIAL (wired, deploy-pending) | SystemNix wrapper: wire `hardware.emeet-pixy.port = ports.emeet-pixyd` + bump this repo's lock there + runbook note — cross-repo, needs Lars's go-ahead | HIGH | S | Wiring landed locally in SystemNix (`d0862d746` port wiring, `7ca1bd708` runbook note; upstream option exists since v0.5.0 — `version` field proof). NOT pushed, NOT switched: input still locked pre-tag; float-vs-pin is Lars Q2. No action available in this repo |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 202 | ◻ OPEN | buildflow findings-gate debt: 25 × `go-file-too-large` (stream.go, ptz.go, handlers.go, internal/pixy/pixy.go, …) + 3 × `cmd-directory` (flat single-binary root layout is deliberate) leave error findings that fail every full `buildflow` run now that step failures no longer abort the pipeline first — Lars's call: refactor slices, size-threshold policy, or curated skip | MED | M | buildflow full run 2026-11-05 (surfaced after the format-check/flaky-test/vendorHash repairs; `buildflow -s file-size-check --format finding`) |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 203 | ◻ OPEN | Extend the projects-management-automation build gate with a nix vendorHash placeholder check (reject `sha256-AAA…=` intermediates in flake.nix/package.nix) — the current go build/vet gate cannot catch the sweep (it landed as 612e42f on 2026-11-01 and stayed broken until c4be084 repaired it 2026-11-06); cross-repo: gate config lives in SystemNix, needs Lars's go-ahead there. Suggested by an external contributor in PR #18 | MED | S | AGENTS.md placeholder-hazards gotcha; PR #18 (closed obsolete); report `docs/status/2026-11-06_00-12_buildflow-recovery-hermetic-format-check-flaky-test-vendorhash.md` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 205 | ✅ DONE (2026-12-05) | Landing-page download button (big CTA linking the stable `/releases/latest/download/emeet-pixyd_linux_amd64.tar.gz` URL beside the NixOS quick-start) — trigger recorded 2026-11-07 with the release pipeline adoption; website session owns it — DONE: accent download CTA first in the hero button row (`HeroSection.astro`), Get Started demoted to outline, new `download` icon in `Icon.astro`/`types.ts`; website build verified | LOW | S | README "Download a Release"; ROADMAP won't-do rows; release assets verified live on v0.6.0 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 210 | 🚫 BLOCKED (owner decision) | CSRF protection on the 19 unauthenticated `POST /api/*` actions: `httputil.CSRFMiddleware` + token header on every DataStar request, or accept the loopback exposure and record it as a known limit (plan M10) | HIGH | M | no handler checks `Origin`/`Sec-Fetch-Site`/`Host` (`handlers.go:488-506`); needs Lars's ruling. UPDATE 2026-12-05: still pending Lars's ruling; applying the default (middleware) stays deferred, the loopback exposure stays a documented limit, and when approved the middleware is `httputil.CSRFMiddleware` added to `newHTTPMiddlewareStack` (`http.go`) |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 211 | ✅ DONE (2026-12-05) | go-error-family remainder: `WithContext` at hidraw/identity/motor/socket, `IsRetryable` log split in `uevent.go`, `Config.Validate` reports all invalid fields, and the 31 hand-written family/code/status/exit assertions migrated to `errorfamilytest` (`errorfamily_test.go`, `subprocess_timeout_test.go`, `update_test.go`, `watchdog_stall_test.go`, `internal/pixy/config_test.go`) | MED | S | `docs/review/libs/go-error-family.md` gaps 1-3, 9 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 214 | ◻ OPEN | File the seven upstream library feedback items after re-verification (httputil `Unwrap()` + `text/event-stream`, go-datastar `broadcast` deadline, go-htmx missing tag, go-business-rules sub-module tags/version drift, go-etag Range) and link them from the index (plan M22) | LOW | S | `docs/review/libs/index.html` section 05 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 215 | ✅ DONE (2026-12-05) | Small cleanups: stale "HTTP + HTMX" label in the 2026-05-03 architecture diagram; `Cache-Control: immutable` for `/static/` on release builds; narrow `ROADMAP.md:67` to heartbeat only; record the go-idempotency/go-business-rules rejections in ROADMAP (plan M21, M23) — DONE: d2 label now "HTTP + DataStar (SSE)"; `staticCacheControl(buildVersion)` helper (dev keeps `max-age=604800`, release appends `, immutable`) used by `cachingFS` + `serveDatastarJS`, both branches pinned by `TestStaticCacheControl`; ROADMAP:67 dropped the `LastEventID` replay half (go-sse review: level-triggered stream); two Won't-do rows added from the lib reviews | LOW | S | `docs/architecture-understanding/2026-05-03_02-38_current.d2:188`; `docs/review/libs/go-etag.md` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 216 | 🚫 BLOCKED (needs hardware or the app's class table) | Hardware-verify the product-line classification of the four app-classified fixed-lens models (C60E 4K, C980 Pro, Nova, Nova 4K): confirm against the vendor app or a device that they have no motor surface | HIGH | S | GitHub issues #45/#46; research note: the vendor app's device type equals the USB PID except `0x1760` which maps to `0x00EF`; `internal/pixy/model.go` fixed-UVC registry |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 217 | 🚫 BLOCKED (needs a device owner's `emeet-pixyd device` report) | Drop the "Experimental" label from the Piko Dual (`328f:0101`) and add the Piko (`00c8`) / Piko+ (`00c7`) PIXY-family registrations once a device owner reports `emeet-pixyd device` output (blocked by issue #45); the Piko Dual hardware verification itself stays with #206 — cross-reference it, do not duplicate it | MED | S | README "Supported Devices" + `website/src/content/docs/getting-started/supported-devices.mdx` Experimental labels; issues #45, #206 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 218 | ✅ DONE (2026-12-05) | The four `sse_test.go` stream tests assert through `datastartest` (elements, signals, script) and `readSSELine` is deleted; the last caller in `stack_contract_test.go` reads its first line inline | LOW | S | `sse_test.go`; `sse_datastartest_test.go` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 219 | 🚫 BLOCKED (needs hardware) | Manual browser pass of the MJPEG stream with a device attached. UPDATE 2026-12-05: MJPEG framing is now pinned without hardware by `TestHandleStream_FramesFromFFmpeg` (scripted `ffmpeg` on `PATH`: 200 + `multipart/x-mixed-replace` + `no-store`) and the 503 no-ffmpeg path by `TestHandleStream_NoFFmpeg`; what remains needs a real camera and the httputil stack under a browser | LOW | S | `stream_test.go`; `stack_contract_test.go`; #129, #166 hardware sessions |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 227 | ✅ DONE (2026-12-09) | Website M8: accessibility pass (screen-reader text in comparison cells, Copy button on touch and focus, sections visible without JS, mobile menu Escape) | MED | M | plan M8; `ComparisonSection.astro:30-34`. pinned in CI by `tests/e2e` (keyboard walk, skip link, no-JS, mobile menu Escape) and axe on landing/docs/404 in both themes |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 228 | ✅ DONE (2026-12-09) | Website M9: download button detects amd64 or arm64, shows version, size and stars from a release file refreshed in CI, links the checksum and cosign verify | MED | M | plan M9; `HeroSection.astro`; `.goreleaser.yaml`. arch detection via `navigator.userAgentData`; version, size and stars from `src/data/release.json` refreshed by `scripts/release-info.mjs`; the hero links `#verify-the-download` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 229 | ✅ DONE (2026-12-09) | Website M10: drift guards in website CI (link check over `dist`, markdown table check, command-name check) plus a Go test pinning docs to `go.mod` and `commands.go` | MED | M | plan M10; `.github/workflows/website.yml`; `commands.go` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 230 | 🔶 PARTIAL (2026-12-09) | Website M11: hero demo, an SVG lens tracks the pointer and the shutter closes on the Privacy step (two-pass design review, reduced-motion and touch fallbacks; gate G0) | HIGH | L | plan M11; `HeroSection.astro`. shipped and pinned by `tests/e2e/landing.spec.ts` (pointer tracking, step nearest the viewport centre); open: owner design sign-off, gate G0 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 231 | ✅ DONE (2026-12-09) | Website M12: typed terminal with Nix and tarball tabs; hero CTA hierarchy (Download primary, camera check secondary, GitHub quiet) | MED | M | plan M12; `hero-code.ts`. `data/hero-tabs.ts`, `TerminalCard.astro` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 232 | ✅ DONE (2026-12-09) | Website M13: anatomy pass (header anchors and compact download, three feature rows, use cases cut, how-it-works timeline, Why left-aligned, bottom CTA per install path) | MED | L | plan M13; `FeatureGrid.astro`; `HowItWorksSection.astro` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 233 | ✅ DONE (2026-12-09) | Website M14: one hero entrance instead of per-section fades; eyebrows, arrows, traffic lights, pulsing badge and hover lifts removed; `comparisons`, `global.out.css` and `ClientRouter` deleted | MED | M | plan M14; `animations.js`; `sections.ts:34-69` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 234 | 🔶 PARTIAL (2026-12-09) | Website M15: showcase without hardware (offline caption removed, three control crops with callouts, WebP and AVIF, `webui-full.png` and `demo-poster.png` deleted); the online retake stays with #129 | MED | M | plan M15; `ShowcaseSection.astro:15`. two WebP crops stacked and the honest offline caption kept; open: AVIF and callouts on the crops, online retake stays with #129 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 235 | ◻ OPEN | Website M16: demo video refresh in HyperFrames (tracking, shutter, Waybar and terminal scenes), product poster, captions and chapters, JSON-LD updated; real footage waits for the hardware session (gate G3) | MED | L | plan M16; `website/emeet-pixy-demo/`. not started; the showcase still plays the 2026-08 video |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 236 | 🔶 PARTIAL (2026-12-09) | Website M17: FAQ with code-verified answers, requirements line, comparison against EMEET STUDIO and manual `v4l2-ctl` (gate G4), reverse-engineering block, who-is-this-for lists, `why-this-exists.mdx` | HIGH | L | plan M17; ROADMAP "Web presence". FAQ with `FAQPage` JSON-LD, for-you/skip lists and `why-this-exists.mdx` shipped; open: owner check that every answer matches the code, gate G4 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 237 | ✅ DONE (2026-12-09) | Website M18: docs "Start here" landing, installation tabs, three guide groups, Troubleshooting moved out of Community, upgrade and uninstall, callout pass | MED | M | plan M18; `astro.config.mjs:70-111` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 238 | 🔶 PARTIAL (2026-12-09) | Website M19: mobile pass (two-column tiles, vertical timeline, stacked comparison, hero stacking); height under 7,500 CSS px from 10,418 | MED | M | plan M19; live capture at 390 px. stacked comparison, vertical timeline and no horizontal scroll at 390 px (pinned); open: height is 11,073 CSS px against the 7,500 target, recorded as a superseded ruling in the plan file |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 239 | 🔶 PARTIAL (2026-12-09) | Website M20: OG cards redesigned from one route with the site font and a truncation check, docs logo, custom 404 | LOW | M | plan M20; `src/pages/og/[...slug].ts`. one route (`src/pages/open-graph/[...route].ts`), docs logo and custom 404 shipped; open by ruling: OG cards keep the package font (site fonts exist only as hash-named cache files) |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 240 | ✅ DONE (2026-12-09) | Website M21: HTTP API reference (`/api/status`, `/api/health`, `/metrics`, error strings) and a Security page; scattered tables replaced by links | MED | L | plan M21; `architecture/overview.mdx:79-108` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 241 | 🔶 PARTIAL (2026-12-09) | Website M22: debug bundle and prefilled issue in Troubleshooting, five-layer health model in Monitoring, camera checker on Supported Devices, per-page feedback and reading time (gate G7) | MED | M | plan M22; `troubleshooting.mdx`; ROADMAP line 76. debug bundle, prefilled issue, five-layer health model, camera checker and per-page feedback shipped; open: reading time and last-updated line on docs pages |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 242 | ✅ DONE (2026-12-09) | Website M23: changelog page renders `CHANGELOG.md`; device tables generated from the Go registry between markers with a drift test; deploy grep derived from the newest heading | MED | M | plan M23; `changelog.mdx`; `.github/workflows/website.yml:146` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 243 | ✅ DONE (2026-12-09) | Website M24: meta description under 160 characters, richer JSON-LD, RSS (gate G5), `llms.txt`, watch-releases link | LOW | M | plan M24; `config.ts` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 244 | 🔶 PARTIAL (2026-12-09) | Website M25: `data-cta` attributes; Lighthouse CI and axe on `dist` with budgets in `website.yml` (analytics is gate G6, default none) | MED | M | plan M25; `.github/workflows/website.yml`. `data-cta` attributes and axe in `website.yml` shipped; open: Lighthouse CI with budgets (analytics stays off, gate G6) |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 245 | 🔶 PARTIAL (2026-12-09) | Website M26: docs media (screenshots in quick-start, web-ui and waybar; D2 diagrams as SVG; QML collapsed), internal trivia moved, real manifest and icons | LOW | M | plan M26; `public/manifest.json`. web-ui and waybar crops, D2 SVG diagrams, collapsed QML and real manifest/icons shipped; open: screenshots in Quick Start |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 246 | ✅ DONE (2026-12-09) | Website M27: living docs and close-out (final status of rows #220-#245, FEATURES, ROADMAP, CHANGELOG, AGENTS, full battery, capture matrix, post-deploy smoke, status report) | MED | L | plan M27; rows #220-#245. report: `docs/status/2026-12-09_02-25_website-second-wave-landed-ci-breaks-fixed-docs-agents-died-on-quota.md` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 247 | 🚫 BLOCKED (needs hardware) | Hotplug end-to-end: plug/unplug the PIXY and confirm the `uevent` debug line fires from the netlink frame (no 2s-poll dependency) and a re-probe lands within ~1s — the parser is proven on the captured frame only | HIGH | S | `uevent.go`; CHANGELOG Fixed "Hotplug detection parses the kernel's real netlink frame"; report `docs/status/2026-12-12_02-33_hotplug-parser-fixed-erraudit-green-ffmpeg-double-wait-race-ci-red.md` §f7 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 248 | ◻ OPEN | Raise the coverage gate in `go-test.yml` from 70 to 80 (module coverage measured 83.1% on 2026-12-11; the gate no longer guards against regression) | HIGH | S | `.github/workflows/go-test.yml` coverage step; report `docs/status/2026-12-12_02-33_*.md` §f8 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 249 | ◻ OPEN | Add `.github/workflows/webui.yml`: `pnpm test` in `tests/webui`, then the Go browser runner `go test -tags=e2e -run '^TestWebUIE2E$' .` with `REQUIRE_WEBUI_E2E=1` — the 89-check panel suite and the browser runner are currently local-only | HIGH | M | `tests/webui/`; `webui_e2e_test.go`; report `docs/status/2026-12-11_06-14_*.md` §f7 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 250 | ◻ OPEN | Add `e2e` to `.golangci.yml` build tags (or lint the browser runner from `webui.yml`) — `webui_e2e_test.go` is invisible to every lint gate today | MED | S | `.golangci.yml`; `webui_e2e_test.go`; report `docs/status/2026-12-11_06-14_*.md` §f31 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 251 | ◻ OPEN | Move the strict `erraudit` gate into CI (or a weekly job): the gate drifted to 5 violations for weeks while AGENTS claimed 0 — it is green again (0 violations, verified 2026-12-12) and needs a machine to keep it that way | MED | S | AGENTS.md Erraudit bullet; report `docs/status/2026-12-12_02-33_*.md` §f11 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 252 | ◻ OPEN | Make `ffmpegShutdownTimeout` injectable in specs and shrink the 12s SIGTERM-ignoring shutdown spec (every full-suite race run pays it, multiplied by host load) | MED | S | `stream.go:23`; `stream_frames_spec_test.go` shutdown matrix |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 253 | ◻ OPEN | Website component fixes: `SectionHeader.astro` renders `eyebrow` or drops the prop; `FeatureGrid.astro` renders feature icons or removes `Feature.icon`; `Newsletter.astro` gets a visible label; `Icon.astro` github glyph fill + duplicate `stream`/`video` markup | MED | M | `website/src/components/`; report `docs/status/2026-12-11_06-14_*.md` §f17-f20 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 254 | ◻ OPEN | `PresetMap.Set` trims preset names (latent bug; a spec pins today's untrimmed behavior) | MED | S | `internal/pixy` PresetMap; report `docs/status/2026-12-11_06-14_*.md` §f21 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 255 | 🚫 BLOCKED (owner decision) | Dependabot dispositions: go_modules minor-and-patch group (×9, incl. ginkgo/gomega) and Starlight 0.42.10→0.43.2 — both were red only with master's then-causes (lint line, stale toolchain, docs trio), which are now fixed locally; the docs-trio diagnosis was OUR spec defects, not 0.43 DOM changes, so the Starlight hold reason is gone. Lars decides merge order | MED | S | open PRs; report `docs/status/2026-12-12_02-33_*.md` §g3 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 256 | ◻ OPEN | Watch nixpkgs for `go_1_27` 1.27.5 (still 1.27.4 at `a349d4b`): bump, rebuild, re-run govulncheck locally — CI already tracks the manifest via `check-latest: true`; the nix-built binary is the remaining 1.27.4 surface with six stdlib CVEs | MED | S | `flake.nix`/`package.nix`; AGENTS.md setup-go gotcha |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 257 | ◻ OPEN | Website site-contract browser spec: crawl every internal link, one `h1` per page, `lang`, canonical, `/llms.txt`, sitemap, `/release-notes.xml`, OG images resolve, zero console errors | MED | M | `website/tests/e2e/`; report `docs/status/2026-12-11_06-14_*.md` §f15 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 258 | ◻ OPEN | Stream source seam so no plain test spawns ffmpeg or touches `/dev/video0`; let the browser suite see an online stream and pin the snapshot success path | MED | M | `stream.go`; `stream_test.go`; report `docs/status/2026-12-11_06-14_*.md` §f13 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 259 | ◻ OPEN | Hermetic hidraw transport spec over a FIFO (transport coverage: `Send` 40%, `SendRecv` 19.4%) | MED | M | `hid.go`; report `docs/status/2026-12-11_06-14_*.md` §f23 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 260 | ◻ OPEN | Specs for `parsePTZValues` and `centerCamera` with a scripted commander (coverage 30%/33%) | MED | S | `ptz.go`; report `docs/status/2026-12-11_06-14_*.md` §f24 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 261 | ◻ OPEN | Spec the uevent re-probe branch of `eventLoop` through the `run(sigs)` seam (50%), with `noopUeventListener` as the `newTestDaemon` default | MED | S | `main.go` `run(sigs)`; `uevent.go`; report `docs/status/2026-12-11_06-14_*.md` §f25, f43 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 262 | ◻ OPEN | Second panel browser spec: keyboard shortcuts, offline banner and reconnect flows in a real browser | MED | M | `templates.templ`; `static/app.js`; report `docs/status/2026-12-12_02-33_*.md` §f29 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 263 | ◻ OPEN | Website unit tests for the 404 page, the OpenGraph route and the release-info refresh | MED | M | `website/src/pages/`; report `docs/status/2026-12-12_02-33_*.md` §f30 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 264 | ◻ OPEN | Cap the panel's stream retry storm (13 ffmpeg spawns per page load while the stream is down) | LOW | S | `static/app.js` stream retry; report `docs/status/2026-12-12_02-33_*.md` §f31 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 265 | ◻ OPEN | Triage the 27 oxlint errors in `static/app.js` (`block-scoped-var` on `label`/`fallback`, `no-underscore-dangle` on `__showToast`) and decide whether oxlint is a gate | LOW | S | `static/app.js`; report `docs/status/2026-12-11_06-14_*.md` §f36 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 266 | ◻ OPEN | Run the Ginkgo suites with `-count=3` in CI (they take seconds) to catch order dependence like the buildflow `-shuffle` class | MED | S | `.github/workflows/go-test.yml`; report `docs/status/2026-12-12_02-33_*.md` §f33 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 267 | ◻ OPEN | Formalize the mutation-check script for the parsers (hotplug + PTZ verdicts so far came from throwaway `/tmp` scripts) | MED | M | `uevent_test.go`; `ptz_test.go`; report `docs/status/2026-12-12_02-33_*.md` §f34 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 268 | ◻ OPEN | Firefox and WebKit projects for the website browser suite (Chromium-only today) | LOW | M | `website/playwright.config.ts`; report `docs/status/2026-12-12_02-33_*.md` §f35 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 269 | ◻ OPEN | Release-feed fixes: sort `/release-notes.xml` entries by date and derive `lastBuildDate` from the newest entry; correct the CHANGELOG `0.2.0` date/order anomaly | LOW | S | `config.ts` RSS; `CHANGELOG.md`; report `docs/status/2026-12-11_06-14_*.md` §f27-f28 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 270 | ◻ OPEN | Surface the degraded state on the CLI (`status`/`waybar`/`version` carry nothing about degraded deps today) | MED | M | `degraded.go`; `commands.go`; `waybar.go`; report `docs/status/2026-12-12_02-33_*.md` §f41 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 271 | ◻ OPEN | `declare module "*.astro"` in `website/src/env.d.ts` to drop the `import.meta.glob` workaround in `components.test.ts` | LOW | S | `website/src/env.d.ts`; report `docs/status/2026-12-11_06-14_*.md` §f29 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 272 | 🚫 BLOCKED (cross-repo, SystemNix) | pma push stall: this repo sat 7 commits ahead of origin for 22h (since `6685603`, 2026-12-11 20:14) and the journal shows commits landing with ZERO push lines for 6h across ALL projects (the heuristic-fallback WARNs commit fine; the push step never logs) — CI read-back of the check-latest/docs fixes is blocked on a push landing; check `journalctl -u projects-management-automation` and the SystemNix unit config | MED | S | `git log origin/master..HEAD`; journal 2026-12-12 17:45-18:13; reports `docs/status/2026-12-11_06-14_*.md` §f44, `docs/status/2026-12-12_02-33_*.md` §f42 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 273 | ◻ OPEN | Fuzz-corpus hygiene: add PIXY-shaped netlink corpus fixtures (video+hidraw add/remove), a CI assert that every corpus entry parses (the 6-vs-5 arity mistake failed only locally), review the tolerated sysfs-shape entries, and check `FuzzReadSignals`/`FuzzHandleConfigAndCommit` seeds for the same arity risk | LOW | S | `testdata/fuzz/`; `uevent_spec_test.go`; report `docs/status/2026-12-12_02-33_*.md` §f45-f48 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 274 | ◻ OPEN | Align the CI golangci-lint pin (v2.14.0) with the devShell (v2.15.0) — a config-sensitive v2 linter must not drift between dev and CI | LOW | S | `.github/workflows/go-test.yml` Lint step; report `docs/status/2026-12-11_06-14_*.md` §f32 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 275 | ◻ OPEN | LOW quality backlog: `internal/pixy` errors spec (`Wrap`/`Wrapf`), isolate `TestBreakerStateMetric_MirrorsAccounting` from global OTel gauges, confirm the full-suite Ginkgo time stayed ~13s after the hotplug-spec trim | LOW | S | `internal/pixy/errors.go`; `observability_test.go`; report `docs/status/2026-12-12_02-33_*.md` §f27-f28, f49 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 276 | ◻ OPEN | Docs/process fleet items: add "spec", "journey spec", "browser runner" to `docs/DOMAIN_LANGUAGE.md`; document "one worker builds `website/dist` at a time" in AGENTS.md; trash the throwaway `/tmp` probes (`ueventprobe`, `uevent-scratch-repo`, `pixyd-lifecycle`, `emeet-website-ci-sim`, `root-race-1212.log` once harvested); record the setup-go cache trap + erraudit panic-anchor + verify-wire-formats-live lessons in crush-config `lessons.md` (cross-repo, needs a commit there) | LOW | S | `docs/DOMAIN_LANGUAGE.md`; AGENTS.md; `/tmp`; crush-config repo; reports `docs/status/2026-12-11_06-14_*.md` §f41-f42, `docs/status/2026-12-12_02-33_*.md` §f20-f21, f36-f37, f43 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 277 | ◻ OPEN | Cut the annotated `v0.7.0` tag once master is green AND the hotplug fix is hardware-verified (#247) — owner call, per RELEASING.md | HIGH | S | `RELEASING.md`; CHANGELOG `[Unreleased]` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 278 | ◻ OPEN | Line-by-line review of `uevent_spec_test.go` written by the concurrent session (this session verified it green 20/20 under `-race` but did not re-author-review it) | MED | S | `uevent_spec_test.go`; report `docs/status/2026-12-11_06-14_*.md` §f50 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 279 | ◻ OPEN | Read back all CI jobs after the next push lands and clear the red set (master `Go tests` run 49013576184 failed on the devicetables marker-message specs; the fix is among the unpushed commits) | HIGH | S | `gh run list --branch master`; report `docs/status/2026-12-11_06-14_*.md` §f3 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 280 | ◻ OPEN | Disposition stash@{0} (`WIP on feat/c980-pro`, Nova webcam recognition): apply, rebase, or drop | MED | S | owner decision; `git stash list` |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 281 | ◻ OPEN | Add a subagent git-safety block to AGENTS.md workflow notes (no stash/reset/checkout by delegated agents; three incidents recorded in report §d) | MED | S | AGENTS.md; report `2026-12-05_18-28_*.md` §f38 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 282 | ◻ OPEN | Write the ADR for the default-on update check (phone-home privacy tradeoff, opt-out env) | MED | S | `docs/adr/`; report `2026-11-07_06-37_*.md` §c4 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 283 | ◻ OPEN | Add update-check metrics: `emeet_pixyd_update_available` gauge + last-check timestamp | MED | S | `update.go`, `metrics.go`; report `2026-11-07_06-37_*.md` §c1 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 284 | ◻ OPEN | Persist update-check last-check/verdict in the state dir to dampen crash-loop GitHub hits | MED | S | `update.go`; report `2026-11-07_06-37_*.md` §c2 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 285 | ◻ OPEN | Honor `Retry-After` on 403/429 and add jitter to the update-check ticker | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §c3 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 286 | ◻ OPEN | Pin transition-only update broadcast with a test (`broadcastStateChanged` unpinned) | LOW | S | `update.go:329`; report `2026-11-07_06-37_*.md` §c5 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 287 | ◻ OPEN | Make update-check delay/interval injectable and test the loop cadence (replaces weak `TestUpdateFetchTimeoutIsBounded`) | LOW | S | `update.go:38-39`; report `2026-11-07_06-37_*.md` §c6 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 288 | ◻ OPEN | Document the `withFakeFFmpeg`/`withNoFFmpeg` stream-test pattern in AGENTS.md Testing section | LOW | S | `stream_test.go`; report `2026-12-06_05-10_*.md` §f3 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 289 | ◻ OPEN | Add a slow-tagged 31s SSE stream test proving writes outlive proxies (F4.5; never written) | LOW | M | `-tags=slow`; reports `2026-12-06_05-10_*.md` §f5, `2026-12-05_18-28_*.md` §f8 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 290 | ◻ OPEN | Refresh `docs/review/libs/index.html` with the post-adoption verdicts (still shows pre-adoption ADOPT badges) | LOW | S | FEATURES.md:194 has the truth; report `2026-12-06_05-10_*.md` §f6 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 291 | ◻ OPEN | Add `-shuffle` to the local go-test gate command in AGENTS.md | LOW | S | AGENTS.md Commands; report `2026-12-06_05-10_*.md` §f12 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 292 | ◻ OPEN | Record the 3s datastartest-deadline flaky class in AGENTS.md | LOW | S | `sse_datastartest_test.go:17`; report `2026-12-06_05-10_*.md` §f20 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 293 | ◻ OPEN | Add FEATURES.md rows for immutable static caching and the download CTA (shipped, unrecorded) | LOW | S | CHANGELOG `[Unreleased]`; report `2026-12-06_05-10_*.md` §f27 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 294 | ◻ OPEN | Move the Library Utilization Review FEATURES row out of "Website & Docs" | LOW | S | FEATURES.md §Website & Docs; report `2026-12-05_18-28_*.md` §f14 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 295 | ◻ OPEN | Align `docs/review/libs/go-sse.md` body with its covered-by-datastartest verdict | LOW | S | report `2026-12-05_18-28_*.md` §f24 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 296 | ◻ OPEN | Rewrite libs reports' current-usage sections to post-adoption state (go-datastar.md still describes removed deadline clears) | LOW | M | `handlers.go`; report `2026-12-05_18-28_*.md` §f25 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 297 | ◻ OPEN | Evaluate go-error-family `diagnose.NewRunner(FilesystemRule{})` on state-dir/hidraw startup failures | LOW | S | `errorfamily.go`; report `2026-12-04_17-47_*.md` §f16 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 298 | ◻ OPEN | Run the ten-library utilization review across the other Go services | LOW | L | fleet; report `2026-12-04_17-47_*.md` §f35 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 299 | ◻ OPEN | File the nix-hash-fix placeholder-repair gap upstream at buildflow (verify-before-filing first) | LOW | S | `~/projects/buildflow`; report `2026-11-06_00-12_*.md` §f3 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 300 | ◻ OPEN | Pin the treefmt-excludes/golangci generated-file contract with a test | LOW | S | `flake.nix`, `*.templ`; report `2026-11-06_00-12_*.md` §f7 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 301 | ◻ OPEN | Vendor dprint remote-plugin wasm files into the devShell (prefetch warning) | LOW | S | `flake.nix:314`; report `2026-11-06_00-12_*.md` §f33 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 302 | ◻ OPEN | Add `gh attestation verify` to RELEASING.md §4 and the release footer | LOW | S | RELEASING.md §4; report `2026-11-07_08-31_*.md` §f1 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 303 | ◻ OPEN | Cosign-verify the downloaded bundle in the release smoke job (owner Q3: OIDC-elevated smoke) | LOW | S | `release.yml` smoke; report `2026-11-07_08-31_*.md` §f2 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 304 | ◻ OPEN | Run `gh attestation verify` in the release smoke job (owner Q3) | LOW | S | `release.yml` smoke; report `2026-11-07_08-31_*.md` §f3 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 305 | ◻ OPEN | Smoke-execute the arm64 tarball (checksum-verify + run under qemu/binfmt) | LOW | M | `release.yml` smoke; report `2026-11-07_08-31_*.md` §f4 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 306 | ◻ OPEN | Link the release header CHANGELOG at the tag blob, not master | LOW | S | `.goreleaser.yaml:46`; report `2026-11-07_08-31_*.md` §f5 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 307 | ◻ OPEN | Disposition the odd npm dependabot entry at `directory: /` (no root package.json) | LOW | S | `.github/dependabot.yml`; report `2026-11-07_08-31_*.md` §f29 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 308 | ◻ OPEN | Make same-session ADRs the default for architectural verdicts (standup rule) | LOW | S | `docs/adr/`; report `2026-11-07_06-40_*.md` §f24 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 309 | ◻ OPEN | Pin goreleaser in the flake devShell to match CI's pipeline | LOW | S | `flake.nix`; report `2026-11-07_06-38_*.md` §f21 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 310 | ◻ OPEN | Fix the docs drift `docs-gates freshness --audit-all` names on the next run | MED | M | docs-health ritual; reports `2026-12-06_10-30_*.md` §f28, `2026-11-07_19-29_*.md` §f5 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 311 | ◻ OPEN | Extract vendorHash into one sourced Nix file so `flake.nix` and `package.nix` cannot drift | LOW | S | `flake.nix:98,188`, `package.nix:14`; report `2026-12-06_10-30_*.md` §f30 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 312 | ◻ OPEN | Add lychee and vulnix to the flake devShell so BuildFlow stops running them without project deps | LOW | S | `flake.nix`; report `2026-12-06_10-30_*.md` §f32 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 313 | ◻ OPEN | Raise `datastarTestTimeout` or replace the fixed 3s deadline with a readiness wait for SSE streams | MED | S | `sse_datastartest_test.go:17`; reports `2026-12-06_10-30_*.md` §f35, `2026-12-06_05-10_*.md` §f20 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 314 | ◻ OPEN | Coalesce burst SSE notifications into one trailing re-render in the events handler | MED | M | `handlers.go`; report `2026-12-06_10-30_*.md` §f49 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 315 | ◻ OPEN | Re-run the clone scan at thresholds 4 and 3 and record what sits just under them | LOW | S | art-dupl; report `2026-12-06_00-57_*.md` §f9 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 316 | ◻ OPEN | Split `newFrozenWarnLimiter`/`newSpeedCaptureDaemon` so callers drop the blank identifiers | LOW | S | `ratelimit_test.go:11,49`, `speed_wiring_test.go:99,321`; report `2026-12-06_00-57_*.md` §f7 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 317 | ◻ OPEN | Sweep test files for remaining `d.mu.Lock` state-mutation triples and extract setters | LOW | S | `fake_device_test.go:90`, `pixy_simulator_impl_test.go:702,743`, +3 files; report `2026-12-06_00-57_*.md` §f22 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 318 | ◻ OPEN | Route remaining hand-rolled test HTTP requests through the shared post/get helpers | LOW | S | `motor_cmd_test.go:192`, `sse_test.go:30,375,437`, +3 sites; report `2026-12-06_00-57_*.md` §f23 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 319 | ◻ OPEN | Table-drive the two web preset invalid-name rejection tests | LOW | S | `web_test.go:217,231`; report `2026-12-06_00-57_*.md` §f24 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 320 | ◻ OPEN | Table-drive the simulator circuit-breaker tests (`commitErr` trio) | LOW | S | `pixy_simulator_impl_test.go:695,737,766`; report `2026-12-06_00-57_*.md` §f25 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 321 | ◻ OPEN | Rename `web_audio_test.go` to match its web-status and endpoint-method content | LOW | S | report `2026-12-06_00-57_*.md` §f27 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 322 | ◻ OPEN | Add a test for the litBaseline dark-room retry path, or drop the retry (needs hardware) | LOW | S | `integration_privacy_hardware_test.go:261-272`; report `2026-12-06_00-57_*.md` §f28 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 323 | ◻ OPEN | Recognize the C960 Ultra (`00f1`) once a device owner reports its output (GitHub issue #46) | LOW | S | registry `internal/pixy/model.go`; reports `2026-12-05_14-07_*.md` §f17, `2026-12-04_11-58_*.md` row 13 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 324 | ◻ OPEN | Derive the uevent fuzz seeds' model allowlist from the pixy registry | MED | S | `uevent_fuzz_test.go:16-46`; report `2026-12-05_14-07_*.md` §f25 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 325 | ◻ OPEN | Fold probe_video/probe_hidraw per-model tests into a registry-driven loop | LOW | M | `probe_hidraw_test.go`, `probe_video_test.go`; report `2026-12-05_14-07_*.md` §f26 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 326 | ◻ OPEN | Fix or repo-ify mkdrafts.py so enumeration PRs get distinct commit subjects | LOW | S | `~/.cache/emeet-pixyd/agent/mkdrafts.py`; report `2026-12-05_14-07_*.md` §f31 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 327 | ◻ OPEN | Add the `GOLANGCI_LINT_CACHE=$(mktemp -d)` trustworthiness note to AGENTS.md | LOW | S | report `2026-12-05_14-07_*.md` §f40 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 328 | ◻ OPEN | Run `buildflow --failed-only` once to confirm the templ-drift steps pass (never re-measured) | LOW | S | report `2026-11-07_19-29_*.md` §f1 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 329 | ◻ OPEN | Run nix flake check/vmTest locally once before the next push | LOW | S | report `2026-11-07_19-29_*.md` §f35 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 330 | ◻ OPEN | Set up a recurring job that rebuilds the buildflow binary (freshness advisory recurs) | LOW | M | report `2026-11-07_19-29_*.md` §f37 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 331 | ◻ OPEN | Add a supersession banner to the archived `2026-10-01_05-05` HTML report | LOW | S | `docs/status/archive/2026-10-01_05-05_privacy-trap-race-and-webui-fix-status.html`; report `2026-11-05_21-31_*.md` item 23 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 332 | ◻ OPEN | Write an ADR evaluating Workload Identity Federation to replace the shared Firebase deploy SA key | LOW | M | FIREBASE_DEPLOY_SETUP.md; report `2026-11-05_21-31_*.md` item 45 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 333 | ◻ OPEN | Add `auto` and pan/tilt fields to the Waybar JSON output | LOW | S | `waybar.go:14-22`; report `2026-12-06_21-12_*.md` item 29 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 334 | ◻ OPEN | Consolidate the website radius scale into one token in global.css | LOW | S | `global.css:131,139,162`; report `2026-12-07_02-43_*.md` row 37 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 335 | ◻ OPEN | Add to AGENTS.md that erraudit runs from the system PATH, not `go run` | LOW | S | report `2026-11-07_10-55_*.md` item 33 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 336 | ◻ OPEN | Remove the duplicate camera parameter between `newTestDaemon` and `withCameraState` | LOW | S | `main_test.go:189,260`; report `2026-11-07_10-55_*.md` item 47 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
| 337 | ◻ OPEN | Decide the Spanish UI question; if yes, render the locale in templ, not in the browser | LOW | L | owner decision pending; report `2026-12-06_20-30_*.md` row 24 |
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
---
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
All completed work lives in `CHANGELOG.md` (`[Unreleased]` carries the post-v0.5.0 work; `[0.5.0]` carries the release). Design decisions and open questions live in `ROADMAP.md` — #116 (structured command types), #123 (multi-word preset names), the NixOS `extraProductIds` option, and hint surfacing (#173, shipped) have recommendation ADRs (`docs/adr/2026-09-18_*.md`, `docs/adr/2026-09-28_*.md`) awaiting Lars's decision.
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |

| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
> Historical ranked backlogs (e.g. `docs/status/archive/2026-09-19_14-00_harvest-and-fix-on-sight-sweep.md` §f) are fully harvested into this file + ROADMAP; the reports themselves are annotated and archived.
| 338 | ◻ OPEN | Adopt a seed-swept `-shuffle` battery (50 seeds) as the standard test-change verification | LOW | S | report `2026-11-06_00-12_*.md` §f6 |
| 339 | ◻ OPEN | Run `buildflow doctor --verbose` and disposition the 9 unavailable tools | LOW | S | report `2026-11-06_00-12_*.md` §f8 |
| 340 | ◻ OPEN | Add a privacy/supply-chain note on the update check's outbound GitHub call to SECURITY.md | LOW | S | `SECURITY.md`; report `2026-11-07_06-37_*.md` §f8 |
| 341 | ◻ OPEN | Test `fetchLatestReleaseFeed`/`fetchReleaseCompare` wrappers directly (today only via URL-taking paths) | LOW | S | `update.go`; report `2026-11-07_06-37_*.md` §f27 |
| 342 | ◻ OPEN | Revisit update-check default-ON vs opt-IN after real-world usage | LOW | S | owner decision; report `2026-11-07_06-37_*.md` §f28 |
| 343 | ◻ OPEN | Add the quick-start.mdx binary-download fast path | LOW | S | website quick-start; report `2026-11-07_08-31_*.md` row 11 |
| 344 | ◻ OPEN | Cut v0.7.0-rc.1 once to exercise `prerelease: auto` end to end | LOW | S | `.goreleaser.yaml`; report `2026-11-07_08-31_*.md` row 21 |
| 345 | ◻ OPEN | Verify the first dependabot github-actions PR against the SHA+comment convention | LOW | S | report `2026-11-07_08-31_*.md` row 23 |
| 346 | ◻ OPEN | Re-review go-htmx once it carries a tag | LOW | S | `docs/review/libs/go-htmx.md`; report `2026-12-04_17-47_*.md` §f42 |
| 347 | ◻ OPEN | Re-review go-etag only on a non-loopback deployment | LOW | S | `docs/review/libs/go-etag.md`; report `2026-12-04_17-47_*.md` §f47 |
| 348 | ◻ OPEN | Migrate `failfast_test.go` family assertions to `errorfamilytest` (update_test.go already migrated) | LOW | S | report `2026-12-05_18-28_*.md` §f4 |
| 349 | ◻ OPEN | Verify rows #202, #205, #172, #203, #148, #176, #183 are still open and classify (M26) | LOW | M | TODO_LIST sweep; report `2026-12-05_18-28_*.md` §f28 |
| 350 | ◻ OPEN | Evaluate `errorfamily.IsRetryable` for the `acceptUnixLoop` retry logging in `socket.go` | LOW | S | report `2026-12-05_18-28_*.md` §f45 |
| 351 | ◻ OPEN | CI fuzz step: add `-run '^$'` so each fuzz target stops re-running the whole suite first | LOW | S | `go-test.yml` Fuzz step; report `2026-12-06_10-30_*.md` §f34 |
