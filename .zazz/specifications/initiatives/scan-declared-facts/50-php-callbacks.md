# 50 — PHP callback names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

A function can take another function to call. A route registration and a
call such as `array_map` can both take a closure. The existing PHP reader
uses a single set of function names to help distinguish them. Give those
names one owner and keep the original comparisons.

Michael owns the project and this T1-9 deliverable. One PR to `stage` keeps
the name set and its consumers reviewable together. No separate milestone
or feature applies. Start with the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design), [scoped check](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word)
and [architecture](../../../architecture/analysis-packs.md#declared-facts).
Verify the [standards index](../../../standards/index.yaml) for the paths below.

**Invariants.** Preserve normalization, membership, call shape, binding,
argument checks, evaluation order, evidence, requests and report bytes.
No new operations, language choice in shared code, policy changes,
changes to the embedded list, Twig work or edits to goldens or CI.

## Inventory at `1977031a2`

The single positive case of `phpLanguageCallback` in
`scan/internal/langphp/function_uses.go` has 37 distinct keys.

| Group | Keys |
| --- | --- |
| Array operations | `array_map`, `array_filter`, `array_walk`, `array_walk_recursive`, `array_reduce`, `array_find`, `array_find_key`, `array_any`, `array_all` |
| Sorting and comparison | `usort`, `uasort`, `uksort`, `array_diff_ukey`, `array_udiff`, `array_udiff_assoc`, `array_udiff_uassoc`, `array_diff_uassoc`, `array_uintersect`, `array_uintersect_assoc`, `array_uintersect_uassoc`, `array_intersect_uassoc`, `array_intersect_ukey` |
| Invocation | `call_user_func`, `call_user_func_array`, `forward_static_call`, `forward_static_call_array`, `iterator_apply` |
| Replacement | `preg_replace_callback`, `preg_replace_callback_array`, `mb_ereg_replace_callback` |
| Output and registration | `ob_start`, `spl_autoload_register`, `register_shutdown_function`, `register_tick_function`, `set_error_handler`, `set_exception_handler`, `header_register_callback` |

Search the production reader, shared `parse` and `analysispacks` for every
spelling, including longer strings, patterns and lists. Only `call_user_func`
has a second literal, in `phpFlow.massAssignmentCall` in `mass_assignment.go`.
It checks that single function, builtin binding and argument count.
Using whole-table membership there would change behavior.

The examples in comments in `call_helpers.go`, `function_uses.go`,
`mass_assignment.go`, `named_operations.go` and `outside_entry.go` stay.
`php_builtins.txt` lists each key with parentheses for a separate purpose.
The substring in `unregister_tick_function` is a different name.
There is no competing PHP row or shared parser match.

## Decisions

1. The approved `callback` category means that the reader treats an
   operation as one that can invoke a supplied callable. It applies
   across families. Membership says nothing about the position of the
   callable, when it runs or whether the program calls a builtin.
2. In `scan/internal/analysispacks` register `phpCallbacks` in
   `declared_facts_php.go` with its category in `declared_facts.go`.
   Use a named empty row type. The table owns the spelling of each key
   as a constant. The PHP reader owns syntax and uses these strings as
   the labels of its original switch. A map read on every free function
   call proved slower in the isolated benchmark. Keep every row unverified.
3. In `phpLanguageCallback` trim one leading namespace separator, then
   lowercase as today. Preserve the checks at `phpFlow.call`,
   `phpCallbackOf` and `routeReader.call`. Keep the narrower comparison
   in `mass_assignment.go`. Do not add these rows to the ordinary call
   index. If a lookup proves slower, stop and review the cost before delivery.
4. Update the plan, both indexes and the architecture section linked above.
   Keep the [scoped names rules](20-python-command-calls.md#d-6--the-names-test)
   unchanged. The scoped PHP inventory fell from 1,861 to 1,824 words and
   from 7,659 to 7,621 places. Each key left the switch and the shared
   key left one additional place. No additions or changes to exceptions.
   The other four inventories stayed unchanged.

## Acceptance and test strategy

1. Add `declared_callbacks_test.go` to `langphp`. Run `TestPHPDeclaredCallbacks`
   twice on the original reader, then unchanged on the move. Pin the
   inventory above independently of the table, upper case, one leading
   separator, two separators, qualified names, a near miss, an unrelated
   name and empty input. Run `TestFunctionRootNamedCallback`, `TestGeneralRoutes`,
   `TestFunctionRoots`, `TestValueSetEarlier` and `TestMassAssignment` on both.
   In a separate original-reader case exercise `massAssignmentCall` with
   the same arguments passed to `call_user_func` and `call_user_func_array`.
   Only the former enters the dedicated branch. Check case, one leading
   separator, a shadowing declaration and too few arguments.
2. In `declared_facts_test.go` require the exact count and reject category
   collisions with a family. In `declared_facts_php_test.go` check disjoint
   keys, all 37 expected spellings independently of the table, and
   allocation-free hits and misses. These are additive inventory
   checks as in [contract 49](49-php-mysqli-calls.md). Keep all existing
   entries and expectations. Disclose both test edits in the PR.
   Verify `TestReaderNames.*` and compare the word lists against the parent.
3. Apply the [in-worktree evidence decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Run `TestArchitectureBaseline` unchanged and `TestCompareApplications`
   in equal mode plus direct byte comparison on the 25 PHP, 16 JavaScript
   and 11 Python projects. Compare warmed binaries in at least 24 alternating
   pairs on the predicate, enclosing calls and fixture workloads. Report
   paired changes, allocations and same-build controls for increases.
4. Check formatting, builds, vet, documentation, both size counts, full tests,
   affected race tests, CLI names and architecture under race and the
   separate non-race proofs. Keep existing test selection and time limits.

## Execution and delivery

Read and append to the local initiative run log under the
[execution standard](../../../standards/agent-execution.md#execution-records).
Work only in the assigned checkout. After independent contract review and
the owner decision, run criterion 1 on the original reader first. Then
declare the rows, change the two consumers and verify criteria 1–4.
Record the commands, scope, differences, controls and review outcomes.
Stop for changed behavior, unresolved timing changes or a change in scope.

**Implementation prompt.** Follow this specification in order. The lead
coordinates all edits and fresh independent verification. Push only the
planned feature branch. Open one draft under the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
The lead marks Ready and verifies it on GitHub only after all criteria,
reviews, decisions, CI and the comparison pass. Michael approves and merges.

## Open questions

None. Michael approved decision 1 on 2026-12-30.

## Implementation and review change log

2026-12-30 · Independent contract review identified a coverage gap in
criterion 1. Added a direct comparison for the single-function consumer
and existing free-function closure cases. Clarified additive test scope.

2026-12-30 · Owner approved the category as proposed. Implementation can proceed with the original parity checks.

2026-12-30 · The first timing comparison found an extra cost for direct
map reads. Decision 2 now retains the compiled switch with table keys,
as in [contract 47](47-php-string-calls.md). Check that reversing the
substitutions restores both files and compare both builds again.

2026-12-30 · [Pass one](https://github.com/zazzcode/zazzles/pull/1007#issuecomment-8233804232)
found no external use of the table variable. Keep it private. The row
type stays visible in the registry. Require a missing key to fail even
if another spelling replaces it and the total stays at 37. Keep the
reader tests runnable against the original production files.
