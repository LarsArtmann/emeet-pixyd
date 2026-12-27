# Draft upstream issue for BuildFlow `nix-hash-fix` placeholder repair (NOT FILED)

Status: DRAFT, verify-before-filing performed against BuildFlow source on 2026-12-27. Nothing has been filed. Owner decides whether and how to file (see Filing checklist at the end).

## Verification result

PARTIALLY CONFIRMED. The recorded consumer-side diagnosis ("the fixer replaces the stale hash found verbatim, and a placeholder is a different string, so `AAA…` states get not found") is right about the mechanism (the repair is value-verbatim, with no attribute-anchored fallback) and about the failure message, but it is wrong as a blanket claim: on the BuildFlow source read here, a placeholder that sits in a `*.nix` file IS located and replaced by the current repair. What still fails today, provably from source, are two concrete cases, both reachable by the consumer's layout and history:

1. CONFIRMED (current source): a placeholder (or any hash) stored in a file WITHOUT the `.nix` suffix is unreachable. The consumer repo keeps its daemon `vendorHash` in `nix/vendor-hash` (no suffix) since 2026-12-26, read via `lib.fileContents`. BuildFlow's file discovery collects only `*.nix` files, so the `specified:` placeholder appears in no searched file, zero Direct fixes apply, and the step fails with exactly the recorded message: "the stale hash was not found verbatim in any .nix file".
2. CONFIRMED logic (current source; live trigger is an assumption, see ASSUMPTIONS): when the SAME placeholder string sits on two hash lines (the crash-leftover state), the multi-match guard refuses or can pick a wrong attribute line, and the refusal still surfaces the "not found verbatim" message even though the value was found twice.
3. REFUTED as stated: "a placeholder is not found verbatim" does not hold for a single placeholder inside a `*.nix` file. The needle is padding-tolerant since issue #99, the AAAA shape passes every value gate, and the fix replaces it with the `got:` value.
4. Also relevant: the WRITE half of the incidents (BuildFlow itself zeroing hashes mid-run and exiting) is addressed upstream by the crash journal (#94), the declined-apply restore (#108) and the fresh-hash no-op (#123), which postdate the first incident.

If filed, the issue should be scoped to mechanisms 1 and 2 plus the misleading decline message, not to "placeholders are never found".

## Summary

`nix-hash-fix` repairs a stale fixed-output hash by searching every `*.nix` file for the literal `specified:` value nix printed, replacing it with `got:`. That design cannot repair two real placeholder states: a hash that lives in a non-`.nix` file (the search never sees it), and a duplicated placeholder value left by an interrupted run (the multi-match guard refuses, or mis-picks the line). In both cases the step exits failed with "the stale hash was not found verbatim in any .nix file", which for the duplicate case is factually wrong (the value was found, twice). A consumer repo (emeet-pixyd) hit this class three times (2026-11-05, 2026-12-13, 2026-12-22) and keeps a manual recovery runbook because the step cannot converge the tree.

## What happens

As recorded in the consumer repo's AGENTS.md (Gotchas, lines 165 to 166), all three incidents:

- 2026-11-05 (AGENTS.md line 165): "Placeholder hazards (2026-11-05): the auto-commit daemon can sweep a `sha256-AAA…=` intermediate into history (its build gate is go build/vet only ...), and `buildflow -s nix-hash-fix --fix` does NOT repair placeholder hashes (its fixer replaces the stale hash found verbatim; it reports \"not found verbatim in any .nix file\" for `AAA…` states)."
- 2026-12-13, commit `eeec82b` (AGENTS.md line 166): "a re-derivation that assumed one hash per file zeroed `templPinned.src.hash` to `sha256-AAA…=` and copied the daemon's vendor hash over `templPinned.vendorHash` (`eeec82b`, 2026-12-13), and `nix develop` stayed broken for ten hours". The working value had been `sha256-QViQAMtCqaXS4GodlSCW/nE4Sox+EF49sbb7h9RBIS0=`; the build then reported "hash mismatch ... got: sha256-QViQ..." (consumer status doc 2026-12-13, line 53).
- 2026-12-22, commit `1f7a8a5` (AGENTS.md line 166): "a `buildflow --fix --build-mode=full` run from ANOTHER session zeroed the same two hashes mid-run, the daemon swept the placeholder into master within minutes, and the run exited without repairing it (its fixer replaces a stale hash found verbatim; a placeholder is not found)."

Step output on such a tree (message string verified in source, see below): "nix-hash-fix: hash mismatch detected but fixer could not apply any fixes ; the stale hash was not found verbatim in any .nix file".

## What I expected

Running `buildflow -s nix-hash-fix --fix` on a tree whose build reports `specified: sha256-AAAA…=, got: sha256-<real>` should write the real hash into the attribute the failing derivation names, or at minimum fail with a message that distinguishes "value absent" from "value found on N lines, refused". The step currently does neither in the two cases above.

## Why it happens (FACTS, read at the cited lines)

The repair pipeline has four stages, and the gap is the value-verbatim contract between stage 2 and stage 3.

Stage 1, parse. `ParseHashMismatches` extracts each mismatch with `hashMismatchRe` (`modules/nix-checker/mismatch.go:36-40`):

```go
`hash mismatch in fixed-output derivation(?: '([^']*)')?[^\n]*\n` +
    `\s*specified:\s*(\S+)\n` +
    `\s*got:\s*(\S+)`,
