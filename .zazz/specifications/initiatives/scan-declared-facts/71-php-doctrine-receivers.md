# 71 — PHP Doctrine receivers and storage

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

ObjectManager supplies a manager handle. Only two other classes can
store an object or take the identifier after a class argument. A manager
binding alone still allows getConnection. Preserve all three decisions.

Michael owns this T1-9 change. Feature branch
`scan-declared-facts-71-php-doctrine-receivers` on
`scan-declared-facts-70-php-doctrine-finders`,
[#1054](https://github.com/zazzcode/zazzles/pull/1054) at
`b682cee91` after #1046 through #1049 and the merges of
[#1037](https://github.com/zazzcode/zazzles/pull/1037) and
[#1053](https://github.com/zazzcode/zazzles/pull/1053).
The [finder change](70-php-doctrine-finders.md) touches dispatch,
storage and declarations. Check each actual integration. No issue
or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Keep four independent roles under PHP SQL in the
[language file](../../../../scan/internal/analysispacks/declared_facts_php.go).
The [layout](implementation-plan.md#shared-design) keeps one owner
per language. This file crosses 750 lines. Each role keeps its
type, key constants and declaration together. There is no traversal,
reader state or dispatch in that file.

| Role | Match | Answer |
| --- | --- | --- |
| PHPDoctrineReceiver | Five folded class names | Handle and eligibility as an entity manager |
| PHPDoctrineRepositoryBase | Two folded base class names | Repository ancestor |
| PHPDoctrineManagerProperty | Exact _em | Special repository property |
| PHPDoctrineStorageMethod | Exact persist, flush, remove | Manage first object, finish or record deletion |

The [method caller](../../../../scan/internal/langphp/call_methods.go)
keeps all seven earlier exits. In the [Doctrine reader](../../../../scan/internal/langphp/doctrine_sql.go),
skip disabled Symfony before any lookup. Classify a nonempty class
once with strings.ToLower. Preserve separators. Only EntityManager
and EntityManagerInterface take the [storage path](../../../../scan/internal/langphp/doctrine_storage.go).
Keep storage before method folding and repository overrides.
An exact match consumes the call even with no arguments. Persist
manages the first object when eligible. Keep its fields, aliases
and earlier writes. Flush has no such effect. Remove asks for the
existing delete record on the first argument. Preserve the subject
and call span. No change to the named file operation called remove.

For other calls retain the binding, declared repository and local
override decisions. Only the opaque fallback takes its handle from
the actual class. A repository binding can exist with an unrelated
declaration. A finder on either entity manager class still uses
the class argument before considering a repository binding.
Pass the routing decision, actual entity-manager flag and any
confirmed repository declaration down the existing call. Compute
ancestry once for this dispatch. The presence of a declaration
alone does not prove it is a repository. Keep
the original entity, criteria, argument order and subject recording.
Do not store the lookup result in a PHP value or a process cache.

Resolve the first named base in its own module through the existing
depth limit. At a property preserve all earlier exits in the
[property reader](../../../../scan/internal/langphp/class_index.go).
Check _em only on this and only for a repository. Otherwise the first
declaration wins even without a usable type. Trim one optional question
mark and qualify at the type position in its declaration. Preserve
the qualified spelling of a connection. Use the connection answer already obtained for that property.
Keep sink evidence first
and server evidence at the declaring property second. Keep both
fixed output class spellings exactly, including case.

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

1. Before changing the reader, pin 17 places and 17 literals across
   13 spellings including two fixed outputs. Preserve four unrelated
   remove checks at two declarations. Exercise filesystem, scoped
   File, file function, read and write, cache and uncalled selection.
   Recount exact places, rows, tags, keys and the sorted fixture.
   Expect 82 tables and 768 keys to become 86 and 779. PHP moves
   from 1,719 words at 7,445 places to 1,707 at 7,425. Two scoped
   reasons for the other remove operation bring 549 reasons to 551.
   Reverse the exact change, including the location of each key.
   Replacing doctrineHandle also removes three local handle strings
   from that function. They still occur elsewhere. The sink_binding
   site moves to doctrineBoundReceiver. In all, 21 places leave and
   one appears.
   Run `TestDoctrineReceiverOtherRemove`, `TestFunctionRoots`,
   `TestPHPDoctrineReceivers`, `TestDeclaredFactsCount`,
   `TestDeclaredCategories` and `TestDoctrineReceiverCoverage`.
   Confirm no allocation for the folded lookup and all declared keys.
2. Cover all classes, memberships, misses, mixed case, leading
   separators, alternate bindings, local overrides, inherited and
   unrelated declarations. Check the fifth and sixth ancestor edges,
   property depths four and five, aliases, optional types and shadowing.
   Verify emitted class, binding, evidence order and spans. A stored
   manager and the fallback can issue the same class from different
   positions. Verify the earlier position. Check the entity cached
   under the declaring repository and its absence for a manager
   or unrelated declaration, even with the same returned object.
   Start with independent examples on the unmodified reader, twice
   in separate processes. Compare every name and occurrence on the
   new reader. Change only the adapters that must follow signatures.
   Use `TestDoctrineReceiverHandles`, `TestDoctrineReceiverDispatch`,
   `TestDoctrineReceiverBases`, `TestDoctrineReceiverProperties`,
   `TestDoctrineReceiverPropertyOrder`, `TestDoctrineReceiverFind`
   and `TestDoctrineReceiverOverrides`. Keep `TestDoctrineFinderOffset`,
   `TestDoctrineFinderRepository`, `TestDoctrineORMReceivers`,
   `TestDoctrineSetterReceivers` and `TestDoctrineDBALReceivers`.
3. Exercise exact and mixed-case storage methods with zero, one and
   two arguments. Observe the stored object by ID, preserved fields
   and writes by value, and which delete subject changes. Check calls with no
   effect separately. Exchange equal-return actions, change receiver
   priority and move the depth boundary on both readers. Predict the
   exact failed and unchanged cases first.
   Run `TestDoctrineReceiverStorage`, `TestDoctrineReceiverAliases`,
   `TestDoctrineStorage`, `TestDoctrineSQL` and `TestAccountEnumeration`.
   Observe a class and binding that disagree. A finder on an actual
   manager can still take the second argument with the same returned
   Page as a repository taking the first one. Check that difference
   and the recorded argument order separately.
4. Compare ordered calls and actual reads outside timing, including
   misses and discarded work. Compare both original steps as one
   operation against the combined caller. Measure direct membership,
   whole callers, properties, the focused project and the 52 approved
   projects. Use warm balanced orders, repeats and same-build controls.
   Check equal mode and bytes, elapsed time, CPU, allocations and work.
   Investigate increases and keep the simpler comparable path.
   Use `BenchmarkDoctrineReceiverHandle`, `BenchmarkDoctrineReceiverCall`,
   `BenchmarkDoctrineReceiverCaller` and `BenchmarkDoctrineReceiverProperty`.
   Record project visits before choosing the focused project. Account
   for the saved classifications and ancestry work. Confirm the
   actual reads with an extra unused lookup on an untimed build.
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
| `.zazz/specifications/initiatives/scan-declared-facts/71-php-doctrine-receivers.md` | Add | Define the four roles and their checks |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modify | Explain the two continuing uses of remove for file operations |
| `scan/internal/analysispacks/declared_facts_php.go` | Modify | Own class names, special property, storage methods and fixed results |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Modify | Check each answer, near misses and allocation counts |
| `scan/internal/analysispacks/declared_facts_test.go` | Modify | Check the four new row counts |
| `scan/internal/langphp/call_methods.go` | Modify | Enter storage and SQL together after the existing earlier decisions |
| `scan/internal/langphp/doctrine_sql.go` | Modify | Resolve the actual class, binding, ancestry and property evidence |
| `scan/internal/langphp/doctrine_storage.go` | Modify | Apply the original storage operation and finder precedence |
| `scan/internal/langphp/declared_doctrine_orm_test.go` | Modify | Pass the registry decision to the ORM caller |
| `scan/internal/langphp/declared_doctrine_setters_test.go` | Modify | Pass the original binding to the ORM caller |
| `scan/internal/langphp/declared_doctrine_receiver_test.go` | Add | Compare emitted values, storage effects and priority on both readers |
| `scan/internal/langphp/declared_doctrine_receiver_bench_test.go` | Add | Measure class lookup, combined call and both enclosing callers |
| `scan/internal/langphp/declared_doctrine_receiver_coverage_test.go` | Add | Compare actual registered names with independent cases |

## Delivery

Estimate fifteen counted files and one scoped fixture. Four documents,
three pack files, three reader files, two caller tests and three new
reader test files. Standard review of receiver precedence, alias
effects and emitted evidence. No migrations. Revert together.

Stop for a changed comparison, inventory mismatch, behavioral
difference or unexplained increase. Recheck ownership and the actual
parent, explain and resolve differences and repeat the affected
checks before resuming. Michael decides scope or acceptance changes.

## Open questions

No new category. Preserve the separate plan for item 27 and the
holds on #921 and Track 2.

## Implementation and review change log

- 2026-12-31 · Planned four receiver and storage roles.
- 2026-12-31 · Independent review separated manager eligibility from
  dispatch and identified the original two-step measurement boundary.
- 2026-12-31 · Repinned to [#1054](https://github.com/zazzcode/zazzles/pull/1054)
  at `c3e69a7b5`. Include cases combining a manager class with a
  repository binding and a separate declaration. Check fieldless
  objects and the earlier selection by words.
- 2026-12-31 · Corrected the place count after a fresh source
  comparison. Added the equal-result repository and manager cases
  and checks for the complete earlier write and field mapping.
- 2026-12-31 · Repinned to the integrated PHP parent at `b682cee91`.
  Recheck the reader examples on this parent and account for both
  merged JavaScript roles in the starting inventory.
