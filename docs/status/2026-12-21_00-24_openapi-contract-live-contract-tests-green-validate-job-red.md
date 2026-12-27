# Status: OpenAPI 3.1 contract for the HTTP API - shipped, live and pinned; one CI job red that is not this work

- **Report time:** 2026-12-21 00:24 CET (Monday)
- **HEAD at report time:** `bacc7d5` (`git rev-parse --short HEAD`; `master` equals `origin/master`; working tree clean before this report was written)
- **Session covered:** 2026-12-19 about 12:30 (first commit of the session `be35e57` at 12:53) to 2026-12-21 00:24, with one context compaction and one interruption for length
- **Task:** community user Tin asked for a proper interface contract so that he can build an application against it and run contract-driven consumer testing. Lars: "Build him a fully generated and well tested OpenAPI documentation!", plus two questions about `httputil` (answered below).

## Scope line

**Verified in this session, with fresh command output** (every log named below lives in `/home/lars/.cache/emeet-openapi/`):

| What | Command or artifact | Result |
| --- | --- | --- |
| Whole-module race suite on the HEAD tree, 2026-12-21 00:15 | `GOWORK=off go test -race -count=1 ./...` (`re-race.log`) | `ok` for the root package, `internal/devicetables`, `internal/pixy` |
| Lint, whole module, devShell | `nix develop --command bash -c 'GOWORK=off golangci-lint run --timeout 30m ./...'` (`re-lint.log`) | `0 issues.` |
| Error-construction gate | `GOWORK=off erraudit ./... --type-aware --enforce-go-error-family --enforce-samber-oops --enforce-generic-return` (`re-lint.log`) | exit 0, `Total Violations: 0` (`final.log`, 2026-12-20) |
| Nix build of the daemon on HEAD | `nix build .#emeet-pixyd --no-link` (`re-nix.log`) | exit 0 |
| Hermetic format check on HEAD | `nix build .#checks.x86_64-linux.format --no-link` (`re-nix.log`) | exit 0 |
| Flake evaluation | `nix flake check --no-build` (`flake-check.log`, 2026-12-20 17:40, before the other session's `flake.lock` bump) | `all checks passed!` |
| Website on the bumped dependencies | `pnpm install --frozen-lockfile`, `check:drift`, `tsc -p . --noEmit`, `astro build` + CSP fix, `html-validate dist`, `vitest run` (`re-website.log`) | exit 0; `check-drift all-source: OK (173 checked)`, `check-drift links: OK (898 checked)`, 26 pages built, 182 tests passed |
| Web UI unit suite | `tests/webui`: `pnpm install --frozen-lockfile && pnpm test` (`re-webui.log`) | 90 tests passed |
| Real built binary | the nix-built daemon started with the device nodes hidden (user namespace, tmpfs over `/sys/class/video4linux` and `/sys/class/hidraw`), 22 HTTP and CLI probes (`smoke/smoke.py`, `smoke/daemon.log`) | 20 passed on the first run; 2 were wrong expectations of mine, re-checked and explained (see d) |
| Live deployment | `https://emeet-pixyd.lars.software/openapi.json` downloaded at 00:20 CET, `cmp` with `website/public/openapi.json` | byte-identical, sha256 `711d323e3605a48e...`; page, JSON and YAML all answer 200 |
| CI on `bacc7d5` | `gh run view` on runs 50675359436 (Go tests), 50675359349 (Website build), 50675359375 (Nix) | `test` job success, `validate` job failure; website `build`, `lint-workflows`, `deploy` success; Nix `build` success |
| Contract facts | read from `website/public/openapi.json` | `openapi: 3.1.0`, 32 paths, 32 operations, every one with an `operationId`, 16 schemas, 7 tags, 87 documented error responses all with an example, 1 of 32 success responses with an example; JSON 97,110 bytes, YAML 72,094 bytes |

**NOT verified here:**

- The Playwright browser suites did not run on this host (no Chromium). They ran in the `Website build` workflow, which is green on `bacc7d5`.
- The API was never exercised against the real camera. Every API test runs on the simulator, and the smoke daemon had the device hidden. No test in this session sent a byte to the hardware.
- No client generator or contract tool was ever run against the document (openapi-generator, oasdiff, Swagger UI, Scalar, Stoplight). Validity is proven against both official meta-schemas and by the project's own validator, nothing more.
- `nix flake check` was not rerun after the other session's `flake.lock` bump at 21:16; only `nix build` and the format check were.
- The failing `pull_request` runs on `307c7da` (15:46) were not investigated.
- Whether the reference page is reachable from the site search and from `llms.txt` was not checked.
- Everything before the context compaction (the CI baseline repair, the first design steps) rests on the compaction summary and on the commit hashes, which I re-read with `git show --stat`, not on rerun commands.
- The fuzz loop, govulncheck and the coverage floor ran only in CI. The `test` job that contains them is green on `bacc7d5`.

## Lars's two httputil questions (final answers)

- **Do we already use `/home/lars/projects/httputil`?** Yes. `github.com/larsartmann/httputil v1.9.1` provides recovery, request id, logging and security headers through `newHTTPMiddlewareStack` in `http.go`. That stack is unchanged and sits outside the router.
- **What would it recommend?** Its own guide `docs/integrations/huma.md` (read in the local checkout at `82ba055`): compose with Huma v2 on the same `http.ServeMux` through the `humago` adapter, because Huma "deliberately ships no middleware" and generates OpenAPI 3.1 from the types, while httputil "operates outside the router". httputil has no OpenAPI generator of its own. That is exactly what was built.

## a) FULLY DONE

| # | What was done | Evidence | Files |
| --- | --- | --- | --- |
| 1 | JSON API under `/api/*` on the same `ServeMux` as the web UI (Huma v2.40.0 through `humago`); the panel's own DataStar transport moved to `/ui/*` | race suite green; CI `test` job green on `bacc7d5`; the built binary's page references `/ui/*` only | `api.go`, `api_types.go`, `handlers.go`, `http.go`, `templates.templ`, `static/app.js` |
| 2 | Every error is an RFC 9457 problem body with `code`, `family` and a located `errors[]` list, Huma's own errors included; a missing device always answers 503 `device.not_found` | `api_test.go`, `api_contract_test.go`; real binary: 503, 422, 415, 400, 404, 405 with `Allow` | `api_errors.go` |
| 3 | OpenAPI 3.1 document served at `/openapi.json` and `/openapi.yaml`, generated from the code and committed | live file byte-identical to `website/public/openapi.json` | `openapi.go`, `website/public/openapi.{json,yaml}` |
| 4 | Reference page whose tables and examples are generated from real captured responses | `TestOpenAPI_ReferencePageSectionsAreCurrent`; website build green | `api_docs_test.go`, `website/src/content/docs/reference/http-api.mdx` |
| 5 | Contract pins: both official meta-schemas, routes equal the document, every real response validated against the document, validator teeth, offline 503 examples equal real answers, ranges and enums equal the hardware and the domain, deterministic rendering, MDX-safe page, one registration seam | `openapi_test.go`, `api_contract_test.go`, `testdata/openapi-3.1-schema-*.json` | - |
| 6 | Coded errors for API-reachable failures (`preset.not_found` with 404, `preset.no_hardware_slot`); every command reports its real label | `errors.go`, `commands.go` | - |
| 7 | CI baseline repaired (the test job had been red since 2026-12-17): nil HID panic guard in `queryHIDState`, presence-only probe results, reconcile only on a presence change, stale tests repaired | commits `be35e57`, `64fc227`, `9685154`, `dab4f7b`, `3713c12` (2026-12-19) | `hid.go`, `probe.go`, `auto.go`, three test files |
| 8 | Error-construction gate back to 0 (five findings fixed), lint 0, `vendorHash` updated in both nix files after `go mod tidy` | `final.log`, `re-lint.log`, `re-nix.log` | `http.go`, `stream.go`, `device.go`, `api_errors.go`, `openapi.go`, `flake.nix`, `package.nix` |
| 9 | Docs: changelog `[Unreleased]` (2 added, 3 changed with 2 breaking notes, 1 fixed), feature row and summary, README, AGENTS.md (rows, the 9-rule behaviour bullet, testing, gotchas, corrected environment variable names), domain language (5 new terms, stale references fixed), website guides | `TestFeaturesSummary_MatchesRows`, `TestChangelog_ReleaseHeadingsAreDateOrdered`, `check:drift` green | `CHANGELOG.md`, `FEATURES.md`, `README.md`, `AGENTS.md`, `docs/DOMAIN_LANGUAGE.md`, four website pages |
| 10 | Follow-ups tracked: `#369` release-versioned contract, `#370` interactive explorer (owner decision), `#371` CLI exit status | `TODO_LIST.md` rows 217 to 219 | `TODO_LIST.md` |

## b) PARTIALLY DONE

| # | What works now | What is missing | Blocker | Effort |
| --- | --- | --- | --- | --- |
| 1 | Every documented error response (87) carries an example that a test proves to be a real answer | Only 1 of 32 success responses carries an `example` in the document. The real success payloads exist only on the reference page, so a client generator or a mock server gets no success sample | none | M |
| 2 | The contract is live and valid | `info.version` of the published copy is `dev` (website) or a git SHA (flake builds). Only a tag build carries `X.Y.Z` (`#369`) | needs a release to be cut | M |
| 3 | The Go `test` job, the website workflow and the Nix workflow are green on HEAD | The `validate` job of the same workflow is red, so every push still shows a failed "Go tests" workflow | not my file: the packaging session owns `.github/workflows/go-test.yml` | S for them |
| 4 | CLI error text carries the family and code (`[rejection:preset.not_found]`) | The CLI still exits 0 for a failed command, so a script cannot detect failure (`#371`) | needs a decision on the socket protocol | M |
| 5 | The generator, the page and the tests are complete and documented | No decision record exists for "JSON API generated from code, panel transport private" and the breaking `/ui/*` move (newest ADR is 2026-12-04) | none | S |

## c) NOT STARTED

| # | What is planned or clearly wanted | Why it has not started | Still wanted? |
| --- | --- | --- | --- |
| 1 | A contract compatibility gate in CI (`oasdiff breaking` against the last released document) | idea came at the end of the session; it is the piece that makes consumer-driven testing safe over time | yes, my top recommendation |
| 2 | A generator compatibility check in CI (generate two or three clients into a scratch directory and compile them) | not thought of before the self-review | yes |
| 3 | An interactive API explorer on the docs site | owner decision `#370` | Lars decides |
| 4 | CSRF protection | owner decision `#210`, blocked; deliberately not added | Lars decides |
| 5 | A public machine-readable status stream under `/api/*` (today an API client must poll `/api/status`; the only stream is the panel-private `/ui/events`) | not requested; it changes the contract | Lars decides |
| 6 | An API versioning and deprecation policy (paths are unversioned) | not requested | needs a decision, see g) |
| 7 | Hardware integration tests for the API (`-tags=integration`) | no hardware test was in scope and none was run | yes |
| 8 | Client quickstarts per language on the reference page (the page has shell examples only) | time | yes |
| 9 | Correct content types for the hosted contract files (the site answers `application/json` and `text/yaml`; the daemon answers the OpenAPI media types) | noticed at 00:22 while checking the live URLs | yes, small |
| 10 | An `emeet-pixyd openapi` command that prints the document of the installed version to stdout | idea of the self-review: useful for a user who cannot reach the port | yes |

