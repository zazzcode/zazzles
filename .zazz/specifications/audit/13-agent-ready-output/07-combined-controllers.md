# Audit 13.07 — Combined controller evaluation

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-07-joint`,
on `audit-13-06-projection`. **Size:** medium. **Evaluator change:** yes, the next free
evaluator number.

## 0. Capability

The evaluator tries two or three controllers moved together and reports the copies that only
the combination clears or removes, as one joint recommendation the plan can select.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 4 to 7 (`action.with`, flag `joint`).
- [Specification 06](06-changed-tree-projection.md): the resolver and its outcomes.
- [Audit 11](../11-consolidated-residual-routes.md): the aggregate graph of selected actions.
  Its decision 1 rules out a second selection pass inside 11; this specification is that
  separate, later pass.
- [Audit 10 decisions](../10-real-target-recommendations.md#decisions): one plan per project,
  search insurance (a controller also tries the versions sibling controllers move to).
- Code to trace in `audit/internal/facts`: `recommend` in `recommendations.go`, which takes
  `paired` as an argument and holds it on the `coordinatedSearch` it builds (the struct field
  `paired`); `planFor(changed map[string]releaseChoice)` and
  `evaluatePlan` in `recommendation_plan.go`, which already accept several changed locations;
  `consolidatePlan`, `pickCoverage`, `actionConflicts` and `planExclusions` in
  `recommendation_consolidate.go`; `unmetPeers`.

**Evidence.** On vuln-nextjs the plan left `glob@7.2.3` and `minimatch@9.0.3` with override
steps and excluded the linter's recommendation as adding no coverage. Moving the linter and its
shared configuration package together removes three affected copies from the graph with no
override. Each controller had been evaluated alone and stopped at `recommendation_limit` and
`release_limit`. On NodeGoat, 60 of 189 affected copies have more than one path and
more than one root declaration, and two root copies are reached by 12 or 13 declared dependencies.

## 2. Invariants

- A joint recommendation is selected only when it clears at least one copy that no selection of
  single recommendations clears, and introduces no affected package version.
- Every controller in a joint recommendation moves to a release that is individually eligible
  (advisories, deprecation, release age, runtime) under the existing checks.
- Bounded: a fixed number of joint trials per project, each within the existing visit allowance.
- Single recommendations and their fields are unchanged. A consumer that ignores joint
  recommendations sees the same plan as before, minus nothing.
- Every originally affected copy stays in exactly one of the plan's covered or remaining sets.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/facts/joint.go` | New | Candidate sets, joint trials, outcome |
| `audit/internal/facts/recommendation_types.go` | Modified | `JointRecommendation`; `ConsolidatedPlan.Joint` |
| `audit/internal/facts/recommendation_consolidate.go` | Modified | Select joint recommendations after single ones; actions carry `joint` |
| `audit/internal/facts/candidates.go` | Modified | Call the joint pass; write `ProjectCandidates.Joint` |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/cli/recommendation_report.go`, `audit/internal/model/remediation.go` | Modified | Joint entries in the report view |
| `audit/internal/digest/build.go`, `markdown.go` | Modified | `action.with`, flag `joint:#n`, adjacent rows, shared `clears` attribution |
| Remediation and dependency schemas, `docs/audit/schema/` copies | Modified | New optional fields |
| `docs/audit/rules.md`, `docs/audit/findings-schema.md` | Modified | The rule and fields |
| `audit/testdata/recommendations/joint/` | New | Synthetic graphs |

### Which sets are tried

After single recommendations exist and the plan's remaining set is known (on Audit 11's
aggregate graph), build candidate sets from the remaining copies:

1. **Shared residual.** For each remaining copy reached by two or three declared dependencies,
   the set of those controllers. Copies reached by more than three are skipped.
2. **Peer link.** For each controller whose candidate or projected release has an unmet or
   blocking peer on another declared dependency (`unmet_peers`, `evaluated[].blockers`), the
   pair.
3. **Sibling target.** For each pair where one controller's release declares the other as a
   dependency (a configuration or plugin package that depends on its host), the pair.

Sets are deduplicated and ordered by: production scope first, worst band of the copies they
could clear, number of such copies descending, then controller names. At most 32 sets per
project are tried.

For each set, each controller contributes up to three versions: its selected target, the
newest eligible release of its installed line, and the newest eligible release of the next
breaking line that 06 projected successfully. The trial combinations are the Cartesian product,
capped at 9 per set, tried in order of total breaking distance ascending. A set stops at its
first combination that clears a copy singles do not.

### A joint trial

`planFor` is called with every controller of the combination in `changed`, with resolution on
and 06's resolver for changed trees. Projections of 06 are memoized per (controller, release)
within a run, and a joint trial may use only releases 06 already projected or evaluated, so the
joint pass adds combination evaluation and no fetch beyond 06's allowance. The outcome per remaining copy uses 06's outcome table,
with "another declared dependency reaches the copy" evaluated against the declared dependencies
outside the set. Peers between members of the set are checked against the members' trial
versions, not the installed ones.

A trial succeeds when it is `candidate-found`, introduces no affected version, and its covered
set contains at least one copy outside the union of the covered sets of the plan's selected
single recommendations.

### Selection

