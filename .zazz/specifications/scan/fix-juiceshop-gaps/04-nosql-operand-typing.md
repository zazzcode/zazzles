# NoSQL operand typing

## Capability

Scan preserves source-proven scalar types at the exact nested operand of a verified document database call. The result distinguishes an equality value from query structure and fixed update data.

## Required reading

- [Worktree scope and execution](README.md#shared-implementation-and-verification).
- [Product analysis rules](../../../../docs/scan/analysis/database-injection.md).
- [Paired calibration controls](../../../../docs/scan/analysis/calibration.md#regression-pairs).
- [Code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md), and [spec hygiene](../../../standards/spec-hygiene.md).
- [Source review and provider baselines](../../../evaluation/fix-juiceshop-gaps-results.md#applicability-reruns).

## Invariants and decisions

- Trace the verified receiver and map each request-derived value to its actual selector, operator, or update operand. Require resolved literal keys and supported argument shape.
- Use framework path-parameter semantics when the value is unchanged along the effective path. Treat calls, parser effects and relevant writes as unknown until verified. JavaScript boolean coercion yields boolean at the expression itself.
- A fixed-key primitive equality value and fixed data-only update fields can support Protected for injection. Keep executable expression strings, dynamic keys and object-shaped values independently assessable.
- Keep application names, challenge labels, filenames from the answer key, and expected outcomes out of detector and judge logic.
- Include required claim evidence in the decision request. Target 60 KB and enforce the existing 65,536-byte limit.

## Scope and review shape

Extend the JavaScript input facts and document operand analysis, then consume those facts in the NoSQL pack and policy. Record source provenance and preserve query candidates and their identity. Update the database-injection analysis and NoSQL detection pages.

Work on the current `fix-juiceshop-gaps` milestone branch. Use a separate verified commit for this
deliverable within the single draft PR to `stage`. Keep the shared run log at
`.zazz/ephemeral/fix-juiceshop-gaps-run-log.md`. The sample checkout is read-only.

## Acceptance criteria and test strategy

1. A verified collection update with an unchanged named path parameter in a fixed equality slot and request-derived Boolean update data is in scope and carries typed operand evidence.
2. A parsed value, rewritten parameter, dynamic key, executable expression, or untyped object selector never inherits the safe verdict.
3. The paid pinned sample classifies the delivery-status NoSQL candidate without a finding and retains the keyed NoSQL positives.

## Execution, done and halt conditions

Begin with paired fixture handlers with renamed routes and collections. Assert operand evidence in the scan, then exercise contrary provider answers in judge tests. Preview and rerun the NoSQL family with both authorized models.

Completion requires passing the focused and repository checks, a public capability update, and
a recorded paid comparison for both models with request sizes, statuses, and any remaining misses.
If a candidate or judgment changes outside the intended family, investigate before carrying results
forward. An unchanged judgment can be carried forward only when its request matches exactly.

## Implementation session prompt

Work on nosql operand typing in the assigned checkout. Read the required sections, add the paired
fixtures, implement the claim evidence and judgment rules, then run the acceptance checks.

## Implementation and review change log

2026-12-03. Authorized scope and acceptance criteria recorded.

2026-12-03. Added verified primitive equality and fixed update evidence, paired source fixtures,
and a check for vulnerable answers that contradict the supplied operand facts.
