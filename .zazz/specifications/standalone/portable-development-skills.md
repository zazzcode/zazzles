# Copy development skills by task

[Specification index](../index.md) · Project owner request, 2026-12-28.
One documentation and skill change on `dev-framework-tool-portability` above
`dev-framework-review-handoff`. The [self-contained workflow rule](../../standards/zazz-framework-skill-authoring.md#self-contained-workflows)
and PR group are prerequisites (unmerged PR #870). No product milestone.

## Outcome and scope

A team can choose a task, copy complete folders and use its own standards,
specifications, checks and tools. A service and a user interface need different
evidence even when both use the same review procedure. Keep the procedure in
the skill and the choice of local checks in the receiving repository.

- Update the [methodology](../../docs/zazz-methodology.md#copying-skills-to-another-project)
  with groups, prerequisites, migration guidance and a contract flowchart. Route startup through
  `AGENTS.md` and `zazzles-agent-orientation.md`.
- In `.agents/skills/` organize `feature-doc-builder`, `spec-builder`, `spec-driven`
  and `worktree` by task. Clarify proposal and issue intake in [spec hygiene](../../standards/spec-hygiene.md#where-the-contract-lives). Route optional capability documents in `implementation-planner`. Keep templates, startup checks, authorization and existing
  entry points. Make `gh-stack` usable without source guides. Align stack guidance
  across the contract, template and execution skills.
- Include this contract and its index entry. Estimate 21 files. The new references, routing and guide bring this to 31. Leave the four
  PR skills, local improvement pilot, installed assets and other projects untouched.
  No tool installation, new framework runtime or product changes.

### Authorized files

Limit the diff to these files, relative to the repository root.

| Directory | Change | Files | Purpose |
| --- | --- | --- | --- |
| `.` | Modify | `AGENTS.md` | Route intake and skill discovery |
| `.zazz/docs` | Modify | `zazz-methodology.md`, `zazzles-agent-orientation.md` | Explain the flow and route reusable groups |
| `.zazz/specifications` | Modify | `index.md` | Register this contract |
| `.zazz/specifications/standalone` | Add | `portable-development-skills.md` | Define scope and checks |
| `.zazz/standards` | Modify | `spec-hygiene.md` | Clarify issue and proposal intake |
| `.agents/skills/feature-doc-builder` | Modify | `SKILL.md`, `README.md` | Identify the optional product workflow |
| `.agents/skills/feature-doc-builder/references` | Add | `dialogue.md`, `revision.md`, `split.md`, `writing.md` | Supply owner discussion, release updates, layout and writing guidance |
| `.agents/skills/implementation-planner` | Modify | `SKILL.md` | Keep capability records optional |
| `.agents/skills/spec-builder` | Modify | `SKILL.md`, `regular-specification-template.md`, `stacked-branch-workflow.md`, `stacked-specification-template.md` | Select the contract, local tools and correct PR base |
| `.agents/skills/spec-builder/references` | Modify | `spec-driven-development-methodology.md` | Allow local records and explicit PR bases |
| `.agents/skills/spec-builder/references` | Add | `contract.md`, `intake.md`, `quality.md`, `stack.md`, `writing.md` | Load contract, intake, handoff, stack and drafting instructions by task |
| `.agents/skills/spec-driven` | Modify | `SKILL.md` | Keep delivery, PR roles and history consistent |
| `.agents/skills/spec-driven/references` | Add | `changes.md`, `coordination.md` | Separate contract changes and team coordination |
| `.agents/skills/gh-stack` | Modify | `SKILL.md` | Bundle explicit bases and recovery |
| `.agents/skills/worktree` | Modify | `SKILL.md`, `README.md` | Preserve branches and remove dependencies on source guides |
| `.agents/skills/worktree/references` | Add | `examples.md`, `modes.md` | Provide optional requests and setup modes |

## Acceptance and evidence

| Check | Expected result |
| --- | --- |
| Copy the documented reusable directories under an empty skills root. Run the [header check](../../standards/zazz-framework-skill-authoring.md#validation) there. Resolve relative links and anchors. | All 14 skills parse. The 13 without the optional feature workflow still work. Links stay inside each skill or its declared group. No source guide is required. Entry points stay below 200 lines. |
| Walk a proposal, one feature revision, an issue, a standalone contract, a planned slice and a changed contract. Compare the moved sections with the parent. | Each route points to the needed instructions. Trace both flowchart entries, including a deferred proposal and planning without implementation. A proposal records a decision. A sufficient small issue of any type skips templates. A spec and an initiative need no feature file. The correct template, evidence, authorization, review boundaries and contract history remain reachable when applicable. |
| Use a receiving project with an older fixer name and a conflicting role rule. Then compare service and UI changes. | The guide identifies what to reconcile before switching and how to select local evidence. No copy into a live project. |
| Trace a stack targeting a branch other than `stage`, with and without the stack tool. Change its lower branch after publication. | Each draft targets its direct parent. Preserve published history, verify each diff and recover uncertain publication by inspecting the remote first. No force push. |
| Inspect an assigned checkout with and without Worktrunk. | Separate inspection, creation and cleanup. No assumed ignored-file transfer, branch deletion or layout change. Report missing tools. |
| Check changed paths, links, Markdown, documentation guards and size with and without the PR body. | Only scoped development skills, spec hygiene, this contract, index, startup routing and methodology change. All checks pass. Report any untested tool paths. |

## Delivery

Use the existing assigned worktree, [PR process](../../standards/pr-process.md)
and [change protocol](../../standards/spec-hygiene.md#halt-conditions-and-contract-changes).
Stop for conflicting authority, scope changes or uncertain checkout ownership.
Show the copy check before and after, record commands in the local run log and
post evidence on this PR. Human review and merge proceed bottom up.

## Implementation and review change log

The initial contract covers the owner's request for modular skills and the
remaining source-guide dependencies observed during the four-skill trial.


### 2026-12-28 09:06 EST — Optional capability documents

The owner questioned the role of feature documents in a specification-first
project. The local project already holds that context. The planning route
and templates now accept existing decisions without a separate feature file.
Projects maintaining capability records retain the optional authoring skill.
Check the portable set both with and without that folder.


### 2026-12-28 09:08 EST — Start with a proposal or an issue

The owner clarified that a feature, enhancement or defect is an issue type.
Select by scope and evidence. A sufficient issue governs directly, one
deliverable can use a spec and coordinated specs need an initiative and
implementation plan. Keep the stricter local triggers for a specification.


### 2026-12-28 09:13 EST — Check the workflow against receiving projects

The owner requested a diagram, independent verification of its paths and an
explicit product-direction boundary for the optional skill. Check its owner
dialogue and post-release revision examples. The owner confirmed the
interactive mode for refining intent and scope. The [first review](https://github.com/zazzcode/zazzles/pull/872#issuecomment-8153046820)
found assumptions about local commands, comparison bases and branch removal.
Check a portal and service using their own tools, compare a published child
to its parent and preserve the branch during worktree-only cleanup.


### 2026-12-28 09:19 EST — Identify the changed files

The second review verified the flow and found the scope too broad to check
by path. The table now distinguishes additions from edits. Compare it with
`git diff --name-status 9f71bf11b...HEAD` before handoff.
