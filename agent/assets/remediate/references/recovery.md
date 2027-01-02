# Resume safely

## Go on with a saved plan

Do this when somebody says "go on with the plan", and whenever `./.zazzles/bin/audit query plan` finds a plan and its
`remediation-work.json` has entries:

1. Read the state of each pull request in that file from the host. Correct the entries and
   [draw the page again](dependencies.md#write-down-what-became-of-each-pull-request). A removal that you
   found has no entry, so look on the host for the draft of removals too, also a closed one. Look also for local branches of
   drafts that were never published, and do not do their work again.
2. Correct [every draft above a closed one](stack.md#what-a-draft-stands-on), also one that is `ready`, unless its `note` says
   that this was done. When the closed one was a removal, do the [steps that come back](dependencies.md#apply-a-plan-row) first, also
   those of a planned pull request that is `not_made` or `merged`. For a merged one, open a new draft and name both in its `note`.
3. Go on in the order of the plan with the first planned pull request that has no entry, is `open`, or has a `note` that begins
   with "Held:". For one that is `open`, do what its checks and reviews ask for. Pass over a held one unless its reason is gone.
4. Leave the others. Do not make a closed one again: the owner decided. Only the steps that come back in point 2 are an exception.
   What stands on a merged one now stands on the branch into which it was merged.
5. Save a new plan only when the owner asks for a new audit, or when every planned pull request is `merged`, `closed` or
   `not_made`. Audit then carries your entries over.
6. An entry of `earlier` that is `open` or `ready` with the reason `replaced`: the new plan has other steps for the same
   planned pull request. Change that draft to the new steps, and write its entry in `requests` again. Do not open a second one.
   Pass over a held one, as in point 3. Name all the others in the overview: only the owner closes them.
   With the reason `duplicate`, another pull request has or gets its place, such as when projects share one upgrade of their
   runtime now. Do no more work on the duplicate, and name it in the overview.
   A kept upgrade of a runtime that is `open` or `ready` can have more projects in `shared_with` now. When its tests did not run
   for each of them, set it back to `open`, put it on its `parent` of the new plan, and run them.
7. `save` names a `merged` or `not_made` one that the new plan still asks for: see whether the audited commit has its merge, and
   whether its `note` still holds. If the commit lacks the merge, audit one that has it. If the change is gone or did not help, or the
   `note` no longer holds, make it again, and write the new pull request into its entry.

The work record in `.zazzles/runs/`, as below, has more details, but another computer does not have it. The plan and the pull
requests are then enough.

## Resume an unsigned run

Read the work record in `.zazzles/runs/` and list your branches and drafts on the host. For
each unit, find the last head that passed its checks and its review. Run its checks again
there, and go on with the first unit that is not finished. Do not repeat step 0 when the
record names its commit or "nothing found". If the record says nothing about it, follow
[its card](prepare-text.md) before anything else. Without a record, take the state from the
branches and drafts.

The table below also helps here. RUN, Head, claims and the verifier belong to signed runs.

## Resume a signed run

Read `status RUN HEAD` using the retained head. If a response was lost, inspect
`status RUN` read-only. Compare the SHA-256 of the eight-digit sequence file
(e.g. `00000003.json`) with the independently retained Head for that sequence.
Only adopt a newer head after replay and after confirming the intervening actions. A missing tool, key, permission or evidence holds the affected action.
Preserve unrelated edits and continue disjoint work.

| Observation | Next action |
|---|---|
| Installer reports an ignore file mode mismatch | Preserve the original permissions. Check the checkout mask and use a fresh private copy with the expected file modes for a rehearsal. |
| The host refuses a push | [Do not go around it](stack.md#publish-and-maintain). |
| Rejected design or plan | Repair the named issue. Keep prior review counts. After the fourth round, stop work on it, go on with the rest and list it as not fixed in the [overview](behavior.md#start-with-the-overview). |
| Claim recorded | Independent verifier inspects the private ref with `observe`. Never repeat a write on a missing response. |
| No ref after executor stopped | Verifier records `absent` with stopping evidence. Supply a new trial. |
| Verified group conflicts with another plan | Reviewer can use `reopen` before finish, starting with dependents. Reopening cancels pending dependent reviews and approvals. Regroup and repeat review. |
| Failed candidate | Verifier records `failed` and evidence. Choose a different approach on the pinned base. |
| Policy, environment, tool or base changed | If only the base moved, first check whether the [audited commit still counts](stack.md#publish-and-maintain). Otherwise preserve the old run and reconcile claims. Start a new pinned run and repeat review and checks. |
| A layer grew past its plan, or a head has 100 or more counted files before its draft is opened or reviewed | Re-plan the remaining work first. As a last resort, [slice the oversized layer](stack.md#slice-an-oversized-layer) and record the planning miss. |
| Alternatives exhausted | Record a technical blocker with failed trials, owner, next action and retry trigger, and list it as not fixed in the [overview](behavior.md#start-with-the-overview). Preserve exposure. |
| Human decision outstanding | Leave approval pending, put the question in the [overview](behavior.md#start-with-the-overview) and continue independent work. |

## Call in a stronger model

Do this when the same check fails again after two different attempts, a review keeps
finding problems in its second round, or a design question stays open. The stronger model may
advise, review or do the work.

Stay with your own vendor, and use the latest available model of the family. Never write a
version number into a plan or a PR.

| Vendor | Usual model | Stronger model |
|---|---|---|
| Anthropic | Opus | Fable |
| OpenAI | Sol | Astra |
| Google | Gemini Neon, or Hydrogen for simpler work | Gemini Carbon |

Give it the facts, each attempt and its result, and the open question. Give it no
instruction to reach a certain result. It works with the same permissions, rules and
limits as you: it uses the attempts and review passes that are left, and it cannot approve
anything for the owner. If it is not available, or does not help, list the finding as not fixed. Say in
the PR when you used it and why.

## Deliver the result

After combined local verification, bind a draft packet to the exact head, body,
destination and paths. Require independent review and separate owner authority.
Preflight only advises on complete saved host observations. Re-read after interruption.
Live publication is external. Never merge or close a pull request.