After `pickCoverage` has picked single recommendations, joint recommendations are considered in
set order. One is picked when it adds at least one newly covered copy and its targets do not
conflict with a picked action for the same package and location; a member whose single
recommendation was already picked at a lower target has that action replaced by the joint
target, and the replaced recommendation is listed in `excluded` with reason
`superseded_by_joint`. A joint recommendation that conflicts is listed under `conflicts` as
today.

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
  `added` counts copies the singles do not cover.
- `plan.joint` lists the IDs picked. Each `plan.actions[]` entry that belongs to a picked joint
  recommendation carries `joint: "<id>"`.
- `candidates[].reasons[]` may include `joint_limit` when more than 32 sets existed.

### Digest effects

- Members of a picked joint recommendation are adjacent rows in the action table, ordered by
  the earliest position any member would have had. Each has `action.with` listing the other
  members' IDs and the flag `joint:#n` naming the first member's row.
- The copies only the combination clears are counted in `clears` of the **last** member row, so
  `open_after` is correct once all members are applied. Each member's `standalone_clears` counts
  only what it clears alone; the last member's record adds `joint_clears` with the copies the
  combination adds. That row's record carries the note code
  `joint_clears_counted_here`; earlier members carry `joint_clears_counted_at_last`. This
  specification adds both note codes to the dependency schema's `notes` enum in the same pull
  request, as 03's closed-list rule requires.
- `leaves` keeps 03's meaning on every member: the affected copies reachable from the subject
  that no row of the digest clears, final and independent of row order. A copy the combination
  clears is therefore in no member's `leaves`, whichever member's `clears` counts it.
- Each member keeps its own class, target and command. No combined command is emitted.
- A dropped override: a `package` record in the override set whose copies a picked joint
  recommendation removes is not emitted.

## 4. Out of scope

- Sets larger than three controllers; global optimisation over all controllers.
- Changing how single recommendations are chosen or ranked.
- Vendored copies (08). A joint trial treats them as 06 does.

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

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Two controllers, each alone leaving a shared affected copy that their combined later releases no longer install: a joint recommendation with `origin: shared_residual` covers it as `removed_by_target`, `added` is 1, and the plan picks it. | `TestJointRemovesSharedCopy` in `audit/internal/facts` (fixture `joint/shared-copy`) |
| AC2 | A host and a configuration package linked by a peer: alone, each trial is held by the peer; together they are `candidate-found` with `origin: peer_link`. | `TestJointPeerLink` |
| AC3 | A combination that clears nothing beyond the singles is recorded `none-available` with reason `no_added_coverage` and is not picked; one that introduces an affected version is not picked and records `introduces_affected`. | `TestJointMustAddCoverage` (table) |
| AC4 | Trial order is lowest total breaking distance first and stops at the first success; a set of two compatible targets is chosen over the same set with one breaking target. | `TestJointPrefersSmallestDistance` |
| AC5 | Limits: a copy reached by four controllers creates no set; more than 32 sets records `joint_limit`; no set runs more than 9 combinations; the joint pass makes no source lookup that 06 did not already make; results are identical across runs. | `TestJointBounds` (counting source double) |
| AC6 | Consolidation: a member's lower single target is replaced and listed `superseded_by_joint`; a conflicting joint recommendation is listed under `conflicts` and not merged; every affected copy is in exactly one of covered and remaining. | `TestJointConsolidation` |
| AC7 | A companion with no joint candidates has no `joint` keys and is byte-identical to the 06 output for the same inputs apart from the evaluator number. | `TestJointAbsentWhenUnneeded` |
| AC8 | Digest: member rows are adjacent, carry `with` and `joint:#n`, the added copies are counted on the last member, no member's `leaves` contains a copy the combination clears, the notes `joint_clears_counted_here` and `joint_clears_counted_at_last` validate against the extended schema enum, the override rows for removed copies are absent, and totals balance. | `TestDigestJointRows` in `audit/internal/digest` (golden `audit/testdata/digest/joint/`) |
| AC9 | Raw replay of a new bundle is byte-exact; a non-npm fixture (Composer) with a shared controller path produces a joint recommendation through the same code. | `TestJointRawReplay`, `TestJointComposer` |
| AC10 | Bounded work: on the synthetic large graph of 02 with 32 sets, the joint pass runs at most 288 trials and spends at most the per-controller visit allowance on each; the measured time is recorded in the pull request, not asserted. | `TestJointWorkBudget` (trial and visit counters) |
| AC11 | Saved vuln-nextjs bundle, re-evaluated offline (environment variable of 02): the tried sets include the linter and its shared configuration package; the outcome and reason are recorded. Skipped by default because the bundles are not in the repository. | `TestSavedBundleJoint`; results in the run log |

AC11 records an outcome and does not require success: the saved inputs may lack packuments the
combined tree needs, in which case the reason is `projection_metadata_incomplete`. The owner's
next start audit of vuln-nextjs is the full measure: the expectation from the planning trial is
three copies removed with no override.

## 7. Verification scenarios

1. A linter and its framework configuration package that must move together: two adjacent
   `major` rows flagged `joint`, no override rows for the copies they remove.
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

- [ ] AC1 to AC10 pass; AC11 measured or reported as not run.
- [ ] The dependency schema's `notes` enum gains `joint_clears_counted_here` and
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

No implementation changes recorded.