```

A placeholder parses fine: `isSRI` only checks the `sha256-`/`sha512-` prefix (`mismatch.go:81-83`, gate at `mismatch.go:63`), and the AAAA body is alphanumeric, so the pair enters the pipeline.

Stage 2, locate. `locateAndBuildFix` builds the search needle from the OLD value and greps files for it (`modules/nix-checker/stale_hash.go:86` and `:99`):

```go
needle := hashNeedle(m.Specified)
...
if !strings.Contains(line, needle) {
    continue
}
```

The needle is padding-tolerant (issue #99, `modules/nix-checker/stale_hash_1.go:30-45`): the base64 body with trailing `=` stripped, so a padded or unpadded stored form both match. Zero matches produce a suggestion-only finding (`stale_hash.go:112-114`). More than one match requires a unique attribute-named winner, else refusal (`stale_hash.go:125-128`, decision at `:178-182`):

```go
if best <= 0 || count != 1 {
    return staleHashMatch{}, false
}
```

Scoring gives ANY attribute-naming line score 1 and a family match score 2 (`stale_hash.go:156-165`), so with duplicate values the winner can be the wrong line whenever the failing derivation's family is not in `derivationAttrTokens` (`stale_hash.go:35-43`, which maps only go-modules/cargo/npm/yarn/pnpm vendors).

Stage 3, replace. `buildDirectFix` swaps the value inside the matched line (`stale_hash.go:233-237`):

```go
after := strings.Replace(line, m.Specified, m.Got, 1)
```

and `Fixer.ApplyHashFixes` applies the Direct findings as text swaps (`modules/nix-checker/fixer.go:29-41`, `ApplyDirectFixes`).

Stage 4, decline. When zero Direct fixes applied, the step fails with the recorded message (`tools/providers/nix_hash_fix_repair_evidence.go:121-123`, message at `:88-94`):

```go
if result.Applied == 0 {
    return dtool.RepairReport{Tool: config.ToolNixHashFix}, fixerDeclinedError(diagnosis.RawOutput)
}
```

```go
"nix-hash-fix: hash mismatch detected but fixer could not apply any fixes "+
    "; the stale hash was not found verbatim in any .nix file",
