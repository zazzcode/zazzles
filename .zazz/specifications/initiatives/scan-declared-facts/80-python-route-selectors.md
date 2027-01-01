# 80 — Python route selectors

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Inventory](#inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which Python attributes can register a route? The reader that visits a
decorator and the reader that follows a function call share eight
names. Only the second accepts `add_url_rule` as a selector for
generating routes. Keep the separate static report of an unresolved
Flask registration.

Michael owns this T1-10 change. Branch `scan-declared-facts-80-python-route-selectors`
starts at `cd3d108f5` on `scan-declared-facts-79-python-http-verbs`
after [two reviews](https://github.com/zazzcode/zazzles/pull/1067#issuecomment-8271417269)
of [#1067](https://github.com/zazzcode/zazzles/pull/1067).
[Contract 79](79-python-http-verbs.md) supplies the registry and
fixture counts. Its uppercase handler names carry an order that does
not apply to these attributes. Check both trial merge orders with
`stage` and the cumulative comparison through
[#1062](https://github.com/zazzcode/zazzles/pull/1062),
[#1063](https://github.com/zazzcode/zazzles/pull/1063),
[#1064](https://github.com/zazzcode/zazzles/pull/1064),
[#1065](https://github.com/zazzcode/zazzles/pull/1065) and
[#1066](https://github.com/zazzcode/zazzles/pull/1066).
No separate issue or milestone.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

Register `PythonRouteSelector` under the existing `entry` category.
Each key names an exact lowercase attribute. As in
[contract 53](53-python-framework-calls.md), use each exported
string constant as a key in a private table and in the compiled
comparisons. Compare with asking the table for membership. Preserve
the simpler compiled form at comparable cost.

| Attribute | Static decorator | Generated registration | How the reader gets the method |
| --- | --- | --- | --- |
| `get`, `post`, `put`, `patch`, `delete`, `head`, `options` | Yes | Yes | Uppercase the attribute |
| `route` | Yes | Yes | Default to GET. Keep each reader's treatment of explicit methods |
| `add_url_rule` | No | Yes | Default to GET. Follow the generated reader's rules |

- [Static walk](../../../../scan/internal/langpy/routes.go) checks
  the receiver before decorator membership. Preserve positional paths,
  FastAPI `path`, other receivers' `rule`, missing and nonliteral
  path gaps, prefixes and resource classes. For a function under
  `route`, uppercase literal children of `methods` in order, including
  duplicates. The separate call check reports unresolved
  `add_url_rule` only for a verified Flask receiver.
- [Followed calls](../../../../scan/internal/langpy/dynamic_factories.go)
  visit decorators of nested functions at positive depth. Preserve
  adapter priority. A direct `add_url_rule` call requires a function
  in the third positional slot to attempt registration. Keep the
  [lookup](../../../../scan/internal/langpy/dynamic_values.go) of a
  decorated function by name unknown. The call
  returns an unknown value even on a miss.
- [Generated registrations](../../../../scan/internal/langpy/dynamic_registrations.go)
  require depth, attribute syntax and a bound receiver. Keep the gap
  for an unbound receiver before the method check. Keep Flask, FastAPI
  and Quart, the first positional path or `path`, the leading slash
  check, the special default and explicit known method values in their
  original case. Retain sites, limits, mounts, captures and evidence.
- [Inventory](../../../../scan/internal/pipeline/routes.go) calls
  `langpy.Routes(parse.Inventory)` for static routes, gaps and error.
  [Report assembly](../../../../scan/internal/pipeline/pipeline.go)
  calls `langpy.RunWithRegistrations` with inventory, entry and checks
  for a report, registrations and error. In
  [report](../../../../scan/internal/langpy/modules.go), `joinReadings`
  keeps placed routes first and removes generated doubles under its
  existing conditions. Only resolved sites lose their corresponding
  path or registration gaps. Preserve these interfaces and identities.

## Inventory

Count source occurrences separately from places grouped by file,
declaration and word. Of 66 lowercase word boundaries in Python,
45 are exact string literals. The 66 occurrences span 50 places,
45 of them whole. Move 22 literals at 19 places.

| File and declaration | Occurrences to move |
| --- | --- |
| `routes.go` · `pythonSet.routeEntries` | `add_url_rule`, the eight decorator checks and a second `route` for method selection |
| `dynamic_registrations.go` · `pythonStatic.registration` | All nine names and a second `add_url_rule` and `route` for method selection |
| `dynamic_factories.go` · `pythonStatic.call` | `add_url_rule` |

The 44 remaining occurrences at 33 places include 23 exact literals. Explain the
28 remaining whole places in the scoped fixture. Two words still
stand in diagnostic text in `routeEntries`. Check both separately.

| Other use | Words and places |
| --- | --- |
| Client operations in `http_clients.go` | Seven verbs in `clientMethods` and six without `options` in `pythonFlow.outbound` |
| Mapping reads | `get` in `pythonFlow.call`, `pyTableRead`, `pyLookupParts` and `wsgiCallback.call`. The first and last have two exact uses each |
| Request parts and file operation | `get` and `post` in `pyWholeRequestPart` and `delete` in `pythonFlow.pathOperation` |
| Adapter | `post` as a suffix of the qualified aiohttp name in `pythonStatic.adapterCall` |
| Messages and operation labels | `options` in `pythonFlow.commandCall`, `route` in `dynamicRouteEntries`, `adapterEntries`, `adapterCall`, `generalRoute` and `routeEntries`, and `add_url_rule` in `routeEntries` |

Keep the separate qualified aiohttp and Bottle operations. Check
joined, partial and mixed-case uses, including mock patches, SQL words,
route IDs and Falcon's five `on_` names. Leave the four shared reasons
in `logParts`, `pathScope` and `AttachSQLTextSource` unchanged.
Neither `keyedReads` nor `elementLine` has a whole match. Existing
JavaScript and PHP keys do not confer Python membership.

## Verification

1. Independently verify the parent scope, the 41 existing test roots
   and 309 names. Add examples and benchmarks before production edits.
   Verify exact names and repetitions twice per build, without skips.
   Use the `focus` expression in the Bash block of
   [PR #1068](https://github.com/zazzcode/zazzles/pull/1068).
   For the parent, omit the four new roots `TestPythonRouteSelectorNames`,
   `TestPythonRouteSelectorMethods`, `TestPythonRouteSelectorRules` and
   `TestPythonRouteSelectorPaths`. The full selection runs 325 names
   under 45 roots.
2. Check all nine selectors, case misses, receiver and path boundaries,
   defaults, explicit lists, direct handler position and joined results.
   Compare ordered IDs, methods, handlers, source spans and gaps.
   Predict affected and unaffected identities before changing each
   assumption, including an equal-count substitution and an order change.
   Repeat on both readers.
3. Verify nine keys, exact misses and no allocation per lookup. Expect
   95 tables with 854 keys, including 24 Python tables with 230 keys.
   Reverse the production edits to the original bytes.
4. Check all 28 new reasons and the four shared ones individually,
   a stale reason, repeated use and a new place. Expect 838 explanations,
   1,467 Python words at 6,522 places and 793 shared words at 1,930 places.
5. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182),
   verify identities and compare all 11 Python, 16 JS/TS and 25 PHP
   projects in equal mode and byte for byte. Count reader work and
   startup separately. Measure reader allocations and timing, project
   elapsed time and CPU. Warm every build and use at least 24 balanced
   groups with repeated identical executables. Investigate increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, builds, vet, offline suite, affected race tests, six
   CLI checks, three separate non-race JavaScript checks, docs, size
   both ways, test selection, published commands and hosted checks.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Track delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | Index this contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Link the parent and scope |
| `.zazz/specifications/initiatives/scan-declared-facts/80-python-route-selectors.md` | New | Pin both walks |
| `scan/internal/analysispacks/declared_facts_python.go` | Modified | Declare selectors |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Modified | Check exact membership |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Extend the registry count |
| `scan/internal/langpy/routes.go` | Modified | Preserve static decisions |
| `scan/internal/langpy/dynamic_registrations.go` | Modified | Preserve generated decisions |
| `scan/internal/langpy/dynamic_factories.go` | Modified | Keep handler position |
| `scan/internal/langpy/declared_route_selectors_test.go` | New | Check both readings |
| `scan/internal/langpy/declared_route_selectors_bench_test.go` | New | Measure both walks |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Explain 28 other places |

## Delivery

Twelve counted files and one fixture. Standard human review of
registrations and scope. No golden, CI, shared standards, tooling,
item 27 or Track 2 changes. Revert the layer together.

**Implementation prompt.** Independently check the design and original
reader before production changes. The lead owns the draft,
[review passes and outcomes](../../../standards/pr-process.md#review-passes-run-in-series),
verification and notification. Stop for an answer change, unresolved
cost, scope conflict or owner decision. Report verified Ready and
merge order to Michael. Michael retains approval and merge.

## Open questions

None. The nine selectors fit the existing entry category.

## Change log

- 2026-12-31 · Pin the nine lowercase registration selectors.
- 2026-12-31 · Identify the parent and expanded test selections in step 1.
