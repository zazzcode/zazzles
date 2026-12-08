# Audit 13.06 — Changed dependency tree projection

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-06-projection`,
on `audit-13-05-query`, after Audit 11 has merged to `stage`. **Size:** large.
**Evaluator change:** yes, the next free evaluator number.

## 0. Capability

When a newer release of a controller declares a different set of dependencies, the evaluator
projects the tree that release would install from captured registry metadata and reports which
affected copies leave, which stay and which new affected package versions arrive, instead of
returning `unknown` with `changed_dependency_route`.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 4, 5 and 10.
- [Audit 10 decisions](../10-real-target-recommendations.md#decisions): evidenced routes first,
  removed copies, search insurance, highest compatible target, bounds.
- [Audit 11](../11-consolidated-residual-routes.md).
- `docs/audit/rules.md`, "How targets are chosen on real graphs".
- Code to trace, all in `audit/internal/facts`: `proposedEdges` and `evaluateMember` in
  `recommendation_routes.go` (the `changed_dependency_route` return when a changed release's
  dependency has no retained lock target and resolution is off or the edge is a peer);
  `checkChangedRoute` and `checkChangedLeaf` in `candidate_routes.go`; `resolvedMember`,
  `droppedByChanged`, `resolvedTreeDeclares`, `expectedVersion` and `expectedRelease` in
  `recommendation_plan.go`; `chooseOnce`, `tryController` and `trial` in `recommendations.go`;
  `expectedChild` in `recommendation_after.go`; `VersionPolicy`; `Release` and `CandidateSource`
  in `candidate_types.go`; and `candidateEvidence.Releases` in `audit/cli/candidate_evidence.go`.

**Evidence.** On NodeGoat, 269 of 707 controller release trials were `unknown`; 246 were held
with `changed_dependency_route`. The newest stable release was `unknown` for 10 of 29
controllers, and those controllers reach about 100 of the 148 left copies. For one test tool,
48 releases were evaluated and every one was `unknown`, although the captured metadata shows a
later line replacing a deprecated transitive package with a maintained fork. The existing
resolution mode resolves a changed dependency one level deep (`expectedVersion`) and stops when
the resolved release is not terminal.

## 2. Invariants

- Deterministic and bounded: results depend only on the graph, findings, captured metadata,
  policy and assessment time. Raw replay of a new bundle is byte-exact.
- A projection never claims a copy clear unless every route to it in the projected tree is
  evidenced as absent or as a version the captured advisories do not affect.
- A projected release is never one that captured advisories affect, that is deprecated, or that
  is younger than the effective release age.
- Existing evidenced routes win: a controller target found without projection is kept unless a
  projected target covers strictly more copies under the selection rules below.
- A projection is a forecast. Rows that rest on one keep `requires_resolution: true`, and the
  package-manager preview remains the proof.
- A projection whose advisory coverage is partial clears nothing and is never selected.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/facts/projection.go` | New | The projected-tree resolver |
| `audit/internal/facts/projection_types.go` | New | `Projection`, `ProjectedPackage`, `Introduced` |
| `audit/internal/facts/recommendation_routes.go`, `candidate_routes.go` | Modified | Call the resolver where `changed_dependency_route` is returned today for non-peer edges |
| `audit/internal/facts/recommendations.go`, `recommendation_plan.go` | Modified | Projection trials per release line; selection; `Recommendation.Projection` |
| `audit/internal/facts/recommendation_types.go` | Modified | New fields below |
| `audit/cli/candidate_evidence.go`, `audit/internal/freshness/candidates.go` | Modified | Lookup allowance for packages outside the lock; reason codes |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/internal/digest/build.go` | Modified | Use projected coverage; note codes `projected_tree` and `introduces_affected`; projected `within-line` and `full-coverage` alternatives |
| `audit/schema/zazzles.audit.remediation.v1.schema.json`, `zazzles.audit.dependency.v1.schema.json` and `docs/audit/schema/` copies | Modified | New optional fields |
| `docs/audit/rules.md`, `docs/audit/findings-schema.md` | Modified | The projection rule, its limits and fields |
| `audit/testdata/recommendations/projection/` | New | Synthetic graphs and metadata |

### What is projected

For each controller (declared dependency with affected copies beneath it), after the existing
search, the evaluator projects these releases when their trial was `unknown` with
`changed_dependency_route`, `child_routes_unverified` or `requires_resolution`:

1. the newest eligible stable release of the installed version line (the highest compatible
   target line of Audit 10);
2. the newest eligible stable release of each later breaking line, at most 4 lines, newest
   first;
3. the lowest release named as a `minimum` alternative, when it is not one of the above.

Eligible means the existing `eligibilityAt` result is `eligible` and `proposedAdvisories` does
not reject it.

### The resolver

`project(controller Node, release Release) Projection` builds the set of package versions
reachable from the controller at that release:

1. Start a work list with the release's dependencies and optional dependencies
   (`releaseDependencies`). Peers are handled in step 5.
2. For each (name, selector), after applying `s.constraint` (aliases, overrides, Composer
   replace and provide): reuse the locked copy when the package manager would. For npm and pnpm
   that is a copy of that name already reachable from the same dependent in the locked graph or
   an ancestor scope of it whose version the selector admits. For single-version ecosystems it
   is the locked version when every selector on that package, old and new, admits it.
3. Otherwise choose the highest stable release the selector admits from captured metadata that
   the policy would install (`expectedVersion` semantics, including Composer skipping
   ineligible releases). Fetching the packument of a package that is not in the lock is allowed
   and counted against the lookup allowance.
4. Recurse into the chosen version's dependencies. A (name, version) pair is expanded once. A
   reused locked copy is not expanded: its locked subtree is taken as it is.
5. Peers: a peer of a projected package is satisfied when the projected tree or the locked
   graph at the dependent's scope provides a version the peer selector admits. An unsatisfied
   required peer is listed in `unmet_peers` and does not hold the projection, as Audit 10
   decided for refreshes. An unsatisfied peer whose provider is itself a changed package holds
   the projection with `projection_peer_unresolved`.
6. Vendored packages listed in a release's `Bundled` are not expanded; they are recorded as
   vendored content of that release for specification 08.

The resolver stops with a reason, and the trial stays `unknown` with that reason in `held`, on:

| Reason | Cause |
| --- | --- |
| `projection_limit` | More than 2,000 package versions expanded for one projection, or the controller's visit allowance (`recommendationBudget`) is spent |
| `projection_metadata_incomplete` | A needed packument is missing, incomplete, over the per-run lookup or byte allowance, or the run is offline |
| `projection_opaque_dependency` | A dependency resolves to a git, URL, path or non-public source |
| `projection_selector_unknown` | A selector the matcher cannot evaluate |
| `projection_conflict` | Single-version ecosystems: no one version satisfies every selector |
| `projection_peer_unresolved` | Step 5 |

`changed_dependency_route` remains only for peer edges of the trial stage that precede
projection and for evaluator versions before this one.

### Outcome of a projection

For each affected copy the controller reaches in the locked graph:

| Outcome | Condition | Reason on the covered or remaining entry |
| --- | --- | --- |
| Cleared, removed | No package of that name is in the projected tree, and no other declared dependency reaches the copy in the locked graph | `removed_by_target` |
| Cleared, replaced | The projected tree holds that name only at versions the captured advisories do not affect, and no other declared dependency reaches the old copy | `replaced_by_target`, with `target` set to the projected version; `becomes` is set only when that version is a reused locked copy, and then names its locked location |
| Still reached elsewhere | Another declared dependency reaches the copy | Remaining, `separate_controller` |
| Still affected | The projected tree holds an affected version of that name | Remaining, `projected_affected`, with `target` set to that version |

`introduces[]` lists every (name, version) in the projected tree that is not in the locked
graph and that captured advisories affect, with the advisory IDs. Advisory coverage for a
package fetched only for projection uses the same OSV package capture as other candidates; when
that capture is incomplete the projection's `advisory_scope` is `partial`, and the rule under
Selection applies. Otherwise it is `complete-for-snapshot`, the value the evaluator already
writes (`advisory_scope` takes only `complete-for-snapshot` and `partial`).

### Selection

A projected release becomes the controller's recommendation when it is `candidate-found` and:

- no evidenced non-projected target exists, or the projected target clears strictly more copies
  than the evidenced one; and
- it introduces no affected package version; and
- among projected candidates, the lowest breaking distance wins, then the most copies cleared,
  then the highest version on that line.

A projected release across a breaking boundary that clears more than the selected target but is
not selected is recorded as the `full_coverage` alternative with its cleared count. A projected
release that introduces affected versions is never selected and is recorded as an alternative
with reason `introduces_affected`.

A projection whose `advisory_scope` is `partial` is never selected and never counts copies as
cleared, because "introduces no affected version" cannot be known; it is recorded as an
alternative with reason `advisory_scope_partial`.

### New companion fields (`zazzles.audit.remediation/v1`, additive)

| Field | Type | Meaning |
| --- | --- | --- |
| `recommendations[].projection` | object | Present when the selected target rests on a projection: `target`, `packages` (count of projected package versions), `reused` (count of locked copies reused), `fetched` (packages looked up outside the lock), `introduces` (array of `name`, `version`, `advisory_ids`), `unmet_peers` |
| `recommendations[].evaluated[].projected` | boolean | The trial was projected |
| `recommendations[].evaluated[].cleared`, `.remaining` | integer | Copies cleared and left by a projected trial |
| `recommendations[].covered[].target`, `.becomes` | string | Both exist on `RecommendationCopy`. On `replaced_by_target`, `target` is the projected version; `becomes` keeps its meaning, the locked location the copy resolves to, and is set only when the replacement is a reused locked copy |
| `candidates[].reasons[]` | strings | May include the `projection_*` codes |

### Bounds

Per projection: 2,000 expanded package versions. Per run: the existing 2,000 metadata lookups
and 1 GiB metadata allowance are raised to 4,000 lookups; the 256 MiB candidate-evidence cap is
unchanged and applies to the uncompressed inputs. At most 6 projections per controller.

Projections are memoized per (controller, release) within a run, so a later pass that needs the
same projection reads it and fetches nothing.

| Bound | Default | When reached |
| --- | --- | --- |
| Expanded package versions per projection | 2,000 | That projection stops with `projection_limit` |
| Projections per controller | 6 | Further releases are not projected |
| Registry and advisory lookups per run | 4,000 | Trials that need more stop with `projection_metadata_incomplete`; the count is named in `limits` |
| Concurrent projection fetches | 4, through the shared client of [01](01-shared-cache-and-timings.md) | n/a |
| Wall time of projection fetches per run | 120 s | Remaining projections stop with `projection_limit`; `limits` names `projection_time` |

The phase is recorded as `timings.phases[]` entry `projection`. The wall-time bound uses the
injected clock (`Env.Now`), so tests reach it without sleeping. Because it depends on network
speed, a run that reaches it is not reproducible by a second live run; raw replay reproduces it
exactly, since replay reads the saved inputs and the saved stop reasons. A run
that reaches the lookup allowance records `projection_metadata_incomplete` for the trials that
needed more and names the count in `limits`.

### Digest effects

- A controller whose recommendation rests on a projection gets its class from the ladder as
  before. `basis` is `plan` only when the projection reused or resolved every changed dependency
  from complete metadata, has no unmet peer and its `advisory_scope` is `complete-for-snapshot`;
  otherwise `step`. The record carries the note code `projected_tree`. This is the one rule for
  `basis` on projected recommendations, in this file and in the initiative plan.
- `clears` includes `removed_by_target` and `replaced_by_target` copies. `leaves` keeps 03's
  meaning: the affected copies reachable from the subject that no row of the digest clears,
  final and independent of row order; a projection changes which copies are cleared, not what
  `leaves` means.
- `alternatives[]` gains the projected entries with their `clears`: the newest release of the
  installed line as `within-line` and the newest release of a later line as `full-coverage`.
  A projected release recorded with reason `introduces_affected` or `advisory_scope_partial`
  keeps that code as the alternative's `reason`.
- A controller whose selected target was chosen over a projection that introduces affected
  versions, or whose projected alternative introduces them, carries the note code
  `introduces_affected`.
- A projection with unmet peers sets the flag `peers`.
- This specification adds the note codes `projected_tree` and `introduces_affected` and the
  alternative reasons `introduces_affected` and `advisory_scope_partial`; it extends the
  dependency schema's `notes` enum in the same pull request, as 03's closed-list rule requires.

## 4. Out of scope

- Modelling install placement (hoisting). The projection is the set of package versions, and
  which locked copies remain reached.
- Joint moves of several controllers (07) and vendored routes (08).
- Running a package manager. The preview stays with the planner.
- Projecting every release. Only the releases listed above.

## 5. Decisions

1. **Project the newest release per line, not all releases.** It answers the question a planner
   asks first and bounds metadata capture. Rejected: full resolution of every evaluated release;
   707 trials times a tree walk exceeds the lookup allowance on NodeGoat.
2. **Reuse locked copies as the package manager does.** Assuming a fresh install would report
   changes a real update does not make.
3. **Never select a projection that introduces an affected version.** The plan must not trade
   one advisory for another without the owner seeing it.
4. **Unknown stays unknown, with a specific reason.** The six reasons tell the planner which one
   what-if preview would settle the question.
5. **Evidenced targets keep priority.** Audit 10's "evidenced routes first" is unchanged.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A controller whose later line drops an affected child and adds a clean replacement: the trial is `candidate-found`, the child is covered `removed_by_target`, the recommendation carries `projection`, and no `changed_dependency_route` remains for it. | `TestProjectionDropsChild` in `audit/internal/facts` (fixture `projection/drops-child`) |
| AC2 | A later line that keeps the child's name at a clean version: covered `replaced_by_target` with `target` set to the projected version and no `becomes`; the same with the clean version reused from a locked copy: `becomes` names that copy's locked location; at an affected version: remaining `projected_affected`; a projection with complete advisory capture has `advisory_scope: complete-for-snapshot`. | `TestProjectionReplacesChild` (table) |
| AC3 | A copy another declared dependency also reaches stays remaining with `separate_controller` even when the projected tree drops it. | `TestProjectionSharedCopyStays` |
| AC4 | Reuse: a locked copy that the new selector admits and that is in scope is reused and not re-resolved to a newer release; one the selector excludes is resolved to the highest admitted eligible release. Checked for npm, pnpm and Composer policies. | `TestProjectionReusesLockedCopies` (table over policy) |
| AC5 | A projection that introduces an affected package version is not selected, appears as an alternative with `introduces_affected`, and lists the version and advisory IDs; a projection with partial advisory scope is not selected, clears nothing and is an alternative with `advisory_scope_partial`. | `TestProjectionIntroducesAffected`, `TestProjectionPartialAdvisoryScope` |
| AC6 | Each stop reason is produced by its cause and leaves the trial `unknown` with that reason in `held`; no copy is claimed clear. | `TestProjectionStops` (one row per reason) |
| AC7 | Selection: an evidenced non-projected target is kept when the projection clears no more; the projected target replaces it when it clears strictly more without introducing; a breaking projection that clears more than a selected compatible target is the `full_coverage` alternative with its count. | `TestProjectionSelection` (table) |
| AC8 | Unsatisfied peers of projected packages are listed and do not hold; a peer whose provider is itself changed holds with `projection_peer_unresolved`. | `TestProjectionPeers` |
| AC9 | Deterministic and replayable: two runs give identical companions; `ingest --raw` of the new bundle is byte-exact; a bundle from the previous evaluator is rejected without `--reevaluate` and accepted with it. | `TestProjectionRawReplay` in `audit/cli` |
| AC10 | Bounds: a synthetic controller with a 3,000-version tree stops with `projection_limit`; a run needing more than the lookup allowance records the limit; with the injected clock advanced past 120 s the remaining projections stop and `limits` names `projection_time`; never more than 4 fetches are in flight; a repeated projection of one (controller, release) fetches nothing; the package passes under the race detector. | `TestProjectionBounds` (table; counting source double, fake clock); `go test -race -count=1 ./audit/internal/facts/...`; measured evaluation time on the synthetic large graph is recorded, not asserted |
| AC11 | Digest: the controller of AC1 shows the projected target, `clears` including the removed copy, note `projected_tree`, and `basis: plan`; the same controller with an unmet peer or an incompletely resolved dependency is `basis: step`; a controller whose projected alternative introduces an affected version carries the note `introduces_affected` and that alternative the reason `introduces_affected`; both note codes validate against the extended schema enum; each row's `leaves` equals its subject's copies in `## Left open`; totals balance. | `TestDigestProjectedController` in `audit/internal/digest` |
| AC12 | Saved NodeGoat bundle, re-evaluated offline (environment variable of 02): the count of controller trials held with `changed_dependency_route` is lower than the saved 246 and every remaining hold has one of the six reasons or is a peer edge; the covered set contains the saved covered set; counts of each reason are recorded. Skipped by default because the bundles are not in the repository. | `TestSavedBundleProjection`; results in the run log |

