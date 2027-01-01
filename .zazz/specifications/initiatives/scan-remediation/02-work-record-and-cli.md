# Code Scan remediation 02 — Work record, update CLI and rescan reconciliation

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 1 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** [Slice 01](01-plan-record-and-tiering.md)

[Capability](#capability) · [Contracts](#contracts) · [Scope](#scope) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Provide the mutable work record (`remediation-work.json`, schema `zazzles.codescan.remediation-work/v1`) and typed
`remediate scan-plan` CLI subcommands so agents and humans read plan state, record every workflow transition atomically,
and reconcile targeted rescans **in place** without ever modifying `remediation-plan.json` or hand-editing HTML/JSON.

## Contracts

### D-1 — `remediation-work.json` schema (`zazzles.codescan.remediation-work/v1`)
Lives in `internal/scanplan/work.go` (mirroring Audit's [04b work file](../audit-remediation-planner/04b-plan-and-work-files.md)):
- Top-level fields: `schema_version`, `plan_id`, `plan_sha256`, `revision` (monotonic int for optimistic locking),
  `updated_at`, `rescans[]`, and `units[]` (one entry per unit ID in the plan, plus optional `look_closer[]`).
- Each unit entry tracks:
  - `selected` (bool)
  - `spec`: `{path, pr_number, pr_url, state}` — valid states: `planned`, `draft`, `awaiting_approval`, `approved`,
    `merged`, `closed`, `skipped_cleared`
  - `fix`: `{pr_number, pr_url, state, tests}` — valid states: `planned`, `waiting_on_spec`, `open`, `ready`, `merged`,
    `closed`, `not_made`, `cleared_by_rescan`; `tests`: `not_run`, `passed`, `failed`
  - `decisions[]`: `{id, source ("plan"|"spec"), state ("open"|"decided"), question, answer, scope ("unit"|"project-preferences.md"), decided_at}`
  - `dispositions[]`: `{finding_id, kind, disposition ("repair"|"no_change"|"defer"), note}`
  - `rescan`: `{id, status ("none"|"verified_cleared"|"cleared_by_rescan"|"narrowed"|"still_open"|"regression"), cleared_by_pr, remaining_finding_ids[], regression_finding_ids[], note}`
  - `promotion_choice` (only on `tier-1-promoted` units): `pending` | `promoted` | `declined`

### D-2 — Strict validation (`Work.Fits`)
- Must match `plan_id` and `plan_sha256`; unknown unit IDs or duplicate unit IDs are refused.
- State invariants enforced in Go (and shared with the HTML page script in Slice 03):
  - `fix.state == "ready"` requires `fix.tests == "passed"` and `rescan.status != "regression"`.
  - `fix.state` cannot enter `open`/`ready` while `spec.state` is still `planned`/`draft`/`awaiting_approval` (enforces
    the spec approval gate).
  - URLs must be plain `https://` ASCII URLs with no userinfo/query/fragment, or the literal `"not created yet"`.
  - `not_made` requires a non-empty `note` explaining why.
  - Declining a `tier-1-promoted` unit (`promotion_choice = "declined"`) unlocks its `replaces_unit_ids` Tier 2 units.

### D-3 — Typed CLI subcommands (`agent/cli/`)
All under `remediate scan-plan`:
- `remediate scan-plan show --plan <plan.json> [--work <work.json>] [--unit <id>] [--json]` — returns typed plan + live
  work state (never parses HTML).
- `remediate scan-plan validate --plan <plan.json> [--work <work.json>] [--target <repo>] [--unit <id>]` — verifies
  schema, `Work.Fits`, and checks `source_files_sha256` against `<repo>` so stale plans on modified files are refused
  with exit code 3 and a clear message naming the changed files.
- `remediate scan-plan update --plan <plan.json> --work <work.json> --unit <id> [flags]` — atomically acquires a
  lockfile beside `<work.json>`, validates the transition with `Work.Fits`, increments `revision`, writes via temp-file
  rename, and optionally triggers HTML refresh (wired in Slice 03). Supports setting selection, spec PR metadata/state,
  decisions (add/answer), dispositions (`repair`/`no_change`/`defer`), promotion choice, and fix PR metadata/state/tests.
- `remediate scan-plan rescan-apply --plan <plan.json> --work <work.json> --rescan <findings.json> --commit <sha> [--triggered-by <unit-ids>]` —
  compares targeted rescan findings against the immutable baseline plan:
  - Appends a record to `rescans[]`.
  - Marks repaired units `verified_cleared` when all non-deferred findings are gone.
  - Marks stacked Tier 2 units whose baseline findings all vanished as `fix.state = "cleared_by_rescan"`,
    `spec.state = "skipped_cleared"`, linking `cleared_by_pr`.
  - Marks partially cleared units `narrowed` with updated `remaining_finding_ids`.
  - If a rescan introduces a new actionable finding on a repaired unit's files/entry, sets `rescan.status = "regression"`
    and holds `fix.state = "open"` (refusing `ready`).

## Scope

- **In:** `internal/scanplan` work types, validation, atomic store, rescan reconciler; `agent/cli/` `scan-plan`
  subcommands and tests.
- **Out:** HTML rendering (Slice 03), skill prompt changes (Slices 04–05).

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | `Work.Fits` accepts valid work records and refuses mismatched `plan_sha256`, invalid state transitions (e.g., fix `open` before spec `approved`/`merged`, fix `ready` without `tests=passed`), hostile URLs, and missing `not_made` notes | `TestWorkFitsValidation` |
| 2 | `remediate scan-plan update` leaves `remediation-plan.json` untouched (byte-identical SHA-256) across a full unit lifecycle | `TestPlanImmutabilityAcrossLifecycle` |
| 3 | Concurrent `remediate scan-plan update` calls on two distinct units preserve both updates with zero lost writes | `TestConcurrentAtomicUpdates` |
| 4 | `remediate scan-plan validate --target <repo>` refuses work on a unit whose source file changed since baseline scan, naming the file | `TestStalenessGuard` |
| 5 | `remediate scan-plan rescan-apply` marks a stacked Tier 2 unit `cleared_by_rescan` when Wave 1 clears its findings, and marks partially cleared units `narrowed` | `TestRescanClearsAndNarrows` |
| 6 | `remediate scan-plan rescan-apply` sets `regression` and prevents `fix.state=ready` when a new finding appears on the rescanned entry | `TestRescanRegressionHold` |
| 7 | Setting `promotion_choice=declined` on a `tier-1-promoted` unit keeps `remediation-plan.json` immutable and makes its underlying Tier 2 units selectable | `TestPromotionDeclineFallback` |

## Incremental tests

- Unit tests: `go test ./internal/scanplan/...` (offline, < 3s).
- CLI tests: `go test ./agent/cli -run TestScanPlan` covering full select → spec → decide → defer → fix → rescan-apply
  round-trip on temp copies of `docs/samples/nodejs-goof/findings.json` and `docs/samples/juice-shop/findings.json`.
