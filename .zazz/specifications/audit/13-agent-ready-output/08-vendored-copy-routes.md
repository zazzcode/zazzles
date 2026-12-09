# Audit 13.08 — Controller-level routes for vendored copies

**Drafted:** 2026-12-07; revised 2026-12-08 after the fourth review. **Branch:**
`audit-13-08-vendored`, on `audit-13-07-joint`. **Depends on:** 03, 04, 06, 07. **Size:** medium.
**Evaluator change:** yes, the next free evaluator number (9).

## 0. Capability

Affected copies that ship inside another package's published artifact are grouped by the package
that vendors them and routed at the declared dependency that brings that package: a release
that drops or updates the owner, an override that moves the owner, or a statement that no release
does.

"Vendored" is the neutral term in the contract. For npm and pnpm it means bundled dependencies;
`bundled` and `bundle_owner` stay the field names in `remediation.json`.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 5 to 7 and 9.
- [Specification 06](06-changed-tree-projection.md), resolver step 6 and outcomes (including the
  bundled rule this specification replaces), and
  [04](04-usage-evidence-and-remove.md) for removal reachability, and
  [07](07-combined-controllers.md) for joint sets, which the `shared_owner` outcome uses.
- [08C candidate evidence](../08c-candidate-evidence.md) on archive inspection.
- Code to trace: `evaluateMember` in `audit/internal/facts/recommendation_routes.go` (the
  `bundle_unverified` return and the `checkArchive` call when the owner changes);
  `candidate_routes.go` around `bundleUpgrade` (`checkArchive`, which returns `classifyVersion`'s
  reason when an archived version is affected); `Copy.Bundled`, `Copy.BundleOwner`;
  `Release.Bundled`; `ArchiveSnapshot`; `audit/internal/freshness/candidate_archive.go`;
  `candidateEvidence.Inspect` in `audit/cli/candidate_evidence.go`; the `--inspect-artifacts`
  flag among the shared flags in `audit/cli/enrich.go`; the reason list in
  `recommendation_next_steps.go`; the residual causes in `audit/internal/digest/residual.go` and
  `place.go`; the replace rule in `audit/internal/digest/classes.go`.

**Evidence.** 66 of NodeGoat's 148 left copies are vendored: 38 inside one old package-manager
release, 19 inside a coverage tool, 9 inside a file-watcher binding. Each is `bundle_unverified`
with no next step. The first owner is required only by one declared task plugin whose last
release is from 2016; the owner is itself affected, and the digest's override set already forces
it to another release, which ships a different vendored set that nothing verifies. The third is
reached from two declared dependencies: the next major of one drops the binding, while every
release of the other keeps it at the locked version. `--inspect-artifacts`, the only way to
verify vendored contents, appears in no user document and no skill and was off in every saved
run.

## 2. Invariants

- No override or refresh is ever proposed for a vendored copy. An override of the owner's own
  copy, which is not vendored, is a route for the group (outcome `owner_overridden`).
- A vendored copy is covered only when (a) the projected tree of a selected controller release
  no longer contains its owner on any incoming path, or (b) the selected route puts the owner at
  a release whose vendored contents were verified from the published artifact and are clear.
- Without artifact verification, an owner upgrade is a route with `basis: step`, never coverage.
- Archive inspection stays opt-in, bounded by the existing limits, and offline replay uses the
  saved archive evidence.
