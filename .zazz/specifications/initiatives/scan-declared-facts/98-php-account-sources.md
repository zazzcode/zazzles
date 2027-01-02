# 98 — PHP account sources

[Declared facts](index.md) · [Plan](implementation-plan.md#parallel-preparation-for-track-1) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

The [PHP reader](../../../../scan/internal/langphp/recovery_delivery.go)
tests two lists in sequence. Three of those names occur again
when it reads the arguments. Put the nine spellings and their
selection in one place. Preserve binding, evaluation order,
results and report bytes.

Michael owns the project and this T1-9 change. Use one PR from
`scan-declared-facts-98-php-account-sources` to
`scan-declared-facts-97-js-path-operations` at
`dcb12b531`. When we chose [contract 97](97-js-path-operations.md)
as the parent, [#1096](https://github.com/zazzcode/zazzles/pull/1096)
was Ready for review and still unmerged into `stage`.
No separate issue or milestone applies.
Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema)
and [account precedent](72-php-mail-arguments.md#design).

## Design

Both lists answer the same question on the same key. Which
source does this builtin select? Use one `PHPSecretSources`
table under the existing `account` family. Like the mail reader,
use a named integer row, `PHPSecretSource`, with zero for a miss.
One membership flag would lose the distinction between results.
Keeping two tables would repeat the lookup on the second arm
and on every miss.

| Original arm | Keys in original order | Argument rule |
| --- | --- | --- |
| First | `random_bytes`, `random_int`, `openssl_random_pseudo_bytes` | Byte count for the first and third, inclusive interval for the second |
| Second | `uniqid`, `mt_rand`, `rand`, `lcg_value`, `microtime`, `time` | None, keep the unknown count |

The sole [caller](../../../../scan/internal/langphp/calls.go)
passes evaluated arguments to `accountCall` before the diagnostic
and key checks. On the parent, the first letters of the keys
above start at byte offsets 2412, 2434, 2454 and 2526, 2542,
2559, 2573, 2592, 2611 in `recovery_delivery.go`, counting from
zero. The only call to `csprngBits` is in the first arm.
Its byte-count keys recur at 6410 and 6426 and its interval
key at 6575. Leave embedded catalog entries, operand labels,
time options, server fields and unrelated method and Twig
spellings alone.

In `accountCall` keep spread handling first. For function calls,
keep the single leading separator removal, lowercase conversion
and builtin check before `PHPSecretSources.Get(name)`. Pass the
row to `csprngBits` in the first arm so the reader still handles
literal arguments, bounds and rounding. Keep the second arm
distinct. Both set a fresh result using evidence from the whole
call. Keep mail after them, then the plain and digest calls and
the adjustment of nonfresh values. Preserve unknown names,
local definitions, qualification, member calls and static calls.

Only `langphp` reads the syntax. The table adds
[registration data](implementation-plan.md#language-specific-conditionals-in-shared-code).
The pipeline still passes the reader's `*analysis.AnalysisReport`
with its `[]analysis.CandidateUse` to `parse.Assemble`. No shared
decision, saved spelling, parser, builtin catalog, Twig support,
model request or classification changes.

## Checks

1. Independently verify both lists and every caller on the parent.
   Account for all twelve literal positions, including the three
   in the argument helper. Check patterns, combined words and
   shared parsing separately. Verify the inverse change byte for
   byte. Keep all scoped explanations and goldens unchanged.
2. Run `TestPHPAccountSource` on synthetic calls for all nine keys,
   argument boundaries, mixed case, qualification, local binding,
   misses and adjacent branches. Assert the selected result,
   count and original evidence. Cover zero, missing, named and
   spread arguments, singleton and reversed intervals and rounding.
   A local call returns the prior value untouched. An unknown
   unshadowed function adjusts a copy, clearing encoding and count.
   A fresh result replaces the prior source. Keep the original
   intact in all cases. Include mail and digest controls and
   repeat `TestRecoveryEntropy`, `TestRecoveryDelivery` and
   `TestRecoveryDeliveryTransfer` on both versions.
   Derive the identities independently. Require two complete runs
   without skips on each reader. Use scratch controls for a swap,
   omission, stale spelling and a neighboring result.
3. Require exact keys and values and allocation-free hits and
   misses in `TestPHPAccountSourceLookup`. Add only the nine-row
   table to `TestDeclaredFactsCount`. Run the [reader checks](../../../../scan/AGENTS.md#adding-or-reviewing-a-name)
   and `TestArchitectureBaseline`. From 116 tables and 1,020 entries,
   expect 117 and 1,029 with all 906 scoped reasons unchanged.
4. Require `TestCompareApplications` in equal mode and byte equality
   by project against the parent and cumulative start. Use all
   11 Python, 16 JS/TS and 25 PHP test projects. Compare ordered
   work independently. Count one original read per eligible call
   plus a second on each first-arm miss. Expect one new read
   per eligible call and none for locals or other call shapes.
   Check that an extra discarded read changes the trace. Measure `BenchmarkPHPAccountSource` and the
   warmed comparisons in balanced order with same-binary controls.
   Record elapsed and CPU time, startup and allocations. Investigate
   increases before proceeding.

## Files

Only these files may change. Paths in the initiative are relative to this page.

| Path | Change |
| --- | --- |
| `98-php-account-sources.md` | New contract |
| `index.md`, `implementation-plan.md`, `.zazz/specifications/index.md` | Link this move and its review boundary |
| `scan/internal/analysispacks/declared_facts_php.go` | Declare the table with the other PHP roles |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Add independent lookup checks |
| `scan/internal/analysispacks/declared_facts_test.go` | Add the registry count |
| `scan/internal/langphp/recovery_delivery.go` | Replace both maps and the repeated names |
| `scan/internal/langphp/declared_account_sources_test.go` | New reader cases |
| `scan/internal/langphp/declared_account_sources_bench_test.go` | New reader benchmark |

## Delivery

**Implementation prompt.** Use the assigned checkout. The lead
owns edits and the local run log. Obtain independent scope review,
commit the design, then commit tests and the benchmark before
changing production. Obtain a fresh original-reader check.
Complete the move as one unit because both arms use one lookup.
Expect ten counted files. Revert the PR together.

Stop for a conflicting edit, an unresolved slowdown, output drift
or a change to scope or acceptance. Resolve the cause or get the
owner's decision and repeat affected checks. Preserve existing
assertions, thresholds, standards, skills and CI. Keep contract 25,
item 27 and Track 2 separate. Require build, vet, ordinary and race
tests, documentation and size checks, green hosted checks and
[serial independent reviews](../../../standards/pr-process.md#review-passes-run-in-series)
with published outcomes before Ready. Michael approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Record the two original arms and their argument rules.
- 2027-01-01 · Update the parent and counts after the review of 97.
