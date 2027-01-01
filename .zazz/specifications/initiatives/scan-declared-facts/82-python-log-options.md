# 82 — Python logging options

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A package logger can write keyword arguments as fields. Three
options control the call itself. The reader also checks whether a
line writes only harmless values. It must still inspect a request
for a traceback before omitting the option from that check.

Michael owns this T1-5 and T1-9 change. Branch
`scan-declared-facts-82-python-log-options` starts at `b11bf9bec` on
`scan-declared-facts-81-python-url-patterns`. It depends on the Python
registry and count in [#1070](https://github.com/zazzcode/zazzles/pull/1070).
Merge #1070 first. Check each layer against its base and the combined
change against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Follow [contract 76](76-python-logger-methods.md). Use the existing
`logging` family for a separate role, `PythonLogOption`. The new
`PythonLogOptions` table answers which raw keyword names to omit
from a field or content check. The reader still selects the call.
The [setting category](63-java-annotation-elements.md) covers
configuration across families. These three names belong to logging.

| Keyword | `pyCallOptions` | `pyLogFields` | `writesTraceback` |
| --- | ---: | ---: | ---: |
| `exc_info` | 675 | 6312 | 11037 |
| `stack_info` | 693 | 6324 | — |
| `stacklevel` | 713 | 6338 | — |

The seven offsets count from zero at the first letter on the parent.
The map and traceback comparison are on lines 20 and 303 of
[log_content.go](../../../../scan/internal/langpy/log_content.go).
The three cases are on line 176 of
[logging.go](../../../../scan/internal/langpy/logging.go).
Each is a distinct file, declaration and word. None needs a scoped
explanation. Check assembled spellings, aliases, repetitions, case
variants and other readers before editing.

- In `visiblyHarmless`, check arguments and traceback first. A bare
  identifier uses `file` and `flush`, even for an imported logger
  function. A call through an attribute uses the three options.
  Preserve the `level` test, the positional count, evaluation of
  other values and final receiver and binding checks.
- In `writesTraceback` retain the method and qualified exception
  tests. Ask for the first exact `exc_info` by a constant from
  the table. Only absence, `False` and `None` avoid the keyword
  branch. Keep the other two options out of this decision.
- In `pyLogFields` keep a fresh slice, clear the matching positions
  and retain the other values. Compare one table query per keyword
  with the original compiled switch using shared constants, as in
  [contract 53](53-python-framework-calls.md). Prefer the simpler
  choice at comparable cost. Keep the empty result and input intact.
- In [calls.go](../../../../scan/internal/langpy/calls.go) the
  privacy check receives the original arguments. A package logger
  combines the remaining fields in order. A bound logger can
  carry them into a later call. The configured log collector
  makes its own selection in
  [configured_logging.go](../../../../scan/internal/langpy/configured_logging.go).
  Keep the separate standard keywords, binding rules, argument
  evaluation and resulting order, IDs, evidence and gaps.

## Verification

1. On the parent, count all 299 identities under the 16 test
   functions in `log_calls_test.go`, `declared_log_callers_test.go`,
   `declared_log_methods_test.go` and `configured_logging_test.go`.
   Check the expected names from source against runs and passes.
2. Commit new tests before production. Run each name twice on the
   original reader, both candidates and the submitted code. Require
   every run and pass, with no skips. Check these distinctions.

   | Test | Observation |
   | --- | --- |
   | `TestPythonLogOptionFields` | Each keyword between retained fields, exact case, unchanged input, order, positions and empty result |
   | `TestPythonLogOptionContent` | Logger attributes, bare aliases, print, shadowing, level and misses |
   | `TestPythonLogOptionTraceback` | First exact keyword, raw false and none, parentheses, zero and method priority |
   | `TestPythonLogOptionBindings` | Package and bound calls, original argument evidence, configured values and nearby fields |

3. Predict exact negative controls at each site, including a key
   replacement that keeps the count and an order change. Check
   unchanged identities as well. Verify the inverse edits by bytes.
   Test the three rows, near misses and zero allocations. Expect
   98 tables and 862 keys, including 27 Python tables and 238 keys.
   Verify all 838 explanations, stale, repeated and neighboring
   uses, other readers and the unchanged architecture baseline.
4. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   compare 11 Python, 16 JS/TS and 25 PHP project identities and
   bytes in equal mode against the parent, `stage` and the pre-74
   baseline. Count ordered work, hits and misses outside timings.
   Warm the executables. Compare the reader and the full runs over
   at least 24 balanced groups with identical-binary controls,
   allocations, elapsed time and child CPU. Investigate increases.
5. Run the [contributor checks](../../../../docs/contributing.md#verification),
   formatting, builds, vet, offline suite, affected race tests,
   CLI checks, three separate non-race JS tests, documentation,
   size with and without the body, test selection, published
   commands and hosted checks.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Link this contract and its PR |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Index this contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Record the role and dependency |
| `.zazz/specifications/initiatives/scan-declared-facts/82-python-log-options.md` | Define the comparison |
| `scan/internal/analysispacks/declared_facts_python.go` | Declare the logging options |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Test the option table |
| `scan/internal/analysispacks/declared_facts_test.go` | Extend the inventory |
| `scan/internal/langpy/log_content.go` | Select call options and the traceback keyword |
| `scan/internal/langpy/logging.go` | Filter fields by the same names |
| `scan/internal/langpy/declared_log_options_test.go` | Exercise the original consumers |
| `scan/internal/langpy/declared_log_options_bench_test.go` | Measure the same calls |

## Delivery

One PR, eleven counted files. Revert as a unit. Leave existing
cases, fixtures, goldens, CI, thresholds, shared standards and
skills alone. Item 27 and Track 2 stay separate.

**Implementation prompt.** Use the assigned checkout. The lead
owns the listed edits and run log. Check scope and original
behavior independently before production edits. Complete the
verification above. Stop for another writer, changed behavior,
unresolved cost or owner decision. Follow the current
[review and response process](../../../standards/pr-process.md#review-passes-run-in-series).
Report verified Ready and merge order immediately. Michael
retains approval and merge.

## Open questions

None.

## Change log

- 2026-12-31 · Pin the seven sites and the narrower traceback rule.
