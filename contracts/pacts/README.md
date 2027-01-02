# Consumer pacts

`emeet-onvif-bridge-emeet-pixyd.json` is the consumer pact (Pact specification
v3) of the daemon's only known client, the ONVIF bridge
([NNTin/emeet-onvif-bridge](https://github.com/NNTin/emeet-onvif-bridge)): 28
interactions over 18 distinct method + path pairs under `/api/*`, each under
a provider state that describes the camera the daemon is attached to.

- Produced by the bridge's consumer test `internal/pixyd/pact_test.go`
  (`go test -tags pact ./internal/pixyd/` in a bridge checkout; it needs cgo
  and `libpact_ffi` and rewrites the file). The bridge CI fails when its
  committed pact differs from the regenerated one.
- The daemon never edits this file. A change arrives only by re-recording it
  in the bridge and copying the result here byte for byte, under the same
  name. When the daemon disagrees with it, fix the daemon, or ask the bridge
  to re-record; never bend the file to the daemon.
- Re-record: in the bridge checkout run `go test -tags pact ./internal/pixyd/`,
  commit the rewritten `contracts/pacts/emeet-onvif-bridge-emeet-pixyd.json`
  there, then copy it here and confirm with `cmp` that both files are equal.
- Replayed here by `pact_provider_test.go` (build tag `pact`): `go test
  -tags=pact .` with `PACT_LIB_DIR` naming the directory that holds the
  installed `libpact_ffi` (see the file's header for the full recipe). CI sets
  `PACT_REQUIRED=1`, so a missing library fails instead of skipping.
