# 10 Lossless comparison and reporting

## Capability and scope

Requires 00.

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

Prefer intact projects, workspaces, connected declaration groups, shared candidates and
installed units in that order. Pack intact groups deterministically by estimated bytes.
Descend to a finer level only after Audit rejects the enclosing group for summary size.
Retain canonical ordering within requests and compare the sorted union to the parent.
Test permuted input, multi-parent paths, identical names across manifests, candidate
subsets, absent or corrupted evidence, oversized families and unchanged ordinary results.
Replay the full saved objective and check actual placement of both workspace families.

## Acceptance

Maximum-sized valid v1 output is accepted only when it contains the complete intended objective.
A singleton overflow, unrelated limit, changed side or changed whole outcome stays held. Missing, foreign, duplicate or altered detail fails
validation, as does a partial result after an error.

Exercise the 109-target case, altered parent identity, nested splits, second-child failure,
and ordinary unsplit output. Verify deterministic replay and no changes to Audit or Code Scan.
