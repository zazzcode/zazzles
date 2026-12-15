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
| `reason` | string or null | non-null only when `position` is `unknown`: `argument_not_literal`, `walk_limit`, `slot_unknown`, `key_or_value_ambiguous` |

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

**Occurrences.** The JS flow engine records no transfer where an identifier is read (a reference returns the stored
value), none for an object literal, and one `expression` transfer spanning a whole `pair`. So an occurrence of a
dependency inside the call's argument list is either:

1. **Direct:** the dependency's source, or one of its transfers, whose span lies inside the argument list; or
2. **Bound reference:** an identifier, shorthand property identifier or spread operand inside the argument list that
   resolves lexically (through the module's binding index, never by comparing names) to a declaration whose node span
   equals a saved transfer of that dependency of kind `assignment`, `field_projection` or `parameter_binding`.

A dependency's occurrence is where its own chain enters the call. Follow the chain in order: the declaration that
carries the dependency into the arguments is the last `assignment`, `field_projection` or `parameter_binding` step
before its first read inside them. A bound reference counts only when it resolves to that carrying declaration;
references to an earlier declaration of the chain belong to the dependency that stops there. When the dependency
has a read inside the arguments, the reference must lie inside that first read. When it has none, a reference that
another dependency with the same chain up to the carrier reads inside its own read belongs to that dependency, so
in `const { email, name } = req.body; c.updateOne({ email }, { $set: { email, name } })` each `email` dependency has
the slot of its own read. A dependency left with no occurrence gets the single null-slot entry, never a guess. A name read as the object of a member access is never an occurrence: the flow records the member read as a
transfer of the dependency for that member, so `b.id` in the filter and `b.name` in the update give each dependency its
own slot, and a whole-object use such as `{ ...b }` or `doc: b` belongs only to the dependency for the object itself.

For each argument keep the innermost occurrence; a member read inside a longer member read of the same dependency is
dropped in favor of the longer one. A dependency with no occurrence in any argument gets one entry with
`slot: null`, `position: unknown`, `reason: slot_unknown`. If any occurrence of a dependency would get `slot: null`,
the walk emits only that single null-slot entry for the dependency.

**Position.** The occurrence node is the node whose byte range equals the occurrence span. When it is a `pair`, the
position is taken at the pair's value: walk to the value node with the pair's key appended to the key path. A pair with
a computed key gives `unknown`/`key_or_value_ambiguous`, unless the pair's value subtree holds no identifier or member
expression, in which case the request value is in the key and the position is `key`. Then the first rule that holds,
by the nearest enclosing construct:

| Position | Rule |
| --- | --- |
| `whole` | the occurrence is the whole argument and is the request value itself: a direct occurrence that is the source, or a bound reference whose declaration's initializer is not an object or array literal and whose transfers from the source to that declaration are only `field_projection`, `parameter_binding`, `await`, `return_value` or `assignment` of a non-container |
| `unknown`, `argument_not_literal` | the occurrence is the whole argument otherwise, for example an identifier bound to an object or array literal; the slot is still recorded |
| `code_text` | under `$where`, `$function.body` or `$accumulator` |
| `literal` | under `$literal` |
| `expression` | under `$expr`, or in an `expressionStages` stage of an `aggregate` pipeline or of an update whose argument 1 is an array |
| `pattern` | under `$regex`, or the argument of a `RegExp` constructor whose result is placed in the argument |
| `key` | a computed key (see the pair rule above) |
| `keys_and_values` | a spread element whose operand is the value itself (a spread of a literal object, also inside a choice such as `...(x && { k: x })`, adds its keys to the enclosing object: the spread step is dropped and the rest classified), or the operand of an update operator in a non-pipeline update (`$set`, `$setOnInsert`, `$inc`, `$push`, `$addToSet`, `$unset`, `$rename`, `$min`, `$max`, `$mul`, `$pull`) |
| `operator_value` | the operand of `$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte`, `$in`, `$nin`, `$all`, `$size` |
| `field_value` | the value of a literal key with only `$and`, `$or` or `$nor` arrays above it |
| `field_name` | the whole `field` argument and the request value itself (as for `whole`) |
| `unknown`, `walk_limit` | depth over 12 or more than 256 nodes visited |

Reading the contents of local objects and helper parameters (the document scope 1 reader) is a later phase; until then
a value inside such an object is `unknown` with `argument_not_literal`, with the slot recorded.

### 4.4 Projection and XSS context

`analysis.ProjectOperandPositions(report)` runs in `scan/cli/analysis.go` immediately before `reportpkg.Enrich(report)`,
called through the package variable `prepareOperandPositions` (§9),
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
| `scan/internal/langjs/document_operand_binding.go` | new | Lexical resolution of a reference to its declaration, and the write check, for §4.3 |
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
| AC-1 | Positions, each fixture a handler `(req, res) => { … }` with `const c = db.collection('items')` (inline = the request member expression in the argument; variable = a `const` bound before the call). Inline `c.find({ k: req.body.k })`: `filter`/`field_value`, key path `["k"]`. Variable `const { k } = req.body; c.find({ k })`: `filter`/`field_value`. Inline `c.find({ k: { $eq: req.body.k } })`: `operator_value`. Inline `c.find(req.body)` and variable `const q = req.body; c.find(q)`: `filter`/`whole`. Variable `const f = { k: req.body.k }; c.find(f)`: `filter`/`unknown`/`argument_not_literal`. Inline `c.find({ [req.query.f]: 1 })`: `key`. Variable `const w = req.body.w; c.find({ $where: "this.a == '" + w + "'" })`: `code_text`. Inline `c.find({ k: { $regex: req.query.q } })` and variable `const q = req.query.q; c.find({ k: new RegExp(q) })`: `pattern`. Inline `c.aggregate([{ $match: { $expr: { $eq: ['$k', req.body.k] } } }])`: `pipeline`/`expression`, and with `{ $literal: req.body.k }`: `literal`. Variable `const u = req.body; c.updateOne({ _id: 1 }, { $set: u })`: `update`/`keys_and_values`. Inline `c.insertOne(req.body)`: `document`/`whole`. Inline `c.distinct(req.query.f)`: `field`/`field_name`. Variable `const v = req.body.v; c.updateOne({ _id: v }, { $set: { owner: v } })`: two entries, `filter`/`field_value` and `update`/`field_value` | `TestDocumentOperandPositions` |
| AC-2 | Same-name twin: a handler variable `k` from the request and an inner-scope variable `k` bound to a constant, with the call using the inner `k`, gives no entry attributed to the request dependency (lexical resolution, not names); a computed-key pair whose value holds an identifier gives `key_or_value_ambiguous`; renamed copies of AC-1 rows give the same result | `TestDocumentOperandPositions` |
| AC-3 | Projection: SQL, command (including `argument:*` with no entry), path and XSS per-path entries equal today's roles; single-context XSS uses gain their context role; no dependency rewrite after the walk breaks validation on the existing JS suite | `TestOperandPositionProjection` |
| AC-4 | `operand_unrecorded` is absent where every dependency has a role and present for a dependency with only a null-slot entry or no dependency | `TestClaimDescriptors` (new rows) |
| AC-5 | Request bytes and Use IDs equal those with `OperandPositions` cleared for every AC-1 and AC-3 record | `TestRequestIgnoresOperandPositions` |
| AC-6 | Validation, both readers: out-of-range dependency, unknown value (`invalid_schema`), changed slot (descriptor check), `at` not a transfer or source, wrong order, edited `existing_fact` entry; a report without the field derives today's roles and validates | `TestSavedOperandPositions`, `TestDescriptorOperandPositions` |
| AC-7 | Vocabulary parity with the schema enums in both packages | `TestOperandVocabularySchemaParity` |
| AC-8 | Comparison on `scan/testdata/remediation/operand-roles`: (a) the same tree captured without and with `operand_positions` (receipts with distinct scanner versions): relation `matched`, basis `snapshot`, hold `scanner_changed`, outcome from `successorOutcome` (`held` for the fixture's investigate item); (b) a capture where one dependency's recorded roles differ on both sides does not match by snapshot; (c) `c.find({ k: req.body.k })` repaired to `c.find({ k: { $eq: String(req.body.k) } })`: relation `ambiguous` with the one repaired candidate through a `possible` edge, outcome `held` (see the note below); (d) the value moved from `filter` to `update`: original `missing`, candidate `new`, and a reviewed `moved` edge is rejected; (e) a removed `find` plus a new unrelated operation with a filter dependency on the same collection binding in the same handler: relation `ambiguous` with that one candidate through a `possible` edge (the weak edge, like the fingerprint, has no method name for document operations); outcome `held`; (f) two such operations on both sides: `ambiguous`; (g) two fields of one request object, one in the filter and one in the update: repairing only the update value leaves both dependencies' roles unchanged. Note on (c) and (e): JavaScript callables have no name in the saved report, so no JavaScript claim has a complete comparison identity: no logical edge forms, and `mappingCompatible` accepts no reviewed edge for one. An edited inline handler comes out `missing` plus `new`. This limit predates this slice | `TestOperandRoleComparison` |
| AC-9 | Gates in the README pass | Run log |

## 9. Test strategy

Synthetic JS fixtures with `operandRecord` (`document_operand_facts_test.go`) and `nextRepo` (`nextjs_test.go`). The
comparison fixture is generated by `scan/cli/operand_role_fixture_test.go -update`, following
`scan/cli/shared_helper_test.go` and `scan/testdata/remediation/shared-helper/README.md` (fixed Git dates, a Git
materialization script, `SHA256SUMS`), with judgment disabled (no `--judge` flag), so every item is `investigate`.

- **Pair without `operand_positions`.** `scan/cli/analysis.go` calls the projection and validation through a package
  variable `prepareOperandPositions func(*analysis.AnalysisReport) error`, following the existing `newJudgeClient`
  seam. The generator replaces it, for the old pair only, with a function that sets every use's `OperandPositions` to
  nil before `Enrich` and `DescribeClaims`. Both pairs come from the same source tree and Git commit.
- **Distinct producers.** One test binary writes the same producer into both manifests, so the generator rewrites each
  saved manifest's `producer.scanner_version` to `fixture-without-positions` and `fixture-with-positions`, removes
  `scanner_version_unknown` from `limits` as the run validation requires, re-encodes with `analysis.RunCanonicalJSON`,
  and checks each pair with `validateCoveragePair`. `findings.json` bytes are not touched, so the artifact digest in
  the manifest still holds.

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

2026-12-14 · Confirmation review r2 · §4.3: bound-reference occurrences resolved lexically, pair positions taken at
the value, `whole` and `field_name` only for the request value itself, new reason `key_or_value_ambiguous`; AC-1 rows
written as full source; AC-8 outcomes stated for a judge-disabled fixture and the `candidate_resolved` clause dropped;
§9 states how the generator produces the pair without the field and distinct producers.

2026-12-15 · Implemented on `scan-operand-positions`, stacked on the current stack tip (`agent-judgment-incomplete-label`)
rather than `stage`; awaiting independent review. Readings chosen where the code differs from the draft, each keeping
the invariants:

- **Call site.** The walk runs at the end of the JavaScript report, after check assembly, not right after
  `linkCrossTierXSS`: check assembly gives a document operation its `mongodb-document-query-v1` contract after the
  cross-tier links, so the earlier point sees no such use. The remap in `remapDependencies` is kept. The whole langjs
  suite projects and validates every analysis in its test helper, so a later rewrite fails a test.
- **Allow-list walk.** A bound reference counts only when its binding is never written in its scope (any same-named
  assignment, update, loop target or second declaration counts as a write). Every position other than `unknown`, and
  `key`, needs the value itself: the source, or a chain of plain declarations (`const x = <previous step>`, a shorthand
  destructuring of it, `await` of it). A member of a bound value, a call result other than `String`, `Number`,
  `Boolean`, `parseInt` or `parseFloat` (native, unshadowed), a nested document, an unlisted operator, a helper or
  method parameter, the left operand of `&&`, a comparison, a sequence and a nested function are `unknown` with
  `argument_not_literal`. A spread argument or a method outside the table gives every dependency the null-slot entry.
  A whole pair occurrence with a literal key is `unknown`; a computed-key pair follows §4.3.
- **Rules per slot.** `field_value` and `operator_value` apply to filters (and `$match` stages); an update takes
  `keys_and_values` for an operator's whole operand and `field_value` only under `$set`, `$setOnInsert`, `$inc`,
  `$push`, `$addToSet`, `$min`, `$max` and `$mul` (`$rename`, `$unset` and `$pull` stay unknown); documents and options
  take `field_value` for a top-level key. `code_text` under `$accumulator` is limited to its code members (`init`,
  `accumulate`, `merge`, `finalize`); its argument arrays are expressions. The nearest special key decides.
- **Bounds.** More than 8 key-path segments, or a segment over 64 bytes, gives `walk_limit` (the key-path bound,
  stricter than depth 12); the reference search reads at most 256 nodes per argument. `key_path` is null for an
  `unknown` position and for a key located through a whole pair.
- **Vocabulary.** The adapters emit nine single contexts: `html_text`, `html_attribute`, `unquoted_attribute`, `url`,
  `script`, `style`, `html_tag`, `active_attribute`, `template_code`. `TestOperandVocabularySchemaParity` reads the
  adapters' literal contexts from source and fails on one outside the list. The schema enums are top-level `$defs`
  (`operandRead`, `operandDocumentSlot`, `operandOutputContext`, `operandDocumentPosition`, `operandUnknownReason`)
  because the repository's schema checker resolves only top-level references.
- **Validation.** Order ties break by key path, then reason. `xss_context` entries are recomputed like `existing_fact`
  entries. A `literal_argument` entry is accepted only on a `mongodb-document-query-v1` use. Readers accept an absent
  `slot`, `key_path` or `reason` as null; the scanner always writes them.
- **AC-8.** (a), (b), (d) and (f) hold as stated. (c) and (e) cannot reach `moved`/`logical`: the scanner records no
  callable name for a JavaScript handler, and the Agent derives one only from a Python definition, so no JavaScript
  identity is comparison-complete. Both relate through the weak edge: `ambiguous` with the one expected candidate,
  `held`. The rejection of a reviewed `moved` edge in (d) is shown with a caller supplied in memory, with an equal-role
  control. Adding JavaScript caller identity is outside this slice.
- **Fixtures.** The shared-helper regeneration test now writes its pairs as the scanner before operand positions,
  through the `prepareOperandPositions` seam, so its pinned bytes and the scan-inspect goldens stay unchanged. The
  operand-roles fixture adds command and rendering routes for projected entries. AC-4 rows are
  `TestClaimDescriptorOperandUnrecorded`. The literal-argument walk is separate from `documentOperandFacts`, whose file
  is unchanged.

2026-12-15 · Independent review r1 (BLOCKING, two findings) resolved:

- **B1.** A dependency got the slot of another field read from the same variable (`b.id` in the filter, `b.name` in the
  update gave both dependencies both slots; `{ ...b }` and `doc: b` were attributed to member dependencies). §4.3 now
  ties a bound reference to the first transfer of its own chain inside the argument list and excludes a name read as
  a member's object; the member read itself is the occurrence. `valueItself` accepts a member read by name.
  `TestDocumentOperandPositions*` assert entries by dependency index (the text-labelled, compacted lines hid this),
  with two and three members over two and three arguments, Express and Next.js, renamed copies, nested and computed
  members, a member copied to a local, a member used twice, a destructured object, and an object passed whole beside
  a member. The comparison fixture gains a `/rename` route: repairing only the update value leaves both roles.
  The AC-1 row "same value in two arguments" now gives one entry per dependency: the flow records two dependencies,
  each read in one argument.
- **B2.** A spread of a literal object, also under `&&` or a conditional, was called `keys_and_values`; the spread step
  is now dropped and the rest classified. `keys_and_values` needs the spread to be the innermost step.
- **Also.** `await_request_read`, a `.get('name')` request read and its parameter-name marker are plain chain steps, so
  Next.js body and search-parameter values get positions. A reference search stopped at its bound gives `walk_limit`.
  A renamed destructuring `{ k: j }` is located through the key's span, which the flow records. §5 names
  `document_operand_binding.go`. The AC-8 (c) and (e) cells state what the comparison gives and why.

2026-12-15 · Independent review r2 (BLOCKING, one finding) resolved: a dependency copied to a later local was still
located where its parent object was used (`const _id = new ObjectId(b.id); c.updateOne({ _id }, { $set: b })` gave
the id dependency `update`/`keys_and_values`). §4.3 now states the chain-entry rule: only the carrying declaration's
references count, and a dependency without its own read does not take a reference another dependency with the same
chain reads. `TestDocumentOperandPositionsChains` covers every reported shape in Express and Next.js, a helper one
and two levels down, three-step chains, a value returning to an earlier name, two dependencies sharing all but the
last step, an object rebuilt with a spread, and one object in three arguments. A loop over array members records
no document operation in the flow, so it has no row. The comparison fixture adds `/carry`, `/project` and
`/upsert`: changing only the update argument leaves the other dependencies' roles and the single candidate. When a
reference search stops at its bound, a slot reached only past the bound is left out rather than stated, because
the dependency was not found in that argument; the findings guide says so. The guides say "the variable is not
reassigned" and name the writes the flow does not see, and that `key_path` indices are source positions.
