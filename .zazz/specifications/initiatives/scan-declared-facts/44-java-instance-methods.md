# 44 — Java instance method names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

Three Java methods have a name in the call reader, a receiver class
or interface known to the catalog and a spelling used in reports.
A change in any one of these places could silently disagree with
the others. Keep the three names with their receiver and operation
strings. Preserve separate categories and existing call sites.

Michael owns this T1-8 deliverable. It uses [typed tables](20-python-command-calls.md)
and the [scoped check](22-js-module-operations.md) on `stage`.
It requires no unmerged code, separate feature or milestone.
Preserve all matching rules, case, imports, binding, operands, fallback
order, messages, evidence, model behavior and output bytes. Keep rows
unverified. No new capability, shared parser change or change to the
independent receipt checks. Static calls are outside this slice.

## Inventory at `6a8ba1cf4`

Search the production files in `scan/internal/langjava` and
`scan/internal/parse` for each spelling. All three methods occur in
`method.unboundOperations` in [invocation.go](https://github.com/zazzcode/zazzles/blob/6a8ba1cf4/scan/internal/langjava/invocation.go).
The other uses are below. No matching string was found in the shared
helpers. Comments and independent test strings remain intact.

| Method | Other method uses | Receiver and operation in the Java reader |
| --- | --- | --- |
| `headForHeaders` | `outbound.go`, comparison and diagnostic in `recordOutbound` | `org.springframework.web.client.RestOperations` and `RestOperations.headForHeaders` in the same function |
| `fromXML` | `invocation.go`, `recordOperation` | `deserialization.go`, `recordDeserialization` uses `com.thoughtworks.xstream.XStream` and `XStream.fromXML`. `addDeserialization` repeats the operation |
| `sendRedirect` | `invocation.go`, `recordOperation` and two comparisons in `redirect.go`, `recordRedirect` | `redirect.go`, `servletResponse` holds `jakarta.servlet.http.HttpServletResponse`. `addRedirect` uses `HttpServletResponse.sendRedirect` |

The simple class name `HttpServletResponse` appears in `recordRedirect`
and in `servletHandler` in `servlet.go`. Keep it distinct from the
qualified name. The partial string `Redirect` in `recordRedirect`
is a suffix check. Keep that comparison and its position. The existing
`servletResponse` constant also serves `helper.go`, `http.go` and
`invocation.go`. Preserve those references and the constant value.

### Word comparison

Java goes from 463 distinct words at 1,741 places to 453 at 1,725.
All ten removals appear above. Three method names leave seven
declaration and word pairs, including the word in the diagnostic
and two comparisons in `recordRedirect`. The three qualified receiver
names, the simple servlet response name and the three operations
leave their original declarations. The scoped test counts each
declaration and word pair once. No added words, fixture edits or
changes in other readers or shared parsing.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts_java.go` add
   `JavaOutboundMethods`, `JavaDeserializationMethods` and
   `JavaRedirectMethods`. Each has its own row type, one fixed key
   and the original family. Use the existing redirect tag. Name
   the existing outbound and deserialization families in
   `declared_facts.go`. The outbound family still records observations
   only. A table entry changes no selection policy.
2. Use constants for the keys, including the spelling in the diagnostic.
   Use the existing `springClient` constant in the outbound row. Share
   the other two catalog receiver names and the decoder operation
   between the catalog and the tables. Read each fixed row once at
   package initialization. The two switches and the individual
   method comparisons stay in the reader. No per-call map lookup.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

### Why the shared catalog distinguishes these Java contracts

The Java branches of [`RedirectContract`](../../../../scan/internal/analysispacks/code_redirect.go)
and [`DeserializationContract`](../../../../scan/internal/analysispacks/deserialization.go)
supply the receiver names for the two existing IDs. A destination or
data value by itself cannot tell the catalog which library a contract
describes. The Java decoder record carries one whole input and leaves
version and configuration unresolved. Other readers can supply different
shapes. The operation comparison in `validJavaDeserialization` belongs
to the same decision. [`Select`](../../../../scan/internal/analysispacks/select.go)
checks the supplied record independently of the reader that constructed
it. Sharing the spelling preserves the existing agreement check and
all of its failure paths.

The existing `springClient` case of [`OutboundContract`](../../../../scan/internal/analysispacks/outbound.go)
shares its receiver name with the Java row. The outbound consumer
continues to recognize the same observation. Nothing changes in
selection, assessment or language support. With equivalent valid
evidence, reference data, policy and model answers, shared decisions,
confidence, limits, reasons, ordering and recommendations stay the
same under [principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language).

## Acceptance and execution

1. Run the original Java outbound, redirect, deserialization and
   servlet entry tests and the four corresponding catalog selection
   tests before moving the names. Repeat them unchanged. Compare
   all original strings, including the diagnostic, and account for
   the full reader word delta. Preserve the scoped check.
2. Add the three counts to `TestDeclaredFactsCount` in
   `scan/internal/analysispacks/declared_facts_test.go`. In
   `declared_facts_java_test.go` pin the rows independently and check
   missing keys, case and zero lookup allocations on hits and misses.
3. Measure the existing Java reader benchmarks against the base.
   The [approved Track 1 evidence](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   includes 52 projects without Java. Use those and 80 servlet controls
   for warmed paired timings and identical report bytes. They cannot
   replace the original tests for the affected Java methods. Keep
   architecture goldens intact. Use no external projects.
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
