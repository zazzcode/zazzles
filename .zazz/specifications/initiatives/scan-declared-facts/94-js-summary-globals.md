# 94 — JavaScript and TypeScript summary globals

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A callable summary may treat a read of `Math.PI` as a constant.
A local binding called `Math` can change the answer. Preserve
that distinction while moving the ten existing candidate names
to the JavaScript rows file. Michael owns this T1-9 change and
approved two independent tables under `language_global`. This
change covers the summary question alone.

Use `scan-declared-facts-94-js-summary-globals` from
`scan-declared-facts-93-js-builtin-objects` at `05345eeb9`
([#1086](https://github.com/zazzcode/zazzles/pull/1086)).
No separate issue or milestone.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader rules](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema) and
[shared design](implementation-plan.md#shared-design).

## Design

[The summary walker](../../../../scan/internal/langjs/callable_summary_scan.go)
and [witness compiler](../../../../scan/internal/langjs/js_summary_witness.go)
ask `moduleBindingClass` about a name. Preserve their different
entry conditions. Keep imports, including stable JSON imports,
and module declarations ahead of the single membership check.
Keep the short circuit before shadows and writes, both write
kinds, the function check and the empty result on a miss.
Calls on an object still need their own rules. No new language,
evidence, decision, provider or format behavior.

Use one `JSSummaryGlobal` row type for exact membership. Compare
the presence result from `JSSummaryGlobals.Get` with a boolean
helper around that read. Prefer the direct call when equivalent.
Register `tagLanguageGlobal` as the [approved shared category](implementation-plan.md#adding-roles-across-languages).
This category identifies globals a language or runtime supplies
without an import. The seven candidates in [contract 93](93-js-builtin-objects.md)
also occur here. Reuse their spelling constants. Share
`JSBoolean` with the other six files, including the prefix
`Boolean(` and the field between parseFloat and structuredClone.
Keep both spaces. Use row literals for Infinity and NaN. Leave the
32 page globals independent. Eight names overlap. Promise belongs
to the page list alone among these three questions.

The ten key expressions in `summaryBuiltinConstants` begin at
these zero-based byte offsets, including the qualifier or quote.
Math 8453, JSON 8481, Number 8509, String 8540, Boolean 8570,
Array 8587, Object 8617, Date 8647, Infinity 8675 and NaN 8694.
The three new names have ten whole occurrences at nine places and
one prefix in production strings in `langjs`, none in `parse`.
The source check cannot recognize all runtime assembly. Preserve
comments and the explanatory text in `guard_contracts.go`.

## Verification

1. Run the 54 original roots twice. Require 683 identities, no
   failures or skips. Select the existing builtin objects, call
   index, independent results, callable summaries, summary and
   shadow parity, JS witnesses, callbacks, logs, receiver and page
   call examples. Keep the optional external project disabled.
   Commit `TestJSSummaryGlobal` examples and
   `BenchmarkJSSummaryGlobal` before production. Check all ten
   names through both callers in JS and TS, parameter reads,
   reasons and spans. Include similarly spelled misses, imported
   and local names, shadows, writes and the separate memberships.
   Exercise native and locally bound Boolean calls and operand
   conversions independently.
2. Compare identities twice on original, both alternatives and
   submitted code. Predict affected and unaffected names before
   equal-count key swaps and isolated binding changes. Check
   probe order, positions and outcomes separately from timing.
   Reject swapped events and changed spans at identical totals.
3. Use `TestJSSummaryGlobalLookup`, `TestDeclaredFactsCount` and
   `TestDeclaredCategories` for lookup results, zero lookup
   allocations, categories and counts. Require 113 tables with
   966 entries, of which 35 tables with 301 entries are JS/TS.
   Reverse every production edit byte for byte. Check all 870
   fixture reasons, omissions, stale and repeated places,
   `TestReaderNames` and both inventories. No fixture edit.
4. Match all 11 Python, 16 JS/TS and 25 PHP project identities,
   equal mode and report bytes with the parent and cumulative
   baseline under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Use warmed balanced comparisons, identical executables as
   controls, CPU, elapsed time, startup and allocation measurements.
   Investigate increases and record limits.
5. Follow [verification](../../../../docs/contributing.md#verification)
   for formatting, build, vet, offline and race suites, isolated
   JS and CLI checks, selection, documentation, both size checks,
   trial merges, command replay and hosted jobs.

## Files

The eight additional positions below count from zero at the
first letter of Boolean. Preserve every occurrence independently.

| Path | Change |
| --- | --- |
| `.zazz/specifications/initiatives/scan-declared-facts/94-js-summary-globals.md` | New contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Link approved role and delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/analysispacks/declared_facts.go` | Shared category |
| `scan/internal/analysispacks/declared_facts_test.go` | Add category and table count |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Row, table and spelling |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Independent lookup expectations |
| `scan/internal/langjs/declared_summary_globals_test.go` | New binding and caller examples |
| `scan/internal/langjs/declared_summary_globals_bench_test.go` | New reader measurements |
| `scan/internal/langjs/callable_summary_scan.go` | Move ten candidates and use one presence check |
| `scan/internal/langjs/document_operand_checks.go` | 5759 |
| `scan/internal/langjs/document_operand_values.go` | 4219 prefix and 4244 name |
| `scan/internal/langjs/js_summary_witness.go` | 10498 |
| `scan/internal/langjs/log_classes.go` | 5549 and 5575 |
| `scan/internal/langjs/log_content.go` | 915 |
| `scan/internal/langjs/page_calls.go` | 25501 |

## Delivery

One PR after #1086, 17 counted files. Roll back as a unit.
Preserve existing assertions, fixtures, thresholds, goldens,
standards, skills and CI. Keep contract 25, item 27, Track 2 and
the page table separate.

**Implementation prompt.** Use only the assigned checkout. The
lead owns edits and the run log. Use independent scope and
original-reader checks. Stop the affected work for conflicting
edits, behavior changes or unresolved decisions. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish each review and its linked outcome. Notify Michael once
the verified draft is Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Apply the approved global category to summary reads.
