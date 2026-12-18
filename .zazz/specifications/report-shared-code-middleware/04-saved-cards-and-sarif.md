# 04 · Save validated cards and group SARIF results

Shared code in Code Scan results · A and B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-card-index` to `report-cards`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

An HTML-only grouping leaves other tools guessing which callers belong together.
If SARIF groups them differently, reviewing the same run in two tools can give
different totals. Both need an explicit, checkable record of membership.

### What changes

Persist the projection used by HTML and text. A tool can follow a card to its lines, uses and
findings without source code. A mixed Confirmed and Review problem exports one SARIF result
with both callers and their own status. The Agent accepts the index before exposing it in 05.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. Review the durable grouping and its external result identity as one migration.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane. Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [03-shared-cards](03-shared-cards.md#2-invariants-and-cross-branch-contract)

Use [rule 2 JSON](design.md#23-cards-and-included-pages), [compatibility](design.md#25-identity-validation-and-compatibility),
[projection](design.md#3-assigning-homes-and-counting-problems), [publication](design.md#construction-and-lifetime)
and [SARIF example](design.md#sarif-210). Review the [findings field guide](../../../docs/scan/findings-schema.md).
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
Freeze `shared_code.version:2` with `places`, `cards` and `included_pages`. No new
findings format number. Follow existing role and anchor identity. No change to request or
packet versions. 05 consumes the validated index and 06 extends it without changing card IDs.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `R/findings_test.go`, `scan/internal/judge/{sql_components,xss_component_reports}_test.go` | Reconcile affected SARIF assertions only. Preserve raw JSON, fold, assessment and request checks. |
| M | `A/{analysis,shared_code,shared_code_check,homes,shared_code_test,homes_test}.go` | Emit compact links and verify known variants against the pure projection. |
| M | `C/{shared_code,shared_code_test,packet_shared,wire_shape}.go`, `agent/cli/scan_packet_shared_test.go` | Validate coverage and handle versions independently. |
| M | `R/{findings,shared_code,homes,saved,bundle,run_publication,sarif,text,flows,grouping,outbound_grouping}.go`, `scan/cli/{analysis,main_test}.go` | Preserve native membership, prepare a bundle once and index result provenance. |
| M | `R/{bundle,sarif,shared_code,homes}_test.go`, `docs/scan/{interpreting-results,running-scans}.md` | Identity migration, output and coverage. |
| N | `C/card_index.go`, `C/card_index_test.go`, `R/sarif_homes_test.go` | Membership constraints and migration corpus. |
| M | `C/wire_native.go` | Native presence of the saved cards and included pages. |
| N, fixture | `page-pin.json` beside the new capture under `scan/cli/testdata/shared-code-capture/`, written by `TestCardPagePin` in `scan/cli/shared_code_test.go` | The page's card rows and the SARIF problem keys of each card, pinned for the Agent's 05.16. |
| M | `A/{saved.go,saved_wire.go,saved_schema_test.go}`, `C/{wire_scan.go,wire_report.go,wire_shape_test.go}` | Native presence, reference accounting, schema and independent Agent validation. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md` | Optional fields, version conditions and legacy examples. |
| M | `scan/cli/{shared_code_test.go,architecture_baseline_test.go,shared_helper_test.go,strategy_test.go}`, `scan/internal/judge/outbound_components_test.go` | Isolate additive bytes and keep old controls. Only affected captures in `scan/cli/testdata/{shared-code-capture/,strategy-capture/,architecture-baseline.json}` may change. |

**Excluded** · No duplicate caller arrays, new detection, host integration, packet fields or middleware facts. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- Extend `analysis.SharedCode` after final outcomes. Save `cards:[{id,function_id,place_ids}]`
  and `included_pages:[{place_id,owner_entry_id,direct_entry_id}]`. Only the function reference
  is optional in these rows. Sort and hash per design. Keep `places[].entries[].use_ids` as
  the join. A shared operation with only quiet outcomes now qualifies. Preserve transfers
  and wrappers. Never store the HTML, totals, labels, statuses or excerpts again in a card.
- Scanner `validateSavedSharedCode` verifies the appropriate version, including old active-only
  eligibility. Agent `validateSharedCode` checks all relevant operation spans, available page
  evidence, cardinalities, function consistency and exactly-once coverage by joining the saved
  relations. Reject regrouping with internally valid hashes. It does not render a replacement.
  Account for new references before expansion. Test the same bytes in both readers.
