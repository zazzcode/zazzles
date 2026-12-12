# 12 Integrated cutover and removal

## Capability and scope

Requires 09, 11. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/ assets, manifests and version; agent and Audit documentation and regression suites`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Rehearse all preserved obligations at an exact revision, conduct independent review, then promote the replacement entry point. Delete legacy components only after replacement and rollback coverage. Read old run artifacts by immutable version.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `CutoverRehearsal` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Verify complete fixture traces, no unclassified deletion, no ungated writes, rollback and the previous installer contract. Keep cutover held on missing evidence.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
