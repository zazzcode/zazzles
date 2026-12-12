# 06 Execution and verification

## Capability and scope

Requires 04, 05. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/internal/workflow, agent/internal/nativecandidate and public Audit comparison adapters`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Apply the approved item only through existing native apply or a supervised isolated writer. Record intent before dispatch. Inspect the exact candidate after ambiguous outcomes. Verify matching tests, target outcomes, both scopes, coverage and regressions. Require a combined exact final verification for run completion.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

## Acceptance and implementation order

1. Add the failing `ExactVerification, ExecutionRecovery` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

A different candidate, wrong target, unreviewed body, unknown comparison or changed scope holds completion. A known applied head resumes without a duplicate effect.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.

## Native apply bridge

A run can opt into an operator-pinned physical target root. An exact native item
must match the open intent, recorded plan and spec digests, pinned Git parent, and
the finding's allowed paths. The native helper independently validates the reviewed
item digest, qualified execution receipt, tree and protected replacement bytes.

Accept one signed dispatch event for the open intent before invoking the native
helper. The signed event is the durable claim. A concurrent or repeated request
with the same claim is read-only and requires reconciliation. The bridge never
interprets a failed or missing response as proof that the target stayed unchanged.
An independent verifier observes the resulting candidate or confirms the original
tree after execution has stopped. A review or technical hold prevents dispatch.

Start the bridge test with an accepted intent whose item names a path outside the
finding. Assert no invocation. Also cover stale journals, changed item digests,
an unrelated target and an already recorded dispatch claim.
