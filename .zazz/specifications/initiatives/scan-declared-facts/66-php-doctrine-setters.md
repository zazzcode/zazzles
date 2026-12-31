# 66 — PHP Doctrine fluent setters

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

The current PHP reader recognizes the same 19 setters at the end of
two paths. Both return the current receiver and contribute no text or
bound value. Preserve the result and the recognition flag separately.
A miss here can also return the receiver. The caller needs the flag.

This T1-9 change belongs to Michael. Independent branch
`scan-declared-facts-66-php-doctrine-setters` from `stage` at
`f68e63564`. The original PHP files match the design review. No issue or
milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

In [PHP declarations](../../../../scan/internal/analysispacks/declared_facts_php.go)
register PHPDoctrineFluentSetters under the existing SQL family.
Use an empty PHPDoctrineFluentSetter row. Each key answers one
membership question shared by both callers.

| Group for review | Exact keys |
| --- | --- |
| Pagination and distinct results | setmaxresults, setfirstresult, distinct |
| Query parts and hints | resetdqlpart, resetdqlparts, sethint |
| Modes | sethydrationmode, setlockmode, setfetchmode |
| Cache and lifetime | setcacheable, setcacheregion, setcachemode, setlifetime |
| Query cache | usequerycache, setquerycachelifetime |
| Result cache | enableresultcache, disableresultcache, setresultcachelifetime, setresultcacheid |

Keep [doctrineFluent](../../../../scan/internal/langphp/doctrine_sql.go)
as the single comparison. Use a direct table lookup. The PHP reader
still checks project and receiver, folds case in doctrineSQLCall and
orders the alternatives in doctrineORMCall. Keep the exact comparison
in the helper. Do not change the argument handling, earlier branches,
dispatch on other receivers, outputs or scope. No separate spelling
index, reflection or additional fields.

The syntax owner is `scan/internal/langphp`. The PHP comparison
takes a method name and returns a boolean. Both branches of
`doctrineORMCall` also return a local `phpValue`. The outer
[`methodCall`](../../../../scan/internal/langphp/call_methods.go)
uses that value only when the flag is true. Otherwise it continues.
Neither the value nor the new row crosses the reader boundary.
[`langphp.Run`](../../../../scan/internal/langphp/modules.go) returns an
[`*analysis.AnalysisReport`](../../../../scan/internal/analysis/analysis.go)
to the shared pipeline. [`parse.Assemble`](../../../../scan/internal/parse/assemble.go)
combines the reports, including `[]analysis.CandidateUse`. Keep the shared
records unchanged. This change needs no other syntax reader.

## Checks

1. Trace references and independently count literals, case variants,
   fragments, both consumers and registered names. Expect 19 complete
   places to move from one switch. The singular reset name prefixes the
   plural one. Both must match independently. The Java word distinct
   in two explanatory strings and the shared parser's DISTINCT pattern
   have different meanings. Preserve those and all scoped reasons.
   On the planned base expect PHP to go from 1,788 words at 7,560 places
   to 1,769 at 7,541. Preserve the 62 tables and 570 keys and reach 63
   and 589. Reverse the move and verify the original reader exactly,
   including the import change. Count against the same pinned blobs.
   Check the two parser records for the pattern independently.
   Run `gopls references -d` on the helper and both callers.
   Use `TestDeclaredFactsCount`, `TestDoctrineSetterCoverage` and
   `TestReaderNames`. Inspect `quotedWords` by package, file,
   declaration, word and whole flag. Reverse the import and helper
   edits and compare the original reader byte for byte.
