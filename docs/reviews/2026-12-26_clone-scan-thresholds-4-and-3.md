# Clone scan at thresholds 4 and 3 (TODO #315)

- Date: 2026-12-26
- Tool: art-dupl version dev
- Prior scan: section f9 of the 2026-12-06 report at the default threshold (report file `2026-12-06_00-57_*` is not present under `docs/reviews/` or `docs/status/` as of this run; see Risks)
- Purpose: show what sits just under the default threshold so the owner can decide about slices.

## Command lines and file sets

```text
art-dupl -t 4 $(git ls-files '*.go' | grep -v _test.go) > /tmp/clone-scan-prod-t4.txt   # 52 files, exit 0
art-dupl -t 3 $(git ls-files '*.go' | grep -v _test.go) > /tmp/clone-scan-prod-t3.txt   # 52 files, exit 0
art-dupl -t 4 $(git ls-files '*_test.go') > /tmp/clone-scan-test-t4.txt                 # 147 files, exit 0
art-dupl -t 3 $(git ls-files '*_test.go') > /tmp/clone-scan-test-t3.txt                 # 147 files, exit 0
```

## Threshold 4, production files (1 clone group)

| File pair | Lines | Tokens | Verdict | Reason |
| --- | --- | --- | --- | --- |
| ptz.go:308-314 vs ptz.go:339-345 (`currentPTZ` vs `reportedPTZ`) | 7 vs 7 | at threshold | intentional | The shared cache-check/hardware-read shape differs in the error path (reportedPTZ falls back to the last known position); the AGENTS.md position-belief rules pin the two functions' distinct refusal semantics, so a shared helper would blur them. |

## Threshold 3, production files (6 clone groups shown; the tool reports 8 groups, 2 non-actionable suppressed)

| File pair | Lines | Tokens | Verdict | Reason |
| --- | --- | --- | --- | --- |
| ptz.go:308-314 vs ptz.go:339-345 | 7 vs 7 | above threshold | intentional | Same as the threshold-4 row. |
| commands.go:123-126 vs commands.go:137-141 (`handleMutatingCommandWithV4L2Lock` vs `handlePresetWithLock`) | 4 vs 5 | above threshold | intentional | Both are lock/unlock wrappers over the same `handleMutatingCommand` call; the repetition is the documented v4l2Mu lock discipline and reads better than a closure-taking helper. |
| update.go:542-545 vs update.go:550-553 (fetch-failure vs compare-failure path in the update check) | 4 vs 4 | above threshold | intentional | Two guard branches each call `noteRetryAfter` + `recordCompletedUpdateCheck`; extracting a two-line helper hides the identical sequencing less than it costs in indirection. |
| firmware.go:273-276 vs firmware.go:299-302 (`firmwareState.set` vs `firmwareState.adopt`) | 4 vs 4 | above threshold | harmless | Idiomatic mutex-locked field setters; Go style favors such small explicit methods. |
| firmware_persist.go:92-104 vs update_persist.go:91-98 (`writeFirmwareCheckState` vs `writeUpdateCheckState`) | 13 vs 8 | above threshold | candidate | Nearly identical atomic tmp+rename persist with distinct error codes and paths; a generic `writeCheckState[T]`-style helper parameterized on path and error-code prefix (`writeCheckState(data []byte, path string, code string) error`) could absorb the shared skeleton. |
| firmware_persist.go:178-184 vs update_persist.go:176-182 (`firmwareCheckStartupDelay` vs `updateCheckStartupDelay`) | 7 vs 7 | above threshold | candidate | Identical age/cadence computation over two structurally identical cadence types; a shared `checkStartupDelay(lastCheck, now time.Time, interval, firstDelay time.Duration) time.Duration` would remove the twin. |

## Threshold 4, test files (0 clone groups)

No clone pairs printed.

## Threshold 3, test files (0 clone groups)

No clone pairs printed ("76 non-actionable, 66 filtered suppressed").

## Summary

- Clone pairs read: 1 at threshold 4 (production), 6 at threshold 3 (production), 0 at threshold 4 (tests), 0 at threshold 3 (tests). Report rows: 1 and 6, matching the tool output exactly.
- Verdict counts: intentional 5, harmless 1, candidate 2.
- Best-value candidates: `firmwareCheckStartupDelay`/`updateCheckStartupDelay` (identical 7-line bodies), `writeFirmwareCheckState`/`writeUpdateCheckState` (identical atomic-write skeleton), and, third, the suppressed-not-shapes aside: no third candidate exists at these thresholds, so no slice action is recommended beyond the two persist clones.
- What sits just under the default threshold: the four 4-vs-4/4-vs-5 mutex and guard pairs above (commands.go, update.go, firmware.go) appear only at threshold 3, and the two persist-file clones in firmware_persist.go/update_persist.go are the only pairs worth a real helper.

## Risks

- The 2026-12-06 report was not found at `docs/*/2026-12-06_00-57_*`; the default-threshold baseline it carried could not be re-checked in this run.
- The threshold-3 run suppressed 2 non-actionable groups the tool did not print, so they were not read and are not tabled.
- Token counts: art-dupl version dev prints file:line ranges but no per-pair token counts in its output; the Tokens column records "at/above threshold" instead of numbers.
- Test-file runs report large suppressed counts (26/29 and 76/66), meaning many sub-threshold test shapes exist that this run, per the 200-line limit, deliberately leaves unexamined.
