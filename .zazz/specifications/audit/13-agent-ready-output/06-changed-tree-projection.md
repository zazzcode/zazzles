# Audit 13.06 — Changed dependency tree projection

**Drafted:** 2026-12-07; revised 2026-12-08 after the fourth review. **Branch:**
`audit-13-06-projection`, on `audit-11-residual-routes`. **Size:** large.
**Evaluator change:** yes, the next free evaluator number (7 when Audit 11 has taken 6).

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
  `expectedChild` in `recommendation_after.go`; `ExplainControllerTrial` in `explain.go`;
  `VersionPolicy`; `Release` and `CandidateSource` in `candidate_types.go`; and
  `candidateEvidence.Releases` in `audit/cli/candidate_evidence.go`.

**Evidence.** On NodeGoat, 269 of 707 controller release trials were `unknown`; 246 were held
with `changed_dependency_route`. The newest stable release was `unknown` for 10 of 29
controllers (nine have no stable target trial). Those controllers reach 78 of the 148 left
copies in companion terms (`plan.remaining`), 51 only through them; in digest terms they reach
16 of 74 left copies. For one test tool, 47 releases were evaluated and every one was `unknown`
(its 48th trial, the current declarations, is `candidate-found`), although the captured metadata shows a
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
| `audit/internal/facts/recommendation_routes.go` | Modified | Call the resolver where `changed_dependency_route` is returned today for non-peer edges in controller trials |
| `audit/internal/facts/recommendations.go`, `recommendation_plan.go` | Modified | Projection trials per release line; selection; `Recommendation.Projection` |
| `audit/internal/facts/explain.go` | Modified | `ExplainControllerTrial` uses the same resolver, bounds and memo |
| `audit/internal/facts/recommendation_reconcile.go` | Modified | Audit 11's consolidated graph takes a selected projection's memoized package set as the changed subtree (section 9) |
| `audit/internal/facts/recommendation_types.go` | Modified | New fields below; the `RecommendationCopy.Becomes` comment |
| `audit/cli/candidate_evidence.go`, `audit/internal/freshness/candidates.go` | Modified | Separate projection lookup allowance for packages outside the lock; saved projection stops; reason codes |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/internal/digest/records.go`, `alternatives.go`, `classes.go` | Modified | Use projected coverage; note codes `projected_tree` and `introduces_affected`; projected `within-line` and `full-coverage` alternatives |
| `audit/schema/zazzles.audit.remediation.v1.schema.json`, `zazzles.audit.dependency.v1.schema.json`, `zazzles.audit.candidate-inputs.v1.schema.json` and `docs/audit/schema/` copies | Modified | New optional fields, including the saved projection stops |
| `docs/audit/rules.md`, `docs/audit/findings-schema.md` | Modified | The projection rule, its limits and fields |
| `audit/cli/saved_digest_test.go`, `saved_bundles_test.go`, `query_more_test.go` (`TestSavedBundleQueries`) | Modified | NodeGoat and vuln-nextjs cases run with `--reevaluate`; vulnerable-node stays legacy because it cannot be re-evaluated; changed expected figures are recorded in section 13 |
| `audit/testdata/recommendations/projection/` | New | Synthetic graphs and metadata |

### What is projected

For each controller (declared dependency with affected copies beneath it), after the existing
search, the evaluator projects these releases when their trial's `held` includes
`changed_dependency_route`, `child_routes_unverified` or `requires_resolution`, whatever its
status:

1. the newest eligible stable release of the installed version line;
2. the newest eligible stable release of each of the nearest later breaking lines, at most 3,
   nearest first;
3. the newest eligible stable release of the newest line, when it is not already in 2;
4. the lowest release named as a `minimum` alternative, when it is not one of the above.

A release whose trial is held only by a peer edge it cannot route is not projected.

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
   and counted against the projection lookup allowance. A projected package is `Public` when
   the project's registry check found only the public registry (Audit 10 default-registry
   provenance).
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
| `projection_metadata_incomplete` | A needed packument is missing, incomplete, over the projection lookup allowance or the byte allowance, or not available offline (`--offline` still reads the shared cache, index decision 37) |
| `projection_opaque_dependency` | A dependency resolves to a git, URL, path or non-public source |
| `projection_selector_unknown` | A selector the matcher cannot evaluate |
| `projection_conflict` | Single-version ecosystems: no one version satisfies every selector |
| `projection_peer_unresolved` | Step 5 |

`changed_dependency_route` remains in controller trials only for peer edges of the trial stage
that precede projection and for evaluator versions before this one. The per-copy assessment
path (`assessments[]`, `audit query release`) is unchanged.

### Outcome of a projection

A copy with `bundled: true` is evaluated as today: `verified_archive` when its owner is moved
and the archive is verified, else `bundle_unverified`. The table below applies to other copies.
Specification 08 replaces this rule.

For each affected copy the controller reaches in the locked graph: a copy the projected tree
keeps at its location, because the release or a package it resolves afresh reuses it, is judged
by the member rule on the selector that reuses it; on a plan's combined graph a copy other
declared dependencies still select is judged on their selectors. The table applies to the
other copies:

| Outcome | Condition | Reason on the covered or remaining entry |
| --- | --- | --- |
| Cleared, removed | No package of that name is in the projected tree, and no other declared dependency reaches the copy in the locked graph | `removed_by_target` |
| Cleared, replaced | The projected tree holds that name only at versions the captured advisories do not affect, and no other declared dependency reaches the old copy | `replaced_by_target`, with `target` set to the projected version; `becomes` is set only when that version is a reused locked copy, and then names its locked location |
| Still reached elsewhere | Another declared dependency reaches the copy | Remaining, `separate_controller` |
| Still affected | The projected tree holds an affected version of that name | Remaining, `projected_affected`, with `target` set to that version |

`introduces[]` lists every (name, version) the projected tree installs afresh (not a reused
locked copy) that captured advisories affect, with the advisory IDs, whether or not the same
version is locked elsewhere: a fresh resolution is a new install. Advisory coverage for a
package fetched only for projection uses the same OSV package capture as other candidates; when
that capture is incomplete the projection's `advisory_scope` is `partial`, and the rule under
Selection applies. Otherwise it is `complete-for-snapshot`, the value the evaluator already
writes (`advisory_scope` takes only `complete-for-snapshot` and `partial`).

### Selection

A projected release becomes the controller's recommendation when it is `candidate-found` and:

- no evidenced non-projected target exists, or the projected target clears strictly more copies
  than the evidenced one and its breaking distance is not greater than the evidenced target's;
  and
- it introduces no affected package version; and
- among projected candidates, the lowest breaking distance wins, then the most copies cleared,
  then the highest version on that line.

A projected release across a breaking boundary that clears more than the selected target but is
not selected is recorded as the `full_coverage` alternative with its cleared count. A projected
release across a breaking boundary the evidenced target does not cross is never selected over
it: Audit 10's highest compatible target stays an owner decision, and the planner can still
take the alternative. The nearest line that clears is selected; the newest line becomes the
`full_coverage` alternative when it clears more. A projected
release that introduces affected versions is never selected and is recorded as an alternative
with reason `introduces_affected`.

A projection whose `advisory_scope` is `partial` is never selected and never counts copies as
cleared, because "introduces no affected version" cannot be known; it is recorded as an
alternative with reason `advisory_scope_partial`.

The coordinated non-projected search also MUST hold a changed-parent trial that leaves an
affected child in place while its new selector resolves to a different affected version.
For npm and pnpm, evaluate the replacement edge. For Python and Composer, evaluate the
intersection of the selectors that must share one version. The held trial MUST name the
affected version and available advisory IDs and MUST receive zero clearance credit.
The digest MUST preserve the warning when a safe release is available or when another
route lists the same target. Verify this behavior with the VCX Fastify and single-version
regressions and by re-auditing a pnpm-resolved preview.

### New companion fields (`zazzles.audit.remediation/v1`, additive)

| Field | Type | Meaning |
| --- | --- | --- |
| `recommendations[].projection` | object | Present when the selected target rests on a projection: `target`, `packages` (count of projected package versions), `reused` (count of locked copies reused), `fetched` (packages looked up outside the lock), `introduces` (array of `name`, `version`, `advisory_ids`), `unmet_peers` |
| `recommendations[].evaluated[].projected` | boolean | The trial was projected |
| `recommendations[].evaluated[].remaining` | integer | Copies left by a projected trial; the copies it clears are the existing `evaluated[].covered` |
| `recommendations[].covered[].target`, `.becomes` | string | Both exist on `RecommendationCopy`. On `replaced_by_target`, `target` is the projected version; `becomes` keeps its meaning, the locked location the copy resolves to, and is set only when the replacement is a reused locked copy. The `Becomes` code comment and `findings-schema.md` say today that it names a copy that is still affected; both are updated, because here it is set on a covered copy whose replacement is clean |
| `candidates[].reasons[]` | strings | May include the `projection_*` codes |

### Bounds

Per projection: 2,000 expanded package versions. Per run: the existing capture keeps its 2,000
metadata lookups; projection has a separate allowance of 2,000 lookups, recorded separately in
`limits`. The 1 GiB metadata allowance and the 256 MiB candidate-evidence cap are unchanged; the
cap applies to the uncompressed inputs. At most 6 projections per controller.

Projections are memoized per (controller, release) within a run, so a later pass that needs the
same projection reads it and fetches nothing.

| Bound | Default | When reached |
| --- | --- | --- |
| Expanded package versions per projection | 2,000 | That projection stops with `projection_limit` |
| Projections per controller | 6 | Further releases are not projected |
| Registry and advisory lookups per run for projection | 2,000, separate from the existing capture's 2,000 | Trials that need more stop with `projection_metadata_incomplete`; the count is named in `limits`, separately from the capture allowance |
| Concurrent projection fetches | 4, through the shared client of [01](01-shared-cache-and-timings.md); prefetch only | n/a |
| Wall time of projection fetches per run | 120 s | Remaining projections stop with `projection_limit`; `limits` names `projection_time` |

Fetch order and allowance accounting follow the evaluator's deterministic work order.
Concurrency only prefetches into the shared cache (as 01's prefetch, its AC13). Each projection
stop (reason, the package that triggered it) is saved in `raw/remediation-inputs.json.gz`:
`zazzles.audit.candidate-inputs/v1` gains an optional field, and replay reads it.

The phase is recorded as `timings.phases[]` entry `projection`. The wall-time bound uses the
injected clock (`Env.Now`), so tests reach it without sleeping. Because it depends on network
speed, a run that reaches it is not reproducible by a second live run; raw replay reproduces it
exactly, since replay reads the saved inputs and the saved stop reasons. A run
that reaches the lookup allowance records `projection_metadata_incomplete` for the trials that
needed more and names the count in `limits`.

### Digest effects

- A controller whose recommendation rests on a projection gets its class from the ladder as
  before. `basis` is `plan` when the projection has no unmet peer and its `advisory_scope` is
  `complete-for-snapshot`; otherwise `step`. The record carries the note code `projected_tree`. This is the one rule for
  `basis` on projected recommendations, in this file and in the initiative plan.
- `clears` includes `removed_by_target` and `replaced_by_target` copies. `leaves` keeps 03's
  meaning: the affected copies reachable from the subject that no row of the digest clears,
  final and independent of row order; a projection changes which copies are cleared, not what
  `leaves` means.
- `alternatives[]` gains the projected entries with their `clears`: the newest release of the
  installed line as `within-line` and the newest release of a later line as `full-coverage`.
  A projected release recorded with reason `introduces_affected` or `advisory_scope_partial`
  keeps that code as the alternative's `reason`; a projected minimum keeps the kind `minimum`.
  A projected alternative's `clears` and `leaves` come from `ExplainControllerTrial`, which
  replays the projected trial exactly when `evaluated[].projected` records it, with the same
  resolver. When more than 3 alternatives exist, an alternative that introduces an affected
  version or has partial advisory scope ranks after every clean alternative, because a planner
  can act only on a clean one; inside each group they are kept in this order: within-line,
  then the projected full-coverage, then minimum. A step full-coverage (03
  `higher_step_available`) that duplicates a projected target is dropped, and of two
  full-coverage alternatives that clear as many copies, one of them projected, the nearer line
  stays. A row without its own action that lists projected alternatives also lists its
  recommendation's own minimum and full-coverage alternatives.
- A record carries the note code `introduces_affected` when one of its listed alternatives has
  that reason.
- A projection with unmet peers sets the flag `peers`.
- This specification adds the note codes `projected_tree` and `introduces_affected` and the
  alternative reasons `introduces_affected` and `advisory_scope_partial`; it extends every
  record kind's `notes` enum, in `audit/schema/` and its `docs/audit/schema/` copy, in the same
  pull request, as 03's closed-list rule requires.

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
   one advisory for another without the planner seeing it in `introduces`.
4. **Unknown stays unknown, with a specific reason.** The six reasons tell the planner which one
   what-if preview would settle the question.
5. **Evidenced targets keep priority.** Audit 10's "evidenced routes first" is unchanged.
   Amended by the owner on 2026-12-09: "when the chosen evidenced route crosses a breaking
   boundary and the in-place refresh was only held as unverified, run the resolution pass too and
   prefer the refresh if it clears. The major stays as an alternative." An evidenced plan that
   needs no resolution still wins over a resolved plan of the same kind; the exception is a
   breaking evidenced plan against a verified in-range refresh that covers every copy it covers.

## 6. Acceptance criteria

"CI" means the test runs in CI with synthetic fixtures. "Lead" means run by the lead with
`ZAZZLES_AUDIT_SAVED_BUNDLES` set; those tests are skipped without it because the bundles are
not in the repository.

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A controller whose later line drops an affected child and adds a clean replacement: the trial is `candidate-found`, the child is covered `removed_by_target`, the recommendation carries `projection`, and no `changed_dependency_route` remains for it. | CI: `TestProjectionDropsChild` in `audit/internal/facts` (fixture `projection/drops-child`) |
| AC2 | A later line that keeps the child's name at a clean version: covered `replaced_by_target` with `target` set to the projected version and no `becomes`; the same with the clean version reused from a locked copy: `becomes` names that copy's locked location; at an affected version: remaining `projected_affected`; a projection with complete advisory capture has `advisory_scope: complete-for-snapshot`. | CI: `TestProjectionReplacesChild` in `audit/internal/facts` (table) |
| AC3 | A copy another declared dependency also reaches stays remaining with `separate_controller` even when the projected tree drops it; a `bundled: true` copy under the controller keeps today's `verified_archive` or `bundle_unverified` outcome. | CI: `TestProjectionSharedCopyStays` in `audit/internal/facts` |
| AC4 | Reuse: a locked copy that the new selector admits and that is in scope is reused and not re-resolved to a newer release; one the selector excludes is resolved to the highest admitted eligible release. Checked for npm, pnpm and Composer policies. | CI: `TestProjectionReusesLockedCopies` in `audit/internal/facts` (table over policy) |
| AC5 | A projection that introduces an affected package version is not selected, appears as an alternative with `introduces_affected`, and lists the version and advisory IDs; a projection with partial advisory scope is not selected, clears nothing and is an alternative with `advisory_scope_partial`. | CI: `TestProjectionIntroducesAffected`, `TestProjectionPartialAdvisoryScope` in `audit/internal/facts` |
| AC6 | Each stop reason is produced by its cause and leaves the trial `unknown` with that reason in `held`; no copy is claimed clear. | CI: `TestProjectionStops` in `audit/internal/facts` (one row per reason) |
| AC7 | Selection: an evidenced non-projected target is kept when the projection clears no more; the projected target replaces it when it clears strictly more without introducing; a breaking projection that clears more than a selected compatible target is the `full_coverage` alternative with its count. | CI: `TestProjectionSelection` in `audit/internal/facts` (table) |
| AC8 | Unsatisfied peers of projected packages are listed and do not hold; a peer whose provider is itself changed holds with `projection_peer_unresolved`. | CI: `TestProjectionPeers` in `audit/internal/facts` |
| AC9 | Deterministic and replayable: two runs give identical companions; `ingest --raw` of the new bundle is byte-exact, including a bundle whose live run stopped projections at the lookup allowance or the time bound (replay reads the saved stops); a bundle from the previous evaluator is rejected without `--reevaluate` and accepted with it. | CI: `TestProjectionRawReplay` in `audit/cli` |
| AC10 | Bounds: a synthetic controller with a 3,000-version tree stops with `projection_limit`; a run needing more than the projection lookup allowance records that limit separately in `limits`, and the existing capture still has its own 2,000 lookups; with the injected clock advanced past 120 s the remaining projections stop and `limits` names `projection_time`; never more than 4 fetches are in flight; projection with 4 workers equals projection with 1; a repeated projection of one (controller, release) fetches nothing; the package passes under the race detector. | CI: `TestProjectionBounds` in `audit/internal/facts` (table; counting source double, fake clock); `go test -race -count=1 ./audit/internal/facts/...`; measured evaluation time on the synthetic large graph is recorded, not asserted |
| AC11 | Digest: the controller of AC1 shows the projected target, `clears` including the removed copy, note `projected_tree`, and `basis: plan`; the same controller with an unmet peer is `basis: step`; a controller whose projected alternative introduces an affected version carries the note `introduces_affected` and that alternative the reason `introduces_affected`; with more than 3 alternatives, within-line, projected full-coverage and minimum are kept in that order and a duplicate step full-coverage is dropped; a projected alternative's `leaves` comes from the projected trial; both note codes validate against the extended schema enum; each row's `leaves` equals its subject's copies in `## Left open`; totals balance. | CI: `TestDigestProjectedController` in `audit/internal/digest` |
| AC12 | Saved NodeGoat bundle, re-evaluated offline. Baseline: the same bundle re-evaluated by the Audit 11 evaluator. Every trial that was projected no longer holds `changed_dependency_route`; releases outside the projection list keep it; a release held only by a peer it cannot route is not projected. The count per new reason and the number of projected trials that reached `candidate-found` or `none-available` are recorded. For controllers whose selected target is unchanged, the covered set contains the baseline's. | Lead: `TestSavedBundleProjection` in `audit/cli`; results in the run log |
| AC13 | A residual beneath a selected projected controller gets steps judged on the projected tree: Audit 11's consolidated graph takes that projection's memoized package set as the changed subtree, and no `consolidated_graph_unknown` hold arises from it. | CI: `TestProjectionConsolidatedResidual` in `audit/internal/facts` |
| AC14 | The saved-bundle tests pass on this evaluator: NodeGoat and vuln-nextjs run with `--reevaluate`, vulnerable-node stays legacy, and every changed expected figure is recorded in section 13. | Lead: `TestSavedBundleDigests`, `TestSavedBundleBudgets` and `TestSavedBundleQueries` in `audit/cli` |

