# Verify the work item

The implementer follows the specification and playbook. Record each command, working directory,
exit result, output location and affected acceptance criterion, with both the baseline and the
final checked revision. Run the declared build and tests or the approved manual checks. Use the
command sources in order of target config, target rules, manifest scripts and the committer's plan approval
decision. Use the frozen per-check comparison and accepted exceptions from
`playbooks/regression-baseline.md`. A new failure, new skip, changed failure class or incomparable
result requires plan change through the Lead. Record a recovery to pass with its evidence.

Compare changed files to permitted paths and inspect generated manifest and lockfile changes against
approved resolutions. List packages beyond the targets, versions and affected paths, or record
`none`. Investigate package additions, removals or major shifts that the specification did not
predict. Stop and return a question about changing the plan before continuing verification when a deviation requires
changing the contract.

Repeat the checks required by the approved plan and specification on the frozen harness with
unchanged ordinary assertions or the reviewed teaching-scenario retirement transition in
`playbooks/teaching-scenario-retirement.md`. The specification names the checks required on this item and the approved
triggers for any broader coverage. Record the test process and wrapper exit results separately.
At integration, verify the combined candidate against its baseline. Apply Gate evidence
identity in `guides/gate-evidence.md` throughout item and combined verification.

## Audit comparison for dependency changes

When the specification requires a fresh audit, replay the starting audit's recorded command using
the phase document's `## Verify` and Candidate re-audit in `guides/gate-evidence.md`.
Follow `playbooks/audit-evidence.md` for isolation, selection checks and retention.
Keep readable reports and checked archives under `.zazzles/runs/<run-id>/items/<item-id>/`.
Use the ecosystem's native audit when Dependency Audit is absent and save the raw evidence. Inspect structured status and coverage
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
or unclear identity explicitly. For a moved affected copy, record the original and new paths,
versions, scope and controlling parent. An existing advisory at the destination remains open
even when the overall count falls. Incomplete or unavailable audit evidence leaves the change not
verified. Record the overall result in the specification, item run log and PR package. State when
build and audit are the only verification available under an approved manual strategy.
