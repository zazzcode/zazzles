# Use coordinated Audit recommendations

When the verified `zazzles.audit.remediation/v1` companion contains
`recommendations`, match each recommendation to its project, controller location,
workspace or input identity, and scope. Preserve the recommendation ID, controller
declaration, ordered actions, release evidence, covered and remaining copies, and
linked `edge_gaps` in the plan. Record each named child or intermediate target and
the selecting edges as requirements for the same preview. Keep gaps and remaining
copies open under their applicable owners. An in-range refresh can use the plain
refresh route when the preview satisfies every named condition.

Record availability, path coverage, release eligibility, and advisory scope
independently. Use `minimum_known` only for the recorded search. The package-manager
preview must verify that the intended locations actually resolve to the required
exact versions. Use a same-scope audit and the regression checks to establish
clearance on the candidate lockfile. Follow the existing investigation for older
companions or unresolved evidence. Python and Composer recommendations belong in
the out-of-scope findings note for this npm/pnpm plan.

## Who owns which rule

Rules come in three layers. Audit owns the first two in deterministic Go, so its targets
already reflect them:

1. **Package-manager behavior**, such as root-only overrides, kept copies that satisfy every
   selector, the release a refresh installs, and Composer `conflict`, `provide` and `replace`.
2. **Framework, plugin and runtime conventions**, applied only when the lockfile or manifest
   shows the tool, such as Symfony Flex `extra.symfony.require` and the runtime support baseline.
3. **Remediation guidance**: how to carry out, verify and review a named change. This skill owns
   it. Use `ecosystems/npm.md` or `ecosystems/pnpm.md` for commands and the playbooks for tiers,
   specifications and checks.

Do not re-derive a layer 1 or 2 decision in the plan. When a target looks wrong, or the plan needs a
version, range or advisory the companion does not give, record it in the plan as an Audit gap with
the copy and what was missing, then research only that copy. When the target is right but a
command, playbook or tier is missing, record it as a framework gap.

## Evaluator 3 to 5 companions

A companion with `candidate_evaluation_version` 3, 4 or 5 names the targets, so the planner does
no registry version research for the paths it covers. Research only where a copy has
neither an action nor a next step, or the recommendation is `unknown`.

| Field | Use it as |
| --- | --- |
| `runtime` | The runtime baseline. When `evaluated` differs from `current`, every recommendation assumes the new line. Plan the runtime upgrade first with `playbooks/runtime-upgrade.md` and treat `impact` as its blast radius. |
| `plan` | The starting route set. Its `actions` are deduplicated across recommendations, in apply order, with the runtime upgrade first when there is one. Each action lists the recommendations it serves. Hold the routes affected by `conflicts` for resolution and form independent items from the other ready routes. |
| `plan.remaining[].next_steps` | The proposed residual route for an uncovered copy, with an exact target when available. |
| `alternatives[]` with `kind: minimum` | The lowest candidate release. Record it under the plan's decisions when the chosen target is a larger change. |
| `alternatives[]` with `kind: full_coverage` | A later major that would clear more copies than the chosen compatible target (evaluator 4). It is never the default route: the chosen target is a compatible bump, and the copies it leaves carry next steps. Offer the major only as a refactor route (below). |
| `runtime_option` | A release that clears the controller only on a newer runtime than the one evaluated. Record it as a migration route, not a ready item. |

Route each next step:

| Step | Route |
| --- | --- |
| `refresh` | The selectors already admit the target. Use the forecast and verify that the actual resolution clears the copy with `playbooks/tier-1-minor-bump.md`. |
| `manifest-edit` | Widen the named root declaration to admit the target. Use the tier its change size sets. |
| `parent-upgrade` | Upgrade the named parent to the named release, which admits the reason's clearing version. Use `playbooks/parent-upgrade.md`. |
| `override` | Force the target past the approved parent selectors. Prefer a `parent-upgrade` that covers those selectors. Account for other selectors and any required root manifest edits separately. Record the override under the plan's decisions (`process/03-plan.md`). |
| `upgrade-blocked` | A clearing release exists but cannot be installed as the project stands. The reason names the blocker, such as an unbound runtime or extension (`runtime_unbound:ext-xml`) or a locked package the release conflicts with. Plan the blocker's change as a prerequisite, then the upgrade. |
| `replace` | No published release clears the copy. Plan the items in `playbooks/no-upgrade-replacement.md`: a refactor or replacement design, behavior proof, then the change. |

