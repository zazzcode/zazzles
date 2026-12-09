# Audit 13.07 — Combined controller evaluation

**Drafted:** 2026-12-07; revised 2026-12-08 after the fourth review. **Branch:**
`audit-13-07-joint`, on `audit-13-06-projection`. **Size:** medium. **Evaluator change:** yes,
the next free evaluator number (8).

**Gate.** Before implementation starts, the lead measures
[index section 14](README.md#14-critique-and-open-questions) objection 3: a fresh keyed NodeGoat
run with 06 against lock-only previews of the same controllers' projected releases, recording
predicted against actual copies and the added wall time. Measured on 2026-12-09; the result and
the decision to proceed are in section 13.

## 0. Capability

The evaluator tries two or three controllers moved together and reports the copies that only
the combination clears or removes, as one joint recommendation the plan can select.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 4 to 7 (`action.with`, flag `joint`).
- [Specification 06](06-changed-tree-projection.md): the resolver and its outcomes.
- [Audit 11](../11-consolidated-residual-routes.md): the consolidated graph of selected actions
  (section 3.1), its member rule per copy (section 3.2) and its reconciliation (sections 3.1 to
  3.4). Its decision 1 rules out a second selection pass inside 11; this specification is that
  separate, later pass.
- [Audit 10 decisions](../10-real-target-recommendations.md#decisions): one plan per project,
  search insurance (a controller also tries the versions sibling controllers move to).
- Code to trace in `audit/internal/facts`: `recommend` in `recommendations.go`, which takes
  `paired` as an argument and holds it on the `coordinatedSearch` it builds (the struct field
  `paired`); `planFor(changed map[string]releaseChoice)` in `recommendation_plan.go`, which
  builds a root action only for its one root (`s.root`) and treats every other changed location
  as an intermediate; `checkSelection` in `candidate_routes.go`; `proposedEdges` in
  `recommendation_routes.go`; `consolidatePlan`, `pickCoverage`, `actionConflicts` and `planExclusions` in
  `recommendation_consolidate.go`; `unmetPeers`.

**Evidence.** On vuln-nextjs the plan left `glob@7.2.3` and `minimatch@9.0.3` with override
steps and excluded the linter's recommendation as adding no coverage. Moving the linter and its
shared configuration package together removes three affected copies from the graph with no
override. Each controller had been evaluated alone and stopped at `recommendation_limit` and
`release_limit`. On NodeGoat, 60 of 189 affected copies have more than one path and
more than one root declaration, and three root copies are reached by 12 or 13 declared dependencies.

## 2. Invariants

- A joint recommendation is selected only when it clears at least one copy that no selection of
  single recommendations clears, and introduces no affected package version.
- Every controller in a joint recommendation moves to a release that is individually eligible
  (advisories, deprecation, release age, runtime) under the existing checks.
- Bounded: a fixed number of joint trials per project, each within the existing visit allowance.
- Single recommendations are unchanged. `plan.actions` changes only where a joint target
  replaces a member's action; such actions carry `joint`.
- Every originally affected copy stays in exactly one of the plan's covered or remaining sets.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/facts/joint.go` | New | Candidate sets, joint trials (Audit 11's consolidated evaluation of a hypothetical selection, one root action per member), outcome |
| `audit/internal/facts/recommendation_types.go` | Modified | `JointRecommendation`; `ConsolidatedPlan.Joint` |
| `audit/internal/facts/recommendation_consolidate.go` | Modified | Select joint recommendations after single ones; actions carry `joint` |
| `audit/internal/facts/candidates.go` | Modified | Call the joint pass; write `ProjectCandidates.Joint` |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/cli/recommendation_report.go`, `audit/internal/model/remediation.go` | Modified | Joint entries in the report view |
| `audit/internal/digest/build.go`, `markdown.go` | Modified | `action.with`, flag `joint:#n`, rows in canonical positions, shared `clears` attribution, `joint_clears` |
| `audit/internal/digest/caps.go` | Modified | `joint_clears.refs` cap and its place in the dependency byte-fit order |
| `audit/cli/saved_digest_test.go`, `audit/cli/saved_bundles_test.go`, `audit/cli/query_more_test.go` (`TestSavedBundleQueries`) | Modified | NodeGoat and vuln-nextjs cases run with `--reevaluate`; vulnerable-node stays legacy (it cannot be re-evaluated); changed expected figures recorded in section 13 |
| Remediation and dependency schemas, `docs/audit/schema/` copies | Modified | New optional fields |
| `docs/audit/rules.md`, `docs/audit/findings-schema.md` | Modified | The rule and fields |
| `audit/testdata/recommendations/joint/` | New | Synthetic graphs |

### Which sets are tried

After single recommendations exist and the plan's remaining set is known (on Audit 11's
consolidated graph), build candidate sets from the remaining copies:

