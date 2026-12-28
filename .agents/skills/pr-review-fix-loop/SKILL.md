---
name: pr-review-fix-loop
description: "Lead or resume a draft through independent review passes, fixes and verification. Only this loop marks a verified draft Ready for review. Use it after opening each draft, including each PR in a stack. Use pr-builder for the title and body, pr-review for one review, or pr-fix-findings for one set of findings."
---

# Review and fix a draft pull request

Use the four sibling skills together. [pr-builder](../pr-builder/SKILL.md) prepares the draft,
[pr-review](../pr-review/SKILL.md) reports findings, [pr-fix-findings](../pr-fix-findings/SKILL.md)
answers them, and this skill coordinates. Copy the complete directories, including briefs and templates.
No other skill or documentation tree is required.

## Project rules

Read the project's instructions, PR standard and assigned contract when present.
Use its PR service. GitHub and its draft flag below illustrate the required operations.
Resolve the base, pass and attempt limits, required checks, authority to post and push,
tracker, test protections, models, workflow evidence and who can mark Ready.
Apply local requirements throughout, including on resume. Pass them to both axes and the fixer.
If a declared requirement is unavailable, report the gap and keep the draft.

With no project policy, use the PR base, stated purpose, repository checks and the
handoff below. Review until a fresh pass needs no change. Pause for owner direction
on repeated problems or uncertain scope. Leave promotion to the human unless explicitly
delegated. Never infer write access from a review request. Without a PR service,
return the prepared text and missing steps. A local review cannot count as posted.

