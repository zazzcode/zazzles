# 68 — PHP Doctrine DBAL methods

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Keep the answers used by connections, statements, results and
unresolved calls distinct. A method that prepares a statement
requires a connection and an argument. It must never acquire the
unresolved connection fallback. A row read on an existing result
consumes no query text.

Michael owns this T1-9 change. Feature branch
`scan-declared-facts-68-php-doctrine-dbal` on
[#1047](https://github.com/zazzcode/zazzles/pull/1047)
at `df5bd6879` after #1046. Its
[builder contract](67-php-doctrine-builder.md) changes the same
declarations, reader and startup map. Recheck the full chain
after any integration. No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

In [PHP declarations](../../../../scan/internal/analysispacks/declared_facts_php.go)
use one unverified PHP SQL table PHPDoctrineDBALMethods. Each
PHPDoctrineDBALMethod row holds the operation and the separate
SelectFunction flag. An absent key has no operation. Use typed
constants with zero reserved for absence. Keep the following
eligibility decisions in [the reader](../../../../scan/internal/langphp/doctrine_sql.go).

| Methods | Connection with text | Statement | Result | Unresolved | Select function |
| --- | --- | --- | --- | --- | --- |
| prepare | Prepare | — | — | No | Yes |
| bindparam, bindvalue | — | Bind argument 1 if present | — | No | No |
| executequery | Run and return result | Run and return result | — | Yes | Yes |
| executestatement | Run and discard result | Run and discard result | — | Yes | Yes |
| fetchone | Run and fetch | — | Fetch | Yes | No |
| fetchassociative, fetchnumeric, fetchallassociative, fetchallnumeric, fetchfirstcolumn, iterateassociative | Run and fetch | — | Fetch | Yes | No |

Indexes start at zero. Preserve the Symfony guard, repository and
opaque receiver handling and outer case folding. Leave the direct
DBAL boundary exact. Do a single lookup for DBAL dispatch, passing
the operation into result conversion. Keep the unresolved lookup
behind both empty receiver guards. Use the same eligibility test as
the connection path. Preserve the short circuit on connections with
no arguments. Do not consult this table for ORM or other resolved calls.
Keep prepare in the startup set for every caller, including drivers
outside Doctrine. Only the existing final name selects a function.
Keep both selected and priority answers. No new runtime cache.

The query uses connection argument 0. A second value on execution
binds argument 1. Statement execution instead binds the first value
when present. Explicit binding writes the updated object. Reuse the
existing conversion and projection code. Only fetchone on exactly
one column projects that field. Preserve earlier state, object counts,
evidence, aliases and order. The reader owns local phpValue and bool
returned to methodCall. Run in modules.go passes *analysis.AnalysisReport
including []analysis.CandidateUse to
[parse.Assemble](../../../../scan/internal/parse/assemble.go).
No operation crosses that boundary. No shared records, report
formats or language conditions change.

## Checks

1. Reconcile 12 exact keys and 19 places, 16 in the DBAL reader and
   three in the startup map. Count all occurrences separately from
   word places. Check the remaining prepare meanings individually,
   in plainSQLCall, methodCall and sqlPrepare. Check the four
   bindParam and bindValue places separately. Six literal occurrences
   of prepare remain at three places, including four in methodCall.
   The plain member check, non-Doctrine drivers and operation label
   are independent of DBAL. Keep all 348 scoped reasons and add
   only three sorted explanations. Expect
   64 tables with 610 entries to become 65 with 622. PHP should go
   from 1,757 words and 7,507 places to 1,746 and 7,488. Verify the
   full registry, fixture and place delta, including exact reversal.
2. Before the move run independent examples on every consumer.
   Cross all uppercase names and close misses with unresolved,
   connection, statement and result receivers and zero, one and two
   values. Check actual dispatch and the returned state including
   fallback, prior aliases and unrelated receivers. Use distinguishable
   values so that exchanging bind indexes changes a visible result.
   Independently call result conversion with zero, one and two
   columns. Compare projected field, retained rows and discarded
   results. Pin all 56 startup names in TestDoctrineBuilderSelection
   and count 57 insertions with exec repeated. Check bare and
   uppercase member calls with fixed input outside Symfony.
   Check both membership and priority, including prepare.
   Use TestDoctrineDBALSelection, TestDoctrineDBALReceivers,
   TestDoctrineDBALResults, TestDoctrineDBALBindings and
   TestDoctrineDBALScope. Compare TestPHPDoctrineDBALMethods,
   TestDoctrineDBALCoverage and TestDeclaredFactsCount with
   the independent receiver examples. Include TestReaderNames,
   TestReaderNamesCollector, TestReaderNamesOfOneWord,
   TestReaderAsksOnlyItsOwnTables and TestRowsFileIsCompiled.
   Keep original test expectations independent of the new row.
   Only the call into result conversion and the eligibility
   benchmark need an adapter for the operation argument.

   Exercise an existing result and a connection independently.
   Expect a single column named code from items to produce
   php-sql:items.code with a read transfer only for fetchone.
   Other row reads retain the row and clear the text. Use separate
   inputs to distinguish recorded effects from returns. With
   literal text and a placeholder, a dependent second argument
   supplies the connection parameter. Swap a dependent and a
   fixed value in statement execution. Only the first counts.
   Check sql_parameters and the query_text origin. Explicit
   binding without a placeholder appends the second value after
   the saved parameter and writes both aliases. A short bind has
   no effect. Executing must leave the saved aliases unchanged.
   Count objects and check an opaque connection with mixed case. For an unknown
   receiver with an unrelated binding expect exactly one unresolved
   record and all argument sources for the nine eligible names,
   even with no arguments. A class or declaration prevents this.
   Retain TestDoctrineSQL, TestDoctrineStorage,
   TestSymfonyCoverageOperations and TestEachOperationOfAFunctionThatNobodyCalls.
3. Compare all named outcomes twice. Predict exact failed and
   unaffected names on both versions before introducing wrong answers
   in isolated overlays. Include prepare in the fallback, exchange
   return and discard, project every fetch or the wrong cardinality,
   bind a different argument, suppress the object write and exchange
   two function selection flags without changing the count. Trace
   actual operation choices on all four receivers separately from
   timed runs, including misses, binding position and bypasses.
   Verify one lookup on an unresolved miss and none for a
   disabled project, a resolved unrelated receiver or a connection
   without arguments. Separate the eligibility predicate from
   the full call in BenchmarkDoctrineDBALEligibility and
   BenchmarkDoctrineDBALCall.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Compare all 52 in-tree applications with TestCompareApplications
   in equal mode and byte for byte. Measure the original and
   submitted helpers, the ordinary caller including the unresolved
   miss and a project with real DBAL calls. Warm both builds. Use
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

Estimate 12 counted files and one fixture. Contract, plan, indexes,
declarations, pack tests, expected counts, two reader files, behavior,
coverage and benchmarks. The PHP rows file passes 600 lines.
Keep its SQL rows together under the existing file ownership
check. The tests live separately from the declarations.
Standard human review of eligibility,
projection, aliases, binding positions and startup. No migrations.
Revert this layer together. Keep ORM, generic driver decisions and
parser ownership separate.

## Open questions

None proposed. Revalidate the actual parent and integration trials.

## Implementation and review change log

- 2026-12-31 · Planned twelve DBAL names and three startup memberships.
- 2026-12-31 · Independent review added recorded parameter sources,
  fixed argument controls, an unrelated binding and real row projection.

The [#1048](https://github.com/zazzcode/zazzles/pull/1048) change
counts as twelve files and one fixture. The original
and submitted readers gave the same 424 named results twice,
including the 331 new cases. Nine isolated changes broke the
same examples on each side, including the two bind positions and projected column.