```

Mechanism 1 (non-`.nix` hash files), CONFIRMED. The search domain is set by `findNixFiles`, which keeps only files ending in `.nix` (`modules/nix-checker/checker.go:85-87`):

```go
if strings.HasSuffix(path, ".nix") {
    files = append(files, path)
}
```

The consumer repo since 2026-12-26 reads its daemon `vendorHash` from `vendorHash = lib.fileContents ./nix/vendor-hash;` (consumer `flake.nix:228`; the file `nix/vendor-hash` has no `.nix` suffix). When the auto-commit daemon sweeps `sha256-AAAA…=` into that file, nix reports `specified: sha256-AAAA…=`, stage 2 finds zero matches because no `*.nix` file contains the string, and stage 4 emits the exact recorded failure. The message is literally accurate here; the gap is that no repair path exists for a hash the derivation names but that lives outside the search domain.

Mechanism 2 (duplicate placeholder values), CONFIRMED logic. An interrupted forced-rebuild leaves the identical `invalidSRIHash` string on every invalidated line (`modules/nix-checker/stale_module_repair.go:21`: `invalidSRIHash = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="`). On the next run every mismatch's `specified:` matches TWO lines; disambiguation either refuses (same message as above, though the value was found twice, so the message misleads) or, when the failing derivation is a source fetch (family unrecognized), hands the win to the single attribute-naming line, which can be the WRONG attribute (score 1 for any attr line, `stale_hash.go:156-165`).

