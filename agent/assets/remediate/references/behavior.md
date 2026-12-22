# Prove behavior before and after a change

Use this checklist for every remediation and refactor. Keep the application
plan, raw inputs, original logs and run records private.

1. **Inspect tests before editing the implementation.** Map case IDs to
   callers, success and rejection paths, ordinary use and unaffected controls.
   Keep adequate tests. Add missing coverage first. Revise only what
   [change an expectation](stack.md#change-an-expectation) allows.
   Explain changed behavior to the owner and preserve required approvals.
2. **Check the same behavior.** Reuse the original input on both revisions.
   Assert both absence of the unsafe effect and presence of the intended
   response, state or usable UI. Preserve any additional controls required
   by the project's standards.
3. **Prove the baseline.** Run the regression against the pinned original.
   Confirm the expected assertion fails on the intended path. Investigate
   unexpected passes. Setup errors, crashes, empty suites, skipped tests and
   disabled features provide no proof. For behavior-preserving changes, keep
   passing assertions and show that an isolated negative control fails.
4. **Verify the smallest change.** Rerun the test unchanged with the same
   reviewed harness and runner. Compare actual values to expectations.
   Record setup, exit status, teardown and executed counts. Run the relevant
   suite. Recheck each caller independently on the integrated revision.
   For Code Scan, rescan the same entry after edits and retain full-scope
   verification separately. For dependency work, compare both Audit scopes.

## Signed dependency evidence

Keep the failing regression separate from the [signed records](records.md).
Use a reviewed contract with success and error cases per API. Record the
expected `Before` and `After` values and a `ChangeReason` for each difference.
Both runs must exit zero and execute every case without failures or skips.
On each revision, verify the observed value against that side's expectation
and record a negative control with a different, nonempty result for every
case. Preserve the original failing check even when these observations pass.

## PR body

- **Decision**. Without a spec, put the rationale in the PR body. Explain
  the cause, chosen change, applicable standard, why a local fix suffices,
  risks and rollback. With a design, link the spec at its independently
  reviewed revision and identify the acceptance criteria this draft covers.
- **Alternatives**. Propose the best solution in one draft when it clearly
  wins. Only for viable, mutually exclusive options with real tradeoffs,
  cross-link separate drafts from the same parent. Compare the same tests,
  compatibility, residual issues and rollback for each. Recommend one.
  The owner decides whether to merge any draft. Keep all required review gates.
- **Scope and intent**. Identify the finding, operation, callers and revision.
  Take each advisory's severity from its own record, never one for a group.
  Explain why the behavior should change or remain stable.
- **Regression coverage**. Link the tests. Explain the old and new assertions,
  why they differ and which normal behavior remains.
- **Before and after**. Give revisions, commands, actual failing assertion or
  negative control, unchanged rerun, suite results and available CI links.
  Distinguish test-first work from retrospective replay. Identify doubles.
- **Rescan and remaining work**. Report same-entry results by caller or both
  dependency scopes as applicable. List gaps, unrun checks, integrated evidence,
  recurrence status and risks. Keep unknowns open. Omit secrets and raw inputs.
