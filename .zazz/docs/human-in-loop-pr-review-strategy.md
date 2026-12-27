# Human-in-the-Loop PR Review Strategy for AI-Assisted Code

## Executive Summary

Use this guide to decide where a human reviewer should spend time. The
[execution standard](../standards/agent-execution.md#authorization-and-delivery) owns
authorization and contracts. [PR process](../standards/pr-process.md) owns review, human
approval and merge. [PR slices](../standards/pr-slices.md) owns size and stack policy.
The examples, risk signals and possible automation below help apply those standards.

## The Core Problem

Traditional review guidance assumes humans constrain both code production and review.
AI-assisted development changes that balance: generating code is cheap; building justified
confidence is still expensive.

The failure modes are predictable:

- One PR touches too many files, concepts, layers, or owners.
- Generated or mechanical files hide semantic behavior changes.
- Agent-generated tests are numerous but shallow, mock-heavy, or tied to private
  implementation details.
- Reviewers cannot tell whether the PR follows the approved implementation contract.
- Architecture, data, security, migration, or rollback risk is buried inside a broad
  implementation diff.
- Human reviewers become the cleanup crew for poorly shaped automated output.

The strategy is not "make every PR tiny." It is to make every review unit honest: a human
can understand the documented contract, inspect the important diff, trust the evidence,
and make a real approval decision.

AI review is part of the process, not approval authority. With concrete standards,
contracts, and evidence requirements, review agents handle detailed checks while humans
focus on spec alignment, evidence credibility, functional behavior, and merge judgment.

## Review Inputs

Every review needs three inputs.

### Implementation Contract

Compare the diff with the [implementation contract](../standards/spec-hygiene.md#where-the-contract-lives).
For a narrow bug or small enhancement, check the [issue](#simple-bugs-and-tasks).
For a standalone specification, follow the feature and architecture decisions it links.
For an initiative, check the assigned specification against the shared plan and dependencies.
A reviewer can assess the specification and the change together.

### Repo Standards

Use [the index](../standards/index.yaml) to match the paths and the activity. Look for
the expected pattern, prohibited shortcuts, edge cases, escalation conditions and proof.
Examples include error responses and transaction boundaries for an API, keyboard access
in a report, and the source and repeatable command for a generated change. Identify any
specialized owner who can assess those decisions.

### Evidence

Evidence can include:

- test commands and results
- screenshots or videos
- API or CLI output
- migration checks
- generated-file reproduction commands
- schema or snapshot diffs
- before/after behavior notes
- rollback or monitoring notes
- explicit explanation for missing automated coverage

Evidence should match the risk. A screenshot may support a UI claim; it does not prove API
contract compatibility. A unit test may prove a helper; it does not prove a workflow.

## Operating Model

The author packages the [review evidence](../standards/pr-process.md#evidence-and-human-review)
with `pr-builder`. Independent reviewers use `pr-review`. Risk and size labels help direct human
attention. A change can return to draft or to the contract when its scope or evidence is unclear,
even if CI passes.

## Agent-Assisted Review

For an independent pass, collect the following inputs.

1. `AGENTS.md` to resolve the docs root and repo workflow.
2. The governing specification, feature document, architecture document, bug report, or
   tracker task.
3. The PR diff.
4. The PR evidence.
5. Relevant standards selected from `<DOCS_ROOT>/standards/index.yaml`.

It produces:

- **Detected facts**: changed files, touched APIs, migrations, generated artifacts,
  tests added, commands run, missing evidence.
- **Contract grading**: whether the PR satisfies the governing implementation contract.
- **Standards grading**: which standards apply and whether the PR follows them.
- **Scope check**: unrelated edits, hidden behavior changes, and whether the diff still
  matches the approved review unit.
- **Test quality assessment**: whether tests prove behavior, use the right layer, and
  avoid mock-only or implementation-confirming assertions.
- **Operational assessment**: deployment, migration, rollback, observability,
  performance, security, and data-handling concerns.
- **Risk and reviewability assessment**: why the facts affect review depth and whether
  the PR can be reviewed as submitted.
- **Recommendation**: keep whole, request evidence, request rework, escalate, request
  specialist review, or return to specification when the approved review shape no longer
  fits.
- **Human attention map**: files, concepts, and decisions that deserve the deepest human
  review.
- **Findings** grouped by [review size](../../.agents/skills/pr-review/shared-rules.md#review-priorities--finding-sizing), separating facts from inference.

It should catch repeated senior-review issues before humans spend time on them: wrong API
status codes, inconsistent error shapes, unsafe SQL, missing transaction handling, weak
regression tests, unnecessary abstractions, duplicated local patterns, generated tests
that only confirm the implementation, and hidden data/auth/security/operational risk.

See [review passes](../standards/pr-process.md#review-passes-run-in-series)
and the [review loop](../../.agents/skills/pr-review-fix-loop/SKILL.md#ready) for the
sequence, independent checks and the final transition to human review.

## Decomposition Gate

The decomposition gate verifies that the implementation follows the review shape approved
in the specification. For features and deliverables, it should not be the first time the
team decides whether work stays whole, splits into multiple deliverables, or becomes a
stack.

A broad PR should normally remain draft until it has:

- a governing implementation contract
- an approved decomposition, stack, or large-exception review shape when the work is broad
- evidence, an agent review report, and a decomposition rationale linked to the approved
  specification
- a reviewer guide by file group, risk area, or stack branch

Use these signals during specification review and PR review:

- number of concepts a reviewer needs to hold at once
- number of architectural layers touched
- whether foundation work is mixed with consumers
- whether generated or mechanical files obscure semantic changes
- whether security, auth, data, migration, or operational risk is mixed with routine work
- whether each proposed review unit has its own acceptance criteria and evidence
- whether a human reviewer can understand the change without trusting automation blindly

For a material change in review shape, use the
[contract change procedure](../standards/agent-execution.md#authorization-and-delivery).

## Decomposition Strategy

Decompose by review concern, not by file count. For features and deliverables, this
decomposition should be captured and approved in the specification before implementation
starts.

Prefer this order:

1. Separate mechanical from semantic work.
2. Separate foundation from consumers.
3. Separate risk boundaries such as security, auth, migrations, billing, and background
   jobs.
4. Separate refactors from behavior changes.
5. Use vertical slices when they have independent acceptance criteria, evidence, and
   product value.
6. Use horizontal slices when layer risk differs.
7. Cap stack complexity. If honest decomposition creates dozens of PRs, the deliverable
   is too large and should become multiple deliverables.

A broad generated PR may stay whole only when the reviewer can validate it objectively.
Examples:

- deterministic generated artifact refresh
- generated code from an approved source contract
- mechanical codemod with a reproduction command
- formatting-only or lint-only changes
- generated snapshot updates with focused behavior tests

In those cases, review the source contract, generation command, integration impact, and
whether semantic changes are mixed into the mechanical diff.

## Stacked PRs

Order dependent changes when each incremental diff can be reviewed by itself.
The [stack standard](../standards/pr-slices.md#stacks) sets the base for each layer.
The following are review heuristics. Zazzles sets no fixed stack depth.

Use stacked PRs when:

- one deliverable crosses natural layers such as schema, service, API, UI, and rollout
- the single-PR diff would exceed the team's review budget
- the approved specification can name the stack slices before implementation starts
- the work can be split by stable boundaries such as migration, domain model, service
  behavior, API, UI, documentation, or rollout wiring
- foundation decisions need early human feedback
- each branch has a clear purpose, evidence story, and review boundary
- the team has a merge procedure for dependent PRs
- the stack can stay shallow, usually three or four PRs

Avoid stacked PRs when:

- the change is already reviewable as one PR
- the stack would exceed four or five PRs without a clear reason
- each PR only makes sense as "part 1 of a function"
- the stack exists only so the agent can continue coding before the design is settled
- CI or branch protection cannot handle dependent PRs
- the lower branch is volatile enough to invalidate upper branches repeatedly
- the work would be clearer as separate deliverables

### Stacked PR Process

Start with the [slice table](../standards/pr-slices.md#plan-the-slices-before-implementation)
and [review before stacking](../standards/pr-process.md#review-before-stacking).
Show the branch order, prerequisites, parent assumptions, local evidence and review focus in
each draft. Human reviewers work from the bottom up. After a lower change, recheck the upper
layers against their parents. The [stack guide](using-gh-stack.md) gives commands.

## Review Workflow

### Simple Bugs And Tasks

A small configuration change, dependency bump or generated refresh can have a sufficient
[task record](../standards/agent-execution.md#authorization-and-delivery).
For a bug, check the [issue contract](../standards/bug-fixes.md#define-the-contract),
the attempt history and [issue updates](../standards/bug-fixes.md#issue-checkpoints).
Look for the failing case on the original revision, the same case passing on the repair,
and the decision behind any existing test change.

For example, an issue might describe an incorrect count on one report. If the proposed
correction also changes what the shared count means to every reader, revisit the scope
and the underlying contract before continuing.

### Features And Deliverables

Start with the [specification](../standards/spec-hygiene.md). Compare each criterion to
the tests and evidence. Check implementation strategy, assumptions, migration and rollout
risk, approval of material changes and whether the review units still make sense.
For missing proof, return to the author. For a changed outcome, return to the owner.

## Draft, Ready, And Merge Expectations

### Draft PR

Use [the PR builder](../../.agents/skills/pr-builder/SKILL.md) to show what changed, what
the checks prove and where a human should look. Check for omitted provenance, unexplained
specification changes, unrelated edits and missing evidence.

### Ready For Review

Check the [readiness conditions](../standards/pr-process.md#review-before-stacking).
The [review loop](../../.agents/skills/pr-review-fix-loop/SKILL.md#ready) walks through verification.

### Before Merge

Use [human review](../standards/pr-process.md#evidence-and-human-review) to check the right
people have signed off and any operational risk has a plan.

## Review Tiers

The [review tier table](../standards/pr-process.md#evidence-and-human-review) defines
the requirements. Use these examples to choose a starting point.

### Automated Tier

A formatting edit, policy-covered patch bump or deterministic refresh may need only a
light human check of the source and the regenerated output.

### Standard Tier

For normal service behavior, read the paths that determine the outcome. A module owner can
help with recent churn, unclear ownership or a subtle local convention.

### Critical Tier

Consider a specialist for production failure, data loss, security exposure, external contract
breakage or widespread downstream rework. A small diff can deserve this level of review.

### Large Exception

When a change genuinely cannot be divided, walk the review map by concept. Ask which files
carry behavior and how the author proved the remaining edits were mechanical.
Work already completed is insufficient justification for a large PR.

## Risk Signals

Assign risk from a combination of:

- **Path category**: auth, migrations, public APIs, infrastructure, shared packages, or
  other sensitive areas.
- **Change type**: behavior, contract, data shape, permissions, deployment wiring,
  retries, error handling, rollback paths, or feature flags.
- **Blast radius**: affected services, browser clients, jobs, external consumers, or user
  workflows.
- **Complexity**: state transitions, async races, cross-service side effects, or logic
  that is hard to test.
- **Churn and fragility**: recent changes, known bug history, flaky tests, brittle mocks,
  or unclear ownership.
- **Observability and rollback**: whether failures are easy to detect, isolate, and roll
  back.
- **Evidence quality**: whether tests and runtime evidence match the introduced risk.

Cyclomatic complexity is useful as a review-depth signal. A small PR that changes a
high-complexity decision function can deserve more scrutiny than a larger mechanical PR.
The same applies to changes with many branches, permissions, retries, asynchronous
states, or cross-service side effects.

Automation can add advisory labels such as `risk/critical-path`,
`risk/high-complexity`, `risk/high-churn`, `risk/public-contract`, `risk/migration`,
`shape/large-exception`, `shape/stack`, `evidence/missing`, or
`generated/mechanical`. Agents, linters, static analysis, ownership rules, or CI checks
can apply these labels to route review and tell human reviewers what deserves attention:
where the risk is, what evidence is missing, which files may be mechanical, and whether
the PR needs a particular review shape. These labels inform human judgment; they are not
merge authority.

Default critical-path categories:

- authentication and authorization
- sensitive data and privacy
- external contracts such as APIs, schemas, SDKs, and webhooks
- persistence, migrations, data backfills, and transaction behavior
- infrastructure, deployment, runtime configuration, and feature flags
- shared libraries and platform packages
- money, compliance, audit, or customer commitments
- browser-client critical paths such as auth, checkout, destructive actions, offline
  behavior, telemetry, privacy, and accessibility-critical flows
- service critical paths such as queues, retries, idempotency, rate limits, timeouts,
  circuit breakers, and failure handling

Each repo should map these categories to concrete standards, CODEOWNERS, and labels.

That mapping is only the starting point. A reviewer or responsible owner should be able
to raise or lower the tier when the actual change has lower or higher risk than the default,
and the override should be visible so the team can tune the heuristics.

## Testing And Regression Policy

For a repair, check the [existing test protections](../standards/testing.md#protect-existing-tests-during-a-repair)
and [PR warning](../standards/pr-process.md#test-change-alert). See [issue evidence](../standards/agent-execution.md#evidence-for-bugs-and-simple-tasks)
for the command, edge cases and how to assess a task without practical automation.

Test strategy should prefer meaningful coverage over test volume:

- choose the lowest layer that proves the behavior
- add higher-level tests when the bug crosses boundaries
- cover realistic field edge cases
- avoid irrelevant permutations that do not represent a requirement, defect, boundary, or
  realistic failure mode
- assert observable behavior or stable contracts rather than private mechanics
- avoid mock-only tests that merely confirm collaborators were called
- reuse existing fixtures and stronger nearby tests when they already prove the behavior

For API defects, prefer automated API-level regression tests over manual request
screenshots. Manual API tools can provide evidence, but future regression prevention
requires an automated check when practical.

## Provenance And Trust Notes

Follow [contribution credit](../standards/pr-process.md#codex-contribution-credit).
Also disclose anything that changes review depth, evidence expectations or trust boundaries.

- implementation source: approved specification, detailed bug report, defined tracker
  task, or ad hoc prompt
- whether the author reviewed the final diff and accepts responsibility
- copied external snippets or generated code from outside the repo
- agent-generated tests and whether their assertions were reviewed
- autonomous run versus guided session versus manual follow-up edit
- uncertain assumptions, generated migrations, generated schemas, generated clients, or
  model-inferred behavior

Review should be based on risk, evidence, and ownership, not on whether a human or agent
typed the first draft.

A prompt can explain where work started. Check the recorded outcome against the
[contract](../standards/agent-execution.md#authorization-and-delivery).

## Human Reviewer Expectations

Human reviewers should focus on:

- Is this the right change for the problem?
- Does it preserve system contracts?
- Does it follow repo standards?
- Does it fit local architecture and ownership boundaries?
- Does this PR need a subject-matter expert or designated engineer because it touches a
  specialized module, ownerless area, critical workflow, or recently fragile code?
- Do the tests prove the right behavior, or do they merely pass?
- Are edge cases realistic and tied to requirements, defects, or risk?
- Are failure modes and rollback clear?
- Are there security, data, privacy, or operational risks?
- Is the PR reviewable as submitted?
- Does the agent review report separate facts from risk inference?
- Does the risk tier recommendation make sense?

Humans should not spend review time on:

- formatting
- import ordering
- trivial lint issues
- generated output consistency when deterministic checks can verify it
- template omissions that automation can catch
- reconstructing an agent session from an unclear diff

## Metrics

Track only measures that help tune the process:

- **Workflow type**: guided agent session, autonomous agent run, manual follow-up edit,
  or mixed.
- **Review wait time**: how long PRs sit after review is requested.
- **Review completion time**: how long PRs take from review request to merge or close.
- **Review rounds**: how often PRs need another human pass before approval.
- **Draft cleanup value**: how many meaningful `pr-review` findings are fixed before
  human review starts.
- **Large PR handling**: how often broad PRs follow the approved review shape, are
  approved as large exceptions, or require specification update and re-approval.
- **Evidence readiness**: how often PRs reach review with clear tests, screenshots,
  commands, or documented evidence gaps.
- **Bug-fix protection**: how often bug fixes include a regression test or documented
  exception.
- **Escalations**: how often the proposed review tier changes after agent or human
  review.
- **Risk-tier overrides**: how often humans raise or lower the agent-recommended tier,
  and why.
- **Post-merge problems**: defects, incidents, or reverts connected to reviewed PRs.
- **Agent review quality**: recurring false positives, missed risks, or standards gaps
  found in `pr-review` output.

Do not start with hard service-level targets. First collect enough examples to see where
review actually slows down, where agents help, and where the standards need improvement.

The goal is not reporting for its own sake. The goal is fewer overloaded reviews, fewer
risky rubber-stamps, and better signal for where human attention is needed.

## Rollout Plan

1. **Baseline specification and PR shape**: update spec and PR templates, add advisory
   labels, define initial critical paths, and start measuring review flow.
2. **Standards and agent review**: create or improve `<DOCS_ROOT>/standards/index.yaml`,
   add author-side `pr-review`, and track false positives and missed risks.
3. **Decomposition gate**: require approved review shape and decomposition rationale,
   then pilot specification update and re-approval when PRs drift from the approved review shape.
4. **Risk-tiered routing**: route automated, standard, critical, and large-exception PRs
   differently and define minimum human review expectations for each.
5. **Stack pilot**: use GH-stack and isolated worktree lanes when the approved
   specification calls for a stack.
6. **Continuous calibration**: sample outcomes, tune standards and critical-path
   definitions, and set first-response targets only after observing pilot data.

## Open Decisions

- Which repo-specific paths map to critical-path categories?
- Which complexity and churn signals are practical to collect automatically?
- Which provenance and trust notes should be required?
- What helps a human verify low-risk changes quickly after checks and independent review?

- Which advisory labels should be automated first: risk, evidence, generated artifacts,
  review shape, size, churn, or complexity?
- After piloting the process, what first-response targets are realistic for standard and
  critical PRs?

## Reference Patterns

These references are included because they directly support the enterprise review model:
contract-first implementation, automated pre-review, human approval, clear reviewer
context, and stacked PR operations.

- Warp agent and contribution workflows: specification, automated review, human approval,
  issue/category routing, and interactive review of agent-generated diffs.
- GitHub, Google, and Microsoft review guidance: small focused changes, clear reviewer
  context, test evidence, and fast but careful review loops.
- OpenHands and Trunk: automated pre-review, PR annotations, and objective code-quality
  checks before humans review.
- GH-stack: dependent PR workflows for reviewable implementation slices.

Sources:

- Warp interactive code review docs: https://docs.warp.dev/agent-platform/local-agents/interactive-code-review
- Warp GitHub Actions agent docs: https://docs.warp.dev/agent-platform/cloud-agents/integrations/github-actions
- Warp contributing guide: https://github.com/warpdotdev/warp/blob/master/CONTRIBUTING.md
- OpenHands PR review docs: https://docs.openhands.dev/sdk/guides/github-workflows/pr-review
- GitHub guide to reviewing AI-generated code: https://docs.github.com/en/copilot/tutorials/review-ai-generated-code
- Google small CL guidance: https://google.github.io/eng-practices/review/developer/small-cls.html
- Google review speed guidance: https://google.github.io/eng-practices/review/reviewer/speed.html
- GitHub guidance on helping reviewers: https://github.com/github/docs/blob/main/content/pull-requests/collaborating-with-pull-requests/getting-started/helping-others-review-your-changes.md
- Microsoft pull request guidance: https://github.com/microsoft/code-with-engineering-playbook/blob/main/docs/code-reviews/pull-requests.md
- GitHub `gh stack`: https://github.com/github/gh-stack
- GitHub `gh stack` overview: https://github.github.com/gh-stack/introduction/overview/
- Trunk GitHub Action: https://github.com/trunk-io/trunk-action
