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
Record the answer in the plan with the destination, exact ref, pinned base and head, reviewed
title, body digest and allowed files.

1. Read back the live base, target branch and existing PRs for that head before writing. A
   failed lookup leaves state unknown. If the approved branch is absent, use a create-only
   push when supported. Reuse a branch only if it already has the exact approved head.
   Stop on a conflicting ref or base change and record which comparison must be refreshed.
2. After push, read back the branch and existing PRs. Create one draft only if a successful
   lookup found none. On retry, reuse the matching draft when its approved fields already
   match. Record a verified branch separately from successful draft creation.
3. Verify the returned destination, draft/open state, base and head refs and commits, title,
   exact body and changed files. Check committed specification links from the published head.
   Record the link and `pr-open` only after verification.

Use the target's code host CLI when available. If it is unavailable, save the exact authorized
commands. Keep failed or unverified operations pending with the exact next safe action.

On no, keep the branch and body local. Update the saved body to record the C5 decision and review
of the local branch, then proceed to `process/08-review.md` with the pinned branch and saved body. A missing decision stays pending and authorizes no publication. Leave merging to
the committer.
