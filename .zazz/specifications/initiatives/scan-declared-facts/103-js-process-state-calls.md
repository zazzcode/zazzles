# 103 — JavaScript and TypeScript process state calls

[Declared facts](index.md) · [Plan](implementation-plan.md#parallel-preparation-for-track-1) · [History](../../index.md#declared-facts)

[Purpose](#purpose) · [Design](#design) · [Inventory](#inventory) · [Files](#files) · [Verification](#verification) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Purpose

The reader recognizes `process.cpuUsage()` in a response body
and in a field of an inline document. Both checks ask the same
question about the member. A local binding named `process` can
change the answer about the receiver. Move only the three existing
member names into the JavaScript declarations. Keep every reader
decision and output byte.

Michael owns this T1-9 change. Compare
`scan-declared-facts-103-js-process-state-calls` with
`scan-declared-facts-100-js-axios-url-methods` at `a238170fd`.
At `stage` commit `c51d0d39d`, the parent
[#1099](https://github.com/zazzcode/zazzles/pull/1099) was unmerged.
Its [contract](100-js-axios-url-methods.md) uses the same insertion point
on that base in `.zazz/specifications/index.md` and
`.zazz/specifications/initiatives/scan-declared-facts/index.md`.
Keep the reviewed rows and the test repair that branch carries.
No separate issue or milestone.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader rules](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema),
[shared design](implementation-plan.md#shared-design) and
[verification example](95-js-page-globals.md#verification).

## Design

Use the existing [exposure family](../../../../scan/internal/analysispacks/families.go)
for JavaScript and TypeScript. The [Node diagnostic contract](../../../../scan/internal/analysispacks/exposure.go)
describes runtime state with `process.memoryUsage()` as an example. Give that family a private
`tagExposure` constant and declare `NodeProcessStateCalls` with
one empty `NodeProcessStateCall` row per exact member. No shared
category, language condition or change to the family.

In [stateOperand](../../../../scan/internal/langjs/exposure.go),
preserve the member call shape and the object and property checks.
Try `metrics` with `promRegister` first. If that succeeds, return
immediately. Otherwise ask `analysispacks.NodeProcessStateCalls.Get(method)`
once. Call `processObject` only on a hit. Keep its identifier,
module, import and shadow checks at the original node. On success
use `analysispacks.NodeProcess + "." + method` and
`analysis.ExposureRuntimeState`. Preserve the empty `exposureOp`
and false on a miss. Keep the existing treatment of arguments.

A qualified key would repeat the receiver decision. A second
map at startup would duplicate the table. A predicate around
the table would preserve the switch shape. Compare it with
direct lookup, which keeps the membership test visible at the
single use.

Keep both callers independent.

- `exposureOps` checks the response method and handler, takes
  the first argument and can unwrap one await. It passes the
  response call as the binding context. Preserve the exact operand,
  sink, operation and subject. Keep the registration path separate.
- [walkInlineDocument](../../../../scan/internal/langjs/rendered_document_content.go)
  checks an expression outside a `$ref` field with the expression
  itself as binding context. It uses only the boolean. Keep the
  first witness, traversal order, limits and rejection behavior.
  Preserve the order, text handling and spans of `analysis.Evidence`
  returned by `inlineDocumentation`.

Leave `analysis.CandidateUse`, the existing `NodeDiagnosticOutput`
contract and policy unchanged. Leave the five response methods,
`env`, `versions`, `stack`, process exits, parser and bindings alone.

## Inventory

At `a238170fd`, `processStateCalls` in `exposure.go` has one
declaration at line 29 and one lookup at line 109. The first
letters have these zero-based byte offsets in source order.

| Member | Offset |
| --- | ---: |
| `memoryUsage` | 1187 |
| `cpuUsage` | 1208 |
| `resourceUsage` | 1226 |

Each spelling occurs once in a JS reader literal and never in a
shared parser literal. There are no embedded matches, existing
table roles or scoped explanations for these three names. The Node contract mentions
`process.memoryUsage()` in prose. Keep it. The receiver already
has the separate constant `NodeProcess`. Keep all 879 explanations.

## Files

Allow eleven counted files. Keep the JavaScript rows together in
their existing 966-line file. The [rows convention](implementation-plan.md#the-row-and-the-table)
requires one file per language. The [ownership check](../../../../scan/cli/reader_names_test.go)
derives the language from that file name.

- In `scan/internal/langjs/`, replace only the map and membership
  check in `exposure.go`. Add `declared_process_state_calls_test.go`
  and `declared_process_state_calls_bench_test.go`.
- In `scan/internal/analysispacks/`, name the family tag in
  `declared_facts.go`. Add the rows in `declared_facts_javascript.go`
  and independent lookup checks in `declared_facts_javascript_test.go`.
  Add only the new count of three in `declared_facts_test.go`.
- In `.zazz/specifications/`, add the history entry to `index.md`.
  Under `initiatives/scan-declared-facts/`, add this contract and
  link it from `index.md` and `implementation-plan.md`.

## Verification

1. Commit the reviewed design first. Commit reader tests and
   benchmarks before production changes. In `TestNodeProcessStateResponse`
   and `TestNodeProcessStateDocument`, exercise all three names
   in JS and TS through each caller independently, even when the
   other would reject the input. Include an unknown member, wrong
   case, missing call, wrong receiver, local and imported bindings,
   shadowing, a metrics call, a property and a response without a
   usable argument. Check awaited values, first witness and the
   `$ref` exclusion. Check the full result and ordered evidence.
   Derive test identities independently and run twice on each
   reader without skips.
2. In `TestNodeProcessStateLookup`, check sorted names, hits, misses
   and zero lookup allocations. Run `TestDeclaredCategories`,
   `TestDeclaredFactsCount` and `TestReaderNames`. Verify category
   and adapter, offsets, multiplicity and order. Require 115 tables, 1,005 entries and 879 explanations
   to become 116, 1,008 and 879. Only the three names leave the JS
   word inventory. Test a same-count substitution, omission,
   stale and neighboring explanations and byte-for-byte reversal.
3. Run `TestArchitectureBaseline` with the golden unchanged. Require equal mode,
   exact identities and identical bytes in `TestCompareApplications`
   for 11 Python, 16 JS/TS and 25 PHP in-tree projects against the
   parent and `dbc13f08f`. Include `package_folders` on both sides.
4. Compare ordered work separately from warm balanced measurements
   of `BenchmarkNodeProcessState` for both caller paths and
   `TestCompareApplications`. Include
   same-binary controls, elapsed and CPU time, startup and
   allocations. Investigate increases.

## Delivery

**Implementation prompt.** Use only the assigned checkout.
The lead owns edits and the [execution record](../../../standards/agent-execution.md#execution-records).
Obtain independent scope and original-reader checks. Stop affected
work for a changed output, unexpected writer or unresolved decision.
Keep contract 25, item 27 and Track 2 separate. Revert this PR as a unit.

Complete the [local and hosted checks](../../../standards/pr-process.md#zazzles-checks-for-the-pr-skills).
Include the [test change alert](../../../standards/pr-process.md#test-change-alert)
for the added count. Publish independent reviews and separate linked
outcomes. Notify Michael after verifying Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-02 · Specify the three existing process state calls.
