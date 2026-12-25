# Java callable inventory

A developer should be able to list concrete Java methods and see which lambdas a method directly returns. Put these definitions in the existing `callables` collection. A definition alone proves neither a caller nor an entry. It enables no analyzer. The report must tell the user that Java coverage is limited to syntax.

## Boundaries and decisions

| Draft | Base | Estimated counted files | Boundary check |
|---|---|---:|---|
| [Runner ownership](runner-ownership.md) · `scan-language-foundation` | `stage` | 6–12 | Existing selection, single-entry and parity controls |
| Java callable inventory · `scan-java-reader` | Reviewed runner tip | 22–32 | Java syntax and its receipt agree, all other requests stay unchanged |

Keep the lower draft independently usable. This upper draft alone owns the new runner, grammar, saved scope and compatibility checks. Review its diff against its immediate parent. No force pushes. Withdraw the upper change together, before any parent rollback. Recheck the base and CI after the parent lands.

Read [the plan](../../project/scan-language-foundation.md), [design principles](../../standards/design-principles.md#before-you-build-five-questions), [package map](../../architecture/README.md#code-scan), [both readers](../../architecture/saved-results.md#the-two-readers), [saved contracts](../../standards/scan-design.md#saved-records-are-contracts), [binding rules](../../standards/analyzers.md#bind-another-language), [testing](../../standards/testing.md#6-concurrency) and [standards index](../../standards/index.yaml). Keep syntax inside `scan/internal/langjava`. Use [the shared return walk](../../../scan/internal/parse/operation_function.go) with actual grammar names. No framework condition, second traversal for the same fact, new graph, inter-language imports, route discovery, invocation inference, security judgment or paid evaluation.

## Acceptance and test strategy

1. **Grammar.** Pin the cacheable Java grammar selected by the existing Tree-sitter runtime. Verify its license, checksums, ABI and incremental build cost in a private trial. Test direct return, wrapped argument, missing or malformed syntax, unsupported enclosure and exact multiline UTF-8 byte bounds. A wrong return kind must break the direct case. Do not ship a dependency without a caller.
2. **Observable result.** In `langjava` table tests, record each concrete method with a body and each directly returned lambda once, under a source-backed callable ID. Use the declared method name and the shared returned-function label. Distinguish overloads by span. A nested lambda must never be attributed to an outer method. Skip abstract declarations. A parser error leaves a visible gap and no definitions for that file. Bound work and size, close each tree promptly, preserve valid file hashes and expose limits. Keep the report free of fabricated entries, dispatches, operations and findings.
3. **Runner.** Test explicit Java alone, absent or unselected entries, full runs with JS/TS as base then Python, PHP and Java if present, and an unchanged Go exclusion. Assert one walk, fixed first error even when completion order changes, canonical saved names, serial and parallel equality, and the exact-one check for all non-JS report combinations. A Java limitation must survive a mixed run. Java syntax must not feed the stored-write census or add evidence to other languages. Keep old dispatch tests except for explicit Java changes. Distinguish the standalone catalog from a final entry filter, which keeps only referenced callables.
4. **Receipts.** Keep report and manifest versions. Admit the additive runner name in the schema and both readers. Require source evidence even for zero methods. Require the Java selection to match the Java file observations, exact selected path when scoped, and saved definitions. Reject a missing or fabricated runner, conflicting cuts, missing pins, a second language on a Java entry or a missing JS base. Test both readers with real inert CLI bundles and controlled mutations. Legacy Java unsupported exclusions and their existing coverage stay valid without a Java runner. Keep the historical JS selection of a Java path readable in a legacy scope, with no new Java evidence. That selection failed before producing a bundle on the pinned writer. Test it as a synthetic historical input. Keep other-version diagnostics.
5. **Coverage.** A selected Java runner must contribute a syntax-only observation in a coverage manifest, with no entry, invocation or check. Produce an incomplete unsupported row. No zero-findings row may imply completed analysis. Reject missing, duplicate, misplaced or complete Java evidence in Scan and Agent. An unselected Java path uses `runner_not_selected`. Unsupported Go remains independent.
6. **Compatibility.** Re-run the five saved pairs, existing PHP, Python, JS and TS controls, changed-file formatting, diff checks, Markdown lint, docguard, size, ordinary Go tests, race and vet. Check representative request bytes against the parent with no live calls. Include explicit, full, unsupported, filtered and saved examples in the user docs. Keep the package map accurate. Report syntax yield and costs separately from future analyzer work.

## Files and execution

The lead owns `go.mod`, `go.sum`, runner and assembly integration in `scan/internal/{pipeline,parse}`, their tests, affected test callers in the language packages, the specification and index. Contributors may own disjoint files in `scan/internal/langjava/`, `scan/internal/analysis/`, `scan/internal/report/run_inputs.go`, `scan/cli/`, `agent/internal/codescan/wire_*.go`, the run schema, reader tests and the architecture and user guides. No changes to existing analyzer bindings or expectations outside the new language boundary. Preserve the original regression inputs.

Begin with the private grammar trial and a failing Java entry test. Bind `langjava.Run(inv parse.Inventory, entry string)` to the existing stages. Supply a neutral report to assembly. Verify selection before adding receipt validation, then verify the writer through both readers before publishing. Serialize shared edits. Record failures, limits, exact comparisons and restart points in the ignored language foundation run log. Halt activation on incompatible grammar or reader disagreement. No unanswered design decision blocks the trial.

- [ ] All six criteria have evidence, including negative controls.
- [ ] The parent diff is intact and independent review and CI pass on the final child head.

## Implementation and review change log

No changes recorded.
