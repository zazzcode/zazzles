# State the purpose and scope of every development skill

[Specification index](../index.md) · Owner request, 2026-12-28.
One follow-up on `dev-framework-skill-scope`, based on `dev-framework-tool-portability`.
The [feature document skill](../../../.agents/skills/feature-doc-builder/SKILL.md#purpose-and-scope)
is the working example (unmerged PR #872). No product milestone.

## Result and scope

A reader can tell from the opening which task a skill owns, what it produces
and when to use a different workflow. Make that the first section after the
title for every development skill, including the local extension. Keep YAML
for discovery and put task-specific detail in bundled companions.

Update the [authoring standard](../../standards/zazz-framework-skill-authoring.md#body-structure),
the other 14 entry points, the local improvement loop's records and PR handoff
guidance, this contract and the index. Estimate 19 files. Keep existing names,
headers, project-specific checks and authorization. Align the local coordinator
with the [owner checkpoint](../../standards/pr-process.md#review-passes-run-in-series)
from unmerged PR #870. Leave product code, tests, installed skills, sibling
repositories and all review thresholds unchanged.

Limit changes to the following paths under the repository root.

| Directory | Change | Files | Purpose |
| --- | --- | --- | --- |
| `.zazz/specifications/standalone` | Add | `skill-purpose-and-scope.md` | Record boundaries and checks |
| `.zazz/specifications` | Modify | `index.md` | Register this contract |
| `.zazz/standards` | Modify | `zazz-framework-skill-authoring.md` | Define and check the first section |
| `.agents/skills` | Modify | `doc-check/SKILL.md`, `gh-stack/SKILL.md`, `handoff/SKILL.md`, `implementation-planner/SKILL.md`, `initiative-builder/SKILL.md`, `pr-builder/SKILL.md`, `pr-fix-findings/SKILL.md`, `pr-review/SKILL.md`, `pr-review-fix-loop/SKILL.md`, `spec-builder/SKILL.md`, `spec-driven/SKILL.md`, `standard-builder/SKILL.md`, `worktree/SKILL.md`, `zazzles-improvement-loop/SKILL.md` | Identify the owned task and boundary before instructions |
| `.agents/skills/zazzles-improvement-loop/references` | Add | `records.md` | Preserve local record duties outside the opening |
| `.agents/skills/zazzles-improvement-loop/references` | Modify | `build.md` | Keep the owner checkpoint consistent across the handoff |

## Acceptance and delivery

| Check | Expected evidence |
| --- | --- |
| Run both [authoring checks](../../standards/zazz-framework-skill-authoring.md#validation). Compare all headers to the parent and try a missing section. | All 15 parse, names and metadata unchanged. A missing opening fails. Entries stay below 200 lines. |
| Read each opening. Compare an issue with a capability, an initiative with a plan, review with repair, local coordination with application work. | Readers can identify the owned outcome, boundaries and handoff. No newly implied permission or required product document. |
| Trace an owner checkpoint with and without blockers and follow the records link. | The coordinator keeps the draft and asks the owner in both cases. Other holds and the final comparison still apply. All prior record responsibilities remain available. |
| Check isolated copies, changed paths, local links and anchors, Markdown, documentation guards and both PR size checks. | Portable navigation still works. The local extension stays local. No shipped assets or test changes. |

Use the [assigned checkout and execution rules](../../standards/agent-execution.md)
and [review process](../../standards/pr-process.md). Keep evidence on the PR.
Stop for scope changes, uncertain authority or failed required checks. Approval
and merge stay with the owner.

## Implementation and review change log

Initial request follows the owner discussion of feature intent and boundaries.
The shared opening makes that decision visible without loading every reference.
