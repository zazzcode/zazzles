# Document scope 3 — filter peers for MongoDB authorization candidates

- **Stack.** Branch 3 of a stacked lane of three. It stacks on
  [branch 2, authorization candidates](document-scope-2-authorization.md), which stacks on
  [branch 1, filter-scope facts](document-scope-1-filter-facts.md).
- **Asked for by the owner**, 2026-12-14, as part of the scope work: say when sibling operations on the same
  collection pin a key that this operation does not.
- **Scope.** JavaScript and TypeScript, native `mongodb` driver operations. Split from branch 2 on review r1's advice,
  so that branch 2 can be reviewed without the census.

## 1. Capability

Once per scan, Code Scan lists every native MongoDB operation with a filter (the **census**), whether or not a request
value reaches it. A branch-2 authorization record gains `filter_peers`: keys that other operations on the same
collection filter on and this one does not, with counts, origins and cited locations. A request-selected read that
branch 2 did not record is recorded when it has peers, and such a read is never Confirmed.

## 2. Required reading

- [Branch 1](document-scope-1-filter-facts.md) sections 4 and 10, and [branch 2](document-scope-2-authorization.md)
  sections 4 and 6.
- Code: `scan/internal/langjs/package_origin.go` (`storeOrigin`, `namesStorePackage`, the work bounds),
  `scan/internal/langjs/document_authorization.go` (branch 2), `scan/internal/judge/authorization.go`,
  `scan/internal/analysis/authorization.go` (`PeerAccess`, to see why it is not reused).
- Standards as in branch 1.

## 3. Invariants

1. **Existing records unchanged.** Requests other than branch-2 records keep their bytes (digests pinned in branch 2).
2. **Nothing moves toward Protected.** The read cap only turns Confirmed into Review.
3. **Literal truth.** The peer sentence states what was read in other operations and in this operation's filter, and
   nothing about what this operation needs.
4. **No names** from any sample in runtime logic, instructions, text or defaults.
5. **Deterministic.** Census by file path then byte offset; peers by count descending, then key; locations by file and
   line; output independent of file walk order.

## 4. Semantics

### 4.1 Census

When any file names the `mongodb` package, the scanner visits every call in such files whose member name is in branch
1's filter-position table and whose callee resolves through `storeOrigin` to the package, and reads its filters with
`readFilters`. The `filterContext` holds the handler and entry when the enclosing function is a bound handler of an
entry (for a handler bound to several entries, the entry with the lowest entry ID, for determinism); otherwise it
is empty, and request and session origins are not decided (values are `unknown`). One census item
per call site: collection identity (branch 2's subject class), method, filters. `mongodb-collection:unresolved` items
take part in no comparison. The census stops at 4,000 call sites; a truncated census gives no `filter_peers` on any
record, and the coverage gap `filter_peers_truncated`.

### 4.2 The fact

For a record on collection C, `filter_peers` is computed only when **every** filter of the record is `determined`. It
lists each key K such that:

- K does not appear as a key anywhere in the record's filters, at any depth, on the lines read (top level, flattened
  `$and` conjuncts, `$or` and `$nor` elements, operator operands and inlined constant spreads);
- at least one other census call site on C has K as a top-level key whose effective origin (branch 1 4.4.3) is `server_assigned`,
  `session`, `constant` or `unknown`.

A key that other operations fill only from the request is not listed. Each item: `key`, `operations` (count of such
call sites), `origins` (counts by origin), `methods` (sorted distinct), `locations` (up to 6 evidence items). At most 4
keys, `keys_omitted` counts the rest.

**Sentence**, one per key: "N other operations on collection C filter on key K (origins: …; for example at FILE:LINE);
no key K is written in this operation's filter on lines A to B." When the record's filter has a merge: "…; the object
`X` merged at line M was not read by the scanner" (for an `unknown` merge) or "…; the object `X` merged at line M comes
from the request and may contain any key" (for a `request` merge).

### 4.3 Records and policy

- **Peers-only reads.** A read that branch 2's read rule did not record is recorded when its filters are all
  `determined`, it has request selection, and `filter_peers` is not empty.
- **Cap on Confirmed.** A read recorded on peers alone (no `request_whole`, `merge_after`, `fixed_in_request_choice` or
  `fixed_conditional`) that the policy would confirm is `needs_evidence`, reason: "The request selects the record; only
  other operations on the collection suggest a restriction, which does not establish that this read must be
  restricted." The cap does not touch Protected: such a read can still be Protected through the existing policy, for
  example through a recorded guard.
