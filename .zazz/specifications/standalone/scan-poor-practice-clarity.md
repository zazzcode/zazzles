# Poor practice in Code Scan HTML

[Specifications](../index.md#december-2026) · [Project](../../project/implementation-plan.md) · 2026-12-31

[Intent](#intent) · [Presentation](#presentation) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Change log](#change-log)

## Intent

A shared operation in a saved HTML report has one Poor practice
function entry and one route in Review. Its heading says it affects
two entries. The category reads like a verdict. A reader cannot tell
whether the scan established a vulnerability or found a weak practice.

Michael asked for a concise verdict, as much detail as the records
support and access to the rest on demand. Michael owns this standalone
Code Scan presentation change on `scan-report-poor-practice-clarity`
from `stage` at `e32476ee1`. No issue or milestone. It is independent of
Declared Facts. Follow [orientation](../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../standards/design-principles.md),
[Scan guidance](../../../scan/AGENTS.md),
[HTML reports](../../standards/html-reports.md),
[one outcome](../../standards/scan-design.md#one-outcome-for-each-claim),
[saved results](../../architecture/saved-results.md)
and [status meanings](../../architecture/decisions.md#the-statuses).

## Presentation

Use the [existing home and result](../../architecture/saved-results.md)
for each record. At a shared problem led by Poor practice, label the
check, say a vulnerability is unconfirmed and show the existing
entries by outcome with their links. A route under Review is still
unresolved. A single entry can belong to both groups. Keep that
explanation and any separate information about how many callers reach
the line. Avoid another total that counts an unresolved entry as affected.

Explain the weakness in a short sentence. For a query built as text
with a recorded input restriction and inconclusive protection, explain
what remains uncertain. Use the recorded fields, never a guess based on
a title, code excerpt, route name or a fragment of generated prose.
A missing assessment and an inconclusive one mean different things.
Where records disagree, keep only what they share. Keep the full saved
explanation and repair available in native disclosures. A reader can
still follow the records, evidence and distinct outcomes offline.

Apply the same distinction in entry and settings detail. Keep other
outcomes intact. No new verdict, safety claim, implied runtime test,
new analysis, change to counts, rank, filters, links, saved data, CLI
text, SARIF, routing, policy or standards. The only changes to expected
output are the 15 HTML digests Michael authorized for this PR.

## Checks

1. Render a synthetic shared operation from a function and a route.
   `TestPracticeCard` checks the visible distinction, links and
   separate entry counts. Cover overlapping entries, a shared
   confirmed result and a second claim in `TestPracticeReach`. Verify
   each visible heading and follow each named link to its own record.
   A confirmed caller must keep its verdict when the next reason
   explains a Poor practice result. Check the assessment and
   repair remain reachable. Keep `TestHomeRebuiltRecords`,
   `TestHomeGroupLines` and `TestHomeTotalsAddUpPage`.
2. `TestPracticeExplanation` and `TestPracticeDetails` check entry,
   shared and setting details. Include a query with both recorded
   facts, a different kind of poor practice, mixed records, never
   assessed, failed, protected, and a completed but inconclusive
   assessment. Preserve escaped values and do not imply a conclusion
   about other records. Confirm repeated rendering is stable and
   the supplied report does not change.
3. Run the report tests including `TestHTMLPinsOnlyBundledSortingScript`
   and `TestHTMLSixColumns`, the affected race checks and full
   [offline checks](../../../docs/contributing.md#verification).
   Include build, pure Go Audit build, formatting, vet, docs,
   selection, both size checks, the HTML comparisons and hosted CI.
   Compare the complete pages in `TestOperationFunctionParity` and
   `TestRegistrationsOutputsUnchanged`. Preserve pages with no Poor
   practice. Check that only the PHP operation and the 14 saved pages
   [listed in the review outcome](https://github.com/zazzcode/zazzles/pull/1056#issuecomment-8262873619)
   have new HTML digests. Preserve all 17 other pages, all non-HTML
   fields, inputs and test selection. Inspect a rendered
   example for readable narrow and zoomed text, keyboard operation,
   print, offline and script-free reading. Keep the chosen disclosure state in print. Preserve
   the existing six outcomes and export boundaries.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modify | List this change |
| `.zazz/specifications/standalone/scan-poor-practice-clarity.md` | Add | Define the report change |
| `docs/scan/interpreting-results.md` | Modify | Explain how to read the two outcomes |
| `scan/internal/report/homes_cards.go` | Modify | Label the check and keep reach separate |
| `scan/internal/report/practice.go` | Add | Read the facts shared by the displayed records |
| `scan/internal/report/report.html` | Modify | Present the short explanation and full details |
| `scan/internal/report/practice_test.go` | Add | Check rendered results and retained evidence |
| `scan/cli/testdata/operation-function/parity-php.json` | Modify | Update one PHP HTML digest |
| `scan/cli/testdata/registrations/parity/outputs.json` | Modify | Update 14 saved HTML digests |

## Delivery

Seven counted files and two fixtures. Standard review of the evidence used for each
sentence, labels, saved data, mixed groups and offline presentation.
Revert together. Stop and ask Michael before changing any status or
scope. Resolve failed checks and repeat them.

## Change log

- 2026-12-31 · Michael accepted the shorter wording after reviewing a
  shared NoSQL operation. Keep the finding, the unresolved route and
  the details distinct.
- 2026-12-31 · [First review](https://github.com/zazzcode/zazzles/pull/1056#issuecomment-8262733534)
  identified a mixed result that needs a scoped explanation and
  missing checks on the visible heading and caller destinations.
  Keep general pages byte-identical. Fifteen pinned HTML results
  contain Poor practice and required a separate owner decision.
- 2026-12-31 · [Michael authorized the 15 HTML digests for #1056 only](https://github.com/zazzcode/zazzles/pull/1056#issuecomment-8266571053).
  Check them against the report header merged in #1052. Keep the
  expectations in a dedicated commit and repeat the independent review.
