# 88 — Awaited request reads in JavaScript and TypeScript

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Preserve the reader's decision about an awaited request read.
For example, `await file.text()` on a bound form entry keeps a
modeled request read. `file.stream()` can supply the same kind
of content, but awaiting it still leaves a gap.

Michael owns this T1-10 change. Branch
`scan-declared-facts-88-js-web-awaitables` starts at `08d130b2d`
on `scan-declared-facts-87-js-web-collection-methods`. The
inventory extends [#1076](https://github.com/zazzcode/zazzles/pull/1076).
Merge [#1070](https://github.com/zazzcode/zazzles/pull/1070),
[#1071](https://github.com/zazzcode/zazzles/pull/1071),
[#1072](https://github.com/zazzcode/zazzles/pull/1072),
[#1073](https://github.com/zazzcode/zazzles/pull/1073),
[#1074](https://github.com/zazzcode/zazzles/pull/1074),
[#1075](https://github.com/zazzcode/zazzles/pull/1075), #1076
and this change in order. Check the parent and cumulative changes
against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Declare an empty `JSWebAwaitable` role under the existing
[input category](51-symfony-inputs.md#decisions).
It answers only the last question in `flow.webAwaitable`.
Does the receiver kind plus a dot and the written property
match one of the nine existing spellings? The variable name
can differ. Keep the case and punctuation.

`scan/internal/langjs` owns JS/TS syntax. The boolean and the
callers' `value` stay local. Sources, transfers and gaps use
`analysis.Dependency`, `analysis.Evidence` and `analysis.Gap`.
The pipeline still passes the JS/TS report
(`*analysis.AnalysisReport`) to `parse.Assemble`.

- Keep the first `webRecv` check, the nil and call guards,
  local async helper resolution, member check, receiver lookup
  and property guard in order. Keep the existing concatenation.
  Compare direct membership with a compiled switch sharing the
  declared spellings. Prefer direct lookup at comparable cost.
- In `flow.webValue` keep the unwrapped test, evaluation of the
  original child, form promise conversion and `await_request_read`.
  A miss leaves evaluation to later code.
- In `flow.awaited` keep API and database precedence. Check
  the inner call only with web context. Preserve the supplied
  value, transfer span and gaps, including when the parser
  blanked the await token. A miss adds `async_response_unresolved`
  and transfers as `await`. A failed test can run again here.
- Leave the [collection methods](87-js-web-collection-methods.md),
  17 other bare method labels, receiver kinds, property checks,
  sources, helpers and joins alone.

## Source inventory

At `08d130b2d` each name occurs once as a whole word in
[web_request.go](../../../../scan/internal/langjs/web_request.go).
Bytes start at zero on the first letter. The JS/TS and shared
readers contain no other occurrences of these nine whole names.

| Qualified name | Line | Byte |
| --- | ---: | ---: |
| `request.json` | 434 | 13936 |
| `request.text` | 434 | 13952 |
| `request.arrayBuffer` | 434 | 13968 |
| `request.blob` | 434 | 13991 |
| `request.bytes` | 434 | 14007 |
| `request.formData` | 434 | 14024 |
| `formEntry.arrayBuffer` | 435 | 14046 |
| `formEntry.text` | 435 | 14071 |
| `formEntry.bytes` | 435 | 14089 |

For a stable request receiver, `request.formData` already
returns `formDataPromise` from `webRecv`. Preserve the later
label even though the earlier test succeeds. `clone` also
qualifies earlier. It has no label here. The remaining eight
can reach this comparison. Comments and the upload example in
`analysispacks` are outside the reader inventory.

## Verification

1. Recount both lists and other switches. Verify exact positions,
   calls, roles, aliases and scope independently. Predict four
   original Next roots and `TestJSWebCollectionKeys` with its ten
   children. Require all 15 names twice, with no skips.
2. Commit independent reader examples and benchmarks before
   production. Verify both callers separately on hits and misses,
   then the enclosing evaluation. Check evidence spans, types,
   transfers, gaps, early returns, precedence and unchanged work.
   Check case, computed access, bindings, wrappers, wrong receivers
   and async helpers. Run all selected identities twice on the
   original reader, both alternatives and the submission. Use
   isolated changes with exact affected and unaffected names.
3. For `request.formData` check the ordinary early path, direct
   membership and an isolated probe suppressing just that shortcut.
   A wrong ninth spelling must fail under the probe. Check sorted
   keys, misses, categories and lookup allocations. Expect 106
   tables and 919 keys, including 31 and 271 for JS. Remove nine
   words from the JS list. Keep all 844 explanations. Check each
   omission, stale rows, reintroductions, repeats, neighbors and
   language scope. Reverse existing-file edits to the parent bytes.
4. Compare ordered operations before joins separately from timing.
   Verify all 16 JS/TS, 11 Python and 25 PHP project identities in
   equal mode and by bytes across the parent, alternatives, lower
   layers, `stage` and pre-74 baseline under the
   [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Warm the executables. Balance all 24 orders with same-build
   controls. Check predicate, callers, allocations, startup, CPU
   and elapsed time. Investigate increases.
5. Run [contributor checks](../../../../docs/contributing.md#verification),
   formatting, vet, builds, offline and race suites, separate JS
   cases, CLI and architecture checks, documentation, selection,
   both size checks, hosted verification and trial merges in both
   orders. Replay the published commands from a clean shell.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/initiatives/scan-declared-facts/88-js-web-awaitables.md` | This contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Role and delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/langjs/declared_web_await_test.go` | Both consumers and evaluation |
| `scan/internal/langjs/declared_web_await_bench_test.go` | Predicate and caller costs |
| `scan/internal/langjs/web_request.go` | Replace only the last comparison |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Membership role and names |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Independent names and misses |
| `scan/internal/analysispacks/declared_facts_test.go` | One additive count |

## Delivery

One PR, ten counted files. Revert as one unit. Preserve all prior
tests, fixtures, goldens, thresholds, standards, skills and CI.
Keep item 27 and Track 2 separate.

**Implementation prompt.** Stay in the assigned checkout. The lead
owns the listed edits and evidence. Use independent scope and
original-reader checks. Stop for competing work, changed behavior,
unresolved cost or owner decision. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish and verify reviews and separate outcomes. Tell Michael
the verified Ready state and merge order immediately. He retains
approval and merge.

## Open questions

None.

## Change log

- 2027-01-01 · Pin the nine qualified names and both await paths.
