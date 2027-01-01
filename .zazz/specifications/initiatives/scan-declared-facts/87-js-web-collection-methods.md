# 87 — Request collection methods in JavaScript and TypeScript

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Keep the existing interpretation of a method on a request collection.
For example, a header lookup lowercases the key and preserves the
written field span. A membership check succeeds with an empty value.
An unknown method lets evaluation continue.

Michael owns this T1-10 change. Branch
`scan-declared-facts-87-js-web-collection-methods` starts at `baaf0c853`
on `scan-declared-facts-86-python-regex-flags`. The inventory extends
[#1075](https://github.com/zazzcode/zazzles/pull/1075).
Merge [#1070](https://github.com/zazzcode/zazzles/pull/1070),
[#1071](https://github.com/zazzcode/zazzles/pull/1071),
[#1072](https://github.com/zazzcode/zazzles/pull/1072),
[#1073](https://github.com/zazzcode/zazzles/pull/1073),
[#1074](https://github.com/zazzcode/zazzles/pull/1074), #1075 and this
change in order. Compare each parent and the cumulative diff with
`stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Use the existing [input category](51-symfony-inputs.md#decisions)
and a separate `JSWebCollectionMethod` role. It answers one question
after the reader has identified `searchParams`, `headers`, `cookies`
or `formData`. Which operation does the written method select?
All four receivers accept all nine spellings in this reader.
Preserve that behavior even when a runtime library differs.

| Method | Existing decision |
| --- | --- |
| `get` | Read the first key |
| `getAll` | Read the first key and use the list type |
| `has` | Handle the call without a source |
| `keys`, `values`, `entries`, `toString`, `forEach`, `getSetCookie` | Read an iterable without a field |

`scan/internal/langjs` owns the JS/TS syntax. The `value` and
handled flag from `flow.webCall` stay in that package. The reader
uses `analysis.Dependency`, `analysis.Evidence` and `analysis.Gap`
for sources, transfers and gaps. The pipeline still passes the
JS/TS report (`*analysis.AnalysisReport`) to `parse.Assemble`.

- Extract the call branch of the 128-line `flow.webValue` as
  `flow.webCall` under the [function size rule](../../../standards/code-structure.md#2-file-size-thresholds).
  Preserve the guards, import and shadow checks, property text,
  `webRecv` and `keyFragment` order. Keep key extraction before
  dispatch, including on a miss and for other receiver kinds.
- Keep the origin lookup before method selection. Compare a
  typed lookup with four nonzero outcomes against a compiled
  switch sharing constants with a private membership table.
  Prefer a single direct lookup at comparable cost. Keep receiver
  checks and all evidence construction in the reader.
- For literal keys keep the first argument, raw text, first string
  fragment and original case in the projection. Lowercase the
  stored field only for headers. An empty key has no projection.
  A dynamic or missing key gives an unknown source and the same
  gap. It carries no next kind.
- Preserve the single-value types for query, headers, cookies
  and form data. `getAll` overrides the type with `string[]` and
  retains `cookie` or `formEntry` where applicable. Keep the
  conversion to the wire type in `recordWebOrigin`.
- A bound source of the same origin keeps its source and gaps.
  Append the request read before the field projection. Preserve
  fresh records on different origins. Leave the remaining
  request, fetched response and form entry arms, awaiting,
  member reads, later evaluation and joins unchanged.

## Source inventory

These are zero-based first-letter bytes in the parent
[web_request.go](../../../../scan/internal/langjs/web_request.go).
The last two columns cover whole words in JS/TS and shared Go
reader literals. A place is one package, file, declaration and word.

| Name | Moving bytes | Occurrences | Places |
| --- | --- | ---: | ---: |
| `get` | 10864 | 20 | 17 |
| `getAll` | 10871, 11113 | 2 | 1 |
| `has` | 11517 | 35 | 33 |
| `keys` | 11557 | 8 | 7 |
| `values` | 11565 | 10 | 10 |
| `entries` | 11575 | 5 | 4 |
| `toString` | 11586 | 7 | 6 |
| `forEach` | 11598 | 2 | 2 |
| `getSetCookie` | 11609 | 1 | 1 |

There are 90 occurrences in 89 literals at 81 places. One prose
literal repeats `keys`. Moving ten occurrences leaves 80 at 72
places. Keep uppercase verbs, qualified forms such as `Object.keys`,
the `headers.get(` text check, generic collections, configuration,
SQL, callbacks and route methods separate. The original 26 case
labels include 17 outside the collection arm with nine distinct
spellings. The second `getAll` is a comparison.

Remove the seven explanations for moved names. Only `getAll` and
`getSetCookie` lacked one. Move the `slice` explanation to the
extracted declaration with its reason unchanged. Preserve every
other explanation and add no new exception.

## Verification

1. Repin source positions, roles, repetitions, receiver order,
   callers and both residual lists. Independently predict the
   four existing roots `TestNextWebRequestOrigins`,
   `TestNextCookieBindingAndSensitiveProjection`,
   `TestNextPhase2FlowAndEntries` and `TestNextRouteHandlersAndWrappers`.
   None has subtests. Require two runs and two passes each.
2. Commit tests and benchmarks before production. Independently
   check the original and repeat on both alternatives and the
   submission. Include the four roots and all new reader tests.
   Exercise every name on each receiver, misses, aliases,
   shadowing, computed members, dynamic keys, bounds, source
   spans, transfers, gaps and other receiver arms. Verify exact
   affected and unaffected identities twice for isolated controls
   including a same-count swap and the second `getAll` decision.
3. Check sorted names, values or shared constants, exact misses,
   zero allocations and the additive registration. Expect 105
   tables with 910 keys, including 30 with 262 for JavaScript.
   Verify 851 explanations become 844. Test omissions, stale
   places, neighboring declarations, repetitions, punctuation,
   restored literals and reader scope. Reverse existing-file
   edits by bytes.
4. Compare ordered receiver, key, method, origin, source, transfer,
   gap and result events before joins. Count work separately from
   timing. Check identical application identities, equal mode and
   bytes for all 16 JS/TS, 11 Python and 25 PHP projects against
   parent, earlier layers, `stage` and the pre-74 baseline under the
   [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Warm each binary. Measure the reader, enclosing evaluation,
   allocations, startup, elapsed and CPU time with 24 balanced
   orders and same-build controls. Investigate increases.
5. Run [contributor checks](../../../../docs/contributing.md#verification),
   formatting, vet, builds, offline and race tests, CLI and
   architecture checks, separate JS tests, docs, selection,
   both size checks, hosted verification and trial merges both
   ways. Replay the published commands in a clean shell.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Link the contract and PR |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Index this document |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Record scope and dependency |
| `.zazz/specifications/initiatives/scan-declared-facts/87-js-web-collection-methods.md` | Specify this move |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Declare the nine names |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Check names and lookup cost |
| `scan/internal/analysispacks/declared_facts_test.go` | Extend the count |
| `scan/internal/langjs/web_request.go` | Isolate call handling and use declared methods |
| `scan/internal/langjs/declared_web_collection_test.go` | Check original reader results |
| `scan/internal/langjs/declared_web_collection_bench_test.go` | Measure the same paths |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Drop seven reasons and retain the form entry reason |

## Delivery

One PR, ten counted files and one scoped fixture. Revert as a
unit. Keep existing cases, goldens, thresholds, shared standards,
skills and CI intact. Item 27 and Track 2 stay separate.

**Implementation prompt.** Work in the assigned checkout. The
lead owns the listed edits and evidence. Check scope and original
reader independently. Stop for another writer, changed results,
unresolved cost or owner decision. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Verify reviews and outcomes and notify Michael of Ready and merge
order immediately. Michael retains approval and merge.

## Open questions

None.

## Change log

- 2027-01-01 · Pin the request collection dispatch and the nine method names.
