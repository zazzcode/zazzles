# From audit to fixed dependencies

[Zazzles documentation](README.md) · [Dependency Audit](audit/README.md) ·
[Remediation Framework](agent/README.md) · [Remediation rules](remediation/audit/README.md) ·
[Remediation philosophy](philosophy.md)

Dependency Audit reports affected copies, paths and clearing routes. The
[remediation design](agent/README.md) assigns strategy to the coding agent and
verification to Go tools.

## Who does what

| Participant | Responsibility |
| --- | --- |
| Dependency Audit | Reports affected copies, project coverage and candidate resolution routes from available evidence. |
| Coding agent | Selects a bounded objective, compares options, trials an authorized change and gathers evidence. |
| Go workflow | Replays Audit evidence, checks signed transitions and compares original targets on the candidate. |
| Operator and independent reviewers | Set allowed effects and approval policy, review exact artifacts and verify the resulting scope and behavior. |

Keep the original Audit bundle intact. The `--remediation-facts` option adds
`remediation.json` with candidate recommendations and supporting actions.
The agent reads the complete recommendation for a route and carries forward
every affected target outside its projection.
[Candidate recommendations](audit/rules.md#candidate-recommendations) ·
[Findings schema](audit/findings-schema.md)

## The three rule layers

| Layer | What it models | Where it lives |
| --- | --- | --- |
| Package-manager behavior | How npm, pnpm, Composer or a Python environment resolves, retains or overrides versions. For example, an override may apply only from the root manifest. | Dependency Audit adapters. [Audit rules](audit/rules.md#how-targets-are-chosen-on-real-graphs) |
| Framework, plugin and runtime conventions | Constraints beyond individual selectors. For example, Symfony Flex can limit the eligible versions of Symfony packages. | Dependency Audit rules, applied when the project provides the corresponding evidence. |
| Remediation guidance | How to choose a strategy, trial the route, preserve behavior and review the result. | [Rules for packages and runtimes](remediation/audit/README.md), [framework architecture](agent/how-it-works.md) |

The first two layers inform the release and route Audit can recommend. The
third guides implementation and verification for the selected objective.
[Contributor guide](contributing.md#audit-and-remediation-rules)

## From prediction to verified repair

Suppose Audit finds an affected package under two declarations. One proposed
parent upgrade reaches both selected copies and projects clearance for one.
The workflow's relationship report retains both paths. The agent trials the
complete recommendation and keeps both targets in scope. If a comparison on
the resulting tree verifies clearance for only one copy, the other remains
open with a viable next trial or a documented hold. If both clear after a
combined change, record the verified outcome for the exact candidate.

Repeat the behavior checks and verify production and all-dependency coverage
on the integrated tree. A migration adds a reviewed specification and caller
tests. The final journal status records the overall workflow outcome.
[How grouping works](agent/how-it-works.md#compare-and-reconcile)

### Follow dependency work with Code Scan

Give the Code Scan agent the Audit report and the dependency report with its
[required follow-ups](../agent/assets/remediate/references/behavior.md#required-follow-up).
[Take over follow-ups from upgrades](remediation/scan/choosing-findings.md#take-over-follow-ups-from-upgrades)
says who does which part.

Start the full source baseline at the integrated dependency commit and tree.
Preserve pre-migration source observations and reconcile their obligations
individually in the new objective. Retain and review a fresh Code Scan capture
for each source batch. For final review, independently designate a distinct
full Scan execution and repeat the caller checks. Bind the fresh Audit result
and acceptance for production and all dependencies to that same execution,
commit and tree. Retain the source and dependency outcomes
alongside each other in the handoff. The owning workflows record independent
acceptance. [Source verification and change checks](agent/code-scan-evidence.md#verify-a-rescan-sequence)
