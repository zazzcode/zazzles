# Remediation Skills

[Zazzles modules](../README.md#modules) · [User documentation](../docs/agent/README.md) ·
[Remediation philosophy](../docs/philosophy.md)

Remediation Skills are Markdown instructions your coding agent uses in a target repository.
The dependency remediation MVP starts with a read-only plan for npm and pnpm findings from
[Dependency Audit](../audit/README.md).

[Install the skills](../docs/agent/installing.md) from this checkout. The installer proposes
where they belong and generates `.zazzles/SETUP.md` for first-time use in the target.

| Skill | Responsibility |
| --- | --- |
| [`zazzles-dependency-remediation`](assets/skills/zazzles-dependency-remediation/SKILL.md) | Intake, freshness and coverage, target resolution, triage, plan approval and coordination of greenlit work. The entry point loads the matching process, guides, ecosystem reference and templates. |
| [`zazzles-spec-builder`](assets/skills/zazzles-spec-builder/SKILL.md) | Writes a work-item specification from the plan and reviews it with a checklist. |
| [`zazzles-spec-driven`](assets/skills/zazzles-spec-driven/SKILL.md) | Guides the separate implementer through the greenlit specification, evidence and rework. |
| [`zazzles-pr-builder`](assets/skills/zazzles-pr-builder/SKILL.md) | Prepares local commits and a draft PR package for the Lead. |
| [`zazzles-pr-review`](assets/skills/zazzles-pr-review/SKILL.md) | Guides the separate reviewer through the draft or local branch and remediation evidence. |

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
The Lead seeks a greenlight at C3, relays changes at C4, and asks before publication at C5 and C6.
[See the user workflow](../docs/agent/remediation-tiers.md).

[Design](../.zazz/architecture/remediation-skills.md) ·
[Delivery series](../.zazz/specifications/agent/README.md) ·
[Trial results](../.zazz/evaluation/remediation-skills-results.md)
