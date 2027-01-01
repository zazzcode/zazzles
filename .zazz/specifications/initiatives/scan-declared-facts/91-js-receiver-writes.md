# 91 — JavaScript and TypeScript collection writes

[Declared facts](index.md) · [Approved categories](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

The JavaScript and TypeScript reader checks whether a collection of
literal strings stays constant. A call such as `items.push(x)` can
change that answer. Move the eleven method names into one table
and preserve the existing answers for every receiver and caller.

Michael owns this T1-7 change. Branch
`scan-declared-facts-91-js-receiver-writes` starts at
`775f5cfce` on [#1080](https://github.com/zazzcode/zazzles/pull/1080).
The stack shares registry and documentation files. The JS/TS rules
are independent of Python. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name)
and [shared design](implementation-plan.md#shared-design).

## Design

The [collection reader](../../../../scan/internal/langjs/path_modeled.go)
checks writes across the module. A receiver write marks a method
the reader treats as changing a collection's contents.
Use the `receiver_write` category approved in [#1079](https://github.com/zazzcode/zazzles/pull/1079).
One `JSReceiverWrite` row answers exact property membership.
A miss in [receiver reads](58-js-receiver-reads.md) says nothing
about that membership. Keep the ten Python names and the
Python stored argument lookup separate.

Keep syntax, binding and traversal in `langjs`. Preserve the
identifier and name checks before each probe, the first match,
the assignment cases and the separate `Object.assign` check.
Leave shadow and reassignment checks ahead of the walk.
The [first](../../../../scan/internal/langjs/command_claims.go)
and [second](../../../../scan/internal/langjs/path_guards.go)
callers of `constantCollection` stay unchanged.
Compare assigning the presence result of `JSReceiverWrites.Get`
directly with a boolean helper in the current condition.

Follow the [spelling rule](58-js-receiver-reads.md) for the narrower
array operations. Keep the two exact `push` checks, the ordered
`shift`, `pop` pair and all three composed strings. Use `JSPush`,
`JSShift` and `JSPop` in these comparisons. Preserve each dot,
parenthesis and receiver. Router navigation, model setters,
HTTP methods and JavaScript syntax have their own meanings.
No shared parser, pipeline, saved report or decision request change.

## Source inventory

At `775f5cfce`, the offsets below count bytes from zero to the
first letter of each method in `scan/internal/langjs`.

| File and line | Names and offsets |
| --- | --- |
| `path_modeled.go` 161 | push 5109, unshift 5123, splice 5140, pop 5156, shift 5169 |
| `path_modeled.go` 162 | fill 5185, copyWithin 5199, add 5219, set 5232, delete 5245, clear 5261 |
| `authorization_participation.go` 63 | push 2486 |
| `sql_text_pieces.go` 564 | push 17328 |
| `pollution_path_parts.go` 119 and 171 | shift 4307, pop 4316, push 6415 |
| `pollution_path_walk.go` 301 and 302 | pop 12413, shift 12477 |

The eleven names appear 57 times as whole words in 51 distinct
places and at five additional partial places. The wider source
search finds 14 partial occurrences including nine outside the
collector. Of 16 whole `delete` places, 15 retain their existing
explanations. Explain the 18 other `set` places, two navigation
uses of `push` and the word `add` in prose. Preserve the two
settings patterns and the other unrelated partial uses.

## Verification

1. Pin the references, positions and both inventories, including
   uses outside the lists. Run `TestJSReceiverRoles`,
   `TestCommandGuardAllowlistDefinitions`,
   `TestPathFalseProtectionControls`, `TestParticipantUpdateEvidence`,
   `TestSQLTextOnlyThroughPush`, `TestPollutionShapeVariants` and
   `TestPollutionTypeScriptShapes` twice on the parent. Expect
   seven roots and 123 identities.
2. Commit the `TestJSCollectionWrite` examples and
   `BenchmarkJSCollectionWrite` before changing production.
   Cover the eleven methods in both languages, unrelated names,
   receiver and syntax boundaries, assignments and the narrower
   array expressions. Preserve order, duplicate calls and spans.
   Check the original, both alternatives and submission twice,
   with exact identities and no skips. Predict failures and
   unaffected tests for same-count substitutions and isolated
   changes to individual expressions.
3. `TestJSReceiverWriteLookup`, `TestJSReceiverReadLookup`,
   `TestDeclaredCategories` and `TestDeclaredFactsCount` check the
   two questions, exact keys, misses and zero lookup allocations.
   Expect 109 tables with 936 entries, including 33 with 284 for
   JS/TS. Remove 18 reader places and seven words. Replace only
   the old map explanation with 21 scoped reasons, for 865 total.
   Check omissions individually, neighbors, stale and repeated
   places, language scope and reversal to the parent bytes.
4. Compare ordered work separately. Check all 11 Python, 16 JS/TS
   and 25 PHP project identities, equal mode and exact report
   bytes against the parent and cumulative baseline under the
   [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Balance warmed runs and identical binaries. Check elapsed
   time, CPU, startup and allocations. Investigate increases.
5. Follow [verification](../../../../docs/contributing.md#verification).
   Require formatting, build, vet, offline and race suites,
   isolated JS checks, CLI names and architecture checks,
   both size checks, selection, documentation, hosted checks,
   command replay and both trial merge orders for every pair.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/initiatives/scan-declared-facts/91-js-receiver-writes.md` | This contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/langjs/declared_collection_writes_test.go` | Independent examples |
| `scan/internal/langjs/declared_collection_writes_bench_test.go` | Reader costs |
| `scan/internal/langjs/path_modeled.go` | Collection membership |
| `scan/internal/langjs/authorization_participation.go` | Push spelling |
| `scan/internal/langjs/sql_text_pieces.go` | Push spelling |
| `scan/internal/langjs/pollution_path_parts.go` | Exact pair and composed push |
| `scan/internal/langjs/pollution_path_walk.go` | Two composed calls |
| `scan/internal/analysispacks/declared_facts.go` | Category |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Table and shared spellings |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Independent lookups |
| `scan/internal/analysispacks/declared_facts_test.go` | Add category checks and count |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Scoped explanations |

## Delivery

One PR after #1080, 15 counted files and one fixture.
Revert as one unit. Preserve existing assertions, unrelated
explanations, goldens, thresholds, standards, skills and CI.
Keep item 27, contract 25 and Track 2 separate.

**Implementation prompt.** Work only in the assigned checkout.
The lead owns edits and evidence. Use independent scope and
original-reader checks. Stop for conflicting work, changed
behavior, unresolved costs or owner decisions. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish and verify each review and its separate outcome. Tell
Michael when the verified PR is Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Apply the approved collection write category to JavaScript and TypeScript.
