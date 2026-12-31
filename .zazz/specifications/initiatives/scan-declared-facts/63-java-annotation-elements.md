# 63 — Java annotation elements

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Keep the exact argument selected at each of the four Java call sites.
An annotation can contain several keys that make sense to different
callers. Which key is relevant depends on what the caller is reading.
Michael owns this behavior-preserving T1-10 change. Plan a fresh branch
`scan-declared-facts-63-java-annotation-elements` on [#1042](https://github.com/zazzcode/zazzles/pull/1042)
at `004160d92`.
No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and the applicable [standards](../../../standards/index.yaml).

## Design

Michael approved the shared category `setting` for a name that identifies
a configuration option. Document it in the plan, register its private
tagSetting and use one table of JavaAnnotationElement values in the
[Java declarations](../../../../scan/internal/analysispacks/declared_facts_java.go).
Use four named, nonzero values of the row type. One lookup of the exact
key answers which meaning the caller can use. No map per caller.

| Key | Row | Caller where it counts |
| --- | --- | --- |
| value | JavaDefaultElement | All four |
| path | JavaPathElement | Method and controller mapping |
| name | JavaNameElement | Request field |
| urlPatterns | JavaServletElement | Servlet path |

Pass the expected element to the two helpers in
[http.go](../../../../scan/internal/langjava/http.go). Keep the original
iteration and grammar access there. Accept a named element only on a hit
when it is the default or the caller's selected element. Ignore other
elements before checking for duplicates. Keep the unnamed argument as it
is. No value, an unread value and competing arguments have different
effects. Preserve the original key extraction, spelling, spans,
namespaces, input defaults and saved details. Keep the existing
[servlet](../../../../scan/internal/langjava/servlet.go) suffix removal
and namespace composition with the exact fragments `.annotation` and
`.http.` beside the Java rows as constants. The arguments and their
types stay with the reader. No change to syntax or results.

## Scope and other meanings

The [shared declarations](../../../../scan/internal/analysispacks/declared_facts.go)
and [expected counts](../../../../scan/internal/analysispacks/declared_facts_test.go)
add one role. Exercise the category with and without family coverage.
Keep the [lookup expectations](../../../../scan/internal/analysispacks/declared_facts_java_test.go)
independent. The [plan](implementation-plan.md), both indexes and this
contract cover the documentation. Only the two Java readers named above
change in production outside the pack.

In scan/internal/langjava add declared_element_test.go for the original
decisions, declared_element_bench_test.go for their cost and
declared_element_coverage_test.go for the submitted table. Keep the
downstream tests identical across both builds. To call the helper
directly in diagnostics, isolate the argument type change in one
test adapter. Pass the original string on the parent and the
corresponding named value on the submitted build. Keep this translation
independent of the lookup and outside timed loops. Exercise each actual
production caller without an adapter.

| Keys after the move | Java places | Shared parser places | Why these remain |
| --- | ---: | ---: | --- |
| name | 41 | 3 | Grammar fields, words in explanations |
| value | 18 | 7 | Grammar fields, explanations and a site label |
| path | 2 | 8 | File paths and messages, one shared receiver |
| urlPatterns | 0 | 0 | Sole use is the servlet alias |

Each [fixture line](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
covers an entire declaration and word. Preserve the parser's path
receiver until T1-11. The grammar access in annotationValue shares its
spelling with a setting that must move. Reintroducing the comparison
could pass the scoped check. Require 104 whole occurrences to fall to
99 with all seven partial occurrences unchanged. Check that only the
right-hand grammar child remains at that declaration. Compare the
surviving literal contexts and restore both readers byte for byte.
Prove the difference with a separate control inside that declaration.

## Checks

1. Recheck every original reference. Count whole and partial keys across
   the Java reader and shared parser. Five literal uses leave four
   declaration and word pairs. The grammar field called value stays
   in annotationValue. Identify each surviving whole pair separately
   in the [scoped fixture](../../../../scan/cli/testdata/reader-names-other-meanings.txt).
   Check all partial uses. Keep the parser receiver called path explicit
   for T1-11. Verify that no scoped reason conceals a remaining setting.
   Compare every registered key, category, meaning and earlier binding.
2. On the original reader first, for each caller compare the implicit
   argument, default key, permitted alias, other contexts' keys, case,
   ignored elements before and after a match, competing recognized
   arguments in both orders and an unread value. Preserve the source
   range and exact result in the helper and each downstream consumer.
   Check route, registration, handler, selected input, hidden field
   and saved gaps where applicable. Keep the absent query fallback
   distinct from the absent header. Check controller versus rest
   controller and different namespaces, servlet root and type namespace.
   An empty Controller argument list supplies no prefix, while an
   empty RequestMapping supplies an unread prefix that vetoes the route.
   At the same GET path, exchange name and path on a query parameter.
   The selected key changes from the explicit value to the parameter
   name. Exchange the keys on two headers to keep one accepted input
   while shifting both its identity and the gap to the other position.
   Compare the exact selected argument node or absence and distinguish
   a conflict from an ignored key.
3. Run twice on both builds. Match the exact test identities, add independent
   lookup and allocation checks and compare the complete registered set.
   Challenge a context exchange, default recognition, skipping of irrelevant
   keys before duplicates, the second argument and the two qualification
   fragments separately. Predict each failure and a passing neighbor.
   Compare the complete original source after reversing only this move.
   Keep every earlier guard, fixture entry, assertion and threshold.
4. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Pin and rebuild both readers. Require equality in both modes on the
   52 local projects and 80 servlet cases. Time the selector, all four
   consumers and representative complete collections with both orders,
   24 warmed balanced groups and same-build controls. Measure elapsed
   and CPU time, bytes and allocations at the reader. Investigate rises.
   Prefer the simplest implementation at comparable cost. Stop for any
   unexplained difference.
5. Check formatting, builds, vet, docs, both size counts, test selection,
   full offline suite, affected and scoped race, the separate non-race
   cases and live CI. No changes to goldens, shared standards or CI.

## Delivery

Estimate 13 counted files and one scoped fixture. Four documents,
four pack files, two readers, three new test files and the fixture.
Require independent design review and the existing test warning.
Request Standard human review of which keys compete in each context,
and of the grammar and message reasons in the fixture. One review
unit. Use fresh [review passes](../../../standards/pr-process.md#review-passes-run-in-series)
and separate outcomes. Record [execution](../../../standards/agent-execution.md#execution-records).
Verify live stack, gates and Ready. Michael retains approval and merge.
Revert together. No migration.

## Open questions

No unresolved design question. Recheck the counts on the actual parent. Keep item 27, #921 and Track 2 separate.

## Implementation and review change log

Initial survey on the Java logging branch found 83 whole pairs and four
partial pairs across the two packages. The planned five moves leave
79 whole pairs, including a second meaning inside annotationValue.
The independent review preferred one typed answer over membership,
three separate tables or a mask. A known key can be irrelevant in a
particular context. None of these keys needs a combination of aliases.
Use the distinct nonzero values and test misses separately.

The first original-reader rehearsal exposed the empty Controller
case. A controller mark with no arguments keeps the method path alone.
Its test now differs from the case with an empty class mapping.

The proposed roles on this parent take 69 tables and 609 keys to
70 and 613. The four key uses that leave the collector and the two
qualification fragments with their partial words should reduce Java
from 319 words at 1,570 places to 317 at 1,562. The scoped reasons
are ordered by package, file, declaration and word. A second literal
comparison inside annotationValue still yielded one place in the
control, but it changed the syntax count from one to two.

The [#1043](https://github.com/zazzcode/zazzles/pull/1043) change
counts as thirteen files plus one scoped fixture. The original
and submitted readers gave the same 340 named results twice,
including the 144 new cases. Seven isolated changes broke the
same examples on each side, including both qualification fragments.

[Review 1](https://github.com/zazzcode/zazzles/pull/1043#issuecomment-8248177745)
found that the new reason for logWriteCollector.given described only
the fallback binding. The parser reads the function's own name first.
The reason now covers both accesses. The file, declaration, word and
package stayed the same. All 79 additions and every earlier reason
remain in place.
