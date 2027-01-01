# 99 — Qualified Python decoder names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Inventory](#inventory) · [Design](#design) · [Verification](#verification) · [Delivery](#delivery) · [Change log](#change-log)

## Intent

A decoder transfers the content of its arguments to the result.
Five qualified names select this behavior in the Python reader.
A different check accepts only the two query parsers. A third
accepts only one of them. Give each spelling one owner and preserve
the answer at every call site.

Michael owns the project and this T1-5 and T1-9 change. No separate
issue or milestone applies. Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[applicable standards](../../../standards/index.yaml),
[roles](implementation-plan.md#the-tags-one-table-for-each-category)
and [table schema](../../../architecture/declared-facts.md#schema).

## Inventory

At `f8eb2c3fe`, search non-test Go strings and constant references
for all five qualified names, their component words, split names and
patterns. Follow Go references through the lookup and its callers.
These are zero-based byte offsets of the first letter of a literal
or of the Go identifier after `analysispacks.`. Paths in the table
are relative to `scan/internal/langpy`.

| File | Positions in source order | Question |
| --- | --- | --- |
| [decode.go](../../../../scan/internal/langpy/decode.go) | 389, 429, 456, 496, 536 | Does decoding transfer argument content? |
| [deserialization.go](../../../../scan/internal/langpy/deserialization.go) | 10739, 10768, 10788, 10821, 10846 | Does this gap represent a known transfer? |
| [command.go](../../../../scan/internal/langpy/command.go) | 20784, 20809 | Does this gap represent query parsing? |
| [calls.go](../../../../scan/internal/langpy/calls.go) | 11763 | Does the unresolved call retain the previous protection? |
| [summary_witness.go](../../../../scan/internal/langpy/summary_witness.go) | 8828, 8857 | Can a summary read this call directly? |
| [wsgi_tables.go](../../../../scan/internal/langpy/wsgi_tables.go) | 4566, 4601 | Can the WSGI walk pass through this call? |

The first two rows each contain these five `urllib.parse` members in
order, among other names in the second row.

| Member | Existing or new constant | Other uses above |
| --- | --- | --- |
| `unquote` | Existing `PythonUnquote` | Summary and WSGI |
| `unquote_plus` | Existing `PythonUnquotePlus` | Summary and WSGI |
| `unquote_to_bytes` | New `PythonUnquoteToBytes` | None |
| `parse_qs` | New `PythonParseQS` | Query parsing and unresolved calls |
| `parse_qsl` | New `PythonParseQSL` | Query parsing |

Nine positions are string literals and eight refer to the existing
constants. Leave the last two files unchanged. The [path rows](32-python-path-tables.md)
also use the first two constants. In [the shared parser](../../../../scan/internal/parse/path_claims.go)
the bare members at 2691 and 2732 and the pattern at 7349 and 7357
have a different key. Keep them, the module `urllib.parse`, unrelated
URL operations and the bare method `decode` unchanged.

## Design

Use the existing [content effect](46-php-string-transforms.md#implementation-decisions)
category. It describes how a call retains argument dependencies and
whether it changes an argument. In `analysispacks/declared_facts_python.go`
declare `PythonDecodeCalls` with five empty `PythonDecodeCall` rows.
The table supplies membership. Python syntax, binding and evidence
stay in `langpy`. No shared language choice, policy or saved field changes.

1. Build `pyDecodeCalls` once from `Names()`. Keep the live boolean
   map checked by [TestPythonPathNameConsumers](../../../../scan/internal/langpy/path_tables_test.go).
   Using `Get` directly would leave that test checking a detached index.
   Compare the startup cost and direct alternative in scratch.
2. Preserve the missing function check and `pythonFlow.qualified` on
   the original function text. On a match evaluate positional then
   keyword values once each. Copy dependencies before updating them.
   Keep empty, raw and unknown protection. Other values become unknown.
   Preserve `call_argument_dependency` and the early return before
   `noteOpen` and `call`. A miss continues through the ordinary reader.
3. Use constants in the three other comparisons. Deserialization
   resolves its own binding, checks reassignment and accepts additional
   transfers. Replacing its five cases with a decoder probe would add
   work on misses and couple future additions to a second decision.
   Compare that alternative separately. The command and path gap readers
   share the query pair after `pythonSet.qualified`. The fallback in
   `call` checks only `parse_qs` after its own function selection.
4. Preserve both WSGI checks. [The walk](../../../../scan/internal/langpy/wsgi_walk.go)
   first checks the written name for environment propagation. Later it
   checks shadowing before the written or qualified name. Never widen
   the WSGI, path or summary pair.

## Verification

1. Confirm the inventory independently on the actual parent.
   Commit the design, then reader tests and benchmarks before
   production. The six test files for declarations, deserialization,
   flow phase three, path tables, rebound names and WSGI entries
   supply 40 roots and 409 identities on the reviewed parent. Derive
   exact names and multiplicities independently. Run twice on each
   reader without skips. Obtain independent original-reader verification.
2. Exercise all five names, misses, aliases, shadowed and missing
   imports, mixed arguments, unchanged source values and evidence order.
   Probe each other consumer independently, including the fallback
   with a parenthesized callee in the second walk. Check the three
   narrower sets and both WSGI checks. Swap a key at fixed count,
   omit a row and change a single comparison in scratch. Verify the
   intended tests fail and unrelated probes still pass. Reverse the
   edits and recover every parent file exactly.
3. Check exact names, misses and allocation-free lookups. Add one
   table and five entries to the registry. The count rises from 117
   tables and 1,029 entries to 118 and 1,034. Python goes from 35
   tables and 292 entries to 36 and 297. Expect Python to lose three
   quoted words and nine places
   from 1,428 and 6,412. Keep all 906 scoped reasons, other reader
   inventories and the architecture golden.
4. Compare ordered work separately from cost. Check warm balanced
   same-binary controls, CPU, elapsed time, startup and allocations
   and investigate increases. Verify ordered IDs, equal mode and
   bytes for 11 Python, 16 JS/TS and 25 PHP fixture projects against
   both the parent and the cumulative baseline.
5. Run [contributor checks](../../../../docs/contributing.md#verification),
   ordinary and race suites, isolated JS tests, documentation, names,
   selection, both size checks, hosted CI and coordinated trial merges.

## Delivery

One PR, estimated 14 counted files. Change this contract, the plan
and both indexes, the first four reader files above, the Python rows,
`declared_facts_python_test.go` and the expected count in
`declared_facts_test.go`. Add `declared_decode_calls_test.go`,
`declared_decode_subsets_test.go` and `declared_decode_calls_bench_test.go`
in `langpy`. Keep the test-change alert. Revert as one unit.

**Implementation prompt.** Use the assigned checkout and ignored
Python log. Start from [#1097](https://github.com/zazzcode/zazzles/pull/1097)
at `f8eb2c3fe`, following [#1093](https://github.com/zazzcode/zazzles/pull/1093)
and [#1096](https://github.com/zazzcode/zazzles/pull/1096). Follow
[the work order](implementation-plan.md#the-order-of-work) and
[review rules](../../../standards/pr-process.md#review-passes-run-in-series).
Preserve existing test expectations, thresholds and public output.
Keep contract 25, WSGI changes, item 27, Track 2 and external calls
out of scope. Stop affected work for competing edits, changed behavior,
unexplained cost or an owner decision. Publish and verify independent
reviews and separate outcomes. Michael approves and merges.

## Change log

- 2027-01-01 · Rechecked the inventory on the reviewed PHP account
  sources parent. Updated the delivery order, totals and scoped
  reason count. The Python files and all 17 positions are unchanged.
- 2027-01-01 · Initial scope and independent inventory on the reviewed
  Python language roots change.
