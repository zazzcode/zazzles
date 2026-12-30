# 43 — Java receiver names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The Java reader stores two receiver names beside the operation names it
reports. The catalog repeats those strings. Its spelling can drift from
the reader's, as can the two switches that name each method. Give all
three uses one source without adding a lookup to either switch.

Michael owns this T1-8 deliverable. It uses [typed tables](20-python-command-calls.md)
and the [scoped names check](22-js-module-operations.md) on `stage`.
No unmerged code, separate feature or milestone is required. Keep every
row unverified. Preserve case, selection, binding, operand checks,
fallbacks, evidence, report bytes and model behavior. No new matches,
methods, receivers or categories. Other families and shared parsing
remain outside this slice.

## Inventory at `6a8ba1cf4`

Search the production strings in `scan/internal/langjava` and
`scan/internal/parse` for both method names. Each appears once in
`invocation.recordOperation` and once in `method.unboundOperations`
in [invocation.go](https://github.com/zazzcode/zazzles/blob/6a8ba1cf4/scan/internal/langjava/invocation.go).
The shared parser's `js-eval-v1` is a JavaScript contract identifier.
Calls to the Go method `flow.eval` are identifiers in the implementation.

| Method | Receiver | Operation | Original Java declaration |
| --- | --- | --- | --- |
| `eval` | `javax.script.ScriptEngine` | `ScriptEngine.eval` | `code.go`, `scriptBinding` |
| `compileInline` | `com.github.jknack.handlebars.Handlebars` | `Handlebars.compileInline` | `template.go`, `templateBinding` |

The four qualified strings occur once each in these reader declarations.
The same four strings occur as values in the [catalog](https://github.com/zazzcode/zazzles/blob/6a8ba1cf4/scan/internal/analysispacks/code_redirect.go).
Keep its explanatory text and references intact. The method names
alone are the table keys. Keep the scoped check, with no fixture edits.

### Word comparison

The Java reader moves from 463 words at 1,741 places to 454 at 1,730.
The two keys each leave both switches. The four qualified strings in the
inventory leave their initializers. The same initializers supply the
three remaining removals, the kind `code_execution_candidate` and the
contexts `server` and `template_engine`. No word was added. Other
readers and the shared parser are unchanged.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts_java.go` use the
   existing `TagCode` and a two-row `JavaCodeMethods` table. Move the
   five strings of each `codeBinding` together into a `JavaCodeMethod`.
   Share two method constants with the reader and four private constants
   with `code_redirect.go`. Keep the existing contract identifiers.
2. In `scan/internal/langjava/code.go` and `template.go` read each row
   once at package initialization. Use the row type directly. Both
   switches in `invocation.go` still compare constants in the same
   order. Leave the reader in charge of resolving the receiver and
   checking arguments. Keep unknown names on their existing paths.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

### Why the shared catalog checks these two contracts

The branches for `JavaScriptEngineContract` and `JavaTemplateContract`
in [`CodeContract` and `validJavaCode`](../../../../scan/internal/analysispacks/code_redirect.go)
share a reason under [design principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language).
The Java reader describes one whole string. The two contracts distinguish
the receiver, operation, record kind and execution context. The common
code record can express other shapes, so its type alone cannot establish
that the supplied fields agree with either contract.

[`Select`](../../../../scan/internal/analysispacks/select.go) checks records
after the reader has produced them. It must reject a mismatch between
the source language, contract and fields even if the original reader
would never construct that combination. The catalog supplies the library
name for each ID. The validator checks the corresponding operation
alongside the other fields. Both sites still use the original values.
The language check protects that data boundary. Given equivalent valid
evidence, reference data, policy and model answers, the shared decision,
confidence, limits, reasons, ordering and recommendations stay the same.

## Acceptance and execution

1. Before the move run the existing `TestJavaCode*` and
   `TestJavaTemplate*` tests in the reader and both catalog selection
   tests. Repeat on the new code without changing any of them. Compare
   all five fields of each row against the original declarations.
   Check the switches, catalog and full reader word list against base.
2. In `scan/internal/analysispacks/declared_facts_test.go` add the new
   count to `TestDeclaredFactsCount`. In `declared_facts_java_test.go`
   check both keys, all fields, case and missing names. Require zero
   allocations for hits and misses.
3. Compare the existing Java repeated-call benchmarks on alternate
   builds. The [approved Track 1 evidence](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   includes 52 projects without Java. Use those projects and 80 Java
   servlet controls for byte comparisons and warmed paired timing.
   Neither substitutes for the focused Java tests. Keep architecture
   goldens intact. Use no external projects.
4. Check formatting, both builds, vet, documentation, size, full
   ordinary tests, affected packages under race, CLI names and
   architecture under race and the separate non-race proof tests.
   Investigate differences and repeatable slowdowns before delivery.
   Stop for scope changes. No open questions at start.

## Delivery

Use the assigned checkout only. Read and append to the local initiative
log. Record commands, evidence, timing and reviews. Publish only this
feature branch as a draft to `stage`. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Ready requires all four checks above, independent serial reviews, resolved
findings, green CI on the submitted head and a clean comparison. Michael
retains approval and merge.
