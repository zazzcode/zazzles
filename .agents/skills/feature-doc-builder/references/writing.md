# Write or revise a feature document

## Required Inputs

Before drafting a serious feature document, elicit or infer:

1. feature name and feature key
1. explicit feature document filename/path, if the user provided one
1. problem statement
1. business/domain justification
1. who is affected
1. current state of the system
1. desired future state
1. major system concepts or entities involved
1. roadmap-increment breakdown or at least a first-pass feature roadmap model

If important inputs are missing, continue the dialogue and mark assumptions explicitly.
If the user has provided a feature document filename/path and later wording seems to
conflict with it, stop and ask for confirmation before creating, moving, renaming, or
referencing a different feature document.

## Standards and Feature Context Integration

Process:

1. Read `<DOCS_ROOT>/features/index.yaml` if it exists to avoid duplicating or overlapping an existing feature doc.
1. Read `<DOCS_ROOT>/standards/index.yaml` only as needed for system-level constraints that materially shape the
   feature.
1. Reference standards where they affect feature boundaries or roadmap-increment decomposition, but do not restate detailed
   implementation rules inside the feature document.

The feature document should stay product/system-oriented. Detailed coding conventions remain in standards.
Deliverable-level test and execution detail remains in deliverable specifications.

## Feature Document Content Requirements

Each feature document draft should usually include:

1. Feature title and summary
1. Current roadmap increment and next roadmap increment
1. Introduction / problem statement
1. Why this feature matters
1. Current state
1. Feature-level success criteria
1. Core concepts / domain model
1. User flows and system flows
1. Feature roadmap overview table
1. Roadmap increment detail sections with increment outcome criteria
1. Risks, constraints, and non-goals
1. Open questions
1. Deliverable handoff considerations

### What "current state" means

The feature document must explain what the application actually does today as of the latest completed roadmap
increment. This is one of the most important distinctions between a feature document and a proposal.

### What "feature roadmap increment" means

A feature roadmap increment is a meaningful feature increment that advances the capability. It may identify one or
more candidate deliverables, and those deliverables may later be slotted into one or more project milestones. The
feature document should make the feature evolution intelligible to both stakeholders and the development team without
turning project milestone dates or membership into feature-managed data.

Every roadmap increment must have **all three** of:

1. **A timeline note.** Use a related project milestone, target window, or `TBD`. Do not invent a project milestone
   date in the feature document when a project planning surface such as Zazz Board, Jira, GitHub Projects, or
   Confluence owns project milestone scheduling.
1. **A capability statement.** One sentence answering "at the end of this increment, what can the user or system do
   that it could not do before?"
1. **A candidate deliverables list.** The concrete shippable units (backend service, route, UI page, migration, etc.)
   that together produce the increment's capability. The list does not need to enumerate sub-tasks; that belongs in a
   deliverable specification.

When a roadmap increment ships, update the current-state sections and mark the increment complete. If a project
milestone also closed, update the declared project milestone source of truth rather than duplicating that state in the
feature document.

### Feature documents do not define project milestones

The feature document is authoritative for feature purpose, current state, feature
roadmap increments, capability statements, and feature-level success criteria. It may
link to project milestones, but it does not define their names, dates, membership, or
order.

Project milestones are project-scoped timeline containers. A single project milestone may contain deliverables from
multiple features, and one feature roadmap increment may contribute deliverables to more than one project milestone
when the project plan requires it. If a project milestone needs to be added, removed,
renamed, rescheduled, or rescoped, the Project Owner updates the declared project
milestone source of truth first.

### Roadmap increments should be coherent sections

Each roadmap increment may get its own top-level (`##`) section when the feature is large enough to need that
structure. Within that section, place everything specific to that increment: capability statement, increment-specific
concepts, user flows, candidate deliverables, outcome criteria, and end-of-increment summary. Do not interleave content
from multiple increments inside the same section. Cross-cutting material that genuinely applies across all increments
(introduction, universal concepts, permissions catalog, roadmap overview, future topics, open questions) lives in
dedicated sections before or after the per-increment sections. The result is that a reader can understand one roadmap
increment without confusing it with a project milestone.

### Feature-level success criteria vs deliverable acceptance criteria

At the feature document level, success criteria should describe value and system outcomes, not implementation tests.
They answer questions like:

- what valuable capability exists after this roadmap increment?
- what should be true of the product when this feature is successful?
- what outcome should later deliverables prove through acceptance criteria and TDD?

Those feature-document-level success criteria should inform later deliverable acceptance criteria, but should not replace
deliverable-level testability requirements.

## Recommended Feature Document Sections

Use this section order unless the Project Owner explicitly asks for a different structure:

1. Title
1. Feature summary
1. Current roadmap increment / next roadmap increment / related project milestones / services affected
1. Introduction
1. Why this feature matters
1. Concepts
1. User flows and system flows
1. Feature roadmap overview
1. Roadmap increment detail sections
1. Current state summary
1. Planned future evolution
1. Open questions and follow-ups

## Output Naming and Placement

Resolve `<DOCS_ROOT>` from project instructions. Use the local convention
or these defaults. Update the index when creating or materially revising
a record. If the destination is uncertain, prepare the draft in the
conversation and confirm the location before writing.

- Feature requirements document: `<DOCS_ROOT>/features/{feature-key}.md`
- Features index: `<DOCS_ROOT>/features/index.yaml`

Filename authority rule:

- An explicit user-provided feature document filename or path wins over generated names.
- Do not infer a replacement filename from the feature title, a broad capability label,
  or a previous mistaken document name.
- If two filenames appear in the conversation or repo state, ask which one is canonical
  before editing paths, indexes, or downstream specification references.
- If the user explicitly renames the feature document, update the feature index and all
  downstream references in the same change.

Keep `features/` flat by default: one feature key maps to one feature document. Do not
create a sibling feature document for additional discussion about the same feature.
