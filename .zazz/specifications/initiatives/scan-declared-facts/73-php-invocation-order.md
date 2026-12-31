# 73 — PHP invocation order

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which method supplies the function when an object stands for a callable?
Keep the same method, receiver, source and search order. Move the three
names and their priority into the existing PHP declarations.

Michael owns this T1-9 change on
`scan-declared-facts-73-php-invocation-order` from
`scan-declared-facts-72-php-mail-arguments`,
[#1057](https://github.com/zazzcode/zazzles/pull/1057) at
`3db597d4f`. The [preceding change](72-php-mail-arguments.md)
shares the PHP declarations and inventory. Check the actual comparison
and trial merges in both orders. No issue or milestone.
Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Use Michael's approved [name_resolution](60-java-object-methods.md)
category for names that affect which definition a reference can select.
Here an object or a class name can supply one method as the function.
Operations that accept a callable and framework rules for exposing a
handler answer separate questions.

In the [PHP rows](../../../../scan/internal/analysispacks/declared_facts_php.go)
give each `PHPInvocationMethod` a zero-based position.

| Name | Position |
| --- | --- |
| `__invoke` | 0 |
| `handle` | 1 |
| `process` | 2 |

In [function_refs.go](../../../../scan/internal/langphp/function_refs.go)
build the existing ordered list at startup. The call to `Names`
returns a fresh slice sorted by spelling. Sort that slice by
position, reading two ranks per comparison. Avoid indexing a slice
with a declared value. A broken rank must fail the table test
without preventing the test binary from starting.
Keep a single list of keys. There is no per-call sort, table lookup
or registry walk. Check that the positions cover the list exactly.
The current names happen to sort into priority order.
Changing the priorities must change the order even when all keys stay.

Keep the existing loop in `invoked`. Finish the full search for one
name before trying the next. [Method resolution](../../../../scan/internal/langphp/class_index.go)
searches the class, used traits and parents, respecting existing
limits and any unresolved references. The declared method and its
module can come from a different file. The receiving class stays the
original class. Keep case folding and first declaration selection.

- `functionOf` can reach this list from object creation or bare text
  after named function resolution. Keep arrays, explicit method names,
  closures, references and other alternatives in their original order.
- [General route attributes](../../../../scan/internal/langphp/general_routes.go)
  try the class as a callable after collecting marked methods.
  Keep that search even if another method has a route or the class
  lacks a path. Keep which results are emitted and their order.
- The [configured controller](../../../../scan/internal/langphp/symfony_routes.go),
  [public attribute action](../../../../scan/internal/langphp/symfony_route_source.go)
  and [class or service reference](../../../../scan/internal/langphp/call_index.go)
  have narrower defaults or checks. They never ask for this ordered
  list. Keep the class hook check, class construction and shared
  description independent.

The PHP reader owns selection. [langphp.Run](../../../../scan/internal/langphp/modules.go)
returns a `*analysis.AnalysisReport` with
[Entries](../../../../scan/internal/analysis/analysis.go) of type
`[]analysis.EntryPoint`. The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
calls [langphp.RunWithRegistrations](../../../../scan/internal/langphp/registrations.go)
and sends the report to [parse.Assemble](../../../../scan/internal/parse/assemble.go).
It handles `parse.Registrations` separately.

## Checks

1. Pin the parent, trace definitions and references and repeat the
   inventory. Check whole, folded, partial, qualified, composed and
   suffix spellings and count each distinct source literal by package,
   file and byte offset. Verify repeated occurrences separately.
   Of nine whole places in PHP and shared parsing, move three keys
   alone. Keep five scoped PHP explanations and one shared explanation.
   Check removal of each reason separately, an extra whole use in a
   different declaration and controls at the same place and joined
   to other text. Only the different declaration should need another
   reason. Reverse the comparison. Expect 604 to 610 reasons,
   87 tables with 789 keys to 88 with 792, and 1,702 PHP words at
   7,415 places to 1,701 at 7,412.
2. Before moving names run independent `TestInvocationPriority`,
   `TestInvocationSource`, `TestInvocationReference` and
   `TestInvocationRoutes` twice on the original reader. Repeat on
   the new reader and compare every name, occurrence and result.
   Include `TestGeneralRoutes`, `TestGeneralRouteAttributes`,
   `TestTheHandlerOfACallWithNamedFunctionsPHP`, `TestFunctionRoots`
   and `TestFunctionRootNamedCallback` in both sets. Cover absent
   or nil classes, every subset, near misses, mixed case, declaration
   order, duplicate declarations, own and inherited methods,
   competing methods across classes and traits, and an unresolved
   search for an earlier name. Verify actual source file, method
   node and receiver. Use inert marker bodies. Exercise both
   `functionOf` paths separately, plus named-function precedence and
   an explicit method that would lose an ordered search.
   Verify a global function wins over a class only on the text path.
   Check `marked` with a class path, no path and an explicit method route.
   Verify actual handler, attribute origin, path, verb and order.
   Include two marked methods and a class path whose selected
   method comes from a trait in another file. Keep the class-only
   fallback distinct from the public marked-method filter.
3. Independently check the registered keys, exact positions, misses
   and zero allocation on lookup. Use `TestPHPInvocationMethods`,
   `TestDeclaredFactsCount` and `TestInvocationCoverage`. Compare
   registered keys and examples both ways. Exchange two positions in
   an overlay and verify the compiled order and selected function
   change even though membership passes. Check a collision with positions
   0, 0 and 2, then an out-of-range position with 0, 1 and 3.
   Check a deleted key separately. Change the observed method
   source or receiving class while keeping the selected name. Predict failing
   names and unaffected neighbors before each control, exercising
   corresponding changes on the original implementation.
4. Count ordered probes and early stops outside timing on both
   versions, including hidden work with no route. Distinguish
   startup reads from actual scan visits. Count method attempts
   separately from class searches. A nil class tries all three names
   without searching any class. Verify that an unused
   extra method search changes the trace even if results pass.
   Use `BenchmarkInvocationMethod` on the first, middle and last
   choices and misses. Include an enclosing path and allocation
   checks. Compare all 52 approved in-tree projects in equal mode
   and byte for byte. Record actual reach and a focused project if
   one exercises these decisions. Compare warm paired elapsed and
   CPU time in balanced order with a same-build control. Investigate
   increases and prefer simpler choices at comparable cost.
5. Run [verification](../../../../docs/contributing.md#verification),
   both size checks and test selection against the pinned parent.
   Include formatting, builds, vet, documentation, full offline
   checks and race tests for PHP and analysispacks. Run the scoped
   CLI race checks for `TestArchitectureBaseline`, `TestReaderNames`,
   `TestReaderNamesCollector`, `TestReaderNamesOfOneWord`,
   `TestReaderAsksOnlyItsOwnTables` and `TestRowsFileIsCompiled`.
   Run `TestNodeModuleCallShapes`, `TestOutputLibraryCallShapes`
   and `TestManyFunctions` separately without race. Confirm hosted
   checks.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modify | Link the change |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modify | List this contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modify | Record parent and scope |
| `.zazz/specifications/initiatives/scan-declared-facts/73-php-invocation-order.md` | Add | Define the role and checks |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modify | Explain six scoped uses |
| `scan/internal/analysispacks/declared_facts_php.go` | Modify | Declare the priority values |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Modify | Verify keys, values and allocations |
| `scan/internal/analysispacks/declared_facts_test.go` | Modify | Pin the table size |
| `scan/internal/langphp/function_refs.go` | Modify | Build the ordered names once |
| `scan/internal/langphp/declared_invocation_test.go` | Add | Check both original and changed readers |
| `scan/internal/langphp/declared_invocation_coverage_test.go` | Add | Compare the compiled priority and registration |
| `scan/internal/langphp/declared_invocation_bench_test.go` | Add | Measure direct and enclosing selections |

## Delivery

Eleven counted files and one fixture. Standard review of the order,
receiver identity, attribution and scoped reasons. Keep all typed
declarations in the existing PHP file. Revert the layer together.
No change to accepted names, syntax, categories, analysis rules,
report output or dependencies. Stop for changed behavior, a scope
conflict, unexpected comparison or unexplained cost. Michael decides
any change to scope or acceptance.

## Open questions

No open design decision. Keep item 27 separate.
Leave Track 2, #921, the report, CI, standards, skills and goldens alone.

## Change log

- 2026-12-31 · Proposed an explicit order on the three method names.
- 2026-12-31 · The independent design review confirmed the role and
  separated method attempts from class lookups, raw words from the
  filtered list and startup sorting from work on each call.
- 2026-12-31 · The out-of-range control stopped the first design
  during package initialization. Reuse the fresh slice and sort by
  priority at startup so the tests can identify the bad declaration.
