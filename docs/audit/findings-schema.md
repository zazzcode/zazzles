# Dependency Audit data formats

[Dependency Audit documentation](README.md)

## Findings schema

`findings.json` uses schema identifier `zazzles.audit/v1`, described by
[`zazzles.audit.v1.schema.json`](schema/zazzles.audit.v1.schema.json). Consumers should inspect
project status and discovery coverage before interpreting counts.

| Key | Meaning |
|---|---|
| `schema` | Findings schema identifier |
| `generated_at` | RFC 3339 time at which this findings file was generated |
| `audit_version` | Original producer version, or `dev` for a local build |
| `target` | Base name of the repository |
| `target_revision` | Checkout commit SHA, when available |
| `scope` | Requested scope, `all`, `prod` or `dev` |
| `fail_on` | Saved severity threshold, when configured |
| `discovery_incomplete` | True when discovery left part of the repository unwalked or unaudited; `limits` names what |
| `layout` | `empty`, `single`, `workspace` or `monorepo` |
| `ecosystems` | Sorted ecosystems detected, including excluded projects |
| `limits` | Run and project limitations |
| `projects` | Sorted by target-relative directory, then ecosystem |
| `run` | Effective options, producer and tool provenance, and subsequent enrichment steps |
| `totals` | Repository counts with each unit identified |
| `remediation` | Installed copy assessment states and the optional companion reference |
| `platform` | Database driver, server, container declarations and bound image OS evidence when present |
| `runtimes` | The runtime lifecycle of every recognized project, derived from the saved declarations; absent from bundles written before lifecycle capture |

The `run` and `totals` fields are optional for older bundles. Older audit binaries that
strictly validate fields may reject newer bundles.

### Schemas and encoding

Each JSON file of a bundle has a JSON Schema (draft 2020-12), published under
[`schema/`](schema/) and embedded in the audit binary:

| File | Schema |
|---|---|
| `findings.json` | [`zazzles.audit.v1.schema.json`](schema/zazzles.audit.v1.schema.json) |
| `remediation.json` | [`zazzles.audit.remediation.v1.schema.json`](schema/zazzles.audit.remediation.v1.schema.json) |
| `raw/run.json` | [`zazzles.audit.run.v1.schema.json`](schema/zazzles.audit.run.v1.schema.json) |
| `raw/remediation-inputs.json.gz`, decompressed | [`zazzles.audit.candidate-inputs.v1.schema.json`](schema/zazzles.audit.candidate-inputs.v1.schema.json) |
| `runtime_schedules.snapshot` in `raw/run.json` | [`zazzles.audit.runtime-schedules.v1.schema.json`](schema/zazzles.audit.runtime-schedules.v1.schema.json) |
| Each line of `dependencies.jsonl` | [`zazzles.audit.dependency.v1.schema.json`](schema/zazzles.audit.dependency.v1.schema.json) |
| `raw/comparison-context.json`, and the `--comparison-context` declaration | [`zazzles.audit.comparison-context.v1.schema.json`](schema/zazzles.audit.comparison-context.v1.schema.json) |
| Each line `audit compare` prints | [`zazzles.audit.comparison.v1.schema.json`](schema/zazzles.audit.comparison.v1.schema.json) |
| The `audit compare --objective` file | [`zazzles.audit.comparison-objective.v1.schema.json`](schema/zazzles.audit.comparison-objective.v1.schema.json) |
| `evidence.json` | [`zazzles.audit.evidence.v1.schema.json`](schema/zazzles.audit.evidence.v1.schema.json) |
| `audit compare --format evidence`, and its `--advisory` or `--library` lookup | [`zazzles.audit.comparison-evidence.v1.schema.json`](schema/zazzles.audit.comparison-evidence.v1.schema.json) |

The schemas use only `$schema`, `$id`, `$defs`, local `$ref`, `type`, `properties`, `required`,
`additionalProperties`, `items`, `enum`, `const`, `oneOf` discriminated by a `const` property,
`minimum`, `maxItems`, `pattern` and `description`. Objects are closed
(`additionalProperties: false`), except the input records `inputs[]`, `python_inputs[]` and
`python_markers` of `findings.json`. Fields that are deprecated keep their schema entry, and the
entry's description begins with or contains `Deprecated:`.

A bundle is validated in one of two modes chosen from its own `raw/run.json`. It is **current**
when it uses the single-copy layout below and its `candidate_evaluation_version` equals the
build's evaluator or is absent. Otherwise it is **legacy**: every object accepts unknown
properties and only the top-level `schema` is required, while the types, enums and patterns of
known properties still apply. No command refuses a bundle that is valid in legacy mode.

`findings.json` and `remediation.json` are compact: `encoding/json` without indentation and one
trailing newline. `--pretty` on `run`, `ingest` and `enrich` indents both by two spaces and is
recorded as `run.options.pretty`; `ingest --raw` writes a bundle the way its record says.
`raw/run.json` stays indented.

### Run provenance

`findings.json` and `raw/run.json` carry the same `run` record when raw evidence exists.

| Key | Meaning |
|---|---|
| `command` | Original `run` or external-file `ingest` command |
| `options` | Effective `scope`, `ecosystems` filter, `fail_on`, `sources`, `offline`, `max_age`, `remediation_facts`, `min_release_age` (with remediation facts), `inspect_artifacts`, `package_freshness`, and `package_freshness_include`. Live runs also record `timeout` and `no_input`. Durations use Go duration syntax. |
| `args` | Equivalent normalized option tokens. Supply target, output and external input arguments separately. The same options can produce updated results when sources change. |
| `build` | Binary `audit_version`, and `vcs_revision` and `vcs_modified` when carried by the build |
| `tools` | Version evidence for tools with captured passes. `origin` is `observed` or `supplied`. Optional `runtime` has a `name` and `version` when the audit has existing runtime evidence. |
| `prompt_allowed` | Whether the audit could offer the lockfile prompt after CLI and environment checks |
| `steps` | Completed `enrich` operations in order. Each step records its own `build`, `args` and advisory `options`. |

The provenance object excludes paths, raw command arguments and environment values. A record
with enrichment steps only means the original settings are unknown. Raw replay preserves the
saved provenance and rebuilds totals from the applicable evidence.

### Repository totals

| Key | Unit |
|---|---|
| `records`, `records_prod`, `records_dev` | Project-specific affected package-version records and their scope |
| `records_with_fix`, `records_without_fix` | Affected records partitioned by `fix.available` |
| `copies` | Count of affected installed copies when the selected findings have complete copy evidence |
| `advisories` | Repository-distinct advisory IDs by display severity |
| `advisories_prod`, `advisories_dev` | Distinct IDs within each scope. The same ID can occur in both scopes. |
| `advisories_by_tool_severity` | Repository-distinct IDs by tool label; use `advisories` when quoting one severity split, since it applies `band_source` |
| `occurrences` | One count by display severity for each record and advisory ID pair |
| `project_advisory_sum` | Sum of project-distinct advisory counts by display severity |
| `band_source` | `ordering` when advisory details are enabled, with per-advisory tool fallback. Otherwise `tool`. |

Severity groups have integer `critical`, `high`, `moderate`, `low`, `info` and `unknown`
counts. Duplicate IDs use the strongest band for the unit being counted. The ID is the npm
registry advisory ID when present or the first original tool ID. Enrichment aliases do not merge
IDs. The per-project `counts` field retains the tool labels. Abandoned-only package records
appear in maintenance reporting.

### Installed copy evidence

For supported npm and pnpm lockfiles, the `remediation.json` companion can enumerate all
locked instances of flagged package names. The findings `remediation` record uses a fixed
`path`, `sha256` and `schema` when the companion exists. Each entry under `projects` records
the `dir`, `ecosystem`, copy coverage in `copies` and, when applicable, `reasons`.
Coverage is `computed`, `partial`, `unsupported` or `not_requested`. A package-version
record has `affected_copies` when its affected copy count is established. The companion is
described by [`zazzles.audit.remediation.v1.schema.json`](schema/zazzles.audit.remediation.v1.schema.json).

