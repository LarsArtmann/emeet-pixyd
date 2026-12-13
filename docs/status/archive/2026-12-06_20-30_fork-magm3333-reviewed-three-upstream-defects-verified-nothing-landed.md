# Status report: fork magm3333/emeet-pixyd reviewed, three upstream defects verified, nothing landed
> **Live remainder:** none — every item verified resolved, rejected (NOT-DO/won-t-do), or routed to TODO_LIST rows #279–#354 during the 2026-12-12 buildflow-failures session (see archive/MANIFEST.md).

**Created:** 2026-12-06 20:30 CET
**Session:** "What can we learn from https://github.com/magm3333/emeet-pixyd?" (2026-12-06). The analysis pass ran earlier that day (a scratch-test log carries 11:47 CET); re-verification for this report ran at 20:30 to 20:45 CET.
**HEAD at report time:** `854338f`

This was a research-only session. It changed no repository file, wrote no test, opened no issue or PR. Everything it produced was one chat answer until this report.

## Scope line: what this report verified and what it did not

VERIFIED, by command output:

- **Fork identity.** `gh repo view magm3333/emeet-pixyd`: a GitHub fork (parent `LarsArtmann/emeet-pixyd`), created 2026-10-27, last push 2026-10-30, issues disabled, 0 stars. In a full clone: `git merge-base 9b5f5cd6 HEAD` = `9b5f5cd6`; `git diff --stat 9b5f5cd6 HEAD` = 56 files, +8,400/−596; 11 commits dated 2026-10-28 to 2026-10-30, all with empty bodies.
- **Fork against our gates**, run in our devShell (go1.27.4) on the clone: `GOWORK=off go build ./...` exit 0; `GOWORK=off go vet ./...` no output; `GOWORK=off go test -race -count=1 ./...` `ok` for both packages (6.9 s, 1.2 s); `GOWORK=off golangci-lint run --timeout 9m ./...` (v2.15.0, the fork's own `.golangci.yml`, which equals ours at the fork point) = 108 issues: wsl_v5 50, mnd 16, contextcheck 10, exhaustruct_v5 9, golines 6, eleven more linters 17.
- **Fork upstream footprint.** `gh run list --repo magm3333/emeet-pixyd` = empty; PR and issue searches for `author:magm3333` on `LarsArtmann/emeet-pixyd` = empty.
- **Published image.** Docker Hub API `v2/repositories/magm3333/emeet-pixy-dual-cam`: OCI image index, last updated 2026-10-30T14:54Z, `pull_count` 1532, about 1.2 GB stored; its description lists amd64, arm64 and arm/v7.
- **Two upstream defects reproduced on `854338f`**, with two scratch tests in a `git archive 854338f` export, run at about 20:35 CET (test code in the appendix, export trashed afterwards); output is quoted in (d). A third defect is covered by the source read below.
- **Source reads on `854338f`**: `templates.templ:454,469`, `handlers.go:446,472`, `commands.go:60,649`, `middleware.go:17,19-20`, `internal/pixy/pixy.go:550`, `power_test.go:295`, `FEATURES.md:156`, `ROADMAP.md:109,140`, `AGENTS.md:81`.
- **Drift since the fork point.** `git rev-list --count 9b5f5cd6..854338f` = 176. `git diff --shortstat 9b5f5cd6 854338f` on the 12 Go files the fork edited = +508/−190; on `templates.templ`, `app.js`, `style.css` = 2 files, +72/−1.
- **CI at report time.** `gh run list`: Website build, Release, Nix and Go tests all `success` on `854338f` (17:22Z). The website failure flagged in the first answer (run 47621311396: `html-validate` ^11.26.0 in `package.json` against ^11.25.0 in the lockfile) was fixed by another session.

NOT verified:

- **The fork's two hardware claims** (the wired PIXY ignores the `SetMotorPos` payload; the camera's default capture mode is 4K, where digital zoom is off, with 14 MJPEG modes advertised). No PIXY is attached: the HID bus lists no `328f` device (vendors found: 3151, 1A2C, 1EA7) and there is a single video node. Not attempted.
- **Script injection through a preset name.** I showed that the rendered attribute decodes to a broken JavaScript expression. I did not execute a crafted name in a browser; "DataStar evaluates that attribute as JavaScript" is an inference from how `data-on:click` works.
- **The dev cache header.** Read from source (`middleware.go:19-20`), not observed in a browser.
- **Most of the fork's frontend and packaging.** The mobile layout rules, the globe geometry and line counts, the CSS dead code and the docker/docs findings were read by one `glm-5.3-flash` subagent each (two in total). I read first-hand only: the i18n mechanism (`static/i18n.js`, parts of `app.js`), the click-attribute fix in `templates.templ`, `docker/Dockerfile`, `docker/compose.yaml`, the `.env` examples, and every Go change.
- **Not run on the fork**: website build, nix build, Docker build, fuzz targets, `templ generate` drift check, `-shuffle` test order. The Hub image proves some Docker build succeeded, not that the committed Dockerfile builds.
- **Lint verdict scope**: devShell golangci-lint v2.15.0, not the CI-pinned binary.
- **No trial merge or cherry-pick.** Mergeability is judged from the drift numbers only.

