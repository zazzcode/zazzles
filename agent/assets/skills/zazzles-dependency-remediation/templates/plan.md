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
| First plan | `.zazzles/runs/<run-id>/plan-first.md`, SHA-256 `<digest>` |

| Project | Lockfile | Input SHA-256 | Current SHA-256 | Freshness |
| --- | --- | --- | --- | --- |

## Objective

| Objective | Success condition | Publication | Delegation |
| --- | --- | --- | --- |

Record the committer's objective in their words, the measurable condition closeout will test, the
C5 and C6 answers given in advance if any, and any delegation grant quoted with its limits.

## Coverage

List audited npm and pnpm project and record/member counts, non-audited supported projects with
status and reason, and discovery or audit limits. State each count with its unit. List other
ecosystems separately with project directory, ecosystem, original audit status and reason, and
supplied library count. These projects are visible at C1 and outside the current planner. Record
whether the findings report runtime lifecycle, service lifecycle and container image results, or
`coverage unknown`, and the service and image declarations found in the repository per
environment. Include the build and test commands, command working directories and sources in the
plan presented at C2.

## Baseline

| Check | Command and working directory | Reaches | Real service or test double | Result |
| --- | --- | --- | --- | --- |

Record the install command and policy, runtime and package-manager versions, services with
declared versions per environment, the unit or group each check exercises, and known gaps. Fill
the result from the baseline record after `W00` runs.

## Decisions

| Checkpoint | Question | Answer | Decided by | Time |
| --- | --- | --- | --- | --- |

## Open questions

| Checkpoint | Question | Recommended answer | Effect |
| --- | --- | --- | --- |

## Units

| ID | Project | Workspace | Change | Size | Tier | Members | Worst severity | Scope | Usage | Readiness | Work items |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

For each unit, include its fix mechanism, tier reason, release evidence, affected call sites and
readiness rationale. Identify members by library, installed version and workspace. Keep unresolved
units visible and mark each unit based on stale inputs.

## Parent groups

| ID | Controlling package and range | Mechanism | Units and installed paths | Worst severity | Scope | Investigation | Candidate | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

One row for each change to an application-declared package that would clear paths a plain refresh
cannot. Use `open` until an investigation report exists, then `candidate`, `needs-migration`,
`none-available` or `rejected`. Keep paths the group will not clear listed with their owners.

## Replacement items

| ID | Project | Workspace | Members | Worst severity | Scope | Usage and behavior to preserve | Work items |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Deferred

| Project | Workspace | Members | Committer's reason | Decision |
| --- | --- | --- | --- | --- |

## Work items

| ID | Kind | Units | Depends on | Specification | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- |

After the table, explain each planned PR boundary, its base and whether it is independent or
stacked with the reason, its highest cleared severity and the reason it is a batch or stands
alone. Link priorities carried by test and design prerequisites to the work they unblock. List
blockers and the independent work that can proceed.

## Agents

| Role | Item or group | Prompt | Result | State |
| --- | --- | --- | --- | --- |

## Revisions

| Time | Changed | Reason and evidence |
| --- | --- | --- |