AC12 cannot show the full effect offline: the saved inputs hold only the 259 packages captured
before projection existed, so trees that need other packuments stop with
`projection_metadata_incomplete`. The full measure is a start audit of NodeGoat by the owner in
the next iteration loop, comparing left copies with the saved 148.

## 7. Verification scenarios

1. A test runner pinned several majors back, whose current line no longer depends on a
   deprecated HTTP client: the digest shows a `major` row with the current line as target and
   the copies under it cleared.
2. A driver whose next major changes its transitive set and still leaves one affected child:
   the row shows the target, clears the rest and leaves one copy with `projected_affected`.
3. A tool whose newest line needs a packument over the byte allowance: the row keeps its
   earlier class and its record names `projection_metadata_incomplete`.

Tests use invented package names, synthetic metadata and a `CandidateSource` test double. No
test contacts a registry.

## 8. Backward compatibility and migration

- `zazzles.audit.remediation/v1`: additive fields; two new covered and remaining reason codes
  (`replaced_by_target`, `projected_affected`) and six new hold reasons.
- Evaluator number changes: saved bundles need `ingest --raw --reevaluate`. Goldens under
  `audit/testdata/recommendations/` are regenerated and the diff explained.
- Installed skills: `guides/audit-recommendations.md` already routes `removed_by_target` and
  unknown reasons generically; an unknown reason code is held as today. The framework
  restructure adds the new codes to its digest guide. No skill text changes here.