## d) TOTALLY FUCKED UP

| # | What is broken or wrong | Severity | Root cause | Mitigation |
| --- | --- | --- | --- | --- |
| 1 | The `validate` job fails on every push to `master` (`bacc7d5`, `87d9242`) at the step "Run the arm binaries under qemu-user": `E: Package 'qemu-user-static' has no installation candidate` | medium: users are not blocked, but the red workflow hides new regressions | the packaging session's step installs a package name that the Ubuntu runner only provides as a virtual package (`qemu-user-binfmt`, `qemu-user-binfmt-hwe`) | install `qemu-user-binfmt` in `.github/workflows/go-test.yml`; I did not touch that file |
| 2 | The CLI has always exited 0 for a failed command (`preset load nope` and an offline `track` both exit 0, seen live on the built binary) | medium for scripts, low for humans: the error text is correct | the socket protocol answers with text only; the client prints it and returns | `#371` |
| 3 | CI had been red from 2026-12-17 until this session started (a nil device panicked in `queryHIDState`, the daemon reconciled on every tick, several tests were stale) | was high: three days without a working test signal | fixed in this session (`be35e57` to `3713c12`), noted in the changelog | done |
| 4 | My own mistakes in this session, each caught and fixed, listed so they are not repeated | low, no damage | see the self-review below | done |

