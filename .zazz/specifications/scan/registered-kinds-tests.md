# Tests for the places a new analyzer must fill

**Status:** implemented 2026-12-15, in review. **Owner's request, 2026-12-15:** "add tests for the places no test covers today".

## Problem

A trial registration of an unfinished analyzer showed that no test fails when its finding type, text, advice, SARIF rule, saved-report
readers or documents are missing. Every one of these places has a default, so the mistake is silent: a report with the text of an
unknown operation, or a saved report that cannot be read.

## Behavior

Each test goes through the registered families (`analysispacks.Families()`), so a new kind is checked without a change to the test.

| Forgotten place | Test |
| --- | --- |
| Finding type, or its label and texts | `TestRegisteredKindsHaveTheirOwnFinding` (report) |
| Title, summary and protection text; advice; SARIF rule | the same test: the result must differ from that of an unknown kind |
| Scanner's reader of saved reports | `TestSavedReaderKnowsEveryRegisteredKind` (analysis) |
| Agent's reader: family and record shape | `TestReaderKnowsEveryRegisteredKind` (codescan), on a list that `TestRegisteredKindsFile` keeps equal to the families |
| Row on the coverage page | `TestCoveragePageNamesEveryFamily` (analysispacks) |

A family that only observes (`outbound`) needs no advice and no SARIF rule of its own.

## Errors found by the tests, fixed here

- The label of a weakness type in the HTML report counted a confirmed finding as "to review" for fifteen types, among them missing
  authorization, mass assignment, code injection and open redirect. Only nine older types were listed. Now every type counts it as a
  vulnerability. JSON, SARIF, the status of the finding itself and the totals of the report were right before and do not change.
- The label for prototype pollution was empty in the same place.

## Evidence

- Each test was seen to fail with its entry removed (ten removals in a build overlay), and for an added kind without any entry.
- `TestAnalyzerPillsPreserveFindingStatus` runs over every finding type. It failed for these types before the fix.

## Not covered

- **The rule for Protected in both readers.** A forgotten rule refuses the saved Protected status, so nothing is wrongly shown as safe.
  A test needs one saved protected record for each kind; the sample reports have one for 7 of 21.
- **The analysis guide.** Its text is checked by people.
- Published sample reports keep the old labels until they are made again.
