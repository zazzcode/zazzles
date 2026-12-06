# Zazzles Remediation Agent Framework user documentation

[Zazzles documentation](../README.md) · [Framework module](../../agent/README.md) ·
[Remediation philosophy](../philosophy.md)

Start with the [install, audit, plan and execute example](running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab)
for a first run. Use [the program phases](remediation-program.md#phases) to choose dependency
or code remediation, and [checkpoints](checkpoints.md) to set unattended authority and limits.

The Zazzles Remediation Agent Framework is a set of Remediation Skills, with playbooks, guides and
templates, that your own coding agent follows in your repository. [Install the skills](installing.md),
then follow the generated `.zazzles/SETUP.md`. The framework plans npm and pnpm dependency
upgrades for production and development dependencies, captures a regression baseline before any
change, carries each fix through a greenlit specification, verification and independent review
into a draft pull request, and closes the run with a report of what was and was not cleared.
Dependency remediation is one phase of a [remediation program](remediation-program.md) whose goal
is to remediate every security vulnerability, dependency and code findings alike.

## Install once, commit, and keep it

The framework is meant to live in your repository. Install it, commit it and leave it in place.
Vulnerabilities are published against dependencies you already have, and code changes, so
Dependency Audit and Code Scan are run again and again over the life of a project. Each new report
starts a new remediation run with the same committed skills.

| Committed and kept | Local and ignored |
| --- | --- |
| The skill folders, `.zazzles/README.md`, `SETUP.md`, `agent-rules.md`, `manifest.json`, your team's `config.json`, and work-item specifications in `.zazzles/specs/` | Each run's plan, baseline, logs and readable audit reports in `.zazzles/runs/`, and raw audit output and your own exports in `.zazzles/ephemeral/` |

Committing the install gives every teammate, cloud session and CI check the same version.
[Update it](installing.md#update) when you take a new Zazzles revision and
[verify it in CI](installing.md#verify-including-in-ci). The specifications that stay in the
repository are the record of why each dependency changed. Uninstall only if you stop using
Zazzles for remediation.

- [The remediation program: phases, training apps, plan set and PR bodies](remediation-program.md)
- [Run a remediation from objective to closeout](running-a-remediation.md)
- [Remediation tiers, Tier 1 and parent-led upgrades](remediation-tiers.md)
- [Review a remediation specification](remediation-specs.md)
- [Decisions at C1 through C6](checkpoints.md)
- [Agents and reviews](agents-and-reviews.md)

## Prepare a functional baseline

A dependency audit reads the resolved packages. To check that an upgrade preserves the
application, choose an ordinary user action that reaches the dependency. For example,
sign in with a seeded test account, save a record and read it back from a fresh session.
For a build tool, exercise its real build or CLI command on a small fixture.

At C2, look at the package scripts, CI workflow and deployment files together. Record the
runtime and package-manager versions, lockfile digest, working directory, exact commands,
service versions and fixture/reset procedure. Check the service image used in CI against
the one used in deployment. If the project uses a database, point the seed command at a
disposable database and confirm a known fixture exists before running the suite.

Before the first dependency change, install from the original lockfile using the project's
install policies. Run the checks and record the exit code, number of tests executed,
and observable results. A command that discovers zero tests or ignores a failed seed
needs a separate functional check. Record which paths use test doubles and which reach a
real service. Keep credentials out of the evidence.

Repeat the same checks after each batch and compare advisory IDs and aliases in a fresh
audit with the original scope. When proposing a new runtime, try the unchanged dependency
tree on it first. Record a separate baseline on the selected runtime before upgrading
packages. If a check cannot run, name the missing service, fixture, binary or permission,
the behavior left unverified, and the smallest step that would restore coverage.

## What planning gives you

Point your coding agent at a [Dependency Audit](../audit/README.md) `findings.json` and ask it to
plan dependency remediation using the `zazzles-dependency-remediation` skill. It checks the audit
against the current lockfiles and tracks every vulnerable library and workspace member in audited
npm and pnpm projects. C1 lists audited projects that use other ecosystems separately so their
findings stay visible outside this plan.

- **Units** group records cleared by one package change in one project and workspace. The usage
  inventory names imports, called APIs, framework behavior and build-only use. It guides the tier
  and test-readiness grade while preserving every recorded library.
- **Tiers** describe the expected size and compatibility risk. Tier 1 is a low-risk patch or minor.
  Tier 2 covers major changes without expected application edits. Tier 3 calls for edits or has
  unresolved compatibility evidence. A dependency without a maintained fixing version gets a
  replacement plan.
- **Work items** show upgrade batches, prerequisites for safety tests and the replacement sequence.
  The companion spec-builder skill provides the remediation specification template.
- **Tracks** group work items by risk class and dependency chain into parallel groups and stacked
  series. The [plan set](remediation-program.md#the-plan-set) is an overview plus one document per
  track, and each track is carried out by one agent.

At **C1**, the agent records audit counts, scope, authority and any explicit
preservation exceptions. At **C2**,
the skill recommends ready compatible upgrades first, then major upgrades and migrations, then
substantial replacements. Severity and audit rank order work within each wave. The plan shows
urgent items that may warrant earlier work, along with their prerequisites.

C2 shows what would share a PR and what would stand alone. Tier 1 can batch up to ten eligible units
per project and ecosystem. Tier 2 stands alone by default, with eligible severity grouping on
request. Tier 3 upgrades and replacement refactors each get their own planned PR.

A plan-only run ends at C2. An unattended remediation run records the reviewed
decisions and continues with the authorized items. Any item that needs a decision outside
the grant remains visible with evidence and an owner.

## Continue from an approved plan

The Lead first has the regression baseline captured, then takes the next ready item. See
[Run a remediation](running-a-remediation.md) for the whole sequence, including parent-led
upgrades, stacked pull requests and the closeout report.

Ask the Lead to take the next ready Tier 1 item. Review the specification at C3 before a separate
implementer changes dependencies. At C4, resolve any failure or change to the contract. At C5,
choose whether the Lead opens a draft PR or keeps it local for independent review. At C6, choose
whether to publish review rework and its report.
