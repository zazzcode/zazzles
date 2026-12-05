# Dependency remediation plan

## Run

| Input | Value |
| --- | --- |
| Run ID | `<run-id>` |
| Input path | `<findings location>` |
| Input copy | `.zazzles/runs/<run-id>/findings.json` |
| Schema | `zazzles.audit/v1` |
| Generated at | `<findings timestamp>` |
| Target revision | `<current revision and findings revision>` |
| Audit scope | `<scope>` |

| Project | Lockfile | Input SHA-256 | Current SHA-256 | Freshness |
| --- | --- | --- | --- | --- |

## Coverage

List audited npm and pnpm project and record/member counts, non-audited supported projects with
status and reason, and discovery or audit limits. List other ecosystems separately with project
directory, ecosystem, original audit status and reason, and supplied library count. These projects
are visible at C1 and outside the current planner. Include the build and test commands, command
working directories and sources in the plan presented at C2.

## Decisions

| Checkpoint | Question | Answer | Time |
| --- | --- | --- | --- |

## Open questions

| Checkpoint | Question | Recommended answer | Effect |
| --- | --- | --- | --- |

## Units

| ID | Project | Workspace | Change | Size | Tier | Members | Worst severity | Scope | Usage | Readiness | Work items |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

For each unit, include its fix mechanism, tier reason, release evidence, affected call sites and
readiness rationale. Identify members by library, installed version and workspace. Keep unresolved
units visible and mark each unit based on stale inputs.

## Replacement items

| ID | Project | Workspace | Members | Worst severity | Scope | Usage and behavior to preserve | Work items |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Deferred

| Project | Workspace | Members | Committer's reason | Decision |
| --- | --- | --- | --- | --- |

## Work items

| ID | Kind | Units | Depends on | Specification | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- |

After the table, explain each planned PR boundary, its highest cleared severity and the reason it
is a batch or stands alone. Link priorities carried by test and design prerequisites to the work
they unblock. List blockers and the independent work that can proceed.
