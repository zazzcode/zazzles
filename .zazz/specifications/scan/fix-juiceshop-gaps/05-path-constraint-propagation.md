# Path constraint propagation

## Capability

Scan preserves a verified path constraint across argument bindings and modeled helper returns, including checks that restrict a string to one pathname component in its supported filesystem context.

## Required reading

- [Worktree scope and execution](README.md#shared-implementation-and-verification).
- [Product analysis rules](../../../../docs/scan/analysis/path-traversal.md).
- [Paired calibration controls](../../../../docs/scan/analysis/calibration.md#regression-pairs).
- [Code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md), and [spec hygiene](../../../standards/spec-hygiene.md).
- [Source review and provider baselines](../../../evaluation/fix-juiceshop-gaps-results.md#applicability-reruns).

## Invariants and decisions

- An accepting conditional or rejecting early exit must govern the exact runtime argument on every relevant call path. Attach checked-value evidence at the call site and the returned-value constraint at the use.
- Prove that subsequent transformations preserve the specific constraint. A prefix or substring that cannot add characters can preserve separator exclusion. Decoding, replacement with unknown output, alternate calls, and writes require independent evidence.
- Combine the remaining value domain with the verified platform, resolver base, and sink behavior. Parent tokens and sinks that accept directories have distinct behavior. Preserve unresolved alternatives and platform or filesystem assumptions.
- Keep application names, challenge labels, filenames from the answer key, and expected outcomes out of detector and judge logic.
- Include required claim evidence in the decision request. Target 60 KB and enforce the existing 65,536-byte limit.

## Scope and review shape

Extend JavaScript path guard and helper analysis, shared path claim facts where needed, the path decision pack and policy, and path analysis and coverage docs. Keep file-type policy separate.

Work on the current `fix-juiceshop-gaps` milestone branch. Use a separate verified commit for this
deliverable within the single draft PR to `stage`. Keep the shared run log at
`.zazz/ephemeral/fix-juiceshop-gaps-run-log.md`. The sample checkout is read-only.

## Acceptance criteria and test strategy

1. A supported file response under a fixed POSIX base retains the pre-helper separator constraint through a verified shortening helper.
2. Unsafe alternatives remain findings or Review as appropriate when a transform can introduce separators, a call bypasses the guard, the base is dynamic, or the sink accepts directories.
3. The paid pinned sample retires the bounded file-read traversal finding while preserving distinct verified traversal positives.

## Execution, done and halt conditions

Start with paired source fixtures exercising the guard, argument binding and function result. Verify component-level evidence and judge gates. Preview and rerun the relevant path family with both authorized models.

Completion requires passing the focused and repository checks, a public capability update, and
a recorded paid comparison for both models with request sizes, statuses, and any remaining misses.
If a candidate or judgment changes outside the intended family, investigate before carrying results
forward. An unchanged judgment can be carried forward only when its request matches exactly.

## Implementation session prompt

Work on path constraint propagation in the assigned checkout. Read the required sections, add the paired
fixtures, implement the claim evidence and judgment rules, then run the acceptance checks.

## Implementation and review change log

2026-12-03. Authorized scope and acceptance criteria recorded.

2026-12-03. Added a single-component proof for verified Express file responses over a fixed
POSIX base, plus source fixtures for competing values and unsupported transforms.
