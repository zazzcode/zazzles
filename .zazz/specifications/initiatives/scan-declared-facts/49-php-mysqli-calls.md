# 49 — PHP MySQLi function names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

Six PHP files spell procedural MySQLi names. One list needs only four
of the ten names. Copying the whole switch into it would change function
selection. Use a single key per name and preserve every subset and guard.

Michael owns this independent T1-9 PR to `stage`. The
[PHP startup list](28-php-builtins.md) exists on that base. No separate
milestone or feature applies. Preserve matching, capitalization, binding,
arity, arguments, evidence, report text and output. Keep all rows
unverified. The driver prefix, class and method names, other calls,
catalog prose, embedded builtin list and model work stay out of scope.

## Inventory at `6a8ba1cf4`

Read the production Go files of `scan/internal/langphp` and
`scan/internal/parse`, including multiline lists and patterns.
All ten keys have the prefix `mysqli_`. The table below omits that
prefix for readability.

| File and declaration | Suffixes | Literal uses |
| --- | --- | ---: |
| `calls.go`, `phpFlow.callValues` | `connect`, `query`, `real_query`, `multi_query`, `prepare`, `real_escape_string`, `fetch_assoc`, `fetch_array`, `fetch_row`, `fetch_object` | 15 |
| `function_danger.go`, `phpDangerousNames` | `query`, `real_query`, `multi_query`, `prepare` | 4 |
| `summary_witness.go`, `phpWitnessSinkFamily` and `phpWitnessBuiltin` | Same four, plus `real_escape_string` for the builtin bounds alone | 9 |
| `account_plain.go`, `plainSQLCall` | `query`, `real_query`, `prepare` | 3 |
| `sql_facts.go`, `phpPlainCalls`, `phpFlow.sqlOperandFacts` and `phpFlow.operandValue` | `real_escape_string`, `query`, `real_escape_string`, respectively | 3 |
| `configured_logging.go`, `phpFlow.phpConfigurationCall` | `connect` | 1 |

The 35 uses form 30 distinct declaration and word pairs. All are
PHP function spellings. Shared parsing has none. Keep the prefix in
`sql.go` and the operation description in the analysis pack catalog.

### Word comparison

The scoped PHP inventory drops from 1,903 words at 7,831 places to
1,893 at 7,801. All ten names leave the reader. No word enters, no
exception is needed and the four other inventories stay unchanged.

## Implementation decisions

1. Define one key constant for each name in
   `scan/internal/analysispacks/declared_facts_php.go`. Register the
   `PHPMySQLiCalls` table with the existing SQL family via `tagSQL`
   in `declared_facts.go`. This is registration data. No shared
   logic chooses a language. Follow the
   [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
2. Build the four entries in the function selection list from the
   `SelectFunction` flag at startup. Keep the other names in the
   multiline list. The other five files use key constants directly
   to avoid adding per-call lookups. Keep both comparisons with
   `mysqli_query` in the grouped arm. The original reader uses that
   same guard for all three names. Keep the different case handling
   and two-argument check of `plainSQLCall`.
3. Update the plan, both indexes and the
   [architecture](../../../architecture/analysis-packs.md#declared-facts).
   Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_mysqli_test.go` first. Run `TestPHPDeclaredMySQLi.*`
   with existing function selection, summary, SQL, binding and logging
   tests twice on the original reader and unchanged on the move. Pin
   all ten names, misses, qualification, case, startup membership,
   summary families and bounds, plain calls and argument selection.
   Reverse the substitutions and compare all six original files.
2. Require ten rows in `declared_facts_test.go`. Extend
   `TestPHPBuiltinNames` in `declared_facts_php_test.go` to check
   disjoint keys. Require zero allocations on hits and misses. Retain
   all earlier checks and compare scoped words before and after.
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