A copy left with `requires_resolution` needs the package-manager preview to confirm the
resolved version. It has no next step because the target depends on that resolution.

### Evaluator 4 additions

Evaluator 4 can check targets against all OSV advisories captured for the package when OSV is
selected and capture completes. Preserve a partial `advisory_scope` and investigate the missing
evidence for the affected route. The evaluator prefers the highest compatible release that adds
no work, and prefers a compatible bump that clears the controller's own copy over a later major.

| Field | Use it as |
| --- | --- |
| `resolves_to`, `resolves_status` | On a `refresh` step or refresh action, record the predicted release and its advisory status. Hold the plain refresh when the forecast is `affected` or `unknown`, or its status is missing. Advance with a preview and audit that prove a clearing resolution, or select another verified route. |
| `covered[].reason: removed_by_target` | The copy leaves the install with the target; the preview must show it gone. |
| `plan.excluded` | Why a recommendation was omitted from the consolidated selection. Keep the omitted proposal out of the selected actions unless reviewed and selected. Reconcile copies still affected through `plan.remaining` and its next steps or a named hold and owner. |
| `evaluated[].blockers` | The selectors or installed peers that hold a controller release. An `override` step with these recorded satisfies the parent-candidate rule in `playbooks/parent-upgrade.md`. |
| `installed_deprecated` | The installed controller is deprecated. Record it, and present the controller's own upgrade as the refactor route beside an override that keeps it. |
| `dependency-resolution` action | A dependency the package manager resolves afresh; it needs no command of its own. |
| `runtime.impact`, `runtime.impact_unavailable` | On a moved runtime, an empty or absent impact list establishes no declared exclusions only when impact is available. If `impact_unavailable` is true, hold the migration's compatibility decision until the missing inventory is verified. |

**Majors need a refactor specification.** A major version may remove APIs or deprecated
features. Whenever clearing a vulnerability needs a major (an action or step with
`refactor_required`, a target or step whose change crosses a major, a `0.x` minor, or a `full_coverage` alternative the owner chooses), plan a
`refactor` specification item from `playbooks/compatible-major-upgrade.md` before the upgrade
item, even when breaking-change mapping finds no used API, so the evidence is reviewed. A
compatible version bump never needs one.

### Evaluator 5 additions

Evaluator 5 judges next steps on the graph each recommendation's own plan produces, and never
names an npm or pnpm release younger than its minimum release age (one day by default) or a
deprecated release.

| Field | Use it as |
| --- | --- |
| `candidates[].release_age` | The minimum release age Audit applied, and its source. Keep the project's own release-age settings; never lower them to install a target. |
| `upgrade-blocked` with `release_too_new:<published>` | The clearing release is younger than the minimum. Record the publish time and plan the upgrade as waiting; a later audit names it as the target. Ask the owner before applying an urgent fix early. |
| `refactor_required`, `change_size` | On an action or a `manifest-edit`, `parent-upgrade`, `override` or `upgrade-blocked` step: the change crosses a major or a `0.x` minor and needs a refactor specification (below). `current` on a step is the release it changes once the plan is applied. |
| `next_steps[].through` | A `parent-upgrade` of a grandparent. Upgrade or refresh the named release; the preview must install each listed `name version` below it down to the clearing copy. |
| `remaining[].reason: becomes_locked_copy`, `becomes` | The copy resolves to the named locked copy once the plan is applied. Link to its steps or hold, and verify the transition in the preview. Keep the original path open when the destination evidence is missing. |
| `actions[].unmet_peers` | Peers the action's new releases require that an installed copy does not satisfy. Plan the peer change in the same item or record why the warning is acceptable; the preview must show the peer state. |

Steps are judged per recommendation, not on the combined plan. When two plan actions touch the
same parent, confirm the step in the combined preview.

For example, a clearing target is `1.4.2` and the predicted plain refresh selects `1.4.3`, marked
`affected`. Keep the path open. A parent upgrade with a narrower child range can be a separate
route once its preview and audit show clearance. Keep any sibling copy outside that route in the
residual ledger.
