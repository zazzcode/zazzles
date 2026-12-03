# Directory listing disclosure

## Capability

The configuration analyzer distinguishes a reachable directory inventory from evidence that the inventory discloses a nonpublic resource.

## Required reading

- [Worktree scope and execution](README.md#shared-implementation-and-verification).
- [Product analysis rules](../../../../docs/scan/analysis/configuration.md#evidence).
- [Paired calibration controls](../../../../docs/scan/analysis/calibration.md#regression-pairs).
- [Code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md), and [spec hygiene](../../../standards/spec-hygiene.md).
- [Source review and provider baselines](../../../evaluation/fix-juiceshop-gaps-results.md#applicability-reruns).

## Invariants and decisions

- Map the verified listing operation to the exact directory, corresponding routes, contents and known writers. Where available, link publication evidence such as a public advisory manifest.
- Use positive evidence of private or restricted names, metadata, or content to confirm the listing claim. Keep incomplete inventories and unmodeled deployment writers in Review.
- The route name and the fact that indexing is active never establish sensitivity. Keep intentional publication and protective access controls as separate facts.
- Keep application names, challenge labels, filenames from the answer key, and expected outcomes out of detector and judge logic.
- Include required claim evidence in the decision request. Target 60 KB and enforce the existing 65,536-byte limit.

## Scope and review shape

Build on the existing listed-directory reference and configuration pack. Update configuration guidance, detection capabilities, and the evaluation for both providers when this spec is implemented.

Work on the current `fix-juiceshop-gaps` milestone branch. Use a separate verified commit for this
deliverable within the single draft PR to `stage`. Keep the shared run log at
`.zazz/ephemeral/fix-juiceshop-gaps-run-log.md`. The sample checkout is read-only.

## Acceptance criteria and test strategy

1. Only intentional public artifacts in a bounded source inventory do not generate a confirmed disclosure.
2. A known private log, backup or otherwise restricted entry remains eligible for confirmation. Unknown deployment contents retain Review.
3. Replay paired public/private fixtures and evaluate both paid models on the pinned public advisory control and the access-log positive.

## Execution, done and halt conditions

Start from paired listing fixtures that rename the directory paths and use the same framework registration. Compare the existing inventory and assessor policy, then add publication and content-sensitivity evidence.

Completion requires passing the focused and repository checks, a public capability update, and
a recorded paid comparison for both models with request sizes, statuses, and any remaining misses.
If a candidate or judgment changes outside the intended family, investigate before carrying results
forward. An unchanged judgment can be carried forward only when its request matches exactly.

## Implementation session prompt

Work on directory listing disclosure in the assigned checkout. Read the required sections, add the paired
fixtures, implement the claim evidence and judgment rules, then run the acceptance checks.

## Implementation and review change log

2026-12-03. Authorized scope and acceptance criteria recorded.

2026-12-03. Implemented bounded artifact inventory, visible artifact and runtime writer evidence,
and a claim-specific confirmation gate for the verified Express listing.
