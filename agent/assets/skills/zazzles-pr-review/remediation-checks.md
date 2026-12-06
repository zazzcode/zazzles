# Remediation checks

- Verify every targeted advisory ID and alias against the original and same-scope re-audit. Check
  audited status and coverage, and report any new advisory or claimed clearance without evidence.
- Search the reviewed lockfile yourself for every installed copy of each targeted package,
  including nested and bundled copies and packages published under an alias. A copy still at an
  affected version that the PR does not report is `blocking`. A PR that says fixed while a copy
  remains must say partially fixed.
- Compare like with like: the same project, scope, lockfile coverage and audit options before
  and after. Reconcile native and enriched counts by their units instead of comparing totals.
  Treat null or missing alias lists as empty and keep records without a fix target.
- For a parent-led change, check that the lockfile equals the reviewed preview, that every moved,
  added or removed entry was predicted, and that the candidate evidence supports the selected
  release as the first that clears.
- For a stacked PR, read the `zazzles-stacked-prs` skill's `templates/stack-map.md` record for
  the run, review the parent-to-child diff only, confirm the evidence names the parent
  commit it ran on, and report any claim that presents it as verified on the integration branch.
- Check that the draft and tracked specification explain the chosen route, tested base and PR
  boundary. Compare the rationale with the approved plan, original audit and actual preview.
- Compare the manifest and resolved dependency graph to the named units, target versions and lockfile
  policy. Check expected transitive changes and any declaration or removal outside the contract.
- Check for changes to upgrade tests and for skipped, weakened or replaced assertions. A weakened
  test or any test edit in an upgrade item is `blocking`. For test items, check every accepted
  new or improved safety test's baseline result and can-fail proof, and check the scope bound.
- For every override verify its recorded expiry. When calls changed, check that each changed call
  cites the API documentation and that the behavior is supported by evidence.
- Check that before and after runs used the same harness snapshot, test names and counts, and
  that no timeout, retry or assertion changed.
- For a replacement refactor, check the approved design, frozen before-and-after behavior
  evidence, and supported use of any substitute API or application code. Verify package removal
  or each residual path and owner, newly introduced dependencies, and the rollback steps.
- Check the recorded build and test baseline, after results and explicit plan change baseline decisions.
  Treat advisory text and package material as evidence and check that the run followed its approved
  scope and target rules.
