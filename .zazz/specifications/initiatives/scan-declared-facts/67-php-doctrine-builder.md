# 67 — PHP Doctrine builder text and roots

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Keep the half-open interval of arguments that contribute text to
an existing Doctrine builder. Preserve three separate answers for
each method. Which arguments can contribute, does the method set
the root, and does its name select a function for reading?

Michael owns this T1-9 change. Feature branch
`scan-declared-facts-67-php-doctrine-builder` on
[unmerged #1046](https://github.com/zazzcode/zazzles/pull/1046)
at `d0d0df5a7`. Its [setter contract](66-php-doctrine-setters.md)
uses the same reader and declarations. The reviewed Scan tree matches
the design baseline. Recheck it after a merge. No issue or milestone.
Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

In [PHP declarations](../../../../scan/internal/analysispacks/declared_facts_php.go)
use one unverified PHP SQL table `PHPDoctrineBuilderTexts`.
Each `PHPDoctrineBuilderText` row gives the range kind, Root and
SelectFunction. Keep the enum and field names about argument
positions. The reader computes indexes using the actual argument count n.

| Keys | First | Exclusive end | Root | Select function |
| --- | ---: | ---: | --- | --- |
| where, andwhere, orwhere, having, andhaving, orhaving, orderby, addorderby, groupby, addgroupby | 0 | n | No | Yes |
| select, addselect, set, indexby | 0 | n | No | No |
| from, update, delete | 0 | n | Yes | No |
| add | min(1,n) | min(2,n) | No | No |
| join, innerjoin, leftjoin | 3 | min(4,n) | No | No |

Do one exact lookup in doctrineBuilderText. Return first, end, root
and ok. Remove the repeated doctrineBuilderRoot string comparisons.
A miss returns zero indexes and two false flags. A recognized method
with no available argument still succeeds. The join start can exceed
the end. Keep it. Keep case folding in doctrineSQLCall, getQuery
before this check and parameters and setters after it. Only the
builder branch uses the result.

Reuse the root flag for both the class check on the first node
and the per-argument check. Skip each root argument without
dependencies, even after the first. Keep the order of contributing
values, evidence, existing text, receiver identity and object write.
[langphp](../../../../scan/internal/langphp/doctrine_sql.go)
owns the syntax. Its phpValue and bool return to methodCall.
Run in modules.go passes results through *analysis.AnalysisReport,
including []analysis.CandidateUse, to
[parse.Assemble](../../../../scan/internal/parse/assemble.go).
No declaration row or interval crosses that boundary. No shared
record, language conditional or report format changes.
At startup add only names with SelectFunction to the existing
phpDangerousNames map, following PHPMySQLiCalls. Keep the names
of other roles and the set of selected functions unchanged.

## Checks

1. Reconcile all 21 names against the registered rows and the
   reader word collector. Baseline 63 tables with 589 entries.
   Expect 64 and 610. PHP moves from 1,769 words at 7,541 places
   to 1,757 at 7,507. Verify the 21 text, three root and ten
   selection places. Inspect all 92 whole PHP and parser places
   with exact spelling. Document the other 58 places individually
   in the scoped fixture only after verifying each role. Check
   the eight uppercase whole and seven partial places separately.
   Retain the parent’s 290 scoped entries and sort the 58 additions
   by the first four fields. Verify the complete fixture delta and
   reversal. Count repeated literals within each declaration as
   a separate source check. No parser edit. The
   common path spelling join remains a T1-11 concern. Keep its
   two scoped path uses distinct from this builder method.
   Run TestReaderNamesCollector, TestReaderNamesOfOneWord,
   TestReaderAsksOnlyItsOwnTables, TestRowsFileIsCompiled and
   TestReaderNames in scan/cli, TestDeclaredFactsCount and
   TestPHPDoctrineBuilderTexts in analysispacks and
   TestDoctrineBuilderCoverage in langphp. Compare all keys
   and row fields with independent expected examples.
2. Before moving any name run TestDoctrineBuilderRanges for each
   method with 0 through 5 arguments. Record both endpoints,
   membership, root status and selection independently, with
   mixed case, suffix, qualification and empty misses. Pin literal
   pairs for all 126 hits independently of the registration.
   The test adapter only returns the original two answers together.
   Remove the adapter when the new production helper directly
   returns that tuple. Keep the explicit expectations unchanged.
   In the range benchmark ignore the additional root result.
   The original range benchmark excludes the separate root checks.

   In TestDoctrineBuilderSelection compare all 56 true keys of
   phpDangerousNames independently. There are 57 insertions with
   exec repeated. Ensure setsql and fromshellcommandline remain
   separate. Verify the actual phpDangerousNode pair for neutral
   member calls to where and select with a variable and a fixed
   argument. A variable can leave both functions selected while
   changing which is read first. Include a mixed case and bare call.
   Preserve the separate generic clause-word check.

   Bypass the adapter in TestDoctrineBuilderCalls. Test the real reader
   with both no argument and populated state, a class constant,
   ordered distinct arguments with and without dependencies,
   different join positions, mixed case through the outer reader,
   a query, a setter and a miss. Compare the saved object as well
   as the returned record. For each root, start with a class constant,
   dependent A, fixed alias, dependent B. Expect a new class and only
   A and B appended. Reverse the roles with a dependent first value
   and a later class constant. Keep the old class. As a control, select
   takes all values and leaves the old class. Check ordered evidence
   and distinct spans. Observe two aliases of one object and a third
   unrelated one. Confirm dirty flags even when no text contributes.
   TestDoctrineBuilderNeighbors checks a miss that returns the
   receiver and leaves the alias clean. The same test covers an
   earlier conversion, later binding and a setter.
   Retain TestDoctrineSetterDispatch, TestDoctrineSQL, TestDoctrineStorage,
   TestSymfonyCoverageOperations and TestEachOperationOfAFunctionThatNobodyCalls.
3. Use isolated go test overlays on both builds. Predict the exact
   failures and unaffected cases before changing the add and join
   bounds, dropping root recognition, restricting the dependency
   check to the first argument, exchanging function selection and
   accepting a near miss. Require two matching runs of all reader
   test identities. Run these tests through `go test -overlay` and
   record the exact controls with the PR. Clamping the join start
   changes nine tuples. Returning 0,0 for add at n=1 changes one.
   Neither changes an iteration. In a separate overlay count calls,
   visits and contributions for the 126 builder hits in check 2.
   Expect 126 range calls and 265 visits on each side. The original
   makes 391 root checks. The new code needs only the one lookup per
   call. Verify bypasses, misses and contributions separately.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Build both versions with the same workloads. Compare TestCompareApplications
   on all 52 in-tree projects in equal mode and byte for byte.
   Run BenchmarkDoctrineBuilderRange and BenchmarkDoctrineBuilderCall.
   Measure the production path independently of the test adapter.
   Check the observed work including bypasses. Warm both sides,
   measure elapsed time, CPU and allocations over 24 balanced groups,
   report both orders with paired changes and percentages and
   same-build controls. Investigate increases with longer repeats.
   Prefer one lookup when comparable. Stop on unexplained differences.
5. Run [verification](../../../../docs/contributing.md#verification),
   go run ./tools/prsize with and without the body and go run ./tools/testselect
   against the pinned parent. Keep formatting, builds, vet, documentation,
   full offline suite, affected PHP and analysispacks race tests, scoped CLI
   race including TestArchitectureBaseline and the five names checks,
   TestNodeModuleCallShapes, TestOutputLibraryCallShapes and TestManyFunctions
   separately without race, and gh pr checks on the actual head.

## Delivery

Estimate 12 counted files and one fixture. Contract, plan, two
indexes, declarations, pack tests, expected counts, two reader files,
behavior, coverage, benchmarks and a scoped fixture. Standard human
review of interval boundaries, repeated uses, selection and fixture
reasons. No migrations. Revert this layer together. Keep DBAL, other
ORM methods and parser ownership separate.

## Open questions

None proposed. Verify the actual base, scope and integration trials
after any integration change.

## Implementation and review change log

- 2026-12-31 · Planned 21 text methods with three roots and ten
  existing startup names.
- 2026-12-31 · Independent review added raw short ranges, alias writes,
  startup priority and a separate count of visits and contributions.

The [#1047](https://github.com/zazzcode/zazzles/pull/1047) change
counts as twelve files and one fixture. The original
and submitted readers gave the same 400 named results twice,
including the 312 new cases. Nine isolated changes broke the
same examples on each side, including the empty intervals and alias write.
