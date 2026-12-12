# 12 Release verification

Install the distribution into an empty target. Verify the signed workflow in a fresh
process using only target-local guides and tools, operator pins and external credentials.
Prove that a direct writer invocation cannot bypass the signed dispatch claim.

## Acceptance

- Require exactly one discoverable remediation skill and a reachable local guide for
  each supported action. Check generated setup, updates, conflict handling and uninstall.
- Rehearse the [acceptance matrix](acceptance.md) on the exact revision. Record coverage
  by ecosystem and distinguish offline evidence from application and provider trials.
- Reject false clearance, silent skips, unauthorized writes and duplicate effects.
  Preserve user edits, outstanding claims and run history during failure recovery.
- Verify the [public instructions](../../../../docs/agent/README.md) with an independent
  reviewer. Report incomplete capabilities in the release report.
