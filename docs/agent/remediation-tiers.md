# Dependency remediation tiers

[Remediation Skills](README.md) · [Specifications](remediation-specs.md) ·
[Checkpoints](checkpoints.md)

## Preview strategy patterns

Use observed behavior to choose the route. Keep tier labels for the default
planning workflow described below.

| Evidence | Preview route | What to check |
|---|---|---|
| A patch, minor or major release works unchanged | Dependency-only upgrade or refresh | Compare exact advisories and the frozen behavior suite |
| A parent change can cover several children | Parent upgrade | Inspect the full recommendation and all controlling manifests, then verify every grouped finding |
| A caller or runtime must change | Migration | Design, API coverage, tests for gaps and migration approval |
| No suitable maintained component remains | [Replacement](dependency-replacement.md) | Compare a substitute and owned code, then verify removal and behavior |

If migration effort is comparable, trial the lowest clearing and newest supported
stable releases on the same base. Retain both results and explain the choice.
A [verification partition](how-it-works.md#how-grouping-works) only divides the
evidence request. It neither chooses a route nor creates a delivery batch.

## Default planning tiers

The plan assigns a provisional tier using the version change, the application’s actual use and
published release evidence. Each affected library and workspace member remains visible. Where compatibility evidence is
incomplete, the plan assigns the higher tier and records the gap.

| Plan outcome | Typical change | Planned review |
| --- | --- | --- |
| Tier 1 | Patch or minor with compatible application APIs and peers | Up to ten eligible units from one project and ecosystem in a PR |
| Tier 2 | Major, `0.x` minor, or breaking upgrade compatible with the current application code | Usually one upgrade PR per unit, with a test PR first when coverage is inadequate |
| Tier 3 | Upgrade requiring application changes | One upgrade PR per unit, with safety tests first |
| Replacement | No suitable maintained upgrade | Design specification, behavior proof, then standalone refactor |

After approving the plan, you can run Tier 1 batches and parent-led upgrades for npm and pnpm.
Use the [compatible major playbook](../../agent/assets/skills/zazzles-dependency-remediation/playbooks/compatible-major-upgrade.md)
when supported runtime and used behavior are unchanged. Plan major upgrades with runtime,
service or application prerequisites as standalone migrations. Qualify unsupported runtime
and service combinations early while independent dependency fixes continue. Use verified
intermediate configurations to decide the order. A coupled change can share a migration item
when no usable intermediate combination exists and the target behavior is covered by tests. Follow the
[replacement strategy](dependency-replacement.md) for dependencies without a suitable upgrade.
Start with compatible work and schedule substantial migrations and refactors behind it.

## Parent-led upgrades

Many findings are in packages you do not declare. A refresh cannot clear a copy that a parent
pins to an exact version, excludes by its range, or ships inside its own bundle. The plan walks
every installed copy to the nearest package you do declare and groups the copies one change would
clear. A separate investigator then checks published releases of that package in order and
records which is the first to clear the copy and why earlier ones do not.

The [parent-upgrade playbook](../../agent/assets/skills/zazzles-dependency-remediation/playbooks/parent-upgrade.md)
previews the change on a disposable copy of the lockfile, compares every moved package with the
specification, and applies it to your branch only when they match. A finding counts as fixed only
when no installed copy remains affected. A fixed copy beside an affected one is reported as
partially fixed, with the remaining path and its controlling parent.

When the clearing release needs a newer runtime or database server, plan a migration item with
a matrix of current, intermediate and proposed versions. Proceed when the tests and decisions
for those prerequisites exist.

## Choose and verify a Tier 1 batch

Owners and agents follow the same [Tier 1 playbook](../../agent/assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md)
from audit and plan review through verification. The installed copy is under the Lead skill's
`playbooks/` directory.

At Plan approval, choose the grouping and whether any unit needs tests first. A low-risk unit has a patch or
minor release that clears the advisories, no incompatible change in an API the application uses,
and no peer major change. Its change fits the lockfile and at most the package manifest. Batch
units that can use the same baseline and verification, have a reviewable combined lockfile diff
and can be isolated if a check fails. The specification records each expected resolution,
workspace, advisory and untested call site. Review
and explicitly greenlight the batch at Implementation approval.

A separate implementer records build and test results on the clean starting branch. It applies
each approved upgrade with the package manager and reviews the generated lockfile. An unexpected
package addition, removal, or major change pauses the work for a plan change. The implementer runs the build
and existing suite again and compares a complete new audit against the original scope and findings.
Every targeted advisory and alias must clear, and the audit must show no new advisory. The evidence
records any extra lockfile changes and which checks could not run.

## When a batch fails

The implementer saves the failure, restores the starting dependency state and tests smaller subsets
to isolate the failing unit. The Lead brings the evidence to Plan change. A peer or configuration adjustment
can move a unit to Tier 2, and a needed application change moves it to Tier 3. When the proposed
change would need a test edited, discuss the baseline, a separate test item or deferral then. The
agent preserves existing assertions. It verifies the remaining approved units together again, with
a fresh audit, before preparing the draft. The Lead records your decisions on draft publication and review follow-up.
