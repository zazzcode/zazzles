# Python cost of repeated enclosing lookups

[Issue 769](https://github.com/zazzcode/zazzles/issues/769) covers one repair in `scan/internal/langpy`. Share the immutable lexical binding result across handlers in a module, including the function’s global flag. Keep each route’s values and unresolved locations separate. Avoid rebuilding the accumulated gap set on each individual name read.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. Classify repeated assignments only once per scope and name. Keep lexical shadowing, annotations and global declarations unchanged.
2. Keep the order, locations and count of distinct unresolved names on each route. Preserve quiet evaluations and repeated reads.
3. Measure both generated issue programs with identical commands before and after the change. Use semantic assertions and benchmarks without wall-clock test thresholds.

## Verification

One PR against `stage`, estimated 4 counted files. Use synthetic programs based on the issue in `TestPythonEnclosingCost`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).
