# Draft: reply to Tin (NNTin) — LinkedIn, 2027-01-02

_Status: draft for the owner to send. The GitHub side is done: both PRs are merged with merge commits (#63 `ef3f667`, #64 `1cb481b`), each with a review comment naming the follow-ups we land ourselves._

---

Tin — both PRs are merged as merge commits, your commits keep you as author: #63 (FrameHub + stop reason) and #64 (tracking re-assert + the framed gesture write). The hardware tables in the descriptions were the decisive part; they go into the release notes with the unit named.

What I land on master myself this week, no action needed from you:

- `TestMainSuite` gets `t.Parallel()` back. The package seams your comment cites have been per-daemon state since 2026-12-28 (`hidrawOpenFn`), and a test forbids the swap; the suite passed every shuffle seed in parallel. If you saw a real race on `f96b6b7`, send me the stack and I fix the seam.
- FrameHub: only a run that opened a source becomes `prev`; the source opens with the run's stop context so privacy during a start answers at once; the restart path no longer reports "streaming" for a retired run; the `erraudit` directive on `Subscribe`.
- Docs: the `status` note's exact scope, the `framehub.go` row, one renamed test.

Two questions:

1. Your framing evidence covers the gesture SET. Did you ever send the target-track (`09 04 01 01`) or the motor SETs (`09 63 01 03`, `09 63 01 01`, `09 63 01 19`) **framed** on the 0x2004 word? If you have captures, I take them; otherwise the wired session here decides (checklist is written, TODO #399).
2. Contract reception: I am adding your consumer pact to the daemon repo and replaying it in daemon CI through the Pact FFI (committed pacts, provider-side). Once that job is green you can drop the daily cross-check in the bridge, or keep it as a second net — your call. If your consumer test changes the pact, a PR against `contracts/pacts/` is the path from then on.

Release: v0.9.0 carries all of it (multi-client stream, gesture fix, tracking on stream start, the privacy-trap race fix you found in our own code). I ping you when the tag is out; re-pin `rpi4-pixyd` and the bridge to it then.
