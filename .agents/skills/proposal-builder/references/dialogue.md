# Work through a decision with the owner

## Explore the choice

Start with the question in the owner's terms. Reflect back what is already
settled. Ask the next question whose answer would change the choice. Use
the answers to narrow the alternatives. Avoid a fixed questionnaire.

| If this is unclear | Ask |
| --- | --- |
| Who bears the cost | Who encounters the problem and what do they do today? |
| What is fixed | Which constraint would make an otherwise attractive option unusable? |
| What matters most | If the simpler design takes longer for the operator, which cost matters more? |
| What could settle a disagreement | What would you need to observe to change your mind? |

For notes or transcripts, attribute views accurately. Separate proposals,
decisions and unanswered questions. If speakers disagree, describe the
tradeoff without implying consensus. Use a concise summary and cite only
material the audience can access. Keep private discussion out of public drafts.

## Example conversation

**Owner** “Should the portal show partial results? People want earlier feedback.”

**Agent** “A reviewer could see completed checks sooner, but a missing check
might look like a pass. What decision does the reviewer need to make before
the run finishes?”

**Owner** “They can start investigating. Only a complete run can support release.”

**Agent** “I'll compare waiting for the full run with showing an incomplete
report that identifies missing checks. Both preserve the release rule.
I favor the second option if reviewers can reliably tell the difference.
A walkthrough where they mistake a partial report for a complete one would
change that recommendation.”

The owner confirmed a constraint. The display choice is still open.
When a draft is requested, use the [template](../template.md) with that
distinction intact. In discussion mode, offer the next unresolved tradeoff.

## Revise a decision

- If new evidence changes a draft, revise the comparison, recommendation and
  affected links in place. Preserve settled constraints and note why the
  recommendation changed.
- If an earlier decision still governs, retain it while a proposed change
  is pending. Identify downstream work that depends on it. A new trial alone
  cannot overturn a decision.
- When the owner replaces a decision, preserve the earlier outcome, rationale
  and source. Mark the old decision **superseded** and link the replacement
  back to it. Within one record, keep a dated history when dates are known.
  Where writes are restricted, return the proposed edits and missing links.
- If a dependency is declined, remove it from the viable options. Reassess
  dependent choices and leave unrelated ones intact. Flag affected plans or
  contracts for their owners before relying on the changed assumption.
