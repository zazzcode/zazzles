# Plan the work

Use `templates/plan.md` for `.zazzles/runs/<run-id>/plan.md` and `guides/checkpoints.md` for C1,
C2, presets and unanswered questions. Preserve every supported record/member pair in the plan
and retain the unsupported project evidence in Coverage and the input copy.

## C1 scope

Present the audited npm and pnpm projects, counts by effective severity, scope and provisional
tier, coverage limits, uncertain and stale inputs, target questions, replacements, and readiness.
Show other ecosystems separately with their audit status and supplied library counts. Scope
choices and presets apply only to supported audited projects. Recommend addressing all findings
in those projects, and offer `production` or a severity floor when useful. Provide the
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

- **Tier 1** defaults to batches of up to 10 eligible units from one project and ecosystem. Split
  a batch when waiting for it would delay a higher-severity fix. `per-library` splits the units.
  `per-severity` groups eligible units of the same severity within the batch limits. Keep uncovered
  sites visible. Add a prerequisite `test` item if the committer asks for tests on the batch.
- **Tier 2** defaults to a standalone `upgrade` item per unit. If the committer chooses
  `per-severity`, compatible Tier 2 units of the same severity, project and ecosystem may share an
  item. **Tier 3** upgrades and replacement refactors always stand alone. Keep each upgrade group
  within one tier. Place a `test` item with its own planned PR ahead of each Tier 2 or Tier 3 item
  containing a `partial` or `none` unit. Share a test item only for units in the same project with
  shared call sites.
- For `no test setup`, offer the manual checklist by default with verification limited to build
  and audit, or a prerequisite test item for a minimal setup using the ecosystem's standard
  runner. Record the chosen option and build/test boundaries. Include the configured test bound
  in test item notes.
- For each replacement, plan a `replacement` item for the design specification, then a `test`
  item for existing behavior, then a `refactor` item depending on both. Record that the replacement
  item has no PR of its own. Record the behavior each item is meant to preserve.

Use the work item kinds `test`, `upgrade`, `replacement` or `refactor` and record dependencies
by item ID. Record the tentative spec, branch and PR as unset unless the committer or target
rules supply them. Use `planned` for work ready to schedule, `deferred` for authorized deferrals
and `blocked` for unsettled prerequisites.
The plan's lifecycle states also include `specifying`, `spec-review`, `greenlit`, `implementing`,
`verified`, `pr-open`, `in-review` and `review-closed`.

## Recommend an order

Score each proposed upgrade or replacement by the highest effective audit severity it clears,
including transitive members. Prefer the advisory ordering band and fall back to its reported severity.
An item that groups several units takes their highest severity. A test or design prerequisite inherits
priority from the highest-priority item it unblocks. Record that link beside the work item.

Choose among ready items in order of critical, high, moderate, then low. Use the lowest Audit `rank`
for records at the item's highest severity to break ties. Keep informational and unknown-severity
items after those four bands. Put prerequisites before dependent items. Show blocked urgent work,
what would unblock it, and which independent items can proceed in the meantime.

## C2 review

Show units, tier reasons and merges, work items and prerequisite order, and the discovered build
and test commands with their working directories and sources. For each planned PR show the units it
would carry, the highest severity it would clear, and why it would be a batch or standalone. Show
prerequisites and blockers alongside the affected items.

Group only decisions left by the repository and presets. Recommend severity-first sequencing and
the tier-based grouping above. Offer ready Tier 1 upgrades first as a quick-wins option and
explain when it would push a higher-severity change later. Offer eligible changes of grouping and
order while respecting prerequisites. Preserve relevant choices about Tier 1 tests and review,
presenting Tier 1 specifications together, minimal test setup or manual checks, and stacking on or
waiting for test PRs. Apply the choices, reconcile the record/member count and ask for explicit approval of the resulting
plan. Record the reply or open question and stop after C2. Return the plan location and the
approved or pending outcome.
