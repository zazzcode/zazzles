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

## Draft preflight preview

A draft packet names a destination, branch, base ref and revision, candidate head,
body SHA-256, exact paths and finding IDs. It can be reviewed only after a combined
run proof or after the named findings have been verified on that exact head.
Keep implementation eligibility separate from delivery. Require an independent
review of the packet and a separate operator decision bound to the same digest.

The first delivery command reads a saved host observation and returns an explicit
hold, create-branch, create-draft or verified-readback decision. Host lookup errors
and incomplete observations hold every write. Existing refs and drafts must match
the packet exactly. Use this preview with a fake host before introducing a live
provider or automatic outbound action.
