---
name: pr-review-fix-loop
description: "Lead or resume a draft through independent review passes, fixes and verification. Only this loop marks a verified draft Ready for review. Use it after opening each draft, including each PR in a stack. Use pr-builder for the title and body, pr-review for one review, or pr-fix-findings for one set of findings."
---

# Review and fix a draft pull request

## Purpose and scope

Coordinate a draft through independent review, separate responses and
verified readiness. Only the authorized lead promotes. Humans decide disputes
and own approval and merge.

Copy the four sibling folders in full. [pr-builder](../pr-builder/SKILL.md) drafts,
[pr-review](../pr-review/SKILL.md) reports, [pr-fix-findings](../pr-fix-findings/SKILL.md)
answers. No other skill or documentation tree is required.

## Project rules

Use the receiving project’s instructions, contract, PR service and standards.
Resolve bases, pass and attempt limits, checks, post and push authority, tracker,
test protections, models, evidence and Ready delegation. Apply these throughout,
including on resume, and brief both axes and the fixer. Missing requirements hold the draft.
GitHub illustrates the operations below.

Target **1 pass for doc/prose-only PRs** and **2–3 passes for code/behavior PRs**,
with a **four-pass cap** unless the project sets a different cap. Count a
published complete fresh review once. A restart, new commit or new lead never
resets the count. A **clean fourth pass** (`0` blockers, green checks, no open
holds or pending owner decisions) proceeds to [Ready](#ready); **any open
blocker at the fourth pass** hard-stops in Draft and [asks the owner](#decide-what-comes-next).
Respect earlier stops, including fix-induced regressions. If local instructions
require a reviewer to fix or otherwise conflict with the handoff, stop and ask
the owner to reconcile them.

For missing rules use the PR base, stated purpose, repository checks and this
handoff. Require Pass 1 to establish a **closed working list** of findings,
each with an observable effect. Require no regression worse than the PR base,
with any known pre-existing limits stated and linked to a tracker issue.
Pause on fix-induced regressions, recurring broken assumptions or uncertain
scope. Without explicit delegation leave promotion to the human.
Never infer write access from a review request. Without a PR service return
the prepared text and missing steps. A local review cannot count as posted.

| Role | Who | Does |
|---|---|---|
| Lead | Opener or designated session | Starts each pass, runs line-by-line checks for text/metadata-only fixes when appropriate, verifies outcomes and alone marks the draft ready in [Ready](#ready) |
| Reviewer | A fresh independent subagent for Pass 1 and every triggered fresh pass (Pass 1's reviewer may also verify Pass 1 fixes and answer push-back) | Reviews the change, runs concrete checks, states each finding's observable effect and verifies prior IDs. Never writes or fixes the change |
| Fixer | The author (default, context intact) or another non-reviewer given the author's deliberate scope limits | Resolves findings, inspects repairs as a new diff, tests, pushes and posts the outcome |

Select models explicitly when supported. Follow local model tables and escalation
rules. **Optional cross-model review:** when the host supports multiple model
families and the project or owner requests cross-model rotation, assign Pass 1
to a different model family than the author and any triggered fresh Pass 2 to a
distinct model family; otherwise use fresh independent subagents on the
available review model and vary the discriminating controls across passes.
Report each role, unique label and exact model in public-safe comments.

## Start

- Start in the same session when the host confirms the draft. Each PR has one active lead. A
  delegated opener returns the PR and checkout unless assigned to lead.
  Transfer the step and holds explicitly. The outgoing lead stops acting.
- Without a fresh reviewer, return to the assigning lead or owner with the
  pass due. Route owner questions and reserved model decisions through the
  assigning lead.
- Confirm repository, number, draft state, head branch and base first. If it is not clear whether a draft was created, look on
  GitHub before you create another.
- In a stack, finish the review of one pull request before the next is built on it. If several drafts exist already, go from
  the bottom up, each against its own parent.
- An edited description, a pushed fix or a comment does not start a second loop. An independent review requested
  outside the series follows the same eligibility, scope and publication rules. If it finds something that needs a change, it counts as a pass
  from then on, before any fix, with the same limits. A clean outside review adds no pass. Self-review or partial
  feedback cannot substitute for an independent pass. Stop when the owner says to pause.
- Put known holds in the opening PR body. Record a hold as soon as it arises, before pausing. Post a public-safe
  note on the PR for each owner hold and release. If posting fails, save it in the handoff and report the gap.
- Without a pull request, use [pr-review](../pr-review/SKILL.md) for a local diff.
- Within the assigned authority, the loop covers PR comments, pushes to its own branch and the final [Ready](#ready) step. Never widen scope, approve,
  merge, force-push or publish anything else.

## Resume

1. Check worktree, branch, identity and remote against the project instructions. The head on GitHub must match
   the checkout. If the checkout is ahead only by commits or changes that belong to the open pass, check them against its
   findings and go on from there. Discard nothing. For any other difference stop and say what differs. Never switch a checkout
   that another session uses. After reconciliation apply [Changed comparison](#changed-comparison).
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

1. **Pin.** Record the pass number and the base and head commits. Close the previous pass first. Check the cap before starting.
2. **Review.** For Pass 1 and every triggered fresh pass, start a fresh independent reviewer
   subagent with the matching [brief](references/pass.md#reviewer-brief) and a unique label.
   Exclude the lead, authors, fixers and every prior review team member from fresh passes,
   including any axis delegate. Pass 1 produces the **closed working list**; later reviews
   verify prior IDs and the repair delta first and MUST NOT reopen settled items or raise new
   text-only pebbles on untouched lines. Use the contract or stated purpose. Without either,
   report the gap. Never count a fresh pass missing Standards, Spec or the evidence table.
   Return incomplete work to that reviewer within the same pass. On restart or replacement
   redo an unfinished review under the same number with a fresh team. Resume a posted
   complete review at its next step.
3. **Publish before repair.** The reviewer posts one standalone comment or the lead
   relays it unchanged. Read it back. Confirm the PR, pass, reviewer, exact model, base,
   reviewed head, observable effects and unique IDs. Keep lead decisions out of that comment.
   If the post failed or is uncertain, follow [Resume](#resume) before any fix.
4. **Assign the response.** Check [holds](#decide-what-comes-next) and recheck the
   pins. On unexpected movement use [Changed comparison](#changed-comparison).
   At the cap with open blockers, collect dispositions without edits and escalate to the owner.
   Prefer the **author as fixer** (context intact); when assigning another non-reviewer, pass
   the author's deliberate scope limits and a fence to fix only the listed IDs. Give the fixer
   the review link, pins, contract, rules and earlier outcomes. When permitted use
   [pr-fix-findings](../pr-fix-findings/SKILL.md) to check claims, batch text/metadata-only
   fixes into one commit or body edit, show a failing test first for behavior changes, inspect
   the repair as a new diff, verify and push. No member of any review team for this PR can
   make repairs. The lead can act as fixer if eligible.
5. **Confirm a separate outcome.** Require a new comment linking the review and
   matching each ID to a disposition, evidence and any commit. Distinguish a
   verified fix from an open item, a written push-back or an owner decision. For a clean pass
   the lead posts a short no-change outcome. End with the reviewed head and counts by size
   for every pass so far. Verify both comments on the PR. See
   [example posts](references/pass.md#comment-on-the-pull-request) for the format.
   A combined summary cannot replace them.
6. **Verify fixes & decide** with the rules below:
   - **Same-reviewer verification (optional except for push-back):** Resume the pass's reviewer
     (still read-only) to answer written push-back or, when selected, to verify Pass 1 fixes
     and confirm the repair stayed within its IDs. If author and reviewer still disagree after
     one exchange, an **uninvolved lead** decides narrow implementation/wording disputes (logged
     on the PR); when the lead acted as author or fixer for the disputed item, it cannot decide
     its own challenge and MUST escalate to the **human owner**. The human owner also decides
     contract, acceptance, test-expectation or product-behavior disputes.
   - **Triggered fresh passes (while under the pass cap):**
     - **Fresh Pass 2 (owed once after Pass 1, not repeated once completed):** required when
       (1) it is a code/behavior PR with only one fresh pass completed (including clean or
       text/metadata-only Pass 1), (2) Pass 1 found a structural, operational or approach
       problem, or (3) the PR is large or high-risk (large code diff, new status-deciding rule,
       Critical/Large-exception tier or security/data/saved-format contract).
     - **Further fresh pass (per cycle, while under the cap):** required when since the last
       fresh pass (4) a fix changed production code, test assertions, executable
       commands/evidence or approach, or (5) the base/parent changed outside trivial
       integration merges. Doc/prose-only PRs without structural, operational or command
       changes close after Pass 1 (plus line-by-line verification of fixes).
   - **Line-by-line fast path (text/metadata-only pebbles):** When the only open items since
     the last review are wording-only or derived metadata-only pebbles (never code, test
     assertions, executable commands or contract scope) **and no triggered fresh pass is owed**,
     verify the batched edit line by line (same reviewer or lead) with deterministic checks and
     post a linked outcome without consuming a fresh counted pass.

## Changed comparison

If the base or head changes unexpectedly after publication and before the
outcome, stop edits. Reconcile the checkout as in [Resume](#resume) and check
the diff and project exceptions. For an equivalent integration update the pins
and recheck evidence. The assigned fixer's own repairs follow the normal path.

Otherwise post the linked outcome with proof for resolved IDs and mark each
other open defect **Recheck** with the change that invalidated its review.
This closes the old pass for sequencing and counts against the cap. Preserve
holds and challenges. Once allowed, the next fresh reviewer checks the new
pins before repairs and accounts for each carried ID under its original name.
Show proof of resolution or report it still open. No ID disappears or permits
Ready without resolution. Never use this path to postpone ordinary fixes.

## Decide what comes next

Check each hold independently before applying the decision table, including on resume.
Only explicit integration exceptions allow a changed comparison without another pass.

- **Implementation attempts.** If a bug exhausted its project allowance
  and still needs a fix, post the issue handoff. Further fixes need owner direction. A verification
  pass alone consumes no attempt.
- **Review limit (cap at 4).** If the **fourth pass is clean** (`0` boulders, `0` rocks,
  `0` pebbles, all checks green, no open holds or pending owner decisions), proceed to
  [Ready](#ready) and include the full pass summary. If **any blocker remains open after the
  fourth pass**, hard-stop in Draft, leave sand unchanged with a reason, record all outcomes
  and ask the owner directly. Never start Pass 5+ automatically. Summarize what failed to
  converge (approach flaw, scope mismatch or requirement gap) and recommend simplifying,
  splitting, redesigning or authorizing one specific bounded step. Wait before further fixes,
  passes or promotion. Record the owner's decision and any explicit bound on the PR.
- **Fix-induced regression or recurring finding (early Stop Rule).** When verification finds
  that a **repair itself** introduced a behavioral regression or wrong result, stop patching
  forms immediately — compare simpler/general approaches or declare a bounded limit with a
  linked tracker issue. When a later review finds another form of the same broken assumption,
  flag and compare alternatives on the second occurrence and hard-stop patching forms by the
  third (or after two author repair rounds with an effect finding still open). Post the change
  of approach before any fix; if it changes contract scope, ask the owner on the PR and wait.

When holds coincide, complete **all** applicable reports. For example, an unsuccessful third
attempt at the review limit requires both the issue handoff and the PR proposal to the owner.
Keep the draft and continue independent work. Verify the scope of each release on resume.
A decision about one limit does not lift another or waive a check for [Ready](#ready).

Take the first applicable action allowed by all holds. Recheck limits before each pass.

| Situation | Next step |
|---|---|
| A disposition, post, required push or check is missing | Finish it first. Sand left with a reason is complete. Track extensions separately |
| At the pass cap (default 4) with any open blocker | Hard-stop in Draft, leave sand with reasons, record all outcomes and ask the owner — never start Pass 5+ automatically |
| A finding stopped by a `pr-fix-findings` halt condition waits for the owner | Resolve the other findings, then wait. No pass starts before the owner answers and the finding is fixed or rejected |
| A changed comparison requires Recheck | Start the next fresh pass with those carried IDs (under the cap) |
| A fix introduced a behavioral regression or hit the recurring-form stop rule | Stop patching forms. Compare approaches or declare a bounded limit with an issue; ask the owner if contract scope changes |
| Unanswered written push-back (from any pass), or Pass 1 fixes when same-reviewer verification is chosen | Run same-reviewer verification first; escalate unresolved disputes (uninvolved lead for narrow choices; human owner for scope/behavior/tests or any lead-authored challenge) |
| Under the pass cap and an unsatisfied fresh-pass trigger applies (Pass 2 not yet run on a code/behavior PR, Pass 1 structural/operational defect, or large/high-risk PR; OR a fix/base move since the last fresh pass changed code, tests, executable commands/evidence, approach, or base outside trivial merges) | Start the next fresh independent pass (different model family if cross-model rotation is active) |
| Only `text/metadata-only` pebbles were fixed since the last review, they still await verification, and no fresh-pass trigger above applies | Verify line by line (same reviewer or lead) with deterministic checks and post a linked outcome — no fresh pass needed; recheck CI if a commit was pushed |
| Base or head moved | Recheck the diff, conflicts and evidence. Apply project integration-merge exceptions. If the reviewed change differs outside those exceptions and under the cap, run another fresh pass; otherwise update the pins and continue down the table |
| A scope/behavior/test-expectation or lead-authored challenge still waits for the owner after the reviewer exchange | Wait in Draft until the owner decides (an evidence-backed rejection still allows an otherwise due pass) |
| None of these (clean Pass 1 or verified `text/metadata-only` Pass 1 fixes on a doc/prose-only PR; verified code PR with all triggers satisfied; or a clean Pass 4 with green checks) | Check readiness in [Ready](#ready) |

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

1. **Verify.** Confirm the last review or line-by-line verification required no further change,
   all findings and outcomes are posted, no regression is worse than the PR base, any known
   pre-existing limits are stated in the PR body with linked issues, and each criterion has
   current evidence. Check all project gates, required extension links and accepted rejections.
   Wait for running checks. A missing or failed required check, conflict, unresolved blocker or pending owner decision outside the proposal-only exception
   keeps the draft. Check [workflow evidence](#workflow-evidence) and owner holds. Report anything missing.
2. **Prepare.** If promotion is not delegated, keep the draft and report the verified state.
   Otherwise use `pr-builder` to bring the title, description, passes and checks up to date and remove draft notes.
   A routine summary update needs no pass. Fixing a wording/metadata-only description finding
   uses line-by-line verification (when no fresh pass is owed); fixing an executable command,
   test-alert or scope finding requires verification or a triggered fresh pass.
3. **Recheck on GitHub.** Confirm the PR is open and still a draft. Check its base and head branches and commits,
   reviews, workflow evidence, owner holds, checks and conflicts again. Stop on closure or owner pause.
   On movement return to the [table](#decide-what-comes-next) and reverify. Never proceed on missing evidence
   or an unreleased hold. If already ready, skip the write and confirm the result as below.
4. **Mark Ready for review** on GitHub without asking again. Read back the open PR, base, head and draft flag.
   Report success only for the verified comparison with `isDraft: false`. If it moved, report the mismatch and reassess.
   If unclear, read GitHub before retrying. If still in draft, keep the description accurate and report the block.
5. **Report** the link and confirmed state, pass counts and comment links, head, evidence, checks, models and gaps.
   Approval and merge belong to the owner.
