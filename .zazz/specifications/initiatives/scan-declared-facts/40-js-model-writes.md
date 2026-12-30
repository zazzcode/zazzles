# 40 — JavaScript model write names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The JavaScript and TypeScript reader uses three maps to give a write
its operation label. A method that applies to a model may have no
entry for an instance or collection. The document reader has a fourth
list of methods for which the second argument may be an array. These
memberships must stay independent.

Michael owns the project and this deliverable. This T1-7 slice follows
the review of T1-6. It uses the shared tables from [contract 22](22-js-module-operations.md)
on `stage` and needs no unmerged code. No separate feature or milestone
applies. Keep spelling, case, order, arguments, model binding, labels,
evidence, report bytes and model behavior unchanged. No new method or
match. All rows remain unverified.

## Inventory at `6a8ba1cf4`

Three declarations in `scan/internal/langjs/authorization.go` have
nine entries. A dash is an absent method in that particular map.

| Method | `sequelizeStaticWrites` | `instanceWrites` | `collectionWrites` |
| --- | --- | --- | --- |
| `update` | update | update | update |
| `destroy` | delete | delete | — |
| `increment` | update | — | — |
| `decrement` | update | — | — |
| `save` | — | update | — |
| `remove` | — | — | delete |

The fourth list, `updateMethods` in `document_operand_facts.go`, contains
`updateOne`, `updateMany`, `findOneAndUpdate` and `update`. Its only
caller is `expressionPositions`. A different check for `aggregate` at
the first argument stays local.

Search for each of the nine distinct names with the [scoped names test](../../../../scan/cli/reader_names_test.go)
in the JavaScript reader and shared parsing. Check partial strings,
multiline lists and patterns separately. The following readers keep
their decisions. Only the spellings or membership reads change.

| File | Declaration and use |
| --- | --- |
| `authorization.go` | `authzSelectorOf` reads all three maps in collection, model and instance order. It compares `increment`, `decrement`, `update` and `save`. `writtenValues` compares the first two. `instanceWritten` asks the instance list |
| `express_generated_dispatch.go` | `generatedStorageCall` asks the model list before its three separate finder comparisons |
| `automatic_queries.go` | `collectionBinding` compares `update` and `remove` |
| `document_operand_types.go` | `documentOperandTypes` compares `remove` and `update` and separately describes an update in prose |
| `flow_calls.go`, `mass_assignment.go` | `evalCall` and `massCall` compare `update` and `updateOne` |
| `query_shape.go` | `collectionWrite` compares the dotted suffixes for `update`, `updateOne`, `updateMany` and `remove` in a list of 13 |
| `xss_storage.go` | `modelCallValue` and `recordStorageWrite` compare `save`, `update` and `updateOne`. The Prisma methods and the upsert field remain separate |

The inventory contains 47 distinct declaration and word pairs including
the original 13 entries. The [fixture](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
identifies the remaining places with other meanings by package, file,
declaration, word and reason. These include operation and route labels,
text, hash methods, loop fields and separate Prisma calls. Check every
explanation against all matching source literals after the move. Keep
the collector and the shared parser unchanged.

### Word comparison

The JavaScript list falls from 3,012 words at 18,693 places to 3,006 at
18,653. It loses only `decrement`, `destroy`, `findOneAndUpdate`, `remove`,
`save` and `updateOne`. There are no additions or changes to other readers.
Of the three remaining words, `increment` still names a loop field and
`updateMany` occurs in Prisma. The remaining `update` uses are labels,
prose, hash and Prisma calls and the Prisma field above. All 17 new
exceptions describe those three words. The four dotted replacements
preserve all 13 suffixes in order. No shared pattern needs changing.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts.go`, use private tags
   for the existing authorization and NoSQL families. In
   `scan/internal/analysispacks/declared_facts_javascript.go` declare
   six `JSModelWrite` rows in `JSModelWrites`. Each of `Static`,
   `Instance` and `Collection` holds the original operation or the
   empty string for a missing entry. A missing key returns the zero row.
2. Read that row once in `authzSelectorOf`. Test only the applicable
   field in each branch and in the two other callers. The reader keeps
   the existing precedence, receiver checks and treatment of arguments.
   Declare four `JSDocumentUpdate` rows in `JSDocumentUpdates`. Use the
   membership flag at the original check. Use constants at the other
   method comparisons. Keep operation labels independent of method names.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_writes_test.go` in the JavaScript reader first. Run
   focused tests twice on the original reader and twice unchanged after
   the move. Use separate processes because the stored document counts
   number successive observations of a test name within one process. Check all three receiver lists, returned labels, generated
   calls, instance writes, document method membership and argument
   positions. Include misses and case controls. Compare the other
   literal substitutions with their originals.
2. Extend `TestDeclaredFactsCount` in
   `scan/internal/analysispacks/declared_facts_test.go` for six model
   and four document rows. Keep all earlier assertions. Add
   `TestJSWriteLookupAllocatesNothing` in
   `scan/internal/analysispacks/declared_facts_javascript_test.go` for
   hits and misses. Verify the scoped names and complete word difference.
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
