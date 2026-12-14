# 04 — Coverage, claim identity and judgment accounting

## Capability and required reading

Complete the `coverage` profile for fresh runs. Read [03](03-inputs-and-scope.md#observations),
[claim-specific completeness](../../../architecture/evidence-and-claims.md#claim-specific-completeness-and-outcomes),
[the scheduler](../../../../scan/internal/judge/schedule.go) and
[assessment provenance](../../../../docs/scan/interpreting-results.md#model-resolved-records).

## Scope and review shape

One evidence PR. Extend `scan/internal/analysis/run.go` and add `coverage.go`,
`claims.go`, `judgment.go` and `judgment_attempts.go` there for types,
aggregation and attempt validation. Modify `scan/internal/pipeline/pipeline.go`,
`scan/internal/analysis/selectors.go`, `scan/cli/{analysis,discovery}.go`,
`scan/internal/judge/{client,schedule,followup,transport,limits}.go` and same-package
telemetry helpers for observations only, including forwarding request group
ordinals through the judge client. A scoped extension to `scan/internal/analysis/saved_wire.go` may add typed coverage-profile sections to the shared wire checks.
Keep transient runner context in `scan/internal/analysis/entries.go` through
entry rekeying without changing saved schema or IDs. Keep coverage checks in
`scan/internal/analysis/{coverage_validation,coverage_python}.go`. Extend
`scan/internal/report/{run,run_coverage,run_inputs}.go` for profile and shared
inputs validation. Update `docs/scan/findings-schema.md` for field tables. Add `scan/internal/analysis/coverage_test.go`,
`scan/internal/analysis/claims_test.go`, `scan/internal/judge/accounting_test.go` and `scan/cli/coverage_test.go`. Use existing same-package tests for focused regressions.
Extend `docs/scan/schema/zazzles.scan.run.v1.schema.json` with the coverage
branch. Permit observation-only hooks in `scan/internal/langjs/checks.go`,
`scan/internal/langpy/sql.go` and `scan/internal/langphp/sql.go` for real
check outcomes. No changes to rule behavior, API calls, retries, priorities, prompts, blockers or grouping.

## Evidence contract

| Section | Required meaning |
| --- | --- |
| `coverage.events[]` | Recorded check completion, failure, unmatched declarations, known contexts and unsupported surfaces. Required to reconstruct the corresponding row decisions |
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
Frame `instance_sha256` as SHA-256 of `claim/v1:instance`, a zero byte and the
exact saved instance identifier. This snapshot coordinate retains nested and
long instance identities without copying the identifier. It can change during
a refactor. Compare logical entry, caller and operation separately.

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
   `DescribeClaims(r *AnalysisReport, rows []CoverageRow) []RunClaim` after final enrichment.
3. Verify the full manifest against its report and the v1 schema before publication.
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

2026-12-13 · Implementation review · [Scope](#scope-and-review-shape) and [evidence](#evidence-contract). Typed sections participate in the existing bounded wire walk, and saved IDs join claims to current-run evidence. Preserve the earlier `report` and `inputs` profiles, offline validation and private operator retention. Add typed decisions and terminal accounting at existing decision points. They preserve distinctions between a recorded check, a model answer and a presented finding. Rebuild coverage from the saved events and report. Carry transient runner context through rekeying so coverage events join the saved caller IDs. Validate the new profile through the shared report and inputs checks, then reconcile its evidence in the coverage-specific validator. Retest explicit completed zero, unmatched declarations, filtered and unsupported surfaces, failure with observed uses, cancellation, retry and reuse, scope and artifact binding, runner-context joins after rekeying, and status and membership totals.

2026-12-13 · Claim descriptors · [Identity](#identity-rules). Join finding and Use IDs with canonical coverage, registration, invocation and operation facts. Unknown caller, operation or operand detail stays available for manual review. Separate active blockers, verified discharges, coverage and unclassified gaps so unrelated evidence cannot close or reopen a claim. Retest multiple callers and operations, duplicate ingress with nested instance paths and special characters, ordered operand roles, linked claims, forged references, branch polarity and independent closure holds. The synthetic SQL report with an unresolved missing sink still fails the strict native findings gate. Exercise that limit without changing the earlier reader or the detector.

2026-12-13 · Offline gates · [Acceptance](#acceptance-criteria). Capture intentional parent reds separately from the three-consecutive-unexpected-failure halt rule. Retain the original archived protection rejections and separately named corrected derivative. Recheck the old profiles with the archived vectors and the coverage profile with closed-wire and contradictory ledger mutations. Paid and live judgment are outside this acceptance run.

2026-12-13 · Descriptor replay · The four saved-report controls projected 894 claims. The instance and typed ingress correction left one unknown entry: a Next.js server action with a recorded method and surface but without a recorded route or source path in HTTP metadata. The receipt preserves those known facts and keeps the absent coordinate unresolved. The same replay retained 557 operand unknowns where the saved dependencies did not record every role.

2026-12-13 · Early review · [Coverage rules](#coverage-rules). Bind a persisted discharge to corroborating evidence from its own use, including the cited dependency and operation or the matching stored write. Reject a discharge that echoes an active assessment blocker. Preserve independent scanner-resolved gaps. Retest a bound citation, empty and cross-caller spans, and the still-active blocker with a regenerated manifest projection. Index citation spans once per referenced dependency. The existing file and
wire ceilings bound the projection and its recorded references. Document
recovery actions for judgment limits, explicit gates, stops and claim unknowns.

2026-12-13 · Early review · [Coverage rows and request accounting](#evidence-contract). Require an unresolved operation event to join one surviving caller and check through a typed gap span. Unlocated or multiply attributable gaps keep completion unknown, and prefilter caller inventory remains evidence of exclusion. Preserve primary request and path-group provenance before follow-up replacement. Record the requested model and bind attempt phase, ordinal and digest to actual request evidence without changing scheduler behavior. Retain typed gate decisions and available and required quantities for bounded requests so validation can check the skip alongside its recorded reason. Use an unexported sentinel for the existing TPM refusal, preserving its message, cap and scheduling. The inherited 01 gate still refuses a reused follower whose saved digest differs from its leader's digest, even when scheduler reuse was available. Keep strict saved validation for that case. Retest ambiguous callers and typed gaps, false completion, forged and orphan attempts, split or direct follow-up, and contradictory models.

2026-12-13 · Completion evidence · [Coverage rules](#coverage-rules). Permit a positive
`completed` event for a declared HTTP `sql_query` check under
`python-sqlite3-dbapi-v1`. Require an exact resolved caller and operation,
saved source, sink, `query_text` and typed operand witnesses for every
named field across all attached uses. A use can carry both `sql_text` and
`sql_parameters` operands. Each parameter dependency needs
`bound_parameters` evidence. Leave irrelevant validation-policy gaps visible.
Completion records extraction independently of judgment and protection. Unresolved or truncated operation evidence holds completion. The
resulting `observed` row retains its uses and records `complete: true`.
This hook requires an observed use. Retest exact caller and operation, partial
traversal, unmatched declarations, unresolved operations and filtered callers.

2026-12-13 · Revised review · [Coverage rules](#coverage-rules). Require
typed `invoked_callable`, `control_flow`, `input_source`, `sink_binding`
and `query_text` witnesses for Python DB-API completion. Distinguish the
query-text operand from `sql_parameters`, which needs a separate,
nonoverlapping `bound_parameters` argument witness. Bind dependencies
from the same caller's recorded external input through the saved
operation. Exclude an empty or undeclared Check ID
before indexing the optional use check. Retest ordinary findings parity
with no declaration, missing caller and binding roles, and bound or
interpolated query operands. Record extraction completion independently
of judgment and protection.

2026-12-13 · Follow-up review · [Evidence contract](#evidence-contract).
Retain the follow-up job's typed request provenance even when it fails
without replacing the saved primary judgment. Bind transport attempts to
the recorded phase, ordinal and digest. Record the scheduler's logical
assessment base and check it against recorded primary and split request
totals and the configured use cap. Check the rounded-down follow-up job
budget with retries and split attempts accounted separately. Retest failed direct and
split follow-ups, forged digests and ordinals, and a contradictory cap.

2026-12-13 · R1 review · [Coverage and judgment rules](#coverage-rules).
Follow-up budget cannot exceed eligible non-reused primary slots with saved
digests. Keep actual primary and split transport requests as a separate
lower bound and enforce the configured use limit. Require a completed
transported primary assessment or completed transported primary split group
before a follow-up job. Both split phases can dispatch groups 0–4.
Later group rows are `not_run` with a null digest, and completed groups
carry digests. Index family memberships once per validation while preserving
duplicate semantics. Retest forged bases, over-limit group rows and attempts,
ineligible primary jobs, and repeated family declarations.

2026-12-13 · R1 review · [Python completion](#coverage-rules).
Bind saved witnesses to the exact callable definition, registration, dispatch,
receiver and caller's invocation sources before treating the modeled DB-API
operation as complete. Keep its argument roles distinct. Isolate Python
completion validation in the existing analysis package to keep the shared
coverage event checks focused. Retest substituted definitions, receiver
text or spans, source evidence from other callers, false completion,
unfiltered parity and absence of judgment.

## Show judgment counts at publication

A successful CLI publication could hide that judgment completed no uses.
For a published manifest with judgment enabled, print the five terminal
use counts and physical transport attempts to stderr. Point to the per-use
ledger. Read only existing counts. Preserve stdout, saved bytes, exit rules,
request scheduling and provider policy. Verify an empty selection of uses,
skipped uses and a stopped transport with offline tests in
`scan/cli/coverage_test.go`. Keep offline and non-manifest output unchanged.

When uses were skipped, break down that total by validated skip reason in
bytewise order. Count only skipped uses and omit zero counts. Expose only
fixed reason codes and counts. Test the filtered-only case, mixed reasons
and the absence of a breakdown when no uses were skipped.
