# Fresh Astra session for Hybrid Architecture

**Dependency update, 2026-12-27.** The [Language Adapters proposal](../language-adapters.md#outcome)
was declined. The original brief below records earlier plans. No step here authorizes
adopting that proposal. Follow the [current package map](../../architecture/README.md#language-adapters-and-the-shared-core)
and the owner's current assignment.

## Original brief

Start in the owner's existing `scan-astra-research` worktree. The proposal branch is `scan-astra-hybrid-architecture`. Verify the current path, branch, worktree list, status, remote heads and [agent instructions](../../../AGENTS.md) before editing. Preserve unrelated work. The older invocation handoff belongs to a different branch.

## Mission

**Run unattended through implementation, verification and independent review.** The goal is to deliver one working, behavior-preserving extraction that measurably reduces duplication and complexity in existing Code Scan code. Begin work in the same session. Continue past the proposal, plan, spec, test harness and first promising result.

Independently assess the [six requirements](README.md#requirements-for-every-candidate) against the current implementation. You may simplify, replace or reject any architecture idea that does not demonstrate value. A defensible decision to retain the existing design is a valid outcome. Explain what you tried, what the measurements showed and what would change your recommendation.

PHP is a design constraint from the start and a **required implementation test in the first pilot**. Cover Python, JS, typed TS and PHP before expanding. Consider what another language would need to supply. Leave Java implementation for later.

## Staffing

Use the [latest available models for each role](../../standards/project-preferences.md#models-for-each-role). Check availability at the start of the session and record the exact models actually used in reports.

| Role | Model family | Responsibility |
| --- | --- | --- |
| Lead | Latest Astra | Strategy, architecture, orchestration, planning, specification creation, difficult implementation decisions, integration and final verification |
| Optional implementation subagents | Latest Sol | Bounded implementation, routine refactoring, fixture preparation, test work, documentation checks and other less complex tasks |
| Independent reviewers | Latest Astra | Challenge the design, review the specification, code and measurements, and verify corrections independently of the implementer |

Use subagents as needed for implementation, parallel independent work and fresh review. The lead decides when delegation helps. Give each Sol contributor a precise task, owned files, acceptance checks and limits. Assign disjoint files in the same worktree. Serialize edits to shared files. Return uncertainty and scope decisions to Astra. The lead reviews the diffs and reruns the relevant checks. No contributor approves its own work.

## First decisions

1. Read the [research record](research-findings.md), [design alternatives](design.md), [language contract examples](language-capabilities.md) and [analyzer ownership process](shared-analyzers.md). Check the current code and the [Language Adapters](../language-adapters.md) and [Python checks](../python-checks.md) proposals. Identify where the earlier work may be wrong.
2. Locate Fable's two analyzer specifications. Record revisions, responsibilities and any overlap. If unavailable, keep the unconfirmed areas reserved while doing independent measurement and inventory work.
3. Pin the real-application baseline and make the [record comparison](evaluation.md) reproducible. Verify which historical results apply. Keep the synthetic regression panel separate.
4. Compare leaving the code alone, a direct shared function and a narrow adapter. Select one credible pilot with a PHP consumer. Have a fresh Astra reviewer challenge the selection and the proposed measures.
5. Write a bounded, tracked implementation spec under `.zazz/specifications/scan/` before production changes. Include the comparison revisions, exact files, tests, PHP cases, maintenance measures, owner boundaries, PRs, rollback and rejection criteria. Follow the repository's specification workflow.
6. Implement and test the chosen extraction in the assigned worktree. Demonstrate actual use in Python, JS, typed TS and PHP. Compare the same inputs and maintenance tasks before and after. Keep behavior work separate and preserve every original regression expectation. Do not carry forward the earlier paid evaluation budget or refresh protected outputs.
7. Follow the [migration and independent review sequence](migration-strategy.md). Use small, reversible commits and draft PRs. Check the parent and head of each draft, monitor CI to completion, investigate failures and resolve in-scope review findings within the project review limits. Verify the final diff and CI on the same head. Require an independent Astra review before recommending expansion.

## Unattended decisions and recovery

**Do not ask Michael for decisions or wait for a reply during this run.** Michael will be unavailable for hours. You own the decisions. Use your best judgment, document the decision and press on. This applies to difficult tradeoffs as well as routine choices. Consider the evidence, prefer a reversible course when practical and record the alternatives, rationale, risk and result. Continue immediately. Keep the current revision, experiments, failures, decisions and next safe step in a local run log under `.zazz/ephemeral/`. Keep the implementation contract and acceptance evidence in tracked project documents.

- **An approach stalls.** Save the smallest failing example and checkpoint your work. Identify the failed assumption. Try a materially different design on the same inputs and criteria. Prefer a direct helper if the adapter adds cost. If one candidate cannot satisfy the PHP or maintenance tests, investigate another genuine shared rule before concluding that the architecture lacks value.
- **A dependency is missing.** Check available project records, branches and prior outputs. If Fable's specs are unavailable, reserve the disputed work and choose a demonstrably independent task. If a comparable application record is unavailable, continue other baseline comparisons, inventory, test design and independent review. Keep incomplete gates visible.
- **A test or CI job fails.** Reproduce it, compare the pinned parent and distinguish infrastructure failures from code regressions. Change the cause, then rerun the affected checks. Preserve failing evidence. Never relax a test, drop an application or silently redefine a measure to pass.
- **A step remains blocked.** Choose another path. Set aside only the blocked step, preserve the evidence and keep independent work moving. Revisit it when the prerequisite changes.

Finish when the implementation has been demonstrated and reviewed, when tested alternatives provide evidence for rejecting the design, or when a concrete external dependency prevents all further progress. Explain partial results and what would allow work to resume. A single failed approach does not end the assignment.

## Scope of this run

Leave merges, closure of earlier PRs and Fable review to Michael. Preserve branch history and unrelated edits. Keep evaluation offline, retain protected snapshots and follow the repository's review limits.

## Handoff to Michael

Return a short recommendation with the strongest contrary evidence, a per-application record reconciliation, before and after maintenance measurements, the PHP result, the independent verdict, links to any specs and drafts, and a summary of the decisions you made and why.
