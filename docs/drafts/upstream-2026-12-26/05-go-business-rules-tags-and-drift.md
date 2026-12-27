# go-business-rules: tags and doc.go drift not re-verifiable offline

TODO #214 asks every section 05 item to be re-verified against the module
cache copy of the exact version this repository pins. That is impossible for
this item: emeet-pixyd never depended on go-business-rules (the review verdict
was DO NOT ADOPT on fit), so no version is pinned, and the local module cache
holds no copy of the module at any version. None of the three claims can be
re-verified from this machine right now, so nothing should be filed yet.

## Version examined

none. `github.com/LarsArtmann/go-business-rules` is absent from this
repository's `go.mod` and `go.sum`, and absent from the module cache.

## Evidence (absence, not source)

    grep -n 'go-business-rules' go.mod go.sum
    # no match, exit status 1
    ls "$GOMODCACHE/github.com/larsartmann/"
    # no go-business-rules entry
    ls "$GOMODCACHE/cache/download/github.com/larsartmann/" | grep business-rules
    # no match

The three claims as written in `docs/review/libs/index.html` section 05 and in
`docs/review/libs/go-business-rules.md` (the 2026-12-04 report, written from a
source checkout at tag v2.2.1 plus HEAD 75a1a8c, not from the module cache):

1. `adapters/cqrslite`, `listeners/otel` and `examples/sse` have no tags and
   cannot be consumed by version without pseudo-versions.
2. `go-business-rules/doc.go:135` reports `Version = "2.2.0"` while the latest
   tag is v2.2.1.
3. The README still asks for `GOEXPERIMENT=jsonv2` although the code imports
   `encoding/json/v2`.

## What is unclear

All three claims. Verifying them needs either a fresh checkout of the
repository or a proxy fetch of a tagged version. Neither is available
offline, and the checkout the review used cannot be re-read from the module
cache because the module was never downloaded into it.

## Suggestion

Before filing anything upstream, re-verify from a current checkout: list the
tags (root and all three sub-modules), diff the `Version` constant in
`go-business-rules/doc.go` against the latest tag, and check whether the
README still instructs `GOEXPERIMENT=jsonv2` on a Go version where
`encoding/json/v2` is native. File only what still reproduces.

State: NEEDS OWNER DECISION (re-verification requires a checkout or network fetch that this offline pass cannot perform)
