# 100 — JavaScript and TypeScript Axios URL methods

[Declared facts](index.md) · [Plan](implementation-plan.md#parallel-preparation-for-track-1) · [History](../../index.md#declared-facts)

[Purpose](#purpose) · [Design](#design) · [Inventory](#inventory) · [Files](#files) · [Verification](#verification) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Purpose

An imported Axios client's `get` takes its URL first. An Express
router's `get` registers a handler. Changing one list should leave
the other alone. Move only the seven existing Axios method keys
to the JavaScript declarations. Preserve every reader decision
and output byte.

Michael owns the project and this T1-9 change. Compare
[`scan-declared-facts-100-js-axios-url-methods`](https://github.com/zazzcode/zazzles/pull/1099)
with `fix-agent-sample-folder-readers` at `a61f413ad`.
Both full suites on the original draft failed in the test selector.
The same guard failed on `stage` at `c51d0d39d`. At that commit,
the immediate parent [#1102](https://github.com/zazzcode/zazzles/pull/1102)
was unmerged. It registers the two reviewed Agent readers in
`tools/testselect/docs_test.go` and tests their selection in
`tools/testselect/sample_readers_test.go`. The inventory below stays unchanged.
No separate issue or milestone.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader rules](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema),
[shared design](implementation-plan.md#shared-design) and
[verification example](95-js-page-globals.md#verification).

## Design

Use `JSAxiosURLMethods` with an empty `JSAxiosURLMethod` row.
The existing `ssrf` family includes client calls with a network
destination. Its [Axios contract](../../../../scan/internal/analysispacks/ssrf.go)
already names these seven. [Contract 31](31-python-destinations.md)
uses this family for Python clients. The member alone is the key.
A qualified key would repeat the import decision. A startup copy
would keep a second set for a single lookup.

In the [reader](../../../../scan/internal/langjs/outbound_ssrf.go),
`flow.outboundOperation` checks argument availability, fetch and
Node HTTP first. Preserve the Axios module and import checks,
shadowing and reassignment. Strip at most one leading `default`.
Keep the bare call and its object exclusion. Only when one member
remains, ask `analysispacks.JSAxiosURLMethods.Get(rest[0])`.
A miss returns two empty strings, nil evidence, −1 and false.
On a hit, keep the original member after `axios.`, the same
`AxiosURLContract`, declaration then function evidence, destination
zero and true. A member call keeps its existing object handling.

Syntax and binding stay in `langjs`. The existing
`analysispacks.Table[JSAxiosURLMethod].Get` takes a string and
returns the row and a boolean. The [caller](../../../../scan/internal/langjs/flow_calls.go),
`flow.evalCall`, consumes the tuple including `[]analysis.Evidence`.
Preserve `analysis.CandidateUse` and `analysis.OutboundFacts`.
The caller can still observe a call by name when verification fails.
Leave that decision independent. Preserve the six qualified Axios cases that
select an [options position](../../../../scan/internal/langjs/configured_logging.go),
including the three Form methods. Keep Node HTTP, bare client
names, patterns and the shared parser intact. No changes to
policy, language support or reporting.

## Inventory

At `c51d0d39d`, the only lookup is at line 61 of `outbound_ssrf.go`.
The seven map keys at line 13 start at these zero-based byte
offsets, measured from the first letter of each key.

| Key | Offset | Existing JS roles |
| --- | ---: | --- |
| `get` | 360 | Express registration, independent result, SQL and web collection |
| `delete` | 373 | Express registration, Prisma filter and receiver write |
| `head` | 389 | Express registration |
| `options` | 403 | Express registration |
| `post` | 420 | Express registration |
| `put` | 434 | Express registration |
| `patch` | 447 | Express registration |

Keep all twelve memberships. `JSConfigGet` and `JSWebGet` can
change independently of Axios. Next.js uses uppercase keys.
Search non-test Go string literals for the seven case-sensitive
words with the [reader inventory](../../../../scan/cli/reader_names_test.go)
word pattern. A whole word here is a complete literal or a field
separated by whitespace. Group whole matches by package, file,
declaration and word. The [scoped explanations](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
identify the other 37 JS places and four shared parser places
by file, declaration and word. Keep all of them. The three Node
HTTP `get` comparisons share one explanation.

Seven other matches are parts of longer fields. Keep these
patterns and messages unchanged.

| Package | Word | File and line |
| --- | --- | --- |
| `langjs` | `get` | `next_practice.go:358`, `xss_templates.go:90` |
| `langjs` | `options` | `xss_client_http.go:26`, `xss_templates.go:320` |
| `langjs` | `post` | `xss_model_semantics.go:209` |
| `parse` | `get` | `command_completeness.go:84` |
| `parse` | `head` | `page_calls.go:297` |

## Files

Allow ten counted files and one fixture.

- In `scan/internal/langjs/`, replace the map and its lookup in
  `outbound_ssrf.go`. Add `declared_axios_url_methods_test.go`
  and `declared_axios_url_methods_bench_test.go`.
- In `scan/internal/analysispacks/`, add the table to
  `declared_facts_javascript.go`, independent expectations to
  `declared_facts_javascript_test.go` and a single seven-entry
  count to `declared_facts_test.go`. Keep every existing check.
- Remove only the seven `axiosURLMethods` lines from
  `scan/cli/testdata/reader-names-other-meanings.txt`.
- Under `.zazz/specifications/`, update the history in `index.md`.
  In `initiatives/scan-declared-facts/`, add this contract and
  link it from `index.md` and `implementation-plan.md`.

## Verification

1. Commit the reviewed design, then the reader tests and benchmark
   before production changes. Exercise `TestJSAxiosURLMethod` in
   JS and TS on every key. Cover aliases, both import forms, bare
   and member calls, object and absent arguments, wrong modules,
   shadows, reassignment, unknown members, case and extra segments.
   Compare the full tuple, ordered evidence and named versus aliased
   fallback. Derive expected test identities independently. Check
   twice on each reader with no skips.
2. Check sorted keys, hits, misses and zero lookup allocations in
   `TestJSAxiosURLMethodLookup`. Verify the inventory and exact
   source positions. Require 114 tables, 998 entries and 886 scoped
   explanations to become 115, 1,005 and 879. Only `head`, `patch`
   and `put` leave the JS word list. Test omission, a same-size
   substitution, a stale reason and a missing neighboring reason.
   Reverse the move byte for byte.
3. Keep the architecture golden unchanged. Run `TestCompareApplications`
   in equal mode on the 11 Python, 16 JS/TS and 25 PHP in-tree
   projects. Check identities and exact bytes against the parent
   and `dbc13f08f`, with `package_folders` present on both sides.
4. Verify ordered work separately from warm balanced measurements
   of `BenchmarkJSAxiosURLMethod` and the comparisons. Include
   same-binary controls, elapsed and CPU time, startup and
   allocations. Investigate any increase.

## Delivery

**Implementation prompt.** Use only the assigned checkout. The
lead owns edits and the [execution record](../../../standards/agent-execution.md#execution-records).
Obtain independent scope and original-reader checks. Stop affected
work for an unexpected writer, changed output or unresolved decision.
Leave contract 25, item 27 and Track 2 separate. Revert this PR as a unit.

Complete the [local and hosted checks](../../../standards/pr-process.md#zazzles-checks-for-the-pr-skills).
Include the [test change alert](../../../standards/pr-process.md#test-change-alert).
Publish the independent reviews and separate linked outcomes.
Notify Michael after verifying Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Specify the seven Axios methods with a URL in the first argument.
