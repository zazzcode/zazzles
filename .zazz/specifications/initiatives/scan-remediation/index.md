# Code Scan remediation

[Specification history](../../index.md#code-scan-remediation) · Code Scan and Remediation · Started 2026-12-31

**State:** specifications written. 00a, the folder of the plans, is built for Audit. Of Code Scan, the plan as JSON is begun with 01a and 01b.
**Owner:** the project owner.

## What it is

After a Code Scan, the owner sorts shared code and routes into phases on a page. Agents write a short specification for each,
and the fix waits for the owner's yes. Phases are ordered batches of work to implement in sequence (release cadence is the
owner's choice), and each later scan plus Agent verification checks off what is gone.

The reasons and the owner's decisions stand in the [proposal](../../../proposals/code-scan-remediation-plan.md). The
[implementation plan](implementation-plan.md) has the shared rules and the order of the work, and the
[workflow guide](workflow.md) outlines the phase, worktree, and two-PR flow.

## Scope

| In | Out |
|---|---|
| The plan, the phases, the work file and the page | How accurate findings are: [Scan review finding reduction](../scan-review-finding-reduction/index.md), [Declared facts](../scan-declared-facts/index.md) |
| The texts for the Agent: specification, two pull requests, new scan, decisions | Dependencies: [Audit remediation planner](../audit-remediation-planner/index.md) |
| Strategy cards and starter files, where this way of work needs a change | New kinds of weakness or repair |
| The folder of the plans and its setting, also for Audit | What Audit plans, and how |
| Trials on samples and on a real application | Merging, which stays with the owner |

## Specifications

| # | Specification | What works after it |
|---:|---|---|
| 00 | [One folder for the plans of both tools](00-plans-folder.md) | Audit and Code Scan find their plan in one place, which a setting can change |
| 01 | [The plan](01-plan-record.md) | A saved scan gives a plan as JSON |
| 02 | [The work file and its commands](02-work-file-and-commands.md) | Progress is saved and checked |
| 03 | [The page](03-plan-page.md) | The owner makes phases and sees the progress |
| 04 | [Specification, yes, fix](04-specification-and-two-pull-requests.md) | The Agent works from the plan |
| 05 | [Phases, new scans and decisions](05-phases-scans-and-decisions.md) | The work goes on through several scans |
| 06 | [Strategy cards and starter files](06-strategy-cards-and-starter-files.md) | Several findings of one route are repaired together |
| 07 | [Trials](07-trials.md) | The whole way is proven, and refined |

## Documents by date

| First recorded | Document |
| --- | --- |
| 2027-01-01 | [00 — One folder for the plans of both tools](00-plans-folder.md) |
| 2027-01-01 | [Workflow guide](workflow.md) |
| 2026-12-31 | [01 — The plan](01-plan-record.md) |
| 2026-12-31 | [02 — The work file and its commands](02-work-file-and-commands.md) |
| 2026-12-31 | [03 — The page](03-plan-page.md) |
| 2026-12-31 | [04 — Specification, yes, fix](04-specification-and-two-pull-requests.md) |
| 2026-12-31 | [05 — Phases, new scans and decisions](05-phases-scans-and-decisions.md) |
| 2026-12-31 | [06 — Strategy cards and starter files](06-strategy-cards-and-starter-files.md) |
| 2026-12-31 | [07 — Trials](07-trials.md) |
| 2026-12-31 | [Implementation plan](implementation-plan.md) |
| 2026-12-31 | [Mockups](mockups/README.md) |

## Related work

- [The page of a remediation plan](../../../standards/remediation-plan-page.md): the rules of the page that both tools share.
- [Plan file and work file of Audit](../audit-remediation-planner/04b-plan-and-work-files.md): the form that this initiative takes over.
- [How the owner answers a decision](../../agent/owner-decisions.md): standing answers, and the pull request of a plan.
- [Source remediation workflow](../source-remediation/index.md): the loop of 2026-12-15, not built. Its order lives on here, and its
  [rules that a team cannot change](../../agent/source-remediation-workflow/02-the-loop.md#8-rules-a-team-cannot-change) hold.
