# 41 — JavaScript SQL method names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The JavaScript and TypeScript reader lists seven methods in one map.
Several readers repeat a subset of those spellings. Repeating a name
makes it easy to miss a comparison during maintenance. Requiring one
list of methods in every reader would change their meaning.

Michael owns the project and this deliverable. This T1-7 slice follows
the T1-6 review. It uses [contract 22](22-js-module-operations.md) on
`stage` and needs no unmerged code. No separate feature or milestone
applies. Preserve spelling, order, case, receiver checks, argument
handling, evidence, report bytes and model behavior. No new method,
rule or match. Keep all rows unverified.

## Inventory at `6a8ba1cf4`

In `scan/internal/langjs/account.go`, the only reader of
`sqlSinkMethods` is `sqlStatement`. It compares the final member name.
All seven values are true. In order, the keys are `query`, `run`, `all`,
`get`, `exec`, `execute` and `raw`. Keep the surrounding call and argument
checks and the other declarations in the file unchanged.

Search the JavaScript reader and shared parser with the
[scoped names test](../../../../scan/cli/reader_names_test.go).
Inspect suffixes, partial strings, multiline lists and patterns
separately. These are the individual method comparisons to keep.

| File in the same reader | Declaration and use |
| --- | --- |
| `js_summary_witness.go`, `path_chain.go` | `jsWitnessCompiler.sqlCall` and `sensitiveMiddlewareCallees` each use only `query` from this group |
| `pglite.go`, `pglite_storage.go` | `moduleSet.pgliteCall` and `flow.pgliteModelCall` compare `query` and `exec`. The latter has a second comparison with `query` |
| `sql_libraries.go` | `moduleSet.sqlLibraryCall` compares `exec`. `moduleSet.sqlStatementFact` checks `query` for PGlite |
| `xss_sql_storage.go` | `sqlJSCall` compares `run` and `exec`. `flow.sqlWrite` compares `run`. `flow.sqlRead` checks the suffix `sequelize.query` |
| `helper_resolution.go`, `query_shape.go` | `moduleSet.inputHelperGaps` compares the suffix `.query` twice. `queryKind` compares it once |

There are 98 exact declaration and word pairs. Move seven map entries
and 11 other pairs. The four suffix comparisons above are separate.
Keep the leading dots and the literal `sequelize` prefix. Names for
the query part of a request, including the request pattern, stay local.
Keep the shared parser and the collector unchanged.

In the [fixture](../../../../scan/cli/testdata/reader-names-other-meanings.txt),
remove the five entries for `exec` at `sqlSinkMethods`, `pgliteCall`,
`pgliteModelCall`, `sqlLibraryCall` and `sqlJSCall`. Keep the other four
`exec` entries. Account for 76 other uses, keyed by package, file,
declaration and word. These include HTTP methods, getters, configuration
reads, request fields, status labels and prose. Check every explanation
against all matching literals in its declaration.

### Word comparison

JavaScript falls from 3,012 words at 18,693 places to 3,010 at 18,675.
Only `execute` and `sequelize.query` disappear from the list. The latter
is now formed from the same prefix and the shared method constant.
There are no new words or changes in the other packages.

The remaining declaration and word pairs break down as follows.
The [fixture](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
gives the individual reasons.

| Word | Pairs | Why it remains |
| --- | ---: | --- |
| `query` | 22 | Request data, GraphQL and prose |
| `get` | 20 | HTTP, configuration and other APIs, getter tokens and prose |
| `raw` | 16 | Protection labels and prose |
| `all` | 12 | Routing and prose |
| `run` | 6 | A sandbox method and prose |
| `exec` | 4 | Regular expressions, a Mongoose method and prose |

## Implementation decisions

1. Use a private `tagSQL` for the existing SQL family in
   `scan/internal/analysispacks/declared_facts.go`. In the same package,
   declare seven `JSSQLMethod` rows in `JSSQLMethods` in
   `declared_facts_javascript.go`. The table holds membership only.
   Use `JSSQLQuery`, `JSSQLRun` and `JSSQLExec` for the shared spellings.
2. Read the membership flag where the original map was consulted,
   after the same short-circuit checks. Keep individual readers on
   their existing comparisons, using only constants. A familiar
   method name never establishes the receiver.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. First add `declared_sql_methods_test.go` to the JavaScript reader.
   Test all seven exact keys and misses through the original reader,
   including case, receiver and argument controls. Run focused tests
   twice on the original reader and twice unchanged on the new one.
   Check every other substitution against the original.
2. Extend `TestDeclaredFactsCount` in
   `scan/internal/analysispacks/declared_facts_test.go` for the seven
   rows and add `TestJSSQLLookupAllocatesNothing` in
   `scan/internal/analysispacks/declared_facts_javascript_test.go` for
   hits and misses. Preserve earlier assertions. Verify scoped names,
   all five removals, all 76 additions and the complete word difference.
3. Apply the [Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and identical bytes from `TestCompareApplications`
   on every PHP, JavaScript and Python fixture project in this checkout.
   Keep the architecture golden unchanged. Alternate warmed builds,
   time the reader calls and check allocations separately. No external
   projects.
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
