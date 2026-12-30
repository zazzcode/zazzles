# 37 — JavaScript model finder names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

The JavaScript reader has four overlapping lists of model methods. A
Sequelize read and a Mongoose read have different argument rules. A
method used for a lookup can also occur in a suffix test or middleware
list that has no proof of a receiver. Each of those lists must keep
its own membership.

Michael owns the project and this deliverable. This is the first T1-7
slice after the review of T1-6. It uses the shared tables already on
`stage` from [contract 22](22-js-module-operations.md). It needs no
unmerged code. No separate feature or milestone applies.

Keep binding, case, argument handling, return values, evidence and
report bytes unchanged. The rows remain unverified. A method name
supplies no identity for its receiver. Store packages, Prisma method
tables, writes, model changes and new matches are outside this slice.

## Inventory at `6a8ba1cf4`

The four declarations in `scan/internal/langjs` contain 14 entries.

| File and declaration | Original spellings | Use |
| --- | --- | --- |
| `authorization_reads.go` · `sequelizeReads` | `findOne`, `findByPk`, `findAll` | `authzReadOf` handles the primary key before the where object |
| `authorization_reads.go` · `mongooseReads` | `findById`, `findOne` | `authzReadOf` handles the primary key before the first argument object |
| `enumeration.go` · `enumerationFinders` | `findOne`, `findAll`, `findByPk`, `find` | `enumerationLookupOf` still checks arguments and the bound model |
| `query_shape.go` · `sequelizeFinders` | `.findAll`, `.findOne`, `.findAndCountAll`, `.count`, `.findOrCreate` | `sequelizeFinderName` requires the dot, without requiring a particular prefix |

Check every spelling across the reader and shared parsing with the
[scoped names test](../../../../scan/cli/reader_names_test.go) and
a separate search for substrings, multiline lists and patterns. These
are the other places that match database method names by spelling.
The primary key comparison moves into the row. Use shared constants
at all other sites and leave each independent decision in place.

| Reader file | Declaration | Members |
| --- | --- | --- |
| `authorization_reads.go` | `authzReadOf` | `findByPk`, `findById` |
| `authorization.go` | `authzSelectorOf` | `findByPk`, `findOne` |
| `authorization_participation.go` | `participationList` | `findOne` |
| `automatic_queries.go` | `collectionBinding` | `find`, `findOne` |
| `document_operand_types.go` | `documentOperandTypes` | `find`, `findOne` |
| `express_generated_dispatch.go` | `generatedStorageCall` | `findByPk`, `findOne`, `findAll` |
| `flow_calls.go` | `evalCall` | `find`, `findOne`, `findById` |
| `mass_assignment.go` | `instanceModel` | `findByPk`, `findOne`, `findById` |
| `mongoose_path_id.go` | `mongoosePathIDFacts` | `findById` |
| `path_chain.go` | `sensitiveMiddlewareCallees` | All five bare names |
| `query_shape.go` | `collectionWrite` | `.find`, `.findOne`, `.findById` |
| `response_disclosure_models.go` | `disclosureFinder` | `findByPk` |
| `xss_storage.go` | `modelCallValue` | All five bare names |

### Word comparison

The JavaScript inventory drops from 3,012 distinct words to 3,006 and
from 18,693 places to 18,639. Six words leave and none are added.
The five member keys are `find`, `findAll`, `findById`, `findByPk` and
`findOne`. Of these, only `find` remains. It names an array
operation in `function_uses.go`, `react_flow.go` and `route_values.go`,
and a client-side selector in `xss_client_calls.go`. Record these four
places in `scan/cli/testdata/reader-names-other-meanings.txt` without
changing the collector.

The dotted suffixes have their own row keys. The word count omits
their leading dot. The six removed words are `findAll`, `findAndCountAll`,
`findById`, `findByPk`, `findOne` and `findOrCreate`. The word `count` remains
in `prismaFilterMethods`, the independent call table on this base and messages in
`document_operand_provenance.go`, `function_root_closures.go` and
`helper_flow.go`. Check the actual difference before delivery.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts_javascript.go`, declare
   three tables using the existing authorization, account and SQL
   families. Use the existing account family name and add private tags
   in `declared_facts.go` for the two other families.
2. `JSModelReads.Get` returns a `JSModelRead` with separate `Sequelize`
   and `Mongoose` membership flags. Its `PrimaryKey` flag records which
   two methods take the key directly. Match once after confirming the
   model is owned. Check membership against its binding before using
   the key or object form. `JSAccountFinders.Get`
   returns a `JSAccountFinder` and a presence flag. Use only the flag at
   the original membership check. The language reader still resolves
   models and reads arguments.
3. Register five `JSSequelizeFinderSuffix` rows. Read
   `JSSequelizeFinderSuffixes.Names()` once at startup. Group the
   original suffixes by final byte, preserving the leading dot in each
   key. At a call, check only the group for the final byte. A bare
   method misses. Test empty, repeated and trailing dots.
4. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_finders_test.go` in the JavaScript reader first. Run
   `TestDeclaredFinder.*` and existing model, account and suffix checks twice
   on the original reader and repeat unchanged after the move. Check
   positives and misses for each list, spelling, qualification, binding,
   primary keys, argument form and the independent middleware subset.
2. In `scan/internal/analysispacks/declared_facts_test.go` extend
   `TestDeclaredFactsCount` for four model rows, four account rows and
   five SQL suffixes. Keep every earlier count and adapter check. Add
   `TestJSFinderLookupAllocatesNothing` in
   `scan/internal/analysispacks/declared_facts_javascript_test.go`
   for hits and misses. Keep the scope of `TestReaderNames` and compare
   the before and after lists.
3. Apply the [Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Check equal mode and identical bytes from `TestCompareApplications`
   on every PHP, JavaScript and Python fixture project in this checkout.
   Keep the architecture golden unchanged. Alternate warmed builds and
   measure the changed lookup directly. This covers no external projects.
4. Verify formatting, both builds, vet, documentation, size, full ordinary
   tests, affected packages under race, CLI names and architecture under
   race and the separate non-race proof tests. Investigate differences
   and repeatable slowdowns before delivery. Stop for scope changes.
   No open questions at start.

## Delivery

Use the assigned checkout only. Read and append to the local initiative
log. Record commands, evidence, timing and reviews. Publish only this
feature branch as a draft to `stage`. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Ready requires all four checks above, independent serial reviews, resolved
findings, green CI on the submitted head and a clean comparison. Michael
retains approval and merge.

## Implementation and review change log

- 2026-12-29 · A trial using the last dot followed by a map lookup
  took 9.3–9.8 ns in a mixed workload against 4.9–5.0 ns originally.
  Use the grouped index above, which needs no search for a separator
  and no separate list of spellings. Record the primary key distinction
  as row data so the two membership flags also govern that case.
  Acceptance criteria are unchanged.
