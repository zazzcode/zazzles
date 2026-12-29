# 28 — PHP process calls, output transforms and validators

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Why we need this

A maintainer changing the spelling of a PHP encoder has to find it in the call reader,
the helper summary and a separate list for Twig. A validator can appear in four places
with a different meaning in each. Put the facts beside the name and keep those
differences visible. Moving an entry must leave every saved byte unchanged.

Michael owns the project and this deliverable. No milestone applies. This is the first
part of T1-4. The remaining builtins stay in the [roadmap](implementation-plan.md#track-1--the-roadmap).
The PHP name resolution issue and all changes of behavior stay separate.

## Inventory and boundary

At `8a5a2a61b`, search for each name below in the non-test Go files in
`scan/internal/langphp` and `scan/internal/parse`, including words in longer strings.
The names in each line of this table share the stated uses. Files are in the PHP
reader. There are no matches to move in the shared helpers.

| Names | Where the reader uses them |
| --- | --- |
| `system`, `exec`, `shell_exec`, `passthru` | Keys and values in `command.go`, read in `calls.go` and `function_danger.go`. Both switches in `summary_witness.go`. Backticks in `flow.go` use the third name. |
| `popen`, `proc_open` | Same keys and values, same two readers, absent from both summary switches |
| `htmlspecialchars`, `htmlentities` | `calls.go` saves the flags gap. Also in `summary_witness.go` and `twig_given.go` |
| `urlencode`, `rawurlencode` | Same three files, with an extra transfer in the first and no flags gap |
| `strip_tags` | Same three files, with neither extra step |
| `escapeshellarg`, `escapeshellcmd` | `calls.go`, `summary_witness.go` and a shared reason in `command.go` |
| `is_numeric`, `ctype_digit` | `calls.go` and `guards.go` with different guard labels. Only the first appears in `log_content.go` and `twig_given.go` |
| `is_int`, `is_string`, `is_array` | `calls.go` and `log_content.go`. Only the latter two appear in `deserialization_guards.go` and `twig_given.go` |

The word `exec` also names a database method in `plainSQLCall` and
`phpFlow.methodCall`, a method in the startup index `phpDangerousNames` and
a SQL keyword in `phpStatementWord`. Keep the method checks and the keyword as
distinct meanings. The index already receives this spelling from the process table.
Keep the names test scoped as in [contract 22](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word).
Only literal collisions that remain need a line in its data file.

## Files in scope

The reader paths below are relative to `scan/internal/langphp/`. The table
paths are relative to `scan/internal/analysispacks/`.

| Area | Change | Files and purpose |
| --- | --- | --- |
| Tables | New | `declared_facts_php.go` owns the rows. `declared_facts_php_test.go` checks their disjoint names and allocation cost. |
| Tables | Modified | `declared_facts.go` adds the validation tag. `declared_facts_test.go` adds the table counts and preserves every existing count. |
| Reader | New | `declared_builtins_test.go` pins the original reader behavior before the move. |
| Reader | Modified | `calls.go`, `command.go`, `flow.go`, `function_danger.go` and `summary_witness.go` use the process and transform facts and preserve summary membership. |
| Reader | Modified | `guards.go`, `values.go`, `log_content.go`, `deserialization_guards.go` and `twig_given.go` use the shared label and consumer subsets from the inventory. |
| CLI | Modified | `scan/cli/testdata/reader-names-other-meanings.txt` identifies the database uses above. The names test itself stays unchanged. |
| Specifications | New | This contract, `.zazz/specifications/initiatives/scan-declared-facts/28-php-builtins.md`, records the boundary and checks. |
| Specifications | Modified | The [plan](implementation-plan.md), [initiative index](index.md) and [history](../../index.md) register the slice and current decisions. |

## Implementation and invariants

Read [the design principles](../../../standards/design-principles.md),
[the general rule](../../../standards/general-detection.md),
[testing](../../../standards/testing.md) and
[the shared types](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup).
Use the existing `declare` helper in `declared_facts.go` to register the new PHP tables.
Add the existing family `validation` to the tags. Keep operation membership and
unary summary support distinct. Store the saved words, evidence, extra steps and
validator flags with their names. Keep the backtick spelling and the reason naming
both quoting functions tied to the row keys. Keep the numeric guard label shared
with `values.go`.

The reader still owns syntax, spelling normalization, shadowing, argument counts
and order. Do not unify those checks across consumers. Keep the existing behavior
of zero arguments, the separate language constructs, all other switch arms and
earlier returns. No new status, verification claim, dependency or model request.
Build static indexes once. A lookup may not allocate or enumerate names.
Do not add a second list of the moved names in the reader.

## Acceptance and review

1. Before product edits, run the new reader checks covering the inventory, including
   absent names, on the unchanged reader. Preserve their assertions on the new code.
   Record fixture report digests and the reader word list locally.
2. Check the four table sizes with additive entries in `TestDeclaredFactsCount`.
   Check hits and misses, zero allocations and the unchanged `TestReaderNames`.
   Compare the cost of lookups on representative names. Keep existing scanner
   expectations, golden files, test selection and thresholds unchanged.
3. Run `TestArchitectureBaseline` and `TestCompareApplications` with equality
   required on the in-worktree PHP test projects. Compare the files byte for byte.
   Together with the per-name checks these are the [owner-approved equality
   checks for this slice](https://github.com/zazzcode/zazzles/pull/956#issuecomment-8198243275).
   External applications are outside this comparison. Run the affected packages under race
   and ordinary tests, build, vet and check the documentation.
4. Record commands and results in the initiative run log. Review the saved words,
   every consumer and every spelling left in the reader independently before
   publication. Stop on changed output, an unexplained failure or a required
   change to an existing scanner expectation. Only the owner merges.

## Implementation and review change log

Initial scope follows the owner's timing-first instruction and the request to
centralize validator and sanitizer names. The matching pair of shell functions
moves together because both feed the same saved reason.

The first version looked in each applicable table on every helper call. The
benchmark showed the cost of repeated misses. The reader now builds one index
of the disjoint names for calls and summaries during initialization.
`TestPHPBuiltinNames` rejects an overlap before a new category can overwrite
another. The Twig reader derives its text set once. The other consumers use
the validator table directly. The only remaining matches in the names test
are the database meanings listed in the inventory.

On 2026-12-29 the owner accepted the in-worktree evidence for this slice.
Pass 1 clarified the file inventory, documented the exported tables and put
the dated lists in order. These changes leave all row values and tests intact.
