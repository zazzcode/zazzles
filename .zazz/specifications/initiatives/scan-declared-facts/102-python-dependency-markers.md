# 102 — Python dependency markers

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Inventory](#inventory) · [Design](#design) · [Verification](#verification) · [Delivery](#delivery) · [Change log](#change-log)

## Intent

A FastAPI handler can have a parameter named in the route and still
receive a value from a dependency. The Python reader corrects the
recorded origin to `http.path` for a path capture, then to `unknown`
when the parameter has a dependency marker. Give the four existing
names one owner. Preserve the precedence and all binding decisions.

Michael owns the project and this T1-10 change. No separate issue
or milestone applies. Compare `scan-declared-facts-102-python-dependency-markers`
with `scan-declared-facts-101-php-transfer-names` at `42ce1aaae`.
Three reviewed changes were unmerged at parent selection.

- [#1114](https://github.com/zazzcode/zazzles/pull/1114) adds
  `.zazz/specifications/initiatives/scan-declared-facts/101-php-transfer-names.md`.
  Put this contract after [101](101-php-transfer-names.md) in both dated indexes.
- [#1099](https://github.com/zazzcode/zazzles/pull/1099) at `a238170fd` adds
  `.zazz/specifications/initiatives/scan-declared-facts/100-js-axios-url-methods.md`.
  It moves seven Axios methods and removes seven scoped explanations.
- [#1102](https://github.com/zazzcode/zazzles/pull/1102) at `a61f413ad`
  registers two Agent readers in `tools/testselect/docs_test.go` and checks
  their selection in `tools/testselect/sample_readers_test.go`.

None of these changes modifies the Python reader.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[roles](implementation-plan.md#the-tags-one-table-for-each-category)
and [table schema](../../../architecture/declared-facts.md#schema).

## Inventory

At `42ce1aaae`, the switch in
[pythonDependencyBinding](../../../../scan/internal/langpy/input_facts.go)
uses the following exact keys. Positions are zero-based byte offsets
of each first letter in the original file.

| Qualified call | Offset |
| --- | ---: |
| `fastapi.Depends` | 1999 |
| `fastapi.Security` | 2018 |
| `fastapi.params.Depends` | 2038 |
| `fastapi.params.Security` | 2064 |

Each occurs once, all on line 52. Compare the full names, components,
split spellings, patterns and references across readers and shared
parser. The framework label `fastapi` gates the parameter check on
an already selected route.
The container `_params`, logging parameters, upload annotations and
bare members answer other questions. Leave them alone.

## Design

`scan/internal/langpy` owns the syntax. `pythonFlow.source` calls
`recordInput`, which asks `pythonDependencyBinding` about a parameter.
`pythonSet.assemblePythonInputs` looks up the invocation and
`analysis.Evidence` and puts the origin in an `analysis.InputValueFact`
within `analysis.InputFacts`. The shared [parse.Assemble](../../../../scan/internal/parse/assemble.go)
combines the resulting `analysis.AnalysisReport` with other reports.
[analysispacks.Select](../../../../scan/internal/analysispacks/select.go)
validates `analysis.CandidateUse.InputFacts` against the dependencies
and HTTP entry. Neither consumer needs the marker syntax.

Use the existing `input` category. The question is whether a qualified
call in a parameter can replace the input with a dependency result.
The [existing framework input](53-python-framework-calls.md)
identifies a direct request read. Give this second question a separate
table in `declared_facts_python.go`. Use `PythonDependencyMarkers`
with four empty `PythonDependencyMarker` rows. Ask `Get` once per
call. A second index would copy a set with one reader. A switch
on constants would keep a second list of the four members. Compare
both the literal and constant switches with the direct lookup.

1. Keep the [source binding](../../../../scan/internal/langpy/input_adapters.go)
   and its legacy projection. Preserve the input index by invocation
   and evidence. Require the existing source kind, function and file,
   route framework, parameters and node lookup before checking a
   binding. Keep the path correction and its span check independent.
2. Check the value before the type and stop on the first match.
   Return false on a nil node. Preserve the call syntax and
   [qualification](../../../../scan/internal/langpy/values.go) of the
   function text. On a miss or a non-call, visit named children in
   order until one matches. Keep aliases, shadowing, unknown names,
   nested calls and empty text as the original reader handles them.
3. A match only changes the recorded acquisition origin. Keep type,
   dependency, protection, routing and evidence decisions intact.
   No shared language conditional, new support, policy or saved
   output changes.

## Verification

1. Recheck this inventory and Go references on the actual parent.
   Independently derive the selected test identities. The five roots
   in [input_facts_test.go](../../../../scan/internal/langpy/input_facts_test.go)
   have 33 children, including 18 annotation and path cases. Run twice
   before additions and twice with the additions on each reader. Require
   exact names and multiplicities, no skips and stable ordered cases.
   Commit the reviewed design and then tests and benchmarks before
   production. Obtain an independent original-reader check.
2. Use `TestPythonDependencyMarkers`, `TestPythonDependencyOrigins`
   and `TestPythonDependencyReport` to check the four markers through
   defaults and types. Include a missed default followed by a matching
   type, aliases, nested markers after unrelated children, a matching
   default that skips the type, shadowing, case changes, near misses,
   a bare reference and an unknown qualified name. Verify that the input
   index holds the source under the expected invocation. An absent record
   also yields `unknown` during assembly. Check the report with a
   neighboring parameter, path and query origins, a different framework
   and unchanged binding evidence. Compare ordered visits separately
   from timing.
3. Use `TestPythonDependencyMarkerLookup` for the exact keys, misses
   and zero lookup allocations. Omit each key and substitute one at fixed
   count. Swap a marker with a neighbor and verify the source-specific
   assertions fail. Reverse the edits and compare original bytes.
   In `TestDeclaredFactsCount`, expect 116 tables and 1,014 entries to
   become 117 and 1,018. Python goes from 34 tables and 278 entries
   to 35 and 282. In `TestReaderNames`, expect 1,435 Python words at
   6,433 places to become 1,431 at 6,429.
   Keep all 879 scoped reasons, other inventories and the architecture
   golden unchanged.
4. Run `BenchmarkPythonDependencyMarkers` in warmed balanced blocks
   with same-binary controls. Check CPU, elapsed time, allocations
   and startup costs. Measure the isolated lookup and the whole reader
   separately. Count calls that reach the lookup and investigate increases.
   Use `TestCompareApplications` for the same 11 Python, 16 JS/TS and
   25 PHP projects. Check ordered identities, equal mode, permissions
   and bytes against the parent and the starting commit `dbc13f08f`.
   Run [contributor checks](../../../../docs/contributing.md#verification),
   ordinary and race suites, isolated JS checks, names, documentation,
   selection, both size checks, hosted CI and combined trials.

## Delivery

Estimate ten counted files in one PR. Keep the existing-test alert.
Revert as one unit.

- In `.zazz/specifications/initiatives/scan-declared-facts/`, add
  `102-python-dependency-markers.md` for this contract. Update
  `implementation-plan.md` for the role and branch, and update
  `index.md` and `.zazz/specifications/index.md` for navigation.
- In `scan/internal/analysispacks/`, add the table beside the other
  Python input role in `declared_facts_python.go`. Extend
  `declared_facts_python_test.go` for independent lookup checks and
  `declared_facts_test.go` for the count.
- In `scan/internal/langpy/`, replace the four-name switch in
  `input_facts.go`. Add `declared_dependency_markers_test.go` for
  binding and origin checks and `declared_dependency_markers_bench_test.go`
  for reader costs.

**Implementation prompt.** Follow the
[work order](implementation-plan.md#the-order-of-work) on the
reviewed parent above. Repeat affected checks if the comparison changes.
Use the assigned checkout and ignored Python log. Follow the
[review rules](../../../standards/pr-process.md#review-passes-run-in-series).
Keep contract 25, WSGI, item 27, Track 2 and external work separate.
Preserve existing test expectations, thresholds and public outputs.
Stop affected work on competing edits, a behavior change, unexplained
cost or an owner decision. Verify independent reviews and separate
outcomes. Michael approves and merges.

## Change log

- 2027-01-01 · Recorded the four existing names, the input role and the
  order of the independent checks on the provisional parent.
- 2027-01-02 · Pin the reviewed PHP parent and update the registry,
  scoped explanations and cost comparison.
