# 02 — Audit evidence and Composer predicates

## Capability

Dependency Audit expresses what Composer evidence proves in its digest, query and comparison.
It distinguishes installed-copy precision from record precision, interprets supported Composer
affected expressions, and names abandonment and operational limits separately from vulnerability
clearance. This layer addresses A1–A7 from the regression handoff.

The [solve loop](01b-solve-loop.md) is the immediate parent. Preserve its handling of unsupported evidence.

## Required reading

- [Composer Audit contract](../../audit/04-php.md) and
  [Audit compare output](../../../../docs/audit/query.md#output).
- [Framework 12 large objectives](../12-compare-phase-verification.md#december-11-extension-for-large-bounded-objectives)
  and [resolved promotion gate](../../../../docs/audit/query.md#resolved-lockfile-promotion-gate).
- [Stack review procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md).

## Invariants

- Report a copy count only with a complete graph and an identity for each counted placement.
- Missing or malformed constraints and incomplete detector coverage cannot prove a clear.
- Abandonment remains a maintenance residual. Advisory gates continue to use advisory evidence.
- Preserve old bundle replay, non-Composer evidence and the distinction between summary and detail limits.

## Scope and review shape

One draft PR from `remediation-02-audit-evidence` to `remediation-01b-solve-loop` in the existing
`remediation-agent-sca-mvp` worktree. This contract ships with its implementation. Scope is
restricted to this specification and the paths below.

| Paths | Change |
| --- | --- |
| `audit/internal/model/composer_version.go`, `audit/internal/compare/decide.go`, and package tests | Reconcile the compare path with the shared Composer matcher and test its supported grammar. |
| `audit/cli/{composer,copy_evidence,query*,main,manifest}*.go`, `audit/internal/{digest,parse/composer,run}/` and schemas | Report precision, abandonment, override evidence and build provenance at their existing surfaces. |
| `audit/testdata/{composer,compare}/` | Add small locked cases and an offline predicate answer key. |
| `agent/internal/nativecandidate/compare.go` and `docs/audit/` | Name existing request limits and tool environment requirements. |

Registry integration, new recipe qualification, and widening the current native summary byte cap are out of scope.

## Decisions and behavioral contract

1. Use an audited installed-copy graph when provenance and placement are available. Otherwise
   surface affected record totals with production/development/unknown scope, the reason copy
   coverage is unavailable, and the evidence source. Records count distinct affected dependency
   inventory records. Keep advisory counts distinct. Aggregate mixed ecosystems without presenting
   an unmeasured Composer portion as a clean zero.
2. Reuse `model.MatchComposerConstraint` for the comparison path. Use a pinned Composer semver
   oracle to verify numeric releases, conjunctions and disjunctions, inclusive/exclusive endpoints,
   wildcards, carets, tildes, four components and supported stability spelling. Treat unsupported
   releases or undecidable terms as unknown unless another fully understood OR arm proves a match.
   A supported clear still requires the existing comparison evidence and scope binds.
3. Keep abandonment separate by package, scope, replacement hint when present, and the source
   observation. Classify a valid abandonment-only detector response by content and the documented
   version-specific exit semantics. A failed or malformed detector remains incomplete.
4. Drop an existing override from a proposed refresh only if the authoritative resolver replay
   without it keeps all intended clearances and approved constraints, while the delta shows no
   new or inconclusive findings or additional movement. Retain the current override otherwise and
   expose the reason. Consult existing changed-tree replay before adding logic.
5. Keep the existing bounded-objective partitioning and native 16 KiB summary guard. Document the
   byte cap and point callers to verification batching. Preserve old comparison result and
   version formats. Expose build revision and dirty/unknown status as optional build metadata
   in the run manifest and an explicit `audit version --json` view. Describe the restricted
   audited tool PATH and absolute runtime path requirement for wrappers.

## Agent implementation rules

Verify the assigned branch against its immediate base. Reuse the established entry points and
match the repository standards for touched paths. The lead owns branch changes, integration,
publication and evidence. Contributors edit disjoint paths if delegated. An independent verifier
reviews the exact implementation diff without editing it. Keep target evidence and run records
local. Surface missing evidence and halt when a required invariant cannot hold.

## Acceptance criteria and test strategy

| Acceptance | Evidence |
| --- | --- |
| A2.1 | A synthetic Composer saved run reports nonzero records when the graph is unavailable and complete copy counts when the locked placements are proven. Check Markdown digest, query summary and mixed Node/Composer totals. |
| A2.2 | Table-driven Composer matcher vectors agree with a checked-in oracle answer key. A before/after comparison closes a compound OR range and keeps an unsupported negative inconclusive through the gate. |
| A2.3 | Clean, abandoned-only, affected-and-abandoned and malformed saved detector pairs exercise findings, residuals, coverage and gate status. |
| A2.4 | Two refresh fixtures prove a redundant override disappears only with a safe replay. Preserve a necessary override and report why. |
| A2.5 | A large bounded objective names the native cap and preserves batch behavior. A pinned wrapper executes via an absolute runtime under the restricted PATH. Release/dev, modified and missing VCS build details round-trip without invalidating legacy replay. |

Run `go test ./audit/...` and `go test ./agent/internal/nativecandidate`. Use existing
`audit/testdata/compare` and `audit/testdata/composer` controls.

## TDD entry point and execution sequence

Start with the smallest failed saved-bundle assertion that reproduces the count ambiguity. Correct
the shared digest/query precision output, then add the matcher oracle and integrated comparison cases.
Add abandonment content classification and the override replay fixture before documenting limits.
Implement version metadata from `runtime/debug.ReadBuildInfo` behind the existing manifest and
version output. Suggested shape is one version evidence constructor reused by both paths, with an
optional revision and tri-state modified flag. Verify old bundles and run the package checks.

## Definition of done

- [ ] Acceptance evidence covers positive and negative outcomes using the specified fixtures.
- [ ] Existing behavior passes the scoped checks for the touched packages or installed assets.
- [ ] A fresh verifier checked the exact head and the lead opened one draft against the assigned base.
- [ ] The parent-relative diff contains only this layer and excludes private evidence.

## Open questions

None required to start this slice. Record implementation discoveries that change the contract and
return them to the lead before implementing the affected behavior.

## Run log protocol

Append commands, results, deviations and reviewer findings to
`.zazz/ephemeral/remediation-improvements-02-run-log.md`. Read its latest entry when resuming.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `remediation-02-audit-evidence`.
> Load the required reading, follow this contract and use the acceptance sequence. Keep a local run
> log and return changed paths, exact test results, and unresolved risks to the lead. Preserve the
> previous layer and existing user edits. Keep sample-specific policy and private evidence out of the diff.
>
> Verifier prompt. In fresh context, read this specification, pin the parent and exact head,
> reproduce the named checks from the synthetic fixtures and report evidence for every acceptance
> criterion. Report unverifiable or failing cases with paths. Make no source edits.

## Implementation and review change log

No contract changes recorded.
