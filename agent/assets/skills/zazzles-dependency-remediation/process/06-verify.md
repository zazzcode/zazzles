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

Use the resolved lockfile gate in `guides/phase-writing.md` on the executed parent and candidate
with the approved objective. Verify the revision and lockfile hash for each checkout. Hold
promotion when a frozen source or any other deciding evidence is missing. Map each disposition
to its comparison ID, advisory row and copy
or record precision. Name remaining affected paths and controlling parents, including each moved affected copy and its original and new paths. Keep records without fix targets. Cite whole-project new and undecided rows and
label weaker live-feed clears. Save the verdict in the specification, item run log and PR
package. Without Audit, save native evidence and record `Not verified: audit compare unavailable`.
State when build and audit are the only verification available under an approved manual strategy.