- Leave v1 and missing-index fixtures untouched. Apply the design's legacy and future notices.
  Keep v1 packet response keys and prior role semantics. Recognize rule 2 with middleware
  still unrecorded. No silent upgrade of a saved artifact. Native views consume validated
  membership. Regenerated presentations rebuild on a copy and label the change.
- Pass an explicit prepared presentation from `runAnalysisConfigured` through both bundle
  variants, SARIF and text stdout. Keep public raw-report entry points for other callers.
  Never infer freshness from nonempty findings. Build once before coverage. Retain all
  mandatory read-back validation, native HTML from the validated pair and marker ordering.
  Verify a single fresh preparation in each CLI mode, excluding independent validation.
- Index eligible unwrapped entries once per folder in `sharedSiblings`. Deduplicate by ID
  before traversal. Emit the original sorted sibling lists without scanning all entries per
  wrapper. In `TestCardRoundTrip` compare exact wrapper counts, order and uses with the
  parent, including repeated citations. Test the reference limit in `TestCardMutationCorpus`.
  Do not truncate existing lists or raise limits.
- For SARIF use prepared records. One result per home problem. Do not merge across
  local owners. In `TestSARIFHomeCoverage` split an old fold across homes and check each
  message uses only its own totals and origins. Keep original prose as member data.
  Project pre-06 entry properties explicitly in both `scan.entry` and `scan.entries`
  so a future field on `EntryPoint` cannot leak into either. Check the property key sets.
  Keep distinct proof, rule, entry location and flow association by member,
  including original folded members. Keep run notifications and registration limits.
- Use `zazzlesProblem/v1` from design section 5, the key that 03 defines as `analysis.ProblemKey`, for aggregate results; it replaces `zazzlesSinkGroup/v1` and `zazzlesOutboundGroup/v1` as the problem identity. The result's
  `zazzlesProblem/v1` key is the identity of a problem on the page and in the packet. Use compact Go JSON
  with file, start byte, end byte, type and optional setting target. Append the local owner ID
  on all local results, as defined in the design. Without reliable coordinates omit the new key. Keep a predecessor key only
  if present and equivalent. An ordinary singleton may have no fingerprint. Test `sinkGroupFingerprint` and `outboundObservationKey` separately.
  Keep an old key on an equivalent one-to-one result. List ambiguous predecessor keys in
  properties only. Document possible alert churn and the absence of host verification.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | SARIF migration tests on immutable membership fixtures. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, lost or duplicate home or
