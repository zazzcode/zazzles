# Audit 13.08 — Controller-level routes for vendored copies

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-08-vendored`,
on `audit-13-07-joint`. **Depends on:** 03, 04, 06, 07. **Size:** medium. **Evaluator change:** yes, the next free evaluator
number.

## 0. Capability

Affected copies that ship inside another package's published artifact are grouped by the package
that vendors them and routed at the declared dependency that brings that package: a release
that drops or updates the owner, or a statement that no release does.

"Vendored" is the neutral term in the contract. For npm and pnpm it means bundled dependencies;
`bundled` and `bundle_owner` stay the field names in `remediation.json`.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 5 to 7 and 9.
- [Specification 06](06-changed-tree-projection.md), resolver step 6 and outcomes, and
  [04](04-usage-evidence-and-remove.md) for removal reachability, and
  [07](07-combined-controllers.md) for joint sets, which the `shared_owner` outcome uses.
- [08C candidate evidence](../08c-candidate-evidence.md) on archive inspection.
- Code to trace: `evaluateMember` in `audit/internal/facts/recommendation_routes.go` (the
  `bundle_unverified` return and the `checkArchive` call when the owner changes);
  `candidate_routes.go` around `bundleUpgrade`; `Copy.Bundled`, `Copy.BundleOwner`;
  `Release.Bundled`; `ArchiveSnapshot`; `audit/internal/freshness/candidate_archive.go`;
  `candidateEvidence.Inspect` in `audit/cli/candidate_evidence.go`; the reason list in
  `recommendation_next_steps.go`; the residual causes in `audit/internal/digest/build.go`.

**Evidence.** 66 of NodeGoat's 148 left copies are vendored: 38 inside one old package-manager
release, 19 inside a coverage tool, 9 inside a file-watcher binding. Each is `bundle_unverified`
with no next step. The first owner is required only by one declared task plugin whose last
release is from 2016; the third disappears when the file watcher's parent moves a major.
`--inspect-artifacts`, the only way to verify vendored contents, appears in no user document
and no skill and was off in every saved run.

## 2. Invariants

- No override or refresh is ever proposed for a vendored copy.
- A vendored copy is covered only when (a) the projected tree of a selected controller release
  no longer contains its owner, or (b) it contains the owner at a release whose vendored
  contents were verified from the published artifact and are clear.
- Without artifact verification, an owner upgrade is a route with `basis: step`, never coverage.
- Archive inspection stays opt-in, bounded by the existing limits, and offline replay uses the
  saved archive evidence.
- Every vendored affected copy appears in exactly one disposition.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/facts/vendored.go` | New | Owner groups, controller chains, route outcome |
| `audit/internal/facts/recommendation_types.go`, `candidate_types.go` | Modified | `VendoredGroup`; `ProjectCandidates.Vendored` |
| `audit/internal/facts/recommendation_routes.go`, `recommendation_next_steps.go` | Modified | Use owner outcome in `evaluateMember`; new reasons and next step |
| `audit/internal/facts/recommendation_consolidate.go` | Modified | Vendored copies covered by a picked controller action |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/internal/digest/build.go`, `markdown.go` | Modified | Vendored residual groups, class `replace` rule, notes |
| `audit/cli/run.go`, `ingest.go`, `enrich.go` | Modified | Help text of `--inspect-artifacts` |
| Remediation and dependency schemas, `docs/audit/schema/` copies | Modified | New optional fields |
| `docs/audit/rules.md`, `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | The route rule; `--inspect-artifacts` documented for the first time |
| `audit/testdata/recommendations/vendored/` | New | Synthetic graphs, metadata and archive snapshots |

### Owner groups

For each project, group affected copies with `bundled: true` by `bundle_owner` (the owner's
location; its name and version come from the graph node). For each group compute:

- `owner`: name, version, location, and the owner's own copy ID when it is itself affected;
- `controllers`: the declared dependencies whose paths reach the owner, each with the chain of
  package names from the declaration to the owner;
- `copies`: copy IDs, count and worst band.

### Route outcome per group

Evaluated for each controller of the group, using its selected target and the releases 06
projected (newest of the installed line, newest of each later line):

| Outcome | Condition | Effect |
| --- | --- | --- |
| `owner_removed` | The projected tree of the release does not contain the owner package, and no other declared dependency reaches the owner | The group's copies are covered by that controller's action with reason `vendored_owner_removed` |
| `owner_updated_verified` | The projected tree contains the owner at another version; `--inspect-artifacts` was on; the archive snapshot for that version is complete and root-verified; every vendored package in it of the names in the group is at a version the captured advisories do not affect | Covered with reason `verified_archive` (existing code) |
| `owner_updated_unverified` | The projected tree contains the owner at another version and contents are not verified | Remaining, reason `vendored_owner_update_unverified`, next step `owner-upgrade` naming the controller, its target, the owner's new version and `verify: "inspect-artifacts"` |
| `owner_kept` | Every projected release of every controller keeps the owner at its locked version | Remaining, reason `vendored_owner_kept` |
| `no_later_release` | A controller has no eligible later release at all | Remaining, reason `vendored_no_route` |
| `shared_owner` | Another declared dependency outside the evaluated controller reaches the owner | Evaluated as a joint set under 07 when the group has two or three controllers; else remaining, `vendored_owner_shared` |
| `unknown` | The controller's projections stopped | Remaining, with the projection's stop reason |

