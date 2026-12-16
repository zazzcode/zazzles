# Tests for the places a new analyzer must fill

**Status:** implemented 2026-12-15, merged ([PR #243](https://github.com/zazzcode/zazzles/pull/243)). **Owner's request, 2026-12-15:** "add tests for the places no test covers today".

## Problem

A trial registration of an unfinished analyzer showed that no test fails when its finding type, text, advice, SARIF rule, saved-report
readers or documents are missing. Every one of these places has a default, so the mistake is silent: a report with the text of an
unknown operation or of another weakness, or a saved report that is refused when such a record is linked to another claim.

## Behavior

Each test goes through the registered families (`analysispacks.Families()`), so a new kind fails until every place
is filled, also the expectation in the tests themselves.

| Forgotten place | Test |
| --- | --- |
| Finding type, or its label and texts | `TestRegisteredKindsHaveTheirOwnFinding` (report) |
| Title, summary and protection text; advice; SARIF rule | the same test. The result must differ from that of an unknown kind. Finding type, advice and rule must also differ from those of every other kind |
| Scanner's reader of saved reports: the fact object and the claim of a kind | `TestSavedReaderKnowsEveryRegisteredKind` (analysis) |
| Agent's reader: family, fact object and claim | `TestReaderKnowsEveryRegisteredKind` (codescan) |
| Row on the coverage page | `TestCoveragePageNamesEveryFamily` (analysispacks) |

Both reader tests use one list, `registered-kinds.json`. `TestRegisteredKindsFile` keeps it equal to the families. The fact object and
the claim of a kind are written by hand there, as the expectation.

A family that only observes (`outbound`) needs no advice and no SARIF rule of its own.

## Errors found by the tests, fixed here

- The label of a weakness type in the HTML report counted a confirmed finding as "to review" for fifteen types, among them missing
  authorization, mass assignment, code injection and open redirect. Only nine older types were listed. Now every type counts it as a
  vulnerability. JSON, SARIF, the status of the finding itself and the totals of the report were right before and do not change.
- The label for prototype pollution was empty in the same place.

## Evidence

- Each test was seen to fail with its entry removed (in a build overlay), and for an added kind without any entry. The wrong mappings that
  the first review tried (another kind's type, advice, rule, facts or claim, a removed coverage row) fail as well.
- `TestAnalyzerPillsPreserveFindingStatus` runs over every finding type except input validation, whose label follows its own assessment. It failed for these types before the fix.

## Not covered

- **The rule for Protected in both readers.** A forgotten rule refuses the saved Protected status, so nothing is wrongly shown as safe.
  A test needs one saved protected record for each kind; the sample reports have one for 8 of 21.
- **The claim that a producer writes.** The list is compared with the readers, not with the language packages. A new producer that
  spells its claim differently is not noticed here. Review 2 compared all 22 kinds by hand; they agree.
- **The title of another kind.** Titles are compared with those of an unknown kind only.
- **The analysis guide.** Its text is checked by people.
- Published sample reports keep the old labels until they are made again.
