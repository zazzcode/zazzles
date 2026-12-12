# 04 Strategy index and native trials

## Capability and scope

Requires 03. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/assets/workflow-preview/skills, agent/internal/workflow and agent/internal/nativecandidate adapters`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Index strategies by observed trigger. The Lead chooses between eligible routes. Connect existing bounded native proposals to their exact request and retained output. Preserve rejected alternatives and require new inputs after a failed route.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `StrategyIndex, CommonBaseTrials` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Separate target remainder from collateral clears. Reject new descendants and conflicting trials. Unavailable recipes emit a capability hold. The #118 optimization remains optional and benchmark gated.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
