# 01 Lead state and policy

## Capability and scope

Requires 00. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/internal/workflow state, transition, evidence and regression tests`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Use one run input with immutable finding IDs, project inventory, grants and trusted roles. Declare dependencies and protected relative paths. Derive one work lineage per original finding. Replay typed events and compute eligibility without shell or network.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `RefactorWorkflow, ReviewRecovery, IndependentProgress, ExactVerification` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

A replacement opens design, coverage and migration. Missing baseline assertions open tests. Both approval modes, content changes, review caps, overlap, blocked and verified outcomes replay with exact evidence.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
