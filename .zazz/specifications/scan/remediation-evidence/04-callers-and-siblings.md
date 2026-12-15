# 04 — Callers and comparable operations

Parent: [Remediation evidence](README.md). Part (a1) ships inside [01](01-work-item-packet.md) as `same_operation`.
Part (b) depends on [document scope 3](../document-scope-3-filter-peers.md) (not yet merged), which owns the
document-operation census and `filter_peers`, and on [document scope 2](../document-scope-2-authorization.md) (not yet
merged), which owns the collection identity.
Recommendation: **follow-up** for (a2) and (b) — useful for choosing between a helper fix and per-caller fixes and for
finding safe comparable code, but each is new analysis, and (b) must wait for the census it reuses. (a1) is release,
through 01.

## 1. Capability

**(a) Callers.** For an operation that sits in a function other than the entry's handler, Code Scan records the call
sites in the repository that the call index resolves to that function, up to two levels, with the entries whose
handler contains each call site. The agent sees whether the operation is shared and which callers need their own
proof. The saved report already shows the callers that produced a use at the identical operation site; 01 reports
those.

**(b) Comparable operations.** For an operation with a known target (a document collection, a command program, a
fixed path root), Code Scan records the other operations in the repository with the same operation kind and target,
with locations and entries; the packet joins each to its saved finding status where one exists, so an agent can read a
protected comparable operation before writing a fix. Nothing is sent to the decision model.

## 2. Required reading

