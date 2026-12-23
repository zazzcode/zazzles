# Review-fix loop for pull requests

## 1. Capability

A lead can take a draft pull request from its creation to "ready for the owner" with one skill that joins the existing
ones: `pr-review` makes findings, `pr-fix-findings` (until 2026-12-23 `pr-feedback-resolution`) resolves them. The
three existing pull request skills no longer contradict the repository's rules.

## 2. Requirements

1. The skill is `.agents/skills/pr-review-fix-loop/`. It starts after an agent opened a draft, and can resume from what GitHub
   shows, without counting a pass twice.
2. The number of passes, what ends a review, and the conditions for ready stand only in the
   [PR process](../../standards/pr-process.md). The models stand only in
   [models for each role](../../standards/project-preferences.md#models-for-each-role). The skills link both.
3. The reviewer of a pass did not write the change and does not fix it. Every pass traces each acceptance criterion to code
   and evidence. Findings and outcomes are posted on the pull request.
4. The lead marks a pull request ready only when the owner asked for that in the current work. Asking once covers that work.
   The skill never approves, merges or force-pushes.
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
| The front matter command of the agent skills standard passes | 1, 7 |
| Each row of the decision table agrees with the PR process, and no skill states the least or greatest number of passes | 2 |
| A search for `qa-testing`, and for tracker names in `pr-builder`, finds nothing | 6 |
| The reviewer compares the rules of the three skills and the removed `pr-builder` README before and after | 8 |
| `git diff` against the base has no file under `agent/` | 9 |
| Every relative link and anchor of the changed files, `mdlint`, `prsize`, `docguard` | all |

## 4. Out of scope

- A new structure for the three existing skills, and shorter texts beyond the requirements above.
- A change of the PR process.
