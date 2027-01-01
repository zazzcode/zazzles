# 92 — Python collection writes

[Declared facts](index.md) · [Approved categories](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

The Python reader asks two questions about a call such as
`items.insert(position, value)`. Can the call change the collection?
Which argument does the list store? Keep those decisions independent.
Put the existing names and argument positions in the Python inventory.

Michael owns this T1-5 change. Branch
`scan-declared-facts-92-python-receiver-writes` starts at
`505ac2815` on [#1081](https://github.com/zazzcode/zazzles/pull/1081).
The stack shares a category, registry checks, a fixture and
documentation. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name)
and [shared design](implementation-plan.md#shared-design).

## Design

Use the `receiver_write` category approved in
[#1079](https://github.com/zazzcode/zazzles/pull/1079) and introduced by
[contract 91](91-js-receiver-writes.md). Keep the Python sets
independent from JavaScript, TypeScript and receiver reads.

- [Collection membership](../../../../scan/internal/langpy/path_guards.go)
  uses `PythonReceiverWrites.Get` for ten methods. Preserve
  identifier checks, the first matching receiver and the
  assignment cases. Keep reassignment and literal checks in the
  reader. Compare direct use of the presence result with a
  boolean helper in the old condition.
- [Stored arguments](../../../../scan/internal/langpy/call_effects.go)
  uses `PythonStoredArguments.Get` for three list methods.
  `PythonStoredArgument.Index` is zero for `append` and `extend`
  and one for `insert`. Check presence separately. Preserve
  exact arity, identifier, local binding, stable list,
  combination with the receiver, late values and return.
- Follow the [spelling rule](58-js-receiver-reads.md) at twenty
  narrower uses. Keep the static mutation list, including
  `reverse` and `sort`, and its exclusions. Preserve the two
  static method checks and the earlier WSGI append case.
  Keep WSGI method comparisons separate from protocol names.
  The list steps in the SQL text reader pass the method name
  through unchanged. Keep the two internal `add` labels for
  `+=`. Preserve the independent file operation named `remove`.

No changes to the shared parser, pipeline, saved reports,
decision requests or WSGI keys.

## Source inventory

Offsets count bytes from zero to the first letter in
`scan/internal/langpy` at `505ac2815`. Keep the two `add` labels
in `sql_text_follow.go`. Move the other 33 positions.

| File and line | Names and offsets |
| --- | --- |
| `call_effects.go` 8 | append 195, extend 208, insert 221 |
| `calls.go` 140 | append 5233 |
| `dynamic_mutations.go` 114 | append 3447, extend 3457, insert 3467, pop 3477, clear 3484, update 3493, setdefault 3503, remove 3517 |
| `dynamic_values.go` 391 | setdefault 11281 |
| `dynamic_values.go` 409 | append 11787 |
| `path_guards.go` 14 | add 313, update 326, append 342, extend 358, insert 374 |
| `path_guards.go` 15 | pop 391, remove 404, discard 420, clear 437, setdefault 452 |
| `sql_text_follow.go` 151 | add 4496, extend 4503 |
| `sql_text_follow.go` 153 | append 4591 |
| `sql_text_follow.go` 199 | add 6043 |
| `sql_text_follow.go` 209 | append 6400, extend 6418 |
| `sql_text_follow.go` 211 | insert 6587 |
| `wsgi_walk.go` 372 | pop 12213, setdefault 12232 |
| `wsgi_walk.go` 376 | pop 12484 |
| `wsgi_walk.go` 421 | pop 13994 |

These 35 literals occupy 34 whole places. Two uses of `pop`
in `wsgiCallback.call` share a place. Keep five partial places
unchanged, two in Python and three in the shared parser.
The filtered list already omits `update`. It retains `add` and
the partial match for `insert`.

## Verification

1. Pin references, source positions and both inventories,
   including uses outside the lists. Run
   `TestCommandGuardAllowlistDefinitions`,
   `TestKnownValueOfTheStaticReader`, `TestPythonCallbackMutation`,
   `TestPythonCallbackWSGI`, `TestPythonContainerWrite`,
   `TestPythonFiniteRegistryFreezeBounds`,
   `TestPythonFiniteStringReceivers`, `TestPythonSQLTextFollow`,
   `TestWSGICallableForms`, `TestWSGIPathsBesideATable` and
   `TestWSGIChangedTable` twice on the parent. Expect eleven
   roots and 83 identities.
2. Commit `TestPythonCollectionWrite` examples and
   `BenchmarkPythonCollectionWrite` before production.
   Cover all ten methods, a miss with one argument, stored
   index zero, distinct insert arguments, arity and binding
   checks, assignment, narrower uses and unrelated meanings.
   Check the original, alternatives and submission twice by
   exact identity without skips. Predict affected and unaffected
   cases for same-count substitutions, order, spans and repeats.
3. `TestPythonReceiverWriteLookup`, `TestPythonStoredArguments`,
   `TestDeclaredCategories` and `TestDeclaredFactsCount` check
   independent roles, precise keys, misses, argument positions
   and zero lookup allocations. Expect 111 tables with 949
   entries, including 34 with 278 for Python. Remove 32 Python
   places and seven filtered words. Replace two collection
   explanations for `remove` with two operation labels for
   `add`. Keep the other 863. Verify individual omissions,
   stale and nearby entries, repeated places, language scope
   and reversal to the parent bytes.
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
| `.zazz/specifications/initiatives/scan-declared-facts/92-python-receiver-writes.md` | This contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/langpy/declared_collection_writes_test.go` | Independent examples |
| `scan/internal/langpy/declared_collection_writes_bench_test.go` | Reader costs |
| `scan/internal/langpy/path_guards.go` | Collection membership |
| `scan/internal/langpy/call_effects.go` | Stored argument |
| `scan/internal/langpy/calls.go` | WSGI append |
| `scan/internal/langpy/dynamic_mutations.go` | Static method list |
| `scan/internal/langpy/dynamic_values.go` | Static evaluation |
| `scan/internal/langpy/sql_text_follow.go` | List step names |
| `scan/internal/langpy/wsgi_walk.go` | Method comparisons |
| `scan/internal/analysispacks/declared_facts_python.go` | Two tables and spellings |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Independent lookups |
| `scan/internal/analysispacks/declared_facts_test.go` | Two additional counts |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Scoped explanations |

## Delivery

One PR after #1081, 16 counted files and one fixture.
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

- 2027-01-01 · Keep Python collection membership separate from stored arguments.
