# Write the PR title and description

## Template Precedence

Use the first applicable source below:

1. Repo PR template under `.github/`
2. This skill's fallback template at [PR template](../PR-TEMPLATE.md)

If a repo PR template exists, it is the primary structure.
Do not ignore or replace it with the skill template.

Instead:

1. Preserve the repo template's headings, order, tone, and required prompts.
2. Fill the template accurately from repository state.
3. Incorporate the PR Builder skill's added value inside that structure whenever possible:
   - governing context links
   - clearer `Why`
   - functional summary instead of file inventory
   - reviewer validation steps tied to acceptance criteria and sourced from the specification when available
   - explicit automated-test confirmation plus manual or domain-specific checks where relevant
   - scope, risk, and code-quality review focus
4. Add a short extra section only if the repo template has no good place for critical reviewer context.
5. Keep any add-on concise so the PR still feels native to the repo.

## PR Content Rules

- Put any required first-line test alert first. Follow it with the authoritative deliverable, ticket or specification links when the repo has them.
- Prefer one primary work item plus only the supporting links a reviewer actually needs.
- Describe shipped behavior and review scope, not coding play-by-play.
- Summarize functional areas, not a file-by-file inventory.
- Call out specific code hotspots only when they matter to review or risk.
- Keep the PR scoped to the change under review. Do not expand it into future features, backlog ideas, or unrelated follow-up work.
- Keep the PR intelligent and context-aware: omit sections that do not apply to the current change instead of filling them with boilerplate.
- Do not add a generic follow-up-work section by default.
- Mention an open item only when it directly affects how the current PR should be reviewed, merged, or treated as draft.
- Include only tests that were actually run.
- State whether the relevant automated test suite passed, failed, or remains incomplete.
- If verification is incomplete, say so plainly.
- Make it clear which acceptance criteria are already covered by automated tests and which still need manual confirmation.
- Do not require reviewers to manually re-prove every acceptance criterion when reliable automated coverage already demonstrates it.
- Call out schema changes, migrations, feature flags, or operational risk explicitly.
- Keep reviewer focus high: what changed, why it matters, where to pay attention, and how to validate.
- Reviewer instructions should include:
  - a checklist-style reviewer notes section rather than loose prose when the template allows it
  - what the human reviewer should inspect, test, or confirm
  - how to validate the acceptance criteria using specification guidance when available
  - which automated tests were run and what they cover
  - whether the relevant automated tests passed
  - which standards, guidelines, or repo-specific review rules were already checked by agents or automation
  - what still needs manual, functional, or UAT confirmation
  - additional verification guidance only when the change introduces review-relevant concerns beyond the baseline acceptance and UAT checks
  - what scope boundary the reviewer should confirm
  - a reminder to do a cursory code-quality inspection in the touched areas
- When a repo PR template exists, strongly incorporate it rather than generating a competing structure.
- Do not imply that agent-generated PR content replaces Deliverable Owner approval or human merge authority.
- For draft PRs, include a compact author-side review checklist before the formal reviewer notes.
- For stacked PRs, include a compact stack map and clarify whether the PR is lower, middle, or upper in the stack.
- Before opening or updating the draft, run the [pre-draft mechanical checks](../SKILL.md#pre-draft-mechanical-checks)
  against the pinned base: validate canonical title/scope labels, show the size summary alongside the estimate
  (declaring any exclusions or exceptions as required and stopping at an unapproved limit), check whether existing
  tests or fixtures changed so any mandatory first-line test alert is present, and check required commit trailers.
- For any executable shell or CLI verification block included in the PR body, insert it literally (avoiding `$`
  pattern truncation), verify shell syntax after reading back the published body, and confirm the command selects and
  runs the intended tests or benchmarks with nonempty output.
- When reporting timing or benchmark comparisons, use a separate table per unit, state what one operation includes,
  show absolute and percentage change together, label the median of paired differences, and include a repeated-build
  control for small deltas.
- State any known pre-existing limits or unfixed wrong results relative to the pinned base, each with its linked tracker
  issue.
- Link each posted review and separate response. Keep the original comments
  intact. Show open challenges and the verified head without replacing either post.

## Preferred Structure

When the repo does not provide a stronger template, use:

1. Context
2. Why
3. Functional overview
4. Draft status and author-side review checklist
5. Stack map when relevant
6. Reviewer notes
7. Verification
8. Risks or rollout notes when relevant
9. Demo when relevant

`What changed` is optional. Include it only when the functional overview is not self-evident.

## Reviewer Notes Requirements

The reviewer notes must be specific enough that a human can validate the acceptance criteria without reverse-engineering the diff.
It should use the governing specification or tracker record as the source of truth for acceptance checks.
When the template allows it, prefer checklist-style bullets that a reviewer can work through quickly.

Include:

1. Acceptance-criteria groupings or scenario checklist sourced from the specification when available
2. Setup or preconditions
3. Step-by-step validation actions
4. Expected results tied to acceptance criteria or core scenarios
5. Any commands, feature flags, test data, or environment notes required
6. Automated tests that were run and the coverage they provide
7. Whether the relevant automated tests passed, failed, or remain incomplete
8. A prompt for the reviewer to validate test quality: whether the tests prove the right
   behavior, cover realistic edge cases, and avoid low-value coverage padding
9. Standards, guidelines, or repo-specific review rules already checked by agents or automation
10. Manual validation still expected from the reviewer, especially for user-facing behavior, regressions, or high-risk flows
11. Some level of user acceptance testing when the change affects user-facing behavior or requires human confirmation beyond automated coverage
12. Additional domain-specific verification only when it materially helps review for this PR, such as API checks, data inspection, or operational validation
13. A short review-focus checklist that asks the reviewer to confirm:
   - the implementation satisfies the linked deliverable, specification, or ticket
   - the tests meaningfully prove the behavior rather than only passing
   - the code stays within the intended scope
   - the touched areas look reasonable from a code-quality and maintainability standpoint

If the validation was already performed by an agent or by a human QA process, reuse that evidence and compress it into reviewer-friendly instructions.
It is acceptable to group acceptance criteria into meaningful scenarios rather than restating every criterion verbatim, especially when automated tests already provide reliable coverage.
Keep the fallback structure generic. Use repo templates and `AGENTS.md` to enforce more specific team workflows when present.
Omit optional subsections entirely when they do not apply to the current PR.

## Title Guidance

Prefer a title that states the outcome, not the implementation mechanism.

If the repo convention requires a ticket prefix, include it. If not, do not force one.
Use [Draft PR Handling](../SKILL.md#draft-pr-handling) for title markers. Omit them during final preparation.

Good patterns:

- `Add role management UI for RBAC milestone 2`
- `Fix deliverable status transitions for blocked execution tasks`
- `Refactor standards loading to use docs-root index discovery`

Avoid vague titles like:

- `Updates`
- `Fix stuff`
- `Changes from review`

## Quality Bar

A PR package is complete when a human reviewer can quickly answer:

1. What governing work item or specification does this PR belong to?
2. Why was it needed?
3. What changed functionally?
4. How should I validate the acceptance criteria?
5. What must happen before a draft PR is ready for formal review?
6. If stacked, where does this PR sit and what does it depend on?
7. What should I review most carefully for scope and code quality?
8. Are there any review-relevant risks or rollout concerns inside this PR?
