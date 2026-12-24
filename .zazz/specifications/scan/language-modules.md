# Compare language capabilities offline

## Capability

A maintainer can reproduce a caller-specific regression, locate the first missing fact and check the saved result independently. The [proposal](../../proposals/language-modules/README.md) defines Language Module, runner and Language Adapter. An existing language package owns its capabilities.

## Required reading

Read the [evaluation protocol](../../proposals/language-modules/evaluation.md), [shared code contract](../report-shared-code-middleware/README.md), [performance contract](../report-shared-code-middleware/00-performance.md), [testing standard](../../standards/testing.md), [design principles](../../standards/design-principles.md) and the standards matched by the [index](../../standards/index.yaml). The [previous experiments](../../learnings/detection-generalization/README.md) motivate measuring missing evidence before changing syntax readers. The [shared code study](../../learnings/report-shared-code-middleware/README.md) motivates scoring what was saved separately.

## Invariants and decisions

- The scanner MUST only read inert synthetic inputs. Use existing output files, temporary directories and local recording transports. An offline response proves nothing about model quality.
- Keep two independently authored sets of 32. Freeze source and expected relationships together before scanning. Run each set privately first, then verify digests and exchange. Preserve corrections and variant results separately.
- Keep all 64 programs in the denominator. A missing observation MUST survive comparison. A known gap can explain a failure but MUST NOT replace source truth. A change that transfers protection or loses existing evidence blocks acceptance.
- A route, function entry, handover and listed row are separate observations. A control on one path alone cannot establish protection. Use source spans across builds and compare native IDs on identical input.
- Use one text archive per author and language to keep paired sources and their expectations together. A location names a file and one-based line. Resolve to source ranges before comparison. The manifest describes the operation inside a definition, named input, applicable control, entry, call and reach state. A runtime choice requires a local diagnostic if unresolved.

## Scope and review shape

| Draft and branch | Base | Paths and estimate | Boundary and state after integration |
| --- | --- | --- | --- |
| Offline baseline · `scan-astra-shared-tests` | `scan-astra-shared-code` | Offline files below. 11 counted and 11 fixtures | AC1–6. Default gate compares reviewed losses. Strict diagnostics report gaps. Product stays unchanged |
| Module contract · `scan-astra-modules` | `scan-astra-shared-tests` | Language and parse packages, architecture and standards. Estimate 36 counted, no fixtures | Existing syntax capabilities have tests. All offline outputs stay unchanged |
| Python example · `scan-astra-python-selection` | `scan-astra-modules` | One measured capability in Python and its regressions. Estimate ten counted and one issue list | Require positive and negative cases, no lost finding or transferred protection. Earlier drafts work independently |

Each draft targets its immediate parent until that parent lands. Review the evaluator in the first draft. Keep it fixed during the later comparisons.

The offline draft adds only these files. The contract and evaluator belong to this draft.

| New paths | Purpose |
| --- | --- |
| `.zazz/specifications/scan/language-modules.md`, `.zazz/evaluation/language-modules-offline.md` | Contract, commands, results and limits |
| `scan/cli/language_modules_test.go`, `scan/cli/language_modules_{compare,source,bindings,mutations,cards}_test.go` | Panel and variants, comparison, source evidence, parameter bindings, fault injection and card counts |
| `scan/cli/testdata/language-modules/[AB]-{js,ts,py,php}.txt` | Frozen programs and source expectations |
| `scan/cli/testdata/language-modules/variants-[AB].txt`, `scan/cli/testdata/language-modules/issues.txt` | Independent follow-ups and reviewed panel differences |
| `scan/internal/pipeline/language_modules_test.go`, `scan/internal/judge/language_modules_test.go` | Runner isolation and request recording |
| `agent/internal/codescan/language_modules_test.go` | Bundle and reader checks |

No new public flags, runtime descriptors, persistent events, saved fields, paid calls, golden updates or detection changes in the first draft. Do not add a language or change the decision protocol. Record the precise files and gates of later changes here before starting each.

## Acceptance and test strategy

