# 42 — Java servlet request methods

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

A servlet method's return type alone cannot say whether it reads input.
Of 52 object results in the Java reader, 37 count as reads. Keep that
distinction in a single table. The reader still establishes that the
receiver is a request before consulting the table.

Michael owns the project and this deliverable. This T1-8 slice uses the
[shared tables](20-python-command-calls.md) and [names check](22-js-module-operations.md)
on `stage` and needs no unmerged code. No separate feature or milestone
applies. Preserve all names, case, binding, return kinds, read flags,
missing-name behavior, evidence, report bytes and model behavior. No new
method, receiver or match. Keep every row unverified. Leave other receiver
bindings and shared parsing alone.

## Inventory at `6a8ba1cf4`

[The original reader](https://github.com/zazzcode/zazzles/blob/6a8ba1cf4/scan/internal/langjava/servlet.go)
lists 74 names in `requestMethods`. Each entry states a return kind and
a separate read flag. Preserve the comments explaining individual rows.

| Existing kind | Read | Rows | Effect in `flow.call` |
| --- | --- | ---: | --- |
| `objectResult` | true | 37 | Call `requestRead` |
| `objectResult` | false | 15 | Continue through the usual call handling |
| `primitiveResult` | false | 17 | Return the empty value |
| `noResult` | false | 5 | Return the empty value |

A miss gives the zero row, an object result with the read flag off.
Preserve both `isRequestedSessionIdFromURL` and
`isRequestedSessionIdFromUrl`. The only production lookup is in
`scan/internal/langjava/flow_calls.go`. The existing
`TestJavaRequestReadTable` in `servlet_test.go` checks both directions
of membership and the result of each call. Its four independent lists
and six controls stay in the test.

The [scoped names test](../../../../scan/cli/reader_names_test.go) finds
one declaration and word pair per key in the Java reader and shared
parser together. A separate search for partial strings, multiline lists
and patterns finds no other use of the 74 names in those production
files. No fixture exceptions or collector changes are needed.

### Word comparison

The Java word list falls from 463 distinct words at 1,741 places to 389
at 1,667. The removed words are exactly the names in the four lists
`requestReadNames`, `requestObjectNames`, `requestPrimitiveNames` and
`requestVoidNames` in [the independent test](../../../../scan/internal/langjava/servlet_test.go).
There are no additions. Other readers and the shared parser are unchanged.

## Implementation decisions

1. Use the [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
   The proposed meaning for Michael's review is **An input table describes
   how a framework exposes request data to an application.** This spans
   families. Define the private `tagInput` in
   `scan/internal/analysispacks/declared_facts.go`. Document the exception
   on `Tag`. Reject a collision with a family of the same name.
2. Add `declared_facts_java.go` in the same package. Declare
   `JavaRequestMethods` with `JavaRequestMethod` rows. Use a
   `JavaRequestReturn` for `Returns` and a boolean for `Read`.
   Keep `JavaRequestObject` at zero and distinguish
   `JavaRequestPrimitive` from `JavaRequestVoid`.
3. Remove the original map and local row and return types from
   `scan/internal/langjava/servlet.go`. Read the row once at the same
   point in `flow.call`. Preserve the order of cases, including the
   comparison with the object kind formerly in `holdsNothing`.
4. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_servlet_test.go` in the Java reader before moving
   production code. Exercise case, missing names and receiver identity.
   Run that check and the existing servlet and registration tests twice
   on each version. Adapt only table access and type names in the original
   table test. Check both versions against the same expectations and
   compare every field of all 74 rows. In the same servlet test file
   add `BenchmarkJavaRequestMethod` with four hits and four misses.
2. In `scan/internal/analysispacks/declared_facts_test.go` extend
   `TestDeclaredFactsCount` for the 74 rows and the explicit category
   exception. Keep checks for all previous tables. In
   `declared_facts_java_test.go` add `TestJavaRequestLookupAllocatesNothing`
   for a hit and a miss. Verify the scoped names and complete word delta.
3. Compare Java reports from the existing table test cases as well
   as the [approved Track 1 evidence](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   The 52 PHP, JavaScript and Python projects alone cannot exercise this
   reader. Require equal mode and identical bytes. Keep the architecture
   golden unchanged. Alternate warmed builds, measure Java separately
   and compare hits and misses with the original map. No external projects.
4. Verify formatting, both builds, vet, documentation, size, full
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
