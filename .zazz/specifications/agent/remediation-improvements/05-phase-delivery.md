# 05 — Phase verification, review and delivery

## Capability

The installed remediation workflow plans, rehearses, verifies, reviews and publishes
each exact delivery head in a consistent order. A transient local dependency regression
can motivate grouping, while every published item or combined head has independent evidence
and an explicit publication grant. The [solve loop](01b-solve-loop.md) owns disposable iterations, bisection and ledger numbering. D1, D6, D7 and D10 apply here only to residual phases and delivery boundaries. D2–D5 and D8 use measured results. D9, D11–D13, G2, G5 and G6 retain their delivery requirements.

## Required reading

- [Existing phase writing rules](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/phase-writing.md#failure-routing-of-the-pull-request-sequence),
  [plan review](../09-plan-review-gate.md#rules-the-skills-must-carry) and
  [Framework 12 comparison](../12-compare-phase-verification.md#rules-the-skills-must-carry).
- [Run authority](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/run-authority.md#publication),
  [PR topology](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/pr-topology.md),
  and [owner review standard](../../../standards/pr-process.md).
- [Stack review procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md).

## Invariants

- An unresolved or inconclusive Audit gate on a head prevents promotion of that head.
- Human publication authority names destination, branch scope and permitted action before sending bytes.
- Exact Git identities bind review, verification, publication and closeout.
- Specs preserve honest dispositions for every set member, failed check and intentionally retired test.

## Scope and review shape

One draft PR from `remediation-05-phase-delivery` to `remediation-04-composer-ecosystem` in the existing
`remediation-agent-sca-mvp` worktree. This contract ships with its implementation. Scope is
restricted to this specification and the paths below.

| Paths | Change |
| --- | --- |
| Installed remediation skill `process/{03-plan,04-specify,05-implement,06-verify,07-pull-request,08-review,09-closeout}.md` and `guides/{phase-writing,run-authority,pr-topology,target-line}.md` | Resolve rollout ordering, gate, authority and comparison behavior. |
| The same skill's `templates/{plan,plan-phase,closeout-report}.md` and `scripts/plan-lint.sh` | Update the plan grammar, evidence and body checks. |
| `agent/{plan_contract,phase_comparison,batch_plan,batch_verification}_test.go`, `agent/testdata/`, and `docs/agent/running-a-remediation.md` | Drive synthetic installed workflow tests and summarize operator behavior. |

Runtime recovery, CI state detection and new package-manager behavior are separate layers. The
commands and records in installed assets must agree before any wording delegates to another skill.

## Decisions and behavioral contract

1. For residue requiring a phase document, rehearse its recorded commands in disposable checkouts with independently callable
   steps. Persist exact inputs as files or explicit arguments so each command works in a fresh
   shell. Link shared repetitive instructions. Keep decisions, expected observations, fallback
   routing and exact required receipts in each phase. Record a phase ID and per-step retry number
   separately. For a comparison of target lines, use a named common preimage and explicit
   objective/tool/policy identity. If they differ, show separate results.
2. Consume retained loop evidence for transient regressions and batch boundaries. For residual compound trials, keep transient states disposable. The planner may group dependent
   phases into one atomic publishable item only after the combined result passes from its true
   base and covers required behavior. Preserve intermediate holds in the trial evidence.
   If the compound head remains inconclusive or introduces an advisory, hold it. Never let an
   intermediate failed phase head enter the published branch chain or become a base for publication.
3. Execute locally, record the exact committed HEAD, run item verification and body lint, then
   complete independent review at that head. Push and open the draft after review and within the
   recorded grant. A changed head needs new evidence and review. Resolve PR references from the
   resulting draft mapping and repeat body lint for body-only changes. Keep code review evidence
   tied to the head and retain body changes and review acknowledgement separately.
4. Allow a combined delivery head only when named in owner authority or a verifiable owner
   decision relayed by the orchestrator. Record decision ID, precise destination and branch,
   permitted push/draft actions and included items. Without a destination grant, keep the
   combined head local. Obtain an independent fresh whole-project clearance audit of the exact
   fetched remote SHA and a base control after publication. Earlier audit evidence can accompany
   that review but cannot replace an independent post-publication recheck. If a separate
   integration draft is authorized, it records its own base/head and reconciliation.
5. Run PR body structural lint at plan review and before publication. Represent set rows cleared
   across multiple parent rows with explicit member-to-row references and full coverage validation.
   Verify an inverted retirement probe reaches the changed code surface so setup lookup failures
   cannot count. For a declaration-only engine floor update, target the supported runtime already
   in use. Treat migration to a new runtime line as its own approved phase. Repair a retired
   hosted action as a separate check-environment change with authority and its own evidence.

## Agent implementation rules

Verify the assigned branch against its immediate base. Reuse the established entry points and
match the repository standards for touched paths. The lead owns branch changes, integration,
publication and evidence. Contributors edit disjoint paths if delegated. An independent verifier
reviews the exact implementation diff without editing it. Keep target evidence and run records
local. Surface missing evidence and halt when a required invariant cannot hold.

## Acceptance criteria and test strategy

| Acceptance | Evidence |
| --- | --- |
| A5.1 | Synthetic three-commit resolver sequence has a transient advisory in the middle. Intermediate publication is denied, a grouped complete head can pass, and an inconclusive final head remains held. |
| A5.2 | Drive the installed residual phase rehearsal from fresh shells. The first unsupported attempt leaves a named stop and the corrected plan reaches the local verification checkpoint. |
| A5.3 | Table-driven plan lint covers valid multiple-parent set dispositions, missing member evidence, invalid PR body sections and unresolved body placeholders at the wrong stage. |
| A5.4 | A scripted publication fixture proves review precedes push, combined authority is separately verified, a changed SHA restarts review, and closeout verifies the actual remote head. Cover no-grant and body-only update paths. |
| A5.5 | Documented evaluation cases cover retired probes, engines-only versus runtime migration, retired hosted harness and common-base route comparison. |

Run `go test ./agent/...`, the shipped compare-batches tests and scoped asset/documentation lint.

## TDD entry point and execution sequence

Start with the smallest failing plan-lint fixture and a check ordering trace. Adjust template,
process and guide entry points together. Next route the compound local trial and combined head
through separate permission and verification decisions. Use one shell lint entry point for the
PR body checks and share it between review stages. Verify the installed synthetic workflow, including
fresh-shell replay, before reviewing wording against the operator guide.

## Definition of done

- [ ] Acceptance evidence covers positive and negative outcomes using the specified fixtures.
- [ ] Existing behavior passes the scoped checks for the touched packages or installed assets.
- [ ] A fresh verifier checked the exact head and the lead opened one draft against the assigned base.
- [ ] The parent-relative diff contains only this layer and excludes private evidence.

## Open questions

None required to start this slice. Record implementation discoveries that change the contract and
return them to the lead before implementing the affected behavior.

## Run log protocol

Append commands, results, deviations and reviewer findings to
`.zazz/ephemeral/remediation-improvements-05-run-log.md`. Read its latest entry when resuming.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `remediation-05-phase-delivery`.
> Load the required reading, follow this contract and use the acceptance sequence. Keep a local run
> log and return changed paths, exact test results, and unresolved risks to the lead. Preserve the
> previous layer and existing user edits. Keep sample-specific policy and private evidence out of the diff.
>
> Verifier prompt. In fresh context, read this specification, pin the parent and exact head,
> reproduce the named checks from the synthetic fixtures and report evidence for every acceptance
> criterion. Report unverifiable or failing cases with paths. Make no source edits.

## Implementation and review change log

No contract changes recorded.