1. **Shared residual.** For each remaining copy reached by two or three declared dependencies,
   the set of those controllers. Copies reached by more than three are skipped.
2. **Peer link.** For each controller whose candidate or projected release has an unmet or
   blocking peer on another declared dependency (`unmet_peers`, `evaluated[].blockers`), the
   pair.
3. **Sibling target.** For each pair where one controller's release declares the other as a
   dependency (a configuration or plugin package that depends on its host), the pair.

Sets are deduplicated (the first origin is kept) and ordered by: production scope first, worst
band of the copies they could clear, number of such copies descending, then controller names.
A set with no remaining copy in its members' subtrees is not tried. At most 32 sets per
project are tried.

For each set, each controller contributes up to three versions: its selected target, the
newest eligible release of its installed line, and the newest eligible release of the nearest
later breaking line that has one. A version is used only when the controller's search
evaluated or projected it; a projection that stopped is not used. The trial combinations are the Cartesian product,
capped at 9 per set, tried in order of total breaking distance ascending. A set stops at its
first combination that clears a copy singles do not.

### A joint trial

A joint trial is Audit 11's consolidated evaluation (its sections 3.1 and 3.2) of a hypothetical
selection: the selected changes of the plan's picked recommendations, with every controller of
the combination moved to its trial release. `proposedEdges` starts from every member's root
declaration as well as the roots Audit 11 starts from, and each copy in the union of the
members' subtrees is given Audit 11's member rule on that graph. Each member gets its own root
action, checked by `checkSelection` against its own manifest edge, as `planFor` does for its one
root; intermediate rules are unchanged. The trial is written in `joint.go` and
`joint_trial.go`. `planFor` is not
reused unchanged: it builds a root action only for `s.root`, evaluates only that root's subtree,
and would check a second member's manifest edge as an intermediate selector. A member at its
own selected target keeps its recommendation's changes and resolution; any other member release
routes through 06's memoized projection when 06 projected it, and otherwise resolves afresh
only its own dependencies that no lock route admits. Projections of 06 are memoized per (controller, release)
within a run, and a joint trial may use only releases 06 already projected or evaluated, so the
joint pass adds combination evaluation and no fetch beyond 06's allowance. The outcome per remaining copy uses 06's outcome table,
with "another declared dependency reaches the copy" evaluated against the declared dependencies
outside the set. Peers between members of the set are checked against the members' trial
versions, not the installed ones.

A trial succeeds when it is `candidate-found`, introduces no affected version, leaves no copy
the plan covers (else `uncovers_planned`), and its covered set contains at least one copy
outside the plan's covered set that no member clears alone, judged with the other members
installed and their single recommendations left out.

### Selection

After `pickCoverage` has picked single recommendations, joint recommendations are considered in
set order. One is picked when it adds at least one newly covered copy and every one of its
targets passes this rule against the picked action for the same package and location:

- equal target: merged;
- the picked action is the member's own single recommendation at a lower target: that action
  is replaced by the joint target, and the replaced recommendation is listed in `excluded` with
  reason `superseded_by_joint`;
- any other difference (a higher picked target, or a different picked recommendation at that
  package and location): the joint recommendation is listed under `conflicts`, as
  `actionConflicts` does today, and is not picked.

A picked joint recommendation also supersedes (`superseded_by_joint`) every picked single
recommendation of a member that is not at its own selected target, whatever its actions (a
child refresh with no target included), because the trial judged the member without it; its
actions leave the plan. A member at its own target keeps its recommendation.

After the joint picks, Audit 11's reconciliation (its sections 3.1 to 3.4) runs once more on the
final actions, so `plan.covered`, `plan.remaining` and their next steps agree with the joint
targets. It runs within the allowances Audit 11 names: `recommendationBudget` for the
consolidated graph and `nextStepVisits` per picked recommendation for steps. A pick none of whose
copies the reconciled plan covers is dropped and the plan built again; a kept pick's `covered`
and `added` are the copies the plan covers through it. Each graph build of a trial has its own
allowance of `recommendationBudget` visits, an evaluation at most three builds, and a
combination its evaluation and one evaluation per member alone.

