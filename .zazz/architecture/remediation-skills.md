# Remediation Skills design

[Module](../../agent/README.md) · [User documentation](../../docs/agent/README.md) ·
[Series contract](../specifications/agent/contract.md) ·
[Planning specification](../specifications/agent/01-skill-and-plan.md) ·
[Tier 1 specification](../specifications/agent/03-tier-1-minor-bumps.md)

## Runtime boundary

The user's coding agent reads the installed Markdown skills in the target repository. The first
increment reads Dependency Audit `zazzles.audit/v1` output for npm and pnpm. It has no separate
runtime or model. Offline Go tests validate the assets without importing the scanner or audit
packages. The target's rules take precedence throughout the workflow.

| Role | Shipped entry point | Responsibility |
| --- | --- | --- |
| Lead | [`zazzles-dependency-remediation`](../../agent/assets/skills/zazzles-dependency-remediation/SKILL.md), [`zazzles-spec-builder`](../../agent/assets/skills/zazzles-spec-builder/SKILL.md) | Plans work, writes specifications, relays decisions and manages draft delivery. |
| Spec reviewer | Spec builder review mode | Reviews the specification and returns the checklist report. |
| Implementer | [`zazzles-spec-driven`](../../agent/assets/skills/zazzles-spec-driven/SKILL.md), [`zazzles-pr-builder`](../../agent/assets/skills/zazzles-pr-builder/SKILL.md) | Runs the greenlit item, verifies and records evidence, and packages local commits. |
| PR reviewer | [`zazzles-pr-review`](../../agent/assets/skills/zazzles-pr-review/SKILL.md) | Reviews the pinned draft or local branch and writes its report. |
| Committer | C1 through C6 | Chooses scope, approves the plan and each specification, resolves changes and controls publication and merge. |

A run adds three short-lived roles: read-only investigators that establish which parent release
clears a pinned, bundled or nested copy, a baseline implementer that captures the regression
baseline before any change, and a closeout reviewer that checks the final reconciliation against
the objective. An optional sixth skill, `zazzles-stacked-prs`, holds the mechanics of dependent
pull requests. The [03.1 specification](../specifications/agent/03-1-parent-upgrades-and-closeout.md)
owns these additions.

Each skill's references resolve from its own skill directory or through an explicitly named
companion. Target rules, settings and run artifacts use target paths. The planning agent writes
under `.zazzles/runs/`. It updates `.zazzles/config.json` only when the committer asks at C1 or C2
to keep a setting for future runs.

## Installation

The POSIX shell installer reads the target's skill folders, harness markers, and paths
named in its rule files. It proposes a primary and pointers and prints the file plan
before writing. Its only persistent writes are under the selected skill folders and
`.zazzles/`. It resolves supported in-target aliases to real folders and writes rule-file
recommendations for the committer to apply.

The manifest records placement, source revision, managed paths and SHA-256 hashes.
Updates preserve local edits, verification reports drift, and uninstall removes
unmodified managed files. The committer can keep the generated setup guide and
team settings alongside the installed skills. [Installer specification](../specifications/agent/02-install.md) ·
[User guide](../../docs/agent/installing.md)

## Inputs and triage

Intake locates the supplied findings or the default `.zazzles/runs/findings.json`, checks the schema,
and compares each audited lockfile's bytes against its recorded SHA-256. Stale or unverified
projects need a C1 choice. Projects outside audit coverage and audit limits appear as coverage gaps.

A remediation unit is keyed by project, ecosystem, workspace member, package to change and target
version. Each finding record/workspace pair belongs to exactly one active unit, replacement or
committer-approved deferral. A parent change merges another member only when its dependency
evidence supports clearance across the applicable paths. Triage reconciles exact installed versions,
registry publication, advisory ranges and package change evidence. It records unresolved targets
as questions and uses the lowest stable clearing version unless the committer authorizes another.

The usage inventory covers imports, called APIs, configuration, implicit framework features,
build/test-only use and transitive boundaries. Compare it with breaking changes from publisher
release notes, migration guidance or exported APIs. Usage informs compatibility and safety-test
readiness. Coverage counts and severity come from the audit evidence.

| Provisional outcome | Conditions | Plan treatment |
| --- | --- | --- |
| Tier 1 | Low-risk patch or minor with compatible APIs and peers | Batch up to ten per project and ecosystem. Add test work when the committer asks. |
| Tier 2 | Major or breaking change with no expected application edits. A `0.x` minor is treated as major. | One unit per upgrade item by default. Eligible units can group by severity on request. Plan a prerequisite test item for `partial` or `none` readiness. |
| Tier 3 | Application compatibility requires changes or remains uncertain at higher risk | Own upgrade item. Plan a prerequisite test item when existing coverage is inadequate. |
| Replacement | No suitable maintained fixing version | Three linked items for replacement design, tests, and refactor. |

Readiness comes from existing tests that reach the affected boundary and assert behavior that would
fail if it changed. The grades are `covered`, `partial`, `none`, and `no test setup`. In the final
case, C2 offers a manual checklist or a separate minimal-setup item.

## Checkpoints and plan

C1 groups scope, coverage, freshness, readiness, replacement candidates and unresolved target
questions. C2 shows units, tier reasons, planned PR boundaries, dependencies and commands. The
recommended order uses the highest effective severity a change clears, including transitive members.
Prerequisites inherit the priority of the work they unblock. Audit rank breaks ties. The committer
can choose a different order and eligible grouping. Record questions, replies, effects and unresolved
choices in the plan. Scope and
grouping can use configured presets. C2 plan approval always requires an explicit reply. An
unattended run records recommendations and stops at the first unanswered checkpoint.

The plan gives each test prerequisite and dependent upgrade or refactor its own work item. The
remediation specification template records units and advisories, usage, decisions, observable
acceptance criteria and evidence.

## Work-item execution

The shared process prepares the specification, starts the implementer after C3, verifies results,
and stages delivery and review at C5 and C6. The item's playbook supplies its entry criteria,
TDD entry point, change, verification and escalation. The Tier 1 playbook uses the existing build
and suite for the baseline, checks package-manager-authored lockfile changes, and isolates failing
units by bisection. The Lead relays C4 decisions and updates the plan and current specification,
then the implementer verifies the surviving batch and compares advisory IDs and aliases against a
same-scope re-audit.

A fresh agent session receives the rendered role prompt and returns its result to the item's run
directory. Reviewers may write only their reports. Tier 1 spec review can use the Lead's checklist
pass when the committer allows it. A separate PR reviewer checks the pinned local or remote change
against target standards, the item contract and remediation evidence. The implementer reworks
findings, and publication stays gated on the corresponding committer decision.

[Recorded trial evidence](../evaluation/remediation-skills-results.md)
