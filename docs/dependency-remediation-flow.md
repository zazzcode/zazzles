# From audit to fixed dependencies

[Zazzles documentation](README.md) · [Dependency Audit](audit/README.md) ·
[Remediation Framework](agent/README.md) · [Remediation philosophy](philosophy.md)

This guide is for users and contributors. It explains how a vulnerable dependency gets from a
Dependency Audit finding to a reviewed fix: what Audit decides, what the Remediation Framework
adds, and what your coding agent does. It also explains where a new rule belongs.

## Who does what

| Part | What it is | What it decides | What it never does |
| --- | --- | --- | --- |
| **Dependency Audit** | Deterministic Go. It makes no model calls and spends no tokens. | Which copies are affected, which exact release clears each one, how to reach it, and what blocks it. The same saved evidence always gives the same answer. | Edit your repository or guess a version |
| **Remediation Framework** | Skills, playbooks and ecosystem guides committed in your repository | How each Audit route becomes a work item: its tier, specification, regression checks, review and pull request | Choose a version itself. A version the planner must look up is an Audit gap. |
| **Your coding agent** | Claude Code, Codex or another agent following the framework skills | Runs the package-manager commands, tests and builds, writes refactor specifications, and opens draft pull requests you review | Merge, or work past a checkpoint the run has not settled |

