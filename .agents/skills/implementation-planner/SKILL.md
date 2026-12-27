---
name: implementation-planner
description: "Plan a work bundle or coordinate an initiative across bundles. Use for an implementation plan, research, designs, HTML mockups, sample data, dependencies and related specifications."
---

# Implementation planner

## Why we need this

A set of detailed specifications can still leave a reader wondering why the work matters,
which change comes first or whether the system works between merges. Give the owner one
entry point for those decisions and each implementer a bounded contract.

## Choose the right scope

| Term | Meaning |
| --- | --- |
| Initiative | Optional broader goal that can span several work bundles. |
| Work bundle | The plan, contracts and supporting material used to decide, deliver and verify one outcome. |
| Implementation plan | The bundle's entry point. It explains the problem, the intended result and the order of the work. |
| Slice | A change with a result a reviewer can assess independently. A phase can group several slices. |
| Specification | The buildable contract for one deliverable. A slice normally has one. Name all contracts if several share a review. |

When the repository indexes an implementation planning standard, follow it for terminology,
locations and review boundaries. Use **work bundle** consistently. A bundle can be standalone. Its directory does not
determine the number of implementation branches or PRs.

- For long-lived product direction use `feature-doc-builder` when available.
- For one bounded specification use `spec-builder` directly. For a requested set, use
  `spec-builder` for **each** full specification and keep shared decisions here.
- Planning alone MUST NOT start implementation, change product files or authorize publication.
  Honor explicit instructions about reviews, pauses, branches and output locations.

## Establish the need

1. Read the repository's startup instructions, applicable standards and the owner's
   brief. Separate settled decisions, constraints, proposals and unanswered questions.
   Reuse answers the owner has supplied. Ask only for a material choice or missing input
   that cannot be resolved from the available evidence.
2. Trace a representative case through the current system. Identify who encounters the
   problem, what they see, what they expected and the consequence. Check named files,
   functions, tests, examples and measurements against the actual revision. Record
   discrepancies and evidence gaps. Distinguish observations from proposed behavior.
3. Start the plan, **every phase and each slice** with **Why we need this**. In a table,
   put the reason immediately after the name. Give a concrete example before discussing
   the mechanism. Explain the consequence of leaving things as they are.

**Desired ✅** · “Two lines of a shared function appear under different routes. A
reader can miss the second problem or assume one repair covers both.”

**Not desired ❌** · “Phase 1 adds function IDs.” A field name alone leaves the
reader to infer the problem.

## Assemble the work bundle

When drafting or substantially restructuring the plan, use the
[plan template](references/plan-template.md). Adapt it to the assigned location. In a
repository with tracked specifications, prefer a named bundle directory with a `README.md`
and relative links. Preserve existing document owners. Include only useful material.

| Material | What the reader should learn |
| --- | --- |
| Research | Current behavior, relevant code and tests, measurements, uncertain facts and limits of the evidence. |
| Architecture | System boundaries, dependencies, ownership, entry points and which components change or stay fixed. |
| Detailed design | Decisions and rejected alternatives, inputs and outputs, compatibility, failure behavior, examples and costs. |
| Flows | How a person completes a task and how information travels through components, including an exception or return path. Use a diagram when it clarifies the sequence. |
| UI material | HTML mockups, screen flows, annotated examples, copy, interaction notes and accessibility expectations when relevant. |
| Sample data | Realistic inputs, expected outputs and their origin. Label synthetic examples and the decision or acceptance check they illustrate. |
| Plan and slice contracts | What ships when, who benefits after each merge, what depends on it and which test or observation proves it. |
| Verification and review | How to check the combined result, measure costs, resolve findings and distinguish remaining work from verified behavior. |

Use the README as the plan or point it to the existing plan. Keep one source for each
decision. For each supporting file, name what it demonstrates and who needs it. Link to
existing fixtures and published examples. Follow local artifact rules for private inputs.
A small bundle can combine sections. Link to a maintained architecture or feature document
instead of copying it. Put a rule in one authoritative place and link every dependent
contract to that section. Keep local execution history and raw captures in the repository's
designated private location.

### When the work has a user interface

Identify which mock-up or flow the owner selected and what it settles. Separate approved
behavior, illustrative content and open questions. Include approved public assets only
within the authorized scope. If the source is private, describe the decisions and provide
a safe example in the bundle. A public contract MUST remain usable without private files.

Walk through the main task from initial state to destination and back. Specify relevant
loading, empty, partial, error and large-data states. Check narrow layouts, keyboard order,
focus, accessible names and announcements. Include print, offline or script-free behavior
where the product needs them. Give each important interaction a named acceptance check.
Distinguish static inspection from a rendered walkthrough. A mock-up does not establish
production performance or accessibility.

## Plan the slices

- Choose the smallest sequence that leaves a useful, testable system after each merge.
  Explain dependencies, shared file ownership and what can land independently. Name the
  first slice that owns each shared contract and how later slices preserve it.
- Map the work to assigned worktrees. Record which changes are independent, which
  require a parent and when a shared file can change. Check one handoff between slices.
- Follow the repository's PR sizing and review rules. Keep documentation review separate
  from the future implementation map. A single documentation PR may describe many slices.
- When users will see a change, name the public guides and the slice that will update
  each one. Explain what users will see, why it matters, what to do next and the limits
  of the result. Include a named check that follows the instructions against actual
  output. Keep the current guides accurate until the corresponding change ships.
- For a data change trace the writer, every reader, validation, old and missing data,
  invalid and future versions, and any user or machine output. Give an example at the
  boundary where meaning could be lost. Test disagreement between consumers.
- For material cost risks define comparable before and after measurements. Include an
  unchanged control, elapsed time, peak memory, relevant sizes and the cumulative effect.
  Look for repeated work and record improvements. Distinguish an investigation threshold
  from a hard limit. Use thresholds from the brief or project, never from another bundle.
- Mark exploratory work as an outline with its purpose, unknowns, measurements and criteria
  for promotion. When it becomes a full slice, update the map, dependencies, readers,
  measurements, review scope and links together.

## Verify the handoff

A reviewer SHOULD be able to follow one example from the opening problem through the
design, a slice and a named test. Check every major example, dependency and exclusion
against the specifications. A fresh implementer MUST be able to start from their contract
and its links without private discussion. Keep unresolved evidence visible.

Use the requested independent reviews and repository order. Evaluate correctness,
usability, maintainability and cost where relevant. Resolve findings before dependent
reviews. Recheck affected contracts after design changes. Keep a concise public record
of decisions and reasons, with private notes separate.

Run repository documentation checks, check links and scope, and reconcile the actual PR
size with the estimate. Report what was verified, what remains for the owner and what
needs a later update outside the permitted paths. Stop at the requested boundary.
