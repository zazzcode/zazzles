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

C1 what to fix (scope and objective); C2 plan approval; C3 specification greenlight; C4 contract change; C5 first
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

Link a brief per phase with work remaining. A phase already complete from supplied evidence gets
one row with its evidence link and exit state, no brief. A later phase has a brief, or one line
naming the acceptance criteria and closeout step that constitute it, or "outside this plan" with the
handoff. No row has an owner and nothing else. List excluded phases with their reason. Phase briefs own
acceptance and test dispositions. Tracks own work order and bases. Item specifications own changes.

## Integration

`.zazzles/runs/<run-id>/plan/integration.md` holds the one table of apply order and starts
(`Order | Item | Start`; the ledger and tracks link it) and a numbered step list: (0) the independent plan review and any separate investigator
confirmations, each naming the checkpoint or item that consumes it; the plan review comes first
and the committer's reply, when one is requested, follows it, and the run state never says
otherwise; (1) create the
local integration branch from the starting commit (its name is a numbered C2 question with a
default; the commit is the checkout's current head, with the dependency-input diff from the audited
revision recorded as empty, per `process/03-plan.md`); (2)
per item in apply order: branch from the integration head, implement, verify, review independently,
then the Lead fast-forwards the branch to the reviewed head (local only; lock and generated files
are generated on that start, never cherry-picked); (3) combined checks `AC-INT` on the final head,
with start, readiness and stop commands (or the repository script) for server-backed checks. Their
scope row is derived from the union of the items' path lists, not hand-written. For
each item marked likely held or with alternative routes, state the chain's expected outcome (lock
digest and audit counts) without it, previewed or not previewed and who will. Name the unit of every
count: native advisory entries, distinct advisory IDs or occurrences, with the production and
development split when computable. Link the current phase handoff.

### Rules common to every track

Tracks restate none of these. **Deliverable:** one local branch per item, each from the integration
head after the previous item; the delivery form is a C5 decision (default when granted: a stack, each draft targeting its predecessor). **Start:**
the integration table above owns order and starts; tracks link it. Write exact commits and branch
names, or `not yet (C3)` for a spec, branch or PR that does not exist yet; an unrendered placeholder
or "unset" fails the C2 readiness check (placeholders such as `{{BASE}}` belong only in PR bodies). Acceptance
numbers are computed per item start from the chained preview; a held or failed item is skipped and
the plan states the chain's expected results without it; the ledger's Requires lists real
prerequisites only. **Lock rule:** the package manager generates each item's lock on its start;
locks are never merged by hand. **Gates:** the phase brief's rows; a stacked layer's scope command
is `git diff --name-only --no-renames <layer base>..HEAD`; heavy checks name their resource lane.
**Entry and exit:** entry is C3 greenlight and the previous item fast-forwarded; exit is the item
reviewed and the integration head advanced. **Agent:** one agent owns a track end to end
(implementation, body fixes, CI repair), reporting about 15 lines per event; reviews stay with
separate reviewers. **Handoff prompt:** at planning write "handoff prompt: written at dispatch";
at dispatch link the prompt rendered from `templates/handoff-prompt.md`.

### May run concurrently

| Activity | May overlap with | Lane scope (host-wide or per checkout) | Shared resources |
| --- | --- | --- | --- |

Evidence steps whose starts are successive integration heads are serial. A step's lane here equals
its lane in the phase brief's evidence-step table. State whether more checkouts are permitted for this run, what they share (ports, stores) and any
cap on concurrent agents. Rules: `guides/parallel-work.md`.

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