AC12 cannot show the full effect offline: the saved inputs hold only the 259 packages captured
before projection existed, so trees that need other packuments stop with
`projection_metadata_incomplete`. Direct dependencies captured of total on the newest lines:
`cypress@16.5.0` 10 of 38, `nodemon@3.1.14` 6 of 10, `forever@4.0.3` 6 of 14, `mongodb@7.10.0`
1 of 3, `grunt@1.6.3` 11 of 13. The full measure is a fresh keyed NodeGoat run by the lead after
this pull request, compared with the Audit 11 baseline in digest terms (affected, cleared, left).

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
residual rules, except that where a selected recommendation rests on a projection, the
consolidated graph takes that projection's memoized package set as the changed subtree (AC13);
ecosystem adapters' parsing; the read-only boundary; the digest
contract's classes and columns; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC1 as a failing test. Build the resolver against the `CandidateSource` interface so
it is testable without the client. Then outcomes, stops, selection, companion fields, the
digest, bounds and replay. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC11 and AC13 pass in CI; AC12 and AC14 run by the lead, or reported as not run.
- [ ] Every record kind's `notes` enum, in `audit/schema/` and its `docs/audit/schema/` copy,
      gains `projected_tree` and `introduces_affected` in the same pull request.
- [ ] `docs/audit/rules.md` explains the projection as what Audit does, what is recommended
      and why, in the same pull request.
