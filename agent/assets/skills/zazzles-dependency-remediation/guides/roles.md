# Agent roles and handoffs

| Role | Scope | Boundary |
| --- | --- | --- |
| Committer | Gives C1–C6 answers, approves and merges | Owns decisions and can defer with reasons |
| Lead | Plans, writes specifications, requests decisions, starts agents, updates the plan and publishes only as approved | Never implements a specification or runs its dependency commands |
| Spec reviewer | Checks the specification using the `zazzles-spec-builder` skill's `review-checklist.md` | Edits only its assigned review report |
| Implementer | Runs the specification, records results, makes local commits and handles authorized rework | Never changes the contract without C4, pushes or reviews its own work |
| PR reviewer | Reviews the pinned draft PR or local branch through the `zazzles-pr-review` skill's `SKILL.md` | Edits only its assigned review report and is separate from the implementer |

Render the role's section of `templates/handoff-prompt.md`. Save each numbered prompt in
`.zazzles/runs/<run-id>/items/<item-id>/prompts/` with the role and round. Include the report or
run-log path, then read the result file into the Lead context. Record agent identity, pinned
revision, evidence and the result path. Capture Git status and staged and unstaged diffs before and
after each review to show the reviewed files stayed unchanged.

Prefer a new subagent or separate session per role. When the tool cannot start one, show the saved
prompt and ask the committer to start a fresh session in the same checkout. Wait for its result.
For a session without access to that checkout, the committer supplies the prompt and named inputs
and saves its response to the designated result path. A separate implementer must be able to work
in the assigned checkout and leave its commits there. A reviewer receives the necessary pinned
inputs and sends back only a report. Keep the Lead out of implementation and the implementer out
of both forms of review.