### Companion fields (`zazzles.audit.remediation/v1`, additive)

```json
"joint": [{
  "id": "j-5c0e12ab90f1",
  "controllers": [
    {"manifest": "package.json", "name": "linter-host", "current": "8.48.0", "target": "9.39.5"},
    {"manifest": "package.json", "name": "linter-shared-config", "current": "13.4.19", "target": "15.5.29"}
  ],
  "origin": "shared_residual",
  "status": "candidate-found",
  "covered": [{"location": "...", "copy": "c-...", "name": "glob", "version": "7.2.3", "reason": "removed_by_target"}],
  "added": 3,
  "remaining": [],
  "actions": [],
  "unmet_peers": [],
  "trials": 2,
  "requires_resolution": true
}]
```

- `candidates[].joint[]` holds every successful joint recommendation and, for each tried set
  that failed, an entry with `status: "none-available"` or `"unknown"`, its `reason` and no
  covered copies. `id` is `j-` plus 12 hex digits of the SHA-256 of the sorted controller
  identities and targets. `origin` is `shared_residual`, `peer_link` or `sibling_target`.
  `covered` lists, and `added` counts, the copies the singles do not cover. Each controller
  also carries its `location`, and a successful entry its targets' `release_evidence`.
- `plan.joint` lists the IDs picked. Each `plan.actions[]` entry that belongs to a picked joint
  recommendation carries `joint: "<id>"`.
- `candidates[].reasons[]` may include `joint_limit` when more than 32 sets existed.

### Digest effects

- Members of a picked joint recommendation keep their canonical positions in the action table;
  the canonical order does not change. Each has `action.with` listing the other members' IDs and
  the flag `joint:#n`: earlier members name the row of the member that comes last in canonical
  order, and that member names the first member's row. Members carry no `needs:#n` for each
  other; `action.with` records the coupling.
- The copies only the combination clears are counted in `clears` of the member that comes
  **last** in canonical order, so `open_after` is correct once all members are applied. Each
  member's `standalone_clears` counts only what it clears alone; the last member's record adds
  `joint_clears` (`copies`, `by_band`, `refs` capped at 20 in copy ID order, `more`) with the
  copies the combination adds. `joint_clears` appears only on that record. It is listed in index
  section 7, and in 03's dependency byte-fit order `joint_clears.refs` is cut before
  `clears.refs`. That record carries the note code
  `joint_clears_counted_here`; earlier members carry `joint_clears_counted_at_last`. This
  specification adds both note codes to every record kind's `notes` enum of the dependency
  schema, in `audit/schema/` and its `docs/audit/schema/` copy, in the same pull request, as
  03's closed-list rule requires.
- A joint recommendation with a member whose usage is `not-found` is not shown as joint in the
  digest. The `remove-unused` row claims what removal clears, and the other members keep their
  rows as single routes at the plan's targets; each copy only the combination clears is cleared
  by the first other member it is reached from, else by the removed member when it reaches the
  copy, else left with `own_action_removed`.
- `leaves` keeps 03's meaning on every member: the affected copies reachable from the subject
  that no row of the digest clears, final and independent of row order. A copy the combination
  clears is therefore in no member's `leaves`, whichever member's `clears` counts it.
- Each member keeps its own class, target and command. No combined command is emitted.
- A dropped override: a `package` record in the override set whose copies a picked joint
  recommendation removes is not emitted.

## 4. Out of scope

- Sets larger than three controllers; global optimisation over all controllers.
- Changing how single recommendations are chosen or ranked.
- Vendored copy routes (08). Vendored copies are eligible members of shared-residual sets; their
  outcome in a joint trial follows 06's rule for bundled copies until 08 replaces it.

## 5. Decisions

1. **Sets come from evidence, not enumeration.** 29 controllers give 406 pairs; shared
   residuals, peer links and sibling targets name the few pairs that can matter.
2. **At most three controllers.** The cases observed are pairs; three covers a host with two
   plugin packages. Larger sets are a planner preview.
3. **Joint only when it adds coverage.** A joint move is harder to review and roll back than
   two single ones; it must earn its place.
