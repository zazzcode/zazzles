# 04 — Coverage, claim identity and judgment accounting

## Capability and required reading

Complete the `coverage` profile for fresh runs. Read [03](03-inputs-and-scope.md#observations),
[claim-specific completeness](../../../architecture/evidence-and-claims.md#claim-specific-completeness-and-outcomes),
[the scheduler](../../../../scan/internal/judge/schedule.go) and
[assessment provenance](../../../../docs/scan/interpreting-results.md#model-resolved-records).

## Scope and review shape

One evidence PR. Extend `scan/internal/analysis/run.go` and add `coverage.go` and
`claims.go` there for types and aggregation. Modify `scan/internal/pipeline/pipeline.go`,
`scan/internal/analysis/selectors.go`, `scan/cli/{analysis,discovery}.go`,
`scan/internal/judge/{schedule,followup,transport}.go` for observations only.
Modify `scan/internal/report/run.go` and `docs/scan/findings-schema.md` for
validation and field tables. Add `scan/internal/analysis/coverage_test.go`,
`scan/internal/judge/accounting_test.go` and `scan/cli/coverage_test.go`.
Extend `docs/scan/schema/zazzles.scan.run.v1.schema.json` with the coverage
branch. Permit observation-only hooks in `scan/internal/langjs/checks.go`,
`scan/internal/langpy/sql.go` and `scan/internal/langphp/sql.go` for real
check outcomes. No changes to rule behavior, API calls, retries, priorities, prompts, blockers or grouping.

## Evidence contract

| Section | Required meaning |
| --- | --- |
| `coverage.rows[]` | Unique `(surface, entry_id, invocation_context_id, check_id, component_id, selector_ref)` within the run. Use nullable dimensions and a typed selector reference for unmatched checks. Include `state`, sorted `use_ids`, reason codes and gap references |
| `coverage.counts` | Separate totals for selected entries, contextual uses, findings by status, representatives, folded members, practice observations, report gaps, uses with gaps and blocked claims. Unknown totals are null with a reason |
| `claims[]` | Exactly one per saved finding, keyed by finding and use IDs. Include coverage row references, `kind`, rule/check identity, component versions and digests, operand role or explicit unknown, active blockers, resolved gaps, omissions and linked claims by ID |
| `judgment` | Effective provider/model, wire and question versions, guidelines, reuse policy, caps, discovery, stop state and reason, per-use outcome and aggregate counts. Nulls with reasons for absent configuration |

Use deterministic row order by the tuple above and claims in finding ID order.
Publish closed reason codes with a recovery action for every unknown, exclusion,
failure, cutoff and blocker. Retain caller, declaration, invocation, operation
span and hashes through the existing JSON joins. Keep provider answers there.

### Coverage rules

1. Enumerate the requested checks and observed entry contexts before filtering.
   Record `excluded` for a known exclusion and `unsupported` for a known unsupported
   surface. A missing entry or unresolved dispatch cannot establish a zero.
2. For attempted checks use `failed` for an observed failure, `observed` for
   one or more uses and `checked_zero` only with an explicit completed check
   over a known context and no uses. Otherwise use `unknown`. Preserve observed
   uses on partial work. Track `complete` and `reasons` independently of counts.
   Unmatched declaration, generic runner success and no candidates are insufficient.
3. Family filters can suppress judgment while extraction still found uses.
   Track both. For untagged uses key rows by component with a null check. Count distinct use outcomes `completed`, `reused`, `skipped`,
   `failed` and `not_run` once each. Record attempted uses, actual transport
   attempts, retries, discovery, split requests and follow-ups separately.
   Preserve reuse origin and inherited outcome. Reconcile with the saved assessments.
4. Only relevant unresolved blockers hold a claim. Carry unrelated gaps and
   verified resolutions separately. Unknown relevance stays open. An assessment
   can complete while the claim still needs evidence. Current CLI success alone
   cannot establish coverage.

Record one terminal row per Use ID in byte order. Count each use once even
when covered by several checks. A completed equivalent leader may supply a
`reused` result with its original Use ID and request digest. A failed leader
cannot supply success. A follower that executes gets its own outcome. Use
`skipped` for an explicit gate, filter or cap, `not_run` for disabled or
never reached work, `failed` for attempted work without a usable result.
Count physical attempts by phase, including retries within those totals. Never
add retry counts twice. Record question, component, guidelines and request
digests or unknown reasons, without raw payloads. Keep reuse within a run.
Reconcile the five terminal counts to uses and the attempt ledger to stub calls.
Compare logical outcomes on fixed inputs, allowing different in-flight totals on
cancellation. Order requests by scheduled group, use, phase and attempt index.

For a row with uses and an observed check failure, report `failed` with
`complete=false` and keep the IDs. Partial success without explicit failure
is `observed` with limits. Require reciprocal row-to-claim references and exact
status and membership totals. Multiple unmatched declarations need distinct
selector references. Totals for entries, rows, distinct uses and attempts differ.

### Identity rules

Keep [snapshot IDs](../../../../scan/internal/parse/entry_context.go) unchanged.
Expose versioned `claim/v1` descriptors from existing typed fields. Match on the
logical entry (transport and method/path, event, GraphQL field or gRPC method),
caller context, claim kind, check/component and operand role. Use registration,
symbol and operation evidence to distinguish multiple occurrences. A file offset,
summary, category or hash alone is insufficient. Represent unavailable distinctions
explicitly. Do not mint a permanent cross-revision ID. New hints require collision
tests and a versioned amendment if the existing fields prove inadequate.

Use typed logical entry, caller, claim kind, check/component identity, operation
and operand role as the `claim/v1` descriptor. Keep file evidence for review.
[07](07-revision-comparison.md#matching-and-outcome-rules) owns candidate indexing.
Missing operation or caller detail cannot support automatic equivalence.

## Acceptance criteria

1. **AC1** — `TestCoverageMatrix` distinguishes a completed empty declared check,
   a filtered caller, unsupported entry, failed check, unmatched selector, observed
   use and unresolved dispatch. Use a synthetic typed completion as the
   positive zero control. On real language fixtures, unresolved operations and
   match-only counters never prove zero. Exercise two unmatched declarations.
2. **AC2** — `TestJudgmentAccounting` verifies cap, disabled judge, skipped family,
   duplicate requests, failed leader, retry, follow-up, path groups and early stop
   against a counting stub. Check terminal sums, valid reuse origins,
   stop and retry counts. Compare serial and concurrent logical outcomes on
   fixed stubs and reconcile actual attempts separately on cancellation.
3. **AC3** — `TestClaimDescriptors` differentiates two callers, two operand roles,
   linked claims and repeated operations. Missing distinctions stay ambiguous.
   Unrelated and resolved gaps do not override a supported control.
4. **AC4** — `TestCoverageProfile` validates all profiles, rejects impossible totals
   and orphan references, and reconciles the nine historical count projections.
   Never fill historical coverage from current scanner defaults.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code scan-input-scope...HEAD -- scan/internal/analysis/inputs.go scan/internal/report/grouping.go audit agent` and inspect
   `git diff --name-status scan-input-scope...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Fail `TestCoverageMatrix` first on the zero-use versus missing-check pair. Use synthetic declarations,
   the [entry tests](../../../../scan/internal/report/entry_coverage_test.go) and
   existing schedule stubs. Test saved JSON counts separately from synthetic telemetry.
2. Capture typed events at the decision points. Build
   `BuildCoverage(r *AnalysisReport, events []Observation) Coverage` and
   `DescribeClaims(r *AnalysisReport) []Claim` after final enrichment.
3. Verify the full manifest against its report and the 02 schema before publication.
   Compare model request digests with recording on and off. Check race and replay tests.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `scan-claim-coverage` on `scan-input-scope` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Do not reverse-engineer completion from free-text limitations. If unobservable, use unknown.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./scan/cli ./scan/internal/... -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/04-coverage-and-claims.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on scan-claim-coverage. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). A match count says nothing about completion. Retest affirmative zero, pressure, reuse, collisions and 05–08 holds.
