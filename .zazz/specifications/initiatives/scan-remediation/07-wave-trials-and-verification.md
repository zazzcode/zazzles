# Code Scan remediation 07 — Iterative phased trials and verification

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 3 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** [Slices 01–06](implementation-plan.md#the-slices)

[Capability](#capability) · [Staged trial plan](#staged-trial-plan) · [Measurements](#measurements-and-tuning) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Validate the complete Code Scan remediation loop end to end — **Plan → Select → Spec PR (`.zazzles/specs/`) → Owner
approval → Stacked Fix PR → Merge → Re-run Code Scan → In-place `remediation-plan.html` progress update → Next phase**
— across progressively richer applications before declaring the workflow production-ready.

## Staged trial plan

Each stage runs on an isolated scratch copy (never mutating the sample repo's published baseline) and gates the next
stage so defects are caught cheaply:

| Stage | Target | What it proves | Exit gate |
|---|---|---|---|
| **A** | `nodejs-goof` (small HTTP app) | Single-unit spec gate on `POST /login` (NoSQLi + open redirect + sensitive log + Review item): Review tracing (`confirmed` vs. `disproved` + pinning test), deferring 1 item in spec review, uniform 2 stacked PRs, in-place `remediation-plan.html` status updates at every transition, and post-merge Code Scan re-run marking the unit `verified_cleared` | Baseline `remediation-plan.json` unchanged; deferred item absent from Fix PR; rescan clears all repaired items with 0 regressions |
| **B** | `juice-shop` (shared code + registered middleware + browser entries) | **Phase 1 → merge & rescan → Phase 2** loop: repair a Tier 1 shared helper or registered middleware first, re-run Code Scan, verify `rescan-apply` updates `remediation-plan.html` in place (`cleared_by_rescan` / `narrowed` on dependent Phase 2 routes), and verify Browser entries group cleanly apart from server routes | Dependent Phase 2 counts drop automatically on the same HTML page; registered middleware spec includes full Caller & reach inventory |
| **C** | `vuln-nextjs` (60+ units, repeated missing controls) | Large-plan ergonomics: interactive selection prompt, recommended Phase 2 batching, **promoted Tier 1 shared-control** decision (verify both `promoted` and `declined` fallback paths), and Phase 4 ("Look closer") Review-only confirmation/disproval | Declining promotion unlocks underlying routes without editing `remediation-plan.json`; approving promotion clears grouped routes on rescan |
| **D** | ≥1 real-world application | Non-synthetic findings-per-route density, real Review confirmation/disproval rate, standing decision reuse via `project-preferences.md`, and real-world 2-PR ergonomics | Recorded trial report in `.zazz/evaluation/` with concrete tuning recommendations |

## Measurements and tuning

Every trial records:
1. **Plan accuracy:** Tier 0 / Tier 1 (shared, registered, promoted) / Phase 2 / Phase 3 / Phase 4 counts and any
   misclassified middleware or settings.
2. **Review triage outcomes:** Count of Review items `confirmed` (repaired), `disproved` (pinning test), and
   `needs_owner`.
3. **Rescan delta accuracy:** Findings cleared automatically by Phase 1 rescans, false-positive regressions (target: 0),
   and confirmation that `remediation-plan.json` remained immutable throughout.
4. **2-PR ergonomics:** Number of spec iterations needed and whether mechanical zero-decision single-route fixes caused
   noticeable review friction (data-driven input on whether to add a future `Direct fix` fast-track).

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | Stages A, B, and C complete with zero manual edits to `remediation-work.json` or `remediation-plan.html` (all updates performed by agent skills via `remediate scan-plan`) | Trial run logs + git diff audit |
| 2 | Baseline `remediation-plan.json` SHA-256 is unchanged from start to finish in every trial while `remediation-plan.html` reflects live PR states, decisions, dispositions, and rescan progress | Recorded SHA-256 + archived Stage 2 HTML snapshots |
| 3 | At least one stacked Phase 2 route is verified as `cleared_by_rescan` in Stage B after Phase 1 merges and Code Scan re-runs | Stage B rescan report & HTML snapshot |
| 4 | Both `confirmed` (repaired) and `disproved` (`no_change` + pinning test) Review outcomes are demonstrated and verified | Stage A & Stage C test diffs + work records |
| 5 | Stage D real-application trial report is written to `.zazz/evaluation/` with measured metrics and follow-up tuning decisions | Evaluation report reviewed by owner |

## Incremental tests

- Run Stage A first; fix any skill, CLI, or HTML defect before starting Stage B.
- Repeat the same fix-and-verify gate between Stages B → C → D so each stage locks in regression tests in
  `internal/scanplan/`, `internal/scanplanpage/`, and `agent/cli/`.
