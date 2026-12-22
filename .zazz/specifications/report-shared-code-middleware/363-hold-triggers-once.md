# 363 · Each hold trigger once in a packet v2 response

Issue [363](https://github.com/zazzcode/zazzles/issues/363) · C (`agent/internal/codescan`) · 2026-12-21. The project owner
is the deliverable owner. One tracked contract, one draft from `packet-hold-triggers` to `stage`, human merge only.
It sends no request to the decision model and changes no scan.

In this file `C/` stands for `agent/internal/codescan/`.

## 0. Capability

### Why we need this

A packet v2 response repeats the full text of every hold trigger on every item. The first review of PR 361 measured one
Juice Shop card with 116 items: 1,982 trigger rows, 366 of them distinct, 1.10 MB of a 2.35 MB response. An unmeasured
coverage row is even written twice inside one item: under the item's own hold and under the row's hold.

### What changes

The response gets one table `hold_triggers`. Each distinct trigger stands in it once, whole. An item's hold names its
triggers by position, in the same order:

```json
{
  "hold_triggers": [
    {"trigger": "row_unmeasured", "row_id": "…", "state": "partial", "check_id": "…", "failed": ["not_complete"],
     "reasons": ["check_completion_unrecorded"], "kind": null, "ref": null, "detail": null, "at": null,
     "meaning": "The intake and comparison count a coverage row as measured only when …",
     "to_verify": ["Obtain affirmative completion for the same check and context."]}
  ],
  "packets": [{"work_id": "sc-…", "holds": [
    {"subject": "sc-…", "reason": "coverage_incomplete", "triggers": [0]},
    {"subject": "row-…", "reason": "coverage_incomplete", "triggers": [0]}]}]
}
```

Owner, 2026-12-21: only the hold triggers are stored once. The context around a single record stays as it is until the
remediation-ingest session measures what the Agent reads. Packet v1 is unchanged.

### Review model

One independent pull request against `stage`, before the remediation-ingest session. No paid request, no scan.

## 1. Required reading

This file through section 13. [05 · Agent packet](05-agent-packet.md) sections 2 and 4, the bundle
[rule 8](README.md#rules-for-every-implementation) and [implementation gates](README.md#implementation-gates),
[design 2.5](design.md#25-identity-validation-and-compatibility),
[scan design: saved records are contracts](../../standards/scan-design.md#saved-records-are-contracts) and
[testing evidence](../../standards/testing.md). Check [the index](../../standards/index.yaml) against section 3 before
editing.

## 2. Invariants and cross-branch contract

- **Packet v1 is byte for byte the parent's**, and so are `scan-inspect`, `scan-index` and the review log's items. The
  pins of `TestPacketNoLoss` do not change ([rule 8](README.md#rules-for-every-implementation)).
- **Nothing is lost.** For every item, replacing each position by its table row gives the item's `holds` of the parent's
  v2 response and of packet v1: the same holds, the same triggers in the same order, every key with its value, the full
  `meaning` and `to_verify`.
- **A hold stays on its item.** `subject` and `reason` stay on the item. The table holds no work ID and assigns nothing.
- **Selection, limits and order are unchanged**: selectors, paging and cursors, `context_complete`, every `*_omitted`
  count, the budget charge of an item, `repair_order`, and the response-level `holds`.
- **Each response stands alone.** A page of `card_ids` has its own table; no position refers to another response.
- The schema ID stays `zazzles.agent.scan-packet/v2`. No older form is read and none is converted.

## 3. Scope

**Approved shape** · One pull request. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `C/packet_tables.go`, `C/packet_context.go`, `C/packet_v2.go` | `contextTables.HoldTriggers`; the item's hold with positions; one function beside `at()` that gives a trigger its position; the key in `encodePacketV2`; `packetV2Result` builds the response of a loaded capture, so a test can give it claims |
| M | `C/packet_saved.go` | The saved reader's checks of section 4; the reading of rows without `impact_entries` goes |
| M | `C/packet_saved_test.go`, `agent/cli/review_packet_versions_test.go` | Refused saved responses; equal review-log items |
| M | `agent/cli/packet_v2_check_test.go` | `checkPacketV2` holds the table rules for every v2 response of the suite; `expandV2` resolves holds |
| N | `agent/cli/scan_packet_v2_holds_test.go` | Row 363.1 on the held captures of the suite, row 363.5 |
| N | `C/packet_holds_test.go` | Rows 363.2 to 363.4 and the measurement, on a built report with claims given in memory |
| M | `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json` | `hold_triggers` required; the item's hold with positions |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/sources.md`, `agent/install/packet_versions_test.go` | How to read a hold in v2; the jq of the reading rule resolves triggers; one pinned sentence |
| M | `README.md` of this bundle, `.zazz/specifications/spec-index.md` | Delivery order and index row |

**Excluded** · Packet v1, its schema and `C/packet.go`, `C/hold_reasons.go` (no trigger text or key changes).
`scan-inspect` and `scan-index`. The context tables and their limits. The trigger's `at` (stays a full location). The
response-level `holds`. No scanner file.

## 4. Decisions

- **Table.** `hold_triggers` is a list, always present, `[]` when no selected item is held. A row is the trigger object
  of packet v1, unchanged (`$defs/trigger` of the v1 schema). *Why:* reconstruction is a lookup.
- **One row for equal triggers.** Two triggers are the same row when all their keys are equal. Triggers that differ in
  `to_verify`, `detail`, `ref`, `at` or any other key are two rows. Rows stand in order of first use: items in response
  order, each item's holds and triggers in their order. *Why:* the rule of `locations`.
- **Reference.** An item's hold is `{subject, reason, triggers}`; `triggers` is a list of positions, in the order
  packet v1 lists the triggers. A hold without triggers has `[]`. A position may repeat.
- **Version.** The ID stays v2. A request of another version keeps today's refusal. A saved v2 response without the key
  `hold_triggers` is of an older build: both saved readers refuse it, before any other check of its tables, with
  `invalid_schema: this saved packet has no hold_triggers; request scan-packet again from its bound capture`.
  *Why:* older forms are not read (owner, 2026-12-18); work IDs are equal for the same report.
- **One refusal for an older response.** No build wrote `hold_triggers` without `impact_entries` and `repair_order`,
  so the review log's reading of rows without `impact_entries` cannot be reached and is removed with planning's
  message `this saved packet has no impact_entries`. Both readers now refuse a row without `impact_entries` with
  `a saved repair row has an invalid impact_entries` (one row or every row) and a response without `repair_order` with
  `a saved packet has no repair_order`. *Why:* one place says what happens to an older response.
- **The saved reader refuses**, each under `invalid_schema:`
  - a position that is no whole number from 0 to the table's length minus 1:
    `a saved hold names a trigger that the packet does not hold`;
  - a table row that no item's hold names: `a saved hold trigger belongs to no hold`;
  - two equal table rows: `a hold trigger stands twice in the saved packet`;
  - a table row that is no object with a `trigger`, a `meaning` and a `to_verify` list:
    `a saved hold trigger is incomplete`;
  - an item without its `holds` list or a hold without its `triggers` list (missing or null; the writer always writes
    both): `a saved packet item has no list of holds, or a hold no list of triggers`.

  The review log copies no hold field; its items are equal before and after.
- **Schema.** `packetResponse.required` gains `hold_triggers`. `packet.holds` items become a v2 `hold` definition with
  `triggers: {type: array, items: {type: integer, minimum: 0}}`; its `subject` and `reason` refer to the v1 definition,
  so a reason has one owner. The schema stays closed, so it rejects a response in
  the older form and one with trigger objects on an item.
- **Guides.** The reading rule's jq returns the item with its triggers resolved
  (`.holds |= map(.triggers |= map($r.hold_triggers[.]))`), in the installed and the public guide. One sentence says
  that a hold names its triggers by position in `hold_triggers`. The sentences about `to_verify` stay.
- **Not chosen.** A new schema ID. An ID or a digest for a trigger. Positions for `at`. A limit on the table.

## 5. Agent implementation rules

Work from the verified repository root on `packet-hold-triggers`. Apply `spec-driven` and the
[series gates](README.md#implementation-gates). Failing tests first. No paid request and no scan. Never edit a pin or a
request golden. Stop for a changed byte of packet v1, `scan-inspect` or `scan-index`, a changed pin, a trigger whose
text differs after resolving, or contract drift. Use explicit model labels and report the agent table.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 363.1 | **Exact reconstruction.** For every saved capture of the suite and a bound pair, each v2 item with its positions resolved equals the packet v1 item of the same work ID, `holds` included. | `TestPacketV2Expand` with the changed `expandV2`; `TestHoldTriggerExpand` on the captures whose items are held |
| 363.2 | Synthetic cases: one trigger shared by many items stands once; two triggers that differ only in `to_verify` are two rows; an item with two holds for one row names one position twice over its holds; an item without holds has `[]`; a response without any hold has `hold_triggers: []`. Order of rows is first use. | `TestHoldTriggersOnce` |
| 363.3 | **Each page stands alone.** A card of more than 256 held records: every page resolves all its positions in its own table, has no unused row, and a trigger used on two pages stands in both. Cursors and page contents are the parent's. | `TestHoldTriggerPages` |
| 363.4 | **Measured.** For a one-item selection without a repeated trigger, a one-item selection with an unmeasured row, and a selection of 40 items that share a row: response bytes, trigger occurrences and distinct triggers, before (resolved form) and after. The multi-item response and the one with a row are smaller; the one without a repeat grows by at most 64 bytes. The test holds the counts, the direction of each change and the growth of the first (20 bytes, whatever the trigger says) and logs the byte figures, which follow the text of the triggers; the figures stand in the pull request. | `TestHoldTriggerSizes` |
| 363.5 | Every v2 response of the suite fits the schema; no position is out of range, no row is unused or repeated. The schema rejects an item with a trigger object and a response without `hold_triggers`. | `checkPacketV2`, `TestHoldTriggerSchema` |
| 363.6 | The saved readers refuse, with the words of section 4: a response without `hold_triggers`; a position that is negative, too large, a fraction or a string; an unused row; a repeated row; an incomplete row (also one without `to_verify`); a missing or null `holds` or `triggers` list. A response without `repair_order` and rows without `impact_entries` are refused. | `TestSavedHoldTriggers`, `TestSavedImpactBounds`, rows in `TestReviewPacketVersions` |
| 363.7 | **Review log.** `ReadSavedPacket` gives equal items for v1 and v2 of the same work IDs, and a log written from a v2 packet reports as before. | `TestReviewPacketVersions`, the review tests unchanged |
| 363.8 | **Nothing else moved** (rule 8). The existing Agent tests pass unchanged apart from `expandV2`; `pins.json` has no diff; on the lead's saved reports packet v1, `scan-inspect` and `scan-index` are byte for byte the parent's, and v2 differs in `hold_triggers` and `packets[].holds` only. | `TestPacketNoLoss`; the lead's `cmp` and jq comparison, section 7 |
| 363.9 | Juice Shop, the card of the review (116 items): bytes, occurrences and distinct triggers with the parent's and the tip's binary on one saved report. | Lead, acceptance evidence in the pull request |
| 363.D | Both guides say how a hold names its triggers. Their jq runs on a real response and returns full triggers. Both installed copies equal their source, and the public guide's command equals the installed one. | `TestInstalledPacketVersions`, `TestReadingRuleResolvesHolds`; the jq run in the pull request |
| 363.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages do not change: no scenario changes. The table is checked unchanged. | Docs diff |
| 363.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

**Fixtures are synthetic**: the pinned data-exposure reports and `coverageCase` of the suite, whose items are held, and
a built report of many pages. A saved manifest whose claims cover many records can only come from a scan, so the tests
of 363.2 to 363.4 give the loaded built report its claims and coverage rows in memory. No sample name enters a fixture. **How size is counted:** bytes of the response as written; occurrences are
the sum of the lengths of `packets[].holds[].triggers`; distinct is the length of `hold_triggers`; "before" is the same
response with positions resolved and without the table, which 363.1 holds equal to the parent's.

**The lead's comparison (363.8, 363.9)** reads saved reports with the parent's and the tip's binary: no scan and no
guard. The pass rule is written down before the first run: v1, inspect and index equal by `cmp`; for v2, the tip's
response with holds resolved and `hold_triggers` removed equals the parent's by `jq -S`.

Focused run: `go test ./agent/... -count=1`. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Change `expandV2` to resolve holds and add the table rules to `checkPacketV2`: the suite fails.
2. Write the table and the positions (`C/packet_tables.go`, `packet_context.go`, `packet_v2.go`) and the schema: green.
3. Fail `TestHoldTriggersOnce`, `TestHoldTriggerPages`, `TestHoldTriggerSizes`; make them pass; note the figures.
4. Fail `TestSavedHoldTriggers` and the new review rows; add the saved reader's checks.
5. Guides, the pinned sentence, the jq run on a real response. Then the gates.

## 9. Definition of done

- [ ] Every section 6 row has passing evidence. Packet v1, the pins and the intake did not move.
- [ ] The size table (synthetic and Juice Shop) is in the pull request.
- [ ] Public and installed guidance ships with this change.
- [ ] A fresh verifier reports no unresolved defect. Human acceptance stays with the owner.

## 10. Open questions

None. The context of a single record is measured by the remediation-ingest session, not here.

## 11. Run log protocol

Read the ignored [series log convention](README.md#implementation-gates) and the latest commits before resuming. Append
under 363 after each commit: commands, results, the size figures, deviations and the verifier report.

## 12. Agent implementation prompt

```text
Implement only 363 in the assigned sibling checkout on packet-hold-triggers. Read AGENTS.md,
.zazz/specifications/report-shared-code-middleware/363-hold-triggers-once.md and the prerequisites of section 1.
Confirm path, branch, parent and scope before editing. Start with section 8. Send no paid request and run no scan.
Verify every criterion on the tip. Return scoped work, test evidence, the size table and draft PR text.
No push, PR creation, merge or following step without instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner decision on issue 363 · New contract from the design check of session 13: v2 in place, table in
order of first use, positions on the item, both saved readers refuse the older form.

2026-12-21 · Implementation · Sections 3, 6 (363.1) and 7: rows 363.2 to 363.4 run in the package
`agent/internal/codescan`, where a loaded built report gets its claims in memory, because no manifest with many claims can
be written without a scan; `packetV2Result` lets the test build a response from that capture. 363.1 adds the held
captures. No expectation changed.

2026-12-21 · Review pass 1 · Sections 3, 4 and 6 (363.4, 363.6, 363.D). The saved readers refuse a missing or null
`holds` or `triggers` list. This step made the review log's reading of rows without `impact_entries` unreachable, so it
is removed with planning's message, and "Excluded" no longer names it; a response without `repair_order` is refused.
The schema's hold refers to the v1 `subject` and `reason`. `TestReadingRuleResolvesHolds` holds the two guides'
commands equal. 363.4 says what the test holds and what it logs.
