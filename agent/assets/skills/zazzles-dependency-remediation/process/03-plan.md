# Plan the work

Use `templates/plan.md` for `.zazzles/runs/<run-id>/plan.md` and `guides/checkpoints.md` for C1,
C2, presets and unanswered questions. Preserve all original record/member pairs throughout.

## C1 scope

Present the audited projects, counts by effective severity, scope and provisional tier, coverage
limits, uncertain and stale inputs, target questions, replacements, and readiness. Recommend
addressing all audited findings. Offer `production` or a severity floor when useful. Provide the
impact on out-of-scope units and ask for deferral reasons. Use the selected scope as the reason
for units excluded by an explicit or configured scope choice. Leave unresolved units in the plan
pending a decision. Apply freshness answers per `process/01-intake.md` and preserve prior decisions
if intake repeats.

## Form work items

Give each remediation unit a stable `U` ID and each work item a stable `W` ID. Use separate
replacement IDs. List the package, installed and target versions, size, provisional tier, every
member and version, worst severity, scope, usage, readiness and work item IDs. Keep stale warnings
with each affected row. Include the one-line tier reason, fix mechanism, release sources and the
readiness rationale beside the units table. Record deferred members and the committer's reasons.

- **Tier 1** batches contain at most 10 units of one project and ecosystem. Use `batch` by default,
  `per-library` if selected, and severity grouping within those limits if selected. Keep uncovered
  sites visible. Add a prerequisite `test` item if the committer asks for tests on the batch.
- **Tier 2** uses one `upgrade` item per unit by default. `per-severity` can group units of the
  same project and ecosystem after the committer chooses it. **Tier 3** always has one upgrade item
  per unit. Place a `test` item before each Tier 2 or Tier 3 item containing a `partial` or `none`
  unit. Share a test item only for units in the same project with shared call sites.
- For `no test setup`, offer the manual checklist by default with verification limited to build
  and audit, or a prerequisite test item for a minimal setup using the ecosystem's standard
  runner. Record the chosen option and build/test boundaries. Include the configured test bound
  in test item notes.
- For each replacement, plan a `replacement` item for the design specification, then a `test`
  item for existing behavior, then a `refactor` item depending on both. Record that the replacement
  item has no PR of its own. Record the behavior each item is meant to preserve.

Use the work item kinds `test`, `upgrade`, `replacement` or `refactor` and record dependencies
by item ID. Place prerequisites ahead of their dependent items. Recommend ordering available
items by the audit's severity and rank, with higher severity first. Record the tentative spec,
branch and PR as unset unless the committer or target rules supply them. Use `planned` for work
ready to schedule, `deferred` for authorized deferrals and `blocked` for unsettled prerequisites.
The plan's lifecycle states also include `specifying`, `spec-review`, `greenlit`, `implementing`,
`verified`, `pr-open`, `in-review` and `review-closed`.

## C2 review

Show units, tier reasons and merges, work items and prerequisite order, and the discovered build
and test commands with their working directories and sources. Group only decisions left by the
repository and presets. Offer recommended grouping, order, moves between groups, tests on Tier 1
batches, setup or manual checks, whether Tier 1 gets a separate spec review, whether Tier 1 batch
specifications can be shown together later, and stacking on or waiting for test PRs where relevant.
These are plan choices only. Apply any selected changes, reconcile the count of record/member
pairs and ask for explicit approval of the resulting plan. Record the reply or open question and
stop after C2. Return the plan location and the approved or pending outcome.
