# Coordinate authorized implementation work

## Lead Agent, Contributor Agents, And Tracking

The implementation prompt should name the coordination model. The Lead Agent may work
alone or delegate bounded work to Contributor Agents when the active harness supports
delegation and the specification allows it. A harness may call delegated Contributor
Agents *subagents*, but Contributor Agent is the methodology term.

The Lead Agent is responsible for:

- keeping execution within the current specification
- task/phase delegation boundaries
- file-conflict serialization inside the active worktree
- integration of Contributor Agent output
- evidence quality and AC mapping
- run-log and tracker updates
- final PR-ready output

Contributor Agents may perform bounded phases, tasks, branch slices, tests, QA checks,
or documentation only when the specification names those boundaries. They return
changed-file summaries, commands run, evidence, risks, and unresolved questions. If
they are not available, the Lead Agent performs the phases directly and records that in
the run log.

Work runs in a single active worktree or stack lane for the approved review artifact.
The Lead Agent orders delegated work so overlapping file work is serialized. Do not let
Contributor Agents overwrite one another's edits. When two tasks may touch the same
file, sequence the tasks and reconcile the diff before continuing.

Prefer fresh-context agents for independent QA and verification passes. A QA agent may
focus on functionality, performance, code hygiene, security, accessibility, standards,
or stack no-drift, depending on the specification. QA agents read the current
specification, run log/tracker record, relevant evidence, and focused code scope; they
do not modify code.

Execution tracking follows the repo's declared system:

- **Zazz Board**: load `zazz-board` and update implementation progress, delegated
  Contributor Agent task progress, notes, locks when required, statuses, and evidence
  links through the board.
- **Jira**: load `jira` and use repo-provided or Deliverable Owner-provided Jira issue context;
  do not assume live Jira access unless the repo declares it.
- **Other tracker**: follow the repo-declared tracker workflow.
- **Local run log only**: keep the run log and PR evidence current.
