# 01 — Saved reports and the public reader

## Capability and required reading

Repair offline HTML and SARIF export and publish the minimum reliable JSON contract
for an independent reader. Read [the plan](README.md#cross-branch-contract),
[canonical report](../../../architecture/reporting-and-sarif.md#canonical-report),
[statuses](../../../../docs/scan/interpreting-results.md#current-presentation-statuses)
and [the measured inputs](audit-review.md#measured-baseline).

## Scope and review shape

One saved-file PR on `scan-saved-reports`. Keep the compatibility change
independently testable inside 01. Both exports need the same original wire
classification as intake. Leave the plan and deferred workflow guides out.
Update this contract for the owner-approved corpus and test protocol.
Split parsing, evidence and tests by concern within the listed packages as needed.

| Path | Change and reason |
| --- | --- |
| `scan/cli/export.go`, `scan/cli/export_test.go` | Modify guard, add new export test file with end-to-end matrix |
| `scan/internal/analysis/saved.go`, `saved_test.go` in that package | Add strict validation of the persisted v4/p7 remediation subset |
| `scan/internal/report/saved.go` | Add strict group eligibility validation using the existing outbound proof helper |
| `docs/scan/findings-schema.md`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | Add the supported field contract and a JSON Schema for its projection |
| `docs/scan/running-scans.md`, `docs/scan/README.md` | Correct the current version and link the matrix |

Do not change the historical converter, renderer semantics, current writer or report IDs.

## Decisions and invariants

[UnmarshalJSON](../../../../scan/internal/analysis/json.go) converts v1/v2 to v4 with
`source_schema_version` and preserves v3/v4. [The CLI](../../../../scan/cli/export.go)
then rejects v3 and advertises only 1–3. Use the decoder's compatibility checks,
require a non-null uses array and keep the 512 MiB limit. Distinguish export support
from strict intake because a legacy report can be useful without current identity.

| Original input | Offline HTML and SARIF | Remediation reader |
| --- | --- | --- |
| Valid v1 or v2 | Convert once, retain source version and historical answers | Investigation only, including converted reports |
| Valid v3 | Keep v3 provenance, render | Investigation only |
| Native v4, presentation 7 | Render | Validate saved links before any enrichment. Qualification also needs 02–04 and independent pins |
| Other valid presentation on v4 | Preserve current rendering compatibility | Unsupported for comparison |
| Route inventory, missing/null uses, malformed or unsupported schema | Exit 1 with accurate reason, empty stdout | Reject |

Classify original bytes once, before conversion or enrichment. For native v4/p7
require absent `source_schema_version`. Reject explicit null, zero or unsupported
markers. Valid recorded legacy origins remain historical even after re-encoding.
Never upgrade trust on a declaration alone. Validate native v4/p7 on **both**
export paths and strict intake before presentation can rebuild references.
Keep legacy conversion and standalone rendering for other supported inputs.
On validation failure emit a field path and reason without raw content and no
rendered bytes. A standalone rendering may regenerate display fields, so use
the saved JSON for evidence. Paired rendering in 05 preserves recorded members.

For strict native validation inspect one JSON value before typed decoding. Reject invalid UTF-8, unpaired
surrogates, trailing data, duplicate names even if escaped, case aliases of
contract fields, wrong types and absent or null required fields. Keep extra
analyzer metadata opaque. Bound depth to 80, reject over 1,000,000 indexed
records or references per file and test limits at and just over the boundary.
Apply these new structural ceilings to the native remediation projection.
Preserve the existing historical decoder limits. Use a bounded token pass and linear indexes. Never follow saved paths.

Strict intake joins `findings[].use_id` to `uses[].id` bijectively. Require unique
nonempty IDs per namespace. Use explicit keys regardless of order. The writer
currently prefixes Use ID with `finding:`. Accept an opaque different Finding ID
with valid edges. Never synthesize a missing edge or strip that prefix.
Allow omitted `findings` only for zero uses. Match entry
and invocation IDs, invocation to dispatch, dispatch to registration and callable
when resolved. Respect partial and unresolved dispatch with gaps. Validate
`grouped_into` as a representative **finding** ID and `grouped_use_ids` as member
**use** IDs. Reject duplicate, nested, cyclic, one-way or self membership.
Require exact reciprocal sets, one direct representative per folded member.
Check [fold eligibility](../../../../scan/internal/report/grouping.go) independently
of order. Require equal use kind, nonempty sink file, byte range, presented
status and configured-log flag. Outbound observations also need equal nonempty
[destination proof keys](../../../../scan/internal/report/outbound_grouping.go).
Document these inputs and publish parity cases for Agent. Reciprocal pointers
alone could hide a confirmed finding under an unrelated Review row.
`linked_use_ids` connects separate claims reciprocally by Use ID, including
nested template/XSS operations. `related_findings` is directional presentation
by Finding ID. Reject dangling, duplicate, self or cross-kind edges in either
list. Check recorded typed operation and invocation compatibility for claim
links. Keep each assessment independent. Check whole-file hashes where
available. The file inventory omits some auxiliary inputs and excerpt text
does not hash to a whole-file digest. Validate span order and known bounds.
The PHP and Python writers can record an unavailable file as a gap location.
Only for `symfony_config_unread`, `config_file_unread` and `work_limit`,
allow a normalized file in `Gap.at` with start line 1, end line 0 and both
byte offsets zero. Preserve it as an unknown extent. This marker supplies
no source evidence, control or proof of execution.
Resolve assessment reuse to an existing completed origin with compatible
request evidence. Reject cycles. Preserve the distinction between raw answer,
assessment completion and supported presentation, including deterministic
practice outcomes. Publish and test the allowed combinations. A raw
`needs_evidence` may accompany `needs_review` or deterministic `poor_practice`.
Require supported control evidence and no unresolved relevant blocker for
protection. A failed or absent answer alone cannot establish protection.
Check this rule for persisted and regenerated protection. Require compatible
typed control facts and validate every consumed context or guard index.
For injection the recorded `injection_protection` determines the effective
answer. Retain the independent generic answer even when it differs.
Validate consumed dependency indices, discharge references and same-file
hash consistency. Unknown evidence remains visible and unqualified.

Publish required fields, nullability, enums, reference rules, spans, file hashes,
dependencies, controls, gaps, omissions, raw assessment and presentation distinctions.
Describe the subset explicitly. Unconsumed analyzer fields may coexist.

## Acceptance criteria

1. **AC1** — `TestExportSavedMatrix` exports nonempty v1–v4 fixtures both ways
   with the source absent and no model. Compare original bytes, decoded provenance,
   raw answers and visible entry labels. Reject every invalid row above and oversized input.
2. **AC2** — `TestSavedReportCorpus` recovers the nine pinned files, 772 joins,
   589 representatives and 183 reciprocal members before calling a renderer.
   Count recorded edges separately from fold eligibility. Reject the original
   OSS OopsSec Store report before export or strict intake. Two historical
   outbound groups lack destination proof. In a separately named test fixture
   remove only those two memberships in both directions and pin the new digest.
   Keep every use, finding and assessment. The corrected fixture has 128 uses,
   97 representatives and 31 folded members. With the eight unchanged reports
   the positive set has 772 joins, 591 representatives and 181 folded members.
   Never repair evidence on read or treat a fixture as a qualified run.
3. **AC3** — `TestSavedReportReferences` mutates one edge at a time, including a
   duplicate ID, conflicting caller, missing linked use and invalid grouping.
   Cover missing reverse links, alias keys, crossed namespaces, cycles, false
   protection, altered last members and invalid provenance. In the CLI test
   also redirect both sides to an incompatible status, sink, kind, configured
   form or outbound proof. Reject each before rendering and repeat in 06. Reject malformed
   native data before either export or import, even if rehashed. Accept a
   bijective opaque rename, shuffled rows and valid directional links. Accept unrelated extra metadata.
4. **AC4** — `TestSavedReportSchema` checks the documented projection against valid
   and invalid fixtures, including empty arrays and historical provenance. The CLI diagnostic
   and guide must agree on fresh v4, supported exports and unsupported intake.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code code-scan-updates-for-remediation...HEAD -- audit agent scan/internal/judge scan/internal/report/grouping.go scan/internal/report/outbound_grouping.go scan/internal/report/html.go scan/internal/report/sarif.go` and inspect
   `git diff --name-status code-scan-updates-for-remediation...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start red with `TestExportSavedMatrix` on v3 through `cli.Run`. Reuse the nonempty shapes from
   [TestReportSchemaCompatibility](../../../../scan/internal/analysis/report_compatibility_test.go)
   and the [CLI tests](../../../../scan/cli/analysis_test.go). The latter currently
   exercise v1/v2 empty exports in `TestSavedAnalysisSchemaExports`. Include
   [existing sample files](../../../../docs/samples/README.md). Use small mutations
   instead of copying the corpus. Pin full digests and expected counts in the test.
2. Correct the post-decode guard and diagnostic. Add
   `func ReadSaved(data []byte) (*AnalysisReport, error)` for the raw pass and
   `func ValidateSaved(r *AnalysisReport) error` on top of catalog and use validation.
   In report add `ValidateSavedGroups(r *analysis.AnalysisReport) error`.
   Compose both checks at the CLI and 02 validation boundary without importing
   report from analysis. Exercise them on saved data before `report.Enrich` can rebuild the links.
3. Write the field guide and schema with required keys, types and status values.
   Use the fixture matrix to check schema/reader agreement and both CLI paths.
   Store the report count output in the log.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `scan-saved-reports` on `code-scan-updates-for-remediation` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Keep the nine samples read-only. Halt on unexplained baseline divergence.
Across the stack count expected failing assertions separately from unexpected
failures. The three-consecutive-failure stop applies to unexpected failures of
the same test. Record decisions, rationale and retest impact in each draft PR.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./scan/cli ./scan/internal/analysis ./scan/internal/report -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/01-saved-reports.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the assigned writer on scan-saved-reports. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). Rendering rebuilds IDs and can conceal broken joins and unsafe folds. Retest both exporters, corpus, mutations and downstream wire parity.

2026-12-13 · Owner decision · [Corpus acceptance](#acceptance-criteria)
and [execution](#agent-implementation-rules). Two historical folds predate
the destination proof requirement. Preserve the raw census and test rejection
and a separate positive fixture through both exports, paired validation,
coverage, rendering and Agent intake. Separate deliberate regression evidence
from unexpected failures to keep the stop rule meaningful.

2026-12-13 · Independent review and fresh writer checks · [Validation](#decisions-and-invariants).
Preserve gap-only locations from unread files without relaxing source bounds.
Check unsupported protection before either export and index repeated discharge
lookups. Retest the fresh Symfony fixture, contradictory controls, path-group
enums, reference bounds, both exports and downstream pair and Agent readers.

2026-12-13 · Review and DVWA replay · [Control support](#decisions-and-invariants).
Check deterministic protection even when a stored finding is Review and
validate each supplied control list. A historical injection assessment
uses the claim-specific answer to derive its outcome. Retest both answers,
path transformations, conflicting controls and all published saved reports.
