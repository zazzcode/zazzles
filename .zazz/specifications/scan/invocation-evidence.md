# Which invocation does the decision model see?

## Capability

Give the model the source needed to judge a particular operation for a particular invocation. Start in Python. Show that the same criterion can be met independently with JavaScript and TypeScript source. A reviewer who sees only the question and its supplied code should be able to identify the caller, its input, relevant conversion or control, helper, receiver and operation, including any unresolved part of the path.

**First deliverable.** Build a reproducible offline test that detects a missing or misattributed invocation and locates the first observed loss. It can succeed while exposing a product defect. **The product goal stays open** until a subsequent comparison shows better evidence in actual scheduled requests for Python and confirms the improvement in JS and TS. A model verdict requires separate evaluation.

## Required reading

Read the [proposal](../../proposals/language-modules/README.md#two-calls-to-the-same-python-helper), [comparison](../../proposals/language-modules/evaluation.md#prove-the-improvement-in-python), [module layout](../../architecture/README.md#why-the-files-live-here), [baseline contract](language-modules.md#acceptance-and-test-strategy) and [recording example](../../../scan/internal/judge/language_modules_test.go). Follow the [orientation](../../docs/zazzles-agent-orientation.md#task-reading-paths), [request standard](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on), [scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [tracing limits](../../standards/tracing.md#how-far-to-trace), [testing standard](../../standards/testing.md#9-evidence-expected-on-a-pr) and applicable [standards index](../../standards/index.yaml) entries.

## Invariants and decisions

- Keep the measurement draft and CI offline. Use inert synthetic fixtures and an in-process recording transport with a dummy credential. No application execution, network sends, live model, saved schema changes, prompt changes, public switches or golden refresh in these tests. Capture the scheduled body even when the recorder deliberately returns an error.
- Define truth from source before inspecting the scanner. Preserve the location of each call, even when two calls share an entry, helper and operation. A report or preview can differ from what the scheduler sends.
- Go establishes the binding and supplies the relevant source. Preserve uncertainty instead of guessing the origin or crediting one caller with another caller’s control. The model judges the effect.
- Use a shared evidence requirement across the three languages. Keep hand-written Python scope and binding rules together in `langpy`. Give each behavior one owner and focused tests. Use `langjs` for JS/TS semantics. A shared consumer that drops a fact needs one shared correction.

## One question, enough context

One focused question may need several multi-line blocks from different files. Supply the relevant handler, argument assignments, conversions, checks, helper definitions, receiver setup and operation. Identify **both the invocation and the operation** inside that context. Use the file and exact expression or source range for each. A line number helps locate the code. Two calls on the same line can require columns or byte spans to distinguish them. If the question cannot distinguish them, record ambiguity. Never transfer a result to a neighboring call simply because it appears in the excerpt.

**Select the smallest complete set of relevant source blocks.** Start with a contiguous block around the target that preserves its enclosing conditions. Follow the value to the caller. Include separate excerpts with file and source locations for any relevant definitions, checks or receiver setup elsewhere. Skip unrelated code between those blocks. Include the whole file only when its contents are needed to understand the operation. Provide complete blocks when smaller excerpts would hide a dependency or alter the meaning. Keep unrelated functions and branches out. File size and proximity alone cannot establish relevance. If a relevant dependency is missing or a limit is hit, record the omission and preserve uncertainty. Never improve the size metric by dropping required code.

The current [SQL text path](../../../docs/scan/analysis/database-injection.md#sql-calls-with-no-driver-contract) already supplies a call with file, line and text plus source blocks. The [operation excerpt](../../../scan/internal/parse/sql_text.go#L266) covers the whole file up to 16,000 bytes, otherwise the operation and up to 60 lines on either side. The [request builder](../../../scan/internal/judge/sql_text_operation.go#L99) can include further recorded blocks and removes contained excerpts. This is the policy for one excerpt in this path. Other families may differ.

Test two independent questions about identity. Which invocation reached this operation? Which operation in this block is the target? A block can contain multiple operations with different outcomes. Match each assessment to its intended pair. No new prompt text, wire field or additional send is prescribed by this measurement.

## Scope and review shape

One test-only draft based on the reviewed Language Module layer, with its documentation. Keep [the earlier Python experiment](https://github.com/zazzcode/zazzles/pull/636#issuecomment-8049116309) separate. Five planned files at most.

| Path | Change and owner |
| --- | --- |
| `.zazz/specifications/scan/invocation-evidence.md` | New contract, maintained by the lead |
| `.zazz/architecture/README.md` | Lead documents the current layout and ownership |
| `scan/internal/judge/invocation_evidence_test.go` | Contributor implements the source expectations, comparison and mutation tests |
| `scan/internal/judge/invocation_requests_test.go` | Contributor captures the offline requests and correlates observations |
| `.zazz/evaluation/invocation-evidence.md` | Lead records reproducible results, limitations and the next repair decision |

The contributor owns only the two new test files. Read the existing sources under `scan/cli/testdata/language-modules/` without edits. Exclude product fixes, package moves and new runtime types from this measurement draft. Before a repair, the lead must record the first observed failure, exact files, regression tests and rollback in a separate bounded change. Keep the test oracle fixed across the comparison.

## Acceptance criteria

1. **Independent expectations.** In `TestInvocationEvidenceCases`, use the A1a and A1b sections of [Python](../../../scan/cli/testdata/language-modules/A-py.txt), [JavaScript](../../../scan/cli/testdata/language-modules/A-js.txt) and [TypeScript](../../../scan/cli/testdata/language-modules/A-ts.txt). Add a reversal of the two A1b call lines per language in memory. Include the three A1b assignment [variants](../../../scan/cli/testdata/language-modules/variants-A.txt). These twelve programs each have two distinct invocations of one operation. Add B2a and B2b from [Python](../../../scan/cli/testdata/language-modules/B-py.txt), [JS](../../../scan/cli/testdata/language-modules/B-js.txt) and [TS](../../../scan/cli/testdata/language-modules/B-ts.txt) as six controls with two operations each. Assert 18 programs, 45 reachable invocation and operation pairs, and three explicit absences. Keep the published panel and variants separate from the reversals. Recompute source spans from each final input. Reject a missing or ambiguous anchor.
2. **A meaningful failure.** `TestInvocationEvidenceMutations` must detect a swapped input or conversion, missing second call, duplicate first body substituted for a different second body, absent helper or receiver source and a changed call target. Also swap the targeted operation while keeping the entire source block, and supply two different calls on one line as a comparator mutation. The line alone must fail that test. Changing only enumeration order passes. Reject a moved control boundary, a broken target hidden by caller ambiguity, a missing closed question, a changed first-loss stage and a missing validation skip. Require a unique call location or an unambiguous expression linked to the question. For `rack` and `title`, include the assignment that binds that value. Two copies of a handler containing both lines, without an identifiable target for each question, cannot satisfy both calls.
3. **Actual sends.** `TestInvocationRequests` records pre-schedule facts, eligible previews, traces, captured bodies and skipped reasons. Omit the example’s `OnlyFamilies` filter. Use the all-family scheduler with one worker and a limit above the fixture size. Fail on a missing capture or unaccounted send. Preserve multiplicity. Use IDs only for correlation within a run. Compare the source-derived invocation to the decoded question independently of trace metadata. Record unrelated validation work separately. A skipped invocation needs an explanation and still counts in the denominator.
4. **First loss.** The same test runs twice and reconciles every expected call and every send, including absent, ambiguous and extra observations. Classify the earliest evidenced difference at discovery, binding, recorded use, assembly or scheduling. If two stages cannot be distinguished, report the interval and the missing observation. When the first accessible observation is an assembled use from `pipeline.Analyze`, report any earlier loss as an interval from the source to that use. Record the source locations needed to investigate it. Never infer a cause from final text alone. In a strict test-only diagnostic require correct evidence for every intended invocation. In the regular suite keep any characterized discrepancies explicitly separate from the expected facts and fail on any drift, including a stale discrepancy.
5. **Independent verification.** In the evaluation give one source-to-request comparison per language, the two orders, and the controls. Report counts for missing, misattributed, unnecessary and duplicate questions, omitted source and bytes separately. Match each focused assessment to at most one intended invocation and operation pair. Count a question on an explicitly absent pair as extra. Count an unmatched expected invocation as missing, a question tied to the wrong input as misattributed and repeated identical questions beyond the first as duplicates. These dimensions may overlap. Two identical questions naming only `shelf` leave `name` missing and contribute one duplicate. Do not add the dimensions into a score. Identify one owner for the relevant language behavior and test whether another case can reuse it. Include a simpler shared alternative and the limits of the comparison. Verify the commands below and the scoped diff.
6. **Unrelated source.** In `TestInvocationRequestFocus`, start with A1a in each language. Use the original as control. Append unused, uniquely named, side-effect-free functions with no references to the fixture. Append definitions until one generated copy first reaches 14,500 bytes and a second first reaches 17,500 bytes. Verify the two sizes straddle 16,000 bytes. Keep the original source positions fixed. Report these six extra inputs separately from the eighteen programs. For each actual question match the target, handler, conversion, helper, imports, receiver and operation. Count unused definitions appearing in the source, omitted required facts, excerpt bytes and total request bytes. The strict criterion is zero added unused functions and no missing relevant evidence. Characterize current failures separately. Include a comparator mutation that drops a required definition while reducing bytes. It must fail.

## Test strategy and execution

Begin with `go test -count=1 -v -run '^TestInvocationEvidenceMutations$/^swapped_input$' ./scan/internal/judge`. Verify the named subtest runs and fails while the comparator accepts the swap. Make it reject the swapped case with unchanged totals. Then run the unmodified scanner on Python. In A1b `name` is raw and only `shelf` passes through `int`. In the assignment variant the converted input comes first. Check that the question points to the intended call even if the excerpt shows both. Keep the helper definition, receiver initialization and operation visible.

Repeat on JS and typed TS with `Number`. Freeze the same semantic checks before comparing any correction. The initial observation was one Python SQL question for two calls and two identical JS or TS questions naming only the second input. Reproduce or challenge these observations. They are not expected source truth. Keep the two-handler A1a case correct.

**Two operations in one block.** In each B2 fixture the helper has operations on lines 4 and 6. The first caller reaches both. In B2a the second caller passes false and reaches only line 4. In B2b it passes true and reaches both. Require three and four reachable pairs respectively for each language. Count the additional JS and TS B2a question observed for the second caller at line 6 as a discrepancy if reproduced. Never infer that both operations are vulnerable, or even reached, from their presence in one block.

Run from the repository root after adding the tests. The strict command is diagnostic and should expose existing omissions until corrected. Check the actual failing cases, not just the exit code.

```sh
go test -count=1 -run '^TestInvocation' ./scan/internal/judge
ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocationRequest(s|Focus)$' ./scan/internal/judge
go test -race -count=1 -run '^TestInvocation' ./scan/internal/judge
go test -count=1 -run '^Test(LanguageModule.*|WrittenWays.*|ArchitectureBaseline)$' ./scan/internal/judge ./scan/internal/pipeline ./scan/cli
go vet ./scan/internal/judge
go test -count=1 ./tools/docguard
git diff --check
```

## Product decision after measurement

For a repair, compare the unchanged baseline with the candidate. Require accurate invocation evidence for the affected cases under both orders. Check that unused surrounding code stays out even when the complete file would fit. Preserve existing correct paths and expose uncertain ones. Check Python B3 member selection, local import shadowing and unresolved dispatch separately during the repair. They are outside the eighteen measurement programs. Compare the 64 originals, 17 variants and additional controls. A byte change, fewer requests or a higher report score alone cannot count as success. Show whether the improvement depended on a module-specific fact. If only shared code changed, credit the shared correction. JS and TS exercise one additional module. A future Java module would test extensibility separately.

## Conditional paid evaluation

After the repair, the lead may use **up to 200 paid judge attempts in total for the authorized overnight run**. This separate manual evaluation is outside the starter tests, contributor tasks and CI. Review candidate source selection offline first. Verify the intended invocation and operation, necessary context, lack of unrelated code and absence of private input. Use only reviewed synthetic cases and the [project judge](../../../docs/scan/decision-models.md#scope-a-live-run) with `gemini-decision-1`. No fallback.

Predeclare expected outcomes. Compare matched baseline and candidate cases on the same model. Prioritize Python, then verify JS and TS. Report missing judgments and unsupported paths alongside model answers. A small comparison cannot establish general accuracy.

Use one sender and an append-only local ledger across branches, agents and resumed sessions. Before each batch reserve the worst-case number of sends, including split requests, follow-ups, retries and discovery. Count failed attempts. Reconcile actual counters before releasing unused reservations. Retain uncertain reservations. Never start an unbounded batch or exceed the remaining allowance. If blocked or out of budget, continue offline. Report usage, remaining balance and limitations.

## Agent implementation rules and run log

Work in the assigned worktree only. The lead confirms the parent, branch and standards, serializes edits and owns commits, CI and the draft. Never merge into integration. Append decisions, source revisions, red and green evidence, strict failures and outstanding risks to the shared ignored run log under `.zazz/ephemeral/`. During the starter measurement, stop the affected step and report a missing fixture, unexpected branch or scope, conflicting standard, need for live requests or production edits. Reassess after three identical test failures or two formatting failures. Continue independent checks.

## Definition of done

- [ ] All six criteria have evidence and all eighteen source cases reconcile. Six additional source-size controls are reported separately.
- [ ] Scoped tests, race, vet and documentation checks pass. Every strict failure has an explicit explanation.
- [ ] The evaluation distinguishes measurement success from product improvement. Review and CI cover the same revision.
- [ ] The lead reconciled the changed files, applicable standards and run log. The draft links this contract and verification.

## Open questions

No open decision blocks the offline measurement. The first observed loss determines the scope of the subsequent repair.

## Agent implementation prompt

> Implement criteria 1–4 and 6 of `.zazz/specifications/scan/invocation-evidence.md` in the two assigned judge test files. Read the contract and required standards in the assigned worktree. Begin with a failing swap test. Use the recording transport on Python first, then JS and TS. Require enough multi-line context and a precise invocation and operation target. Test repeated callers and multiple operations in the same block. Check that unused functions stay out while required multi-line code remains. Preserve source truth, show what the model would actually receive and identify the earliest loss you can prove. Follow the scope and halt conditions. Return exact commands, results by language, unresolved cases and changed files to the lead for the run log. No commits, pushes, product edits or external calls.

**Independent verifier prompt**

> Read the contract and independently derive the intended invocations from the fixtures. Review the captured questions without relying on scanner IDs or the author’s labels. Check both orders, the operation and caller targets in the supplied blocks, and the controls, try the mutations, assess the scope and verify the reported results. Return evidence by criterion and any discrepancies. Do not edit the implementation.

## Implementation and review change log

| Date | Source | Decision and verification impact |
| --- | --- | --- |
| 2026-12-24 | Owner clarification | Prioritize the evidence the model receives in Python. Confirm transfer in JavaScript and TypeScript. Test ownership of the Go behavior and measure the baseline before a product correction. |
| 2026-12-24 | Owner follow-up on multi-line blocks and targeting | Added precise caller and operation criteria plus six B2 controls. Verify 45 reachable pairs and three explicit absences across 18 programs. |
| 2026-12-24 | Owner clarification on focus | Added six off-panel size controls. Exclude irrelevant code while preserving every required fact. |
| 2026-12-24 | Owner authorization | Allow the lead up to 200 total paid attempts for the overnight comparison after offline source review. Automated tests remain offline. |
| 2026-12-25 | [Review 1](https://github.com/zazzcode/zazzles/pull/638#issuecomment-8054625502) | Verify literal source ranges, distinguish no target from ambiguity, and check question, stage and validation drift independently. |
| 2026-12-25 | [Review 2](https://github.com/zazzcode/zazzles/pull/638#issuecomment-8054759825) | Isolate real source omissions even for ambiguous callers. Check the observed input range and validation skips independently of strict SQL differences. |
| 2026-12-25 | [Review 3](https://github.com/zazzcode/zazzles/pull/638#issuecomment-8054890146) | Separate source coverage from target credit. Cross-check the supplied SQL shape against the operation. Derive omission probes directly from fixture lines. |
| 2026-12-25 | [Review 4](https://github.com/zazzcode/zazzles/pull/638#issuecomment-8055014586) and owner authorization | Check caller ranges separately from target credit. At all three sizes accept shared setup and the selected handler, reject a sibling fragment, the complete sibling and the entire caller file. One further independent pass authorized. |
