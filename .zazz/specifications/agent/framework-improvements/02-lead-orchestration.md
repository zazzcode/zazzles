# Lead orchestration and action verification

Draft implementation contract for the first deliverable. The proposed interface is internal.
This document grants no permission to change an application, publish a branch or bypass review.

## Capability

Given a pinned policy, the complete finding inventory and recorded evidence, a Go verifier
returns the actions the Lead can take, actions it must withhold and the proof needed next.
The Lead owns prioritization, assignments, review recovery and reconciliation. The existing
remediation agent supplies application judgment. This first deliverable makes the decisions
testable offline before any unattended write is connected.

## Required reading

- [Shared contract and change rule](../contract.md#11-change-rule). Reconcile the
  original MVP checkpoint assumptions with the installed policy before changing behavior.
- [NodeGoat failure](01-lessons.md#the-nodegoat-failure) and [refactor trigger](03-refactor-workflow.md#when-to-start).
- [Plan review rules](../09-plan-review-gate.md#rules-the-skills-must-carry),
  [current checkpoints](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/checkpoints.md#plan-review-rounds)
  and [agent roles](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/roles.md#agent-roles-and-handoffs).
- [Candidate retry evidence](https://github.com/zazzcode/zazzles/blob/d97bcb930d7e25e0e09e6abcad1aef9dd72d87ba/.zazz/specifications/agent/13-resolved-candidate-retry.md#runtime-and-evidence-contract)
  and [the solve loop](https://github.com/zazzcode/zazzles/blob/d97bcb930d7e25e0e09e6abcad1aef9dd72d87ba/.zazz/specifications/agent/remediation-improvements/01b-solve-loop.md#capability).
- [Standards index](../../../standards/index.yaml) and
  [verification discipline](../../../docs/agent-execution-discipline.md#verification-discipline).

## Invariants

- Every original finding MUST have a stable identity and exactly one current disposition.
  Each current affected copy or record MUST have a controller or an explicit unresolved
  ownership entry. Preserve advisory associations and membership across changes.
- Refactoring, missing evidence, deferred work and exhausted retries MUST leave the finding open.
  A demonstrated blocker can finish an investigation while the vulnerability remains.
- A decision MUST be bound to its scope, inputs and authority. A result for a different
  parent, target, policy, plan, candidate or reviewed body cannot grant the requested action.
- The Lead MUST reconcile worker evidence before advancing. Authors cannot review their own
  work. Only a designated implementer mutates an assigned checkout, one writer at a time.
- The verifier MUST fail closed on an unknown decision, missing proof or contradictory event.
  Preserve usable independent evidence and explain the smallest corrective step.

## Scope and review shape

Propose one independently reviewable framework PR targeting `stage`. The first slice has
no network access, process execution, resolver, host writes or new decision model. It consumes
typed synthetic records. A later adapter must verify the actual receipts before dispatch.

| Allowed path | Proposed change |
|---|---|
| `agent/internal/orchestration/types.go` | New identifiers, evidence references, decision and state types |
| `agent/internal/orchestration/replay.go` | New deterministic event reduction and invalidation |
| `agent/internal/orchestration/decide.go` | New eligibility, recovery, blocker and reconciliation functions |
| `agent/internal/orchestration/*_test.go` and `testdata/` beneath that package | New positive, negative and restart fixtures |
| `agent/assets/skills/zazzles-dependency-remediation/guides/roles.md` and `guides/checkpoints.md` in that skill | Clarify Lead duties and current rule precedence. Do not advertise an unavailable command. |
| `agent/assets_test.go` | Verify installed guidance and fixture references if these assets change. |

Existing Audit matching, native-candidate qualification, plan-review limits and publication
policy stay unchanged. Scope extensions require a recorded contract change. The later work in
[delivery order](06-regression-plan.md#delivery-order) has separate review boundaries.

## Decisions

1. **Separate facts from permission.** A successful trial can inform a replacement proposal
   even when publishing it would be unsafe. A draft grant does not approve a plan.
2. **Keep a global objective and scoped work orders.** The Lead declares boundaries,
   shared inputs and dependencies before dispatch. The verifier propagates invalidation
   through those dependencies. Shared lockfiles require serialized application and a
   new preview against the accepted parent.
3. **Use the current agent for prioritization.** Go filters impermissible actions,
   computes reproducible facts and suggests an order. The Lead records its choice and
   rationale. A model cannot turn an absent receipt into proof.
4. **Replay recorded events.** A crash between trial and review must not lose a hold,
   reset a round counter or duplicate an assignment.

## Lead operating loop

1. **Intake.** Pin effective skill and tool versions, scope, requested outcomes, publication
   authority and exclusions. Identify drift between installed and supplied rules. Enumerate
   expected projects, members, original targets and current controllers. Mark missing coverage.
2. **Build the queue.** For each finding record the controlling parent, feasible routes,
   evidence gaps, required behavior, dependencies, assigned role, next proof and retry condition.
   Group work only when it shares a resolution or behavior contract. Detect cycles explicitly.
3. **Choose the next action.** First eliminate unauthorized or dependent actions. Prioritize
   prerequisites that unblock urgent work, then known exploitation and production exposure,
   severity, verified reach, expected clearance and change risk. Prefer a small reversible
   trial when risks tie. Use stable IDs as the final tie-breaker. Record any override.
   Reconsider deferred development and shared-controller work after every outcome.
4. **Dispatch.** Give each worker a bounded objective, permitted files, exact starting
   revision, proof requirements, stop conditions and output location. Record role, model,
   timestamp and handoff. Independent read-only investigations can overlap. A change to
   shared inputs invalidates dependent previews before application.
5. **Inspect.** Check the intended target, collateral findings, scope changes and behavior.
   Classify the failure using the table below. When a supported route needs code changes,
   create the [migration work](03-refactor-workflow.md) in the same decision cycle.
6. **Replan.** Recompute eligibility after each result. If one item is waiting for review,
   permission or evidence, continue eligible independent work. Detect repeated attempts by
   parent, objective, strategy, tool and evidence fingerprint. Retry only with changed
   evidence or within a recorded transient retry budget.
7. **Reconcile.** Verify the combined candidate and exact packaged head. Report verified
   fixes, live observations, technical blocks and unfinished work separately. An independent
   closeout reviewer checks the original inventory against the final graph and receipts.

### Recovery after a failed review

| Failure class | Lead action | Evidence to preserve or repeat |
|---|---|---|
| Documentation discrepancy | Correct the inaccurate statement or regenerate it from evidence. Resubmit under the current review rules. | Retain an unchanged valid trial. Rebind the corrected document. |
| Broken command or missing assertion | Repair the shared check or work order. Test both passing and failing inputs. | Repeat every action whose proof depended on that command. Protect publication until verified. |
| Dry-run regression | Reject the affected candidate, identify the failed target and choose an eligible alternative under policy. | Retain the negative trial. Repeat resolution, relevant behavior and comparison on changed inputs. |
| Incomplete evidence or unavailable access | Record the exact failure, capability needed, attempted fallback and what remains unknown. | A weaker diagnostic can guide planning. It cannot satisfy a stronger gate. |
| Application change required | Open design, behavior assessment and refactor work. | Prove the old and new behavior with the same reviewed assertions. |
| Review limit or authority boundary | Stop that review path, report outstanding issues, owner and the specific decision needed. | Preserve review history, proofs and dependent holds. Continue only independently eligible work. |

Review finding severity and cause are separate fields. A reviewer can correctly classify a
missing push guard as a material text correction. The Lead MUST NOT downgrade its effect merely
because the fix edits prose. Use the effective plan rules exactly. At the observed revision,
a material dry-run issue in round two prevents a third round. Only text-only material issues
allow a second revision. Round three `revise` stops the path. A new reviewer must check the
entire eligible revised plan. Corrected text alone never grants readiness.

### Proposed data boundary

The following signatures describe the responsibilities to implement. They are not existing APIs.

```go
func Replay(input Intake, events []Event) (State, error)
func Decide(state State, request ActionRequest) Decision
func Eligible(state State) []ActionRequest
func Reconcile(state State) (Inventory, error)
```

- Intake binds the immutable original graph, policy digest, expected scopes, access grants,
  test limits, tool identities and permitted review modes.
- Each event carries a stable ID, sequence, time, producer and role, input digest, scope,
  target IDs, evidence digests, outcome and precise reason. A repeat of the same event is
  idempotent. Reject conflicting reuse of an ID or a missing predecessor.
- Every decision returns the requested action, disposition, deciding rule, evidence used,
  unmet prerequisites, owner and concrete next action. Re-evaluate when the parent changes.
- Keep plan approval, implementation authority, behavior, graph verification, draft review,
  publication and promotion separate. For every action validate all required predecessors.
  A scope split inherits overlapping holds and review history. An unrelated scope needs
  its own admissible approved plan under effective policy.
- A blocker record names the attempted route, exact failure, affected paths, rejected
  alternatives and why, minimal missing condition, next verification command or test,
  responsible role and retry trigger. An untried alternative stays pending.
- A run is complete only when its original objective and every required gate pass.
  If no work can advance, emit a partial outcome with explicit reasons and a restart point.
  Never report that a technical blocker has been fixed.

### Example of one scheduling decision

The queue holds a high-priority production rendering dependency, an independent session
patch and a development tool that shares the session patch's lockfile. The rendering
migration requires human review under the selected policy. The Lead MUST send the
review packet and retain its open finding. It MUST then assign the independently approved
session patch and may commission a read-only investigation of the development tool.
After the patch changes the shared lock, the Lead MUST refresh both dependent previews
and invalidate any approval whose bound inputs changed. Waiting for a review must never
freeze unrelated work or permit an implementer to apply a stale candidate.

## Agent implementation rules

Verify the assigned worktree, branch, base and existing edits. Follow the repository's
spec-driven process and current standards. Start at the root. The Lead coordinates one
writer and an independent verifier. Do not touch sample apps, use live advisory services,
publish drafts or change approval policy in this implementation. Stop the affected slice
if existing policy and the proposed event contract disagree. Record the conflict.

## Acceptance criteria and test strategy

Use deterministic table-driven Go tests with synthetic identities and no external services.
Run `go test ./agent/internal/orchestration` and `go test ./agent/...` from the repository root.

| ID | Proposed verifying test | Required result |
|---|---|---|
| A1 | `TestRefactorCreatesPrerequisites` | A change-required result leaves the original finding open and schedules design, coverage assessment and any needed test work exactly once. |
| A2 | `TestReviewRecovery` | Text correction preserves unaffected evidence. Changed checks invalidate their dependents. Round-two material dry-run and round-three revise both stop. |
| A3 | `TestApprovalBinding` | Missing, stale, self-reviewed, renamed or scope-mismatched approvals cannot authorize execution or publication. |
| A4 | `TestIndependentProgress` | A shared-parent hold blocks dependents. An authorized unrelated item advances. Rebase invalidates stale trials. |
| A5 | `TestHumanRefactorReview` | A policy-required review pauses only dependent writes. A signed-off digest resumes once. A changed spec requires review again. |
| A6 | `TestReplayAndReconcile` | Duplicate events do not duplicate work. Conflicting events fail. Missing, duplicate or unexplained affected units prevent completion. |
| A7 | `TestTargetedClearance` | Three unrelated clears do not satisfy an unchanged parser target. A known new affected descendant prevents a passing replacement. |
| A8 | `TestQueueOrdering` | With identical inputs, urgent prerequisites precede lower-impact changes. Stable tie-breaking and a recorded override replay identically. |

## TDD entry point and execution sequence

Begin with A1 failing on an attempted close after a refactor diagnosis. Add the typed
contract and event replay, then decision rules and scope invalidation. Implement the queue
and reconciliation. Exercise the negative examples before adding positive paths. Align the
two skill guides with the tested rules. Verify all agent tests and the repository Markdown
checks. Independent review should compare event traces against expected outcomes, including
the absence of side effects on denied actions.

## Definition of done

- [ ] A1 through A8 pass offline and the agent suite stays green.
- [ ] Every denied transition has a reason, an owner and a useful next action.
- [ ] No hold disappears through renaming, restart or a new worker.
- [ ] The verifier matches the effective approval policy and independent review confirms it.
- [ ] The implementation reports what remains unwired before enabling unattended execution.

## Open questions

The default human review policy for high-impact refactors remains a product decision.
The first slice tests both modes using explicit inputs and preserves existing defaults.
The [review options](03-refactor-workflow.md#human-review-option) require a decision before
changing installed behavior. No change to the current review cap is proposed here.

## Run log protocol

Keep an append-only local log under the worktree's ignored `.zazz/ephemeral/` using
the repository execution discipline. Record standards checked, decisions, test results,
review findings, deviations, recoveries and evidence locations. Resume from the pinned
specification, log and Git history. Never commit application captures or credentials.

## Agent implementation prompt

> Implement the offline Lead orchestration verifier in this specification. Verify the
> assigned checkout and effective rules first. Start with the failing refactor-transition
> test. Preserve the existing review limits and approval defaults. Use synthetic fixtures,
> record the decisions and have a separate verifier review the results. Report unconnected
> enforcement points. Leave publication and application mutation disabled.

## Implementation and review change log

Initial proposal following the five-application review. No implementation recorded.
