# Code Scan result outcomes

Start here after [step 05](../../report-shared-code-middleware/05-agent-packet.md). This is the implementation
plan for carrying [the result standard](../../../standards/scan-design.md#one-outcome-for-each-claim)
from existing evidence through reports to installed remediation guidance. The
[shared contract](../../report-shared-code-middleware/350-result-columns.md) owns the vocabulary, schema,
slice order and acceptance criteria for [issue 350](https://github.com/zazzcode/zazzles/issues/350).
The [Agent plan](../../agent/result-outcomes/README.md) owns the consumer checks and subsequent skill work.

## Starting point

The reviewed specification branch `report-columns-spec` sits above `report-packet`
([PR 361](https://github.com/zazzcode/zazzles/pull/361)). Check both PRs and their merge bases before
branching. Use the reviewed specification tip for A while open, or `stage` containing both changes after
integration. Preserve the parent history and its five-outcome baseline. The specification PR ships no
runtime changes. Complete its review before starting implementation.

Open the [Juice Shop report mockup](../../report-shared-code-middleware/mockups/juice-shop-report.html)
locally. Use its [filter walkthrough](../../report-shared-code-middleware/350-repair-impact.md#middleware-filter-walkthrough)
when implementing B and P and checking step 07. Example associations are illustrative.
Use the [report styling standard](../../../standards/html-reports.md) and
[four-section comparison](../../report-shared-code-middleware/mockups/section-layouts.html) for all
[12 combinations](../../report-shared-code-middleware/350-repair-impact.md#compare-all-four-sections).
Transfer all four HTML files and the separate [saved findings report](../../../../docs/samples/juice-shop/findings.html)
in their checkout-relative locations. Test one server and one browser original-entry link. Open the [single-route comparison](../../report-shared-code-middleware/mockups/route-layouts.html) locally.
The comparison starts with Report cards. In all layouts, check the operation at line 25, expand
to lines 22–28, then collapse it. Include the [view selector](../../report-detail-views.md#switching-views)
in generated reports. Leave fixture navigation and comparison captions in the mockups.

## Implementation plan

| Boundary | What the implementer must prove | Contract |
| --- | --- | --- |
| Detection evidence | Existing family guides establish the claim. Preserve evidence, gaps and raw judgments. Explicitly distinguish a rule-proven emission from an unresolved hint. | [Classification](../../report-shared-code-middleware/350-result-columns.md#what-earns-exposed) |
| Saved data and readers | A adds the final status. A2 adds rule 3 and six counts. Both readers, manifest, Agent projections, review log and schema mirrors accept the same records. | [A](../../report-shared-code-middleware/350-result-columns.md#pr-a--the-eighth-status-and-the-sixth-outcome), [A2](../../report-shared-code-middleware/350-result-columns.md#pr-a2--one-count-becomes-three) |
| Reports and CI | B updates the page, text, console, SARIF and CI documentation. Check labels, visibility, ordering and the two error outcomes. | [B](../../report-shared-code-middleware/350-result-columns.md#pr-b--the-words) |
| Final classification | E changes only existing records that meet the claim contract. Ship the minimum installed repair routing with the first emission. | [E](../../report-shared-code-middleware/350-result-columns.md#pr-e--classify-established-exposure) and [Agent boundaries](../../agent/result-outcomes/README.md#delivery-boundaries) |
| Impact order | P counts each problem at one home and sequences every repair by distinct impact. Discover every local repair via the paged index. Keep registration-only connections separate. HTML, text, index, packet and installed guidance agree. | [P](../../report-shared-code-middleware/350-repair-impact.md#sequence-repairs-by-impact) |
| Check answers | C writes the normalized check answer and removes duplicate mappings. Preserve the source of the decision and the specific finding type. | [C](../../report-shared-code-middleware/350-result-columns.md#pr-c--one-owner-of-each-meaning) |
| Documentation and samples | D1 aligns analysis, coverage and reporting guides. D2 refreshes views only. Every displayed total must match its saved source. | [Comparison](../../report-shared-code-middleware/350-result-columns.md#comparison-with-the-parent) |
| Remediation | After the checkpoint, verify the workflow, all affected cards, installed copies, review history and proof of repair. | [Agent contract](../../agent/result-outcomes/01-installed-workflow.md) |
| Project HTML preference | After the checkpoint and documentation, verify `reports.default_view` and offline switching in live and saved HTML. Default to Report cards. Upgrade settings readers before installer seeding. | [V1–V5](../../report-detail-views.md#acceptance) |

## Review and transfer

Use the [numbered checks](../../report-shared-code-middleware/350-result-columns.md#6-acceptance-criteria)
and the [Agent acceptance tests](../../agent/result-outcomes/01-installed-workflow.md#6-acceptance-criteria).
Give the next owner a pinned build, redacted status transition ledger, representative mixed card, matching
Agent index and packet, an unjudged rule-proven example, an unresolved example and the verification results.
Include [the project view plan](../../report-detail-views.md#delivery-and-scope) in the transfer.
The separate configuration work follows the checkpoint and D1/D2. Audit takes V6 later.
Keep actual run paths and records local. Do not include secret values or private application details.

Stop at the checkpoint on C with D1 and D2 accounted for. Request owner direction on the single paid
refresh and middleware order. Keep the later Agent workflow work separately reviewable. The full change
is complete only when the shipped tools and installed skill agree on the same input.
