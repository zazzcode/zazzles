# Code Scan remediation · Implementation plan

[Initiative](index.md) · 2026-12-31 · Code Scan and the Remediation Framework · Status: Ready for slice review.
**Source proposal:** [How should the owner choose which Code Scan findings are repaired?](../../../proposals/code-scan-remediation-plan.md)
**Mockups:** [Before work](mockups/tiered-plan-maple-shop.html) · [In progress after Wave 1 rescan](mockups/tiered-plan-maple-shop-in-progress.html)

[Why](#why-we-need-this) · [Decided](#what-is-decided) · [Codebase map](#codebase-map) · [Slices](#the-slices) ·
[State lifecycle](#live-plan-state-and-rescan-lifecycle) · [Testing strategy](#incremental-testing-strategy) ·
[Checkpoints](#checkpoints) · [Open decisions](#open-decisions-to-confirm)

## Why we need this

Code Scan produces `findings.json`, `shared_code.cards`, `registrations`, `setting_scope`, and an
[order of repair](../../../../docs/scan/interpreting-results.md#the-order-of-repair), but no owner-facing remediation
plan, no selective unit approval, no tracked policy decisions, and no connected spec-gated repair and rescan loop.

This plan builds the complete loop in **seven reviewable slices across three phases**:

1. **Phase 1 (Slices 01–03):** Immutable plan record, live work record & atomic update CLI, and the HTML plan page
   updated in place.
2. **Phase 2 (Slices 04–06):** Remediation Framework skills, wave/rescan workflow, decision sync, strategy cards, and
   target-app standards.
3. **Phase 3 (Slice 07):** Staged end-to-end trials on published samples and a real application.

## What is decided

All architectural decisions come from the [proposal](../../../proposals/code-scan-remediation-plan.md#owner-decision)
(owner, 2026-12-31). A slice specification that contradicts a row MUST stop and ask.

| # | Decision |
|---:|---|
| D1 | **Prioritized tiers & full unit mission:** **Tier 0 Settings → Tier 1 Middleware & shared code/functions** (`shared_code.cards` + registered `function` entries from `registrations`) **→ Tier 2 Ingress** (HTTP route, GraphQL resolver, gRPC method), with Client / Browser entries grouped separately. Within each unit, repair all Vulnerable, Exposed, and Poor practice findings **and confirm or disprove every Review concern** by tracing code (`confirmed` → repair, `disproved` → `no_change` + pinning test, or `needs_owner`). |
| D2 | **Promotable shared controls:** Repeated identical missing controls across multiple routes can be surfaced as a **Decision required** candidate Tier 1 shared-control unit; declining keeps the underlying Tier 2 routes selectable individually. |
| D3 | **One immutable plan, live in-place progress:** `remediation-plan.json` never changes after scan generation. Rescans do **not** create a new plan; they update `remediation-work.json` (and the embedded JSON inside `remediation-plan.html`) so cleared and narrowed units update in place. |
| D4 | **Recommended remediation phases with merge & rescan checkpoints:** Because everything is not repaired at once, the plan breaks work into four recommended phases — **Phase 1: Foundation (Tier 0 Settings + Tier 1 Middleware & Shared Code)** → **Phase 2: Vulnerable/Exposed Ingress & Browser** (in recommended batches when large) → **Phase 3: Poor Practice Only** → **Phase 4: Review-Only Concerns ("Look closer")**. After each phase, PRs merge and Code Scan re-runs to update progress on the existing HTML page in place. Stacked Phase 2 server routes wait for Phase 1's merge + rescan; independent Phase 2 routes and **Client / Browser units** can run in parallel with server work unless a server fix impacts the API contract between them. |
| D5 | **Uniform 2 stacked PRs in v1:** Every selected unit opens a 1-page Spec PR first, waits for owner approval, then opens the stacked Fix PR. Keep `Decisions needed: None` explicit so a future mechanical fast-track is trivial if trials show friction. |
| D6 | **Target-app spec layout & home:** Directly in the target app's `.zazzles/specs/` indexed in `.zazzles/specs/specs-index.md` (no nested subfolder), as point-in-time records (honoring the private-store override). Required sections: **Decisions needed from owner**, **Scope & callers** (caller/reach inventory for Tier 1), **Finding & Review disposition** (`Repair` / `No change` / `Defer`), and repairs/behavior/tests. |
| D7 | **Tracked decisions:** Plan-time and spec-time decisions render with Audit's amber **Decision required** / **Decided** disclosures, summary counts, combined Decisions log, and optional standing defaults in `.zazzles/standards/project-preferences.md`. |
| D8 | **Agent-maintained live status:** Installed skills and workflow MUST invoke the typed CLI at every lifecycle transition (selected, spec PR opened/updated/approved, decisions answered, fix PR opened/tested/ready/merged, targeted rescan completed) so `remediation-work.json` and `remediation-plan.html` stay current automatically. |

## Codebase map

Every new component follows existing repository boundaries and reuses shared primitives where they exist:

| Area | Path | Role |
|---|---|---|
| Plan & work data model | `internal/scanplan/` *(new, mirrors `internal/remediationplan/`)* | Deterministic tiering planner, `remediation-plan.json` (`zazzles.codescan.remediation-plan/v1`), `remediation-work.json` (`zazzles.codescan.remediation-work/v1`), strict `Work.Fits` validation, atomic locked updates, targeted-rescan reconciliation |
| Shared plan page styles | `internal/planpage/` *(existing)* | Shared CSS variables, header/logo, cards, flowchart `.path`, amber `.ask` disclosures (extracted/reused without breaking Audit's approved pages) |
| Code Scan plan HTML | `internal/scanplanpage/` *(new)* | Renders `remediation-plan.html` from immutable plan + live work JSON, embedded `#remediation-work` script block, interactive selection prompt bar, disposition tables, and Decisions log |
| Code Scan CLI | `scan/cli/` *(existing)* | Writes `remediation-plan.json` and `remediation-plan.html` beside `findings.json` / `report.html` on `scan` and `scan export`; never overwrites an existing valid `remediation-work.json` |
| Remediation CLI | `agent/cli/` + `agent/internal/codescan/` *(existing)* | Adds `remediate scan-plan show`, `validate`, `update`, `rescan-apply`, and `render` so agents read/update plan state atomically and never parse HTML |
| Installed skills & guides | `agent/assets/remediate/`, `agent/assets/zazzles-spec-builder/`, `agent/install/` *(existing)* | Spec-gate workflow, target-app `.zazzles/specs/` template, wave/rescan loop (superseding unbuilt parts of [02 — The loop](../../agent/source-remediation-workflow/02-the-loop.md)), mandatory plan-status update steps, strategy card updates, and installer tests |

## The slices

Each slice is scoped for one independent review pass ([PR slices](../../../standards/pr-slices.md)) and leaves `stage`
working and testable on its own.

| Slice | Phase | Specification | Delivers | Prerequisites | Key proof |
|---:|---:|---|---|---|---|
| **01** | 1 | [01 — Plan record and tiering](01-plan-record-and-tiering.md) | `internal/scanplan` planner, `remediation-plan.json` schema v1, Tier 0/1/2 + registered `function` entries + promotable shared-control candidates + plan-time decisions; measured counts across all 11 samples | None | Deterministic byte-equal replay across all 11 `docs/samples/*/findings.json` |
| **02** | 1 | [02 — Work record, update CLI and rescan reconciliation](02-work-record-and-cli.md) | `remediation-work.json` schema v1, `Work.Fits`, atomic locked `remediate scan-plan` subcommands (`show`, `validate`, `update`, `rescan-apply`), regression hold, staleness check | Slice 01 | Unit + concurrent-update tests + CLI integration on sample bundles |
| **03** | 1 | [03 — Plan HTML page and scan CLI wiring](03-plan-html-page.md) | `internal/scanplanpage` renderer (Stage 1 + Stage 2 in place), shared CSS with `internal/planpage`, embedded `#remediation-work` JSON, selection checkboxes + prompt bar, `scan` / `scan export` / `remediate scan-plan render` wiring | Slices 01, 02 | Offline HTML parity, CSP/XSS hostile-text tests, visual review vs. mockups |
| **04** | 2 | [04 — Spec-gate workflow, target specs and skill updates](04-spec-gate-workflow-and-skills.md) | Installed `remediate` + `zazzles-spec-builder` updates: 1-page specs in `.zazzles/specs/` + `specs-index.md`, `Decisions needed` + Disposition table, uniform 2 stacked PRs, private-store override, mandatory `remediate scan-plan update` at every transition | Slices 02, 03 | `agent/install/` lifecycle & content tests + dry-run fixture trace |
| **05** | 2 | [05 — Wave rescan loop and decision persistence](05-wave-rescan-and-decisions.md) | Wave 1 → targeted rescan → `rescan-apply` → in-place HTML update → Wave 2 stacked workflow; promoted Tier 1 approve/decline handling; standing defaults in `project-preferences.md` | Slice 04 | Simulated Wave 1 → rescan → Wave 2 integration test + `agent/install/` tests |
| **06** | 2 | [06 — Strategy cards and target standards](06-strategy-cards-and-standards.md) | Strategy card and `.zazzles/standards/` updates for bundled ingress fixes (validation + injection + logging), Review-item code tracing + pinning tests, and new Tier 1 shared-control creation | Slice 04 | Card corpus & installer consistency tests |
| **07** | 3 | [07 — Iterative wave trials and verification](07-wave-trials-and-verification.md) | Staged end-to-end runs on `nodejs-goof`, `juice-shop`, `vuln-nextjs`, and ≥1 real application; measure real route density, rescan delta accuracy, and 2-PR friction | Slices 01–06 | Recorded trial evidence + rescan parity report |

## Live plan state and rescan lifecycle

Every state change flows through one typed path so `remediation-plan.json` stays immutable while `remediation-plan.html`
reflects live progress:

```text
scan (baseline)
  ├─► remediation-plan.json   (immutable baseline: plan_id, plan_sha256, tiers, units, plan-time decisions)
  └─► remediation-plan.html   (Stage 1 view + initial embedded #remediation-work JSON)

Agent workflow transitions (each calls `remediate scan-plan update` / `rescan-apply` → redraws HTML in place):
  1. Owner selects units           → unit.selected = true
  2. Spec PR opened                → spec.{path, pr_number, pr_url, state="awaiting_approval"},
                                     spec-time decisions synced, dispositions populated
  3. Owner reviews / approves spec → decisions updated (unit or project-preferences.md),
                                     dispositions updated (e.g. F-02="defer"), spec.state="approved"|"merged"
  4. Fix PR opened & tested        → fix.{pr_number, pr_url, state="open"|"ready", tests="passed"|"failed"}
  5. Targeted rescan runs          → rescans[] appended, unit.rescan updated,
                                     cleared stacked Tier 2 units → fix.state="cleared_by_rescan"
                                     (if new regression → fix.state stays "open", rescan.status="regression")
```

## Incremental testing strategy

Testing progresses in **four gates** so every slice is verified immediately without waiting for paid model calls or
full agent runs:

### Gate 1 — Fast deterministic Go unit & corpus tests (every PR, < 5s, offline)
- **Synthetic unit tests** covering every edge case: Tier 0 settings with app-wide/prefix/unknown scopes; Tier 1
  `shared_code.cards` vs. registered `function` entries vs. uncalled standalone functions; shared-control promotion
  threshold and decline fallback; stacking on shared code vs. same-function conflict vs. independent handlers in one
  file; Review-only "Look closer" filtering.
- **11-sample corpus replay (`docs/samples/*/findings.json`):** verify deterministic byte-identical
  `remediation-plan.json` across repeated runs, zero panics, zero dropped actionable findings (every Vulnerable,
  Exposed, and Poor practice record maps to exactly one home unit), and stable ordering.
- **Work-file & hostile-input tests:** `Work.Fits` validation parity between Go and embedded JSON, invalid state
  transitions refused (e.g., `ready` with `tests != passed`), XSS/hostile-text escaping in unit titles/notes/URLs,
  atomic concurrent updates (two goroutines updating distinct units without data loss).

### Gate 2 — Offline CLI & HTML rendering round-trip tests (Slices 02–03)
- Run `scan export` → `remediate scan-plan validate` → `update` (select → spec PR → decision answered → disposition
  deferred → fix PR ready) → `rescan-apply` (using a fixture rescan JSON where Unit 6's findings vanish) → `render`.
- Assert:
  1. Baseline `remediation-plan.json` SHA-256 is **unchanged** end to end.
  2. Embedded `<script type="application/json" id="remediation-work">` in `remediation-plan.html` round-trips cleanly
     into `remediation-work.json`.
  3. Re-running `scan export` preserves existing `remediation-work.json` progress for the same plan ID and refuses a
     mismatched plan ID.
  4. HTML renders complete plan and live states with JavaScript disabled, and checkbox prompt generation works offline
     with zero network requests.

### Gate 3 — Installer & skill contract tests (Slices 04–06)
- Extend `agent/install/` tests to verify fresh install and refresh install the updated `remediate` skill,
  `zazzles-spec-builder` template, strategy cards, and `.zazzles/specs/` + `specs-index.md` guidance.
- Assert every mandatory rule is present in installed assets (uniform 2-PR spec gate, `remediate scan-plan update` at
  each transition, Wave 1 → targeted rescan → Wave 2 order, private-store override, no force-push).
- Verify Audit's existing `internal/planpage` approved-mockup tests remain green (`go test ./internal/planpage/...`) so
  shared styling changes never regress Dependency Audit.

### Gate 4 — Staged live agent trials (Slice 07, incremental scope)
1. **Stage A (`nodejs-goof`, small HTTP app):** Pick 1 route (`POST /login`), verify spec PR in `.zazzles/specs/`,
   defer 1 finding in spec review, verify Fix PR excludes the deferred item and `remediation-plan.html` reflects every
   state change.
2. **Stage B (`juice-shop`, shared code + registered middleware):** Run Wave 1 on a shared helper / registered function
   → run targeted rescan → verify `remediation-plan.html` marks dependent Wave 2 findings cleared/narrowed in place.
3. **Stage C (`vuln-nextjs`, large plan):** Verify promoted Tier 1 shared-control decision (both approve and decline
   paths) and interactive selection on a 60+ unit plan.
4. **Stage D (Real application):** Run one full Wave 1 → rescan → Wave 2 cycle on a non-synthetic codebase to measure
   findings-per-route density, rescan delta accuracy, and 2-PR ergonomics.

## Checkpoints

| # | After slice | Usable capability on `stage` | Verification gate |
|---:|---|---|---|
| 1 | **01** | Deterministic `remediation-plan.json` for every Code Scan run + measured tiered counts on all 11 samples | Gate 1 corpus & unit tests |
| 2 | **02–03** | Full `remediation-plan.html` (Stage 1 + Stage 2 in place) + `remediate scan-plan` CLI + `scan` / `scan export` integration | Gate 1 + Gate 2 + Audit `planpage` regression tests |
| 3 | **04–06** | Installed Remediation Framework skills, wave/rescan loop, decision persistence, strategy cards, and target standards ready for target repos | Gate 3 installer & workflow integration tests |
| 4 | **07** | Proven end-to-end across 3 sample apps + 1 real app; documented trial metrics and tuning decisions | Gate 4 staged trials |

## Open decisions to confirm

Only two minor items from the [proposal](../../../proposals/code-scan-remediation-plan.md#owner-decision) remain open
to confirm (both have defaults reflected in the mockups and Slice 03):

1. **Selection handoff (#2):** Click checkboxes on `remediation-plan.html` and copy the generated one-line prompt to the
   Agent (typing unit numbers directly in chat works identically).
2. **Review-only entries (#5):** List entries with only Review items under **Look closer** so the owner can optionally
   select them for tracing (no fix PR opened if safe).
