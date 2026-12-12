# Remediation framework improvements

**Proposal for the next implementation session.** The December 2026 review covered five
applications using framework revision `619517b`. This directory records the findings and
proposes changes. The installed rules remain in force until an approved implementation
changes them.

**A finding that requires application refactoring stays open. The Lead MUST initiate the
next workflow automatically.** That means assigning a design, identifying missing behavior
checks, scheduling test work where necessary and obtaining the required review before
implementation. Writing “requires refactor” in a report does none of those things.

## Where to start

| Read | Use it to |
|---|---|
| [What failed and what worked](01-lessons.md) | Understand why a technically promising trial stalled, why some drafts advanced too early, and what the five applications actually proved. |
| [Lead orchestration specification](02-lead-orchestration.md) | Implement the first deliverable. Start with a deterministic decision about the next permitted action for each open finding. |
| [Replacement, tests and refactoring](03-refactor-workflow.md) | Follow one example from detection to a reviewed migration. Decide when to require human review. |
| [Strategies and common tools](04-strategies-and-tools.md) | Match known failures to the next trial and decide which mechanics belong in Go. |
| [Audit evidence and reporting](05-audit-and-reporting.md) | Preserve evidence quality, scope and target identity from intake to final delivery. |
| [Regression and delivery plan](06-regression-plan.md) | Turn the field failures into portable tests and sequence subsequent deliverables. |

## Five priorities for the Lead

1. **Recover after review findings.** Route a correction to its owner, preserve valid proof,
   rerun invalidated checks and request a fresh review within the permitted budget.
2. **Separate the failure from its consequence.** A missing publication assertion can block
   a draft while the tested dependency graph remains a useful candidate. A failed behavior
   check reopens the technical route.
3. **Continue independent work.** Track the prerequisites shared by different findings.
   A hold blocks its dependents. The Lead selects the next safe, high-impact item.
4. **Start migrations when upgrades run out.** Prove the dependency constraint, compare
   alternatives and assign the test and refactor work. An unattended run can prepare a
   complete review package even when a human must approve the eventual change.
5. **Verify with shared code.** Keep strategy and application-specific design with the
   existing agent. Give it typed Go results for repeatable checks and recovery. No additional
   decision model is required.

## What success means

For each supported finding, seek a verified fix or a demonstrated technical blocker with an
actionable recovery path. An outstanding spec, missing permission, exhausted review budget
or untried migration remains **open**. The run may finish with an honest partial result.
A draft, an approved spec or a lower total cannot establish remediation on its own.

This work builds on the [existing agent specifications](../README.md), the
[solve loop](https://github.com/zazzcode/zazzles/blob/d97bcb930d7e25e0e09e6abcad1aef9dd72d87ba/.zazz/specifications/agent/remediation-improvements/01b-solve-loop.md) and the
[earlier planning lessons](../../../learnings/remediation-framework/README.md).
It covers the Lead's responsibility for what happens **between** technical trials,
reviews and delivery. It does not replace the solver or loosen existing authorization.

## Handoff

Start the next worktree from a revision containing this directory. The first implementation
prompt is in the [Lead specification](02-lead-orchestration.md#agent-implementation-prompt).
The regression cases use synthetic inputs. No private captures, prior chat, external service
credentials or access to the five application repositories are required.
