# Code Scan remediation 05 — Phased rescan loop and decision persistence

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 2 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** [Slice 04](04-spec-gate-workflow-and-skills.md)

[Capability](#capability) · [Workflow contracts](#workflow-contracts) · [Scope](#scope) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Define and install the end-to-end **phased remediation and rescan workflow** in the Remediation Framework (superseding
the unbuilt parts of [02 — The loop](../../agent/source-remediation-workflow/02-the-loop.md)). Because an application's
findings are not all repaired at once, the workflow executes by recommended phase (**Phase 1 Settings, Middleware &
Shared Code → Phase 2 Vulnerable/Exposed Ingress & Browser → Phase 3 Poor Practice Only → Phase 4 Review-Only
Confirmation/Disproval**), merges PRs at each phase boundary, re-runs Code Scan, updates the existing
`remediation-plan.html` progress in place, and persists reusable owner decisions in `project-preferences.md`.

## Workflow contracts

### D-1 — Phased execution and post-phase Code Scan re-run
- Each phase ends with an explicit **Phase Checkpoint**:
  1. Owner reviews and merges the phase's Spec PRs and Fix PRs.
  2. Code Scan is re-run (targeted rescan of affected entries during a phase, or full/phase rescan on the merged
     integration commit after the phase's PRs land).
  3. The Agent runs `remediate scan-plan rescan-apply` to update `remediation-work.json` and redraw the existing
     `remediation-plan.html` in place — **never generating a separate disconnected plan** during an active remediation
     cycle.
- **Phase 1 → Phase 2 gate for stacked routes:** Tier 2 server routes stacked on a Phase 1 Settings/Middleware/Shared-Code
  unit MUST wait until Phase 1 merges and Code Scan re-runs, so cleared routes automatically transition to
  `cleared_by_rescan` and narrowed routes draft specs against the real repaired middleware. Independent Phase 2 routes
  and **Client / Browser units** can run in parallel with server work as long as no server fix alters the API contract
  between browser and server (CORS/cookies, request validation, or response shape); any API-impacting change is flagged
  in the server spec's behavior-changes section.
- **Large-phase batching:** When Phase 2 has many routes (e.g., 50+ in `vuln-nextjs`), the planner recommends bounded
  batches (by blast radius / prefix / strategy) so the owner can merge and re-run Code Scan after each batch.

### D-2 — Confirming or disproving Review findings
- Every Review finding inside a selected unit (Phases 1–3) and every selected Review-only unit (Phase 4) MUST end with
  an explicit outcome in both the target-app spec and `remediation-work.json`:
  - **`confirmed` → `repair`:** code tracing proved a real weakness; repaired with a failing test first.
  - **`disproved` → `no_change`:** code tracing proved an effective control or non-applicability; documented with line
    citations and a pinning test (plus negative control where required by `02-the-loop.md §8`).
  - **`needs_owner`:** only a human policy answer can settle it; surfaced in **Decisions needed** and synced to the
    plan page's amber **Decision required** badge.

### D-3 — Promoted Tier 1 shared-control handling
- When the owner selects a `tier-1-promoted` candidate unit:
  - **Approved (`promotion_choice=promoted`):** Agent writes one shared-control spec (covering all `replaces_unit_ids`
    callers), implements the shared middleware/helper, merges, re-runs Code Scan, and lets `rescan-apply` mark all
    cleared Phase 2 routes `cleared_by_rescan`.
  - **Declined (`promotion_choice=declined`):** Agent records the decline via `remediate scan-plan update`; the
    underlying Phase 2 routes unlock for individual selection without changing `remediation-plan.json`.

### D-4 — Standing decision defaults (`project-preferences.md`)
- Aligns with [owner-decisions.md](../../agent/owner-decisions.md#the-order-of-the-three-ways-d-2):
  - When an owner answers a policy decision that applies repository-wide (e.g., allowed CORS origins, validation
    library, `403` vs `404` convention, redirect allowlist policy), the Agent offers to record it under
    `.zazzles/standards/project-preferences.md`.
  - Later unit specs cite the standing preference instead of re-asking the owner, while still recording the applied
    decision in `remediation-work.json`.

## Scope

- **In:** `agent/assets/remediate/references/workflow.md` *(installed loop)*, updates to
  `agent/assets/remediate/references/shared-code.md`, `agent/assets/remediate/references/project-settings.md`,
  `agent/assets/remediate/references/review-log.md`, and `agent/install/` tests.
- **Out:** Individual strategy cards and target coding standards (Slice 06), live app trials (Slice 07).

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | Installed `workflow.md` specifies the 4 recommended remediation phases with merge + Code Scan re-run + in-place progress update checkpoints after every phase | `TestInstalledPhasedWorkflowRules` |
| 2 | Installed workflow enforces waiting for Phase 1 merge + rescan before drafting specs for stacked Phase 2 routes, while allowing independent Phase 2 routes | `TestInstalledPhasedWorkflowRules` |
| 3 | Review findings require an explicit `confirmed` (repair), `disproved` (no_change + pinning test), or `needs_owner` outcome in both spec and `remediation-work.json` | `TestReviewOutcomeContract` |
| 4 | Simulated Phase 1 merge → `remediate scan-plan rescan-apply` → Phase 2 workflow marks stacked cleared routes `cleared_by_rescan` and keeps baseline `remediation-plan.json` unchanged | `TestPhasedRescanEndToEndCLI` |
| 5 | Promoted Tier 1 approve and decline flows both validate cleanly through `remediate scan-plan update` and render accurately in `remediation-plan.html` | `TestPromotedControlWorkflow` |
| 6 | Standing project decisions recorded in `.zazzles/standards/project-preferences.md` are referenced cleanly in subsequent specs without breaking existing preference validation | `TestStandingDecisionPreferenceRoundTrip` |

## Incremental tests

- `go test ./agent/install/... ./agent/cli -run 'TestPhased|TestPromoted|TestStanding|TestInstalled'`
- `go run ./tools/mdlint -all agent/assets`
