# Dependency remediation implementation contracts

See the [local implementation contract](implementation.md) for the selected design and tests.

See [application verification](application-verification.md) for field acceptance
and [trial comparison](trial-comparison.md) for measuring competing repairs.

Use [CI evidence](ci-evidence.md) to reconcile planned jobs with saved execution results
and [count limits](ci-counts.md) to check test coverage.
Use [review units](review-units.md) to split target-app refactors into sized, installable drafts.

See [target-owned specifications](target-specs.md) for the installer and
refactor review contract. Check the [target layout](target-layout.md) for
Git visibility and private working directories.

Use the [ecosystem plan](ecosystem-plan.md) for future [Python](python.md)
and [PHP, Composer and Symfony](php.md) implementation and field acceptance.

The [local preview](../../../../docs/agent/README.md) implements the signed
dependency workflow. The contracts also cover release qualifications beyond the
preview. Use the [capability inventory](implementation.md) to distinguish the two.

The coding agent owns strategy, prioritization and delegation. Go enforces transitions
and verifies evidence. A refactor creates work and keeps every affected finding open.

Read the [architecture](architecture.md), [acceptance matrix](acceptance.md) and
[release criteria](12-release.md). For each unit start with a failing
control, prove the intended outcome and check that denied actions leave no effects.
Run the affected tests, review the exact revision independently and log unresolved risks.
A hold needs an owner, evidence, alternatives, recovery action and retry trigger.

## Dependencies

| Unit | Deliverable | Requires | First demonstrable result |
|---|---|---|---|
| [00](00-baseline.md) | Evidence inventory | Agreed starting tree | Reject missing expected evidence. |
| [01](01-state-and-policy.md) | Lead queue and action verifier | 00 | A replacement opens work automatically. An unrelated item advances during a hold. |
| [02](02-run-store.md) | Event storage, replay and control interface | 01 | Resume after interruption and explain each decision from the same input. |
| [03](03-audit-intake.md) | Project discovery, capability and evidence checks | 02 | A failed project can no longer appear clean. |
| [04](04-strategy-and-trials.md) | Strategy index, native proposals and trials | 03 | Compare alternatives on the same base and account for collateral changes. |
| [05](05-refactor-and-behavior.md) | Design, tests and refactor workflow | 03 | A missing API assertion becomes a prerequisite with its own proof. |
| [06](06-execution.md) | Approved execution and exact verification | 04, 05 | One fixture completes the whole local remediation path. |
| [07](07-delivery.md) | Independent review, publication and recovery | 06 | An interrupted draft request resumes without duplicates against a fake host. |
| [08](08-skills.md) | Skill and local guidance | 07 | A fresh agent can resume from the installed guides. |
| [09](09-installer.md) | Installation and recovery | 08 | Updates and uninstall preserve user changes. |
| [10](10-audit-output.md) | Audit reporting and lossless comparison | 00 | Large objectives retain an exact, independently checkable decision. |
| [11](11-source-coverage.md) | Source, artifact and ecosystem qualification | 03, 10 | Supported inputs have proven provenance. Unsupported inputs retain useful evidence. |
| [12](12-release.md) | Release verification | 09, 11 | Ship one supported entry path with rollback and no silent loss of coverage. |

## Direction for unattended runs

The product goal is a long-running agent that coordinates authorized
Dependency Audit, Code Scan and remediation work across applications and
microservices. It should resume from verified evidence, continue independent
work through blockers and produce tested draft PRs or ordered stacks.
Use the [owner review workflow](../../../../docs/agent/running-a-remediation.md#work-in-draft-prs)
for every proposal. Keep source and dependency evidence and decisions separate.

A future upgrade or replatforming request may start with a maintenance goal
even when there is no advisory. Define the supported runtime, platform and
service boundaries. Inventory callers, data contracts and deployment
constraints. Capture baseline behavior, compare viable migration paths and
require contract, integration and rollback tests for each layer. Include
data compatibility and a reversible cutover plan. Exercise changes only in
authorized isolated environments. A draft grants no deployment authority.

Before enabling that path, specify a separate objective and verification
contract. Test interruption, stale parents, incomplete service coverage and
failed rollback. A maintenance change must never invent finding IDs or imply
security clearance. This extension remains planned.

## Runtime lifecycle at intake

Every dependency run includes Node.js, Python and PHP lifecycle checks,
even without package advisories. Before selecting package versions, inspect
the actual runtime selectors, support commitments and dated upstream
evidence. Keep compatible maintained lines. For an end-of-life line,
preserve the original baseline and make the runtime upgrade the first
change. Resolve and verify dependencies under the proposed runtime.
For work already in flight, preserve published history and repeat affected
comparisons. Unresolved runtime evidence stays visible through final review.

The [installed procedure](../../../../agent/assets/remediate/references/runtimes.md)
owns the decision sequence. Test the installed skill, guides and starters
for early discovery, end-of-life upgrades, maintained and unknown lines,
and draft review without a separate owner checkpoint. Rehearse a zero-finding
run and an incompatible runtime trial. Keep signed decisions, finding
identities and the future maintenance objective separate.
