# Design the migration

Record the caller or runtime evidence that requires a refactor. Keep the finding open. Prepare
the design, inventory the behavior to preserve, and describe allowed files, alternatives and
rollback. Review the design independently before using it for the migration.

Map each affected contract to a real assertion. Use a separate tests-only item for gaps. For an API,
cover normal and error responses and observable state. Use the target's approved test runner.
When HTTP has no existing runner, the existing framework's Postman and Newman route supplies a
portable format subject to target policy. Record setup status, nonzero case counts, and a benign
negative control. Run identical assertions on baseline and candidate.

Review the separate migration specification. Record the operator's approval of the exact digest
when the policy requires it. If the contract changes, obtain a fresh decision. Continue work on
other eligible findings during the hold.


When the same caller changes can support either the lowest clearing release or the latest
supported stable version, trial both from the same baseline. Compare affected APIs,
runtime support, changed files, ordinary checks and target clearances. If the work and risk
are comparable, offer the latest stable option with the evidence for that choice.
Keep approval for choosing above the lowest clearing release explicit. Offer the owner
two reviewed options when tradeoffs matter. Each optional draft requires its own review
and explicit draft authority. The alternatives share a base and are selected independently.
