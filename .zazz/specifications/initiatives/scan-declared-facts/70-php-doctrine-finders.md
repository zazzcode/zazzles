# 70 — PHP Doctrine finders

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

A repository can take an array with findBy or a single field with
findByTitle. The same leading word has a different meaning when
the rest of the name is present. A manager accepts only find and
takes the identifier after the class. Keep the decisions and their
recorded effects in the same order.

Michael owns this T1-9 change. Feature branch
`scan-declared-facts-70-php-doctrine-finders` on
stage at `204935135`, including the merged
[#1049](https://github.com/zazzcode/zazzles/pull/1049) after #1046,
#1047 and #1048.
The [ORM contract](69-php-doctrine-orm.md) changes the same reader,
declarations and test inventory. Check the full chain after any
integration. No issue or milestone. Follow
[orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Declare two roles under the existing PHP SQL category in
[PHP declarations](../../../../scan/internal/analysispacks/declared_facts_php.go).
Use PHPDoctrineFinder for a whole name and PHPDoctrineMagicFinder
for a prefix with a nonempty suffix. Share their key constants.
A typed operation gives the action. Keep the many flag separately.
Zero is a miss.

| Key form | Key | Criterion | Request an entity | Many |
| --- | --- | --- | --- | --- |
| Whole | find | Identifier | Yes | No |
| Whole | findall | None | Yes | Yes |
| Whole | findby | Array | Yes | Yes |
| Whole | findoneby | Array | Yes | No |
| Whole | count | Array | No | No |
| Prefix | findby | Named field | Yes | Yes |
| Prefix | findoneby | Named field | Yes | No |

[PHP dispatch](../../../../scan/internal/langphp/doctrine_sql.go)
still folds the method after the Symfony gate, checks overrides
and handles opaque objects. Keep the earlier ORM lookup. Repositories
that reach the finder check select the key form before reading one
table, including on a miss. Keep the exact find guard after the
manager connection case. Share the registered key. Other manager calls
continue without asking a finder table. Pass the answer and the
suffix byte position together. No runtime registry search or cache.

[Storage](../../../../scan/internal/langphp/doctrine_storage.go)
still checks the actual class. Preserve the EntityManagerInterface
and EntityManager cases, ObjectManager exclusion, repository binding,
inherited class and argument handling. Ask for the entity only after
the existing lookup record. Retain the many argument even though
conversion currently ignores it. Count returns a handled empty
value after recording the criteria and before conversion.

The [criteria reader](../../../../scan/internal/langphp/account_enumeration.go)
retains the original source spelling when EqualFold agrees, otherwise
the folded method supplied by dispatch. Keep the current byte slice for the suffix and
lowercase just its first byte. Keep the declared method in the record.
Preserve the sorted array key order and distinguish absent and empty fields.
The [subject reader](../../../../scan/internal/langphp/authorization.go)
needs the same operation and all original values, even for a manager.
Only findall skips selection. Keep the existing nil declaration guard
and object stamp. No changes to report assembly or the fields it sees.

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

Work from the repository root using cached dependencies. Compare the
stage parent and the submitted commit with the same projects and
reader examples. For the parent use a Go overlay with the five original
production sources (four readers and the PHP declarations) and the
two test files from the tests-first commit. Omit the new coverage file.
Run coverage against the submitted registry only.

1. Count 29 quoted names at 18 places in five declarations. Include
   the two mixed-case length operands. Remove exactly the three
   scoped count exceptions for these methods, leaving 447. Preserve the numeric
   count role and both partial matches in the shared parser, find
   in separatorText and count in prismaRead. No startup changes.
   Expect 78 tables and 717 entries to become 80 and 724. Expect PHP
   to go from 1,726 words at 7,463 places to 1,719 at 7,445.
   Reverse and check the exact changes in the three inventories.
   Compare the two `TestReaderNames` inventories with
   `ZAZZLES_READER_WORDS` set. Record the places from `quotedWords` and
   the rows from `analysispacks.DeclaredTables()` using a test overlay
   in `scan/cli`. Check the fixture with `git diff` against the parent,
   restoring the three removed lines in key order. Count literals in
   each changed function independently because one place can repeat a
   name. Verify `TestDeclaredFactsCount` and `TestDeclaredCategories`.
2. Before the move, exercise all consumers twice on the original
   reader. Run the same named expectations twice on the submission.
   Change only the three adapters for direct checks. Compare both
   registered sets, every operation and flag, case-sensitive hits,
   misses, compiled prefix choices and zero allocations on a lookup.
   Run `TestDoctrineFinderCoverage` and `TestPHPDoctrineFinders` on
   the submission. Select the seven reader tests below using
   `go test -count=1 -v -run '^TestDoctrineFinder(Names|Dispatch|Criteria|Spelling|Offset|Repository|Subject)$' ./scan/internal/langphp`
   in each of two fresh processes per build.

   `TestDoctrineFinderNames` and `TestDoctrineFinderDispatch` distinguish
   direct and folded names, exact and suffix calls, near misses,
   wrong receivers, differing binding and class, and varying arity.
   `TestDoctrineFinderCriteria` checks sorted arrays, absent and empty
   fields, distinct dependencies, a one-byte suffix, mixed case and
   a multibyte first character. `TestDoctrineFinderSpelling` checks
   matching and conflicting node text, recorded method, fields and
   dependencies, including count.

   `TestDoctrineFinderOffset` keeps the identifier and the original
   values distinct. Check missing and extra arguments and the class
   constant. `TestDoctrineFinderRepository` covers inheritance, overrides
   and disabled dispatch. For a resolved findAll, check the returned
   subject and its stored identity, plus the absence of a lookup.
   `TestDoctrineFinderSubject` runs separately
   with a later input, session, selected value and missing declaration.
   Retain the earlier ORM, SQL, storage, account and subject tests.
3. Use isolated changes on both readers. Predict exact failures and
   unaffected examples for an incorrect receiver, parameter offset,
   count exit, suffix choice, ignored spelling fallback and subject
   decision. Trace the order of lookup, recording, conversion and
   subject calls. Change only the many argument on magic findBy.
   Add a discarded table read separately. Check the traces even
   when the returned values and counts of results stay the same.
   Use `go test -count=1 -v -overlay "$overlay" -run '^TestDoctrineFinder(Names|Dispatch|Criteria|Spelling|Offset|Repository|Subject)$' ./scan/internal/langphp`
   with one substitution per overlay. Compare the complete passing
   and failing test names, excluding the submitted-only coverage test
   from both sets. Discard the findAll subject once while retaining the
   call and object write. Check that only the resolved example and its
   enclosing test fail. For the separate trace record each entry into
   the predicate or table, criteria recording, entity conversion
   with its many flag, subject selection and object writes, in
   sequence per test. Check `TestDoctrineFinderDispatch` for a manager
   miss and `TestDoctrineFinderSpelling` for a suffix hit, including
   visits that produce no recorded result.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Compare all 52 in-tree applications with `TestCompareApplications`
   in equal mode and byte for byte. Measure the folded predicate,
   complete caller and a project with measured finder visits. Count
   work separately, including misses and bypasses. Compare keeping
   the manager guard with consulting the table on other manager
   methods. Prefer the simpler approach at comparable cost. Use
   warm-ups, 24 balanced groups, paired elapsed, CPU, bytes and
   allocations, both orders, repeats and same-build controls.
   Investigate increases and state the limits of the measurements.
   Use `BenchmarkDoctrineFinderName`, `BenchmarkDoctrineFinderCall`
   and a `BenchmarkDoctrineFinderProject` overlay on the same
   Symfony account project as `TestAccountEnumeration`. Verify the
   input directory, report counts, executed iterations, selected
   tests and binary hashes before attributing a timing change.
5. Run [verification](../../../../docs/contributing.md#verification),
   both go run ./tools/prsize checks and go run ./tools/testselect
   against the pinned parent. Include formatting, builds, vet,
   documentation, full offline suite, race for PHP and analysispacks,
   scoped CLI race with `TestArchitectureBaseline` and the five names
   checks, and `TestNodeModuleCallShapes`, `TestOutputLibraryCallShapes`
   and `TestManyFunctions` separately without race. Confirm hosted
   checks on the actual comparison. Select `TestReaderNames`,
   `TestReaderNamesCollector`, `TestReaderNamesOfOneWord`,
   `TestReaderAsksOnlyItsOwnTables` and `TestRowsFileIsCompiled`
   alongside the architecture check.

## Files

Limit changes to these files in `.zazz/specifications`,
`scan/cli/testdata`, `scan/internal/analysispacks` and
`scan/internal/langphp`. Exclude new methods and receiver classes,
binding and storage rules, selection changes, shared machinery, other
readers, goldens, CI, skills and standards.

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modify | Add the history entry |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modify | List the dated specification |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modify | Record the boundary, parent and estimate |
| `.zazz/specifications/initiatives/scan-declared-facts/70-php-doctrine-finders.md` | Add | Define the finder roles and checks |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modify | Remove only three obsolete reasons for count |
| `scan/internal/analysispacks/declared_facts_php.go` | Modify | Own the five methods, two prefixes and typed answers |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Modify | Check both lookups, flags, misses and allocations |
| `scan/internal/analysispacks/declared_facts_test.go` | Modify | Count the two new tables |
| `scan/internal/langphp/doctrine_sql.go` | Modify | Select a whole name or prefix and its operation |
| `scan/internal/langphp/doctrine_storage.go` | Modify | Preserve receiver checks, criteria and entity calls |
| `scan/internal/langphp/account_enumeration.go` | Modify | Keep field spelling and criteria order |
| `scan/internal/langphp/authorization.go` | Modify | Preserve subject selection and object stamps |
| `scan/internal/langphp/declared_doctrine_finder_test.go` | Add | Check dispatch, criteria and recorded values |
| `scan/internal/langphp/declared_doctrine_finder_bench_test.go` | Add | Measure lookup and enclosing calls |
| `scan/internal/langphp/declared_doctrine_finder_coverage_test.go` | Add | Match the independent examples to both tables |

## Delivery

Estimate fourteen counted files and one fixture. Four documents,
three pack files, four PHP reader files and three reader test files.
Keep both tables in the language file under the ownership check.
That file keeps the keys and typed answers together because the
ownership check permits declarations only there. Use standard human
review of spelling, receiver eligibility, argument
position and recorded effects. No migrations. Revert as one layer.

Stop for a changed comparison, inventory mismatch, behavioral
difference or unexplained increase. Recheck ownership and the actual
parent, explain and resolve differences and repeat the affected
checks before resuming. Michael decides scope or acceptance changes.

## Open questions

No new category. Preserve the separate plan for item 27 and the
holds on #921 and Track 2.

## Implementation and review change log

- 2026-12-31 · Planned the five methods and two prefix forms.
- 2026-12-31 · Independent review split the exact and magic roles,
  with one lookup for the selected form and a common operation.
- 2026-12-31 · Repinned to stage at `204935135`. The finder layer
  can be reviewed independently of the JavaScript callbacks. Repeat
  the combined comparison when stage advances.
- 2026-12-31 · The fresh design review exposed a missing return
  check after findAll. Include a resolved example on both builds.
