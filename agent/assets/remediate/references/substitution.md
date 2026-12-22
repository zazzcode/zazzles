# Replace or remove a library

Use this path when functionality moves to a different provider or disappears.
For a release of the same package, use the [upgrade strategy](strategy.md).
Audit's `remove-unused` row, for a dependency nothing references, applies
without this path: see [Apply a plan row](dependencies.md#apply-a-plan-row).
Keep the [dependency loop](dependencies.md) active for runtime prerequisites,
permissions, original associations and final verification.

## Compare options on the same base

Check the actual blocker and Audit publication facts. A year without publication
warrants considering replacement. Unknown history stays unknown. The installed
version's age alone says nothing about maintenance.

Trace each direct and transitive copy to its owner, import sites, generated
artifacts and runtime consumers. For a transitive copy, first check whether
upgrading its parent removes the need to migrate. Compare removal of unused
functionality, a maintained library, a platform API and owned code. Record
compatibility, maintenance responsibility, new dependencies and rollback.
For a dependency plan use the applicable route from the
[signed inputs](records.md) and pin the independently reviewed
[migration design](migration.md) before changing callers.

## Move and verify callers

Map each old API to its replacement or reviewed retirement. Include defaults,
errors, side effects, resource cleanup and public behavior. Run the
[behavior checks](behavior.md) before moving the first group. Keep a working
baseline for each group. Exercise each replacement through its real callers.

Remove obsolete imports, configuration and lock entries when the last consumer
moves. Verify clean installs and the resolved graph in both scopes. Account for
every original copy, remaining transitive paths and newly introduced findings.
A missing package name alone cannot prove that the replacement works. Return
to the dependency loop for comparison against the original and immediate parent.
Keep any separate Code Scan obligations open for their own verification.
