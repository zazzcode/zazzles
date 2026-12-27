# Review-fix loop for pull requests

## 1. Capability

A lead can take a draft pull request from its creation to GitHub Ready for review with one skill that joins the existing
ones: `pr-review` makes findings, `pr-fix-findings` (until 2026-12-23 `pr-feedback-resolution`) resolves them. The
three existing pull request skills no longer contradict the repository's rules.

## 2. Requirements

1. The skill is `.agents/skills/pr-review-fix-loop/`. It starts after an agent opened a draft, and can resume from what GitHub
   shows, without counting a pass twice.
2. The number of passes, what ends a review, and the conditions for ready stand only in the
   [PR process](../../standards/pr-process.md). The models stand only in
   [models for each role](../../standards/project-preferences.md#models-for-each-role). The skills link both.
3. Each pass gets a fresh independent reviewer subagent, including after a restart. It neither wrote nor fixes the change.
   Both review axes belong to that pass. Every pass traces each acceptance criterion to evidence and checks prior fixes.
   Post findings and outcomes on the pull request.
4. Only the lead completing `pr-review-fix-loop` marks the draft Ready for review. Do so automatically after verifying the
   current comparison and all readiness conditions, unless the owner wants it held. Confirm the result on GitHub.
   No skill approves, merges or force-pushes.
5. `pr-review` runs without a person. It finds target, base, standards and specification itself, and states in the review what
   it assumed and what was missing. It asks only when a person is there and the answer changes the review.
6. `pr-builder` does the same with missing facts, and never invents them. It names no tracker that this repository does not
   use. No live skill or guide names the skill `qa-testing`, which does not exist here.
7. Each of the four descriptions says when to use that skill and when to use another. `zazzles-improvement-loop`, `AGENTS.md`
   and the methodology link the new skill.
8. No other rule of the skills is lost or weaker.
9. The skills serve the development of zazzles only. Nothing that is installed in a target application changes or links them.

## 3. Acceptance

| Check | Requirement |
|---|---|
| The [Zazz framework skill front matter check](../../standards/zazz-framework-skill-authoring.md#validation) passes | 1, 7 |
| Each row of the decision table agrees with the PR process, and no skill states the least or greatest number of passes | 2 |
| A new pass uses a different reviewer even on an unchanged head. Completing a missing axis uses the same pass number | 1, 3 |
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

- A new structure for the three existing skills, and shorter texts beyond the requirements above.
- Changes to the review thresholds, human approval or merge authority.
