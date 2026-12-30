# 35 — PHP content effects

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

The PHP reader repeats five function names in nine places outside the
catalog in `scan/internal/analysispacks/php_effects.go`. A summary can
accept fewer arguments than the ordinary call. A shared list that lost
that distinction would change behavior.

Michael owns the project and this deliverable. This is one independent
T1-4 PR to `stage` after [contract 30](30-php-predicates.md). The catalog and
call index already exist on that base. No milestone or separate feature
applies. Preserve matching, argument bounds, binding, mutation, dependencies,
evidence and report bytes. Keep the rows unverified. Other functions, the
embedded list of PHP functions, model work and behavior changes are out of scope.

## Inventory at `6a8ba1cf4`

The [proposal](../../../proposals/unread-code-facts-implementation.md#moving-a-name-out-of-a-reader) counted
four of the six content functions toward its estimate of 33. All six share
one catalog. Keep the two other entries there and retain their distinct effects.
Look for all six names across the production Go files of `scan/internal/langphp`
and `scan/internal/parse`, including patterns and multiline strings.

| Key | Ordinary call arity | Helper summary arity | Other occurrences in the PHP reader |
| --- | --- | --- | --- |
| `array_shift` | 1 | Absent | None. Only this row mutates argument zero. |
| `json_decode` | 1–4 | 1–4 | Special case in `calls.go` before the ordinary effect |
| `base64_decode` | 1–2 | 1 | `deserialization.go` |
| `base64_encode` | 1 | 1 | `recovery_delivery.go` |
| `addslashes` | 1 | 1 | Text set in `twig_given.go` |
| `strrpos` | 2–3 | 2–3 | None outside the helper summaries |

`summary_witness.go` owns the five helper matches. There are no matching
names in shared parsing. `php_builtins.txt` already lists all six for a
different purpose and stays separate.

## Implementation decisions

1. Preserve one catalog. In `scan/internal/analysispacks`, express the
   switch in `php_effects.go` as six rows of its existing `PHPContentEffect`
   type. Register that data once as `PHPContentEffects` in
   `declared_facts_php.go`. Keep the argument index, mutation flag and
   ordinary bounds intact. Record the summary bounds separately.
2. Follow the [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
   A content effect describes how a call retains argument dependencies
   and whether it changes an argument. The effect crosses families. Use
   `content_effect` in `declared_facts.go` and show this definition in the PR.
3. In the five reader files above, use the shared keys or the existing
   [startup index](28-php-builtins.md). Reuse the lookup in `callValues`
   at the original fallback site. A separate probe on every call would
   cost a second map read. Keep binding, the earlier JSON case and all
   decisions about actual arguments in the reader. Keep the existing
   Twig membership and helper bounds independent of the ordinary limits.
4. Update the plan, both indexes and the [architecture](../../../architecture/analysis-packs.md#declared-facts).
   Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_effects_test.go` in the PHP reader before changing product
   code. Run `TestPHPDeclaredEffect.*` and the existing effect and mutation
   tests twice on the base and unchanged on the move. Verify the six names,
   misses, bounds, dependencies and transfers, the unary subset, case,
   qualification, local declarations and Twig membership.
2. Implement the catalog and consumers. Extend `TestDeclaredFactsCount` in
   `declared_facts_test.go` to require six rows and reject family collisions
   for the new category. Preserve every existing count and adapter check.
   Extend `TestPHPBuiltinNames` in `declared_facts_php_test.go` and check
   that hits and misses allocate nothing. Run `TestReaderNames` and compare
   remaining words with the original inventory.
3. Use the [owner's Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and identical bytes from `TestCompareApplications`
   across all PHP, JavaScript and Python fixture projects in this checkout.
   Keep the `TestArchitectureBaseline` golden unchanged. Alternate warmed
   builds and benchmark the changed reader on hits and misses. The fixture
   evidence covers no external applications.
4. Check formatting, both builds, vet, documentation, size, full ordinary
   tests, affected race tests and the CLI names and architecture tests
   under race. Investigate any difference or repeated slowdown before
   delivery. Stop for changes of scope. No open questions at start.

## Delivery

Implement this contract from the assigned checkout root. Read the latest
local initiative run log first and append the baseline, commands, timings
and reviews there. Push only this feature branch. Open one draft following
the [review process](../../../standards/pr-process.md#review-passes-run-in-series).
Ready requires all four checks above, resolved findings, independent serial
reviews, green CI on the submitted head and a clean comparison. Michael
retains approval and merge.

## Implementation and review change log

After the numeric and digest tables merged, repeated measurements showed a
higher cost for helper lookups. The startup index now copies the two summary
bounds from the content row. The summary reads them directly and the ordinary
call still uses the original row. The catalog remains the only place to edit
the bounds. The contract and acceptance criteria are unchanged.
