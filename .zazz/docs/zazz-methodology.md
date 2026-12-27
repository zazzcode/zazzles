# The Zazz Methodology

Zazz connects a human decision to a reviewable change. For Zazzles, start with
[AGENTS.md](../../AGENTS.md#start-here). Use this page to see the delivery cycle, the
[orientation](zazzles-agent-orientation.md#documentation-map) to locate a document, and
the [standards index](../standards/index.yaml) to find the rules that apply.

## Specification-Driven Delivery Cycle

| Stage | What a reviewer should be able to see |
| --- | --- |
| Frame the work | A goal in the [project](../project.md) or [plan](../project/implementation-plan.md), with a [proposal](../proposals/) when the direction is uncertain |
| Establish scope | An explicit request and a tracked [contract](../standards/agent-execution.md#authorization-and-delivery) identifying the outcome, constraints and evidence |
| Plan review | One independently checkable change or a [slice plan](../standards/pr-slices.md#plan-the-slices-before-implementation) with the order and checks for each PR |
| Build and verify | A scoped diff, evidence for each acceptance criterion and a current contract reflecting accepted changes |
| Review | A draft linked to the contract, [independent passes](../standards/pr-process.md#review-passes-run-in-series), verified fixes and a human decision |
| Learn | Updated product, architecture and standards pages, with [learnings](../learnings/README.md) and measurements where relevant |

A milestone groups work by time. A deliverable groups it by the outcome someone can
review. A project milestone can span features, repairs and maintenance. A roadmap entry
alone does not authorize implementation. The [project plan](../project/implementation-plan.md)
gives the current direction.

For example, an owner requests a documentation change in a named checkout. The lead
captures the expected result, updates the guide and checks its links on the same branch.
The reviewer follows the old links and verifies that each still reaches the right rule.
The owner can review the contract and change together.

## Bug fixes

A narrow bug can start with the [issue itself](../standards/bug-fixes.md#define-the-contract).
The same issue shows the [investigation and resolution](../standards/bug-fixes.md#issue-checkpoints).
Use [test protection](../standards/testing.md#protect-existing-tests-during-a-repair) for
an existing expectation and the [test change alert](../standards/pr-process.md#test-change-alert)
for its review. The bug standard distinguishes implementation attempts from review passes.

## Roles

| Role | Responsibility |
| --- | --- |
| Project Owner | Human accountable for project direction and durable context |
| Deliverable Owner | Human accountable for intent, scope, acceptance and review decisions. The Project Owner may fill both roles. |
| Contributor | Human engineer who may also own a deliverable |
| Lead Agent | Coordinates the change, integrates work and evidence, and reports to the owner |
| Contributor Agent | Performs the assigned implementation, testing, investigation or documentation |
| Verifier or QA Agent | Checks the result independently |

The [execution standard](../standards/agent-execution.md#delegated-agents) covers delegated
work. The [PR standard](../standards/pr-process.md#evidence-and-human-review) covers human
review and sign-off.

## Section Guide

Follow the row for the decision at hand. The last column gives a local procedure or example.

| Decision | Governing standard | Procedure |
| --- | --- | --- |
| Which solution fits the project? | [Design principles](../standards/design-principles.md) | [Architecture map](../architecture/README.md) |
| Who authorized this work and where can it happen? | [Agent execution](../standards/agent-execution.md#authorization-and-delivery) | [Worktree setup](worktree-setup.md#start-or-resume-in-an-existing-worktree) |
| What belongs in the contract? | [Spec hygiene](../standards/spec-hygiene.md) | [Specification index](../specifications/spec-index.md) and `spec-builder` |
| What happens when feedback changes the contract? | [Scope and authority](../standards/agent-execution.md#authorization-and-delivery) | [Change protocol](../../.agents/skills/spec-driven/SKILL.md#change-protocol) |
| What proves the result? | [Testing](../standards/testing.md#9-evidence-expected-on-a-pr), [execution records](../standards/agent-execution.md#execution-records) | [Contributor checks](../../docs/contributing.md#verification), `doc-check` |
| What happens to run output? | [Run artifacts](../standards/run-artifacts.md) | [Working protocol](zazzles-agent-orientation.md#working-protocol) |
| How should the change be reviewed? | [PR process](../standards/pr-process.md), [slices](../standards/pr-slices.md) | [Human review guide](human-in-loop-pr-review-strategy.md) and [stack operations](using-gh-stack.md) |
| Where should a new rule go? | [Standards catalog](../standards/README.md#types), [maintenance](../standards/contextual-split.md#maintenance-rules) | [Documentation map](zazzles-agent-orientation.md#documentation-map) |

## Core Model

Zazzles uses a Git-backed [documentation model](../../AGENTS.md#document-model).
Project and feature context live in [project documents](../project/). Architecture describes
the current implementation. Proposals explore decisions. Specifications bound a change.
[Local notes](../standards/agent-execution.md#execution-records) help resume it.
A durable rule belongs in the standard an agent will load when making that decision.

After merge, deployment, monitoring, support and maintenance may expose a new need.
A focused conformance PR can apply a named standard to an existing area. A change in product
direction can reopen the proposal or plan.

## Skills

The [local skills](../../.agents/skills/) implement the workflow. For a particular task
use the [startup table](../../AGENTS.md#load-context-by-task). For a new or revised skill,
start with the [agent skills standard](../standards/agent-skills.md).

## Reference Implementation

Zazzles adapts selected material from [zazz-skills](https://github.com/zazzcode/zazz-skills).
[zazz-board](https://github.com/zazzcode/zazz-board) is a separate reference implementation.
Other projects can declare a different integration branch, tracker or storage surface,
including a Git-backed wiki or Confluence. An external source needs a stable pointer with
title, owner, status and link. Those choices belong to each project.

For an upstream refresh, separate reusable practices such as a tracked contract, evidence,
review passes and one owner per rule from local choices such as the `stage` branch, sample
paths and model permissions. Compare the [local adaptations](README.md#sync-discipline)
before bringing changes back.