- **Decided default** (2026-12-14, the lead's decision under the owner's recall-first direction; the owner may revisit):
  sibling-only reads are capped as above.

### 4.4 Protocol and request

`filter_peers` adds bytes to branch-2 records, so the contract selects `authorization-document-v2`. v1 answers are not
replayed onto v2 requests: on re-judgment `applyAuthorizationPolicy` reports `protocol_missing` for a v1 answer, as
designed. Neither saved reader checks the authorization protocol, so v1 reports stay readable. The instruction paragraph of branch 2 gains: "authorization.filter_peers lists keys that
other operations on the same collection filter on and this one does not; it is an observation about the code, not a
rule that this operation needs the key." Size: at most 4 keys of 6 locations, under about 2 KB, never shed.

### 4.5 Recommendation

When `filter_peers` is present, branch 2's authorization recommendation gains: "Other operations on this collection
filter on KEYS (for example at FILE:LINE); compare them before deciding."

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/analysispacks/`, `scan/internal/judge/`,
`scan/internal/langjs/`, `scan/internal/report/`, `agent/internal/codescan/` (tests only), `docs/scan/`. One draft PR,
the top of the lane.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/authorization.go` | modified | `FilterPeer`, `AuthorizationFacts.FilterPeers`, `FilterPeersOmitted`, validation |
| `scan/internal/langjs/document_census.go` | new | Census and `filterPeers` |
| `scan/internal/langjs/document_authorization.go` | modified | Peers-only reads; attach the fact |
| `scan/internal/analysispacks/authorization.go` | modified | Protocol v2 |
| `scan/internal/judge/authorization.go`, `client.go` | modified | Wire, instruction sentence, read cap |
| `scan/internal/report/guidance.go` | modified | Peer action |
| `scan/internal/langjs/document_census_test.go` | new | AC-1 to AC-3 |
| `scan/internal/judge/document_authorization_test.go`, `scan/internal/analysis/saved_references_test.go` | modified | AC-4, AC-5 |
| `agent/internal/codescan/document_authorization_intake_test.go` | modified | A record with `filter_peers` passes intake |
| `docs/scan/analysis/authorization.md`, `docs/scan/findings-schema.md`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | modified | `authorization.filter_peers` |

