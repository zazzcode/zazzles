# <run-id> remediation plan overview

State the goal, delivery target and exact starting revision, current phase and status, and a
link to blockers in `.zazzles/runs/<run-id>/run-state.md`. Give starting and current counts with their units. Save as
`.zazzles/runs/<run-id>/plan/00-overview.md`.

The run’s root plan introduces the work and routes assignments. Use this overview for
phase status, authority, verified inputs and coordination.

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

Use the decision names Scope, Plan approval, Implementation approval, Plan change, Draft publication
and Review follow-up. Tier 1 patch or minor batch; Tier 2
compatible major; Tier 3 major with application change. Greenlit means implementation approval recorded for that item.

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
Phase briefs own acceptance and test dispositions. Tracks link the integration table for order and bases. Item
specifications own changes.

### Scheduling rules

Score each proposed upgrade or replacement by the highest effective audit severity it clears,
including transitive members. Prefer the advisory ordering band and fall back to its reported severity.
An item that groups several units takes their highest severity. A test or design prerequisite inherits
priority from the highest-priority item it unblocks. Record that link beside the work item.

Schedule `W00` first. When Audit moves a runtime, schedule its migration and proved prerequisites
before dependent items. Place W01 and its prerequisites first in the remediation order.
Order subsequent waves by ready patch and minor refreshes (including eligible parent-led changes),
then compatible majors, other migrations and substantial replacements.
Keep each no-upgrade path visible with its controller, behavior to preserve and next
decision, and size removal from observed usage.
Within each wave, order ready items by critical, high, moderate, then low, using the lowest
Audit `rank` at that severity to break ties. With no `rank`, break ties by production before
development, then the smaller change, then package name, and state which rule decided. Keep informational and unknown-severity items after
those four bands within their wave. Put prerequisites before their dependents. Show urgent work
whose severity warrants a different order, what blocks it, and which independent items can proceed.
Investigate urgent paths early even when their implementation belongs in a later wave.

## Integration

`.zazzles/runs/<run-id>/plan/integration.md` holds the one table of apply order and starts
(`Order | Item | Start`; the ledger and tracks link it) and a numbered step list: (0) the independent plan review and any separate investigator
confirmations, each naming the checkpoint or item that consumes it; the plan review comes first
and the committer's reply, when one is requested, follows it, and the run state never says
otherwise; (1) create the
local integration branch from the starting commit (its name is a numbered plan approval question with a
default; the commit is the checkout's current head, with the dependency-input diff from the audited
revision recorded as empty, per `process/03-plan.md`); (2)
per item in apply order: branch from the reviewed start, implement, verify and review independently.
For integration, regenerate and verify changes whose start differs, then the Lead fast-forwards
the integration branch to the reviewed head locally. Derive the combined scope from the union of applied item path lists. Link each item's track for its lock rule. (3) Run the combined checks `AC-INT` on the final head,
with start, readiness and stop commands (or the repository script) for server-backed checks.
Distinguish native advisory entries, distinct advisory IDs and occurrences. Name the unit of each count, with the production and development split when computable. Link the
current phase handoff.

### Alternate sequences

A held mandatory prerequisite blocks every dependent item. Advance an alternate only after
its common gates pass, or after the committer approves separate criteria for that route and
each criterion has passing evidence. Record those criteria, their scope and the cumulative
gates required when held work resumes. At plan approval, verify each alternate against the ledger's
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

### Rules common to every track

Tracks restate none of these. **Deliverable:** one local branch per item from the reviewed start.
Record independent drafts and prerequisite stacks per `process/03-plan.md`. **Start:**
the integration table above owns order and starts; tracks link it. Write exact commits and branch
names, or `pending implementation approval` for a spec, branch or PR that does not exist yet; an unrendered placeholder
or "unset" fails the plan approval readiness check (placeholders such as `{{BASE}}` belong only in PR bodies). Acceptance
numbers are computed per item start from the chained preview; a held or failed item is skipped and
the plan states the chain's expected results without it; the ledger's Requires lists real
prerequisites only. **Lock rule:** the package manager generates each item's lock on its start;
locks are never merged by hand. **Gates:** the phase brief's rows; a stacked layer's scope command
is `git diff --name-only --no-renames <layer base>..HEAD`; heavy checks name their resource lane.
**Entry and exit:** entry is implementation approval and satisfied prerequisites at the listed start.
Record independent review and, for combined verification, the integration head advanced. **Agent:** one agent owns a track end to end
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
