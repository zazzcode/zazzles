# Agent roles and handoffs

| Role | Scope | Boundary |
| --- | --- | --- |
| Committer | Gives checkpoint answers, approves and merges | Owns decisions and can defer with reasons |
| Lead | Plans, writes specifications, requests decisions, starts agents, updates the plan and publishes only as approved | Never implements a specification or runs its dependency commands |
| Investigator | Establishes which release of a controlling package clears a parent group, on disposable copies | Never changes the target tree or decides the plan. Writes only its investigation report and previews |
| Baseline implementer | Captures the regression baseline `W00` on the unchanged lockfile | Never changes a tracked file. Writes only under the baseline directory |
| Spec reviewer | Checks the specification using the `zazzles-spec-builder` skill's `review-checklist.md` | Edits only its assigned review report |
| Implementer | Owns one phase end to end: applies its phase document (or greenlit specification) exactly, records results, makes local commits, applies body fixes, rebases and repairs CI | Never changes the contract without an approved plan change, pushes or reviews its own work |
| Plan reviewer | Reviews the written plan through the `zazzles-remediation-plan-review` skill, one fresh reviewer per round (`guides/checkpoints.md`, Plan review rounds) | Edits nothing, returns only its report, and never reads an earlier review of the plan |
| PR reviewer | Reviews the pinned draft PR or local branch through the `zazzles-pr-review` skill's `SKILL.md` | Edits only its assigned review report and is separate from the implementer |
| Closeout reviewer | Checks the closeout report against the first input, the first plan and the objective through the `zazzles-pr-review` skill's `closeout-review.md` | Edits only its report and is separate from the Lead's reconciliation and every implementer |

## Dispatching agents

A run usually needs several agents. Concurrency and checkout rules are in `guides/parallel-work.md`.

- **A thin Lead.** The Lead keeps only the plan, the context file and the run state in
  context, rewrites the run state after every event, accepts reports of about 15 lines and hands
  off at wave boundaries or at about 60% of its context.
- **Fresh context per role.** No agent holds two roles for the same item. A reviewer never
  receives the implementer's conversation, only the pinned inputs.
- **The Lead integrates.** It records each agent in the plan's **Agents** table, reads each
  result file, checks claims against saved evidence, and only then updates states.

- **Rules live in files.** An agent's own memory system, in any tool, may hold a person's
  preferences and pointers to files. It is never the place a framework rule or a run decision is
  recorded: those live in the installed skills, the plan and the run directory, where every agent
  and person on the project reads the same text.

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
code, or has already returned a question about changing the plan that the lower-cost model could not resolve. A
lower-cost implementer that meets something the specification does not cover stops and returns a
plan change question. It does not improvise. When the tool cannot choose a model per agent, or the
committer starts sessions by hand, show this table's recommendation with the prompt. Record the
model each agent used in the plan's **Agents** table. The committer's own instruction about models
takes precedence.

Keep the model visible to the committer. Name a model explicitly every time an agent is started,
because an agent started without one can inherit the Lead's model. Begin the agent's name or
description with its model, for example `[opus] plan review r1`. When starting agents and in every
report to the committer, show each agent with its role and model, so the committer can override a
choice early. An agent that may start its own agents gets the same rule in its prompt and reports the
models it used.

Render the role's section of `templates/handoff-prompt.md`. Save each numbered prompt in
`.zazzles/runs/<run-id>/items/<item-id>/prompts/` with the role and round. Roles without an item
keep their prompts beside their results: `.zazzles/runs/<run-id>/evidence/investigations/prompts/` for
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
