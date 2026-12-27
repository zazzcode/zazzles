---
name: pr-review-fix-loop
description: "Lead or resume a zazzles draft through independent review passes, fixes and verification. Only this loop marks a verified draft Ready for review. Use it after opening each draft, including each PR in a stack. Use pr-builder for the title and body, pr-review for one review, or pr-fix-findings for one set of findings."
---

# Review and fix a draft pull request

This skill coordinates. [pr-review](../pr-review/SKILL.md) makes the findings, [pr-fix-findings](../pr-fix-findings/SKILL.md)
resolves them, and the [PR process](../../../.zazz/standards/pr-process.md#review-passes-run-in-series) has the rules:
how many passes, who reviews, what blocks, and when a pull request is ready. If this text and that standard differ, the
standard wins.

| Role | Who | Does |
|---|---|---|
| Lead | Opener or designated session | Starts each pass, verifies the outcome and alone marks the draft ready in [Ready](#ready) |
| Reviewer | A different, fresh subagent for every pass | Reviews the whole change, checks earlier fixes and reports findings. Never writes or fixes the change |
| Fixer | The author or another agent outside the review team | Resolves findings, tests, pushes and posts the outcome |

Choose the models from [models for each role](../../../.zazz/standards/project-preferences.md#models-for-each-role), unless
the owner named others for the current work. Pass each model explicitly and show it, as
[AGENTS.md](../../../AGENTS.md#delegated-agents) says. A loop that does not close is difficult work: there the lead may call
in the reserved model of that table. A loop does not close when the review limit or repeated-finding condition in the
[decision table](#decide-what-comes-next) applies.

## Start

- Start in the same session once GitHub confirms the draft. Each PR has **one active lead**. At handoff,
  explicitly transfer the PR, current step and holds. The outgoing lead stops acting on it.
- An agent that opened a draft for a lead returns the pull request and its checkout to the lead at once. If its brief says that
  it leads the passes, it is the lead of this loop instead. Everything for the owner, and the choice of a reserved model,
  goes through the one who gave the brief.
- A lead that cannot start a fresh agent does not review its own change. It returns the draft to the one who gave the brief,
  or tells the owner that a reviewer session is needed, and says which pass is due.
- Confirm repository, number, draft state, head branch and base first. If it is not clear whether a draft was created, look on
  GitHub before you create another.
- In a stack, finish the review of one pull request before the next is built on it. If several drafts exist already, go from
  the bottom up, each against its own parent.
- An edited description, a pushed fix or a comment does not start a second loop. A review that the lead or the
  owner asks for outside the series is posted like a pass. If it finds something that needs a change, it counts as a pass
  from then on, before any fix, with the same limits. A clean outside review adds no pass. Self-review or partial
  feedback cannot substitute for an independent pass. Stop when the owner says to pause.
- Put known holds in the opening PR body. Record a hold as soon as it arises, before pausing. Post a public-safe
  note on the PR for each new owner hold.
  Keep private reasons out. Record each release there too. If posting fails, save it in the handoff and report the gap.
- Without a pull request, use [pr-review](../pr-review/SKILL.md) for a local diff.
- The loop covers PR comments, pushes to its own branch and the final [Ready](#ready) step. Never widen scope, approve,
  merge, force-push or publish anything else.

## Resume

1. Check worktree, branch, identity and remote as [AGENTS.md](../../../AGENTS.md#worktree-location) says. The head on GitHub must match
   the checkout. If the checkout is ahead only by commits or changes that belong to the open pass, check them against its
   findings and go on from there. Discard nothing. For any other difference stop and say what differs. Never switch a checkout
   that another session uses.
2. Read the PR body, conversation, reviews, inline threads and checks, all pages. Match each pass to its head commit, findings,
   outcomes, fix commits and evidence. An owner's choice counts when it is posted on the pull request or the owner says it in
   this session. Check posted holds and the handoff. Only the owner can release an owner hold. Removing a note
   does not release it. Check [workflow evidence](#workflow-evidence) even on a GitHub-only restart.
3. Resume the first unfinished step. Keep the number of an interrupted pass. Count it once, only when complete.
   If a pushed fix lacks its comment, check the commit and post the comment. Do not push again. If the transition to
   Ready may already have happened, confirm it on GitHub before doing anything else.
4. If something cannot be posted or pushed, keep the exact text, and say what is missing. A prepared comment is not a posted
   one. After an unclear result read GitHub again before you retry.

## One pass

1. **Pin.** Record the pass number and the base and head commits. Close the previous pass first.
2. **Review.** Start a **new reviewer subagent for this pass**, even if the head is unchanged or the session restarted.
   Never reuse a prior reviewer or anyone who wrote or fixed the change. Give it the [brief](#reviewer-brief), a unique
   public role label and the contract. If there is no contract, use the stated purpose of the PR.
   If even the purpose is missing, report that gap. Never count a pass without both Standards and Spec.
   Return incomplete work to that reviewer for the missing axis,
   evidence or criteria table. If unavailable, have a fresh reviewer redo the whole unfinished pass under the same number.
3. **Findings on the pull request.** The reviewer posts them, or the lead posts them unchanged.
   Include reviewer label, model and both commits.
4. **Fix.** Before any fix check [all holds](#decide-what-comes-next), including the attempt and review
   limits and repeated findings. Once the applicable checks permit a fix, the fixer uses
   `pr-fix-findings`: reproduce, fix with a failing test first, run the checks, push normally. It checks base and head
   before it writes, and stops if they moved unexpectedly. Rejected findings go to the owner, and
   extensions become issues, as that skill says.
5. **Outcome on the pull request.** For every finding: fix or rejection, commit, evidence. A `[sand]` that stays gets its
   reason. End with one line for each pass so far: head commit and counts by size.
6. **Decide** with the table below.

### Reviewer brief

```markdown
Review pass <N> of <pull request>, base <commit>, head <commit>. Checkout: <path>, read only for you.
Contract: <specification or issue>. Approved changes to it: <...>. Earlier findings and outcomes: on the pull request.

- Use the skill `pr-review` with both axes, Standards and Spec.
- Check in the code that each earlier finding is really fixed. A reply is not evidence.
- Then review what changed since the last pass, and the whole pull request for what earlier passes missed.
- List every requirement and acceptance criterion that this pull request owns. For each one name the code and the test or
  other observation that shows it, and whether you ran it. Look at negative cases. Do not relax a criterion to fit the code.
- Tell missing evidence apart from a shown failure. Say whether the approach is right, not only the code.
- Change nothing, approve nothing and mark nothing ready.
- Pass an explicit model to every agent that you start, and begin its description with that model.
- <You post the findings on the pull request | Return them, the lead posts them>. The text is
  public: no local paths, secrets or private notes.

Return: findings by size, the state of earlier findings, the table of criteria, the checks you ran, what you could not check,
your exact model and that of every agent you started.
```

### Comment on the pull request

The example is invented.

```text
Pass 1 · reviewer review-1 · <model> · base A · reviewed B
Standards: no findings. Spec: one [rock].
[rock] tasks/update.go:42 - an expired lease still allows an update.
Why: a worker that lost its task can overwrite the work of the new one.
Criterion 1, a current lease is accepted: update handler, TestValidLease, passed on B.
Criterion 2, an expired lease is refused: not met, see the finding.

Outcome of pass 1 · fixer <model> · head C
[rock] fixed in C: the lease is checked inside the transaction. TestExpiredLease failed on B and passes on C.
Pass 1: B - 0 boulders, 1 rock, 0 pebbles, 0 sand.
Next: pass 2 checks C, then reviews the whole change.
```

## Decide what comes next

Check each hold independently before applying the decision table, including on resume.
The [PR process](../../../.zazz/standards/pr-process.md#review-passes-run-in-series) defines review
limits and what counts as a change.

- **Implementation attempts.** If a Zazzles bug exhausted its [attempts](../../../.zazz/standards/pr-process.md#bug-fixes)
  and still needs a fix, post the issue handoff. Further fixes need owner direction. A verification
  pass alone consumes no attempt.
- **Review limit.** If a blocker remains on the last allowed pass or a further required pass would
  exceed the limit, post the open findings, impact and proposal on the PR. Offer a split,
  simplification or a further fix and review. Tell the owner and wait for their decision on
  that PR. Leave final-pass `[sand]` unchanged.
- **Repeated finding.** When a third pass finds another variant of the same problem, post a
  change of approach before any fix. If it changes contract scope, ask the owner on the PR
  and wait for explicit agreement before proceeding.

When holds coincide, complete **all** applicable reports. For example, an unsuccessful third
attempt at the review limit requires both the issue handoff and the PR proposal to the owner.
Keep the draft and continue independent work. Verify the scope of each release on resume.
A decision about one limit does not lift another or waive a check for [Ready](#ready).

Once holds are resolved, take the first applicable action below. Recheck the limits before
starting another pass.

| Situation | Next step |
|---|---|
| A finding is neither fixed, nor rejected with evidence, nor waiting for the owner, or a comment, push or check is unfinished | Finish it. Do not start a pass |
| A finding that a halt condition of `pr-fix-findings` stopped waits for the owner | Resolve the other findings, then wait. The comment on the pull request is the question; if nobody answers, end with your report. No pass starts before the owner has answered and the finding is fixed or rejected |
| The pass led to a change, also for a `[pebble]` or a fixed `[sand]` | Another pass |
| Base or head moved | Recheck the diff, conflicts and evidence. Apply the PR process exceptions for integration merges. If the reviewed change differs outside those exceptions, run another pass. Otherwise update the pins and continue down the table |
| Fewer passes than the least number | Another pass, also when nothing was found |
| A rejected finding waits for the owner | Wait. The comment on the pull request is the question; if nobody answers, end with your report. An evidence-backed rejection allows an otherwise due pass, but blocks Ready until the owner agrees |
| None of these | Check readiness |

## Workflow evidence

For Zazzles bugs, verify the [issue updates](../../../.zazz/standards/pr-process.md#bug-fixes)
due at each pass and post the reviewed head and results on the issue before Ready. Read them
back. For all PRs check the [first-line alert](../../../.zazz/standards/pr-process.md#test-change-alert)
against the final diff and body. A proposal seeking permission can finish review without a
test edit. Only the decision sought by a proposal-only PR can remain pending on that PR at Ready.
Ready never grants permission to edit. Missing required evidence holds the draft.

On resume and before promotion, identify the workflow from the PR and handoff. Only PRs from
[zazzles-improvement-loop](../zazzles-improvement-loop/SKILL.md#8-finish) require phase 8 evidence. For those PRs,
require the coordinating lead's posted check against the **current base and head** branches and commits.
Any movement invalidates the earlier check, even when another review pass is unnecessary. Send the new comparison
back to the coordinator. Missing or uncertain evidence keeps the draft. Owner holds apply independently.

## Ready

Only the **lead completing this loop** changes draft status. Opening a PR, a standalone review or fix, and green CI
alone never authorize that change. Check each PR separately.

1. **Verify.** Confirm the last pass required no change, all findings and outcomes are posted, and each criterion has
   current evidence. Check every [condition for ready](../../../.zazz/standards/pr-process.md#review-before-stacking).
   Wait for running checks. A missing or failed required check, conflict, unresolved blocker or pending owner decision outside the proposal-only exception
   keeps the draft. Check [workflow evidence](#workflow-evidence) and owner holds. Report anything missing.
2. **Prepare.** Use `pr-builder` to bring the title, description, passes and checks up to date and remove draft notes.
   A routine summary update needs no pass. Fixing a finding about the description does.
3. **Recheck on GitHub.** Confirm the PR is open and still a draft. Check its base and head branches and commits,
   reviews, workflow evidence, owner holds, checks and conflicts again. Stop on closure or owner pause.
   On movement return to the [table](#decide-what-comes-next) and reverify. Never proceed on missing evidence
   or an unreleased hold. If already ready, skip the write and confirm the result as below.
4. **Mark Ready for review** on GitHub without asking again. Read back the open PR, base, head and draft flag.
   Report success only for the verified comparison with `isDraft: false`. If it moved, report the mismatch and reassess.
   If unclear, read GitHub before retrying. If still in draft, keep the description accurate and report the block.
5. **Report** the link and confirmed state, pass counts and comment links, head, evidence, checks, models and gaps.
   Approval and merge belong to the owner.

## Only in zazzles

The rules for passes, models, ready and worktrees are links to `.zazz/standards/` and `AGENTS.md` of this repository. To use
the skill elsewhere, replace these links. The repository is public, so no comment has local paths,
secrets or private notes. The steps, the reviewer brief and the comment form are general.
