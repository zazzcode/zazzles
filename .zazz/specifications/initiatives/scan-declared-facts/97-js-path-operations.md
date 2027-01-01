# 97 — JavaScript and TypeScript path operations

[Declared facts](index.md) · [Plan](implementation-plan.md#parallel-preparation-for-track-1) · [History](../../index.md#declared-facts)

[Purpose](#purpose) · [Design](#design) · [Files](#files) · [Verification](#verification) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Purpose

The [path reader](../../../../scan/internal/langjs/path_modeled.go)
recognizes eight members of the Node path module. An alias can
refer to a known member. The same name on another module can
mean something else. Put the eight spellings in the JavaScript
rows file and preserve every binding decision and output byte.

Michael owns the project and this Track 1 move. One PR on
`scan-declared-facts-97-js-path-operations` from
`scan-declared-facts-96-python-language-roots` at `ff27a55e3` covers one
membership question. [Contract 96](96-python-language-roots.md)
was unmerged at preparation ([PR 1093](https://github.com/zazzcode/zazzles/pull/1093)).
It precedes this change in both indexes. No separate issue or milestone.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader rules](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema),
[shared design](implementation-plan.md#shared-design) and
[verification example](95-js-page-globals.md#verification).

## Design

Use `NodePathOperations` with an empty `NodePathOperation` row.
The existing `path` family includes transformations such as
[Python path methods](32-python-path-tables.md). Keep the member
as the only key. A qualified key would duplicate module checks. A second map
would duplicate the set.

In `langjs.nodePathModuleOp`, check the import and module before
`analysispacks.NodePathOperations.Get(imp.name)`. Then check
shadowing and reassignment. For a member, check the object and
property before `analysispacks.NodePathOperations.Get(prop.Utf8Text(m.src))`.
Then check the optional `posix` receiver and binding. Retain the
second property read on a hit. Return the original operation and true, or the empty
string and false. Keep all short circuits and argument order.

The module switch accepts `path`, `node:path`, `path/posix` and
`node:path/posix`. Keep it separate. A reference can name a core
module even if an operation is unknown. Keep the narrower module
checks, pattern matches and the `join` and `resolve` comparison in
the component reader independent. Preserve the existing
`analysis.Gap` and `analysis.Evidence` values used by
`parse.FinishPathFlows` and shared report assembly. No shared
conditional, parser, policy or output format changes.

## Files

Allow only these 16 counted files and one fixture. Positions are zero-based byte
offsets of the first letter at `ff27a55e3`. Under
`scan/internal/langjs/`, move the eight keys in source order
and reuse the indicated spellings where they have the same meaning.

| Reader | Positions or change |
| --- | --- |
| `path_modeled.go` | `join` 351, `resolve` 365, `normalize` 382, `basename` 401, `dirname` 419, `extname` 436, `relative` 453, `isAbsolute` 471. Replace both lookups. |
| `configuration.go` | 19195, 19203, 19920 |
| `path_component.go` | 1035, 1054 |
| `path_guards.go` | 12719 and 16888 inside patterns. Preserve all punctuation. |
| `upload_multer_callbacks.go` | 7165 |
| `upload_served_directories.go` | 3075, 3119 |
| `xss_templates.go` | 4894 |
| `declared_path_operations_test.go` | New reader examples |
| `declared_path_operations_bench_test.go` | New reader measurements |

Under `scan/internal/analysispacks/`, add the table to
`declared_facts_javascript.go`. Use `JSJoin` and `PathResolveName`.
Name the shared spellings for basename, extname and isAbsolute.
Add eight independent lookup expectations to
`declared_facts_javascript_test.go` and one count to
`declared_facts_test.go`. Keep every existing assertion.

In `scan/cli/testdata/reader-names-other-meanings.txt` retire
only the five obsolete path composition entries for `join`.
Keep the conditional merge message. Add explanations for the
word relative in two messages at one declaration, string
normalization and Promise resolution. In the shared parser,
distinguish the four names in each of the receiver and transform
maps and the absolute path text check. Leave parser code intact.
The relative pattern, SQL text and `import.meta.dirname` retain
their own meanings.

Under `.zazz/specifications/`, update the history in `index.md`.
In `initiatives/scan-declared-facts/`, add this contract and link
it from `index.md` and `implementation-plan.md`.

## Verification

The parent has 115 tables, 1,012 entries and 899 scoped explanations.
Expect 116 tables, 1,020 entries and 906 explanations after this move.
Compare the full outputs with both the parent and the starting point
at `dbc13f08f`. Both include `package_folders`.

1. Before production edits, commit the reviewed design, then the
   tests and benchmark. Run `TestJSPathOperation` cases in JS and TS
   on every member, aliases and misses. Exercise `knownCall`,
   `constantPathValue`, `pathModeledGap` and the component reader.
   Check wrong modules, shadowing, reassignment, direct require,
   narrower consumers and neighboring pattern matches. Verify the
   same expected test identities twice per reader without skips.
2. Check exact sorted keys, hits, misses and zero lookup allocations
   with `TestNodePathOperationLookup`. Check `TestDeclaredFactsCount`,
   `TestReaderNames`, the original positions and the exact scoped
   delta. Prove omissions, a same-size swap, a stale reason and a
   neighboring change fail the checks. Reverse the move byte for byte.
3. Keep `TestArchitectureBaseline` and its golden unchanged.
   Compare the 11 Python, 16 JS/TS and 25 PHP in-tree projects
   against the parent and starting point with `TestCompareApplications`.
   Require exact identities, equal mode and identical files.
4. Compare ordered work separately from warm balanced timings
   of `BenchmarkJSPathOperation` and the comparison suite. Include
   identical binary controls, CPU and elapsed time, startup and
   allocations. Investigate any increase.

## Delivery

**Implementation prompt.** Work only at the assigned checkout root.
The lead owns edits and the [append-only record](../../../standards/agent-execution.md#execution-records).
Use independent scope and original-reader checks. Stop affected
work for an unexpected writer, changed output or unresolved decision.
Leave contract 25, item 27 and Track 2 separate. Revert this PR as a unit.

Finish the [local and hosted checks](../../../standards/pr-process.md#zazzles-checks-for-the-pr-skills).
Include the [test change alert](../../../standards/pr-process.md#test-change-alert).
Publish each independent review and a separate linked outcome.
Notify Michael after verifying Ready. He approves and merges.

## Open questions

None.

## Change log

- 2027-01-01 · Move the eight existing operations under the path family.