Nothing was lost, nothing unrecoverable happened, and no test touched the hardware. The one side effect worth naming: my first smoke daemon ignored the port I set (wrong variable name) and tried to bind `8090`, the port of the running production daemon. The bind failed and the test daemon stayed degraded until I stopped it; the production daemon was not affected. With a free port, a test daemon would have taken the default port.

## Self-review: what I forgot, what I could have done better

**What I forgot while working (all caught later in the session):**

1. I wrote a false sentence into the changelog ("and exit with the rejection exit code"). The CLI has never done that. I noticed it only when the real binary answered and I checked the exit status by hand.
2. I copied a stale environment variable name (`WEB_ADDR`) out of AGENTS.md into the generated server description and into the reference page. Only `EMEET_PIXYD_WEB_ADDR` exists. The built binary disagreed, which is how I found it.
3. The generated page broke the website build: MDX read `<area>` in a table cell as a JSX tag. The Go drift tests called the page current because they only compare text. I ran the website build late, as the last step.
4. The error-construction gate stood at five findings and lint needed two more rounds, because I ran those gates at the end instead of after each step.
5. One erraudit run used a mistyped flag, exited 75 with an eight-line log, and looked clean until I read the log. One `gh run view --job` call used a job id I had guessed instead of resolved (404).
6. AGENTS.md now carries the MDX gotcha (added while writing this report). Before that the knowledge lived only in a test.

