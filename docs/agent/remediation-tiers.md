# Dependency remediation tiers

[Remediation Skills](README.md) · [Specifications](remediation-specs.md) ·
[Checkpoints](checkpoints.md)

The plan assigns a provisional tier using the version change, the application’s actual use and
published release evidence. Each affected library and workspace member remains visible.

| Plan outcome | Typical change | Planned review |
| --- | --- | --- |
| Tier 1 | Patch or minor with compatible application APIs and peers | Up to ten eligible units from one project and ecosystem in a PR |
| Tier 2 | Major, `0.x` minor, or breaking upgrade compatible with the current application code | Usually one upgrade PR per unit, with a test PR first when coverage is inadequate |
| Tier 3 | Upgrade requiring application changes | One upgrade PR per unit, with safety tests first |
| Replacement | No suitable upgrade | Design specification, then separate test and refactor work items |

After approving the plan, you can run Tier 1 batches for npm and pnpm. Other tiers and replacement
work can be planned for a later execution increment.

## Choose and verify a Tier 1 batch

Owners and agents follow the same [Tier 1 playbook](../../agent/assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md)
from audit and plan review through verification. The installed copy is under the Lead skill's
`playbooks/` directory.

At C2, choose the grouping and whether any unit needs tests first. A low-risk unit has a patch or
minor release that clears the advisories, no incompatible change in an API the application uses,
and no peer major change. Its change fits the lockfile and at most the package manifest. The
specification records each expected resolution, workspace, advisory, and untested call site. Review
and explicitly greenlight the batch at C3.

A separate implementer records build and test results on the clean starting branch. It applies
each approved upgrade with the package manager and reviews the generated lockfile. An unexpected
package addition, removal, or major change pauses the work for C4. The implementer runs the build
and existing suite again and compares a complete new audit against the original scope and findings.
Every targeted advisory and alias must clear, and the audit must show no new advisory. The evidence
records any extra lockfile changes and which checks could not run.

## When a batch fails

The implementer saves the failure, restores the starting dependency state and tests smaller subsets
to isolate the failing unit. The Lead brings the evidence to C4. A peer or configuration adjustment
can move a unit to Tier 2, and a needed application change moves it to Tier 3. When the proposed
change would need a test edited, discuss the baseline, a separate test item or deferral at C4. The
agent preserves existing assertions. It verifies the remaining approved units together again, with
a fresh audit, before preparing the draft. The Lead seeks C5 and C6 approval for publication.