- Every vendored affected copy appears in exactly one disposition.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/facts/vendored.go` | New | Owner groups, controller chains, route outcome |
| `audit/internal/facts/recommendation_types.go`, `candidate_types.go` | Modified | `VendoredGroup`; `ProjectCandidates.Vendored` |
| `audit/internal/facts/recommendation_routes.go`, `recommendation_next_steps.go` | Modified | Use owner outcome in `evaluateMember`; new reasons and next steps |
| `audit/internal/facts/recommendation_consolidate.go` | Modified | Vendored copies covered by a picked controller action |
| `audit/cli/recommendation_inputs.go` | Modified | `recommendationEvaluator` incremented |
| `audit/internal/digest/residual.go`, `place.go`, `classes.go`, `records.go`, `caps.go`, `header.go`, `markdown.go` | Modified | Vendored residual groups and their routes, class `replace` rule form (c), notes, `vendored_owners` and its byte fit, the inspected-archive count |
| `audit/cli/enrich.go` | Modified | Help text of `--inspect-artifacts`, defined once among the shared flags |
| `audit/schema/zazzles.audit.remediation.v1.schema.json`, `zazzles.audit.dependency.v1.schema.json` and their `docs/audit/schema/` copies | Modified | New optional fields; the two note codes in every record kind's `notes` enum |
| `docs/audit/rules.md`, `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | The route rule; `--inspect-artifacts` documented for the first time |
| `audit/testdata/recommendations/vendored/` | New | Synthetic graphs, metadata and archive snapshots |
| `audit/cli/saved_digest_test.go`, `saved_bundles_test.go`, the saved-bundle query test | Modified | The NodeGoat and vuln-nextjs cases run with `--reevaluate`, because a bundle of the previous evaluator is refused without it; vulnerable-node cannot be re-evaluated and stays a legacy case; changed expected figures are recorded in section 13 |

### Owner groups

For each project, group affected copies with `bundled: true` by `bundle_owner` (the owner's
location; its name and version come from the graph node). For each group compute:

- `owner`: name, version, location, and the owner's own copy ID when it is itself affected;
- `controllers`: the declared dependencies whose paths reach the owner, each with the chain of
  package names from the declaration to the owner;
- `copies`: copy IDs, count and worst band.

### Route outcome per group

This rule replaces 06's bundled rule, which until this specification evaluates a copy with
`bundled: true` as today (`verified_archive` when its owner is moved and the archive is verified,
else `bundle_unverified`). It applies to every trial, including 07's joint trials, in which
vendored copies are eligible members of shared-residual sets.

Evaluated for each controller of the group, using its selected target and the releases 06
projected (newest of the installed line, newest of each later line):

| Outcome | Condition | Effect |
| --- | --- | --- |
| `owner_removed` | The projected tree of the release does not contain the owner package, and no other declared dependency reaches the owner | The group's copies are covered by that controller's action with reason `vendored_owner_removed` |
| `owner_updated_verified` | The projected tree contains the owner at another version; `--inspect-artifacts` was on; the archive snapshot for that version is complete and root-verified; every vendored package in it of the names in the group is at a version the captured advisories do not affect | Covered with reason `verified_archive` (existing code); an archived version that an advisory affects leaves the copy remaining with `checkArchive`'s classify reason (`affected_release`) |
| `owner_updated_unverified` | The projected tree contains the owner at another version and contents are not verified | Remaining, reason `vendored_owner_update_unverified`, next step `owner-upgrade` naming the controller, its target, the owner's new version and `verify: "inspect-artifacts"` |
| `owner_overridden` | An override-set member moves the owner: the owner's own copy is affected and its selected route is an `override` to another release | Treated like `owner_updated_unverified`: remaining, reason `vendored_owner_override_unverified`, next step `owner-override` naming the owner, the forced release and `verify: "inspect-artifacts"`; covered with `verified_archive` when the archive of the forced release is verified as above |
| `owner_kept` | Every projected release of every controller keeps the owner at its locked version | Remaining, reason `vendored_owner_kept` |
| `no_later_release` | A controller has no eligible later release at all | Remaining, reason `vendored_no_route` |
| `shared_owner` | Another declared dependency outside the evaluated controller reaches the owner | Evaluated as a joint set under 07 when the group has two or three controllers; else remaining, `vendored_owner_shared` |
| `unknown` | The controller's projections stopped | Remaining, with the projection's stop reason; `bundle_unverified` only when no controller of the group was projected |

**Combining controllers.** A group is covered only when one selected route removes the owner
from every incoming path. When an override-set member moves the owner, the group's outcome is
`owner_overridden` and its route is the owner override, because index section 5's route
preference puts an override ahead of `replace`. Otherwise the group's outcome and route are
those of the first controller in this order: `owner_kept`, `no_later_release`,
`owner_updated_unverified`, `unknown`. `shared_owner` groups that 07 does not clear take that
combined route.

