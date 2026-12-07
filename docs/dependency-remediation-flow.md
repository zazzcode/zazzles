# From audit to fixed dependencies

[Zazzles documentation](README.md) · [Dependency Audit](audit/README.md) ·
[Remediation Framework](agent/README.md) · [Remediation philosophy](philosophy.md)

This guide explains how a vulnerable dependency gets from a Dependency Audit finding to a
reviewed fix: what Audit decides, what the Remediation Framework adds, and what your coding agent
does. Contributors adding a rule to Audit or the framework should read
[Audit and remediation rules](contributing.md#audit-and-remediation-rules).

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

### New releases wait a day

Audit names only releases published at least a day before the run, or longer when the project's
package manager requires it. Compromised packages are usually published as new releases and
removed within hours, and pnpm 11 refuses releases younger than a day by default. When the only
clearing release is newer, Audit names it as `upgrade-blocked` with its publish time, and a later
run names it as the target. Run with `--min-release-age 0` when an urgent fix cannot wait.
This wait, often called a dependency cooldown, is common practice: pnpm, Renovate and Dependabot
all offer it. [Release-age rule and references](audit/rules.md#how-targets-are-chosen-on-real-graphs) ·
[pnpm supply-chain security](https://pnpm.io/supply-chain-security)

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
   copies and `eslint-config-next` to 15.5.29 and refreshes `sharp`, `cross-spawn` and
   `dompurify` inside their ranges. Each refresh names the release pnpm installs, such as
   `cross-spawn` 7.1.2. For the 15.0.4 copy 15.5.29 is a minor change that clears its own copy;
   Next 16.4.6 would cover more and is listed as `full_coverage`, a major. The 13.4.19 moves are
   flagged `refactor_required`, and the `eslint-config-next` action lists three `unmet_peers`
   for the planner, such as the `@typescript-eslint/parser` its new plugin release expects.
2. **Remaining copies.** `glob` and `minimatch` get overrides to 14.0.7 and 11.0.10, releases no
   known advisory covers and at least a day old. The `postcss` copy 8.4.14 becomes the locked
   8.4.31 once `next` moves, so its steps are on that copy: an override to 8.5.34, or upgrading
   `next` to 16.4.5, which admits a clearing `postcss`. The `glob` and `minimatch` overrides and
   the `next` 16 move cross a major, so each is flagged `refactor_required`.
3. **Framework.** The 15.0.4 → 15.5.29 upgrade and the refreshes are Tier 1 items. The
   13.4.19 → 15.5.29 upgrades cross two majors, so they get a refactor specification and their own
   pull request. Each override becomes a reviewed item using the pnpm guide's commands. The
   `next` 16 route is another refactor specification, planned only if you choose it.
4. **Your coding agent.** It captures the regression baseline, applies each greenlit item, runs
   the builds and tests, re-audits the candidate lockfile and opens draft pull requests for you
   to review.
