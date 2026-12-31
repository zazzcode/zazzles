# 30 — PHP array and file predicates

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

The PHP reader spells one array function in eight places, including a regular
expression. A maintainer can miss a consumer when changing a name. Give each of
six predicates a single spelling in the [existing PHP tables](28-php-builtins.md).
Preserve what every caller does with a match. Michael owns the project and this
deliverable. This is T1-4 of Declared facts. No milestone or separate feature
applies. The only prerequisite is merged [#956](https://github.com/zazzcode/zazzles/pull/956).

## Inventory at `7fe69786c`

Search each spelling case insensitively as a substring in non-test Go files under
`scan/internal/langphp` and `scan/internal/parse`. The shared helpers have no hits.
All paths in the table are relative to the PHP reader.

| Name | Existing consumers |
| --- | --- |
| `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` | One arm in `calls.go` records a non-content result and transfer. No other consumer opts in. |
| `array_key_exists` | The same result in a second arm in `calls.go`. Included in `log_content.go` and `deserialization_guards.go`. Absent from the Twig text set. |
| `in_array` | That second arm, `log_content.go` and `twig_given.go`. Also in `guards.go`, `authorization_guards.go`, `mass_assignment.go` and twice in `upload.go` (a regular expression and a call comparison). Two comments refer to the same name in `guards.go` and `mass_assignment.go`. |

## Files and implementation

- Extend `PHPValidators` in `scan/internal/analysispacks/declared_facts_php.go`.
  The array membership key also supplies the spelling for direct comparisons
  and the expression compiled at startup. Keep the four file rows empty.
  In `declared_facts_test.go` change just the expected validator count from 5 to 11.
- In the eight reader files above, reuse the existing startup indexes and
  per-consumer flags. The reader still owns case, qualification, shadowing,
  argument counts, control flow and evidence. Keep the adjacent names and all
  saved words unchanged. No new per-call lookups, allocations or name lists.
- Add `scan/internal/langphp/declared_predicates_test.go` on the original reader.
  In the same package, `declared_key_membership_test.go` checks membership
  around a property write against both versions of the reader.
  Register this contract in the plan and both indexes linked above.
- Explain [why and how the tables work](../../../architecture/analysis-packs.md#declared-facts)
  and link to that explanation from the [reader guide](../../../architecture/README.md#changing-a-language-reader-or-analyzer).

Follow [design principles](../../../standards/design-principles.md),
[testing](../../../standards/testing.md), the [shared lookup](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup)
and the [scoped check](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word).
Other PHP calls, name resolution changes and Track 2 stay separate.

## Acceptance and review

1. Run the new tests on the original reader before the move. Pin all six results,
   their transfers, the independent consumer subsets and the spelling and arity
   rules for membership. Run the same tests unchanged afterwards.
2. Use the [owner's Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Compare every in-worktree PHP fixture report in equal mode and byte for byte.
   The fixtures cover fewer combinations than the external sample projects.
   Keep the architecture golden and scoped reader names check unchanged.
3. Check the word inventory, unique names, zero allocations and both ordinary and
   race tests for the affected packages. Compare alternating runs on the same
   inputs. Build, vet and check the documentation. Record results in the run log.
4. Review the six keys against all consumers, including the regular expression.
   A change to output, consumer membership or a repeatable slowdown requires
   investigation before delivery. Use independent review on the draft PR.

## Implementation and review change log

The initial inventory includes the expression inside the upload reader.
Searching only whole string literals would miss that use. The existing
operation descriptions in `analysispacks` stay separate from reader keys.

On 2026-12-29 Michael requested an explanation of the maintenance problem
and implementation in the architecture documents. The two guide edits
explain how a maintainer can trace each name and its uses.

[Pass 1 of #963](https://github.com/zazzcode/zazzles/pull/963#issuecomment-8201114269) identified a missing
case for key membership. The branch and upload tests did not exercise that
consumer. Five cases now check the guard kind and source for a literal list,
the optional third argument, qualification and case, a variable list and a
different function. They passed twice on the original production files at
`f74375dec` using a Go overlay and twice unchanged on the new reader. This
brings the file count to 18. The history now links to the review.
