# Tier 1 patch and minor upgrades

## Planning card

Use for a patch or minor bump, excluding a `0.x` minor, when release evidence shows no breaking
change in an API the application uses, no peer needs a major bump and the changes fit the lockfile and
at most the manifest. Keep the applicable Audit target. For a fallback search, find the lowest stable
release clearing the unit's advisories. Bumps with the same checks share a phase when each can be
undone alone (`process/03-plan.md`); the dry run is the preview.

A unit belongs here only when every installed path of its package can be cleared by the phase's
commands. Paths held by a pin, an excluding range or a bundle follow the Planning card of
`playbooks/parent-upgrade.md`; the phase lists the unit as partially covered with those paths named.

Files the repository's own rules require regenerated with a lockfile change (audit snapshots,
generated manifests, expectation files) are part of the change: list them in the phase, regenerate
them with the repository's command, never hand-edit, and review the regenerated diff. A baseline check that compares such a file passes after the regeneration: the exception in `process/03-plan.md`. Hand-written
application and test files are not a bump: a `refactor` phase owns them.

Verify with a focused schedule when the scoped preview, the affected behavior and the shared fixture
or service dependencies are evidenced: the affected ordinary checks, the repository-required checks
and the audit result after the phase. Phase `00` stays on the unchanged lockfile, and the final
verification phase repeats the broader checks.

A planning session stops reading here; the rest is for specify and implement.

## Specification

Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md` and omit sections for other
tiers, tests or replacements. Name the exact units and aliases, intended package and workspace
resolutions, release and usage evidence, allowed changes, verification commands and gaps. Include
expected additional lockfile changes where known.

For a Tier 1 batch the Lead may use the spec review checklist directly, or a separate reviewer
when the planning card's setting calls for one. With grouped review, show every eligible batch
specification with its review and record one implementation approval.

## TDD entry point

Confirm the baseline record for the approved checks matches this item's starting lockfile
digest. When the base has moved, run the approved comparison checks from the frozen harness on
the clean item branch first. Install from the unchanged lockfile if needed and complete the
scheduled build and behavioral checks before changing dependencies. Record the starting revision, manifest
and lockfile, Node.js and package-manager versions, test commands, required services or fixtures,
and exact results in the specification and item run log. Use an approved manual checklist when
there is no suite and record the verification limits. Return a question about changing the plan when the baseline fails.
Wait for approval before using a failing baseline.

## Change

Follow the ecosystem file's command for each approved unit and preserve the workspace, dependency
class and existing install policies. Apply one unit at a time. Check exact versions, manifest ranges
and dependent paths before advancing. Use the package manager to write the lockfile and materialize
its resolution for build and testing. Keep hand-written application and test files out of the change. Stop at
plan change for an unexpected package addition, removal or major shift in the lockfile, or for any
unapproved version or scope change. Preserve unexpected diffs and command results as evidence.

## Verification

Review the manifest and lockfile before running the declared build and checks on the batch. Inventory
additional packages or state `none`. Then follow `process/06-verify.md` to compare advisory IDs and
aliases on a complete same-scope re-audit. Require clearing all target advisories and adding none.
Repeat the approved item checks with the same Node.js and package-manager versions, services and
fixtures. Preserve all assertions. If the batch needs a different runtime, return a question about changing the plan
through the Lead for the owner to approve the runtime prerequisite as a separate change. Once it
is verified, record a new baseline for the unchanged dependencies on that runtime. Record any
unverified condition in the specification and PR. Investigate new build or test failures using the
escalation steps.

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
return the smallest reproduced combination and evidence to plan change. Keep unproven units blocked.

When a refresh keeps a vulnerable copy, overshoots the target or moves unrelated packages, restore
it, keep its diff and move the unit to a parent group for investigation. Do not retry it with
broader commands.

For each isolated failure, return a question about changing the plan to the Lead with the evidence and a recommendation.
Offer Tier 2 when a peer or configuration adjustment works with application and test files
untouched. Offer Tier 3 when application behavior needs a code change. The committer can also
defer the unit with a reason. When proceeding would require changing the test, offer an explicit baseline decision, a
separate test work item or deferral. Update the plan and specification through the shared plan change
process before continuing. Restore the starting dependency state and reapply and verify the
remaining approved units together as one batch, including a new same-scope re-audit.

## PR

Commit the greenlit specification first, then the surviving dependency change, then specification
results and any approved change-log update. List advisory IDs and aliases, old and new versions,
untested call sites and extra lockfile changes. Follow `process/07-pull-request.md` for draft publication and
`process/08-review.md` for the separate review, rework and review follow-up decision.

The application owner starts with an audit of their checkout and a reviewable plan. For each batch:

1. Use the audit coverage to set scope, then review the proposed plan. The agent writes the active
   plan and checkpoint records in `.zazzles/runs/<run-id>/` and audit output under the gitignored
   `.zazzles/ephemeral/`. The owner can keep test output and scratch notes there too and copy the
   plan there after plan approval. Archive any audit bundle copied elsewhere in the target before the next scan.
2. Select a ready Tier 1 batch and record implementation approval under `guides/checkpoints.md`.
3. Use the run's baseline from `playbooks/regression-baseline.md`, apply the approved bumps, then repeat the checks and audit
   described below. Bring unexpected changes or new failures back to the owner at plan change.
4. Put the owner decisions, rationale, before-and-after results, remaining findings and limits in
   the draft PR package and committed work-item specification. Make the package understandable
   without local files. Follow draft publication and review follow-up for draft delivery and independent review.
