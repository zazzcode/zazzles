# 38 — JavaScript database package names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The JavaScript and TypeScript reader keeps a table of database packages.
It uses the same name to check source text and exact import paths. The
table also links a package to a record kind and a contract. Preserve those
two values together so changing where the reader looks up a name cannot
separate them.

Michael owns the project and this deliverable. This T1-7 slice uses the
tables on `stage` from [contract 22](22-js-module-operations.md) after
the review of T1-6. It needs no unmerged code. There is no separate
feature or milestone. Keep spelling, case, scope, syntax, bindings,
search limits, evidence and report bytes unchanged. No new packages,
methods, models or matches. The row stays unverified.

## Inventory at `6a8ba1cf4`

The only key in `storePackages` is `mongodb`. Its two values are
`nosql_query_candidate` and `analysispacks.MongoDBDocumentContract`
(`mongodb-document-query-v1`). The constant stays where it is. The
[scoped names test](../../../../scan/cli/reader_names_test.go) and
a separate literal and pattern search cover the JavaScript reader and
shared parsing. The only exact lower-case package spelling is in the
table. The mixed-case product name `MongoDB` remains in prose in
`document_operand_facts.go` and in comments in that file and
`document_operand_shapes.go`. The other occurrences of the record kind
are separate from the package name. A contract identifier is a separate value.

| Reader file | Original declaration or read | What must stay true |
| --- | --- | --- |
| `package_origin.go` | `storePackage`, `storePackages` | One row with the kind and contract above |
| `package_origin.go` | `namesStorePackage` | Search for the quoted name anywhere with single quotes, double quotes or backticks. A hit alone cannot prove an import |
| `package_origin.go` | `originTrace.module` | Check the exact package before the existing repository import path |
| `package_origin_flow.go` | `storeKinds` | Build the same kind set once during initialization |
| `package_origin_records.go` | `moduleSet.storeBinding` | Check the kind and return the contract from the same package, preserving the empty package result |
| `package_origin_records.go` | `flow.recordStore` | Keep the empty package check and read only the kind |

Six uses follow the declaration. Two are in `storeBinding`. The JavaScript
inventory goes from 3,012 distinct words at 18,693 places to 3,011 at
18,691. The exact package key `mongodb` is the only word removed.
No words enter. The second place removed from the reader is the row's
kind. That word remains elsewhere, including in `query_shape.go`.
All other inventories stay the same.

## Implementation decisions

1. Add a private tag for the existing `nosql` family in
   `scan/internal/analysispacks/declared_facts.go`. Declare
   `JSStorePackages` with row type `JSStorePackage` and string fields
   `Kind` and `Contract` in `declared_facts_javascript.go` beside it.
2. Use `JSStorePackages.Names()` once at startup. Keep the quoted source
   check separate from exact package membership. Read one row with
   `Get` where the reader previously indexed the map. Keep absent keys
   and empty names distinct from a listed package.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_store_test.go` to the JavaScript reader first. Check
   all quote forms, case, prefixes, subpaths, missing names, unrelated
   text and the initialized kind set. Run these checks and the existing
   JavaScript and TypeScript package tests twice on the original reader
   and twice unchanged after the move. Retain existing positive and
   negative import, binding, cost and record checks.
2. In `scan/internal/analysispacks/declared_facts_test.go` extend
   `TestDeclaredFactsCount` by one count of one row. Retain all prior
   assertions. Add `TestJSStoreLookupAllocatesNothing` in
   `scan/internal/analysispacks/declared_facts_javascript_test.go` to
   check exact values and misses. Verify the scoped names difference.
3. Apply the [Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and identical bytes from `TestCompareApplications`
   on every PHP, JavaScript and Python fixture project in the checkout.
   Keep the architecture golden unchanged. Alternate warmed builds and
   measure the quoted name check separately. No external projects.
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
