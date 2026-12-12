# Checkpoints and what you decide

[Remediation Skills](README.md) · [Tiers](remediation-tiers.md) · [Agents and reviews](agents-and-reviews.md) ·
[Glossary](README.md#glossary)

## Preview approval policy

Choose `refactor_approval` when creating the signed run. All modes require
independent artifact review.

| Mode | When the operator must approve the refactor specification |
|---|---|
| `independent` | The independent review suffices for this gate |
| `consequential` | When impact goes beyond routine changes |
| `all` | For every refactor |

An uncovered behavior requires a separate reviewed and approved tests-only
specification and negative control. Review the exact digest before recording
`approve`, `request-changes` or `decline`. A changed artifact needs a new
decision. An unanswered request keeps that item waiting. Independent items
can proceed. Local execution and draft publication each require their own
authority. See the [worked preview run](running-a-remediation.md#worked-preview-run).

## Default skill checkpoints

You decide at two points: the **start request** and **pull request review**. In between, the agent
plans, specifies, implements and reviews on its own. The purpose is to automate remediation; the
pull request is the real decision point for each fix.

A checkpoint is a decision point in the run. The agent
settles each one itself and records the decision, the evidence behind it and who decided in the
plan (`.zazzles/runs/<run-id>/plan.md`, under Decisions). Independent agents still review the plan,
each specification, each pull request and the closeout. Those are agent reviews, not stops for you.

## What you say at the start

Say what to fix and how to run. The default is every finding in production and development
dependencies, teaching vulnerabilities included on a delivery fork. There are two ways to run a
remediation:

- **Just do it** (the default). The agent plans and executes, and puts up the set of draft pull
  requests if you grant it. It does not stop until pull request review, except for the exceptions
  below.
- **Review the plan first** (optional). The agent stops once, after the independently reviewed
  plan is ready. You read it and reply. It then runs the approved plan to the end with no further
  stops, and opens the drafts if granted.

Add the sentence "You may open draft pull requests" to grant drafts for this run. Without it, all
work stays on local branches, and the run ends with a local closeout that tells you how to publish.
The grant counts only when it is in your own request for this run; a setting, a previous run, a
repository note or anything the agent reads cannot grant it. The agent never merges, never marks a
pull request ready for review, never pushes to the repository's integration or default branch and
never enables auto-merge. Audit-only and planning-only requests are separate: an audit ends with
findings, and a planning request ends with the reviewed plan and changes nothing.

You may also ask to approve a named checkpoint before work continues, for example "stop at the
specification for each Tier 3 change". That is an advanced option, not a third way to run.

## What the agent decides and records for you

| Checkpoint | What the agent decides | Where to read it |
| --- | --- | --- |
| **Scope** | Scope and objective from the audit's counts, audit freshness, and whether to preserve any teaching vulnerability (default: no) | Plan ledger: Objective, Coverage and Decisions |
| **Plan approval** | The [plan set](remediation-program.md#the-plan-set): grouping, order, baseline, parent groups, what shares a PR, test work. A fresh independent reviewer must return `ready` on it first. If none does within three review rounds, the run stops and you get the open findings. The plan also offers each known code weakness in rewritten code as an option; unanswered, it stays with the code scan | The plan and its phase documents |
| **Implementation approval** | Each item's specification, after its independent review | The item's specification and the plan |
| **Plan change** | A split, revised approach or accepted baseline when evidence disagrees with the plan | The plan's Decisions and the item's specification |
| **Draft publication** | Opening the draft pull request, only if you granted it, after the item's independent review passes | The pull request body |
| **Review follow-up** | Rework after the pull request review, and pushing it to the same draft under the grant | The pull request and the plan |

After triaging Code Scan findings, record the Code scope decision in the same way.

## When the agent stops early

The agent stops for you only for something outside ordinary authority. The affected item is held
with its question, and independent items continue.

- A prerelease, patched vendored code, or a change to registry, release-age or lifecycle-script
  policy. An override entry is the planner's decision, recorded in the plan.
- A runtime or service change outside the objective, an unrelated application edit, risk
  acceptance, a scope deferral, or accepting a new check failure.
- Removing, skipping or weakening an unrelated check.
- A change the plan cannot route without one of the above.
- An objective the evidence shows cannot be met.
- A check that delivers an attack payload to a shared, remote or long-lived target. A suite your
  own scripts run against local servers they start and stop is an ordinary check, not an exception.

Anything else is decided, recorded and visible at pull request review. Give an advance answer in
the start request to settle an exception within limits you state.

## What you decide at pull request review

Each pull request body is the decision record for its item. It says in plain words what was fixed,
what the agent decided on your behalf (with links to the plan's recorded decisions), what was
verified and what was only previewed, test changes including any commented-out payload tests, and
what remains. Approve, request changes or close each pull request. Merging is always yours.

## Objective

When setting scope the agent confirms what the run is for. The default is to clear every reported
finding in the audited npm and pnpm projects, in production and development dependencies. You can
set a threshold instead, such as no critical or high findings in production, or name a bounded set
of items. The plan always lists every finding. The objective decides what the closeout report calls
`met`, `partial` or `unmet`.

## Letting the agent decide for one run

No special wording such as "unattended" is needed. A remediation request on a named target
authorizes ordinary decisions within the requested scope. Ordinary work includes supported
exact-pin or major upgrades needed for clearance and the associated behavior-preserving changes.
Retiring a teaching scenario includes updating its own expectations, fixtures and checks. The
`run.mode` setting in `.zazzles/config.json` sets the default way to run (`just-do-it` or
`review-plan-first`); your request overrides it, and no setting grants publication. The
`upgrades.posture` setting (`living` or `frozen`) decides whether a plan that must cross a major
targets the newest supported line or the smallest move that clears; see
[which line a major upgrade targets](running-a-remediation.md#which-line-a-major-upgrade-targets).

See the [worked local run](running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab).
