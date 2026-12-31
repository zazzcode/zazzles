# 57 — Python callbacks

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-30

[Scope](#scope) · [Readers](#readers) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Scope

Preserve the Python reader's current answers about a call that may
invoke a supplied callable. Michael chose `callback` for this question.
The entries include `isinstance` and `callable`. This is a statement
about classification in the reader. It makes no runtime prediction.

Michael owns the project and deliverable. No separate Feature applies.
One T1-9 slice. Use branch `scan-declared-facts-57-python-callbacks`
on `stage` after [#1031](https://github.com/zazzcode/zazzles/pull/1031).
Recheck integration before each push. No issue or milestone. Use the
[orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[Scan instructions](../../../../scan/AGENTS.md), [shared design](implementation-plan.md#shared-design)
and applicable [standards](../../../standards/index.yaml).

## Readers

At `5177661a3` the Python reader has 1,500 words in 6,623 places.
Follow all declarations, dotted, partial, case-folded, pattern and
split spellings again on the submitted parent. Check related uses in
the other readers and shared parser. Move 39 declaration and word
pairs. Keep the ten pairs below with different meanings.

In [the Python rows](../../../../scan/internal/analysispacks/declared_facts_python.go)
add two membership tables. Use direct reads when performance is
comparable. Use one key constant for each spelling with a second
consumer. Keep each caller's existing subset independent.

| Row | Keys |
| --- | --- |
| `PythonCallback` | map, filter, sorted, min, max, iter, isinstance, callable |
| Same row, qualified names | functools.reduce, functools.cmp_to_key, functools.wraps, functools.update_wrapper, itertools.groupby, re.sub, re.subn, heapq.nlargest, heapq.nsmallest, threading.Thread, threading.Timer, multiprocessing.Process, asyncio.to_thread, atexit.register, signal.signal |
| `PythonCallbackMethod` | sort |

Change only these comparisons or spellings in `scan/internal/langpy`.

| File | Preserve |
| --- | --- |
| [function_uses.go](../../../../scan/internal/langpy/function_uses.go) | For a missing call return false. Test attribute sort before qualification. A nonempty resolution answers directly even on a miss. Only the fallback checks the two module maps. |
| [calls.go](../../../../scan/internal/langpy/calls.go) | Only threading.Thread builds the existing thread value here. Timer is still a callback. |
| [dynamic_mutations.go](../../../../scan/internal/langpy/dynamic_mutations.go) | sort as the existing member spelling in the mutation decision |
| [page_calls.go](../../../../scan/internal/langpy/page_calls.go) | Eight plain names in the builtin list. Adding a callback must never expand that list. Keep open and every other builtin. |
| [log_content.go](../../../../scan/internal/langpy/log_content.go) | isinstance in the existing harmless call check |
| [wsgi_tables.go](../../../../scan/internal/langpy/wsgi_tables.go) | filter, sorted and iter retain parts of their arguments |
| [wsgi_walk.go](../../../../scan/internal/langpy/wsgi_walk.go) | Keep the narrower raw-result check on the spelling filter, after its current binding and name checks. |

Add ten precise entries to [other meanings](../../../../scan/cli/testdata/reader-names-other-meanings.txt).
Retain the four map labels in wsgi_tables.go, the filter keyword in
path.go, min and max options in both validation declarations and
the callable label in the shared parser's register. Preserve earlier
exceptions. Keep Go imports and partial words outside this list.
Check the remaining phrase ending in “callable:” separately.

## Checks

1. Before production edits exercise the original reader. Repeat all
   cases unchanged twice on each reader. Check every spelling, alias,
   local shadow, resolved miss, wrong module, missing call and the bare
   and attribute forms of sort. Confirm the resolved key or fallback
   path in each case. Use a known local spelling imported from an
   unrelated module. An incorrect fallback would then change the answer.
2. Verify the three uses of languageCallback with parsed examples.
   Check a function supplied as an argument, a keyword, a named value,
   an inline lambda, a use outside an argument and an unknown callee.
   For an isolated worker inside a function, check the language edge,
   caller identity and enclosing span against the handed reference for
   an unknown callee. Compare module scope separately. Verify collection
   is enabled. Use named and direct inline arguments in separate cases.
   Require the original site, line and definition spans for both on a
   miss and their absence on a hit. Disable each of the three conditions
   alone. An assigned lambda exercises a different branch.
3. Check each narrower result independently.
   Verify the 53 builtins against a separate list, even after adding a
   temporary callback. Compare Thread and Timer on their ordinary forms,
   then supply the same parsed target and argument tuple to both. Check
   both qualified names and the thread target, evidence and start path.
   A Timer without a target could conceal a wrong dispatch. Compare
   isinstance with callable and a shadow. Compare sort with copy on a
   module variable in separate examples. Check all three WSGI operations
   with a positional path whose raw flag is set. Require the path to
   survive, the flag to clear only for filter and the environment itself
   to pass when supplied instead. Compare a local shadow and an unrelated
   import bound to filter. The original spelling still matters here.
   In isolated overlays substitute one key without changing counts
   and break each narrower comparison in turn.
   Require an affected failure and unaffected neighbor in every case.
4. Require exact keys, misses, zero lookup allocations, coverage from
   positive examples and all 62 prior tables and 570 rows unchanged.
   Expect two additional tables with 24 rows, 1,481 Python words
   at 6,584 places and no other inventory changes. Verify every
   removal and all five scoped checks plus the architecture baseline.
   Preserve previous expectations.
5. Apply the [in-worktree agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Verify sources, binaries, active tests and project identities.
   Compare 25 PHP, 16 JS and 11 Python projects in equal mode and by
   bytes. Measure real callers and projects in isolation after warmup.
   Include allocations, elapsed and CPU, paired differences and percentages,
   both orders, at least 24 balanced groups and same-build controls.
   Investigate increases. Stop for unexplained cost or output differences.
6. Require formatting, both builds, vet, documentation checks, both sizes,
   test selection, full offline suite, affected race checks, scoped race
   checks and the three non-race proofs. Preserve CI and goldens.

## Delivery

Estimate 18 counted files. Add this contract and update the two indexes
and plan. Modify the seven listed Python files, rows, table counts,
Python lookup tests and other meanings. Add reader, coverage and narrower
consumer tests in langpy. Revert together to restore the original names.
No migration. Record original and submitted evidence in the
[execution log](../../../standards/agent-execution.md#execution-records).
Require an independent contract review, draft with the test-change
warning, fresh [review passes](../../../standards/pr-process.md#review-passes-run-in-series),
published outcomes and verified integrated and hosted results. The lead
confirms Ready. Michael approves and merges.

## Open questions

No new category. Keep other callbacks, the separate item 27, #921
and Track 2 outside this change. No module downloads, external samples
or live models.

## Implementation and review change log

Independent contract review identified cases where a missing input or
an unobserved site could conceal a wrong lookup. The acceptance checks
now separate equal-shaped thread arguments, the retained WSGI path and
both named and inline sites. Rechecking the parent confirmed that
only Thread entered the worker, even with identical named arguments.
A qualified miss for filter still retained the argument path in WSGI.

The branch began on #1031. After Michael merged it, the three
unpublished commits moved to stage at `f68e63564`. Their patches and
the trial merge tree matched. The 18 planned files for
[#1033](https://github.com/zazzcode/zazzles/pull/1033) count as 17
plus one fixture for the list of other meanings.
