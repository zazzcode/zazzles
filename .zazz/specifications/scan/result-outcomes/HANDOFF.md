# Code Scan reporting handoff

Run this session in the assigned Scan worktree. Start with the [Scan plan](README.md),
[issue 350 contract](../../report-shared-code-middleware/350-result-columns.md) and
[repair impact rules](../../report-shared-code-middleware/350-repair-impact.md). Verify
the branch and parent commits for [#361](https://github.com/zazzcode/zazzles/pull/361)
and [#362](https://github.com/zazzcode/zazzles/pull/362) before choosing the base.
The design PR contains documentation and mockups. Production work follows the plan's slices.

## Scope and order

1. Carry the six outcomes through existing evidence, saved records, both readers, reports
   and installed guidance in the [prescribed order](README.md#implementation-plan).
   Keep Sensitive Data Exposure as a category and Exposed as its confirmed outcome.
   Count a shared finding once. Show its reach and repair order in both human and Agent output.
2. Follow the checkpoint and D1/D2 instructions before the layout work. Transfer the
   [Agent verification work](../../agent/result-outcomes/README.md) separately.
3. Follow [V1–V5](../../report-detail-views.md#acceptance) for the project reader, shared
   components, Scan renderer, saved export and installer. Follow the [HTML standard](../../../standards/html-reports.md).
   Read `reports.default_view` from the target. Use `cards` when absent. Seed the default
   with the proposed `--report-default-view` installer option. Provide one [view selector](../../report-detail-views.md#switching-views)
   across all four sections, including saved exports. Reuse the same evidence in every layout.
4. Leave Audit rendering and package freshness to the [Dependency Audit session](../../audit/20-html-report/HANDOFF.md).
   Share the settings contract, component interfaces, tested revision and any unresolved gaps.

## Acceptance and transfer

Use a full checkout. Preserve the relative paths of all four HTML references in the
[Scan walkthrough](README.md#starting-point) and the separate
[saved findings report](../../../../docs/samples/juice-shop/findings.html). Test an original
entry link from Server / API and Browser, then check the distinct Previous report link.

Run the [switching checks](../../report-detail-views.md#switching-checks) in all four sections.
Verify that switching preserves filter scope, selected result and surrounding code. Reload to
restore the project default. Compare HTML sizes on identical fixtures. Check the ten-route filter, count ownership,
repair order, source location and surrounding code, keyboard access, narrow screens, single and
zero results, print scope and script-free links. Match **Coverage & limitations** near the
summary and **Run settings** under Evidence in every layout. Record commands, fixture revisions,
screenshots and open questions with the [handoff evidence](README.md#review-and-transfer).
