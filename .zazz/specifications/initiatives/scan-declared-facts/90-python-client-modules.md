# 90 — Python HTTP client module roots

[Declared facts](index.md) · [Approved categories](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A handler registration and an HTTP client call can both put a
path beside a function. The Python reader already checks the
first component of a name to distinguish them. Put the four
client roots in one declared table. Preserve every route,
assignment and qualified request name.

Michael owns this T1-10 change. Branch
`scan-declared-facts-90-python-client-modules` starts at
`cffd40a5f` on `stage`, after the [owner decision](https://github.com/zazzcode/zazzles/pull/1079).
One independent PR. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name)
and [shared design](implementation-plan.md#shared-design).

## Design

The [general reader](../../../../scan/internal/langpy/general_routes.go)
finds paths and handlers in calls, decorators and tuples without
a library name. A client root refines the existing call exclusion.
It tells the reader nothing about which operation ran.

Use the approved `client_module` category for a module root the
reader treats as an HTTP client library. One `PythonClientModule`
membership answers the same case-sensitive question at three sites.
Compare a shared boolean helper with direct calls to
`PythonClientModules.Get`. Keep the simpler form at comparable cost.
Keep the 14 ordinary module names separate. Combining the two
lists would let an ordinary module seed the client object cache.

- `noRouteCall` keeps the early exits for missing functions, await
  and project definitions, including the decorator exception.
  A successful qualification replaces the written root. Test
  language modules before client roots. Only an attribute miss
  needs the object cache. Preserve wrapper depth and class
  precedence in `handed`.
- `clientObjects` selects aliases by the first component of the
  imported module. Keep the lazy per-file cache, skip the walk
  when no import matches and peel calls and attributes on the
  right of each assignment. Keep the entire left side.
- [`packageRequest`](../../../../scan/internal/langpy/general_entries.go)
  keeps the first complete request segment, terminal cases and
  language check. Preserve client names such as `urllib.request`.
  Keep the existing proxy and general-flow checks in
  [`pythonFlow.qualified`](../../../../scan/internal/langpy/values.go).

Python syntax and binding stay in `langpy`. The
[pipeline](../../../../scan/internal/pipeline/pipeline.go) sends
the `*analysis.AnalysisReport` from `langpy.RunWithRegistrations`
to `parse.Assemble` and handles `parse.Registrations` separately.
No shared language selection, policy, request or saved field changes.

## Source inventory

At `cffd40a5f`, line 527 of `general_routes.go` contains the
four keys of `clientModules`. The zero-based first-letter byte
offsets are 19570 for `requests`, 19588 for `httpx`, 19603 for
`urllib` and 19619 for `urllib3`. Only `urllib` also appears
as a whole word in [`standardModules`](../../../../scan/internal/langpy/http_clients.go)
at line 56, byte 3404. Record its separate standard-library meaning.
Preserve the other qualified names, regular expressions, prefixes,
prose, outbound contracts and shared parser.

## Verification

1. Pin the source and references. Run all `Test` functions in
   `general_routes_test.go` plus `TestARequestShowsWhatMadeItsClient`
   twice. Check the selected roots and descendants against
   the parent (13 roots and 150 identities). Recount named groups, additional maps and uses
   outside them.
2. Commit the `TestPythonClientModule` examples and
   `BenchmarkPythonClientModule` before production. Check each
   root in all three decisions independently. Cover import
   direction, local and dotted names, case, near misses,
   ordinary modules, cold and cached assignments, competing
   routes, wrappers, order, spans, gaps and proxy precedence.
   Run the selected identities twice on the original, both
   alternatives and submission without skips. Substitute a
   same-count key and disable individual probes in isolation.
   Predict affected and unchanged tests before running them.
3. `TestPythonClientModules`, `TestDeclaredCategories` and
   `TestDeclaredFactsCount` must confirm the exact set, category,
   misses and zero lookup allocations. Expect 108 tables with
   925 entries overall and 32 with 265 in Python. Remove four
   Python places and one distinct word (`urllib3`). Retain all 844
   explanations and add one. Check each omission, stale and
   neighboring entries, repeated words and language scope.
   Reverse the existing-file edits to recover the parent.
4. Compare ordered work separately from timings. Account for
   unordered import iteration. Compare all 11 Python, 16 JS/TS
   and 25 PHP projects by identity, equal mode and bytes against
   the parent and cumulative baseline under the
   [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Warm executables, balance orders with identical-build controls,
   measure elapsed time, CPU, startup and allocations and
   investigate increases.
5. Follow [verification](../../../../docs/contributing.md#verification).
   Require formatting, build, vet, offline and race suites,
   isolated JS checks, CLI names and architecture checks,
   both size checks, selection, documentation, hosted checks,
   command replay and both trial merge orders.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/initiatives/scan-declared-facts/90-python-client-modules.md` | This contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/langpy/declared_client_modules_test.go` | Three consumers and route evidence |
| `scan/internal/langpy/declared_client_modules_bench_test.go` | Reader costs |
| `scan/internal/langpy/general_routes.go` | Route and assignment lookups |
| `scan/internal/langpy/general_entries.go` | Qualified request check |
| `scan/internal/analysispacks/declared_facts.go` | Category |
| `scan/internal/analysispacks/declared_facts_python.go` | Client roots |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Independent lookups |
| `scan/internal/analysispacks/declared_facts_test.go` | Add category checks and count |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Standard library explanation |

## Delivery

One PR, 12 counted files and one fixture. Revert as one unit.
Preserve all earlier tests, explanations, goldens, thresholds,
standards, skills and CI. Keep item 27, contract 25 and Track 2 separate.

**Implementation prompt.** Work only in the assigned checkout.
The lead owns the edits and evidence. Use independent scope
and original-reader checks. Stop for competing work, changed
behavior, unresolved costs or an owner decision. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish and verify each review and its separate outcome. Tell
Michael when the verified PR is Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Apply the approved client module category to the three existing Python lookups.
