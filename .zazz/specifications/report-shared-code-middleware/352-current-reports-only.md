# 352 · Readers accept this build's saved report only

Issue [352](https://github.com/zazzcode/zazzles/issues/352) · A (`scan/`) and C (`agent/internal/codescan`) · draft of
2026-12-18. The project owner is the deliverable owner. Draft pull requests in the Part B stack, on top of step 04
(`report-card-index`), human merge only. An Opus implementer builds each pull request; Fable reviews, one pass at a time.

This contract comes from the design check of 2026-12-18 (a local analysis file, not tracked). Section 13 is the change
log. PR 1a is built from `report-card-index` at `85763550`.

## 0. Capability

### Why we need this

Code Scan and the Agent's reader carry code for saved reports that no build writes any more: a decoder for schema 1 to 3,
a second way to build a page from an older file, lists of rule 1, digests of five path groups. Version 1.0.0 is not
released, so no user has such a report. The code costs review time and hides which checks a current report gets.

### What changes

Each reader accepts the report that its own build writes. Given another version it prints one message that names the
version it found and asks for a rescan, and it converts nothing. A fresh scan gives the same findings, requests and IDs
as before.

### Review model

Three pull requests now and one later, each a draft on its parent:

| PR | Branch | Parent | Content |
| --- | --- | --- | --- |
| 1a | `report-current-reader` | `report-card-index` | The scanner's reader: no decoder, one rescan message |
| 1b | `report-current-views` | 1a | HTML, text and SARIF of one kind of report; no occurrence queues; no rule 1 remains |
| 2 | `report-current-readers-pair` | 1b | Checks that both readers tighten together; the Agent's message for another rule; free fixtures regenerated |
| 3 | `report-current-fields` | after the 350 checkpoint and owner approval, before the paid sample run | Fields that every fresh scan writes become required; samples re-produced; archived runs removed |

This contract specifies 1a, 1b and 2 in full. Section 3 lists PR 3 so that nothing is forgotten; its acceptance rows are
written when the samples exist.

## 1. Required reading

[Saved records are contracts](../../standards/scan-design.md#saved-records-are-contracts) (the text of PR 337),
[saved results](../../architecture/saved-results.md#reading-a-saved-report),
[design 2.5](design.md#25-identity-validation-and-compatibility), step
[04](04-saved-cards-and-sarif.md#13-implementation-and-review-change-log) for `OtherRuleError`,
[project preferences](../../standards/project-preferences.md) and [testing evidence](../../standards/testing.md).
Check [the index](../../standards/index.yaml) against section 3 before editing.

## 2. Invariants

- A fresh scan is unchanged: the same `findings.json` bytes, Finding IDs, Use IDs, statuses, folds, `shared_code` and
  work IDs, and the same request bytes to the decision model.
- PR 1a and 1b change no non-test file under `scan/internal/judge`, `scan/internal/analysispacks`,
  `scan/internal/guidelines`, `scan/internal/parse` or `scan/internal/lang*`. PR 2 changes only comments in
  `scan/internal/judge`.
- Inside a report of this build an unknown word of an open saved string and an unknown key are kept and never rejected.
- Every query of `remediate scan-inspect` and `scan-packet` gives the same response on a report of this build
  ([issue 338](https://github.com/zazzcode/zazzles/issues/338)).
- `scan-run.json` gets no new key. No paid call. No conversion helper, in code or in a test.
- The published samples under `docs/samples/` are not edited before PR 3 and stay readable until then.

## 3. Scope

`A` is `scan/internal/analysis`, `R` is `scan/internal/report`, `C` is `agent/internal/codescan`.

### PR 1a · the scanner's reader

| Change | Files | What |
| --- | --- | --- |
| D | `A/json.go`, `A/json_test.go`, `A/report_compatibility_test.go` | The compatibility decoder and its tests |
| N | `A/other_version.go` | `OtherVersionError{Field, Found, Want}` and `CheckReportVersion(header)`; the one message |
| M | `A/saved_wire.go`, `A/saved.go`, `A/run.go`, `R/run.go` | `ReadSaved` has one path; the three own wordings use the message |
| M | `A/analysis.go`, `A/report_entries.go` | No `SourceSchemaVersion`; a duplicate use ID is always refused |
| M | `R/prepared.go`, `R/html.go` | Only the lines that read `SourceSchemaVersion`, so the build stays green |
| M | `scan/cli/export.go` | Version check and group validation for every report read (the rule check already runs in `ValidateSaved` at `85763550`) |
| M, tests | `A/command_report_history_test.go`, `A/component_compatibility_test.go`, `A/outbound_component_compatibility_test.go`, `A/xss_component_compatibility_test.go`, `A/saved_schema_test.go`, `A/saved_references_test.go`, `A/saved_corpus_test.go`, `scan/cli/{analysis,export,export_groups,html,main,review,shared_code}_test.go` | Older-schema rows removed or turned into rescan-message rows; the schema 4 rows stay |
| M, docs | `docs/scan/findings-schema.md`, `docs/scan/running-scans.md`, `docs/scan/interpreting-results.md`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `.zazz/architecture/saved-results.md`, `.zazz/architecture/README.md` | One version and the rescan message; no table of older versions; "Evidence wire versions and historical judgments" says only what a current report holds |

### PR 1b · the views

| Change | Files | What |
| --- | --- | --- |
| M | `R/prepared.go`, `R/html.go`, `R/report.html`, `R/sarif.go` | No regenerated mode, no `SourcePresentation`, no `scan.presentationMode`. `HTML` and `SARIF` prepare a report without presentation fresh, in place, and read any other as saved |
| M | `A/homes.go`, `R/review.go`, `A/setting_scope.go` | `joinFindings` joins by a map; no anchor suffix for a repeated finding ID; `PartitionSettings` without the duplicate case |
| M | `A/shared_code.go`, `A/shared_code_check.go`, `R/shared_code.go`, `R/html.go`, `R/report.html` | No `sharedCodeRuleOne`, no `OtherVersion` notice; comments name today's rule |
| M | `R/homes.go` | `legacySettingAnchor` renamed `settingAnchor`; same anchors |
| M, with proof only | `R/findings.go`, `R/html.go`, `A/limited_run.go` | The branches for `xss-use-v1`, `validation-use-v2`, the label of `observed_pattern`, and the limited-run notice without a limitation ([decision 5](#4-decisions)) |
| M, tests | `R/{review,model_answers,shared_code,entries,bundle,finding_types,html,log_findings,xss_client,xss_findings,advice_status}_test.go`, `scan/cli/limited_run_test.go`, `scan/internal/judge/{sql_baseline,validation}_test.go` | Tests of removed modes go; in-memory reports stop naming schema 1 or 3 |

### PR 2 · both readers together

| Change | Files | What |
| --- | --- | --- |
| M | `A/judgment_attempts.go`, `C/wire_judgment.go` | The digest of a record's path groups covers all groups; no five-group form |
| M | `A/judgment.go`, `C/coverage_policy.go`; comments in `A/analysis.go`, `scan/internal/judge/{followup,budget}.go` | A judged run records share 100; no share comparison and no reading of `follow_up_cap_reached` |
| M | `A/saved_wire.go`, `C/wire_native.go`, `C/wire_scan.go` | `source_schema_version` is another version; no special case for the four other legacy keys |
| M | `C/shared_code.go`, `C/card_index.go`, `C/wire_scan.go`, `C/packet_shared.go` | Another shared code rule, schema or presentation gets the message under `invalid_schema`; no inspection and no packet |
| D, fixtures | `scan/cli/testdata/shared-code-capture/{js,js-kind,js-route,next,php,py}/findings.json`, `hostile/findings.json.gz` | The seven rule 1 captures |
| M, fixtures | `scan/testdata/remediation/shared-helper/reference/{before,after}/*`, `SHA256SUMS`, `agent/cli/testdata/scan-inspect/*` | The reference pair as this build writes it, from `TestSharedHelperBundle`; the Agent goldens regenerated and reviewed |
| M, tests | `scan/cli/{shared_code,shared_helper}_test.go`, `R/shared_code_test.go`, `A/{shared_code,path_groups_reader}_test.go`, `C/{shared_code,card_index,path_groups_reader,inputs,comparison_coverage}_test.go`, `agent/cli/{scan_packet_shared,scan_card_corpus}_test.go` | Read rule 2 captures; "another rule" is a rule 2 capture with its version changed in memory |
| M, docs | `scan/testdata/remediation/shared-helper/README.md`, `docs/agent/code-scan-evidence.md`, `docs/scan/findings-schema.md` (share and path groups), `.zazz/architecture/saved-results.md` (the two readers) | |

### PR 3 · listed, specified later

`shared_code`, `functions`, `sensitive_fields`, [350’s](350-result-columns.md#4-decisions) `protection_answer` on every assessment, a `strategy` on every finding and a `setting_scope` on every setting become
required in both readers. The code that stood in for them goes: `HomesView`, `Homes.Functions` and its notices, the
project, deployment and mount readings of `SettingHomeOf` with `legacyMount` and `Recorded`, `sharedAbsentNote`, the nil
strategy. `applications` stays optional. The published samples are re-produced with one judged scan per application, and
`docs/samples/*/zazzles/` is removed. Set `presentation_version` to 8 before the single approved refresh. Include the resulting samples in this PR.

### Excluded

- Detection, tracing, questions, guidance, statuses, folds and strategies.
- `scan/internal/report/outbound_grouping.go`, `scan/internal/judge/policy.go`, `OriginChecked`, `legacyResolution` in
  `scan/internal/langphp`, and the method and path form of a check file: they serve fresh scans.
- The packet schema: `shared_code_recorded` stays.
- `--strings` and the root `cmd/scan`.
- Dependency Audit bundles, the installer, skills, strategies and prompts (the remediation-ingest session).
- Step 05 and the plan text of PR 337.

## 4. Decisions

1. **One message.** `OtherVersionError` reads "this report has `<field>` `<found>`; this build reads `<want>`: rescan the
   application with this build", the form of step 04's `OtherRuleError`. *Why:* a user needs one instruction, and one
   owner keeps both readers' texts equal.
2. **The message comes first.** The version is checked on the header before any other validation. *Why:* an older file
   would otherwise fail on a detail and hide the reason.
3. **In-memory helpers keep working.** `report.HTML` and `report.SARIF` decide by `PresentationVersion == 0`, never by
   `SchemaVersion`. *Why:* 41 test files of detection display call them with reports built in memory.
4. **Sample-reading tests are not moved.** They read the published samples until PR 3. *Why:* they test judged answers,
   which a free scan cannot produce, and a helper that upgrades a sample is a converter.
5. **A status or notice branch goes only with proof.** For `xss-use-v1`, `validation-use-v2`, `observed_pattern` and the
   limited-run notice, the change log records the search that shows no writer of this build. Without it the branch stays.
   *Why:* accuracy of a fresh scan must not depend on a guess.
6. **Unknown keys stay accepted.** Only `source_schema_version` is a version mark. *Why:* both readers ignore unknown
   keys today, and four special cases are four per-version branches.
7. **Rule 1 captures go in PR 2.** *Why:* tests of both readers read them, and the standard asks that both change
   together.

## 5. Agent implementation rules

- Pin the tip of `report-card-index` when branching and record it. Rebase is not used on a published branch; merge the
  updated parent.
- Remove a test only when it tests removed behaviour. A test that uses an older schema as a vehicle for a live check keeps
  its current-version case.
- No file gains a branch on a version. No "TODO remove later".
- Format only changed Go files. One commit per row of section 3 where practical.
- Agents started by the lead share this checkout, own disjoint files, carry their model in the description and are
  listed with their model in every report.

## 6. Acceptance criteria

| # | Criterion | Test |
| --- | --- | --- |
| 352.1 | `scan --export-html` and `--export-sarif` on a file with `schema_version` 1, 2, 3 or 5, with `presentation_version` 6 or none, or with `source_schema_version`, exit 1, write nothing to stdout, and write to stderr exactly `scan: ` and the message naming that field and value | `TestExportOtherVersion` (`scan/cli`), `TestSavedReportSchema` rows |
| 352.2 | `scan --validate-run` on a folder whose `findings.json` has another version gives the same message | `TestRunOtherVersion` (`scan/internal/report`) |
| 352.3 | `analysis.ReadSaved` returns an `*OtherVersionError` for each case of 352.1 and never a partly read report | `TestReadSavedOtherVersion` (`scan/internal/analysis`) |
| 352.4 | A report with two uses of one ID is refused by `ReadSaved` and by `ValidateUses` | `TestDuplicateUseRefused` |
| 352.5 | `git grep -n -E "SourceSchemaVersion\|source_schema_version\|convertLegacy\|legacyEntry\|PreparedRegenerated\|PrepareRegenerated\|presentationMode\|sharedCodeRuleOne" -- scan ':!*_test.go'` prints only the header check of `source_schema_version` | Run in the gate |
| 352.6 | For each of the 15 free applications, `findings.json` is byte-equal to the parent's; `scan-run.json`, HTML and SARIF are equal outside producer fields; text output is byte-equal | Free parity, section 7 |
| 352.7 | The request goldens and wire tests of `scan/internal/judge` pass without an edit, and `git diff --stat <parent>` lists no non-test file of the folders in section 2 for 1a and 1b | Gate |
| 352.8 | Every test that reads a published sample passes without an edit to the sample or to what the test asserts about it | `go test ./scan/... ./agent/...` |
| 352.9 | `report.HTML` and `report.SARIF` on a report built in memory give the page and log they gave before, apart from the removed "Regenerated presentation" line and `scan.presentationMode` | Existing display tests, unchanged in their assertions |
| 352.10 | PR 2: a manifest whose record digests only its first five of seven path groups is refused by both readers | `TestPathGroupLedgerAnyCount`, `TestJudgmentGroupsAnyCount` |
| 352.11 | PR 2: `remediate scan-inspect` and `scan-packet` on a report of rule 1 or rule 99, schema 3 or presentation 6 fail with code `invalid_schema` and the message, and write no inspection and no packet | `TestScanInspectOtherVersion`, `TestScanPacketOtherVersion` (`agent/cli`) |
| 352.12 | PR 2: the mutation corpus `shared-code-capture/rule2/cards/mutations.json` gives the same accept or refuse in both readers as before | `TestCardCorpusPinned`, `agent/cli` `TestCardCorpus…` unchanged |
| 352.13 | PR 2: the regenerated shared-helper pair is byte-equal to what `TestSharedHelperBundle` writes, with no field removed before the comparison; every existing Agent query test passes on it, with regenerated goldens reviewed in the PR | `TestSharedHelperBundle`, `go test ./agent/...` |
| 352.14 | The guides name one version and the rescan message, and no guide says that an older report is readable, converted or regenerated | `mdlint`, `docguard`, and `git grep -n -i -E "regenerated\|schema 1\|v1 or v2\|older reports stay" -- docs/scan .zazz/architecture/saved-results.md` prints nothing |

## 7. Test strategy

Tests first for 352.1 to 352.4 and 352.11: they fail on the parent because the parent converts or reads. Then remove.

Free parity (352.6), one scan at a time, never the sample `capital`, never a wrapper around `all-apps.sh`:

```sh
nice -n 10 python3 "$SCANS/bin/guard.py" -m 4 -t 60 \
  env -i HOME="$HOME" PATH="$PATH" "$SCANNER" --analyze --run-manifest \
  --repository-id "$APP" --output-dir "$OUT/$APP" "$SCANS/src/$APP"
```

`$SCANS` is the owner's scan folder, `$APP` each line of its `bin/apps.txt`, `$SCANNER` a binary built from the parent
tip and then from the candidate. Compare with `cmp` for `findings.json` and text, and with the producer fields removed for
the other three. Record the table of 15 rows in the PR.

Repository gates, each PR: `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `go test -race -count=1` on every
touched package, `gofmt -l` on changed files, `go test ./tools/mdlint ./tools/docguard` with their repository checks as
the [contributor guide](../../../docs/contributing.md) gives them, and
`go run ./tools/prsize -base <parent-tip> -head HEAD -body pr-body.md`.

## 8. Execution sequence

1. Pin the parent tip. Build it. Run the 15 free scans of the parent.
2. PR 1a: tests 352.1 to 352.4 red; add `OtherVersionError`; single path in `ReadSaved`; delete `json.go`; fix callers;
   tests; docs; gates; free parity; draft PR.
3. Review and fix. Then PR 1b the same way: views, queues, rule 1 remains, the proofs of decision 5.
4. Review and fix. Then PR 2: tests 352.10 and 352.11 red; the pairs; regenerate the shared-helper pair and the Agent
   goldens; delete the rule 1 captures; docs; gates; free parity.
5. Each PR gets its independent review findings and their resolution as PR comments before the next one starts.

## 9. Definition of done

All rows of section 6 for the PR pass and are recorded with command and result. The prsize line is in the PR body.
The change log of section 13 names each removed item by file. No item of section 3 is left with a note for later, except
PR 3, which this contract schedules.

## 10. Open questions

The owner settled the sample sequence. Build PR 3 with presentation 8 and all required fields first,
then refresh the samples once with that build after checkpoint approval. Preserve the six outcomes and
check-answer contract of [issue 350](350-result-columns.md#4-decisions).

## 11. Run log protocol

Keep the local log in `.zazz/ephemeral/report-shared-code-middleware/352/`: the pinned parent, each gate with its command
and result, the free parity table, and the proofs of decision 5.

## 12. Agent implementation prompt

Implement PR 1a of this contract in the assigned checkout on branch `report-current-reader` from the pinned tip of
`report-card-index`. Read section 1 first. Follow section 8. Do not touch the folders of section 2. Do not edit a
published sample. No paid call. Report the gates, the parity table, the prsize line, and an agent, role and model table.

## 13. Implementation and review change log

2026-12-18 · Design check (Fable) · Inventory of 27 items; split into 1a, 1b, 2 and 3 because the published samples lack
the fields that PR 3 makes required; in-memory `HTML` and `SARIF` keep working; status branches go only with proof.

2026-12-18 · Lead · Committed as the tracked contract on `report-current-reader`, pinned at `85763550` (step 04 after its
review loop). At that base `ValidateSaved` already gives `OtherRuleError` for `--validate-run`, `--export-html` and
`--export-sarif`; PR 1a adds the version check before it.

2026-12-18 · PR 1a (Opus implementer) · Removed, by file: `scan/internal/analysis/json.go` (whole file:
`AnalysisReport.UnmarshalJSON`, `reportWire`, `legacyEntry`, `legacyClientEntry`, `convertLegacyEntries`,
`legacyLocation`, `addLegacyEntry`, `normalizeUseRoles`); `json_test.go` (`TestGuidelineMetadataCompatibility`) and
`report_compatibility_test.go` (`TestReportSchemaCompatibility`, `TestLegacyEntryNamespacesRemainDistinct`);
`saved_wire.go`: the second path of `ReadSaved`, `savedHeader` with `Origin` and its "origin 1 or 2" rule (now
`ReportHeader` and `recordSavedMark`), and `source_schema_version` in the wire check's list of legacy keys (the header
check owns it; `practice`, `client_entries`, `route_id`, `client_id` stay until PR 2); `analysis.go`:
`SourceSchemaVersion`; `report_entries.go`: duplicate use IDs under an origin; `saved.go`, `run.go`, `report/run.go`: the
three own wordings ("remediation requires native schema 4 …", "findings require native schema 4 and presentation 7", the
version part of "artifact metadata is invalid"), now `OtherVersionError`; `report/prepared.go`, `report/html.go`: the
`SourceSchemaVersion` conjuncts only; `scan/cli/export.go`: the native condition on the group check. Added
`analysis/other_version.go` (`ReportHeader`, `OtherVersionError`, `CheckReportVersion`, `CheckSavedVersion` in
`saved_wire.go`); `checkedRunBytes` checks the findings version before any other check. Message, as decided: "this report
has `<field>` `<found>`; this build reads `<field>` `<want>`: rescan the application with this build"; an absent mark reads
"no `<field>`", and `source_schema_version` reads "reports without `source_schema_version`". A version mark that is not an
integer stays a malformed header, as before. Tests: `TestSavedAnalysisSchemaExports` moved into
`TestExportOtherVersion`; schema 1 to 3 rows removed from `TestCommandReportHistory`, `TestOutboundComponentHistory`,
`TestXSSComponentHistory`; `TestComponentReportCompatibility` rows now schema 4 holding earlier question versions (the
`validation-use-v2` display stays covered until PR 1b decides it). `.zazz/standards/scan-design.md` ("older reports keep
validating") is not edited here: PR 337 owns that paragraph (C8).

2026-12-18 · PR 1a review pass 1 (Fable, 0/0/5/4) fixed (Opus) · `DecodeRunFindings` no longer reads the header: the run path
reads it once, first, and `ValidateSaved` checks the decoded marks. `ReportHeader` marks are pointers, so a written 0 is not
an absent mark; `AnalysisReport.Header` gives the marks as the writer saves them. `TestExportHTMLFromSavedReport` exports a
free scan made in the test and keeps "Not assessed" on the record's row. The question-version tests are renamed
(`TestComponentsOfEarlierQuestionVersions`, `TestOutboundEarlierQuestionVersion`, `TestXSSEarlierQuestionVersion`,
`TestCommandFactsNotInvented`). Guides: the Agent guide no longer sends older formats to the export; the `--validate-run`
code table says the rescan message has no code and comes first; `saved-results.md` quotes the three forms of the message and
says `ReadSaved` runs steps 1 to 4. Sand 7 (manifest marks reported as "this report has") and 9 (a route inventory is told
to rescan) stay, as the review allows.

2026-12-18 · PR 1a review pass 2 (Fable, 0/1/0/1) fixed (Opus) · Rock: since the pass-1 fix the run path dropped header
errors that were not a version error, so a `source_schema_version` of null, a string or a float passed `--validate-run`
and the pair export. One rule, two parts: no header error is dropped (`checkedRunBytes` keeps its one header read and
returns any other header error as `invalid_schema` where the decode stood, codes and order as at `9c6ffb0b`), and
`source_schema_version` is a version mark by its presence, whatever its value (decision 6), with the value's JSON text in
the message. Sand: the guide says the findings version comes after the file checks and before every other coded check.

2026-12-18 · PR 1a review pass 3 (Fable, 0/0/1/0) fixed (Opus) · Pebble: the message printed the raw JSON text of a
`source_schema_version` value, so control and bidirectional characters of the file reached stderr. One rule: the message
names a mark's value only when it is an integer. `markValueText` and its cut are removed; `ReportHeader` holds the presence
of `source_schema_version` and its value when that is an integer; any other value reads "this report has
source_schema_version; this build reads reports without source_schema_version: rescan the application with this build".

2026-12-18 · PR 1b (Opus implementer) · Branch `report-current-views` from `report-current-reader` at `70adbf6b`. Removed, by
file: `report/prepared.go`: `PreparedRegenerated`, `PrepareRegenerated`, `Prepared.SourcePresentation`, `nativeSaved` and the
regenerating branch of `prepareInPlace`, which now decides by `PresentationVersion == 0` alone (fresh, in place; any other read
as saved); `report/html.go`: the schema branches of `HTML` (it calls `prepareInPlace`, as `SARIF` does), `HTMLStandaloneSaved`
(the export calls `HTMLSaved`; tests call `HTML`), `renderReviewHTML`'s mode, `htmlView.PresentationMode` and
`SourcePresentationVersion`, the `mode == "saved"` conjunct of `NotRecorded` (every remaining mode showed "saved"), and the
label of `observed_pattern`; `report/report.html`: the "Regenerated presentation" line (the page keeps
`data-review-presentation="saved"` and "Saved presentation v7", the text every fresh scan already had); `analysis/homes.go`:
the use-ID queues of `joinFindings` (a map); `report/review.go`: the `-2` anchor suffix for a repeated finding ID;
`analysis/setting_scope.go`: the duplicate case of `PartitionSettings`; `report/findings.go`: the `xss-use-v1` and
`validation-use-v2` conditions. Renamed: `legacySettingAnchor` → `settingAnchor` (same anchors). Comments reworded:
`OperationKey` and `Operation.PlaceID` name no rule 1; `Enrich`, `SARIF`, `LimitedRunNotice`, `limitedRunTitle` name today's
case. Already absent at the parent: `scan.presentationMode` (no key of that name in `scan/` at `70adbf6b`), `sharedCodeRuleOne`
and the `OtherVersion` notice (step 04). Tests: `TestReviewHistoricalPresentationMarked` removed;
`TestHTMLModelAnswersOlderReport` is `TestHTMLModelAnswersWithoutScores` on a schema 4 report (its live check stays);
`TestLimitedRunNoticeForOlderReport` is `TestLimitedRunNoticeWithoutLimitation`; `TestEntrySARIFLocations` and
`TestSettingsColumns` set `PresentationVersion` 0 when they change a prepared report, so it is prepared again as a report of
this run; `TestHomePartition` gives its two records at the shared operation their own IDs; the literals `SchemaVersion: 1` and
`= 3` became `analysis.ReportSchemaVersion`; `TestSQLDiscoveryBaseline` holds nine new digests, each the earlier one with
`"schema_version":4` in place of 3 (checked for all nine; no other byte differs). `judge/validation_test.go` ("old protocol")
and `judge/xss_components_test.go` ("old protocol replayed") stay unchanged: they test the judge's policy and replay of today,
which stay. The "legacy-orphan" row of `TestEntryReportStatusParity` stays: a record of an unknown entry is handled by
`collectOperations`, which 1b does not change.

Decision 5, the recorded searches (commands and output in the local run log `352/RUN-LOG-1b.md`):

- `xss-use-v1`, `validation-use-v2`: removed. `git grep -n -E "xss-use-v1|validation-use-v2|observed_pattern" 70adbf6b -- scan
  agent ':!*_test.go' ':!*/testdata/*'` finds them only in the two conditions of `report/findings.go`, the guideline text
  `guidelines/javascript.md:58` and its request projection `guidelines/families.go:195` (request text, not a saved value; C6
  keeps it). Every `Assessment.QuestionVersion` the judge writes is `protocolVersion(use)` (`judge/client.go:87`, `:574`,
  `trace.go:51`, `:101`, `:134`), which returns only the `analysispacks` and `judge` constants listed by `git grep -n -E
  "(Protocol|ProtocolV2|questionVersion|logQuestionVersion)[[:space:]]*=[[:space:]]*"`; none is either word, and no Go
  source builds a version from parts (`git grep -n -E 'use-v[0-9]|-v"[[:space:]]*\+'` finds only the lines above and the
  constant `candidate-use-v11`). `Enrich` runs only on a report of this run (`PrepareFresh` after a scan, `prepareInPlace` for
  a report without presentation); `ReadSaved` returns presentation 7 only, so no saved answer reaches it. An answer of such a
  version, built in memory, is kept unchanged and confirms nothing; the status then comes from the scanner's own rules (see
  review pass 1 below).
- `observed_pattern`: label removed. The same search finds it only in `displayLabel`; no writer sets it as a status, a path
  group status or an answer, and no published sample holds it.
- The limited-run notice without a limitation: **stays**, the proof fails. `judge/schedule.go:292` gives
  `JudgeRequestLimitReason` to a spending record without a result when the run has not yet passed the halting record in
  priority order, also in a run without `--judge-limit` (limit `math.MaxInt32`), and `scan/cli/analysis.go:110` adds the
  limitation only with `--judge-limit`. A stub scheduler run (3 groups of 2, no limit, request 1 malformed, request 2 HTTP 401)
  left one record "judge request limit reached" and no "Limited test run:" limitation. So the notice serves fresh scans; its
  comments and test now say so. That the scheduler names a halt as a request limit is a judge matter outside this PR (C6).

Free parity (352.6, 352.9) of `74ad3053` against `85763550`, 90 guarded runs, all exit 0: the 15 applications are equal in
every column (`findings.json` and text byte for byte; `scan-run.json`, HTML and SARIF outside producer fields; both exports,
the pair export and `--validate-run` of each parent `findings.json`). No output holds "Regenerated presentation" or
`presentationMode`.

2026-12-18 · PR 1b review pass 1 (Fable, 0/0/2/2) fixed (Opus) · Pebble 1: the guide, the two tests, this log and the PR body
said that an answer of a question version this build does not ask is "read as not judged". It is not: the answer is kept
unchanged and confirms nothing, and the record's status comes from the scanner's own rules (the `xss-use-v1` input is
`poor_practice` by the practice rule, the `validation-use-v2` input `needs_review`), while the label still says "Judged" and
the strategy still matches on the answer. The words now say what the code does; `TestXSSEarlierQuestionVersion` and
`TestComponentsOfEarlierQuestionVersions` assert those statuses. The reader, `describe` and the strategy are not changed here
(statuses are excluded from 352); one predicate for such an answer is issue
[356](https://github.com/zazzcode/zazzles/issues/356). Pebble 2: both exports take one saved path, `--export-sarif` calls
`SARIFPrepared(PrepareSaved(saved))` next to `HTMLSaved`, so `report.HTML` and `report.SARIF` are helpers for reports built
in memory only; `saved-results.md` names who calls what. SARIF exports of the 15 parent reports stay byte-equal. Sand 3:
`joinFindings` refuses a repeated use ID (no homes); no report of this build has one. Sand 4: the finished contracts 03, 04 and
`06-shared-code.md` stay as history. The scheduler that names a halt as a request limit is issue
[355](https://github.com/zazzcode/zazzles/issues/355).

2026-12-18 · PR 2 implemented (Opus) · Both readers read this build's report only. The header rule and the two rescan
messages have one owner, the module-root package `internal/reportversion`, which imports neither tool; the scanner names its
types and the Agent calls the same functions, so the readers cannot drift on a version mark. The Agent gives the scanner's
message under `invalid_schema` for another schema, presentation or shared code rule and for `source_schema_version`, and
builds no inspection or packet (352.11; red on the parent: rule 1 and rule 99 were read, schema 3 and presentation 6 gave
"expected native v4/p7 findings"). The path-group digest covers every group in both readers (352.10; red on the parent). A
judged run that records `follow_up_percent` other than 100 gets the rescan message for `judgment.caps.follow_up_percent`; the
check that follow-ups never exceed the base stays, which at share 100 is the old check, and the Agent's comparison compares
caps as a whole. `practice`, `client_entries`, `route_id` and `client_id` are unknown keys in both readers and leave the JSON
Schema (decision 6). The seven rule 1 captures are deleted; tests read rule 2 captures and make another rule in memory. The
corpus case on a rule 1 body became an empty card index on the rule 2 JavaScript body and stays invalid (352.12). The
shared-helper pair is regenerated by `TestSharedHelperBundle` and compared byte for byte (352.13); the `scan-inspect` goldens
change in work IDs, their order and the pins only. After the lead's stage merge (PR 335 and steps 01 to 04), the parent is
`9703cec9`, merged in, and parity uses a parent built from it (`-overlay`, `-buildvcs=false`): free parity of the 15
applications is equal in every column outside producer fields, and `remediate` queries are byte-equal (run log 2).

PR 2 removed, by file:

- `scan/internal/analysis/judgment_attempts.go`: `legacyPathGroupLimit` and the five-group digest fallback.
- `scan/internal/analysis/judgment.go`: the share computation and its bounds (`0..100`, follow-ups within the share); the
  rule is now share 100 on a judged run and follow-ups not above the base.
- `scan/internal/analysis/saved_wire.go`: the special case for `practice`, `client_entries`, `route_id`, `client_id`
  ("native report includes a legacy field"); `readSavedHeader`, `recordSavedMark`, `savedFoldKey`, `skipSavedSpace`,
  `endSavedString`, `endSavedValue` and `savedPresentationVersion` moved, unchanged in behaviour, to
  `internal/reportversion`.
- `agent/internal/codescan/wire_judgment.go`: `legacyJudgedGroups` (the five-group fallback) and the bound `share > 100`.
- `agent/internal/codescan/coverage_policy.go`: `shareChanged`, the `judgment_workload:follow_up_percent` record,
  `capsWithoutShare` and `followUpShareCut`; caps are compared as a whole.
- `agent/internal/codescan/wire_scan.go`: `report.SourceVersion`; `wire_native.go`: `nativeLegacyField`.
- `agent/internal/codescan/shared_code.go`: `sharedNewerVersionNote`, `knownSharedPlaces` and the `known` parameter of
  `validateSharedPlace`; `packet_shared.go`: the newer-rule note in `sharedNotes`; `card_index.go`:
  `sharedCodeCardsVersion` and the rule 1 path.
- `scan/cli/testdata/shared-code-capture/{js,js-kind,js-route,next,php,py}/findings.json` and `hostile/findings.json.gz`:
  the rule 1 captures.
- `docs/scan/schema/zazzles.scan.findings.v4.schema.json`: `practice`, `client_entries`, `route_id`, `client_id` as `false`.
- Tests of removed behaviour: `TestCardPacketNotes` (`agent/cli/scan_card_corpus_test.go`, compared the notes of a rule 1
  report with rule 2); `TestComparisonFollowUpShare` (`agent/internal/codescan/comparison_coverage_test.go`, a comparison
  across two shares); the "newer rule version" case of `TestScanPacketSharedPlaces` (`agent/cli/scan_packet_shared_test.go`,
  a rule 99 report read with a note); `sharedHelperWithoutStrategies` (`scan/cli/shared_helper_test.go`, removed the
  strategies and shared code of the regenerated report before comparing it with the old reference); and the rows that
  expected a rule 1 report or a legacy key to be read or refused by its own rule (`agent/internal/codescan`
  `shared_code_test.go`, `card_index_test.go`, `inputs_test.go`; `scan/internal/analysis/saved_schema_test.go`).
- Comments only: `scan/internal/analysis/analysis.go` (`follow_up_cap_reached`), `scan/internal/judge/followup.go`,
  `scan/internal/judge/budget.go`.

2026-12-18 · PR 2 review pass 1 (Fable, 0/0/3/6) fixed (Opus) · Pebble 1: the rescan message is only for the version marks
(`schema_version`, `presentation_version`, `source_schema_version`, `shared_code.version`). A judged run that does not
record `follow_up_percent` 100 is a contradicting cap in both readers, `invalid_reference: judgment.caps: a judged run
records follow_up_percent 100`, checked before the other cap checks, so 25, 0, 50, 99 and -5 get the same answer in each
reader (`TestJudgedRunShare` in `scan/cli` and `agent/internal/codescan`); the second `IsRescan` branch of `report/run.go`
is gone (the file equals the base) and the guides no longer list the share. Pebble 2: `internal/reportversion` owns the
numbers (`SchemaVersion` 4, `PresentationVersion` 7, `SharedCodeRule` 2); `Check(h)` and `CheckRule(version)` take none;
the scanner's `ReportSchemaVersion`, new `PresentationVersion` (which `enrichFindings` writes) and `SharedCodeRuleVersion`
name them, and the Agent's `readerSchemaVersion`, `readerPresentationVersion` and `sharedCodeRuleVersion` are gone. Pebble
3: the list above. Sand 4: `decodeReport` moved to `inputs_test.go`. Sand 5: the guides name the one closed object, a
finding's `strategy`. Sand 8: one `scan-compare` of the shared-helper pair added to the Agent parity. Sand 9: the dated
sentence of `findings-schema.md` states the rule without a date. Sand 6 and 7 stay.

2026-12-18 · Lead · #355 is fixed by its own pull request (#360): records not sent after a halt name the halt; the limited-run notice without a limitation is removed there, with its proof.

2026-12-19 · Sections 0, 3 and 10 align the required assessment answer and sample timing with issue 350.
