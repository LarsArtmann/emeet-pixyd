<!-- title: Missing doc updates: stream.privacy contract, privacy preview behavior, ADR and TODO_LIST stale after the 2026-12-17 fix -->
## Symptom

The 2026-12-17 privacy split-brain fix changed runtime behavior/contracts but left documentation and planning files stale:

- `website/src/content/docs/reference/http-api.mdx:24-26,102-107` documents only `stream.no_frame`/`stream.in_use` for media endpoints; it omits the new `503 [infrastructure:stream.privacy] camera in privacy mode` from `/api/stream` and `/api/snapshot`, and does not mention the cached-frame clear on privacy.
- `website/src/content/docs/guides/web-ui.mdx` does not describe the privacy placeholder (no live `<img>`/snapshot while privacy) or that badge/preview now morph over SSE.
- `docs/adr/2026-10-01_camera-intent-vs-connectivity.md:35` still describes the old `sync` camera reconciliation and has no addendum for authoritative-belief reconcile/sync (fresh install asserts privacy default; `sync` re-asserts camera and adopts audio/gesture only).
- `TODO_LIST.md:61,82` still frames `sync`/reconcile mode reads without noting runtime now never adopts camera mode from the unreliable V1 query; follow-ups from this session (stalled-stream cancel, pending-state surface, partial-enumeration re-probe) are not tracked.
- This session's own status report (`docs/status/2026-12-17_12-45_privacy-split-brain-reconcile-sync-web-media-fixed.md`) still needs the corpus/README indexing checks.

## Design

- [ ] Update `http-api.mdx` table + streaming section with `stream.privacy` and privacy behavior; run website drift/build checks
- [ ] Update `web-ui.mdx` with the privacy placeholder and live device-stage updates
- [ ] Add ADR addendum recording why belief is authoritative until #166 is decoded
- [ ] Harvest the new follow-ups into `TODO_LIST.md` (or link this issue) and update docs-health/live-report tables

## To verify

- Website `pnpm build`, `html-validate`, `tsc --noEmit`, vitest and Playwright checks green
- `TestWebsite`/drift tests green
- `docs-gates` / docs-health checks green after corpus edits

💘 Generated with Crush
