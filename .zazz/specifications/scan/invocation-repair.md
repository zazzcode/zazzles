# Keep each helper invocation with its own SQL evidence

## Capability and limits

A handler can call a helper twice and a helper can contain several operations. Supply one question for each reachable pair. Preserve the input, conversion, assignments, conditions, helper and receiver needed to read that pair. The [measurement](../../evaluation/invocation-evidence.md) found a Python duplicate check keyed by entry and operation, and a JS and TS SQL record lookup that overwrites the first input. Both occur before scheduling. This repair covers source-backed SQL text records in Python, JavaScript and TypeScript. Keep other families, PHP, driver contracts, question wording, answer meanings, status rules and CLI options unchanged. No Java work, dictionary-member narrowing, application execution, fixture replacement or golden refresh.

## Required reading

Read the [measurement contract and source criteria](invocation-evidence.md#acceptance-criteria) from the measurement draft, the [module ownership map](../../architecture/README.md#why-the-files-live-here), [SQL text rules](../../../docs/scan/analysis/database-injection.md#sql-calls-with-no-driver-contract) and [evidence size principles](../../architecture/request-size-and-evidence-relevance.md#principles). Follow the [design principles](../../standards/design-principles.md), [scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [general detection](../../standards/general-detection.md#general-patterns-not-sample-fixes), [tracing](../../standards/tracing.md#how-far-to-trace), [requests](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on), [analyzers](../../standards/analyzers.md#change-an-existing-analyzer), [both readers](../../architecture/saved-results.md#the-two-readers) and [testing](../../standards/testing.md#9-evidence-expected-on-a-pr). Verify the [index](../../standards/index.yaml) against changed paths including code structure, writing, specs, project preferences, PR process and slices.

## Review boundary

| Branch | Base | Estimated counted files | Prerequisite and responsibility |
| --- | --- | ---: | --- |
| scan-astra-invocation-evidence | scan-astra-modules | 5 | [#638](https://github.com/zazzcode/zazzles/pull/638) owns the offline comparator, unchanged source oracle and baseline |
| scan-astra-invocation-repair | scan-astra-invocation-evidence | 39 | After parent review, own recording, targeted evidence, wire identity, reader checks and measured results |

This single repair draft changes no product until merged. The measurement alone leaves existing behavior in place. Revert the repair as one unit to recover the parent, including its discrepancy list. Never combine with #636.

Allowed files relative to the repository root, including focused tests in the specified packages, are below. The scope covers 40 files including the tests, issue ledger and documentation.

- `scan/internal/langpy/{binding_index,calls,flow,sql_text,sql_text_follow,sql_invocation,adapter_sql_invocation,sql_invocation_test}.go` for the active helper path, recording and Python source dependencies.
- `scan/internal/langjs/{adapter_sql_invocation,binding_index,automatic_queries,dynamic_registrations,sql_text_record,checks,sql_invocation,sql_invocation_test,helper_condition,helper_condition_test}.go` for per-call association, literal branch handling and JS and TS source dependencies.
- `scan/internal/parse/{core_api,sql_invocation,sql_invocation_test}.go` for shared source selection and identity. `scan/internal/judge/{sql_text_operation,sql_invocation,sql_invocation_test,sql_source_test,invocation_requests_test,accounting}.go` for request assembly, offline verification and removal of resolved discrepancies. Keep `invocation_evidence_test.go` unchanged.
- `scan/internal/analysis/{judgment,invocation_test}.go`, `agent/internal/codescan/{wire_judgment,wire_invocation_test,wire_shape_test}.go` and `docs/scan/schema/zazzles.scan.run.v1.schema.json` only for a new evidence wire identity and checks by both readers. `scan/cli/testdata/language-modules/issues.txt` only for independently verified removals.
- This contract, `.zazz/evaluation/invocation-repair.md`, `.zazz/architecture/request-size-and-evidence-relevance.md`, `.zazz/architecture/saved-results.md`, `docs/scan/analysis/database-injection.md` and `docs/scan/interpreting-results.md` own the explanation and results.

## Acceptance and tests

1. Run the parent's strict invocation and focus diagnostics before and after. Identify each target by the source file and expression or exact range, including same-line calls. Check all 45 pairs and three explicit absences twice. Raw and converted inputs retain their meaning in either order and through assignments. Check the values on the actual wire independently of request IDs. A missing or skipped pair stays missing.
2. First verify Python and its local reader tests. Distinguish active frames from previous calls, including two calls with the same input and two nested paths. Keep genuine duplicate protection. Compare both B3 cases, a local import shadowing a module import with competing origins, and A4b unresolved dispatch. Do not transfer a control or discard a possible input on ambiguity. Retain an explicit limit where resolution fails.
3. Verify JS and typed TS independently. Exercise the same record lookup on two shapes. Never retain the other call's temporary SQL data. Keep the true branch and uncertain cases reachable. Prove an exclusion only with an unambiguous, unchanged literal parameter and its own condition. Test mutation, shadowing, and an unknown argument. Preserve separate line 4 and line 6 judgments.
4. Select contiguous source around the target plus the relevant declarations elsewhere, including the receiver import, setup and handler registration. Preserve multi-line assignments, checks and enclosing control flow. Test dependencies separated by unrelated functions, beyond the old line window, and a second use of the same lookup. Omit every added function in all six size controls. Record omissions and retain uncertainty at limits. Reject any size reduction that drops a required fact. Preserve comment masking and the existing request budget.
5. Keep the two closed questions of `sql-text-operation-v1` fixed. Identify the invocation using recorded source and the operation using the existing call, with byte ranges when needed. Version the changed evidence and validate the selected version in Scan and Agent. Keep the unchanged format for runs without changed evidence. No new top-level saved fields. Compare the simpler shared alternative with the reader-specific correction.
6. Prove the old discrepancy checks fail when the evidence changes. Have an independent reader check the captured questions without scanner IDs before deleting only the obsolete discrepancies. Run the 64 originals, 17 variants, reversals and controls. Compare bytes and source, changes to recorded paths and unresolved examples per language. Keep the full module strict diagnostic as a separate inventory of remaining limitations. Require the ordinary suite, race, vet, docguard, links, formatting, lint, size and CI. Report partial results for any unmet criterion.
7. Follow the [conditional paid evaluation](invocation-evidence.md#conditional-paid-evaluation) only after review. Freeze builds, inputs, questions, expected answers and scoring first. Use small matched batches, the persistent ledger and actual attempt counts. Keep CI and all contributors offline. Separate observed inputs from judgments.

## Evidence boundary

Attach the active helper calls in order as `sql_invocation` evidence to SQL text records only. Leave the operation and recorded dependencies intact. Keep the original source ranges in the report. A separate selection of `sql_source` ranges may replace broad file windows on the wire when it covers the required evidence. Read the already parsed trees, start with the target and active callers, and follow their declarations with a bounded queue. Each language supplies binding nodes using its own scope rules. The shared walk owns neither language's grammar. Keep all credible competing definitions and make unresolved limits visible. If selection runs out of work or cannot locate a required node, retain the original evidence with a reported gap. Preserve masking, ordering, deduplication and the overall request limit.

Give the model the exact invocation as code and a range, any intermediate calls and the operation range. The target is a source expression. It makes no claim about protection. Use one new wire identity for a judged run with that evidence. Keep the old identity when there is no change to the payload. Test both readers and the first differing version. Use no new saved fields, provider, scoring rule or compatibility conversion.

Use the owner's bounded paid comparison as the manual experiment. The full declared comparison set is A1a, A1b, reversal and assignment in all three languages on the two pinned builds. A blocked account, failed offline review, insufficient verified budget or unavailable evaluation leaves that part unmeasured. This comparison cannot authorize a wider deployment.

## Decisions and sequence

A shared change to scheduling cannot recover missing or overwritten arguments. Preserve the active call path before recording. Assign one owner to each grammar rule. Reuse existing scope and binding indexes and the same path for raw, converted and assigned inputs. Do not infer reachability from file proximity. Avoid a second whole-project walk. Use existing source-backed evidence and a bounded dependency search. Where a reference cannot be read safely, retain the wider context and mark the limit. The model evaluates the effect of a conversion.

```mermaid
sequenceDiagram
    participant R as Language reader
    participant S as Source selection
    participant J as Judge
    participant T as Offline recorder
    R->>R: Retain active invocation and operation
    R->>S: Supply source ranges and unresolved evidence
    S->>J: Keep applicable blocks and targets
    J->>T: Schedule the unchanged questions
    T->>T: Compare with source expectations
```

Run the [starter commands](invocation-evidence.md#test-strategy-and-execution), then `go test -count=1`, `go test -race -count=1` and `go vet` on the changed packages and the CLI, pipeline and report. Keep logs of strict and ordinary results. Check `git diff --stat scan-astra-invocation-evidence...HEAD`, whitespace and the [delivery checks](language-modules.md#acceptance-and-test-strategy). Leave incomplete work in draft.

## Agent implementation rules

Use only the assigned research worktree. Work from its root. The lead owns integration, restart checkpoints and the sole manual comparison. That comparison is complete. Do not rerun it. Contributors own disjoint files. Serialize dependent edits. No merges, force pushes or review exceptions. Stop an affected step on a conflicting head or standard, out-of-scope file, missing data, open decision, three identical test failures or two formatting failures. Reassess the cause, preserve a counterexample and continue independent work. Follow the [review limit](../../standards/pr-process.md#review-passes-run-in-series).

## Definition of done

- [ ] All seven criteria have results, exact revisions and limits. No unexplained lost paths.
- [ ] Independent source verification precedes discrepancy removal. Local gates, scope, draft review and CI agree.
- [ ] The lead reconciled the ledger, decision record, handoff and owner report.

## Open questions

The [measurement draft](https://github.com/zazzcode/zazzles/pull/638) passed independent review. The owner prohibits golden refreshes. Leave any changed compatibility snapshots visible and document the exact differences for review.

## Agent implementation prompt

> In the assigned scan-astra-research checkout read this contract, the parent contract and required standards. Follow the agent rules above. Reproduce the assigned loss first, implement and test only your files and return commands, outcomes, limitations and paths to the lead. No external calls or commits. The lead integrates Python first, then verifies JS and TS, and records each experiment and gate.
>
> Independent verifier prompt. Derive calls and operations from the inert source, inspect the actual questions without internal IDs, test the negative cases and check each criterion. Return discrepancies and verification evidence without changing implementation.

## Implementation and review change log

| Date | Source | Decision and effect |
| --- | --- | --- |
| 2026-12-25 | Owner assignment and offline measurement | Preserve invocation identity before request assembly. Compare a shared alternative, test both grammars and measure focus independently. |
| 2026-12-25 | [Parent review](https://github.com/zazzcode/zazzles/pull/638#issuecomment-8060213456) | Start the repair at 8395f9e73. Carry the independently verified candidate into the draft. Enforce zero differences for every invocation case and remove only the 14 verified obsolete module observations. |
| 2026-12-25 | Independent negative cases | Follow static member assignments and imported declarations. Keep nested callers intact. Preserve the branch guard for a later operation and exclude a trailing independent branch on the earlier operation. |
| 2026-12-25 | Manifest check | Re-audit the Agent shape and pin the reviewed public schema. Only the enabled wire version enum changes. Its nullable string shape and disabled rule stay intact. |
| 2026-12-25 | AC4 source selection | Keep syntax callbacks in adapter files. Index static member assignments and return local and imported dependencies from one lookup. Preserve wider evidence when a lookup is incomplete. |

## Review evidence

The [evaluation](../../evaluation/invocation-repair.md) separates source quality, model behavior and compatibility. The pilot covers the existing SQL text path only. The manual run measured the two builds on matched synthetic inputs. Future work on unresolved dispatch, member selection and shorter caller blocks is outside this change.
