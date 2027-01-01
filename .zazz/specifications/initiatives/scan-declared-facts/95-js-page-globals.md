# 95 — JavaScript and TypeScript page globals

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

A page reader can treat `URL` as a language global. An import
or a local binding with the same name can change that answer.
Move the existing 32 candidate names to one JavaScript table.
Preserve those distinctions in the reader. Michael owns this
T1-9 change and approved two independent `language_global`
tables. This change completes the pair.

Use `scan-declared-facts-95-js-page-globals` from
`scan-declared-facts-94-js-summary-globals` at `60cafc174`
after [#1087](https://github.com/zazzcode/zazzles/pull/1087).
No separate issue or milestone.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader rules](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema) and
[shared design](implementation-plan.md#shared-design).

## Design

[The page reader](../../../../scan/internal/langjs/page_calls.go)
uses `languageCallee` in `pageCall` and `pageText`. The
[name reader](../../../../scan/internal/langjs/page_maps.go)
also uses it for the fixed flag on a call. Preserve the nil and
depth checks, member descent, Node module tests and import
priority. Keep one exact membership check before the shadow
test. After a miss or shadow, keep following a single assigned
call or construction. Keep `nodeStandard` separate.

Declare `JSPageGlobals` with a `JSPageGlobal` row for each
name. Use `Names` once at startup to populate the existing
`languageGlobals` map. Preallocate for the exact count.
`TestJSCallbackGlobals` must keep checking the live map.
Compare startup and lookup costs with the original and a
direct `Get` in scratch. No added per-call allocation or API.

Reuse eight names from the [summary table](94-js-summary-globals.md)
and two callback names, `Promise` and `setTimeout`. Reuse
`NodeProcess` and add 14 shared constants. Keep seven row-only
literals. The [builtin receivers](93-js-builtin-objects.md)
remain a separate set of seven. Keep `Infinity` and `NaN` out
of this table.

The 22 newly registered spellings occur in 141 JS/TS reader
literal positions. Of these, 22 come from the old list. Reuse
the spelling at 80 exact matches and in 15 longer strings.
Preserve every prefix and suffix, including escaped patterns
and the URL type names at both ends of the type conversion.
Only the page lookup asks about membership.

Keep 16 distinct explanations for prose and the Node modules
`console` and `process`. Leave `document.URL`, explanatory text
and the shared parser's existing explanation alone. A source
inventory cannot cover all computed strings. No change to
evidence, decisions, providers, reporting or language support.

## Verification

1. Check the original page cases, the callback map, builtin
   receivers and summaries. Independently derive the list,
   spelling positions and caller expectations from the base.
   Commit the new examples and benchmark before production.
2. Check every candidate in JS and TS, similarly spelled misses,
   shadows, imports, assigned calls, Node modules, depth and
   all three callers. Repeat the same test identities twice on
   both sides. Change one input at a time in scratch, including
   a same-size substitution. Reverse the edits byte for byte.
3. Check the registry, 886 scoped explanations, both inventories
   and ordered reader work. Compare all 52 local reports by
   identity, equal mode and exact bytes against the parent and
   cumulative baselines. Use offline inputs only.
4. Measure warm balanced runs with identical-build controls.
   Separate initialization and allocations from reader work.
   Investigate increases. Run the local and hosted checks.

## Files

Numbers are zero-based byte offsets of the first letter of
each shared spelling on the original reader. The map itself
starts at `var languageGlobals` in `page_calls.go`.

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | History |
| `.zazz/specifications/initiatives/scan-declared-facts/95-js-page-globals.md` | New contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Link the approved role and delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Add 16 scoped explanations |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Row, table and spellings |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Independent lookup expectations |
| `scan/internal/analysispacks/declared_facts_test.go` | Count one more table |
| `scan/internal/langjs/code_constraints.go` | 1024, 1046 |
| `scan/internal/langjs/commonjs.go` | 767, 1998, 2091 |
| `scan/internal/langjs/configuration.go` | 18798, 21738 |
| `scan/internal/langjs/configured_logging.go` | 813, 4646, 4671 |
| `scan/internal/langjs/declared_page_globals_bench_test.go` | Reader measurements |
| `scan/internal/langjs/declared_page_globals_test.go` | Independent page examples |
| `scan/internal/langjs/deserialization.go` | 3481, 3524, 11820 |
| `scan/internal/langjs/document_operand_checks.go` | 5790, 5808 |
| `scan/internal/langjs/document_operand_proof.go` | 25767 |
| `scan/internal/langjs/document_operand_shapes.go` | 22825 |
| `scan/internal/langjs/document_operand_values.go` | 4064, 4090, 4127, 4155 |
| `scan/internal/langjs/exposure.go` | 4094, 4467, 4617, 7325, 7384, 7423, 7476, 8964 |
| `scan/internal/langjs/flow_calls.go` | 7713 |
| `scan/internal/langjs/js_summary_witness.go` | 10523, 10535, 10549, 10562 |
| `scan/internal/langjs/log_content.go` | 6286, 6333 |
| `scan/internal/langjs/log_sinks.go` | 925 |
| `scan/internal/langjs/next_practice.go` | 667, 13733, 18777 |
| `scan/internal/langjs/next_practice_cache.go` | 2719, 2750, 2778 |
| `scan/internal/langjs/next_project.go` | 2178, 2209 |
| `scan/internal/langjs/node_servers.go` | 17854 |
| `scan/internal/langjs/outbound_ssrf.go` | 1235, 1349, 1387, 1420, 1477, 5910, 5968, 6009 |
| `scan/internal/langjs/package_origin.go` | 9849, 9881 |
| `scan/internal/langjs/page_calls.go` | Derive the 32-name map and share 18723, 21389, 26472, 27040 |
| `scan/internal/langjs/page_maps.go` | 3019 |
| `scan/internal/langjs/path_chain.go` | 1192 |
| `scan/internal/langjs/path_modeled.go` | 4655, 7443, 9309, 9561 |
| `scan/internal/langjs/pollution_lodash.go` | 3650 |
| `scan/internal/langjs/pollution_map_guard.go` | 6672, 6706, 6756 |
| `scan/internal/langjs/pollution_membership.go` | 1692, 1777 |
| `scan/internal/langjs/pollution_writes.go` | 13728, 13784 |
| `scan/internal/langjs/react_flow.go` | 7777, 7815, 13886 |
| `scan/internal/langjs/redirect_fixed_origin.go` | 2238, 2283, 2319, 2350 |
| `scan/internal/langjs/redirect_normalization.go` | 12024, 12052, 12079 |
| `scan/internal/langjs/router_mounts.go` | 17914 |
| `scan/internal/langjs/source_file.go` | 4292 |
| `scan/internal/langjs/value_places.go` | 5747 |
| `scan/internal/langjs/web_request.go` | 3127, 3159, 7146, 10098 |
| `scan/internal/langjs/xss_client_calls.go` | 1280 |
| `scan/internal/langjs/xss_client_http.go` | 8335, 8359 |
| `scan/internal/langjs/xss_client_values.go` | 2954 |

## Delivery

One PR after #1087, 47 counted files and one fixture. Revert
as a unit. Preserve existing assertions, fixture entries,
thresholds, goldens, standards, skills and CI. Keep contract
25, item 27, Track 2 and selective installation separate.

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

- 2027-01-01 · Apply the approved global category to page calls.
