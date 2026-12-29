# 33 — PHP numeric results

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

The PHP reader repeats six builtin names across six files. A conversion
uses only the first argument. For a length or count the reader keeps the
dependencies of all arguments. Treating either as a boolean guard
would misdescribe its effect. Put each spelling in one place and preserve
the distinction, including today's differences in case and binding.

Michael owns the project and deliverable. This is T1-4 after merged
[#963](https://github.com/zazzcode/zazzles/pull/963). No milestone or separate
feature applies. Other builtins, framework methods, Track 2, model requests
and changes to output are outside this slice.

## Inventory at `5041bf753`

Search for all six names in the non-test Go files of `scan/internal/langphp`
and `scan/internal/parse`, including patterns and groups in longer strings.
The following files are in the PHP reader unless stated otherwise.

| Key | Existing uses |
| --- | --- |
| `intval` | `calls.go` converts argument one. `summary_witness.go` accepts a unary helper. `sql_facts.go` lists the plain call and matches the unary native call. |
| `floatval`, `doubleval` | Same conversion and helper behavior. Neither belongs to the latter two SQL sets. |
| `count` | `calls.go` records a non-content result and `log_content.go` accepts it. `resultTest` in `account_enumeration.go` recognizes the unary function. |
| `sizeof` | Same call and logging behavior. Absent from `resultTest` and unary helpers. |
| `strlen` | Same call and logging behavior. Also a unary helper. Absent from `resultTest`. |

In addition, `phpTextFunctions` in `twig_given.go` lists exactly `intval`,
`count` and `strlen` of the six in its multiline string. Record this subset
with a `TwigText` field when building the existing text index at startup.

Four other PHP matches of `count` refer to a Doctrine method in
`phpFlow.lookupCriteria` in `account_enumeration.go`, `doctrineFinderName` in
`doctrine_sql.go` and twice in `phpFlow.doctrineFinder` in `doctrine_storage.go`.
Keep those separate. The Prisma pattern in `parse/stored_census.go` also
uses the word inside a longer expression. A SQL example in a comment in
`sql_fragment.go` names an aggregate. Neither is a PHP builtin.

## Implementation

- Add `PHPNumberResults` to `scan/internal/analysispacks/declared_facts_php.go`.
  Rows distinguish a length from a conversion and record unary helper membership.
  Use the integer key for both SQL checks and the count key in `resultTest`.
- Follow the [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
  **A numeric result is a call the reader treats as returning a number through
  conversion, counting or measurement.** This describes a return value across
  families. Introduce `TagNumericResult` in `declared_facts.go` and show the
  definition in the PR. The count test admits only this additional category,
  checks for collisions and retains the adapter checks for every family.
- For calls, logging and summaries extend the one startup index of
  [contract 28](28-php-builtins.md). Keep one lookup each in call dispatch,
  unary summaries and logging. Preserve the current predicate logging subset.
  Keep binding and evidence in the reader. Follow the
  [shared design](../../../architecture/analysis-packs.md#declared-facts),
  [design principles](../../../standards/design-principles.md) and
  [testing standard](../../../standards/testing.md).
- Register the contract in the plan and both indexes above. Under
  [contract 22](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word),
  list each Doctrine declaration in the CLI fixture of other meanings. Two
  matches in the same declaration share one exception.

## Acceptance and review

1. Before changing production code add `declared_numbers_test.go` in the PHP
   reader. Run `TestPHPDeclaredNumbers` and its companion cases twice against
   the original reader and unchanged afterward. Pin the six results, transfers,
   unary arity, logging, SQL, Twig and count subsets. Check which arguments contribute,
   empty calls, qualification, case and local names. Keep the original behavior
   even where two consumers take different decisions.
2. In `declared_facts_php_test.go`, extend `TestPHPBuiltinNames` to include
   the six new keys. Check lookup hits and misses for zero allocations.
   `TestDeclaredFactsCount` in `declared_facts_test.go` must show exactly one
   new table with six rows. Run `TestReaderNames` and record remaining words.
3. Use the [owner's Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Run `TestCompareApplications` in equal mode and compare report bytes for all
   in-worktree fixtures. Run `TestArchitectureBaseline` without changing the
   golden. Compare alternating timings with identical inputs. The fixture
   comparison does not establish equality on the external samples.
4. Check both builds, vet, documentation, ordinary tests and affected race
   tests. Record commands and counts in the run log. Review the tag, all
   subsets, equal outputs, lookup costs and timings independently on the draft.
   Investigate any output difference or repeatable slowdown before delivery.

## Implementation and review change log

The inventory distinguishes the builtin from the Doctrine method and the
Prisma expression. Only the bare function belongs to this table.

`TestReaderNames` caught three keys in the multiline Twig list missed in the
first inventory. `TestPHPDeclaredNumberTwig` checks all six keys and adjacent
names against the original production files via a Go overlay and again after
the move. The architecture guide explains the distinction between a family
tag and a result category. These two files bring the count from 14 to 16
plus the CLI fixture.
