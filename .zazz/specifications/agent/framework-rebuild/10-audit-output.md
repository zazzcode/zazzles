# 10 Lossless comparison and reporting

## Capability and scope

Requires 00. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `Agent comparison receipt intake and reporting`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Consume the existing public Audit v1 summary and detail stream once. Verify exact target keys,
row references, count, whole-project outcomes and detail digest. Preserve lower-confidence
observations and higher-confidence holds separately. Keep the upstream 16 KiB summary
limit visible as a capability hold. A future Audit release can supply negotiated lossless
details. This redesign leaves Audit code, formats and documentation unchanged.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `LosslessTargetDetails` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Maximum-sized valid v1 output is accepted only when it contains the complete intended objective.
An upstream oversized response stays held. Missing, foreign, duplicate or altered detail fails
validation, as does a partial result after an error.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