- [ ] Regenerated goldens are explained.
- [ ] The objection-3 measurement (index section 14) follows this pull request: the lead runs it
      as the first act of 07, on a fresh keyed NodeGoat run and lock-only previews in a
      disposable copy.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Raise the projection lookup allowance beyond 2,000 if NodeGoat needs it? | Project owner | No; record the limit and report the count |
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
- 2026-12-08, fourth review (independent read against the code as built and the replayed
  bundles): V13 applied — section 9 lets Audit 11's consolidated graph take a selected
  projection's memoized package set as the changed subtree; AC13 added; V14 — bundled copies
  keep today's rule ahead of the outcome table until 08; V15 — the trigger is any of the three
  held codes, whatever the status; V16 — evidence corrected to 78 of 148 (51 only through them),
  16 of 74 in digest terms, 47 releases; V17 — AC12 uses the Audit 11 evaluator as baseline,
  records counts per reason and projected outcomes, and the full measure is a fresh keyed
  NodeGoat run by the lead; V18 — deterministic work order, concurrency only prefetches,
  projection stops saved in the candidate inputs (schema in scope), AC9 and AC10 extended; V19
  — a separate projection allowance of 2,000 lookups, the existing capture unchanged; V20 — the
  "incompletely resolved" clause deleted, `basis` rule restated, AC11 corrected; V21 —
  `explain.go` in scope, alternative precedence stated; V22 — the installed line; V23 — digest
  files `records.go`, `alternatives.go`, `classes.go`, the per-copy assessment path unchanged;
  V24 — only `evaluated[].remaining` is new, the `becomes` comment and schema documentation
  updated; V25 — header base `audit-11-residual-routes`, the objection-3 run follows this pull
  request; V26 — `Public` for projected packages, offline wording; V27 — "planner" in decision
  3; V28 — every record kind's `notes` enum; V8/V76 — saved-bundle tests in scope with
  `--reevaluate`, AC14 added. Header carries the evaluator number and drops the state field;
  every criterion names its test, package and runner.

