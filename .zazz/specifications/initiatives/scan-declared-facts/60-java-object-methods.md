# 60 — Java names inherited from Object

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Preserve the Java reader's choice of private methods that a reference
can identify. The target type of `this::equals` can select the inherited
one-argument method even in a class that also declares a zero-argument
method with that name. The reader already omits these names when it
collects the possible private targets.

Michael owns this T1-9 change. He chose `name_resolution` for names used
to decide which definition a reference can select. He chose
`JavaObjectMethod` as the specific role. Use a fresh feature branch
`scan-declared-facts-60-java-object-methods` on stage `f68e63564`.
No issue or milestone. Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and the applicable [standards](../../../standards/index.yaml).

## Design

Move only the nine spellings at
[inheritedObjectMethod](../../../../scan/internal/langjava/value_uses.go)
to a single table in the [Java declarations](../../../../scan/internal/analysispacks/declared_facts_java.go).
Use empty rows keyed by the original case-sensitive method name.
Add `name_resolution` to the set of shared categories. Use a direct
lookup when costs are comparable. A lookup answers only whether the
reader excludes a name for this reason.

| Key | Role | Result in the collector |
| --- | --- | --- |
| clone, equals, finalize, getClass, hashCode | Inherited method | Omit as a private target |
| notify, notifyAll, toString, wait | Inherited method | Omit as a private target |
| observe, Equals, waiting, empty or unknown name | Absent | Keep the existing tests for eligibility |

Keep the boolean query `inheritedObjectMethod` in `langjava` and return
the found bit of `analysispacks.JavaObjectMethods.Get(name)`. Keep the
short circuit after the seen-name test. Java syntax, eligibility and
binding remain in `langjava`. The pack owns the spellings. Preserve the class exclusions,
member order, overload removal in either
order, visibility, generic and static checks, parameter count and the
link to a definition at a byte offset. Keep receiver, import, shadowing,
call and reference checks, collection order, spans and saved output.
A class with another eligible target still needs to be read.

## Checks

1. On the actual parent, inspect the declaration and references and
   recount all reader and parser uses, including qualified and partial
   names. In the initial Java and parser inventory only the nine
   original pairs belonged to this group. Verify every difference and
   check existing registrations by language, category, row and key.
2. Before production changes run `TestJavaObjectMethodNames` for all
   nine answers and misses, including
   ordinary names, case variants, substrings and near matches.
   Check [the implicit overload case](../../../../scan/internal/langjava/value_uses_test.go)
   and an eligible private target separately and in the same class.
   Confirm the exact definition and the number of rows that remain.
   Assert the collected candidate and registration, reference spans,
   gap state and what a direct call does to the result. Check both
   orders of a repeated declaration, a class with explicit inheritance,
   parameter count, static and shadowing examples. Distinguish parser
   examples from valid Java programs. Use the [matrix](#registration-matrix).
3. Run the same cases twice on each build in fresh processes. Verify
   all previous keys and exactly one new table with nine keys. Cover
   the independent positive examples against registration. Check the
   shared category and membership with zero lookup allocations. Use
   isolated changes to exchange two answers at a fixed count, lose
   just the inherited exclusion and remove the repeated-name check.
   Require the predicted failure and a passing neighbor for each.
   Keep all five scoped checks and the architecture baseline.
4. Apply the [in-tree agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Verify parent and submitted executables, selected tests and work.
   Compare all 25 PHP, 16 JavaScript and 11 Python projects in equal
   mode and byte for byte. The 52 projects do not cover Java. Recheck
   all 80 approved Java servlet controls and measure the Java caller
   separately. Compare positive and ordinary names and the enclosing
   class walk. Check elapsed, CPU and allocations over at least 24
   warmed groups with both orders balanced and same-build controls.
   Report paired changes and percentages. Investigate every increase.
   Stop for changed behavior or unexplained cost.
5. Require formatting, both builds, vet, documentation, both sizes,
   test selection, the full offline suite and affected and scoped race
   checks. Keep separate non-race checks, thresholds, CI and goldens
   unchanged.

### Registration matrix

Keep `TestJavaRegistrationImplicitOverload` with its one-argument
predicate. In `TestJavaObjectMethodRegistrations` parse a class with
both private zero-argument boolean methods `equals` and `Equals`. Give
both references to the same final local receiver, in separate calls to
a method accepting a BooleanSupplier. Confirm the class and caller
are read. Check the definition index, source and reference spans,
uses, candidates, saved registrations, object identity and limits.
Build the expected positions from the source, independently of the
collector. Check the absence of gaps on every valid control.

| Variation | Original decision to verify |
| --- | --- |
| Mixed case | Only `Equals` reaches collection. Preserve the exact name and definition even when the total is unchanged. |
| Rename `equals` to `equaLs` in both places | Both references register in source order. |
| One declaration and reference at a time | Only the uppercase name yields a row. |
| Remove final on the receiver | The eligible name still reaches candidate collection. It lacks a resolved object, so it yields no registration. |
| Insert a shadowing type | Verify receiver resolution and the reason for omission separately. |
| Direct call to the eligible method | Verify what survives at the use, candidate and saved row boundaries. Compare a different-arity call. |
| Add another overload in each order | No eligible target with that name. Keep an ordinary eligible sibling to prove collection ran. |
| Replace the target by a nonprivate, generic, parameterized or static method | Only the independent sibling remains eligible. |
| Explicit superclass or implemented interface | The entire class is skipped, including the sibling. |

Use grammar-only fixtures with a positive sibling for the other eight
names on zero-argument declarations. Parsing a declaration does not show that Java
allows overriding a final method or reducing access to an inherited one.
Exchange `equals` for `Equals` in the table as the fixed-count control.
This should leave one row at a different definition. Also test the
shared category with and without its shared designation. Expect
`java/name_resolution/JavaObjectMethod` with exactly nine keys.

Measure original and new predicates on hits, ordinary misses and near
misses. Measure the enclosing class walk on the same parsed classes
with fresh collector state. Include first declarations, public methods,
a mixed class and repeated names skipped by the short circuit. Check
equal work and end-to-end collection with parsing.

## Delivery

Estimate twelve counted files. Allow a Java production file, three Java
test files, four analysis pack files, the plan, two indexes
and this contract. Recount on the actual parent. No migration. Revert the change as one unit.
Use the [execution records](../../../standards/agent-execution.md#execution-records).
Request Standard human review of the reference selected in the
presence of overloads. Require independent contract review, a draft with an
existing-test warning,
fresh independent [review passes](../../../standards/pr-process.md#review-passes-run-in-series)
and separate published outcomes. The lead verifies integration, hosted
results and Ready. Michael approves and merges.

## Open questions

Keep other language vocabulary, Java entry, input and logging roles,
the shared parser, tooling item 27, #921 and Track 2 separate.

## Implementation and review change log

Michael chose the shared category and the Java role.
The independent contract review added the equal-length name exchange,
a receiver that loses a registration after collection, a sibling that
proves the class walk ran and the repeated-name benchmark.

The Java reader is independent of the Python and JavaScript work.
Compare to stage directly. Keep the Java rows together in the plan.
The original reader at this base has 62 tables and 570 keys across
all languages. Expect 63 and 579 after this change. The earlier
registration and allocation tests stay intact.

The [#1040](https://github.com/zazzcode/zazzles/pull/1040) change
counts as twelve files. Repeating the original and new examples in
two fresh processes gave the same 116 names. The three isolated
changes broke the same examples on each side.
