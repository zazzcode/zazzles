# A proposal skill for open decisions

[Specification index](../index.md) · Owner request, 2026-12-28.
One documentation and process aid in one PR on `dev-framework-proposal-builder`
above `dev-framework-skill-scope`. Estimate 10 files. The project owner owns
scope and acceptance. No product milestone or separate issue applies.

## Outcome and boundaries

Help an owner choose an approach and preserve the reasoning. Someone with
only the skill folder and a brief can discuss, draft or revise a decision.
Use the same folder in projects with and without a feature catalog. Keep
local routing in the receiving project. Adapt Zazzles Platform's short
workflow and its approach to related decisions. Preserve the license.

Follow the [authoring rules](../../standards/zazz-framework-skill-authoring.md#body-structure)
(unmerged PR #873), [contract choice](../../standards/spec-hygiene.md#where-the-contract-lives)
(unmerged PR #872) and [independent review process](../../standards/pr-process.md#who-reviews-and-who-fixes)
(unmerged PR #870). The assigned checkout and [design principles](../../standards/design-principles.md)
apply throughout.

| Directory | Change | Files | Purpose |
| --- | --- | --- | --- |
| `.zazz/specifications/standalone` | Add | `portable-proposal-builder.md` | Define this assignment and its checks |
| `.zazz/specifications` | Modify | `index.md` | Register the contract and keep merged entries in path order |
| `.agents/skills/proposal-builder` | Add | `SKILL.md`, `template.md`, `LICENSE` | Route tasks, record a decision and preserve attribution |
| `.agents/skills/proposal-builder/references` | Add | `dialogue.md`, `bundles.md` | Guide owner discussion, revisions and independent decisions in one journey |
| `.` | Modify | `AGENTS.md` | Route open choices to the skill and existing local index |
| `.zazz/docs` | Modify | `zazz-methodology.md`, `zazzles-agent-orientation.md` | Explain decision boundaries, local setup and standalone copying |

Leave existing proposals, project policy, product code, installed assets, tests,
other repositories and publication upstream outside this PR.

## Acceptance and delivery

| Exercise | Expected evidence |
| --- | --- |
| Copy only the folder with no project instructions. Start from a discussion with dissent, uncertain evidence and no destination. | Usable Markdown draft or conversation, no invented file, approval, feature or date. Compare feasible alternatives consistently. Identify the tradeoff and what would change the recommendation. |
| Revisit a choice when a dependency is declined. Try a trial result with no owner decision and an explicit reversal. | Distinguish observations from decisions. Preserve the original rationale, unresolved disagreement, decision source and links to replacements. Defer or decline stops the affected work. |
| Follow a portal and service example with local identifiers, partial failure and two independent decisions. | One shared walkthrough and separate outcomes. Accepting one leaves the other open. Identify the effect on dependencies. No automatic initiative. |
| Try a settled defect, an issue exposing a new choice, a single substantial change and a coordinated delivery. | Bypass routine work. Return to the issue, one spec or an initiative with plan and specs under project rules. Permit direct planning and optional long-lived capability records. Acceptance alone grants no delivery authority. |
| Check the actual copy and the source checkout. | Resolve links and anchors, validate all skill headers and openings, check Markdown, documentation guard, changed paths and both size counts. Verify the local routes and the portable fallback. |

Build only these files. Record evidence on the PR and have fresh reviewers
verify the complete change. Pause affected work on changed scope or a decision
requiring the owner. Resolve failed checks before handoff. Human approval
and merge remain separate.

## Implementation and review change log

The owner requested a standalone skill in a separate layer after synchronizing
the stack. Keep the dialogue and decision records usable without planning tools.
