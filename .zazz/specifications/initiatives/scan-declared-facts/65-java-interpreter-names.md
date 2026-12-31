# 65 — Java interpreter names

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Preserve each answer of the existing Java argument reader. It remembers
an exact spelling and an option from two operands. Keep both positions,
the test of the following position and the exact record unchanged.
Move only the six names and the single option into Java declarations.
This T1-9 change belongs to Michael.

Plan branch `scan-declared-facts-65-java-interpreter-names` after
[64](64-java-implicit-types.md) at `80fef5629`. The dependency
`.zazz/specifications/initiatives/scan-declared-facts/64-java-implicit-types.md`
is unmerged at review ([#1044](https://github.com/zazzcode/zazzles/pull/1044),
Ready). Both changes use the same reader and declaration registry.
No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Use the existing command category. The [Java declarations](../../../../scan/internal/analysispacks/declared_facts_java.go)
hold one JavaInterpreter membership table with six exact names.
Keep one JavaInterpreterFlag string constant, shared by the comparison
and the label. The flag and its use are the same for every row.

| Key | Role |
| --- | --- |
| sh, bash | JavaInterpreter |
| /bin/sh, /bin/bash | JavaInterpreter |
| /usr/bin/sh, /usr/bin/bash | JavaInterpreter |

[commandInterpreter](../../../../scan/internal/langjava/command.go)
checks membership before reading the second constant. Keep the short
circuit and use the exact bytes in the first position for the label.
Keep one space before the flag. On a miss preserve every field already
present. Do not resolve names, normalize paths or compare basenames.
The caller commandOperands checks the position before asking. The
existing JavaCommandMethod role continues to answer a different
question about a method. Preserve all other literal uses, including
output words. Do not alter classification, output, examples or scope.

The syntax owner is `scan/internal/langjava`. The declaration in
`analysispacks` answers membership. Java writes the label and mode
to [`*analysis.CommandFacts`](../../../../scan/internal/analysis/command.go)
on [`analysis.CandidateUse.Command`](../../../../scan/internal/analysis/analysis.go).
It retains the ordered operands, paths and dependency slots.
[`parse.Assemble`](../../../../scan/internal/parse/assemble.go) combines
the uses in `*analysis.AnalysisReport`. The shared
[`judge`](../../../../scan/internal/judge/command.go) checks whether the
interpreter label is present. [`report`](../../../../scan/internal/report/command_findings.go)
can print the exact label. A different nonempty spelling would pass
the presence check and still change the report. Preserve both answers.
No change to shared types, language selection, judgment or reporting.
No dependency on another reader.

## Checks

1. Check definitions, references and every occurrence in the readers,
   the shared parser and the registry on the actual parent. Expect
   six exact keys and a flag in one function. Search the output suffix
   separately. The flag and label suffix share places for the flag
   and its partial c. Four paths also have a place without their
   leading slash. Check all 12 places, including the five partial
   ones. Keep the existing output mode in the reader. Reuse the
   option in the label. Keep the unrelated
   partial spelling in notPages. Expect 71 tables and 614 names to
   become 72 and 620, and Java to go from 315 words at 1,555 places
   to 308 at 1,543. Verify the original registered set, same category
   on the earlier method and a separate exact independent key set.
   Account for duplicates and restore the original reader exactly.
   Never weaken a scoped check or add exceptions.
   Use `gopls references -d` on the helper and both declarations,
   `TestDeclaredFactsCount` and `TestJavaInterpreterCoverage`.
   Compare `TestReaderNames` verbose counts and inspect `quotedWords`
   by package, file, declaration, word and whole flag. Diff the helper
   against the parent and reverse just that hunk for the file check.
2. Run original-reader tests first. Use inert values only.
   Check the return and the entire before and after record for each
   spelling, misses of the same length, case, other prefixes, empty
   and changed options. Verify the first miss with a single operand
   still stops there. For every positive answer, keep the count and
   exchange the key for another accepted name. Verify the exact label,
   spacing and every unchanged field. Check repeated calls and
   a miss that must preserve both prior results.
   Run `TestJavaInterpreterIdentity` and `TestJavaInterpreterMiss`
   in [langjava](../../../../scan/internal/langjava/declared_interpreter_test.go).
3. Reuse the repository's parsed examples as data only. Check original
   results with two, three and four items. Use an input in the
   two-item case to keep a visible result. In the four-item case
   keep both leading constants and move which of the last two
   positions supplies the existing input. Verify the saved
   position, exact constant fields and unchanged reader output.
   Check zero, one and one invocations respectively outside timing.
   The existing repeated-command workload has only two positions
   per array. Add a complete reader workload that reaches the lookup.
   Change membership, exact option, order of the checks, saved label
   and tested position separately. Predict the first affected result
   and passing neighbor. Match every failing and passing name on both
   versions. Run focused, coverage and pack tests twice. Check zero
   allocations for membership. Use `TestJavaInterpreterPositions`,
   the tests in checks 1 and 2 and `TestJavaInterpreters` in analysispacks.
   For frequency, use `go test -overlay` with a test-only counter at
   helper entry and a separate one around the option read. Reset per
   example. Check the call counts above, zero option reads on an unknown
   name and one on a known name. Repeat a successful call in the overlay.
   The saved result stays the same but its count must change.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild the submitted readers. Compare identical names, reports
   in equal mode and bytes on 52 local projects and 80 servlet controls.
   Keep focused examples separate. Time membership, the helper, the
   caller and a complete read. Use warmups, 24 balanced groups in
   both orders and same-build controls. Report paired CPU and elapsed,
   percentages, bytes and allocations. Check iteration counts and
   actual work. Investigate increases with longer repeats. Prefer
   the simpler choice for comparable performance. Add a compiled
   comparison only with evidence in actual callers and an independent
   check against the registered data. Stop for unexplained differences.
   Use `TestCompareApplications`, `BenchmarkJavaInterpreterDecision`,
   `BenchmarkJavaInterpreterOperands` and `BenchmarkJavaInterpreterCollection`.
   Run the [comparison commands](https://github.com/zazzcode/zazzles/pull/1045)
   on the pinned review head. Trace a single loop separately from timing.
5. Verify formatting, builds, vet, docs, sizes, test selection, full
   offline suite, affected and scoped race, separate non-race proofs
   and hosted checks. Preserve prior tests, thresholds, CI and goldens.
   Run [verification](../../../../docs/contributing.md#verification),
   `go run ./tools/prsize` with and without the body and
   `go run ./tools/testselect` against the parent. Check `go test ./...`,
   race results for langjava and analysispacks, the five scoped CLI
   tests and `TestArchitectureBaseline` under race. Check the three
   separate langjs results for `TestNodeModuleCallShapes`,
   `TestOutputLibraryCallShapes` and `TestManyFunctions` without race.
   Confirm the selected checks with `gh pr checks 1045`.

## Delivery

Estimate 11 counted files. Contract, two indexes, plan, Java pack
and lookup tests, expected counts, Java reader and three new files
for behavior, coverage and measurements. No fixture change. Include
the existing-test warning. Request Standard human review of spelling
identity, exact positions, short circuit, pre-move tests and evidence.
One review and rollback unit, no migration.

Require independent design review, [fresh passes](../../../standards/pr-process.md#review-passes-run-in-series),
separate outcomes and [execution records](../../../standards/agent-execution.md#execution-records).
Verify parent, stage trial, gates and Ready state. Michael retains
approval and merge.

## Open questions

No new category. Keep item 27, #921 and Track 2 separate.

## Implementation and review change log

The first inventory at #1043 found the six keys, a flag and a separate
suffix in commandInterpreter. The independent design review found
five more partial places, traced the suffix to an existing pair
and identified the two-item workload. A flag field in every row
would repeat the same value six times for one comparison and label.
Keep the single constant. Recheck on the actual parent.

The [#1045](https://github.com/zazzcode/zazzles/pull/1045) change
counts as eleven files with no fixture change. The original
and submitted readers gave the same 89 named results twice,
including the 26 new cases. Seven isolated changes broke the
same examples on each side, including the option and the label.

[Review 1](https://github.com/zazzcode/zazzles/pull/1045#issuecomment-8250143849)
identified the missing shared record boundary, verification methods
and parent status. Named the consumers and their different observations,
linked the unmerged parent and specified the checks for each criterion.
The implementation and its tests are unchanged.
