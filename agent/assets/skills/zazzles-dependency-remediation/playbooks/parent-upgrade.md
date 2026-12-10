# Parent-led upgrades

## Planning card

Use for transitive parent groups, including pins, excluding ranges, bundles, shared parents
and refreshes that leave vulnerable copies, overshoot the target or move unrelated paths.

Keep the applicable Audit route and check each caller. When the route is missing, prefer a scoped
refresh, then look for the smallest parent upgrade that admits a clearing child (a deprecated release inside the declared range wins over a supported line outside it; the other is the route not taken). Record
the parent candidates tried, each rejected with its reason, or why none is available, in one evidence
file (`templates/investigation-report.md` is its shape) before choosing an override, including keeping
an inherited one. An override entry follows the decision policy of `process/03-plan.md`; audit
clearance under an override alone establishes no parent range compatibility. Keep uninvestigated
groups `open`. Route by the change to the application-controlled parent:

| Change to the controlling package | Phase |
| --- | --- |
| Refresh inside its declared range, or a patch or minor with no touched breaking change | A refresh or bump phase; it shares a phase with other rows only when the dry run shows it moves only its own paths |
| Major or `0.x` minor that preserves used behavior and declared runtime, peers and services | A major phase (Planning card of `playbooks/compatible-major-upgrade.md`) with the parent ledger |
| Needed runtime, service or application change | A runtime phase (`playbooks/runtime-upgrade.md`) or a `refactor` phase sized by the decision policy |
| No suitable maintained parent release clears the copy | Planning card of `playbooks/no-upgrade-replacement.md`, with the candidate evidence |

A planning session stops reading here; the rest is for specify and implement.

## Specification

Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md`. Beyond the Tier 1 content,
the specification names:

- Every installed path of each vulnerable package, with its version, scope, bundle owner and the
  state the item must leave it in. Paths the item will not clear are listed as residual with the
  group that owns them.
- The controlling package, its declaring manifest range, the installed and target versions, and
  the candidate ledger from the investigation: versions tried, versions rejected with the reason,
  and versions not examined. A label such as latest or the package manager's suggested fix is a
  lead to check. It never stands in for the ledger.
- The exact command, the lockfile changes permitted, the collateral changes the preview showed,
  the baseline lockfile SHA-256 and the rollback criteria.
- The parent-level test: an ordinary operation that reaches the parent in the running
  application or tool, with the same assertions before and after.
- For a migration item, a matrix of current, intermediate and proposed runtime, package and
  service versions. Each row names the evidence that the combination is supported and the check
  that proves it on disposable data. A direct jump that skips an unsupported combination is
  rejected. Keep vendor support status and wire compatibility as separate columns.

The Lead's own checklist pass is for plain Tier 1 batches only.

## TDD entry point

Follow `playbooks/regression-baseline.md`. On the unchanged lockfile, run the parent-level operation
and the recorded suite, and save the results with the lockfile digest. Capture both native audit
scopes and the enriched audit for the starting tree when the run has not already saved them for
this exact lockfile. Return a question about changing the plan when the parent-level operation cannot run. A group
whose consumer cannot be exercised is not verified by a passing audit alone.

## Change

1. **Preview on a disposable copy.** Copy the current manifest and lockfile outside the audited
   target, then run the approved command there with install scripts disabled and lockfile-only
   resolution. Bind the base, solver and effective release-age setting in Exact preview evidence
   in `guides/gate-evidence.md`. Save the diff and archive any full copy in the run directory.
2. **Inspect the preview.** Compare every path of the targeted packages, every added, removed or
   re-versioned entry, and both lockfile representations when the format keeps two. Save the diff.
   Compare the predicted advisory change with the specification.
   Entries removed because the package manager merged duplicates are acceptable collateral only
   when a consumer check shows that every package that used a removed copy now resolves to the
   same version as before, or to one that satisfies its declared range and is not affected.
   Save that check with the preview and list the removals in the specification.
   Check engines, peers and platform constraints throughout the changed dependency closure
   against the required CI and deployment lanes. A compatible parent can select a child that
   excludes a required runtime. Record declared compatibility separately from actual test runs.
3. **Stop on a mismatch.** A vulnerable copy that stays, a version above the approved target,
   removed or moved packages the specification did not predict, or a changed integrity value on
   an untouched version holds that attempt. Try a narrower preview within the approved scope before
   asking about changing the plan. For a metadata-only change on
   an untouched version, verify the same artifact against both digests before proposing to accept.
4. **Apply.** When the preview matches, run the same command in the target on the item branch and
   confirm the resulting lockfile equals the preview. Then install with the repository's locked
   install command and existing policies.

For a bundled copy, change the package that ships the bundle. Confirm the fixed child from the
published artifact's contents or a verifiable manifest of them. Changed dependency metadata in the
parent is not evidence that the bundle changed.

## Verification

Follow `process/06-verify.md`. In addition:

- Record a path table for every targeted package: path, version before, version after, state.
  A finding is `fixed` only when no installed path remains affected in the audited scope.
  Otherwise it is `partially fixed` and each remaining path names its controlling parent.
- Repeat the parent-level operation and the frozen suite. For a reviewed teaching retirement,
  apply the check transition in `playbooks/teaching-scenario-retirement.md`.
- Run the native audit in both scopes and the same-scope enriched audit. Compare against the
  starting tree by advisory ID and alias, per installed path.
- When the application is shipped as an image, build its normal context and compare the installed
  package inventory on that platform with the lockfile.

## Escalation

Restore the item's manifest and lockfile from the recorded baseline, keep the failed diff and
output, and record the attempt in the candidate ledger. Then try the next narrower strategy in a
fresh preview, one at a time, for example a scoped update or a different install layout. Keep
the approved release policy and change scope. Record the command and reviewed diff for the
selected attempt. Get the required decision before changing a policy or the approved contract.

An override or resolution entry is a contract change. Offer it at plan change only with separate
compatibility evidence for the forced pair, an expiry condition, and proof that it reaches the
installed path. When no compatible parent release is demonstrated, return a question about changing the plan that
proposes a bounded migration, replacement or removal item with its named next action, and list the
candidates examined apart from those still uninvestigated. Never mark such a group fixed, and
never leave it without a next action.

## PR

Follow `guides/pr-topology.md` for the base. Commit the greenlit specification, then the
dependency change, then the evidence. The body shows the path table, the fixed copy beside any
still-affected copy, the candidate ledger summary, collateral lockfile changes and the residual
paths with their owners. Follow `process/07-pull-request.md` and `process/08-review.md`.
