# 79 — Python HTTP verbs

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which verbs can identify a handler in the Python reader? Keep the
seven exact uppercase names. Preserve both the general reader's choice
of handlers and the declaration order of Flask-RESTX resource methods.

Michael owns this T1-10 slice. Branch `scan-declared-facts-79-python-http-verbs`
starts at `f7c588475` on `scan-declared-facts-78-next-methods` after
[both reviews](https://github.com/zazzcode/zazzles/pull/1066#issuecomment-8270549486)
of [#1066](https://github.com/zazzcode/zazzles/pull/1066).
[Contract 78](78-next-methods.md) supplies the cumulative counts and
shared SQL explanation. [Contract 76](76-python-logger-methods.md)
supplies the previous Python registry. Check the whole chain from
[#1062](https://github.com/zazzcode/zazzles/pull/1062) through
[#1063](https://github.com/zazzcode/zazzles/pull/1063),
[#1064](https://github.com/zazzcode/zazzles/pull/1064) and
[#1065](https://github.com/zazzcode/zazzles/pull/1065).
Verify both trial merge orders with `stage`. No separate issue or milestone.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

Use the existing `entry` category. Each `PythonHTTPVerb` in
`PythonHTTPVerbs` records the zero-based position that the general
reader uses when looking for handlers. Distinguish position zero
from a missing key. Keep the order separate from the JavaScript one.

| Name | Position |
| --- | ---: |
| GET | 0 |
| POST | 1 |
| PUT | 2 |
| PATCH | 3 |
| DELETE | 4 |
| HEAD | 5 |
| OPTIONS | 6 |

The [general reader](../../../../scan/internal/langpy/general_routes.go)
builds its list once from a fresh `Names` slice ordered by position.
Keep syntax and case conversion in the reader. Compare using the
ordered list for membership with asking the table directly. Include
the existing compiled check for resource methods in the baseline.
If needed, retain that switch using declaration constants as in
[contract 53](53-python-framework-calls.md). Keep the simplest form
at comparable cost. Never use an unchecked position as an index.

- `handlers` visits each verb in order. Without a mapping try bare,
  `on_` and `do_` in that order, lowercase then uppercase for each.
  Keep all matches. A nonempty mapping restricts selection even if
  it yields nothing. Preserve absent mapped handlers, `__call__`,
  external owners, functions and the fallback in `handlersIn`.
- `verbTable` walks pairs, requires literal keys and values and keeps
  the last assignment to a recognized uppercase key. Keep empty values.
- `methodsOfCall` first tries the final component after a dot or
  underscore. In a decorator an explicit `methods` value takes
  precedence over the other operands. Otherwise read positional
  arguments then keyword values. `verbTexts` accepts literal strings
  and one level of lists, tuples and sets. Keep duplicates, source
  order, misses, lack of trimming and nil results. The generated
  registration check, deferred calls and star imports still use the
  same helpers. Keep route limits and later method placement unchanged.
- [`routeEntries`](../../../../scan/internal/langpy/routes.go) checks
  methods of a recognized Flask-RESTX resource class in source order.
  Keep decorated methods, repetitions, aliases, handler and
  registration evidence, route IDs and gaps. The same seven names
  apply after uppercasing the function name. Their ranks have no
  bearing on this walk. Keep the default `GET` on a function and the
  explicit method list that can contain other strings. The lowercase
  decorator selectors and Falcon's five-method adapter are separate.

[Pipeline inventory](../../../../scan/internal/pipeline/routes.go)
calls `langpy.Routes(parse.Inventory)` for `[]analysis.Route`,
`[]analysis.Gap` and an error. It combines and sorts routes later.
[Report processing](../../../../scan/internal/pipeline/pipeline.go)
calls [`langpy.RunWithRegistrations`](../../../../scan/internal/langpy/registrations.go)
with the inventory, entry and checks for `*analysis.AnalysisReport`,
`parse.Registrations` and an error. Through `withValueUses`,
[`report`](../../../../scan/internal/langpy/modules.go) joins static
and generated readings, visits general entries and later calls
[`starRoutes`](../../../../scan/internal/langpy/star_routes.go).
Preserve these interfaces, the inventory boundary and assembly.

## Verification

1. Before production changes, independently verify the parent and
   original reader. Run the same tests twice on each version with
   exact identities, counts and no skips. Include the 16 existing
   roots with 215 names and direct examples for calls, mappings,
   handler selection and resource methods. Pin benchmark identities.
2. Check both orders before any report sorting. Change one priority,
   one membership, one precedence decision and one resource-only
   choice separately. Predict failures and unaffected names first.
   Check a wrong result at equal length. Repeat on both versions.
3. Verify seven exact keys, positions, misses, presence and no
   allocation per lookup. Expect 94 tables and 845 keys, including
   23 Python tables with 221 keys. Reverse both reader edits and
   the declaration to the original bytes.
4. Account for all 34 exact uppercase occurrences at 26 Python
   places, including three repeated places. Moving 14 leaves 20
   occurrences at 13 places. Explain each. Verify the remaining
   `GET` in `routeEntries`. Check mixed case, suffixes, partial and
   joined uses separately. The shared SQL place and two SQL patterns
   stay unchanged. Expect 810 scoped explanations, 1,467 Python words
   at 6,539 places and 793 shared words at 1,930 places. Check each
   omission, a stale reason, a repeat and a new place.
5. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182),
   compare all 11 Python, 16 JS/TS and 25 PHP projects in equal mode
   and byte for byte. Confirm project identities. Measure actual
   startup and reader work separately from timing. Check visit
   sequences and repetitions independently of totals. Compare
   alternatives, reader costs, allocations, elapsed time and CPU
   in at least 24 balanced groups after warming every build.
   Include repeated identical executables. Investigate increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, both builds, vet, the offline suite, affected race
   tests, six CLI checks and the three separate non-race JavaScript
   checks. Check docs, test selection, size both ways, published
   instructions and hosted results.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Track delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | List the contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Link role and parent |
| `.zazz/specifications/initiatives/scan-declared-facts/79-python-http-verbs.md` | New | Define this move |
| `scan/internal/analysispacks/declared_facts_python.go` | Modified | Declare the seven positions |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Modified | Check positions and costs |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Count the table |
| `scan/internal/langpy/general_routes.go` | Modified | Preserve handler order and membership |
| `scan/internal/langpy/routes.go` | Modified | Check resource methods |
| `scan/internal/langpy/declared_http_verbs_test.go` | New | Pin the four readers |
| `scan/internal/langpy/declared_http_verbs_bench_test.go` | New | Measure reader cost |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Explain 13 other places |

## Delivery

Eleven counted files and one fixture. Standard human review of
selection, order and timing. Keep goldens, CI, shared standards,
tooling, item 27 and Track 2 unchanged. Revert this layer together.

**Implementation prompt.** Check the contract, counts and original
behavior independently before changing the reader. The lead owns
the draft, [reviews and outcomes](../../../standards/pr-process.md#review-passes-run-in-series),
verification and notification. Stop for a changed answer, unresolved
cost, scope conflict or owner decision. Notify Michael when GitHub
confirms Ready, with merge order. Michael retains approval and merge.

## Open questions

None. Handler selection fits the existing entry category.

## Change log

- 2026-12-31 · Pin the seven verbs and their two orders.
