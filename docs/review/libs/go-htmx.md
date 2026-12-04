# Library review: go-htmx

**Verdict: DO NOT ADOPT.** emeet-pixyd deliberately removed HTMX (and `cqrs-htmx/v2`) in favor of DataStar on 2026-08-02, and nothing in `go-htmx` serves a DataStar UI. Adopting it would be a regression to a stack the project already left. The only adjacent gap (an unpinned, reformatted `static/datastar.js` with no checksum test) belongs to the sibling module `github.com/larsartmann/go-datastar/static`, not to this library.

## Versions reviewed

| Item                          | Value                                                                      |
| ----------------------------- | -------------------------------------------------------------------------- |
| Review date                   | 2026-12-04                                                                 |
| Consumer commit (emeet-pixyd) | `fa6807a`                                                                  |
| Consumer dependency version   | None. `go.mod` does not require `go-htmx` root, `/static` or `/htmxtest`.  |
| Library module                | `github.com/larsartmann/go-htmx` (no `/vN` suffix), `go 1.27`               |
| Library version               | **untagged**. `git tag --list` is empty; commit `34027cc0fc4b`, 2026-12-04 14:25:24 +0100, branch `master`. README claims "release `v0.1.0`" but no tag exists and TODO_LIST still lists the tag cut and the GitHub repo creation (O1) as open. Not resolvable from the module proxy. |
| `github.com/larsartmann/go-htmx/static` | Untagged (`git tag --list 'static/*'` empty in this repo; go.mod path has no `/vN`). Embedded runtime versions: htmx 2.0.11, htmx 4.0.1, ext/sse 2.2.4, ext/idiomorph 0.8.0. |
| `github.com/larsartmann/go-htmx/htmxtest` | Untagged. `htmxtest/go.mod` requires the root as `v0.0.0` via a directory `replace`. |
| `static/v0.8.0`, `v0.7.0`, `v0.6.1` | Tags seen on a different checkout during this review (the go-datastar repo also owns a `static` module). They are NOT go-htmx tags and must not be cited as such. |

Note: the library is pre-release. Its own TODO_LIST reports unrun `govulncheck`/`gitleaks`, an unreviewed port against `cqrs-htmx/v4/htmx`, and an undecided `Render` contract.

## Library surface

| Module path                                 | Latest tag | Purpose                                                                      | Consumer status      |
| ------------------------------------------- | ---------- | ---------------------------------------------------------------------------- | -------------------- |
| `github.com/larsartmann/go-htmx`            | untagged   | HTMX request facts (`ParseRequest`, `Hx-*` headers), `Response` builder (`Hx-Trigger`, `Hx-Redirect`, ...), `Render` page/fragment seam, `ErrorHandler` contract, asset handlers (`ScriptHandler`, `AssetETag`, `ServeAsset`) | DO NOT ADOPT         |
| `github.com/larsartmann/go-htmx/static`    | untagged   | Zero-dependency embedded `htmx.min.js` 2.0.11, `htmx4.min.js` 4.0.1, SSE and idiomorph extensions, with sha256 pin tests | DO NOT ADOPT (N/A)   |
| `github.com/larsartmann/go-htmx/htmxtest`  | untagged   | Test kit: `Request`/`WithTarget` factories, `Record`, `AssertBody`/`AssertTrigger`/`AssertRedirect`/`AssertScope` for `Hx-*` headers | DO NOT ADOPT (N/A)   |

## Current usage in emeet-pixyd

### History of HTMX use

- v0.1.0: HTMX web UI introduced (`CHANGELOG.md:236`).
- v0.4.0 (2026-09-17 section, commits on 2026-08-02): two breaking changes. `CHANGELOG.md:157`: `cqrs-htmx/v2` removed, ~30 transitive dependencies eliminated, SSE and HTTP helpers reimplemented locally in `sse.go`; htmx.js embedded directly. `CHANGELOG.md:156`: "Replaced HTMX v2.0.9 with DataStar v1.0.2 (`datastar-go` SDK v1.2.2). All `hx-*` attributes converted to `data-*` attributes. Action handlers now return SSE patches (`PatchElementTempl`) instead of HTML fragments"; ~275 lines of custom JS deleted. `CHANGELOG.md:198` records the dependency addition. Migration commit: `4dea0ff` (2026-08-02, "refactor(web): migrate SSE layer to datastar framework").
- `AGENTS.md:184` lists `datastar-go` as the SSE/UI framework that replaced HTMX and cqrs-htmx.

### Remaining `htmx` references in code

- Zero in `*.go`, `*.templ`, `static/*.js`, `website/src`. Only a stale architecture diagram label (`docs/architecture-understanding/2026-05-03_02-38_current.d2:188`, "HTTP + HTMX") and prose history in `CHANGELOG.md:145`, `:187`, `:236`.

### Current DataStar usage

- SDK import: `handlers.go:20` (`github.com/starfederation/datastar-go/datastar` v1.2.2).
- SSE generator and element patching: `handlers.go:260`, `:264`, `:281`, `:289-290` (`PatchElementTempl(statusPanel(...))`).
- Toasts via `ExecuteScript`: `handlers.go:299`, `:313`.
- Signal reads: `handlers.go:400`, `:557` (`datastar.ReadSignals`); signal patches `handlers.go:424` (`MarshalAndPatchSignals`).
- Persistent SSE endpoint: `handlers.go:485` (`GET /api/events`), `templates.templ:90` (`data-init="@get('/api/events', {openWhenHidden: true})"`). 19 `data-on:` actions in `templates.templ`.
- Runtime: `templates.templ:142` loads `/static/datastar.js?v=<buildVersion>`; served by `handlers.go:482` with `Cache-Control: public, max-age=604800` (`middleware.go:17`).
- Patterns documented in `AGENTS.md:125-139`.

