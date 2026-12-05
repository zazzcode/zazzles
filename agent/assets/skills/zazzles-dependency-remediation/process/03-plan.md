# Plan the work

Use `templates/plan.md` for `.zazzles/runs/<run-id>/plan.md` and `guides/checkpoints.md` for C1,
C2, presets and unanswered questions. Preserve all original record/member pairs throughout.

## C1 scope

Confirm the objective and its measurable success condition from `guides/checkpoints.md`, and
record them with any delegation grant and advance publication answers. Give every count with its
unit and never compare counts of different units.

Present the audited projects, counts by effective severity, scope and provisional tier, coverage
limits, runtime, service and image coverage, the parent groups and how many are uninvestigated, uncertain and stale inputs, target questions, replacements, and readiness. Recommend
addressing all audited findings. Offer `production` or a severity floor when useful. Provide the
impact on out-of-scope units and ask for deferral reasons. Use the selected scope as the reason
for units excluded by an explicit or configured scope choice. Leave unresolved units in the plan
pending a decision. Apply freshness answers per `process/01-intake.md` and preserve prior decisions
if intake repeats.

## Plan in two speeds

Present the first plan as soon as the items that need no investigation are known, with the
investigated groups listed as `open` and their investigators named. Save that version as the
first plan. Add each group to the plan as its report arrives, with a row in **Revisions**, and
show the additions at the next checkpoint. Do not hold ready work for an unfinished investigation.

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
- **Baseline.** Plan `W00`, kind `baseline`, ahead of every other item, from
  `playbooks/regression-baseline.md`. Every other item depends on it.
- **Parent groups.** Give each `candidate` group an `upgrade` item that follows
  `playbooks/parent-upgrade.md`. It stands alone unless its preview shows no lockfile change
  beyond its own paths. Give each `needs-migration` group a standalone migration item, `blocked`
  on its named prerequisites, and each `none-available` group a replacement or removal item.
  Every group has an accountable item or a named next action. None is left as a note.
- **Tier 2** defaults to a standalone `upgrade` item per unit. If the committer chooses
  `per-severity`, compatible Tier 2 units of the same severity, project and ecosystem may share an
  item. **Tier 3** upgrades and replacement refactors always stand alone. Keep each upgrade group
  within one tier. Place a `test` item with its own planned PR ahead of each Tier 2 or Tier 3 item
  containing a `partial` or `none` unit. Share a test item only for units in the same project with
  shared call sites.
- **Readiness and test items.** A check in the run's frozen baseline harness counts toward
  readiness when it reaches the affected call site or boundary and asserts observable behavior,
  even though the harness is not a tracked test. Plan a `test` item only where no existing test
  and no baseline check does that. A `test` item adds new test files through its own
  specification and review. That is ordinary planned work. It is different from changing an
  existing test or assertion, which always needs the committer's own answer.
- For `no test setup`, offer the manual checklist by default with verification limited to build
  and audit, or a prerequisite test item for a minimal setup using the ecosystem's standard
  runner. Record the chosen option and build/test boundaries. Include the configured test bound
  in test item notes.
- For each replacement, plan a `replacement` item for the design specification, then a `test`
  item for existing behavior, then a `refactor` item depending on both. Record that the replacement
  item has no PR of its own. Record the behavior each item is meant to preserve.

Use the work item kinds `baseline`, `test`, `upgrade`, `replacement` or `refactor` and record
dependencies by item ID. For each planned pull request choose an independent or stacked base with
`guides/pr-topology.md` and record the reason. Record the tentative spec, branch and PR as unset unless the committer or target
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

Before presenting, save the plan exactly as first drafted to
`.zazzles/runs/<run-id>/plan-first.md` and record its SHA-256 in the **Run** table. Never edit
that file. Later changes go to `.zazzles/runs/<run-id>/plan.md` with a row in **Revisions**.

Show units, tier reasons and merges, parent groups with their investigation state and candidate
ledgers, work items and prerequisite order, the **Baseline** section, and the discovered build
and test commands with their working directories and sources. State what the plan is expected to
leave unresolved against the objective. For each planned PR show the units it
would carry, the highest severity it would clear, and why it would be a batch or standalone. Show
prerequisites and blockers alongside the affected items.

Group only decisions left by the repository and presets. Recommend severity-first sequencing and
the tier-based grouping above. Offer ready Tier 1 upgrades first as a quick-wins option and
explain when it would push a higher-severity change later. Offer eligible changes of grouping and
order while respecting prerequisites. Preserve relevant choices about Tier 1 tests and review,
presenting Tier 1 specifications together, minimal test setup or manual checks, and stacking on or
waiting for test PRs. Apply the choices, reconcile the record/member count and ask for explicit approval of the resulting
plan. Record the reply or open question. A planning-only request stops after C2 and returns the
plan location and the approved or pending outcome. When the committer asked to carry out the plan,
continue with the baseline item and then `process/04-specify.md`.