4. **Members keep separate rows and commands.** The framework decides whether they are one work
   item; `action.with` tells it they must land together.

## 6. Acceptance criteria

Tests are in `audit/internal/facts` unless stated, use synthetic graphs with invented names and
run in CI. "Lead" means run by the lead with `ZAZZLES_AUDIT_SAVED_BUNDLES` set; those tests are
skipped without it because the bundles are not in the repository.

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Two controllers, each alone leaving a shared affected copy that their combined later releases no longer install: a joint recommendation with `origin: shared_residual` covers it as `removed_by_target`, `added` is 1, and the plan picks it. Each member's root action is checked against its own manifest edge, and the copies of both members' subtrees are evaluated. | `TestJointRemovesSharedCopy` in `audit/internal/facts` (fixture `joint/shared-copy`); CI |
| AC2 | A host and a configuration package linked by a peer: alone, each trial is held by the peer; together they are `candidate-found` with `origin: peer_link`. | `TestJointPeerLink` in `audit/internal/facts`; CI |
| AC3 | A combination that clears nothing beyond the singles is recorded `none-available` with reason `no_added_coverage` and is not picked; one that introduces an affected version is not picked and records `introduces_affected`. | `TestJointMustAddCoverage` (table) in `audit/internal/facts`; CI |
| AC4 | Trial order is lowest total breaking distance first and stops at the first success; a set of two compatible targets is chosen over the same set with one breaking target. | `TestJointPrefersSmallestDistance` in `audit/internal/facts`; CI |
| AC5 | Limits: a copy reached by four controllers creates no set; more than 32 sets records `joint_limit`; no set runs more than 9 combinations; the joint pass makes no source lookup that 06 did not already make; results are identical across runs. | `TestJointBounds` (counting source double) in `audit/internal/facts`; CI |
| AC6 | Consolidation, one case each: an equal target is merged; a member's own lower single target is replaced and listed `superseded_by_joint`; a higher picked target, and a different picked recommendation at the same package and location, each list the joint recommendation under `conflicts` and do not pick it. After a joint pick, Audit 11's reconciliation runs again: no step in `plan.remaining` names, for a package and location a joint action moves, a target at or below that action's target, and every affected copy is in exactly one of covered and remaining. | `TestJointConsolidation` (table) in `audit/internal/facts`; CI |
| AC7 | A companion with no joint candidates has no `joint` keys and is byte-identical to the 06 output for the same inputs apart from `candidate_evaluation_version`. | `TestJointAbsentWhenUnneeded` in `audit/internal/facts`; CI |
| AC8 | Digest: member rows keep their canonical positions (the row order equals the order without joint picks), carry `with` and `joint:#n` and no `needs:#n` for each other; the added copies are counted in `clears` and `joint_clears` of the member last in canonical order; no member's `leaves` contains a copy the combination clears; the notes `joint_clears_counted_here` and `joint_clears_counted_at_last` validate against the extended enum of every record kind; a joint recommendation with a `not-found` member is not shown as joint, its removal row claims what removal clears and the other members keep their single routes; the override rows for removed copies are absent; totals balance. | `TestDigestJointRows` in `audit/internal/digest` (golden `audit/testdata/digest/joint/`); CI |
| AC9 | Raw replay of a new bundle is byte-exact; a non-npm fixture (Composer) with a shared controller path produces a joint recommendation through the same code. The Composer case checks the companion only: Composer projects have no digest rows. | `TestJointRawReplay` in `audit/cli`, `TestJointComposer` in `audit/internal/facts`; CI |
| AC10 | Bounded work: on the synthetic large graph of 02 with 32 sets, the joint pass runs at most 288 trials and spends at most the per-controller visit allowance on each; the measured time is recorded in the pull request, not asserted. | `TestJointWorkBudget` (trial and visit counters) in `audit/internal/facts`; CI |
| AC11 | Saved vuln-nextjs bundle, re-evaluated offline: the tried sets include the linter and its shared configuration package, expected from `shared_residual` (`glob@7.2.3` is reached by both); the outcome and reason are recorded. | Lead: `TestSavedBundleJoint` in `audit/cli`; results in the run log |
| AC12 | A dependency record over the byte limit with full `joint_clears.refs` and `clears.refs` lists has `joint_clears.refs` cut first, with `joint_clears.more` counting the cut references, and then fits. | `TestDigestJointClearsCap` in `audit/internal/digest`; CI |
| AC13 | The saved-bundle tests pass at this evaluator: NodeGoat and vuln-nextjs run with `--reevaluate`, vulnerable-node stays a legacy case, and every changed expected figure is recorded in section 13. | Lead: `TestSavedBundleDigests`, `TestSavedBundleBudgets` and `TestSavedBundleQueries` in `audit/cli` |