## 9. What the implementer must not change

Ranking of non-projected candidates; the release-age rule; the advisory checks; Audit 11's
residual recomputation; ecosystem adapters' parsing; the read-only boundary; the digest
contract's classes and columns; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC1 as a failing test. Build the resolver against the `CandidateSource` interface so
it is testable without the client. Then outcomes, stops, selection, companion fields, the
digest, bounds and replay. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC11 pass; AC12 measured or reported as not run.
- [ ] The dependency schema's `notes` enum gains `projected_tree` and `introduces_affected` in
      the same pull request.
- [ ] `docs/audit/rules.md` explains the projection as what Audit does, what is recommended
      and why, in the same pull request.
- [ ] Regenerated goldens are explained.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Raise the per-run lookup allowance beyond 4,000 if NodeGoat needs it? | Project owner | No; record the limit and report the count |
| Project Python and Composer controllers in this change? | Project owner | Composer yes, through `VersionPolicy`; Python lockfile projects yes; pinned requirements files no (no graph) |

## 12. Implementation prompt

Implement the projected-tree resolver and its use in controller trials from this specification.
Keep the search deterministic and bounded, never claim a copy clear without evidence, and never
select a projection that introduces an affected version. Use synthetic fixtures offline. Report
the reason counts from AC12 if the saved bundles are available.

## 13. Implementation and review change log

- 2026-12-08, second review of the 2026-12-08 additions: R2 applied (the projected alternatives
  use the kinds `within-line` and `full-coverage`; there is no `newest` kind).
- 2026-12-08, third review (independent read and bundle sampling): S42 applied — `becomes`
  keeps its code meaning, a locked location, and a replaced copy's version goes in `target`;
  `advisory_scope` uses the code's value `complete-for-snapshot`; S8 — the `introduces` note is
  named `introduces_affected` and the note-code enum extension rule is stated; S5 — `leaves`
  keeps 03's final, order-independent meaning; AC2 and AC11 extended.

No implementation changes recorded.