| Group outcome | Reason code | Note code on the controller's record | Route class (`group.route`) |
| --- | --- | --- | --- |
| `owner_removed` | `vendored_owner_removed` | none | none; covered by the controller's row |
| `owner_updated_verified` | `verified_archive` | none | none; covered by the controller's row |
| `owner_updated_unverified` | `vendored_owner_update_unverified` | none | `major` or `parent-led`, package the controller |
| `owner_overridden` | `vendored_owner_override_unverified` | none | `override`, package the owner |
| `owner_kept` | `vendored_owner_kept` | `vendored_owner_kept` | `replace`, package the controller |
| `no_later_release` | `vendored_no_route` | `vendored_owner_no_later_release` | `replace`, package the controller |
| `shared_owner` not cleared by 07 | `vendored_owner_shared` | that of the combined outcome | the combined route |
| `unknown` | the projection's stop reason, or `bundle_unverified` when no controller was projected | none | `none` |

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
  "outcome": "no_later_release",
  "route": {"kind": "replace-controller", "controller": "task-plugin", "reason": "vendored_no_route"}
}]
```

`outcome` is the group outcome of the combining rule. `route.kind` is `controller-upgrade`
(with `target` and `outcome`), `owner-override` (with `package`, the owner, and `target`, the
forced release), `replace-controller` or `none`. `copy_ids` is cut at 50 with `more`.
`plan.remaining[]` entries for vendored copies carry the new reasons. The new `owner-upgrade`
step has `action`, `package` (the controller), `target`, `owner` (name and new version), `reason`
and `verify`; the new `owner-override` step has `action`, `package` (the owner), `target` (the
forced release), `reason` and `verify`.

### Digest effects

- One `residual-group` record per owner group that stays open, `by: "vendored-owner"`, ID
  `res:<project dir>:vendored:<owner name>` (no version, so the ID survives an owner upgrade),
  with `group.controllers`, `group.owner`, the group's copies in `affected`, and `group.route`
  as 03's route object, carrying `class`, `package`, `target` and `change` by the table above:
  for `owner_updated_unverified`, class `major` or `parent-led`, `package` the controller and
  `target` the controller's target; for `owner_overridden`, class `override`, `package` the owner
  and `target` the forced release; for `no_later_release` and `owner_kept`, class `replace` with
  `package` the controller. The controller row's `basis` is unchanged; the group is in the
  decision set by its route class or its worst band. `## Left open` prints it as
  `<class> <package>`.
