# 10 Lossless comparison and reporting

## Capability and scope

Requires 00. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `Agent comparison receipt intake and reporting`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Consume the existing public Audit v1 summary and detail stream once per successful comparison. Verify exact target keys,
row references, count, whole-project outcomes and detail digest. Preserve lower-confidence
observations and higher-confidence holds separately. On a confirmed v1 summary overflow only, partition canonical
bounded targets while preserving every project, member, scope, and both pinned sides.
Expose a local objective identity command so the operator can pin the full request even
when Audit cannot print its summary. Require the exact original identity and key set.
Verify every child as strictly as a single result. Reconcile whole advisory transitions
and publish one distinct Agent receipt with ordered child proofs only after complete
disjoint coverage. No partial success or changes to higher promotion gates. This redesign leaves Audit code, formats and documentation unchanged.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

Prefer intact projects, workspaces, connected declaration groups, shared candidates and
installed units in that order. Pack intact groups deterministically by estimated bytes.
Descend to a finer level only after Audit rejects the enclosing group for summary size.
Retain canonical ordering within requests and compare the sorted union to the parent.
Test permuted input, multi-parent paths, identical names across manifests, candidate
subsets, absent or corrupted evidence, oversized families and unchanged ordinary results.
Replay the full saved objective and check actual placement of both workspace families.

## Acceptance and implementation order

1. Add the failing `LosslessTargetDetails` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Maximum-sized valid v1 output is accepted only when it contains the complete intended objective.
A singleton overflow, unrelated limit, changed side or changed whole outcome stays held. Missing, foreign, duplicate or altered detail fails
validation, as does a partial result after an error.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

Exercise the 109-target case, altered parent identity, nested splits, second-child failure,
and ordinary unsplit output. Verify deterministic replay and no changes to Audit or Code Scan.

## Change log

- 2026-12-12. Owner requested reusable relationship discovery and grouping in Go.

- 2026-12-12. Owner requested recovery from the public summary cap in Agent.

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
