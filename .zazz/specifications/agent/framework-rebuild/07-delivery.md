# 07 Review and draft delivery

## Capability and scope

Requires 06. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/internal/workflow delivery and agent/assets/workflow-preview/skills delivery guidance`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Capture a reviewed head, destination, base, files and body digest. Bind independent review and external authority separately. Use read-before-create and exact readback via an injected host interface. Unknown or conflicting remote state stops that action.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `DeliveryReconciliation` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Fake-host interruption after intent, ref, draft and readback produces at most one exact ref and draft. Drift, wrong identity and missing grants prevent writes.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
