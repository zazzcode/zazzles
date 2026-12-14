# Verify a selected entry during a repair

## Decision and scope

An agent can [rescan a caller](../../../../docs/scan/running-scans.md#rescan-one-caller-during-a-repair)
while refactoring its implementation. Registration selection narrows the
entries that a runner considers. It can leave other registrations unknown
even when the scanner observed every tracked file. Treat the scope of the
entry inventory and the integrity of the source tree as separate facts.

Apply the [input qualification rules](03-inputs-and-scope.md#qualification-limits)
and [Agent intake](06-agent-intake.md). Change only passive target qualification,
the paired Scan and Agent readers, independent input verification, the
comparison of recorded runner sets, related tests and guides. Preserve the existing wire fields, scope exclusions, caller
identities, detector behavior, evaluator policy, caller matching, full
verification requirements and signed controller. Do not introduce another
discovery pass, a second set of target reads or a cache of previous decisions.

## Acceptance criteria

1. Exercise HTTP, GraphQL, gRPC and browser selection using synthetic
   fixtures. Combine registration and current entry identity, including
   an HTTP path with multiple registrations. Verify the selected evidence
   against the corresponding full result, including edits to imported
   implementations. Reject an empty intersection or stale ID before
   publishing any result.
2. A registration-file selection can report a clean tree only with complete
   Git and input proof. Keep `entry_inventory_unrecorded` and every recorded
   exclusion. Neither a clean Git status nor an exclusion supplies proof
   of bytes. Missing observations, absent tracked bytes, changed inputs,
   dirty files, redaction and unobserved directories remain unqualified.
3. Both readers require a consistent selected file and scope for the
   inventory limit on a clean tree. Accept a registration cut only with
   independent proof of the corresponding file read. Keep the original
   pins, directory membership, file modes and Git blob checks. Reject
   contradictory evidence. Existing historical unknown records stay
   unknown.
4. Exercise independent intake, comparison and batch verification on a
   changed, fully observed fixture. Preserve an excluded caller and a
   first-seen addition. Recheck the original objective on the integrated
   tree. A narrowed run cannot establish full completion. An unread
   file in a separate language runner must still prevent binding.
5. A full run can include the default JavaScript runner on a Python-only
   or PHP-only tree. A registration selection can omit that idle runner.
   Require proof from both inventories that it had no relevant inputs or
   entries before treating the two sets as equivalent. In both directions,
   keep actual runner changes and uncertain inventory on hold. Preserve the
   scoped coverage limitation and all checks on evaluator changes. A repair
   accepted in the intervening batch can regress under its original ticket.
   The same case without acceptance must stay open.

## Verification

Use synthetic Git histories with an offline decision stub, local behavior
assertions and synthetic dependency records. Run focused red and green
tests, the affected packages uncached and with the race detector, the
repository selector, build, vet, formatting, Markdown checks and both
independent reviews. Check a clean parent-relative diff outside the files
above and verify the documentation example offline.

## Implementation and review change log

The owner asked whether repeated route and resolver checks could verify
a local repair. The Python control isolated a refusal with every Git blob
observed. A mixed-language control also had an unread file. The acceptance
criteria distinguish these cases so a scope optimization cannot conceal a
missing source observation.

The first combined replay credited a local repair but lost its recurrence
when full analysis reinstated the empty JavaScript runner. Apply the
[comparison contract](07-revision-comparison.md#comparison-contract) to
effective runner coverage and verify both directions independently.

Review identified a false runner change for a directory with a source
suffix. Use the file observations when determining which runners have work.
Retain directory membership checks. Exercise a directory named `assets.js`
with Python or PHP children alongside an actual JavaScript file control.