Tree note: the working tree moved during the session because of a parallel session and the auto-commit daemon (HEAD went `a06ec72` → `2d0a7f1` → `854338f`). None of it is mine. The tree was clean when this report was written.

## a) FULLY DONE

No repository work was done or intended. The session's deliverables, each with its proof:

| # | Item | Proof |
| --- | --- | --- |
| 1 | Fork characterized: who, when, how far it diverged | `gh repo view`, merge-base, diff stat in the scope line |
| 2 | Fork measured against our build, vet, race-test and lint gates | build/vet/race green; lint 108 issues against our bar of 0 |
| 3 | Fork's Go changes read first-hand | Diffs of the 12 upstream Go files it edited; full reads of `rtsp.go`, `route_commands.go`, `route_playback.go`, `capture_mode.go`, `audio_monitor.go`, `internal/pixy/route.go` |
| 4 | Two upstream defects reproduced on `854338f`, a third confirmed by source read | Scratch tests, output in (d); `middleware.go:17,19-20` |
| 5 | Published image confirmed real | Docker Hub API |
| 6 | Answer delivered | First response of this session |

## b) PARTIALLY DONE

| Item | What exists | What is missing | Blocker | Effort |
| --- | --- | --- | --- | --- |
| Persisting the findings | This report | `TODO_LIST.md`, `ROADMAP.md`, `CHANGELOG.md` untouched; HARVEST not run | Instruction was to write the report and wait | S |
| Hardware claims from the fork | Two precise, testable statements | Neither tested | No PIXY attached | M (one wired session) |
| Fork frontend review | i18n mechanism and the click-attribute fix, read first-hand | Mobile layout, globe and CSS quality rest on a subagent's reading | Nothing; not done | S |
| Mergeability | Drift numbers | No trial cherry-pick of the fork's fixes | Nothing; not done | M |

## c) NOT STARTED

