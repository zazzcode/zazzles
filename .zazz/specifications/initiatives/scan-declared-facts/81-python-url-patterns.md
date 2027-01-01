# 81 — Python URL patterns and includes

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A route can pair a path with a function, or put a list of routes
under a prefix. The general reader recognizes paths that start with
a slash, including those in calls, decorators and tuples. That rule
alone cannot tell whether `'news/'` is a path or whether a call in
the second position supplies another list. Keep the existing
qualified names that give the reader this information.

Michael owns this T1-10 change. One branch
`scan-declared-facts-81-python-url-patterns` starts at `24ede08b9`
on `stage` after [#1068](https://github.com/zazzcode/zazzles/pull/1068).
No other feature, issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Use two membership tables under `entry` in the Python rows file.
As in [contract 53](53-python-framework-calls.md), each key is the
qualified name the reader already has. These calls have different
roles from the [verbs](79-python-http-verbs.md) and
[attributes](80-python-route-selectors.md).

| Key | Row type | General reader | Adapter |
| --- | --- | --- | --- |
| `django.urls.path` | `PythonURLPattern` | First path operand | Pattern |
| `django.urls.re_path` | `PythonURLPattern` | First path operand | Pattern |
| `django.conf.urls.url` | `PythonURLPattern` | First path operand | Pattern |
| `django.urls.include` | `PythonURLInclude` | Mount | No pattern |
| `django.conf.urls.include` | `PythonURLInclude` | Mount | No pattern |

Eight literals occupy eight file, declaration and word combinations.
In [general_paths.go](../../../../scan/internal/langpy/general_paths.go)
the three keys in `relativePaths` start at bytes 414, 440 and 469
on line 14. The two in `mounts` start at 532 and 561 on line 15.
In [adapterCall](../../../../scan/internal/langpy/entry_adapters.go#L105)
the first three recur in the order `re_path`, `url`, `path` at bytes
3394, 3417 and 3441. Count from zero at the first letter. Leave
`urlpatterns`, the framework label, the Pyramid method `include`,
diagnostics, comments and unrelated spellings alone.

Replace the two Boolean maps with `PythonURLPatterns.Get` and
`PythonURLIncludes.Get`. Compare sharing the pattern lookup in the
adapter with retaining its compiled cases using constants from the
declaration. Prefer the simplest at comparable cost. A table hit
only identifies a name. In particular, keep these decisions in
`scan/internal/langpy` in their original order.

- Resolve imports after checking the node kind. Keep the nil guard
  on mounts and the extra environment and invalidation checks of
  the generated reader. Do not change shadowing.
- Keep the first operand rule in `paths`, even when another operand
  looks like a path. Retain the generic slash check on a miss.
  Keep `addLater` and the second operand exclusion in `visit`.
- In `findMounts` and `prefixesAt`, preserve file and list selection,
  inline includes, repeats, anchor removal and the depth limit.
- In `adapterCall`, keep aiohttp first. Require a known path and a
  function in the same module. Leave complex patterns unresolved.
  Keep GET before POST and preserve consumption of a top-level
  `urlpatterns` assignment.

Only typed membership and any string constants cross from
`analysispacks` to `langpy`. The pipeline still consumes the same
`analysis.Route` and `analysis.Gap` records. No new shared conditional,
syntax support, language dependency, policy or saved field.

## Verification

1. Recount the keys and declarations on the parent. Inspect partial
   matches, composed names, aliases and other languages. Check the
   parent selection in the PR's Bash block without the seven new
   roots below. Expect 168 names under 28 roots including four
   small and large pairs in `TestRelevantSourceOfTheRegistration`.
2. Add these tests and `BenchmarkPythonURLCalls` first. Verify 180
   identities under 35 roots twice on the original, both candidates
   and the submitted reader. Require all runs to pass without skips.

   | New test | Distinguishing observation before sorting |
   | --- | --- |
   | `TestPythonURLPatterns` | All three qualified constructors, general paths and adapter dispatch |
   | `TestPythonURLIncludes` | Both includes suppress a deferred handler and supply an inline prefix |
   | `TestPythonURLBindings` | Import aliases, local replacement, miss, nil mount, non-call and later operand |
   | `TestPythonURLMountOrder` | Named list, tuple, duplicate prefixes, recursion bound and cache |
   | `TestPythonURLFiles` | Module and list selection across files |
   | `TestPythonURLAdapterBounds` | Position, missing, unknown and foreign operands, complex patterns and neighboring calls |
   | `TestPythonURLReadings` | Compare generated and general routes, unresolved handler, spans, gaps, IDs and order with and without a known route |

3. Predict exact failures under isolated substitutions at all eight
   sites. Include an order change that preserves counts. Check
   unchanged identities too. Reverse the production edits byte for
   byte. Test each declared key, misses and zero allocations with
   `TestPythonURLCalls`. Expect 97 tables and 859 keys including 26
   Python tables and 235 keys. Keep all 838 scoped explanations.
   Check dotted names in every reader, adjacent and repeated uses,
   and the unchanged architecture baseline.
4. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   check all 11 Python, 16 JS/TS and 25 PHP project identities in
   equal mode and compare bytes to the parent and pre-74 baseline.
   Count ordered work separately from timing. Warm all executables.
   Compare allocations, elapsed time and CPU over at least 24
   balanced groups with repeated identical binaries. Investigate
   increases and report uncertainty.
5. Run [contributor checks](../../../../docs/contributing.md#verification),
   formatting, builds, vet, offline suite, affected race tests, six
   CLI checks, the three separate non-race JS tests, documentation,
   size with and without the body, test selection, published commands
   and hosted checks.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Record the handoff and merged parents |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Index this specification |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Link this slice |
| `.zazz/specifications/initiatives/scan-declared-facts/81-python-url-patterns.md` | Add this contract |
| `scan/internal/analysispacks/declared_facts_python.go` | Declare both roles |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Check the rows |
| `scan/internal/analysispacks/declared_facts_test.go` | Extend the inventory |
| `scan/internal/langpy/general_paths.go` | Read both tables |
| `scan/internal/langpy/entry_adapters.go` | Share the pattern names |
| `scan/internal/langpy/declared_url_patterns_test.go` | Add the reader cases |
| `scan/internal/langpy/declared_url_patterns_bench_test.go` | Add reader measurements |

## Delivery

One PR, eleven counted files. Review the two uses of a pattern
together. Revert the slice as a unit. No changes to fixtures, goldens,
CI, thresholds, shared standards or skills. Item 27 and Track 2 stay
separate.

**Implementation prompt.** Use one assigned checkout. The lead owns
the listed edits and local run log. Have independent agents check
scope and the original tests before production changes. Complete
each verification step above. Stop for a conflicting writer, changed
behavior, unresolved cost or owner decision. Open a draft and follow
[review and response](../../../standards/pr-process.md#review-passes-run-in-series)
with fresh reviewers. Report verified Ready and merge order to
Michael. Michael retains approval and merge.

## Open questions

None. Both roles fit the existing entry category.

## Change log

- 2026-12-31 · Pin the five qualified names and both readings.