- [Document scope 3, section 4.1](../document-scope-3-filter-peers.md#41-census): census, the 4,000-call-site bound and
  `filter_peers`; [document scope 2, section 4.3](../document-scope-2-authorization.md#43-facts-of-a-record): collection
  identity `mongodb-collection:NAME` (both not yet merged).
- [Saved findings: persisted references](../../../../docs/scan/findings-schema.md#persisted-references): folds and
  `grouped_use_ids` (callers at one call site with one presented status).
- Code: `scan/internal/langjs/call_index.go` (`resolveCallSite`, call kinds), `helper_resolution.go`
  (`resolveCall`), `helper_flow.go`, `callable_summary.go`; `scan/internal/report/grouping.go` (`groupSinks`);
  `scan/internal/analysis/command.go` (`CommandOperand.Constant`), `path.go` (`PathFlow.Root`).
- Standards: as in [01](01-work-item-packet.md#2-required-reading).

## 3. Invariants

1. **Literal truth.** Callers are call sites the call index resolved; the record says `read: resolved_calls` and
   does not claim other callers do not exist. Comparable operations are operations the census or the use catalog
   read; a target the scanner did not establish yields no comparison.
2. **One representation.** Document-store comparisons reuse the scope-3 census and the scope-2 collection identity. This
   slice defines no second census, no second collection key and no peer fact for authorization.
3. **No judgment.** Neither record says which fix is right or that a comparable operation is safe; the saved status
   of a comparable operation is quoted, with its own holds.
4. **Reported, not sent.** Request bytes are unchanged.

## 4. Semantics

### 4.1 (a2) Helper callers

Applies when the use's sink lies inside a function whose definition differs from the dispatch callable's definition.
Saved on the use:

```json
"operation_callers": {
  "function": { "name": "…", "definition": { "kind": "function_definition", "span": {}, "sha256": "…" } },
  "read": "resolved_calls",
  "call_sites": [
    { "at": { "kind": "call_site", "span": {} }, "depth": 1, "caller_function": "…", "entry_ids": ["…"], "has_use": true }
  ],
  "call_sites_omitted": 0,
  "unresolved_reason": null
}
```

- Depth 1 is a call site that resolves (call kinds `direct` or `imported`) to the function; depth 2 is a call site of
  a depth-1 caller function that is not itself an entry handler. No deeper level.
- `entry_ids` lists entries whose dispatch callable contains the call site; empty when none.
- `has_use` is true when a use of the same kind has its sink at the operation site through this call site's entry;
  a false value states only that no use was recorded for that entry.
- Bounds: 64 call sites, `call_sites_omitted` counts the rest; source order by file then byte.
- When the function is anonymous or passed as a value, `call_sites` is empty and `unresolved_reason` is
  `function_passed_as_value` or `anonymous_function`. The scanner never lists callers by name matching.

### 4.2 (b) Comparable operations

Saved on the use, for the targets the scanner establishes:

| Family | Target | Source |
| --- | --- | --- |
| Document stores (JS/TS) | scope-2 collection identity `mongodb-collection:NAME`; `mongodb-collection:unresolved` takes part in no comparison | scope-3 census |
| Command | the constant executable (`CommandOperand.Constant` of the `executable` slot) | command facts of all command uses |
| Path | the constant root of a join or resolve (`PathFlow.Root`) and the operation | path facts of all path uses |

```json
"comparable_operations": {
  "target": "mongodb-collection:items",
  "read": "document_census | uses",
  "operations": [ { "at": { "kind": "comparable_operation", "span": {} }, "method": "updateOne", "entry_ids": ["…"], "use_id": "…" } ],
  "operations_omitted": 0,
  "truncated": false
}
```

`use_id` is set when the comparable operation has a use in this report; the packet joins it to the finding status. For
document stores a census truncation sets `truncated: true` and the scope-3 coverage gap applies. Bounds: 32
operations, by file then byte; the operation itself is excluded.

Later phases (listed): SQL tables from literal statement text; outbound destinations by fixed origin; Python and PHP.

### 4.3 Presentation and Agent exposure

- HTML: "Shared operation: N callers" and "Comparable operations: N" lines with locations in the evidence panel.
  SARIF: `scan.operationCallers`, `scan.comparableOperations`. Recommendation: one action when `call_sites` lists a
  caller with no recorded use for this kind: "This operation is reached from other callers (FILE:LINE, …). A fix in
  the shared function changes them too; a fix at one caller leaves the others as they are." No action for comparable
  operations; they are evidence, not advice.
- `scan-packet`: `operation_callers` and `comparable_operations`, each with the joined work ID and status where a use
  exists. `scan-inspect` is unchanged.
- Installed guidance (`sources.md`, "Choose the repair"): when the packet lists other callers, decide and record
  whether the fix belongs in the shared function, and plan proof for each caller; a comparable operation with a
  protected status is a place to read, not proof for this caller.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/langjs/`, `scan/internal/report/`,
`scan/internal/judge/` (tests only), `agent/internal/codescan/`, `agent/assets/remediate/references/`,
`agent/install/`, `docs/scan/`, `docs/agent/`. Two draft PRs to `stage`: `scan-operation-callers` (a2) and
`scan-comparable-operations` (b, after document scope 3 lands).

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/operation_context.go` | new | `OperationCallers`, `ComparableOperations`, validation |
| `scan/internal/analysis/analysis.go`, `saved_evidence.go` | modified | Fields on `CandidateUse`; saved validation |
| `scan/internal/langjs/operation_callers.go` | new | Reverse lookup over the call index, depth 2, bounds |
| `scan/internal/langjs/comparable_operations.go` | new | Join to the scope-3 census; command and path targets |
| `scan/internal/report/operation_guidance.go`, `html.go`, `sarif.go` | new, modified | Action and presentation |
| `agent/internal/codescan/wire_scan.go`, `packet.go` | modified | Decode and join statuses |
| Tests | new | `operation_callers_test.go`, `comparable_operations_test.go`, `operation_guidance_test.go`, packet rows, request-bytes test |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `docs/agent/code-scan-evidence.md` | modified | Projection and meaning |
| `agent/assets/remediate/references/sources.md`, `agent/install/source_navigation_test.go` | modified | §4.3 guidance |

**Non-goals.** Deciding fix placement; a peer or sibling fact for authorization (scopes 2 and 3 own it); Python and PHP;
callers beyond two levels.

**Risks.** The reverse lookup touches every module's call index; the work must be computed once per scan and bounded
by the existing module set. Saved compatibility: both fields are optional and absent on old reports.

## 6. Decisions

**D-1. Same-site callers ship in 01; the helper census is separate.**
**Why.** The first needs no scanner change and answers part of the pilot problem now.

**D-2. Reuse the scope-3 census for document stores.**
**Why.** Two censuses with different bounds or collection keys would let the packet and the authorization record
disagree about which operations share a collection.

**D-3. Depth two, resolved calls only.**
**Why.** It covers a handler calling a service that calls a repository function, the common shape, without claiming
completeness the call index cannot give.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). The reverse lookup and census join
need `[opus]`; presentation and packet join may go to `[sonnet]`. Slice-specific halt: document scope 2 or 3 changes its
census or collection identity after this slice starts.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | A helper called from three handlers (one in another file through an import) lists three depth-1 call sites with their entries; a service-to-repository chain lists depth 2; a third level is not listed; a callback-passed helper gives `function_passed_as_value` | `TestOperationCallers` |
| AC-2 | An operation directly in the handler gets no `operation_callers`; renaming every function and file keeps the result | `TestOperationCallers` (twin and renamed rows) |
| AC-3 | Comparable operations: three operations on one literal collection, one on another collection, one on an unresolved collection; two commands with the same constant program; two path operations with the same root; each lists exactly the expected others | `TestComparableOperations` |
| AC-4 | A census truncation sets `truncated` and keeps the scope-3 gap | `TestComparableOperationsTruncated` |
| AC-5 | The packet joins each listed operation with a use to its work ID and status | `TestScanPacketComparable` |
| AC-6 | Request bytes unchanged; saved round trip and rejection of out-of-file spans | `TestRequestIgnoresOperationContext`, `TestSavedOperationContext` |
| AC-7 | Gates in the README pass | Run log |

## 9. Test strategy

Synthetic multi-file JS/TS fixtures with the existing repository helpers; no sample code. One table per AC; renamed
copies of AC-1 rows prove no name rules.

## 10. TDD entry point and execution sequence

First failing test: `TestOperationCallers`, three-handler row.

1. **(a2) Phase 1** — record, reverse lookup, presentation, packet. AC-1, AC-2, AC-6.
2. **(b) Phase 2**, after scope 3 lands — census join, command and path targets, packet join. AC-3 to AC-5.

```go
func (s *moduleSet) operationCallers(u *analysis.CandidateUse, index *callerIndex)
func (s *moduleSet) comparableOperations(report *analysis.AnalysisReport, census []documentCensusOp)
```

## 11. Definition of done

- [ ] AC-1 to AC-7 verified; scope diff matches §5 per PR; run-log section complete; independent `[opus]` review PASS.

## 12. Open questions

None beyond the dependency on document scopes 2 and 3.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "04 callers and comparable operations".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md and 04-callers-and-siblings.md in
.zazz/specifications/scan/remediation-evidence/, and document-scope-2-authorization.md and document-scope-3-filter-peers.md.
Act as [opus] lead. Build (a2) on branch scan-operation-callers first; start (b) only after document scope 3 lands.
Start with TestOperationCallers failing. Delegate presentation only, to [sonnet] with an explicit model;
report an agent/role/model table. Append evidence to .zazz/ephemeral/remediation-evidence-run-log.md.
```

## 15. Implementation and review change log

No changes recorded.
