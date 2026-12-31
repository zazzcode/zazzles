# 62 — Java logging method names

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Preserve how the Java reader recognizes a logger and its methods.
One reader decides both the field binding and the final call. Keep
those decisions together for review. Michael owns this T1-9 change.
Use a fresh feature branch `scan-declared-facts-62-java-logging` on [#1041](https://github.com/zazzcode/zazzles/pull/1041)
at `a264f4003`. No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and the applicable [standards](../../../standards/index.yaml).

## Design

Use the existing [logging family](../../../../scan/internal/analysispacks/families.go)
and the [Java declarations](../../../../scan/internal/analysispacks/declared_facts_java.go).
Add the private tagLogging constant for this family. Keep it out of
the shared categories. No new shared lookup, field or language branch.

| Role | Exact keys | Original question |
| --- | --- | --- |
| JavaLogMethod | debug, error, fine, info, severe, trace, warn, warning | Is this a method name accepted at the final call? |
| JavaLoggerFactory | getLogger | Does this call have the factory name? |

Preserve membership at the original comparisons in
[logging.go](../../../../scan/internal/langjava/logging.go).
Two questions give two tables. Both return only the membership bit.
Do not combine them or include the names used by other languages.
Keep the resolved field type, namespace and factory receiver tests
in [fields.go](../../../../scan/internal/langjava/fields.go) and
logging.go. Keep the exact suffixes `.Logger`, `.LoggerFactory` and
`.LogManager` beside the Java rows as constants. Share the first
between the field and receiver tests. Keep the leading period,
the existing CutSuffix, the nonempty namespace condition and the
exact switch on the three original concatenations. The field check
removes a suffix. The factory check builds a fully qualified owner.
Neither receives the suffix as a separate key.
The field needs its suffix before the factory lookup. Keep the exact
fragments as constants under [the general rule](../../../standards/general-detection.md).
Test the three constants independently and reverse all four substitutions.
The registry alone cannot catch a changed fragment.

Keep all resolution, syntax, argument, comment, context and ordering
checks unchanged. No new handling, judgment, field selection, output,
wording or inference. Terms describing a grammar node or a saved
message stay where they are. No changes to behavior or underlying
analysis. Limit tests to equivalence on approved fixtures and
synthetic names, labels and inert strings.

## Checks

1. Recheck the original definitions and references. Count whole and
   partial words in every reader and shared parser. Count rows by
   language, category, role and key. Initially all eight terminal names
   have one exact occurrence each in recordLog and none in the shared
   parser. Account separately for getLogger and the three suffixes.
   Expect four whole suffix occurrences and four fragments in
   loggerFactory and indexFields combined. In total, expect 13 whole
   and four partial places across 15 spellings. Account for every change in
   earlier keys, bindings, usages, scoped reasons and partial words.
2. Before production edits run TestJavaLogNames for each exact name,
   case and near miss. Use the same source except for the method.
   Track the precise declaration and selected call with their original
   offsets, since a count can stay constant. Swap two equal-length
   spellings so one result can stay at the wrong position. Reuse
   [the existing controls](../../../../scan/internal/langjava/logging_test.go)
   for binding, argument and evidence checks. Run TestJavaLogFactory
   holding a final receiver constant while changing the factory name,
   all three owners, namespace, simple versus qualified spelling, shape
   and comments. Distinguish field rejection from factory rejection
   and terminal method rejection. Preserve the original empty result
   for each reason. Treat parse-only fixtures as such. Compare the same
   Logger in cyan and gold with the same factory in cyan. Then use
   cyan.BlueLogger for both the declaration and owner. Dropping the
   period could still reconstruct cyan.Logger correctly in a positive
   case. Check the actual declarator byte range and the direct factory
   decision. An unrelated owner must still fail at the same step.
3. Run the cases twice per executable, requiring the same names,
   results, reasons, identities and selected outputs. Check the keys
   against independent examples and the complete registry. Check no
   allocation for successful and missing lookups. Try five changes independently in overlays.
   Exchange a method name at fixed count, omit a factory owner, use the
   wrong namespace, change the leading dot and exchange the factory name.
   Predict a failure and a passing neighbor for each.
   Preserve the five scoped checks and architecture baseline.
4. Follow [the comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Build and verify parent and submitted executables, inputs, selectors
   and work. Require all 52 projects in both comparison modes and all
   80 Java servlet controls. Time the Java decision and actual caller
   separately with all eight hits, ordinary misses, same-length misses
   and the factory path. Use 24 warmed mirrored groups per series with
   both orders balanced and same-build controls. Report paired changes
   and percentages, elapsed and CPU time on the projects and bytes and
   allocations on the reader. Investigate every increase and prefer
   the simpler direct lookup when performance is comparable. Stop for
   output drift or unexplained cost.
5. Check both builds, formatting, vet, documentation, both size counts,
   selection, full offline suite, affected and scoped race checks,
   separate non-race checks and live CI. Keep existing test names,
   assertions, baselines, goldens, thresholds and CI unchanged.

## Delivery

Estimate 13 counted files. Four documents, four pack files, two
reader files, three new test files. Recount at submission. One
review unit. Request Standard human review of field binding and
method selection. Require independent design review and the existing
test alert. Use fresh [review passes](../../../standards/pr-process.md#review-passes-run-in-series)
and separate outcomes. Record execution in the [run log](../../../standards/agent-execution.md#execution-records).
The lead verifies live stack, gates and Ready. Michael retains approval
and merge. Revert together. No migration.

## Open questions

No unresolved design question. Revalidate against the actual parent.
Keep the other languages, item 27, #921 and Track 2 separate.

## Implementation and review change log

Initial survey separated terminal names from the factory and the two
uses of the field type suffix. The original namespace remains a reader
decision.

The independent review compared three options using the actual keys
at both sites. Keeping the spelling constants avoids splitting an
owner and preserves namespace equality. The revised inventory now
includes the factory, four suffix occurrences and four fragments.

On the verified parent the two new roles bring 67 tables and 600
keys to 69 and 609. The earlier Java roles remain unchanged. A
separate check exchanges getLogger and a same-length miss so the
factory test has to distinguish its own name from the owner and the
argument shape. Check elapsed and CPU time at each caller as well
as the selectors. Use the same work in both builds.

The [#1042](https://github.com/zazzcode/zazzles/pull/1042) change
counts as thirteen files with no fixtures. The original
and submitted readers gave the same 136 named results twice,
including the 33 new cases. Five isolated changes broke the
same examples on each side, including the factory and suffix checks.
