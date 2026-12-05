# Agent roles and handoffs

| Role | Scope | Boundary |
| --- | --- | --- |
| Committer | Gives C1–C6 answers, approves and merges | Owns decisions and can defer with reasons |
| Lead | Plans, writes specifications, requests decisions, starts agents, updates the plan and publishes only as approved | Never implements a specification or runs its dependency commands |
| Investigator | Establishes which release of a controlling package clears a parent group, on disposable copies | Never changes the target tree or decides the plan. Writes only its investigation report and previews |
| Baseline implementer | Captures the regression baseline `W00` on the unchanged lockfile | Never changes a tracked file. Writes only under the baseline directory |
| Spec reviewer | Checks the specification using the `zazzles-spec-builder` skill's `review-checklist.md` | Edits only its assigned review report |
| Implementer | Runs the specification, records results, makes local commits and handles authorized rework | Never changes the contract without C4, pushes or reviews its own work |
| PR reviewer | Reviews the pinned draft PR or local branch through the `zazzles-pr-review` skill's `SKILL.md` | Edits only its assigned review report and is separate from the implementer |
| Closeout reviewer | Checks the closeout report against the first input, the first plan and the objective through the `zazzles-pr-review` skill's `closeout-review.md` | Edits only its report and is separate from the Lead's reconciliation and every implementer |

## Several agents at once

A run usually needs several agents. Use them like this:

- **Parallel readers.** Investigators, spec reviewers, PR reviewers and the closeout reviewer
  change nothing in the target. Start as many as the tool allows, one per group or item, each with
  its own directory and result file.
- **One writer.** The baseline implementer and item implementers change the working tree or
  install into it. Run one at a time per checkout. Two items that write the same lockfile are
  never implemented at the same time, even in separate checkouts.
- **Fresh context per role.** No agent holds two roles for the same item. A reviewer never
  receives the implementer's conversation, only the pinned inputs.
- **The Lead integrates.** It records each agent in the plan's **Agents** table, reads each
  result file, checks claims against saved evidence, and only then updates states.

## Choosing a model for each role

Match the model to the judgment the role needs. The work that decides what will be done needs the
most capable model available. Work that carries out a reviewed, explicit specification can usually
go to a lower-cost model.

| Work | Model tier | Why |
| --- | --- | --- |
| Lead: intake, triage, planning, writing specifications, checkpoint decisions, closeout | Most capable available | Errors here are carried into every later step |
| Investigator on a pinned, bundled or migration group | Most capable available, or mid-tier for a plain range question | Reads release history and judges compatibility evidence |
| Spec reviewer, PR reviewer, closeout reviewer | Most capable available, and where possible a different model from the one that wrote the work | An independent check is worth more than a cheap one |
| Baseline implementer and item implementer for a greenlit specification | Lower-cost | The specification names the commands, files, checks and stop conditions |

Use the more capable tier for an implementer when the item is a migration, changes application
code, or has already returned a C4 question that the lower-cost model could not resolve. A
lower-cost implementer that meets something the specification does not cover stops and returns a
C4 question. It does not improvise. When the tool cannot choose a model per agent, or the
committer starts sessions by hand, show this table's recommendation with the prompt. Record the
model each agent used in the plan's **Agents** table. The committer's own instruction about models
takes precedence.

Render the role's section of `templates/handoff-prompt.md`. Save each numbered prompt in
`.zazzles/runs/<run-id>/items/<item-id>/prompts/` with the role and round. Roles without an item
keep their prompts beside their results: `.zazzles/runs/<run-id>/investigations/prompts/` for
investigators and `.zazzles/runs/<run-id>/closeout-prompts/` for the closeout reviewer.

Each agent keeps every helper script, copy and scratch file inside its own assigned directory.
Agents running in parallel never share a scratch location. Some tools do not let a subagent write
its result file. The agent then returns the full result as text, and the Lead saves it unchanged
at the assigned path with a first line naming the agent, the time and that the Lead transcribed
it. The Lead never edits a transcribed result. Include the report or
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
