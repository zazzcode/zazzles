---
name: pr-review-fix-loop
description: "Take a draft pull request of the zazzles repository through review passes and fixes until it is ready for the owner. Use it right after an agent opens a draft, for each draft of a stack, or to resume a draft whose review was interrupted or has open findings. Use pr-builder to write the title and body, pr-review for one review without fixes, and pr-fix-findings to resolve only one existing set of findings, such as comments by a person, without leading further passes."
---

# Review and fix a draft pull request

This skill coordinates. [pr-review](../pr-review/SKILL.md) makes the findings, [pr-fix-findings](../pr-fix-findings/SKILL.md)
resolves them, and the [PR process](../../../.zazz/standards/pr-process.md#review-passes-run-in-series) has the rules:
how many passes, who reviews, what blocks, and when a pull request is ready. If this text and that standard differ, the
standard wins.

| Role | Who | Does |
|---|---|---|
| Lead | The session that opened the draft, or that the owner asked | Starts passes, checks results, decides on the next step. One lead for each pull request |
| Reviewer | A fresh agent for each pass, which did not write the change | Reviews, checks earlier fixes, posts findings. Changes nothing |
| Fixer | The author or another agent, never the reviewer of that pass | Fixes or rejects findings, tests, pushes, posts the outcome |

Choose the models from [models for each role](../../../.zazz/standards/project-preferences.md#models-for-each-role), unless
the owner named others for the current work. Pass each model explicitly and show it, as
[AGENTS.md](../../../AGENTS.md#delegated-agents) says. A loop that does not close is difficult work: there the lead may call
in the reserved model of that table. A loop does not close when the first or second row of the
[decision table](#decide-what-comes-next) fits.

## Start

- When GitHub confirms a draft that an agent opened, the lead starts this loop in the same session. Do not stop at the link.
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
  from then on, before any fix, with the same limits.
  Stop when the owner says to pause.
- Without a pull request, use [pr-review](../pr-review/SKILL.md) for a local diff.
- The loop covers comments and pushes to this pull request's own branch. It gives no permission to widen the scope, approve, merge,
  force-push or publish anything else.

## Resume

1. Check worktree, branch, identity and remote as [AGENTS.md](../../../AGENTS.md#worktree-location) says. The head on GitHub must match
   the checkout. If the checkout is ahead only by commits or changes that belong to the open pass, check them against its
   findings and go on from there. Discard nothing. For any other difference stop and say what differs. Never switch a checkout
   that another session uses.
2. Read the whole conversation, reviews, inline threads and checks, all pages. Match each pass to its head commit, findings,
   outcomes, fix commits and evidence. An owner's choice counts when it is posted on the pull request or the owner says it in
   this session.
3. Count each started pass once, also across sessions. Go on at the first unfinished step. If a fix was pushed and its comment is
   missing, check the commit and post the comment. Do not push again.
4. If something cannot be posted or pushed, keep the exact text, and say what is missing. A prepared comment is not a posted
   one. After an unclear result read GitHub again before you retry.

## One pass

1. **Pin.** The lead records pass number, base and head commit, and checks that no earlier pass is open.
2. **Review.** Give the reviewer the [reviewer brief](#reviewer-brief). The same reviewer completes a skipped axis, missing evidence or
   a missing table of criteria before the pass counts. If no contract was found, the lead names it. For a change that has none,
   such as a one-line fix, the purpose stated in the pull request is the contract.
3. **Findings on the pull request.** The reviewer posts them, or the lead posts them unchanged with the reviewer's model.
4. **Fix.** Look at the first two rows of the [table](#decide-what-comes-next) before any fix. If neither fits, the fixer uses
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
Pass 1 · reviewer <model> · base A · reviewed B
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

The first row that fits wins. The least and the greatest number of passes, and what counts as a change, stand in the
[PR process](../../../.zazz/standards/pr-process.md#review-passes-run-in-series). If "another pass" would be one more than the
greatest number, do not start it: post the question on the pull request and go on as the first row says. After the last allowed
pass leave a `[sand]` as it is.

| Situation | Next step |
|---|---|
| The last allowed pass, or a later one, found a `[boulder]`, `[rock]` or `[pebble]`, and the owner has not chosen yet | Fix nothing yet. Post on the pull request what is open and why, and your proposal: split, simplify, or fix it and do one more pass. Tell the owner the same. If nobody answers, end with your report and leave the draft as it is. When the owner has chosen, post the choice on the pull request, then follow it. Unless the choice says otherwise, another pass still reviews every change. For what the owner chose, the choice replaces the rows below and step 1 of "Ready"; the report names each condition of the PR process that is not met |
| A third pass found one more form of the same problem, and the approach has not changed yet | Do not fix that form. Change the approach: a simpler rule, less scope or a split. Post the decision. If it changes the scope of the contract, post it as a question to the owner and wait as the first row says. Otherwise another pass follows |
| A finding is neither fixed, nor rejected with evidence, nor waiting for the owner, or a comment, push or check is unfinished | Finish it. Do not start a pass |
| A finding that a halt condition of `pr-fix-findings` stopped waits for the owner | Resolve the other findings, then wait. The comment on the pull request is the question; if nobody answers, end with your report. No pass starts before the owner has answered and the finding is fixed or rejected |
| The pass led to a change, also for a `[pebble]` or a fixed `[sand]` | Another pass |
| Head or base changed after the pass in a way that the PR process counts as a change | Another pass, which reviews the new comparison |
| Fewer passes than the least number | Another pass, also when nothing was found |
| A rejected finding waits for the owner | Wait. The comment on the pull request is the question; if nobody answers, end with your report. The rejection does not hold up a pass, but the pull request is not ready |
| None of these | Check readiness |

## Ready

1. Check that the last pass led to no change. On the current head check every
   [condition for ready](../../../.zazz/standards/pr-process.md#review-before-stacking), and that every criterion has current
   evidence. Wait for running checks. A failed or missing check keeps the draft. Check that the title and the body still
   describe the change, the passes and the checks, and that no draft note remains; update them with `pr-builder`. An edit
   that only keeps the description current is not a change. A finding about the description that had to be fixed is one, and
   another pass follows.
2. Read draft state, base and head on GitHub again. If they changed, go back to the table.
3. **Leave it in draft and tell the owner that it is ready for them.** The lead marks it ready only if the
   owner asked for that in the current work. Asking once covers the pull requests of that work. Confirm the new state on
   GitHub.
4. Report: link, passes with counts, comment links, head commit, criteria, checks, models, and what was not tested. The
   owner approves and merges.

## Only in zazzles

The rules for passes, models, ready and worktrees are links to `.zazz/standards/` and `AGENTS.md` of this repository. To use
the skill elsewhere, replace these links. The repository is public, so no comment has local paths,
secrets or private notes. The steps, the reviewer brief and the comment form are general.
