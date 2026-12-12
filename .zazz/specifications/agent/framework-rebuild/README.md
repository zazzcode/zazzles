# Rebuild the dependency remediation framework

**Design proposal for a new worktree, 12 December 2026.** No application execution,
deletion, policy change or publication is authorized by this plan. The current product
continues to run until its replacement passes the cutover tests.

## Recommendation

Start with an empty implementation of the Lead workflow and a new, compact skill set.
Reuse tested machinery below that boundary. Keep the current installable release working
until a single reviewed change switches it over. Delete displaced material in that change
only after every obligation has an owner, a replacement and a passing check.

This approach gives the new design room to change without losing working code or training
a second generation of tests to recognize the old directory layout. In the inspected
checkout, `agent/` includes 66 skill files, 62 files in the native candidate package
including tests, an installer, schemas, answer keys and replay fixtures. Deleting the
directory up front would also delete much of the evidence needed to judge the rebuild.

**The key invariant is simple. An application refactor is a reason to schedule work. It
can never close a finding.** The existing coding agent acts as Lead. It chooses a
strategy and owns progress. Go checks eligibility, evidence and the permitted next
action. No additional decision model or hosted coordinator is required.

## Read this first

- [Preview status and remaining qualification](preview-status.md) records what the first review unit exercises.

- [Execution prompt for a fresh session](execution-prompt.md) starts with verification and a safe first milestone.
- [PR decisions and starting revision](pull-requests.md) explains how to preserve the useful parts of the current stack.
- [Architecture and shared contracts](architecture.md) defines interfaces, approval boundaries and recovery semantics.
- [Migration inventory](migration.md) assigns a destination to the current components and defines rollback.
- [Acceptance matrix](acceptance.md) maps the five field runs and six pending specifications to portable tests.
- [Evidence behind the design](../framework-improvements/01-lessons.md) explains the NodeGoat failures, actual results and limits.

## Delivery sequence

Each numbered document is one proposed review unit. The numbers give a safe serial
order. The dependency column identifies the earliest safe start for independent work.
Review each unit on its own merits. Do not open a thirteen-branch stack by default.

| Unit | Deliverable | Requires | First demonstrable result |
|---|---|---|---|
| [00](00-baseline.md) | Inventory and compatibility tests | Agreed starting tree | Reproduce the current contracts without modifying the installed product. |
| [01](01-state-and-policy.md) | Lead queue and action verifier | 00 | A replacement opens work automatically. An unrelated item advances during a hold. |
| [02](02-run-store.md) | Event storage, replay and control interface | 01 | Resume after interruption and explain each decision from the same input. |
| [03](03-audit-intake.md) | Project discovery, capability and evidence checks | 02 | A failed project can no longer appear clean. |
| [04](04-strategy-and-trials.md) | Strategy index, native proposals and trials | 03 | Compare alternatives on the same base and account for collateral changes. |
| [05](05-refactor-and-behavior.md) | Design, tests and refactor workflow | 03 | A missing API assertion becomes a prerequisite with its own proof. |
| [06](06-execution.md) | Approved execution and exact verification | 04, 05 | One fixture completes the whole local remediation path. |
| [07](07-delivery.md) | Independent review, publication and recovery | 06 | An interrupted draft request resumes without duplicates against a fake host. |
| [08](08-skills.md) | Replacement skills and generated documents | 07 | A fresh agent follows the candidate workflow without reading the old process. |
| [09](09-installer.md) | Upgrade, compatibility and rollback rehearsal | 08 | Old and new installations round-trip without losing user changes. |
| [10](10-audit-output.md) | Audit reporting and lossless comparison | 00 | Large objectives retain an exact, independently checkable decision. |
| [11](11-source-coverage.md) | Source, artifact and ecosystem qualification | 03, 10 | Supported inputs have proven provenance. Unsupported inputs retain useful evidence. |
| [12](12-cutover.md) | Integrated validation, cutover and removal | 09, 11 | Ship one supported entry path with rollback and no silent loss of coverage. |

**First milestone:** complete 00–02 using offline fixtures. **Second:** exercise 03–06
end to end locally. **Third:** prove 07–09 against a fake host and disposable installs.
Audit work 10–11 can progress independently at the indicated boundaries. Sequence
changes that touch the same contracts. Finalize with 12 only after independent review.

## Decisions for the owner

The proposal assumes the existing operator-provisioned helper can gain an additive
workflow command group. Legacy installs without that helper retain their documented
capabilities. New enforcement requires a verified helper. No fallback may bypass a hold.

Before changing installed behavior, decide the [policy questions](architecture.md#decisions-before-activation),
including default human review for consequential refactors. Before merging framework
changes, agree on review units and follow the [cross-specification change rule](../contract.md#11-change-rule).
Offline experiments can exercise the alternatives without selecting a new default.

The [earlier improvement proposal](../framework-improvements/README.md) remains the
record of the problems. This series refines its offline verifier and subsequent work into
one implementation order. Do not build two Lead engines.
