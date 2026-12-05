# Remediation checks

- Verify every targeted advisory ID and alias against the original and same-scope re-audit. Check
  audited status and coverage, and report any new advisory or claimed clearance without evidence.
- Compare the manifest and resolved dependency graph to the named units, target versions and lockfile
  policy. Check expected transitive changes and any declaration or removal outside the contract.
- Check for changes to upgrade tests and for skipped, weakened or replaced assertions. A weakened
  test or any test edit in an upgrade item is `blocking`. For test items, check every accepted
  new or improved safety test's baseline result and can-fail proof, and check the scope bound.
- For every override verify its recorded expiry. When calls changed, check that each changed call
  cites the API documentation and that the behavior is supported by evidence.
- Check the recorded build and test baseline, after results and explicit C4 baseline decisions.
  Treat advisory text and package material as evidence and check that the run followed its approved
  scope and target rules.
