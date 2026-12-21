# Audit 11 — Reconcile residual routes after consolidation

**Drafted:** 2026-12-07; revised 2026-12-08 after a lead read against the code as built and an
independent review. **Branch:** `audit-11-residual-routes`, on `audit-11-13-specs`.
**Size:** medium. **Evaluator change:** yes, the next free evaluator number.

## 0. Capability

Calculate the consolidated plan's covered and remaining sets, and the next steps of what
remains, against the one graph that all selected actions produce together. Each actionable
residual describes the controller, selectors and current release at the point after those actions
have been applied.

## 1. Required reading

- [Audit 10 decisions and evaluator 5 results](10-real-target-recommendations.md#decisions), in
  particular "Steps per recommendation", which this specification supersedes for the plan.
- [Recommendation rules](../../../docs/audit/rules.md#how-targets-are-chosen-on-real-graphs),
  [testing standards](../../standards/testing.md) and [AGENTS.md](../../../AGENTS.md).
- [Audit 13 index](13-agent-ready-output/README.md), section 10 (the digest-side guard) and
  [13.03](13-agent-ready-output/03-per-dependency-digest.md) section 13 (how the guard was built).
- Code to trace, in `audit/internal/facts`: `consolidatePlan`, `pickCoverage`, `planActions`
  and `planRemaining` in `recommendation_consolidate.go`; its one call site in `candidates.go`;
  `planFor` (the member loop) in `recommendation_plan.go`; `proposedEdges` and `evaluateMember`
  in `recommendation_routes.go`; `useAfterGraph`, `stepSelecting` and `stepNode` in
  `recommendation_after.go`; `addNextSteps` and `copySteps` in `recommendation_next_steps.go`.
  In `audit/internal/digest`: `placeRemaining` and `contradicts` in `place.go`.

**Cause.** `addNextSteps` runs once per recommendation and judges that recommendation's
remaining copies on the graph of its own changes only (`useAfterGraph(r)`). `consolidatePlan`
is a function of the finished recommendations: `planRemaining` then keeps one of those
per-recommendation entries for each uncovered location. No step is ever judged on the graph the
whole plan produces, and `proposedEdges` starts from one controller.

**Evidence.** Saved NodeGoat start audit, re-evaluated offline at evaluator 5 (2026-12-08): the
plan selects 14 recommendations, among them `express` 4.22.0, `express-session` 1.18.2,
`mocha` 4.0.0 and `serve-static` 1.16.2. Seven next steps in `plan.remaining` name a package
and location that a plan action already moves:

| Remaining copy | Step | Step target | Plan target | Kind |
| --- | --- | --- | --- | --- |
| `cookie` 0.3.1 | `parent-upgrade` `express` | 4.21.1 | 4.22.0 | below |
| `cookie` 0.3.1 | `parent-upgrade` `express-session` | 1.18.1 | 1.18.2 | below |
| `ms` 0.7.1 | `parent-upgrade` `mocha` | 4.0.0 | 4.0.0 | equal |
| `qs` 6.5.2 | `parent-upgrade` `express` | 4.22.0 | 4.22.0 | equal |
| `send` 0.16.2 | `parent-upgrade` `serve-static` | 1.16.2 | 1.16.2 | equal |
| `diff` 1.4.0 | `parent-upgrade` `mocha` | 10.6.0 | 4.0.0 | higher |
| `qs` 6.5.2 | `parent-upgrade` `express` | 4.22.3 | 4.22.0 | higher |

Each of the five "below" and "equal" steps starts from the old release (`current` is the locked
version). The digest reports `Dropped contradicting steps: 2` for this bundle. On the saved
vuln-nextjs audit the one such step is a genuine higher candidate (`next` 16.4.5 above the plan's
15.5.29). The reusable regression is a residual reached by several controllers whose selected
moves change the residual's base.

## 2. Invariants

- The individual recommendations are unchanged: `recommendations[]`, including each
  recommendation's own `remaining[].next_steps`, keeps its per-recommendation graph. Only
  `plan` changes.
- Which recommendations are picked, and the order of the plan actions that exist today, are
  unchanged.
- Consolidated output uses only captured evidence and a bounded, deterministic search.
- Every originally affected location appears exactly once, in `plan.covered` or in
  `plan.remaining`.
- Coverage needs evidence on the consolidated graph of clearance or removal. A projection is a
  forecast: a package-manager preview still establishes the actual lockfile result.
- A step in `plan.remaining` never names, for a package and location that a plan action moves, a
  target at or below that action's target, and its `current` is the release the plan leaves
  there.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/facts/recommendation_reconcile.go` | New | The consolidated graph and the reconciliation of covered, remaining and steps |
| `audit/internal/facts/recommendation_consolidate.go` | Modified | `consolidatePlan` hands the picked recommendations to the reconciliation |
| `audit/internal/facts/recommendation_routes.go`, `recommendation_plan.go`, `recommendation_after.go`, `recommendation_next_steps.go` | Modified | `proposedEdges` accepts several start locations; the member rule of `planFor` is callable for one copy; step search accepts a consolidated graph |
| `audit/internal/facts/candidates.go` | Modified | The call site passes the search |
| `audit/internal/facts/recommendation_types.go` | Modified | `ConsolidatedPlan.Reconciled`; `RecommendationCopy.Hold` |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/internal/digest/place.go` and its tests | Modified | Reads `plan.reconciled` and `hold`; the guard assertion of section 3.5 |
| `audit/schema/zazzles.audit.remediation.v1.schema.json` and the `docs/audit/schema/` copy | Modified | The two additive fields |
| `docs/audit/rules.md`, `docs/audit/findings-schema.md` | Modified | The rule and the fields |
| `audit/testdata/recommendations/` (not `legacy08`) | Modified | Regenerated goldens, each difference explained |
| `audit/cli/saved_digest_test.go`, `saved_bundles_test.go`, the saved-bundle query test | Modified | The NodeGoat and vuln-nextjs cases run with `--reevaluate`, because a bundle of the previous evaluator is refused without it; vulnerable-node has no saved assessment time, cannot be re-evaluated and stays a legacy case; changed expected figures are recorded in section 13 |

Not changed: ranking and selection of recommendations, ecosystem adapters, the individual
recommendation fields, the read-only boundary, `agent/`, `scan/`.

### 3.1 The consolidated graph

After `pickCoverage` has picked, the **selected changes** are the union of the picked
recommendations' changed releases (the controller release and every intermediate release of each).
`pickCoverage` refuses a recommendation whose target for a package and location differs from an
already picked one, so the union assigns one release to each location. If two picked
recommendations nevertheless assign different releases to one location, the plan is not
reconciled: section 3.4 applies with the hold `consolidated_conflict` to every remaining copy.

The consolidated graph is `proposedEdges` over the selected changes, started from every root
declaration the recommendations were computed for, with dependency resolution enabled when any
picked recommendation was chosen with it. It also routes through the release each plan refresh
(`child-refresh`, or a controller `range-refresh` at a location no selected change moves)
installs, when that release's dependency metadata is complete, so the copies below a refreshed
package see what it declares; the member rule still judges the refreshed copy itself against the
consolidated selectors. The installed release is the refresh's `resolves_to`, the highest stable
release every selector admits, which the package manager selects, and its `target` only when
`resolves_to` is not known. When 3.2 retargets, removes or appends a refresh whose installed
release the graph routes differently, the graph is built again through what the plan now
installs and every copy judged anew. The graph is built at most three times; when the third
build would still change the routing, the copies a selected change or routed refresh reaches are
held with `consolidated_limit` (3.4) and covered copies stay as the recommendations left them.
Each build uses its own visit allowance of `recommendationBudget`. When no recommendation is picked, the plan is written as today.

### 3.2 Covered and remaining on the consolidated graph

Each originally affected copy that a selected change or plan refresh reaches on the locked graph
is given the member rule of `planFor` (the choice between `evaluateMember` and
`resolvedMember`, and their outcomes) on the consolidated graph, with the selected changes as
`changed`. A copy nothing reaches keeps its disposition, because there the consolidated graph is
the locked graph and a different answer could only come from the search mode. The member rule
consults, for a copy, only the dependencies resolved afresh by the picked recommendations whose
moved releases reach that copy: the copy is counted by its location, so another
recommendation's freshly resolved subtree could at most install a new copy elsewhere, and each
recommendation already carries `requires_resolution` for its own resolved tree:

| Before | Member rule on the consolidated graph | After |
| --- | --- | --- |
| Covered | Clears, and the plan action at that location, when there is one, names a target every consolidated selector admits | Covered, unchanged (also when it clears with no plan action at its location: no action is added) |
| Covered | Clears, but the consolidated selectors exclude the plan action's target | Covered; the action's target becomes the highest release on the same line as that target that every consolidated selector admits and that clears ([Audit 10](10-real-target-recommendations.md#decisions), "Highest compatible target"); when that line has none, the lowest clearing release the selectors admit; `plan.reconciled` records it with `change: "retargeted"` |
| Covered | Does not clear | Remaining with the member rule's reason; a plan action that only refreshed that location is removed; `plan.reconciled` records it with `change: "uncovered"` |
| Remaining | Clears with no selector left (`route_removed`) | Covered; `plan.reconciled` records it with `change: "covered"` |
| Remaining | Clears at a release the consolidated selectors admit | Covered, with a `child-refresh` plan action at that location appended after the existing actions, in location order; `plan.reconciled` records it with `change: "covered"` |
| Remaining | Does not clear | Remaining with the member rule's reason |

A copy's identity is its original location and its copy ID. No install placement is modelled: a
copy is covered when no consolidated selector selects that location at an affected version, and
a copy whose selectors select another installed location is recorded with `becomes`, as today.

A vendored copy (`bundled: true`) and a copy whose individual entry is `becomes_locked_copy`
keep their individual entry: vendored routes belong to
[13.08](13-agent-ready-output/08-vendored-copy-routes.md), and a copy that becomes another locked
copy is carried by that copy's entry.

`plan.reconciled[]` is additive and lists, in location order, only the locations whose
disposition or action changed: `location`, `copy`, `name`, `version`, `change`
(`covered`, `uncovered`, `retargeted`), `reason` (the member rule's reason) and
`recommendations` (the IDs of the picked recommendations whose changed releases select that
location on the consolidated graph, sorted; when none selects it any more, those that selected
it on the locked graph, then those whose changes reach it, then those that list it, else every
picked recommendation). A covered entry also carries `moved_by` when every consolidated
selector of the location is a changed controller or intermediate release (not a refresh): the
first of its `recommendations` that changes one, whose controller action must be applied before
the copy can move. A plan action appended or retargeted here carries
the same IDs in its `recommendations`. `plan.covered` and `plan.covered_copies` include the
newly covered locations. The field is omitted when empty.

### 3.3 Steps of what remains

For every copy in `plan.remaining` after 3.2, the next steps are recomputed by the existing step
search (`copySteps`) with the consolidated graph as the graph after the plan: selectors come from
the consolidated graph, and a node that a selected change moves has the selected release. It
follows that:

- a `parent-upgrade` or `manifest-edit` step for a moved package offers only releases above the
  plan's target for it, and its `current` is that target;
- a step that the individual graph offered and the consolidated graph does not admit is not
  written;
- a genuine higher candidate (a release above the plan's target that admits a clearing version)
  is still written.

**Steps that replace only some selectors.** A `parent-upgrade` or `manifest-edit` step changes
the selectors of one parent chain. When the copy has other incoming selectors on the
consolidated graph that exclude every clearing release, the step alone does not clear the copy.
Such a step is still written, with `remaining_selectors`: those other selectors, in selector
order. The field is additive, exists only on steps in `plan.remaining`, and is omitted when
empty. Evidence on NodeGoat: `cookie` 0.3.1 has parent steps for `express` and `express-session`
while `csurf` 1.9.0 pins `0.3.1`; `fsevents` 1.2.9 has a step through `nodemon` while
`forever` reaches it through `forever-monitor` and `chokidar ^2.1.8`, which no `forever` release
changes. Today's digest counts both copies as cleared.

The search has one allowance per project of `nextStepVisits` multiplied by the number of picked
recommendations (the test hook is the unexported `consolidatedStepVisits`). Reasons for which no
step is searched (`nextStepSkipped`) are unchanged.

### 3.4 When the consolidated graph cannot answer

No downgrade, removal or step is ever derived from missing evidence. The copy keeps its
individual entry and reason, carries no next step, and carries `hold`, a new additive string on
`plan.remaining[]` entries:

| `hold` | Cause | Applies to |
| --- | --- | --- |
| `consolidated_graph_unknown` | `proposedEdges` returned a reason for the selected changes (for example `changed_dependency_route` in a combination no single recommendation had) | Every remaining copy that a selected change reaches; covered copies stay as the individual recommendations left them |
| `consolidated_conflict` | Section 3.1 | The same |
| `consolidated_limit` | The visit allowance of 3.1 or the step allowance of 3.3 is spent, or the graph builds of 3.1 run out; or the marking allowance of 3.3 is spent before an unreached copy's parent or manifest step is marked | The copies not yet reconciled, in location order; for the marking allowance, each unreached copy with a parent or manifest step judged after it is spent |
| `consolidated_identity_ambiguous` | The copy's location is reached on the consolidated graph by a changed release whose dependency of that name has more than one locked route (`ambiguous_dependency_route`) | That copy |

Here "reached" means a path on the locked graph from a selected change or from a refresh the
consolidated graph routes through (3.1). A remaining copy nothing reaches is not affected by a
hold of the selected changes: its individual entry and steps are already on the right graph
and are kept, with `remaining_selectors` of 3.3 computed on the locked graph, which for such a
copy is the consolidated graph, from their own allowance of `nextStepVisits` release scans. Once that marking allowance is spent, a later such copy with a
parent or manifest step is held with `consolidated_limit` instead of keeping a step that could rank
as clearing it alone (owner decision 4, 2026-12-21); a copy with only other steps spends no marking
and keeps them. `candidates[].reasons[]` gains `consolidated_limit` when that hold was
written.

### 3.5 The digest-side guard

[13.03](13-agent-ready-output/03-per-dependency-digest.md) built a guard in
`audit/internal/digest/place.go` with two halves:

1. **Step against plan.** A step at or below a selected action's target for the same package and
   location makes the copy join that action's row, where it is counted as cleared; a step whose
   `current` differs from what the plan leaves is dropped and counted
   (`Dropped contradicting steps`).
2. **Step against step.** A step at or below the target of a route the digest already chose for
   another copy at the same package and location joins that route.

Decision (lead, 2026-12-08, recorded in the index as decision 43): the guard stays in the digest
builder.

- Half 1 becomes a check. For a companion written by this evaluator or a later one it MUST find
  nothing: no step is dropped and no copy joins a plan action through it. A join was a guess that
  the plan's move clears the copy; the reconciliation now answers that on the consolidated graph. A digest test asserts
  that on this specification's fixtures and on the saved bundles. The code is kept because
  `report` builds records from a stored companion of any evaluator when `dependencies.jsonl` is
  absent.
- Half 2 is unchanged and remains the digest's own rule. The evaluator reconciles steps against
  the plan, not against each other, and it is the digest that promotes steps to rows.
- A step with `remaining_selectors` is never chosen as a clearing route, by a plan action or by
  half 2. The copy takes the next route in the preference order of the
  [index](13-agent-ready-output/README.md#5-action-classes) that has none, or is left with its
  reason and that step's route.
- The digest places a location that `plan.reconciled` marks `covered`: at the controller row of
  the recommendation the entry's `moved_by` names, because the copy cannot move before that row
  is applied; its `child-refresh` is then not a refresh-set member and gets no command of its
  own. Without `moved_by` (a plan refresh also selects the copy, and both move in the refresh
  row), at the `child-refresh` action for it when one exists, else at the controller action of
  the first recommendation named in the entry's `recommendations`. A remaining copy with `hold` and no step is left with the
  hold as its reason code and route `none`.

## 4. Decisions

1. **Reuse the selected actions and the existing graph projection.** A second selection pass
   would expand the problem and obscure whether the residual regression was fixed. Reconciling
   may add a `child-refresh` action for a copy the consolidated graph clears; it never picks or
   drops a recommendation.
2. **Re-evaluate every incoming route to a shared copy with the one member rule `planFor`
   uses.** A single improved parent cannot prove a co-pinned copy clear, and a second rule would
   let the plan and the recommendations disagree about what "clears" means.
3. **Where the consolidated projection cannot bind a location, selector or current release,
   keep a reason and hold the step.** This avoids turning absent graph evidence into a
   downgrade, a removal, or permission to assume the old selectors.
4. **Recommendations keep their own steps.** A consumer that reads one recommendation without
   the plan still sees a self-consistent answer; the plan is the place that knows about the
   others. Rejected: rewriting each recommendation's steps on the consolidated graph, which would
   make a recommendation's content depend on which others were picked.
5. **The digest guard stays as a check** (section 3.5). Rejected: deleting it, because stored
   companions of earlier evaluators still reach the builder through `report`.
6. **Version this evaluation change** with the next evaluator number free when implementation
   starts.

## 5. Implementation rules

Use the assigned checkout and repository toolchain. Start with the focused failing fixture. Keep
the change within section 3 and record the replay comparison. A change to which recommendations
are picked, or to an individual recommendation's fields, is outside this contract.

## 6. Acceptance criteria

Tests named `TestConsolidated*` are in `audit/internal/facts` unless stated, use synthetic graphs
with invented names and run in CI. "Lead" means run by the lead with
`ZAZZLES_AUDIT_SAVED_BUNDLES` set; those tests are skipped without it because the bundles are
not in the repository.

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A remaining copy behind two changed controllers: every step uses the selected releases as `current` and the consolidated selectors. No step names, for a package and location a plan action moves, a target at or below that action's target. A higher release that admits a clearing version is still written, with `current` equal to the plan's target. A parent step that replaces one of two excluding parents carries the other in `remaining_selectors`; one that replaces every excluding selector carries none. | `TestConsolidatedResidualUsesSelectedGraph` (table: below, equal, higher, two parents with one movable) |
| AC2 | The six rows of the table in 3.2, one case each: covered stays; covered retargeted; covered uncovered with its refresh action removed; remaining covered by removal; remaining covered with an appended `child-refresh`; remaining stays. Also: a refresh is routed
through its `resolves_to` (a copy its installed release pins stays remaining) and through a
retargeted release; an uncovered refresh is no longer routed (a copy its old release pins stays
remaining); a copy removed by one pick beside a pick chosen with resolution stays covered; an
entry whose selectors are all changed releases carries `moved_by`. Each changed location is in `plan.reconciled` with its `change`, `reason` and `recommendations`; every affected location is in exactly one of `plan.covered` and `plan.remaining`; `covered_copies` matches `covered`. A copy still affected through another parent stays remaining. | `TestConsolidatedResidualPreservesCoverage` (table) |
| AC3 | Each hold of 3.4 is produced by its cause, leaves the copy with its individual reason, no step and no new coverage; a remaining copy that no selected change reaches keeps its individual steps under every hold of the selected changes, and is held with `consolidated_limit` only when the marking allowance of 3.3 is spent before its parent or manifest step is marked; `consolidated_limit` is named in the project reasons; a step search that finishes on exactly the last visit of the allowance is not held. | `TestConsolidatedResidualHolds` (one row per hold; the limit rows lower the two allowances through test hooks); `TestConsolidatedResidualHoldsStepsPastMarkingAllowance` (marking allowance, npm, pnpm and Composer; added 2026-12-21) |
| AC4 | The picked recommendations, the order of pre-existing plan actions and every field of `recommendations[]` are byte-identical to a build without reconciliation for the same inputs; two runs give identical output; a vendored copy and a `becomes_locked_copy` entry are unchanged. | `TestConsolidatedResidualLeavesRecommendations` |
| AC5 | A Composer fixture with a shared controller path is reconciled through the same code: one stale parent step disappears and no `override` step appears. | `TestConsolidatedResidualComposer` |
| AC6 | Raw replay of a new bundle reproduces `remediation.json` byte for byte; a bundle of the previous evaluator is refused without `--reevaluate` and accepted with it. | `TestConsolidatedResidualRawReplay` in `audit/cli` |
| AC7 | Digest: on the two-controller fixture and on a fixture with a `covered` reconciliation, half 1 of the guard finds nothing (no `Dropped contradicting steps` condition, no note `residual_steps_dropped`), the reconciled location is cleared by the row section 3.5 names (a `moved_by` location by that recommendation's controller row, with no refresh-set membership or command), a held copy is one `## Left open` line with the hold as reason, a copy whose only parent step has `remaining_selectors` is not cleared by that step's row (it takes its override step, or is left), and totals balance. | `TestDigestConsolidatedPlan` in `audit/internal/digest` |
| AC8 | The remediation schema accepts `plan.reconciled` and `plan.remaining[].hold`, and both are documented. | `TestSchemaDocumented` and the schema tests in `audit/internal/schema` |
| AC9 | Saved NodeGoat and vuln-nextjs bundles, re-evaluated offline: no step in `plan.remaining` names a package and location a plan action moves at a target at or below that action's target (7 such pairs before on NodeGoat, 5 of them at or below); the digest drops no contradicting step (2 before on NodeGoat); every copy whose disposition differs from the evaluator 5 replay (NodeGoat 115 cleared and 74 left of 189, vuln-nextjs 10 and 1 of 11) is listed with its reason, and a copy whose parent step leaves a selector the consolidated graph keeps (`cookie` 0.3.1 through `csurf`, `fsevents` 1.2.9 through `forever`) leaves its parent row and is cleared by the override set (basis step). | Lead: `TestSavedBundleConsolidatedResidual` in `audit/cli`; table in the run log and the pull request |

## 7. Test strategy

Compact synthetic graphs with two controllers, a shared child and one unaffected route cover the
stale, equal and higher steps, the six reconciliation rows, introduced and removed selectors, each
hold and deterministic order. One Composer fixture proves the adapter-independent path. Raw
replay runs with network access disabled. The per-recommendation step search is already covered
by its own tests and is not re-tested here.

## 8. TDD entry point and sequence

Start with the two-controller fixture in `TestConsolidatedResidualUsesSelectedGraph`, failing.
Then: the consolidated graph (3.1); the member rule on it (3.2); steps (3.3); holds (3.4); the
evaluator number, schema and documentation; the digest (3.5). Run the gates of the
[index](13-agent-ready-output/README.md#2-course-of-action-and-sequence) stack.

## 9. Definition of done

- [ ] AC1 to AC8 pass; AC9 measured, with the before and after table in the pull request, on the
      saved bundles and on the lead's fresh keyed bundles of the three trial applications.
- [ ] Changed goldens are explained; `audit/testdata/recommendations/legacy08` is unchanged.
- [ ] `docs/audit/rules.md` states the rule as what Audit does and why, in the same pull request.
- [ ] The implementation diff and review evidence match section 3.

## 10. Open questions

None. The decisions taken on defaults are in section 4 and section 13.

## 11. Run log protocol

Append fixture failures, verification commands and the replay comparison to
`.zazz/ephemeral/audit-evaluator-run-log.md`.

## 12. Implementation prompt

Implement the reconciliation of the consolidated plan from this specification. Start with the
synthetic two-controller regression. Keep the output deterministic, keep every individual
recommendation byte-identical, and use NodeGoat only as evidence for the pattern. Report the
coverage differences and the replay result.

## 13. Implementation and review change log

- 2026-12-08, lead read against the code as built, before implementation: the cause is stated
  from the code (steps are searched per recommendation; `consolidatePlan` has no search); the
  evidence is recomputed on the replayed bundles (seven step and plan pairs on NodeGoat); the
  scope names files; rules 3.1 to 3.5 replace the one-paragraph capability; the hold codes,
  `plan.reconciled` and `hold` are defined; the digest-side guard's future is decided (index
  decision 43); acceptance criteria name their package and who runs them, and AC5 to AC9 are
  added.
- 2026-12-08, fourth review (independent read against the code as built and the replayed
  bundles; findings V1 to V12 and V73 to V77): V1, V4, V6, V7, V9, V11 and V12 were already met
  by the lead rewrite. Applied after it: V2 (half 1 of the guard joins as well as drops; it must
  now do neither), V3 and V74 (`remaining_selectors`; the digest never counts a partial parent
  step as clearing), V5 (identity is location and copy ID), V8 and V76 (saved-bundle tests in
  scope, with `--reevaluate`), V10 (one term, "consolidated graph"), V73 (AC9 lists differences
  and no longer forbids fewer cleared copies, because at least two of today's 115 are false
  clearances), V75 (a retarget takes the highest admitted release on the same line), V77 (index
  decision 43 exists).

- 2026-12-08, implementation (evaluator 6). Built as written, with these decisions recorded in
  3.1 to 3.4: the graph routes through each plan refresh's release when its metadata is complete,
  and through a retargeted refresh's new release; only copies a selected change or refresh
  reaches are re-judged; the member rule consults per copy only the resolutions of the picks that
  reach it (lead decision after the first measurement, which had uncovered six copies through
  the union of every pick's resolutions); a hold restores the individual entry; an unreached held
  copy's `remaining_selectors` use their own allowance; a covered copy that clears with no plan
  action gets none; the `recommendations` fallback chain. Files: `recommendation_reconcile.go`
  and `recommendation_reconcile_steps.go`; the digest's remaining-entry placement moved to
  `place_remaining.go` to keep `place.go` under the size limit. Saved-bundle figures after
  re-evaluation: NodeGoat 115 cleared and 74 left of 189 (unchanged totals), no dropped step (2
  before), no remaining step at or below a plan target (5 before); vuln-nextjs 10 and 1 of 11,
  unchanged. On NodeGoat `cookie` 0.3.1 (kept by `csurf` `0.3.1`), `fsevents` 1.2.9 (kept by
  `forever-monitor`'s `chokidar ^1.2.7`), `braces` 2.3.2, `lodash` 4.17.11, `minimatch` 3.0.4
  and `qs` 6.5.2 move from parent or refresh rows to the override set; `ms` 0.7.1 under `mocha`
  and `send` 0.16.2 are covered on evidence by appended `child-refresh` actions instead of a
  digest join.

- 2026-12-08, independent review of the pull request (2 rocks, 1 pebble, 5 sand). R1: the graph
  routed a refresh through its `target` instead of the release the package manager installs; it
  now routes through `resolves_to`, else `target` (3.1), with a regression row in
  `TestConsolidatedResidualPreservesCoverage` where `resolves_to` pins an affected child that
  stays remaining. R2: a refresh the "uncovered" row removes stayed routed; the graph is now built
  again without it, together with retargeted and appended refreshes, at most three times, after
  which the reached copies are held with `consolidated_limit` (3.1, 3.4), with a regression row.
  P1 (lead decision): a covered reconciliation whose selectors are all changed releases carries
  `moved_by`, and the digest credits it to that recommendation's controller row instead of the
  refresh set (3.5), with a regression in `TestDigestConsolidatedPlan`. On NodeGoat this does not
  move `ms` 0.7.1 under `mocha`: its only selector is `mocha/node_modules/debug`, which the plan
  moves by a `child-refresh` (2.2.0 to 3.1.0), not as an intermediate release, so by this rule
  both move in the refresh row; `send` 0.16.2 also stays there. S1: appended refreshes are now
  routed by the R2 rebuild. S2: "reached" includes routed refreshes, now stated in 3.4. S3: a step
  search that spends the allowance is run again with one visit more, so one that finished on
  exactly the last visit keeps its steps (test row in `TestConsolidatedResidualHolds`). S4: the
  routing and retarget helpers moved to `recommendation_reconcile_routes.go`. S5 (replay of
  `dependencies.jsonl` after re-evaluation) is pre-existing and left for its own change. The five
  bundles replay with the same totals and the same clearing row for every copy as before the
  review.

- 2026-12-09, the bound of three builds is tested (an open item of the review above: changing
  it failed no test). `TestConsolidatedGraphBuildBound` in
  `recommendation_reconcile_passes_test.go` builds a chain of copies that each sit under the one
  above at 1.0.0, where each appended `child-refresh` installs a `resolves_to` release that
  declares the next copy at `>=1.1.0`, so every link is a reroute and `n` links need `n + 1`
  builds. Two builds and exactly three builds (chip and one child) keep every copy covered by an
  appended refresh with its `reconciled` entry; a fourth build (two children) and a fifth hold
  every copy of the chain with `consolidated_limit`, no step, no appended action and no
  reconciliation. The fixtures use the real inputs only; no hook was added and the constant is
  unchanged. With the bound set to 2 the exactly-three row fails (chip and gem stay remaining
  with no refresh); with it set to 4 the fourth-build row fails (the chain is covered, not held).
