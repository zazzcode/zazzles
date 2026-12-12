# 05 Refactor and behavior proof

## Capability and scope

Requires 03. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/internal/workflow and agent/assets/workflow-preview/skills refactor cards`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Require reviewed design, coverage inventory, tests for genuine gaps, and a separate reviewed migration specification. Reuse existing checks with exact identities. Require normal and error assertions and a negative control for authored checks. Bind any human grant to the exact spec and finding.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `RefactorWorkflow, BehaviorEvidence` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

An empty suite or failed setup provides no proof. A changed spec invalidates approval. Independent work remains eligible when a consequential API change awaits the operator.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