contract drift. Record the issue. Obtain owner direction and update the affected section and
change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 04.1 | Both readers accept the same rule 2 data including empty arrays, quiet-only places, a fallback operation, a page pair and a setting at a mixed span. Every shared non-setting use resolves once. | `TestCardRoundTrip` |
| 04.2 | Missing, duplicate, split, redirected, extra, forged, reordered and over-budget membership fails both readers, including omitted whole eligible places, mixed definitions and wrong page owner. | `TestCardMutationCorpus` |
| 04.3 | Absent index, original v1, future roles, empty known index and converted views have distinct supported behavior. v1 packet clients still read supported captures. | `TestCardRuleCompatibility`, existing `TestScanPacketSharedPlaces` |
| 04.4 | Prepared bundle and standalone export agree for identical final inputs. Native HTML never revises a saved outcome. Regeneration leaves original data intact and makes no request. | `TestCardBundlePreparedOnce`, existing `TestSavedSARIFExportMakesNoJudgeRequest` |
| 04.5 | Mixed statuses yield one problem result with correct priority, members, proofs, flows and rule definitions. Settings and included pages agree with HTML. No registration-only result. | `TestSARIFHomeCoverage` and existing `TestSARIFStatusAndRouteEvidence` |
| 04.6 | Changing caller or status keeps the new shared problem key. A moved file, other site, type or setting target differs. Ambiguous old keys carry no promise of continuity. | `TestSARIFProblemMigration` |
| 04.7 | Beside the new capture, `page-pin.json` lists for each card its row position in the shared code part, its Findings, Review and Protected counts, its entry counts and the `zazzlesProblem/v1` keys of its SARIF results. The test fails when the HTML builder or the SARIF export of the same capture disagrees with the pin; the existing `-update-shared-code-capture` flag rewrites the capture and the pin together. | `TestCardPagePin` |
| 04.D | A reader can reconcile a mixed-outcome example across HTML, text, saved JSON and SARIF and interpret a prior export. | [User guide walkthrough](README.md#user-guide-walkthrough) 04 |
| 04.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 04.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 04.** Follow the SARIF export section in the running guide into the
results and fields guides. Replace the old universal same-status grouping explanation. Locate
both callers in an aggregate result, compare the saved individual records and explain the
fingerprint change and legacy behavior without promising host deduplication.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Separate `TestSinkGroups` and `assertComponentReportParity` renderer expectations from
the unchanged JSON fold count. Compare represented member IDs, individual statuses and
evidence per home across changed views. Keep controls on missing digests.

Build the section 2 card fragment from complete neutral records. Assert all IDs and
relationships after decoding, then mutate single facts and recompute dependent hashes to
get past syntactic guards. Compare scanner and Agent verdicts. Include converted-only inputs
on the scanner lane. Keep immutable rule 1 samples separate from writer goldens.
Replace the hardcoded future version 2 in `TestScanPacketSharedPlaces` with a deliberately
unsupported version beyond this series. Keep positive coverage of versions 1 and 2.
Check `TestSARIFPreservesIncompleteAssessments`, `TestSARIFDoesNotInventRegistrationValueFlow`
and `TestSARIFSharedCode`. Decode results by property membership and compare against 03's
partition. Exercise equal-status ties, a different outbound proof per caller, changed
representative, one-to-many and many-to-one legacy cases. Assert no second enrichment by
counting CLI, bundle and stdout preparations separately from saved validation in tests and verifying unchanged saved artifacts.

Start with a small synthetic application and the local stub pattern in `scan/cli/shared_code_test.go`. Pin a new capture alongside the legacy control, and beside it `page-pin.json` (04.7): the Agent cannot import the scanner, so its 05.16 reads the page and SARIF side from this pin. Feed identical bytes to `analysis.ReadSaved` and the Agent via `scan-inspect` and `scan-packet`, following `agent/cli/scan_packet_shared_test.go`. Mutate one relation at a time in an unpaired copy so a manifest digest failure cannot mask a reader bug. Also validate an intact pair. Reuse `TestSavedReportSchema`, `TestManifestClosedShapeAndAppliedScope` and the parity gates. Verify redacted diagnostics and no partial success.

**Use and cost** · Measure index construction, validation, bundle publication and standalone
export separately. Compare repeated enrichment, peak live maps and serialized relation
counts. Index by ID and coordinate once. Keep output proportional to actual edges. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Fail round-trip and omission cases on a tiny mixed-status card and page pair.
2. Add rule 2 in writer, both validators, schema and field guide. Replay the old corpus.
3. Wire prepared rendering and saved membership. Compare HTML and text with 03.
4. Fail a mixed-proof result and fingerprint test. Implement aggregation and migration notes.
5. Reconcile each bundle member, test standalone regeneration and measure the combined tip.

**Starting shapes** · Generate compact links from the 03 home index. Use a per-run result
builder keyed by home and problem, with independent per-member property and flow rows. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 04.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 04 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 04 in the assigned sibling checkout at its root on report-card-index.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/04-saved-cards-and-sarif.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Serialize overlaps, integrate their evidence and record each phase.
Run 00 before and after. Start with section 8's failing case. Verify every criterion on
the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-16 · Owner guidance · Require a public guide walkthrough in 04.D.

2026-12-16 · Independent design review · Sections 3, 4 and 7 pin renderer parity, missing fingerprint behavior and compatibility beyond the supported rules.

2026-12-17 · Layout recommendation · Section 4: the `zazzlesProblem/v1` key is the identity
of a problem on the page and in the packet. No saved field changes.

2026-12-17 · Review pass 7 · Section 3 lists `C/wire_native.go` and admits unlisted files
by the file-list rule of the implementation gates. 04.7 pins the page's card rows and the
SARIF keys beside the new capture, for 05.16.

2026-12-17 · Step 03 design check · Section 4: the key is the one 03 defines as
`analysis.ProblemKey`; this step writes it to SARIF in place of the two old keys.