AC11 records an outcome and does not require success: the saved inputs may lack packuments the
combined tree needs, in which case the reason is `projection_metadata_incomplete`. The owner's
next start audit of vuln-nextjs is the full measure: the expectation from the planning trial is
three copies removed with no override.

## 7. Verification scenarios

1. A linter and its framework configuration package that must move together: two rows flagged
   `joint` at their canonical positions, each with `with`, the joint copies counted on the later
   row, no override rows for the copies they remove.
2. Two web middleware packages sharing a cookie parser that only their newest lines drop.
3. A project where every shared copy has four or more controllers: no joint entries, a
   residual group as before.

Synthetic fixtures with invented names; no network.

## 8. Backward compatibility and migration

- Additive companion fields; one new exclusion reason (`superseded_by_joint`) and one new
  project reason (`joint_limit`).
- Evaluator number changes; saved bundles need `--reevaluate`.
- Installed skills read `plan.actions` in apply order and "the recommendations it serves"; an
  action with a `joint` field is still an ordinary action to them, and
  `guides/audit-recommendations.md` already tells the planner to confirm steps in a combined
  preview when two actions touch the same parent. The framework restructure adds `action.with`
  handling.

## 9. What the implementer must not change

Single-recommendation search, ranking and fields; Audit 11's residual recomputation; 06's
resolver rules and bounds; release-age and advisory checks; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC1 as a failing test, then set construction, trials, selection, companion fields,
digest and bounds. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC10 and AC12 pass in CI; AC13 passes for the lead; AC11 measured or reported as
      not run.
- [ ] Every record kind's `notes` enum in the dependency schema, in `audit/schema/` and its
      `docs/audit/schema/` copy, gains `joint_clears_counted_here` and
      `joint_clears_counted_at_last` in the same pull request.
- [ ] `docs/audit/rules.md` and `findings-schema.md` updated in the same pull request.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Should a joint recommendation that only replaces two overrides with two majors be picked? | Project owner | Yes when it adds coverage; the breaking distance is visible in each row's flags |

## 12. Implementation prompt

Implement the joint evaluation pass, its selection and its digest effects from this
specification, on top of the projection resolver. Keep single recommendations unchanged, bound
the search as stated, and pick a joint recommendation only when it adds coverage without
introducing an affected version.

## 13. Implementation and review change log

- 2026-12-08, third review (independent read and bundle sampling): S43 applied — `paired` is
  passed to `recommend` as an argument and held on the search; S8 — the two joint note codes
  extend the schema enum in this pull request; S5 — `leaves` keeps 03's final meaning on joint
  members; AC8 extended.
- 2026-12-08, fourth review (independent read against the code as built and the replayed
  bundles): V29 — a joint trial is Audit 11's consolidated evaluation of a hypothetical
  selection, with one root action per member checked by `checkSelection`, in `joint.go`;
  `planFor` is not reused unchanged; V30 — the invariant says `plan.actions` changes only where a
  joint target replaces a member's action; V31 — Audit 11's reconciliation runs again on the
  final actions, AC6 extended; V32 — members keep their canonical positions, no adjacency, joint
  copies counted on the member last in canonical order, AC8 and scenario 1 updated; V33 —
  `joint_clears` shape, index section 7 entry and byte-fit place, new AC12; V34 — equal, lower
  own and other differences ruled in Selection; V35 — a `not-found` member suppresses the joint
  display, AC8; V36 — three root copies reached by 12 or 13, AC11 names `shared_residual`; V37 —
  vendored copies are set members under 06's bundled rule; V38 — AC9 Composer is companion-only,
  AC7 names `candidate_evaluation_version`; V39 — header gate on objection 3, run by the lead
  first; V8, V76 — saved-bundle tests in scope, new AC13; V28 — every record kind's `notes` enum;
  header names the evaluator (8), the status phrase is removed; every criterion names its test,
  package and runner.