Non-goals and post-1.0.0 follow-ups are those of branch 2, tracked in
[GitHub issue 207](https://github.com/zazzcode/zazzles/issues/207).

## 6. Decisions

**D-1. A new fact, not `peer_access`.**
**Why.** `peer_access` lists other entries that write the same storage key, with access and guard kinds, and the access
question reads it to compare roles. Filter keys are a different comparison; reusing it would change what existing PHP
requests mean.

**D-2. A census, not the NoSQL records.**
**Why.** Records exist only where a request value reaches the call; the siblings that pin an owner key often have none.

**D-3. Only fully determined filters get peers** (S2-M4 of review r1).
**Why.** "No key K" is literally true only of a filter the scanner read in full.

## 7. Agent implementation rules

As [branch 1, section 7](document-scope-1-filter-facts.md#7-agent-implementation-rules), run log section "Branch 3".
The census needs `[opus]`; documents may use `[sonnet]`. Additional halt condition: the median of three unjudged scans
of the measured sample on one machine is more than 10 percent slower than the median on the branch-2 commit; record
both medians and ask.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Counts, origins, methods and locations are exact for a fixture with three siblings, one in another file; a sibling with no request value counts; a sibling that fills K only from the request does not; a dynamic collection name takes part in no comparison; output is identical across two runs and across file-order permutations | `TestDocumentCensusPeers` |
| AC-2 | A record with a `not_determined` filter has no `filter_peers`; `{ _id: id, $or: [{ owner: uid }, { public: true }] }` with peers that pin `owner` lists no `owner` peer; a handler bound to two entries uses the lower entry ID; with an unknown merge the sentence names the unread merge; a truncated census gives the gap and no peers | `TestDocumentCensusPeers` |
| AC-3 | A public catalogue read on a collection whose other operations pin a key is recorded on peers alone; with stub answers `request_selected`, `none`, `inadequate` it is `needs_evidence`, not Confirmed; with a recorded guard and `adequate` it can be Protected | `TestDocumentAuthorizationPeersPolicy` |
| AC-4 | A branch-2 record without peers has the same facts as on branch 2 and is sent under v2; every other request matches the pinned digests | `TestDocumentAuthorizationLeavesExistingRequests` |
| AC-5 | A saved report with `filter_peers` round-trips; an empty key, zero count or more than 6 locations is rejected; the agent intake accepts it | `TestSavedFilterPeers`, `TestIntakeAcceptsDocumentAuthorization` |
| AC-6 | Paid measurement (lead, owner's standing live check when the owner asks): records recorded on peers alone, by peer origin class (`session`/`server_assigned`, `constant`, `unknown`) and status; a hand classification of each as intended-public or not; scan-time medians. No threshold is set from one sample | Run log, "Branch 3 measurement" |
| AC-7 | Build, vet, race tests on `./scan/...` and `./agent/...`, gofmt, and Markdown lint pass | Run log |

## 9. Test strategy

Synthetic fixtures inline with arbitrary key and collection names. One census fixture set with permutations covers
AC-1 and AC-2; stub-judge rows cover AC-3; digests and saved rows reuse branch 2's tests. Not added: tests that the
census calls `storeOrigin`.

## 10. TDD entry point and execution sequence

**First failing test:** the three-sibling row of `TestDocumentCensusPeers`.

1. Census and `filterPeers`; AC-1, AC-2.
2. Peers-only reads, the cap, protocol v2, wire, instruction, recommendation; AC-3 to AC-5.
3. Documents; AC-7; AC-6 when the owner asks.

```go
// scan/internal/analysis/authorization.go (additions)
type FilterPeer struct {
	Key        string         `json:"key"`
	Operations int            `json:"operations"`
	Origins    map[string]int `json:"origins"`
	Methods    []string       `json:"methods"`
	Locations  []Evidence     `json:"locations"`
}

// scan/internal/langjs/document_census.go
type censusOperation struct {
	collection string
	method     string
	scope      analysis.FilterScope
	call       analysis.Evidence
}

func (s *moduleSet) documentCensus(out *analysis.AnalysisReport) (ops []censusOperation, truncated bool)
func filterPeers(scope analysis.FilterScope, collection string, call analysis.Span, census []censusOperation) ([]analysis.FilterPeer, int)
```

## 11. Definition of done

- [ ] Branches 1 and 2 below this branch.
- [ ] AC-1 to AC-5 and AC-7 green; AC-6 recorded when run.
- [ ] An independent `[opus]` reviewer reports no open item.
- [ ] Draft PR to `stage`, stacked on branch 2.

## 12. Open questions

None. The read cap is a decided default (4.3).

## 13. Run log protocol

As [branch 1, section 13](document-scope-1-filter-facts.md#13-run-log-protocol), section "Branch 3".

## 14. Agent implementation prompt

```text
You are the [opus] lead for "Document scope 3 — filter peers" in the zazzles repository. Worktree:
the one the owner assigned; verify it per AGENTS.md. This branch tops a gh-stack lane on branches 1
and 2 (.zazz/specifications/scan/document-scope-1-filter-facts.md,
.zazz/specifications/scan/document-scope-2-authorization.md). Specification:
.zazz/specifications/scan/document-scope-3-filter-peers.md. Run log: .zazz/ephemeral/document-scope-run-log.md,
section "Branch 3". Follow section 7. Start every agent with an explicit model and a description that
begins with it, and show an agent, role and model table in every report. When green, start a fresh
[opus] verifier: "Verify branch 3 against .zazz/specifications/scan/document-scope-3-filter-peers.md;
check each invariant and AC, run the AC-7 commands, check the peer sentences for literal truth; report
PASS or FAIL per item with file and line; do not edit files."
```

## 15. Implementation and review change log

### 2026-12-14 — Split from branch 2

Review r1 suggested moving the census and `filter_peers` out of branch 2. The sentence now holds only for fully
determined filters and names unread merges (S2-M4). Peers-only reads and their cap moved here with the fact.

### 2026-12-14 — Review r2 applied before implementation

The confirmation review (`[fable]`, review r2): K is excluded when it appears anywhere in the record's filters, at any
depth (4.2, AC-2; S3-R1); a handler bound to several entries uses the lowest entry ID (4.1); peer origins use branch 1's
effective origin; the v1 `protocol_missing` behaviour is stated (4.4). The constant-merge item is resolved in branch 1,
which now inlines constant object spreads.
