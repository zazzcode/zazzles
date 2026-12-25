# Migration and review decisions

Start from a clean branch based on the verified integration tip. The proposal was prepared against [stage at 41ec794ca](https://github.com/zazzcode/zazzles/commit/41ec794caab1d455eb8fdbcb3b7f01adad06beef). Preserve prior experiments as evidence. Do not carry their implementation, acceptance changes or outstanding compatibility decisions into the new baseline.

## Proposed PR sequence

| Step | Deliverable | Condition for proceeding |
| --- | --- | --- |
| 1. Assess | Inventory repeated decisions, reconcile Fable's specs and challenge the proposal against the current code | A concrete shared decision exists and the reviewers can name a smaller alternative. |
| 2. Specify and measure | Record scope, responsibilities, rollback and acceptance in a tracked spec. Establish the [real-application comparison](evaluation.md#real-application-baseline) and a synthetic control. | Repeatable baseline and frozen expectations. Test-only changes have their own review. |
| 3. Refactor one rule | Use the smallest viable implementation, exercising Python, JS, typed TS and PHP in the first pilot | All four exercise the common path, existing results match and both maintenance measures improve. |
| 4. Challenge | Independently compare the implementation with the simpler alternative | A written decision supports retaining the exact boundary. |
| 5. Expand selectively | Choose a second real consumer. Migrate PHP incrementally where the evidence supports it. | Repeat the comparison for every extraction. Defer Java implementation. |

Keep behavior changes on a separate track with their own specifications, baselines, expectations and reviews. Even a desirable fix to a missing record is a behavior change. If the pilot unexpectedly fixes one, preserve the reproducer, isolate the change and restore parity in the structural PR. A design that cannot be separated this way needs a smaller pilot.

## Independent decision

Use a fresh Astra reviewer who did not implement the pilot. Supply the base, head, application manifest, inventories, tests and raw comparison results. Ask the reviewer to challenge the assumptions before reading the author's recommendation.

- Trace one rule through each language and identify a case in which sharing it would be wrong.
- Challenge the contract with PHP. Identify any grammar or policy decision that leaked across the boundary.
- Try to remove the adapter or replace it with a direct function. Recalculate the maintenance measures and check the changed records independently.
- Recommend **retain**, **simplify** or **reject** and state the decisive evidence, missing coverage and remaining risks.

The lead can reject this architecture outright. Record what failed and keep useful tests or measurements in their own reviewed scope. If a simpler extraction wins, use it. If neither wins, leave existing production code alone. An inconclusive trial warrants no expansion.

## Previous drafts

Keep the [earlier stack](research-findings.md#what-to-preserve) available for comparison and review. Record any useful test or fix by original revision and verify it independently against the new base. Before proposing retirement, account for each unique result, open defect, dependent branch and replacement. Michael decides which PRs to close or merge and when to involve Fable.
