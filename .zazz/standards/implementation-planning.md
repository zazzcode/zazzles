---
last_updated_at: 2026-12-27
---

# Implementation planning

Use this standard when several deliverables need a shared plan. For a single bounded change,
start with [spec hygiene](spec-hygiene.md). A narrow task or bug can still use the
[issue as its contract](spec-hygiene.md#where-the-contract-lives).

## What belongs together

These terms follow the [implementation planner](../../.agents/skills/implementation-planner/SKILL.md)
and the [existing work bundles](../specifications/report-shared-code-middleware/README.md#how-to-read-this-work-bundle)
in Zazzles (owner decision, 2026-12-27).

| Term | Question it answers |
| --- | --- |
| Initiative | What broader goal connects the work? An initiative can span several work bundles. This level is optional. |
| Work bundle | What belongs together to deliver and verify one outcome? Group the plan, specifications and supporting material, including HTML mockups and sample data. A bundle can stand alone. |
| Implementation plan | Why is this outcome needed, what changes first and how will we verify the whole result? This is the entry point for the bundle. |
| Slice | What useful change can a reviewer assess independently? A phase can group several slices. |
| Specification | What must this deliverable do, what is excluded and what evidence proves it? This is the contract an implementer follows. |

A milestone groups work by time. A worktree is a checkout assigned for execution. Neither
determines which specifications belong together. Keep a tracker's epic ID as a reference
when useful. It adds no required planning layer.

## One plan per outcome

The [project plan](../project/implementation-plan.md) owns the roadmap. A bundle plan
describes how to deliver one outcome on it. Use a named [series directory](../specifications/README.md#folders-by-module)
under the module or at the root of `.zazz/specifications/` for cross-module work.

Use `README.md` as the plan or as a short index linking to `implementation-plan.md`.
Keep a single authoritative plan. Preserve links to existing plans with other names.
Link shared decisions and evidence once. Keep [specification state](../specifications/README.md#specification-index)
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
to plan dependency changes. Java support connects the two outcomes. A reviewer can start
with either plan and see which earlier result it needs.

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
