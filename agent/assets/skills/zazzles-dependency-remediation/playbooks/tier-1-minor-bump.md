# Tier 1 patch and minor upgrades

## Entry criteria

Use for a patch or minor bump, excluding a `0.x` minor, when release evidence shows no breaking
change in an API the application uses, no peer needs a major bump and changes fit the lockfile and
at most the manifest. Resolve the lowest published stable version clearing all of the unit's
advisories. At most ten eligible units from one project and ecosystem share a batch. Respect
workspace paths, scope, prerequisites and C2 grouping. Put any requested test work in its own item
before the batch. Carry untested call sites into the specification and PR body.

## Specification

Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md` and omit sections for other
tiers, tests or replacements. Name the exact units and aliases, intended package and workspace
resolutions, release and usage evidence, allowed changes, verification commands and gaps. Include
expected additional lockfile changes where known.

For a Tier 1 batch the Lead may use the spec review checklist directly. Use a separate reviewer
when selected at C2 or when `spec_review.tier1_separate` is `true`. Ask C3 per batch by default.
When the committer chooses grouped review at C2 or `checkpoints.tier1_specs_together` is `true`,
show every eligible batch specification with its review and ask one explicit C3 greenlight.

## TDD entry point

On the clean item branch, run the recorded build and existing suite before the first dependency
command. Record the unchanged revision, manifest and lockfile, commands, exact results and evidence
in the specification and item run log. Use an approved manual checklist when there is no suite
and record that verification is limited to build and audit. Return a C4 question when the baseline
fails. Wait for approval before using a failing baseline.

## Change

Follow the ecosystem file's command for each approved unit and preserve the workspace, dependency
class and existing install policies. Apply one unit at a time. Check exact versions, manifest ranges
and dependent paths before advancing. Use the package manager to write the lockfile and materialize
its resolution for build and testing. Keep application and test files out of the change. Stop at
C4 for an unexpected package addition, removal or major shift in the lockfile, or for any
unapproved version or scope change. Preserve unexpected diffs and command results as evidence.

## Verification

Review the manifest and lockfile before running the declared build and suite on the batch. Inventory
additional packages or state `none`. Then follow `process/06-verify.md` to compare advisory IDs and
aliases on a complete same-scope re-audit. Require clearing all target advisories and adding none.
Run the existing checks as recorded and preserve all assertions. Record any unverified condition
in the specification and PR. Treat new build or test failures as batch failures and investigate
using the escalation steps.

## Escalation

Work only on the item branch. Save the failing diff and output in the run directory, record the
baseline tree and confirm that the files to restore contain only this item's changes. Restore the
approved manifest and lockfile from that baseline and rematerialize with the package manager. Keep
the specification, evidence and unrelated files in place. Never force a fix, silently pin around an
error, or skip, edit or loosen tests.

Reapply the first half of the ordered units with the same commands and run the failing check on
that half. Test the other half from the same baseline where needed to distinguish independent
failures from a combined failure. Halve a failing group until one failing unit remains. A single
independent failure among `n` units takes at most `ceil(log2(n))` levels of splitting. Keep
subsets and outcomes in the run log. If neither half fails in isolation or the result is unstable,
return the smallest reproduced combination and evidence to C4. Keep unproven units blocked.

For each isolated failure, return a C4 question to the Lead with the evidence and a recommendation.
Offer Tier 2 when a peer or configuration adjustment works with application and test files
untouched. Offer Tier 3 when application behavior needs a code change. The committer can also
defer the unit with a reason. When proceeding would require changing the test, offer an explicit baseline decision, a
separate test work item or deferral. Update the plan and specification through the shared C4
process before continuing. Restore the starting dependency state and reapply and verify the
remaining approved units together as one batch, including a new same-scope re-audit.

## PR

Commit the greenlit specification first, then the surviving dependency change, then specification
results and any approved change-log update. List advisory IDs and aliases, old and new versions,
untested call sites and extra lockfile changes. Follow `process/07-pull-request.md` for C5 and
`process/08-review.md` for the separate review, rework and C6 decision.