- 2026-12-08, implementation (evaluator 7). Where a rule could not be implemented as written,
  the nearest correct behaviour was built and is recorded here.
  - Projection runs after the search (`projectReleases`,
    `audit/internal/facts/projection_trial.go:158`) on the releases listed under "What is
    projected", not inside every trial; `releaseEdges` (`recommendation_routes.go:109`) routes a
    projected release through the memoized projection. The projected trial replaces the
    release's `evaluated[]` entry.
  - AC12's first clause was reworded by the lead to what holds: every projected trial no longer
    holds `changed_dependency_route`; a release outside the projection list keeps it; a release
    held only by a peer it cannot route (`peerRouteHeld`) is not projected. Saved NodeGoat keeps
    226 such trials (246 at evaluator 6).
  - Outcome table: a copy the projected tree keeps at its location through a reused locked
    route is judged by the member rule on that route, before `separate_controller`
    (`projectedMember`, `projection_trial.go:69`); the table applies to copies the tree no longer
    reaches. Without this, shared copies that a child refresh clears today were reported
    `separate_controller` (NodeGoat `nodemon` 1.19.4: 4 instead of 13).
  - Reuse: npm reuses the nearest admitted copy along the enclosing `node_modules` scopes; a
    graph whose locations are not install paths reuses an admitted copy reachable from the
    controller, as pnpm (`projectionReuse`, `projection.go:215`). Single-version ecosystems do
    not backtrack: a later selector the chosen version does not admit stops with
    `projection_conflict`. An npm selector no captured release admits stops with
    `projection_metadata_incomplete` (`projection.go:482`).
  - Bounds: one projection lookup is a packument with its OSV advisory query. The wall time is
    measured from the first projection lookup on the run's clock and stops only lookups that
    need a fetch; a projection answerable from captured packages continues. Packages outside
    the lock that the one-level resolution search reads keep going through the capture, as
    before; the projection reads them from the search's cache. The limits are recorded in
    `candidates[].limits` (`projection_lookups`, `projection_time`) with the count
    `candidates[].projection_lookups`, not in the run-level `limits`. Stops are saved per package
    in the candidate inputs (`projection_stops`), read back by
    `audit/cli/candidate_evidence.go:171`. Prefetch warms npm packuments and OSV advisory
    pages (below).
  - `ExplainControllerTrial` projects the newest release of the installed line, of one of the
    three nearest later lines or of the newest line when its trial holds a trigger; it does not
    know the minimum alternative, so a projected minimum's alternative `leaves` comes from the
    unprojected trial.
  - Lead decision after the first pass: a projected target replaces an evidenced one only when
    it also crosses no more breaking boundaries (Selection). On vuln-nextjs the first pass had
    moved `next` 15.0.4 from 15.5.29 to 16.5.1; it now stays at 15.5.29 with 16.5.1 as the
    projected `full_coverage` alternative.
  - Lead decision after the fresh keyed NodeGoat run: the list projects the three nearest later
    lines and the newest line, not the four newest lines, so a controller five lines behind
    (`mongodb` 2.2.36) is not moved five majors when a nearer line clears.
  - Lead decision after the same run: on a plan's combined graph a copy the projection drops but
    other declared dependencies still select is judged by the member rule on their selectors
    (`consolidated`, `projectedMember`), not `separate_controller`. Fresh NodeGoat had lost the
    refresh of `semver` 5.6.0 (`node_modules/semver`) when `mongodb` rested on a projection.
  - Projected packages' OSV advisory first pages are warmed through the same four prefetch
    workers as packuments (`CandidateClient.WarmAdvisories`): the warm writes only the shared
    cache, and the deterministic read charges the stored size as a fetch would, so accounting
    and replay are unchanged. It does nothing with the cache disabled or offline.
  - A package locked only as copies vendored inside other packages (NodeGoat `path-parse`, inside
    `nyc`) is resolved from the controller's registry, not held as
    `projection_opaque_dependency`; the fresh NodeGoat run had stopped `grunt` 1.6.3 and
    `grunt-cli` 1.5.0 on it.
  - AC12 (saved NodeGoat, offline): 707 trials; 24 projected (21 `unknown`, 3
    `candidate-found`, 0 `none-available`); `projection_metadata_incomplete` 20; no other
    `projection_*` reason; 226 trials keep `changed_dependency_route`; no target changed and
    every covered set equals the baseline's.
  - AC14: no saved-bundle figure changes. vuln-nextjs keeps 10 cleared and 1 left: both `next`
    rows keep 15.5.29 with the projected 16.5.1 (3 cleared) as `full_coverage` alternative.
