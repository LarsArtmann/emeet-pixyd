# go-sse: templ requirement drift, v0.7.0 vs master (unverifiable)

The review observed that go-sse master requires templ v0.3.1118 while the
tagged release v0.7.0 requires v0.3.1100, and set a re-check at the next tag.
This pass could verify only the tagged half: the cache copy of v0.7.0 pins
templ v0.3.1100 exactly as reported. The master half cannot be re-verified
offline, because the module cache holds no master snapshot and this pass makes
no network calls. Independently of the version question, a dependency bump on
a development branch is not a defect: nothing upstream needs to change, so
there is nothing to file even if the master half is true.

## Version examined

`github.com/larsartmann/go-sse` v0.7.0 (module cache copy)

## Evidence

    go.mod:1    module github.com/larsartmann/go-sse
    go.mod:6        github.com/a-h/templ v0.3.1100

The v0.3.1118 claim about master has no offline evidence: the module cache
holds only v0.6.2 and v0.7.0 of this module.

## What is unclear

Whether master still requires templ v0.3.1118 (or anything newer than
v0.3.1100) today. Verifying it needs a fetch of the repository's `go.mod` on
master, which an offline pass cannot do.

## Suggestion

None to file upstream. Keep the existing consumer-side re-review trigger:
when the next go-sse tag lands, read its `go.mod` and check whether the templ
requirement moved past the version emeet-pixyd pins (v0.3.1100 at the time of
writing).

State: WITHDRAWN (not a defect: a master-branch dependency bump ahead of a tag is normal development and not actionable upstream, and the master-side version is unverifiable offline)