2. Run tests before and after the move. Specify the spellings independently
   of the declaration. For each key check a repeated hit, a miss and a
   mixed-case spelling directly. Call each receiver independently with
   both folded and mixed-case input through the outer reader. Check the
   returned value, success flag and original state. Use distinct receiver
   identities, retained text, evidence and two ordered parameters.
   Use fresh independent expectations to catch a shared mutation.
   Check the original pointer separately. Test empty and nonempty
   state and arguments. Check a near miss that returns the unchanged
   receiver with a false flag, an unrelated receiver and a disabled
   project. Distinguish resetdqlpart, resetdqlparts, resetdqlpar,
   resetdqlpartx and resetdqlpartss.

   Check that a mixed-case key fails at the direct ORM step and
   succeeds through the outer call. Prove which branch ran. With
   getQuery the builder returns a new query identity while the query
   returns itself with a false flag. With no arguments setParameter
   is handled earlier by both even though membership is false.
   Preserve the object counter in all but the first case.
   Run TestDoctrineSQL, TestDoctrineStorage and TestSymfonyCoverageOperations
   including CV-23, CV-24 and CV-25 on both versions. Run the new
   `TestDoctrineSetterNames`, `TestDoctrineSetterReceivers`,
   `TestDoctrineSetterDispatch` and `TestDoctrineSetterScope`
   in `scan/internal/langphp` on both versions.
3. Change a key, case handling, each caller, a miss flag and the
   order of retained parameters in place separately in isolated checks on each version.
   Predict failing and passing examples. Check the exact identities
   twice, including unchanged neighbors. Verify registration, category,
   exact keys, negative lookups and allocation count independently.
   Use `go test -overlay` with the four new reader tests in check 2.
   Route the query through the builder in one control. Only the query
   dispatch test and its parent should fail. Use `TestPHPDoctrineFluentSetters`
   in analysispacks and `TestDoctrineSetterCoverage` in langphp for
   the registered names.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild both versions with the same tests. Compare all 52 in-tree
   projects in equal mode and byte for byte. Measure lookup and both
   real callers. Verify workload counts outside timing. Keep examples
   that do not reach the lookup separate. Use warmups, 24 balanced
   groups in both orders and same-build controls. Report elapsed, CPU,
   paired changes, percentages and allocations. Investigate increases
   with longer repeats. Prefer the direct lookup when comparable.
   Stop for any unexplained result difference.
   Run `TestCompareApplications` in scan/cli and
   `BenchmarkDoctrineSetterLookup` and `BenchmarkDoctrineSetterCall`
   in langphp. In a separate one-iteration overlay count entries to
   `doctrineFluent`. Expect one per lookup or ordinary receiver call
   and zero for the earlier parameter handler.
5. Verify formatting, builds, vet, documentation, sizes, selection,
   full offline suite, affected and scoped race, architecture, separate
   non-race proofs and hosted checks. Keep earlier tests, thresholds,
   goldens and CI unchanged. Run [verification](../../../../docs/contributing.md#verification),
   `go run ./tools/prsize` with and without the body, and
   `go run ./tools/testselect` against the parent. Confirm the packages
   in `go test ./...`, langphp and analysispacks under race, the five
   scoped CLI tests and `TestArchitectureBaseline` under race, and
   `TestNodeModuleCallShapes`, `TestOutputLibraryCallShapes` and
   `TestManyFunctions` separately without race. Use `gh pr checks`
   on the submitted branch.

## Delivery

Estimate 11 counted files. Contract, plan, two indexes, PHP declarations,
pack tests, expected counts, reader, behavior, coverage and benchmarks.
No fixture edits. Include the existing-test warning. Request Standard
human review of both receiver paths, the unchanged receiver on a miss,
ownership and costs. One review and rollback unit. No migration.
Other Doctrine operations and shared parsing remain separate.

## Open questions

None for this role. Recheck the base and other pending comparisons
before implementation and after each merge.

## Implementation and review change log

- 2026-12-31 · Planned the 19 exact names shared by both receiver paths.
- 2026-12-31 · Independent design review added the asymmetric branch,
  case boundary and shared state checks. Verified the pinned inventory.

The [#1046](https://github.com/zazzcode/zazzles/pull/1046) change
counts as eleven files with no fixture change. The original
and submitted readers gave the same 97 named results twice,
including the 67 new cases. Seven isolated changes broke the
same examples on each side, including branch selection and the flag.
