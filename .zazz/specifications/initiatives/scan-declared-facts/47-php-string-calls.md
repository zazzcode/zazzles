# 47 — PHP string calls with unknown effect

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

Six PHP names share a branch that treats the effect on every input as
unknown. Only one name also appears in the PHP text set for Twig and in
a second switch. Keep those readers in agreement on the spelling while
preserving the smaller sets.

Michael owns this independent T1-9 PR to `stage`. The
[PHP call index](28-php-builtins.md) is on that base. No separate milestone
or feature applies. Preserve matching, case, binding, argument handling,
dependencies, evidence and report bytes. Keep these rows unverified.
Other branches, changes to behavior, model work and the embedded list
of PHP builtins are out of scope.

## Inventory at `6a8ba1cf4`

Look for the six keys throughout the production Go files of
`scan/internal/langphp` and `scan/internal/parse`, including multiline
lists and patterns. All eight uses are in PHP.

| File and declaration | Keys |
| --- | --- |
| `calls.go`, `phpFlow.callValues` | `preg_replace`, `stristr`, `stripos`, `strpos`, `strstr`, `substr` |
| `twig_given.go`, `phpTextFunctions` | `substr` in the multiline list |
| `recovery_delivery.go`, `phpFlow.adjustSecret` | `substr` in a comparison |

No helper summary accepts any of the six. No exception in the names
fixture is needed. The two comments in `recovery_delivery.go` explain
what a call does and stay in place.

### Word comparison

The scoped PHP inventory drops from 1,903 to 1,897 distinct words and
from 7,831 to 7,823 places. The six keys above account for the whole
difference. No word entered and the other four inventories stayed
unchanged.

## Implementation decisions

1. Give each key one constant in
   `scan/internal/analysispacks/declared_facts_php.go`. Register
   `PHPUnknownStringEffects` with one flag, `TwigText`. Membership
   describes one effect on every argument. This differs from the
   separate group that treats the first argument specially.
2. Follow the [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
   A content effect describes how a call retains argument dependencies
   and whether it changes an argument. Register `content_effect` in
   `declared_facts.go` as data across families. There is no language
   choice in shared code. Show this definition to Michael in the PR.
3. Use the constants as the original case labels in both switches.
   Preserve the builtin check and the absence of an argument count
   test on the six-name branch. No extra lookup on ordinary calls.
   Because no helper summary needs a key, keep the six out of the
   shared call index. Read the flag when building the PHP text set
   for Twig at startup.
4. Update the plan, both indexes and the
   [architecture](../../../architecture/analysis-packs.md#declared-facts).
   Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_string_calls_test.go` before editing production code.
   Run `TestPHPDeclaredStringCall.*` and the existing summary, content
   and recovery tests twice on the original reader and unchanged on
   the move. Pin the six names, misses, empty and extra arguments,
   local declarations, case, qualification, dependency order, transfers
   and Twig membership. Compare both switches with the original source.
2. Require six new rows and guard against category collisions in
   `declared_facts_test.go`. Preserve every prior count and adapter
   check. In `declared_facts_php_test.go` check for disjoint names
   and zero allocations on hits and misses. Verify the scoped words
   before and after.
3. Follow the [owner's Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and identical bytes from `TestCompareApplications`
   across all PHP, JavaScript and Python fixture projects in this checkout.
   Keep the architecture golden unchanged. Alternate warmed builds and
   measure hits and misses. Investigate differences or repeated slowdowns.
4. Check formatting, builds, vet, documentation and size. Run full tests,
   affected race tests and CLI names and architecture under race. Stop
   for scope changes. No open question at start.

## Delivery

Use the assigned checkout root. Read the local initiative log first and
append the baseline, commands, timings and reviews. Push only this feature
branch. Open one draft under the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Require all checks above, resolved findings, independent serial reviews,
green CI on the submitted head and a clean comparison before Ready.
Michael retains approval and merge.

## Implementation and review change log

No changes recorded.
