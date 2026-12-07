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

## Evaluator 3 companions

A companion with `candidate_evaluation_version: 3` names the targets, so the planner does
no registry version research for the paths it covers. Research only where a copy has
neither an action nor a next step, or the recommendation is `unknown`.

| Field | Use it as |
| --- | --- |
| `runtime` | The runtime baseline. When `evaluated` differs from `current`, every recommendation assumes the new line. Plan the runtime upgrade first with `playbooks/runtime-upgrade.md` and treat `impact` as its blast radius. |
| `plan` | The starting route set. Its `actions` are deduplicated across recommendations, in apply order, with the runtime upgrade first when there is one. Each action lists the recommendations it serves. Resolve every entry in `conflicts` before you form items. |
| `plan.remaining[].next_steps` | The residual route for each uncovered copy, with exact targets |
| `alternatives[]` with `kind: minimum` | The lowest candidate release. Offer it at plan approval when the chosen target is a larger change. |
| `runtime_option` | A release that clears the controller only on a newer runtime than the one evaluated. Record it as a migration route, not a ready item. |

Route each next step:

| Step | Route |
| --- | --- |
| `refresh` | The selectors already admit the target. Use a lockfile refresh in `playbooks/tier-1-minor-bump.md`. |
| `manifest-edit` | Widen the named root declaration to admit the target. Use the tier its change size sets. |
| `parent-upgrade` | Upgrade the named parent to the named release, which admits the reason's clearing version. Use `playbooks/parent-upgrade.md`. |
| `override` | Force the target past the named parent selectors. Prefer a `parent-upgrade` step for the same copy when one exists, and review the override as `process/03-plan.md` requires. |
| `upgrade-blocked` | A clearing release exists but cannot be installed as the project stands. The reason names the blocker, such as an unbound runtime or extension (`runtime_unbound:ext-xml`) or a locked package the release conflicts with. Plan the blocker's change as a prerequisite, then the upgrade. |
| `replace` | No published release clears the copy. Plan the items in `playbooks/no-upgrade-replacement.md`: a refactor or replacement design, behavior proof, then the change. |

A copy left with `requires_resolution` needs the package-manager preview to confirm the
resolved version. It has no next step because the target depends on that resolution.
