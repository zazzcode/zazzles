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
| `agent/assets/skills/zazzles-dependency-remediation/guides/audit-recommendations.md` | Read evaluator 3 fields and route each next step. |
| `agent/assets/skills/zazzles-dependency-remediation/playbooks/runtime-upgrade.md` | New playbook: the runtime item first, its blast radius and pins. |
| `agent/assets/skills/zazzles-dependency-remediation/process/03-plan.md`, `SKILL.md`, `playbooks/no-upgrade-replacement.md` | Point planning at the Audit plan, the runtime item and the replacement design. |
| `.zazz/specifications/agent/` | This contract and the series index. |

Audit stays deterministic and spends no model tokens. Judgment over the options Audit names
belongs to the planner. The framework stays npm and pnpm; Composer and Python remain out of scope.

## Acceptance

| Criterion | Evidence |
| --- | --- |
| Guidance | `go test ./agent/...` passes, including the planning-card and plan-row budget checks. |
| Re-audit | vuln-nextjs-fixed is re-audited with an Audit build from this stack into a new run folder. The evaluator 3 companion records its runtime baseline and plan. |
| Re-plan | A planner on the most capable model writes the plan from that audit, and an independent reviewer judges it. Every covered copy routes to an Audit action or next step without registry version research. Gaps are logged as framework feedback. |

## Results

Pending the re-audit and re-plan.
