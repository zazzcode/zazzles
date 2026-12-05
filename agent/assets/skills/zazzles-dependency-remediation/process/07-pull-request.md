# Prepare the first draft delivery

The implementer loads the `zazzles-pr-builder` skill's `SKILL.md` and returns the prepared branch,
base, commits, title, body, files changed and evidence. Confirm the playbook calls for a PR and
check the returned evidence against the specification. Save the body to
`.zazzles/runs/<run-id>/items/<item-id>/pr-body.md`. Show the package at C5, including every gap.

Check the base against `guides/pr-topology.md`: an independent item targets the integration
branch, and a stacked item names its parent branch, parent commit and reason. For a stacked item the Lead publishes
with the `zazzles-stacked-prs` skill's `SKILL.md`. C5 applies to each layer on its own. Recommend opening a draft. Use an answer the committer gave in advance for this
run when one is recorded. It is never delegated to the Lead.

Ask the committer whether to push the branch and open a draft PR as shown, or keep it local.
Record the answer in the plan. On an explicit yes, the Lead pushes only the approved branch and
opens a draft targeting its approved base with the target's code host CLI, if available. Verify the
actual draft, base and head, and record the link and `pr-open` state. If the CLI is unavailable,
show the exact commands for the approved branch and base. Record publication failures as pending.

On no, keep the branch and body local. Update the saved body to record the C5 decision and review
of the local branch, then proceed to `process/08-review.md` with the pinned branch and saved body. A missing decision stays pending and authorizes no publication. Leave merging to
the committer.
