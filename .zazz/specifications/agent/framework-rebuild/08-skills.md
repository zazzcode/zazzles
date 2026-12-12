# 08 Focused Lead skills

## Capability and scope

Requires 07 for delivery activation, 01–06 for matching guidance. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/assets/workflow-preview/skills and behavioral asset tests`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Provide a compact Lead entry and focused strategy cards. Describe authority, data provenance, test proof and closeout once. Route to existing companion review, spec and install responsibilities as applicable.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

Install a focused automation entry, dependency loop and separate Code Scan handoff.
Route mixed runs through an exact combined revision and preserve unresolved work.
Show contributor and operator examples, required pins, retry and completion semantics.
No dependency receipt can substitute for Code Scan evidence.

## Acceptance and implementation order

1. Add the failing `StrategyIndex, CandidateAssets` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Every listed trigger has a small reachable card and a proof obligation. A fresh fixture run follows the router while a held or missing helper stops the affected action.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Include both unattended scenarios and the contributor documentation gate.

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