| Planned or implied work | Why not | Still wanted? |
| --- | --- | --- |
| Fix the preset-name escaping in `templates.templ:454,461,469` | Question-mode turn; no fix requested | Yes, bug |
| Resolve multi-word preset names (ADR option C, or the fork's structured web call) | ADR has awaited a decision since 2026-09-18 | Owner decision, question 1 |
| Land pinning tests for both preset defects | Depends on the two rows above | Yes |
| `no-store` for dev builds | Not requested | Yes, small |
| Route `preset push` movement over V4L2 | Needs a decision, ideally after a hardware confirmation | Probably; the #166 session should confirm first |
| Add the fork's hardware claims to the #166 checklist | Not requested | Yes |
| HARVEST of this report | Instruction was to wait | Yes |
| Revisit `ROADMAP.md:140` (Docker won't-do, "no known consumer") | Not requested | Owner decision, question 2 |
| Decide whether the "headless LAN camera" direction is in scope | Never raised before this session | Owner decision, question 2 |
| Contact the fork author | Not requested; an outward action in the owner's name | Owner decision, question 3 |

## d) TOTALLY FUCKED UP!

### Defects in our product, verified on `854338f`

1. **Multi-word preset names are broken on the web, and four documents say the opposite.**
   - Repro: web save of `desk cam` answers HTTP 200 and the panel reports it saved, but `state.Presets` holds `["desk"]`. A web load of `desk cam` answers "error: preset not found".
   - Root cause: every web preset handler builds a command string (`handlers.go:446`, `:472`) and `handleCommand` re-splits it with `strings.Fields` (`commands.go:60`), so the name becomes its first word.
   - Severity: silent data loss. The preset is stored under a name the user did not type, and the intended name can never be loaded or deleted from the web.
   - False claims: `docs/adr/2026-09-18_multi-word-preset-names.md` line 5 ("The web UI is unaffected"), `ROADMAP.md:109`, `AGENTS.md:81`, and the comment at `power_test.go:295`. The existing test pins only the CLI path.
   - Workaround: one-word names.
2. **An apostrophe in a preset name disables its own Load, Push and Delete buttons.**
   - Repro: a preset named `it's` passes `ValidatePresetName` (it rejects only `/`, `\` and control characters, `internal/pixy/pixy.go:550`) and renders `@post(&#39;/api/preset/load/it&#39;s&#39;)` (`templates.templ:454`), which the browser reads as `@post('/api/preset/load/it's')`: a string that ends early.
   - Root cause: the raw name is interpolated into a JavaScript string inside a `data-on:click` expression (`:454`, `:469`, and the URL part of `:461`).
   - Severity: functional for any name with a quote. Potentially a script-injection sink, since the attribute is evaluated as code; whether another origin can plant a name depends on #210 (CSRF, owner-blocked). Not demonstrated.
   - Workaround: no quotes in names.
3. **Dev builds cache static assets for seven days.**
   - `middleware.go:19-20` returns `public, max-age=604800` when `buildVersion == "dev"`. The comment at `:17` says the dev build "keeps plain max-age so edited assets are re-fetched", which a seven-day max-age does not do.
   - Severity: developers see stale `app.js` or `style.css` for up to a week. Dev only. Source-read.

### Risk, not verified

4. **`preset push` may not move the camera at all.** `commands.go:649` drives the move with `setMotorPos` (`V2SetMotorPos`, head bytes statically evidenced, payload assumed). The fork reports that the wired PIXY silently ignores it. If that holds, the command writes the current position into the slot, the camera stays put, and the CLI prints "preset pushed". `FEATURES.md:156` lists the feature as fully functional. The fork downgraded it and moved the camera over V4L2 instead.

### Process

5. **A behavioral claim lived in four places with no test behind it.** The ADR has been "awaiting Lars's decision" since 2026-09-18 (79 days); a fork fixed around it in October; 176 commits landed since the fork point. A "the web handles X" sentence with no pinning test is an opinion.

### Mistakes in this session

6. **"Verified on HEAD" without a sha.** The first answer said "verified on HEAD" while HEAD moved twice during the session. The export it ran on was never pinned. Fixed here by re-running on `854338f`.
7. **Subagent claims cited without a spot-check.** "Touch layout chosen by media query, with drag-to-pan, a d-pad and safe-area insets" went into the answer on the subagent's word alone. It may well be right; I did not check.
8. **Sloppy commands.** A typo'd repository name in one `gh` call; `${PIPESTATUS}` in a shell that has none; a scratch test with an unused import (caught by the compiler, fixed); `tail -150` on the lint output hid the summary (re-ran from cache). None changed a result.
9. **Nothing persisted for about eight hours.** Three verified defects sat in chat only. Had the conversation ended, the work would have evaporated.
10. **The unrelated CI note was true when sent and stale by the evening.** It was fixed by another session. Harmless, but it shows the hazard of an unpinned observation.

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Suggested fix |
| --- | --- | --- | --- |
| 1 | Claims in ADRs, `ROADMAP.md` and `AGENTS.md` carry no pinning test | A false claim survived 79 days; three documents and a test comment must now be corrected together | A behavior sentence in those files points at the test that pins it, or is marked untested |
| 2 | The HID simulator models statically-evidenced commands as if hardware-confirmed | `preset push` is green in CI and, per the fork, inert on the device | State the assumption at the simulator site and in `FEATURES.md`; let #166 close it |
| 3 | The string command surface is the root cause of defects 1 and 2 | Every new name-taking command inherits both | Stop building command strings in web handlers; decide the structured-commands ADR |
| 4 | User text is embedded in DataStar attribute expressions with no rule | Any new chip or button can reintroduce defect 2 | One helper (`strconv.Quote` + `encodeURIComponent`), a rendering test with quotes, spaces and non-ASCII, and an `AGENTS.md` gotcha |
| 5 | The Docker won't-do rests on "no known consumer" | The rationale is now false, whatever the decision | Re-ground it in `ROADMAP.md:140` |
| 6 | Our loopback doctrine is not portable to how people deploy forks | A community image publishes the unauthenticated UI on all interfaces | An explicit authenticated reverse-proxy recipe in the docs gives forks a safe default |
| 7 | "Headless LAN camera" is a real use case with no recorded decision | Undecided means forks keep diverging | Record it as a theme or as a won't-do, with a reason |
| 8 | Research answers without a pinned sha go stale silently | The reader cannot tell a fresh result from an old one | Pin the sha in the first sentence of any verified claim (personal rule; it belongs in the crush-config lessons, not here) |
| 9 | Subagent findings used as facts | One weak link in an otherwise first-hand review | Spot-check every load-bearing subagent claim before citing it |
| 10 | The fork shows where feature accretion leads: about 20 more fields and two more mutexes on `Daemon` | Upstream already declined to decompose it at ~17 fields | Any adopted feature lands as a component (for example a capture hub that owns the fan-out), not as fields on `Daemon` |

Architectural note: both preset defects come from one seam. The web builds a string, the daemon splits it, and the template embeds the result in code. Passing structured parts at the HTTP boundary removes the split; quoting at the template removes the code embedding. Neither needs the full structured-command registry, but the registry would have prevented both by construction.

## Self-review: the twelve questions

1. **What did you forget?** To persist anything (report only now). To pin the sha in the first answer. To spot-check the subagents. To mention the false comment at `power_test.go:295` as a fourth copy of the claim (now included). To say that the fork's Dockerfile hardcodes the templ generator at the fork's own go.mod version, which must track our `go.mod` if that Dockerfile is ever ported.
2. **What is something stupid that we do anyway?** Items 1 to 3 in (e): untested claims in steering documents, a simulator that turns assumptions into green tests, and a dev cache that fights the developer.
3. **What could you have done better?** A tighter first answer. First-hand reads of the three load-bearing frontend claims. Fewer wasted commands.
4. **What could you still improve?** Everything in (f); the hardware verification first, because it decides whether defect 4 is real.
5. **Did you lie to me?** No. Three claims were weaker than they sounded: "verified on HEAD" was unpinned; "script-injection sink" is inferred, not demonstrated; the touch-layout description is the subagent's, not mine.
6. **How can we be less stupid?** Give every behavior claim a test. Grade simulator commands by evidence. Fold third-party hardware reports into #166 on the day they arrive. Decide pending ADRs.
7. **Ghost systems?** I created none. I suspect one in the product: `V2SetMotorPos` is wired into `preset push` and, per the fork, does nothing on hardware. That is a capability that exists in the repo and the tests but maybe not in the product; it should be verified before anything is removed. A whole-repo ghost hunt was out of scope for this session.
8. **Scope creep trap?** Not in this session. The fork is an example of it: 8,400 lines in three days, no CI run, lint at 108 findings.
9. **Did we remove something that was actually useful?** I removed nothing but my own scratch directories. The fork removed the push `confirm()` prompt and the live indicator; both are worth keeping.
10. **Split brains created?** None by me. Noticed: one claim restated in four places; a fork README that still points at our site and CI badges while describing a different product; a won't-do that no longer matches reality.
11. **Tests?** None landed. Two scratch tests were written, run twice, and discarded; their code is in the appendix so they can become pinning tests in minutes.
12. **Inherited claims re-verified?** The fork's CHANGELOG claims were checked against its code (the structured web call, the V4L2 push). Our documents were checked against behavior (the scratch tests). The subagents' claims were not.

## f) Top things to get done next

Twenty-five real items, ranked by impact. Not padded to fifty: everything else I noticed is already in `TODO_LIST.md`.

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Escape preset names in the three chip actions (`templates.templ:454,461,469`) with `strconv.Quote` plus `encodeURIComponent` | High | S | Bug |
| 2 | Land pinning tests for both preset defects (appendix), to be inverted by the fixes | High | S | Quality |
| 3 | Resolve multi-word preset names: ADR option C (CLI and web) or the fork's structured web call (question 1) | High | S | Bug |
| 4 | Restrict `ValidatePresetName` to a safe character set, or escape at every sink, and decide how stored names migrate. This is what #210 (CSRF) is about: `POST /api/preset/save/{name}` reads only its path (cross-origin reach not tested here) | High | M | Security |
| 5 | Route `preset push` movement over V4L2 and keep HID for the slot write only; word the result as "slot write sent" | High | M | Bug |
| 6 | Add the fork's hardware claims to the #166 checklist: does `SetMotorPos` move the camera; which capture mode is default; does zoom work in 4K and 1080p60; does the 14-mode table match `v4l2-ctl --list-formats-ext` | High | S | Quality |
| 7 | Run that #166 session with a PIXY attached | High | M | Quality |
| 8 | Decide whether "headless LAN camera" is in scope (question 2) | High | S | Decision |
| 9 | HARVEST this report into `TODO_LIST.md` and `ROADMAP.md` | High | S | Process |
| 10 | Correct the "web handles multi-word names" claim in the ADR, `ROADMAP.md:109`, `AGENTS.md:81` and `power_test.go:295` | Medium | S | Documentation |
| 11 | Downgrade Motor-Preset Mirroring in `FEATURES.md:156` until #166 verifies the slot write | Medium | S | Documentation |
| 12 | Record the third-party `SetMotorPos` observation in `docs/hid-protocol-official-map.md` as unverified, with its source | Medium | S | Documentation |
| 13 | `no-store` for dev builds in `staticCacheControl`, with the comment and the `middleware_test.go` literal updated | Medium | S | Bug |
| 14 | Decide the preview capture mode: request 1080p30 explicitly or keep the camera default (it changes the format other apps get while the preview is open) | Medium | M | Feature |
| 15 | Re-ground the Docker won't-do at `ROADMAP.md:140` | Medium | S | Documentation |
| 16 | Test the web UI on a real phone; if it fails, port the fork's media-query and pointer-drag approach | Medium | M | Feature |
| 17 | Ask the fork author for the `SetMotorPos` details (firmware version, bytes sent, what happened), if the owner agrees (question 3) | Medium | S | Community |
| 18 | Add a CHANGELOG entry for each fix that lands | Medium | S | Documentation |
| 19 | Shared capture: one ffmpeg feed fanned out to several preview viewers (today one viewer); roadmap idea, the fork's `rtspFrameFeed` as reference | Medium | L | Feature |
| 20 | Mark `V2SetMotorPos` as an assumed command at the simulator site | Low | S | Quality |
| 21 | `checkExternalDeps(commander, autoMode)`: warn about `wpctl` and `notify-send` only when the feature is on | Low | S | Quality |
| 22 | Document zoom availability per capture mode in the PTZ guide, once verified | Low | S | Documentation |
| 23 | Authenticated reverse-proxy recipe in the docs for remote access | Low | S | Documentation |
| 24 | Spanish UI: decide; if yes, render the locale in templ rather than patching it in the browser **→ routed to TODO_LIST, the "Decide the Spanish UI question; if yes, render the locale in templ, not in the browser" row** | Low | L | Feature |
| 25 | Patrol routes (record, replay, loop): roadmap idea, only if item 8 says yes | Low | L | Feature |

## g) Questions I can not answer myself

1. **Multi-word preset names:** do you approve option C of the pending ADR (join the remaining parts, which fixes CLI and web together), or do you want only the fork's web-side structured call, leaving the socket protocol untouched? This has been open since 2026-09-18 and gates items 1 to 3 and 10.
2. **Direction:** is the "headless LAN camera" use case (Docker image, RTSP out, patrol routes, phone control) something upstream wants, or a won't-do? And should Docker stay a won't-do now that a published image exists with 1,532 pulls? This gates items 8, 14 to 16, 19, 24 and 25.
3. **The fork author:** do you want contact with Mariano García Mattío (magm3333) in your name, for example an issue inviting the fixes upstream or asking for his `SetMotorPos` observation, or should the fork be left alone? I will not write to a third party without that instruction.

## Appendix: the two scratch tests

Both passed against `854338f` with the outcome that pins the bug. To turn them into pinning tests, rename, assert the commented expectations, and invert when the fix lands.

```go
func TestScratchWebMultiWordPresetNames(t *testing.T) {
	d, _ := newSimulatorDaemon(t, pixy.DesiredTracking, withNoopParsePTZ(), withNoopV4L2())
	server := newTestWebServer(t, d)

	resp := post(t, server.URL+"/api/preset/save/"+url.PathEscape("desk cam"), "", nil)
	getBody(t, resp)
	resp.Body.Close()

	d.mu.RLock()
	names := d.state.Presets.SortedNames()
	d.mu.RUnlock()
	// names == ["desk"] on 854338f: the second word is dropped.

	setPresets(d, pixy.PresetMap{"desk cam": {Pan: 30, Tilt: -10, Zoom: 120}})
	resp2 := post(t, server.URL+"/api/preset/load/"+url.PathEscape("desk cam"), "", nil)
	body2 := getBody(t, resp2)
	resp2.Body.Close()
	// body2 contains "error: preset not found" on 854338f.
}

func TestScratchPresetChipQuoteRendering(t *testing.T) {
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev, func(daemon *Daemon) {
		daemon.state.Presets = pixy.PresetMap{"it's": {Pan: 30, Tilt: -10, Zoom: 120}}
	})
	server := newTestWebServer(t, d)
	body := getPanelBody(t, server)

	re := regexp.MustCompile(`data-on:click="([^"]*preset/load[^"]*)"`)
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		// Raw: @post(&#39;/api/preset/load/it&#39;s&#39;)
		// html.UnescapeString(m[1]): @post('/api/preset/load/it's')
	}
	// pixy.ValidatePresetName("it's") == nil.
}
```
