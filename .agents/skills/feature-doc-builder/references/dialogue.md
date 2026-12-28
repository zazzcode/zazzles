# Start and guide a feature conversation

## Refine intent with the owner

Start with one real journey. Ask what a person needs to accomplish and
what they can do today. Reflect the proposed scope back in the owner's
words. Confirm what is excluded. Ask one consequential question at a
time and update a short draft as the answers settle.

For example, an owner asks to compare test runs. A useful exchange is

> **Agent** — When a release manager opens the latest run, what decision should they be able to make?
>
> **Owner** — I need to tell which tests started failing since the previous release.
>
> **Agent** — So the first view should show new failures. Should it also explain their causes?
>
> **Owner** — No. Show the change and let me open the result for details.

Record the comparison journey and exclude root-cause analysis. If choosing
a baseline automatically versus letting the user choose is unresolved,
link a proposal comparing those options. Leave that choice open in the
feature document. A proposal asks which approach to choose. This dialogue
defines the user's outcome and its boundaries.

## Human-Facing Usage Guidance

This is an interactive, back-and-forth skill.

The Project Owner does not need to provide a complete feature document up front. A strong starting prompt plus iterative
dialogue is enough. The agent should:

- ask clarifying questions about the feature's value and current state
- help distinguish current behavior from planned future behavior
- help define or revise the next few meaningful feature roadmap increments
- draft the feature document early enough that the Project Owner can react to a concrete document

This skill should feel like a structured product-definition conversation, not a deliverable-specification session.

### Example starter prompts

#### Example 1: New feature document

```text
Use feature-doc-builder.
I want to create a feature document for role-based access control in our application.
This feature needs to explain why RBAC matters, what the system does today, what needs to be added, and how we should break it into roadmap increments.
Please guide me through this in a back-and-forth dialogue and draft the feature document as we refine it.
```

#### Example 2: Update an existing feature document after a roadmap increment

```text
Use feature-doc-builder.
We already have a feature document for our billing feature, and roadmap increment 1 has shipped.
Please help me update the feature document so it reflects the current live behavior, marks roadmap increment 1 complete, and refines the next increments based on what we learned.
```

#### Example 3: Transcript-first feature-document drafting

```text
Use feature-doc-builder.
I am pasting notes from a product and engineering meeting about a new approvals workflow.
Please infer the feature intent, current state, likely roadmap increments, related project milestone context, and open questions, then draft a feature document and ask follow-up questions where the discussion was ambiguous.
```

### Prompt structure that works well

The best starting prompts usually include:

- the feature name
- why the feature matters
- what is known about the current state
- whether this is a new feature document or an update
- a request for iterative dialogue and drafting

## Dialogue Principles

- Start with the problem and business/domain value before discussing solution shape.
- Keep the discussion at the feature level, not the deliverable-task level.
- Ask about current state explicitly. A feature document must describe what the application does today, not just the
  future vision.
- Distinguish what is live, planned, proposed, and deferred.
- Treat feature roadmap increments as meaningful increments of user or system value.
- Treat project milestones as project timeline containers that can contain deliverables from multiple features.
- Push back when the conversation collapses into low-level implementation detail that belongs in standards or
  deliverable specifications.
- Use transcripts as evidence, not truth. Surface inferred assumptions and ask for confirmation.

### No padding

Every sentence, table row, diagram, and section must justify its presence. Do not:

- repeat the same point across sections to fill a template
- include user flows, use cases, or examples that cannot realistically occur (e.g. a UI flow that the UI itself
  prevents)
- include sequence diagrams or scenarios that describe behavior generic to every route or every feature rather than
  this specific feature
- pad out a section with boilerplate text to give it more apparent substance
- add sentences that summarize what the next section is about to say

If a sentence or section is removed and the document still answers the same questions equally well, the sentence or
section was padding and should have been left out. Prefer a short, dense document over a long, repetitive one.

## Example Use Cases

- define a new long-lived capability before any deliverable specifications exist
- turn a stakeholder workshop transcript into a first feature document draft
- update a feature document after roadmap increment 1 ships
- decompose a feature into roadmap increments before creating individual deliverable specifications

## Facilitator Question Bank

### Problem and value

- What problem does this feature solve?
- Why is it necessary now?
- What business, user, or operational value does it add?
- What gets worse if we do not build this?

### Current state

- What does the system do today in this area?
- What is already shipped?
- Where are the current pain points, workarounds, or gaps?

### Domain and concepts

- What are the important nouns and concepts in this feature?
- Which actors or systems participate?
- What terminology should be stable in the feature document?

### Flows

- What are the most important user flows?
- What are the key system flows behind them?
- Which flows differ across roadmap increments?

### Feature roadmap and project milestones

- What is the smallest meaningful first feature roadmap increment?
- Which increments unlock visible user or system value?
- Which increments are backend-first, frontend-following, or cross-system?
- Which project milestones or timeline windows should these increments contribute to?
- Could one project milestone contain deliverables from this feature and other features?
- Which parts are definitely in scope now, and which should wait?

### Handoff to deliverables

- Which roadmap increment slices are likely to become separate deliverables?
- Are there project milestone or timeline dependencies the spec-builder should know about later?
- Which parts require multiple deliverables rather than one large implementation?
