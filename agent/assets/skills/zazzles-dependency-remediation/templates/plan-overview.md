# <run-id> remediation plan overview

State the goal, delivery target and exact starting revision, current phase and status, and a
link to blockers in `.zazzles/runs/<run-id>/run-state.md`. Give starting and current counts with their units. Save as
`.zazzles/runs/<run-id>/plan/00-overview.md`.

## Read this plan

| When | Read |
| --- | --- |
| Check scope or delivery | [Authority](#authority) and linked directives |
| Check an input or finding owner | [Inputs and ledger](#inputs-and-ledger) |
| Implement or review an item | Its [phase brief](#phases), track, and greenlit specification |
| Integrate or close out | [Integration](#integration) and the current phase gate |
| Resume as Lead | This overview, `.zazzles/runs/<run-id>/context.md` and `.zazzles/runs/<run-id>/run-state.md` |

Name the installed skill root and framework revision on one line so bare skill paths resolve; write every skill path in a plan relative to that root or as a link,
and link each item row to the playbook that governs it: `<skill root>` at `<framework revision>`.

### Glossary

C1 scope and objective; C2 plan approval; C3 specification greenlight; C4 contract change; C5 first
draft publication; C6 review disposition and rework publication. Tier 1 patch or minor batch; Tier 2
compatible major; Tier 3 major with application change. Greenlit means C3 recorded for that item.

## Authority

Record the objective, scope, decision owner, run authority and delivery decision. Identify
the reference lab and preservation exceptions when applicable. Link to the actual decisions.

## Inputs and ledger

| Evidence | Original path and schema | Scope and target SHA | SHA-256 and coverage |
| --- | --- | --- | --- |
| Dependency Audit findings | <path, zazzles.audit/v1> | <scope, projects, workspaces and input revision> | <report hash, lock digest table and audit status> |
| Remediation companion | <relative path, zazzles.audit.remediation/v1 or absent> | <linked findings receipt> | <declared and verified SHA-256 or gap> |
| Code Scan findings, if requested | <path and schema> | <configured scope and scanned SHA> | <report hash, coverage and known scenario inventory> |

Link the full ledger at `.zazzles/runs/<run-id>/plan.md` for every record and affected path.
Each has a phase, track, item and owner or a named blocker or approved exception. Cite the
per-base and chained previews and unresolved artifact evidence. Keep unverifiable bundled coverage
(`guides/checkpoints.md` Objective) apart from the lockfile totals.

## Phases

| Order | Phase | Owner | Status and next checkpoint | Brief |
| --- | --- | --- | --- | --- |

Link a brief per phase with work remaining. A phase already complete from supplied evidence gets
one row with its evidence link and exit state, no brief. A later phase has a brief, or one line
naming the acceptance criteria and closeout step that constitute it, or "outside this plan" with the
handoff. No row has an owner and nothing else. List excluded phases with their reason. Phase briefs own
acceptance and test dispositions. Tracks own work order and bases. Item specifications own changes.

## Integration

`.zazzles/runs/<run-id>/plan/integration.md` holds a numbered step list: (1) the combined
candidate's base and name (the integration or base branch name is a numbered C2 question with a
default name); (2) how each item's non-lockfile changes reach it, and how lockfile and generated files inside
item commits are excluded or regenerated when commits are applied; (3) lock regeneration
with the package manager; (4) regeneration of repository-required generated files; (5) the combined
checks and final gates, with start, readiness and stop commands (or the repository script) for
server-backed checks; (6) independent review. Merge in order or one combined branch is a C2
decision with a recommended default. For each item marked likely held or with alternative routes,
preview its integration outcome (lock digest and audit counts) or state that it was not previewed
and who will. Name the unit of every count: native advisory entries, distinct advisory IDs or
occurrences, with the production and development split when computable. Link the current phase
handoff.

### May run concurrently

| Activity | May overlap with | Lane scope (host-wide or per checkout) | Shared resources |
| --- | --- | --- | --- |

State whether more checkouts are permitted for this run, what they share (ports, stores) and any
cap on concurrent agents. Rules: `guides/parallel-work.md`.

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
