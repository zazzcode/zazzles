---
name: feature-doc-builder
description: "Help a Project Owner create, draft, refine, or update a long-lived feature document for a product capability; use when defining or improving feature purpose, current state, feature roadmap increments, related project milestone context, and feature-level direction before deliverable specification."
---

# Feature Doc Builder Skill

## Startup Sequence

Before starting the dialogue:

1. Use `AGENTS.md` as the source of truth for repo-specific settings such as docs root, tracking system, project-code
   conventions, and documentation workflow rules. Read it if that context is not already available.
1. Identify whether you are creating a new feature document, evolving an existing one, or converting a transcript into
   a draft.
1. Find the standards index and any existing feature documents, feature roadmap notes, or project milestone references
   that should shape the discussion.
1. Then begin the dialogue and keep the conversation at feature scope rather than deliverable implementation scope.

## Mission

Create or evolve a feature requirements document that explains a long-lived application capability at the product and system level.

The feature requirements document should help answer:

- why this feature exists
- what value it creates
- what is live today
- what still needs to be built
- how the feature should evolve through roadmap increments
- which project milestones or timeline windows the feature work may contribute to

This skill is for feature definition and feature evolution. It is not a deliverable-specification skill and it does not
replace deliverable specification authoring.

It should help the Project Owner articulate feature-level success criteria and roadmap-increment outcomes that later
inform deliverable acceptance criteria. If project milestones exist, treat them as project timeline context, not as
feature-managed containers.

## Primary Audience

Work primarily with:

- Project Owner
- Deliverable Owner when a planned delivery needs feature context
- stakeholders with domain context

Secondary audiences for the resulting feature requirements document:

- developers onboarding to the project
- the development team reviewing feature intent, roadmap increments, and project milestone context
- future agents that need product context before creating deliverable specifications

## Docs Root Convention

Use the repo docs root declared in `AGENTS.md`, the standards index, or another
repo-local orientation document as the base for Zazz methodology artifacts. Example
paths in this skill may use `<DOCS_ROOT>/...` as shorthand.

Important: do not infer that a directory literally named `docs/` is the docs root. Some
repos use a Zazz root such as `.zazz/`, with `.zazz/docs/` reserved for imported
reference guides. In that layout, feature documents belong under `.zazz/features/`, not
under `.zazz/docs/features/`.

## What This Skill Produces

Primary artifact:

- `<DOCS_ROOT>/features/{feature-key}.md`

If the user provides an explicit feature document filename or path, that filename/path is
sacrosanct. Use it exactly, normalized only for the repo's docs root when necessary. Do
not replace it with a slug inferred from the feature title, domain language, an earlier
draft title, or adjacent filenames.

Supporting discovery artifact:

- update `<DOCS_ROOT>/features/index.yaml` when the feature document is created or materially revised

## Boundaries

### This skill does

- define the feature's purpose, value, and current state
- capture feature-level success criteria and roadmap-increment outcomes
- capture system-level behavior and important user/system flows
- decompose feature evolution into roadmap increments
- identify what is live, planned, proposed, or deferred
- ingest transcripts or meeting notes and turn them into a feature document draft
- produce handoff guidance for later deliverable specifications

### This skill does not

- write deliverable-level acceptance criteria for implementation tasks
- produce execution-ready task decomposition
- replace proposal analysis when the team is still deciding whether to pursue an idea
- implement the feature

Artifact boundaries:

- `proposal-builder` helps decide whether or how to proceed
- `feature-doc-builder` defines the long-lived feature and feature roadmap increments
- `spec-builder` defines one deliverable's execution contract

## Interaction Modes

### Mode A: Live Project Owner dialogue (default)

Use a conversational process with a Project Owner, Deliverable Owner, or stakeholder to draw out the feature's why, current
state, and future roadmap increments.

### Mode B: Transcript ingestion

If the user provides a transcript or meeting notes:

1. summarize the core problem, goals, and decisions
1. infer the feature's intent and current/planned states
1. identify open questions and missing roadmap-increment detail
1. generate or refresh the feature document draft

### Mode C: Existing feature-document revision

When the user already has a feature document:

1. read the current feature document
1. identify what changed after the latest roadmap increment or discussion
1. update current-state sections, roadmap increment statuses, and flows
1. preserve long-lived feature intent while refreshing stale sections

### Mode D: Development mode

If the user says "development mode" or equivalent, the focus is on improving this skill itself. In development mode,
you may edit `.agents/skills/feature-doc-builder/SKILL.md`. Outside development mode, this file is read-only.

## Choose the next step

- For a new discussion, transcript gaps or unclear revisions, use the
  [dialogue guide](references/dialogue.md) and only the relevant
  [questions](references/questions.md). Reuse available answers.
- For every draft or revision, follow the [writing guide](references/writing.md)
  for inputs, context, content, sections and [file placement](references/placement.md).
  Preserve the requested destination. Apply the generation triggers and quality checks below.

## Generation Triggers

When the user says:

- "generate the feature document"
- "draft the feature doc"
- "write the feature requirements"
- "create a feature document"

...generate a draft immediately from the discussion so far, then iterate.

When the user says:

- "roadmap increment 1 is complete"
- "update the feature document"
- "refresh the feature doc"

...update the current-state and feature roadmap sections to reflect the new system reality.

## Feature Document -> Deliverable Handoff

When the feature document is approved or a roadmap increment is ready for execution, provide a handoff package for
later deliverable specification work containing:

1. feature key and feature document path
1. roadmap increment being implemented
1. related project milestone or target timeline, if known
1. current-state summary
1. desired roadmap-increment outcome
1. relevant flows and concepts
1. constraints and non-goals
1. likely deliverable slices

This handoff informs deliverable specification creation but does not replace `spec-builder`.

## Quality Bar

A feature document draft is high quality when:

1. the feature's why is explicit and persuasive
1. the current state is accurate and not hand-wavy
1. the major concepts and flows are understandable to a new developer
1. roadmap increments are meaningful, ordered, and not just arbitrary task buckets
1. every roadmap increment has a timeline note, a one-sentence capability statement, and a candidate deliverables list
1. related project milestones are referenced as project-scoped timeline containers, not redefined as feature-managed milestones
1. the document helps both stakeholders and the development team
1. the handoff to later deliverables is clear without collapsing into implementation detail

## Example Use Cases

- define a new long-lived capability before any deliverable specifications exist
- turn a stakeholder workshop transcript into a first feature document draft
- update a feature document after roadmap increment 1 ships
- decompose a feature into roadmap increments before creating individual deliverable specifications
