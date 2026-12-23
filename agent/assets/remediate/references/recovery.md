# Resume safely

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
