# {{Outcome}} · Implementation plan

{{For a long plan add a linked table of contents here. Keep only the headings in use.}}

## Why we need this

{{Who encounters the problem? Show what happens today, why it matters and what a
successful outcome looks like. Lead with one concrete before-and-after example.}}

| Today | After the change | Who benefits |
| --- | --- | --- |
| {{Current observable behavior}} | {{Desired behavior}} | {{Reader, operator or system}} |

## Work bundle

{{Link the initiative index. Name the outcome, owner and source of approval. Identify
the requested deliverable and exclusions. Link the roadmap or tracker for any milestone
assignments. Show which slices fall due at each checkpoint. Use the plan for dependencies
and delivery order.}}

| Review question | Where to look |
| --- | --- |
| What do we know today? | {{Research, revision, evidence and limits}} |
| Where do the responsibilities and data move? | {{Architecture, design, contracts and flow diagrams}} |
| What will a person see and do? | {{User journeys, HTML mockups, UI states and accessibility checks}} |
| What example can a reviewer try? | {{Sample data, source or synthetic label, expected output and the slice that verifies it}} |
| How do we know the overall change works? | {{Acceptance examples, measurement protocol and review record}} |

Link each supporting file to its decision or check. Distinguish selected behavior from
illustrations and open options. Use real section links in the completed plan. Omit irrelevant rows. Distinguish included
materials from existing references, private inputs and pending evidence.

## Phase {{number}} · {{outcome}}

### Why we need this

{{Explain the remaining problem and why this phase comes now. Name the capability that
will be available even if the following phase has not shipped.}}

| Slice and specification | Why we need this | Result after merge | Depends on | Proof |
| --- | --- | --- | --- | --- |
| {{ID and link}} | {{Concrete current difficulty}} | {{Change for each affected audience}} | {{Earlier contract or independent}} | {{Named test or walkthrough}} |

Repeat the phase block when needed. For a plan without phases, use a single delivery table.
Begin each detailed slice with its reason before describing its scope or implementation.
For each full deliverable use the applicable `spec-builder` workflow and template. Label
outlines separately and say what evidence is needed before expanding them.

## User documentation

{{Which existing instructions will become misleading? For each user-facing slice name
the guide, the question it must answer and the walkthrough that proves a reader can
follow it. Explain what the product shows, why it matters and what remains unknown.
Schedule the update with the behavior it describes. Omit this section for work with
no change to the user experience or public interfaces.}}

## Shared design and decisions

{{Link the authoritative design. Identify the owner of each shared rule and the first
slice that introduces it. List invariants, compatibility, rollout or rollback constraints,
and trade-offs. Explain each settled choice once. Give a recommendation for each open
decision and name what it blocks.}}

For UI work, record the approved experience and its differences from the reference.

| Task and starting state | Action and destination | Return or recovery | Acceptance check |
| --- | --- | --- | --- |
| {{Reader goal}} | {{Visible change, navigation and focus}} | {{Back, retry or alternate path}} | {{Named test or manual scenario}} |

## Pull requests

{{Explain why these review boundaries work. Separate the current documentation review
from future implementation PRs. Use the repository's counting rules and pinned bases.}}

| Slice | Branch | Base | Estimated counted files | Prerequisites | Boundary check | Integration state after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| {{ID}} | {{Proposed branch}} | {{Integration or parent branch}} | {{Count}} | {{Dependency}} | {{Observable pass condition}} | {{Useful behavior and limits}} |

{{Identify the assigned worktree for each group and any independent work. Say who owns
shared edits, when dependent slices can start, how branches are updated under repository
policy and how to back out a change without breaking consumers.}}

## Verification and review

{{Map the original examples to acceptance points. Cover the combined result and important
intermediate states. Identify comparable baselines, performance signals, hard stops and
how improvements will be checked when cost matters. Label planned tests and actual
measurements separately.}}

| Review | Finding and consequence | Decision and reason | Evidence or outstanding check |
| --- | --- | --- | --- |
| {{Perspective}} | {{Problem}} | {{Correction or justified deferral}} | {{Test, reference or limitation}} |

## Scope and next decisions

{{What is deliberately excluded, why, which files or decisions need a later update and
what the owner needs to decide now. A plan alone gives no permission to implement.}}
