# Review, rework and close the item

After C5, mark the item `in-review` and start a fresh PR reviewer using `guides/roles.md` and
`templates/handoff-prompt.md`. The reviewer must be a different agent from the implementer. Send
the draft or the local branch and saved body, base and head, greenlit specification, original
findings and checks. Read the returned report. Confirm the review left the working changes intact.

Send actionable findings to the implementer for local rework. Fix `blocking` and `should fix`
findings within the contract and rerun the affected checks. Send any contract change to the
committer through C4 in `process/05-implement.md`. Carry notes forward with their dispositions.
When rework needs another review, provide the reviewer with the updated head and evidence. Stop
after two review rounds and ask the committer how to handle unresolved findings.

## C6 review disposition

Show the report, each finding's disposition, changed head, re-verification and any open gap. Ask
separately whether to push the rework to the draft and whether to post the review as a comment.
Record those decisions and dispositions in the plan and specification. For approved publication,
record the local C6 decision before pushing the selected commits. Check the remote draft head after
an approved push. If C5 kept the item local, keep the report, dispositions, updated body and branch
local at C6. A first publication would require a new explicit C5 decision.

An unanswered choice authorizes no publication. After the committer closes review, mark the item
`review-closed` and move to the next ready item. The committer retains approval and merge authority.
