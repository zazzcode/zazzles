# 58 — JavaScript and TypeScript receiver reads

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-30

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Preserve which calls count as writes to a JavaScript or TypeScript
receiver. Michael approved `receiver_read` for methods the reader
treats as leaving the receiver unchanged when it counts writes. This
describes the reader. A method can read the receiver and also call a
supplied function. Those are independent decisions.

Michael owns the project and this T1-7 deliverable. Use a fresh branch
`scan-declared-facts-58-js-receiver-reads` on [#1033](https://github.com/zazzcode/zazzles/pull/1033).
Check integration with stage before each push. No issue or milestone.
Apply the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md), [Scan instructions](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and applicable [standards](../../../standards/index.yaml).

## Design

Move `readingMethods` from [route_values.go](../../../../scan/internal/langjs/route_values.go)
to the [JavaScript rows file](../../../../scan/internal/analysispacks/declared_facts_javascript.go)
as `JSReceiverRead`, a row with no extra fields. Register `receiver_read`
as a shared category. Keep every earlier role. Use a direct lookup
when performance is comparable. All 18 strings retain their exact case.

| Names | Question here | Independent callback decision |
| --- | --- | --- |
| `at`, `concat`, `entries`, `flat`, `includes`, `indexOf`, `join`, `keys`, `slice`, `values` | Yes | No |
| `every`, `filter`, `find`, `flatMap`, `forEach`, `map`, `reduce`, `some` | Yes | Yes |
| `sort`, `reduceRight` | No | Yes |
| `push`, a method with unknown spelling | No | No |

Keep all 26 callbacks in [function_uses.go](../../../../scan/internal/langjs/function_uses.go)
for the next layer. Reuse the eight common spellings through constants,
including the existing `JSFind`. Keep the independent model and account
roles. No union, subset inference or lookup of callback rows here.
Preserve the original free and member call paths and all binding checks.

The JavaScript reader owns syntax, name resolution, caching and the
`methods` flag. In `sourceModule.writesTo` retain both sources of
writes, the exported spelling, method marker, assignment count,
exclusion of one defining assignment and checks on containing and nested
targets. Populate all method writes even when the first caller passes
false. A read method cannot erase a separate assignment.
The only new input from the analysis packs package is membership by
the original property text. Expect 65 tables with 612 rows. Preserve
all 64 earlier tables with 594 rows and every saved format.

### Narrower uses and other meanings

At `716079500`, the 36 words of both sets have 238 whole places.
The first layer has 18 map keys, eight common spellings in the
callback map and 53 other uses of the same operation. Remove these
79 places. Before composing the partial spellings this predicts
2,938 JavaScript words at 18,387 places. Composing nine literals in
eight files with their nonempty fragments predicts 2,936 at 18,380.
Recount with the actual collector. Explain each difference, including
punctuation shared across expressions. Keep the parser count unchanged.
Remove three earlier exceptions for `find`. Retain
the client selector exception and justify 77 new places independently.
Adding a key to the callback map cannot change which receivers are
treated as written.

Count the following other forms separately. Compare the exact suffixes
in flow_calls.go and xss_storage.go, delimited names in
node_control_helpers.go, prototype text in pollution_membership.go and
slice strings in pollution_walk_forms.go and query_shape.go. Check
the join and membership patterns in next_catchall_join.go and
path_guards.go. Preserve both pattern text and capture groups. Keep the
qualified Object operations distinct from receiver reads. The Prisma
map annotations, YAML label, SQL syntax and messages have other meanings.

Before editing, verify the whole-word places, partial and qualified
spellings, case variants, suffixes, fields, patterns and repeated uses
against the actual parent. Include declarations outside function bodies
and check all readers and the shared parser. Compare every previous
registration by language, category, row and name.

When the same operation occurs in a narrower decision, use its spelling
constant. Preserve all argument, direction, receiver, context, order and
fallback rules. Treat both `find` occurrences in the React declaration
individually. Preserve the separate client selector meaning. Keep unrelated words
in messages, labels and different roles in their current places. Reconcile
[other meanings](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
one declaration at a time. Retain only justified exceptions. A reason
covers the whole declaration, so a second occurrence inside one needs
its own review even when the collector count is unchanged.

## Checks

1. Before production edits run independent parsed examples for all
   eighteen names, nonmembers, case and near misses. Check both orders
   of the methods flag on the same cache, two modules in isolation,
   one and two assignments to the defining name, member and index
   writes, parent and child targets, exports and unrelated names.
   Use `module.exports.rows = []` and `exports.rows.sort()`. With one
   defining assignment, require false then true for the two flags.
   Reverse the order on a fresh module. Check both counters separately.
   Two assignments mask a missing method marker. Verify that case too.
   Follow a list, object and scalar independently through changedLater.
   Avoid reusing the same memoized selection for a different question.
   For [loop seeds](../../../../scan/internal/langjs/route_rows.go), keep
   the loop name and picked handler distinct. Require the handler with
   no writes. Omit it when either name alone gets a sort call. Repeat
   each side with map and require the original handler.
2. Show independent receiver and callback results for every group.
   Check all 36 names on unresolved member calls. Test bare forms
   only when the parser permits an identifier. Treat catch and finally
   as syntax on their own. Compare a locally bound name and an ordinary
   method with a resolved project method. Include a method that
   receives no callback argument. Observe the original result of
   narrower rules even with the same receiver and property.
   For React, distinguish the callback result from the receiver and
   from a visit with an empty result. Check each find occurrence.
   Check reduce with and without a starting value. Keep the two
   independent client selectors separate from array operations.
3. Require a source comparison for each literal reusing a key. Resolve
   constants and exact string compositions, remove only new imports
   and verify that each original expression, including its neighboring
   conditions, survives. Compare remaining occurrences inside every
   exception against their original multiset and purpose. Demonstrate
   that an extra occurrence there fails this comparison. Check each
   narrower decision with an exact expression comparison.
   Use parsed examples to check the independent results in step 2 and
   exercise the two comparisons missed by the original suite. In a
   branch initializer, includes qualifies but indexOf does not. In a
   helper that calls the method on its parameter both qualify.
4. Isolate a count-preserving substitution, a mistaken union, a
   cache initialized only for one flag, a method write charged to the
   ordinary counter and a widened narrow use.
   Require an affected failure and a passing neighbor in each case.
   Test exact keys, coverage against positive examples, zero lookup
   allocations and the existing category validation. Exercise the
   five scoped checks and architecture baseline. Preserve existing
   expectations, goldens, CI, thresholds and test selection.
5. Follow the [in-worktree agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Run the same focused tests twice before and after in fresh processes
   so existing record names stay stable. Rebuild and
   verify the submitted parent and head executables. Compare all
   25 PHP, 16 JavaScript and 11 Python projects in equal mode and
   byte for byte. Measure both initial cache fill and repeated access,
   plus project elapsed and CPU. Report paired differences, percentages
   and allocations over at least 24 warmed groups with balanced order
   and same-build controls. Investigate any increase and stop on
   changed outputs or unexplained cost.
6. Require formatting, both builds, vet, documentation checks, both
   sizes, selection, full offline suite, affected and scoped race
   checks and the three separate non-race proofs.

## Delivery

Estimate 43 counted files and one scoped fixture. Allow 30 production
reader files, four pack files, the plan, two indexes and this contract,
and up to five reader test files. Recount on the parent. Record evidence in the
[initiative log](../../../standards/agent-execution.md#execution-records).
Require independent contract review, a draft with the existing-test
warning, fresh independent [review passes](../../../standards/pr-process.md#review-passes-run-in-series)
and published outcomes. The lead verifies the integrated and hosted
results and confirms Ready. Michael approves and merges. Revert as one
unit. No migration.

## Open questions

Keep the callback table for its own layer. Shared parser ownership,
separate tooling item 27, #921 and Track 2 stay outside this deliverable.

## Implementation and review change log

The independent contract review traced both loop filters and showed
why a total count can hide a write in the wrong counter. It added both
cache orders and a separate count for split strings. Rechecking the
parent confirmed the 238 whole places and the separate loop filters.

The [#1037](https://github.com/zazzcode/zazzles/pull/1037) change
counts as 42 files and one fixture. Two additional predicate cases
cover the branch and helper comparisons. Both original runs used
separate processes to keep existing test record names stable.

[Review one](https://github.com/zazzcode/zazzles/pull/1037#issuecomment-8243630947)
found that a group comment left the twelve shared names unexplained
when read individually. Each name now explains its other use. The draft
also names the standards checked and explains the human review level.
No criteria or reader decisions changed.

[Review two](https://github.com/zazzcode/zazzles/pull/1037#issuecomment-8244272026)
extended the documentation check to the tests and benchmark. Each
now explains why the distinction matters. The benchmark reuses the
parsed module and its bindings. Only the write cache is rebuilt.
Test selection, assertions, benchmark work and criteria stay the same.
