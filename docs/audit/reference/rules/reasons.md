# Reason codes

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

Dependency Audit writes short reason codes into its machine outputs. This page says, for each
code, where it appears, what it means and what to check next. Field layouts are in
[candidate and plan fields](../candidate-data.md) and [dependency records](../records.md); the
rules behind the plan are in [candidate selection](candidates.md) and [planning](planning.md).

[Reading codes](#reading-codes) · [Investigation commands](#investigation-commands) ·
[Left copies](#left-copies-in-dependency-records) · [Command reasons](#command-reasons) ·
[Project and copy reasons](#project-and-copy-reasons) ·
[Assessments](#assessment-status-and-reasons) · [Route results](#route-result-reasons) ·
[Recommendation values](#recommendation-status-coverage-and-eligibility) ·
[Copy outcomes](#covered-and-remaining-reasons) ·
[Release eligibility](#release-eligibility-reasons) · [Next steps](#next-step-reasons) ·
[Plan and joint sets](#plan-and-joint-reasons) · [Vendored copies](#vendored-copy-reasons) ·
[Projections](#projection-stops) · [Edge gaps](#edge-gap-reasons-and-next-steps) ·
[Agent intake](#agent-intake-reasons-and-recovery)

## Reading codes

A code is lower case with underscores. Some codes carry a detail after a colon, such as
`runtime_unbound:ext-xml`, `release_too_new:<publish time>`,
`dependency_too_new:<package> <version> <publish time>` or
`parent_selector_excludes:<parent> <selector>`. A `parent-upgrade` step reason starts with
`admits_` and names the release it admits, or the parent and its installed release.
`dependencies.jsonl` and `digest.md` drop the detail and keep the code, so the reason fields there match `^[a-z0-9_]+$`; every `admits_<release>`
reason becomes `admits_lower_release` there. Read the detail in `remediation.json` or with
`audit query copy`.

The same code can appear at several levels. A copy's reason in a recommendation becomes the
recommendation's `reason` when nothing else holds it, is added to the project's
`candidates[].reasons`, and reaches the remediation agent in `recommendation_evidence.reasons`.
Look the code up once and read it at the level where it appears.

## Investigation commands

Work on a copy of the bundle when a command writes, and keep the original evidence unchanged.

| Command | Use it to |
| --- | --- |
| `audit query copy <copy ID> --bundle B` | Read one copy's dependents, controllers, disposition, reason and the plan's `next_steps`. |
| `audit query why <name@version> --bundle B` | List the declarations that reach a copy and its shortest path. |
| `audit query residual --by reason --bundle B` | Count the copies the plan leaves, per reason, with their route. |
| `audit query release <name> <version> --bundle B` | npm, pnpm and Yarn: rerun the copy-level check for one release offline and print `result`, `reason` and `blocking` selectors. A bundle or `--project` without one of those projects exits 3 with `copies_not_computed`. |
| `audit enrich --out COPY --remediation-facts` | Refresh registry and advisory evidence in a copy of the bundle, within the [cache rules](../../advisory-sources.md#shared-cache). |
| `audit run ... --remediation-facts --inspect-artifacts` | Download and verify published archives of vendoring owners, see [archive inspection](planning.md#archive-inspection). |
| `audit ingest --raw COPY/raw --reevaluate --out NEW` | Replay an older bundle with the installed evaluator, see [evaluator migration](../../guides/saved-audits.md#evaluator-migration). |
| `--evaluation-trace` on `run`, `ingest` or `enrich` | Save every release outcome to `raw/evaluation-trace.jsonl.gz`, see [evaluation trace](../candidate-data.md#evaluation-trace). |
| Package-manager preview, new audit, [`audit compare`](../compare.md) | Establish what the package manager actually installs. Audit's results describe the known graph only. |

## Left copies in dependency records

These codes appear in `dependencies.jsonl` as keys of `leaves.by_reason`, in `residual[].reason`
and in `group.by_reason` of a `residual-group`, in the `## Left open` section of `digest.md`,
and as `reason` in `audit query dep`, `copy` and `residual` output. A left copy's reason is one
of the codes below. Otherwise it is the reason of the copy's
[`plan.remaining` entry](#covered-and-remaining-reasons), its
[consolidated hold](#plan-and-joint-reasons), or the reason of its chosen `replace` or
`upgrade-blocked` [next step](#next-step-reasons).

| Code | Meaning | Next step |
| --- | --- | --- |
| `higher_step_available` | The copy's best step is a parent upgrade of a declared dependency that the plan already moves, to a higher release than the plan's target. The higher target is listed as the dependency row's `full-coverage` alternative. | Read the dependency record's `alternatives` and decide whether the higher target is worth its change size; preview it before choosing. |
| `route_contradicts_plan` | Every next step for the copy assumes a release at its location that differs from the one the plan leaves there, so none of the steps applies after the plan. | Apply the plan in a package-manager preview, audit the result and read the copy's new steps. |
| `own_action_removed` | A removed unused dependency's own upgrade would have cleared the copy, but another kept declaration still reaches it. | Run `audit query why` for the copy and plan a route through the declaration that remains. |
| `not_evaluated` | The copy is reached from a declared dependency, but the candidate plan neither covered nor left it. | Check that the bundle has `remediation.json` from `--remediation-facts`; otherwise enrich a copy of the bundle with remediation facts. |
| `unattributed` | No path from a declared dependency reaches the copy. | Run `audit query why` and read the project's [edge gaps](#edge-gap-reasons-and-next-steps) for a missing declaration. |
| `other` | In `residual[]` only: the causes beyond the first eight, ranked by worst severity band and then by copies, plus any causes folded to fit the record size cap, summed. | Run `audit query residual --by reason` for the full split. |

## Command reasons

`action.command_reason` in a dependency record says why the record carries no command. A row
whose action edits several declarations (`action.edits`) takes the reason of the first one
without a command, its own declaration first; `template_unverified` for an npm workspace
member is the usual one.

| Code | Meaning | Next step |
| --- | --- | --- |
| `no_command_for_class` | The row's class has no command of its own, such as a runtime row, `replace`, `none` or a row whose copies a set clears. | Use the set's command or the recorded target and change the declaration by hand. |
| `template_not_implemented` | Audit has no command for this action on this package manager or Yarn line: Python and PHP actions, a Yarn refresh on Yarn 1, a Yarn template not implemented for that line because a recorded run of it failed there, and a Yarn project replayed without its lockfile. Also an action that edits a declaration of another package, such as a grandparent step that must widen the parent's own declaration (`action.edits` names it), or a declaration Audit cannot match to one of the project's. See [Yarn commands](planning.md#yarn-commands). | Use the project's package manager with the recorded target and selectors, and edit each declaration in `action.edits`. |
| `template_unverified` | The command template is not confirmed for this package-manager version or Yarn line (a Yarn line not known, or other than 1 or 4), the name or target failed validation, the row is an npm workspace member, its override targets disagree, npm would write a peer range over another one of the project ([override commands](planning.md#override-commands)), or the package is installed under another row. An `npm:` alias has no install command on npm, pnpm or Yarn. For Yarn also: a `workspace:` declaration, an install into `peerDependencies`, and a Yarn 1 override group naming a declared package. Every pnpm row whose class has a command gives this reason, unless one of the others applies: [no pnpm command is proven](planning.md#pnpm-commands). | Write the command from the recorded target and check it in a preview. For pnpm, follow the steps of the pnpm card and compare the lockfile before and after. |
| `opaque_declaration` | The declaration has no range: a Git, URL or path source. | Change the source reference by hand; Audit has no registry route for it. |
| `command_conflicts_earlier_row` | The command would change a copy that an earlier row moves to another version. | Apply the earlier row first, then reassess. See [override commands](planning.md#override-commands). |
| `declaration_covers_override` | npm would refuse the override, because the project's own declaration covers the copies that it forces, and Audit cannot raise that declaration: it is a tag, an alias, an address, a peer range or a form other than a caret, a tilde or one version, or the project has an older version. | Write the declaration by hand so that it no longer covers the installed version of the forced copies, or put the entry below the library that asks for them. See [override commands](planning.md#override-commands). |

## Project and copy reasons

`candidates[].status` is `computed`, `partial` (with `reasons`), `unsupported` or `not_requested`.
`candidates[].reasons` collects the copy, edge-gap, assessment and recommendation codes on this
page that left something unknown, and these project codes:

| Code | Meaning | Next step |
| --- | --- | --- |
| `audit_incomplete` | The project's audit did not finish, so its findings are partial. | Read the project's status in `findings.json` and run Audit again. |
| `tool_location_missing` | The audit tool reported an affected location that the lockfile graph does not contain. | Check that the lockfile matches the installed tree; regenerate it in a preview and audit again. |
| `affected_location_missing` | A finding record matched no affected copy in the lockfile graph. | Run `audit query advisories` and `audit query why` for the package. |
| `manifest_scope_missing` | A root edge has no manifest or no production, optional, peer or development kind, and recorded no other reason. | Capture the manifests and audit again; copies it would reach have unknown scope. |
| `dependency_scope_missing` | A lock edge has a kind Audit does not follow, and recorded no other reason. | Read the copy's `dependents`; copies it would reach have unknown scope. |
| `route_limit` | Describing a copy's routes, or walking its ancestors, exceeded the route allowance. | Use `audit query why` for the copy; treat its controllers as incomplete. |
| `recommendation_incomplete` | A recommendation is not complete and recorded no reason of its own. | Read that recommendation's `remaining` and `gap_ids`. |
| `joint_limit` | More than 32 joint sets existed; the first 32 were tried. | See [plan and joint reasons](#plan-and-joint-reasons). |
| `consolidated_limit` | The combined plan graph or one of its step allowances ran out. | See [plan and joint reasons](#plan-and-joint-reasons). |
| `set_search_limit` | The search for [packages that move together](planning.md#packages-that-refuse-each-other) gave up on at least one copy. | Read the `next_steps` with that reason. |

`candidates[].limits` adds `projection_lookups` (the projection lookup allowance was spent) and
`projection_time` (the projection fetch time ran out). Targets that needed a projection stay
unknown; see [projection stops](#projection-stops).

A copy in `projects[].copies[]` has `status` `affected`, `clear` or `unknown`. An unknown copy
carries one of these reasons, which also reach `candidates[].reasons`:

| Code | Meaning | Next step |
| --- | --- | --- |
| `scope_conflict` | The lock marks the copy development-only, but a production route reaches it. | Check the lockfile's dev flags against the manifest; regenerate the lockfile in a preview. |
| `out_of_scope` | The copy is outside the requested scope or excluded by platform evidence. Not added to the project reasons. | Audit with `--scope all` when the copy matters. |
| `scope_unknown` | No captured route establishes whether the copy is production or development. | Read the project's edge gaps; a missing manifest or importer usually causes it. |
| `version_unknown` | The lock entry has no version. | Regenerate the lockfile and audit again. |
| `advisory_conflict` | An advisory's ranges both include and exclude the installed version. | Run `audit query advisories --id <ID>` and compare the sources. |
| `unmatched_advisory` | The audit tool names an advisory for this location, but no captured range matches it. | Run `audit query advisories` and enrich a copy of the bundle for current advisory data. |
| `advisory_range_unknown` | An advisory range is missing or uses syntax Audit cannot evaluate. | Read the advisory's affected ranges; decide clearance by hand or after enrichment. |
| `ambiguous_record` | Several finding records could own the copy. | Run `audit query copy` and compare the records. |
| `unmatched_record` | No finding record owns the affected copy. | Run `audit query copy`; the copy can appear in `remaining` without a `record`. |

## Assessment status and reasons

`candidates[].assessments[]` holds one entry per affected copy. Each tries a refresh, a direct
upgrade and an upgrade of every ancestor on its own. `status` is `candidate-found`,
`none-available` or `unknown`. Assessments describe single changes. The coordinated
`recommendations` and `plan` are the planning input.

| Code | Meaning | Next step |
| --- | --- | --- |
| `all_actions_exhausted` | `none-available`: every route action was evaluated conclusively and none clears the copy. | Read the copy's next steps in the recommendations; expect `replace` or `upgrade-blocked`. |
| `action_evidence_incomplete` | `unknown`: no action clears the copy and at least one action ended unknown. | Read `results[].reason` for the unknown actions. |
| `candidate_evidence_unavailable` | No registry evidence source was available to the evaluator. | Enrich a copy of the bundle with `--remediation-facts`. |
| `unmatched_copy` | The copy's package is not in the finding records, or the graph node has another name. | Run `audit query copy` and `audit query why`. |
| `unresolved_route` | Older evaluator only: an unresolved route in scope holds every assessment. | Reevaluate a copy of the bundle. |
| `declarations_incomplete` | The project's overrides or declarations were not fully captured, so no route can be trusted. | Supply the declarations: see `supply-manifest` and `supply-effective-overrides` under [edge gaps](#edge-gap-reasons-and-next-steps). |
| `route_limit` | The ancestor walk exceeded 500 visits; the listed results are partial. | Use the recommendations, which use a larger allowance. |
| `bundle_owner_unknown` | The copy is vendored and its owner is not in the graph. | See [vendored copies](planning.md#vendored-copies) and inspect the owner's archive. |

## Route result reasons

`assessments[].results[]` holds one result per action: `action`, `target`, `status` and
`reason`. A `candidate-found` result has a reason only when its minimum is not proven.

| Code | Meaning | Next step |
| --- | --- | --- |
| `releases_exhausted` | `none-available`: every newer stable release of the changed package was evaluated and none clears the copy through this action. | Try another action or the recommendations' next steps. |
| `alternate_route` | Changing this ancestor alone cannot clear the copy, because another declaration reaches the copy without passing through it. | Read the recommendations: the plan combines controllers, and `audit query why` lists every root. |
| `release_limit` | The action's allowance of 500 release and route checks ran out before a clearing release was found. | Check a specific release with `audit query release`; read the controller's recommendation. |
| `inconclusive_search` | No release cleared, and at least one release check ended unknown. | For npm, pnpm and Yarn, run `audit query release` on the candidate releases; otherwise read `fix.unresolved` in `findings.json` or capture with `--evaluation-trace`. Enrich a copy if metadata may be stale. |
| `minimum_unknown` | A clearing target was found, but a lower release may also clear: the release list is incomplete or a lower release check ended unknown. | The target is usable; check lower releases with `audit query release` if a smaller change matters. |
| `locked_release_unknown` | The package to change has no valid locked version or name. | Regenerate the lockfile and audit again. |
| `override_unverified` | An override applies to the copy or the changed package and its effect was not verified. | Read the override in the manifest; see [overrides](candidates.md#overrides). |
| `registry_ineligible` | The package does not come from a public registry Audit may query. | Decide by hand from the package's own source. |
| `metadata_missing` | No saved registry metadata exists for the package, for example in an offline replay. | Enrich a copy of the bundle with `--remediation-facts` where network use is allowed. |
| `metadata_limit` | The run's metadata allowance (2,000 packages, 1 GiB) was spent before this lookup. | Audit the project alone or enrich a copy; see [bounds](planning.md#bounds). |
| `metadata_timeout` | The registry request timed out. | Enrich a copy of the bundle again. |
| `metadata_unavailable` | The registry request failed or returned a document Audit could not read. | Enrich a copy of the bundle again; check registry access. |
| `metadata_incomplete` | Some releases in the registry document could not be read. | Enrich a copy; check the unreadable releases with `audit query release`. |
| `route_limit` | Checking whether another declaration reaches the copy exceeded its allowance. | As for `alternate_route`: read the recommendations. |

## Recommendation status, coverage and eligibility

`candidates[].recommendations[]` holds one coordinated recommendation per controller.

| Field and value | Meaning | Next step |
| --- | --- | --- |
| `status: candidate-found` | A controller target covers at least one affected copy. | Read `coverage`, `remaining` and `requires_resolution`. |
| `status: none-available` | No release of the controller covers a copy, with complete evidence. | Read `remaining[].next_steps`. |
| `status: unknown` | The search could not decide. `reason` names the first hold. | Look up `reason` on this page. |
| `coverage: complete` | Every member copy is covered on the known graph and no edge gap applies. | Verify with a preview and a new audit. |
| `coverage: partial` | Some copies remain, an edge gap applies, or coverage depends on resolution. | Read `remaining`, `gap_ids` and `conditional_copies`. |
| `coverage: unknown` | The search was cut short or inconclusive before a target was found. | As for `status: unknown`. |
| `eligibility: ineligible` or `unknown` | The controller target fails a [release eligibility](#release-eligibility-reasons) check, or the check could not decide. `reason` names which. | Look up `reason`; `evaluated[]` lists each tried release. |
| `alternatives_reason: recommendation_limit` | A target was found, but the allowance ran out before every alternative was tried. | Treat the `alternatives` list as incomplete. |

## Covered and remaining reasons

These codes appear in `recommendations[].reason`, `covered[].reason`, `remaining[].reason`,
`evaluated[].held`, `alternatives[].reason`, `plan.remaining[].reason` and
`plan.reconciled[].reason`. A recommendation's `reason` is its own hold, else the first
remaining copy's reason.

| Code | Meaning | Next step |
| --- | --- | --- |
| `clearing_controller_release` | Covered: the copy is the controller or a changed intermediate, and its new release clears it. | None beyond the plan's preview. |
| `requires_child_resolution` | Covered: a `child-refresh` to a release with no dependencies of its own clears the copy. Counts in `conditional_copies`. | Confirm the child release in a package-manager preview. |
| `requires_resolution` | The outcome depends on what the package manager resolves afresh: a clearing child release with dependencies of its own, a `dependency-resolution` action or a projected tree. A covered copy clears if the resolution matches; a remaining copy is undecided and gets no next step. | Run a package-manager preview, audit the resulting lockfile and compare. |
| `route_removed` | Covered: no selecting edge reaches the copy once the changed releases are installed. | Confirm the copy is gone in the preview. |
| `removed_by_target` | Covered: no changed release declares the copy's package any more. | Confirm the copy is gone in the preview. |
| `replaced_by_target` | Covered: the projected tree holds the package only at unaffected versions; `target` is that version. | Confirm in a preview. |
| `becomes_locked_copy` | Remaining: after the plan the copy resolves to another locked copy that is still affected; `becomes` names it. | Follow the steps of the copy named in `becomes`. |
| `selected_again` | Remaining, in the plan only: an upgrade clears the copy, but this or another planned upgrade installs the affected version, or another affected version of the package, again. `target` is that version, and `plan.reconciled` names the recommendations that do. | After the upgrades, refresh the package when the ranges admit a fixed version. Otherwise plan another release of the package that needs the old version, or an override; confirm with the package manager's `why` command. |
| `affected_version_may_remain` | In `plan.unconfirmed` only: `copy` can stay at its affected version or come back at one, by the order of the upgrades or the releases the package manager picks. The copy is counted as cleared. | Look the package up in the lockfile after the step and after the last step. If it is at an affected version, update it. |
| `package_manager_can_refuse` | In `plan.unconfirmed` only: Audit found no set of versions in which the planned release goes with the other packages. `refuses` names the pair. | Look at that pair. A step that needs neither of the two can go ahead. Try the step with the package manager, or look for another release of one of the two. |
| `separate_controller` | Remaining: an affected copy of the same package that this controller does not reach. Another recommendation owns it. | Run `audit query copy` to find its controllers; the plan combines them. |
| `range_excludes` | No release the selectors admit clears the copy: a selector excludes the lowest newer release. On a controller target, a non-root selector excludes it; `evaluated[].blockers` names it. | Read `next_steps` for a manifest edit, parent upgrade or override. |
| `affected_release` | The release the change would install is itself affected by a captured or published advisory. | Read `next_steps`; check the advisory with `audit query advisories`. |
| `advisory_range_unknown` | An advisory range for the release is missing or not evaluable; `advisory_scope` becomes `partial`. For Python, a pip-audit advisory that does not list this release as a fix and whose captured OSV record is missing, unreadable or has only commit ranges with no version range. | Read the advisory's ranges and decide by hand, or enrich a copy. In `findings.json`, `fix.target` is the audit tool's own fix and `fix.unresolved` names the advisories that fix leaves open, or, with no target, the advisories with no fixed release. |
| `selector_unavailable` | A selecting edge has no range, names another package, or uses syntax Audit cannot evaluate. | Run `audit query copy` and read `dependents`; see `unavailable_range` under edge gaps. |
| `selectors_unavailable` | No selecting edge in scope reaches the package. A Yarn copy no declared root reaches is left with it in the plan. | Read the edge gaps for a missing declaration. |
| `child_routes_unverified` | A clearing child release declares dependencies Audit did not resolve, so a new path to an affected copy cannot be ruled out. A projection is tried. | Read `evaluated[].projected` and `held`; confirm in a preview. |
| `no_clearing_child_release` | No stable release newer than the locked copy exists to move to. | Read `next_steps`; expect `replace`. |
| `changed_dependency_route` | A changed release declares a dependency whose route Audit cannot pin to the lock, so it may reach the copy. A projection is tried. | As for `child_routes_unverified`. |
| `release_dependencies_unknown` | The changed release's dependency metadata is missing. | Enrich a copy of the bundle; otherwise preview. |
| `ambiguous_dependency_route` | A changed release's dependency could resolve to more than one locked copy. | Preview the change; the plan holds the copies it reaches. |
| `intermediate_route_missing` | A changed intermediate release has no selecting edge on the proposed graph. | Preview the change and audit the result. |
| `unresolved_edges` | Copies are covered, but an edge gap applies to the controller's subtree. | Read `gap_ids` in [edge gaps](#edge-gap-reasons-and-next-steps). |
| `override_unverified` | An override in effect could not be verified, or its range cannot be evaluated against the target. | Read the override; see [overrides](candidates.md#overrides). |
| `override_removal_requires_resolution` | The target falls outside a verified override's range; the plan adds a `remove-override` action. | Review the override removal and preview the resolution. |
| `minimum_unknown` | The target clears, but a lower clearing release is not proven absent. | Optional: check lower releases with `audit query release`. |
| `recommendation_limit` | The controller search spent its 200,000-visit allowance, or started again too often (8 rounds) because of [too new packages](candidates.md#release-age). | Treat the result as unknown; check specific releases with `audit query release`. See [bounds](planning.md#bounds). |
| `inconclusive_search` | Release checks ended unknown and no metadata reason was recorded. | As in [route results](#route-result-reasons). |
| `projected_affected` | The projected tree holds an affected version of the copy's package; `target` is that version. | Read the alternatives or the next steps of that version. |
| `introduces_affected` | An alternative or joint set installs an affected version afresh. | Prefer the selected target; read `projection.introduces`. |
| `advisory_scope_partial` | A projected alternative could not be judged against every advisory. | Treat the alternative as unverified. |
| `unmatched_record` | The copy has no matching finding record, so no next step is computed. | Run `audit query copy`. |

A remaining copy can also carry a [copy reason](#project-and-copy-reasons), a
[metadata reason](#route-result-reasons), a [release eligibility](#release-eligibility-reasons)
code, a [vendored](#vendored-copy-reasons) code or a [projection stop](#projection-stops).

## Release eligibility reasons

A release that would clear can still be held. These codes appear in `eligibility` decisions,
`recommendations[].reason`, `evaluated[]`, `remaining[].reason` and as the reason of an
`upgrade-blocked` next step. For Maven and Gradle, `release_age_unknown` appears in
`fix.age_reason` of a vulnerable package.

| Code | Meaning | Next step |
| --- | --- | --- |
| `deprecated` | npm marks the release deprecated; it is never chosen as a new target. | Use the next non-deprecated release or plan a replacement. |
| `release_too_new` | The release is younger than the minimum release age. A step reason ends with its publish time. | Wait until the age passes, or change the policy; see [release age](candidates.md#release-age). |
| `dependency_too_new` | The release needs a new package, and every version of it that fits is younger than the minimum release age. A step reason names the package, the version that is old enough first and its publish time. | Wait until the age passes, or take an older release; see [release age](candidates.md#release-age). |
| `release_age_unknown` | A release-age policy applies, but the publish time is missing. | Enrich a copy of the bundle. For Maven and Gradle that changes nothing: run the audit again, or look the time up; see [age of a fix target](ecosystems.md#age-of-a-fix-target). |
| `runtime_incompatible` | The release requires a runtime or PHP extension the project binds to another version, or a disabled platform. | Plan the runtime move first; see [runtime constraints](runtime.md). |
| `runtime_unbound` | The release requires a runtime or extension the project does not bind. | Record the runtime with `--runtime-evidence` or the manifest, then audit again. A Composer or Python release is not held for a requirement that the installed release has in the same words, such as a PHP extension: the lockfile shows that the project meets it. That does not hold for the runtime itself. |
| `runtime_selector_unknown` | A runtime requirement uses syntax Audit cannot evaluate. | Check the requirement by hand. |
| `peer_incompatible` | A locked peer, or an installed optional peer, is outside the release's peer range. | Move the peer as well; joint sets try this. |
| `peer_context_unbound` | A required peer is not locked, resolves to several locked versions, or its range cannot be evaluated. | Preview the change to see the peer the package manager picks. |
| `conflicting_dependency` | Composer: the release conflicts with a locked package, or a locked package conflicts with it. The step names the package. | Audit found no set of releases that fits; otherwise [both are in the plan](planning.md#packages-that-refuse-each-other). Its search does not try every combination. Move or remove that package first. |
| `conflict_selector_unknown` | Composer: a `conflict` constraint cannot be evaluated. | Check the constraint by hand. |
| `virtual_dependency_changed` | Composer: the release changes what it `provide`s or `replace`s. | Preview with Composer. |
| `flex_require_excludes` | Symfony Flex's `extra.symfony.require` excludes the release. | Change `extra.symfony.require` with the framework upgrade. |
| `flex_require_unknown` | `extra.symfony.require` cannot be evaluated against the release. | Check the constraint by hand. |
| `artifact_unavailable` | Python: the release publishes no files. | Use another release. |
| `release_yanked` | Python: every file of the release is yanked. | Use another release. |
| `artifact_status_unknown` | Python: the registry does not state whether a file is yanked. | Enrich a copy of the bundle. |
| `artifact_identity_unknown` | Python: a file name or SHA-256 digest is missing or invalid. | Check the release on the registry. |
| `artifact_runtime_unknown` | Python: a portable file's `Requires-Python` is missing or unreadable. | Check the release's Python requirement by hand. |
| `artifact_runtime_ambiguous` | Python: the release's portable files declare different `Requires-Python` values. | Check which file the installer picks. |
| `artifact_target_unknown` | Python: the release has no sdist or universal wheel. | Check the platform wheels by hand. |

## Next-step reasons

`remaining[].next_steps[]` and `plan.remaining[].next_steps[]` name what would clear a copy the
plan leaves. See [plan and next steps](planning.md#plan-and-next-steps).

| Code | Meaning | Next step |
| --- | --- | --- |
| `selectors_admit` | `refresh`: the current selectors already admit `target`. `resolves_to` and `resolves_status` say what the package manager picks today. | Refresh the lock; if `resolves_status` is not `clears`, pin `target`. |
| `admits_<release>` | `parent-upgrade`: the parent release in `target` admits this child release, or `name version` of an intermediate for a grandparent step. | Change the parent; `selectors` lists the manifest edits and `through` the expected releases. |
| `parent_selector_excludes` | `upgrade-blocked`: no parent release admits the fix and no override can reach the selector: Composer has no override, and a Yarn resolution does not bind an alias. The detail names the parent and its selector. | Plan the parent's upgrade or replacement. |
| `override_removal_requires_resolution` | `upgrade-blocked`: a verified override pins the copy to releases that do not clear it, so no edit or upgrade moves it while the override stays. | Change or remove the override and preview the resolution. |
| `affected_release:<advisories>` | `upgrade-blocked`: `target` fixes the copy, and the advisories named, of up to three with a count of the rest, name `target` itself. No release is free of all advisories. | Wait for a newer release, or decide which advisories weigh less. Do not replace the package for this reason alone. |
| `advisory_range_unknown:<advisories>` | `upgrade-blocked`: no advisory names `target` for certain, and those named do not settle it. | Read their ranges and decide by hand. |
| `release_not_listed:<time>` | `upgrade-blocked`: an advisory names `target` as its fix, no advisory names it as affected, and the list of releases that was read at that time does not have it. | Run Audit again. When the list still lacks it, the release may never have been published. |
| `set_search_limit:<package>` | `upgrade-blocked`: as `conflicting_dependency`, and the search for a set that fits stopped at its limit. | Look for versions that fit by hand, or preview the change. |
| `set_ends_worse:<package>` | `upgrade-blocked`: versions that fit `target` exist, but with them the project would end with a conflict with, or an affected version of, the package named. | Update that package first, or decide by hand. |
| `not_installed_on:<runtime>`, `not_assessed_for:<runtime>`, `not_assessed` | `upgrade-blocked`: Audit did not judge the package on the Python of today, and the plan moves it to `target` on the one that it changes to. | Do the plan's upgrade of Python first. |
| `no_clearing_release` | `replace`: the copy's own advisories name every newer stable release for certain, or there is none. `release` names the best one when it removes some of them. | Replace the package or accept the risk with a recorded reason. |
| `no_clearing_release_deprecated` | `replace`: only deprecated releases clear the copy, or the newest release is deprecated. | Replace the package. |

An `upgrade-blocked` step otherwise carries a [release eligibility](#release-eligibility-reasons)
code. A `manifest-edit` and an `override` step carry no reason.

## Plan and joint reasons

| Code | Where | Meaning | Next step |
| --- | --- | --- | --- |
| `conflict` | `plan.excluded[].reason` | The recommendation wants another target for a package an earlier pick changes. | Compare the two targets; the plan keeps the earlier pick. |
| `no_added_coverage` | `plan.excluded[].reason`, `joint[].reason` | Picked recommendations already cover its copies, or the joint set clears nothing new. | None. |
| `none-available`, `unknown` | `plan.excluded[].reason` | The recommendation's own status. | Read that recommendation. |
| `superseded_by_joint` | `plan.excluded[].reason` | A joint pick replaced this recommendation's lower target. | Read the joint entry. |
| `uncovers_planned` | `joint[].reason` | The combination would leave a copy the plan covers. | None; the single recommendations stay. |
| `no_trial_release` | `joint[].reason` | A member controller has no release to try. | None. |
| `consolidated_graph_unknown` | `plan.remaining[].hold` | The combined graph of all picked changes could not be built for this copy. | Preview the whole plan and audit the result. |
| `consolidated_conflict` | `plan.remaining[].hold` | Picked recommendations want different releases at one location. | Resolve the conflicting targets, then preview. |
| `consolidated_limit` | `plan.remaining[].hold`, project reasons | The combined plan graph, its step search or the marking of a copy's own steps spent its allowance. | Preview the plan; see [bounds](planning.md#bounds). |
| `consolidated_identity_ambiguous` | `plan.remaining[].hold` | A changed dependency may resolve to several copies, so the copy cannot be identified. | Preview the plan. |

A joint set's `reason` can also be `introduces_affected`, `peer_incompatible` or
`range_excludes`, with the meanings above. See
[controllers moved together](planning.md#controllers-moved-together).

## Vendored copy reasons

A copy inside another package's published archive moves only with its owner. See
[vendored copies](planning.md#vendored-copies) for the outcomes in `candidates[].vendored`.

| Code | Meaning | Next step |
| --- | --- | --- |
| `vendored_owner_removed` | The change removes the owner from every path and installs no other release of it. | Confirm in a preview; a `parent-upgrade` step may name the release that does it. |
| `verified_archive` | The owner moves to a release whose inspected archive vendors an unaffected version. | Confirm in a preview. |
| `vendored_owner_update_unverified` | The owner moves, but its new archive was not inspected. | Audit a copy with `--remediation-facts --inspect-artifacts` (`verify: "inspect-artifacts"`). |
| `vendored_owner_override_unverified` | The plan overrides the owner, but the forced release's archive was not inspected. | As above. |
| `vendored_owner_kept` | Every tried controller release keeps the owner at its locked version. | Replace the controller, or remove the owner by hand. |
| `vendored_no_route` | No controller has an eligible later release. | Replace the controller. |
| `vendored_owner_shared` | Another declared dependency still reaches the owner. | Read the joint sets for the shared owner. |
| `bundle_unverified` | The owner is unknown, or no controller of the group was projected. | Inspect archives as above. |

## Projection stops

A projection resolves a candidate release's dependency tree from registry metadata. When it
stops, the trial stays unknown and `evaluated[].held` names the stop. Only
[`dependency_too_new`](#release-eligibility-reasons) is decided: the release is `ineligible`.

| Code | Meaning | Next step |
| --- | --- | --- |
| `projection_limit` | The projection spent its graph allowance, 2,000 package versions, or its fetch time. | Preview the release in the package manager. |
| `projection_metadata_incomplete` | A projected release's dependencies or releases are not fully known, or the lookup allowance was spent. | Enrich a copy of the bundle, or preview. |
| `projection_opaque_dependency` | A dependency is not a registry range, or its package is not public. | Preview. |
| `projection_selector_unknown` | A projected selector cannot be evaluated. | Preview. |
| `projection_conflict` | Two selectors in the projected tree need incompatible releases. | Preview to see the package manager's choice. |
| `projection_peer_unresolved` | A projected release's peer is satisfied by no copy, and its provider is itself changed. | Move the peer as well and preview. |

### Python runtime projections

A Python runtime target is checked by projecting the lock onto the target line. Its outcome and
each `regeneration[]` entry carry these reasons.

| Code | Meaning | Next step |
| --- | --- | --- |
| `controller_not_projected` | The recommendation's controller is not in the projected graph, so its target cannot be judged on the line. | Regenerate the lock on the target line and audit again. |
| `new_dependency_unlocked` | On the target line a marker activates a dependency the lock does not pin. | Regenerate the lock on the target line. |
| `marker_edges_changed` | Marker-dependent edges differ between the current and the target line. | Regenerate the lock on the target line and compare. |
| `lock_requires_python_excludes` | A locked release's `Requires-Python`, or the lock file's own `requires-python`, excludes the target line; the projection names it as a blocker. | For a release, move it first; for the lock file, widen its `requires-python` and regenerate the lock. |

## Edge gap reasons and next steps

`candidates[].edge_gaps[]` lists a declaration or lock edge Audit could not follow, with
`reason`, `next_step` and, for a proven exclusion, `excluded_by`. Assessments and
recommendations link gaps by `gap_ids`. A gap that is not excluded and is in scope also adds
its reason to `candidates[].reasons`.

| `next_step` | Meaning | What to do |
| --- | --- | --- |
| `retain-exclusion-evidence` | The edge is excluded with proof, such as an absent optional peer or an inactive marker. It does not hold coverage. | Keep the bundle's raw evidence with the plan. |
| `resolve-lock-edge` | The lock does not resolve the edge to a known copy or range. | Regenerate the lockfile and audit again. |
| `supply-manifest` | A manifest, importer or declaration set is missing. | Capture the project with its manifests and audit again. |
| `supply-environment-binding` | A marker, target, extra or group cannot be bound to the environment. | Bind the runtime and groups, see [Python, PHP and Yarn rules](ecosystems.md), and audit again. |
| `supply-rooted-lock-graph` | The input has no root declarations or dependency references. | Use a rooted lock such as `uv.lock` or `poetry.lock`. |
| `supply-supported-lockfile` | The lockfile version is not supported. | Use a supported lockfile format, see [candidate inputs](candidates.md#candidate-recommendations). |
| `supply-effective-overrides` | pnpm overrides exist but were not captured. | Capture again with the effective overrides. |
| `verify-selected-provider` | Composer: a virtual package has providers and Audit cannot tell which installs. | Check the provider in a Composer preview. |
| `supply-workspace-declarations` | Python workspace members' declarations are missing, unverified or over the limit. | Capture the workspace members and audit again. |

| Code | Meaning | Next step |
| --- | --- | --- |
| `optional_peer_absent` | npm: an optional peer that nothing installs. Excluded by `npm-optional-peer`. | `retain-exclusion-evidence` |
| `marker_excluded` | Python: the captured marker binding makes the edge inactive. Excluded by `captured-python-marker`. | `retain-exclusion-evidence` |
| `platform_excluded` | npm and pnpm: an optional dependency whose declared `os` or `cpu` excludes the captured platform. Excluded by `declared-os:<os>` or `declared-cpu:<cpu>`. | `retain-exclusion-evidence` |
| `unresolved_dependency` | The edge's target is not in the lock graph. | `resolve-lock-edge` |
| `unavailable_range` | The edge resolves to a copy but records no range. pnpm ranges are recovered from the parent's release when it admits the locked copy. | `resolve-lock-edge` |
| `dependency_selector_unknown` | The edge's selector cannot be evaluated. | `resolve-lock-edge` |
| `locked_release_unknown` | Python: a lock entry has no valid name or version. | `resolve-lock-edge` |
| `ambiguous_package_variant` | Python: one package version appears as several lock entries. | `resolve-lock-edge` |
| `alias_resolution_unverified` | Composer: an aliased lock entry may be reused by a declaration. | `resolve-lock-edge` |
| `nonstable_release_space` | Composer: `minimum-stability` or stability flags admit non-stable releases. | `resolve-lock-edge` |
| `virtual_or_conflicting_dependency` | Composer: the root manifest declares `provide`, `replace` or `conflict`. | `resolve-lock-edge` |
| `unsupported_importer`, `unsupported_resolution`, `unsupported_workspace_link`, `unsupported_dependency_name`, `missing_snapshot` | pnpm: the importer path, resolution, workspace link or dependency name is not supported, or the snapshot is absent. | `resolve-lock-edge` |
| `manifest_missing` | The manifest for a root or workspace member is missing. | `supply-manifest` |
| `missing_importer` | pnpm: a workspace member has no importer in the lock. | `supply-manifest` |
| `declarations_unavailable` | The project's declarations were not captured. | `supply-manifest` |
| `marker_unbound`, `extra_unbound` | Python: an environment marker or extra cannot be decided. | `supply-environment-binding` |
| `target_unbound` | A `pdm.lock` without exactly one target, or a Composer platform requirement that has no bound value or that the bound value does not satisfy. | `supply-environment-binding` |
| `group_binding_unknown` | Python: a dependency group entry cannot be read. | `supply-environment-binding` |
| `flat_directness_unknown` | A flat requirements file or `Pipfile.lock` keeps parents and directness unknown. | `supply-rooted-lock-graph` |
| `dependency_references_missing` | `pylock.toml` without dependency references. | `supply-rooted-lock-graph` |
| `lockfile_version` | The lockfile version is not supported. | `supply-supported-lockfile` |
| `overrides_incompletely_captured` | pnpm overrides exist but were not captured. | `supply-effective-overrides` |
| `virtual_provider_unverified` | Composer: the dependency is provided by another package. | `verify-selected-provider` |
| `workspace_declarations_missing`, `workspace_identity_unverified`, `workspace_declarations_limit` | Python workspace members' declarations are missing, unverified or over the limit. | `supply-workspace-declarations` |

## Agent intake reasons and recovery

The remediation agent reads Audit evidence through `inspect` and `coverage`. Each project row
carries `recommendation_evidence` with `status`, `reasons` and `recovery`. `reasons` holds the
project's `candidates[].reasons` and `candidates[].limits`, as described above, plus the intake
codes below. See [check recommendation evidence](../../../agent/how-it-works.md#check-recommendation-evidence)
and [require Audit recommendations](../../../agent/running-a-remediation.md#require-audit-recommendations).

| `status` | Meaning |
| --- | --- |
| `available` | A computed assessment with no reasons. |
| `partial` | An assessment with reasons, or one that is not computed. Recommendations are still passed through. |
| `missing` | No usable assessment. |
| `unsupported` | The ecosystem or project has no candidate assessment. |

| `recovery` | Meaning | What to do |
| --- | --- | --- |
| `none` | Nothing to recover. | Plan from the evidence. |
| `review_gaps` | The assessment is partial. | Look up each code in `reasons` on this page before planning. |
| `enrich_copy` | Recommendations were not collected. | Run `audit enrich --out COPY --remediation-facts` on a private copy, re-pin it and read it again. |
| `reevaluate_copy` | The bundle comes from an older candidate evaluator. | Run `audit ingest --raw COPY/raw --reevaluate --out NEW` offline, re-pin `NEW` and read it again. |
| `recapture` | Inputs are missing or the evaluator is newer than the installed Audit build. | Capture again on the pinned revision with a matching Audit build. |
| `review_capability` | Audit has no candidate assessment for this project. | Plan by hand; do not infer clearance from the absence of recommendations. |

| Code | Meaning | Next step |
| --- | --- | --- |
| `project_missing` | The bundle has no report or copy evidence for the project. | `recapture` |
| `scope_unavailable` | The bundle for this scope failed to load or is a duplicate. | `recapture` the scope. |
| `candidate_evaluator_outdated:<version>` | The companion's evaluator is older than the installed build's; it is not read. | `reevaluate_copy` |
| `candidate_evaluator_newer:<version>` | The companion's evaluator is newer than the installed build's. | `recapture` with a matching build. |
| `unsupported_assessment` | The ecosystem is not npm, pnpm, PHP or Python, or the assessment is `unsupported`; the assessment's own reasons follow. | `review_capability` |
| `recommendations_not_collected` | No recommendations or evaluator version in the companion. | `enrich_copy` |
| `assessment_incomplete` | The assessment is not computed and gives no reason. | `review_gaps` |
| `plan_prerequisite_invalid` | A plan action names an unknown basis or a prerequisite that is not a plan action. Every non-runtime action becomes dependent. | `review_gaps`; read the plan in `remediation.json`. |
| `runtime_evidence_missing` | Neither a runtime baseline nor lifecycle rows are present. | Record the runtime and audit again. |
| `recommended_below_locked_minimum` | A locked package needs a newer runtime line than the recommended one. Alone, it still allows planning. | Choose the line; see [runtime constraints](runtime.md). |
| `no_compatible_maintained_line` | Locked packages refuse each runtime line that has enough support. | Holds the affected work; resolve the runtime constraint first. |
| `capture_or_inputs_incomplete` | The capture is not bound to its inputs or the project was not fully audited. | `recapture` |
