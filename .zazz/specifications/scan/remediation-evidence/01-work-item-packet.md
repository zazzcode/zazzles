# 01 — Work-item hand-off packet

Parent: [Remediation evidence](README.md). Builds on
[06 Agent intake](../remediation-reporting/06-agent-intake.md) and
[navigation with `scan-locate`](../../../../docs/agent/code-scan-evidence.md#find-an-entry-after-editing-its-registration).
Branch `agent-scan-packet`, base `stage`. Recommendation: **1.0.0 release** — every hand-off in the pilot needed a
manual join that this command removes, and it needs no scanner change.

## 1. Capability

`remediate scan-packet REQUEST.json` reads one saved pair and returns, for each selected work item, what an implementer
needs without joining files by hand: the saved paths and line spans of the entry registration, the caller, the
operation and each cited evidence location; the entry's typed name; the finding's title, summary, status, types,
assessment state and recommendation; the claim; the item's blockers and holds, each broken down into the predicate
that produced it; the judgment row and whether the use was assessed; folded members, linked claims and the other items
at the same operation site. It reads nothing outside the saved pair, never changes a work ID and leaves `scan-inspect`
output byte-identical.

## 2. Required reading

- [06 intake contract](../remediation-reporting/06-agent-intake.md#intake-contract),
  [per-use judgment evidence](../remediation-reporting/06-agent-intake.md#per-use-judgment-evidence) and
  [shared Agent limits](../remediation-reporting/06-agent-intake.md#shared-agent-limits-and-results).
- [Saved findings: coverage and judgment evidence](../../../../docs/scan/findings-schema.md#coverage-and-judgment-evidence):
  the row-reason and judgment-reason tables quoted in §4.6.
- [Agent guide: exit status and limits](../../../../docs/agent/code-scan-evidence.md#exit-status-and-limits): the
  binding-hold sentences quoted in §4.6.
- Installed [source handoff](../../../../agent/assets/remediate/references/sources.md#select-work-from-scan-evidence)
  and its triage section.
- Code, all in `agent/internal/codescan/` unless noted: `intake.go` (`inspect`, `loadCapture`, `project`,
  `coordinate`, `workID`, `validateRequest`, `encodeIntake`, `responseBuffer`), `wire.go` (`Request`, `Item`, `Claim`,
  `Hold`, `budget`, `maxResponse`, `canonical`), `wire_scan.go` (`report`, `entry`, `scanFinding`, `scanUse`,
  `coverageRow`, `scanClaim`, `claimRef`, `judgmentGate`, `decodeReport`, `checkExactKeys`), `wire_descriptor.go`
  (`deriveDescriptorEntry`, `deriveDescriptorOperation`, `deriveDescriptorOperands`), `wire_manifest.go` (`claimGap`),
  `wire_report.go` (`reportIndex`), `coverage.go` (`measuredCoverageRow`), `coverage_delta.go`
  (`claimEvidenceIncomplete`), `intake_judgment.go` (`intakeJudgment`, `intakeJudgments`), `locate.go`
  (`readLocationRequest`, the pattern for a nested request), `compare_request.go` (`readEvidenceRequest`),
  `pair.go` (`readRequest`, `checkRequestKeys` in `wire.go`); `agent/cli/cli.go` (`usage`, `Run`, `runScanEvidence`);
  `agent/cli/scan_test.go` (`scanReference`, `scanFixtureBinding`, `writeScanPair`, `savedScanObject`,
  `runScanInspectBytes`, `editIntakeClaimCoverage`).
- Fixture: `scan/testdata/remediation/shared-helper/` (README there): capture `reference/before` has two confirmed
  callers folded into one group at one operation; `reference/after` has one protected caller and an excluded check row.
- Standards: [testing](../../../standards/testing.md), [code structure](../../../standards/code-structure.md),
  [Remediation skill authoring](../../../standards/remediation-skill-authoring.md), [docs hygiene](../../../standards/docs-hygiene.md),
  [spec hygiene](../../../standards/spec-hygiene.md), [PR process](../../../standards/pr-process.md).

## 3. Invariants

1. **Read-only, pair only.** The command reads the request file and, through the 06 pair reader, only `findings.json`
   and `scan-run.json` in `bundle_dir`; in bind mode it also performs the 06 Git reads. It opens no path named in the
   report and reads no target source, documentation or test. A pair whose spans hold an unsafe path is rejected at load,
   as in 06 (exit 1).
2. **Work IDs** come from the existing `workID(findingsSHA, findingID)` and the 06 projection. `scan-inspect` default
   and `--evidence` output bytes do not change (golden files, §9).
3. **Literal text.** Every value is a saved value, a value derived by an existing 06 function, or a fixed sentence
   from §4.6 that describes the saved fields it is attached to. No sentence predicts a future scan.
4. **Private output.** The packet carries saved repository-relative paths and the scanner-authored finding prose,
   which can quote short source fragments. It carries no report `root`, no absolute path and no evidence `text` or
   `model_text`. It is handled like `findings.json`.
5. **No silent drops.** A selected item is never dropped; an over-cap selection fails. Capped lists state how many
   they left out.

## 4. Contract

### 4.1 Command and request

CLI: `remediate scan-packet REQUEST.json`. In `agent/cli/cli.go` add the usage line `  scan-packet REQUEST.json`
after `scan-inspect` and the case `case "scan-packet": return runScanEvidence(args, out, diag, codescan.RunPacket)`.

```json
{
  "schema": "zazzles.agent.scan-packet/v1",
  "capture": { "schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": "private/run" },
  "work_ids": ["sc-…"]
}
```

| Key | Type | Rule |
| --- | --- | --- |
| `schema` | string | exactly `zazzles.agent.scan-packet/v1` |
| `capture` | object | a complete 06 request in `inspect` or `bind` mode. Decoded from its raw bytes with `strictJSON` into `Request`, then `checkRequestKeys(captureRaw)` and `validateRequest`. `carry_forward` present, even empty, is invalid |
| `work_ids` | array of string | optional; 1 to 256 values, distinct, bytewise ascending; each must be a work ID of this capture |
| `entry_ids` | array of string | optional; 1 to 256 values, distinct, bytewise ascending; each must be an `entries[].id` of this report |

Exactly one of `work_ids` and `entry_ids` is present. `entry_ids` selects every item whose `entry_id` is in the set,
folded members included. Read the file with `readEvidenceRequest`, then, as `readLocationRequest` does, decode the
whole document with `strictJSON` (which rejects duplicate keys) and check keys with
`checkExactKeys(raw, reflect.TypeFor[packetRequest](), true)`. A violation of the rules in this table is exit 1 with
`invalid_schema: invalid packet request` on stderr and empty stdout. File errors from `readEvidenceRequest` and errors
from `strictJSON`, `checkRequestKeys` and `validateRequest` on the nested capture keep their existing messages, also
with exit 1 and empty stdout. A `work_id` that is not in the capture is
`invalid_schema: unknown work ID`; an unknown entry ID is `invalid_schema: unknown entry ID`. When `entry_ids`
selects more than 256 items in total, the command exits 1 with `size_limit: packet selection exceeds 256 items`.

### 4.2 Response

Encoded like `encodeIntake`: a `responseBuffer` with limit `maxResponse` (64 MiB), keys in bytewise order, values
through `canonical`, one trailing LF. Exceeding the limit is exit 1 with `size_limit` and empty stdout.

| Key | Type | Content |
| --- | --- | --- |
| `schema` | string | `zazzles.agent.scan-packet/v1` |
| `kind` | string | `packet` |
| `binding` | string | `inspection`, `bound` or `held`, exactly as 06 computes it |
| `pins` | object | the 06 `Pins` of the capture |
| `path_base` | string | `repository` when `binding` is `bound`, else `scan_root`. Paths are the saved span paths unchanged in both cases; 06 binding succeeds only when the scan root is the repository top level |
| `holds` | array | the 06 holds whose subject is `binding` or `coverage`, each with `subject`, `reason`, `to_verify` (§4.6, table C) |
| `judgment_ledger` | string | `present` when the manifest has a judgment section, else `absent` |
| `unassessed` | object or null | null when `judgment_ledger` is `absent`; else `{ "total": n, "by_outcome": {...}, "by_reason": {...} }` over every judgment row of the capture (not only the selection): rows whose `assessed` (§4.5) is false, counted by `outcome` and by `reason`; maps omit zero counts |
| `entries_without_items` | array of string | selected entry IDs with no item, ascending; always `[]` for `work_ids` |
| `packets` | array | one object per selected item, ascending by `work_id` |

### 4.3 One packet

| Key | Type | Source |
| --- | --- | --- |
| `work_id`, `finding_id`, `use_id` | string | 06 `Item` |
| `status`, `action`, `assessment_state`, `kind` | string | 06 `Item` |
| `type_ids` | array of string | `findings[].type_ids` (§4.4) |
| `finding` | object | §4.4 |
| `entry` | object | `deriveDescriptorEntry(entry, id)` for the use's entry, every key as in that struct, plus `registration` (location of the dispatch binding's registration `origin.span`) |
| `caller` | object | `invocation_context_id`, `dispatch_binding_id`, `callable_id`, `name`, `language`, `mechanism`, `resolution` from the index records, and `definition` (location of the callable's `definition.span`); unknown values are null |
| `operation` | object | `deriveDescriptorOperation(use)` keys `kind`, `api_model_id`, `name`, `contract_id`, `context`, `sha256`, plus `location` of `sink.span` |
| `evidence` | array | up to 128 `{ "role", "kind", "dependency_index", "location" }` in §4.7 order; `dependency_index` is an integer or null |
| `evidence_omitted` | integer | entries after the first 128 |
| `claim` | object | the 06 `Item.Claim` keys, plus `operands` from `deriveDescriptorOperands(use)` (`dependency_index`, `roles`) |
| `blockers` | array | for each 06 `Item.Blockers` entry: `ledger`, `index`, `kind`, `detail` and `at` (location or null) of the gap `claimGap` resolves |
| `holds` | array | every 06 hold whose subject is this `work_id` or a row ID in this claim's `coverage_row_ids`, ascending by subject then reason; each `{ "subject", "reason", "triggers" }` (§4.6) |
| `judgment` | object or null | §4.5; null when `judgment_ledger` is `absent` |
| `group` | object | `represented_by`: the representative's `work_id` when `grouped_into` is set, else null; `members`: for a representative, one `{ "work_id", "finding_id", "entry_id", "caller_definition", "status" }` per Use ID in `grouped_use_ids`, ascending by `work_id`; else `[]` |
| `linked` | array | for each `Item.LinkedFindingIDs`: `{ "work_id", "finding_id", "kind", "status" }`, ascending by `work_id` |
| `same_operation` | array | every other item whose use's `sink.span` has the same `file`, `start_byte` and `end_byte`, self excluded, folded members and linked items included; each `{ "work_id", "finding_id", "entry_id", "caller_definition", "kind", "status", "same_group", "linked" }`; ascending by `work_id`, first 64 kept |
| `same_operation_omitted` | integer | entries after the first 64 |

A **location** is `{ "path": string, "file_id": string, "start_line": int, "end_line": int, "sha256": string or null }`
where `path` is the saved `span.file`, `file_id` is the 06 `coordinate(span).FileID`, and `sha256` is the saved
evidence digest when it is 64 lowercase hex, else null. A span with an empty `file` gives a null location.

In `same_operation`, `same_group` is true when the two items have the same representative (one is the other's
representative, or both are folded into the same one), and `linked` is true when the other item's Finding ID is in
this item's `linked_finding_ids`. `caller_definition` is the location of the other item's callable definition.
`same_operation` uses the same span comparison that `eligibleFold` uses; it lists only callers that have a use in
this report. Callers without a use are the subject of [04](04-callers-and-siblings.md).

### 4.4 Finding prose

Decode the prose in a packet-only struct, never by adding fields to `scanFinding`, so `scan-inspect` acceptance does
not change. `loadCapture` gains a variant `loadCaptureForPacket(path, b)` that also decodes, from the same validated
findings bytes, a map from Finding ID to:

```go
type packetProse struct {
	TypeIDs         json.RawMessage `json:"type_ids"`
	Title           json.RawMessage `json:"title"`
	Summary         json.RawMessage `json:"summary"`
	Validation      json.RawMessage `json:"input_validation"`
	Protection      json.RawMessage `json:"use_protection"`
	Uncertainty     json.RawMessage `json:"uncertainty"`
	Recommendations json.RawMessage `json:"recommendations"`
}
```

Each field is converted on its own: a string (or array of strings for `type_ids` and `actions`) when the raw value has
that type, otherwise null. `finding` is `{ "title", "summary", "input_validation", "use_protection", "uncertainty",
"recommendation": { "title", "actions", "example_status", "illustrative_example" } }`; `recommendation` is null when
`recommendations` is absent or not an object.

### 4.5 Judgment

`judgment` is the `intakeJudgments` row for this `use_id`, byte-identical in its keys to the `--evidence` row
(`use_id`, `api_model_id`, `outcome`, `execution_complete`, `reason`, `gate`, `reused_from`, `requests`,
`transport_attempts`, `retries`), plus:

- `assessed`: true when `outcome` is `completed`, or `reused` (validation requires a completed origin); false for
  `skipped`, `not_run` and `failed`. `execution_complete` stays a separate field, so a partial judgment is assessed
  and carries `execution_complete: false`, matching the installed triage rule.
- `meaning`: the table D sentence for (`outcome`, `reason`), or for a partial judgment the partial sentence; null for a
  complete judgment.
- `to_verify`: the saved-findings judgment-reason cell for `reason`; null when `reason` is null (completed and reused
  rows, including partial ones).

### 4.6 Hold triggers and fixed texts

`claimHoldTriggers(c capture, claim scanClaim, measured map[string]bool) []HoldTrigger` returns the triggers below.
The 06 loop in `inspect` is changed to emit its per-work-ID `coverage_incomplete` hold exactly when this function
returns at least one trigger; the function calls `measuredCoverageRow` and the pieces of `claimEvidenceIncomplete`
without changing either. `claimCoverageReasons` and every comparison path stay unchanged.

```go
type HoldTrigger struct {
	Trigger  string   `json:"trigger"`
	RowID    *string  `json:"row_id"`
	State    *string  `json:"state"`
	CheckID  *string  `json:"check_id"`
	Failed   []string `json:"failed"`  // row predicates that failed, table A order
	Reasons  []string `json:"reasons"` // saved row reasons, ascending
	Kind     *string  `json:"kind"`    // gap kind for claim triggers
	Ref      *Blocker  `json:"ref"`     // ledger reference for gap triggers
	Detail   *string   `json:"detail"`  // saved gap detail for gap triggers
	At       *location `json:"at"`      // saved gap location for gap triggers (a 01 location)
	Meaning  string    `json:"meaning"`
	ToVerify []string  `json:"to_verify"` // table B texts for the row reasons, or [] for claim triggers
}
```

`failed`, `reasons` and `to_verify` encode as `[]` when empty, never null. Pointer fields that do not apply are null.

Triggers, in this order: `coverage_missing` (claim has no row), `row_unmeasured` (one per row failing
`measuredCoverageRow`, ascending by row ID), `active_blocker` (one per claim blocker), `unclassified_gap` (one per
unclassified gap), `judged_limit_unresolved` (one per judged limit without a resolved counterpart). A `row:` hold's
`triggers` is that row's single `row_unmeasured` trigger, for both `coverage_incomplete` and `caller_excluded`.

**Table A — row predicates** (`failed` values) and meanings, all describing `measuredCoverageRow`:

| `failed` value | Holds when |
| --- | --- |
| `not_complete` | `complete` is false |
| `no_check_id` | `check_id` is null |
| `no_entry_id` | `entry_id` is null |
| `no_invocation_id` | `invocation_context_id` is null |
| `state:<state>` | `state` is not `observed` or `checked_zero` |

`row_unmeasured.meaning` is "The intake and comparison count a coverage row as measured only when it is complete, records a check ID,
an entry and an invocation, and has state observed or checked_zero. This row fails: FAILED." with FAILED the
comma-joined `failed` values.

**Table B — saved row reasons.** `to_verify` quotes the
[saved-findings row table](../../../../docs/scan/findings-schema.md#coverage-and-judgment-evidence) cell for the
reason; the table has an entry for each of the ten reasons `check_completion_unrecorded`,
`coverage_completion_unrecorded`, `selector_unmatched`, `entry_excluded`, `runner_unsupported`, `check_failed`,
`dispatch_unresolved`, `operation_unresolved`, `component_unrecorded`, `check_id_redacted`. A reason outside the ten
contributes no text.

**Claim trigger meanings:**

| Trigger | `meaning` |
| --- | --- |
| `coverage_missing` | "The claim lists no coverage row." |
| `active_blocker` | "The claim has an active blocker: KIND." |
| `unclassified_gap` | "The claim lists an unclassified gap: KIND." |
| `judged_limit_unresolved` | "A judged limit of this claim has no matching resolved gap: KIND." |

For the three gap triggers, `Ref` names the saved ledger and index, and `Detail` and `At` hold the gap's saved
`detail` and `at` as resolved by `claimGap` (null when the saved detail is empty or the span has no file).

**Table C — capture-level `to_verify` texts**, recast from the Agent guide's exit section: `pin_mismatch` "Compare
independently retained pins."; `unbound_tree` "Establish the clean immutable source."; `inputs_changed` "Reacquire
authorized inputs."; `scope_unknown` "Recover the approved selection."; `profile_incomplete` "Obtain a full
coverage-profile run."; `manifest_missing` "The bundle has no run manifest; coverage and judgment records are
unavailable."

**Table D — judgment meanings** (literal descriptions of the validated row). The judgment's `to_verify` is defined in
§4.5:

| Outcome, reason | `meaning` |
| --- | --- |
| `skipped`, `family_filter` | "The run's family selection excluded this use; no request was sent." |
| `skipped`, `evidence_gate` | "The scheduler settled this use at its evidence gate; no request was sent." |
| `skipped`, `observation_only` | "The use is an observation the scheduler does not send for assessment." |
| `skipped`, `request_cap` | "The use limit was reached before this use (available A, required R use slots)." |
| `skipped`, `request_preflight` | "The request for this use failed the BASIS preflight (available A, required R)." |
| `not_run`, `judge_disabled` | "Judgment was disabled for this run." |
| `not_run`, `judge_stopped` | "The run's judgment stopped before this use." |
| `not_run`, `not_reached` | "No request was sent for this use, and the run records no gate, failure or stop for it." |
| `failed`, `assessment_failed` | "The assessment for this use is recorded as failed; no completed result was saved." |
| `completed` or `reused`, `execution_complete: false` | "The assessment completed, but a split group or follow-up of this use or its reuse origin did not complete." |

A, R and BASIS are the saved `gate.available`, `gate.required` and `gate.basis`.

### 4.7 Evidence order

Sink; then per dependency in index order its `source` and its `transfers` in saved order; then `context` in saved
order; then each `completeness.evidence` role in bytewise role order with its items in saved order. Roles: `sink`,
`dependency_source`, `dependency_transfer`, `context`, `completeness:<role>`. An entry equal in role, kind, path,
start byte and end byte to an earlier one is skipped. The first 128 remaining entries are kept.

### 4.8 Without a manifest

`binding` is `inspection`, the capture-level hold `manifest_missing` is present, `judgment_ledger` is `absent`,
`unassessed` and every `judgment` are null, and packet `holds` are `[]`. `entry`, `operation` and `claim.operands` are
derived from the use as stated, so they exist with or without a manifest.

### 4.9 Composition with `scan-locate`

After an edit changes an entry ID, run `scan-locate`, read `current_entry_id`, and request a packet over the current
capture with `entry_ids`. The original work ID stays with the original capture; work IDs in the current packet belong to
the current capture.

### 4.10 Installed guidance

In `sources.md`, section "Select work from Scan evidence", replace the sentence beginning "Give the implementer only
the original `work_id`" with: give the implementer the `scan-packet` output for the selected work IDs, the applicable
project rules and ordinary behavior tests; the packet is the scanner hand-off and adds no work. Add: a hold's
`to_verify` text names evidence for the operator to obtain and is not proof; `same_operation` lists only callers the
saved report has a use for. Keep the isolation paragraph and the whole "Triage investigation items" section unchanged,
including "Run `scan-inspect --evidence`" and "Triage needs that row".

## 5. Scope and review shape

**Allowed directories:** `agent/internal/codescan/`, `agent/cli/`, `agent/assets/remediate/references/`,
`agent/install/`, `docs/agent/`. One draft PR `agent-scan-packet` to `stage`.

| File | New or modified | Reason |
| --- | --- | --- |
| `agent/cli/testdata/scan-inspect/before.inspect.json`, `before.evidence.json`, `after.inspect.json`, `after.evidence.json`, `before.bound.json` | new, first commit | Golden `scan-inspect` outputs from the parent commit |
| `agent/cli/scan_golden_test.go` | new, first commit | `TestScanInspectGolden` with an `-update` flag |
| `agent/internal/codescan/packet.go` | new | `RunPacket`, `packetRequest`, selection, assembly, encoding |
| `agent/internal/codescan/packet_prose.go` | new | `packetProse`, `loadCaptureForPacket` |
| `agent/internal/codescan/packet_locations.go` | new | Locations, evidence order, caps |
| `agent/internal/codescan/hold_reasons.go` | new | `HoldTrigger`, `claimHoldTriggers`, tables A to D |
| `agent/internal/codescan/intake.go` | modified | Hold loop calls `claimHoldTriggers`; `loadCaptureForPacket` hook |
| `agent/internal/codescan/packet_test.go`, `hold_reasons_test.go` | new | Unit tables |
| `agent/cli/cli.go` | modified | Usage line and dispatch |
| `agent/cli/scan_packet_test.go` | new | CLI acceptance |
| `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json` | new | Request and response schema |
| `docs/agent/code-scan-evidence.md` | modified | Section "Hand one item to an implementer" after "Navigate and query privately"; `scan-packet` column in the exit table |
| `docs/agent/how-it-works.md` | modified | Add `scan-packet` to the read-only command list |
| `agent/assets/remediate/references/sources.md` | modified | §4.10 |
| `agent/install/source_navigation_test.go` | modified | Both installed copies name `scan-packet` |

**Non-goals.** Scanner changes; new facts; changes to `scan-inspect`, `scan-compare`, `scan-verify` or `scan-locate`
output; packets for carried-forward origins; source excerpts; per-kind remediation advice for blockers.

**Risks.** The prose surfaces finding text; invariant 4 covers it. The hold-loop refactor touches 06; the golden files
catch any byte change.

## 6. Decisions

**D-1. A new read-only subcommand, not a `scan-inspect` flag.**
**Why.** The intake is the stable, path-free work list whose bytes other readers and tests pin; the packet carries
paths and prose by design and needs its own schema.

**D-2. One predicate for intake holds and packet triggers.**
**Why.** A packet explanation that disagreed with the intake hold would mislead; extracting the intake predicate keeps
them identical without touching comparison.

**D-3. Explanations describe saved fields; recovery text is quoted from the published tables.**
**Why.** Literal truth: the spec writes every sentence, so the implementer invents none, and nothing predicts a scan.

**D-4. `same_operation` from saved spans.**
**Why.** It answers part of the shared-helper problem today at no scanner cost, with the same comparison folds use.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). Phase 0 and phase 2 need `[opus]`;
phases 1 and 3 may go to `[sonnet]`. Slice-specific halts: a golden file changes; a bound golden output contains a
temporary path (then keep only inspect goldens and ask); the command needs to open any file other than the request and
the pair.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | For both items of `reference/before`, the packet's `entry`, `caller`, `operation`, locations, `finding` prose and `claim` equal values read from `findings.json` and `scan-run.json` with `encoding/json` by an independent helper; `group` and `same_operation` name the other caller with `same_group: true` | `TestScanPacketFields` |
| AC-2 | Selection: one and two sorted `work_ids`; `entry_ids` including a folded member; an entry with no items listed in `entries_without_items`; unknown work ID, unknown entry ID, unsorted, duplicate, both keys, neither key, 257 values, and an `entry_ids` selection over 256 items each exit 1 with the stated message and empty stdout | `TestScanPacketSelection` |
| AC-3 | For each `editIntakeClaimCoverage` case (`blocker`, `unclassified`, `unresolved limit`, `resolved limit`, `unmeasured row only`, `measured control`) the packet holds equal the 06 holds for that work ID and its rows, and the triggers are exactly: `active_blocker`; `unclassified_gap`; `row_unmeasured` with `failed: ["not_complete"]` plus `judged_limit_unresolved`; `row_unmeasured` only; `row_unmeasured` only; none. `coverage_missing` and each table A value are covered by a unit table on `claimHoldTriggers` | `TestScanPacketHoldTriggers`, `TestClaimHoldTriggers` |
| AC-4 | `scan-inspect` default and `--evidence` stdout equal the golden files committed from the parent commit | `TestScanInspectGolden` |
| AC-5 | Isolation: a bundle directory that also holds a file named like each cited source path containing a marker string yields identical packet bytes with and without those files, and the marker never appears; no packet contains `root`, evidence `text` or `model_text`; a pair with an absolute or `..` span path exits 1 | `TestScanPacketIsolation` |
| AC-6 | Caps: 128 and 129 evidence entries; 64 and 65 same-site items; response limit exceeded gives exit 1 `size_limit` | `TestScanPacketLimits` (unit, with constructed captures) |
| AC-7 | Judgment: for each table D row, `assessed`, `meaning` and `to_verify` are as stated; the row keys equal the `--evidence` row; `unassessed` counts over the capture; no manifest gives the §4.8 shape | `TestPacketJudgment`, `TestScanPacketWithoutManifest` |
| AC-8 | Every table B row reason and table D reason appears in `docs/scan/findings-schema.md`, and each quoted table B and judgment `to_verify` text equals the document cell; every table C key appears in `docs/agent/code-scan-evidence.md` | `TestHoldTextsMatchDocs` |
| AC-9 | Request and response validate against the schema file; shared positive and negative vectors | `TestScanPacketSchema` |
| AC-10 | Both installed copies name `scan-packet` in the selection section; existing triage tests pass unchanged | `TestInstallSourceNavigation`, `TestInstallInvestigationTriageEligibility` |
| AC-11 | Gates in the README pass | Run log |

## 9. Test strategy

Reference data: `scan/testdata/remediation/shared-helper/reference/{before,after}` through `scanReference`, and bound
captures through `scanFixtureBinding`; manifest edits through `editIntakeClaimCoverage` and `writeScanPair`. Golden
outputs are generated by `TestScanInspectGolden -update` on the parent commit and committed before any production
change. AC-1 uses an independent `encoding/json` reader so a shared bug cannot pass both sides. AC-6 and AC-7 are unit
tables in `agent/internal/codescan`, because the fixtures have only completed judgments and two items. Omitted: one CLI
test per entry kind; the entry projection is the existing `deriveDescriptorEntry`, already covered.

## 10. TDD entry point and execution sequence

1. **Phase 0** — golden files and `TestScanInspectGolden` on the parent commit; commit alone.
2. **Phase 1** — first failing test `TestScanPacketFields`. Request, selection, prose decoding, packet assembly, CLI
   wiring. AC-1, AC-2, AC-4.
3. **Phase 2** — `hold_reasons.go`, hold-loop refactor, judgment view. AC-3, AC-7, AC-8.
4. **Phase 3** — locations, caps, isolation, schema, docs, installed guidance. AC-5, AC-6, AC-9, AC-10.

```go
const packetSchema = "zazzles.agent.scan-packet/v1"
const maxPacketItems = 256
const maxPacketEvidence = 128
const maxSameOperation = 64

type location struct {
	Path      string  `json:"path"`
	FileID    string  `json:"file_id"`
	StartLine int     `json:"start_line"`
	EndLine   int     `json:"end_line"`
	SHA256    *string `json:"sha256"`
}

type packetRequest struct {
	Schema   string          `json:"schema"`
	Capture  json.RawMessage `json:"capture"`
	WorkIDs  []string        `json:"work_ids,omitempty"`
	EntryIDs []string        `json:"entry_ids,omitempty"`
}

func RunPacket(path string, out io.Writer) (int, error) // exit 0, 1, 2 as §4.2 and 06
func buildPackets(c capture, prose map[string]packetProse, sel []Item, b *budget) ([]packet, error)
func claimHoldTriggers(c capture, claim scanClaim, measured map[string]bool) []HoldTrigger
func judgmentView(row *intakeJudgment) *packetJudgment
```

Exit codes: 0 for `inspection` or `bound`; 2 for `held` (packets are still returned); 1 for invalid input or limits.

## 11. Definition of done

- [ ] Required reading done; standards index re-checked against §5.
- [ ] Phase 0 committed before production edits; AC-1 to AC-11 verified (`go test ./agent/... -count=1`, `-race` on
  `agent/internal/codescan` and `agent/cli`).
- [ ] `git diff "$(git merge-base stage HEAD)" --stat` lists only §5 files; run-log section complete; independent
  `[opus]` review PASS per AC.

## 12. Open questions

Resolved 2026-12-14 as lead defaults under the owner's direction (the owner may revisit): the packet includes the
scanner-authored prose and repository-relative paths, and is private like `findings.json`.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "01 packet". Append-only, per the README.

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, then .zazz/specifications/scan/remediation-evidence/README.md and
01-work-item-packet.md. Act as [opus] lead for branch agent-scan-packet. Load spec-driven and doc-check.
Commit phase 0 (golden scan-inspect outputs) before any production change. Then start with TestScanPacketFields
failing and run phases 1 to 3. Use only the texts in sections 4.6 and 4.10. Delegate phases 1 and 3 only, to [sonnet]
agents with explicit models; report an agent/role/model table. Append evidence to
.zazz/ephemeral/remediation-evidence-run-log.md. Prepare a draft PR to stage.
Independent review: an [opus] reviewer reads this spec and the diff without editing and returns PASS or FAIL per AC.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Removed the withheld-path rule (the loader rejects unsafe paths); `path_base`
reflects binding only; all hold and judgment texts written here, describing saved fields or quoting the published
tables, with no predictions; prose decoded in a packet-only struct; golden `scan-inspect` outputs committed first;
over-cap selection fails with `size_limit`; capped-list order stated; behaviour without a manifest stated; hold
predicate extracted from intake only; judgment row built by `intakeJudgments` and merged with the assessment view;
triage text kept. Retest scope: all ACs.

2026-12-14 · Confirmation review r2 · §4.6: a `row:` hold has one `row_unmeasured` trigger for both reasons; `Detail`
and `At` added to `HoldTrigger`; empty lists encode as `[]`. Table D: the `failed` and `not_reached` sentences now
describe only the saved row; judgment `to_verify` defined in §4.5. §4.1: `entry_ids` rule, `strictJSON` on the whole
request, existing messages kept for file and nested-capture errors. Table C key renamed to `to_verify`; AC-8 relaxed for
table C. Table A sentence names intake and comparison.

2026-12-14 · Independent implementation review (Opus), PASS at `4edefe46` · Seven optional notes. A test now asserts
blocker `detail` and `at`. The guide states that row reasons sharing one text list it once, that claim triggers carry no
`to_verify`, that `operation.name` can name the input acquisition of an SQL use, and that the intake can hold a row for
the same caller that the claim does not cite. Listing those rows in the packet is a possible follow-up.
