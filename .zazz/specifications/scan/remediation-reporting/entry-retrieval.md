# Retrieve a saved entry after a source edit

## Scope

A registration file edit can change the entry ID while the method and path
stay the same. Add one read-only Agent operation, `remediate scan-locate`,
for navigating between two independently bound, full saved inventories.
Use the [intake](06-agent-intake.md) and [comparison](07-revision-comparison.md)
readers. Keep the original intake, carry records, claims, caller history and
[verification](08-rescan-verification.md) authoritative. Do not change the
scanner, comparison outcomes, verifier, signed controller or existing receipts.

## Acceptance criteria

1. Validate two complete bind requests under the existing budgets, safe file
   reads, namespace and ancestry checks. Require distinct runs and one objective.
   Reject selection, relationship or carry fields that would be silently ignored.
   Invalid requests produce no receipt. Unbound inputs produce diagnostics only.
2. Require both registration inventories to be unfiltered and comparable.
   Hold partial selection, inventory limits, source omissions and changes of
   producer, runners or discovery policy. A scoped capture can still be used by
   the existing comparison and verification operations.
3. Index exact HTTP framework, method, path and registration file. Distinguish
   PHP file entries without a verb. Resolve only keys unique on both sides.
   Hold missing, unsupported and ambiguous entries explicitly, even when the
   old ID persists. Never match by a display label, guess a move or infer removal.
4. Return a deterministic row per original entry with all original work IDs,
   including folded members. Keep entries without work. Expose opaque IDs only.
   A destination identifies evidence to read. It cannot approve any claim or
   emit a relationship, disposition or closure. Preserve existing history after
   five callers narrow to two and after an accepted repair recurs.
5. Document the request, receipt, holds and fallback in the Agent guide, schema
   and installed source card. Verify saved controls, malformed requests, limits,
   ambiguous collisions, missing evidence and full versus scoped CLI requests.
   Run focused tests uncached and under race, then Agent tests, vet, build and
   documentation checks. Use offline inputs only.

## Implementation and review change log

The owner selected post-edit navigation as the first correction. Keep it
independent of detector tuning, judgment and repair acceptance.
