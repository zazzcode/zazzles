# Review, rework and close the item

After the draft publication package is recorded (with the draft grant the review runs first on the local branch
and saved body; the draft opens when it passes), mark the item `in-review` and start a fresh PR reviewer using `guides/roles.md` and
`templates/handoff-prompt.md`. The reviewer must be a different agent from the implementer. Send
the draft or the local branch and saved body, base and head, greenlit specification, original
findings and checks. Read the returned report. Confirm the review left the working changes intact.

Send actionable findings to the implementer for local rework. Fix `blocking` and `should fix`
findings within the contract and rerun the affected checks. Send any contract change to the
committer through plan change in `process/05-implement.md`. Carry notes forward with their dispositions.
When rework needs another review, provide the reviewer with the updated head and evidence. Stop
after two review rounds and ask the committer how to handle unresolved findings.

Body-only findings may be applied by a non-author editor in the reviewer's exact wording. The Lead
checks each blocking item by search before publishing. When code, lockfile and evidence are
unchanged, no second review round is needed. Review depth follows risk: automated gates and a
short review for lockfile-only and in-range items, deep independent review for application code,
test changes, runtime migrations and overrides.

## Review follow-up

Record the report, each finding's disposition, changed head, re-verification and any open gap
for the committer's pull request review. Under the draft grant the Lead pushes rework to the draft
itself and posts nothing without the committer. Otherwise ask separately whether to push the
rework to the draft and whether to post the review as a comment.
Record those decisions and dispositions in the plan and specification. For approved publication,
record the local review follow-up decision before pushing the selected commits. Check the remote draft head after
an approved push. If draft publication kept the item local, keep the report, dispositions, updated body and branch
local at review follow-up. A first publication would require a new explicit draft publication decision.

When a reviewed item is the parent of a stacked item and its head changed, restack the child
locally, review the new parent-to-child diff and have the child's affected checks rerun before its
evidence is used. A restack, sync or submit that can push needs separate approval for review follow-up.

An unanswered choice authorizes no publication. After the committer closes review, mark the item
`review-closed` and move to the next ready item. When no ready item remains, or the run stops,
continue with `process/09-closeout.md`. The committer retains approval and merge authority.