The `zazzles.audit.remediation/v1` companion preserves `location`, `scope`, version and
assessment (`affected`, `clear`, or `unknown`). A `record` links an affected copy to its
library, `dependents` describe resolving edges, and `paths` show short routes from controlling
manifests. Unresolved or excluded copies include a reason. The optional `bundle_owner` and
`override` properties carry only supported evidence. A declared override's `verified` flag
distinguishes a projected constraint from evidence it produced the lockfile. The raw manifest
references a bounded `copy_declarations` projection when captured, and the project's usage
scan as `usage_evidence` ([Usage evidence](#usage-evidence)). Raw replay checks the
companion digest and the original evidence used to produce the copy assessment.

Each copy carries a version-free `id` and the `anchor` it is built from, so a copy keeps its ID
when it is upgraded. The anchor is the repository-relative manifest path followed by the
dependency names along the copy's shortest path, joined by `>`, for example
`package.json>express>body-parser>qs`. A name is the one the parent uses, so an alias
(`"b": "npm:a@1"`) has its own anchor. Among equally short paths the byte-first is used. When
two copies of a project share an anchor, each appends `#` and its location; a copy without a
path uses `unattributed>` and its location; both carry `anchor_fallback: true` and change ID
when the location does. The `id` is `c-` and the first 10 hex digits of the SHA-256 of `dir`,
`ecosystem` and the anchor, separated by newlines, or 16 digits for copies whose 10 digits
collide. A copy's ID also changes when the path its anchor uses disappears or a shorter or
byte-earlier path appears.

Each copy's optional `members` array records the members that reach it as `{dir, scope}`,
sorted by directory. Directories are relative to the project and include the root as `.`.
Each assessed project records `member_closures` with the member and the linked members it
reaches. When the graph cannot distinguish member reach, the project may record
`member_attribution_unavailable` with the reason.

### Candidate evidence

With `--remediation-facts`, project coverage includes `candidates`. The companion can
include one assessment per affected copy and groups keyed to an exact proposed release.
The `action` describes what changes, `change_size` describes the version difference, and
`status` describes the availability of evidence. A `none-available` result means the
eligible releases were exhausted with evidence. An `unknown` result identifies a gap through
its `reason`. Each group identifies covered and uncovered copy locations. The groups are
deprecated in favour of recommendations.

The evaluator's ledger, each release's outcome in search order, is not written to
`remediation.json` any more; the deprecated `ledger` field remains in the schema for older
companions. With `--evaluation-trace`, `run`, `ingest` and `enrich` write
`raw/evaluation-trace.jsonl.gz` and record its `path` and `sha256` as `evaluation_trace` in
`raw/run.json`. Each line holds one outcome per project, `action`, package, `version`,
`result`, `reason`, `basis`, `integrity` and edge results, with the `copies` (IDs, or
`locations` for copies without an ID) that share it; each edge is written once as its own line
with an `e-` ID. Read it with `gunzip -c`. No command reads the trace and a replay does not
reproduce it.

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

Evaluator version 3 adds planner-facing fields, and version 4 adds the rows from `resolves_to`
onward and checks every target against every published advisory:

| Field | Meaning |
|---|---|
| `alternatives[].kind` | `minimum` names the lowest candidate release that covers the controller's own copy when the chosen target is higher; patch alternatives omit it |
| `runtime_option` | The lowest controller release that clears the controller's own affected copy but needs a newer runtime, with its `engines`; only when the controller is itself affected |
| `remaining[].next_steps` | What would clear a copy the recommendation leaves: `refresh`, `manifest-edit`, `parent-upgrade`, `override` (npm and pnpm only), `upgrade-blocked` or `replace`, each with the package, location, exact target, blocking selectors and reason |
| `plan` | One project plan built from the recommendations: picked recommendation IDs, deduplicated `actions` with the recommendations each serves, `conflicts` naming a recommendation left out because it wants a different target for a package an earlier pick changes, `covered` locations, `covered_copies` (the copy ID of each covered location, in the same order) and `remaining` copies |
| `next_steps[].resolves_to`, `resolves_status` | On a `refresh` step and a `range-refresh` action: the release the package manager selects today, the highest stable release every selector admits, and whether it `clears`, is `affected` or is `unknown` against every captured advisory |
| `plan.excluded` | Each recommendation the plan leaves out, with `conflict`, `no_added_coverage` or the recommendation's own status |
| `evaluated[].blockers` | For a controller release held by `range_excludes`, the excluding selectors as `<declaring package> → <package> <range>`, at most five and a `+N more` entry |
| `installed_deprecated` | The registry's deprecation flag for the controller's installed release, when known |
| `covered[].reason: removed_by_target` | The copy leaves the install because no changed release declares its package |
| `runtime` | The project's runtime baseline: the bound version and its source, support status and end date, the recommended supported line, the version the recommendations were evaluated on, the schedule source, and `impact`, the locked packages, manifest and platform pin whose runtime range excludes the recommended line; `impact_unavailable` marks a lockfile Audit could not read for a listed line, the recommended one or the current one. For a Node.js or PHP baseline with a bound or moved runtime, an absent or empty `impact` means nothing excludes the recommended line or the current one. Python baselines and a `platform-disabled` PHP baseline compute no impact, so there an absent `impact` means not checked. `current_eol` and `recommended_eol` are the first unsupported day (`YYYY-MM-DD`) or month (`YYYY-MM`), with `current_end_precision` and `recommended_end_precision` `day` or `month`. `schedule_id`, `schedule_sha256` and `schedule_retrieved` identify the schedule snapshot saved inline in `raw/run.json` as `runtime_schedules`; the legacy snapshot has no retrieval date. `limits` lists `schedule_assumed:<id>`, `schedule_stale:<runtime>`, `schedule_future`, `recommended_below_locked_minimum` (a recommended-line impact row has `requires_newer`), `no_line_with_twelve_months` (no line, at or above an end-of-life or ending current one when the runtime may move, has twelve months of security support left, so the recommended line is empty or not a forward move) or `runtime_lifecycle_unavailable` (the runtime lifecycle object could not be derived on the bundle's schedule, so `conflicts` and `observed` are empty and not evaluated). `current_basis` is `exact`, `line`, `floor` or `unbound` for Node.js, PHP and Python; a Python `.python-version` or lock record and a floor as written (`>=3.9` gives the line `3.9`) are never padded, and `python_current_conflict:<local>\|<lock>` in `limits` marks a local and a lock value on different lines; `current_source: platform-disabled` marks `config.platform.php: false`. `projections` holds, for a Python baseline on an end-of-life, ending or unbound line with a recommendation, the [projected assessment](rules.md#how-targets-are-chosen-on-real-graphs) of the recommended line: `line`, `tested` (`{kind: range, admitted}`), `status` (`compatible`, `conditional`, `blocked`, `unknown`), `changes` (`{recommendation, current: {status, reason}, projected: {status, target, reason}}`), `blockers` (`{kind, package, version, file, requires}`), `edges` (`{from, to, marker, change, locked, affected, group}`), `regeneration` (`{file, reason}`) and `limits`; it never changes the current assessment. Impact is also listed for the current bound value, even with no move; each row has `line`, the line key it was evaluated on, and `reason`: `requires_newer` (every admitted release is on a newer line), `requires_newer_patch` (the current line is admitted only from a later patch than the bound value; never sets the limit) or `excludes_line` (an upper bound or exclusion removes the line). `conflicts` holds `{environment, declarations, lines}` for each lifecycle row whose declarations disagree, and `observed` holds `{environment, version, line, status, end, end_precision}` for each measured release; both are always present and never change the binding |

A step names the highest compatible clearing release. A `refresh` keeps its target within what
the current selectors admit. An `upgrade-blocked` step names the lowest clearing release that cannot be installed as the
project stands and why, such as `runtime_unbound:ext-xml`. A `replace` step means no release
clears the copy; its reason ends in `_deprecated`
when the newest release is deprecated. A `parent-upgrade` step names the lowest parent release
whose declaration admits a clearing version, and its reason names that version. When the bound
runtime is end-of-life, ends within a year or is unbound, the recommendations are evaluated on
the recommended runtime line, such as `24.x`, taken as its newest release, and the plan starts
with a `runtime-upgrade` action. The recommended line is the oldest one with at least a year of support left at the assessment time, so the
move is as small as possible. Schedules are pinned in the audit binary for Node.js, PHP and
Python; Python reports status and a recommendation without rebinding. Evaluator version 11
saves the schedule snapshot in the bundle and replays on it. Evaluator 11 also adds the baseline
fields `current_basis`, `conflicts` and `observed`, `line` and `reason` on `impact` rows with
rows for the current line, the limits `recommended_below_locked_minimum` and
`runtime_lifecycle_unavailable`, a visible baseline for a disabled PHP platform, the plan
action fields `basis`, `prerequisite` and `prerequisite_reason`, the Python current binding and
the Python `projections`.
[Schedule rules](rules.md#how-targets-are-chosen-on-real-graphs)

Evaluator version 5 judges next steps on the graph each recommendation's plan produces and
adds these fields. [Real-target rules](rules.md#how-targets-are-chosen-on-real-graphs)

| Field | Meaning |
|---|---|
| `candidates[].release_age` | The effective minimum release age for an npm or pnpm project, as `minutes` and `source`: `zazzles-floor`, `pnpm-workspace.yaml`, `.npmrc` or `pnpm-11-default`. Absent when no minimum applies. When present it equals the project's [`release_age_policy.effective`](#projects) |
| `actions[].change_size`, `refactor_required` | `change_size` is the version difference on every action with a current and target release. `refactor_required` is `true` on the controller's own action, unless it is a range refresh, when the change crosses a major or a minor below 1.0 |
| `actions[].unmet_peers` | Peers that a release the plan installs requires and an installed copy does not satisfy, as `dependent version → peer selector (installed version)`. Reported only; they do not hold the recommendation |
| `next_steps[].current`, `change_size`, `refactor_required` | The installed release the step changes (for a parent upgrade, the parent's release once the plan is applied) and the difference to `target`, on every step with a target. The refactor flag is set on a `manifest-edit`, `parent-upgrade`, `override` or `upgrade-blocked` step that crosses a major or a minor below 1.0 |
| `next_steps[].through` | On a `parent-upgrade` of a grandparent: the releases the package manager is expected to install below it, as `name version`, down to the clearing copy |
| `next_steps[].reason: release_too_new:<published>` | The lowest clearing release is younger than the minimum release age; the reason ends with its publish time |
| `remaining[].reason: becomes_locked_copy`, `becomes` | Once the plan is applied the copy resolves to another locked copy that is still affected; `becomes` names that location and `target` its version, and that copy's entry carries the steps |

Evaluator version 6 judges the plan on the graph all its picked recommendations produce
together and adds these fields; the individual recommendations are unchanged.
[Plan rule](rules.md#how-targets-are-chosen-on-real-graphs)

| Field | Meaning |
|---|---|
| `plan.reconciled` | Locations, in location order, whose disposition or plan action changed on the combined graph: `location`, `copy`, `name`, `version`, `change` (`covered`, `uncovered` or `retargeted`), `reason` (the clearing rule's reason) and `recommendations` (the picked recommendations whose changed releases select the location). A covered entry whose every selector is a changed controller or intermediate release names the first such recommendation in `moved_by`. An appended or retargeted plan action carries the same `recommendations`. Omitted when empty |
| `plan.remaining[].hold` | The combined graph could not answer for the copy: `consolidated_graph_unknown`, `consolidated_conflict`, `consolidated_limit` or `consolidated_identity_ambiguous`. The entry keeps its own reason and has no step; `consolidated_limit` is also a project reason |
| `next_steps[].remaining_selectors` | Only on `parent-upgrade` and `manifest-edit` steps in `plan.remaining`: the copy's other selectors on the combined graph that exclude every clearing release, so the step alone does not clear the copy |

Evaluator version 7 projects the tree a newer controller release would install from captured
registry metadata and adds these fields. Individual recommendations change only where a
release was projected. [Projection rule](rules.md#how-targets-are-chosen-on-real-graphs)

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

Evaluator version 8 tries two or three controllers moved together and adds these fields.
Single recommendations are unchanged; `plan.actions` changes only where a picked joint target
replaces a member's action. [Joint rule](rules.md#how-targets-are-chosen-on-real-graphs)

| Field | Meaning |
|---|---|
| `candidates[].joint` | Every tried set: `id` (`j-` and 12 hex digits of the SHA-256 of the sorted controller identities and targets), `controllers` (`manifest`, `name`, `location`, `current`, and on a successful entry the `target` it moves to), `origin` (`shared_residual`, `peer_link` or `sibling_target`), `status` (`candidate-found`, `none-available` or `unknown`), `reason` on a failed set (the furthest combination's, such as `no_added_coverage`, `introduces_affected`, `uncovers_planned`, `peer_incompatible`, `range_excludes` or `no_trial_release`), `covered` (the copies the combination clears that the plan's single recommendations do not), `added` (their number), `remaining` (copies in the controllers' subtrees it leaves), `actions`, `unmet_peers` (judged with every controller moved), `trials` (combinations tried), `requires_resolution` and `release_evidence` (each target release). Omitted when no set was tried |
| `plan.joint` | The IDs of the joint recommendations the plan picked, in set order |
| `plan.actions[].joint` | The picked joint recommendation the action belongs to; its actions must be applied together |
| `plan.actions[].basis`, `prerequisite`, `prerequisite_reason` | Set on a package action of a plan that moves Node.js or PHP when the action's target release is not shown to work on the current runtime: `basis: runtime` and `prerequisite: runtime-upgrade`, with `prerequisite_reason: current_runtime_unknown` when the current runtime is unbound and `release_requirement_unknown` when the target release has no release evidence or its requirement cannot be matched; no reason when the release is admitted only on the moved line. On a Python plan with a projection, an action only the projection finds is appended with `basis: projected` and `prerequisite: runtime-upgrade`. Absent on an action admitted on the current line, on one whose target release declares no runtime requirement (under any current runtime) and on the runtime action |
| `plan.excluded[].reason: superseded_by_joint` | A picked single recommendation whose lower target a joint pick replaced |
| `candidates[].reasons: joint_limit` | More than 32 sets existed; the first 32 in set order were tried |

Evaluator version 9 routes copies vendored inside another package at the declared dependencies
that bring their owner. [Vendored copies](rules.md#how-targets-are-chosen-on-real-graphs)

| Field | Meaning |
|---|---|
| `candidates[].vendored` | One entry per owner of affected vendored copies: `owner` (`name`, `version`, `location`, and `copy`, the owner's own copy ID when it is affected), `copies`, `copy_ids` (at most 50) and `more`, `worst_band`, `controllers` (`manifest`, `name`, `chain` of package names from the declaration to the owner, `outcome` and `target`), `outcome` (`owner_removed`, `owner_updated_verified`, `owner_updated_unverified`, `owner_overridden`, `owner_kept`, `no_later_release`, `shared_owner` or `unknown`) and `route` (`kind` `controller-upgrade`, `owner-override`, `replace-controller` or `none`, with `controller`, `package`, `target`, `outcome` and `reason`). Omitted when the project has none |
| `covered[].reason: vendored_owner_removed` | The release no longer reaches the copy's owner on any path and installs no other release of it |
| `plan.remaining[].reason` of a vendored copy | `vendored_owner_removed` (with a `parent-upgrade` step to a controller release above the plan's target that removes the owner but is not the controller's target), `vendored_owner_update_unverified`, `vendored_owner_override_unverified`, `vendored_owner_kept`, `vendored_no_route`, `vendored_owner_shared`, `verified_archive`, `affected_release`, a projection stop reason, or `bundle_unverified` when no controller of the group was projected |
| `next_steps[].action: owner-upgrade` | Move the controller (`package`) to `target`, which installs the owner at `owner` (`name`, `version`); `verify: "inspect-artifacts"` |
| `next_steps[].action: owner-override` | Force the owner (`package`) to `target`; `verify: "inspect-artifacts"` while its archive is unverified |

Evaluator version 10 treats a verified root npm or plain pnpm override as the selector of the
package it names, skips a parent release that keeps the locked child, forecasts a refresh by the
override's range, and prefers an in-range refresh verified by resolving the refreshed child's
own dependencies to a breaking release that covers no more copies, which stays as the
`full_coverage` alternative; it adds no field. [Overrides](rules.md#how-targets-are-chosen-on-real-graphs)

A deprecated npm release is never a new target or step. The run's `options.min_release_age`
records the floor (`--min-release-age`, default `24h`), and replay uses it with the saved
assessment time, so the answer does not change as releases age.

The raw manifest binds normalized release and artifact evidence through `candidate_inputs`:
`raw/remediation-inputs.json.gz`, gzip without a file name or time, whose digest covers the
compressed bytes and whose 256 MiB limit applies to the decompressed bytes. The inputs leave
out only unknown values; a known-empty map or list is written as `{}` or `[]`, and `integrity`
and `tarball` are kept as captured. Inputs written before this layout are uncompressed, use
explicit `null` for unknown and list `omitted_fields`, which are read as known-empty. The
decompressed inputs are described by
[`zazzles.audit.candidate-inputs.v1.schema.json`](schema/zazzles.audit.candidate-inputs.v1.schema.json).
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
target root. For PHP, `runtime.current_source` reports `platform`, `require` or `platform-disabled`.

### Digest and dependency records

`digest.md` (format `zazzles.audit.digest/v1`) and `dependencies.jsonl` are built from
`findings.json`, `remediation.json`, the saved lockfile and the saved candidate inputs, so
`ingest --raw` reproduces both byte for byte. `dependencies.jsonl` holds one compact object
per line, each valid against
[`zazzles.audit.dependency.v1.schema.json`](schema/zazzles.audit.dependency.v1.schema.json).
A record has a 4,096-byte budget for fields other than the workspace member lists.
`other_members`, `clears.members`, `leaves.members` and `group.members` can extend the
whole line to 64 KiB. The file uses this order: per project in directory order, the table rows by `order`, then `package`
records by ID, then `residual-group` records by ID.

| Kind | ID | Kind-specific object |
| --- | --- | --- |
| `dependency` | `dep:<manifest path>:<name>` | the fields sit at the top level: `name`, `declared`, `declared_in`, `installed`, `installed_deprecated`, `own_copy_affected`, `opaque`, `usage`, `target`, `code_change`, `alternatives`, `residual`, `joint_clears`, `fallback` |
| `runtime` | `rt:<dir>:<runtime>` | `runtime`: `name`, `current`, `current_status`, `recommended`, `recommended_eol`, `impact`, `impact_more` |
| `set` | `set:<dir>:refresh`, `:parent`, `:override` | `set`: `members`, `members_more`, `packages`, `locations` |
| `package` | `pkg:<dir>:<set>:<name>` | `package`: `name`, `from`, `to` (the one target, when every location has it) or `moves` (`from`, `to`, `locations`, at most 20, `moves_more`), `locations`, `predicted_status`, `controllers`, `controllers_more`, `set_id` |
| `residual-group` | `res:<dir>:shared:<package>`, `res:<dir>:vendored:<owner>`, `res:<dir>:unattributed`, `res:<dir>:selection:<package>` | `group`: `by`, `controllers`, `owner`, `packages`, `packages_more`, `by_reason`, `worst_band`, `route`, `refs`, `more` |

No ID holds a version. The common fields are `schema`, `kind`, `id`, `order`, `project`
(`dir`, `ecosystem`, `tool`, `manifest`), `scope`, `affected` (`copies`, `by_band`, `prod`,
`dev`, `unknown`, `shared`), `advisories` (`ids`, `more`, `kev`, `epss_max`), `action`
(`class`, `target`, `change`, `manifest_edit`, `commands`, `commands_more`, `command_reason`, `cwd`,
`requires`, `with`, `recommendation`), `standalone_clears`, `clears` (`copies`, `by_band`,
`via`, `refs`, `more`), `leaves` (`copies`, `by_band`, `by_reason`, `groups`, `groups_more`,
`refs`, `more`), `open_after`, `basis` (`plan`, `step`, `usage`), `notes` and
`ecosystem_detail`; a `package` record has no `order`, `standalone_clears`, `leaves` or
`open_after`, and a `residual-group` record no `action`, `clears`, `leaves` or `basis`. Each
bounded preview list carries a sibling count of what was cut. Workspace member lists remain complete. A set record's `action.commands`
is cut only when the record would otherwise exceed its byte budget: a refresh or parent set's
update command is first split into commands of at most 20 names in member order, then
commands are dropped from the end, an override set keeping its closing lockfile command last,
and `action.commands_more` counts what was dropped. Every member `package` record carries its
own commands, and `digest.md` always prints the set's whole command. As the last step, a record still over its byte budget
is cut one item at a time from the end of a list into its sibling count: a dependency
record cuts `ecosystem_detail.vendored_owners`, then `residual[].packages` (the entry listing the most first), then `residual[].refs`
(the same way), `leaves.refs`, `joint_clears.refs` and `clears.refs`, then folds its last `residual[]` entry into
`other` as the eight-entry cap does; a package record cuts `clears.refs`,
`ecosystem_detail.locations`, `package.controllers`, then `package.moves`; a set record cuts
`clears.refs`, then `set.members`; a runtime record cuts `runtime.impact`; a residual group
cuts `group.packages`, then `group.controllers`; a dependency record whose residual list is
already folded then cuts `usage.mentions`, then the last `usage.surfaces[*].where` location of
the last surface in the `Used` order. Every copy stays counted. A record that still
does not fit writes neither file and `limits` records `digest_record_over_cap`. A residual `route` is `class`,
`package`, `target` and `change`, and each `residual[]` entry records `scope` from its own left
copies by the rule rows use; reason codes match `^[a-z0-9_]+$` and never hold package
text. The members of a picked joint recommendation keep their rows; `action.with` names the
other members, and `joint_clears` (`copies`, `by_band`, `refs` at most 20 in copy ID order,
`more`) appears only on the member last in canonical order, counting the copies only the
combination clears, which are part of its `clears`. That record carries the note
`joint_clears_counted_here` and the earlier members `joint_clears_counted_at_last`. A vendored
group left open is a `residual-group` with `group.by: vendored-owner`, ID
`res:<dir>:vendored:<owner name>` and `group.owner`; its `route` is `override` of the owner, a
`major` or `parent-led` move of the controller, `replace` of the controller or `none`. The
record of the controller a group's route names carries `vendored_owner_no_later_release` or
`vendored_owner_kept`, and every dependency reaching an open group lists
`ecosystem_detail.vendored_owners` (`owner`, `version`, `copies`, at most 20, with
`vendored_owners_more`), which the byte fit cuts first. The full
contract is section 7 of the Audit 13 initiative.

`clears.members`, `leaves.members` and `group.members` list the workspace members that
reach the copies counted by those objects. The lists cover all counted copies, including
copies omitted from the bounded reference lists. A selected action record can also carry
`other_members`, the project-relative directories outside the selected closure that the
action reaches.

### Run evidence

`evidence.json` (schema `zazzles.audit.evidence/v1`, `kind` `run`, `algorithm`
`audit-evidence-1`) states, in one compact file, what is exposed in which unit and scope, which
sources support it and in what state, and where sources disagree. `run`, `ingest`, `enrich` and
`report` build it from the folder's own files and nothing else, so a moved folder rebuilds to
the same bytes; `report.html` and `summary.md` render the same values. `raw/run.json` does not
bind it; [`audit query validate`](query.md#validate) rebuilds it to check it.

| Key | Meaning |
| --- | --- |
| `bundle` | `target_revision`, `generated_at`, `mode`, `audit_version`, `findings_sha256` and `remediation_sha256` (null without a companion) |
| `complete` | False when an actionable condition remains: a null count, native total or overlap fact other than `record_scope_not_tracked` or `scope_not_audited`, a source state that is not final, an excluded member lock, a cut, or a limit other than the informational `single_detector`, `response_not_captured:<source>` and `scope_not_audited:<scope>` |
| `limits` | Closed codes: `copies_not_computed:<dir>`, `locations_record_precision:<dir>`, `locations_cap`, `section_cut:<name>`, `single_detector`, `osv_ranges_absent`, `response_not_captured:<source>`, `excluded_lock:<owner>:<member>`, `scope_not_audited:<scope>`, `legacy_bundle:<missing input>` |
| `exposure` | `units` with their definitions, `association_precision` per project, `scopes`, `native`, `overlap`, `not_covered` and `excluded_locks` |
| `locations` | `rows`: each affected or unknown-status copy with `roots` and `parents` (five each, with totals), `advisories` and `origin` (`lockfile` or `native_report`); `locations_omitted` beyond 2,000 rows and `cut` |
| `sources` | One row per project, pass scope and source (the detector, `osv`, `nvd`, `kev`, `epss`): `role`, `state`, `reason`, `tool_version`, `acquired`, `feed`, `response_sha256`, `response_granularity`, `gaps` and `next_step` |
| `disagreements` | Open rows per installed tuple where saved sources do not support one claim, with `claims`, `alias_basis`, `reason` and `next_step`; `disagreements_cut` |
| `graph` | `inconsistent_edges`, `unchecked_edges` and `gaps` counts by reason, and `cut` |
| `evidence_needs` | What Audit does not observe: `installation`, `graph_validation`, `tests`, `hosted_checks`, `installed_inventory`, and `deployment_context` when a member lock was excluded; `status` `not_observed_by_audit`, `owner` `framework` |

**Units.** `affected_copies` (affected installed locations, npm and pnpm),
`advisory_associations` (advisory and affected copy pairs, or record pairs at record precision),
`affected_records` (package name and version with an advisory), `distinct_advisories` (primary
IDs) and `native_records` (the native tool's own total). `scopes.all`, `prod`, `dev` and
`unknown` hold one count per unit except `native_records`: `{value, reason,
projects_covered, projects_total}`. No figure adds two units. A count a covered project cannot
supply is null with `copies_not_computed`, `detector_not_complete`, `record_scope_not_tracked`
(records in the unknown scope) or `scope_not_audited` (every other scope of a `--scope prod`
run). `native[]` gives each project's tool, version, pass scope, unit and value: npm's
`vulnerable_packages` with `reconciliation` (`advisory_entries`, `derived_entries`, and
`native_total_mismatch` when their sum differs from the total), pnpm's `advisories` with
`native_unit_unreconciled`, and null with `native_total_absent` for other tools. `overlap` holds
four facts that relate units without adding them.

**Source states.** `matches`, `no_matches`, `missing_input` (`provide_input`, `install_tool` or
`enable_source`), `failed` (`rerun_source`), `stale` (`recapture`) and `partial`
(`rerun_source`). Failure text maps to a reason by a fixed table of prefixes; unmatched text is
`unclassified_failure`. `acquired` is `{from, to, basis}`, with `to` the folder's
`generated_at` as an upper bound and basis `upper_bound_bundle_written` or `cache_window`; it is
null for supplied output. `feed` names the feed's `identity` and its `snapshot` (the KEV catalog
version, the newest NVD modification, or a frozen fixture's digest), or `live_source`.
Enrichment rows have `response_sha256` null with `response_not_captured`.

**Disagreement reasons.** `range_excludes_reported_version`, `range_invalid_interval`,
`range_unsupported_syntax`, `advisory_absent_from_source`, `alias_unlinked` and
`fix_version_disagrees`. Each claim has `source`, `advisory`, `aliases`, `range`, `range_state`
(`valid`, `invalid_interval`, `unsupported_syntax`, `absent`) and `claim` (`affected`,
`not_affected`, `unknown`). Inconsistent edges have reason `range_unsatisfied` or
`declared_not_locked`; unchecked edges count `override`, `alias_spec`, `local_spec`,
`vcs_or_tarball_spec`, `bundled`, `excluded` and `unparseable_range`.

**Excluded member locks.** `exposure.excluded_locks[]` names each workspace member lock Audit
did not audit, beside the totals it never changes: `owner`, `member`, target-relative `path`,
`size` and `sha256` (null for an older folder), `declared_not_locked` (null for an older
folder), `reason` `member_lock_not_audited`, `deployment_gap` `open` and `next_step`
`audit_member_separately`.

Rows sort by project, then section key, then ID. The file is capped at 2 MiB: `locations`,
then `disagreements`, then `graph` rows are cut from the end, each cut counted and named by a
`section_cut` limit; the header and `exposure` are never cut. When the sections that are never
cut exceed the cap alone, no `evidence.json` is written, `report.html` and `summary.md` state
"Evidence not written: `evidence_limit`", and `audit query evidence` exits 3 with
`evidence_limit`. Exported text is sanitized, and local absolute paths are replaced.

### Comparison evidence

`audit compare --format evidence` prints one compact object (schema
`zazzles.audit.comparison-evidence/v1`, `algorithm` `audit-comparison-evidence-1`) built from
the comparator's own rows and tallies, both saved lock inventories and each folder's run
evidence. `--format html` renders the same object. One schema file holds three documents,
discriminated by `kind`:

| `kind` | Document |
| --- | --- |
| `pair` | `comparisons[]` holds one comparison, role `pair` |
| `chain` | `comparisons[]` holds `parent_step`, `immediate` and `full_stack`, each computed on its own; no field adds counts across them |
| `tracking` | A lookup: `query`, `alias_coverage` (`complete` or `incomplete`) and, per comparison, `role`, `comparison_id`, `status`, `binding`, `clearance_claim`, the matching `advisories` (each with `matched_by`: `id`, `alias` or `library`), `libraries`, `units` and the `rows` of matched `new` advisories |

`complete` is true when both sides' run evidence is complete and no actionable `limits` code
applies. The sides' informational codes (`single_detector`, `response_not_captured:<source>`,
`scope_not_audited:<scope>`) are listed but leave it complete; `side_evidence_unavailable:<side>`,
`units_cap`, `section_cut:<name>` and every other code make it false.

| Comparison key | Meaning |
| --- | --- |
| `role`, `comparison_id`, `status`, `status_reasons`, `binding` | Copied from the comparator |
| `sides` | `before` and `after`: `side_id`, `target_revision`, `baseline_revision`, `lineage_present`, `generated_at`, `feed_fixture`, `locks[]`, `receipts[]` (one per project and pass scope, never merged), `scopes` and `excluded_locks` from the run evidence, `sources_by_state`, `open_qualifications` (run-evidence disagreement IDs whose reason is `range_*`) and `evidence_reason` |
| `graph_delta[]` | Per project, `advisory_units` (`basis` `lineage`, `precision` `copy` or `record`: `added`, `replaced`, `removed`, `unchanged`, `moved`, `changed`, `ambiguous`) and `whole_lock` (`basis` `placement`: `added`, `removed`, `replaced`, `unchanged`, `moved`, `parent_changed`); each category a `count` with up to eight `examples`, or a null table with its reason |
| `movement_counts`, `movement_counts_unit` | The comparator's movement tallies, per `package_name` |
| `associations` | Transitions `cleared`, `remaining`, `new` and `inconclusive`, `whole` and `selected` (null with `selected_reason` when descriptive) |
| `basis_counts` | Clears by `+frozen_source`, `+common_predicate`, `+before_predicate`, `route_removed` and `record_removed` |
| `units[]` | Per baseline-affected unit: `before_unit`, `after_units`, `match_basis`, `unit_result`, `advisories[]` (`id`, `key`, `aliases`, `outcome`, `basis`, `row_id`, `successor_only`) and `runtime_floor` (`candidate_engines`, `declared_runtime`, `observed_runtime`, `compatibility` `not_inferred`) or `runtime_floor_reason`; `units_omitted` past 5,000 and `units_cut` |
| `inconclusive[]`, `inconclusive_rows_total` | Rows by mapped reason: `count`, `non_additive`, `row_ids` (up to 50), `evidence_needed` and `next_step` |
| `source_disagreement` | For identical locks: `rows[]` with `same_lock_claims_differ`, `sources_differ`, `recovery` (`replay_on_frozen_snapshot` naming the frozen side, or `preserve_both_observations`) and `linked_disagreements` |
| `clearance_claim` | `value` (`complete_for_scope`, `partial`, `none` or `no_baseline_association`), `scope`, `reasons` and `statement` |
| `evidence_needs` | The after side's run-evidence needs |
| `tracking` | `advisories[]`, `libraries[]`, `advisories_cut`, `libraries_cut` and `aliases_enriched` per side |

Each `tracking.advisories[]` entry has `project`, `key` (the comparator's advisory key, never
parsed), `ecosystem`, `package`, `ids` (both sides' tool IDs), `aliases` (display and lookup
only), `band_before`, `band_after`, `scope_before`, `scope_after`, `units_before`,
`units_after`, `units_unknown_before` and `units_unknown_after` (`units_basis` `row_units`),
`outcomes` (row counts by outcome, `outcomes_basis` `comparator_rows`), `rows_total`,
`basis_counts`, `status` (`new`, `partially_remediated`, `open`, `unverified` or `remediated`),
`strength` (`frozen_source`, `two_sided_predicate`, `removal` or `live_feed_range`; null without
a clear), `reasons`, `row_ids` (up to 50) and `row_ids_omitted`. Each `tracking.libraries[]`
entry has `project`, `ecosystem`, `package`, `versions_before`, `versions_after`, the four unit
counts, `advisories[]` (`key`, `status`, `strength`), `status` and `strength`.

The object and a lookup are capped at 4 MiB each. Example keys and row-ID lists are cut first,
then `source_disagreement.rows`, `units` and tracking entries, each counted; tallies, deltas and
claims are never cut, and a lookup reads the uncut tracking.

### Usage evidence

`run` scans the files of each npm and pnpm project with affected copies (`--usage-scan=auto`,
the default) and captures the result as `raw/projects/<n>/usage.json`, referenced by the
project's `usage_evidence` entry in `raw/run.json` and described by
[`zazzles.audit.usage.v1.schema.json`](schema/zazzles.audit.usage.v1.schema.json). It holds
`schema`, `confidence` (always `hint`), `complete`, `limit` (`file_limit`, `byte_limit`,
`file_size`, `unreadable` or `symlink`, only when incomplete), `files` (text files read), `skipped`,
`categories` (the reference categories evaluated: `import`, `loader`, `bin`, `argument`,
`path`, `config-key`, `mention`) and `dependencies`, keyed by the name of each declared direct
dependency that starts an affected copy's path. Each entry has a `status` (`referenced`,
`not-found` or `inconclusive`), `surfaces` for a referenced one (keyed by `code`, `scripts`,
`ci`, `config`, `markup`, `other`, each with `count` matched lines, `files` distinct files, up
to three `where` locations as `path:line` in path order, and the matched `categories`),
`guards` for an inconclusive one, and `mentions` (up to three `path:line` locations) with the
guard `mention_only`, and, for a dependency declared in a manifest below the project root,
`members`: for each declaring manifest directory (repository-relative, `.` for the repository
root) the `where` samples of each surface in that manifest's order, written only where that
order differs from `where`. A dependency record shows the samples of its own manifest's
directory; `count` and `files` stay project-wide. Guard codes: `scan_incomplete`, `mention_only`, `bin_unknown`,
`dynamic_load`, `peer_provider`, `convention_loaded`, `types_package`, `has_install_script`,
`workspace_sibling`, `opaque_declaration`, `category_unscanned`. No file content is stored.
`ingest --raw` restores the file, so the digest replays without the target; a stored
`not-found` from an incomplete scan, with fewer than seven categories or with guards is read as
`inconclusive` with `scan_incomplete` or `category_unscanned`; `ingest` of
supplied tool files and `--usage-scan=off` write none, and every record then says
`not-assessed`.

A dependency record's `usage` copies the status, adds `confidence: hint`, and keeps three
`where` locations for the first surface in the `Used` order and one for each further surface;
`count` and `files` keep the totals. A `not-found` dependency is a `remove-unused` row with
`basis: usage`, no target, the remove command when its template is confirmed, `code_change`
`unlikely` with reason `removal`, and `fallback`, the action (`class`, `target`, `change`,
`commands`, `command_reason`) the class ladder gives without the removal rule; `fallback`
changes no count. An `inconclusive` dependency keeps its other class, with the note
`usage_inconclusive`, its `guards` and the flag `usage?`; a `referenced` one matched only on
`ci` or `scripts` carries the note `referenced_by_tooling_only`. A removal clears an affected
copy when every one of its `paths` starts at a removed declaration, and no copy of a project
whose paths were cut by `route_limit`. A copy that a removed dependency's own upgrade would
have cleared, but that a kept declaration still reaches, stays open with the reason
`own_action_removed`.

### Database and image declarations

`platform` records the assessment date (`as_of`) and compatibility table digest
(`table_sha256`). Its `images` list keeps each declaration's `id`, `file`, `line`, `source`,
`environment`, `role`, image `reference`, repository, tag, digest, platform and evidence state.
A floating or unresolved declaration supplies a coverage reason.

`services` links a database `product`, declared version and lifecycle evidence to its `image_id`.
The `checked` date records when the vendor table was verified. The `drivers` list holds locked
package evidence with project, ecosystem, scope, role, version constraints and a
repository-relative input. When publication evidence exists, `release_age_days` and
`old_locked_release` show release age independently of vendor support. Composer overrides are declared solver inputs
(`runtime_override` and `extension_override`). `php_runtimes` holds validated caller-supplied
`php` and `ext_mongodb` versions bound to a project, environment and digest.

`compatibility` compares a known `driver_version` against the declared database server.
`candidate` identifies a proposed version. `association` distinguishes a linked configuration
from a possible association.
`runtime_status` and `extension_status` are assessed separately from the server `status`,
with separate `runtime_source` and `extension_source` evidence where available.
`runtime_basis` distinguishes a repository declaration from a supplied environment version.
`connections` preserves sanitized association evidence. `platform_evidence` in the raw
manifest binds the sanitized platform assessment for replay. Platform results have their
own count units.

### Container OS evidence

`platform.image_os` holds the vendor lifecycle table digest and check date, image declarations,
bound image subjects, and any association issues. Each entry in `declarations` references an
existing `platform.images[].id`. `declared` records the lifecycle and release when an image tag
includes an explicit distro version. `no-report` means observed coverage is unknown.

`subjects` is keyed by `manifest_digest` and `platform`. The `associations` array references every
verified declaration and captures the binding hash, checks performed, and index digest when
present. `observed` holds the distribution, release and lifecycle independently of the declared
hint. `report` records the Trivy export hash, scanner version, scan time, optional database
update time and the producer's completeness assertion. `packages` keeps the inventoried name,
revision and architecture. `findings` keeps the exact installed package, advisory ID, available
fixed revision, severity and source. `finding_count` can be zero only when the supported result
was assessed with matching complete evidence. An incomplete result may still retain validated
positive findings. Invalid associations, unsupported distributions and missing or incomplete
evidence are explicit coverage states.

The image assessment is part of the digest-bound `platform_evidence` replay snapshot. Raw
Trivy inputs and their image configuration are excluded from the run bundle. The repository
`totals` and CI gate still measure application dependencies. [Image report binding](image-os-evidence.md)

### Runtime lifecycle

`runtimes` is derived only from the `runtime_lifecycle` object in `raw/run.json`, the schedule
snapshot saved beside it and its `assessed_at`, so replay with a later clock or binary
reproduces it. It is never a finding. [Rules](rules.md#runtime-lifecycle)

| Key | Meaning |
|---|---|
| `algorithm` | Derivation rules, `audit-lifecycle-1` |
| `assessed_at` | The assessment's single clock read, RFC 3339 UTC; equal to `generated_at` of the run that captured it |
| `schedule` | The snapshot's `id`, `sha256`, `retrieved` date and `age_days` at `assessed_at` |
| `summary` | One row per project, runtime, environment and context, plus a `project` row for every recognized project |
| `declarations` | The saved declarations the rows are derived from |
| `limits` | Discovery limits and the snapshot's runtime limits |

A `summary` row records `project`, `ecosystem`, `runtime`, `environment` (`project`,
`platform`, `local`, `lock`, `ci`, `build`, `runtime`, `audit_tool` or
`observed:<environment>`) and `context` (`<workflow>#<job>`, a Dockerfile, or
`<compose file>#<service>`; empty otherwise). `governing` is `exact` when exact releases or
lines govern, `floor` when floors or ranges govern and `none` without a governing line. `lines`
lists every governing line with its `status` (`supported`, `ending`, `eol` or `unknown`),
`end`, `precision` (`day` or `month`) and `provisional`; the row's `status` is the most severe.
`listed` holds declared lines that do not govern, each with its `kind`. `conflict` is true when
two single-valued governing pins name different lines. Setup matrices retain all known lines
as a set and expose floating alternatives with `floating_tag`. A floating alternative makes
an otherwise supported row unknown. `suggested` and
`suggested_end` name the supported line suggested. `reasons` explains the status, such as
`no_declaration`, `detector_interpreter` or `older_than_oldest_listed_eol`, and `limits` adds
`deployment_unobserved` to a project without a `runtime` or `observed:*` row.

The report's `Runtime lifecycle` section, the lifecycle block of the report and `summary.md`, the
digest's run condition and `audit query runtime` render these rows, the companion's runtime
baseline and the `lifecycle_replayed_by` and `candidate_assessed_at` fields of `raw/run.json`;
they add no field to `findings.json`, `evidence.json` or a comparison.
[Query lines](query.md#runtime)

Each declaration has an `id` (`rd:` and a SHA-256), `project`, `runtime`, `source`, `file`,
`line`, `field`, `environment`, `context` and `binding` (`direct`, `inherited`, `indirect`,
`observed` or `detector`). `declaration` is the cleaned text, with nonprinting runes such as a
byte order mark or a zero-width space and local paths removed; `kind` and `normalized` are read
from that text. Text longer than 256 bytes after cleaning is cut to 256 bytes, with `kind`
`unresolved` and the limit `declaration_oversized`. `kind` is
`floor`, `range`, `missing_minimum`, `exact`, `line`, `floating`, `unsupported_syntax`,
`unsupported_implementation`, `disabled`, `unresolved` or `file_reference`, and `normalized`
lists the line keys it names, with up to four digits per component. A declaration outside that
bound keeps its text with `unsupported_syntax` and no line. A container stage adds `stage_role` (`final`, `build` or
`undetermined`), `server_role` (`server`, `cli` or `none`) and `ref`, `img:` and the
`platform.images[].id` it was read from. A lock target adds its environment `marker`, and a
measured release its `record_sha256`, the SHA-256 of the record file. No declaration holds both
a `path` and a `sha256`, so tools that copy a bundle's bound files find no new reference.
Saved findings must use target-relative declaration files and safe display text. A row's
declaration IDs must match its project, runtime, environment and context. Inherited
declarations are attributed to their owning project even when the source file is elsewhere
in the target.

### Projects

- `dir` is target-relative. The root is `.`. `name` is the package name or directory, and
  `language` is a display label. `ecosystem` controls tool selection.
- `workspaces` lists project-relative member directories with `.` first.
- `tool` identifies the manager by `name`. `version` records the observed or supplied version
  when known. `pinned` holds the package manager pin when present.
- `status` is `audited`, `failed`, `no_lockfile`, `unsupported` or `excluded`. `reason`
  explains non-audited outcomes. An array of zero libraries in a non-audited project represents
  missing coverage.
- `lockfile` records its target-relative `path` and `sha256`. The hash is empty when discovery
  found a lockfile but the audit did not capture it.
- `inputs` lists audit passes with bundle-relative `path`, `sha256` and `scope`.
- `counts` holds distinct advisories by `critical`, `high`, `moderate`, `low`, `info` and
  `unknown` severity. The `libraries` count is the number of package-version records.
- The `libraries` array holds those records in package name and version order. Python uses PEP 440.
- `release_age_policy` (`declared`, `floor_minutes`, `effective`) is the captured minimum
  release age of an npm or pnpm project, written from the saved declaration and the saved
  floor, so raw replay and `audit report` reproduce it. It is omitted when the declaration was
  not captured, as in a bundle written before this field whose saved declaration records no
  release age; replay never infers one. The run conditions then name the companion's
  `candidates[].release_age`, when present, as the effective minimum. It holds no raw
  configuration text. [Release age](rules.md#how-targets-are-chosen-on-real-graphs)

| Field | Meaning |
|---|---|
| `release_age_policy.declared` | The project's own setting: `minutes` and `source` (`.npmrc`, `pnpm-workspace.yaml` or `pnpm-11-default`); or `state` `none` when no supported file sets it and no pnpm 11 default applies; `state` `disabled` with `source` for an explicit zero; `state` `unknown` when the pnpm version that supplies the default could not be determined and nothing is set |
| `release_age_policy.floor_minutes` | Audit's floor in minutes (`options.min_release_age`), `0` when turned off. Present only with candidate evaluation |
| `release_age_policy.effective` | `minutes` and `source` of the minimum candidate evaluation applies, the larger of the floor and the declaration (sources above plus `zazzles-floor`; `0` minutes with `zazzles-floor` when the floor is off and nothing is declared); or `state` `not_applied` when candidate evaluation is off |

### Python inputs

The `python` ecosystem uses tool name `pip-audit` or `osv-scanner`. The `scope_rule` field
records how Python labels production and development. Live pip-audit records `python_markers`
with interpreter `version`, `platform`, and `machine`. Version can be `unknown` when the
tool launcher exposes no version information. When only a major and minor version are available,
the interpreter patch version is unknown. Machine can fall back to Audit's architecture when the
interpreter executable does not identify it. External ingest records historical coverage
without assuming the current interpreter ran the saved audit.

Each `python_inputs` item has a project-relative `source`, `scope` (`prod`, `dev`, or `all`
for a lockfile), and `status` (`audited`, `unpinned`, or `failed`). Incomplete inputs carry a
`reason`. The `snapshot` is the exact payload prepared for the tool, and `output` points to its
saved JSON when available. Both references use evidence `path`, `sha256`, and `scope`.
A failed Python project can still have findings from completed inputs. The run exits 3 when
coverage is incomplete.

Python library records set `directness_unknown` when the evidence gives no reliable direct
dependency status. pip-audit advisories can carry exact `fix_versions`. The library candidate
uses PEP 440 and, for OSV-Scanner, checks known affected intervals.

### Composer inputs

The `php` ecosystem uses the `composer` tool. The `lockfile` identifies `composer.lock`, and
the lockfile supplies each package's exact installed version and scope. A failed project can
retain supported findings from either pass. Exit 3 indicates incomplete coverage.

### Libraries and paths

Each entry has a `name`, installed `version`, `scope` (`prod` or `dev`), `direct` flag,
`advisories` and `fix`. An empty installed version means the lockfile could not supply an exact
version. `paths` holds up to five distinct paths ordered by length, chain and member. Each has a
`workspace` and a package-name `chain`. `path_count` is the number of distinct candidates before
the cap.

PHP records may carry an `abandoned` object. Its optional `replacement` names the publisher's
reported replacement. An empty object records abandonment without a replacement. An omitted
field carries no abandonment evidence. Abandonment-only entries have an empty `advisories`
array and contribute to the package-version count. They contribute no advisories, rank, fix,
or threshold hits.

### Advisories and fixes

An advisory's `id` is its primary ID: the first GHSA ID in `ids`, else the first CVE, else the
first entry. `ids` lists its GHSA, CVE aliases and registry number when given. Registry numbers
use the shared `npm-advisory:` prefix. The count uses the registry number first and the first ID
when no registry number exists. Advisory rows sort by their ID lists.

The tool provides `title`, `url`, `severity`, `affected`, `patched`, and `cwe` when available.
`cvss` has an optional nonzero `score` and `vector` when supplied. `source` identifies the tool.
The pnpm reader splits comma-separated CWE names and preserves their order. Advisory links allow
HTTP and HTTPS URLs without credentials.

A record's `fix` gives `available`, the affected `package` to update when named, and the exact
version `target` when known. The proposed package may be a parent. `change` is `patch`, `minor`,
`major`, `unknown` or `none`. Fix `source` is `tool`. `unresolved` lists the first identifiers
of advisories without an exact tool target for the record. The Composer reader preserves
`affectedVersions` as affected-version evidence and leaves each advisory unresolved for
enrichment.

### Enrichment and ordering

These fields are additive in `zazzles.audit/v1`. `advisory_details` at the top level is `enabled`
after enrichment or `offline` when lookups were disabled. An offline run that answered lookups
from the shared cache records `cached` when the cache answered every lookup and `partial` when it
answered some. All three count as enriched: totals, the summary and `--fail-on` use the ordering
band. In a `partial` run an advisory the cache answered nothing for has no `ordering` and keeps
its tool band. Older findings can omit it. The run
manifest retains `advisory_details` and, for enriched output, an `advisory_evidence` declaration
with the `path` and `sha256` of `findings.json` itself (`raw/enrichment.json`, a copy, in
bundles written before the single-copy layout). Replay verifies that digest and compares
the snapshot’s unaugmented tool facts against the raw audit evidence before restoring the
enriched findings, including failed or skipped lookups.

| Field | Meaning |
| --- | --- |
| `rank` | One-based run-wide library order. In HTML, each project and dependency scope displays its applicable rows in rank order. |
| `ordering` | The advisory's optional CVSS `score`, `source`, and display `band`. A tool label remains available when a score is missing. |
| `enrichment` | `aliases`, optional `osv`, `nvd`, `kev`, and `epss` records, plus `status` and optional `cve_status`. |
| `status` | One field for each source. Values are `fetched`, `not_found`, `not_applicable`, `failed`, or `skipped`, and `cached` for a lookup an offline run answered from the shared cache. The optional `reasons` map names a failed source or source and public identifier. |
| `cve_status` | Per-`cve` status for `nvd`, `kev`, and `epss`. |
| `tool_fix` | Original tool fix object when enrichment removes an unresolved advisory or changes the selected target. The enriched `fix.source` shows `tool`, `osv`, or `nvd`. |

| Source fields | Meaning |
| --- | --- |
| OSV `id`, `affected`, `ecosystem`, `package`, `versions` | Public OSV ID and matching package entries. Each `ranges` entry has a `type`, optional `repo`, and `events` with `introduced`, `fixed`, `last_affected`, or `limit`. |
| NVD `cve`, `url`, `analysis_status`, `published`, `last_modified`, `fixed_release` | The matched CVE, its canonical detail link, status and dates. An explicit release can carry `version` and `source_field`. |
| `mechanism`, `affected_symbols` | Source description `text` and `source_field`, and explicitly named functions with `name`, `source_field`, and optional NVD `provider`. |
| `cvss`, `cwe`, `references` | Score entries have `version`, `base_score` when available, `severity`, `vector`, and `source`. Reference entries contain `url` and optional `type` or `tags`. |
| KEV `listed`, `catalog_version`, `date_added`, `due_date`, `ransomware_use`, `required_action` | Membership and catalog version, plus what CISA reported for a listed `cve`. |
| EPSS `cve`, `score`, `percentile`, `date` | Probability and percentile on a 0–1 scale with their score date. |

The tool's original severity and project counts stay in the saved findings. Reports count the
ordering bands and `--fail-on` uses the CVSS band when a score exists. See
[Advisory enrichment](rules.md#advisory-enrichment) for precedence and the gate semantics.

### Runtime and package maintenance

With `--package-freshness`, the project's optional `maintenance` records the reference date
(`as_of`), `packages`, `runtime` and any inventory `notice`. npm and pnpm projects get package
and runtime rows. Python and PHP projects get runtime rows only, with `packages: []` and the
notice `Package freshness covers npm and pnpm.`; they send no registry request.

Package rows include direct dependencies and any explicitly selected transitive dependencies.
Each row records `name`, `version`,
`scope`, `direct` and `metadata` lookup status. Raw replay preserves the recorded inventory.
Optional `published` and `release_age_days` use `publication_source` (`npm_registry` or
`pnpm_lockfile`). `stale_locked_version` flags a locked release that is at least 365 days old.
`last_published` and `last_published_version` identify the most recent dated release in the
public registry response, including prereleases. `no_recent_release` flags a last known release
at least 365 days old. Stable updates record `latest`, `update_since`, `within_range`, `update_status`
and `overdue` when applicable. Publisher-provided `deprecated` is attached to the exact
installed version. Runtime rows cite `file` (relative to the project), `declaration`, and
`source` (the runtime's schedule source in the bundle's saved snapshot), with the `version`,
`status` and `eol` date when known. `eol` is the first unsupported day (`YYYY-MM-DD`) or, when
the schedule states only the month, the month (`YYYY-MM`), as for Python lines. `status` is `supported`, `ending` (support ends within
twelve months), `eol`, `missing_minimum` or `unknown`. Rows list the project's own manifest
declaration, version files, `Dockerfile` stages and `.github/workflows` setup steps, in that
order. Python and PHP rows come from the project's [runtime lifecycle](#runtime-lifecycle)
declarations in those files; a floor's `version` is its lowest admitted line. Inherited, lock,
measured (`observed:*`) and detector declarations stay in `findings.runtimes` only. Absence of a
date or age represents unknown evidence.

The manifest's optional `package_freshness` flag indicates that the digested enrichment snapshot
contains maintenance results. The replay snapshot supplies the evaluated findings. Older bundles
may hold a `package-metadata.json`, `candidate-metadata.json` or `advisories/` cache; a
replacement run or refresh removes them, and new bundles never write them.

## Run manifest schema

When a run selects workspace members, `raw/run.json` adds `selection.projects[]`.
Each entry identifies a project by `dir` and `ecosystem`, records the selected
project-relative `members` and linked-workspace `closure`, and gives `counts.prod`,
`counts.dev`, `counts.exclusive` and `affected_outside`. The counts describe affected
copies and use each copy's strongest scope across the selected members. Whole-project
totals are retained in `findings.json` and displayed alongside the selection in the
digest.


`raw/run.json` uses `zazzles.audit.run/v1`, described by
[`zazzles.audit.run.v1.schema.json`](schema/zazzles.audit.run.v1.schema.json). It shares the
findings metadata fields and records `mode` (`run` or `external`) and `ecosystem_filter`. Its
`limits` records pre-normalization limits. Their parser-derived counterparts are reconstructed
from evidence during replay.

A bundle holds each file once: `findings.json` and `remediation.json` at the top level, and
under `raw/` the manifest, tool evidence, `remediation-inputs.json.gz` and, with
`--evaluation-trace`, `evaluation-trace.jsonl.gz`. When a runtime baseline was evaluated or a
project was recognized, the manifest holds the schedule snapshot inline as `runtime_schedules`:
the `snapshot` object and the `sha256` of its canonical bytes. The snapshot
([`zazzles.audit.runtime-schedules.v1.schema.json`](schema/zazzles.audit.runtime-schedules.v1.schema.json))
lists each runtime's `boundary` rule, the `interpretation` of its source's end dates, its
`sources` (`url`, `revision`, `sha256`, `retrieved`) and its `lines`: each `line` with its
`release`, `prerelease_start`, `active_end`, `security_end` (the first unsupported day or
month) and `provisional`. Bundles written before this layout also kept
`raw/enrichment.json`, `raw/remediation.json` and an uncompressed `raw/remediation-inputs.json`;
they are still read, and a bundle that shows both layouts is rejected. For such a bundle,
replay verifies the saved companion against its digest and compares it with the re-derived one
as decoded values, without the `id`, `copy`, `covered_copies`, `anchor` and `anchor_fallback`
fields the newer build adds and the `ledger` it no longer writes.

`audit ingest --raw` accepts the bundle directory or its `raw/` child; it reads `run.json` from
`raw/` and `findings.json` and `remediation.json` from the bundle directory. A `raw/` folder
copied alone replays only when its manifest names neither file; otherwise ingest fails naming
the missing file. `reevaluated_from` and `evaluation_trace` appear only on bundles that
`--reevaluate` and `--evaluation-trace` wrote.

For every recognized project the manifest holds `runtime_lifecycle` inline
([`zazzles.audit.runtime-lifecycle.v1.schema.json`](schema/zazzles.audit.runtime-lifecycle.v1.schema.json)):
its `schema`, `algorithm`, `assessed_at`, `captured_by` (`run` or `external`), the `schedule`
`id` and `sha256` it is read against, the recognized `projects`, the `declarations` and the
discovery `limits` (`runtime_declaration_cap`, `runtime_declaration_unreadable:<file>`,
`runtime_discovery_limit`, `runtime_project_excluded:<dir>`). `lifecycle_replayed_by` is
`ingest_raw` or `enrich` when that command derived the rows again from a saved object; fresh
runs and external ingests omit it. A `reevaluated_from` written for an older lifecycle algorithm
records it as `lifecycle_algorithm`, and omits `candidate_evaluation_version` when the bundle
has no saved candidate assessment. A `--runtime-evidence` record follows
[`zazzles.audit.runtime-observation.v1.schema.json`](schema/zazzles.audit.runtime-observation.v1.schema.json);
the bundle keeps its digest, not the file.

`digest` records `digest.md` as `path` and `sha256`, with `over_cap` when the file still
exceeds 32 KB after the overflow rules and was written whole, and `dependencies` records
`dependencies.jsonl`. Both are absent when a covered location or remaining entry could not be
placed in any row, or when a record still exceeds its byte budget after every cut: then neither
file is written, `limits` gains `digest_unbalanced` or `digest_record_over_cap`, the console
prints one line saying so, and the exit code is unchanged. Both codes describe the publish,
not the evidence, and are dropped when a bundle is read again.

`comparison_context` is present only on a run given `--comparison-context`. It records the path
`raw/comparison-context.json` and its SHA-256. That file (`kind` `capture`) keeps the caller's
`declared` context apart from what the audit `observed`: audit version and evaluator, assessment
time, scope, threshold, ecosystem filter, release-age floor, discovery, each project's tool,
version and pass results, and the inventory of regular inputs (`path`, `role`, `state`
`present`, `absent` or `unsupported`, `size`, `sha256`) hashed before and after the audit, with
`inputs_stable`. Validation, ingest and replay check the file against its digest; `audit
compare` uses it to bind two run folders. See
[Compare two saved audits](query.md#compare-two-saved-audits).

`excluded_locks` is present only when discovery excluded a workspace member's own lock. Each
entry has the `owner` project directory, the `member` directory, the target-relative `path`, and
the lock's `size` and `sha256` as read at run time, with `declared_not_locked`: the names the
member's `package.json` declares that the lock's root entry lacks. A project's
`manifest_drift`, present only when not empty, lists the declarations of the project's manifests
(`manifest`, `name`, and `range` for a plain range) that the saved lock's root or importer entry
lacks. Neither records file content.

`timings` and `cache` describe the run that wrote the manifest. They are not evidence: a raw
replay writes its own `timings` and omits `cache`, because it consults no source.

| Field | Meaning |
| --- | --- |
| `timings.total_ms` | Milliseconds from the start of the command until the manifest was written |
| `timings.phases[]` | `name` and `ms` for each phase that ran, in this order: `discover`, `native_audit`, `copy_graph`, `advisories`, `freshness`, `candidate_capture`, `candidate_evaluation`, `usage_scan`, `digest`, `projection`, `render`, `publish`. `candidate_capture` is time inside registry and package advisory fetches, prefetch included; `candidate_evaluation` is the rest of evaluation |
| `cache.dir` | How the shared cache directory was chosen: `user-cache`, `env` (`ZAZZLES_AUDIT_CACHE`) or `flag` (`--cache-dir`). The path is never recorded |
| `cache.enabled`, `cache.disabled_reason` | Whether the cache was used; when not, `flag` (`--no-cache`) or `unwritable` |
| `cache.sources[]` | One entry for each source the run consulted, from `osv`, `nvd`, `epss`, `kev`, `registry` and `schedules`, with network `requests`, cache `hits`, `oldest_hit_age_s` when there were hits, the age limit `limit_s` applied in this run, and for `nvd` whether requests were `keyed` |

Each projects entry holds the discovered `project` and any coverage decision made before parsing,
the computed `outcome` with optional `outcome_reason`, and the attempted `passes`. A pass has
`scope`, tool `exit` (`-1` for an abnormal invocation or `-2` for an externally supplied file),
an optional process `reason`, and an `input` describing stdout. A missing pass has no entry.
`lock_evidence` identifies the captured lockfile and uses `scope` equal to `lockfile`.
`lockfile_consent` and `lockfile_action` record the response and any approved action.

Evidence lives under `raw/projects/<key>/`, with a numeric key assigned in project order.
A digest covers the exact file bytes. Replay checks the manifest and every declared digest.
Revision metadata from external ingest describes the checkout that was read. It cannot
establish the origin of evidence supplied by the caller.

Composer projects retain the exact `composer.json` as `composer_manifest` with scope
`manifest`, alongside `lock_evidence` for the exact `composer.lock`. Live Composer passes
include a separate `stderr` reference and digest, even when stderr is empty. The stdout
and exit are recorded separately. Replay validates those inputs and results without
Composer or the checkout.

Python projects in the manifest carry a `python` array. Each entry stores the project-relative
`source`, `scope`, prepared `snapshot`, original files in `sources` with their `raw` evidence
references, the tool `pass` with its exit status and stdout digest, and optional `diagnostics`
with the stderr digest. Raw replay checks these digests, then reads the saved JSON and snapshot
without invoking either tool. Raw evidence can contain paths and other private input details.
