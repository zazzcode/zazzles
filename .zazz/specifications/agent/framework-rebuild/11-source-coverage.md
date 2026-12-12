# 11 Source and ecosystem qualification

## Capability and scope

Requires 03, 10. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `Agent adapters and Agent ecosystem tests backed by public Audit outputs`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Qualify pnpm, Composer and Python evidence separately across resolved scopes, advisory source, origins and embedded artifacts. Unindexed Git and unknown artifacts remain explicit. Require matching runtime, platform, proof and provenance for promotion.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `SourceQualification` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

A clean projection cannot clear a failed direct input. Composer compounds and unqualified negatives distinguish supported proof from uncertainty. Unknown packaged versions remain visible.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
