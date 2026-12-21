# 350 · Six result columns and one saved answer for each check

[Issue 350](https://github.com/zazzcode/zazzles/issues/350) · Code Scan and the remediation Agent · 2026-12-19

## 0. Capability

Each evidence record answers one claim at one operation. Give each record exactly one column. A developer can see
where code sends sensitive content even when the operation runs normally. The report and the Agent agree
on which records need repair and why. A check on that path has a separate answer.

**47 evidence records · 3 Vulnerable, 2 Exposed, 5 Poor practice, 28 Review, 8 Protected, 1 Not applicable**

### What the six columns mean

| Column and key | Saved final status | Meaning and action |
| --- | --- | --- |
| Vulnerable · `vulnerable` | `confirmed_vulnerability` | **Confirmed vulnerability**. The evidence establishes an exploitable weakness under the existing claim policy. Repair and verify. No executed exploit is required. |
| Exposed · `exposed` | `confirmed_data_exposure` | **Confirmed data exposure**. The code sends sensitive content to an inappropriate destination or recipient. Stop that disclosure and verify the correction. |
| Poor practice · `poor_practice` | `poor_practice` | **Poor practice**. A weak construction or violation of an established field requirement warrants repair. Its security consequence is unproven for this claim. |
| Review · `review` | `needs_review`, `needs_evidence`, `supported_potential` | Keep the precise existing label and the unresolved question. Investigate. |
| Protected · `protected` | `protected_for_claim` | Evidence supports protection for this claim. Preserve it. |
| Not applicable · `not_applicable` | `not_applicable` | Evidence rules this claim out. Skip it for repair. |

**Sensitive Data Exposure** is the category in guides. **Exposed** is the column, count and sort
label. **Confirmed data exposure** is the result on a record or problem. Keep the specific finding type, for
example “Sensitive Data Logging · Confirmed data exposure”. Never print the sensitive value as an example,
in a reason, or in a new report field. A source finding says what the code would emit on that path. It makes
no assertion that production ran the path, an unauthorized person read the data, or a breach occurred.

### Review model

This specification ([PR 362](https://github.com/zazzcode/zazzles/pull/362)) and step 05
([PR 361](https://github.com/zazzcode/zazzles/pull/361)) are integrated in `stage`, the base of A.
Use the immediate parent while open and `stage` after integration. Keep the same worktree throughout.
The project owner controls merge. This contract supersedes earlier five-column planning for work after 05.

| Slice | Branch | Base | Est. Counted files | Prerequisite | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| A | `report-columns-a` | `stage` | 57 | Reviewed contract and step 05 | Both readers accept, type, order and route the eighth status. Saved output and scanner views stay byte-identical |
| A2 | `report-columns-a2` | `report-columns-a` | 48 | A | Rule 3, six counters, schemas, six columns, zero fresh exposures until E |
| B | `report-columns-b` | `report-columns-a2` | 32 | A2 | Labels, summary, SARIF and CI agree for all six fixture outcomes |
| E | `report-columns-exposure` | `report-columns-b` | 27 | B | Only eligible final findings change status, with a per-record comparison |
| P1 | `report-columns-impact` | `report-columns-exposure` | 40 | E | One global sequence as data: page order, "Start here", text, page pin, index, packet v2 and installed guidance give the same rank 1, rank and impact |
| P2 | `report-columns-impact2` | `report-columns-impact` | 22 | P1 | The page shows the sequence: tiles, Start here panel, rank labels, shared findings, route filter, mixed indicator, previous report. No Agent, schema or saved change |
| C1 | `report-columns-c1` | `report-columns-impact2` | 20 | P2 | One owner for the remaining meanings. No saved byte, output or request changes |
| C2 | `report-columns-c` | `report-columns-c1` | 36 | C1 | Saved `protection_answer`: written once, read and checked by both readers |
| D1 | `report-columns-d1` | `report-columns-c` | 48 | C | Guides and living design agree |
| D2 | `report-columns-d2` | `report-columns-d1` | 30 | D1 | Sample views use saved truth and final vocabulary |

A admits the new status in both readers and A2 owns the wire change of the counts.
B completes presentation before E emits the new status. E isolates
classification from reporting so reviewers can account for every changed record. P1 orders the complete repair list by impact as data in both readers, and P2 shows that order on the page. C adds the check answer.
Each intermediate build reads its own output. D1 and D2 change no saved records. Run the checkpoint on C
while finishing the guides. Do not start the paid sample refresh here.

```mermaid
sequenceDiagram
    participant S as Scanner
    participant M as scanmeaning
    participant R as Report and exports
    participant A as Agent reader
    S->>S: E assigns one final status per existing claim
    S->>M: A obtains outcome, A2 counts, C derives check answer
    S->>R: Save findings and rule 3 counts
    S->>A: Read the same saved data
    R->>M: Validate and render with B labels and P priority
    A->>M: Validate and project the same outcomes
```

## 1. Required reading

- [Outcome standard](../../standards/scan-design.md#one-outcome-for-each-claim), [Scan plan](../scan/result-outcomes/README.md)
  and [Agent responsibilities](../agent/result-outcomes/01-installed-workflow.md#3-scope-and-review-shape).

- [Series gates](README.md#implementation-gates), [step 05 decisions](05-agent-packet.md#4-decisions)
  and [version checks](design.md#25-identity-validation-and-compatibility). Step 05 describes the parent.
- [From assessment to finding](../../architecture/decisions.md#from-the-assessment-to-the-finding),
  [answer meanings](../../architecture/decisions.md#answer-meanings), [the two readers](../../architecture/saved-results.md#the-two-readers)
  and [352 scope](352-current-reports-only.md#3-scope).
- [Logging outcomes](../../../docs/scan/analysis/sensitive-data-logging.md#outcomes),
  [diagnostic exposure](../../../docs/scan/analysis/information-exposure.md#questions-and-outcomes),
  [response disclosure](../../../docs/scan/analysis/authorization.md#credential-fields-in-related-response-records)
  and [validation requirements](../../../docs/scan/analysis/input-validation.md#establish-the-field-policy).
- [Saved records](../../standards/scan-design.md#saved-records-are-contracts),
  [request stability](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question),
  [slice rules](../../standards/pr-slices.md#plan-the-slices-before-implementation),
  [review](../../standards/project-preferences.md#specifications-and-review) and [testing](../../standards/testing.md#1-principles).

## 2. Invariants

- Preserve claims, evidence, assessment answers, blockers, folds, homes, callers, Finding and Use IDs,
  place and card IDs and `zazzlesProblem/v1`. Work IDs, pins and cursors are stable on identical bytes.
  Verify their binding again for regenerated bytes ([comparison](#comparison-with-the-parent)). Preserve model requests byte for byte. No new detector, question, credential check,
  source collection, strategy or live verification. Only `findings[].status` changes meaning in E as defined in section 4.
  The key of a fold holds the status, so a status that moves in E can split a fold. The
  [E row of the comparison](#comparison-with-the-parent) names the saved fields that follow. No fold changes for another reason.
- Change the final record only. Keep `record_type=finding` for all three repair outcomes. Preserve raw assessment
  and group `finding_status`, `assessment_state`, confidence, original answer words and practice observations.
  Never infer an exposure from a primary type, field name, model word, failed request or missing protection alone.
- Every consumer uses `internal/scanmeaning` for outcome, display, priority and check-answer semantics. The scanner
  alone assigns the final status. Readers validate saved data without reclassifying historical records.
- A check answers `protects`, `does_not_protect` or `not_judged`. Unknown open answer words survive as written
  and mean `not_judged`. Reject invalid closed status values and record types. No alias for the old count.
- `shared_code.version` becomes 3. Both readers ask for a rescan on rule 2. Keep schema 4 and presentation 7
  until [352 PR 3](352-current-reports-only.md#pr-3--listed-specified-later). Preserve published sample JSON
  without shared code until then. No paid requests in the implementation checks.

## 3. Scope

`A` is `scan/internal/analysis`, `R` is `scan/internal/report`, `C` is `agent/internal/codescan`, `M` is
`internal/scanmeaning`.

The [Agent contract](../agent/result-outcomes/01-installed-workflow.md#3-scope-and-review-shape) supplies
additional required files and tests for A (review decisions), B (owner report labels) and E (minimum
installed instructions). Include these paths in the inventory. The refreshed inventory put one combined slice at about 75 counted
files, so the status and review primitives (A) come before the count migration (A2).
Keep both readers and the matching schemas together in each change.

### PR A · the eighth status and the sixth outcome

Rule 2 stays. The combined `findings` count and `entries_with_finding` include an exposure through
`Outcome.Repair`. No scanner code assigns the new status and no file under `scan/**/testdata` changes.

| Change | Files | What |
| --- | --- | --- |
| M | `M/meaning.go`, `M/meaning_test.go` | The closed final status map, the six keys in column order, `Outcomes`, `Repair`, `Active`, `Priority`, `Worst`, `CompareOutcomes`. `Outcome` is a struct with package values, so the compiler refuses to order, convert or index one in any package. `StatusFromAssessment` says whether the answers set a status (section 4) |
| M | `A/{homes,saved,saved_evidence,strategy,shared_code}.go` | Final status and record type from M, reader pairing and strategy basis (section 4), explicit order and reduction. `saved_evidence.go` holds the raw status check of a path group |
| M | `R/{homes,html,settings,shared_code,sarif}.go` | Explicit order, `Outcomes` for each loop, the repair predicate. An exposure is never counted as Review. `displayLabel` names the status, because the generated status table lists every schema status |
| M | `C/{wire_report,wire_protection,wire_assessment,intake,strategy,wire_shape,shared_code}.go` | The same validation, pairing, record type, strategy and repair predicates, and the closed status map |
| M | `C/{packet_index,packet_homes,packet_context,packet_saved}.go` | `exposed` in index counts and `worst`. Preserve selection, membership, stable IDs and limits |
| M | `R/model_answers.go`, `C/packet_answers.go` | The note "The status comes from a scanner rule" and `status_from_assessment` call `M`, so a judged exposure reads as set by its assessment. The answered path group in the same files stays with C |
| M | `agent/internal/review/{commands,report,report_render}.go` | [R1 and R2](../agent/result-outcomes/01-installed-workflow.md#6-acceptance-criteria). An item of the owner's report names the status its latest outcome was recorded under when the scanner says another one now |
| M, schemas | `docs/scan/schema/zazzles.scan.{findings.v4,run.v1}.schema.json`, `docs/agent/schema/zazzles.agent.scan-{intake.v1,packet.v1,packet.v2,index.v1}.schema.json` | Final status enums and maps, `exposed` in outcomes, `worst` and index lines. packet.v1 only describes `established`. Keep raw assessment enums unchanged |
| M, tests | Tests beside the files above, `agent/cli/{scan_index,scan_packet_v2_impact,packet_report,review_check,scan_model_answers}_test.go` | New expectations |
| R, fixtures | None | `agent/cli/testdata/scan-inspect/*` holds no index line. Its update command changes nothing |
| M, docs | `docs/scan/findings-schema.md` (status rows), `docs/scan/interpreting-results.md` (generated status table), `docs/agent/code-scan-evidence.md` (index example, repair list), `.zazz/architecture/decisions.md`, the `recheck` row of the [review log contract](../scan/remediation-strategies/04-attempt-limit-and-review-log.md), the `status_from_assessment` rule of the [model confidence contract](../scan/remediation-strategies/00-model-confidence.md), the R2 row of the Agent contract | The status and the key |

### PR A2 · one count becomes three

| Change | Files | What |
| --- | --- | --- |
| M | `A/homes.go` | `OutcomeCounts{Vulnerable, Exposed, PoorPractice, Review, Protected, NotApplicable}`. `Add`, `Active`, `Plus` |
| M | `internal/reportversion/{reportversion,reportversion_test}.go` | Set `SharedCodeRule` to 3 and pin the rescan text. Retain the scanner alias and the shared version checks. |
| M | `A/shared_code.go`, `A/shared_code_check.go`, `A/saved_wire.go` | Saved `counts`: `vulnerable`, `exposed` and `poor_practice` replace `findings`. `entries_to_repair` replaces `entries_with_finding`. `SharedCodeRuleVersion` 3. Counted by the outcome of `M`, no `SharedStatusGroup`. Sort by section 4. The card index message names no rule number |
| M | `R/html.go`, `R/homes.go`, `R/settings.go`, `R/shared_code.go`, `R/text.go` | Rows, cards, settings and totals carry all three repair counts. Entry sort. Text, console line and SARIF place text `vulnerable=%d exposed=%d poor-practice=%d` |
| M | `R/report.html`, `R/report-sort.js` | Six column headers. Three repair cells and data attributes (`data-vulnerable`, `data-exposed`, `data-poor-practice`), sortable individually. Hide protected tests all active columns |
| M | `C/shared_code.go`, `C/card_index.go`, `C/wire_native.go` | The same counts, sort, message and rule version 3 |
| M, schemas | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json` | Place counts and the rule text |
| M, tests | `A/{homes,shared_code,other_version}_test.go`, `R/{homes,html,model_answers,shared_code,docs_lists,sarif_homes}_test.go`, `scan/cli/{shared_code,shared_code_reports,card_corpus}_test.go`, `C/{shared_code,card_index,packet_homes,function_result_form_route_index}_test.go`, `agent/cli/{packet_no_loss,packet_report,scan_card_corpus,scan_model_answers,scan_other_version,scan_packet_shared,scan_index}_test.go` | New expectations and the `rule3/` path. Pin key names |
| R, fixtures | `scan/cli/testdata/shared-code-capture/rule2/` to `rule3/`. `setting-scope/*`, `operation-function/*`, `strategy-capture/*`, `R/testdata/shared-code-section.html`, `scan/testdata/remediation/shared-helper/reference/*`, `agent/cli/testdata/scan-inspect/*` | Regenerated (section 7) |
| M, docs | `docs/scan/findings-schema.md`, `docs/scan/interpreting-results.md` (columns, figures, generated column table), `docs/scan/running-scans.md` (console line, text output), `docs/agent/code-scan-evidence.md`, `.zazz/architecture/saved-results.md` | The columns and the keys |
| M, tests | `A/{saved_schema,functions_readers}_test.go`, `R/{settings,xss_client}_test.go`, `C/{exposure,functions_readers}_test.go`, `agent/cli/{review_packet_versions,scan_function}_test.go` | Found while building: they hold the old columns, the old counts or the number of the rule, or pick a work ID by its position |
| R, fixtures | `scan/cli/testdata/architecture-baseline.json` (only `shared_code_sha256`), `agent/cli/testdata/no-loss/pins.json`, the page of the shared-helper reference | Regenerated with their owning commands |
| M | `R/run.go`, `C/wire_scan.go` | Review pass 1: both readers take the rescan message from the header (`reportversion.ReadHeader` reads `shared_code.version`), before the keys of a record are checked. The counts of a place are a closed key list |
| M, fixtures | `scan/cli/testdata/operation-function/parity-*.json` (only `html_sha256`) | Review pass 1: the page gains the Report order button and the card row loses `data-worst` |

`R/{findings,strategy}.go` and `R/homes_rebuild_test.go` do not change in A or A2. PR E owns both `R` files.

### PR B · the words

| Change | Files | What |
| --- | --- | --- |
| M | `M/meaning.go`, `M/meaning_test.go` | Two words for each outcome with one owner. `Words` is the result word ("Confirmed vulnerability", "Confirmed data exposure"), for a record, a problem, a caller and a SARIF member. `Column` is the column word of section 0 ("Vulnerable", "Exposed"), for counts, headers, categories, sorting and filters. "Not applicable" |
| M | `R/settings.go`, `R/html_types.go`, `R/review.go`, `R/html.go`, `R/homes.go`, `R/report.html`, `R/report-sort.js` | No short "Confirmed". The summary line "N evidence records · …". The note under the title explains six columns. "Confirmed vulnerability records" and "groups", and the same for data exposure. "Not applicable". **Coverage & limitations** after the summary, **Run settings** under **Evidence** |
| M | `R/sarif.go` | `confirmed_vulnerability` and `confirmed_data_exposure` both `fail`, `error`. `poor_practice`: `fail`, `warning`. Other levels unchanged. Words of the members from `M`. The bracket of a one-record message keeps the raw status, a wire name |
| M | `R/finding_types.go` | Three interpretations: "A Confirmed vulnerability record is…" |
| M | `scan/internal/judge/xss.go`, comments in `judge/{policy,upload}.go` | "Confirmed vulnerability on path group %s…". "no group is a Confirmed vulnerability" |
| M | `scan/internal/analysispacks/protection_forms_other.go`, `docs/scan/protection-forms.md` (generated) | The `Limit` sentence |
| M | `A/saved_wire.go` | From review pass 2 of A2: the message for an unknown count key names the key, as the other messages about the shape of a file do |
| M | `V/report.go` | Found while building: the owner's report had its own list of status words. It takes the word of the outcome from `M`; only its three precise words for Review stay. `REPORT.md` is byte-identical |
| M, tests | `R/{homes,html_types,sarif_homes,docs_lists}_test.go`, `A/shared_code_test.go`, `V/report_test.go`, `scan/internal/judge/path_groups_test.go`, `scan/cli/shared_code_test.go` | Pinned words, levels and the wire message. `TestExposureExport` (350.25) |
| M, tests | `scan/internal/judge/outbound_components_test.go` | Found while building: it pins the digest of a whole report, which holds the type list |
| M, tests | `agent/cli/review_packet_versions_test.go` | Found while building: it took its item by the order of the work IDs, which follow the digest of the findings. It now takes the first item with a judged answer, so that "changed answer" changes something. Same cases and messages |
| M | `R/html_types.go`, `R/report.html`, `R/{labels,html_types,finding_types}_test.go`, `A/shared_code_test.go`, `docs/agent/code-scan-evidence.md` | Review pass 1. A type pill takes its words from `Column` and, over several results, the word and tone of its worst outcome with the number of records that have another result ("exposed (1) +2 other results"); Vulnerable stands for Vulnerable and Exposed together. Print opens the lists nested in the two closed parts. The closed Coverage line names uses with gaps. One name, "evidence records", for the number of records. Tests for each change that none noticed |
| M | `R/report.html` | Two faults older than this slice, fixed in review pass 1: `.scope` and `.technical` wrap a long digest or ID, so the page is not wider than 390; the small words of a type pill lose their opacity and reach 4.5 to 1 in every tone |
| M, fixtures | `scan/cli/testdata/operation-function/parity-*.json` (only `html_sha256`) | Review pass 1: the page changes as the two rows above say |
| A, tests | `R/labels_test.go` | What a person reads on a page with six results: no "Confirmed" alone, the note, the record line, the exposure's style, the disclosures, print and a page without scripts |
| M, docs | `README.md` ("Read the result"), `docs/scan/glossary.md` (Finding and the six columns), `docs/scan/interpreting-results.md`, `docs/scan/running-scans.md` (SARIF), `docs/scan/ci.md` (one line: a job that fails on SARIF errors now fails on confirmed vulnerabilities and confirmed data exposures), `docs/scan/findings-schema.md`, `.zazz/architecture/decisions.md` | |
| M, docs | `.zazz/architecture/saved-results.md` (SARIF table), `docs/scan/how-it-works.md` | Found by the design check: they state the SARIF levels and the old words, and no other slice names them |
| R, fixtures | Every findings capture, its digest and what is bound to that digest: `shared-code-capture/rule3/**`, `setting-scope/**`, `operation-function/**`, `strategy-capture/**`, the shared-helper reference, `agent/cli/testdata/scan-inspect/*` and the pins | The three interpretations are in the type list of every report. Regenerated with the commands of section 7. `R/testdata/shared-code-section.html` holds none of the changed words and does not change. A script proves that only these sentences and the digests that follow from them differ |

The five stat tiles wait for P2. The sticky header, the green mark, the favicon and the section navigation wait for the
[detail views](../report-detail-views.md) (V3), and with them the favicon check of 350.24. A Not applicable badge and type pill keep the
Review colours beside the grey chip until the shared styles of V3.

### PR E · classify established exposure

| Change | Files | What |
| --- | --- | --- |
| N | `R/data_exposure.go` | `classifyExposure`, the only writer of the status. It applies section 4 to the final record: the three claims, and for a scanner rule the evidence that the log policy requires (`analysis.LogEvidenceMissing` returns nothing: a verified logger and a source), no unread surroundings, no blocking gap beyond the record's own gaps and no completed assessment that speaks against the content. `log_findings.go` and `application_findings.go` do not change |
| N | `A/log_evidence.go`, test beside it | Fix after review pass 2. `LogEvidenceMissing` owns the two blockers that the log policy adds itself: no verified logger binding, and no request, literal personal-data or storage source. `TestLogEvidenceMissing` holds kind, detail and order |
| M | `scan/internal/judge/logging.go` | The log policy appends `LogEvidenceMissing` in place of its own two tests. The saved `blocking_gaps` are byte-equal, and no status of an assessment changes; `TestLogPolicyBlockers` holds both |
| M | `R/findings.go` (`describe`) | One call after every step that sets a status and before the advice and the strategy. Policies, assessments, titles and types stay |
| M | `R/strategy.go`, comment in `scan/internal/analysispacks/strategies.go` | `PracticeRule` is set when no assessment set the status, through `scanmeaning.StatusFromAssessment`. A judged exposure keeps the basis of its answers |
| M | `A/{strategy,saved,function_entries}.go`, `C/{strategy,wire_assessment}.go` | Both readers require the basis `practice_rule` exactly when the status asks for a repair and the assessment did not set it, in both directions, and ask a judged exposure below a function that nobody calls for one origin answer of the same closed words |
| M | `R/html_types.go`, `R/report.html` | A type pill with a vulnerability and an exposure names both. The number after the plus counts records and says so |
| M | `agent/assets/remediate/references/{sources,strategies/keep-secrets-out-of-output}.md` | R3: the statuses that enter repair, a rule-proven exposure, the proof, and old logs apart from the source correction |
| N, tests | `R/data_exposure_test.go`, `scan/cli/data_exposure_test.go`, `agent/cli/exposure_intake_test.go`, `agent/install/exposure_routing_test.go` | `TestFinalDataExposure`, `TestExposureGuards`, `TestExposureClaimIdentity`, `TestExposureFolds`, `TestExposureRoundTrip`, `TestExposureCoverage`, `TestExposureIntake`, `TestInstalledExposureRouting` |
| N, tests | `scan/internal/judge/logging_exposure_test.go` | Review pass 1. `TestLogRuleWithAndWithoutModel` runs the log policy and then the classification: one record, the same result without a model and with a model that confirms it, also without a logger binding or a source. `TestLogPolicyBlockers`: the blockers are the repeated gaps of the record, then `LogEvidenceMissing` |
| M, tests | `R/{advice_status,application_findings,strategy,html,html_types,finding_types}_test.go`, `A/{saved_schema,function_entries}_test.go`, `C/{exposure,function_result}_test.go`, `scan/internal/analysispacks/strategy_select_test.go`, `scan/internal/judge/python_pipeline_test.go`, `scan/cli/shared_helper_test.go`, `agent/install/repair_scope_guidance_test.go` | New expectations, the paired reader tables and the new argument of `ValidateStrategy`. In `judge` only a count of final statuses changes |
| M, tests | `agent/cli/scan_model_answers_test.go`, `.zazz/evaluation/recall-gap-inventory/{check,accuracy,test_check}.py`, `.zazz/evaluation/count-scanner-false-positives.py` | Review pass 1. Two test records name the basis that the readers now require. The evaluation scripts count a confirmed data exposure as confirmed wherever they count a confirmed vulnerability |
| N, fixtures | `scan/cli/testdata/data-exposure/` | A small application, its two pinned captures with receipts (without a model and with a local stub) and the list of changes that both readers refuse |
| R, fixtures | `scan/cli/testdata/architecture-baseline.json` | Two digests of the one fixture that logs an `Authorization` header |
| M, docs | `docs/scan/{interpreting-results,findings-schema,how-it-works}.md`, `.zazz/architecture/decisions.md` | When a result is Exposed, its basis, the unchanged assessment, the pill |

Follow-up to E, its own pull request: both readers check the strategy basis against the selector table
([strategy index](../scan/remediation-strategies/01-strategy-index.md), 4.4 and 4.5).

| Change | Files | What |
| --- | --- | --- |
| N | `M/strategy.go` | The selector table, the kind defaults, the three codes and `SelectStrategy`: the selection without the status and the practice rule. Moved from `scan/internal/analysispacks/strategies.go`, same behavior |
| M | `scan/internal/analysispacks/strategies.go`, `R/strategy.go` | The writer calls `M.SelectStrategy` and adds the status and the practice rule. `M.FinalStatus` says which statuses get a strategy; the writer has no list. The codes of a use come from `analysis.StrategyCodes`, which the scanner's reader shares |
| M | `A/{strategy,saved}.go`, `C/{strategy,wire_report,wire_scan}.go` | Each reader selects again from its own record and refuses `matched` answers, or a basis other than `practice_rule`, that the table does not select, a primary for a kind without a strategy and `no_strategy_for_kind` for a kind that has one. The Agent's wire type reads `authorization.facets` for the third code. An ID that the table names must be the one the selection gives (the primary as primary, another as one of `also`); an ID that the table does not name is checked for form only. The scanner's refusals name the cause and ask for a new scan, as the Agent's does |
| N, tests | `M/strategy_test.go`, `A/strategy_table_test.go`, `C/strategy_table_test.go` | `TestSelectStrategy`, `TestStrategyTable`, `TestStrategyNamed`, `TestStrategyCodes`, `TestStrategyVerdictTable`; `TestStrategyBasisFitsTheTable` and `TestSavedStrategyFitsTheTable` read one table of 17 records |
| N, tests | `scan/cli/data_exposure_rule_test.go`, `agent/cli/exposure_rule_test.go`; M `scan/cli/{data_exposure,strategy}_test.go`, `agent/cli/scan_strategy_test.go` | Review pass 1. `TestExposureRuleBesideAnswer` in both modules: the real scanner with a stub model writes a rule's exposure beside the answer that selects its strategy, and both readers read it. `TestSavedStrategy` refuses a known strategy that the record does not select |
| R, tests | `scan/internal/analysispacks/strategies_spec_test.go` to `M/strategy_spec_test.go` | The literal copy of the specification's table moves with the table |
| M, tests | `scan/internal/analysispacks/{strategies,strategy_select}_test.go`, `A/saved_schema_test.go`, `C/exposure_test.go`, `R/strategy_test.go`, `scan/cli/shared_helper_test.go` | `TestWriterUsesTheSharedSelection`, `TestWriterAsksTheStatusOwner`, the new argument of `ValidateStrategy`, and in the two paired reader tables the basis and `matched` that the table selects |
| N, fixtures | `M/testdata/strategy-verdicts.json` | The 17 records and the verdict of both readers |
| N, fixtures | `scan/cli/testdata/data-exposure/rule-beside-answer/` | Review pass 1. A one-route application and the pinned report with its receipt of `TestExposureRuleBesideAnswer`. Written by `go test ./scan/cli -run TestExposureRuleBesideAnswer -update-data-exposure` |
| M, fixtures | `scan/cli/testdata/data-exposure/mutations.json` | Four more refused changes: a judged exposure saved by its kind, a rule's exposure without the completed answer that selects its strategy, and a judged exposure saved with another strategy of the table as primary or in `also`. The Agent's message names the kind and asks for a new scan |
| M, docs | The strategy index (4.3 to 4.5, D-6), `.zazz/architecture/{decisions,saved-results}.md`, `docs/scan/findings-schema.md`, `.zazz/standards/analyzers.md` | The one owner of the table, what the readers refuse, and where an analyzer's author finds the selectors |

### PR P · show the order of repair

P is two drafts: P1 makes one sequence as data, P2 shows it on the page. The design check counted about 62 files for one
draft, and the two halves are different review concerns. Use a shared helper with ten recorded callers in P. Step 07 replays the same case with registered
middleware and adds registration-only callers. Step 08 adds a model-selected group. None of these
tests require new scan targets. P leaves saved findings unchanged. Use the [HTML example](350-repair-impact.md#html-navigation-for-a-shared-fix).

#### P1 · one sequence as data

| Change | Files | Purpose |
| --- | --- | --- |
| N | `M/impact.go`, `M/impact_test.go` | The one owner of tier, `impact_entries`, the comparator, the rank and the bounds of an impact. Never `CompareOutcomes`: Vulnerable and Exposed tie. `Affects` is the rule of the count for one entry, for the reader that names the counted entries |
| M | `M/meaning.go` | `OutcomeByKey`, the one lookup of a saved outcome key |
| M | `A/homes.go` | Every setting group, card and entry with a problem gets its rank and impact (`Homes.Repair`). Settings and cards stand in rank order. `Homes.First` replaces `Homes.Start` |
| M | `R/{homes,html,review,settings,text}.go`, `R/report.html` | The one-line “Start here” names the rank 1 item. Rank and impact on card, setting and entry rows and in text, the repair problems by outcome, the sort sentences |
| M | `C/{packet_homes,packet_impact,packet_index,packet_saved,packet_tables,packet_v2}.go`, `docs/agent/schema/zazzles.agent.scan-{packet.v2,index.v1}.schema.json` | Rank from `M`, opt-in route lines, cursor `i2`, `impact_entries` on every row and line. Validate [writer and saved response](350-repair-impact.md#validation-boundary) separately |
| M | `agent/assets/remediate/references/{sources,shared-code}.md` | Use rank to choose the next repair. Keep every other item and explain verification scope |
| M, docs | `docs/agent/code-scan-evidence.md`, `docs/scan/interpreting-results.md`, `.zazz/architecture/{decisions,saved-results}.md` | The sequence, the three kinds, null impact and where the rank is decided |
| N, tests | `C/packet_saved_test.go`, `R/start_here_test.go`, `agent/cli/scan_impact_test.go`, `agent/install/impact_inventory_test.go` | 350.26–30 on synthetic cases built in memory (page) and by the Agent's report builder, and both installed copies |
| M, tests | Tests beside the files above, `A/homes_test.go`, `C/{packet_homes,packet_index,packet_v2}_test.go`, `R/{data_exposure,homes,html}_test.go`, `agent/cli/{scan_index,scan_packet_v2_impact}_test.go`, `agent/install/{source_navigation,shared_code_guide}_test.go`, `scan/cli/{data_exposure,shared_code,setting_scope}_test.go` | The page pin gains rank, worst, impact and the routes. 05.16 compares with the pin, not with “settings before cards” |
| R, fixtures | Page pins of `shared-code-capture/rule3/cards` and `setting-scope`, `R/testdata/shared-code-section.html`, page hashes of `operation-function/parity-*.json` | Regenerated (section 7) |
| N, fixtures | `scan/cli/testdata/setting-scope/{capture-php-repair,page-pin-php-repair}.json`, `scan/cli/testdata/data-exposure/judged/page-pin.json`; six added answers in `agent/cli/testdata/no-loss/pins.json` | The scanner's report of the PHP setting application with a stub that confirms every setting (`TestSettingScopeRepair`, `-update-setting-scope`): the only capture with a setting to repair, of recorded and of unrecorded reach. Its page pin and the pin of the judged exposure capture (`TestCardPagePin`, `-update-shared-code-capture`) are read by both Agent parity tests |

#### P2 · the page shows it

| Change | Files | Purpose |
| --- | --- | --- |
| M | `R/{homes,html,review,settings}.go`, `R/report.html`, `R/report-sort.js` | Five tiles, the Start here panel, rank labels, the Shared findings column, the split caller list, the route filter, the mixed indicator and the previous report link (`HTMLOptions`, a renderer input: no flag, discovery or storage) |
| M | `M/impact.go`, `M/impact_test.go` | `Also`: the rule of the mixed indicator, a member of the worst's priority that is not the worst (Exposed beside Vulnerable). One owner, never a count |
| M | `A/homes.go`, `A/homes_test.go` | `Problem.Also`, set where the members are reduced (`finishProblem`); in memory only, not saved and not read by the Agent. P1 had not added it. `RankedHome.Direct`, set in `rankHomes` beside `Affected` and `Others`; in memory only |
| M | `docs/scan/interpreting-results.md`, `docs/scan/glossary.md`, `.zazz/architecture/saved-results.md` | Tiles, panel, rank labels, Shared findings, filter, mixed indicator and previous report |
| M, tests | `R/*_test.go` (`page_sequence_test.go` new), `scan/cli/shared_code_test.go` | The page part of 350.29 and the 350.24 browser walkthrough |
| R, fixtures | `R/testdata/shared-code-section.html`, page hashes of `operation-function/parity-*.json` | Regenerated by their owning commands |

### PR C · one owner of each meaning

| Change | Files | What |
| --- | --- | --- |
| M | `M/meaning.go`, `M/meaning_test.go` | The remaining meanings: the raw assessment words (`AssessmentStatuses`, `AssessmentStatus`), the statuses a practice rule may set (`PracticeRuleStatus`), the answered path group (`AnsweredPathGroup`: first completed group that says Confirmed vulnerability, else first completed), which assessment a final status needs (`FinalSupport`) and when a Protected word may stand (`ProtectedClaimHolds`). `TestMeaningOwners` checks the source of `C` and lists each function with its callers |
| M | `C/packet_answers.go` (`answeredPathGroup`), `C/strategy.go` (the basis `practice_rule`), `C/wire_report.go` (`validAssessmentStatus`), `C/wire_protection.go` (the pairing of `validSavedResult`), `C/wire_assessment.go` (`validFunctionResult` by outcome) | Call `M` for status decisions. The facts each reader proves (practice basis, a ruled-out basis, the proof of a protection, the blocking gaps) stay in the reader. The Agent keeps its own action words, already chosen from the outcome in A |
| M | `R/model_answers.go` (`answeredPathGroup`), `R/html_types.go` (the outcomes a type pill names beside its worst: `scanmeaning.Also`), `A/saved.go` (raw words and pairing), `A/strategy.go` (the basis `practice_rule`), `A/function_entries.go` (function result by outcome) | The scanner's own copies call the same functions. Error texts stay, chosen by the same order of tests |
| M | `A/analysis.go`, `A/saved_wire.go`, `A/saved.go`, `R/findings.go`, `C/wire_native.go`, `C/wire_scan.go`, `C/wire_report.go` | Saved `uses[].assessment.protection_answer`: `protects`, `does_not_protect` or `not_judged`, written once by `scanmeaning.ProtectionAnswer` with the outcome of the use's own finding, in `report.Enrich` after the last status change. Optional for readers. When present it must equal the function's result; `null` and `""` are refused. Views and the Agent call the function and never trust the field alone. SARIF derives nothing: each result's `scan.assessment` property is a copy of the saved assessment of the result's use, so it holds the key exactly when the report saves it |
| M, schemas | `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | The key |
| M (C2) | `M/meaning.go` (`Outcome.Highest`), `agent/internal/review/commands.go` | The owner report asks `M` which status has the highest priority; `TestMeaningOwners` refuses a priority compared outside `M` |
| M, tests | `M/{meaning,owners}_test.go`, `A/saved_schema_test.go`, `C/protection_answer_test.go`, `scan/cli/protection_answer_test.go` (fresh scans, every capture, one writer), `agent/cli/packet_no_loss_test.go` (`TestProtectionAnswerOptional`), and tests whose hand-built reports or helper names move | C2: the tests that hold an assessment unchanged (`A/{component,outbound,xss}_question_version*_test.go`, `R/{findings,finding_types,html,shared_code}_test.go`, `scan/cli/export_groups_test.go`) allow exactly the derived key, set on a deep copy that is taken before the call; the Agent's report builders write it as the scanner does. `scan/cli/data_exposure_test.go` hands the bundle of a fresh scan to the SARIF test |
| R, fixtures | The captures of section 7 again: shared code, setting scope, operation function, strategy, data exposure, the architecture baseline, the shared-helper pair with `SHA256SUMS`, the Agent goldens and the no-loss pins | Regenerated (C2); each saved diff adds only `protection_answer` lines |
| M, docs | C1: `.zazz/architecture/decisions.md`. C2: `docs/scan/findings-schema.md`, `docs/scan/glossary.md`, `.zazz/architecture/saved-results.md`, `docs/agent/code-scan-evidence.md` | The saved field and single source of meaning |

### PR D1 · guides and internal documents

`docs/scan/analysis/*.md` (17), `docs/scan/detection-capabilities/*.md` (16), `docs/scan/{php,python}-support.md`,
`docs/philosophy.md`, `docs/technical-approach.md`, `.zazz/architecture/{README,query-judgment,configuration-analysis}.md`,
`.zazz/standards/scan-design.md`, `.zazz/docs/zazzles-agent-orientation.md`,
`.zazz/project/vulnerable-sample-apps.md`, and the living plan: `design.md`, `README.md` and steps 05 to 09 of this
folder (06, 08 and 09 hold no outcome word). Explain the examples in section 4, with one owner: the
[logging outcomes](../../../docs/scan/analysis/sensitive-data-logging.md#outcomes). Retain the baseline of completed
steps: a completed step gets a pointer in its opening note, and a dated note keeps its words.

### PR D2 · samples, comments, final grep

The `README.md` of each of the 11 code-scan applications, where its current-report section holds "Confirmed",
"Practice", "Findings" as a column or "Not Applicable". The views `findings.html` and `findings.sarif(.gz)` of nine
applications and `vuln-nextjs/reports/prototype-pollution`, re-exported. The views of vulnpy (page size) and
oss-oopssec-store (this build refuses its saved report) stay as published, and their notes say so. Comments and test names
in Go that say short "Confirmed" (about 30 files). The status literals that C1 left in the report views (`R/html_types.go`,
`R/html.go`, `R/homes.go`, `R/review.go`, `R/scoped_guidance.go`, `R/report.html`) ask `M` where they decide a meaning, with
`M/meaning.go`, `M/meaning_test.go`, `M/owners_test.go` and `.zazz/architecture/decisions.md` for the one new owner.

D2 does not change `docs/samples/README.md`, `reference.md`, `metadata.json` or `docs/samples/index.html`. The first three
hold no obsolete label outside dated records. `docs/samples/index.html` belongs to the Audit work and keeps 17 code-scan
lines with "Confirmed" and "Practice" as headers and "Not Applicable". So 350.17 stays open on that one file, for the owner
and the Audit team member to decide; the checkpoint lists it.

### Excluded

- `scan/internal/guidelines/*.md` and every other text sent to the model.
- `.zazz/evaluation`, `.zazz/learnings`, finished specifications (steps 00 to 04, `.zazz/specifications/{scan,audit}`),
  `docs/samples/*/zazzles/` (removed by 352 PR 3).
- The content of sample JSON, and making `protection_answer` required: 352 PR 3, built before the one approved sample run.
- Broader remediation skill and repair planning changes beyond R1–R3 and the P sequencing instructions belong to the [later workflow](../agent/result-outcomes/01-installed-workflow.md).
- `supportedProtection` in `C/wire_protection.go`, the proof check of a protection: it is paired validation, not a meaning table.
- Detection, tracing, questions, assessment statuses and folds. Implementation of steps 06 to 09.

## 4. Decisions

### What earns Exposed

Use the existing claim and its final evidence after all applicable guards, conflicts, redaction checks and
origin checks. Apply the first matching row below. Only existing repair findings qualify. A rule that
independently proves disclosure has the same standing as a settled assessment. An unresolved *different*
question cannot erase an established finding. A blocker on the disclosure itself bars promotion.

| Established claim | Final outcome | Boundary case |
| --- | --- | --- |
| Sensitive Data Logging, including configured secrets and access logs | Exposed when the existing rule independently establishes a credential written as content to a verified log, or the existing judgment establishes disclosure of credentials, secrets or personal data | A name, whole container, uncertain mask or configured URL of unknown sensitivity alone stays Review. Logging only presence or length retains Protected when supported. |
| Information Exposure | Exposed for the existing confirmed disclosure of sensitive internal state through diagnostic or rendered output | Retain the existing outcome for restricted, benign or unresolved output. |
| Credential Response Disclosure | Exposed for the existing confirmed field disclosure to an inappropriate recipient | An authorization facet or a read of an owned object alone is insufficient. Unresolved serialization stays Review. |
| Other claims | Keep the original outcome | Broken access control or injection remains Vulnerable when confirmed. Missing enforcement of an established field requirement remains Poor practice. Unknown requirements stay Review. |

The mapping is deliberately limited to these existing disclosure claims. It does not add coverage for secrets
committed to source. Keep a weak practice as Poor practice when that is all the evidence establishes.
A direct credential log confirmed by the rule remains Exposed with `assessment_state=not_run`, `failed`
or an inconclusive assessment **only** when the independent proof survives the existing final checks.
An ambiguous logger or contradictory evidence about actual content cannot qualify by default.
Contradictory evidence is a completed assessment that speaks against the disclosure, by its status or by one
saved closed answer: the line is protected or not applicable, the data is not sensitive, no content is written,
or the content is redacted. The answer counts also when the policy did not accept it and the assessment stays
open. A blocker on the disclosure itself is a blocking gap that the assessment adds. A blocking gap that only
repeats a gap of the record itself is the unresolved different question: the rule had it when it proved the
disclosure. The rule also requires the evidence that the log policy requires of the claim: a verified logger
binding, and a request, literal personal-data or storage source among the dependencies. One function,
`analysis.LogEvidenceMissing`, returns what is missing. The policy saves it as blocking gaps and the rule
requires that nothing is missing, so a rule's record without a source stays Poor practice in both runs.
So one record has the same result without a model and with a model that confirms it.
Never promote a Review, Protected or Not applicable record.

One claim has one result. If separate records already establish both an authorization defect and disclosure,
keep both and their original IDs. A sole disclosure record counts once as Exposed. Do not duplicate a record,
relabel every authorization result or replace its operation type with the category. A disclosure alone
does not establish exploitation. The Agent may flag assessment of retained logs or credential rotation
for later human review. E must ship the minimum installed routing and verification instructions of R3.
Defer R4–R6 to the remediation session. Automated incident response is outside both contracts.

### Priority, ordering and units

Vulnerable and Exposed share the highest repair priority. Give Exposed a dark magenta label with readable
contrast on its tinted background and a text label in every view. Keep red for Vulnerable. Retain the existing
colors for the rest. Use the same priority in the Agent. Never derive urgency from enum position.

1. Reduce members to one `worst` by priority. Break a Vulnerable/Exposed tie with Vulnerable only to select
   one stable representative. The remaining order is Poor practice, Review, Protected, Not applicable.
   Preserve every member and show both statuses on a mixed group. SARIF emits one result per existing
   problem, `kind=fail` and `level=error` if either top outcome occurs. Keep all `scan.members` and fingerprints.
2. Count records by final status in the overall summary and `findings_by_status`. Count uses in saved
   place counters. `entries_to_repair` counts distinct listed entries with at least one repair outcome.
   Active includes all three repair outcomes plus Review. Count each problem once by its worst member in
   page and index problem totals. Packet card and setting `outcomes` count distinct entries by their worst outcome over
   the complete roster in scope. Keep omissions, paging, overlapping selectors and home assignment as in 05.
3. For default tables replacing the combined Findings sort, compare descending Vulnerable plus Exposed,
   then Poor practice, Review, existing reach and stable ID tie breaks. Every tie break that a table has after
   Review today stays, in today's order. Saved places compare entries, then ID. Never save the combined number.
   User-selected column sorts use that column alone. After P, use [impact order](350-repair-impact.md#sequence-repairs-by-impact)
   for repair work. A user's table sort never changes the saved outcomes or global rank.
4. For example, one shared problem has entry A with Exposed and Poor practice uses and entry B with a
   Vulnerable use. The three records give one of each repair status. The place has two entries to repair.
   Packet impact has one Exposed and one Vulnerable entry. The index counts one Vulnerable problem.
   SARIF has one error containing all three members, including the exposure. Shuffling input changes nothing.

Follow [one home per problem](350-repair-impact.md#one-problem-has-one-home) and the [complete inventory](350-repair-impact.md#discover-every-repair-from-the-package) in P.

### HTML layout and interaction

Follow the [HTML standard](../../standards/html-reports.md), [report walkthrough](350-repair-impact.md#html-navigation-for-a-shared-fix) and [four-section comparison](mockups/section-layouts.html). [Project views](../report-detail-views.md) change only details. Replace the old eight-track assumption in
`report.html`. Within each section align `.grid-head` and `.row-summary` via the same `--grid`.
Keep the identity cells, then the six outcomes in section 0 order, then reach or “Shared findings” and
categories. The five `.stats` tiles show Findings (distinct repairs), Review, Protected, Not applicable and
Entry points. Show the six evidence record totals separately. Count each problem once.

Show **Coverage & limitations** immediately after the summary and **Run settings** under
**Evidence** in the [full report](350-repair-impact.md#html-navigation-for-a-shared-fix).
Apply the [shared disclosure rules](../../standards/html-reports.md#coverage-and-run-settings).

Example of the count area on a shared card, with three distinct problems and four recorded callers.

| Place | Vulnerable | Exposed | Poor practice | Review | Protected | Not applicable | Entries behind it |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Shared handler | 0 | 1 | 0 | 1 | 1 | 0 | 4 |

- In B give `.badge.status-confirmed_data_exposure` and its type pill shared `:root` variables
  `--chip-exposed-bg`, `--chip-exposed-line` and `--chip-exposed-ink`. Use dark magenta ink on a pale
  tint, with at least 4.5 to 1 text contrast. Use text and numbers in every state, including monochrome
  print. Preserve visible focus, disclosure markers, link targets, limited-run warnings and gap notices.
- Carry the full status into expanded problems and caller details. Give the whole-report totals separate
  record and group counts for both highest outcomes, with groups counted by their representative.
  Show the section 0 explanation beside the summary. Preserve zero counts. Keep filters from changing
  the unfiltered totals. Respect the Not applicable toggle, gap-only rows and links to work elsewhere.
- Update `report-sort.js`, initial sort text, accessible button names, pressed state and live announcements
  together. Exposed sorts numerically, descending first, with stable ties. Test keyboard activation,
  reversal, filters in both orders and navigation to a previously hidden member. Retain shared-card and
  setting impact order after P until the user selects another sort where supported.
- At narrow widths stack labeled values in reading order. Never rely on a hidden desktop header to name
  a value. Allow long names to wrap. Keep the data readable without scripts and retain the report's
  offline behavior. Check settings, shared cards, server/API and browser rows with a long label and a
  four-digit count. No overlapping controls, clipped counts or page-wide horizontal scrolling.

### Saved contract and migration

- `internal/scanmeaning` owns the closed status map, `OutcomeOf`, `Key`, `Words`, repair and active predicates,
  priority, worst tie breaks and `ProtectionAnswer`. Keep wire validation independent in the two readers.
  Fail closed on mismatched record type and status. A new finding status must never silently become Poor practice.
  `OutcomeOf` reads an unknown status, or one beside another record type, as Review. `not_applicable` stays Not applicable.
- The eight final statuses are not assessment words. Each reader checks raw `finding_status`, on an assessment
  and on a path group, against its seven values and refuses `confirmed_data_exposure` there.
- Both readers accept `confirmed_data_exposure` only with a repair basis: a completed assessment that says
  `confirmed_vulnerability` or `poor_practice` without a blocking gap, or the recorded practice basis that
  `poor_practice` may have. Only this status is exempt from the check that a final status must repeat a completed
  confirmation. Readers do not check the claim type. The scanner alone classifies.
- A rule-proven exposure keeps the strategy basis `practice_rule`. Both readers admit that basis for
  `poor_practice` and `confirmed_data_exposure`. No new basis word. The basis is `practice_rule` exactly when the
  status asks for a repair and `scanmeaning.StatusFromAssessment` says that the assessment did not set it, a
  blocking gap included. Both readers check both directions and refuse another basis there.
- Without a practice rule the basis is the one the selector table selects for the record: `answer`, `fact` or `kind`.
  `matched` holds the answers of that selection under every basis. The table and the selection have one owner,
  `scanmeaning.SelectStrategy`; the writer and both readers call it, and each reader compares with its own wire values.
  A strategy ID that the selector table of the reader's build names must be the one the selection gives for the record:
  the primary as primary, another as one of `also`. An ID that the table does not name is checked for form only, so a
  reader still accepts one that it does not know (D-6 of the strategy index, which records the rule).
- One function says whether the answers of a completed assessment set a final status, `scanmeaning.StatusFromAssessment`:
  the assessment says the same status, or the status is `confirmed_data_exposure` and the assessment established
  `confirmed_vulnerability` or `poor_practice` without a blocking gap. The page note, the packet's
  `status_from_assessment` and the exposure case of both pairing rules call it. A rule-proven exposure reads as set
  by a scanner rule.
- Write all six count keys including zeros where a complete outcome vector is required. Replace
  `shared_code.places[].counts.findings` with `vulnerable`, `exposed` and `poor_practice` and rename
  `entries_with_finding` to `entries_to_repair`. Change packet v1 in place. Extend packet v2, index v1,
  intake v1 and the closed `coverage.counts.findings_by_status` map of the run manifest. Use the full
  `confirmed_data_exposure` in status maps and `exposed` in outcome maps. Keep sparse status maps sparse.
- Add `uses[].assessment.protection_answer` in C. Derive from the existing function, using the assessment
  state first. Both readers reject an inconsistent value. An absent key may be derived only until 352 PR 3.
  Exposed does not force `does_not_protect`. An unjudged direct credential emission gets `not_judged`.
- Rule 3 changes counts without changing homes. Rule 4 belongs to registrations (06) and rule 5 to
  saved cards backed by ties (07 and 08). No fallback to older rules. D2 re-exports the views of the
  existing sample JSON with its original statuses. Explain that the samples predate the new classification.
  Only the approved refresh with 352 PR 3 can replace that JSON.

## 5. Agent implementation rules

Pin the parent and refresh the file inventory before each slice. Verify the assigned worktree and keep
edits within the listed paths and their owning tests, schemas, fixtures and guides. Amend section 3 before
touching an unlisted owner. Keep an append-only log per section 11. No simultaneous writers to one file.
Follow the [review process](../../standards/pr-process.md#review-before-stacking) before advancing a layer.
Commit to the assigned branch and open a draft against its parent. Never force-push or merge to integration.
For a changed published base, propagate by merging the parent into its child.

Regenerate fixtures only with their owning commands. Never update request goldens or hand-edit captures.
Stop on a missing claim, changed request, unexplained status change, identity drift, inconsistent reader,
or need for new evidence. Record and resolve the discrepancy before proceeding. Never weaken a guard
to meet a count. Separate the paid checkpoint from the free gates.

## 6. Acceptance criteria

Test names below are required coverage. Extend an existing equivalent test where one already owns the case.

| ID | Slice | Observable result | Verification |
| --- | --- | --- | --- |
| 350.1 | A | All eight final statuses map to six keys. Only the first three columns need repair. Active also includes Review. Invalid closed values and wrong record types fail validation. A judged exposure reads as set by its assessment in both readers, a rule-proven one as set by a scanner rule. | `TestOutcomeCountsSixColumns`, `TestStatusFromAssessment` with `TestScanPacketModelAnswers`, `TestHTMLModelAnswers` and `TestModelAnswersAgreeWithHTML` |
| 350.2 | A2 | Both readers recompute each place count and distinct repair entries. Reject missing, negative, swapped, inflated or old counters even when the sum is correct. | `TestSharedCountsSplit` and the paired card corpus |
| 350.3 | A2 | Rule 2 prompts a rescan before export, validation or Agent output, also in the form rule 2 wrote, with its own count names. Rule 3 passes both readers and all affected schemas. | `TestCardOtherRuleExport`, `TestCardOtherRuleValidateRun`, `TestCardNoRuleNumber`, `TestScanInspectOtherVersion`, `TestCardCorpusPinned` |
| 350.4 | A2 | Every table has six columns. Exposed-only, Poor-practice-only and Review-only rows remain visible under Hide protected. Each repair column sorts independently. | `TestHTMLSixColumns`, `TestSortExposureVisible` |
| 350.5 | A, A2 | Two exposures outrank one vulnerability at equal scope in default count sorts. One of each ties on urgency. Mixed members reduce deterministically as in section 4. | A: `TestOutcomePriority`, `TestOutcomeNotOrdinal`, and one Vulnerable and one Exposed member in both orders at every place that orders or reduces, `TestHomeExposurePriority`, `TestHomeExposureTie`, `TestExposureCardCallers`, `TestExposureProblemOrder`, `TestPacketV2ExposureReduction`. A2: `TestSharedPlacesOrder` |
| 350.6 | A2 | Text and console totals include `vulnerable=`, `exposed=` and `poor-practice=` for each existing count display. | `TestTextSixColumns`, `TestSharedCodeCapture` |
| 350.7 | A, A2 | Section 4's mixed example agrees by unit across page, settings, cards, index, intake, v1 and v2 queries, including an omitted caller. Every established exposure remains repairable. | A: index, v2, intake and the repair action, `TestScanIndexMatchesPage`, `TestPacketV2Exposure`. A2: place counts, page, settings, cards and v1, `TestMixedExposureCounts` |
| 350.8 | B | The example summary in section 0 sums to 47. Separate record and group totals use full labels, including zero counts. | `TestSummaryLine` |
| 350.9 | B | SARIF levels match section 4 for each top outcome and their union. Poor practice is fail/warning, Review review/note, Protected pass/none and Not applicable notApplicable/none. | `TestSARIFLevels` and mixed member pin |
| 350.10 | B | No standalone “Confirmed” label, “Not Applicable” or “Findings” column. Keep “Confirmed vulnerability” and “Confirmed data exposure”. Verify the Exposed label without color and its contrast. | `TestNoShortLabels`, `TestGeneratedLists` and visual inspection |
| 350.11 | B | Combined XSS reasons use “Confirmed vulnerability on path group …”. Existing named prose such as “a confirmed SSRF” remains. | `TestPathGroupCombination` |
| 350.12 | All | Unedited request goldens and wire tests pass. No detector, parser, guideline, request or model-policy diff except the listed wording and comments, and the one edit of the log policy that section 3 lists, which saves the same blocking gaps. | `go test ./scan/internal/judge` and parent diff |
| 350.13 | C1 | No file of `C` holds a status literal in a `switch` or `oneOf` outside the paired validators named in Excluded | `git grep` in the gate. `TestMeaningOwners` (`M`) lists each function |
| 350.14 | C1, C2 | Compare P and C readers on identical P captures without `protection_answer`. Require byte-identical responses for all accepted queries (C1: the readers move with no fixture change). Validate each regenerated C binding independently and compare equivalent queries per section 7 (C2). | `TestPacketNoLoss`, the Agent goldens and a stale binding rejection case |
| 350.15 | C2 | Every assessment of a fresh scan has `protection_answer` equal to `scanmeaning.ProtectionAnswer`. A report where it differs is refused by both readers. A report without it is read. In SARIF each result's `scan.assessment` equals the saved assessment of its use | `TestSavedProtectionAnswer` (`A`, `C`), `TestFreshProtectionAnswer`, `TestCapturesProtectionAnswer`, `TestSARIFAssessmentIsTheSavedOne` (`scan/cli`) |
| 350.16 | A, A2, B, E, P1, P2, C1, C2 | Free parity on 15 applications as section 7 states | Parity table in the PR |
| 350.17 | D2 | Search for “Confirmed”, “Not Applicable” and “Findings” in live headings, tables and generated labels. Require zero obsolete labels. Exclude historical records and model text. | `git grep -nE 'Confirmed\|Not Applicable\|Findings'` with reviewed matches in the log, plus 350.10 |
| 350.18 | B, D1 | Name the six outcomes. Distinguish 43 distinct repair findings, 212 grouped results and 358 evidence records in the [mockup](350-repair-impact.md#html-navigation-for-a-shared-fix). Preserve wire names. Explain SARIF errors in CI. | `doc-check`, `mdlint`, `docguard` |
| 350.19 | E | Every positive and boundary case of section 4 has a paired fixture. Direct credential emission agrees with a settled judgment. Failed, absent or inconclusive judgment alone never promotes a record. | `TestFinalDataExposure` |
| 350.20 | E | Preserve separate authorization and disclosure records. No additional finding on a lone disclosure. Assessment values, check meaning, IDs, strategy and group membership survive export and round trip. | `TestExposureRoundTrip`, `TestExposureClaimIdentity` |
| 350.21 | E | Manifest and intake totals move exactly once per changed status. Both validators reject stale totals. The Agent returns repair for exposures and unchanged actions elsewhere. | `TestExposureCoverage` and `TestExposureIntake` |
| 350.22 | D1, D2 | Guides show an established exposure, an uncertain case and the limits of source evidence. Existing sample JSON stays byte-identical. Re-exported views report the saved statuses without promotion. | `docguard`, `mdlint`, sample diff and export comparison |
| 350.23 | A, B, E | Review decisions, owner output and both installed skill copies handle exposure before first emission. | [R1–R3](../agent/result-outcomes/01-installed-workflow.md#6-acceptance-criteria) |
| 350.24 | A2, B | The example row, an exposure-only row, a mixed group and long labels pass the [layout checks](#html-layout-and-interaction) at 1440, 1101, 1100, 768 and 390 CSS pixels, 200% zoom and print preview. | `TestHTMLSixColumns`, `TestExposureSortAndFilters` and rendered inspection with recorded widths, screenshots and contrast in the local log |
| 350.25 | B, D2 | Verify an export with scripts disabled, keyboard sort announcements with scripts enabled, hash navigation and parity of record totals with saved JSON. Review a fresh fixture and an older sample using their own saved statuses. | `TestExposureExport`, HTML golden and offline browser walkthrough |
| 350.26 | P1 | The ten-route example gives three unique problems, twelve records, three SARIF errors, one shared link per route, correct local counts and two ranked items. Repeat with opposite top outcomes and two problems at different sites in the same function. | `TestSharedImpactOnce`, `TestRepairImpactOrder` and `TestPacketImpactOrder` |
| 350.27 | P1 | More distinct entries at equal priority win over more records on one entry. A broad Review never outranks a repair. Test unknown reach, a mixed group, shuffled records, overlapping selectors, omitted callers and a filtered packet retaining rank 2. | `TestRepairImpactRank`, `TestImpactPageAndIndex` and `TestInstalledImpactOrder` |
| 350.28 | P1 | Validate `impact_entries` on packet and index rows, including null, missing, negative and inflated cases. Every work ID remains bound to one item. The installed skill plans both repairs in sequence. | `TestImpactWire`, `TestInstalledImpactOrder` and [Agent R4](../agent/result-outcomes/01-installed-workflow.md#6-acceptance-criteria) on the later workflow |
| 350.29 | P1 rank agreement, P2 page | “Start here”, HTML, text and Agent agree on rank 1. A mixed problem retains a visible secondary status without a second count. Test empty work, investigation only and the independent table sorts and the [middleware filter round trip](350-repair-impact.md#middleware-filter-walkthrough) and [individual result disclosures](350-repair-impact.md#expand-individual-results). | `TestStartHereImpact`, [previous report tests](350-repair-impact.md#previous-report) and the 350.24 browser walkthrough repeated on P |
| 350.30 | P1 | [Discover every home](350-repair-impact.md#installed-acceptance-for-35030) from intake and the paged index without preselection. Test route-only, full and filtered scopes, partial responses, saved validation, hold and resume. | `TestIndexRouteHomes`, `TestSavedImpactBounds`, `TestSavedRepairRows`, `TestWriterImpactBounds` and `TestInstalledRepairInventory`; [what P1 tests where](350-repair-impact.md#what-p1-tests-where) |

## 7. Test strategy

Tests first for 350.1, 350.3, 350.4, 350.9, 350.19 and 350.15. 350.1 fails on the parent of A, 350.3 and 350.4
on the parent of A2, the others on the parent of their slice.

**Generated outputs and their commands.**

| Output | Command |
| --- | --- |
| `docs/scan/interpreting-results.md` lists | `go test ./scan/internal/report -run TestGeneratedLists -update` |
| `docs/scan/protection-forms.md` | `go test ./scan/internal/analysispacks -run TestProtectionFormsDocCurrent -update` |
| `shared-code-capture/rule3/**`, page pin, mutation corpus | `go test ./scan/cli -run 'TestSharedCodeCapture\|TestCardPagePin\|TestCardCorpusPinned' -update-shared-code-capture` |
| `setting-scope/**` | `go test ./scan/cli -run 'TestSettingScope\|TestSettingsCompatibility' -update-setting-scope` |
| `operation-function/**` | `go test ./scan/cli -update-operation-function` on its test |
| `strategy-capture/**` | `go test ./scan/cli -run TestStrategyCapture -update-strategy-capture` |
| `scan/cli/testdata/architecture-baseline.json` (report and SARIF hash of every analyzer fixture) | `go test ./scan/cli -run TestArchitectureBaseline -update-architecture-baseline` |
| `scan/cli/testdata/data-exposure/**` | `go test ./scan/cli -run 'TestExposureRoundTrip\|TestExposureRuleBesideAnswer' -update-data-exposure` |
| `R/testdata/shared-code-section.html` | `go test ./scan/internal/report -run TestHTMLSharedCodeGolden -update-shared-code-html` |
| Shared-helper reference pair and `SHA256SUMS` | Follow [Reproduce](../../../scan/testdata/remediation/shared-helper/README.md#reproduce) for the capture environment, `TestSharedHelperBundle` and checksum steps |
| `agent/cli/testdata/scan-inspect/*` | `go test ./agent/cli -run TestScanInspectGolden -update` |
| Sample views (PR D2) | Build `go build -o bin/scan ./scan/cmd/scan`. Export views only as described below. |

Run `go test ./scan/cli -run 'TestSettingScope|TestSettingsCompatibility'` without the update flag
to verify all pins. For D2 copy `docs/samples/refresh.py` and the current sample inputs, with their
relative subdirectories, into a fresh ignored directory inside the worktree. Run the copied script
with `--scan ./bin/scan` from the worktree root. It rewrites input JSON there. Copy back only the HTML
and SARIF views after checking the labels against the original inputs. Require
`git diff --exit-code <parent> -- 'docs/samples/**/findings.json' 'docs/samples/**/findings.json.gz'`
and check for untracked sample files. No in-place refresh of the original inputs.

Each regenerated file is reviewed in the diff and declared in the `pr-size` block.

### Comparison with the parent

Use the same pinned sources, options and guard as [the series gates](README.md#implementation-gates).
For A, A2, B, E, P1, P2 and C compare all 15 free applications against each immediate parent and cumulatively against
step 05. Keep a test-only comparison script and the original outputs. For D1 and D2 verify no executable
or saved-record changes and reuse C's evidence. Keep model request goldens unedited.

| Slice | Only permitted differences in saved findings |
| --- | --- |
| A | None. HTML, text and SARIF are identical too. Agent index lines gain `"exposed": 0` |
| A2 | Rule 2 to 3, three counters summing to the removed count, `exposed=0` on fresh scans, same distinct entries under the renamed key, place order per section 4 |
| B | The three existing finding-type interpretations and the specified XSS reason wording where present. In SARIF the `level` of each Vulnerable result goes from `warning` to `error`, on every report, and the members in `message.text` have the new words. Nothing else in SARIF changes |
| E | Eligible `confirmed_vulnerability` or `poor_practice` to `confirmed_data_exposure` only, corresponding count transfers and deterministic ordering. The key of a fold holds the status. So a fold whose members get two statuses splits, and an access defect and a disclosure at one operation no longer share a fold. On records that did not move, `grouped_into`, `grouped_use_ids` and `linked_use_ids` then follow, a folded record can become a representative, and the saved `summary` of a representative names the new status and the new number of records. Nothing else changes on them |
| P1, P2 | No saved findings change. Only the specified report presentation, Agent projections, guidance and rank order may change. |
| C1 | None. HTML, text, SARIF and every Agent response are identical too |
| C2 | One derived `protection_answer` per assessment. In SARIF the `scan.assessment` property of each result, a copy of the saved assessment of the result's use, gains the same key with the same word, and nothing else in SARIF changes; a SARIF exported from a report without the key has none (`TestSARIFAssessmentIsTheSavedOne`). HTML and text do not change. `TestOutboundComponentEvidenceParity` (`scan/internal/judge`) pins an enriched report, not a request: it leaves the derived key out, as it leaves out the strategies, and its pin stays. Every request stays byte for byte |

On the very same accepted findings bytes and request, require identical work IDs. For regenerated
reports validate each digest, size, manifest pin, `scan-work/v1` work ID and cursor against its own
input. A work ID depends on both the findings digest and the finding ID. Test that a stale binding
cannot be used for the new capture. Reissue equivalent selections with that capture’s own IDs and
cursors. Join by stable finding and use IDs. Compare membership, order, omissions and actions after
accounting for verified digest-dependent values and only the authorized differences above.
Never substitute a work ID in saved data or reuse a cursor between reports.

Match by stable record ID before comparing totals. For E record ID, existing claim, old and new status,
basis and the redacted evidence reference for every transition. List every fold that splits with the IDs of
both representatives. The free scans of the 15 applications showed no split; the judged scans at the
checkpoint list any. Prove the converse on the paired fixtures.
Reject missing, additional or duplicated IDs and other changes. Normalize only the listed differences and
compare bytes. Verify the manifest independently, allowing producer fields, digest, size and exact status
count transfers. No new top-level key. Check HTML, text, SARIF and Agent outputs against the same ledger,
including the warning-to-error change for newly classified practice records. Never normalize by dropping
all statuses or every count.

At the separately authorized checkpoint on C, list every change against the prior judged runs, including
intended transitions. Distinguish the new mapping from changed assessments and baseline changes.
Investigate losses, unexpected promotions and downgrades. A change from Vulnerable to Exposed keeps error
priority. A change from Poor practice to Exposed increases it. Require a reason for each. Stop for owner
review before the one full sample refresh with the build of 352 PR 3.

## 8. Execution sequence

1. Pin the parent. Inventory status literals, outcome comparisons, count keys, enums, labels, filters,
   schema mirrors, tests and fixtures in `scan/`, `internal/scanmeaning/`, `agent/` and `docs/`. Record
   the changed file estimate and reconcile the inventory with section 3 before edits.
2. A starts with the failing 350.1 and paired reader tests. Extend `OutcomeOf`, `Key` and `Words`,
   replace ordinal comparisons with explicit predicates, and wire statuses and schemas together. A2 wires the counts.
   Test synthetic final outcomes before changing fresh scans. The shared contract has this shape.

   ```text
   func (o Outcome) Repair() bool
   func (o Outcome) Active() bool
   func (o Outcome) Priority() int
   func Worst(a, b Outcome) Outcome
   ```

3. B pins full labels, six totals, filtering, style, SARIF levels and the CI note. Regenerate owned lists.
4. E begins with 350.19. Use the existing finalization path once per record. Keep the decision local
   to the scanner. The shape below illustrates the boundary, independent of internal type names.

   ```text
   final = existing result after all checks
   if final is a repair finding and the established claim satisfies section 4
       final.status = confirmed_data_exposure
   derive existing strategies, summaries and exports from final
   ```

5. P1 starts with the failing 350.26 example. Aggregate distinct IDs per tier, call one shared comparator
   for the page and Agent, then project `repair_rank` and `impact_entries`. Update the installed source
   handoff, schemas and ordered pins together. Repeat the installation checks.
6. P2 builds the page parts of 350.29 on P1's ranks and repeats the browser walkthrough. No Agent, schema or saved change.
7. C first proves query parity against P, then writes and validates the single protection answer.
8. D1 and D2 update the remaining guides and views alongside the checkpoint. Record the distinction
   between pre-refresh examples and new output. Stop and prepare the next handoff.
9. At each layer apply [the series gates](README.md#implementation-gates), `git diff --check`,
   `go run ./tools/mdlint -base <parent> -head HEAD`, `go test ./tools/docguard` and
   `go run ./tools/prsize -base <parent> -head HEAD`. Repeat the size command with `-body <pr-body-file>`.
   Include the planned estimate, pinned base and counter summary in each draft. Record each result and complete independent
   review before advancing. Keep change requests and fixes on the owning layer.

## 9. Definition of done

- [ ] All applicable criteria pass on each layer. Test evidence includes the mixed group and rejected mutations.
- [ ] Both readers, schemas, CLI, HTML, SARIF and Agent agree on each counting unit and every mapped status.
- [ ] Every status transition is explained. No detection, request, identity or evidence drift remains.
- [ ] Guides and published views agree with the saved data. The checkpoint report is ready for owner review.

## 10. Open questions

None for the classification. The checkpoint controls timing of middleware and the paid refresh separately.

## 11. Run log protocol

Keep an append-only record under `.zazz/ephemeral/issue350/` with parent and head, inventory, commands,
fixture ownership, comparison ledger, parity tables, review findings and their disposition. Keep local paths
and run artifacts out of tracked specifications.

## 12. Agent implementation prompt

Read this contract, the current handoff and the section 1 references. Verify the assigned worktree, the
step 05 parent and this specification's review state. Start with A only after the handoff's pause and review
requirements are met. Follow sections 5 through 8. Start each layer with its failing tests, record the evidence,
and request independent review of its pinned head before proceeding. Preserve every check and existing claim.
Do not start paid work as part of these gates. Report changed paths, tests, comparison results and blockers.

## 13. Implementation and review change log

2026-12-19 · Owner direction after the 2026-12-18 five-column proposal · Sections 0–12 add Sensitive Data
Exposure, equal priority, one result per claim and a separate classification review. Include Agent prerequisites R1–R3. Sections 6–8 require
paired evidence and explicit transition accounting. Keep the original single check answer and reader work.

2026-12-19 · Review pass 1 · Sections 2–8 clarify digest-bound identity, version ownership, installed
routing at first emission, fixture regeneration and the views-only sample refresh.

2026-12-19 · Owner direction and counting review · Sections 0, 3, 4 and 6–8 add P, the full repair sequence, distinct impact in both projections and a ten-route regression case.

2026-12-20 · Design check of A and refreshed inventory (about 75 counted files in one slice) · Sections 0, 3, 4, 6, 7 and 8 split A into
A (about 42) and A2 (about 48), name the files the inventory added, and add the reader pairing, the strategy basis,
the separate raw assessment words and the remaining tie breaks. No outcome, key or criterion changes meaning.

2026-12-20 · Review pass 1 of A · Sections 0, 3, 4 and 6 give `R/strategy.go` to E, name the real tests of 350.5 and 350.7,
add the one owner of "the answers set the status" and the unordered outcome type, and record 57 counted files for A.
The R2 row of the Agent contract says which part is A's and which is B's.

2026-12-20 · Build of A2 · Section 3 names eight test files and two fixtures that the inventory missed. Each result column
sorts by itself with ties in report order, so the script no longer reads `data-worst`. The Settings part stays without a sort.
No outcome, key or criterion changes meaning.

2026-12-20 · Review pass 1 of A2 · Sections 3 and 6 name the two reader files and the page hashes that the fixes touch and the tests
of 350.3 with rule 2's own count names. The rule of `shared_code` is read with the version marks: without `version` it is another
rule, and a `version` that is not an integer, `null` included, is malformed. The counts of a place are a closed key list. Each
table that sorts has a Report order button, as the approved mockup. No outcome, key or criterion changes meaning.

2026-12-20 · Design check of B · Section 3 names the two words of an outcome, the captures that the saved sentences change, two
documents no slice named and the message of an unknown count key. Section 7 says that a Vulnerable result becomes a SARIF error on
every report. The two disclosures of section 4 are built in B, the tiles in P, and the favicon is checked with the detail views.
No outcome, key or criterion changes meaning.

2026-12-20 · Build of E · Section 3 names the real files. The rule of section 4 stands in one new file and not in the description
of each claim. The readers check the basis of an exposure and not its claim, as A built them. From the reviews of A and B: the
basis `practice_rule` and the origin answer are paired with the status in both readers, and a pill names Vulnerable and Exposed
together. No outcome, key or criterion changes meaning.

2026-12-20 · Review pass 1 of E · Section 4 says what contradicts a rule's proof and which blocking gap bars it, so one record
has the same result with and without a model that confirms it. Sections 2 and 7 permit what a split fold changes. Section 4
gives the one rule of the basis `practice_rule` that both readers check in both directions. Section 3 names the added tests
and the evaluation scripts. No outcome, key or criterion changes meaning.

2026-12-20 · Design check of P · Sections 0, 3, 6, 7 and 8 split P into P1, one sequence as data, and P2, the page that
shows it; C's base becomes P2. 350.29 is P1 for the rank agreement and P2 for the page. The step 05 contract still
describes the kind-first rank; D1 updates it with the living plan. No outcome, key or criterion changes meaning.

2026-12-20 · P1 implemented · Section 3 lists P1's actual files. The synthetic cases are built in memory on the page
side and by the Agent's report builder; the `repair-impact` fixtures were dropped, because the saved readers refuse
statuses without the matching assessment. Agent and page agree on the captures' page pins, which now hold the routes.

2026-12-20 · Fix after review pass 2 of E · A rule's log record without source evidence was Exposed without a model and
Poor practice with a model that confirmed it. Section 4 now requires for the rule the evidence that the log policy requires,
from one owner, `analysis.LogEvidenceMissing`; the record is Poor practice in both runs. Section 3 names the owner and the one
edit of the policy file, which saves the same blocking gaps. For 350.12 this is the one listed policy diff: no status of an
assessment, request byte or golden changes. No outcome, key or criterion changes meaning.

2026-12-20 · Follow-up to E, the strategy basis · A reader accepted `kind` or `fact` with no matched answer beside any judged
status, because it did not have the selector table. Section 3 lists the pull request that moves the table and the selection to
`internal/scanmeaning`, where the writer and both readers call it. Section 4 adds the rule of the basis without a practice
rule. The strategy index is amended in 4.3 to 4.5. No saved byte, request, ID, home, fold, status or version changes. No outcome,
key or criterion changes meaning.

2026-12-20 · Fix after review pass 1 of P1 · Section 3 lists the capture with settings to repair, its page pin and the pin of
the judged exposure capture, `scanmeaning.Affects` and `OutcomeByKey`. The saved packet reader holds a saved `repair_order` to
the one order of repair (`CompareRepairHomes` on neighbouring rows), to possible entry counts and to the records of each row,
each refusal with its own words. "Start here" prints the entries that the impact counts from the place that computes it. The
impact chapter says which part of the installed acceptance of 350.30 P1 tests at the command line. For P2: "Start here" for a
problem in an included file names the owner entry only; the entry that opens the file directly is still to verify there. No
saved byte, request, ID, home, fold, status or version changes. No outcome, key or criterion changes meaning.

2026-12-20 · Review pass 1 of the strategy basis · A known strategy that the record does not select passed both readers:
they checked the basis and `matched` and not the ID that these explain. Section 4 and D-6 of the strategy index now hold a
saved ID that the table names to the selection; an ID that it does not name stays accepted. Section 3 lists the added
tests and the one new capture, which the real scanner writes with a stub model. The scanner's refusals name the cause and
the remedy, and the writer asks `scanmeaning` which statuses get a strategy. No saved byte, request, ID, home, fold, status
or version changes.

2026-12-20 · P2, the page shows the sequence · Section 3 lists the files P2 changed: `Problem.Also` and its rule
`scanmeaning.Also`, which P1 had not added, the settings view, the glossary and the saved-results architecture. An entry's
Shared findings count only the problems elsewhere where its own result asks for a repair; its other results there are listed
apart. The previous report is a renderer input only; the history that resolves it (a second project interleaved, an
unavailable predecessor, enterprise routes) is still to build. Individual result disclosures stay with a later slice. No saved
byte, request, ID, home, fold, status or version changes. No outcome, key or criterion changes meaning.

2026-12-20 · Fix after review pass 1 of P2 · A link to a card or a settings group opens the rows the target holds and moves
focus to the first one shown, so "Return to shared code" and both kinds of Start here row meet walkthrough step 3. The
entries that open an included file directly come from `rankHomes` (`RankedHome.Direct`), beside `Affected` and `Others`,
and the report no longer derives them: "additional entries to verify" is `entries_total − impact_entries` for every kind
of item (G6), an entry's item stays one entry of one, and its line names the direct entries apart ("1 route opening the
file directly to verify"), in the page and in the text output. The filter bar stays in view with the table head while its
table scrolls, at 1280, 390 and 200% zoom; nothing is deferred. The bar names each type with its own result, and one
place decides between "routes" and "entries" for the bar and for "View N routes". The live sort text names the rows
marked "also". For the slice that builds the report history: a project route offered as the previous report must begin
with the same `/projects/<id>` as `Self`, and the check that a report is not its own predecessor must also hold for a name
that differs only in letter case and for a `Self` written with backslashes. Today both pass, which is safe only while a
trusted publisher supplies the link. No saved byte, request, ID, home, fold, status or version changes. No outcome, key
or criterion changes meaning.

2026-12-20 · Design check of C · Section 3 names the files of C on its real parent: A and A2 already moved the counts and the
action words, so `C/shared_code.go` and `C/intake.go` have nothing left; `C/wire_scan.go`, `R/findings.go`, `A/strategy.go`,
`A/function_entries.go` and `R/html_types.go` are added. The pairing of a final status with its assessment moves to
`internal/scanmeaning`; the facts each reader proves stay independent. No outcome, key or criterion changes meaning.

2026-12-20 · Split of C · C would have held about 38 counted files, so it is split. C1 moves the remaining meanings to
`internal/scanmeaning` with no saved byte changed (350.13, 350.14 with the readers unchanged on P's captures). C2 writes and reads
`protection_answer` (350.15, 350.14 on the regenerated captures). Section 7 names two more owning commands, the architecture
baseline and the data exposure captures. The one judge test that pins an enriched report leaves the derived key out. Tests that hold "Enrich changes no use or assessment" now allow exactly the one derived
key, equal to `scanmeaning.ProtectionAnswer`. No outcome, key or criterion changes meaning.

2026-12-20 · Review pass 1 of C1 · Both readers refuse every answer of `FinalSupport` other than `Supported`, one that their
build does not name included. `TestMeaningOwners` names each place that may spell a gated word, with the reason, resolves each
use of an owner with the type checker, requires a row in decisions.md or a reason for every exported function, and runs when
decisions.md changes alone. The three facts of a protection are named fields (`ProtectionFacts`), and the saved words of
`Basis` and `PathGroup` are named after their keys. Files beyond section 3: `tools/testselect/doclane.go` with its test, and one
test in each reader. No saved byte, output or request changes. No outcome, key or criterion changes meaning.

2026-12-20 · Review pass 1 of C2 · SARIF carries the copy: each result's `scan.assessment` is the saved assessment of its
use, so it holds `protection_answer` exactly when the report saves it. The C2 rows of sections 3 and 7 and criterion 350.15
say so, and `TestSARIFAssessmentIsTheSavedOne` pins it. The tests that hold an assessment unchanged compare with a deep copy
taken before the call. The scanner refuses an empty answer with the words of a wrong one. Outside `internal/scanmeaning` the
number of `Priority` goes only into `cmp.Compare`, or its function is named with a reason. The merge of C1's review fixes sets
C1's counted files to 20 and C2's to 35. No saved byte, output or request changes. No outcome, key or criterion changes meaning.

2026-12-20 · D1, guides and living design · Section 3 lists the files D1 changed: 15 analysis guides and 16 capability
pages hold an outcome word, and `docs/contributing.md`, `.zazz/architecture/analysis-packs.md` and
`.zazz/standards/pr-process.md` hold only the plain noun "Findings" and do not change. The colour labels of the
database-injection and XSS outcome lists become outcome words. The sample catalog keeps the status its dated runs saved.
Steps 05 and 07 keep their baseline and get a pointer or a dated note. 46 counted files. No saved byte, output or
request changes. No outcome, key or criterion changes meaning.

2026-12-21 · D1, review pass 1 · The command-injection and prototype-pollution analysis guides join D1, so section 3
lists 17 analysis guides and D1 holds 48 counted files. The remaining colours used as a status in the sample catalog and
in the command-injection and path-traversal guides become outcome words, and "can Confirm" in the two prototype-pollution
pages names the Confirmed vulnerability. The sketch of a registered function in step 07 shows the six count words. The
logging outcomes table names every accepted source and every reason that stops the rule. The merge of C2's review fixes
sets C2's counted files to 36. No saved byte, output or request changes. No outcome, key or criterion changes meaning.

2026-12-21 · D2, samples, comments, final grep · The views of nine applications and the scoped prototype-pollution report are
exported again from their saved JSON, which stays byte-identical; each shows the statuses its run saved and Exposed 0. This
build refuses the saved report of oss-oopssec-store (`findings[13].grouped_use_ids`, a fold check of 2026-12-13), so its
view is not exported again and stays as published. The vulnpy page would grow from 39 MB to 63 MB, so its view also stays
as published until the owner decides. The current-report sections of the sample notes use the outcome words
and say that their records predate Confirmed data exposure. Section 3 adds the report views and `scanmeaning` files: the
validation pill asks `ValidationSetsStatus`, and a route's records sort by the priority of `itemOutcome` as a `cmp.Compare`
key, so no priority exception remains. Three test names and the Go comments use the final words. No saved byte, output or
request changes. No outcome, key or criterion changes meaning.

2026-12-21 · D2, review pass 1 · Section 3 "PR D2" now names what D2 did: nine applications and the scoped report exported
again, and no change to `docs/samples/README.md`, `reference.md`, `metadata.json` or `docs/samples/index.html`.
`docs/samples/index.html`, a file of the Audit work, keeps 17 code-scan lines with the old words, so 350.17 is open on that
one file for the owner and the Audit team member; the checkpoint lists it. Whether a record's claim applies is one answer in
`R` (`claimApplies`, which asks `OutcomeOf`): the page template, the reason parts and the guidance heading read it, and the
template compares no status with a word of its own. `itemPlace` is renamed `itemOutcome`. The oss-oopssec-store note says
that its page keeps the earlier words. No rendered byte changes.
