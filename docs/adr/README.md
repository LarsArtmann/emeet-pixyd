# ADR Workflow

A session that reaches an architectural verdict writes its ADR in the SAME session, before it reports the work as done.

## What counts as an architectural verdict

Write an ADR when the session moved a seam, adopted or rejected a dependency, or decided a behaviour that future sessions must not silently reverse. Three real examples from this repo:

- Rejecting a library: `2026-06-08_kardianos-service-evaluation.md` (keep `go-systemd/v22` plus the NixOS module, do not adopt `kardianos/service`).
- Choosing a design for a subsystem: `2026-09-18_structured-command-types.md` (recommend an incremental typed command registry over a parser library or a big-bang rewrite).
- Deciding a user-visible behaviour: `2026-12-24_default-on-update-check.md` (the daily update check is on by default, with a defined network footprint).

What does not need an ADR: a bug fix, a new or changed test, and a refactor that keeps the existing seams in place. Those are covered by the commit, the changelog, and the tests themselves.

## Why the same session

The record is written while the evidence is on the screen: the benchmark numbers, the failing alternative, the exact options considered. A later session reconstructs that from memory or from the diff, and the reconstruction loses the options that were rejected and why. Status reports under `docs/status/` have repeatedly found verdicts whose ADR arrived days later or never. Writing the ADR before reporting done closes that gap.

## Naming and format

- File name: `<date>_<kebab-slug>.md`, for example `2026-12-24_default-on-update-check.md`.
- Sections, in order: `Context`, `Options` (when there was a real choice), `Decision`, `Consequences`, `Status`.
- `Status` values used in this repo: `Accepted`, `Proposed` (optionally with a note naming who decides), and `Rejected` (a library or option evaluated and turned down, as in the kardianos record). `Superseded` is reserved for records replaced by a newer decision.

Supersede instead of editing an accepted record when the new decision reverses or replaces it: create a new ADR with the new verdict, mark the old one `Superseded by <new file name>`, and link the new record back to the old one. Never rewrite an accepted decision in place.

## Template

Copy this block into a new file:

```markdown
# ADR: <Title>

**Date:** YYYY-MM-DD
**Status:** Proposed

## Context

What problem exists, what evidence was gathered, and what constraints apply.

## Options

### Option A: <name>

Description and why it was accepted or rejected.

### Option B: <name>

Description and why it was accepted or rejected.

## Decision

The verdict, stated so a future session can act on it without this file's context.

## Consequences

What changes, what becomes easier, what trade-offs are accepted.

## Status

Proposed, awaiting Lars's decision.
```

## Where the ADR is referenced afterwards

- The CHANGELOG entry of the change that implements the decision.
- An AGENTS.md bullet, but only if the decision is enduring context a future session needs before touching the code (for example a rejected library must not be re-proposed).
- The TODO row it closes, so the row's resolution points at the record.

## Size and open questions

Aim for one screen for most records; length comes from evidence tables and option surveys, not prose. A record with `Status: Proposed` must name the owner decision it waits for (who decides, and what would change the verdict). Only the project owner moves a record from `Proposed` to `Accepted`.
