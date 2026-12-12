# 02 Run storage and control

## Capability and scope

Requires 01. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/internal/workflow storage and CLI and agent/cmd/native-candidate`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Define an immutable pinned genesis and signed, chained events. Atomically publish a single event per sequence with exclusive creation. Conflicts require reread. Keep exact duplicates idempotent. Expose status, sign and record through an additive native-candidate workflow group.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `StoreReplay, WorkflowCLI` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

An interrupted unpublished record never becomes state. Corruption and stale revisions fail. Concurrent contenders cannot both advance. Fresh processes read the same decisions without repeating assignments.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
