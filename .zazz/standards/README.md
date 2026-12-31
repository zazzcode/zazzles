---
last_updated_at: 2026-12-27
---

# Standards

## Purpose

A standard governs work across deliverables. The [types table](#types) tells authors which
document owns a rule. Agents and reviewers use [index.yaml](index.yaml) to find the standards
for a task. Start with [design principles](design-principles.md), including
[the Bitter Lesson](design-principles.md#the-bitter-lesson), and follow the
[loading rules](contextual-split.md#how-to-select-standards).

A standard differs from the other documents under `.zazz/`:

- A **specification** bounds one deliverable and is done when that deliverable is.
- A **learning** records what was tried and what happened. It approves nothing.
- **Architecture** describes how the system works now.
- A **standard** says how work MUST be done from now on, and links the specification, learning or decision it comes
  from.

In addition to the design principles shared with human reviewers,
[AGENTS.md](../../AGENTS.md#start-here) requires [agent execution](agent-execution.md)
for every agent session. Use the local [methodology](../docs/zazz-methodology.md#section-guide)
to see how the rules fit together.

## Types

Each file has one type. Put a new rule into the type that matches the question it answers.

| Type | Holds | Files |
| --- | --- | --- |
| Design and project preferences | How the product decides, records and recommends, and how the project prefers work to be done | [`design-principles.md`](design-principles.md), [`scan-design.md`](scan-design.md), [`html-reports.md`](html-reports.md), [`remediation-plan-page.md`](remediation-plan-page.md), [`general-detection.md`](general-detection.md), [`tracing.md`](tracing.md), [`decision-model-requests.md`](decision-model-requests.md), [`analyzers.md`](analyzers.md), [`project-preferences.md`](project-preferences.md) |
| Code and tests | How code is laid out and tested | [`code-structure.md`](code-structure.md), [`testing.md`](testing.md) |
| Process | How bugs are investigated, how pull requests are sized, split, titled, reviewed and merged, and where the output of a run is kept | [`bug-fixes.md`](bug-fixes.md), [`pr-process.md`](pr-process.md), [`pr-slices.md`](pr-slices.md), [`run-artifacts.md`](run-artifacts.md) |
| Implementation planning | How to organize an initiative and its work bundle, plan, supporting material and dependent slices | [`implementation-planning.md`](implementation-planning.md) |
| Documents and specifications | How to choose an implementation contract, index specifications, cite documents, use YAML front matter and check length exemptions | [`markdown-structure.md`](markdown-structure.md), [`docs-hygiene.md`](docs-hygiene.md), [`docs-hygiene-reference-structure.md`](docs-hygiene-reference-structure.md), [`spec-hygiene.md`](spec-hygiene.md), [`contextual-split.md`](contextual-split.md) |
| Agent execution | Session guardrails and authority | [`agent-execution.md`](agent-execution.md) |
| Zazz framework skills | Authoring reusable Zazz skills and local workflow extensions in `.agents/skills/` | [`zazz-framework-skill-authoring.md`](zazz-framework-skill-authoring.md) |
| Remediation skills | Authoring skills for installation into applications from `agent/assets/` | [`remediation-skill-authoring.md`](remediation-skill-authoring.md) |

A rule about what the scanner records or recommends goes into `scan-design.md`, and one about what is sent to the
decision model or how a question is written goes into `decision-model-requests.md`. A rule about how the team works, decides or
measures goes into project preferences, unless a process or document standard already owns it.

## Not the same as a target application's standards

These standards govern work on Zazzles itself. A target application meets two other kinds of guidance:

- **Project standards.** The installer puts separate, editable starters into each target application under
  `.zazzles/standards/`, with their own index. That application's team owns them, and an upgrade never replaces one
  that the team edited ([installing](../../docs/agent/installing.md#customize-remediation-policy)).
- **Strategy cards.** One card per repair pattern says how a weakness is repaired in any project. Zazzles manages the
  cards and the installer delivers them, as [specification 02](../specifications/scan/remediation-strategies/02-strategy-cards.md)
  specifies. Where a card and a project standard differ, the agent follows the standard
  unless it leaves the weakness open
  ([remediation strategies, rule 4](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here)).

## Curation policy

Two tiers exist (see [`contextual-split.md`](contextual-split.md)):

1. **Vendored methodology standards**: stack-agnostic, adapted from
   [zazz-skills](https://github.com/zazzcode/zazz-skills) `docs/standards/`. Divergence is recorded below.
2. **Repository standards**: written for this repository. Code and test standards describe real code. Design and
   preference standards record decisions with their sources.

The upstream stack-specific baselines (Python/Flask, SQL Server stored procedures, React/Next, AWS Lambda,
Drizzle/Neon) are not vendored. This repository is one Go module with no web frontend, no SQL Server and no serverless
deployment.

## Local divergence from upstream

Recorded so that a future upstream sync does not overwrite them:

- **`contextual-split.md`** explains how to select and maintain standards here. It owns the
  [backlog](contextual-split.md#to-be-authored-for-code-scan). Proposed files have no active routes.
- **`pr-process.md`** retains scope labels, one logical change, cleanup, CVE titles and draft-first
  human merge. Local labels, review passes and [slice planning](pr-slices.md) reflect this project.
- **`implementation-planning.md`** records the work bundle conventions in use here.
  Keep the planning, specification and execution skills aligned when refreshing them.
- **`spec-hygiene.md`** uses tracked Zazzles contracts and the narrow issue exception.
  Recording why a decision was made is reusable. The [requirement for language-specific
  conditionals](design-principles.md#2-one-rule-for-every-programming-language) is a
  Zazzles design choice. Keep that distinction when adapting the workflow elsewhere.
- **`docs-hygiene.md`** and **`docs-hygiene-reference-structure.md`** keep the portable writing,
  citation and section conventions. Examples from other stacks illustrate writing conventions only.

An upstream refresh of the Zazz framework skill rules MUST leave the product's Remediation
authoring rules independent. Their file formats can agree without sharing a release cycle.

## Adding a standard

Use [maintenance rules](contextual-split.md#maintenance-rules) for authorship, registration and
the catalog check. When refreshing from upstream, retain the local decisions above.
