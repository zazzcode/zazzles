# <run-id> remediation plan overview

State the goal, delivery target and exact starting revision, current phase and status, and
largest blocker. Give starting and current counts with their units. Save as
`.zazzles/runs/<run-id>/plan/00-overview.md`.

## Read this plan

| When | Read |
| --- | --- |
| Check scope or delivery | [Authority](#authority) and linked directives |
| Check an input or finding owner | [Inputs and ledger](#inputs-and-ledger) |
| Implement or review an item | Its [phase brief](#phases), track, and greenlit specification |
| Integrate or close out | [Integration](#integration) and the current phase gate |
| Resume as Lead | This overview, `.zazzles/runs/<run-id>/context.md` and `.zazzles/runs/<run-id>/run-state.md` |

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
one row with its evidence link and exit state, no brief. List excluded phases with their reason. Phase briefs own
acceptance and test dispositions. Tracks own work order and bases. Item specifications own changes.

## Integration

Link `.zazzles/runs/<run-id>/plan/integration.md` for apply order, resource lanes, held work,
chained lock regeneration, final gates and independent review. Link the current phase handoff.

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
