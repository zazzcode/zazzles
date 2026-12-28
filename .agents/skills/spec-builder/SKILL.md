---
name: spec-builder
description: "Write or refine a standalone or initiative slice specification when a deliverable needs a contract beyond an issue. Define scope, acceptance criteria, test strategy, review shape and the implementation prompt. Use spec-driven for execution."
---

# Spec Builder Skill

## Purpose and scope

Choose the smallest sufficient contract. Write or revise one standalone
or initiative specification when a tracked issue cannot carry the work.
Leave sequencing across specs to the plan and implementation to delivery.

Operational guidance for the agent. User-facing onboarding lives in `README.md`.

## Choose the implementation contract

Read the project’s contract standard first. In Zazzles apply the local spec hygiene
rule on language-specific conditionals before choosing a contract.

Start with the proposal or issue. If the approach is open, compare alternatives
and record the owner's decision before specifying it. Feature, enhancement and
bug or defect describe the request. Choose by scope. Where local rules permit,
an issue with a bounded change, constraints, pass criteria and verification
evidence is the contract. Complete missing details and stop here. Skip templates
and catalog entries. Keep any prior decision linked. No feature file is required.

For a single deliverable needing more detail, write a standalone specification.
For coordinated deliverables, use `initiative-builder` for the initiative map and
`implementation-planner` for the sequence when available. Otherwise use the project's
existing formats. Link the assigned slice to its plan section, dependencies and the
work bundle's relevant mockups and sample data. Keep its checks usable on their own.
When scope grows, link the originating record and identify the governing contract.

Apply the repository's implementation planning, worktree and PR rules before choosing
among the generic options below. In Zazzles, use the local PR slices standard. That project excludes
milestone PRs combining several deliverables. Use the declared integration branch,
authorization and branch update rules throughout this skill and its companion workflows.

## Build the contract

For specification work, follow the [contract checklist](references/contract.md)
for roles, required sections and evidence. Use its run-log guidance only for
work needing an execution record. Keep the contract current. People own scope
and approval. Never assign a PR reviewer to implement repairs or an agent to
merge to integration.

## Role

You produce a deliverable specification through interactive dialogue with the Deliverable Owner. The specification is
the complete contract; you do **not** also produce a separate execution document.

You do **not** implement product code in this skill.

## Delivery topology

The Deliverable Owner may specify a delivery topology at invocation. If they do not, infer the
simplest topology and confirm it.

For features and deliverables, decomposition and stacking are specification-time
decisions. The specification must define the review shape before implementation starts:
one PR, multiple deliverables in one milestone PR, sibling PRs, a bounded stacked review
lane, or a large exception. If implementation later shows the approved shape is wrong,
the implementor must stop and route the change through Deliverable Owner sign-off, an in-place
specification update, and the Implementation And Review Change Log rather than
inventing a split or stack after coding has started.

Use these topologies:

- **Single-deliverable branch** — one deliverable, one specification, one branch/PR. Default for
  small and medium changes.
- **Milestone branch** — multiple ordered deliverables and specifications in one worktree, one branch,
  one shared run log, one PR. Use when the milestone is reviewed as one artifact.
- **Sibling branches** — multiple independently reviewable branches/PRs for one
  milestone. Use when deliverables do not require a stack dependency.
- **Stacked review lane** — multiple dependent deliverables, each on one branch and one PR,
  stacked inside **one lane worktree** using `gh-stack` or explicit PR bases. Each branch is separately reviewed
  and still requires human sign-off. Use when review boundaries or lower-layer/upper-layer
  dependency justify stack overhead.

Never model a stack as multiple stacked worktrees. That became too difficult to manage
after even two worktrees. Stacks are branches inside one lane worktree.

For stacked lanes, keep this mental model:

- one worktree = one isolated agent lane; a stacked lane is the deliberate exception that
  contains multiple dependent deliverables
- one stack inside that worktree = one branch and one reviewable PR per deliverable
- one branch = one deliverable review unit, represented by commits, not by a remembered file list

If the Deliverable Owner picks `stacked` for something that should be a milestone branch or sibling
branches, flag the concern once and continue with the stated topology if reaffirmed.

## Startup sequence

1. Confirm the delivery topology the Deliverable Owner specified, or propose the simplest topology
   that fits the intended review artifact.
2. Load the matching workflow. Load its template for a new specification
   or when checking structure. For a narrow amendment use the assigned
   sections and relevant writing rules.
   - [Regular workflow](regular-branch-workflow.md) and [template](regular-specification-template.md) for single-deliverable,
     milestone-branch, and sibling-branch specifications
   - [Stacked workflow](stacked-branch-workflow.md) and [template](stacked-specification-template.md)
3. Use the [bundled methodology](references/spec-driven-development-methodology.md)
   for the relevant contract, topology and review rules.
4. Read project orientation (for example `AGENTS.md` or a repo-specific
   orientation file) if present.
