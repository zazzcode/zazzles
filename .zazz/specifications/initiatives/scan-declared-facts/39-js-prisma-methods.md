# 39 — JavaScript Prisma method names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The JavaScript and TypeScript reader has two Prisma lists. One names
operations on a client. The other names operations on a model. The
record, path and storage readers share some spellings but make different
decisions. Preserve those differences.

Michael owns the project and this deliverable. This T1-7 slice follows
review of T1-6. It uses the shared tables on `stage` from
[contract 22](22-js-module-operations.md). It needs no unmerged code.
No separate feature or milestone applies. Keep case, syntax, arguments,
binding, evidence, model behavior and all report bytes unchanged. No
new methods or matches. Both tables stay unverified.

## Inventory at `6a8ba1cf4`

The JavaScript reader has 15 distinct keys in two lists.

| Original table in `sql_libraries.go` | Exact keys | Who reads it |
| --- | --- | --- |
| `prismaRawMethods` | `$queryRawUnsafe`, `$executeRawUnsafe` | `sqlLibraryCall` checks the method before verifying a client |
| `prismaFilterMethods` | `findUnique`, `findUniqueOrThrow`, `findFirst`, `findFirstOrThrow`, `findMany`, `count`, `update`, `updateMany`, `delete`, `deleteMany`, `upsert`, `aggregate`, `groupBy` | `prismaFilterCall` checks a model call. In `path_guards.go`, `lookupPreconditions` checks a final segment before reading arguments |

Search each name in the JavaScript reader and shared parsing with the
[scoped names test](../../../../scan/cli/reader_names_test.go), then
check partial strings, multiline lists and patterns separately.

| Additional declaration | What to do |
| --- | --- |
| `prisma_raw_storage.go` · `prismaRawStorage` | Preserve the dotted suffix test for both client methods and the separate binding check |
| `xss_storage.go` · `prismaModelCall` | Share the five read spellings starting with `find` and the three write spellings `update`, `updateMany`, `upsert`. Keep `create` and `createMany` outside the filter list |
| `xss_storage.go` · `recordStorageWrite` | Share the same three write method spellings. Keep the field key `update` and the separate non-Prisma method comparison local |
| `query_shape.go` · `collectionWrite` | Keep the dotted collection suffixes `.update`, `.updateMany` and `.deleteMany` separate |
| `parse/stored_census.go` · `prismaRead`, `prismaWrite` | Keep both patterns for the shared parser decision in T1-11. The read pattern covers a prefix and `aggregate`, `count`, `groupBy`. The write pattern includes `update`, `updateMany` and `upsert` |

The whole-word inventory finds the two declarations above and 54 other
declaration and word pairs. Eleven of the 54 are in the two storage
switches. One of these pairs also has other meanings. The
[fixture](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
identifies all 44 retained pairs individually by file, declaration, word
and meaning. They consist of 20 uses of `delete`, 18 of `update`, four
of `count`, one of `aggregate` and one of `updateMany`. These include
JavaScript syntax, object fields, HTTP verbs, messages and operations of
other libraries. Leave the names collector unchanged.

### Word comparison

The JavaScript inventory drops from 3,012 distinct words at 18,693
places to 3,003 at 18,664. The nine words removed are
`$executeRawUnsafe`, `$queryRawUnsafe`, `findFirst`, `findFirstOrThrow`,
`findMany`, `findUnique`, `findUniqueOrThrow`, `groupBy` and `upsert`.
There are no additions. Five keys remain for the other meanings above.
The sixth retained key, `deleteMany`, occurs only in the separate
collection suffix. The word count omits the leading dot, but the
whole-word check requires a separate word. All other inventories,
including the shared patterns, stay unchanged.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts.go`, use private tags
   for the existing SQL and NoSQL families. In
   `scan/internal/analysispacks/declared_facts_javascript.go`, declare
   `JSPrismaRawMethods` with row type `JSPrismaRawMethod` for the SQL
   client methods and `JSPrismaFilterMethods` with row type
   `JSPrismaFilterMethod` for the NoSQL filter contract. Both are
   membership tables. The presence flag from `Get` supplies the same
   answer as the original boolean map.
2. Keep both filter reads on one small membership function. Keep client
   and model checks at their original sites. Share ten constants with
   the storage comparisons so those switches keep their existing sets.
   A name alone gives no binding. Do not change the shared parser.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_prisma_test.go` in the reader first. Run the focused
   tests twice on the original reader and twice unchanged after the
   move. Pin both lists with independent examples, including case,
   argument shape, wrong receiver and missing names. Distinguish the
   path check from the model check and check the separate storage
   subsets. Compare the literal substitutions against the original.
2. Extend `TestDeclaredFactsCount` in
   `scan/internal/analysispacks/declared_facts_test.go` for 13 filter
   and two client rows. Keep prior counts, family and adapter checks.
   Add `TestJSPrismaLookupAllocatesNothing` in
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