Run the [offline commands](../../evaluation/language-modules-offline.md#method) from the repository root. The first runs all `TestLanguageModule` tests for criteria 1–5. The second deliberately fails on each unresolved panel case.

1. **Comparator.** Start with a failing test that swaps two callers' controls and results at fixed totals. Require both locations. Also reject missing, unexpected and duplicate observations, changed request bytes, unequal inputs and unknown treated as absent. Reordering equivalent observations MUST pass. Verify with `TestLanguageModuleComparator`, `TestLanguageModuleSourceMutations` and `TestLanguageModuleRequestMultiplicity`.
2. **Source.** Run the four pairs per author in each of JS, TS, Python and PHP through the CLI. Compare caller, definition, handover, operation, invocation, input and controls. Identify unsupported cases and missing diagnostics. Match each call to a distinct use and check each input’s parameter at both transfers. Check raw and final outcomes even for extra operations. Report all differences, first difference, core and extension separately. Run `TestLanguageModules` in both modes and check `TestLanguageModuleBindings`, `TestLanguageModuleSourceMutations`, `TestLanguageModuleProjection`, `TestLanguageModuleHandover` and `TestLanguageModuleDispatch`.
3. **Readers.** Independently group recorded operations. Verify membership, counts, outcomes, saved and computed cards, repeated scans with reordered input, and the existing report and repair reader checks. Exercise bundle validation and coverage rules. Verify with `TestLanguageModules`, `TestLanguageModuleCardCounts`, `TestLanguageModulesReaders` and the baseline command below.
4. **Isolation.** Observe selected and called runners, configuration-only routes and embedded code. Record offline request bodies and distinguish measured calls from preview. Measure fresh processes separately. Keep these probes outside the panel. Run `TestLanguageModulesIsolation` and `TestLanguageModulesRequests`. Use the [isolation protocol](../../proposals/language-modules/evaluation.md#a-separate-check-for-module-isolation) and the two fresh processes below.
5. **Evidence.** Run the unchanged architecture, shared code and written ways suites uncached. Report per-language totals, disagreements, limitations, independent follow-ups and missing capabilities alongside observed gaps. The panel cannot estimate coverage of absent checks. Compare `TestLanguageModules` and `TestLanguageModuleVariants` with the [results](../../evaluation/language-modules-offline.md#baseline-results-after-correction) and run the baseline command below.
6. **Delivery.** Format changed Go files, run scoped tests and vet, check links, size and whitespace, resolve review findings and check CI. Leave stacked drafts for human review. Run the offline gate above and the delivery checks below. Confirm the paths against the scope table. Check the [review record](../../standards/pr-process.md#review-passes-run-in-series) and CI for the same head.

**Fresh processes for 4**

Compare route reader hits in the two coverage profiles. For package initialization use the test binary’s Go initialization trace. Coverage alone cannot measure startup cost.

```sh
profiles=$(mktemp -d)
go test -count=1 -run '^TestLanguageModulesIsolation$/^Express$' -coverprofile="$profiles/full.out" -coverpkg=./scan/internal/langpy,./scan/internal/langphp ./scan/internal/pipeline
go test -count=1 -run '^TestExpressLoginGolden$' -coverprofile="$profiles/routes.out" -coverpkg=./scan/internal/langpy,./scan/internal/langphp ./scan/internal/pipeline
```

**Baseline for 3 and 5**

```sh
go test -count=1 -run '^Test(ArchitectureBaseline|Shared.*|ReadSharedCode.*|SavedSharedCode.*|SARIFSharedCode.*|ScanConsoleSharedCode.*|Card.*|WrittenWays.*|Coverage.*|Registration.*)$' ./scan/cli ./scan/internal/analysis ./scan/internal/report ./agent/internal/codescan ./scan/internal/judge
```

**Delivery for 6**

```sh
gofmt -l scan/cli/language_modules*_test.go scan/internal/{pipeline,judge}/language_modules_test.go agent/internal/codescan/language_modules_test.go
go test -count=1 ./scan/cli ./scan/internal/pipeline ./scan/internal/judge ./agent/internal/codescan
go test -race -count=1 -run '^TestLanguageModule' ./scan/cli ./scan/internal/pipeline ./scan/internal/judge ./agent/internal/codescan
go vet ./scan/cli ./scan/internal/pipeline ./scan/internal/judge ./agent/internal/codescan
go test -count=1 ./tools/docguard
```

After committing, set `BASE` to the pinned parent tip and run these checks.

```sh
git diff --name-only "$BASE" HEAD
git diff --check "$BASE" HEAD
go run ./tools/mdlint -base "$BASE"
go run ./tools/prsize -base "$BASE"
```

## Second draft · Make four existing syntax contracts explicit

The [Language Adapter proposal](../../proposals/language-adapters.md#how-to-get-there) supplies steps 1–4. Keep layout A in the current packages. A Language Module is a language package with tested capabilities. No new runtime type, global registry or selection change.

### Review scope

- Update this contract, the [architecture index](../../architecture/README.md), the [saved results guide](../../architecture/saved-results.md) and the [analyzer](../../standards/analyzers.md) and [code structure](../../standards/code-structure.md) standards.
- In `scan/internal/parse` change the form type names in `guard_climb.go`, `command_guards.go`, `core_api.go` and `operation_function.go`. Add `adapter_list_test.go` for inventory and ownership.
- In `scan/internal/langjs` and `langpy`, extract or rename the four tables to `adapter_guards.go`, `adapter_bindings.go`, `adapter_returns.go` and `adapter_unread_calls.go`. Their sources are `guard_lang.go`, `log_content.go`, `operation_function.go`, `unread_calls.go` and the JS variant in `path_component.go`. Keep project lookup, connector knowledge and resolution in ordinary package files. Preserve Python exit behavior in a separate connector file. Update `guard_climb_test.go` where needed.
- In `langphp` extract only `adapter_returns.go` from `operation_function.go`. Update `operation_function_test.go` in PHP and Python to share the enclosing-callable helper. Add `adapter_test.go` in each of the three packages.
- The original estimate was 36 changed files including renames and deletions. Correcting the renamed type in the saved results guide brings the count to 37. This is one behavior-preserving draft against the reviewed offline parent. No registration, producer, framework policy, report or dependency change.

### Acceptance and execution

7. Start with `TestSameFactEveryLanguage` in each package. Exercise the shared readers with real parsed programs for positive, absent and ambiguous or deferred forms, including typed TS and the JS component variant. Identify PHP’s three missing shared bindings with syntax witnesses. Treat constructor calls and explicit exits separately when recording Python behavior.
8. Make the inventory test fail on the current names and locations first. Use `GuardForms` and `ReturnForms` alongside `BindingForms` and `UnreadCallForms`. `TestAdapterList` checks construction and shared field consumption. `TestAdaptersSpeakGrammar` checks grammar literals and package boundaries. Grammar answers carry no policy. Explain any limits of the static checks.
9. Keep the previous layer’s issue ledger and baseline outputs unchanged. Rerun all 64, variants, isolation, reader, request, written-ways and architecture checks and changed packages. Compare matched offline bundles. Test performance on fixed synthetic inputs before any claim about cost. Leave the whole-call pilot and route optimizations out of this change.

Run these checks in addition to the unchanged baseline. Compare the sorted panel rows with the offline parent. The static checks cover Go declarations, direct field selections, syntax literals, policy imports and direct record literals. They cannot determine what an arbitrary callback does. The real syntax tests exercise those callbacks. A successful PHP witness establishes syntax only.

```sh
go test -count=1 ./scan/internal/parse ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp
go test -race -count=1 -run '^Test(SameFactEveryLanguage|Adapter.*|UnreadCall.*|GuardClimb.*|ReturnedFunctionReference)$' ./scan/internal/parse ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp
go vet ./scan/internal/parse ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp
```

## Third draft · Which input reaches the operation?

Python B3a and B3b already reach the operation through both helper calls. A caller passes a literal selector. Reading a member of the returned dictionary currently attributes both arguments to the use. Correct that association in the Python package. The [tracing standard](../../standards/tracing.md#following-more-code-only-adds-records) applies unchanged. Follow no extra code. Preserve the original call with both inputs in context. Keep every true source, the selected transfer chain, every prior use, limit and control. Let the existing validation pass account for a sibling input that no longer reaches this use. Never decide protection here.

10. Before implementation, add a renamed Python example with swapped keys and callers. It must fail on the parent. Require the same two argument bindings, return, projection, source and operation as the chosen path. Leave the evaluator and source fixtures unchanged.
11. Use a direct positional literal in the current invocation only. Require a plain first assignment from an immediate single lookup on a resolved helper returning a fresh dictionary. The entry must pass direct input reads and the literal in a standalone call occupying the entire final executable statement, with at most a plain literal return after it. All inputs must share the same request-visible source text and container. Compare offline request bytes on both matching and mixed inputs. The helper must consume the assigned value in the next and final statement. Require a local definition or a direct top-level import of the named function from one unambiguous root file. A re-export or competing module path keeps both sources. Both function names and the defining module must have only direct references in the parsed project. Keep ordinary value flow unchanged. Apply the selected source only when the SQL text reader has already recognized the operation and its single text operand. Logging and all other readers retain the original return value. A write through a function object or a forwarded argument cannot establish this binding. Require simple parameters, distinct plain string keys, raw inputs and one direct return. Reject uncertain syntax, incomplete bindings, controls, merges, unknowns and gaps. Reuse evaluated values once. Keep the existing result when proof fails. This includes the current empty-key lookup behavior. Test both acceptance and refusal, including rebinding and ambiguous returns.
12. Compare all 64 reports against the parent. Only B3a and B3b in Python may change. Inspect the complete report differences, including any restored validation records. Match each operation by entry, invocation, kind and sink. Require identical contexts, statuses, selected dependencies and applicable gaps. Snapshot IDs include the dependency list and check. Record each changed ID and confirm all grouping links under that mapping. The unused argument must retain a separate validation record and its uncertainty. Check saved readers, offline transport, race, performance, architecture and written ways. Remove only independently confirmed stale issue rows. Keep the numeric tuple variant open. Report remaining failures and limits in the [evaluation](../../evaluation/language-modules-offline.md).

Scope is `scan/internal/langpy` for the call frame, project name index, SQL text evidence, selection and tests, the reviewed differences file in CLI testdata, this specification, its evaluation and [following values](../../architecture/evidence-and-claims.md#following-values). No new call edge, live model call, framework rule, new shared API, saved field or change to the report reader. Revert this draft independently to restore broad attribution and the four issue rows.

```sh
go test -count=1 -run '^TestPythonSelection' ./scan/internal/langpy
go test -count=1 ./scan/internal/langpy
go test -race -count=1 -run '^TestPythonSelection' ./scan/internal/langpy
go vet ./scan/internal/langpy
```

## Agent implementation rules

Read the current contract and local run log first. Work only in the assigned checkout and owned files. Keep the product revision fixed through measurement. Run the smallest relevant failing test before widening checks. After three failures of one test or two formatting failures, recheck the premise and record the cause. Stop the affected step on a scope conflict or an unavailable required input. Continue independent work. Record commands, failed attempts, revisions, decisions, counts and outstanding risks in the ignored local run log under `.zazz/ephemeral/`.

**Implementation prompt.** Implement the assigned numbered criterion in the files of the current draft. Follow the [execution discipline](../../docs/agent-execution-discipline.md). Return exact evidence, limitations and a list of changed files. Preserve other authors' work and never refresh expected scanner output.

## Definition of done

- [x] Comparator faults detected, independent runs reconciled, limitations published.
- [x] Reader, isolation and existing baselines checked without a live provider.
- [ ] Review findings resolved and verification attached to each draft.

## Open questions

Which failures repeat in new forms, and which belong to a language reader? Use the first reproducible loss to choose a bounded example. Defer any decision about paid evaluation.

## Implementation and review log

| Date | Change | Reason |
| --- | --- | --- |
| 2026-12-24 | Initial test contract | Owner approved 64 scenarios and staged implementation. The updated parent includes page calls. |
| 2026-12-24 | [Offline results](../../evaluation/language-modules-offline.md) | Both sessions reproduced 42 exact programs and the same 37 differences. Separate follow-ups repeated 15 of 17 losses. |
| 2026-12-24 | Review 1 | Correct Python source and PHP projection. Check missing and duplicate function operations, independent counts, gap relevance and transport multiplicity. Pin the base and owner for each slice. |
| 2026-12-24 | Review 2 | Map each criterion to its checks. Reject a single use shared by repeated calls, missing or swapped bindings across both transfers, and changed raw or final outcomes on unexpected operations. |
| 2026-12-24 | Review 3 | Compare complete A3 project-call and handover collections by definition, role and site independently of operations. `TestLanguageModuleRelationships` exercises duplicates, invented calls, omissions, kind changes and reordering. |
| 2026-12-24 | Review 4 | `TestLanguageModuleRuntimeHandover` checks duplicate and lost relationships. Compare project calls and handovers for every observed definition. The four additional PHP differences bring the panel to 41. |
| 2026-12-24 | Module contract | Freeze observed answers and move the four syntax tables without changing production behavior. Parent `9c0229f85` has 41 differences. |
| 2026-12-24 | Module implementation | The existing Python reader counts a constructed HTTPException as an exit. The baseline records that behavior separately from raising an exception. Changing a guard needs its own comparison. |
| 2026-12-24 | Python selection | Parent `d352132fa` preserved all 64 reports. Use a single literal selector in one invocation. Candidate IDs include dependencies, so match corrected operations by sink and invocation and check every link. |
| 2026-12-24 | Python review 1 | A later read replaced the sibling input. An intervening check lost its gap. Require a final entry call and adjacent use. Reject forwarding, indirect function uses, containers, annotation and unpacking. Compare original source locations and the unresolved call site. |
| 2026-12-24 | Python review 2 | A module-qualified write could change the helper. Filtering the general return could also drop a logging record. Require project-wide direct references and leave the full return in the flow. Narrow only recognized SQL text evidence. |
| 2026-12-24 | Python review 3 | Require the whole terminal statement and one request-visible source across every input. A sibling expression could overwrite an earlier read. A different container changed the SQL request. |
