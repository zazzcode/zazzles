# Remediation framework

Remediation Skills help your coding agent turn saved Dependency Audit evidence
into reviewed changes and verify every original finding on one integrated Git
revision. The agent chooses the approach. The target-local `remediate` command
qualifies evidence, enforces the signed workflow, and records what is ready,
blocked, or verified.

Browse the [sample applications and their project repositories](../samples/README.md). The
[Capital example](../audit/agents/README.md#when-a-fix-needs-investigation) shows how
to distinguish a proposed upgrade from a decision that needs investigation. Use a
complete baseline for remediation. Public samples and SBOMs omit required run evidence.

**Looking for the rules?** This folder says how to install and run the framework, and holds its schemas.
[How the remediation agent works](../remediation/README.md) explains what the agent does and why, what
you see in a pull request and what you can change.

## How the skill is organized

The installed skill starts at `SKILL.md`, which routes an agent to one card per task.

| Part | What it covers | Where |
|---|---|---|
| Step 0 | Text that would mislead an agent, removed or reworded before the first audit or scan | [Prepare the text](../../agent/assets/remediate/references/prepare-text.md) |
| Dependency work | Working tests first, the loop from capture to verification, runtimes, recommendations, choosing an upgrade, replacing a library | [Dependency loop](../../agent/assets/remediate/references/dependencies.md) and the cards it links |
| Package managers | Files, commands and known holds of one manager, one card each | [Package managers](../../agent/assets/remediate/references/ecosystems/index.md) |
| Code Scan work | Selecting, triaging, repairing and rechecking a finding, shared code, the review log | [Source handoff](../../agent/assets/remediate/references/sources.md) |
| Repair strategies | One card per way to repair a Code Scan weakness | [Strategy index](../../agent/assets/remediate/references/strategies/index.md) |
| Any change | Behavior proof and PR text, stacked drafts, refactors, CI, recovery | [Behavior and delivery](../../agent/assets/remediate/references/behavior.md), [branch management](../../agent/assets/remediate/references/stack.md) |
| Project settings and signed runs | The team's own rules, and the signed control commands | [Project settings](../../agent/assets/remediate/references/project-settings.md), [control interface](../../agent/assets/remediate/references/control.md) |

## Guides

- [Install Remediation Skills](installing.md) in the application repository.
- [Check runtime support](running-a-remediation.md#check-runtime-support-before-selecting-packages)
  for Node.js, Python and PHP from Audit's lifecycle evidence before planning
  package updates.
- Planned: [Decisions that need the owner](owner-decisions.md), such as a runtime raise, and how you answer them.
- [Run a remediation](running-a-remediation.md) from saved captures through
  local verification, agent review and owner approval.
- [From a fix to the owner's approval](running-a-remediation.md#from-a-fix-to-the-owners-approval): fix, test,
  review by another agent, fix what it found and review again, for at most four rounds. When a
  review passes, the owner marks the pull request ready and decides what to merge.
- [Plan review units](planning-review-units.md) so each pull request stays small,
  installable and reviewable, with slicing kept as a last resort.
- [Understand the architecture](how-it-works.md), including coverage,
  relationship-aware comparison, and recovery.
- [Code Scan remediation plan page](scan-plan-page.md) to choose phases in a
  browser and save `remediation-phases.json` for the Agent.
- [Work with saved Code Scan evidence](code-scan-evidence.md) to inspect private intake,
  compare rescans and verify the evidence for independent source review.
- [Contribute](contributing.md) to the controller, evidence adapters, installer,
  and skill.

The integrated dependency workflow covers locked npm and pnpm projects with
both detector scopes, and locked Yarn 1 and Yarn 4 projects with their one all-scope pass,
with qualified frozen Audit evidence. Candidate preparation,
test execution, and any hosted publication require separately authorized actors
or tools. The included offline rehearsal exercises the controller with real
Audit capture and comparison over synthetic evidence. Code Scan repairs use an
[independent source handoff](how-it-works.md#code-scan-handoff).
