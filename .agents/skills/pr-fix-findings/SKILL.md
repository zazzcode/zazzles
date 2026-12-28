---
name: pr-fix-findings
description: "Verify, fix or challenge existing PR feedback as the author or a non-reviewing fixer. Choose a solution, test it and post a separate response. Use pr-review for one review and pr-review-fix-loop to coordinate passes."
---

# Fix the findings of a review

## Purpose and scope

Verify the review. Post one outcome comment per pass linking the original
review and covering every finding ID. Link a separate challenge comment
for disputed items that need the owner's decision.
The author or a non-reviewer can fix, choose an alternative or challenge
with evidence. Never review your own repair or decide a disputed rejection.

If you reviewed this PR independently, including either axis of any pass,
stop and return it to the lead for reassignment. This applies even when
asked directly to fix it. An author's self-check stays advisory.

Read the project's instructions, PR standard and contract when available.
Use their attempt and review limits, approval rules, test protections,
tracker and checks. Follow the [review loop](../pr-review-fix-loop/SKILL.md#project-rules)
defaults when no policy is defined. Act only within the assigned authority.
Leave draft status unchanged and start no review yourself.

## Core rules

- **Verify before acting.** Confirm each finding against the current code, the specification and
  the standards it cites. A reviewer's patch, prototype or "verified" note is input. It is not
  evidence. Apply it only after its tests pass on the branch, and fix it when they do not.
- **Work on the PR's head branch only.** Resolve the head branch from the PR, not from the
  current checkout. Never commit to another branch. In a stacked lane, never commit to the parent
  or child branch, and never switch a checkout that another session is using.
- **Failing first.** For a behavior finding, add the reviewer's case, or your own, as a test.
  See it fail, then fix the code. A fix with no test that would have caught the finding is not
  done.
- **Keep the spec and docs in step.** When a fix changes what the code does, update any
  applicable test table and change log, and every user and architecture document that
  describes the behavior, in the same change.
- **Re-check evidence that depends on behavior.** A fix after recorded acceptance evidence, such
  as a sample scan or a judged run, can invalidate that evidence. Re-run the offline check and
  compare. Re-run a paid or live check only under the repository's standing authorization, or
  with the owner's word.
- **Challenge with reasons, never by silence.** Every finding gets a disposition.
- **Choose the solution.** Fix a verified in-scope defect without asking
  when authorized and no hold applies. Check a nearby case that must still
  work. For documentation show the old gap and verify the new text.
  Handle a scope change or conflict under [Halt conditions](#halt-conditions).
- **Close the pass before the next review.** Push authorized changes and post
  evidence. A pending evidence-backed rejection permits an otherwise due
  review but keeps the PR in draft. A halted finding blocks the next review.
- **Track recurring causes.** Link earlier IDs and state the assumption that
  failed. At the project's stop rule propose a different approach before
  further repairs. The owner decides changes to scope or acceptance.

## Dispositions

| Disposition | When | Record |
|---|---|---|
| Fixed | The finding holds | What changed, the test or check that proves it, the commit |
| Fixed differently | The finding holds and another solution fits better, even if both work | Why, commit, proof of the required result and an unaffected case |
| Left as sand | A `[sand]` finding: a preference that the reviewer could name no cost for | One line in the fix comment: which and why |
| Extension | A new capability beyond the contract | Give the lead the case, checked example, current and expected behavior and an approach. Record the issue link or pending action. |
| Recheck | Unexpected [changed comparison](../pr-review-fix-loop/SKILL.md#changed-comparison) | Keep the ID open with the reason for a fresh review |
| Held | A limit or owner decision blocks action | Record what remains and why |
| Challenged | Evidence contradicts the claim | Post the evidence separately for a human decision. An unverified claim alone is insufficient to reject it. |

No blocking finding can be deferred. Keep it open until verified fixed or
the human owner accepts the rejection. An agent who committed the change
cannot decide its own challenge.

## Where to work

Use the assigned checkout on the verified head. In a stack repair the
lowest owning branch. If it is another layer, hand it back to the lead.
Never switch, stash or reset a checkout in use. Follow local worktree rules.
A delegate never creates a checkout. If a higher branch occupies the lane,
only a lead authorized to use a temporary sibling may do so. Register it
with the shared repository, match checkout settings and rerun startup
checks. After a successful push preserve uncommitted and ignored work before
using the project's removal command and confirming removal. Otherwise stop
and report the conflict. Never alter an active upper checkout. Tell its
owner about overlapping files. When free, the lead carries lower fixes
upward by merging and reruns affected gates. Never force-push.

## Workflow

1. **Collect.** Read all reviews, comments and inline threads. For a loop
   confirm the standalone review is visible and matches the pass, reviewer,
   base and head before any edits. Missing or uncertain publication returns
   to the lead. Preserve each ID, size and location. For unnumbered feedback
   use the original link and assign a stable number within it.
2. **Locate.** Verify the PR's head branch, the base branch and the checkout you will edit, using
   the project instructions. Recheck both pins before edits and pushing. Stop on
   unexpected movement and return to the lead for Recheck. For a stack, identify branches above the head and overlapping files.
3. **Triage.** Check limits, holds and permissions. Verify each finding and
   assign a disposition. If only proof is missing, supply it or report the gap.
   At the cap record blockers as held and leave sand with reasons. Make no
   edits or pushes. Document any challenges as in step 6, then do steps 8–9.
   On earlier passes also reply for sand alone, skipping edits and pushes.
   A different solution must meet the original requirement.

4. **Implement.** One logical change per commit, following project rules.
   New tests and goldens go with the code they cover. For repairs, preserve existing
   tests and check project approval and PR warning rules. A review finding
   cannot grant permission to edit a test. Format only the files you changed.
5. **Verify.** Run the checks specified by the project or contract. Re-check
   any acceptance evidence the fix may affect. Confirm that only the intended golden rows changed.
6. **Discuss challenges with the owner.** Fixed findings need no discussion. For each challenged
   finding, start a dialog with the owner before you close it. In one message, give the finding,
   your challenge and its evidence, the alternative (making the fix, and what that would cost), and
   your recommendation. The owner may accept the challenge, ask for the fix, or redirect you. Fix
   anything the owner sends back, and then go through steps 4 and 5 again. Record each item's final
   outcome, and who decided it, in a reply linked to the original challenge. If the owner is unavailable, publish the
   fixes and post the challenge comment with each item marked as awaiting the owner's decision.
7. **Publish.** Re-verify the branch, the Git identity and authentication. Then push the head
   branch only. Edit the PR title or body when a finding is about them.
8. **Reply on the PR.** Post one new outcome comment linking the untouched review.
   Name the fixer, model, reviewed head and resulting head. For each ID include
   size, location, disposition, evidence and commit if changed. Explain any
   alternative and any sand left in place. The lead files required extension
   issues from your proposed texts and supplies their links. Link a separate
   challenge comment for disputed items. End with the reviewed head and counts
   by size per pass. Confirm publication. If uncertain, read back before retrying.
   Never repeat a push just to replace a missing reply.
9. **Hand over.** Report the head, holds, owner decisions and effect on upper
   branches. A change or an unmet project minimum requires another independent
   pass. At the cap the lead asks the owner at the [checkpoint](../pr-review-fix-loop/SKILL.md#decide-what-comes-next)
   even when no repairs remain. Wait for a recorded decision before resuming.

## Output

The durable record is the linked review and outcome plus any challenge
and owner response. For example, if the disputed export already reads
back correctly, show the reader, input and actual result. Explain the
compatibility risk of changing it and ask the owner whether the contract
requires another reader. Keep the challenge pending until they decide.

## Halt conditions

Challenges go through the dialog in step 6. The situations below need an answer before the
affected work goes on, so raise each one as soon as it appears: post the question on the pull request with the finding that it
holds, resolve the other findings, and if nobody answers, end with your report. Stop that finding and ask the owner when:

- the fix needs a paid or live run that no standing authorization covers;
- the only way to do the work is to switch a checkout another session is using;
- implementing a finding would change scope that the specification or an owner decision fixed;
- the feedback and the specification, or two findings, contradict each other.