- 2026-12-09, independent review of the pull request (3 rocks, 4 pebbles, 6 sand). Each
  finding has a regression test that failed on the reviewed head (e63f2611) before its fix.
  - R1: `ExplainControllerTrial` decided whether to project from the held codes of its own
    resolved retry, so a release the evaluator projected was explained by an unprojected trial
    and the digest overstated projected alternatives (saved and live NodeGoat `nodemon` 1.19.4
    clears 18 against 13 recorded; live `cypress` 3.8.3, 6 against 2). It now takes the
    release's `evaluated[].projected` flag, which the digest reads from the companion
    (`recordedProjection`), and replays the projected trial exactly then. Tests:
    `TestExplainControllerTrialFollowsRecord`, and `TestSavedBundleProjection` now checks every
    projected alternative's `clears` against the recorded trial.
  - R2: a projected minimum alternative that could not be selected became `within_line`. It
    keeps `minimum` (`TestProjectionMinimumAlternativeKeepsKind`; live `express` 4.20.0).
  - R3 (lead decision: fix): `introduces` skipped a version whenever any locked copy anywhere
    had it. It now lists every version the projected tree installs afresh, so such a projection
    is never selected (`TestProjectionIntroducesFreshCopyOfLockedVersion`); the rule text above,
    `docs/audit` and the schema say "installed afresh (not a reused locked copy)".
  - P1: `PrefetchProjection` fetched packages whose lookups the allowance or the wall time had
    already stopped. It returns once `ProjectionAllowance.Spent()` (a non-charging check) is
    true or the package's lookup is stopped (`TestProjectionPrefetchRespectsAllowance`,
    `TestProjectionAllowanceSpent`).
  - P2: a Composer selector of a package the new release drops counted towards the single
    version, giving a false `projection_conflict`. Only selectors of dependents outside the
    controller's locked subtree, or of copies the projection keeps, count
    (`TestProjectionComposerDroppedSelector`).
  - P3: the skip of a release's `Bundled` names is tested (`TestProjectionSkipsBundledDependencies`);
    the explain path is covered by R1's tests.
  - P4: `resolveProjection` is split into a `projector` with `enqueue`, `resolve` and
    `resolveFresh`, each below 60 lines.
  - Sand: specification citations removed from production comments. Of two full-coverage
    alternatives that clear as many copies, one of them projected, the nearer line stays (live
    vuln-nextjs `next` keeps 16.4.6, drops 16.5.1). The `introduces_affected` note appears only
    on a record listing such an alternative (live NodeGoat `express` loses the note). Lead
    decision on the cap: unusable alternatives (`introduces_affected`,
    `advisory_scope_partial`) rank after every clean one, and a row without its own action that
    lists projected alternatives also lists its recommendation's own (live `nodemon` keeps the
    clean minimum 1.19.2; `cypress` lists the clean minimum 4.12.0 first)
    (`TestDigestProjectedAlternativeOrder`, `TestDigestIntroducesNoteNeedsAlternative`). The
    schema text of `projection.reused` says what is counted: reused copies where a dependency
    would be resolved, their subtrees counted in `packages`. The suspicion that a copy kept
    only because a freshly resolved package reuses it gets no next steps was real: such a copy
    had no selector on the projected graph and was `projected_affected`. The reuse now records
    an edge from the controller with that package's selector, so the member rule judges the copy
    and next steps are searched (`TestProjectionCopyKeptByFreshPackage`); the AC2 case "affected
    copy reused beneath a new package" now reads `no_clearing_child_release`.
  - Follow-up on the same review (lead decision): when a release's trial is projected, every
    companion alternative for that release, `minimum` included, carries the projected trial's
    `covered`, `coverage` and reason (a projected alternative keeps its `introduces_affected` or
    `advisory_scope_partial` reason), so the companion, the digest and `evaluated[]` never give
    two figures for one release (`TestProjectionAlternativeFollowsProjectedTrial`; vuln-nextjs
    `eslint-config-next` minimum 13.5.0 now states covered 0).