Selection: a controller release with outcome `owner_removed` counts the group's copies as
cleared in 06's selection rule ("clears strictly more"), so it can become the controller's
target. `owner_updated_unverified` does not count as cleared.

The direct-owner case is the same rule with a chain of length one: when the declared dependency
is itself the owner, its own release whose `Bundled` list no longer names the package, verified
or not as above.

### Companion fields (`zazzles.audit.remediation/v1`, additive)

```json
"vendored": [{
  "owner": {"name": "legacy-cli", "version": "3.10.10", "location": "node_modules/legacy-cli"},
  "copies": 38,
  "copy_ids": ["c-..."],
  "worst_band": "critical",
  "controllers": [{
    "manifest": "package.json", "name": "task-plugin", "chain": ["task-plugin", "legacy-cli"],
    "outcome": "no_later_release"
  }],
  "route": {"kind": "replace-controller", "controller": "task-plugin", "reason": "vendored_no_route"}
}]
```

`route.kind` is `controller-upgrade` (with `target` and `outcome`), `replace-controller` or
`none`. `copy_ids` is cut at 50 with `more`. `plan.remaining[]` entries for vendored copies
carry the new reasons, and the new `owner-upgrade` step has `action`, `package` (the
controller), `target`, `owner` (name and new version), `reason` and `verify`.

### Digest effects

