# go-htmx: missing v0.1.0 tag (resolved: tag published 2026-12-06)

The 2026-12-04 review reported that the go-htmx README claimed release v0.1.0
while no git tag existed, leaving the module unresolvable from the module
proxy. That is no longer true: the module proxy copy in the local cache
contains v0.1.0, published on 2026-12-06, two days after the review. The item
is resolved upstream and nothing needs filing.

## Version examined

`github.com/larsartmann/go-htmx` v0.1.0 (module cache copy of the proxy
download)

## Evidence

The proxy metadata recorded with the cached download shows the tag:

    @v/v0.1.0.info (module proxy download cache, single line)
    {"Version":"v0.1.0","Time":"2026-12-06T05:55:15Z","Origin":{"VCS":"git","URL":"https://github.com/larsartmann/go-htmx","Hash":"cc7f3f48e5529cdf63c09143cad341cd8f81cd46","Ref":"refs/tags/v0.1.0"}}

Inside the extracted module, the README claim the review cited now matches a
real release, and the module path resolves:

    go.mod:1       module github.com/larsartmann/go-htmx
    README.md:14   First cut, release `v0.1.0`. Three modules, the full protocol
                   package of `cqrs-htmx/v4/htmx` moved out of the CQRS closure, a
                   render seam, an error contract, the embedded runtime, a test
                   kit. [FEATURES.md](FEATURES.md) has the inventory by status.

## Suggestion

None. There is no defect to report.

State: WITHDRAWN (resolved upstream: tag v0.1.0 exists at refs/tags/v0.1.0 since 2026-12-06 and the module resolves from the proxy; the 2026-12-04 review predated it by two days)
