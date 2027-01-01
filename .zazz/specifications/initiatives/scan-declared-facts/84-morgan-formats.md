# 84 — Morgan format names in JavaScript and TypeScript

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

The reader recognizes five predefined Morgan request log formats.
A custom format can include the URL through a token in the text.
Keep these two decisions in their original order. Preserve the
chosen call, its spelling, the evidence and any notes.

Michael owns this T1-10 change. Branch
`scan-declared-facts-84-morgan-formats` starts at `ea3d62031` on
`scan-declared-facts-83-js-log-options`. Its inventory extends
[#1072](https://github.com/zazzcode/zazzles/pull/1072). Merge
[#1070](https://github.com/zazzcode/zazzles/pull/1070) first,
then [#1071](https://github.com/zazzcode/zazzles/pull/1071),
#1072 and this change. Check every parent and the cumulative diff
against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Use the existing `logging` family as in
[75](75-js-logger-methods.md) and [83](83-js-log-options.md).
The `JSMorganFormats` table has empty `JSMorganFormat` rows.
Each name means the format includes the URL. Every value in the
original map is true. Leave logger methods, option keys, import
checks, middleware and artifact handling separate.

Here are all whole words in JavaScript and the shared reader.
Offsets start at zero and point to the first letter at the parent.

| Word | Byte | Source and meaning |
| --- | ---: | --- |
| `combined` | 579 | [`urlLogFormats`](../../../../scan/internal/langjs/log_access.go), predefined format |
| `common` | 597 | Same map |
| `dev` | 613 | Same map |
| `short` | 626 | Same map |
| `tiny` | 641 | Same map |
| `combined` | 8960 | [`guardDescription`](../../../../scan/internal/parse/path_claims.go), ordinary verb in an explanation |

Only the last use needs a scoped explanation. The Java primitive
`short` and PHP environment values named `dev` belong to other
readers. No qualified spelling or repeated place adds a key.

- Keep the order of `useCalls`, registration before the route,
  receiver match and argument order. Keep the first path prefix,
  wildcard and break on a mismatch. Require the same identifier,
  default import and shadow checks.
- In `requestLogger` read the first named argument as a string
  literal. Strip only the delimiters. Keep raw escapes, case and
  spaces. A nonliteral makes no query. Ask once for each eligible
  literal. On a miss keep the exact substring check for `:url`,
  even inside a longer token. Make no new syntax eligible.
- Keep the same-function check after the format decision. Return
  the first qualifying registration with its binding and format
  spans. Record the skip option before any registration condition.
  Leave `requestLineLogs`, input order, joins and emission alone.

## Verification

1. Verify the parent, source bytes, aliases, users and different
   meanings independently. Derive all 112 test names under the
   12 functions in `log_access_test.go`, `declared_log_callers_test.go`,
   `log_sinks_test.go` and `log_shapes_test.go`. Require two runs
   and two passes of each, without skips.
2. Commit examples and benchmarks before production edits. Test
   the original reader twice with the full selection. Repeat on
   alternatives and the submission. Cover all five keys and case
   misses, spaces, templates, raw escapes, dynamic arguments,
   custom strings, aliases, shadowing and another module. Check
   prefix, receiver, registration order, first hit, exact spans
   and note order. Predict the identities that pass or fail for
   isolated changes to the keys and the fallback.
3. Check exact rows, misses and zero allocations. Expect 100
   tables and 878 keys, with 29 tables and 253 keys for JavaScript.
   Verify all 845 previous explanations, the one addition,
   omissions, stale entries, neighboring declarations, repeats
   and language scope. Check the inverse edits by bytes.
4. Compare visits, literal queries, hits, fallback checks, choices
   and evidence in order before joins. Compare a direct lookup
   with a switch using shared constants. Prefer the simpler
   implementation at comparable cost. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   compare all 16 JS/TS, 11 Python and 25 PHP projects by identity,
   in equal mode and by bytes against parent, lower layers,
   `stage` and the pre-74 baseline. Warm all executables. Measure
   reader time, allocations, elapsed time and CPU with at least
   24 balanced groups and identical builds as controls.
   Investigate increases.
5. Run the [contributor checks](../../../../docs/contributing.md#verification),
   formatting, vet, builds, offline suite, race tests, CLI checks
   including architecture, three separate JS tests, docs,
   selection, size with and without the body, published checks
   and hosted verification.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Link the contract and PR |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Index this document |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Record scope and dependency |
| `.zazz/specifications/initiatives/scan-declared-facts/84-morgan-formats.md` | Specify the move |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Declare format names |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Test exact membership |
| `scan/internal/analysispacks/declared_facts_test.go` | Extend the count |
| `scan/internal/langjs/log_access.go` | Ask for the existing names |
| `scan/internal/langjs/declared_morgan_formats_test.go` | Exercise the original reader |
| `scan/internal/langjs/declared_morgan_formats_bench_test.go` | Measure the same calls |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Explain the shared verb |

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

- 2027-01-01 · Pin predefined formats and the custom text fallback.