Why the blanket claim is refuted for the single-placeholder case: the AAAA value passes every gate on the path. It is SRI-shaped (`mismatch.go:81-83`), matches the hash-value pattern `^(sha256|sha512)-[A-Za-z0-9+/]+={0,2}$` (`modules/nix-checker/check_hardcoded_hashes.go:18`, the BuildFlow#90 gate at `stale_module_repair.go:92-96` rejects only non-hash shapes such as sed anchors), bare `hash` is a known attribute (`check_hardcoded_hashes.go:102-104`), and the padding-tolerant needle finds it. Upstream already treats its OWN placeholders as first-class: `partitionVerifiedFresh` compares `m.Got == loc.OldValue` to detect a fresh hash after a forced rebuild (`tools/providers/nix_hash_fix_fresh.go:83-106`), the invalidate window journals originals and restores them on every non-mismatch exit (#94, `tools/providers/nix_hash_fix_fod_rebuild.go:17-40`, `:60-66`, `:89-102`), and a declined apply after invalidation restores the originals (#108, `tools/providers/nix_hash_fix_repair.go:199-208`). There is also a detector that classifies the repeated-character SRI form as a placeholder with the suggestion "Run nix build to get the correct hash ... then replace the placeholder" (`modules/nix-checker/check_fake_hashes.go:108-137`) but no repair consumes that classification.

The `-s nix-hash-fix --fix` invocation reaches this code standalone: when `nix-build` is filtered out of the run, the step runs anyway and performs its own builds (`tools/providers/nix_hash_fix_detect.go:26-31`).

## ASSUMPTIONS (not proven)

- Which BuildFlow binary produced the 2026-11-05 log line is unknown; that message string exists today (`nix_hash_fix_repair_evidence.go:91`) and the value-verbatim locate is unchanged in mechanism, but I cannot prove which of the two mechanisms (or a genuinely hand-edited file) fired that day. The 2026-12-13 and 2026-12-22 incidents are about BuildFlow WRITING placeholders mid-run and exiting; that behavior is what #94/#108/#123 address, and whether any kill path still escapes the restore window is unverified.
- The derivation nix prints for a fetcher's source FOD ends in `-source`, so `derivationPackageToken` yields `source` and no file base name contains it (the wrong-line winner in mechanism 2). Based on read code, not on a live nix run; nix was not executed for this verification.
- The behavior of `ApplyDirectFixes` when two Direct findings share one BeforeCode line lives in the external `go-checker-helpers` module and was not read; whether the second (correct) fix then fails or overwrites is unverified.
- emeet-pixyd's `templPinned` derivation names were not checked against `derivationAttrTokens` on a live build.

## Reproduction (prescriptive; run on a scratch copy, never on a real repo)

Case 1, single placeholder in a .nix file (expected: REPAIRED, demonstrates the refuted part):

1. Copy a minimal `buildGoModule` flake into /tmp/repro.
2. Set `vendorHash = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=";` in flake.nix.
3. `buildflow -s nix-hash-fix --fix`
4. Expected per source: step applies one fix, flake.nix now carries the `got:` hash.

Case 2, hash in a non-.nix file (expected: FAILED with the recorded message, mechanism 1):

1. Same flake, but `vendorHash = lib.fileContents ./nix/vendor-hash;` with `nix/vendor-hash` containing only `"sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="`.
2. `buildflow -s nix-hash-fix --fix`
3. Expected per source: "nix-hash-fix: hash mismatch detected but fixer could not apply any fixes ; the stale hash was not found verbatim in any .nix file", step failed, tree unchanged.

Case 3, duplicated placeholder (expected: refusal with the same message, or a wrong-line write, mechanism 2):

1. Same flake, two hash attributes (`vendorHash` and a fetcher's `hash =`) both set to the identical AAAA string.
2. `buildflow -s nix-hash-fix --fix`
3. Expected per source: refusal naming two matches with no unique winner (message still says "not found verbatim"), or, if the derivation family is unrecognized, a fix landing on the single attribute-naming line regardless of which attribute failed.

## Suggested fix (two options)

Option A, attribute-anchored repair: `HashMismatch` already captures the failing derivation (`mismatch.go:15-19`) and `derivationAttrTokens` already maps families to attribute names (`stale_hash.go:35-43`); `FindFODHashAttrs` + `patchHashAtLine` already perform verified positional writes with rollback (`stale_module_repair.go:41-48`, `:182-199`). Use that path as the fallback when the verbatim search finds nothing or is ambiguous: resolve the failing derivation to its attribute slot and write `got:` there, verifying the slot's current value first. The repeated-character SRI shape the checker already classifies (`check_fake_hashes.go:108-126`) is a safe additional anchor: it can only be a placeholder, so replacing it can never clobber a real value.

Option B, widen the locate domain and make the decline honest: include hash-carrying files referenced by the flake even without the `.nix` suffix (at minimum a bare-hash file named by a `lib.fileContents` call), anchor candidates on the attribute name (`vendorHash = ` / `hash = `) plus the `got:`-value sanity check instead of the old value alone, and pass the match count into `fixerDeclinedError` so it reports "found on N line(s), refused" instead of "not found verbatim" when N > 0.

## Environment

- BuildFlow read at commit `fa0eff3f89cba433c9ccab7cb1feee8bfc8e3741`, dated Sun Dec 27 13:16:30 2026 +0100, working tree clean at read time.
- Consumer repo: emeet-pixyd (`/home/lars/projects/emeet-pixyd`), incidents recorded in its AGENTS.md lines 165-166 and status docs 2026-11-06, 2026-12-13, 2026-12-22.

## Filing checklist (owner)

1. Target: BuildFlow, `github.com/LarsArtmann/buildflow` issue tracker. Do not file the blanket "placeholders are never repaired" claim; file mechanisms 1 and 2 plus the misleading decline message, with the refuted single-placeholder case stated explicitly.
2. Re-verify on the newest BuildFlow commit before filing (line numbers move): `rg -n 'not found verbatim|hashNeedle|func findNixFiles|func disambiguateStaleHashMatches' tools/providers modules/nix-checker` in the BuildFlow repo, and confirm the four anchors still say what this draft quotes: the decline message and `Applied == 0` branch (`tools/providers/nix_hash_fix_repair_evidence.go`), the `strings.Contains(line, needle)` locate and the `best <= 0 || count != 1` refusal (`modules/nix-checker/stale_hash.go`), the `.nix`-suffix-only discovery (`modules/nix-checker/checker.go`), and the padding-tolerant needle (`modules/nix-checker/stale_hash_1.go`).
3. Run the three reproduction cases above on a scratch copy; record which of the two mechanisms reproduces on the current binary and keep the observed output lines in the issue.
4. Keep the FACTS/ASSUMPTIONS split: only the four stage quotes and mechanism 1 are fully proven; mechanism 2's live trigger, the external `ApplyDirectFixes` behavior, and the derivation-name premise are assumptions to confirm during reproduction.
