# Prepare the first draft delivery

The implementer loads the `zazzles-pr-builder` skill's `SKILL.md` and returns the prepared branch,
base, commits, title, body, files changed and evidence. Confirm the playbook calls for a PR and
check the returned evidence against the specification. Save the body to
`.zazzles/runs/<run-id>/items/<item-id>/pr-body.md`. Show the package at C5, including every gap.

## PR body standard

Every draft body opens with these sections, in this order, before any evidence. A reviewer must
understand the change and its justification from them alone.

| Section | Must contain |
| --- | --- |
| `# <title>` | First line. A conventional-commit title naming the item and the main change |
| Summary | Two to four sentences: the findings cleared, the route, and the outcome |
| What was done | Every concrete change: manifest edits with old and new versions and ranges, the exact package-manager commands, the lockfile effect, and code, configuration, test, CI and documentation edits by file, including anything removed. Nothing changed is left unlisted |
| Why (justification) | For each change: the advisory or finding it clears, why this route, the alternatives rejected with evidence, behavior changes and their risk, the training-app decision where it applies, and the approval behind it |
| Incidental security effects | Code-level effects for the carry-forward list, or `none` |

Evidence sections follow: audit delta, residuals with controllers, lockfile changes, sequence,
verification, rollback, review notes and the decision trail to the tracked specification. Fill the
audit delta, the per-copy residual table, the lockfile delta and the sequence section from the
ledger and previews where a script can, so authors write only the rationale, risks and rollback.

The body cites base, head and commits through `{{BASE}}`, `{{HEAD}}` and `{{COMMITS}}`
placeholders. The Lead fills them from Git immediately before publishing, so an amended commit
leaves no stale SHA. Reviewers phrase SHA fixes the same way.

## Body lint before review

The implementer runs this check before any review, and the Lead repeats it before publishing:

- The first line is `# <title>`, and the four sections after it are present and not empty.
- No path into the ignored run directory. Local-only evidence is summarized inline and its column
  is labelled "not in the repository".
- A sequence section names the item or starting commit this PR starts from and states that its lock was generated on that start.
- One residual row for every installed copy of each targeted package.
- A decision trail to the tracked specification.
- "Not root-caused" wherever a cause is unverified. A cause is stated only when verified.
- Every seven-or-more-character hexadecimal SHA is the base, the head or one of their ancestors;
  any other is stale.

The local body file is the only source for a hosted body. After each post or edit, save the posted
text beside it. Before any later edit, compare the hosted body with that saved copy and stop on any
difference: a direct edit on the host would otherwise be silently reverted.

Check the base against `guides/pr-topology.md`: the C5 decision fixes each PR's target (the
repository's integration branch for the bottom item, the parent branch for a stacked layer). The
Lead publishes a stack with the `zazzles-stacked-prs` skill's `SKILL.md`. C5 applies to each layer on its own. Recommend opening a draft. Use an answer the committer gave in advance for this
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
