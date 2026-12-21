# Agent tooling implementation plan

**First checkpoint.** Follow [01 · Baseline and worktree identity](01-baseline.md) with
[01B · GPT Sol baseline](01b-live-baselines.md). Run one fresh Codex session for each of six
tasks using GPT-6.2 Sol at medium effort. Review the first run before continuing with five more.
After verifying gopls, [02B · Go lookup instructions](02b-go-routing.md) repeats only
the two Go questions with evidence of direct language-server use. Keep Claude Code,
Antigravity and the 54-session matrix on hold.
Measure the current workflow before changing any client. Deliver Go navigation first, then
add keyword search and active-spec routing. Use the tools on real feature work for a week
before deciding whether to try a graph. No step requires a feature team to wait for the next one.

The [proposal](../../proposals/agent-context-tools.md) on the lower `token-optomization-tools`
branch ([PR #421](https://github.com/zazzcode/zazzles/pull/421)) supplies the rationale and measurement protocol. At planning time both documentation
layers await integration. The [specification index](../spec-index.md#4-repository-and-release)
owns status. The human Deliverable Owner decides scope, adoption per client and merge readiness.

## One long-lived worktree

Keep the assigned `token-optomization-tools` worktree for the whole initiative. Each checked-out
branch has a single purpose. A planning layer and eight small contracts let reviewers evaluate
measurement, navigation, retrieval and adoption separately. One large change would make it
difficult to attribute savings or to roll back a single tool. Separate feature work continues
in its existing checkouts. Enroll three active roots explicitly, counting the tooling checkout
only if it is one of the three. Never infer enrollment from the Git worktree list.

### Review order

These are proposed PR boundaries and estimates. Create the next branch only when work starts.
The base column assumes the parent is still open. Use the updated `stage` as the base when all
earlier layers have landed. The optional last phase starts only after the observation decision.

| Slice | Branch | Base | Est. counted | Prerequisite | Boundary check and usable state on stage |
| --- | --- | --- | ---: | --- | --- |
| Proposal | `token-optomization-tools` | `stage` | 2 | Existing workflow | Proposal and summary only |
| Plan | `token-tools-plan` | `token-optomization-tools` | 9 | Proposal | Initial contracts, no tooling enabled |
| [01 · Baseline](01-baseline.md) | `token-tools-baseline` | `token-tools-plan` | 12 | Agreed measurements | Offline identity and usage checks work without any client |
| [01B · Smoke and baseline](01b-live-baselines.md) | `token-tools-smoke` | `token-tools-baseline` | 12 | Verified 01 | Six single-run Codex measurements with verified counters and grades |
| [02 · Go](02-gopls.md) | `token-tools-gopls` | `token-tools-smoke` | 5 | Valid A for the selected client | Optional Go navigation verified independently of QMD |
| [02B · Go lookup instructions](02b-go-routing.md) | `token-tools-go-routing` | `token-tools-gopls` | 9 | Direct gopls preflight | Two Sol tasks graded separately for accuracy and observed tool use |
| [03 · Index](03-qmd.md) | `token-tools-qmd` | `token-tools-go-routing` | 14 | Go configuration and instructions frozen, root checks pass | Explicit keyword lookup in one enrolled checkout, automatic refresh |
| [04 · Active work](04-active-work.md) | `token-tools-active-work` | `token-tools-qmd` | 10 | Fresh, bounded search | Current layer and standards selected in all three clients, direct reads preserved |
| [05 · Field trial](05-rollout.md) | `token-tools-rollout` | `token-tools-active-work` | 6 | Single-root checks green | Three-root trial, measured C vs B, documented per-client decision |
| [06 · Graph pilot](06-graphicle.md) | `token-tools-graphicle` | `stage` | 10 | 05 merged and graph trial justified | Isolated, removable graph lookup or record a decision to skip |

### Planned file scope

Each phase modifies its own contract and the [index](../spec-index.md) for evidence and status.
New Go files below include corresponding new `_test.go` files in `tools/context/`. Keep machine
configuration outside Git. Record extra files and reasons in the owning contract before expanding.

| Phase | Planned new or modified files | Purpose |
| --- | --- | --- |
| 01 | New `tools/context/{main,workspace,usage}.go` and `tools/context/README.md` | CLI, identity, counters and offline examples |
| 01B | New `tools/context/collect.go` and `collect_test.go`. Modify dispatch, CLI guide, plan and index. | Fresh-turn validation, private ledger records and baseline instructions |
| 02 | Modify `.zazz/docs/gopls-setup.md` and `.zazz/docs/agent-tool-integrations.md` | Local setup, smoke checks and reversal per client |
| 02B | Modify `AGENTS.md`, this plan, the Go contract, both setup guides, proposal and summary | Use direct LSP across clients and retain a bounded fallback |
| 03 | New `tools/context/{qmd,refresh}.go` and `.zazz/docs/context-tools.md`. Modify CLI dispatch in `tools/context/main.go`. | Named collections, incremental refresh and pilot setup |
| 04 | New `tools/context/active.go`. Modify dispatch, `AGENTS.md` and the context tools guide. | Resolve the layer and relevant standards |
| 05 | New `tools/context/compare.go` and `.zazz/evaluation/context-tools.md`. Modify dispatch and the context tools guide. | Validate trial ledgers and report adoption |
| 06 | Conditional new `tools/context/graph.go`. Modify dispatch, context tools guide and evaluation. | Compare the optional adapter and record the decision |

### How the pieces fit

```text
Claude Code, Codex or Antigravity
    → 01 verify root, record counters for the task
    → 01B reconcile G1 → collect five more Sol tasks → review results
    → 02 Go question → client-specific gopls → inspect source
    → 02B verify the agent uses the appropriate lookup on two Go questions
    → 04 current PR → assigned specification and matched standards
                     → 03 unresolved documentation question → local QMD
                     → 06 unresolved cross-package question → optional graph
    → 05 grade evidence and compare runs per client
```

The helper is a developer-only Go command under `tools/context/`, invoked locally as
`zazz-context`. No application package imports it. No mandatory client plugin, model, index
or network service enters the application build. Use `go run ./tools/context` during development.
Treat every command below as planned until its phase passes.

| Owner | Stable boundary used by later phases |
| --- | --- |
| 01 | `doctor --json` returns version 1 with `root`, `key`, `branch`, `head`, `module`. A private workspace key survives branch changes. The usage record is separate. |
| 01B | `collect` validates one graded Codex attempt. The first task doubles as the smoke check only when the frozen protocol is met. |
| 02 | Use direct Go LSP. Claude Code uses its plugin. Codex invokes gopls directly. Antigravity uses verified agent navigation or the same gopls commands. |
| 02B | Trace Go definitions and callers with the language server. Read known lines directly. Verify successful lookups separately from answer correctness. |
| 03 | `docs COLLECTION QUERY` returns bounded relative paths, headings, line ranges and excerpts. The refresh lock and verified snapshot belong to this phase. |
| 04 | `active` returns the current layer's parent, contracts, headings and applicable standards. Direct required reading precedes optional search. |
| 05 | Aggregate comparisons consume the 01 ledger and 03 refresh counters. Raw prompts and returned text stay out of exported summaries. |
| 06 | `graph QUERY` is explicit and independently disabled. Results can suggest source locations only. |

Exit 0 means success, including a valid empty search. Exit 2 means invalid input or unresolved
scope. Exit 3 means the optional capability is unavailable or stale. For 2 or 3 emit a short
diagnostic without content and no search hits. A wrong root stops work until corrected. A
missing optional tool in a verified checkout falls back to direct reads. Change a shared
interface in its owning layer first, then repeat every consuming layer's tests.

## Getting reviewed tooling into feature worktrees

1. Follow the [stack guide](../../docs/using-gh-stack.md) in this worktree. Inspect
   `gh stack view --json` and the immediate parent diff before each push. When authorized,
   create draft PRs with the bottom targeting `stage` and each higher PR targeting its parent.
   Check actual bases on GitHub. Prefer a short open stack so useful work can land early.
2. After the owner merges a layer, fetch `origin`, confirm the delivered files on `origin/stage`
   and check the next PR's base and effective diff. If needed, retarget the lowest remaining
   PR to `stage`. Carry corrections into published children with ordinary merges. No force
   push or rewriting published layers. If the stack is drained, start a new stack from the
   updated integration tip in this same checkout.
3. In an assigned feature checkout, verify a clean working state and identify the bottom
   feature branch before bringing in the updated `origin/stage`. Follow the feature's normal
   integration workflow. For a published stack, merge into the bottom feature branch first
   and propagate upward one parent at a time. Resolve any conflict and recheck the feature
   gates at each step. Never merge the tooling topic directly into feature work or push to
   `stage`. The retrieval helper performs no Git mutations.
4. After updating a checkout, rebuild the helper from that checkout or use its local
   `go run` entry point. Check the root and version before enabling optional features. Client
   settings, binaries, QMD databases, credentials and run logs do not arrive with a Git merge.
   If a worktree lacks the relevant phase, keep using the previous workflow.
5. Smoke-test one known Go declaration and one active contract as each becomes available.
   Confirm a different key from the other enrolled roots. Record the delivered revision and
   outcome. On failure disable the affected integration locally and leave other worktrees alone.

## Verification and handoff

Read [agent instructions](../../../AGENTS.md), [execution discipline](../../docs/agent-execution-discipline.md),
[PR slices](../../standards/pr-slices.md), the [matched standards](../../standards/index.yaml)
and the assigned phase. Follow the repository's spec-driven implementation workflow. Use one
ignored `.zazz/ephemeral/token-optomization-tools-run-log.md` with sections per branch.
Record base and head, client and tool versions, checks, failures, fixes, remaining checks and
any changed decision. Keep durable aggregate evidence with its phase. Each phase updates
its own contract and index state when appropriate.

For the planning layer run the following from the checkout root.

```sh
git diff --check token-optomization-tools...HEAD
go run ./tools/mdlint -all .zazz/specifications/token-optomization-tools
go test ./tools/docguard
go run ./tools/prsize -base token-optomization-tools -head HEAD
```

For implementation, pin the current parent SHA in `base` before changes. For example, if
the planning branch remains open, start phase 01 from its clean tip in this worktree.

```sh
git status --short --branch
gh stack view --json
base=$(git rev-parse token-tools-plan)
gh stack add token-tools-baseline
git rev-parse HEAD
```

Confirm the new HEAD equals the pinned parent before editing. Review
`git diff --name-status "$base"...HEAD` against the phase's scope, including files outside
the tool directory. Verify `git diff --exit-code "$base"...HEAD -- scan/ audit/ agent/ cmd/ internal/`
for product isolation. A change to another phase's owned behavior requires a scoped correction
and its regression tests. Run [contributor checks](../../../docs/contributing.md#verification)
and record [test evidence](../../standards/testing.md#9-evidence-expected-on-a-pr).
After 01 exists, the focused checks for Go changes are as follows.

```sh
go build ./tools/context/...
go vet ./tools/context/...
go test -race ./tools/context/...
go test ./tools/docguard
go run ./tools/mdlint -base "$base" -head HEAD
go run ./tools/prsize -base "$base" -head HEAD
```

Format only changed Go files. For each phase run its negative cases as well as successful ones.
Use synthetic fixtures in CI. Record unperformed live checks as pending, with the reason.
Do not claim savings or proceed to wider rollout with missing evidence. Stop on a wrong checkout,
leaked material, an incorrect required document or an invalid comparison. The owner reviews
each phase before merge. Completed phases remain usable if no later phase ships.

## Implementation prompt

Work only on the assigned phase in the existing tooling worktree. Confirm the branch and parent,
read its linked contract and relevant standards, reproduce the first failing case, implement the
smallest complete change, run the phase and shared checks, and record outcomes. Report the
parent diff, adoption decision and rollback path. Leave other worktrees and client settings
untouched unless the task explicitly includes their integration.

## Decision history

2026-12-21 · Initial plan for a long-lived tooling worktree with independent feature delivery.
The plan separates the baseline, individual tools and field trial so each effect can be measured.
