# 69 — PHP Doctrine ORM methods

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

A registry and a repository can both return a manager. They
accept different names. A query can record a use and return an
empty value. A miss can still return a builder or query. Preserve
each distinction, including the order of checks and earlier exits.

Michael owns this T1-9 change. Feature branch
`scan-declared-facts-69-php-doctrine-orm` on
[#1048](https://github.com/zazzcode/zazzles/pull/1048) at
`ae2a2d1be` after #1046 and #1047. Its
[DBAL contract](68-php-doctrine-dbal.md) changes the same reader,
declarations and startup index. Recheck the full chain
after any integration. No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Add PHPDoctrineORMMethods to the existing PHP SQL category in
[PHP declarations](../../../../scan/internal/analysispacks/declared_facts_php.go).
PHPDoctrineORMMethod holds a typed operation and an independent
SelectFunction flag. Use zero for a miss. Each operation identifies
an action on a particular kind of receiver. Deduplicate only where
the action and the receiver test agree. Share the builder operation
across its two branches. Select functions for createquery,
createnativequery, setdql and setsql, including outside Symfony.
Keep the same last-name and priority rules.

| Existing receiver | Method | Existing behavior |
| --- | --- | --- |
| Registry | getmanager | Manager |
| Repository | getentitymanager | Manager |
| Repository, manager | createquerybuilder | Builder, repository may qualify the stored entity |
| Manager | getconnection | Connection |
| Manager | getrepository | Repository if there is a node. Resolve the class as before. |
| Manager | createquery, createnativequery | New query with text from argument zero when present |
| Builder | getquery | New object number, preserve accumulated state, before checking text |
| Builder, query | setparameter, setparameters | Bind argument one or zero, respectively. Write the aliases only with enough arguments. |
| Query | setdql, setsql | Accumulate argument zero as text and write, otherwise return unchanged |
| Query | getresult, getarrayresult, toiterable, execute | Run, request entity with many=true only for a nonempty class string |
| Query | getoneornullresult, getsingleresult | Run, request entity with many=false only for a nonempty class string |
| Query | getsinglescalarresult, getscalarresult, getsinglecolumnresult | Run but skip entity |

Keep the Symfony gate, repository override, opaque handles, case
folding and earlier dispatch in the [reader](../../../../scan/internal/langphp/doctrine_sql.go).
Use a single direct lookup on entering doctrineORMCall. Pass
the operation to doctrineORMParameters. Leave receiver, argument,
syntax, alias and object handling in PHP. An operation miss must
still allow manager find, repository finders, builder text, and
fluent methods in their original order. Leave the five exact finder
names, prefix checks and original suffix case together for separate
work across SQL, storage, account and authorization readers.

The `many` flag at [entity conversion](../../../../scan/internal/langphp/doctrine_storage.go)
is currently unused. Preserve its value. Return the same phpValue
and bool to methodCall. No new report field, category or shared
choice by language.

The `langphp` reader owns the syntax. Its operations, local values
and flags stay in PHP. [langphp.Run](../../../../scan/internal/langphp/modules.go)
returns a `*analysis.AnalysisReport` whose
[Uses](../../../../scan/internal/analysis/analysis.go) field is
`[]analysis.CandidateUse`. The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
calls [langphp.RunWithRegistrations](../../../../scan/internal/langphp/registrations.go)
and passes the report to
[parse.Assemble](../../../../scan/internal/parse/assemble.go).
The pipeline handles `parse.Registrations` separately.

## Checks

1. Account for 21 unique keys, 25 places and 34 occurrences.
   The main switch accounts for 19 keys and 28 occurrences. Add two
   parameter keys and four startup memberships. Keep all 351 existing
   reasons and add eight for the nine remaining execute literals.
   Recheck the ordinary prepared driver in methodCall, the path
   role in stmts, includeExpression, phpPathRole and pathUse,
   and the internal label in runDoctrineQuery, sqlExecPrepared
   and twice in sqlClaim. Check the option in wgetValueOptions
   and two uppercase SQL parser places separately. Expect 65 tables
   with 622 entries to become 66 with 643. PHP goes from 1,746
   words at 7,488 places to 1,726 at 7,463. Reverse the exact
   registry, place and fixture changes.
2. Exercise all consumers before moving the names. Compare independent
   reader expectations twice on each side. Change just the parameter
   benchmark adapter. Check TestDoctrineORMSelection with
   TestDoctrineBuilderSelection and TestDoctrineDBALSelection.
   Count the original 57 startup insertions, 56 true keys and
   repeated exec. Check membership and priority on bare, uppercase
   member, fixed and variable calls. Check TestPHPDoctrineORMMethods,
   TestDoctrineORMCoverage and TestDeclaredFactsCount including
   exact keys, flags, misses, category, count and allocations.

   Cross each method and close misses with the five ORM receiver
   kinds and zero, one and two arguments in TestDoctrineORMReceivers.
   Check the success flag, object identity and number, earlier
   evidence, both aliases and an unrelated object. With one value,
   setParameter is handled without writing and setParameters writes.
   With two values they append different sources after the existing
   parameter. A text setter with no arguments succeeds unchanged.
   Verify creation from the first value, builder conversion and
   recorded text even when the binding stays the same.

   In TestDoctrineORMTerminalWork use a placeholder, a dependent
   parameter and saved query_text. Check the ORM use, sql_parameters
   source and retained evidence even for scalar calls. Contrast a
   missing named class with an empty class and a query without text.
   TestDoctrineORMBoundaries and TestDoctrineORMRepository distinguish
   inherited behavior from a local override, fixed class resolution
   from an empty class, finder and setter fallthrough, direct case
   sensitivity and the disabled gate. Keep the actual manager class
   restriction on find. Verify the argument after the class is the
   criterion and ObjectManager stays outside that case.
   Retain TestDoctrineSQL, TestDoctrineStorage,
   TestSymfonyCoverageOperations and TestEachOperationOfAFunctionThatNobodyCalls.
3. Predict and compare every named failure and unaffected case
   for an extra manager method, a wrong slot, a missing write, a
   skipped scalar run, a skipped entity request, a stale object
   number, the last text operand, a lost receiver on a miss and
   exchanged startup membership. Trace actual work separately. Compare
   ordered table reads, ORM dispatch, binding, object writes, query
   entry before the nil guard, use and entity requests including
   class and cardinality. Confirm that manager and repository
   finder calls are distinct from query results. Force many for getSingleResult only and
   verify that the trace changes while the results agree. Add one
   discarded lookup to verify the counter. Time the parameter
   decision and the full caller, including complete misses and
   methods that continue to another decision.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Compare all 52 in-tree applications with TestCompareApplications
   in equal mode and byte for byte. Measure the original and
   submitted helpers, the ordinary caller including an ordinary
   miss and a project with real ORM calls.
   Record visits separately for methods that continue past a miss.
   The project benchmark checks only the final result shape at
   each measured position. Use the complete project comparisons
   to verify output. Warm both builds. Use
   24 balanced groups, report both orders, paired elapsed, CPU,
   bytes and allocations, same-build controls and longer repeats.
   Investigate increases. Prefer the direct table when comparable.
5. Run [verification](../../../../docs/contributing.md#verification),
   both go run ./tools/prsize checks and go run ./tools/testselect
   against the pinned parent. Include formatting, builds, vet,
   documentation, full offline suite, race for PHP and analysispacks,
   scoped CLI race with TestArchitectureBaseline and the five names
   checks, and TestNodeModuleCallShapes, TestOutputLibraryCallShapes
   and TestManyFunctions separately without race. Verify hosted
   checks against the actual comparison.

## Delivery

Estimate twelve counted files and one fixture. Contract, plan and
two indexes, three pack files, the two reader files and three
test files. Keep the existing language declarations file cohesive
and verify ownership. Standard human review of receiver eligibility,
recorded effects, alias writes and earlier returns. No migrations.
Revert this layer together.

## Open questions

None proposed. Revalidate the full stack against actual stage.

## Implementation and review change log

- 2026-12-31 · Planned 21 ORM keys and four startup memberships.
- 2026-12-31 · Independent review separated the manager operations
  and identified the scalar and cardinality controls.

The [#1049](https://github.com/zazzcode/zazzles/pull/1049) change
counts as twelve files and one fixture. The original
and submitted readers gave the same 697 named results twice,
including the 588 new cases. Nine isolated changes broke the
same examples on each side, including parameter positions and recorded query work.

- 2026-12-31 · Review 1 named the PHP report, its candidate uses
  and the handoff to shared assembly.
