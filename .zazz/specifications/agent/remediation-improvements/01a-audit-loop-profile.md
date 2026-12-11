# 01a — Frozen Audit loop profile

## Capability

At the full start Audit, capture and pin the advisory inputs needed to assess subsequent local lockfile revisions. An operator can rerun the same lockfile comparison after each batch without a network connection, package-manager invocation, enrichment or live cache. The public Audit comparison gate supplies a bounded decision for the loop. The start and final Audits retain full coverage. Framework 13 remains the independent lower layer.

## Required reading

- [Framework 13 runtime and evidence contract](../13-resolved-candidate-retry.md#runtime-and-evidence-contract) for retry and promotion semantics.
- [Audit capture context](../../../../docs/audit/query.md#capture-context) and [consumer checks](../../../../docs/audit/query.md#consumer-checks) for side binding, source receipts and comparison interpretation.
- [Stack procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md) for branch evidence.

## Invariants

One immutable snapshot binds both comparison sides. A missing advisory in a start report cannot prove a package safe. A complete comparison requires affirmative source coverage for every relevant installed copy and scope on both sides, including unrelated production and development dependencies. A frozen result cannot authorize publication or replace an independent fresh all-sources final Audit.

## Scope and review shape

One draft PR from `remediation-01a-audit-loop-profile` to `agent-13-candidate-retry` in the existing remediation worktree. Reuse existing capture and comparison readers. Native request construction belongs to 03. Batching, ledger, package-manager resolution and behavior checks belong to the upper loop layer.

| Path | Change | Purpose |
| --- | --- | --- |
| This spec | New | Define the start capture and offline matcher |
| `audit/cli/run.go`, capture helpers and CLI tests in `audit/cli/` | Modify | Select local matching before remote or subprocess initialization |
| `audit/internal/compare/`, `audit/internal/model/` and `audit/internal/schema/` | Add or modify | Bind the snapshot and version coverage, reuse the lock inventory and predicate evaluator |
| `audit/schema/` and `audit/testdata/compare/` | Add | Publish the snapshot schema and synthetic coverage fixtures |
| `docs/audit/query.md` | Modify | Document export, matching, replay and holds |

## Decisions and behavioral contract

1. Add `audit run --export-frozen-input DIR` to the full start capture. Export a versioned, bounded snapshot to a new private directory with the full start bundle ID and a manifest of content hashes. Record source identity, timestamp, supported predicate semantics, captured package coverage including explicit negative results, advisory IDs and affected ranges. Bind the snapshot digest to observed source responses and the full start bundle. A response scoped to a single queried version cannot assert coverage for other versions. If the source supplied only findings or insufficient version coverage, emit a specific coverage hold. Never promote an incomplete cache into authoritative input.
2. Add the explicit inner entry point `audit run --frozen-input --comparison-context FILE` using the already declared local fixture path and expected digest. Verify the snapshot bytes, base identity, scope and source provenance, parse the current lock and manifests, and match each installed copy locally. Support the npm lockfile shapes used by the experiment. Report unsupported ecosystems, mixed-workspace gaps, ambiguous lineage, unseen packages, unsupported ranges and unproven inventory with bounded reasons. Record no false clears for a newly introduced dependency. An operator may initiate a new full start capture with a new identity outside this run.
3. Reuse the normal Audit side bundle, observed inventory and source receipts accepted by public `audit compare` and its whole-workspace gate. Bind matcher identity, input digests, revision and source to each side. Distinguish observed local matching from upstream fetches. Preserve baseline semantics by matching the original lock against the pinned snapshot and reconciling with the start Audit before admitting the first candidate. A mismatch or missing binding yields an inconclusive result. Keep wall-clock telemetry outside deterministic decision bytes.
4. Select the local path before constructing registry clients, subprocess detectors, freshness and enrichment workers. Default Audit execution and existing Framework 13 retained trials keep their contracts. The next branch consumes a public bundle, gate disposition and named blockers.

```mermaid
sequenceDiagram
    participant Start as Full start Audit
    participant Inner as Local Audit matcher
    participant Gate as Public Audit comparison
    Start->>Inner: Snapshot, receipts and start lock identity
    Inner->>Gate: Reconciled base side and candidate side
    Gate-->>Inner: Measured transitions or evidence hold
```

## Agent implementation rules

Verify the assigned immediate parent and preserve the lower layer. The lead owns integration and local evidence. Halt the affected path on a coverage or provenance gap. Preserve the named hold in the output. An independent verifier checks the exact differential and records the commands and fixtures used.

## Acceptance criteria and test strategy

| ID | Evidence required |
| --- | --- |
| A8.1 | A CLI fixture exports a snapshot from a synthetic full start Audit. Compare original-lock local results against start results, including a package with an explicit empty advisory set. Repeated matching produces identical decision rows. |
| A8.2 | Against one snapshot, a changed npm lock clears an original copy and introduces an unrelated affected copy. The public whole-workspace gate surfaces both and denies promotion. Include a second workspace root and a development dependency. A clean candidate with complete coverage can pass the bounded gate. |
| A8.3 | Table-driven negatives cover unobserved versions, missing package coverage, unsupported ranges or ecosystems, incomplete graph, swapped snapshot, modified receipt and mismatched lineage. Each yields an error or inconclusive gate, with the cause retained and zero eligible false clears. |
| A8.4 | Run the public inner command with denied network, empty cache and sentinel executables. Instrument HTTP and process dispatch so an attempted call fails the test even if the caller swallows its error. Verify zero calls and no enrichment or registry metadata refresh. Existing default Audit and Framework 13 tests still pass. |

## TDD entry point and execution sequence

Start with a failing public CLI test that tries a changed lock against a pinned synthetic npm snapshot with the network denied. Implement start capture and explicit coverage validation first. Feed validated bytes and existing lock inventory to a local matcher, emit the ordinary bound comparison side, then exercise the gate with both positive and incomplete sources. Run `go test ./audit/...` and `go test ./agent/internal/nativecandidate`. Document how to freeze, recheck, interpret a hold and start a new capture.

The starting shape is an export writer for the verified start bundle and a local runner that
accepts the checked snapshot and captured input inventory. They return receipts the existing
comparison binding can validate. Preserve the read-only comparison command.

## Definition of done

- [ ] Each acceptance criterion has retained, reproducible evidence against the exact head.
- [ ] The public gate consumes both local sides and independent review verifies the no-network test.
- [ ] Operator documentation distinguishes iteration results from final clearance.
- [ ] One parent-relative draft diff contains this layer and excludes private application evidence.

## Open questions

None for authoring. If an authoritative source cannot supply the required range coverage, report the unsupported case and its impact on benchmark readiness.

## Run log protocol

Append commands, exact revisions, outcomes and unresolved coverage to `.zazz/ephemeral/remediation-improvements-01a-run-log.md`. Read its latest entry before resuming.

## Agent implementation prompt

> Implement this contract on its assigned branch after Framework 13 is complete. Reuse the captured comparison schema and gate, start with A8.1–A8.2, then prove the negative and isolation cases. Record exact commands in the local run log. Have a fresh verifier reproduce the synthetic round trip and independently inspect incomplete-source and network-dispatch evidence.

## Implementation and review change log

Initial contract separates A8 from native request construction and qualification.

The start command pins a separately acquired, explicitly complete npm catalog with
`--frozen-catalog` and `--frozen-catalog-sha256`. An ordinary npm audit report can
reconcile the original lock. It cannot establish negative coverage for unseen versions.
This profile holds any source that lacks affirmative package and version coverage.

Independent verification also established that a lock can claim a clear while its manifest
still requires the affected version. Baseline export and local replay now verify the root
and member declarations, the resolved versions and the authoritative lock choice before
matching advisories.
