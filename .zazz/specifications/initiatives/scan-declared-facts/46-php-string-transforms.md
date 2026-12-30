# 46 — PHP string transform names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

Five places in the PHP reader share function names. Copying the largest
list to the others would admit calls they do not handle. Move each spelling
once and keep the membership of each set.

Michael owns this independent T1-9 PR to `stage`. It uses the
[startup index](28-php-builtins.md) already on that branch. No separate
milestone or feature applies. Preserve spelling, binding, arity, argument
order, evidence, fallbacks and report bytes. Keep these rows unverified.
Other switch arms, Twig filters, the shared parser, the builtin inventory,
model work and behavior changes are out of scope.

## Inventory at `6a8ba1cf4`

Start with the largest shared arm of `phpFlow.callValues` in
`scan/internal/langphp/calls.go`. All twelve names take the same path
for an unshadowed builtin with at least one argument. The last two
columns refer to `phpWitnessBuiltin` in `summary_witness.go` and the
multiline `phpTextFunctions` set in `twig_given.go`.

| Names | Unary helper | PHP text function for Twig |
| --- | --- | --- |
| `strtoupper`, `strtolower`, `trim`, `ltrim`, `rtrim`, `ucfirst`, `ucwords`, `nl2br` | Yes | Yes |
| `strrev`, `stripslashes` | Yes | No |
| `number_format` | No | Yes |
| `strip_whitespace` | No | No |

Two narrower sets use just `trim` and `stripslashes` from this list.
They are `phpPlainCalls` in `sql_facts.go` and `phpDeserializationTransfer`
in `deserialization.go`. Preserve both comparisons, including the latter's
normalization.

The scoped inventory finds 42 declaration and word pairs across the PHP
and shared Go readers. Move 35. Keep `nl2br`, `number_format` and `trim`
in both `twigScope.apply` and `twigScope.callWrite`. Those six uses name
Twig filters. Keep `trim` in the mixed-language `parse.pathTransformKinds`
table pending T1-11. Record the seven uses with their meanings in
`scan/cli/testdata/reader-names-other-meanings.txt`.

### Word comparison

PHP goes from 1,903 words at 7,831 places to 1,894 at 7,796. Only the
three filter spellings above remain in the PHP reader. No word enters
the inventory. The four other inventories are unchanged.

## Implementation decisions

1. Declare `PHPStringTransforms` in `scan/internal/analysispacks/declared_facts_php.go`.
   Store two independent flags. Share the two narrower keys as constants.
   Keep the existing reader decisions in place. Use the
   [category rule](implementation-plan.md#the-tags-one-table-for-each-category)
   in `declared_facts.go`. A content effect describes how a call retains
   argument dependencies and whether it changes an argument. Register
   `content_effect` as data across families. No new language choice enters
   shared code. Include the definition for Michael in the PR.
2. Build membership in the existing call index at startup. A flag selects
   the same arm. Keep the first argument and treat later arguments as
   before. Avoid a second lookup per call. Build the PHP text set from its
   own flag. Leave unrelated names in each list intact.
3. Update the plan, both indexes and the
   [architecture](../../../architecture/analysis-packs.md#declared-facts).
   Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Before production edits run independent `TestPHPDeclaredString.*` cases
   in `declared_strings_test.go` twice. Rerun unchanged on the move. Pin
   every name and subset, extra and absent arguments, shadowing, case,
   qualification, misses, dependencies and evidence.
2. Extend `TestDeclaredFactsCount` in `declared_facts_test.go` with the
   twelve rows and a check against category collisions. Keep all existing
   family counts and adapter checks. In `declared_facts_php_test.go` check
   disjoint index keys and zero allocations on hits and misses. Compare
   scoped words before and after and check every remaining meaning.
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
