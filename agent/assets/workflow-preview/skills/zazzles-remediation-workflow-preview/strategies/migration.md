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
