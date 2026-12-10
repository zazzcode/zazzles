# Replace or remove a dependency with no suitable upgrade

## Planning card

Applies to a direct dependency or controlling parent whose supported releases cannot clear the
affected paths, or whose clearing line is end-of-life (never an eligible target; see
`process/02-triage.md`). Start from `process/02-triage.md` and, for a pinned or bundled copy,
`playbooks/parent-upgrade.md`. Record the candidate decision for each affected path before
scheduling a replacement. An empty audit suggestion, a stale release or an abandoned transitive
leaf alone leaves the candidate unproven.

An evaluator 3 Audit companion supplies the candidate state directly. A `replace` next step is
"No suitable maintained release on the path". An `upgrade-blocked` step is "Clearing release with
prerequisites", and its reason names the prerequisite.

| Candidate state | Evidence and next step |
| --- | --- |
| Evidence incomplete | Record uncovered candidates, unpublished metadata or ambiguous controlling paths and name the next targeted check. |
| Clearing release with prerequisites | Record the support evidence and required runtime, service, peer or application migration. Keep the upgrade as a route with its prerequisite phase. |
| No suitable maintained release on the path | Cite the applicable release ledger and controlling constraints. Compare removal, a built-in, a maintained substitute, or bounded application code. |
| Clearing route declined by the committer | Record the route and the reason it was declined. Carry the path and remaining risk into the chosen alternative. |

Plan the replacement as a phase whose steps carry every edit with before and after text, sized by the
decision policy of `process/03-plan.md`, and a tests-only phase before it for behavior that needs
coverage (omitted when phase `00` already proves it). Keep the candidate evidence in one file under
`evidence/`, and always record an accountable next decision, even when the phase waits for input.

A planning session stops reading here; the rest is for specify and implement.

## Qualify the route

When designing the item, record the evidence behind the candidate decision above:

- Record the project, scope, advisory IDs and aliases, all affected installed paths, and the
  manifest or parent that controls each path. Cite published releases, affected and patched
  ranges, deprecation and maintenance status, the candidate ledger and its coverage.
- Keep distinct controlling paths visible when they require different changes. A replacement
  can remove one affected path while another parent still installs a vulnerable copy.
- Inventory every used part of the controlling dependency. Include indirect use from framework
  discovery, scripts, build or test tasks, deployment, and feature flags. Check dynamic use before
  proposing removal. For each boundary, capture inputs, outputs, defaults, errors, side effects,
  persisted data and compatibility requirements that matter to the application.

## Choose how to preserve the behavior

Compare the viable options. Give the evidence behind an option you rule out, and explain when
only one remains. Compare behavior coverage, affected files and environments, introduced
dependency and lifecycle risk, migration and rollback effort, and ongoing ownership.

| Option | Evidence to collect |
| --- | --- |
| Remove the unused dependency or retire a feature | Show that supported entry points do not use it. Feature retirement requires the committer's explicit approval of the behavior change. |
| Use existing application, platform or framework functionality | Cite the supported API and runtime versions. Map defaults, errors and data formats at each boundary. |
| Adopt a maintained library | Check publisher support, release activity, licensing, runtime and peer compatibility, security advisories and the proposed dependency graph. Map the APIs and configuration the application uses. |
| Write a small piece of application code | Bound the implementation to proven requirements. Name its owner and input, error and compatibility checks. Use supported primitives or libraries for security-sensitive functionality. |
| Migrate to a supported clearing release | Show the compatibility matrix and tests for each required runtime, service or peer step. Route the chosen upgrade to the migration workflow. |

Recommend the smallest option that preserves the agreed behavior and clears the intended paths.
Use an adapter only where it limits the migration or lets existing callers keep their contract.
Name residual paths, the owners of those paths and the evidence that would change the decision.
If no option meets the requirements, record why, the decision owner and the next viable
investigation. Record any approved interim mitigation with the remaining exposure and expiry.

## Design, prove, refactor

1. **Design.** Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md`.
   Record the options and evidence, selected behavior contract, allowed files, expected lockfile
   changes, verification, rollout or data migration, and rollback. A separate reviewer checks the
   design. The design item ends at implementation approval and opens no PR. If the run objective holds the refactor,
   record the approved or pending design and the next decision in the plan.
2. **Behavior proof.** Run the frozen harness from `playbooks/regression-baseline.md` on the
   original dependency. Map normal and failure behavior to named assertions. Add a scoped test
   item with its own specification and implementation approval for uncovered behavior, and prove its new assertions
   pass and can detect a regression on the original implementation. Reuse adequate existing
   checks.
3. **Refactor.** Write and independently review the refactor specification. Get its own implementation approval
   greenlight, then hand it to the implementer. Move only the agreed call sites and configuration.
   Remove the old dependency through the package manager and compare the resulting graph to a
   reviewed preview. Keep the frozen behavior assertions. Route changed behavior, new unexpected
   dependencies, broader configuration changes or missing evidence through plan change.
4. **Verify and review.** Follow `process/06-verify.md`. Repeat the behavior checks, build, suite
   and relevant packaging or deployment checks. Confirm every targeted path is removed or reaches
   its documented state, compare same-scope advisories and aliases, and list any remaining copies
   and their owners. Include the replacement design, before-and-after behavior proof, dependency
   graph delta and rollback in the standalone refactor PR package. Draft publication and review follow-up control publication.
