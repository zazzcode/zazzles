# Records for the Zazzles improvement loop

One folder per loop, `.zazz/ephemeral/improvement-loop/<date the loop started>/`; a new run is a new loop. Confirm with
`git check-ignore` that it is ignored. Stay in the folder of a list that has one; copy a list from another place into a new
one.

| File | Holds | Written by |
|---|---|---|
| `test-bench.md`, `final-report.md`, `handover.md`, `comparison.md` | Start commits; report of phase 8; what the next session needs; gaps of two runs | Lead |
| `status.md` | Agreed scope, zazzles commit, phase, agents with role and model, each application's copy and notes folder, pull requests | Lead |
| `run-brief.md`, `builder-brief.md` | The briefs | Lead |
| `<application>/gaps.md`, `<application>/report.md` | Gaps and result of one application | Its agent |
| `<application>/review.md`, `<application>/evaluation.md` | Independent review; missed and false Code Scan findings | Reviewer; evaluator |
| `skill-check.md` | What each agent did from the installed skill alone. No agent of a run sees it | Lead |
| `recommendations.md`, `decisions.md` | The numbered list; order, decision table, agreed wording | Lead |

Copy the folder to another worktree of the repository before this one is removed. For a move to another session use the
[handoff](../../handoff/SKILL.md) skill.