- 2026-12-09, diagnosis, no code change (lead request: an npm project whose only affected copy sits
  three levels below the controller). The copy was reported with a major `parent-upgrade` although
  the candidate evidence holds a `range-refresh` group and `audit query release` says `clears`.
  Cause: `coordinatedSearch.choose` (`recommendations.go`) runs the resolution pass only when the
  evidenced pass finds no `candidate-found` plan. The controller's in-place trial needs that pass,
  because `evaluateMember` holds a refreshed child that declares dependencies with
  `child_routes_unverified` unless `resolvedChild` can check each of them against captured
  advisories; the evidenced pass found a later major that removes the route (`route_removed`), so
  the pass never ran, `evaluated[0]` stayed `unknown`, and the in-range refresh produced no
  `child-refresh` action. Depth is not the cause: a direct child is held the same way. This is
  the Audit 10 decision "evidenced routes first" and decision 5 above working as written, so it
  is not a defect. The gap is that the preference order (refresh-in-range before major) cannot
  act on a route the search did not evaluate. The saved bundle lacks the packument of the refreshed
  child's own dependency, so the resolution pass cannot be replayed offline and the outcome is
  unverified. Proposed for the owner, not implemented: run the resolution pass also when the
  selected evidenced plan crosses a breaking boundary and the in-place trial was held by
  `child_routes_unverified`, preferring its in-place plan when it clears; and a note code (schema
  change) that tells the planner the in-place refresh was held, in place of
  `no_within_line_evaluated`, which reads as if nothing on the installed line was tried.

