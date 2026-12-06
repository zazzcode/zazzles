# Dependency remediation plan

This is the run's full ledger. The plan set in `.zazzles/runs/<run-id>/plan/` is built from it:
the overview from `templates/plan-overview.md`, briefs from `templates/plan-phase.md`, one
track document per track, and the integration spec. Keep the ledger and the plan set consistent; each change gets a **Revisions** row here and a
change-log entry in the affected plan document.

## Run

| Input | Value |
| --- | --- |
| Run ID | `<run-id>` |
| Input path | `<findings location>` |
| Input copy and SHA-256 | `.zazzles/runs/<run-id>/findings.json`, `<digest>` |
| Companion | `<relative path, schema, declared and verified SHA-256 or absence>` |
| Schema | `zazzles.audit/v1` |
| Generated at | `<findings timestamp>` |
| Target revision | `<current revision and findings revision>` |
| Audit scope | `<scope, projects and all intended workspaces>` |
| Code Scan inputs, if requested | `<path, schema, scope, scanned SHA and digest>` |
| Audit command | `<exact command line, or inferred options marked as inferred>` |
| Audit tool | `<absolute path, SHA-256, reported version, tool versions it used, fallback if unavailable>` |
| Planner | `<identity as reported by the harness, or not recorded>` |
| Run mode and draft grant | `<just do it or review the plan first; draft pull requests granted or not; the committer's own words quoted>` |
| First plan | `.zazzles/runs/<run-id>/plan-first.md` and `.zazzles/runs/<run-id>/plan-first/`, digests in `.zazzles/runs/<run-id>/plan-first.sha256` (linked; no digest embedded here) |
| Program phase | `<phase number and name, phases in this engagement, whether a code scan follows>` |
| Training app | `<signals found with sources, or none>`; preservation `<no (default) or the committer's exception>` |
| Comparison run | `<prior framework and app revisions, audit digest, milestones and evidence; or none, or exists and not read>` |

| Project | Lockfile | Input SHA-256 | Current SHA-256 | Freshness |
| --- | --- | --- | --- | --- |

## Objective

| Objective | Success condition | Publication | Delegation |
| --- | --- | --- | --- |

Record the committer's objective in their words, the measurable condition closeout will test, the
C5 and C6 answers given in advance if any, and any delegation grant quoted with its limits.

## Coverage

List unverifiable bundled coverage (no version metadata) here, apart from lockfile totals, with
count, parent package and version and how found, and the method that will check it or the statement
that it closes as an acknowledged residual.

List audited npm and pnpm project and record/member counts, non-audited supported projects with
status and reason, and discovery or audit limits. State each count with its unit. List other
ecosystems separately with project directory, ecosystem, original audit status and reason, and
supplied library count. These projects are visible at C1 and outside the current planner. Record
whether the findings report runtime lifecycle, service lifecycle and container image results, or
`coverage unknown`, and the service and image declarations found in the repository per
environment. Cite the audit and prior investigations for reused facts. List only the missing or
conflicting facts requiring further work, with the affected decision and evidence needed. Include
the build and test commands, command working directories and sources in the plan presented at C2.

## Baseline

| Check | Command and working directory | Reaches | Real service or test double | What it compares (generated-file checks) | Result |
| --- | --- | --- | --- | --- | --- |

Record the install command and policy, runtime and package-manager versions, services with
declared versions per environment, the unit or group each check exercises, and known gaps. Fill
the result from the baseline record after `W00` runs. This table is the one owner of baseline commands and results. The per-item check set lives once in the phase brief; link it. Record observed check times when
selecting a faster verification schedule.

## Decisions

| Checkpoint | Question | Answer | Decided by | Time |
| --- | --- | --- | --- | --- |

## Open questions

Number questions `Q-<n>`. Any audit option or evidence a next action needs (for example artifact
inspection) is a numbered question. Each is either "decided by the Lead (default, reason)" or "exception: needs the committer"
(the exceptions in `guides/run-authority.md`), and states what it blocks (a checkpoint or an
item) or "deferrable until <point>". No question asks for blanket approval of acceptance
rows or dispositions "as written"; Plan approval (C2) covers the rows it presents.

| Checkpoint | Question | Blocks, or deferrable until | Default | Effect |
| --- | --- | --- | --- | --- |

## Units

| ID | Project | Workspace | Change | Size | Tier | Members | Worst severity | Scope | Usage | Readiness | Work items |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

For each unit, include its fix mechanism, tier reason, release evidence (registry metadata saved
for the exact selected version: engines, peers, publish date and deprecation status; and for
neighbors considered), affected call sites and
readiness rationale. Keep the decision record for each item current when a scope or approach
changes. Record what changes, why, the effect on the verification, and the owner of any
residual path. For each proposed item, record the audit candidate and which installed
paths it applies to. Cite the controlling declaration or advisory evidence when changing the
recommendation. Identify members by library, installed version and workspace. Keep unresolved
units visible and mark each unit based on stale inputs.

| Record or affected path | Phase | Track | Work item and owner | Planned disposition or blocker |
| --- | --- | --- | --- | --- |

Assign each record and affected path. When the report samples paths, reference the full evidence.
A residual, unsupported scope or withheld route has a named owner and next action.

## Parent groups

| ID | Controlling package and range | Mechanism | Units and installed paths | Worst severity | Scope | Investigation | Candidate | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

One row for each change to an application-declared package that would clear paths a plain refresh
cannot. Use `open` until an investigation report exists, then set **Candidate** to the route (`candidate`, `needs-migration`, `none-available` or
`rejected`) and **State** to the evidence level (`open`, `previewed` or `verified`); definitions in
`process/02-triage.md`. Keep paths the group will not clear listed with their owners.

## Replacement items

| ID | Project | Workspace | Members and paths | Severity and scope | Upgrade evidence | Behavior to preserve | Options or design | Work items and next action |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

## Deferred

| Project | Workspace | Members | Committer's reason | Decision |
| --- | --- | --- | --- | --- |

## Work items

| ID | Kind | Units | Depends on | Specification | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- |

**Kind** is `baseline`, `test`, `upgrade`, `replacement`, `refactor`, `retirement` (a teaching
scenario or pin) or `migration` (a runtime, service or toolchain change); a tier follows the
dependency change, and retirement edits do not raise it.

**Depends on** is the only place an item's prerequisites are listed: items, investigations,
evidence steps (`<item-id>-E<n>`, defined in the phase brief) and every `Q-<n>` it depends on. Tracks, briefs and prompts link here.

After the table, name each item's track and link its track document. Record "clears on its start:
yes or no" by link to its preview evidence (preview digests and counts live only in the
investigation or preview report), and mark held items. Explain each planned
PR boundary, its base and whether it is independent or stacked with the reason, its highest cleared severity and the reason it is a batch or stands
alone. Link the overview's Integration section for waves and order, and `.zazzles/runs/<run-id>/run-state.md` for blockers.
Link test and design prerequisites to the work they unblock. When comparing
runs, record elapsed times from a named start event to the same checkpoints. Compare audit
coverage, first ready unit, baseline outcomes, audit deltas and review rework. Mark milestones
without evidence pending and carry the comparison forward as each is reached. Set up the
wave and clearance ledger by copying `templates/phase-timing.md` to
`.zazzles/runs/<run-id>/phase-timing.md`.

## Agents

| Role | Item or group | Model | Prompt | Result | State |
| --- | --- | --- | --- | --- | --- |

## Revisions

| Time | Changed | Reason and evidence |
| --- | --- | --- |
