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
chained previews and unresolved artifact evidence. Keep unverifiable bundled coverage
(`guides/checkpoints.md` Objective) apart from the lockfile totals.

## Phases

| Order | Phase | Owner | Status and next checkpoint | Brief |
| --- | --- | --- | --- | --- |

Link a brief per in-scope phase with work remaining, including final verification. A brief can
link acceptance rows already owned by another phase. A completed phase gets one row with its
evidence link and exit state. Mark excluded phases with their reason and applicable handoff.
Phase briefs own acceptance and test dispositions. Tracks own work order and bases. Item
specifications own changes.

## Integration

`.zazzles/runs/<run-id>/plan/integration.md` holds a numbered step list: (1) create the local
integration branch from the starting commit (its name is a numbered C2 question with a default); (2)
per item in apply order: branch from the integration head, implement, verify, review independently,
then the Lead fast-forwards the branch to the reviewed head locally. Link the track's starting
revision and lock rule. (3) Run the combined checks `AC-INT` on the final head,
with start, readiness and stop commands (or the repository script) for server-backed checks.
Name the unit of each count, with the production and development split when computable. Link the
current phase handoff.

### Alternate sequences

A held mandatory prerequisite blocks every dependent item. Advance an alternate only after
its common gates pass, or after the committer approves separate criteria for that route and
each criterion has passing evidence. Record those criteria, their scope and the cumulative
gates required when held work resumes. At C2, verify each alternate against the ledger's
prerequisites and the phase's shared gate requirements.

When a later independent item has advanced integration, resolve the original hold and resume
the held item from the current reviewed integration head. Recompute the cumulative preview,
dependency prerequisites and structural, audit and functional gates on that head. Obtain
authorization for any changed contract and independently review the resumed result before
fast-forwarding integration.

For each authorized alternate sequence, record the hold and resume triggers, decision owner,
apply order, and expected result while the item is held. Link the selected start for each
affected item in its track. Before resuming, verify the actual starting head and all cumulative
prerequisites, including any proof that requires a particular dependency state. Name who
repeats the preview on that base, where it is retained, and the expected lockfile and audit
deltas. Link the phase acceptance rows under Structural and advisory expectations by gate
in `templates/plan-phase.md`, with the expected command outputs and exit results on each
permitted base. Retain original previews and check results by branch and
revision. Investigation reports link to the integration route and phase acceptance rows.

Name the checkpoint and independent review before integration, and the combined gate for the
resulting head. Leave the item held if the alternate start is unauthorized, a prerequisite or
preview result is missing, or changed results require a new decision.

### May run concurrently

| Activity | May overlap with | Lane scope (host-wide or per checkout) | Shared resources |
| --- | --- | --- | --- |

State whether more checkouts are permitted for this run, what they share (ports, stores) and any
cap on concurrent agents. Rules: `guides/parallel-work.md`.

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
