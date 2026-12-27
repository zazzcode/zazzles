# Python cost of repeated enclosing lookups

[Issue 769](https://github.com/zazzcode/zazzles/issues/769) describes repeated classification of the same assignments for every route.
A module's syntax stays fixed throughout analysis, so the reader can share the ordered binding lists and global flags.
Values and unresolved locations stay with their route. Entry completion already deduplicates gaps in first-seen order, so individual name reads can append each gap without rebuilding the earlier set.

The `scan/internal/langpy` package owns Python syntax and keeps its binding index within the module.
The shared consumer `parse.Assemble` in `scan/internal/parse` receives the `*analysis.AnalysisReport` from `langpy.Run` through the pipeline.
The report keeps the existing `analysis.EntryPoint`, `analysis.Gap` and `analysis.CandidateUse` records. No syntax nodes cross this boundary.

## Scope and exclusions

One PR against `stage`, limited to the four paths below in `scan/internal/langpy` and `.zazz/specifications/scan`.

| Path | Change | Purpose |
|---|---|---|
| `.zazz/specifications/scan/python-enclosing-cost.md` | New | Define the contract and verification steps. |
| `scan/internal/langpy/enclosing_cost_test.go` | New | Check reuse, route evidence and both generated workloads. |
| `scan/internal/langpy/enclosing_names.go` | Modified | Classify each binding once per name and append individual read gaps in order. |
| `scan/internal/langpy/unread_calls.go` | Modified | Share the existing module scope index with the lexical reader. |

Excluded are changes to existing tests, fixtures, general value joins, report formats, other languages, detection rules and cross-module caches.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

## Acceptance and verification

1. Reuse the same list for two lookups of 300 assignments in the same function. Keep lexical shadowing, comprehensions, annotations, global and nonlocal declarations unchanged. Verify with `TestPythonEnclosingCost`, `TestPythonEnclosingCostReads`, `TestEnclosingNames` and `TestEnclosingScopes`.
2. Keep one unresolved location for one name, or 80 distinct locations in source order for 80 names, on each of four routes. Quiet reads add no gaps and repeated reads of one site leave one gap at entry completion. Verify with `TestPythonEnclosingCost` and `TestPythonEnclosingCostReads`.
3. Compare both generated programs with the same benchmark file and command on the base production code and the fix. Run `go test ./scan/internal/langpy -run '^$' -bench '^BenchmarkPythonEnclosingCost$' -benchtime=1x -benchmem -count=3`. The assignments case must retain 300 entries and the names case 100, both with zero records. Report median times for each and check for lower repeated lookup cost without a wall-clock assertion.

Run the new tests under the race detector, the Python and documentation suites, the architecture baseline and vet.
