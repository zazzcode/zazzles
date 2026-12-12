# Migration and rollback

## Inventory before replacement

The [stage path inventory](inventory.md) enumerates all tracked Agent implementation, assets,
fixtures and operator documentation on the exact base. Compare installed ownership using the
existing installer tests and disposable manifests. Assign every file an owner, behavior, replacement, test and retirement
condition. Classify upstream-only files separately. Fail on unclassified paths.
The following table defines the allocation, subject to that inventory.

| Current surface | Treatment | Proof and owner |
|---|---|---|
| Lead SKILL.md and process 01 intake through 09 closeout | Rebuild as short routing instructions plus state-specific guidance | 01–08 replay every checkpoint and error path |
| Roles, checkpoint and safety guides | Preserve authority and safety obligations. Resolve duplicated rules into one decision table. | 01 and 08 test conflicting grants and missing reviews |
| Playbooks, ecosystem notes and strategy guides | Index by observed symptom, ecosystem and required capability. Load the matching card only. | 03–05 and 11 test routing and fallback |
| Templates and plan lint | Render from typed records. Keep compatible script entry points while consumers exist. | 07–08 check invalid bodies and old invocations |
| Comparison scripts and optional batch helpers | Detect absent commands. Reuse only qualified semantics from reviewed sources. | 04 and 10 compare full outcomes |
| zazzles-spec-builder, zazzles-spec-driven, zazzles-remediation-plan-review | Keep distinct design, implementation and review responsibilities | 05 and 08 exercise role separation |
| zazzles-pr-builder, zazzles-pr-review, zazzles-stacked-prs | Preserve review, ancestry, host and authority checks | 07–08 fake-host traces |
| agent/internal/nativecandidate, cmd/native-candidate | Preserve existing CLI and OCI isolation. Add a versioned workflow command group if approved. | 02, 04 and 06 old CLI regression suite |
| Audit, agent/schema and answer keys | Keep public file boundaries. Version extensions. No imports of private Audit internals across packages. | 03, 10 and 11 replay old fixtures |
| agent/install, VERSION, README and manifests | Preserve v1 ownership and supported flags. Coordinate release metadata at cutover. | 09 and 12 disposable upgrade tests |
| agent/assets_test.go, sibling tests and testdata | Preserve structural checks for supported versions. Add behavioral equivalents before retiring obsolete structure assertions. | 00 and 12 compare old and new outcomes |

## Safe sequence

Build candidate content outside the installed asset tree under `agent/assets/workflow-preview/skills/`.
Use explicit fixture installers only. Legacy installations remain on the supported
legacy route. A run started under enforcement must stop on helper loss. Never silently
downgrade its controls. Keep legacy evidence read-only or import through a validated
successor with original digests. Never translate an old approval to a new subject.

At cutover verify packaging, references, documentation, release metadata and install
ownership as one change. Remove displaced files only after checking historical links,
known consumers and acceptance coverage. Preserve old sources by immutable revision.
On failure stop new dispatch, reconcile outstanding intents, restore the known-good
package using the tested manifest procedure, preserve user edits and verify the old
entry points. Keep newer runs readable and paused. No automatic reversal of application
commits, PRs or external actions.
