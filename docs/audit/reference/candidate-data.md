# Candidate and plan fields

[Dependency Audit](../README.md) · [Data formats](../findings-schema.md)

[Candidate evidence](#candidate-evidence) · [Evaluation trace](#evaluation-trace) · [Edge gaps and recommendations](#edge-gaps-and-recommendations) · [Coverage and minimum releases](#coverage-and-minimum-releases) · [Actions and resolution](#actions-and-resolution) · [Runtime baseline and impact](#runtime-baseline-and-impact) · [Next steps and schedule](#next-steps-and-schedule) · [Planned graph](#planned-graph) · [Combined plan](#combined-plan) · [Projected dependencies](#projected-dependencies) · [Joint recommendations](#joint-recommendations) · [Vendored copies](#vendored-copies) · [Overrides and eligibility](#overrides-and-eligibility) · [Saved candidate inputs](#saved-candidate-inputs) · [Replay and registry provenance](#replay-and-registry-provenance)

## Candidate evidence

With `--remediation-facts`, project coverage includes `candidates`. The companion can
include one assessment per affected copy and groups keyed to an exact proposed release.
The `action` describes what changes, `change_size` describes the version difference, and
`status` describes the availability of evidence. A `none-available` result means the
eligible releases were exhausted with evidence. An `unknown` result identifies a gap through
its `reason`. Each group identifies covered and uncovered copy locations. The groups are
deprecated in favour of recommendations.

## Evaluation trace

The evaluator's ledger, each release's outcome in search order, is not written to
`remediation.json` any more; the deprecated `ledger` field remains in the schema for older
companions. With `--evaluation-trace`, `run`, `ingest` and `enrich` write
`raw/evaluation-trace.jsonl.gz` and record its `path` and `sha256` as `evaluation_trace` in
`raw/run.json`. Each line holds one outcome per project, `action`, package, `version`,
`result`, `reason`, `basis`, `integrity` and edge results, with the `copies` (IDs, or
`locations` for copies without an ID) that share it; each edge is written once as its own line
with an `e-` ID. Read it with `gunzip -c`. No command reads the trace and a replay does not
reproduce it.

## Edge gaps and recommendations

Evaluator version 2 adds `edge_gaps` and `recommendations` to evaluated candidate sections.
An absent field means the saved evaluator did not compute it. A gap identifies its
declaration, scope, evidence reason, and next step. An optional edge with a proved platform
or marker exclusion also carries `excluded_by`. An npm optional peer that nothing installs has
reason `optional_peer_absent` and `excluded_by` `npm-optional-peer`; the edge is listed as
excluded evidence, not as an unresolved edge. Assessments and recommendations link
applicable gaps by ID.

A recommendation identifies the controller and its manifest declaration. The ordered
`actions` include exact child and intermediate targets, the selectors those targets must
satisfy, and any manifest edits. `covered` and `remaining` identify unique locked locations,
applicable advisory IDs, and selecting edges, and each entry carries the `copy` ID beside its
`location`. An observed copy whose finding record could
not be matched can appear in `remaining` without a `record` reference. A
`dependency-resolution` action names a dependency of a changed release that the package
manager resolves afresh, with the selector it must satisfy. It needs no command of its
own: the install that applies the other actions resolves it, and an empty `current`
means no copy is locked today. Such a recommendation sets
`requires_resolution`, keeps `coverage` partial and uses the reason `requires_resolution`
when nothing else holds it. `conditional_copies`
counts the covered locations that require a named child resolution. A complete path result
describes known copies under the listed actions. Verify installed clearance in a
package-manager preview and an audit of the resulting lockfile.

## Coverage and minimum releases

`status`, `coverage`, `eligibility` and `advisory_scope` address different evidence.
A published candidate can have partial path coverage. `evaluated` records held reasons
for earlier controller releases, `minimum_known` describes the completeness of the
minimum search, and `alternatives` describes evaluated higher releases on the same
line. The target is the highest compatible release: on the same major line as the lowest
release with the best coverage (the same minor for a 0.x release), eligible, covering at least
as many copies, and needing no more actions, resolutions or conditional copies. That lowest
release is listed as `alternatives[kind=minimum]`. `minimum_known` is `true` only when every
lower release was evaluated and no edge gap applies, so the minimum is proven. It is `false`
when the search was bounded or an edge gap leaves a lower release unproven. When the search is bounded or metadata is incomplete, the companion records the
reason. Candidate release and advisory source status is separate from native finding totals.

## Actions and resolution

Evaluator version 3 adds planner-facing fields, and version 4 adds the rows from `resolves_to`
onward and checks every target against every published advisory:

| Field | Meaning |
|---|---|
| `alternatives[].kind` | `minimum` names the lowest candidate release that covers the controller's own copy when the chosen target is higher; patch alternatives omit it |
| `runtime_option` | The lowest controller release that clears the controller's own affected copy but needs a newer runtime, with its `engines`; only when the controller is itself affected |
| `remaining[].next_steps` | What would clear a copy the recommendation leaves: `refresh`, `manifest-edit`, `parent-upgrade`, `override` (npm and pnpm, or a Yarn `resolutions` entry), `upgrade-blocked` or `replace`, each with the package, location, exact target, blocking selectors and reason |
| `plan` | One project plan built from the recommendations: picked recommendation IDs, deduplicated `actions` with the recommendations each serves, `conflicts` naming a recommendation left out because it wants a different target for a package an earlier pick changes, `covered` locations, `covered_copies` (the copy ID of each covered location, in the same order) and `remaining` copies |
| `next_steps[].resolves_to`, `resolves_status` | On a `refresh` step and a `range-refresh` action: the release the package manager selects today, the highest stable release every selector admits, and whether it `clears`, is `affected` or is `unknown` against every captured advisory |
| `plan.excluded` | Each recommendation the plan leaves out, with `conflict`, `no_added_coverage` or the recommendation's own status |
| `evaluated[].blockers` | For a controller release held by `range_excludes`, the excluding selectors as `<declaring package> → <package> <range>`, at most five and a `+N more` entry |
| `installed_deprecated` | The registry's deprecation flag for the controller's installed release, when known |
| `covered[].reason: removed_by_target` | The copy leaves the install because no changed release declares its package |
| `runtime` | The project's runtime baseline. `current`, `current_source`, `current_basis` and `current_status` describe the version in use, and `stated_by` names [the declaration that states it](#where-the-version-comes-from). `recommended`, `recommended_reason` and `recommended_eol` describe the target. `evaluated` records the runtime for package recommendations. `impact` covers the target, the smaller lines that locked packages refuse and the bound version for Node.js and PHP. `projections` holds the selected target's Python assessment. `conflicts` and `observed` preserve declarations that disagree and measured releases. |

## Where the version comes from

[One order for every language](rules/runtime.md#the-runtime-of-a-project) decides which declaration states the version.
`stated_by` is that declaration:

```json
"stated_by": {"file": "frontend/dockerfile", "text": "node:18.5.0-slim", "place": "image", "others": []}
```

| Field | Meaning |
|---|---|
| `file` | The file, relative to the target. Absent for a measured release |
| `text` | The declared text. For `FROM base` it is the image of the stage `base`, and for a matrix with one version it is that version. Empty for a setup step without a version that Audit can read |
| `place` | `pin`, `image`, `ci`, `floor` or `measured` |
| `others` | The project's other declarations that name another line, or no single one, each with `file`, `text` and `place`. At most 10 |
| `others_more` | How many more there are |

`stated_by` is absent when nothing states a version. It is also absent when Composer's platform value is only a major version, such
as `8`: Composer obeys it, and it names no version line. `current_source` keeps a short word for the project's own pin or floor, such as `pin`, `engines` or
`require`. For another declaration it is the file, and for a measured release `measured:<environment>`.

A replay reads the saved declarations again and gives the same answer. A run of an older build whose answer differs is refused:
run the audit again.

## Runtime baseline and impact

The baseline's `current_basis` is `exact`, `line`, `floor` or `unbound`. A Python
`.python-version` or lock record and a floor as written are never padded. A local and
lock value on different lines adds `python_current_conflict:<local>|<lock>`. PHP
`current_source: platform-disabled` marks `config.platform.php: false`. The current and
target end dates are the first unsupported day or month, as named by
`current_end_precision` and `recommended_end_precision`. `schedule_id`, `schedule_sha256` and
`schedule_retrieved` identify the snapshot in `raw/run.json`. The legacy snapshot has no
retrieval date.

For Node.js and PHP, `impact_unavailable` marks unreadable lock evidence. Each impact
row names the line and a reason: `requires_newer`, `requires_newer_patch` for a later patch
of the bound line, or `excludes_line`.

| Field | Meaning |
|---|---|
| `recommended`, `recommended_eol` | [The target](rules/runtime.md#runtime-target) and its end. Also present when no upgrade is planned |
| `recommended_reason` | `enough_support`, or `newest_maintained` when no line has enough |
| `newest` | The newest supported line and its `end`, when that is not the target |
| `upgrade` | Why the plan has an upgrade of the runtime: `ended`, `within_limit` or `needed_by_step`. Absent when the plan has none |

| Limit | Meaning |
|---|---|
| `recommended_below_locked_minimum` | A locked package needs a newer line than the target |
| `no_compatible_maintained_line` | The locked packages refuse each line with enough support. The target is the newest of them |
| `no_line_with_longer_support` | Today's line is due, and no supported line ends later. There is no target |
| `no_maintained_line` | The schedule has no supported line. There is no target |
| `upgrade_without_order` | The line has ended or ends within a year, and Audit has no plan that updates the affected packages of this project or names each as open. So no step here can have the upgrade. With a found [set of versions](../findings-schema.md#one-set-of-versions-for-the-pins) it stands in `remediation-plan.json` |

The number of months is `months_before_eol` of `runtime_upgrade` in `raw/run.json`. A replay reads it there and never in the target.

Schedule and lifecycle limits identify assumed, future, stale or unavailable sources.

A Python projection records `line`, `tested`, `status`, recommendation `changes`,
`blockers`, marker `edges`, `regeneration` and `limits`. Baseline limits
`projection_blocked:<line>` and `projection_lines_bounded` describe blocked lines
and the three-line bound. The second is also a limit for Node.js and PHP. The current package assessment
stays on the Python that the project has. See the
[selection and impact rules](rules/runtime.md#runtime-target).

## Next steps and schedule

A step names the highest compatible clearing release. A `refresh` keeps its target within what
the current selectors admit. An `upgrade-blocked` step names the lowest clearing release that cannot be installed as the
project stands and why, such as `runtime_unbound:ext-xml`. When every newer release has some advisory, it
names the one with the fewest, with `affected_release:<advisories>` or
`advisory_range_unknown:<advisories>`, and `release` lists them. A `replace` step means that the copy's own advisories name every newer
release, or that only deprecated releases clear it, since a deprecated release is never named. Its reason ends in `_deprecated` when only deprecated releases clear or the newest release
is deprecated. See [reason codes](rules/reasons.md). A `parent-upgrade` step names the lowest parent release
whose declaration admits a clearing version, and its reason names that version. [With an upgrade](rules/runtime.md#runtime-target) of Node.js or PHP, Audit evaluates the
recommendations on the target line and starts the plan with a `runtime-upgrade` action. Python is assessed on the version that the project has, and
targets are evaluated through projections. Evaluator version 11
saves the schedule snapshot in the bundle and replays on it. Evaluator 11 also adds the baseline
fields `current_basis`, `conflicts` and `observed`, `line` and `reason` on `impact` rows with
rows for the current line, the limits `recommended_below_locked_minimum` and
`runtime_lifecycle_unavailable`, a visible baseline for a disabled PHP platform, the plan
action fields `basis`, `prerequisite` and `prerequisite_reason`, the Python current binding and
the Python `projections`.
[Schedule rules](rules/runtime.md#runtime-schedule-boundary)

Evaluator version 12 adds no field. It covers the output changes made since version 11, so a
version 11 bundle needs `ingest --raw --reevaluate`.

Evaluator version 13 adds the optional `action.edits` of a
[dependency record](records.md#digest-and-dependency-records), the other declarations one
action edits. It covers the output changes made since version 12: a linked workspace member's
repeat of its own declaration is judged as its manifest edit (`member_manifest_edit`), not as a
pin that blocks the parent's release; a shared declaration's bump has one command for each
manifest it edits; and a Yarn 1 local `file:` range is matched to its lockfile entry after Yarn's
path rewrite. A version 12 bundle needs `ingest --raw --reevaluate`.

Evaluator version 14 adds `plan.unconfirmed`, the reason `selected_again`, and `clears.unconfirmed`
with the note `clears_unconfirmed` in the dependency records: a copy that a planned upgrade installs again is no longer counted as
cleared. It also adds the reason `dependency_too_new` and `actions[].undated_dependencies`, with the note
`dependency_undated` in the dependency records: a release whose new package can only be met by too new
versions is held like one that is itself too new. `candidates[].release_age.new_packages_unchecked` says where
overrides turn that check off. A version 13 bundle needs `ingest --raw --reevaluate`.

Evaluator version 16 adds no field. It assesses a Python project with a lockfile [on the version that the project has](rules/runtime.md#python-projection),
so the counts agree with the steps, and one copy of a package gets one release. It takes a measured release before a file, unless the files state a newer version, and asks
the next place when the two pins of a Python project disagree. `runtime.projections` is absent when the plan needs no other Python line.
A version 15 bundle needs `ingest --raw --reevaluate`.

## Planned graph

Evaluator version 5 judges next steps on the graph each recommendation's plan produces and
adds these fields. [Real-target rules](rules/planning.md#steps-on-the-planned-graph)

| Field | Meaning |
|---|---|
| `candidates[].release_age` | The effective minimum release age for an npm, pnpm or Yarn project, as `minutes` and `source`: `zazzles-floor`, `pnpm-workspace.yaml`, `.npmrc`, `pnpm-11-default`, `.yarnrc.yml`, `yarn-packagemanager-default`, `yarn-yarnpath-default` or `yarn-lockfile-default`. Absent when no minimum applies. Its `minutes` and `source` equal the project's [`release_age_policy.effective`](../findings-schema.md#projects). `new_packages_unchecked: true` says that the age of new packages was not checked, because the project [sets overrides](rules/candidates.md#release-age) |
| `actions[].change_size`, `refactor_required` | `change_size` is the version difference on every action with a current and target release. `refactor_required` is `true` on the controller's own action, unless it is a range refresh, when the change crosses a major or a minor below 1.0 |
| `actions[].unmet_peers` | Peers that a release the plan installs requires and an installed copy does not satisfy, as `dependent version → peer selector (installed version)`. Reported only; they do not hold the recommendation |
| `actions[].undated_dependencies`, `next_steps[].undated_dependencies` | New packages the action, or a `refresh` step, installs, as `name version`, whose publish time is unknown, or as `name` when the package's releases could not be read or its range is a tag. Their age is not checked. They do not hold the recommendation |
| `next_steps[].current`, `change_size`, `refactor_required` | The installed release the step changes (for a parent upgrade, the parent's release once the plan is applied) and the difference to `target`, on every step with a target. The refactor flag is set on a `manifest-edit`, `parent-upgrade`, `override` or `upgrade-blocked` step that crosses a major or a minor below 1.0 |
| `next_steps[].through` | On a `parent-upgrade` of a grandparent: the releases the package manager is expected to install below it, as `name version`, down to the clearing copy |
| `next_steps[].reason: release_too_new:<published>` | The lowest clearing release is younger than the minimum release age; the reason ends with its publish time |
| `next_steps[].reason: dependency_too_new:<name> <version> <published>` | The lowest clearing release needs this new package, and no version that fits is old enough yet; this one is old enough first |
| `plan.remaining[].reason: not_installed_on:<runtime>`, `not_assessed_for:<runtime>`, `not_assessed`, `not_planned:<input>` | Python and PHP: a vulnerable locked package that the plan neither clears nor has another reason for. In this order: the lockfile installs it only on another Python, the evaluation did not reach its copy for that runtime, it did not reach it and no runtime is known or named, and the evaluation reached it but made no step for that input, such as a `Pipfile.lock`. When a project has several inputs, the input follows the runtime in parentheses. When the Python of the plan installs the package, `not_installed_on` ends with ", but on Python 3.11" and `not_assessed_for` with ", and Python 3.11 installs it". The entry has no selectors, and a step only when the plan moves the package on that Python: `upgrade-blocked`, with the target |
| `remaining[].reason: becomes_locked_copy`, `becomes` | Once the plan is applied the copy resolves to another locked copy that is still affected; `becomes` names that location and `target` its version, and that copy's entry carries the steps |

## Combined plan

Evaluator version 6 judges the plan on the graph all its picked recommendations produce
together and adds these fields; the individual recommendations are unchanged.
[Plan rule](rules/planning.md#plan-on-the-combined-graph)

| Field | Meaning |
|---|---|
| `plan.reconciled` | Locations, in location order, whose disposition or plan action changed on the combined graph: `location`, `copy`, `name`, `version`, `change` (`covered`, `uncovered` or `retargeted`), `reason` (the clearing rule's reason) and `recommendations` (the picked recommendations whose changed releases select the location). A covered entry whose every selector is a changed controller or intermediate release names the first such recommendation in `moved_by`. An appended or retargeted plan action carries the same `recommendations`. Omitted when empty |
| `plan.unconfirmed` | Planned releases after which a covered copy must be checked: `location` of the release, `copy` (the copy that can stay at its affected version; absent when any copy could come back), `package` (of that copy, or where the check stopped), `reason`, `recommendations` and, for `package_manager_can_refuse`, `refuses` (the two packages, in words). For npm, pnpm and Yarn the dependency record concerned has `clears.unconfirmed`. For the others the [page of the plan](../guides/remediation-plan.md) says it. Omitted when empty. [Rule](rules/planning.md#copies-that-come-back) |
| `plan.remaining[].hold` | The combined graph could not answer for the copy, or a plan allowance ran out before it was judged: `consolidated_graph_unknown`, `consolidated_conflict`, `consolidated_limit` or `consolidated_identity_ambiguous`. The entry keeps its own reason and has no step; `consolidated_limit` is also a project reason |
| `next_steps[].remaining_selectors` | Only on `parent-upgrade` and `manifest-edit` steps in `plan.remaining`: the copy's other selectors on the combined graph that exclude every clearing release, so the step alone does not clear the copy |

## Projected dependencies

Evaluator version 7 projects the tree a newer controller release would install from captured
registry metadata and adds these fields. Individual recommendations change only where a
release was projected. [Projection rule](rules/candidates.md#projected-trees)

| Field | Meaning |
|---|---|
| `recommendations[].projection` | Present when the selected target rests on a projected tree: `target`, `packages` (projected package versions, reused locked copies and their subtrees included), `reused` (locked copies reused where a dependency would be resolved, each with its locked subtree, whose packages count in `packages`), `fetched` (packages looked up outside the lock), `introduces` (`name`, `version`, `advisory_ids` of projected versions installed afresh, not reused locked copies, that captured advisories affect, even when the same version is locked elsewhere; empty on a selected target) and `unmet_peers` |
| `evaluated[].projected`, `evaluated[].remaining` | The trial was judged on its projected tree, which replaces the release's entry; `remaining` counts the copies it leaves and `covered` those it clears. Its `held` codes may include `projection_limit`, `projection_metadata_incomplete`, `projection_opaque_dependency`, `projection_selector_unknown`, `projection_conflict`, `projection_peer_unresolved` or `advisory_scope_partial` |
| `covered[].reason: replaced_by_target`, `target`, `becomes` | The projected tree holds the copy's package only at versions captured advisories do not affect: `target` is the projected version, and `becomes` names the reused locked copy when the clean version is one. `becomes` keeps its meaning, a locked location, on this covered entry whose replacement is clean |
| `remaining[].reason: projected_affected`, `target` | The projected tree holds an affected version of the copy's package; `target` is that version |
| `alternatives[].projected`, `kind: within_line` | An alternative judged on its projected tree: `within_line` is the installed line's newest projected release and `full_coverage` a later line's; `reason` is `introduces_affected` or `advisory_scope_partial` when the projection could not be selected for that |
| `candidates[].limits`, `projection_lookups` | `limits` names `projection_lookups` (the projection lookup allowance of 2,000, separate from the capture's) or `projection_time` (120 seconds of projection fetches) when a projection of the project reached it; `projection_lookups` counts the packages outside the lock the project looked up for projection |

The candidate inputs gain `projection_stops`: each package a projection could not look up
because the projection allowance was spent (`projection_lookups`) or its wall time had passed
(`projection_time`), keyed by npm name or registry key. A raw replay reads them and stops at
the same package, so it reproduces the live run exactly. The record notes `projected_tree`
(the row's target rests on a projection; `basis` is `plan` unless the projection has unmet
peers) and `introduces_affected` (the row was chosen over, or offers, a projection that
introduces affected versions, set only when such an alternative is listed), and the alternative reasons `introduces_affected` and
`advisory_scope_partial`, come from these fields.

For Composer they also hold `publisher_status`: what Packagist said about each locked public package,
`abandoned` with its `replacement`, or a `reason` why the status is unknown.

## Joint recommendations

Evaluator version 8 tries two or three controllers moved together and adds these fields.
Single recommendations are unchanged; `plan.actions` changes only where a picked joint target
replaces a member's action. [Joint rule](rules/planning.md#controllers-moved-together)

| Field | Meaning |
|---|---|
| `candidates[].joint` | Every tried set: `id` (`j-` and 12 hex digits of the SHA-256 of the sorted controller identities and targets), `controllers` (`manifest`, `name`, `location`, `current`, and on a successful entry the `target` it moves to), `origin` (`shared_residual`, `peer_link`, `sibling_target`, or `conflict` for [packages that refuse each other](rules/planning.md#packages-that-refuse-each-other), which can have more than three members), `status` (`candidate-found`, `none-available` or `unknown`), `reason` on a failed set (the furthest combination's, such as `no_added_coverage`, `introduces_affected`, `uncovers_planned`, `peer_incompatible`, `range_excludes` or `no_trial_release`), `covered` (the copies the combination clears that the plan's single recommendations do not), `added` (their number), `remaining` (copies in the controllers' subtrees it leaves), `actions`, `unmet_peers` (judged with every controller moved), `trials` (combinations tried), `requires_resolution` and `release_evidence` (each target release). Omitted when no set was tried |
| `plan.joint` | The IDs of the joint recommendations the plan picked, in set order |
| `next_steps[].release` | When no release is free of advisories: the best one (`version`) and the advisories that name it (`named_by`, with `id`, `severity`, and `undecided` when the text does not settle it) |
| `plan.actions[].follows` | Installed packages that no action moves and that have to move with this one: `package`, `location`, `current`, and `target`, left out when no release is known to fit |
| `plan.actions[].joint` | The picked joint recommendation the action belongs to; its actions must be applied together |
| `plan.actions[].basis`, `prerequisite`, `prerequisite_reason` | Set on a package action of a plan that moves Node.js or PHP when the action's target release is not shown to work on the current runtime: `basis: runtime` and `prerequisite: runtime-upgrade`, with `prerequisite_reason: release_requirement_unknown` when [what the target release needs](rules/runtime.md#prerequisite-links) was not read or cannot be matched; no reason when the release is admitted only on the moved line. On a Python plan with a projection, an action only the projection finds is appended with `basis: projected` and `prerequisite: runtime-upgrade`. When the current runtime is not known, there is no runtime action: the `basis` stands with `prerequisite_reason: current_runtime_unknown` and without a `prerequisite`. Absent on an action admitted on the current line, on one whose target release declares no runtime requirement (under any current runtime) and on the runtime action |
| `plan.excluded[].reason: superseded_by_joint` | A picked single recommendation whose lower target a joint pick replaced |
| `candidates[].reasons: joint_limit` | More than 32 sets existed; the first 32 in set order were tried |

## Vendored copies

Evaluator version 9 routes copies vendored inside another package at the declared dependencies
that bring their owner. [Vendored copies](rules/planning.md#vendored-copies)

| Field | Meaning |
|---|---|
| `candidates[].vendored` | One entry per owner of affected vendored copies: `owner` (`name`, `version`, `location`, and `copy`, the owner's own copy ID when it is affected), `copies`, `copy_ids` (at most 50) and `more`, `worst_band`, `controllers` (`manifest`, `name`, `chain` of package names from the declaration to the owner, `outcome` and `target`), `outcome` (`owner_removed`, `owner_updated_verified`, `owner_updated_unverified`, `owner_overridden`, `owner_kept`, `no_later_release`, `shared_owner` or `unknown`) and `route` (`kind` `controller-upgrade`, `owner-override`, `replace-controller` or `none`, with `controller`, `package`, `target`, `outcome` and `reason`). Omitted when the project has none |
| `covered[].reason: vendored_owner_removed` | The release no longer reaches the copy's owner on any path and installs no other release of it |
| `plan.remaining[].reason` of a vendored copy | `vendored_owner_removed` (with a `parent-upgrade` step to a controller release above the plan's target that removes the owner but is not the controller's target), `vendored_owner_update_unverified`, `vendored_owner_override_unverified`, `vendored_owner_kept`, `vendored_no_route`, `vendored_owner_shared`, `verified_archive`, `affected_release`, a projection stop reason, or `bundle_unverified` when no controller of the group was projected |
| `next_steps[].action: owner-upgrade` | Move the controller (`package`) to `target`, which installs the owner at `owner` (`name`, `version`); `verify: "inspect-artifacts"` |
| `next_steps[].action: owner-override` | Force the owner (`package`) to `target`; `verify: "inspect-artifacts"` while its archive is unverified |

## Overrides and eligibility

Evaluator version 10 treats a verified root npm or plain pnpm override as the selector of the
package it names, skips a parent release that keeps the locked child, forecasts a refresh by the
override's range, and prefers an in-range refresh verified by resolving the refreshed child's
own dependencies to a breaking release that covers no more copies, which stays as the
`full_coverage` alternative; it adds no field. [Overrides](rules/candidates.md#overrides)

A deprecated npm release is never a new target or step. The run's `options.min_release_age`
records the floor (`--min-release-age`, default `24h`), and replay uses it with the saved
assessment time, so the answer does not change as releases age.

## Saved candidate inputs

The raw manifest binds normalized release and artifact evidence through `candidate_inputs`:
`raw/remediation-inputs.json.gz`, gzip without a file name or time, whose digest covers the
compressed bytes and whose 256 MiB limit applies to the decompressed bytes. The inputs leave
out only unknown values; a known-empty map or list is written as `{}` or `[]`, and `integrity`
and `tarball` are kept as captured. Inputs written before this layout are uncompressed, use
explicit `null` for unknown and list `omitted_fields`, which are read as known-empty. The
decompressed inputs are described by
[`zazzles.audit.candidate-inputs.v1.schema.json`](../schema/zazzles.audit.candidate-inputs.v1.schema.json).
With OSV selected, each package entry in those inputs also carries `advisories`, every
non-withdrawn OSV advisory published for the package, with `advisories_checked` or an
`advisory_reason` such as `advisories_offline`, `advisories_unavailable` or `advisories_limit`.
The checked flag requires a valid OSV response for every page, including valid empty results.
If a page is invalid, the package records `advisories_unavailable` and omits partial advisory
results. An npm release records its registry `published` time, and `publish_times_read` marks a package
entry read by a build that captures them; a cached entry without it is fetched again, or
expires when offline. A package entry records `repository`, the packument's `repository` (npm),
`project_urls` (PyPI) or `source.url` (Packagist), only when it is an `https` URL with a host
and no user information, query or fragment, at most 200 bytes, with `git+` and `.git` removed.

For Python, `target_requirements` holds what PyPI states that each recommended release requires, by
`name@version`: `fetched` and the sorted `requirements`, or a `reason` why they are unknown. Audit
reads them after the recommendations are made, and no recommendation uses them. They supply
[the pins that have to move](rules/ecosystems.md#pins-that-have-to-move). The field is absent when no
such release was considered, as in bundles of older builds.

Also for Python, `python_set_inputs` holds what the search for
[one set of versions](rules/ecosystems.md#one-set-of-versions-for-a-requirements-file) read. `releases`
has, by `name@version`, what a release needs, the Python versions it allows, its wheel tags, its upload
time and whether it is withdrawn, or a `reason` why its needs are unknown. With `no_wheel`, `source` says why its source
archive does not give them either. `indexes` has, by package, its
releases and, for a pin, the advisories of OSV. A replay searches again in these facts, so it gives the
same set. No recommendation uses them. The field is absent when Audit did not search.

## Replay and registry provenance

Versions 2 to 5 capture `candidate_evaluation_version` and `candidate_assessed_at`, and
versions 3 to 5 also record `candidate_evaluation_version` in the companion. `ingest --raw`
reads only its own evaluator version. `ingest --raw <dir> --reevaluate --out <new>` accepts a
saved bundle of another evaluator, runs the current evaluator on its saved inputs with the saved
assessment time and options, makes no request, answers a package the inputs lack as
`metadata_limit` and records that answer in the new inputs, and stamps `reevaluated_from` with
the saved `candidate_evaluation_version` and the `run_sha256` of the saved `raw/run.json`. Replay
checks the saved options and evidence times, selects the recorded evaluator, and re-derives
the companion before validating its bytes. An absent evaluator marker identifies the
original evaluator. Replay and report regeneration use saved evidence and make
no registry requests. Report regeneration needs the raw bundle to validate recommendations. Registry documents are cached in the shared cache, not in the bundle.
Legacy npm cache records carry npm public-registry identity through their original schema
and still require proof of public provenance from the locked input. PyPI and Packagist
records use distinct registry and package keys. A Packagist release records its `conflicts`
constraints and sorted `provides` and `replaces` names. A conflict with a locked version
holds the release as `conflicting_dependency`, and a change to the names its installed
release provides or replaces holds it as `virtual_dependency_changed`. The copy declarations
record `uncaptured_overrides`, the packages a scoped or nested root override can pin. Their
copies are held as unverified overrides. `environment_sources` records where each runtime
binding came from: `pin`, `engines`, `ancestor-pin:<dir>` or `ancestor-engines:<dir>` for
Node.js; a nested project inherits the nearest version file or `engines.node` up to the
target root. For PHP, `runtime.current_source` reports `platform`, `require` or `platform-disabled`. When another file states
the version, `runtime.current_source` is [that file](#where-the-version-comes-from).