- 2026-12-09, diagnosis and fix (lead request: an npm project whose root `package.json` has
  `"overrides": {"qs": "^6.16.0"}`, parents `express` and `body-parser` declaring `qs ~6.15.1`,
  `qs` 6.16.0 locked; planner's dry run). The digest row for `express` was `parent-led` to
  4.22.3, `Clears 1`, `npm install express@4.22.3`; in the dry run that command moved only
  `express`, the locked `qs` stayed affected, and `npm update qs` then installed 6.17.1, not the
  6.16.1 the later digests named. `audit query release qs 6.16.2` answered `range_excludes`.
  - How overrides are read. `readOverrides` (`audit/cli/copy_evidence.go`) saves each root
    `name: range` override in the copy declarations; `assessProjectCopies` and
    `recommendationNodeGraph` attach it to the locked node as `Override`, `Verified` when the
    locked version satisfies the range. A scoped, nested or `$name` override holds the
    package (`Override` with no range, never verified). `override unverified` in `coverage` is
    the reason of the first-pass candidate list (`candidateSearch.evaluate`), which holds every
    copy that carries any override; it appears in `remediation.json` and nowhere on a digest
    row. The recommendation search and the steps use the verified override only through
    `overrideChange`, which asks for `remove-override` when a target falls outside its range.
  - (a) Defect, fixed: the override was never used as a selector. Every selector check
    (`checkSelector`), the lowest-clearing search of the steps and the refresh forecast
    (`resolvesTo`) read the dependents' ranges, so `qs` 6.16.1 and 6.16.2 were excluded
    (`~6.15.1`), the copy had no `refresh` step, and the parent move to a release declaring
    `~6.16.0` was the only route that "admitted" a clearing release. Rule now (`rules.md`,
    Overrides): a verified root override replaces the dependents' ranges for its package.
    `checkSelector` admits a release the override admits; `resolvesTo` uses only the override's
    range; a release outside the override still goes through `overrideChange`. On the saved
    bundle the copy now has a `refresh` step, the plan is `npm update body-parser proxy-addr
    qs` with `resolves_to` 6.17.1, the `express` row is `refresh-in-range` cleared by the
    refresh set, `query release qs 6.16.2` says `clears`. Tests, each seen failing first:
    `TestNextStepsOverrideIsTheSelector`, `TestRefreshForecastStopsAtTheOverrideRange`,
    `TestCheckSelectorAdmitsWhatTheOverrideAdmits`.
  - (i) Defect, fixed in general: a parent release whose declaration still admits the locked
    child was named as a clearing `parent-upgrade` (`parentSteps`, `admittedClearing`), although
    the package manager keeps a locked version that satisfies every selector (Audit 10, "evidenced
    routes first"; `rules.md`, Plan and next steps). The step now skips such a release
    (`keepsLocked`); the recommendation path already names the same route as a `child-refresh`
    action. `TestParentStepNeedsTheLockedChildExcluded`. The two-command route (parent move,
    then child refresh) is not offered as a step; that is the owner's call below.
  - (ii) The refresh forecast under an override is the override's range, highest release not
    held by the release age (above). Related display fix: the digest showed a plan `child-refresh`
    at its lowest clearing target (6.16.1) although the action's `resolves_to` was higher; a
    `child-refresh` now shows what the package manager selects, as a `range-refresh` did
    (`TestDigestShowsWhatAChildRefreshResolvesTo`).
  - (iii) `query release` answered from the same `checkSelector`; fixed with (a).
  - Not changed, owner's question: whether to name "parent move, then refresh the child" as one
    step with both commands when no override or other route is cheaper, and whether the
    first-pass `override_unverified` hold should read a verified plain override as the
    recommendation layer does. An evaluator bump was not made: replaying an evaluator 9 bundle
    this change moves needs `--reevaluate`; the saved bundles of `audit-13-saved-bundles` replay
    unchanged.

- 2026-12-09, evaluator 10 and the owner's open points on the override entry above. The
  evaluation of an unchanged input now differs (a verified override selects its package; a parent
  release that keeps the locked child is not a step; a refresh forecast follows the override), so
  the evaluator moves from 9 to 10 as the bump to 9 did: `recommendationEvaluator`, the schema
  test's `currentEvaluator`, the fixture bundle (`audit/testdata/recommendations/bundle`) and the
  query goldens regenerated with `-update`. The saved bundles of `audit-13-saved-bundles` are
  evaluators 4 and 5 and are already re-evaluated by their tests, so nothing there changed.
  Open points for the owner, left as they are: (1) whether "move the parent, then refresh the
  child" becomes one step with both commands; (2) whether the first-pass candidate list's
  `override_unverified` hold should read a verified plain override as the recommendation layer
  does; (3) a refresh step can still be named for a release the parents admit but a verified
  override excludes (the recommendation asks for `remove-override` there).
- 2026-12-09, diagnosis and fixes (lead request: a second real planning run, pnpm 11 workspace
  with a root and a nested fixture manifest; the planner's gaps G1 to G5).
  - G1 and G2, defect, fixed. A plan `child-refresh` whose selectors come from a release another
    plan action installs (`mongodb` under `mongodb-memory-server-core` `~7.5.0`, whose new release
    declares `^7.9.0`; `sharp` under the nested `next` 15.0.4) was credited to the refresh set at
    position 1, though `audit query release` says `range_excludes` there; the controller rows
    showed `Clears 0` and a `parent set` row carried the intermediate the controller installs.
    The existing `moved_by` rule (Audit 11) covered only copies the reconciliation changed.
    `selectedByPlanMove` (`audit/internal/digest/place.go`) now takes a `child-refresh` or
    `intermediate-refresh` out of the sets when every selector's `from` is the location of
    another plan action with a target (not a refresh), the locked release is excluded by a
    selector, and the ranges locked today are not all known and admitting; the covering
    recommendation's controller row clears the copy. Representation chosen: the controller row's
    `Clears`, with no follow-up command and no new `needs`, because the package manager selects
    the child when the controller installs (the locked release no longer satisfies); `needs:#n`
    stays for runtime prerequisites. A refresh the locked ranges admit stays a set member. Limit:
    a child the new selector still admits would need a refresh after the move; the rule leaves
    such a refresh where it was. On the saved bundle the refresh set is `cross-spawn` and
    `dompurify` (Clears 2, Open 10), the nested `next` row clears 2, the `mongodb-memory-server`
    row 1, and no parent set row remains. Tests:
    `TestDigestCreditsAChildOnlyTheControllerMoveSelects`, `TestDigestKeepsARefreshTheLockedRangesAdmit`.
    Moved expectations: the two-controllers query fixture credited `zq-pa` (pinned `1.0.0`, alpha
    1.1.0 declares `^1.1.0`) to a refresh set; it is now cleared by `zq-alpha` (Clears 2). The
    fixture gained `zq-delta` with a child `zq-dc` its own range admits, so the refresh-set
    queries keep a real member; `TestQueryDepsBytesAndFilters`, `TestQueryDecisionSet` follow.
  - Refresh-set consistency (lead decision 2): a `child-refresh` member now shows `resolves_to`
    in the member line, the package record and the action, as a `range-refresh` did
    (`TestDigestShowsWhatAChildRefreshResolvesTo`).
  - G4, documented limit, not changed. The `minimatch` 9.0.3 copy is held by
    `@typescript-eslint/typescript-estree` 6.21.0, which `@typescript-eslint/parser` 6.21.0 pins.
    Steps name a parent release that admits a clearing child (`parentSteps`) or, one level up,
    a grandparent whose refresh installs one (`grandparentSteps`, which needs a parent release that
    declares a clearing child). Here no parent release declares a clearing `minimatch`; the copy
    leaves because a refresh of the parser makes pnpm select the locked 8.x `typescript-estree`
    that another package already holds, so no copy of the old parent remains. Audit has no step
    for removing a route that way (the route-removal logic of recommendations covers controllers
    only), so the override stays the only step. Documented in `rules.md` (steps on the planned
    graph). Proposal for the owner: a `parent-upgrade` or `refresh` step for an ancestor whose
    release makes the package manager reuse a locked copy of the parent, with `through` naming the
    reused release; the digest would need a rule for a non-declared ancestor (today a parent
    step on a package that is not declared is not chosen).
  - G5, defect, fixed. A `becomes_locked_copy` remainder carries no steps by design (its
    destination's entry does) but the digest left it with route `none`. `placePlan` now clears it
    by the row that clears its destination copy, counted in that row's `Clears` and not in its
    `Alone` (the row reaches it only after the controller's move). On the saved bundle `postcss`
    8.4.14 is cleared by the override set (Clears 4, Alone 3) and nothing is left. Limit: the
    walk does not check that the controller's row precedes the destination's. Test:
    `TestDigestClearsACopyThatBecomesAClearedLockedCopy`.
  - G3, documented limit. Usage is scanned once per project from the workspace root, so a
    dependency one member declares matches in every member's files (`rules.md`, Usage evidence).
    Not a defect. Options for the owner: a scan per declaring manifest directory (more scans,
    exact attribution), or counting matches under the declaring member's directory first in the
    sample locations.
  - pnpm overrides. Captured: the lockfile `overrides`, `pnpm-workspace.yaml` `overrides` and each
    member's `pnpm.overrides`; modelled: none. The whole project was held
    (`overrides_incompletely_captured`) for any of them, so a clean run printed `Copies: partial`.
    The npm hold had been scoped to the pinned packages (Audit 10, A12); the same defect, fixed:
    `readPNPMOverrides` holds the package each key names (last name of a `parent>name` chain).
    Not applied to pnpm: the plain `name: range` model of the entry above (an extension, owner's
    call). `TestPNPMOverridesHoldOnlyThePackagesTheyPin`; the pnpm-override adapter case now
    expects a per-package hold. The historical-enrich path without the declaration check still
    holds the whole project.

- 2026-12-09, owner decisions on the open points of the entries above (evaluator stays 10, not
  merged yet).
  - In-range refresh over a breaking route (owner's wording quoted in decision 5, amended above).
    `coordinatedSearch.choose` now calls `verifiedInPlace` for an evidenced plan whose controller
    action crosses a breaking boundary (`refactorChange`, the test `refactor_required` uses) when
    `evaluated[0]` (the in-place trial) is held only by `child_routes_unverified`. It runs
    `tryController("")` with the resolution pass and `verifyFresh`, which makes a dependency of the
    refreshed child that no locked copy serves count as resolved only when its registry document
    and advisories were read (`expectedVersion`, `proposedAdvisories`) and the release the package
    manager would install is clear (`freshDependencyClear`). If that plan clears every copy the
    breaking plan covered, it is the recommendation (`child-refresh` actions with `resolves_to`;
    `evaluated[0]` replaced by its trial), and the breaking release is its `full_coverage`
    alternative (no new enum value). If it clears only some, the existing rule that the plan
    covering more wins keeps the breaking plan. The digest counts the in-place trial as an
    evaluated installed line, so `no_within_line_evaluated` is replaced by
    `no_within_line_candidate` when it found nothing. Capture: the document is read through
    `candidateEvidence.Releases`, so a live run fetches and saves it in the candidate inputs and
    `ingest --raw` replays byte for byte; a bundle without it answers `metadata_missing`, the
    verification fails and the trial keeps its hold. The earlier resolution pass (no evidenced
    plan found) keeps its looser check. Tests: `TestVerifiedInRangeRefreshBeatsABreakingRoute`,
    `TestUnverifiableInRangeRefreshKeepsTheBreakingRoute`, `TestVerifiedInRangeRefreshIsSavedAndReplays`,
    and `TestDigestAlternatives` (the in-place trial counts as evaluated). Moved: the two-controllers
    query goldens (`no_within_line_candidate` for the evaluated in-place trial). Not shown
    offline: the saved bundles hold no document for the dependencies a refreshed child brings.
  - Plain pnpm overrides are modelled as npm's are (`readPNPMOverrides`: lockfile, workspace file
    and member manifests; a name with two values, or also pinned by a scoped key, is held; parent
    edge and `name@range` keys keep the per-package hold). Tests: `TestPNPMOverridesHoldOnlyThePackagesTheyPin`
    and the `pnpm-plain-override` adapter case.
