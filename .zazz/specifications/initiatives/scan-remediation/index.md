# Code Scan remediation

[Specification history](../../index.md#code-scan-remediation) · Code Scan and Remediation · Started 2026-12-31

**State:** started on 2026-12-31. Design exploration is captured in the
[proposal](../../../proposals/code-scan-remediation-plan.md) and the
[implementation plan outline](implementation-plan.md). No slice specification or code is built yet.
**Branch:** `scan-remediation-planning`.
**Owner:** the project owner.

## What it is

After Code Scan finishes, Zazzles builds an interactive remediation plan of pull requests, shows the whole plan and
its tracked decisions on one HTML page, and runs a spec-gated, wave-ordered remediation and rescan loop through the
Remediation Framework.

Unlike Dependency Audit's unattended overnight workflow ([Audit remediation planner](../audit-remediation-planner/index.md)),
Code Scan remediation is **selective and spec-gated**: the owner chooses which units to work on, reviews and approves
a short target-app specification before any code is written, and uses targeted rescans after shared fixes to update
plan progress before moving to dependent routes.

## Scope

| In | Out |
|---|---|
| Immutable Code Scan remediation plan record (`remediation-plan.json`), query interface, and live work record (`remediation-work.json`) | Scanner detection accuracy and new weakness analyzers (owned by [Scan review finding reduction](../scan-review-finding-reduction/index.md) and [Declared facts](../scan-declared-facts/index.md)) |
| Tiered server-side grouping: **Tier 0 Settings → Tier 1 Middleware & shared code/functions** (including registered `function` entries and promotable repeated controls) **→ Tier 2 Ingress** (HTTP route, GraphQL resolver, gRPC method), with Client / Browser entries grouped separately | Dependency upgrades and lockfile planning (owned by [Audit remediation planner](../audit-remediation-planner/index.md)) |
| HTML plan page sharing styling, template parts, and amber **Decision required** / **Decided** tracking with the [remediation plan page standard](../../../standards/remediation-plan-page.md) | Automated merging (merging always stays with the owner) |
| Remediation Framework skill, strategy-card, and standard updates: target-app specs in `.zazzles/specs/` + `specs-index.md`, "Decisions needed" + disposition table, uniform 2 stacked PRs in v1, and **Tier 0/1 → targeted rescan → updated plan progress → Tier 2** waves | Mechanical single-route 1-PR fast-track (deferred until real trials show whether uniform 2 PRs creates friction) |
| End-to-end iterative trials and rescan verification on sample and real applications | — |

## Specifications

The [implementation plan](implementation-plan.md#the-slices) orders seven slices across three delivery phases:

| # | Phase | Specification | State |
|---:|---:|---|---|
| 01 | 1 | [01 — Plan record and tiering](01-plan-record-and-tiering.md) | Draft specification (not built) |
| 02 | 1 | [02 — Work record, update CLI and rescan reconciliation](02-work-record-and-cli.md) | Draft specification (not built) |
| 03 | 1 | [03 — Plan HTML page and scan CLI wiring](03-plan-html-page.md) | Draft specification (not built) |
| 04 | 2 | [04 — Spec-gate workflow, target specs and skill updates](04-spec-gate-workflow-and-skills.md) | Draft specification (not built) |
| 05 | 2 | [05 — Phased rescan loop and decision persistence](05-wave-rescan-and-decisions.md) | Draft specification (not built) |
| 06 | 2 | [06 — Strategy cards and target standards](06-strategy-cards-and-standards.md) | Draft specification (not built) |
| 07 | 3 | [07 — Iterative phased trials and verification](07-wave-trials-and-verification.md) | Draft specification (not built) |

## Documents by date

| First recorded | Document |
| --- | --- |
| 2026-12-31 | [07 — Iterative phased trials and verification](07-wave-trials-and-verification.md) |
| 2026-12-31 | [06 — Strategy cards and target standards](06-strategy-cards-and-standards.md) |
| 2026-12-31 | [05 — Phased rescan loop and decision persistence](05-wave-rescan-and-decisions.md) |
| 2026-12-31 | [04 — Spec-gate workflow, target specs and skill updates](04-spec-gate-workflow-and-skills.md) |
| 2026-12-31 | [03 — Plan HTML page and scan CLI wiring](03-plan-html-page.md) |
| 2026-12-31 | [02 — Work record, update CLI and rescan reconciliation](02-work-record-and-cli.md) |
| 2026-12-31 | [01 — Plan record and tiering](01-plan-record-and-tiering.md) |
| 2026-12-31 | [Mockups: Code Scan remediation plan (before work & in progress)](mockups/README.md) |
| 2026-12-31 | [Implementation plan](implementation-plan.md) |

## Sources and related work

- [How should the owner choose which Code Scan findings are repaired?](../../../proposals/code-scan-remediation-plan.md) — design proposal and owner decisions.
- [The page of a remediation plan](../../../standards/remediation-plan-page.md) — shared HTML styling, decision blocks, and immutable-plan / live-work-record rules.
- [How the owner answers a decision](../../agent/owner-decisions.md) — standing defaults in `.zazzles/standards/project-preferences.md` vs. per-run decisions.
- [Source remediation workflow](../source-remediation/index.md) — earlier 2026-12-15 loop ([02 — The loop](../../agent/source-remediation-workflow/02-the-loop.md)) whose shared-first and targeted-rescan ideas this initiative carries forward and supersedes where unbuilt.
- [Interpreting Code Scan results](../../../../docs/scan/interpreting-results.md#where-each-problem-is-shown) — problem homes, `shared_code.cards`, `registered_functions`, settings scopes, and repair order.
- [Before a change](../../../../docs/remediation/shared/before-a-change.md#write-a-design-for-a-large-change) — target-app `.zazzles/specs/` convention and private-store override.
- [Plan review units](../../../../docs/agent/planning-review-units.md#advisory-limits) — advisory PR size limits and splitting rules.
