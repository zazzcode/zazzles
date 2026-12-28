---
name: initiative-builder
description: "Create or update an initiative index when several deliverables share an outcome. Map the work bundle, scope, owners, specifications, plan, dependencies and supporting material."
---

# Build an initiative

## Purpose and scope

Create or update the index for several deliverables with one shared
outcome. Map their owners, plan, contracts and evidence. Leave sequencing
to the implementation plan and detailed acceptance to each specification.
Skip the initiative for a sufficient issue or one independent spec.
Start with the local contract and planning standards.
Use `spec-builder` when a single specification suffices.

## Define the outcome

1. Check the brief, existing history and linked decisions. Reuse a matching initiative.
   Explain the problem with an example, who benefits, the intended result and its limits.
2. Identify the owner, unresolved decisions and the check that proves the combined result.
   Separate work that merely shares a deadline. Where the roadmap assigns milestones,
   link it and identify which deliverables are due at each checkpoint.
3. Sketch the deliverables. For each, identify the result, prerequisite, consumer and
   evidence for the handoff. If two slices depend on each other, isolate the shared
   decision or prerequisite before sequencing them.

## Map the work bundle

Follow the repository's layout and preserve existing plans. In Zazzles, start at
`.zazz/specifications/index.md`. New initiatives use `initiatives/<slug>/index.md`
under that directory. The work bundle belongs in the same directory.

- Introduce the goal, owner and boundaries. Link `implementation-plan.md` and each
  specification by name and first recorded date. Label proposed work without a contract
  as an outline. Create no empty files or folders to complete the map.
- Link useful material, such as a selected HTML mockup or sample data. Say which decision
  or acceptance check it informs. Keep private captures in the project's approved location.
- For requested sequencing and combined verification, use `implementation-planner`.
  For each requested slice contract, use `spec-builder`. If either skill is absent,
  use the project's existing formats. Keep shared decisions in the plan, each slice's
  acceptance criteria in its spec and open questions visible.

## Register and verify

Follow the local catalog rules. In Zazzles, add the dated initiative to the root
`index.md` and direct links to its plan and specifications. Preserve first dates.
Update both indexes on additions and moves. Keep unrelated entries from parallel edits.

Follow the links from the history to the initiative, plan and an assigned spec, then
back to the history. Trace one prerequisite through to the combined check. Report the
paths, missing evidence, unresolved decisions and next authorized step. A planning
request alone grants no permission to implement, create worktrees, publish or merge.
