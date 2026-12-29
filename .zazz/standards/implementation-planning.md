---
last_updated_at: 2026-12-27
---

# Implementation planning

Use this standard to schedule contracts and organize coordinated deliverables. First
[choose the implementation contract](spec-hygiene.md#where-the-contract-lives).
A complete issue or one standalone specification can cover a bounded change.

## What belongs together

An **initiative** is one coordinated outcome. Its **work bundle** is the collection
of materials used to deliver and verify it. Both terms describe the same unit of work
from different perspectives. Give it one directory (owner decision, 2026-12-27).

| Term | Question it answers |
| --- | --- |
| Initiative | What outcome do the deliverables achieve together, for whom and within what limits? |
| Work bundle | Which plan, specifications, HTML mockups, sample data and other evidence belong together? |
| Implementation plan | Why is the work needed, what comes first and how will we verify the combined result? |
| Slice | What useful change can a reviewer assess independently? A phase can group several slices. |
| Specification | What must the assigned deliverable do, what is excluded and what evidence proves it? |

## Milestones and delivery dates

A **milestone** is a delivery window or target date used in project planning, such as
a release cycle or internal checkpoint. In the roadmap or tracker, name the outcome
stakeholders can expect and link the contracts due (owner decision, 2026-12-27).

- An issue acting as the contract, a standalone specification or an initiative slice
  specification can be unscheduled or assigned to **one milestone at a time**.
- An initiative can span several milestones. Show which specifications are due in each.
  Unrelated contracts can share a milestone. An epic ID is an optional tracker reference.
- To reschedule, move the target in the roadmap or tracker. Preserve the
  [first recorded date](spec-hygiene.md#maintaining-the-specification-index). If part
  must ship separately, agree on independently verifiable slices with the owner.

Scheduling alone changes neither scope nor authorization. It does not determine
directories, worktrees, branches or review boundaries.

## Where to put the work

Under [`.zazz/specifications/`](../specifications/README.md), `README.md` explains the
directory and [`index.md`](../specifications/index.md) lists the work by date. Use this
layout for new work. Keep existing paths and links intact when continuing an older series.

```text
standalone/
  improve-export.md
initiatives/
  java-support/
    index.md
    implementation-plan.md
    01-inventory.md
    02-reports.md
    mockups/
    samples/
```

A single independent specification goes in `standalone/`. For an initiative, use
`initiatives/<slug>/index.md` to introduce the outcome, name the owner and link the
plan, specifications and useful material. Include only files that exist. Label outlines
and open decisions. Add optional directories only when needed. Follow
[catalog maintenance](spec-hygiene.md#maintaining-the-specification-index) for both levels.

## One plan per outcome

The [project plan](../project/implementation-plan.md) owns the roadmap. The initiative's
`implementation-plan.md` describes how to deliver one outcome. Keep one authoritative
plan. Existing plans in README files remain valid. Link earlier phase plans in place.
Keep shared decisions and evidence in one place, [specification state](../specifications/index.md)
in the index and [execution history](agent-execution.md#execution-records) in the run log.
For long plans follow [Markdown navigation](markdown-structure.md#proposals-specifications-and-implementation-plans).

Start with the problem, a concrete example and the result the user needs. For each slice,
explain why it matters, link the contract, identify prerequisites and show what works
after merge. Label an outline as such and say what is needed to turn it into a contract.
Name the check that proves the combined outcome, including user documentation and
measurable costs when relevant.

### Desired ✅

[Audit 37](../specifications/audit/37-java/README.md) groups Maven inventory and reporting.
[Audit 38](../specifications/audit/38-java-remediation/README.md) builds on those results
to plan dependency changes. The [Java initiative](../specifications/initiatives/java-dependency-audit/index.md)
links both phases so a reviewer can see which earlier result each needs.

## Supporting material

Include what a reviewer or implementer needs to understand, decide or verify the outcome.
A bundle MAY contain the files themselves or link to an existing source. Avoid mandatory
empty folders. For each item, explain what it shows and which decision, slice or check
uses it. Distinguish approved behavior from an illustration or an option still under review.

| Material | How to use it |
| --- | --- |
| HTML mockups, screen flows or diagrams | Link the chosen design to an interaction and its acceptance check. Identify alternatives and illustrative details. |
| Sample data, example inputs and expected outputs | Prefer small, safe examples. State the origin, scenario and expected result. Label synthetic data. |
| Research, measurements and design notes | Point to the source, revision and limits. Identify which decision the evidence supports. |

For example, the [report layout mockup](../specifications/report-shared-code-middleware/mockups/section-layouts.html)
lets a reviewer compare presentation options. A small synthetic input could show two
rows sharing one label. The specification would state which grouping is correct and how
to check the implemented view. A mockup alone cannot establish runtime behavior.

**Mockups stand in `initiatives/<slug>/mockups/`** (owner decision, 2026-12-29). Keep only the latest version that the
owner approved, under a name that says what it shows. A `README.md` there lists each page, what it shows, where its
data is from and who uses it. Drafts stay in ignored local files, and Git history has the replaced versions. For example,
see the [mockups of the remediation planner](../specifications/initiatives/audit-remediation-planner/mockups/README.md).

Keep private captures out of the bundle. Follow [run artifacts](run-artifacts.md#where-each-kind-usually-goes)
for raw results, published samples and test fixtures. Link a fixture from its owning
package when a test already reads it. Keep the tracked explanation usable without
private files.

## From the plan to the branches

Use [PR slices](pr-slices.md#plan-the-slices-before-implementation) for the review
boundaries and required table. Give each deliverable its own branch, PR and evidence.
A planning PR can describe multiple future slices. Planning alone grants
[no implementation authority](agent-execution.md#authorization-and-delivery).

- **Sequential work.** Reuse the assigned worktree for successive branches.
  A [dependent stack](pr-slices.md#stacks) stays in one worktree. Follow
  [review order](pr-process.md#review-before-stacking) before building on a parent.
- **Independent work.** Use sibling branches. Separate owner-assigned worktrees can
  support concurrent sessions. Record which work belongs to each. Keep
  [delegated agents](agent-execution.md#delegated-agents) in their lead's checkout.
- **Shared changes.** Name the slice that owns a shared contract, the consumers that
  depend on it and the integration check. Order overlapping edits before work begins.

When a decision changes a dependency, update the plan and affected contracts together.
Apply the [change protocol](spec-hygiene.md#halt-conditions-and-contract-changes) and
repeat the affected slice and integration checks. At handoff, identify the completed
slice, the evidence, the next prerequisite and any decision still needed.
