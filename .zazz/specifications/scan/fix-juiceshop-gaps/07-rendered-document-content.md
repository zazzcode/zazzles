# Rendered documentation content

## Capability

The information-exposure analyzer assesses the provenance and sensitivity of the actual artifact rendered by a verified documentation operation.

## Required reading

- [Worktree scope and execution](README.md#shared-implementation-and-verification).
- [Product analysis rules](../../../../docs/scan/analysis/information-exposure.md).
- [Paired calibration controls](../../../../docs/scan/analysis/calibration.md#regression-pairs).
- [Code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md), and [spec hygiene](../../../standards/spec-hygiene.md).
- [Source review and provider baselines](../../../evaluation/fix-juiceshop-gaps-results.md#applicability-reruns).

## Invariants and decisions

- Follow the renderer operand backward through immutable bindings, supported static reads and parsers, and provably visible template or document fields.
- Describe the observed document structure and publication provenance in bounded evidence. Require evidence that sensitive content reaches the output before confirming disclosure.
- The same renderer can publish a public contract or expose internal material. Dynamic or unresolved content stays in Review. Existing runtime diagnostic and credential response claims remain independent.
- Keep application names, challenge labels, filenames from the answer key, and expected outcomes out of detector and judge logic.
- Include required claim evidence in the decision request. Target 60 KB and enforce the existing 65,536-byte limit.

## Scope and review shape

Extend the JavaScript exposure scanner, evidence pack and judge policy for documentation operands. Update information-exposure guidance and capabilities, and the evaluation for both providers when this spec is implemented.

Work on the current `fix-juiceshop-gaps` milestone branch. Use a separate verified commit for this
deliverable within the single draft PR to `stage`. Keep the shared run log at
`.zazz/ephemeral/fix-juiceshop-gaps-run-log.md`. The sample checkout is read-only.

## Acceptance criteria and test strategy

1. A verified local OpenAPI artifact with public schema and examples is a safe control for the internal-state claim.
2. Evidence of embedded sensitive configuration or runtime fields keeps a positive document case assessable. Dynamic or missing documents remain Review.
3. The paid pinned sample stops confirming the public API description and retains the diagnostic and related-credential findings.

## Execution, done and halt conditions

Begin with a matched renderer pair and an unresolved operand. Verify resolved file identity and source spans, then test the evidence gate with inconsistent provider answers.

Completion requires passing the focused and repository checks, a public capability update, and
a recorded paid comparison for both models with request sizes, statuses, and any remaining misses.
If a candidate or judgment changes outside the intended family, investigate before carrying results
forward. An unchanged judgment can be carried forward only when its request matches exactly.

## Implementation session prompt

Work on rendered documentation content in the assigned checkout. Read the required sections, add the paired
fixtures, implement the claim evidence and judgment rules, then run the acceptance checks.

## Implementation and review change log

2026-12-03. Authorized scope and acceptance criteria recorded.

2026-12-03. Implemented resolved Swagger initialization and redacted OpenAPI structure and
sensitivity evidence, with unresolved documents staying in Review.