Audit's remediation companion (`remediation.json`, written with `--remediation-facts`) is the
handoff. It names a target for every copy it can clear and a next step for every copy it
cannot. The planner reads the targets and does no registry research for the copies they cover.
[Candidate recommendations](audit/rules.md#candidate-recommendations) ·
[Companion fields](audit/findings-schema.md)

## The three rule layers

Package managers, frameworks and ecosystems behave differently. Zazzles keeps their rules in three
layers, and each rule lives in exactly one.

| Layer | What it models | Where it lives | Examples |
| --- | --- | --- | --- |
| **1. Package-manager behavior** | How npm, pnpm, Composer or a Python lock resolves, keeps and overrides versions | Audit Go code, one adapter per manager. [Audit rules](audit/rules.md#how-targets-are-chosen-on-real-graphs) | npm and pnpm apply overrides only from the root manifest. A locked copy that already satisfies every selector is kept. A refresh installs the highest stable release every selector admits. Composer `conflict`, `provide` and `replace`. An optional peer the project does not install constrains nothing. |
| **2. Framework, plugin and runtime conventions** | A tool or runtime in the project that changes which releases can be installed | Audit Go code, applied only when the lockfile or manifest shows the tool | Symfony Flex: when `symfony/flex` is locked, `extra.symfony.require` (such as `6.4.*`) limits every `symfony/*` package, so Audit names no release outside it. Pinned Node.js, PHP and Python support schedules for the runtime baseline. MongoDB driver compatibility with the declared server version. |
| **3. Remediation guidance** | How to carry out, verify and review a route Audit named | The framework skill: `ecosystems/<manager>.md`, playbooks and guides | pnpm needs `-w` for a root add in a workspace and `--filter <member>` for a member. An override goes in `pnpm-workspace.yaml`. A compatible bump uses the Tier 1 playbook. A major needs a refactor specification first. |

Layers 1 and 2 change **which release is named**. They run in Audit so the answer is exact,
replayable and free. Layer 3 changes **how a named change is made and checked**, so it belongs in
the skill your agent reads.

### Is it a rule, and which layer?

A proposed rule qualifies only when all of these hold:

1. **It models a real tool.** The behavior is documented or observable in the package manager,
   framework or plugin. Link the source in the rule's documentation.
2. **It applies only where the project shows it.** The lockfile, manifest or configuration
   evidences the tool. A Flex rule never touches a project without `symfony/flex`.
3. **It is tested from the pattern.** A fixture with invented package names reproduces the
   behavior. A sample application's package names never appear in the rule or its test.
4. **It stays deterministic.** Any new evidence is captured with the run so raw replay gives the
   same output. A change in output for the same evidence raises `candidate_evaluation_version`.

Then place it:

- If the planner would otherwise have to look up a version, a range or an advisory, the rule
  belongs in Audit (layer 1 for the manager, layer 2 for a framework, plugin or runtime).
- If the version is known and the question is the command, the test, the tier or the review, the
  rule belongs in the framework skill (layer 3).
- If neither layer can decide, as when no release clears a copy, Audit says so (`replace`,
  `upgrade-blocked`) and the framework plans the replacement or refactor.

## What the framework does with each route

The framework skill's
[Audit recommendations guide](../agent/assets/skills/zazzles-dependency-remediation/guides/audit-recommendations.md)
holds the full mapping. In short:

| Audit says | The framework plans |
| --- | --- |
| `runtime` with a newer `evaluated` line | A runtime upgrade first, with `impact` as its blast radius. Every target assumes the new line. |
| A plan action that is a compatible bump (patch, or minor outside 0.x) | A Tier 1 item: lockfile change, regression checks, batch pull request |
| A target or step that crosses a major, or a 0.x minor | A **refactor specification** item before the upgrade item, then its own pull request |
| `alternatives[kind=full_coverage]` | A later major that would clear more copies. Never the default; offered as the refactor route. |
| `refresh` with `resolves_to` | A lockfile refresh; the preview must resolve to that release or a later clear one |
| `parent-upgrade` | The parent-upgrade playbook, at the named parent release |
| `override` | An override past the named selectors, reviewed as the plan step requires |
| `upgrade-blocked` | The named blocker (runtime, extension, conflicting package) as a prerequisite item |
| `replace` | A replacement or refactor design, behavior proof, then the change |
| `requires_resolution` | No step; the package-manager preview confirms the resolved version |

### Compatible first, majors need a refactor specification

Audit picks the highest release on the lowest clearing release's major line that adds no work.
Semantic versioning promises such a release needs no rework, and it carries later fixes. A compatible
bump that clears the controller's own copy is chosen over a later major that would clear more;
the copies it leaves get next steps.

A major can remove APIs or deprecated features. When clearing a vulnerability needs one, the
planner writes a refactor specification, even when no used API appears affected, so a reviewer
sees the evidence. A compatible bump never needs one.
[Tiers](agent/remediation-tiers.md) · [Specifications](agent/remediation-specs.md)

## A worked example

The [vuln-nextjs sample](samples/dependency-audit/README.md) is one pnpm workspace with two copies
of `next`, 15.0.4 and 13.4.19.

1. **Audit.** Node 24 is supported, so there is no runtime move. The plan moves both `next`
   copies to 15.5.29 and refreshes `sharp`, `cross-spawn` and `dompurify` inside their ranges.
   Each refresh names the release pnpm installs, such as `cross-spawn` 7.1.2. For the 15.0.4 copy
   15.5.29 is a minor change that clears its own copy; Next 16.4.6 would cover more and is listed
   as `full_coverage`, a major.
2. **Remaining copies.** `glob` and `minimatch` get overrides to 14.0.8 and 11.0.10, releases no
   known advisory covers. `postcss` gets two steps: an override to 8.5.34, or upgrading `next` to
   16.3.0, which admits a clearing `postcss`.
3. **Framework.** The 15.0.4 → 15.5.29 upgrade and the refreshes are Tier 1 items. The
   13.4.19 → 15.5.29 upgrade crosses two majors, so it gets a refactor specification and its own
   pull request. Each override becomes a reviewed item using the pnpm guide's commands. The
   `next` 16 route is another refactor specification, planned only if you choose it.
4. **Your coding agent.** It captures the regression baseline, applies each greenlit item, runs
   the builds and tests, re-audits the candidate lockfile and opens draft pull requests for you
   to review.

## When the planner still has to research

Each re-plan is a test of Audit. When a fresh planner records a version, range or advisory it
had to look up, contributors fix the pattern behind it in Audit, never the sample's package
names, add a fixture test, regenerate the samples and confirm raw replay. When the planner had
the version but chose the wrong command, playbook or tier, the fix goes in the framework skill.
Record what was learned in the matching Audit rule or skill guide so the next run does not repeat it.
