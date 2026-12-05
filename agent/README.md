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
| [`zazzles-dependency-remediation`](assets/skills/zazzles-dependency-remediation/SKILL.md) | Intake, freshness and coverage, target resolution, triage, and plan approval. The entry point loads the matching process, guides, ecosystem reference and templates. |
| [`zazzles-spec-builder`](assets/skills/zazzles-spec-builder/SKILL.md) | Maps an approved work item into a remediation specification outline using the template. |

The planner groups vulnerable library records by project, workspace member, package to change and
target version. A parent upgrade can clear several records when its published dependencies support
the merge. The usage inventory records calling code, framework features and tooling. It guides
provisional tiering from a patch or minor with low compatibility risk through a major requiring
application edits. Unfixable dependencies get replacement items. Test readiness determines which
upgrade items need prerequisite test work.

C1 confirms scope and unresolved inputs. C2 recommends severity-first ordering with prerequisites
first and explains which upgrades can share a PR. The committer can choose a different order or
eligible grouping and approve the plan. The plan and answers are saved under the target's
`.zazzles/runs/`. Planning ends at C2.

[Design](../.zazz/architecture/remediation-skills.md) ·
[Delivery series](../.zazz/specifications/agent/README.md) ·
[Trial results](../.zazz/evaluation/remediation-skills-results.md)
