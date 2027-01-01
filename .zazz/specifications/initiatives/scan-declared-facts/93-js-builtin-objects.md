# 93 — JavaScript and TypeScript builtin objects

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A name like `Date` can refer to the global object or to a local
definition. Preserve how the reader distinguishes them. Move
the seven candidate names into the JavaScript rows file.
Michael owns this T1-9 change and approved `name_resolution`
for this question. Use `scan-declared-facts-93-js-builtin-objects`
from `stage` at `e5f037ba2` after [#1082](https://github.com/zazzcode/zazzles/pull/1082).
No separate issue or milestone.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader rules](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema) and
[shared design](implementation-plan.md#shared-design).

## Design

The [call index](../../../../scan/internal/langjs/call_index.go)
already follows definitions, imports, writes and shadows. Leave
that logic and the usual fallback for unknown names in place.
An existing module definition can win even when an object name
matches. A match alone cannot establish a method's behavior.
There is no new provider, framework or language-specific branch
in shared code. Keep the same evidence, decisions and formats.

Use `JSBuiltinObject` for exact membership, as in [contract 60](60-java-object-methods.md).
Compare the presence result from one `JSBuiltinObjects.Get` with a
boolean helper around that same read. Prefer the direct read when
equivalent. Check membership before cached shadowing. Keep both
the fresh and cached call paths. Preserve every [receiver label](36-js-independent-results.md)
including the difference between `Date` and a new instance.
The summary walker still treats only `new Date` specially and
walks its arguments.

Use constants in the other questions as in [58](58-js-receiver-reads.md),
[59](59-js-callbacks.md) and [91](91-js-receiver-writes.md).
Keep the qualified calls whole at compile time. No runtime
normalization, matching by suffix or second lookup. The existing
ten summary names and 32 page globals share spellings only.
Their separate `language_global` roles follow in later changes.

The original map at line 40 has these first-letter byte offsets
from zero. JSON 1514, Math 1528, Date 1542, Number 1556,
String 1572, Object 1588 and Array 1604. The source search
includes every production string in `langjs` and `parse`.
It found 85 whole occurrences at 71 distinct places and 35
components in longer fields. None appeared in `parse`. The files
below list the 111 positions to share and the nine in prose.
Keep both uses of JSON in the body description, the two in the
parse explanation, the route and sensitive response messages,
the two cross-tier messages and the helper explanation unchanged.
The five whole prose places need separate fixture reasons.
The four builtin receiver labels in the rows file also reuse
the constants. The search cannot recognize every assembled name.

## Verification

1. Run the 38 existing roots covering the call index, independent
   results, summaries, witnesses, callbacks, receiver checks and
   page calls twice at the parent. Require 483 identities with
   no skips. Commit `TestJSBuiltinObject` examples and
   `BenchmarkJSBuiltinObject` before production. Use independently
   written keys and exercise direct and constructed receivers in
   JS and TS. Check arbitrary methods, similarly spelled misses,
   imports, functions, local bindings, writes, shadows, repeated
   sites and argument reads. Pin the two other lists separately.
2. Verify names and multiplicities twice on original, both
   alternatives and submitted code. Predict the failures and
   unaffected names for equal-count key substitutions, changes to
   the Date-only comparison and changed labels. Compare ordered
   probes, spans, results and cache paths independently of timing.
   Check that order and position changes fail at equal totals.
3. `TestJSBuiltinObjectLookup`, `TestDeclaredFactsCount` and
   `TestDeclaredCategories` check the seven keys, misses, zero
   lookup allocations and the registry. Require 112 tables with
   956 entries, of which 34 tables and 291 entries are JS/TS.
   Compare every original literal after expanding constants and
   reversing the move. Verify `TestReaderNames`, 870 individual
   reasons, omissions, neighbors, stale and repeated places.
4. Match all 11 Python, 16 JS/TS and 25 PHP project identities,
   equal mode and report bytes with the parent and cumulative
   baseline under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Use warmed balanced comparisons, identical executables as
   controls, CPU, elapsed time, startup and allocation measurements.
   Investigate increases and record limits.
5. Follow [verification](../../../../docs/contributing.md#verification)
   for formatting, build, vet, offline and race suites, isolated
   JS and CLI checks, selection, documentation, both size checks,
   trial merges, command replay and hosted jobs.

## Files

Only these paths are in scope. Reader positions are zero-based byte
offsets to the first letter. Parentheses indicate retained prose.

| Path | Change |
| --- | --- |
| `.zazz/specifications/initiatives/scan-declared-facts/93-js-builtin-objects.md` | New contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Owner decisions and delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/langjs/declared_builtin_objects_test.go` | New independent examples |
| `scan/internal/langjs/declared_builtin_objects_bench_test.go` | New reader measurements |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Table, constants and label spellings |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Exact lookup examples |
| `scan/internal/analysispacks/declared_facts_test.go` | Add one count |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Five scoped reasons |
| `scan/internal/langjs/call_index.go` | JSON 1514, Math 1528, Date 1542, Number 1556, String 1572, Object 1588, Array 1604 |
| `scan/internal/langjs/callable_summary_scan.go` | Date 2928, Date 2975, Math 8365, JSON 8379, Number 8393, String 8409, Array 8442, Object 8457, Date 8473 |
| `scan/internal/langjs/code_constraints.go` | Number 931, JSON 1025 |
| `scan/internal/langjs/configured_logging.go` | String 5012, JSON 5022 |
| `scan/internal/langjs/deserialization.go` | String 11835 |
| `scan/internal/langjs/document_operand_checks.go` | String 5640, Number 5656, JSON 5727 |
| `scan/internal/langjs/document_operand_proof.go` | Object 25569, Array 25579, JSON 25588, Number 25596, String 25606, Math 25616 |
| `scan/internal/langjs/document_operand_provenance.go` | JSON 939, JSON 8976, JSON 11786 |
| `scan/internal/langjs/document_operand_shapes.go` | Object 13228, Object 14379, Array 19568, JSON 20425, JSON 20458, (JSON 21339) |
| `scan/internal/langjs/document_operand_values.go` | JSON 3839, Number 3898, Number 3922, String 4262, String 4286 |
| `scan/internal/langjs/express_access.go` | Math 17917 |
| `scan/internal/langjs/flow_calls.go` | JSON 15997, JSON 16030, JSON 16078 |
| `scan/internal/langjs/helper_resolution.go` | Number 3001, String 3021 |
| `scan/internal/langjs/js_summary_witness.go` | String 10450, Number 10460 |
| `scan/internal/langjs/keyed_store_lookup.go` | Object 1751 |
| `scan/internal/langjs/log_classes.go` | String 6040, String 6065, JSON 6132, JSON 6165 |
| `scan/internal/langjs/log_content.go` | String 2418, JSON 2438 |
| `scan/internal/langjs/mass_assignment.go` | Object 8824 |
| `scan/internal/langjs/next_practice.go` | String 14563, (JSON 14760) |
| `scan/internal/langjs/node_control_helpers.go` | JSON 1403, JSON 1435, JSON 1478 |
| `scan/internal/langjs/node_input_facts.go` | Number 8687, String 8721 |
| `scan/internal/langjs/page_calls.go` | JSON 25045, Object 25050, Array 25057, String 25063, Number 25070, Math 25077, Date 25157 |
| `scan/internal/langjs/path_modeled.go` | Object 6027 |
| `scan/internal/langjs/pglite_storage.go` | JSON 4993, JSON 5024, JSON 5061 |
| `scan/internal/langjs/pollution.go` | JSON 8526, JSON 8683, JSON 14864 |
| `scan/internal/langjs/pollution_alias.go` | Object 2338, Object 2463 |
| `scan/internal/langjs/pollution_guard.go` | Object 12823, Object 12840, Object 13003, Object 13036 |
| `scan/internal/langjs/pollution_lodash.go` | Object 8715, Object 8757 |
| `scan/internal/langjs/pollution_membership.go` | Array 1937 |
| `scan/internal/langjs/pollution_writes.go` | Object 13401, Object 13438, Object 13466, Object 13503, Object 13549, Object 13586 |
| `scan/internal/langjs/query_constraints.go` | Number 1809 |
| `scan/internal/langjs/query_evidence.go` | Number 3953, Number 5298, String 5318 |
| `scan/internal/langjs/query_shape.go` | String 1431, Number 1451 |
| `scan/internal/langjs/rendered_document.go` | JSON 6194, JSON 6253, JSON 6289, JSON 6329 |
| `scan/internal/langjs/route_values.go` | Object 4355 |
| `scan/internal/langjs/xss_protection.go` | JSON 13608, JSON 13644, JSON 13682 |
| `scan/internal/langjs/xss_storage.go` | String 2452, String 2487 |
| `scan/internal/langjs/xss_template_flow.go` | String 4153 |

Other prose stays in these files.

- `scan/internal/langjs/document_operand_facts.go` · (JSON 8298), (JSON 8329), (JSON 8400), (JSON 8423)
- `scan/internal/langjs/next_practice_extended.go` · (JSON 3079)
- `scan/internal/langjs/xss_cross_tier.go` · (JSON 1283), (JSON 3030)

## Delivery

One PR against stage, 47 counted files and one fixture. Roll back
as a unit. Preserve the existing assertions, thresholds, goldens,
other reasons, standards, skills and CI. Keep contract 25, item 27,
Track 2 and the two global tables separate.

**Implementation prompt.** Use only the assigned checkout. The
lead owns edits and the run log. Use independent scope and
original-reader checks. Stop the affected work for conflicting
edits, behavior changes or unresolved decisions. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish each review and its linked outcome. Notify Michael once
the verified draft is Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Record the approved builtin object role and the independent global lists.