**What I could have done better:**

- Run the complete gate battery (race suite, lint, erraudit, website build) after every step. Three late findings would have surfaced at the moment they were made.
- Verify every user-facing claim against the delivering artifact, not against the code. The real-binary smoke test found two documentation errors that no test could find, and it took two minutes.
- Write the status report and update the TODO list at milestones. The session compacted once at 331 messages and was then cut for length; the first half of its evidence now lives in a summary and in log files.
- Escape generated Markdown for the target dialect the first time. A generator that writes MDX must own MDX's rules.

**What I could still improve in the work itself:**

- Put real success examples into the document (b1). A contract with 87 error examples and one success example is valid, not friendly.
- Add the compatibility gate and the generator check (c1, c2). A valid contract that breaks silently on the next change is not a basis for consumer-driven testing.
- Write the ADR for the API decision and the `/ui/*` move (b5).
- Make the smoke test a repeatable script in the repository instead of a file in my cache directory.

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Suggested fix |
| --- | --- | --- | --- |
| 1 | Gates run at the end of a long step chain | late surprises, three fix rounds at the end of this session | run lint, erraudit and the website build in the same step that writes the code or the generated page |
| 2 | The real binary is never started by a test | documentation errors survive every unit test | add a script that starts the built binary with the device nodes hidden and probes the endpoints (it exists as `smoke/smoke.py` in my cache) |
| 3 | Documentation can name environment variables that the daemon does not read | one such name survived in AGENTS.md for weeks and was copied into a generated document | a drift test: every `EMEET_PIXYD_*` name in README, AGENTS.md, the docs and the man page must appear in `internal/pixy/config.go` (the repo already has such a test for CLI words) |
| 4 | Two sessions work in one repository and the auto-commit daemon commits both under `chore: auto-commit N changed file(s)` | 104 such commits in the session window, none attributable to a task | keep a per-session log that maps changes to commits (this report does it for this session), or let the daemon name files in the message |
| 5 | A concurrent session's untracked file can break `go test` and `go generate` for everyone else | my generator failed twice; I had to work on isolated tree copies | untracked work-in-progress files that do not compile should stay out of the shared tree, or the build tag `ignore` should guard them |
| 6 | The generated page's validity for MDX is proven only by the website build | the Go side said "current" while the site build was red | the new `TestOpenAPI_ReferencePageIsMDXSafe` is a cheap proxy; compile the page with `@mdx-js/mdx` in the generator step for the real proof |
| 7 | Long sessions compact and lose their evidence | this session lost 331 messages to a summary | write `docs/status/` snapshots every few hours of work and keep logs under `~/.cache/<topic>/` (which made today's re-verification cheap) |
| 8 | The hosted contract files answer generic media types | a tool that negotiates on `Content-Type` may refuse them | set `Content-Type` headers for `openapi.json` and `openapi.yaml` in `website/firebase.json` |

## f) Things to get done next (ranked by impact)

| # | Task | Impact | Effort | Category | Note |
| --- | --- | --- | --- | --- | --- |
| 1 | Repair the `validate` CI job: install `qemu-user-binfmt` instead of `qemu-user-static` in `.github/workflows/go-test.yml` | Critical | S | Bug | packaging session's file |
| 2 | Embed real success examples for the 2xx response of all 32 operations and pin each to a simulator answer (extend `TestOpenAPI_OfflineExamplesAreRealAnswers` to successes) | Critical | M | Feature | makes the contract usable for generators and consumer tests |
| 3 | Add a contract compatibility gate: `oasdiff breaking --fail-on ERR` between the last released document and the head document, in the Go test workflow | High | M | Quality | protects every existing client |
| 4 | Prove generator compatibility in CI: generate `typescript-fetch`, `go` and `python` clients into a scratch directory and compile them | High | M | Quality | a document can be valid and still break a generator |
| 5 | Cut the next release so the published contract carries a version (`#369`): curate `[Unreleased]`, date the heading in the commit before the tag, add the `packaging/changelog.yaml` and metainfo entries | High | M | Release | coordinate with the packaging session |
| 6 | Write the ADR: JSON API generated from code with Huma, panel transport private under `/ui/*`, problem bodies, unversioned paths | High | S | Documentation | none exists |
| 7 | Decide and build CSRF protection (`#210`) | High | M | Feature | owner decision |
| 8 | Hardware integration tests for the API under `-tags=integration`: drive mode, PTZ and snapshot against the wired camera and validate every answer against the document | High | M | Quality | the API has never met the hardware |
| 9 | Give the CLI a non-zero exit status for failed commands (`#371`) | Medium | M | Bug | needs the protocol decision |
| 10 | Decide whether an interactive API explorer belongs on the docs site (`#370`) | Medium | S | Feature | owner decision |
| 11 | Add an `emeet-pixyd openapi` command that prints the installed version's document to stdout | Medium | S | Feature | helps users who cannot reach the port |
| 12 | Decide on a public status event stream under `/api/*` (SSE with JSON snapshots) so clients stop polling | Medium | M | Feature | owner decision |
| 13 | Decide on API versioning: unversioned paths with an additive-only rule, or `/api/v1/` now | Medium | S | Documentation | see g) |
| 14 | Turn the smoke test into a repository script: built binary, device hidden, 22 probes, served document compared with the committed one | Medium | M | Quality | currently only in my cache |
| 15 | Environment variable drift test: every `EMEET_PIXYD_*` name in the docs must be read by `internal/pixy/config.go` | Medium | S | Quality | would have caught the `WEB_ADDR` error |
| 16 | Client quickstarts on the reference page: one snippet each for `typescript-fetch`, `go` and `python` against the live daemon | Medium | S | Documentation | the page has shell examples only |
| 17 | Compile the generated page with `@mdx-js/mdx` inside the generator step | Medium | S | Quality | the real MDX proof |
| 18 | Set `Content-Type: application/openapi+json` and `application/openapi+yaml` for the hosted contract files in `website/firebase.json` | Low | S | Feature | site answers generic types today |
| 19 | Report function-level coverage of `api.go`, `api_errors.go` and `openapi.go` and close the gaps | Medium | S | Quality | the 80 percent floor is global |
| 20 | Add a Playwright spec for the reference page: tables render, code copy buttons work, the contract links answer 200 | Low | S | Quality | none exists |
| 21 | Add a Go test that pins which `/api/*` paths `static/app.js` may call (today `/api/stream` and `/api/snapshot`) so the panel never grows a dependency on the public API | Low | S | Quality | checked by hand this session |
| 22 | Document in the reference page that `operationId` values are part of the contract (generators name functions after them) | Low | S | Documentation | one sentence under Conventions |
| 23 | Confirm that the media endpoints send no cross-origin readable headers (`security_headers_config`) and say so on the security page | Low | S | Quality | not checked this session |
| 24 | Evaluate response compression for `/openapi.json` and `/api/status` through httputil's `compress` (must not touch SSE and MJPEG) | Low | S | Feature | 97 KB uncompressed on loopback today |
| 25 | Harvest this list into `TODO_LIST.md` and `ROADMAP.md` (docs-health HARVEST); rows `#210`, `#369`, `#370`, `#371` exist already | Medium | S | Documentation | waiting for the word |
| 26 | Check that the site search and `llms.txt` find the reference page | Low | S | Documentation | not verified |
| 27 | Keep the status report cadence: 8 live reports in `docs/status/` now, the archive threshold is 15 | Low | S | Documentation | none due |
| 28 | A first-party Go client package for the API (generated or hand-written) so NixOS users and scripts share one client **→ routed to ROADMAP.md, the "A first-party Go client package for the JSON API" row** | Low | L | Feature | roadmap fuel |
| 29 | Re-run `nix flake check` after the other session's `flake.lock` bump | Low | S | Quality | CI's Nix workflow was green on `bacc7d5` |
~~| 30 | Investigate the failed `pull_request` runs on `307c7da` | Low | S | Bug | not mine, unknown cause |~~ done at `2fb39e8`, `aa25fdb`, `307c7da`

## g) Questions I cannot answer myself

1. **Versioning.** Should the public paths stay unversioned (`/api/...`) under an additive-only rule that a compatibility gate enforces, or do you want `/api/v1/` now, before Tin's application is built on it? Renaming later breaks every generated client, and the appetite for a versioned prefix is yours. I can build either; I recommend unversioned plus the gate, because the API has had no external consumer until now.
2. **Remote exposure.** The API binds loopback, has no authentication and no CSRF guard. Is consuming it on `127.0.0.1` the intended model for application developers like Tin, or should the roadmap include an authentication layer for containers and VMs (where the application may not share the host's loopback)? That answer changes the contract (`securitySchemes`) and decides `#210` and `#370`.
3. **The next release.** Both the API and the packaging session's native packages sit in the same `[Unreleased]` section, and the `validate` job is red on their step. Do you cut the tag once that job is green, or should I prepare the release (curate the changelog, date the heading, add the `packaging/changelog.yaml` and metainfo entries) and leave the tag to you?

## Harvest note

Section f) is not yet in `TODO_LIST.md` or `ROADMAP.md`. Rows `#210`, `#369`, `#370` and `#371` cover items 5, 7, 9 and 10. The other 26 items wait for the word, then docs-health HARVEST routes them.
