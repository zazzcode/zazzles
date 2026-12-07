# Plan from the Audit report

## Capability

Make the remediation planner take its targets from the Dependency Audit report instead of
researching versions. [Audit spec 10](../audit/10-real-target-recommendations.md) adds evaluator
version 3: a runtime baseline, one consolidated plan per project, and a next step for every copy
the plan leaves. The 2026-12-07 vuln-nextjs-fixed run stalled because the planners researched
what an earlier companion could not name. The owner's direction:

- A runtime bump is acceptable when remediation needs it.
- An end-of-life runtime goes first in the plan.
- When no upgrade exists, the planner writes a refactor or replacement spec.

## Scope

| Path | Change |
| --- | --- |
| `agent/assets/skills/zazzles-dependency-remediation/guides/audit-recommendations.md` | Read supported evaluator 3–5 fields and route each next step. |
| `agent/assets/skills/zazzles-dependency-remediation/playbooks/runtime-upgrade.md` | New playbook: the runtime item first, its blast radius and pins. |
| Remediation skill triage, planning and overview template | Route the Audit plan and its runtime and replacement items into the plan. |
| pnpm ecosystem guide, user overview and asset checks | Document selector scope, describe the coverage boundary and verify installed guidance. |
| `.zazz/specifications/agent/` | This contract and the series index. |

Audit stays deterministic and spends no model tokens. Judgment over the options Audit names
belongs to the planner. The framework stays npm and pnpm; Composer and Python remain out of scope.

## Acceptance

| Criterion | Evidence |
| --- | --- |
| Guidance | `go test ./agent/...` passes, including the planning-card and plan-row budget checks. |
| Re-audit | vuln-nextjs-fixed is re-audited with a pinned Audit build into a new run folder. Record its evaluator version, runtime baseline and plan. |
| Re-plan | A planner on the most capable model writes the plan from that audit, and an independent reviewer judges it. Every covered copy routes to an Audit action or next step without registry version research. Gaps are logged as framework feedback. |

## Results

Pending the re-audit and re-plan.

## Post-merge review corrections

The independent standards and specification review of [PR #82](https://github.com/zazzcode/zazzles/pull/82)
identified conflicts between the installed planner instructions and the published Audit evidence.
Correct the planner and supporting guidance. Keep evaluator behavior and target repositories
outside this correction.

| Criterion | Verification |
| --- | --- |
| Triage carries forward evidenced Audit routes and researches missing or contradictory paths. | Shipped asset checks and a covered-route walkthrough. |
| Runtime migration uses the ledger's `migration` kind, accounts for prerequisites, and holds unavailable impact. | Shipped asset checks and the Audit runtime-impact fixture. |
| Refresh guidance requires a clearing resolution. Partial advisory evidence and uncovered copies remain visible. | Shipped asset checks and the Audit affected-refresh fixture. |
| pnpm overrides preserve approved selector scope. The installed guide names valid ecosystem files. | Compare with pnpm documentation and run the asset reference check and Markdown lint. |

The sample re-audit and independently reviewed re-plan remain separate acceptance evidence.
