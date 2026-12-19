# Dependency Audit reporting handoff

Start a separate Audit implementation session after the [Code Scan session](../../scan/result-outcomes/HANDOFF.md)
delivers V1–V5. Use the assigned Audit worktree and base `audit-report-views` on updated `stage`.
Verify the shared reader, installer and components are available. Use the
[HTML standard](../../../standards/html-reports.md), [view contract](../../report-detail-views.md)
and [Audit 20](README.md) as the implementation contract. Keep the full checkout so the
[Juice Shop mockup](juice-shop-audit.html) can reach its saved evidence.

## Scope and order

1. Write [A20.1–A20.10](README.md#6-implementation-and-verification) first. Implement V6 in
   the Audit CLI and report renderer with the shared components. Reuse the target's
   `reports.default_view`. Default to `cards`. Use the [shared selector](../../report-detail-views.md#switching-views)
   across all five lists in fresh and saved reports. Keep the preview query in the mockup only.
2. Use saved evidence for the proposed plan, decisions, findings and runtime checks.
   Audit presents recorded facts. The remediation agent chooses replacements, writes
   refactor specs and verifies test coverage before changing application code.
3. Preserve machine outputs and offline evidence. Keep the comparison script-free.
   Preserve the existing size, escaping and evidence integrity checks. Defer the
   [F1–F4 freshness change](README.md#default-package-freshness) to `audit-freshness-default`.

## Acceptance and transfer

- Follow the [fixture walkthrough](README.md#5-fixture-and-owner-walkthrough). Phase 0 shows
  **Support ending** for the declared minimum and **Verification required** for deployment.
  Open both project prerequisites. Verify three numbered phases with 21, 7 and 22 instances
  and an independent decision panel. Reconcile 11 changes, 50 projected clears, 7 decisions,
  57 instances and 55 saved rows. Eight proposed changes are flagged **Refactor likely**.
- Follow each grouped change to its filtered records. Root step 2 covers 18 instances across
  17 package records. Check the four package links yield 17, 15, 3 and 4 records respectively.
  In the split detail check the four severity counts for Root step 2 (2, 13, 3, 0) and
  Frontend step 2 (1, 0, 2, 0), in Critical to Low order.
  Confirm cross-project installations are identifiable. Print only the matching changes once.
- Inspect [crypto-js in split view](juice-shop-audit.html?view=split#instance-c-4715cbcb8f).
  Both advisories start open as a group. Verify individual severity, title and ID, navigation,
  manual collapse, filtering to one or zero results and keyboard return on narrow screens.
- Compare [hbs under Needs a decision](juice-shop-audit.html?view=split#l-c0dbea43d0) with
  its affected instance and package. Keep the split list free of severity badges. Verify one
  badge in the detail header and one per advisory. Check the two Critical and one Moderate
  advisories for handlebars 4.7.9 on screen and in print with one and multiple results.
  Verify the same per-advisory labels with scripts disabled.
- Run the [switching checks](../../report-detail-views.md#switching-checks). Retain the active
  index, phase, filters, selected record and return path. Check reload restores the embedded
  default. Record output sizes and verify the existing first-screen and file budgets.
- Verify **Coverage & limitations** and **Run settings** against Scan. Supply generated examples
  of all three layouts, a static comparison, test results, documentation and any remaining gaps.
  The mockup cannot establish production parity.