| Role | Who | Does |
|---|---|---|
| Lead | Opener or designated session | Starts each pass, verifies the outcome and alone marks the draft ready in [Ready](#ready) |
| Reviewer | A different, fresh subagent for every pass | Reviews the whole change, checks earlier fixes and reports findings. Never writes or fixes the change |
| Fixer | The author or another agent outside the review team | Resolves findings, tests, pushes and posts the outcome |

Use the project's model choices and escalation rules. Identify each agent by role,
unique label and model. When supported, select models explicitly. A stalled loop
can warrant help within the project's permissions. Keep comments public-safe.

## Start

- Start in the same session once GitHub confirms the draft. Each PR has **one active lead**. At handoff,
  explicitly transfer the PR, current step and holds. The outgoing lead stops acting on it.
- An agent that opened a draft for a lead returns the pull request and its checkout to the lead at once. If its brief says that
  it leads the passes, it is the lead of this loop instead. Everything for the owner, and the choice of a reserved model,
  goes through the one who gave the brief.
- A lead that cannot start a fresh agent does not review its own change. It returns the draft to the one who gave the brief,
  or tells the owner that an independent reviewer subagent is needed, and says which pass is due.
- Confirm repository, number, draft state, head branch and base first. If it is not clear whether a draft was created, look on
  GitHub before you create another.
- In a stack, finish the review of one pull request before the next is built on it. If several drafts exist already, go from
  the bottom up, each against its own parent.
- An edited description, a pushed fix or a comment does not start a second loop. An independent review requested
  outside the series follows the same eligibility, scope and publication rules. If it finds something that needs a change, it counts as a pass
  from then on, before any fix, with the same limits. A clean outside review adds no pass. Self-review or partial
  feedback cannot substitute for an independent pass. Stop when the owner says to pause.
- Put known holds in the opening PR body. Record a hold as soon as it arises, before pausing. Post a public-safe
  note on the PR for each new owner hold.
  Keep private reasons out. Record each release there too. If posting fails, save it in the handoff and report the gap.
- Without a pull request, use [pr-review](../pr-review/SKILL.md) for a local diff.
- Within the assigned authority, the loop covers PR comments, pushes to its own branch and the final [Ready](#ready) step. Never widen scope, approve,
  merge, force-push or publish anything else.

## Resume

1. Check worktree, branch, identity and remote against the project instructions. The head on GitHub must match
   the checkout. If the checkout is ahead only by commits or changes that belong to the open pass, check them against its
   findings and go on from there. Discard nothing. For any other difference stop and say what differs. Never switch a checkout
   that another session uses.
2. Read the PR body, conversation, reviews, inline threads and checks, all pages. Recover each pass by number, reviewer team, review link,
   base, head, finding IDs, outcomes, fix commits and evidence. For older or human comments
   without IDs, use their links and original numbering. Never renumber published findings. An owner's choice counts when it is posted on the pull request or the owner says it in
   this session. Check posted holds and the handoff. Only the owner can release an owner hold. Removing a note
   does not release it. Check [workflow evidence](#workflow-evidence) even on a GitHub-only restart.
3. Resume the first unfinished step. Keep the number of an interrupted pass. Count it once, only when complete.
   If a pushed fix lacks its comment, check the commit and post the comment. Do not push again. If the transition to
   Ready may already have happened, confirm it on GitHub before doing anything else.
4. If something cannot be posted or pushed, keep the exact text, and say what is missing. A prepared comment is not a posted
   one. After an unclear result read GitHub again before you retry.

## One pass

1. **Pin.** Record the pass number and the base and head commits. Close the previous pass first.
2. **Review.** Start a fresh independent reviewer subagent with the [brief](#reviewer-brief)
   and a unique label. Exclude the lead, authors, fixers and every prior review team
   member from this pass, including any axis delegate. Use the contract or stated
   purpose. Without either, report the gap. Never count a pass missing Standards,
   Spec or the evidence table. Return incomplete work to that reviewer within the
   same pass. On restart or replacement redo an unfinished review under the same
   number with a fresh team. Resume a posted complete review at its next step.
3. **Publish before repair.** The reviewer posts one standalone comment or the lead
   relays it unchanged. Read it back. Confirm the PR, pass, reviewer, model, base,
   reviewed head and unique IDs. Keep lead decisions out of that comment. If the
   post failed or is uncertain, follow [Resume](#resume) before any fix.
4. **Assign the response.** Check [holds](#decide-what-comes-next) and recheck the
   pins. On movement recheck the diff and evidence before editing. If the
   comparison changed outside a project exception, record the stale review,
   carry open IDs forward and get a fresh review of the new comparison.
   Give the author or a different
   non-reviewing agent the review link, pins, contract, rules and earlier outcomes.
   Have them use `pr-fix-findings` to check claims, choose a remedy, show a
   failing test first for behavior changes, verify and push. No member of any
   review team for this PR can make repairs. The lead can act as fixer if eligible.
5. **Confirm a separate outcome.** Require a new comment linking the review and
   matching each ID to a disposition, evidence and any commit. Distinguish a
   verified fix from an open item or an owner decision. Link challenges
   separately for the owner. For a clean pass the lead posts a short no-change
   outcome. End with the reviewed head and counts by size for every pass so far.
   Verify both comments on the PR. A combined summary cannot replace them.
6. **Decide** with the table below.

### Reviewer brief

```markdown
Review pass <N> of <pull request>, base <commit>, head <commit>. Checkout: <path>, read only for you.
Contract: <specification or issue>. Approved changes to it: <...>. Earlier findings and outcomes: on the pull request.

- Use pr-review for Standards and Spec. Read the project's design principles and applicable PR rules.
- Verify prior outcomes by ID against the original requirement, including alternative fixes and pending challenges.
- Distinguish a failed fix, a new problem and changed scope. Link earlier IDs for a recurring assumption.
- Give the evidence and a check for success. Any proposed solution is optional. Keep preferences and extensions apart.
- Then review what changed since the last pass, and the whole pull request for what earlier passes missed.
- List every requirement and acceptance criterion that this pull request owns. For each one name the code and the test or
  other observation that shows it, and whether you ran it. Look at negative cases. Do not relax a criterion to fit the code.
- Tell missing evidence apart from a shown failure. Say whether the approach is right, not only the code.
- You and any delegates are read-only for this PR. Never implement fixes, approve or mark ready.
- Use only fresh eligible axis delegates. Report their labels and models.
- Follow project requirements for explicit model selection and agent labels.
- <You post the findings on the pull request | Return them, the lead posts them>. The text is
  public: no local paths, secrets or private notes.

Return: findings by size, the state of earlier findings, the table of criteria, the checks you ran, what you could not check,
your exact model and that of every agent you started.
```

### Comment on the pull request

These are two separate posts for a fictional PR. Replace the link, pins and models.
Keep earlier comments intact.

**Reviewer post**

```text
Pass 1 · reviewer R1 · <model> · base A · reviewed B
Standards — no findings. Spec — one [rock].
[rock] P1-Spec-1 exports.go:42 — a comma in a name splits a column.
Why: the two-column contract breaks for "Lee, Pat".
Check: read the export back. Expect two fields with the name intact.
Suggestion: quote every field.
Criterion | Evidence on B | Result
Two fields | Ran TestComma, got three | Fails
Plain names unchanged | Ran TestPlain, same bytes | Passes
Approach: use standard CSV quoting. No earlier findings or unchecked criteria.
Verdict: blocked by P1-Spec-1.
```

**Fixer post**

```text
Outcome of pass 1 · author as fixer · <model> · B to C · <review link>
P1-Spec-1 [rock] exports.go:42 — Fixed differently in C. The shared writer
quotes only when needed. TestComma failed on B and passes on C.
TestPlain confirms byte-identical plain rows on both. Required checks passed.
Next review checks C and the full change.
Pass 1 · B · 0 boulders, 1 rock, 0 pebbles, 0 sand.
```

## Decide what comes next

Check each hold independently before applying the decision table, including on resume.
Apply project review limits and integration exceptions when defined. Otherwise
treat any changed comparison as requiring a fresh review.

- **Implementation attempts.** If a bug exhausted its project allowance
  and still needs a fix, post the issue handoff. Further fixes need owner direction. A verification
  pass alone consumes no attempt.
- **Review limit.** If a blocker remains on the last allowed pass or a further required pass would
  exceed the limit, post the open findings, impact and proposal on the PR. Offer a split,
  simplification or a further fix and review. Tell the owner and wait for their decision on
  that PR. Leave final-pass `[sand]` unchanged.
- **Repeated finding.** At the project stop rule for recurring findings, post a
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

Read the workflow designation and any local requirements on resume and before promotion.
Verify required issue updates, test-change notices against the final diff and body,
and any coordinator check against the current base and head branches and commits.
A moved pin invalidates that check even if no pass is due. Request a new comparison.
Missing evidence or an owner hold keeps the draft. Only apply a proposal-only exception
when the project permits it, and only for the decision that proposal requests.
Ready never grants permission to edit.

## Ready

Only the **lead completing this loop** may promote a draft when delegated. Opening a PR, a standalone review or fix, and green CI
alone never authorize that change. Check each PR separately.

1. **Verify.** Confirm the last pass required no change, all findings and outcomes are posted, and each criterion has
   current evidence. Check all project gates, required extension links and accepted rejections.
   Wait for running checks. A missing or failed required check, conflict, unresolved blocker or pending owner decision outside the proposal-only exception
   keeps the draft. Check [workflow evidence](#workflow-evidence) and owner holds. Report anything missing.
2. **Prepare.** If promotion is not delegated, keep the draft and report the verified state.
   Otherwise use `pr-builder` to bring the title, description, passes and checks up to date and remove draft notes.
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
