# Review-fix loop for pull requests

## 1. Capability

A lead can take a draft pull request from its creation to GitHub Ready for review with one skill that joins the existing
ones: `pr-review` makes findings, `pr-fix-findings` (until 2026-12-23 `pr-feedback-resolution`) resolves them. The
three existing pull request skills no longer contradict the repository's rules.

## 2. Requirements

1. The skill is `.agents/skills/pr-review-fix-loop/`. It starts after an agent opened a draft, and can resume from what GitHub
   shows, without counting a pass twice.
2. The [PR process](../../standards/pr-process.md) sets local limits, pass triggers and Ready
   conditions. Target convergence is 1 pass for doc/prose-only PRs and 2–3 passes for
   code/behavior PRs, with a four-pass cap (portable default when absent). A clean fourth pass
   with green checks and no open holds MUST proceed to Ready automatically (unless the owner
   asks to wait); any open blocker after the fourth pass hard-stops in Draft for an owner
   decision. The models and optional cross-model rotation stand only in
   [models for each role](../../standards/project-preferences.md#models-for-each-role).
   [Startup](../../../AGENTS.md#load-context-by-task) supplies both to the portable skills.
3. Pass 1 and every triggered fresh pass get a fresh independent reviewer subagent, including
   after a restart. Everyone on a review team stays read-only for the PR. Pass 1 runs both
   axes, executes a concrete check where applicable, states each finding's observable effect
   and produces the closed working list. Author-as-fixer is the default; the same Pass 1
   reviewer MAY verify Pass 1 fixes and answer written push-back before any escalation.
   Wording-only and derived metadata-only pebbles (excluding executable commands and test
   assertions) use a batched line-by-line verification fast path without consuming a fresh
   pass. Follow the [review handoff](../../standards/pr-process.md#who-reviews-and-who-fixes)
   for publication, stable finding IDs, alternatives, stop rules and base-relative exit.
4. Only the lead completing `pr-review-fix-loop` marks the draft Ready for review. Do so automatically after verifying the
   current comparison and all readiness conditions, unless the owner wants it held. Confirm the result on GitHub.
   No skill approves, merges or force-pushes.
5. `pr-review` runs without a person. It finds target, base, standards and specification itself, and states in the review what
   it assumed and what was missing. It asks only when a person is there and the answer changes the review.
6. `pr-builder` does the same with missing facts, and never invents them. It names no tracker that this repository does not
   use. No live skill or guide names the skill `qa-testing`, which does not exist here.
7. Each of the four descriptions says when to use that skill and when to use another. `zazzles-improvement-loop`, `AGENTS.md`
   and the methodology link the new skill.
8. Preserve existing gates, independence and local checks. A concrete expected
   result and a way to check it replace mandatory patch advice. Separate recurring
   mistakes, new defects and owner changes. Keep optional improvements distinct.
9. These are development skills. Nothing installed by Remediation in a target application changes or links them.
10. The four [PR skills](../../docs/zazz-methodology.md#copying-skills-to-another-project)
    work together without Zazzles files, tools or other skills. Document which
    directories travel together and how repository instructions supply local rules.

### Review scope for the handoff change

The [review evidence](../../learnings/pr-review-fix-loop/README.md) (unmerged PR #869) is the prerequisite.
One child PR, `dev-framework-review-handoff` on `dev-framework-updates`, covers the
standard, these four skills and their guides, startup routing and this contract.
Estimate 13 files plus three bundled references added in review. No product milestone or change to installed skills applies.

## 3. Acceptance

| Check | Requirement |
|---|---|
| The [Zazz framework skill front matter check](../../standards/zazz-framework-skill-authoring.md#validation) passes | 1, 7 |
| Each row of the decision table agrees with the PR process, and the loop uses the portable cap only when the local cap is absent | 2 |
| At the cap check clean, sand-only and blocking reviews. Clean Pass 4 with green checks and no open holds proceeds to Ready automatically; any open blocker at Pass 4 hard-stops in Draft for an owner decision. Earlier sand alone needs only a reason and outcome | 2, 3 |
| Text/metadata-only pebbles (excluding executable commands, tests and contract scope) are batched and verified line by line by the same reviewer or lead without consuming a fresh pass | 2, 3 |
| Move the comparison before repair. Count the published review once, link the outcome, preserve IDs and holds, then recheck before edits when permitted. A restart never resets the count | 1, 2, 3 |
| Pass 1 and every triggered fresh pass use a fresh reviewer. Same-reviewer verification keeps Pass 1 context intact for verifying fixes and answering push-back without reopening settled prose. Completing a missing axis uses the same pass number | 1, 3 |
| Refuse the author, a fixer, the lead or a previous reviewer for a new pass. Refuse any reviewer as fixer, even when invoked directly. No eligible reviewer leaves a draft | 3 |
| Confirm the independent report before edits. Recover a failed post or a push without a reply. Match each outcome to the original ID and review link, including both axes at one location | 1, 3 |
| Accept an alternative that proves the same result and preserves a control. Written push-back goes to the same reviewer first; unresolved narrow choices go to an uninvolved lead, while scope, test-expectation, product-behavior or lead-authored challenges await the owner. A scope conflict stops affected work. Unresolved challenges never permit Ready | 3, 4 |
| Distinguish a repeated assumption from new findings and owner steering. Keep sand optional and extensions separate. Show the two posts on this PR | 3, 8 |
| Copy only the four folders. Check every link, header, template and brief in isolation. Walk through a draft with no local policy and one with Zazzles rules. Verify fallbacks and retained local gates | 8, 10 |
| After a fix, the next reviewer verifies it and the full change. A clean series needs no artificial fix | 2, 3 |
| Opening, reviewing, fixing or checking CI alone leaves the draft status unchanged | 4 |
| A hold, unresolved finding, conflict, incomplete evidence or missing, pending or failed required check prevents promotion | 2, 4 |
| Verify each PR separately. Reassess a moved base or head. After an uncertain result, confirm an already ready PR without repeating the action | 1, 4 |
| For an improvement PR, restart in pass one or after the pins move. Require the coordinator's check on the current base and head independently of owner holds | 1, 4 |
| A search for `qa-testing`, and for tracker names in `pr-builder`, finds nothing | 6 |
| The reviewer compares the affected skills and guides against the base for lost rules or competing instructions | 8 |
| `git diff` against the base has no file under `agent/` | 9 |
| Every relative link and anchor of the changed files, `mdlint`, `prsize`, `docguard` | all |

## 4. Out of scope

- Renaming the four skill directories or shortening unrelated guidance.
- Changes to the local minimum or maximum, human approval or merge authority.

## Implementation And Review Change Log

### 2026-12-28 08:39 EST — Independent review and portable handoff

The owner asked for separate public recommendations, independent reviewer subagents,
fixer discretion and a copyable group. Sections 2 and 3 now cover those decisions.
The [sample](../../evaluation/pr-review-passes.md) shows why a combined reply can
hide the handoff. Verify the revised process on its own PR and in isolation.

### 2026-12-28 08:55 EST — Round limit and review feedback

The owner requested a default cap and a design check at four. Sections 2 and
3 now cover the fallback and the explicit checkpoint. The first review of
[PR #870](https://github.com/zazzcode/zazzles/pull/870#issuecomment-8152422795)
also found gaps after unexpected changes and on sand-only reviews.
Exercise both transitions. Keep detailed instructions in bundled references.

### 2026-12-31 — Convergent loop, effect grading, optional cross-model rotation

Consolidated four session learning logs (2026-12-29 through 2026-12-31) into
[the review-fix loop learnings](../../learnings/pr-review-fix-loop/README.md).
Updated the standards and four portable PR skills with: Pass 1 closed working list and
effect-based grading, default author-as-fixer with same-reviewer push-back exchange,
line-by-line fast path for text/metadata-only pebbles (excluding executable commands),
doc/prose-only 1-pass convergence, explicit Fresh Pass 2 triggers for code/behavior PRs,
clean Pass 4 auto-Ready vs hard stop on open Pass 4 blockers, immediate stop rule on
fix-induced regressions, `stage`-relative exit rule, pre-draft `pr-builder` mechanical checks,
read-only loopback sandbox note, and optional owner-requested cross-model rotation
(`Opus`, `Neon`, `Astra`) in `project-preferences.md`.
