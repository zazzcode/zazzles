# Code Scan remediation 01 — Plan record and tiering

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 1 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** None

[Capability](#capability) · [Data model and tiering rules](#data-model-and-tiering-rules) · [Scope](#scope) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Deterministically build an immutable `remediation-plan.json` (`zazzles.codescan.remediation-plan/v1`) from a saved Code
Scan run (`findings.json` + optional run manifest) with zero model calls and zero network access. Every actionable
finding (`confirmed_vulnerability`, `confirmed_data_exposure`, `poor_practice`) maps to exactly one home unit, ordered
by blast radius (**Tier 0 Settings → Tier 1 Middleware & shared code/functions → Tier 2 Ingress + Browser**), with
associated Review items attached to their owning unit and Review-only entries listed separately under `look_closer`.

## Data model and tiering rules

### D-1 — Plan identity and immutability
- Package: `internal/scanplan/` (mirroring `internal/remediationplan/`).
- Schema: `zazzles.codescan.remediation-plan/v1` with `algorithm` version counter (bumped whenever identical saved
  evidence produces different output bytes).
- Identity fields: `plan_id` (UUIDv7), `plan_sha256` (SHA-256 of canonical plan body excluding volatile timestamps),
  `scan_run_id`, `target_commit`, `source_files_sha256` (fingerprints of files referenced by units for staleness checks),
  and `built_by`.

### D-2 — Tier classification (evaluated in strict order)
1. **Tier 0 — `tier-0-settings`:** Findings whose `setting_scope` applies beyond a single entry (app-wide, prefix,
   directory, or `scope_not_recorded`), grouped by scope and config file.
2. **Tier 1 — `tier-1-middleware` / `tier-1-shared`:**
   - Every `shared_code.cards` row with ≥1 actionable finding (traced shared middleware or helper reached by ≥2 entries).
   - Every `function` entry with ≥1 actionable finding that is referenced by `registrations` (registered middleware,
     filter, hook, or base controller whose route reach was not established). Automatically attaches a plan-time
     `Decision required` noting *"reach not established — trace mounted routes in spec"*.
   - Standalone `function` entries **not** present in `registrations` are NOT promoted to Tier 1; they stay in
     `tier-2-function`.
3. **Tier 1 — `tier-1-promoted` (candidate shared-control promotion):**
   - Deterministic rule: when ≥3 distinct Tier 2 ingress entries under the same path prefix or router share the **same**
     actionable repair strategy of a cross-cutting control family (`limit-records-to-the-caller`,
     `enforce-the-field-policy`, `secure-the-setting`) with no intervening guard, emit a candidate `tier-1-promoted` unit
     listing `replaces_unit_ids` and a plan-time `Decision required` (*"Promote N repeated findings into one Tier 1
     shared-control unit?"*).
   - Both the candidate Tier 1 unit and the underlying Tier 2 unit metadata are preserved in the plan so declining
     promotion falls back cleanly to the individual Tier 2 units without mutating `remediation-plan.json`.
4. **Tier 2 — `tier-2-ingress` and `tier-2-browser`:**
   - Remaining server entries (`http`, `graphql`, `grpc`) with ≥1 actionable finding become one unit per entry,
     carrying all of that entry's actionable findings and Review items.
   - `browser` entries with ≥1 actionable finding go into `tier-2-browser` (grouped by page/component, separate from
     server ingress).
5. **Recommended remediation phases (each ending with a merge + Code Scan re-run checkpoint):**
   - **Phase 1 — Foundation (Settings, Middleware & Shared Code/Functions):** All Tier 0 (`tier-0-settings`) and Tier 1
     (`tier-1-middleware`, `tier-1-shared`, `tier-1-promoted`) units with ≥1 actionable finding, carrying their Poor
     practice and Review concerns.
   - **Phase 2 — High-Risk Ingress & Browser (Vulnerable / Exposed):** Tier 2 (`tier-2-ingress`, `tier-2-browser`,
     `tier-2-function`) units containing ≥1 `confirmed_vulnerability` or `confirmed_data_exposure` (carrying their own
     `poor_practice` and `Review` concerns). When Phase 2 exceeds a configurable batch threshold (e.g., >15 units),
     the planner groups recommended sub-batches by blast radius / path prefix so work merges and rescans incrementally.
   - **Phase 3 — Poor Practice Only:** Tier 2 units containing **only** `poor_practice` (and any co-located `Review`
     concerns), with no Vulnerable or Exposed findings.
   - **Phase 4 — Review-Only Concerns ("Look closer"):** Entries containing **only** `Review` findings (assigned
     `R1..Rn`, no planned PR until selected to confirm or disprove by tracing code).

### D-3 — Independent vs. stacked links & plan-time decisions
- A Tier 2 server unit whose entry reaches a planned Tier 0/1 unit is marked `stacked` on that Tier 0/1 unit ID;
  otherwise `independent`. Two Tier 2 units modifying the same enclosing function are marked `stacked`.
- **Client / Browser units (`tier-2-browser`)** are marked `independent` of server units by default so browser and
  server remediation can proceed in parallel — except when a server unit changes the browser–server API contract (e.g.,
  CORS/cookie policy, request schema, or response fields), in which case the spec flags the coordination dependency.
- Plan-time decisions are emitted deterministically for: Tier 0 settings, untraced registered `function` middleware,
  `tier-1-promoted` candidates, and units whose primary strategy requires policy input (`limit-records-to-the-caller`,
  `restrict-destination`, `enforce-the-field-policy`, `secure-the-setting`).

## Scope

- **In:** `internal/scanplan` types, deterministic builder, JSON schema draft, golden corpus measurement across all 11
  published scans in `docs/samples/*/findings.json`.
- **Out:** `remediation-work.json`, `remediate` CLI commands (Slice 02), HTML rendering and `scan` CLI wiring (Slice 03).

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | Building a plan twice from the same `findings.json` produces byte-identical canonical output (`plan_sha256` equal) | `TestPlanDeterminism` |
| 2 | Every actionable finding (`confirmed_vulnerability`, `confirmed_data_exposure`, `poor_practice`) across all 11 published samples appears in **exactly one** unit (no drops, no double counts) | `TestCorpusAccountingAllSamples` |
| 3 | App-wide and scoped settings land in Tier 0; `shared_code.cards` and registered `function` entries land in Tier 1; uncalled non-registered `function` entries stay out of Tier 1; `browser` entries land in `tier-2-browser` | `TestTierClassification` |
| 4 | A registered `function` entry with unestablished reach automatically carries a plan-time `Decision required` | `TestRegisteredMiddlewareDecision` |
| 5 | ≥3 routes sharing an identical cross-cutting missing control produce a `tier-1-promoted` candidate that preserves `replaces_unit_ids` for clean decline fallback | `TestSharedControlPromotionCandidate` |
| 6 | A Tier 2 route calling a Tier 1 shared-code unit is marked `stacked` on that Tier 1 unit; disjoint routes in the same file stay `independent` | `TestStackingRules` |
| 7 | Entries with only Review items are excluded from planned units and listed under `look_closer` | `TestLookCloserSeparation` |
| 8 | Zero language-specific conditionals exist in `internal/scanplan` (operates purely on typed Code Scan records) | Code review + `TestLanguageAgnostic` |

## Incremental tests

- Run `go test ./internal/scanplan/...` (offline, < 3s).
- Record measured Tier 0 / Tier 1 (shared + registered + promoted) / Tier 2 / Phase 2 / Look closer counts across all
  11 `docs/samples/*/findings.json` in `.zazz/evaluation/` as the Phase 1.1 baseline.
