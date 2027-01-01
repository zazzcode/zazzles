# 78 — Next.js method order

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which named exports of a Next.js App Router route file count as HTTP
methods? Keep the existing seven names, their priority in analysis and
their original order in the route inventory.

Michael owns this T1-10 slice. Branch `scan-declared-facts-78-next-methods`
starts at `abf935b89` on `scan-declared-facts-77-express-verbs` after
[both reviews](https://github.com/zazzcode/zazzles/pull/1065#issuecomment-8269843888)
of [#1065](https://github.com/zazzcode/zazzles/pull/1065).
[Contract 77](77-express-verbs.md) supplies the cumulative JavaScript
declarations and scoped checks after
[#1062](https://github.com/zazzcode/zazzles/pull/1062),
[#1063](https://github.com/zazzcode/zazzles/pull/1063) and
[#1064](https://github.com/zazzcode/zazzles/pull/1064).
Check each comparison and both trial merge orders with `stage`.
There is no separate issue or milestone.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

Use the existing `entry` category and one `JSNextMethod` per exact
export name in `JSNextMethods`. Each row gives its zero-based position.
The lookup must distinguish the first position from an absent key.

| Name | Position |
| --- | ---: |
| GET | 0 |
| HEAD | 1 |
| POST | 2 |
| PUT | 3 |
| PATCH | 4 |
| DELETE | 5 |
| OPTIONS | 6 |

[`langjs`](../../../../scan/internal/langjs/next_routes.go) owns the
JavaScript and TypeScript syntax. Match the visible export name.
Keep declaration resolution, project and folder checks, alias handling,
registration bytes and the separate handler evidence. Do not fold case,
trim, accept `DEL` or interpret these as Express registration spellings.

- `nextRouteEntries` orders exports before filtering them. Its stable
  comparison calls `methodOrder` on both sides. Keep rank seven for
  every miss, including `default`. Preserve source order for ties.
  Keep the default export gap, unresolved bindings, page conflicts and
  private folders. Check this order before later report processing.
- `nextRouteInventory` walks exports in source order and keeps repeated
  methods. A default App export contributes no route. A Pages API file
  retains only its default as `ALL`. Keep the inventory's own skip
  rules. It can still list a route that conflicts with a page.
- [`pipeline.Routes`](../../../../scan/internal/pipeline/routes.go)
  passes `parse.Inventory` to [`langjs.Routes`](../../../../scan/internal/langjs/routes.go)
  and gets `[]analysis.Route`, `[]analysis.Gap` and an error.
  The pipeline sorts the combined inventory later.
- The [pipeline](../../../../scan/internal/pipeline/pipeline.go) supplies
  `parse.Inventory`, entry, checks and options to
  [`langjs.RunWithRegistrations`](../../../../scan/internal/langjs/registrations.go).
  It receives `*analysis.AnalysisReport`, `parse.Registrations` and an error.
  [`parse.Assemble`](../../../../scan/internal/parse/assemble.go) receives
  the JavaScript report. Keep all four interfaces unchanged.

Compare the [ordered startup list](73-php-invocation-order.md#design)
with direct lookups for priority and membership. For the list, sort
one fresh `Names` slice by declared position during initialization.
Keep the four reader accesses and the early rank return. For direct
lookups, derive the missing rank once. Do not index with an unchecked
position. Keep the simpler version at comparable cost. Keep sorting
the exports separate from building the list of available names.

## Verification

1. Verify the actual parent and scope independently. Before production
   edits, independently run the original reader twice. Pin exact test
   and benchmark identities and multiplicities. Repeat on both choices
   and on the submitted reader. Use expectations independent of the rows.
2. Check all seven ranks, similar misses, case, ties, both consumer
   orders, aliases, re-exports, App and Pages defaults, competing files,
   gaps and exact source locations. Exercise the inventory independently
   of analysis. Predict the exact failures and passes on each reader
   when exchanging priorities, changing membership, disturbing a tie
   or changing only one consumer.
3. Check all keys and positions independently, including the zero value
   on misses and no allocation for a table read. Expect 93 tables and
   838 registered keys. Reverse the production change.
4. Reconcile 54 whole occurrences at 48 places, five of them repeated.
   Four whole occurrences are inside longer strings. Two additional
   partial matches are SQL patterns. Check case, joined and assembled
   uses separately. Moving the seven names leaves 40 JavaScript places
   and one in `parse`. Explain each independent meaning. Expect 797
   reasons in the scoped fixture. Verify each omission, a stale reason,
   a repeated place and a new one. Expect 2,914 filtered JavaScript words
   at 18,276 places. Keep the shared reader and its counts unchanged.
5. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182),
   compare all 16 JavaScript, 11 Python and 25 PHP projects in equal
   mode and byte for byte. Verify project identities. Measure actual
   work before timing, including startup and retained order. Detect
   a wrong sequence at equal totals. Compare reader and caller costs,
   allocations, elapsed time and CPU with at least 24 balanced groups
   after warming each build. Use repeated identical binaries as controls
   and investigate increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, both builds, vet, the offline suite, affected race tests,
   six CLI architecture and name checks and three individual non-race
   JavaScript checks. Check docs, test selection, size both ways,
   published instructions and hosted results.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Track delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | List the contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Link role and parent |
| `.zazz/specifications/initiatives/scan-declared-facts/78-next-methods.md` | New | Define this move |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Modified | Declare the seven positions |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Modified | Pin ranks and lookup cost |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Count the new table |
| `scan/internal/langjs/next_routes.go` | Modified | Use the declared method order |
| `scan/internal/langjs/declared_next_methods_test.go` | New | Check analysis and inventory independently |
| `scan/internal/langjs/declared_next_methods_bench_test.go` | New | Measure ranking and entry processing |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Explain 41 unrelated places |

## Delivery

Ten counted files and one fixture. Standard review of reader order
and selection. Keep other language tables, shared standards, goldens,
CI, item 27, tooling and Track 2 unchanged. Revert the layer together.

**Implementation prompt.** Independently verify the contract, original
reader and counts first. The lead owns the draft, [reviews and
outcomes](../../../standards/pr-process.md#review-passes-run-in-series),
verification and notification. Stop for a changed answer, unresolved
cost, scope conflict or owner decision. Notify Michael on verified Ready
with merge order. Michael retains approval and merge.

## Open questions

None. The existing entry category covers method exports.

## Change log

- 2026-12-31 · Pin both orders and the seven method names.
