# 09 Opt-in install and rollback

## Capability and scope

Requires 08. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/install and agent/install tests`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Keep v1 manifest semantics, scope rules and POSIX installer. Stage opt-in assets as one owned set. Reuse detection on precise mappings. Make upgrade and rollback preserve modified managed files and prior run records.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `InstallRebuildRoundTrip` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Disposable shell runs cover dry-run, unattended repeats, collision, ordinary v1 install and recovery to v1 with local modifications retained.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
