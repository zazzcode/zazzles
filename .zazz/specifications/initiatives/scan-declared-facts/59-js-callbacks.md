# 59 — JavaScript and TypeScript callbacks

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Scope](#scope) · [Questions](#questions) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Scope

Move the 26 existing JavaScript and TypeScript callback names to the
[JavaScript rows file](../../../../scan/internal/analysispacks/declared_facts_javascript.go).
Michael chose `callback` for operations the reader treats as capable
of invoking a supplied callable. Preserve this decision, every argument
and receiver check and every existing narrower use. Keep all earlier
decisions on receiver writes in [contract 58](58-js-receiver-reads.md).

Michael owns this T1-9 change. Use `scan-declared-facts-59-js-callbacks`
on [#1037](https://github.com/zazzcode/zazzles/pull/1037) at
`35fc53f60`. At this comparison the unmerged parent owns the eight
shared constants in `scan/internal/analysispacks/declared_facts_javascript.go`
and retains its own write checks. It can land independently. A sibling would
duplicate those definitions. After the parent merges, verify the new
base on stage, the same callback changes and all earlier checks. Merge
any published lower updates upward without rewriting history. No issue or milestone. Follow the
[orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md), [Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and applicable [standards](../../../standards/index.yaml).

## Questions

Use a single membership row type `JSCallback` for the full set. Prefer
a direct read when performance is comparable because the caller already
has the exact key and needs only a yes or no. Keep reader syntax and
binding decisions in `langjs`. Name each result independently in tests.
The table supplies only membership. No language choice in shared code,
new call recognition, status, format or policy changes.

The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
calls [langjs.RunWithRegistrations](../../../../scan/internal/langjs/registrations.go).
It passes the resulting `*analysis.AnalysisReport`, including
`[]analysis.CandidateUse`, to [parse.Assemble](../../../../scan/internal/parse/assemble.go).
The pipeline handles `parse.Registrations` separately. Callback
membership and the original argument and receiver checks stay local.

```text
58   property text → JSReceiverReads → count writes
             ↓ eight common spellings
59   bare or member name → JSCallbacks → check binding → record function uses
```

| Group | Names to register |
| --- | --- |
| Eight existing receiver constants | every, filter, find, flatMap, forEach, map, reduce, some |
| Other member or bare spellings | findIndex, findLast, findLastIndex, from, reduceRight, replace, replaceAll, sort, toSorted |
| Continuations and constructor | catch, finally, Promise, then |
| Scheduling | nextTick, queueMicrotask, setImmediate, setInterval, setTimeout |

In [function_uses.go](../../../../scan/internal/langjs/function_uses.go),
retain the nil-callee miss and the earlier decision in
[nodeCompletion](../../../../scan/internal/langjs/node_builtins.go).
The window and document paths keep their own binding checks. Preserve
the different member and bare checks including their order. Do not
require a receiver on a bare callback. An unresolved member can have a
different answer from a project method with the same name.

Keep narrower questions independent. Use key constants where spellings
must change together. Recheck every literal, repeated use, case variant,
pattern, string field, suffix and qualified form, including the other
readers and shared parser.

| Question | What to compare on the original reader |
| --- | --- |
| Promise | All six uses in the transparent wrapper, the separate catch role, the exact global list in page_calls.go, and underlying binding. |
| Continuations | Independent then, catch and finally subsets in flow, package, authorization, database and client callers. Check the suffix in storage separately. |
| Scheduling | Timer subset and position in nodeCompletion, exact global list, setTimeout-only browser text filter, client timer subset, window prefixes and the substring prefilter for assignment checks. |
| String methods | Both spellings and repeated comparisons in replacement readers, including the single-name checks and pattern variants. Preserve the entire expression. |
| Other meanings | Retain both navigation uses of replace, the storage chain’s sort and then, and the parser’s replace transform. Keep message words, statement syntax and qualified names separate. |

At the design inventory the eight shared keys already move to constants
with the receiver change. Verify the remaining 18 map literals, 32
narrower places containing 41 occurrences, five other composed forms
in 19 production reader files. Of 81 whole places for
the remaining keys, 50 leave the reader. Keep the existing explanation
of `from` in `parse.FinishPathFlows` and add 30 reasons for other
meanings. Preserve all 522 earlier entries. After composing five
literals, removing two partial matches and introducing three fragments,
expect 2,921 JavaScript words at 18,331 places. Keep all 79 earlier
tables and 735 keys. The new inventory has 80 tables and 761 keys. Check every surviving occurrence within
a declaration, since [the fixture](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
addresses the declaration as a whole.

## Checks

Run from the repository root. Use the [comparison script on #1053](https://github.com/zazzcode/zazzles/pull/1053)
for the full selectors and paired builds. The parent overlay restores
only the 20 production Go files from `35fc53f60`. The first three
reader test files from `27e591fef` run against both versions. Run
registry coverage on the submitted version only. For additional
observations use `go test -count=1 -v -overlay "$overlay" ./scan/internal/langjs`
with an isolated Go replacement map per experiment.

1. Revalidate definitions, references, overlap, membership and scoped
   inventory. Before production edits check all 26 lookups and member
   calls in both parsers. Check the 24 valid bare calls. Require the
   original syntax for catch and finally, which are reserved. Verify
   the parsed kind and text. Check case, near misses, local names,
   modules, project methods, unknown methods, constructors and computed
   forms. Hold the name constant as the binding changes. Exercise each
   earlier path separately. A positive result reached before membership
   cannot prove that the table lookup ran. With the same timer and
   argument, compare unbound, local, named import and namespace
   bindings. Check both predicates. A named import can bypass lookup.
   With a namespace import, compare the callback and delay arguments
   and require the original result even if only one predicate changes.
   Run `TestJSCallbackNames`, `TestJSCallbackForms`, `TestJSCallbackTimer`
   and `TestJSCallbackBrowser`. In the timer test check both
   `nodeCompletion` and `languageCallback` for the same argument. Check
   both reads in `function_uses.go` with `gopls references -d` on
   `languageCallback` and follow the definition of the membership set.
2. Follow a named and an inline function through the function graph and
   value collection. Include a wrapped argument, a function in an object,
   a member reference and a use outside an argument. Observe the caller,
   line and declaration, availability of outside-call information and
   closure path. Cover both call paths in flow_calls.go, both value
   checks in value_uses.go, the three sites in function_uses.go and the
   closure consumer. Keep data, evidence locations and original results.
   Use one binding per module to avoid an earlier handoff. Require the
   exact caller and handed reference for a named use and a property
   reference. Check script scope too. For a bound function the same
   reference can remain while the passed flag changes. For an inline
   function wrapped in an object the graph and collection can disagree.
   Require the original answer from each. Distinguish a visit from a
   parameter receiving the second argument. Change only the receiver
   state of the same replace call to separate template replay from
   ordinary flow. Verify the selected path and the helper evidence. Observe both
   entries into a child body and the named replay separately from
   timings, using a test overlay on each build. Run
   `TestJSCallbackReferences`, `TestJSCallbackSites`,
   `TestJSCallbackAssignment` and `TestJSCallbackConsumers`.
   For the overlay, isolate the child from the root traversal in
   `callbackSearch`. Give `rows` and `extra` distinct input identities.
   Evaluate `rows.replace(extra,fn)` with only the receiver's
   `outputHTML` flag changed. Count named replay and argument handoff
   separately. At child entry check both sources, one helper span at
   the call and one invoked span at the body in both runs. Repeat
   the template case with an inline arrow. Expect one visit and
   invoked span, no helper span and neither source. With absent
   outside context or all functions selected, expect no child visit
   for the named replay.
3. Resolve replaced constants back to literal values. Prove each
   narrower comparison kept its operands, guards, argument positions,
   order and exact text. Compare the global list and any pattern text
   independently. Verify every exception with all retained uses, and
   show an extra literal in an exempt declaration is caught.
   Run `TestJSCallbackGlobals`, `TestJSCallbackWrapper`,
   `TestJSCallbackContinuation`, `TestJSCallbackTimers`,
   `TestJSCallbackReplace`, `TestJSCallbackClock`,
   `TestJSCallbackSelection` and `TestJSCallbackPatterns`.
   Compare `git diff 35fc53f60...HEAD -- scan/internal/langjs` to
   the parent after expanding the key constants and joining the
   fragments. Restore just the map, its two reads and the imports.
   Match the ordered Go tokens and comments in all 19 reader files.
   In a separate overlay add a third `"replace"` in `interpreterCall`.
   It must break the token comparison even if the scoped check passes.
4. Use isolated overlays to substitute one key without changing counts,
   break bare and member paths independently, change an early binding
   return, and mix one narrower rule with full membership. Predict
   affected failures and passing neighbors, then run them. Exercise
   both receiver cache orders and check the eight-name intersection.
   Run `TestJSReceiverCache`, `TestJSReceiverRoles` and
   `TestJSCallbackCoverage`. In separate overlays replace
   `queueMicrotask` with `queueMicrotaskMore`, disable each lookup
   separately, bypass the early timer return, then widen the timer
   subset. Run `TestJSCallbackNames`, `TestJSCallbackForms`,
   `TestJSCallbackTimer` and `TestJSCallbackTimers` against the
   relevant substitution. For example, skipping the early return
   must fail the named and alias cases while the global case passes.
5. Require independent examples, exact membership and misses, zero
   lookup allocations, every earlier registration, all five scoped
   checks and the architecture baseline. Repeat the same focused cases
   twice on original and submitted code. Preserve earlier expectations,
   thresholds, CI, test selection and goldens. Run
   `TestJSCallbackLookup`, `TestDeclaredFactsCount`,
   `TestDeclaredCategories` and `TestDeclaredTableNames` in
   `scan/internal/analysispacks` and the six CLI tests in check 7.
   Match the complete passing test and subtest names from the
   script's two reader runs on each build. Check for skips.
6. Apply the [in-tree agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild and verify the submitted source pairs, binary hashes, test
   and project identities. Check all 25 PHP, 16 JavaScript and 11 Python
   projects byte for byte and in equal mode. Measure bare, member and
   enclosing callers. Report elapsed, CPU, allocations and paired
   changes with percentages, warmed and balanced across both orders,
   at least 24 groups and same-build controls. Investigate increases.
   Stop for output changes or unexplained cost.
   Run `TestCompareApplications` once per language on each build
   with the script's equal-mode and `cmp` checks. Run
   `BenchmarkJSCallback` for the bare and member forms and
   `BenchmarkJSCallbackUse` to rebuild the enclosing use record.
   Compare per-operation time, bytes and allocations. Measure elapsed
   and child CPU for the project processes. Count paths separately
   with the script's untimed `TestJSCallbackProbe` overlay.
7. Verify formatting, both builds, vet, documentation, both size checks,
   selection, full offline tests, affected and scoped race tests and
   the three separate non-race checks. Follow
   [verification](../../../../docs/contributing.md#verification). Include
   `langjs` and `analysispacks` under race. Check `TestReaderNames`,
   `TestReaderNamesCollector`, `TestReaderNamesOfOneWord`,
   `TestReaderAsksOnlyItsOwnTables`, `TestRowsFileIsCompiled` and
   `TestArchitectureBaseline` under race in the CLI. Check `TestManyFunctions`,
   `TestNodeModuleCallShapes` and `TestOutputLibraryCallShapes` without race.

## Files

Only the following paths under `.zazz/specifications`,
`scan/cli/testdata`, `scan/internal/analysispacks` and
`scan/internal/langjs` are in scope. Keep the shared parser, registry
machinery, other readers, saved output, CI, goldens, skills and
standards unchanged. Exclude new callback rules and binding changes.

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modify | Link this contract and its PR in the history |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modify | Add the dated contract link |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modify | Record the parent, estimate and role boundary |
| `.zazz/specifications/initiatives/scan-declared-facts/59-js-callbacks.md` | Add | Define callback membership and its evidence |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modify | Explain the 30 additional unrelated uses |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Modify | Own the shared keys and membership table |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Modify | Check exact lookups, misses and allocations |
| `scan/internal/analysispacks/declared_facts_test.go` | Modify | Count the new table and its keys |
| `scan/internal/langjs/declared_callback_names_test.go` | Add | Exercise syntax, bindings and precedence |
| `scan/internal/langjs/declared_callback_sites_test.go` | Add | Check references, recorded uses and caller cost |
| `scan/internal/langjs/declared_callback_narrow_test.go` | Add | Distinguish the narrower checks and patterns |
| `scan/internal/langjs/declared_callback_coverage_test.go` | Add | Compare the independent examples with the registry |
| `scan/internal/langjs/function_uses.go` | Modify | Replace both membership reads and remove the map |
| `scan/internal/langjs/authorization_reads.go` | Modify | Keep the sent-result continuation check |
| `scan/internal/langjs/code_libraries.go` | Modify | Retain timer substrings in the assignment prefilter |
| `scan/internal/langjs/code_redirect.go` | Modify | Compose qualified timers alongside bare timers |
| `scan/internal/langjs/code_stored_links.go` | Modify | Keep the single replacement property check |
| `scan/internal/langjs/flow_calls.go` | Modify | Preserve the three continuation names |
| `scan/internal/langjs/node_builtins.go` | Modify | Keep timer selection and argument positions |
| `scan/internal/langjs/package_origin.go` | Modify | Retain the package continuation subset |
| `scan/internal/langjs/page_calls.go` | Modify | Keep the exact global list |
| `scan/internal/langjs/path_guards.go` | Modify | Preserve the full negated-class replacement pattern |
| `scan/internal/langjs/pglite.go` | Modify | Keep the database continuation subset |
| `scan/internal/langjs/prisma_sql_literal_escape.go` | Modify | Retain distinct quote-doubling checks |
| `scan/internal/langjs/query_evidence.go` | Modify | Keep the native string operation subset |
| `scan/internal/langjs/transparent_wrappers.go` | Modify | Keep all Promise operands and the separate catch role |
| `scan/internal/langjs/xss_client.go` | Modify | Preserve the browser timer prefilter |
| `scan/internal/langjs/xss_client_calls.go` | Modify | Keep client timers and continuations separate |
| `scan/internal/langjs/xss_protection.go` | Modify | Preserve single and global replacement checks |
| `scan/internal/langjs/xss_storage.go` | Modify | Compose the dotted continuation suffix |
| `scan/internal/langjs/xss_template_flow.go` | Modify | Keep template replacement and replay selection |

## Delivery

Estimate 30 counted files and one fixture. Allow 19 reader files,
three pack files, four reader test files and four specification and
plan files. Recount on the reviewed base. No migration. Revert as a
unit. Record verification in the [initiative log](../../../standards/agent-execution.md#execution-records).
Independent contract review precedes implementation. Require the
existing-test warning, a draft, fresh independent
[passes](../../../standards/pr-process.md#review-passes-run-in-series)
and published outcomes. The lead verifies integration and hosted
checks and confirms Ready. Michael approves and merges.

Stop if the base moves, the file list differs, a check changes its
answer or a timing increase remains unexplained. Reconcile the parent
and inventory and repeat the affected comparisons before resuming.
Michael decides any change in scope, acceptance or review shape.

## Open questions

No new category. Item 27 stays separate. Leave #921 and Track 2 alone.

## Implementation and review change log

Independent design review separated the two membership decisions, the
eight common spellings and the narrower comparisons.

The contract review distinguished the two timer shortcuts and five
composed forms. It separated reserved syntax from the 24 valid bare
identifier calls and identified an identical call with two dispatch
paths. Require the input contribution as well as the callback visit.

2026-12-31 · Recounted on the integrated receiver branch. Retained the
existing parser reason, updated the file estimate and named the report
boundary and the separate registrations. Independent review identified
the shadowed browser fallback and separate text and method checks.
Exercise each on the original reader.

2026-12-31 · [Pass two](https://github.com/zazzcode/zazzles/pull/1053#issuecomment-8259313544)
found that totals alone omitted file boundaries and that a reviewer
had to infer the test selectors. Listed the paths and their purposes
and tied each check to its tests and observation procedure. The
scope, expectations and review requirements stay the same.
