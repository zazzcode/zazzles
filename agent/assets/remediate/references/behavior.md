# Prove behavior before and after a change

Use this checklist for every remediation and refactor. Keep the application
plan, raw inputs, original logs and run records private.

1. **Inspect tests before editing the implementation.** Map case IDs to
   callers, success and rejection paths, ordinary use and unaffected controls.
   Keep adequate tests. Add missing coverage or revise obsolete expectations
   first, as the indexed standard for tests says (starter
   `.zazzles/standards/writing-tests.md`). Before dependency work, make the
   [tests work](tests.md). Explain changed behavior to the owner and preserve
   required approvals.
   Before you change a version or a behavior, search the whole repository for
   the old version number, the package name and the behavior: code, comments,
   page text, tests, documents, CI and other manifests. Sort what you find:
   - **Companion packages** that follow the same version, such as a framework's
     lint or type package: move them too, or record why not.
   - **Tests that expect the flaw:** turn them into tests that the flaw is gone.
   - **Statements that the change makes false:** correct them in the unit that
     makes them false.
   - **Dated records**, such as changelogs and decisions: leave them as they are.

   Repeat the search on the finished unit, before its draft opens.
2. **Check the same behavior.** Reuse the original input on both revisions.
   Assert both absence of the unsafe effect and presence of the intended
   response, state or usable UI. Preserve any additional controls required
   by the project's standards.
   For an attack that must now fail, show that the fix is what stopped it:
   - **Fix inside the vulnerable code**, such as a dependency upgrade: show that
     the request still reaches that code, by an error, log or trace from it, or
     by an ordinary request that differs only in the attack part and succeeds.
   - **Fix in front of it, or code removed**: show that the new check or the
     removal is the cause.

   A rejection for another reason, such as an unknown route, a wrong ID or a
   missing login, proves nothing. Correct the request, then run the same
   corrected request on both revisions. The attack must work on the old one.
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
  risks and rollback. With a design in the repository, link the spec at its
  independently reviewed revision (a [private one](migration.md#propose-the-design-in-the-target-repository)
  is described, not linked) and identify the acceptance criteria this draft covers.
- **Alternatives**. Propose the best solution in one draft when it clearly
  wins. Only for viable, mutually exclusive options with real tradeoffs,
  cross-link separate drafts from the same parent. Compare the same tests,
  compatibility, residual issues and rollback for each. Recommend one.
  The owner decides whether to merge any draft. Keep all required review gates.
- **Scope and intent**. Identify the finding, operation, callers and revision.
  Explain why the behavior should change or remain stable.
- **Regression coverage**. Link the tests. Explain the old and new assertions,
  why they differ and which normal behavior remains.
- **Before and after**. Give revisions, commands, actual failing assertion or
  negative control, unchanged rerun, suite results and available CI links.
  Distinguish test-first work from retrospective replay. Identify doubles.
- **Rescan and remaining work**. Report same-entry results by caller or both
  dependency scopes as applicable. List gaps, unrun checks, integrated evidence,
  recurrence status and risks. Keep unknowns open. Omit secrets and raw inputs.