- 2026-12-09, the gate measurement (lead; index section 14, objection 3). For each of the 19
  projected `candidate-found` trials of a fresh keyed NodeGoat run with 06: in a disposable copy
  holding the exported revision's `package.json` and `package-lock.json`, a lock-only install of
  the controller at the projected release (npm 12.2.0, scripts off), then a lock-only update of
  the affected packages the controller reaches. A copy counts as gone when its location no
  longer holds that version; the changed tree was not re-audited, so this compares counts.

  | Controller and release | Projection: cleared | Preview, install only | Preview, install then update | Reachable, not vendored |
  | --- | ---: | ---: | ---: | ---: |
  | `cypress` 3.8.3 | 2 | 1 | 10 | 22 |
  | `cypress` 4.12.1 | 6 | 10 | 18 | 22 |
  | `cypress` 5.6.0 | 7 | 11 | 19 | 22 |
  | `express` 4.20.0 | 3 | 6 | 7 | 8 |
  | `express` 5.3.0 | 5 | 5 | 7 | 8 |
  | `forever` 3.0.4 | 10 | 0 | 16 | 24 |
  | `forever` 4.0.3 | 9 | 3 | 18 | 24 |
  | `grunt` 1.6.3 | 2 | 5 | 10 | 14 |
  | `grunt-cli` 1.5.0 | 3 | 4 | 12 | 13 |
  | `grunt-retire` 1.0.0 | 2 | 0 | 14 | 31 |
  | `grunt-retire` 1.0.9 | 3 | 7 | 20 | 31 |
  | `helmet` 3.23.3 | 3 | 3 | 3 | 3 |
  | `mongodb` 3.3.2 | 3 | 2 | 3 | 3 |
  | `mongodb` 7.10.0 | 2 | 2 | 3 | 3 |
  | `nodemon` 1.19.2 | 13 | 0 | 21 | 26 |
  | `nodemon` 1.19.4 | 13 | 1 | 21 | 26 |
  | `nodemon` 2.0.22 | 8 | 9 | 23 | 26 |
  | `nodemon` 3.1.14 | 8 | 8 | 23 | 26 |
  | `zaproxy` 1.0.1 | 4 | 7 | 7 | 9 |

  The projection never predicts more than the preview with the same refreshes removes (19 of
  19): it does not overstate. It understates heavily: 116 copies summed against 255. A projected
  trial counts child refreshes, which a bare install does not perform, so install-only is below
  the prediction for `forever` 3.0.4, `grunt-retire` 1.0.0 and `nodemon` 1.19.x. Projection took
  4.1 s for 21 trials in the live run; a preview took 0.7 to 1.2 s with a warm npm cache.
  Against the index thresholds the error is far above 10% of copies, in the conservative
  direction, and the added time is well under a minute. Also measured: on the three trial
  applications 06 changes no target and no cleared count; it adds projected alternatives.

  Decision (lead, on a default): implementation of 07 and 08 proceeds. The owner's handoff
  orders both in this run and asks for this result to be recorded; the error never produces a
  clearance the package manager would not deliver; and the objection's alternative, a read-only
  `audit preview` that runs a lockfile-only install, changes the rule that Audit runs no package
  manager, which is the owner's decision. The result supports that objection and is the first
  item of the final report.
