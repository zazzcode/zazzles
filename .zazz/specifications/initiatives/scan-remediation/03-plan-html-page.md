# Code Scan remediation 03 — Plan HTML page and scan CLI wiring

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 1 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** [Slice 01](01-plan-record-and-tiering.md), [Slice 02](02-work-record-and-cli.md)

[Capability](#capability) · [Design rules](#design-rules) · [Scope](#scope) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Render `remediation-plan.html` deterministically from `remediation-plan.json` + optional `remediation-work.json`,
matching the visual design of the Dependency Remediation Plan ([remediation-plan-page.md](../../../standards/remediation-plan-page.md))
and the approved mockups ([before work](mockups/tiered-plan-maple-shop.html),
[in progress](mockups/tiered-plan-maple-shop-in-progress.html)). Wire generation into `scan`, `scan export`, and
`remediate scan-plan render` / `update` so progress updates in place without creating a new plan.

## Design rules

### D-1 — Shared styling without regressing Audit
- Extract common base CSS primitives (palette, header/logo, `.cards`, `.path`, `.dot`, `.step`, `.request`, `.ask`
  amber decision blocks) into a shared asset used by both `internal/planpage/` and `internal/scanplanpage/`.
- Audit's existing `go test ./internal/planpage/...` (including approved-mockup byte/visual assertions) MUST continue
  passing unchanged.
- Code Scan status chips follow [interpreting-results.md](../../../../docs/scan/interpreting-results.md#status-colors):
  soft red (Vulnerable), soft magenta (Exposed), soft orange (Poor practice), soft blue (Review), soft green (Cleared /
  Verified). Every status is also written in words — color is never the sole indicator.

### D-2 — Page sections and live in-place updates
- Header: `Z Zazzles | Code Scan Remediation Plan`, repository name, baseline commit, scan run ID, plan ID, and (when
  work exists) latest update timestamp + latest targeted rescan ID/commit.
- Embedded JSON: single `<script type="application/json" id="remediation-work">` block at the top of `<head>`,
  holding the exact `remediation-work.json` document.
- Progress bar & summary cards:
  - Stage 1 (before work): Wave 1 (Tier 0/1) vs. Wave 2 (Tier 2 + Browser) vs. Phase 2, with open decision counts.
  - Stage 2 (with work): live progress bar (`merged`, `cleared by rescan`, `fix ready`, `spec PR`, `deferred`,
    `not started`) and action-oriented summary cards (*Completed & verified*, *Ready for your review*, *Remaining*).
- Path flowchart (4 recommended remediation phases, each ending with a **"Merge PRs & re-run Code Scan to update
  progress"** checkpoint):
  - **Phase 1 — Foundation:** Tier 0 Settings → Tier 1 Middleware & shared code/functions (showing registered-function
    untraced-reach badges and promoted shared-control candidates) → Phase 1 merge & rescan checkpoint.
  - **Phase 2 — High-Risk Ingress & Browser (Vulnerable / Exposed):** Tier 2 Server ingress (HTTP, GraphQL, gRPC) +
    separate **Client / Browser** block (with recommended sub-batches when large) → "You can stop here — merge & rescan"
    checkpoint.
  - **Phase 3 — Poor Practice Only** → Phase 3 merge & rescan checkpoint.
  - **Phase 4 — Review-Only Concerns ("Look closer")** table (selected to confirm or disprove Review findings by tracing
    code) → **Decisions log** (open + decided, with scope).
- Each unit box shows: checkbox (for unstarted units), unit number & name, `Independent` / `Stacked on Unit N`,
  finding/Review chips, file:line + strategy IDs, amber **Decision required** / **Decided** disclosures, inline
  **Finding & Review disposition** table once a spec exists, and both Spec PR and Fix PR links/states/tests.

### D-3 — Interactive selection & strict CSP
- One small self-contained inline `<script>` authorized by its exact `sha256` hash in the Content Security Policy
  (`default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'sha256-...'; base-uri 'none'; form-action 'none'`).
- Clicking unit checkboxes (and optional Look closer checkboxes) updates the sticky prompt bar
  (`Create specifications for units 1 and 2 of Code Scan plan <short-id>.`) with a Copy button.
- With JavaScript disabled, the full plan, all PR links, all decisions, and all rescan statuses remain 100% readable.
- Zero external network requests, fonts, CDNs, or remote assets.

### D-4 — CLI wiring & preserving live work
- `scan` and `scan export` write `remediation-plan.json` and `remediation-plan.html` beside `findings.json` and
  `report.html`.
- If `remediation-work.json` already exists in the output directory for the **same** `plan_id`/`plan_sha256`,
  `scan export` preserves it and renders Stage 2 in place; if it belongs to another plan, `scan export` refuses to
  overwrite and exits 3 with a clear error.
- `remediate scan-plan update` and `rescan-apply` accept `--html <remediation-plan.html>` (defaulting to the sibling
  HTML beside `--plan`) and re-render `remediation-plan.html` automatically after each atomic update.

## Scope

- **In:** `internal/scanplanpage/`, shared CSS extraction with `internal/planpage/`, `scan/cli/` wiring,
  `remediate scan-plan render` + `--html` auto-refresh on `update`/`rescan-apply`.
- **Out:** Remediation Framework skill prompt changes (Slices 04–06).

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | Rendering from `remediation-plan.json` + `remediation-work.json` alone is deterministic (byte-identical on repeat runs) | `TestScanPlanPageDeterministic` |
| 2 | Embedded `#remediation-work` JSON inside `remediation-plan.html` parses back into an identical `scanplan.Work` record | `TestEmbeddedWorkRoundTrip` |
| 3 | CSP header contains exact `sha256` hash of the inline script and allows zero external origins (`default-src 'none'`) | `TestCSPAndNoExternalResources` |
| 4 | Hostile/XSS text in route names, file paths, notes, decision answers, or URLs is strictly HTML-escaped or refused | `TestScanPlanPageHostileText` |
| 5 | All 11 published samples render valid HTML with zero errors and exact unit counts matching `remediation-plan.json` | `TestRenderAllPublishedSamples` |
| 6 | Re-running `scan export` preserves existing `remediation-work.json` for the same plan and refuses a mismatched plan | `TestScanExportPreservesWork` |
| 7 | `remediate scan-plan update` + `rescan-apply` redraw `remediation-plan.html` in place showing **Cleared by rescan**, synced spec decisions, and disposition rows | `TestLiveProgressHTMLUpdatesInPlace` |
| 8 | Existing Dependency Audit plan-page tests remain 100% green | `go test ./internal/planpage/...` |

## Incremental tests

- `go test ./internal/planpage/... ./internal/scanplan/... ./internal/scanplanpage/...`
- `go test ./scan/cli -run TestExportPlan` and `go test ./agent/cli -run TestScanPlanRender`
- Manual visual spot-check of rendered `nodejs-goof` and `juice-shop` HTML pages in a local browser (with scripts both
  enabled and disabled) against the [mockups](mockups/README.md).
