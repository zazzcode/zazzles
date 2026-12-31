# 64 — Java implicit type names

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Preserve the exact type selected for a Java reference. Preserve what
the reader does with the original spelling when it evaluates a local
constant. A type can be shadowed in a declaration and still have the
same raw spelling in a cast. These are different decisions.

Michael owns this behavior-preserving T1-9 change. Plan branch
`scan-declared-facts-64-java-implicit-types` on [#1043](https://github.com/zazzcode/zazzles/pull/1043)
at `5accaca06`. No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Use the approved category [name_resolution](60-java-object-methods.md)
in the [Java declarations](../../../../scan/internal/analysispacks/declared_facts_java.go).
JavaImplicitTypes answers one question. Which qualified name does the
source use for an unbound simple name? A JavaImplicitType row has one
string field, Qualified. Define a constant for each spelling so that
the raw keys and the resolved comparisons can reuse them.

| Key | Qualified | Category | Role |
| --- | --- | --- | --- |
| String | java.lang.String | name_resolution | JavaImplicitType |

Keep the lookup at the end of [source.resolve](../../../../scan/internal/langjava/source.go).
A miss returns the empty string. A qualified input misses the table
but can resolve to itself before reaching it. Preserve the dotted
name and whitespace checks, imports, conflicting and empty bindings
and the prior class and method [shadow checks](../../../../scan/internal/langjava/scope.go).
The table cannot select a binding.

| Existing question | Owner | Use |
| --- | --- | --- |
| What kind can hold a constant | [fixedKinds](../../../../scan/internal/langjava/flow_fixed.go) | Both raw keys and six unchanged primitive keywords |
| Can a helper take this argument | [bind](../../../../scan/internal/langjava/helper.go) | Exact resolved type |
| Can a parameter supply text | [httpInputs](../../../../scan/internal/langjava/http.go) | Exact resolved type |
| Does the existing array type check pass | [recordCommand](../../../../scan/internal/langjava/command.go) | Exact resolved type |

Keep fixedKinds as one private conversion from raw syntax to an
arithmetic or string kind. Never call the resolver there. The other
three consumers compare the resolved result with the qualified
constant. Keep every existing check before and after each comparison.
No new aliases, operations, type rules, output or judgments.

## Checks

1. Verify all definitions and references on the actual parent. Count
   two simple and five qualified places in five readers. No partial
   or shared parser use is expected. Preserve the separate JavaScript
   uses and every scoped reason. Compare the full registry and all
   prior names, roles and categories. Expect 70 tables and 613 keys
   to become 71 and 614. Java should go from 317 words at 1,562 places
   to 315 at 1,555. Check every remaining string and use of the two
   constants, including any other package. Reverse only this move
   and restore all five files exactly, including imports. A qualified
   output is row data. Reintroduce one qualified literal in a control
   to prove that the independent check catches what the scoped key
   check can miss.
2. Exercise the original first. Keep the same expectations on both
   versions. In TestJavaTypeResolution distinguish fallback from an
   explicit or empty binding. Include the implicit and dotted keys,
   other names, case, whitespace, conflicting and repeated imports,
   static and wildcard imports, member and method shadows, and
   a bound first component. Compare the source, class and method
   separately on first and repeated reads. In TestJavaTypeFixed read
   a declaration and a cast independently, including when resolution
   returns a different type or nothing.
3. In TestJavaTypeInputs change only the name of a member class after
   the method, padding `java` to the same width as `String`. Keep the
   two annotated parameters, method, path and accepted count fixed.
   Require the accepted name, key, source evidence, hidden name and
   unread gap to switch places. Compare actual report and local facts.
   In TestJavaTypeHelper and TestJavaTypeTransfer use private methods
   without type parameters. Preserve all-or-nothing binding, actual
   and formal identities and both ordered transfers. Exchange the
   actuals without changing arity. Keep an argument without a key as a
   separate control. In TestJavaTypeArray change only the array type
   on a parsed example. Compare the exact saved use or gap. Verify
   branch reach separately because a later check can give the same gap.
4. Compare every focused identity twice on both versions. Check key,
   result, tag, hit flag, miss value and zero lookup allocations in
   TestJavaImplicitTypes and TestJavaTypeCoverage. Test an input in
   qualified form as a miss at the table. Check the earlier Object
   role and its nine keys independently. Use isolated incorrect
   comparisons to challenge fallback precedence and result, declaration,
   cast, helper, input and array decisions separately. Predict each
   affected name and an unaffected neighbor. Verify exact pass and
   failure identities. No control in a measured build.
5. Follow the [comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild pinned binaries. Require equal mode and identical bytes
   for all 52 local projects and 80 servlet controls. Measure direct
   lookup, the actual resolver, unbound misses, imported, qualified
   and shadowed references, reader decisions and complete collections.
   Use warmed balanced runs of 24 groups, both orders and same-build
   controls. Record elapsed and CPU time, paired changes, percentages,
   bytes and allocations. Verify work separately. Investigate rises
   with longer runs. Prefer the simpler implementation where comparable.
   Require repeatable improvement in actual callers and independent
   agreement with registered data before adding a compiled comparison.
   Stop for unexplained differences.
6. Run formatting, builds, vet, docs, both sizes, test selection,
   full offline suite, affected and scoped race, separate non-race
   proofs and hosted checks. Keep prior checks, goldens and CI intact.

## Delivery

Estimate 15 counted files. This contract, plan and two indexes,
the Java declarations and [lookup tests](../../../../scan/internal/analysispacks/declared_facts_java_test.go),
the [expected counts](../../../../scan/internal/analysispacks/declared_facts_test.go),
the five readers above and three new tests in scan/internal/langjava
for behavior, coverage and measurements. Include the existing-test
warning. Request Standard human review of binding precedence, raw
versus resolved types, the pre-move expectations and measurement
controls. One review and rollback unit. No migration.

Require independent design review, [fresh passes](../../../standards/pr-process.md#review-passes-run-in-series),
separate outcomes and [execution records](../../../standards/agent-execution.md#execution-records).
Verify the parent, stage trial, gates and Ready state. Michael retains
approval and merge.

## Open questions

No new category. Keep the interpreter comparison, item 27, #921
and Track 2 separate.

## Implementation and review change log

The independent design review favored a single key and a qualified
answer. Two constants alone would leave the association in the reader.
Membership of both names could not supply the result. A qualified input
can be shadowed by a declaration named java. The review proposed the
fixed-parameter pair and the independent branch and ownership checks.

The [#1044](https://github.com/zazzcode/zazzles/pull/1044) change
counts as fifteen files with no fixture change. The original
and submitted readers gave the same 402 named results twice,
including the 81 new cases. Eight isolated changes broke the
same examples on each side, including casts and declarations.
