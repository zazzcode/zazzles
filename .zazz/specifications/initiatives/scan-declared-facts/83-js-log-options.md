# 83 — JavaScript and TypeScript logger options

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A logger can attach values to every line it writes. The reader
checks the values supplied at construction and on child loggers.
Eleven option keys let it skip a value. Keep the reader's decision
for each key, including unknown values beside ordinary fields.

Michael owns this T1-9 and T1-10 change. Branch
`scan-declared-facts-83-js-log-options` starts at `083a6d811` on
`scan-declared-facts-82-python-log-options`. Its inventory extends
the count from [#1071](https://github.com/zazzcode/zazzles/pull/1071).
Merge [#1070](https://github.com/zazzcode/zazzles/pull/1070) first,
then #1071, then this change. Check each parent and the cumulative
diff against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Use the existing `logging` family as in
[75](75-js-logger-methods.md) and [82](82-python-log-options.md).
The `JSLogOptions` table has empty `JSLogOption` rows. It answers
which object keys `harmlessLoggerOptions` can skip for Pino and
Winston. Keep `JSLogMethods` independent.

These offsets count bytes from zero to the first letter in
`unwrittenLoggerOptions` on the parent in
[log_content.go](../../../../scan/internal/langjs/log_content.go).

| Key | Offset | Key | Offset |
| --- | ---: | --- | ---: |
| `level` | 7650 | `levels` | 7665 |
| `format` | 7681 | `transport` | 7697 |
| `transports` | 7716 | `timestamp` | 7736 |
| `enabled` | 7756 | `silent` | 7773 |
| `exitOnError` | 7789 | `exceptionHandlers` | 7810 |
| `rejectionHandlers` | 7837 | | |

- Keep TypeScript unwrapping and the call case before the object
  check. Share only the spelling `JSLogTransport` with the member
  comparison at byte 8174. Keep `destination` first, the second
  member read on a miss and the import check after a match. No
  object membership test can establish a Pino call.
- Preserve named child order. Read the original text. For a pair,
  trim the single and double quote characters around the key as
  before. Skip comments. Ask the table once for each other child.
  On a miss check the entire child with `visiblyHarmless`. Stop
  at the first failure.
- In `harmlessLogger` retain declaration depth, receiver and
  binding checks. Keep the first factory argument. For `child`
  check metadata first, then the second argument and the parent.
  Leave [configuredLogEmission](../../../../scan/internal/langjs/configured_logging.go)
  and the [binding walk](../../../../scan/internal/langjs/log_sinks.go)
  unchanged. Preserve argument positions, IDs, joins, gaps and
  source evidence.

## Verification

1. Check the parent source, aliases, spellings and consumers
   independently. Derive all 271 names under the 16 functions
   in `configured_logging_test.go`, `declared_log_methods_test.go`,
   `declared_log_callers_test.go`, `log_sinks_test.go` and
   `log_shapes_test.go`. Require exact runs and passes twice,
   without skips.
2. Commit new examples and benchmarks before production changes.
   Run the full selection twice on the original, alternatives
   and submission. Check all 11 keys and case variants, quote
   forms, shorthand, spread, computed keys, comments, duplicate
   positions, ordinary fields, the first failure and a TypeScript
   wrapper. Compare factory and child arguments, Pino stream
   calls, a wrong receiver and an alias. Test the binding and
   source span separately. Predict the exact changed and unchanged
   cases for isolated substitutions in both decisions.
3. Check exact keys, misses and zero allocations. Expect 99 tables
   and 873 keys including 28 JavaScript tables and 248 keys.
   Reconcile 27 whole occurrences at 19 places. Twelve leave.
   Keep the four partial matches outside the whole-word check.
   Add seven explanations for the 15 remaining occurrences.

   | Word | Other meanings |
   | --- | --- |
   | `enabled` | Shell state in `commandCall` six times and `nodeShellOption` four times, plus a Next.js message |
   | `level` | Object depth in a helper explanation |
   | `levels` | Router depth and callback depth in two messages |
   | `transport` | GraphQL scope message |

   Preserve the other 838 explanations. Test all 845 omissions,
   stale entries, repetitions, neighbors and language scope.
   Verify the inverse edits by bytes.
4. Compare ordered work before joins separately from timing.
   Compare the direct lookup with a compiled switch using shared
   constants. Prefer the simpler choice at comparable cost.
   Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   compare all 16 JS/TS, 11 Python and 25 PHP projects in equal
   mode and by identity and bytes against parent, lower layers,
   `stage` and the pre-74 baseline. Warm all executables. Use at
   least 24 balanced groups with identical-binary controls for
   reader time, allocations, elapsed time and CPU. Investigate
   increases.
5. Run the [contributor checks](../../../../docs/contributing.md#verification),
   formatting, vet, builds, offline suite, affected race tests,
   CLI checks including architecture, three separate JS tests,
   docs, selection, size with and without the body, published
   checks and hosted verification.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Link the contract and PR |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Index this document |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Record scope and dependency |
| `.zazz/specifications/initiatives/scan-declared-facts/83-js-log-options.md` | Specify the move |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Declare option keys |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Test exact membership |
| `scan/internal/analysispacks/declared_facts_test.go` | Extend the count |
| `scan/internal/langjs/log_content.go` | Ask for the existing names |
| `scan/internal/langjs/declared_log_options_test.go` | Exercise the original reader |
| `scan/internal/langjs/declared_log_options_bench_test.go` | Measure the same arguments |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Explain seven places |

## Delivery

One PR, ten counted files and one scoped fixture. Revert as a
unit. Keep goldens, existing cases, thresholds, skills, CI and
shared standards intact. Item 27 and Track 2 stay separate.

**Implementation prompt.** Use the assigned checkout. The lead
owns the listed edits and records. Check scope and original tests
independently. Stop for another writer, any change in results,
unresolved cost or owner decision. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series)
and verify the outcomes. Report Ready and merge order immediately
after verification. Michael retains approval and merge.

## Open questions

None.

## Change log

- 2027-01-01 · Pin option membership and the separate Pino member.