- One `residual-group` record per owner group that stays open, `by: "vendored-owner"`, ID
  `res:<project dir>:vendored:<owner name>` (no version, so the ID survives an owner upgrade),
  with `group.controllers`, `group.owner`, the group's copies in `affected`, and `group.route`
  as 03's route object (`class`, `package`, `target`, `change`): class `major` or `parent-led`,
  `package` the controller, `target` the controller's target, for `owner_updated_unverified`
  (`basis: step` on the controller's row); class `replace` with `package` the controller for
  `no_later_release` and `owner_kept`. `## Left open` prints it as `<class> <package>`.
- Class of the controller follows ladder rule 2 of the
  [initiative plan](README.md#5-action-classes) exactly: a declared dependency that is the only
  controller of a group with outcome `no_later_release` or `owner_kept` gets class `replace`
  only when no release of it clears any affected copy reachable from it and its usage is not
  `not-found` (that is, `referenced`, `inconclusive` or `not-assessed`). When one of its
  releases clears other copies, that release's class applies, the vendored group stays in
  `residual[]` or its group record with route `replace`, and the record carries `partial_replace`.
  When its usage is `not-found`, rule 1 already made it `remove-unused` and the group's copies
  are cleared by that row.
- Its record carries note codes `vendored_owner_no_later_release` or `vendored_owner_kept`, and
  `ecosystem_detail.vendored_owners` lists owner, version and count (at most 20, with
  `vendored_owners_more`). This specification adds both note codes to the dependency schema's
  `notes` enum in the same pull request, as 03's closed-list rule requires.
- `leaves` keeps 03's meaning: the affected copies reachable from the subject that no row of
  the digest clears, final and independent of row order; a vendored group that stays open is
  in the `leaves` of every controller that reaches it.
- The `Left open` table shows one line per owner group, not one per copy.
- Run conditions say `Vendored contents: not inspected (--inspect-artifacts off)` or
  `inspected, n archives`.

### `--inspect-artifacts`

Behaviour is unchanged. This specification documents it in `docs/audit/README.md` and
`docs/audit/rules.md`: what it downloads (release archives of owner packages, at most 50, at
most 16 MB each and 128 MiB in total, compressed), that it verifies integrity before reading, that it executes
nothing, and that it turns `owner_updated_unverified` into a verified result. Help text becomes
"download and inspect published archives to verify vendored dependency versions".

## 4. Out of scope

- Turning archive inspection on by default.
- Proposing a replacement package. `replace` says a design decision is needed.
- Vendored code that a lockfile cannot see (for example inside a Python wheel).
- Removing or renaming `bundled`, `bundle_owner` or the `bundle_*` reason codes.

## 5. Decisions

1. **Route at the controller.** The owner cannot be changed on its own; only a release of the
   package that brings it, or removing that package, changes what ships.
2. **Owner gone is evidence; owner updated is not.** Registry metadata lists vendored names but
   not their versions, so only the published archive proves contents.
3. **Inspection stays opt-in.** Up to 50 archives and 128 MiB of compressed downloads in total
   (`candidateLimits`) is not a default for a gate audit.
   The digest tells the planner when turning it on would settle a group.
4. **`replace` for a controller with no route.** It matches the owner's decision that only
   refactor-size questions escalate: the row is flagged for a decision when it is referenced.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Vendored affected copies are grouped by owner with the controller chain; a group of 3 copies under one owner and one controller yields one `vendored` entry and, in the digest, one residual line. | `TestVendoredGroups` in `audit/internal/facts` (fixture `vendored/one-owner`) |
| AC2 | Each outcome of the table is produced by its condition (one case per row), including the direct-owner case. | `TestVendoredOutcomes` (table) |
| AC3 | `owner_removed` covers the group through the controller's picked action and can make that release the controller's target; `owner_updated_unverified` never covers and yields an `owner-upgrade` step with `verify`. | `TestVendoredCoverageRules` |
| AC4 | With a saved complete archive snapshot showing clear vendored versions, the group is covered with `verified_archive`; with an affected vendored version it stays remaining with `projected_affected`; with an incomplete snapshot it is unverified. | `TestVendoredArchiveVerification` (table, snapshot test doubles) |
| AC5 | No `override` or `refresh` step and no override-set or refresh-set member is ever produced for a vendored copy. | `TestVendoredNeverOverridden` in `audit/internal/facts` and `audit/internal/digest` |
| AC6 | Digest: a sole controller with `no_later_release`, no clearing release and usage `referenced`, `inconclusive` or `not-assessed` is class `replace` with the note code; one with a clearing bump for other copies is `bump` with `partial_replace`; with `not-found` usage it is `remove-unused` and the group's copies are in its `clears`; a two-controller group is evaluated as a joint set; the group ID has no version; `group.route` carries `class` and `package` and prints as `<class> <package>`; the two vendored note codes validate against the extended schema enum; totals balance. | `TestDigestVendoredRoutes` (golden `audit/testdata/digest/vendored/`) |
| AC7 | Raw replay is byte-exact with and without saved archive evidence; no archive is requested unless `--inspect-artifacts` is set. | `TestVendoredRawReplay`, `TestVendoredNoArchiveRequests` in `audit/cli` (transport that fails on use) |
| AC8 | `docs/audit/README.md` and `docs/audit/rules.md` describe `--inspect-artifacts`; every flag `audit run -h` lists is named in `docs/audit/`. | A new `TestFlagsDocumented` in `audit/cli/docs_test.go`, beside the existing `TestSchemaDocumented` and `TestRulesDocumented` |
| AC9 | Saved NodeGoat bundle, re-evaluated offline (environment variable of 02): the 66 vendored left copies fall into exactly 3 owner groups of 38, 19 and 9 copies; the 38-copy group's sole controller has outcome `no_later_release`; the digest's `Left open` table has 3 vendored lines. Skipped by default because the bundles are not in the repository. | `TestSavedBundleVendored`; results in the run log |

## 7. Verification scenarios

1. A task plugin with no release in years that brings an old package manager with 38 vendored
   copies, referenced from one build file: one `replace` row, one residual line.
2. The same plugin with no reference anywhere: one `remove-unused` row that clears all of them.
3. A file watcher whose next major depends on a binding that vendors nothing: the watcher's
   row is `major` and clears the vendored copies as `vendored_owner_removed`.
4. A coverage tool brought by an opaque git dependency: the group's cause stays vendored, its
   controller is flagged `opaque`, and the route is `replace`.

Synthetic fixtures with invented names; archive evidence supplied as test doubles; no network.

## 8. Backward compatibility and migration

- Additive companion fields; new reason codes (`vendored_owner_removed`,
  `vendored_owner_update_unverified`, `vendored_owner_kept`, `vendored_no_route`,
  `vendored_owner_shared`) and one new step action (`owner-upgrade`). `bundle_unverified`
  remains for groups whose controllers' projections are unknown.
- Evaluator number changes; saved bundles need `--reevaluate`.
- Installed skills: `process/02-triage.md` already has a `bundled-parent` mechanism and
  `guides/audit-recommendations.md` routes unknown steps to investigation; an `owner-upgrade`
  step is not in its step table, so the unchanged skill treats those copies as it treats
  `bundle_unverified` today. The framework restructure adds the step.

## 9. What the implementer must not change

Archive download limits and integrity checks; the default of `--inspect-artifacts`; 06 and 07
rules; `bundled` and `bundle_owner` field names; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC1, then outcomes (AC2), coverage rules, archive verification, digest and
documentation. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC8 pass; AC9 measured or reported as not run.
- [ ] The dependency schema's `notes` enum gains `vendored_owner_no_later_release` and
      `vendored_owner_kept` in the same pull request.
- [ ] `--inspect-artifacts` is documented for users in the same pull request.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Should the framework's start audit pass `--inspect-artifacts` when the digest reports an unverified owner update? | Project owner, in the framework initiative | No automatic rerun; the digest states the condition |

## 12. Implementation prompt

Implement owner groups, controller-level outcomes, the companion fields and the digest effects
for vendored copies from this specification, on top of the projection and joint passes. Never
propose forcing a version into a vendored copy, and cover a group only on the two evidenced
conditions.

## 13. Implementation and review change log

- 2026-12-08, third review (independent read and bundle sampling): S13 applied — the
  dependency line names 03, which this specification's digest effects build on (graph edge
  S03 to S08); S8 — the two vendored note codes extend the schema enum in this pull request;
  S9 — the group route is 03's route object with `package`; S5 — `leaves` keeps 03's final
  meaning; AC6 extended.

No implementation changes recorded.