- 2026-12-09, implementation (evaluator 8). Where a rule could not be implemented as written,
  the nearest correct behaviour was built and the rule text above was corrected minimally.
  - Files: `joint.go` (pass, sets tried, success), `joint_sets.go` (set construction, versions,
    combinations), `joint_trial.go` (the trial), `joint_select.go` (selection, the plan
    assembled again and reconciled); `recommendation_reconcile.go` gains `passes`, so a trial is
    the reconciler's graph builds without steps; the digest's share is `digest/joint.go`.
  - The pass reads only what the run read: during it the search's source is replaced by one that
    answers a lookup the run did not make as `projection_metadata_incomplete`
    (`cachedSource`, `joint.go`), and memoized projections are read, never computed. A
    combination that added nothing after such a miss is `unknown` with that reason.
  - Next breaking line (`jointVersions`, `joint_sets.go`): every 9.x release of the linter is
    deprecated in all three vuln-nextjs bundles, so "the next breaking line" would give it no
    version; the nearest later line with an eligible release the search evaluated is used. A
    release 06 projected without a stop routes through its projection; an evaluated release
    that was not projected is judged with resolution of its own dependencies only.
  - Resolution (`resolveOwn`, `resolveAt` in `recommendations.go` and `recommendation_routes.go`):
    "resolution is on" for the whole consolidated graph re-judged unrelated copies (NodeGoat
    `dot-prop`, `mixin-deep`, `set-value`, `nodemon/node_modules/debug`, which only a child
    refresh with resolution clears) as covered by the combination. Resolution is scoped to the
    member releases that need it.
  - Only together (`onlyTogether`, `joint_trial.go`): a copy one member's move clears with the
    other members installed is not the combination's. Without it the live NodeGoat run picked
    `forever` 3.0.4 with `nodemon` 1.19.4 for the four copies above, which `nodemon` alone
    clears on the plan's graph. It costs one consolidated evaluation per member of a combination
    that adds coverage.
  - `uncovers_planned`: a combination that leaves a copy the plan covers is not a success; the
    spec was silent. Superseded single recommendations are left out of the trial, so a joint
    target that replaces one is judged as the plan would hold it.
  - Peers between members (`movedPeer`, `recommendation_routes.go`): a moved member's release
    whose peer is another moved member routes to that member when its moved release admits the
    selector; without it the trial stopped with `changed_dependency_route`. Only members of
    joint recommendations provide peers this way, so plans without joint picks are unchanged.
  - Outcome table on the combined graph (`projectedMember`, `projection_trial.go`): a route
    through another changed release is not an alternate route there; such a copy is removed only
    when no other changed release or its resolutions declares its package. Without it the AC1
    fixture's projected member reported the shared copy `separate_controller` through the other
    member. No saved or live bundle changes.
  - `covered` holds only the copies the combination adds, so the digest can tell them apart;
    `JointController.location` and `release_evidence` are added for the plan and the digest's
    target facts. The plan before the second reconciliation covers what its recommendations
    cover; the joint copies are covered by the reconciliation, which keeps the child refreshes
    Audit 11 appends (the first build, which covered them in advance, lost `ms` 0.7.1 and `send`
    0.16.2's refresh actions).
  - Digest: a `not-found` member suppresses the joint display; the other members keep their rows
    at the plan's targets and each joint copy goes to the first other member it is reached from
    (`suppressedRow`), because the digest cannot re-plan the members' superseded single routes.
    `joint_clears` is cut before `clears.refs` and after `leaves.refs`. The flag function now
    receives every row's order (`markdown.go`, `records.go`, `query_views.go`).
  - Tests: AC1 to AC9 and AC12 as named, plus `TestJointKeepsOutsidePin`,
    `TestDigestJointNotFoundMember` and `TestSavedBundleJoint`. AC10 runs on a facts-level
    synthetic graph of nine controllers and 36 shared copies (32 sets, 128 combinations, at most
    384 visits per evaluation, about 13 ms), because 02's large graph is built in `audit/cli`. Audit
    11's `TestConsolidatedResidualUsesSelectedGraph` runs with the joint pass off (`jointEnabled`):
    with it, its "higher" case is AC6's superseded case. The query fixture `two-controllers` now
    has a joint pick (`zq-alpha` 1.1.0 with `zq-beta` 2.0.0 clears `zq-shared`); its goldens and
    `TestQueryDepsBytesAndFilters` filters follow.
  - Measured offline with `--reevaluate` on the five saved and fresh-base bundles and the three
    live bundles: affected, cleared and left, decision rows, left lines and the override set are
    unchanged (NodeGoat 189/115/74, 33 override members; vuln-nextjs 11/10/1 saved, 12/11/1
    fresh and live; vulnerable-node 6/6/0); every companion equals 13.06's apart from
    `candidate_evaluation_version` and `candidates[].joint`, and `dependencies.jsonl` is byte
    equal. No joint recommendation is picked. AC11: the linter set is tried as
    `shared_residual`, `none-available`, `peer_incompatible` (3 trials): `eslint` 9.x is
    deprecated, and `eslint` 10 needs `eslint-config-next` 16, which is not among its three
    versions and needs `typescript` below 6.1. NodeGoat: the `cookie` set (`csurf`, `express`,
    `express-session`) has `no_trial_release` (`csurf` has none); `fsevents` and `braces` give
    `forever` with `nodemon`, `no_added_coverage` on the live bundle and `no_trial_release` on
    the saved ones (their projections stopped); `qs` 6.5.2 is reached by four declarations and
    forms no set. The added wall time is about 2 s on live NodeGoat and 1 s on vuln-nextjs.
- 2026-12-09, independent review of the pull request (2 rocks, 4 pebbles, 4 sand, 3 questions).
  Each fix has a test that failed on the reviewed head (b32fc664) before it.
  - R1: a successful joint entry that leaves nothing in its members' subtrees wrote
    `"remaining": null`, which the schema rejects. Its arrays are now always lists
    (`successful`, `coverage`); `checkCompanionSchema` validates the companion of the AC1, AC2,
    AC6 and new cases against the remediation schema (`TestJointPeerLink` failed).
  - R2: a member's picked single without a targeted action at the member (a child refresh)
    stayed in the plan beside the joint move. A pick now supersedes every picked single of a
    member not at its own target, as the trial left it out (`leftOut`, `joint_select.go`);
    Selection and `docs/audit/rules.md` say so. Test: `TestJointConsolidation`, case "member
    single without a move superseded" (fixture `joint/refresh-single`, the reviewer's).
  - P1: AC10's visit assertion could not fail. Visits are now summed over every graph build of
    an evaluation and over a combination's evaluations, solo checks included (`jointWork`,
    `passes`); `TestJointWorkBudget` has a succeeding set, asserts the bound stated in Selection
    (a build within `recommendationBudget`, an evaluation within three builds, a combination
    within one evaluation per member plus one), and shows that an allowance just below the
    measured build is reported.
  - P2: `TestJointConsolidationPicks` runs two joint picks in one project end to end, and a
    joint whose target differs from an earlier joint pick's, listed under `plan.conflicts`, not
    picked, its actions absent.
  - P3: AC7 compares with 13.06 itself: `joint/before/` holds the `ProjectCandidates` the
    audit-13-06-projection evaluator (99afae2b) wrote for `projection/drops-child` and
    `joint/projected-beside`, and `TestJointAbsentWhenUnneeded` asserts byte equality.
  - P4: the `projectedMember` change now applies only when the combined graph holds joint
    members (`peerProviders`), as `movedPeer` does; AC1 still passes, because its trial holds
    both members. `TestJointProjectedBesideUnchanged` (fixture `joint/projected-beside`: a
    projected pick beside an evidenced pick that both reach `oldcore`) failed: 07 had covered
    `oldcore` without a joint pick, 13.06 keeps it `separate_controller`. It now equals 13.06
    with the joint pass off, and Audit 11's reconciliation before the joint pass equals 13.06's
    plan; with the pass on, the two controllers are picked together.
  - S1: `suppressedRow` no longer counts a copy on a member that does not reach it; such a copy
    is left with `own_action_removed` (it has no step of its own to route it), recorded in the
    digest text (`TestDigestJointSuppressedUnreached`).
  - S2: a picked joint with no member row is not shown and leaves its copies to the ordinary
    placement; no nil row reaches `clear` (`TestDigestJointWithoutMemberRows` panicked).
  - S3: AC5 also asserts that the pass's source answered no lookup on its fixture
    (`planSearch.jointMisses`).
  - S4: a lookup the pass answers is kept in no memo (`answersFromMemo`: release snapshots,
    projection snapshots and archives); `TestJointMissNotMemoized`.
  - Q2 (fixed): after the final reconciliation a pick none of whose copies the plan covers is
    dropped and the plan built again (`supportedPlan`); a kept pick's `covered` and `added` are
    those the plan covers. No fixture reaches the drop; `TestJointConsolidationPicks` checks the
    agreement.
  - Open for the owner, Q1: a `peer_link` joint whose not-found member is removed. The other
    member's target may peer on the removed package, and npm 7 and later install missing peers,
    which could bring the package back at a version nobody judged. The digest suppresses the
    joint display and keeps the other members' rows; whether such a pick should be suppressed in
    the plan as well is not decided.
  - Open for the owner, Q3: the linter set stays `none-available`, `peer_incompatible` on all
    three vuln-nextjs bundles. `eslint` 9.x is deprecated, and `eslint` 10 needs
    `eslint-config-next` 16, which is not among that member's three trial versions and needs
    `typescript` below 6.1. Widening the version list, or accepting a deprecated release in a
    joint move, is an owner decision.
  - Measured again with the rebuilt binary: the eight bundles' digest rows, `dependencies.jsonl`
    and companions equal those before the review.
