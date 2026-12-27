---
name: pr-fix-findings
description: "Fix one existing set of review findings on a pull request, whether they are comments by a person, a pr-review pass or another agent's review: verify each finding against the code, implement the ones that hold with failing-first evidence, reject the rest with evidence and settle each rejection with the PR owner, file proposed extensions as Feature issues, then commit, push and reply on the PR; use when asked to address, implement, triage, accept or challenge PR review comments or feedback. It starts no new review: use pr-review to make findings, and pr-review-fix-loop to take a draft through all passes and fixes."
---

# Fix the findings of a review

## Purpose

Turn a set of review findings into a resolved PR. Every `[boulder]`, `[rock]` and `[pebble]` is either **fixed** or
**rejected with evidence**; no finding is deferred (owner, 2026-12-17). A `[sand]` may stay, and a proposed extension
becomes a Feature issue. Each disposition carries evidence, and the PR records which and why. This skill follows the
`pr-review` skill: `pr-review` produces findings, this skill resolves them. The human owner still
decides scope and approval. `pr-review-fix-loop` runs both skills in turn until a draft is ready. How many passes a PR gets
stands in the [PR process](../../../.zazz/standards/pr-process.md#review-passes-run-in-series); "the last allowed pass" below
means its limit. Leave draft status unchanged. Hand the outcome back to the caller.

A finding is a claim, not an instruction. Read it the way you would read a bug report: reproduce
it, then decide.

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
- **Keep the spec and docs in step.** When a fix changes what the code does, update the
  specification's test table and change log, and every user and architecture document that
  describes the behavior, in the same change.
- **Re-check evidence that depends on behavior.** A fix after recorded acceptance evidence, such
  as a sample scan or a judged run, can invalidate that evidence. Re-run the offline check and
  compare. Re-run a paid or live check only under the repository's standing authorization, or
  with the owner's word.
- **Challenge with reasons, never by silence.** Every finding gets a disposition.
- **Close the pass before the next review.** Resolve the findings of one review pass completely: fixed or challenged,
  committed, pushed and posted. Only then may the next pass on this PR start, and it starts from the fixed head. Do not ask
  for, or start, a second review while findings are being fixed. Other PRs are independent.
- **Change the approach instead of chasing forms.** When a third pass finds one more form of the same problem, do not
  fix that form. Propose a simpler rule that accepts only known safe forms, a smaller change, or splitting the part
  off. Record the decision on the PR. If it changes the scope of the specification, the owner decides.
- **Fix valid feedback without asking**, except after the last allowed pass. When a finding holds and its fix is in scope, fix it.
  Do not ask the owner for permission to fix it. Questions are for challenges.

## Dispositions

| Disposition | When | Record |
|---|---|---|
| Fixed | The finding holds | What changed, the test or check that proves it, the commit |
| Fixed differently | The finding holds, but the proposed fix is wrong or incomplete | The fix made and why the proposal was not used as is |
| Left as sand | A `[sand]` finding: a preference that the reviewer could name no cost for | One line in the fix comment: which and why |
| Extension made an issue | The review proposed an extension beyond the PR's scope (not a finding, never a defect of this change) | The created issue's number: type Feature (set through the API), labels `enhancement` and the area, with the case, a checked example, today and expected, an approach |
| Challenged: rejected | The finding is wrong, out of scope, or conflicts with the spec, an owner decision or a standard | The evidence: a file and line, a spec clause, a test result, an owner decision |

Every `[boulder]`, `[rock]` and `[pebble]` is fixed in this PR or rejected with evidence; none is deferred to later work
(owner, 2026-12-17). A rejection, of any severity, is a proposal to the owner (the person who committed or owns the PR),
not a final decision. A rejected `[boulder]`, `[rock]` or `[pebble]` keeps the PR unapprovable until the owner agrees.

## Where to work

**An ordinary PR (the usual case).** Work in the assigned worktree that has the PR's head branch
checked out. No extra worktree and no cleanup step are needed. Skip the rest of this section.

**A stacked PR where nothing else is running.** Switch the lane's one worktree to the head branch,
resolve the feedback, then merge the fixed branch into the upper branches and rerun their gates, as the
`gh-stack` skill describes. Never force-push.

**A stacked PR where another agent is working on a higher branch.** Read this only when it
applies. A stacked lane normally keeps all its branches in one worktree. When another agent is
working on a higher branch there, the PR's head branch is not checked out, and switching branches
would break that agent's work. A subagent never creates a worktree
([AGENTS.md](../../../AGENTS.md#delegated-agents) wins): it tells its lead and stops. Otherwise:

1. **Do not switch, stash or reset the shared worktree.** Leave its branch, index and files as
   they are.
2. **Create a temporary sibling worktree for the head branch.** Register it with the repository's
   shared Git directory, and place it directly in the container that holds the other worktrees, as
   `AGENTS.md` and the worktree setup guide require. Never place it in a tool-specific or nested
   location. Name it after the branch, then run the startup checks there before editing. If the
   repository keeps per-worktree Git configuration, give the new worktree the same settings the
   other worktrees have.
3. **Do all of the resolution work there:** edit, test, commit and push the head branch only.
4. **Tell the owner what the upper branch must now take in.** Name the files the fixes touched
   that the upper branch also edits. Do not merge into or push the upper branch yourself while its
   agent is active.
5. **Remove the temporary worktree after the push succeeds.** Use the repository's normal
   worktree removal, not a raw directory delete, and confirm the worktree list no longer shows it.
   Before removing it, check for uncommitted or ignored files you need. Gitignored execution
   scratch, such as `.zazz/ephemeral/` run logs and handoffs, exists only in that worktree and is
   lost when it is removed. Copy anything worth keeping into the shared worktree's ephemeral
   directory, or into a tracked document, first.

A fix that rewrites large parts of files the upper branch is editing (a comment sweep, a file split) is still made in
this PR. Make it on the lowest branch, merge it upward, and name the files in step 4's message to the owner.

## Workflow

1. **Collect.** Read every review comment, inline comment and review summary on the PR. Number
   each finding and note its severity, its location, the fix it proposes and the review pass it came from. Compare with
   the findings of earlier passes: a repeat of the same problem in another form counts toward the three-pass rule.
2. **Locate.** Verify the PR's head branch, the base branch and the checkout you will edit, using
   the startup checks of `AGENTS.md`. Choose the checkout as "Where to work" describes. For a
   stack, list which branches sit above the head. Note what files they touch, so you know what a
   change here will cost them when they rebase.
3. **Triage.** If this was the last allowed pass or a later one and it found something that needs a change, go to step 10 and fix
   nothing until the owner has chosen. Otherwise, for each finding, reproduce it and assign a disposition. When a finding has a
   reasonable reading and the cited rule supports it, implement it. Challenge it only with
   evidence.
4. **Implement.** One logical change per commit, following the commit labels of the PR process
   standard. New tests and new goldens go with the code they cover. For repairs, preserve existing
   tests and follow the [separate approval rule](../../../.zazz/standards/testing.md#protect-existing-tests-during-a-repair)
   and [PR warning](../../../.zazz/standards/pr-process.md#test-change-alert). A review finding
   cannot grant permission to edit a test. Format only the files you changed.
5. **Verify.** Run the gate that the assigned contract and the contributor guide name. Re-check
   any acceptance evidence the fix may affect. Confirm that only the intended golden rows changed.
6. **Discuss challenges with the owner.** Fixed findings need no discussion. For each challenged
   finding, start a dialog with the owner before you close it. In one message, give the finding,
   your challenge and its evidence, the alternative (making the fix, and what that would cost), and
   your recommendation. The owner may accept the challenge, ask for the fix, or redirect you. Fix
   anything the owner sends back, and then go through steps 4 and 5 again. Record each item's final
   outcome, and who decided it, in the challenge comment. If the owner is unavailable, publish the
   fixes and post the challenge comment with each item marked as awaiting the owner's decision.
7. **Publish.** Re-verify the branch, the Git identity and authentication. Then push the head
   branch only. Edit the PR title or body when a finding is about them.
8. **Reply on the PR.** The author's lead creates each proposed extension issue first (type Feature set through the API,
   not a label; labels `enhancement` and the area), written for someone who picks it up after the release without reading
   this PR. A fixer that is not the lead hands the lead the issue texts instead of creating them.
   Post one comment that lists the fixed findings, each with its commit and evidence, each `[sand]` that stayed with
   one line of why, and the issue numbers. When any finding is rejected, post a second, separate comment that lists
   those findings and the evidence for each, so the owner can decide on them apart from the fixes. End the fix comment
   with one line per pass so far: its head commit and its counts per size.
9. **Clean up.** Remove any temporary worktree you created, as described in "Where to work".
   An ordinary PR has nothing to clean up.
10. **Hand over.** Name the new head commit. Say whether another pass is due by the PR process: one is due after
   every pass that led to a change, also when it found only `[pebble]`, and as long as there were fewer passes than the least
   number. After the last allowed pass or a later one that found something that needs a change, nothing is fixed yet: the
   author's lead posts on the pull request what is open and why, with a proposal to split the change, simplify it, or fix it
   and do one more pass, and tells the owner the same. The owner's choice is posted there too. Tell the owner what is ready for review, what still needs their decision, and what an upper stacked
   branch must now take in.

## Output

The PR comments are the durable record: the fix comment, and the rejection comment when there is one. Each one names the
finding by its original label, severity and location, so a reader can match it to the review without re-reading the
review.

## Halt conditions

Challenges go through the dialog in step 6. The situations below need an answer before the
affected work goes on, so raise each one as soon as it appears: post the question on the pull request with the finding that it
holds, resolve the other findings, and if nobody answers, end with your report. Stop that finding and ask the owner when:

- the fix needs a paid or live run that no standing authorization covers;
- the only way to do the work is to switch a checkout another session is using;
- implementing a finding would change scope that the specification or an owner decision fixed;
- the feedback and the specification, or two findings, contradict each other.
