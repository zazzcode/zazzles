# Plan the work

Use `templates/plan.md` for `.zazzles/runs/<run-id>/plan.md` and `guides/checkpoints.md` for C1,
C2, presets and unanswered questions. Preserve every supported record/member pair in the plan
and retain the unsupported project evidence in Coverage and the input copy. The plan file is the
full ledger. Start with [C1 scope](#c1-scope), then [write the plan set](#write-the-plan-set)
and [check C2 readiness](#c2-readiness-checklist) before dispatch. Use [test dispositions](#plan-test-dispositions)
while defining phase acceptance.

## C1 scope

Confirm the objective and its measurable success condition from `guides/checkpoints.md`, and
record them with any delegation grant and advance publication answers (`guides/run-authority.md`
when the request delegates authority or runs unattended). Give every count with its
unit and never compare counts of different units.

Present the audited npm and pnpm projects, counts by effective severity, scope and provisional
tier, coverage limits, runtime, service and image coverage, parent groups (how many uninvestigated),
uncertain and stale inputs, target questions, replacements and readiness; other ecosystems apart,
with audit status and library counts. Scope choices and presets apply only to supported audited
projects. Recommend all findings in those projects, offering `production` or a severity floor, with
the impact on out-of-scope units and a deferral reason for each. Leave unresolved units pending a
decision. Apply freshness answers per `process/01-intake.md` and preserve prior decisions if intake
repeats. A planning-only run may reach C2 with C1 questions open when none changes the
objective or scope. Carry each in the C2 decision list as a C1 carry-over with the default the plan
assumed. A question that changes objective or scope stops the plan at C1.

## Plan in two speeds

Present the first plan once the items needing no investigation are known, listing unfinished groups
as `open` with their investigators named, and save it as the first plan. Add each group as its
report arrives, with a **Revisions** row, and show the additions at the next checkpoint. Do not
hold ready work for an unfinished investigation. When investigations finish inside the planning
session there is one first plan.

## Plan to zero before forming items

Ask first what minimal set of changes reaches zero findings, not what each package needs.

1. **Reachability.** For every direct dependency record whether it is used, by what, and at
   runtime, in development or only by hand.
2. **Route per controller.** Decide, in this order of preference: remove, replace with the
   platform or a built-in, re-baseline the manifest, upgrade, override, or a reachability-justified
   exception with evidence, owner and expiry. Decide before any specification, so an upgrade is
   never built and then superseded by a removal. Ask removal questions at C1 or C2.
3. **Chained preview to zero.** Run the whole route set as one lockfile-only preview. If it does
   not reach zero, find the residual controller now.
4. **Cumulative previews.** Each item's expected delta comes from the chained preview at its start,
   the integration head after its predecessors in apply order. Record "clears on its start: yes or
   no".
5. **Gates and consumers.** Read `engines` for every target version and stack runtime-gated items
   on the runtime migration. List the wrappers and plugins that drive each upgraded library, with
   their peer ranges and call patterns. Review an override against every cumulative start and the
   final head. List every parent of a co-pinned copy before choosing a scoped override.
6. **Several prerequisites.** An item that needs other items is sequenced after them.

## Write the plan set

Load each template only when you write its document. For a track document load the `zazzles-spec-builder` skill's `SKILL.md`
(Track documents section) and the `zazzles-spec-builder` skill's `templates/track.md`.

| Document | Template | Content |
| --- | --- | --- |
| `.zazzles/runs/<run-id>/plan/00-overview.md` | `templates/plan-overview.md` | Goal, status, read-when contents, authority, evidence pins and phase directory |
| `.zazzles/runs/<run-id>/plan/phases/<number>-<phase>.md` | `templates/plan-phase.md` | One brief per phase with work remaining in this plan, with prerequisites, owner, ordered work, authority, test dispositions, acceptance evidence and exit handoff |
| `.zazzles/runs/<run-id>/plan/tracks/<track-id>.md` | The `zazzles-spec-builder` skill's `templates/track.md` | One ordered slice: deliverable, start, items, lock rule, gates, agent, handoff prompt |
| `.zazzles/runs/<run-id>/plan/integration.md` | Overview's integration section | Integration branch, apply order, held items and the combined checks |
| Item specifications | The `zazzles-spec-builder` skill's `templates/remediation-spec.md` | One per work item, written at `process/04-specify.md` |

One owner per fact: the phase brief owns each item's check matrix and acceptance rows; the
ledger's **Depends on** column owns prerequisites (items, investigations and question IDs); a track
owns order and starts; integration owns the branch and apply order. Other documents link, never restate.
Apply `guides/parallel-work.md` for lanes and read-only concurrency. A track is an ordered slice of
the one sequence (kind `test` or `sequence`). Form tracks by risk class and dependency chain, not
one per package; a typical set is: CI repair and fast checks; one
batched in-range refresh; direct majors with no application change; the runtime migration
together with the test-harness migration it forces; replacements behind adapters; removals; and
overrides last. Baseline and investigations are gates owned by the overview and phase brief, not tracks. A track
with one item is valid. Aim for a handful of tracks and pull requests. Reviewers who want smaller PRs can
have them cut from the finished diff. Give each agent the overview, its assigned phase and track
briefs, and its greenlit specification. Handoff prompts are written at dispatch; planning produces none. These link the relevant context, evidence and playbooks.
Keep the overview, context file and `.zazzles/runs/<run-id>/run-state.md` as the Lead's working
index; at planning the run state holds the checkpoint reached, files written, pending questions
and next action, and planning times go in the **Overall objective** row of `templates/phase-timing.md`.

Review the overview, each in-scope phase and track at C2. The ledger maps every record and affected
path to a phase, track, item and owner or a named unresolved action. Each phase has its own evidence
and gate. Mark excluded phases. A phase already complete from supplied evidence gets one overview row with
its evidence link and exit state, and no brief.
Use a change-log entry on the owning plan document when a decision changes.

## Plan test dispositions

At C2 inspect the verification commands and affected assertions. Use the owning phase's
test table from `templates/plan-phase.md`, which owns the disposition rules. Link each row to its
item and criterion. For a teaching-scenario retirement follow the Planning card of
`playbooks/teaching-scenario-retirement.md`, in dependency and code phases alike.

## Form work items

Read only the Planning card of each playbook below. To bound an excerpt, use
`awk '/^## Planning card$/{card=1} card{print} card && /stops reading here/{exit}' "$playbook"`
with `playbook` set to that file.

Give each remediation unit a stable `U` ID and each work item a stable `W` ID. Use separate
replacement IDs. List the package, installed and target versions, size, provisional tier, every
member and version, worst severity, scope, usage, readiness and work item IDs. Keep stale warnings
with each affected row. Include the one-line tier reason, fix mechanism, release sources and the
readiness rationale beside the units table. Record deferred members and the committer's reasons.

- **Tier 1** defaults to a batch of up to 10 eligible units in one project and ecosystem when they
  share a compatible baseline and verification path, the combined preview has reviewable lockfile
  changes, and each unit can be isolated if it fails. Split off work with a distinct blocker or
  verification scope, conflicting resolutions, or collateral that obscures which change cleared a
  path. Split when waiting would delay a ready urgent fix. `per-library` splits the units.
  `per-severity` groups compatible units of the same severity within the batch limits. Keep
  uncovered sites visible. Add a prerequisite `test` item if the committer asks for tests.
- **Baseline.** Plan `W00`, kind `baseline`, ahead of every other item, from
  `playbooks/regression-baseline.md`. Every other item depends on it.
- **Parent groups.** Route each group by the route table in the Planning card of
  `playbooks/parent-upgrade.md`. Every group has an accountable item or a named next action. None
  is left as a note.
- **Tier 2** defaults to a standalone `upgrade` item per unit. Route evidenced compatible
  majors through `playbooks/compatible-major-upgrade.md`. If the committer chooses
  `per-severity`, compatible Tier 2 units of the same severity, project and ecosystem may share an
  item. **Tier 3** upgrades, replacement refactors and any item for an end-of-life line always stand
  alone, each with its own pull request. Publisher-paired or otherwise inseparable packages may form
  one bounded item listing each unit. Keep each upgrade group
  within one tier. Place a `test` item with its own planned PR ahead of each Tier 2 or Tier 3 item
  containing a `partial` or `none` unit. Share a test item only for units in the same project with
  shared call sites.
- **Readiness and test items.** A check in the run's frozen baseline harness counts toward
  readiness when it reaches the affected call site or boundary and asserts observable behavior,
  even though the harness is not a tracked test. Plan a `test` item only where no existing test
  and no baseline check does that. Use a separate `test` item when the missing proof is of ordinary behavior needed before the
  change; use in-item replacement when the only affected test is the payload test that same item
  disables. Follow `playbooks/test-work-item.md` (card) for test selection,
  proof and any PR prerequisite. A `test` item adds new test files through its own
  specification and review. That is ordinary planned work. It is different from changing an
  existing test or assertion, which always needs the committer's own answer.
- For `no test setup`, offer the manual checklist by default with verification limited to build
  and audit, or a prerequisite test item for a minimal setup using the ecosystem's standard
  runner. Record the chosen option and build/test boundaries. Include the configured test bound
  in test item notes.
- For each dependency with no suitable upgrade, plan the items listed in the Planning card of
  `playbooks/no-upgrade-replacement.md`.

Use the work item kinds `baseline`, `test`, `upgrade`, `replacement` or `refactor` and record
dependencies by item ID. For each planned pull request choose a base and record the reason (see [Choose each base](#choose-each-pull-requests-base)). Record the tentative spec, branch and PR as unset
unless the committer or target rules supply them. Use `planned` for work ready to schedule,
`blocked` for unsettled prerequisites, and `deferred` when the committer holds the work at C1,
C2 or C4. Record the reason, the evidence and the condition for picking it back up.
The plan's lifecycle states also include `specifying`, `spec-review`, `greenlit`, `implementing`,
`verified`, `pr-open`, `in-review` and `review-closed`.

## Choose each pull request's base

The default is one local integration branch from the starting commit; its name is a numbered C2
question with a default such as `zazzles/<run-id>-integration`. Items run one at a time in apply
order. Each branches from the integration head, is implemented, verified and independently
reviewed, and then the Lead fast-forwards the integration branch to its reviewed head. That
fast-forward is local, part of run authority for an approved plan, and neither a merge to a
protected branch nor publication. An item's start is the starting commit or "integration head after
`<previous item>`", and its acceptance numbers are computed for that start. A held or failed item is
skipped; the plan states the chain's expected results without it, previewed or marked not
previewed with who will. The final head is the combined candidate. Publication form is a C5
decision (`guides/pr-topology.md`). Items that share no file at all may be independent PRs from the
starting base, and a committer may choose independent branches plus a combined candidate at C2 for
a run with separate checkouts.

## Recommend an order

Score each proposed upgrade or replacement by the highest effective audit severity it clears,
including transitive members. Prefer the advisory ordering band and fall back to its reported severity.
An item that groups several units takes their highest severity. A test or design prerequisite inherits
priority from the highest-priority item it unblocks. Record that link beside the work item.

Schedule `W00` first, then ready patch and minor refreshes (including eligible parent-led
changes), then compatible majors; prerequisite migrations and substantial replacements go in later
waves. Keep each no-upgrade path visible with its controller, behavior to preserve and next
decision, and size removal from observed usage.
Within each wave, order ready items by critical, high, moderate, then low, using the lowest
Audit `rank` at that severity to break ties. With no `rank`, break ties by production before
development, then the smaller change, then package name, and state which rule decided. Keep informational and unknown-severity items after
those four bands within their wave. Put prerequisites before their dependents. Show urgent work
whose severity warrants a different order, what blocks it, and which independent items can proceed.
Investigate urgent paths early even when their implementation belongs in a later wave.

## C2 readiness checklist

- [ ] The overview's sections are filled, with report paths, schemas, scopes, target SHA, lockfile
  digests and companion hash or gap.
- [ ] Every affected record and path has an owner and route. Each phase links prerequisites,
  checkpoints and exit handoff. Check the canonical apply order in `plan/integration.md` and
  each start in its track against the ledger prerequisites. Other plan documents link those
  owners. Each track selects its lock rule per item.
- [ ] Each phase criterion names an exact command, working directory, expected result and
  evidence path. Check each required future input against [evidence before a gate](#evidence-before-a-gate).
- [ ] The phase meets the [test disposition review](../templates/plan-phase.md#test-disposition-review-at-c2),
  and each affected item preserves unrelated assertions and names its approved changes.
- [ ] No unrendered placeholder or "unset" remains: before freezing, run in the run directory
  `grep -rnE '[{][{]|unset|<[a-z][a-z -]*>' .`. A hit in a plan document fails.
- [ ] Every item has an "ordinary checks unchanged" acceptance row, every question an item's
  outline cites is in its Depends on cell, and every TD and AC ID is covered by the approval
  question that references its range.
- [ ] An independent reviewer checks scope, publication authority and known blockers before the
  committer's C2 answer. If a separate investigator disagrees with a planner-written report, the
  group returns to `open`, the item is held and the ledger gets a Revisions row.

## C2 review

Before presenting, save the plan exactly as first drafted to
`.zazzles/runs/<run-id>/plan-first.md` and copy the plan set to
`.zazzles/runs/<run-id>/plan-first/`. Write the SHA-256 of each file to
`.zazzles/runs/<run-id>/plan-first.sha256` and link that file from the **Run** table; the ledger never embeds the digest of its own frozen
copy. Never edit those copies. The frozen first plan and the live ledger diverge only through
**Revisions** rows; plan set documents record later changes in change-log entries.

Show units, tier reasons and merges, parent groups with their state and candidate ledgers, work
items and order, the **Baseline** section, and the discovered build and test commands with
working directories and sources. State what the plan is expected to leave unresolved against the objective. For each planned PR show
its units, the highest severity it would clear, and why it is a batch or standalone, with
prerequisites and blockers alongside.

The integration branch name and the publication form are decisions with stated defaults, never leftovers.
Apply [evidence before a gate](#evidence-before-a-gate) when rendering the C2 questions.

Group only decisions left by the repository and presets. Show the recommended waves and batch
boundaries with the reason for every split, explain the effect on higher-severity work and offer a
different order when the evidence warrants it. Present the Tier 1 choices (tests, review, specifications together, minimal
test setup or manual checks, stacking on or waiting for test PRs). Apply the choices, reconcile the record/member count, and record C2 approval
or pending decisions under `guides/checkpoints.md`. A planning-only request stops after C2 and
returns the plan location and review outcome. For authorized remediation, continue with the
baseline and `process/04-specify.md`.

## Evidence before a gate

Every required future input has a feasible producing step before the gate that consumes it.
Name the producer and consuming gate, exact command or evidence source, checkout and pinned or
derived base when applicable, resource lane, expected result, failure route and evidence path.
Anchor output paths at `.zazzles/runs/<run-id>/` or the run's ignored audit evidence directory.
When an item requires a disposable preview, place that checkout outside the audited target.
Apply this to support status, peers or engines, artifact evidence, supplemental audits and
other required validation. If the step cannot run before the consuming gate, move the decision
to a named later checkpoint and record the hold or default route.

At C2 approve the evidence-producing step when it still needs approval. Ask for the substantive
decision at the later checkpoint with the evidence in hand. A lockfile after-audit can validate
the lockfile scope. Declare artifact coverage separately. For an uninspected artifact, record
coverage as unknown without inferring a count, shipped version or owner. Keep that gap visible
without holding independent work whose gates do not require it.