### Asset provenance finding (not go-htmx, but relevant)

- `static/datastar.js` is 56,330 bytes, 1,960 lines, header comment "Datastar v1.0.2", sha256 `4df1f98a...`. It was reformatted by commit `a2977cf` ("chore: reformat datastar.js", 2026-08-02), so it is no longer byte-identical to upstream and has no checksum test.
- The proper source exists: `/home/lars/projects/go-datastar/static` (module `github.com/larsartmann/go-datastar/static`) embeds upstream v1.0.4 verbatim (33,553 bytes, sha256 `727844ad...`), exports `Bytes()` and `Version`, and pins the sha256 in `static/checksum_test.go`. `fetch-bundle.sh` documents the upgrade ritual.

## Gaps and opportunities

| What | Why it matters (or not) | Proposed change | Effort | Risk | Priority |
| ---- | ----------------------- | --------------- | ------ | ---- | -------- |
| Adopt go-htmx root (request facts, response builder, render seam, error contract) | Not applicable. The UI sends no `Hx-Request` and reads no `Hx-*` headers; every interaction is a DataStar `@post` returning an SSE patch. Adopting would mean converting 19 `data-on:` actions and the SSE layer back to HTMX fragments, reversing the documented wins in `CHANGELOG.md:156` (smaller patches, ~275 fewer JS lines, fewer dependencies). It also conflicts with `ROADMAP.md:135` (errors must be HTTP 200 + patch, not the 4xx/5xx `ErrorHandler` contract). | None | L (and a regression) | High | WONT |
| Adopt go-htmx/static | Not applicable. It embeds htmx runtimes and the htmx SSE extension, which the daemon does not run. The daemon's morphing is built into DataStar. | None | S | High (dead weight, second runtime) | WONT |
| Adopt go-htmx/htmxtest | Not applicable. `WithTarget`, `AssertTrigger`, `AssertRedirect`, `AssertScope` assert `Hx-*` headers that DataStar handlers never emit. The existing tests (`handlers_test.go`, `web_test.go`, `sse_test.go`, `datastar_fuzz_test.go`, `web_golden_test.go`) already cover SSE output, signal decoding and panel HTML. The one transferable pattern, request factories plus recorder plus body assertions, is ~30 lines of stdlib and already exists in the consumer's test helpers. | None | S | Low but zero value | WONT |
| Generic asset handler (`AssetETag`, `ServeAsset`, `AssetFromFS` in go-htmx root) | The library does ship framework-neutral byte serving with content-hash ETag, HEAD, 405 with `Allow`, and Range support. The daemon's `cachingFS` wrapper (`handlers.go:482`) is a plain `http.FileServer` with a 7-day max-age plus `?v=`. This is a marginal improvement and would pull an untagged HTMX module into a non-HTMX daemon for one helper. Not worth it. | None | S | Low | WONT |
| Unpinned, reformatted `static/datastar.js` (v1.0.2, two minor versions behind 1.0.4, no checksum test, 68 percent larger than the minified upstream) | Real gap, but it belongs to `go-datastar/static`, not go-htmx. Adopting `github.com/larsartmann/go-datastar/static` would give a verbatim upstream bundle, `static.Version` for the `?v=` query, and a CI-enforced sha256. It also means the served bytes match what the v1.2.2 SDK wire format is tested against. | Evaluate `go get github.com/larsartmann/go-datastar/static` (check its latest tag first), serve `static.Bytes()` at `GET /static/datastar.js`, drop the local file, add `renovate` bump. Note: `go-datastar/static` declares `go 1.26`, fine for this `go 1.27` module; the consumer keeps `starfederation/datastar-go` as SDK. | M | Medium: runtime 1.0.2 to 1.0.4 jump needs a manual browser pass (sliders, toasts, SSE indicator); must re-sync `vendorHash` in `flake.nix` and `package.nix` (AGENTS.md:144). | P2 |
| Add a checksum pin for the local `static/datastar.js` (if the module above is not adopted) | Cheap guard against silent asset drift while the file stays vendored. | Add `static_test.go` with a sha256 constant. | S | None | P3 |
| Stale "HTTP + HTMX" label in the architecture diagram | Documentation drift only. | Edit `docs/architecture-understanding/2026-05-03_02-38_current.d2:188` and regenerate. | S | None | P3 |

## Recommendation

1. Do not adopt `github.com/larsartmann/go-htmx`, `/static`, or `/htmxtest`. No `go.mod` change.
2. (P2, separate decision, not go-htmx) Evaluate `github.com/larsartmann/go-datastar/static` as the source of `datastar.js` in place of the reformatted v1.0.2 file in `static/`.
3. (P3) If item 2 is declined, add a sha256 pin test for `static/datastar.js`.
4. (P3) Fix the "HTTP + HTMX" label at `docs/architecture-understanding/2026-05-03_02-38_current.d2:188`.

Re-review trigger: emeet-pixyd decides to leave DataStar for HTMX, or go-htmx adds a DataStar-compatible asset/test module, or go-htmx publishes its first tag and the daemon needs a generic embedded-asset handler.

Caveat on scope: `go doc` was not run (no `nix develop` invocation); the API summary above was read from README.md, FEATURES.md, CHANGELOG.md and `static/static.go` at commit `34027cc`.
