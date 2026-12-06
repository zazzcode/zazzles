# Zazzles Remediation Agent Framework

[Zazzles modules](../README.md#modules) · [User documentation](../docs/agent/README.md) ·
[Remediation philosophy](../docs/philosophy.md)

The Zazzles Remediation Agent Framework provides the installed skills and playbooks for
npm and pnpm findings from [Dependency Audit](../audit/README.md). Use the
[worked user workflow](../docs/agent/running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab)
for installation through execution. Use the skill table below to load only the files for the
current role; each playbook opens with a Planning card, and a planning session reads only that card. The declared version is in [VERSION](VERSION).

[Install the skills](../docs/agent/installing.md) from this checkout. The installer proposes
where they belong and generates `.zazzles/SETUP.md` for first-time use in the target.

| Skill | Responsibility |
| --- | --- |
| [`zazzles-dependency-remediation`](assets/skills/zazzles-dependency-remediation/SKILL.md) | Intake, freshness and coverage, target resolution, triage, plan approval and coordination of greenlit work. The entry point loads the matching process, guides, ecosystem reference and templates. |
| [`zazzles-spec-builder`](assets/skills/zazzles-spec-builder/SKILL.md) | Writes a work-item specification from the plan and reviews it with a checklist. |
| [`zazzles-spec-driven`](assets/skills/zazzles-spec-driven/SKILL.md) | Guides the separate implementer through the greenlit specification, evidence and rework. |
| [`zazzles-pr-builder`](assets/skills/zazzles-pr-builder/SKILL.md) | Prepares local commits and a draft PR package for the Lead. |
| [`zazzles-pr-review`](assets/skills/zazzles-pr-review/SKILL.md) | Guides the separate reviewer through the draft or local branch and remediation evidence, and the closeout reviewer through the whole run. |
| [`zazzles-stacked-prs`](assets/skills/zazzles-stacked-prs/SKILL.md) | Optional. Builds, restacks and publishes dependent pull requests with the GitHub CLI stack extension or explicit base branches, only when the plan stacks an item on an unmerged prerequisite. |

The planner groups vulnerable library records by project, workspace member, package to change and
target version. A parent upgrade can clear several records when its published dependencies support
the merge. The usage inventory records calling code, framework features and tooling. It guides
provisional tiering from a patch or minor with low compatibility risk through a major requiring
application edits. Unfixable dependencies get replacement items. Test readiness determines which
upgrade items need prerequisite test work.

C1 confirms scope and unresolved inputs. C2 recommends severity-first ordering with prerequisites
first and explains which upgrades can share a PR. The committer can choose a different order or
eligible grouping and approve the plan. The plan and answers are saved under the target's
`.zazzles/runs/`. Planning ends at C2. A request to carry out the approved plan can continue with
the [Tier 1 playbook](assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md).
The Lead records reviewed C3 and C4 decisions under the run’s authority. The committer
decides any publication at C5 and C6.
[See the user workflow](../docs/agent/running-a-remediation.md).

| Playbook | Use |
| --- | --- |
| [Teaching-scenario retirement](assets/skills/zazzles-dependency-remediation/playbooks/teaching-scenario-retirement.md) | Retire intentionally vulnerable findings in the delivery target while preserving its ordinary behavior |
| [Regression baseline](assets/skills/zazzles-dependency-remediation/playbooks/regression-baseline.md) | Understand how the application is tested, capture results on the unchanged lockfile and freeze the harness before any change |
| [Tier 1](assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md) | Patch and minor batches |
| [Parent-led upgrades](assets/skills/zazzles-dependency-remediation/playbooks/parent-upgrade.md) | Pinned, bundled, nested and shared-parent copies a refresh cannot clear |

The run states an objective at C1, by default every finding in production and development scope.
Separate agents investigate parent groups, capture the baseline, implement and review. Each fix
is an independent draft PR unless a named prerequisite calls for a
[stack](assets/skills/zazzles-dependency-remediation/guides/pr-topology.md). The run ends with a
[closeout](assets/skills/zazzles-dependency-remediation/process/09-closeout.md) that gives every
original record a disposition and an objective verdict checked by an independent reviewer.

[Design](../.zazz/architecture/remediation-skills.md) ·
[Delivery series](../.zazz/specifications/agent/README.md) ·
[Trial results](../.zazz/evaluation/remediation-skills-results.md)
