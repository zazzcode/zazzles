# Verify the work item

The implementer follows the specification and playbook. Record each command, working directory,
exit result, output location and affected acceptance criterion, with both the baseline and the
final checked revision. Run the declared build and tests or the approved manual checks. Use the
command sources in order of target config, target rules, manifest scripts and the committer's C2
decision. For an accepted failing baseline, compare the individual failures and outputs to the
recorded baseline. A changed or additional failure requires a C4 decision through the Lead.

Compare changed files to permitted paths and inspect generated manifest and lockfile changes against
approved resolutions. List packages beyond the targets, versions and affected paths, or record
`none`. Investigate package additions, removals or major shifts that the specification did not
predict. Stop and return a C4 question before continuing verification when a deviation requires
changing the contract.

Repeat the baseline checks from `playbooks/regression-baseline.md` on the frozen harness with
unchanged assertions, and record the test process and wrapper exit results separately.

## Audit comparison for dependency changes

When the specification requires a fresh audit, rerun the starting audit's recorded command from
the plan's **Run** section, changing only `--out` to
`.zazzles/runs/<run-id>/items/<item-id>/audit-after`. That keeps the ecosystem, project selection,
workspace, dependency scope and advisory sources the same. Keep expanded audit bundles and all
disposable previews outside the audited target. Store reports, diffs or archives in the run
directory. This also applies to retained copies of preview manifests and lockfiles. Archive them
with a hash of the original bytes, or keep them outside the audited target. Before using any
re-audit evidence, confirm the reported project list matches the intended selection. Use the ecosystem's native audit when Dependency Audit
is absent and save the raw evidence in the item directory. Inspect structured status and coverage
and the package manager's exit convention. Distinguish a report containing advisories from a failed
or partial audit.

Also run the ecosystem's native audit in both scopes, all dependencies and production only, and
save the raw output beside the enriched audit. Native and enriched results count different
things. Report each with its unit and keep their severity counts in separate rows.

For every targeted package list each installed path with its version before and after. A finding
is cleared only when no installed path remains affected in the audited scope. When a fixed copy
sits beside an affected copy, record the finding as partially fixed and name the remaining path
and its controlling parent. Treat a missing or null alias list as empty, and keep records that
have no fix target in the comparison.

Map each targeted advisory's IDs and aliases to its package, project and affected workspace or
resolution. Record each target as `cleared` or `remaining` from comparable results. List every
advisory present after and absent before, or record `none`. Compare IDs and aliases as the same
advisory so a renamed record cannot look like clearance or a new finding. Record missing coverage
or unclear identity explicitly. Incomplete or unavailable audit evidence leaves the change not
verified. Record the overall result in the specification, item run log and PR package. State when
build and audit are the only verification available under an approved manual strategy.