- Class of the controller follows ladder rule 2 of the
  [initiative plan](README.md#5-action-classes), form (c): a declared dependency gets class
  `replace` when every left copy it solely controls is in a vendored group whose outcome is
  `no_later_release` or `owner_kept`, no release of it clears any affected copy reachable from it,
  and its usage is not `not-found` (that is, `referenced`, `inconclusive` or `not-assessed`).
  When the dependency's own outcome for a group is `no_later_release` or `owner_kept` and its
  other copies are cleared, the class comes from what clears them: rules 3 to 5 when one of its
  releases does, rules 6 and 7 when sets do. In both cases the group keeps its route in
  `residual[]` or its group record, and the record carries `partial_replace`. When its usage is
  `not-found`, rule 1 already made it `remove-unused` and the group's copies are cleared by that
  row.
- Its record carries note codes `vendored_owner_no_later_release` or `vendored_owner_kept`, and
  `ecosystem_detail.vendored_owners` lists owner, version and count (at most 20, with
  `vendored_owners_more`). This specification adds both note codes to every record kind's `notes`
  enum in `audit/schema/zazzles.audit.dependency.v1.schema.json` and its `docs/audit/schema/`
  copy in the same pull request, as 03's closed-list rule requires.
- 03's byte fit for `dependency` records cuts `ecosystem_detail.vendored_owners` first, into
  `vendored_owners_more`, before `residual[].packages`.
- `leaves` keeps 03's meaning: the affected copies reachable from the subject that no row of
  the digest clears, final and independent of row order; a vendored group that stays open is
  in the `leaves` of every controller that reaches it.
- The `Left open` table shows one line per owner group, not one per copy.
- Run conditions say `Vendored contents: not inspected (--inspect-artifacts off)` or
  `inspected, n archives`, where n is the number of archive entries in the candidate inputs'
  `artifacts` (`CandidateSnapshot.Artifacts`).

### `--inspect-artifacts`

Behaviour is unchanged. This specification documents it in `docs/audit/README.md` and
`docs/audit/rules.md`: that it requires `--remediation-facts`, what it downloads (release
archives of owner packages, at most 50, at most 16 MiB each and 128 MiB in total, compressed),
that it verifies integrity before reading, that it executes nothing, and that it turns
`owner_updated_unverified` and `owner_overridden` into a verified result. Help text becomes
"download and inspect published archives to verify vendored dependency versions".

## 4. Out of scope

- Turning archive inspection on by default.
- Proposing a replacement package. `replace` says a design decision is needed.
- Vendored code that a lockfile cannot see (for example inside a Python wheel).
- Removing or renaming `bundled`, `bundle_owner` or the `bundle_*` reason codes.

## 5. Decisions

1. **Route at the controller.** The vendored copies cannot be changed on their own; only a
   release of the package that brings the owner, an override of the owner, or removing that
   package changes what ships.
2. **Owner gone is evidence; owner updated is not.** Registry metadata lists vendored names but
   not their versions, so only the published archive proves contents.
3. **Inspection stays opt-in.** Up to 50 archives and 128 MiB of compressed downloads in total
   (`candidateLimits`) is not a default for a gate audit.
   The digest tells the planner when turning it on would settle a group.
4. **`replace` for a controller with no route.** It matches the owner's decision that only
   refactor-size questions escalate: the row is in the decision set; whether a replacement is
   needed is the planner's refactor-size question.

## 6. Acceptance criteria

Tests use synthetic fixtures with invented names, archive evidence as test doubles and no
network, and run in CI unless marked "Lead". "Lead" means run by the lead with
`ZAZZLES_AUDIT_SAVED_BUNDLES` set; those tests are skipped without it because the bundles are
not in the repository.

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Vendored affected copies are grouped by owner with the controller chain; a group of 3 copies under one owner and one controller yields one `vendored` entry and, in the digest, one residual line. | CI: `TestVendoredGroups` in `audit/internal/facts` (fixture `vendored/one-owner`) |
| AC2 | Each outcome of the table is produced by its condition (one case per row), including the direct-owner case and `owner_overridden`; a two-controller group where one controller keeps the owner and the other's next major drops it takes the `owner_kept` route by the combining rule; an override-set member that moves the owner gives the group `owner_overridden` and route class `override` with `package` the owner, ahead of `replace`. | CI: `TestVendoredOutcomes` (table) and `TestVendoredCombinedOutcome` in `audit/internal/facts` |
| AC3 | `owner_removed` covers the group through the controller's picked action and can make that release the controller's target; `owner_updated_unverified` never covers and yields an `owner-upgrade` step with `verify`; `owner_overridden` never covers without a verified archive and yields an `owner-override` step with `verify`. | CI: `TestVendoredCoverageRules` in `audit/internal/facts` |
| AC4 | With a saved complete archive snapshot showing clear vendored versions, the group is covered with `verified_archive`, for an owner upgrade and for an owner override; with an affected vendored version it stays remaining with the classify reason `affected_release`; with an incomplete snapshot it is unverified. | CI: `TestVendoredArchiveVerification` in `audit/internal/facts` (table, snapshot test doubles) |
| AC5 | No `override` or `refresh` step and no override-set or refresh-set member is ever produced for a vendored copy; an override of the owner's own copy is allowed. | CI: `TestVendoredNeverOverridden` in `audit/internal/facts` and `audit/internal/digest` |
| AC6 | Digest: a sole controller with `no_later_release`, no clearing release and usage `referenced`, `inconclusive` or `not-assessed` is class `replace` with the note code; one with a clearing bump for other copies is `bump` with `partial_replace`; one whose other copies are cleared by sets takes the class of rules 6 and 7 with `partial_replace`; with `not-found` usage it is `remove-unused` and the group's copies are in its `clears`; a two-controller group is evaluated as a joint set; the group ID has no version; `group.route` carries `class`, `package`, `target` and `change` and prints as `<class> <package>`; the controller row's `basis` is unchanged by an `owner_updated_unverified` group; the two vendored note codes validate against every record kind's extended `notes` enum; totals balance. | CI: `TestDigestVendoredRoutes` in `audit/internal/digest` (golden `audit/testdata/digest/vendored/`) |
| AC7 | Raw replay is byte-exact with and without saved archive evidence; no archive is requested unless `--inspect-artifacts` is set. | CI: `TestVendoredRawReplay`, `TestVendoredNoArchiveRequests` in `audit/cli` (transport that fails on use) |
| AC8 | `docs/audit/README.md` and `docs/audit/rules.md` describe `--inspect-artifacts`, including that it requires `--remediation-facts`; every flag `audit run -h` lists is named in `docs/audit/`. | CI: a new `TestFlagsDocumented` in `audit/cli/docs_test.go`, beside the existing `TestSchemaDocumented` and `TestRulesDocumented` |
| AC9 | Saved NodeGoat bundle re-evaluated offline with `--reevaluate`, and the lead's fresh keyed NodeGoat bundle, which has usage evidence: the 66 vendored left copies fall into exactly 3 owner groups of 38 (`npm`), 19 (`nyc`) and 9 (`fsevents`) copies; `grunt-npm-install` keeps class `override` with note `partial_replace`; the `npm` group has outcome `owner_overridden` and route `override npm` (the override-set member that moves `npm` 3.10.10); the `fsevents` group has two controllers, `forever` keeps the owner on the fresh bundle, and because the override set also moves `fsevents` 1.2.9 its outcome is `owner_overridden` by the combining rule (section 13); the `nyc` group has 19 copies and its controller `grunt-if` is an opaque declaration; the digest's `Left open` table has 3 vendored lines. | Lead: `TestSavedBundleVendored` in `audit/cli`, on both bundles; results in the run log |
| AC10 | A dependency record with 20 vendored owners whose scoped names are long fits 4,096 bytes: the byte fit cuts `ecosystem_detail.vendored_owners` into `vendored_owners_more` before `residual[].packages`, and every copy stays counted. | CI: `TestDigestVendoredOwnersByteFit` in `audit/internal/digest` |
| AC11 | The NodeGoat and vuln-nextjs cases of the saved-bundle digest, budget and query tests run with `--reevaluate` and pass with their expected figures updated; vulnerable-node stays a legacy case. | Lead: `TestSavedBundleDigests`, `TestSavedBundleBudgets` and `TestSavedBundleQueries` in `audit/cli`; changed figures in section 13 |

## 7. Verification scenarios

1. A task plugin with no release in years that brings an old package manager with 38 vendored
   copies, referenced from one build file, where nothing else reachable from the plugin is
   affected and the package manager's own copy is not overridden: one `replace` row, one
   residual line.
2. The same plugin with no reference anywhere: one `remove-unused` row that clears all of them.
3. A file watcher, the only controller of a binding, whose next major depends on a binding that
   vendors nothing: the watcher's row is `major` and clears the vendored copies as
   `vendored_owner_removed`.
4. A coverage tool brought by an opaque git dependency: the group's cause stays vendored, its
   controller is flagged `opaque`, and the route is `replace`.
5. The plugin of scenario 1 when sets clear its other copies and the package manager's own copy
   is affected and moved by an override-set member: the plugin's row is `override` with
   `partial_replace`, and the group has outcome `owner_overridden`, route `override <owner>` and an
   `owner-override` step with `verify`.
6. A binding reached from two declared dependencies, one of which keeps it in every release:
   the group's route follows `owner_kept` by the combining rule.

Synthetic fixtures with invented names; archive evidence supplied as test doubles; no network.

## 8. Backward compatibility and migration

- Additive companion fields; new reason codes (`vendored_owner_removed`,
  `vendored_owner_update_unverified`, `vendored_owner_override_unverified`,
  `vendored_owner_kept`, `vendored_no_route`, `vendored_owner_shared`) and two new step actions
  (`owner-upgrade`, `owner-override`). `bundle_unverified` remains only for groups none of whose
  controllers was projected.
- Evaluator number changes; saved bundles need `--reevaluate`.
- Installed skills: `process/02-triage.md` already has a `bundled-parent` mechanism and
  `guides/audit-recommendations.md` routes unknown steps to investigation; the `owner-upgrade`
  and `owner-override` steps are not in its step table, so the unchanged skill treats those
  copies as it treats `bundle_unverified` today. The framework restructure adds the step.

## 9. What the implementer must not change

Archive download limits and integrity checks; the default of `--inspect-artifacts`; 06 and 07
rules; `bundled` and `bundle_owner` field names; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC1, then outcomes (AC2), coverage rules, archive verification, digest and
documentation. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC8 and AC10 pass in CI; AC9 and AC11 run by the lead, or reported as not run.
- [ ] Every record kind's `notes` enum, in `audit/schema/` and its `docs/audit/schema/` copy,
      gains `vendored_owner_no_later_release` and `vendored_owner_kept` in the same pull request.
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
- 2026-12-08, fourth review (independent read against the code as built and the replayed
  bundles): V40 — outcome `owner_overridden` with an `owner-override` step and `verify`;
  decision 1 names an override of the owner; an owner override outranks `replace`. V41 — the
  class rule is index rule 2 form (c); when sets clear other copies rules 6 and 7 give the class
  with `partial_replace`; scenario 5 added. V42 — combining rule for several controllers; the
  evidence and scenario 3 corrected (NodeGoat's file-watcher binding is kept by one controller);
  scenario 6 added. V43 — `ecosystem_detail.vendored_owners` cut first in the byte fit; AC10
  added. V44 — `unknown` keeps the projection's stop reason; `bundle_unverified` only when no
  controller was projected (table and section 8). V45 — the group route carries `class`,
  `package`, `target` and `change`; the controller row's `basis` is unchanged. V46 — AC4 uses the
  classify reason `affected_release`. V47 — AC9 states group names, the class of
  `grunt-npm-install` and the outcomes of the `npm` and `fsevents` groups, and also runs on the
  lead's fresh keyed bundle. V48 — `--inspect-artifacts` lives in `audit/cli/enrich.go` and
  requires `--remediation-facts`; residual causes are in `residual.go` and `place.go`; the
  archive count is named; 16 MiB. V49 — decision 4 says the row is in the decision set. V50 —
  one table maps outcome to reason, note and route class. V8, V76 — the saved-bundle tests are
  in scope and run with `--reevaluate` (AC11). V14, V37 — this rule replaces 06's bundled rule,
  including in 07's joint trials. V28 — every record kind's `notes` enum. V71, V72 — header
  names the stack branch and evaluator 9; the state field is removed. Every acceptance criterion
  names its test, package and who runs it.

- 2026-12-09, implementation (evaluator 9). Where a rule could not be implemented as written,
  the nearest correct behaviour was built and the rule text above was corrected minimally.
  - Files: `vendored.go` (the member rule of a vendored copy and the owner state each trial
    records), `vendored_routes.go` (owner groups, controller chains and outcomes),
    `vendored_steps.go` (combining rule, steps, archive settlement); digest `vendored.go`.
  - Trials: a vendored copy is judged by `vendoredMember` before every other rule
    (`memberOutcome`). Each trial records what it does to each owner (`kept`, `shared`,
    `removed`, `updated`, `unknown`) on the trial (`RecommendationTrial.owners`, not
    serialized); the controller outcome reads the trials of its selected target and of the
    newest release of each line 06 lists (`newestOfLines`). `owner_kept` needs every such trial
    to keep the owner on the controller's own path; a trial in which only another declared
    dependency still reaches it is `shared`.
  - Audit 11's reconciliation now judges vendored copies on the consolidated graph (it skipped
    them), so 07's joint trials can clear a group two controllers drop together
    (`TestVendoredCombinedOutcome`). No saved or live bundle changes.
  - A controller release that removes the owner or moves it with a clear archive but is not the
    controller's target (06 keeps an evidenced target over a projected one at greater breaking
    distance) gives its open copies a `parent-upgrade` step to that release with reason
    `vendored_owner_removed` or `verified_archive`; the spec named no route for this case.
  - `owner_overridden` with a verified clear archive: the copies stay in `plan.remaining` with
    reason `verified_archive` and an `owner-override` step without `verify`, because the plan
    applies no override; the digest clears them through the owner's override row. An owner
    moved by a plan refresh (not an override) is not modelled: its group follows its
    controllers' outcomes. No trial application has such a group.
  - When the archive at the route's release shows every open copy affected, the group's route is
    `none` with reason `affected_release`.
  - Next steps are never searched for a vendored copy (`addNextSteps`), and the digest never ranks
    a refresh or override step of a vendored copy, whatever an older companion carries.
  - `ecosystem_detail.vendored_owners` entries are objects (`owner`, `version`, `copies`); the
    dependency schema's `EcosystemDetail` gains that property. The note codes go on the record
    of the controller the group's route names. `partial_replace` is set when the dependency's own
    outcome for an open group is `no_later_release` or `owner_kept` and any copy it reaches is
    cleared.
  - Run conditions print `Vendored contents: inspected, n archives (--inspect-artifacts)`;
    `digest.Input.Archives` counts the saved inputs' `artifacts`.
  - AC9 as built (both bundles): groups `npm` 38, `nyc` 19, `fsevents` 9; `grunt-npm-install`
    class `override` with `partial_replace`; `npm` `owner_overridden`, route `override npm`
    6.14.18; `nyc` `no_later_release`, route `replace grunt-if` (opaque); `Left open` has 3
    vendored lines. Deviation: the `fsevents` group is `owner_overridden`, route
    `override fsevents` 2.3.3, not `owner_kept`, because `fsevents`' own copy is affected and
    its selected route is the override-set member `fsevents` 1.2.9 to 2.3.3 (its parent step on
    `nodemon` 2.0.0 leaves `forever`'s selector and is partial). Controllers: saved bundle
    `forever` and `nodemon` `unknown` (their projections stopped,
    `projection_metadata_incomplete`); fresh keyed bundle `forever` `owner_kept`, `nodemon`
    `shared_owner`. AC9's text was corrected to this; the rule was not bent. Owner decision
    open: whether an override of a vendoring owner should outrank a controller that keeps it.
  - Measurement (`--reevaluate`, 13.07 baseline): affected, cleared and left are unchanged on
    all eight bundles (saved NodeGoat 189/115/74, saved vuln-nextjs 11/10/1, fresh NodeGoat
    189/115/74, fresh vuln-nextjs 12/11/1, fresh vulnerable-node 6/6/0; live NodeGoat
    189/115/74, live vuln-nextjs 12/11/1, live vulnerable-node 6/6/0), as are decision-set rows
    (26, 4, 25, 5, 3; live 25, 5, 3), `Left open` lines (10, 1, 10, 1, 0; live 10, 1, 0) and the
    override set (33, 3, 33, 4, none; live 33, 4, none). No row changes class, target, clears
    or leaves; no copy moves between cleared and left. NodeGoat (saved, fresh and live): group
    routes `res:.:vendored:npm` none `tough-cookie` to override `npm` 6.14.18,
    `res:.:vendored:fsevents` none `minimist` to override `fsevents` 2.3.3,
    `res:.:vendored:nyc` none `minimist` to replace `grunt-if`; their 66 copies' reason
    `bundle_unverified` becomes `vendored_owner_override_unverified` (47) and
    `vendored_no_route` (19); notes `partial_replace` on `grunt-npm-install` and `grunt-if`
    (and on `forever` on the live bundle), `vendored_owner_no_later_release` on `grunt-if`.
    Companions equal 13.07's apart from `candidate_evaluation_version`, `candidates[].vendored`
    and the vendored copies' remaining reasons and steps. vuln-nextjs and vulnerable-node have no
    vendored copy and are unchanged apart from the evaluator number.
  - Goldens: `audit/testdata/recommendations/bundle/` and the query goldens of
    `two-controllers` change only the evaluator number (8 to 9) and the digests that hold it;
    `audit/testdata/digest/vendored/` is new. The saved-bundle digest, budget and query tests
    pass with unchanged figures.
- 2026-12-09, independent review of the pull request (2 rocks, 4 pebbles, 3 sand, 1 question,
  standards notes). Each fix has a test that failed on the reviewed head (b419efc4) unless noted.
  - R1 (fixed): an owner a trial moves no longer clears its vendored copies by archive while the
    owner's locked release stays installed on another path: an active projected tree reuses the
    owner's location or installs its locked release, or something resolved afresh may declare the
    owner (`lockedOwnerKept`, `vendored.go`); the trial's owner record says the same. A projected
    tree that installs the owner afresh beside its locked release keeps it (`ownerGone` no longer
    takes the highest version). Tests: `TestVendoredOwnerKeptOnAnotherPath` (the reviewer's
    `vd-tool`/`vd-mid` case: copies remaining, group and controller `owner_kept`),
    `TestVendoredOwnerGoneKeepsLockedRelease`.
  - R2 (fixed): rule 2 form (c) is blocked only when the dependency's own row or a set row clears a
    copy it reaches (`clearedByOwnOrSet`); `partial_replace` uses the same test. Form (a), a
    recommendation that found no release, still gives `replace` when form (c) applies but fails.
    `TestDigestVendoredRoutes` gains `zz-p`/`zz-q` (`zz-p` is `replace`, no `partial_replace`);
    the golden `audit/testdata/digest/vendored/` gains those two rows only.
  - P1 (fixed): a group whose open copies are all affected in the route release's archive has
    route `none`, reason `affected_release`, in the companion (`TestVendoredAllAffectedRoute`).
  - P2 (fixed): `TestSavedBundleVendored` asserts the `fsevents` outcome `owner_overridden` and
    route `override fsevents` 2.3.3, the controllers (`unknown`, `unknown` saved; `owner_kept`,
    `shared_owner` fresh) and the `nyc` route; a missing fresh bundle skips with its path.
  - P3 (reviewed, kept): `partial_replace` follows the dependency's own outcome, as section 3
    says, so live `forever` carries it while its group is routed `override fsevents`. Open for the
    owner: should `partial_replace` require the group's route to be `replace`?
  - P4 (fixed): several locked locations of one owner name make one record, as the version-free
    ID requires: copies counted once, worst band over all, `group.owner.version` lists the
    versions in version order, every copy takes the route of the location whose group comes
    first in the combining order, and `vendored_owners` counts each location's own copies
    (`mergeOwners`; `TestDigestVendoredOwnerTwoLocations`).
  - S1 (docs): the run-conditions count stays the number of archive entries in the saved
    candidate inputs; `rules.md` now says it includes entries not downloaded and archives that
    failed the integrity check (no code change, so replay is untouched).
  - S2 (docs): `rules.md` and `findings-schema.md` name `vendored_owner_removed` as a remaining
    reason with the `parent-upgrade` step to a controller release above the plan's target.
  - S3: `TestVendoredUnknownWithoutProjection` covers the `bundle_unverified` branch (it passed on
    the reviewed head: the branch was right, only untested). AC7's transport counts every
    archive request. AC6's item "a two-controller group is evaluated as a joint set" is proven
    in facts by `TestVendoredCombinedOutcome`, not by the digest fixture.
  - Q1 (fixed, guard): `controllerStep` never names a release at or below the plan's target for
    the controller, nor one whose memoized projection keeps the owner
    (`TestVendoredControllerStepGuard`). No bundle reaches the guard.
  - Standards: the route preference ranks are one function, `facts.StepRank`, used by the owner
    override and by the digest's `pick` (`TestStepRank`); the group's controller is carried from
    the combining rule by identity (manifest and name), not looked up by name.
  - Measured again (`audit-08b`): the eight bundles' `remediation.json`, `dependencies.jsonl` and
    digest rows are byte-equal to the reviewed build's (`m-08L`, `lv08L`).
