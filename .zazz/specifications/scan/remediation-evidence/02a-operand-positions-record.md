# 02a — Operand positions: record, claim roles and comparison

Parent: [Remediation evidence](README.md). Builds on
[04 claim identity](../remediation-reporting/04-coverage-and-claims.md#identity-rules) and
[07 matching rules](../remediation-reporting/07-revision-comparison.md#matching-and-outcome-rules).
Presentation, packet field and guidance are in [02b](02b-operand-positions-presentation.md).
Branch `scan-operand-positions`, base `stage`. Recommendation: **1.0.0 release** — the agent cannot pick a repair
without knowing where the request value lands, and the scanner change, the Agent reader and the comparison rule must
ship together or existing baselines stop relating to new rescans.

## 1. Capability

For each request-derived dependency of a JS/TS native MongoDB use, Code Scan records where the value lands: the
argument slot (`filter`, `update`, `document`, `pipeline`, `field`, `options`) and the position inside it (field value,
operator operand, key, whole argument, expression, code text, pattern). For single-context rendering uses it records
the output context. For SQL, command, path and the other families that already have slots it projects them. The record
is saved as `uses[].operand_positions`. New claim roles come only from that saved record, so `operand_unrecorded`
disappears where every dependency is located. The unchanged-identity rule of comparison is widened by exactly one
case so that a baseline from the earlier scanner still relates to a rescan of the same tree. Nothing is sent to the
decision model.

## 2. Required reading

- [04 identity rules](../remediation-reporting/04-coverage-and-claims.md#identity-rules); the
  [claim unknown table](../../../../docs/scan/findings-schema.md#coverage-and-judgment-evidence).
- [07 matching rules](../remediation-reporting/07-revision-comparison.md#matching-and-outcome-rules), steps 1 and 2.
- [Database injection guide](../../../../docs/scan/analysis/database-injection.md),
  [calibration](../../../../docs/scan/analysis/calibration.md#regression-pairs),
  [evidence wire versions](../../../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments).
- Scanner code: `scan/internal/analysis/claims.go` (`claimOperands`, `claimDescriptor` unknowns, the saved-claims
  check), `analysis.go` (`Dependency`, `CandidateUse`), `run.go` (`SafeInputLabel`), `saved.go`
  (`savedClaimEndpoint`), `saved_evidence.go`; `scan/internal/langjs/analysis.go` (the calls to
  `linkOwnAPIOrigins` and `linkCrossTierXSS`), `xss_cross_tier.go` (`remapDependencies`),
  `document_operand_facts.go` (`expressionStages`, `updateMethods`, the literal-argument walk in
  `expressionPositions`), `document_operand_shapes.go` (`unchanged`), `checks.go` (the `storeContract` branch);
  `scan/internal/judge/bundle.go` (`wireBundle` builds requests field by field); `scan/internal/parse/entry_context.go`
  (Use ID inputs); `scan/cli/analysis.go` (`reportpkg.Enrich` and `analysis.DescribeClaims` call sites).
- Agent code: `agent/internal/codescan/wire_scan.go` (`scanUse`), `wire_descriptor.go`
  (`deriveDescriptorOperands`, `matchesClaimDescriptor`), `wire_manifest.go` (descriptor check),
  `comparison_graph.go` (`sameSnapshotContext`, `fingerprint`), `relationships.go` (`mappingCompatible`),
  `match.go`, `comparison_outcome.go` (`successorOutcome`), `history_predecessor.go`.
- Standards: as in [01](01-work-item-packet.md#2-required-reading).

## 3. Invariants

1. **Reported, not sent.** `operand_positions` is a top-level use field. No request builder reads it; it is outside
   the Use ID inputs. Request bytes, digests and Use IDs are unchanged.
2. **Located by span only.** A position is located only by span containment of a saved transfer or source of the
   dependency (§4.3). Never by identifier name.
3. **Slot is identity, position is not.** Only `slot` can become a claim role.
4. **New roles only from the saved record.** Existing role derivation for SQL, command, path, outbound, pollution,
   code, redirect, upload and deserialization is unchanged; new roles come only from saved entries with `read`
   `literal_argument` or `xss_context`. A report without the field derives exactly today's roles, so old pairs keep
   validating.
5. **Dual reader in one PR.** Scanner, Agent reader and the comparison rule land together.

## 4. Semantics

### 4.1 Record

```json
"operand_positions": [
  { "dependency": 0, "slot": "filter", "position": "operator_value", "key_path": ["status", "$eq"],
    "at": { "kind": "dependency_transfer", "text": "…", "span": {}, "sha256": "…" },
    "read": "literal_argument", "reason": null }
]
```

| Key | Type | Rule |
| --- | --- | --- |
| `dependency` | integer | index into `dependencies`, in range |
| `slot` | string or null | from the closed slot vocabulary (§4.2); null only with `position: "unknown"` and `reason: "slot_unknown"` |
| `position` | string | from the closed position vocabulary (§4.2) |
| `key_path` | array of string or null | literal keys from the argument root to the value, at most 8 segments of at most 64 bytes; computed key `[computed]`; array index as decimal; null for projected and context entries |
| `at` | evidence | the dependency's source or one of its transfers, byte-identical to the saved one (§4.3) |
| `read` | string | `literal_argument`, `xss_context` or `existing_fact` |
| `reason` | string or null | non-null only when `position` is `unknown`: `argument_not_literal`, `walk_limit`, `slot_unknown` |

Several entries per dependency are allowed. Entries are ordered by `dependency`, then `at.span.start_byte`,
`at.span.end_byte`, `slot`, `position`.

### 4.2 Vocabularies (stated once)

The slot and position lists are enums in `docs/scan/schema/zazzles.scan.findings.v4.schema.json` under
`$defs.operandPosition`. The scanner (`scan/internal/analysis/operand_positions.go`) and the Agent
(`agent/internal/codescan/wire_operand_positions.go`) each declare them as Go slices, and
`TestOperandVocabularySchemaParity` in each package asserts its slices equal the schema enums.

- **Slots, `read: literal_argument`:** `filter`, `update`, `document`, `pipeline`, `field`, `options`.
- **Slots, `read: xss_context`:** the single output contexts the XSS adapters emit, excluding `mixed` and `unknown`.
  Phase 1 enumerates them from the adapters (at drafting the code shows `html_text`, `html_attribute`,
  `unquoted_attribute`, `url`, `script`); a test fails when an adapter emits a value not in the list.
- **Slots, `read: existing_fact`:** exactly the values `claimOperands` adds today that pass `SafeInputLabel`
  (`Dependency.SinkSlot`, `CommandPath.Operand`, `PathFlow.Operand`, the code, redirect, upload, deserialization,
  outbound and pollution path operands, `XSSPath.OutputContext`). The schema validates their shape only
  (`SafeInputLabel`); saved validation recomputes them from the facts and requires equality. `argument:*` is not a
  safe label and gets no entry, as today it gets no role.
- **Positions:** `whole`, `field_value`, `operator_value`, `keys_and_values`, `key`, `expression`, `literal`,
  `code_text`, `pattern`, `field_name`, `unknown` for document slots; for `xss_context` and `existing_fact` entries the
  position equals the slot.

### 4.3 Document walk (phase A: native MongoDB, literal arguments)

Applies to uses with contract `mongodb-document-query-v1`. Run once, as `s.documentOperandPositions(out)` in
`scan/internal/langjs/analysis.go` immediately after `s.linkCrossTierXSS(out)`, so every dependency rewrite in langjs
has happened. `remapDependencies` also remaps `OperandPositions[].Dependency`.

Argument slots by method (method from the call's member name):

| Methods | Slot by argument index |
| --- | --- |
| `find`, `findOne`, `countDocuments`, `count`, `deleteOne`, `deleteMany`, `remove`, `findOneAndDelete` | 0 → `filter` |
| `updateOne`, `updateMany`, `update`, `findOneAndUpdate` | 0 → `filter`, 1 → `update` |
| `replaceOne`, `findOneAndReplace` | 0 → `filter`, 1 → `document` |
| `insertOne` | 0 → `document`; `insertMany`: 0 → `document` |
| `aggregate` | 0 → `pipeline` |
| `distinct` | 0 → `field`, 1 → `filter` |
| every listed method | the argument after the last listed one, when it is an object literal → `options` |

**Occurrences.** For each dependency, the occurrences are its source and transfers whose span lies inside the call's
argument list. For each argument, keep the innermost occurrence. A dependency with no occurrence inside the argument
list gets one entry with `slot: null`, `position: unknown`, `reason: slot_unknown`.

**Position.** Walk the argument's syntax from its root to the occurrence node (the node whose byte range equals the
occurrence span). The first rule that holds, by the nearest enclosing construct:

| Position | Rule |
| --- | --- |
| `whole` | the occurrence is the whole argument and is the source or a transfer that `unchanged` accepts |
| `unknown`, `argument_not_literal` | the occurrence is the whole argument otherwise (for example an identifier bound to an object built elsewhere) |
| `code_text` | under `$where`, `$function.body` or `$accumulator` |
| `literal` | under `$literal` |
| `expression` | under `$expr`, or in an `expressionStages` stage of an `aggregate` pipeline or of an update whose argument 1 is an array |
| `pattern` | under `$regex`, or the argument of a `RegExp` constructor whose result is placed in the argument |
| `key` | a computed key |
| `keys_and_values` | a spread element, or the operand of an update operator in a non-pipeline update (`$set`, `$setOnInsert`, `$inc`, `$push`, `$addToSet`, `$unset`, `$rename`, `$min`, `$max`, `$mul`, `$pull`) |
| `operator_value` | the operand of `$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte`, `$in`, `$nin`, `$all`, `$size` |
| `field_value` | the value of a literal key with only `$and`, `$or` or `$nor` arrays above it |
| `field_name` | the whole `field` argument |
| `unknown`, `walk_limit` | depth over 12 or more than 256 nodes visited |

If any occurrence of a dependency would get `slot: null`, the walk emits only the single null-slot entry for that
dependency. Reading local objects and helper parameters (the document scope 1 reader) is a later phase; until then such
values are `unknown` with `argument_not_literal`.

### 4.4 Projection and XSS context

`analysis.ProjectOperandPositions(report)` runs in `scan/cli/analysis.go` immediately before `reportpkg.Enrich(report)`
and adds, for uses without document entries: one `existing_fact` entry per value `claimOperands` adds today, with `at`
the dependency's last transfer (or source); and, for an XSS use with no `XSSFacts.Paths` and a single listed output
context, one `xss_context` entry per dependency with that context. `analysis.ValidateOperandPositions(report)` runs
right after; a failure is an internal error (exit 1), because it means a dependency was rewritten after the walk.

### 4.5 Claim roles and validation

- Scanner `claimOperands` and Agent `deriveDescriptorOperands` keep their current derivation and add, for each
  dependency, the `slot` of every saved entry with `read` `literal_argument` or `xss_context` and a non-null slot.
- Saved validation (both readers): dependency in range; values in the vocabularies; `reason` non-null exactly when
  `position` is `unknown`; `at` equal to the source or a transfer of that dependency; `existing_fact` entries equal to
  the recomputed projection; ordering as §4.1. `operand_positions` is not a family payload for `savedClaimEndpoint`.
- A changed slot changes the descriptor, so the manifest descriptor check fails (exit 1). An out-of-vocabulary value
  fails as `invalid_schema`.

### 4.6 Comparison rule (lead default, 2026-12-14)

Under the owner's direction, and open to the owner's revision: `sameSnapshotContext` in
`agent/internal/codescan/comparison_graph.go` replaces `a.roles == z.roles` with `operandRolesUnchanged(a, z)`, which
holds when both descriptors list the same number of operands and, for each dependency index, the role sets are equal
or exactly one of them is empty. The descriptors' `unknowns` may then differ only by `operand_unrecorded`. All other
conditions of `sameSnapshotContext` and `unchangedInputs` (equal Finding, Use, entry, invocation and dispatch IDs; equal
cited input digests) still apply. The rule never applies when both sides recorded a role set for a dependency and the
sets differ. Effect: a baseline from the earlier scanner and a rescan of the same tree by this scanner relate as
`matched` with basis `snapshot`, and the row keeps the existing `scanner_changed` hold.

Also decided: this series adds no reviewed role transition. A repair that moves a value to another slot leaves the
original `missing` and inventories the candidate as `new`; `mappingCompatible` keeps rejecting a reviewed edge between
different roles (the SQL text and parameter transition stays the only one).

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/langjs/`, `scan/internal/judge/` (tests only),
`scan/cli/`, `scan/testdata/remediation/`, `agent/internal/codescan/`, `docs/scan/`. One draft PR.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/operand_positions.go` | new | `OperandPosition`, vocabularies, `ProjectOperandPositions`, `ValidateOperandPositions` |
| `scan/internal/analysis/analysis.go` | modified | `CandidateUse.OperandPositions`, JSON `operand_positions`, omitted when nil |
| `scan/internal/analysis/claims.go`, `saved_evidence.go` | modified | Roles from saved entries; saved validation |
| `scan/internal/langjs/document_operand_positions.go` | new | §4.3 |
| `scan/internal/langjs/document_operand_facts.go` | modified | Share the literal-argument walk; fact output byte-identical |
| `scan/internal/langjs/analysis.go`, `xss_cross_tier.go` | modified | Call site; remap |
| `scan/cli/analysis.go` | modified | Projection and validation call sites |
| `scan/internal/analysis/operand_positions_test.go`, `scan/internal/langjs/document_operand_positions_test.go`, `scan/internal/judge/document_operation_test.go`, `scan/internal/analysis/claims_test.go` | new, modified | Scanner tests |
| `scan/cli/operand_role_fixture_test.go` | new | Generates the comparison fixture under `-update` |
| `scan/testdata/remediation/operand-roles/` | new | `README.md`, `SHA256SUMS`, `materialize.sh`, source snapshots and `reference/` pairs, laid out like `shared-helper` |
| `agent/internal/codescan/wire_scan.go` | modified | `scanUse.OperandPositions` |
| `agent/internal/codescan/wire_operand_positions.go` | new | Vocabularies and validation |
| `agent/internal/codescan/wire_descriptor.go`, `comparison_graph.go` | modified | Roles; §4.6 |
| `agent/internal/codescan/descriptor_test.go`, `comparison_unchanged_test.go`, `match_test.go` | modified | Agent tests |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `docs/scan/analysis/database-injection.md` | modified | Enums, field table, analysis paragraph |

**Non-goals.** Presentation, packet and guidance (02b); sending positions to any model; any policy or status change;
the scope-1 local-object reader; Mongoose, Prisma and Sequelize filter objects; URL positions; Python and PHP;
reviewed role transitions.

**Risks.** Descriptors change for native MongoDB and single-context rendering claims; §4.6 keeps same-tree baselines
relatable. An older Agent rejects pairs from this scanner (descriptor check); they ship together. The shared walk must
leave `documentOperandFacts` output unchanged.

## 6. Decisions

**D-1. Slot in identity, position reported only.** **Why.** A repair changes the position (a field value becomes an
`$eq` operand); putting it in identity would turn ordinary repairs into `missing` plus `new`.

**D-2. New roles only from the saved record.** **Why.** A role derived from a field that old reports already contain
(`XSSFacts.OutputContext`) would make both readers reject every old pair.

**D-3. Span containment only.** **Why.** A role enters identity; a same-named variable must never be attributed.

**D-4. The comparison rule tolerates one-sided absence only.** **Why.** It keeps the existing same-tree bridge across
a scanner upgrade without letting two recorded, different roles match.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). `[opus]` throughout; the fixture
generation may go to `[sonnet]`. Halts: any request byte or Use ID changes; `documentOperandFacts` output changes; an
XSS adapter emits a context not in the list; `pairs.compatible` rejects an edge §4.6 accepts (report, do not widen
other checks).

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Positions and twins: `find({ k: v })` `field_value` vs `find({ k: { $eq: v } })` `operator_value`; `find(v)` `whole`; `find(f)` with `f` a local object `unknown`/`argument_not_literal` and slot `filter`; `find({ [v]: 1 })` `key`; `$where` string `code_text`; `$regex: v` and `new RegExp(v)` `pattern`; `$expr` `expression` vs `$literal` `literal`; `updateOne(f, { $set: v })` `keys_and_values` in `update`; `insertOne(v)` `whole` in `document`; `distinct(v)` `field_name`; `updateOne({ _id: v }, { $set: { owner: v } })` with occurrences in both arguments yields two entries when both are saved transfers | `TestDocumentOperandPositions` |
| AC-2 | Same-name twin: a helper parameter named like an unrelated handler variable is not attributed; renamed copies of AC-1 rows give the same result | `TestDocumentOperandPositions` |
| AC-3 | Projection: SQL, command (including `argument:*` with no entry), path and XSS per-path entries equal today's roles; single-context XSS uses gain their context role; no dependency rewrite after the walk breaks validation on the existing JS suite | `TestOperandPositionProjection` |
| AC-4 | `operand_unrecorded` is absent where every dependency has a role and present for a dependency with only a null-slot entry or no dependency | `TestClaimDescriptors` (new rows) |
| AC-5 | Request bytes and Use IDs equal those with `OperandPositions` cleared for every AC-1 and AC-3 record | `TestRequestIgnoresOperandPositions` |
| AC-6 | Validation, both readers: out-of-range dependency, unknown value (`invalid_schema`), changed slot (descriptor check), `at` not a transfer or source, wrong order, edited `existing_fact` entry; a report without the field derives today's roles and validates | `TestSavedOperandPositions`, `TestDescriptorOperandPositions` |
| AC-7 | Vocabulary parity with the schema enums in both packages | `TestOperandVocabularySchemaParity` |
| AC-8 | Comparison on `scan/testdata/remediation/operand-roles`: (a) the same tree captured without and with `operand_positions` (receipts with distinct scanner versions): relation `matched`, basis `snapshot`, hold `scanner_changed`, outcome from `successorOutcome` (`held` for the fixture's investigate item); (b) a capture where one dependency's recorded roles differ on both sides does not match by snapshot; (c) `find({ k: v })` repaired to `find({ k: { $eq: String(v) } })`: relation `moved`, basis `logical`; (d) the value moved from `filter` to `update`: original `missing`, candidate `new`, and a reviewed `moved` edge is rejected; (e) a removed `find` plus a new unrelated operation with a filter dependency on the same collection binding in the same handler: relation `moved`, and `candidate_resolved` when the new one is protected (a known property of the fingerprint, which has no method name for document operations); (f) two such operations on both sides: `ambiguous` | `TestOperandRoleComparison` |
| AC-9 | Gates in the README pass | Run log |

## 9. Test strategy

Synthetic JS fixtures with `operandRecord` (`document_operand_facts_test.go`) and `nextRepo` (`nextjs_test.go`). The
comparison fixture is generated by `scan/cli/operand_role_fixture_test.go -update` with judgment disabled and
committed with its Git materialization script, following `scan/testdata/remediation/shared-helper/README.md`.

## 10. TDD entry point and execution sequence

First failing test: `TestDocumentOperandPositions`, `field_value` vs `operator_value`.

1. Record, vocabularies, projection, validation, claim roles (scanner). AC-3 to AC-7.
2. Document walk and remap. AC-1, AC-2.
3. Agent reader and §4.6. AC-6 (Agent), AC-8 with the generated fixture.

```go
type OperandPosition struct {
	Dependency int       `json:"dependency"`
	Slot       *string   `json:"slot"`
	Position   string    `json:"position"`
	KeyPath    []string  `json:"key_path"`
	At         Evidence  `json:"at"`
	Read       string    `json:"read"`
	Reason     *string   `json:"reason"`
}
func ProjectOperandPositions(r *AnalysisReport)
func ValidateOperandPositions(r *AnalysisReport) error
func operandRolesUnchanged(a, z identity) bool // agent comparison_graph.go
```

## 11. Definition of done

- [ ] AC-1 to AC-9 verified (`go test ./scan/... ./agent/... -count=1`, `-race` on changed packages); scope diff
  matches §5; run log complete; independent `[opus]` review PASS.

## 12. Open questions

Resolved 2026-12-14 as lead defaults under the owner's direction (the owner may revisit): slot-only identity; rendering
context as a role, derived only from the saved record; §4.6 comparison rule; no new reviewed role transitions.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "02a operand positions".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, then .zazz/specifications/scan/remediation-evidence/README.md and
02a-operand-positions-record.md. Act as [opus] lead on branch scan-operand-positions. Load spec-driven, doc-check,
docs/scan/analysis/database-injection.md and calibration.md. Start with TestDocumentOperandPositions failing; run
phases 1 to 3. Never change a request byte or Use ID. Scanner, Agent reader and comparison rule land in one PR.
Report an agent/role/model table with explicit models. Append evidence to .zazz/ephemeral/remediation-evidence-run-log.md.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Split from the former 02. Several entries per dependency; new roles only from the
saved record; span containment only; a named final call point and remap; closed vocabularies in the schema with parity
tests; the comparison rule of §4.6 and its acceptance case; no new reviewed transitions; exact AC-8 outcomes including
the fingerprint property; scope 1 reader deferred.
