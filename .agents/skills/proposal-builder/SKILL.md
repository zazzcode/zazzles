---
name: proposal-builder
description: "Explore an open product, architecture or delivery decision with the owner. Turn a discussion into a proposal, compare alternatives, revise an earlier choice or record the outcome. Skip routine work with a settled approach."
---

# Proposal builder

## Purpose and scope

Help the owner decide whether or how to proceed. Produce a focused question,
a comparison or a decision record, depending on what they asked for.
The owner decides. Approval of a proposal alone grants no authority to
schedule, implement, publish or release work.

## Start at the open question

Read the brief, relevant project instructions, standards and linked evidence
when available. Look for an existing decision on the same question. Reuse
its terms and link any originating issue. Separate agreed constraints from
preferences and unknowns.

- **Explore together.** Use [owner dialogue](references/dialogue.md) for a
  conversation, competing views or a transcript. If the owner wants to talk
  first, keep the discussion in the conversation.
- **Draft now.** Use the [template](template.md) selectively. Write from the
  available evidence. Mark consequential gaps and suggest how to resolve them.
- **Revise or record a decision.** Read the current record first. Use
  [revisions](references/dialogue.md#revise-a-decision) to preserve history
  and check what the new evidence affects.
- **Several choices share a journey.** Use [decision bundles](references/bundles.md)
  when the owner can decide them separately. Keep alternatives to a single
  question together.

If the approach is settled and the request is to plan or deliver, skip the
proposal. Use the existing decision and [choose the handoff](#choose-the-handoff).
For a lasting description of a capability, use the project's product record
when maintained or requested.

## Compare the options

1. Ask a question the owner can answer. Name the person affected, their task,
   what goes wrong today, the desired outcome and exclusions.
2. Compare feasible options against the same criteria. Include keeping current
   behavior or deferring when realistic. Explain hard constraints that rule out
   alternatives. If only one option survives, explain why.
3. For connected work, trace a real or illustrative journey through the
   handoffs, including a failure or partial result. Identify the actor,
   input, state change and next owner. Label simulations and distinguish
   observed results, reported claims and assumptions. Cite the evidence.
4. Recommend a course, explain its cost and strongest objection, and name
   evidence that would change your view. If a missing fact could reverse the
   choice, describe the smallest useful check. Leave it unrun unless authorized.

## Record and verify

Use the requested format and project conventions for storage, identifiers,
decision states and any existing index. Follow the owner's requested destination
within the authorized scope. When the destination or write authority is unclear,
return the draft as Markdown and identify the missing detail. Keep the skill
folder unchanged. No repository, index, feature catalog or other skill is required.

Keep the recommendation distinct from the decision. Start new proposals as **draft**.
Record **accepted**, **deferred** or **rejected** only on explicit owner
direction. Record who decided what, why, when and the source where known.
Mark missing details as unknown. A successful trial or silence cannot change
the decision. Preserve dissent and any conditions on acceptance.

Before returning, verify that the recommendation follows from the comparison,
the status matches the owner's words and the sources support the claims.
Update any applicable index within scope. Check links and run local document
checks if available.
Report the result, unresolved questions, next decision and any unverified steps.

## Choose the handoff

Suggest the smallest next record allowed by the project. Link existing records
both ways where authorized. Name a missing record as a proposed next step.
Create or update downstream artifacts only when assigned.

| Situation | Next step |
| --- | --- |
| Open, deferred or rejected | State what remains open, the revisit condition if any, or why work stops. Do not advance the affected choice. |
| Bounded change with sufficient scope and checks | Return to the issue when it can serve as the contract. |
| One deliverable needs a fuller contract | Use one standalone specification. |
| Deliverables must work together | Go directly to the initiative and implementation plan. Identify dependencies, shared checks and a specification for each deliverable. |

Flag accepted constraints for the architecture record and enduring user behavior
for a maintained or requested capability record. Neither a new issue nor a feature
document is a prerequisite to planning. Keep execution under separate authority.

Adapted from Zazzles Platform's proposal workflow and `zazz-skills` at
`fe0b3bf`. Retain the [license](LICENSE) with the folder.
