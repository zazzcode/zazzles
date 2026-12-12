# Remediation Framework user documentation

[Zazzles documentation](../README.md) · [Framework module](../../agent/README.md) ·
[Remediation philosophy](../philosophy.md)

## Choose the workflow

| Goal | Start here |
|---|---|
| Run the existing skills with a plan and phases | [Default walkthrough](running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab) |
| Use the signed dependency workflow | [Install the preview](installing.md#install-the-workflow-preview) and [run it](running-a-remediation.md#worked-preview-run) |
| Understand the redesign or contribute | [How it works](how-it-works.md) and [commands and tests](workflow-preview.md) |
| Automate dependency and code work | [Mixed runs](remediation-program.md#unattended-mixed-runs) |

The preview is opt-in. It installs its runtime and agent guides into the target.
The signed journal covers dependency findings. The separate Code Scan workflow
keeps its own ledger. Choose one dependency workflow per run.

## Default workflow

Start with the [install, audit, plan and execute example](running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab)
for a first run. Use [the program phases](remediation-program.md#phases) to choose dependency
or code remediation, and [checkpoints](checkpoints.md) to see what you say at the start and what you decide at pull request review.
Terms are defined in the [glossary](#glossary).

The Remediation Framework is a set of Remediation Skills, with playbooks, guides and
templates, that your own coding agent follows in your repository. [Install the skills](installing.md),
then follow the generated `.zazzles/SETUP.md`. The framework plans npm and pnpm dependency
upgrades for production and development dependencies, captures a regression baseline before any
change, carries each fix through a greenlit specification, verification and independent review
into a draft pull request, and closes the run with a report of what was and was not cleared.
Dependency remediation is one phase of a [remediation program](remediation-program.md) whose goal
is to remediate every security vulnerability, dependency and code findings alike.

Dependency Audit names evidenced upgrade routes and records unresolved paths. The framework turns
those routes into reviewed work items and assigns owners to evidence gaps. Your coding agent
carries out the approved items. [From audit to fixed dependencies](../dependency-remediation-flow.md)
explains that split and the three rule layers: package-manager behavior and framework, plugin and
runtime conventions in Audit, and remediation guidance in the skill's ecosystem guides and playbooks.

## Glossary

Other pages link here instead of redefining these terms.

### Checkpoints

The default workflow asks for start and pull request decisions. The preview can also require [exact-spec approval](checkpoints.md#preview-approval-policy). A checkpoint is a decision
point in the run that the agent settles itself and records in the plan with its evidence. Details are in [checkpoints](checkpoints.md).

- **Scope.** After the audit, the agent sets the scope and objective. The default is every
  finding in production and development.
- **Plan approval.** The agent settles the plan, after an independent plan review that returns
  `ready` on the plan as it stands: what changes, in what order, and how each change is checked. A planning-only request ends here. In "review the
  plan first" you read it and reply.
- **Implementation approval.** The agent greenlights each change's written specification after its
  independent review, before any code is touched.
- **Plan change.** If something fails or the approach must change, the agent records what
  happens next, or holds the item when it needs you.
- **Draft publication.** With your grant in the start request, the agent pushes a finished, reviewed branch
  as a draft pull request. Without it, branches stay local.
- **Review follow-up.** The agent handles the reviewer's findings and, under the grant, pushes rework.
- **Code scope.** In a later code phase, the agent records the scope and what to do with each
  triaged Code Scan finding.
- **Just do it.** The default way to run a remediation: no stop until pull request review, except
  for exceptions.
- **Review the plan first.** The optional way to run: one stop after the reviewed plan, then no more.

### Tiers

- **Tier 1.** A small update inside the range your project already allows: a patch or minor release
  with compatible APIs. Up to ten such units from one project can share a pull request.
- **Tier 2.** A major, `0.x` minor or other breaking update that works with your current application code. It usually
  gets its own pull request, with tests first when coverage is inadequate.
- **Tier 3.** A major update that needs changes to your application code. It gets its own pull
  request, with safety tests first.
- **Replacement.** Not a tier: a dependency with no maintained fixing version is replaced by other
  code, after a design specification and a behavior proof.

### Roles

- **Committer.** You: the person who owns the repository and approves changes. You own scope,
  go-ahead, publication and merge.
- **Lead.** The agent that plans, writes specifications, starts the other agents and publishes only
  as you approve. It never implements.
- **Implementer.** A separate agent that applies one phase document of the plan, or an approved
  specification, and prepares local commits.
- **Reviewer.** A separate agent that checks a specification, a draft or local branch, or the closeout
  report. It never reviews its own work.

### Plan terms

- **Finding or record.** One audit entry for a vulnerable library in a project or workspace. The plan
  accounts for every one.
- **Unit.** The records that one package change in one project and workspace clears.
- **Parent group.** Vulnerable copies that only a change to a package you declare (their parent) can
  clear, because the parent pins, bundles or excludes them.
- **Work item.** One planned piece of work with its own specification: an upgrade batch, prerequisite
  tests or a replacement.
- **Phase.** One step of the plan, in the audit digest's order, written as one document that one agent
  applies exactly and commits.
- **Ledger.** The list in `plan.md` that maps every affected copy to its phase or its
  left-open line. The plan aims to take it to zero open findings.
- **Plan set.** `plan.md` plus one document per phase. See [the plan set](remediation-program.md#the-plan-set).
- **Baseline.** Build and test results captured on your unchanged lockfile before any change, and
  repeated after each one.
- **Greenlight.** Explicit permission to implement one item or an allowed group.
- **Closeout.** The final report. It gives every original finding an outcome, states whether the
  objective was `met`, `partial` or `unmet`, and is checked by an independent reviewer.
- **Objective.** What the run is for and how closeout measures it. The default is to clear every
  finding in production and development dependencies.
- **Delivery target.** The repository or fork the run repairs, as opposed to a reference lab that
  keeps its teaching scenarios.
- **Teaching scenario.** An intentionally vulnerable setup in a training app. A remediation run
  retires it on the delivery target unless you ask to preserve it.
- **Integration branch.** The local branch where work items are applied in order, each starting from
  the previous item's reviewed head.
- **Run.** One remediation from audit to closeout, kept in `.zazzles/runs/<run-id>/`.
- **Run authority.** What your start request lets the Lead settle without asking: by default every
  ordinary decision. Opening draft pull requests needs your grant in the request. See
  [letting the agent decide](checkpoints.md#letting-the-agent-decide-for-one-run).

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
- [Optional native planning evidence](running-a-remediation.md#optional-native-planning-evidence)
- [Handoff to Code Scan](running-a-remediation.md#7-read-the-closeout)
- [Remediation tiers, Tier 1 and parent-led upgrades](remediation-tiers.md)
- [Review a remediation specification](remediation-specs.md)
- [Checkpoints and what you decide](checkpoints.md)
- [Agents and reviews](agents-and-reviews.md)

## Prepare a functional baseline

A dependency audit reads the resolved packages. To check that an upgrade preserves the
application, choose an ordinary user action that reaches the dependency. For example,
sign in with a seeded test account, save a record and read it back from a fresh session.
For a build tool, exercise its real build or CLI command on a small fixture.

At plan approval, look at the package scripts, CI workflow and deployment files together. Record the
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
npm and pnpm projects. The scope decision lists audited projects that use other ecosystems separately so their
findings stay visible outside this plan.

- **Units** group records cleared by one package change in one project and workspace. The usage
  inventory names imports, called APIs, framework behavior and build-only use. It guides the tier
  and test-readiness grade while preserving every recorded library.
- **Tiers** describe the expected size and compatibility risk. Tier 1 is a low-risk patch or minor.
  Tier 2 covers major changes without expected application edits. Tier 3 calls for application edits.
  Where compatibility evidence is incomplete, the plan assigns the higher tier and records the gap. A dependency without a maintained fixing version gets a
  replacement plan.
- **Work items** show upgrade batches, prerequisites for safety tests and the replacement sequence.
  The companion spec-builder skill provides the remediation specification template.
- **Phases** group the digest's rows into ordered steps of one sequence. The [plan set](remediation-program.md#the-plan-set) is `plan.md` plus one document per
  phase, and each phase is carried out by one agent.

At **Scope**, the agent records audit counts, scope, authority and any explicit
preservation exceptions. At **Plan approval**,
the skill recommends ready compatible upgrades first, then major upgrades and migrations, then
substantial replacements. Severity and audit rank order work within each wave. The plan shows
urgent items that may warrant earlier work, along with their prerequisites.

The plan shows what would share a PR and what would stand alone. Tier 1 can batch up to ten eligible units
per project and ecosystem. Tier 2 stands alone by default, with eligible severity grouping on
request. Tier 3 upgrades and replacement refactors each get their own planned PR.

A plan-only run ends at plan approval. A remediation run records the reviewed decisions and
continues with the authorized items. Any item that needs a decision outside ordinary authority
remains visible with evidence and an owner.

## Continue from an approved plan

The Lead first has the regression baseline captured, then takes the next ready item. See
[Run a remediation](running-a-remediation.md) for the whole sequence, including parent-led
upgrades, stacked pull requests and the closeout report.

Ask the Lead to take the next ready Tier 1 item, or let a "just do it" run continue. The Lead
records implementation approval in the specification before a separate implementer changes dependencies,
and records any plan change. At draft publication it opens a draft PR only with your grant,
otherwise the branch stays local. You make the decision at pull request review, and the review follow-up
follows from it.