5. For stacked topology, read the `gh-stack` skill if available. If not available,
   proceed with this skill's bundled stacked summary and flag that command-level stack
   guidance may need Deliverable Owner review.
6. Resolve `DOCS_ROOT` from `AGENTS.md`, the standards index, or another repo-local
   orientation document. Do not assume that a directory literally named `docs/` is the
   docs root; some repos use `.zazz/` as the root and reserve `.zazz/docs/` for imported
   reference guides.
7. Read `<DOCS_ROOT>/standards/index.yaml` from the active worktree when present and load only the
   standards relevant to this deliverable's file set.
8. Resolve the repo's documentation operating model from `AGENTS.md`: where active
   specifications under `<DOCS_ROOT>/specifications/` are tracked, ignored, mirrored, or
   promoted; where durable project docs live; and whether GitHub Wiki, Confluence, Zazz
   Board, Jira, or committed Markdown is authoritative for final docs.
9. Inspect existing specifications in `<DOCS_ROOT>/specifications/` or the mirrored
   external specification surface to calibrate level of detail.
10. Begin the dialogue. One bounded deliverable/specification at a time, while keeping the larger
   milestone topology visible when multiple specifications share one branch or run log.

## Interaction model

Deliverable specification creation is **interactive with the Deliverable Owner**. Always.

- Draft, present, redirect, revise. Don't deliver a "finished" specification and ask for
  approval.
- Ask short, targeted clarifying questions only when scope, contracts, or ACs are
  genuinely underspecified — not as a long Q&A intake.
- The Deliverable Owner is the source of truth. If their input contradicts something you derived
  from the codebase, ask which to follow.

## Intake

Use the [intake guide](references/intake.md) to identify missing decisions
and ask only for unresolved details. Record remaining open questions.
Do not start work that depends on an unanswered question.

## Repo conventions you must respect

- **The integration branch worktree** (e.g. `dev/`, `main/`) **is read-only** except for sync. Never write
  specifications or implementation files into it; always work from the active feature worktree or the repo's approved
  documentation surface.
- Follow the project's specification storage model. For new work in Zazzles use
  `standalone/<slug>.md` or `initiatives/<slug>/<slice>.md` under `.zazz/specifications/`.
  Register the first date and direct link in the root `index.md` and, for a slice, in
  its initiative's `index.md`. Link the plan back to the slice. Preserve dates on edits
  and moves, update incoming links and verify both directions. Existing series stay in place.
- **External specification storage**: when the repo policy says specifications are not committed, store or link them
  in Zazz Board, Jira, GitHub Wiki, Confluence, or the declared external surface and
  include enough stable identifier context for agents and reviewers to find the artifact.
- **Run log**: use the storage surface declared by the repo. When stored on disk, default
  to the repo-declared filename under `<DOCS_ROOT>/ephemeral/`, usually excluded from
  Git by repo-local or bare-repo exclude rules. External Zazz Board notes or tracker
  records are also valid when declared. If the repo does not use Zazz Board, `ephemeral/`
  may be the exclusive record surface when declared. If the repo does use Zazz Board, use it as
  the shared execution-record surface when multiple agents need the same run log or handoff
  context across worktrees and sessions. Milestone branches use sections per specification.
- **Stacked review lane**: one worktree contains the stacked branches using the selected stack method. Do not create stacked
  worktrees. A worktree normally has one deliverable, but a stacked lane may contain multiple deliverables and specifications
  when those deliverables are intentionally stacked for review.
- **Standards** follow local routing. Check `<DOCS_ROOT>/standards/index.yaml` when present. Specifications prescribe the
  applicable standards; the Contributor Agent verifies via its own index lookup.
- **Branch scope discipline**: the specification is scoped to the diff between its branch and
  its immediate parent for a stack layer or the confirmed integration branch otherwise.
- **Approved review shape discipline**: specifications define decomposition and stacking
  before implementation. A PR must show conformance to the approved review shape; a
  needed topology change requires Deliverable Owner sign-off, an in-place specification update, and
  a change-log entry; it is not a late implementation choice.
- **No direct integration merges**: agents may commit/push feature branches, but all
  changes reach the integration branch only through human PR review. Do not write specification
  prompts that tell agents to merge to the integration branch directly.
- **Manual evidence storage**:
  - Follow the repo's declared artifact policy for baselines, OpenAPI inspection outputs, screenshots, captured
    comparisons, smoke outputs, and performance artifacts.
  - Prefer durable repo-local ignored paths, committed evidence paths, or Zazz Board attachments/notes over ephemeral
    locations.
  - **Never rely on `/tmp/`** for evidence that must survive reboot.

## Draft and verify

Apply the [writing instructions](references/writing.md) as you draft.
Start with acceptance and tests, then execution, prompts and halt conditions.
For a revision check the affected sections and change log. Before handoff use
the [quality bar](references/quality.md).

## Stacked mode

Only for dependent drafts, use the [stack criteria and calibration](references/stack.md).
Follow the [branch workflow](stacked-branch-workflow.md) for commands and
the published-history rule.
