# 00 Compatibility baseline

## Capability and scope

Requires existing stage snapshot. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/, audit/, docs/agent/, docs/audit/ and migration inventory`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Freeze a path inventory from the local stage snapshot. Bind each family to existing tests and a retirement condition. Reproduce the stage contracts using synthetic tests before changing product code.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `InventoryEveryManagedPath` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Compare the tracked agent paths with the classified inventory. Existing installer, native CLI, plan and Audit suites retain their outcomes. An unclassified path holds retirement.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
