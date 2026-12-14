# 08 — Verify repairs by rescanning and keep regressions out

## Capability and required reading

Give a coding agent a repeatable way to decide what to fix next and what is
ready for independent verification. Read [07](07-revision-comparison.md#comparison-contract),
[the typical workflow](../../../../docs/dependency-remediation-flow.md#from-prediction-to-verified-repair),
[behavior requirements](../../agent/framework-rebuild/application-verification.md#acceptance-contract)
and [Agent boundaries](audit-review.md#agent-boundary).

## Scope and review shape

One final read-only Agent PR. The parent-relative scope is

- `agent/cli/cli.go`
- `agent/cli/scan_journey_test.go`
- `agent/cli/scan_verification_test.go`
- `agent/internal/codescan/verification.go`
- `agent/internal/codescan/verification_request.go`
- `agent/internal/codescan/verification_result.go`
- `agent/internal/codescan/verification_proof.go`
- `agent/internal/codescan/verification_behavior.go`
- `agent/internal/codescan/verification_dependency.go`
- `agent/internal/codescan/verification_disposition.go`
- `agent/internal/codescan/verification_test.go`
- `agent/internal/codescan/verification_proof_test.go`
- `agent/internal/codescan/verification_matrix_test.go`
- `agent/internal/codescan/verification_matrix_helpers_test.go`
- `agent/internal/codescan/verification_matrix_split_test.go`
- `agent/internal/codescan/verification_matrix_continuity_test.go`
- `agent/internal/codescan/verification_behavior_test.go`
- `agent/internal/codescan/history.go`
- `agent/internal/codescan/history_work.go`
- `agent/internal/codescan/history_outcome.go`
- `agent/internal/codescan/history_predecessor.go`
- `agent/internal/codescan/history_test.go`
- `agent/internal/codescan/history_evaluator_test.go`
- `agent/internal/codescan/history_inventory.go`
- `agent/internal/codescan/history_split_recovery.go`
- `agent/internal/codescan/history_predecessor_test.go`
- `docs/agent/schema/zazzles.agent.scan-verification.v1.schema.json`
- `docs/agent/code-scan-evidence.md`
- `docs/agent/how-it-works.md`
- `docs/dependency-remediation-flow.md`
- `docs/scan/ci.md`
- `.zazz/specifications/scan/remediation-reporting/08-rescan-verification.md`

The existing workflows own scheduling, application edits, live model and
test execution, signing keys and dependency decisions.

## Verification contract

`remediate scan-verify REQUEST.json` accepts the
[verification schema](../../../../docs/agent/schema/zazzles.agent.scan-verification.v1.schema.json).
Set `schema` to `zazzles.agent.scan-verification/v1`. Supply `mode` (`batch`,
`final` or `change`), `repository_id`, ordered `captures` as 06 binding requests
and optional `work_ids`. Supply `catalog_dir` with independent `objective_ref`
and ordered `capture_refs` to qualify comparisons. Use `relationship_refs`,
`behavior_refs`, `dependency_refs`, `disposition_refs` and `history_refs`
to refer to reviewed evidence.
The first capture is the immutable source baseline of the first objective.
The last is the exact candidate. A linked objective pins its own full baseline
and the suffix of the requested captures that begins there. Every intermediate
accepted capture is retained. Reject reversed lineage, duplicate
steps, a skipped parent, an empty candidate sequence or substituted objective.
Bind the ordered chain to the trusted run record supplied independently of the reports.

Apply [06 bounds and ordering](06-agent-intake.md#shared-agent-limits-and-results).
The cumulative byte budget includes typed catalog records and opaque
attachments, with a 32 MiB ceiling for each typed record. Charge catalog
entries and each processed catalog lookup against the invocation reference
budget before resolution. This includes nested lookups, cache hits and
missing records. Validate dependency evidence in one traversal and reuse
the verified records for historical and current decisions.
Require the independent objective record to pin `workflow` (`combined` by default
or explicit `source_only`), baseline, full scope, affected caller and assertion
inventory, predecessor links and expected history head. A parent means the
previous retained execution, allowing intermediate Git commits and fresh scans
of the same commit. Verify repository ancestry separately. A missing required
reference holds readiness. A conflicting chain or duplicate execution is invalid.
For combined work require an integrated dependency handoff at baseline and fresh
accepted production and all-dependency scopes at final. Omitting dependency
evidence cannot select source-only. Report combined as unavailable for source-only.

### Evidence references

Each capture reference binds the repository ID, commit, tree, manifest and
report digests, requested policy hash, scanner digest and an independent run ID
from the retained job record. Omit `prior_ref` on the first step and require
the exact prior digest on each later step. A capture needs its own trusted
`review_at` for residual evaluation. When present on the terminal capture,
the instant must agree with the objective's `review_at`. A mismatch is an
invalid reference. An independent capture record can
designate `purpose` of `baseline`, `batch`, `change` or `final`. The
terminal execution for final verification must designate `final`. Batch and
change reject that designation on the terminal capture. A fresh execution can
produce the same artifact bytes on identical inputs. A final execution needs
its own trusted run record even on the same commit as an earlier batch.

Each behavior reference binds work ID, caller, assertion ID, expectation,
before and after observations, test artifact SHA-256 and verifier identity.
Each dependency reference pins an existing independently accepted Audit result,
its coverage scopes, revision and tree. Both the Audit result and its
acceptance must pin the dependency wrapper's `capture_ref`. Reject reuse of
a verified Audit run identity across the invocation, including earlier
integrated and final proofs for the same tree. Missing references or
assertions that cannot be checked remain holds. Do not authorize actions from these references.
The new command emits review evidence only.

The trusted operator supplies a private catalog keyed by digest from independent
job and review records. Store each record as `<digest>.json` using the
lowercase SHA-256 of its exact retained bytes. Keep opaque test and Audit
artifacts under the same digest naming convention. Use local independent
review records to establish authority and the digest to verify content.
Resolve evidence locally by exact reference. Verify the expected caller set even for callers absent
from Scan. Match each assertion to both run pins, commit/tree pairs, harness,
test identity, successful setup and teardown, execution count, no skips,
expected and actual exits and results, and a discriminating control where
applicable. Require independent review of behavior, mapping exceptions, removal,
retirement, investigation and acceptance. Reject self-asserted pass flags as proof.
Unverifiable references hold the affected item. Reuse the existing workflow's
decisions by reference. This adapter neither signs nor grants authority.

The operator retains append-only `history` in private storage, including items
removed from active work. A `history` catalog record commits to the previous
record's digest in `prior_ref`, stable `objective_sha256`, `capture_ref` and
`observations_sha256`. Retain canonical record files from `history_records`
and independently pin the reviewed `history_head`. A later objective
incorporates that pin as `expected_history_head` before its own catalog
digest is calculated. Supply the ordered prior record digests in
`history_refs` and retain the original review inputs for recomputation.
Hash each work row at that execution with only its latest observation, in
bytewise work ID order. Length-frame each canonical JSON row without its
final LF as in [07](07-revision-comparison.md#comparison-contract) and take
the SHA-256 of the concatenated frames for `observations_sha256`. Use the
final LF when hashing an entire record file. Keep each original work and
ticket reference, side pins, ordered
comparison IDs, zero or more candidate Finding IDs per observation, reverse links,
relationship basis, holds, proof and independent disposition. A missing caller
has an observation with an empty candidate set. Recompute from bound inputs,
including the first-seen base of every addition. Evaluate historical residuals
at their own trusted capture instants. Extend the prefix without revising
earlier results. Evaluate a new candidate at its own capture instant. When a protected,
informational or Review observation first becomes actionable, retain the
original work identity and history and use the first actionable capture as
the before side for subsequent repair evidence. If it first becomes
actionable at B and is protected again at C, require a comparable B-to-C
result that positively observes compatible protection. In this recovery path,
require positive independent caller proof and at least one actual
discriminating observation per actionable caller. Assertions unrelated to the changed behavior may have
unchanged results. For a previously protected A, separate A-to-C protection
proof plus discriminating B-to-C repair proof can qualify for ordinary
`ready_for_review` while acceptance is pending. A-to-C proof alone is
insufficient. Count a repair or use it as the basis for a later recurrence
only after independent acceptance for every affected caller. A return to
informational context or a missing compatible relation leaves the repair held. Keep any investigation disposition on its original comparison.
A reviewed evaluator bridge may supply the proof anchor under the new policy
when its counterpart is itself actionable. A linked new objective after an
upgrade preserves previous obligations and accepted outcomes. Traverse
`predecessor_ref` over exact earlier capture prefixes and require an independently
reviewed `reconcile` disposition for each retained original across the
transition. The disposition pins the comparison, observed candidate set and
continued caller inventory. Merge the original and current caller and
assertion inventories under the original work identity. Preserve both sets
of obligations and hold conflicting definitions. Each predecessor's required
checkpoint must match its own legal retained prefix. Missing continuity
holds the historical conclusion. Never reinterpret readiness as acceptance.

### Default sequence

```mermaid
sequenceDiagram
    participant D as Dependency workflow
    participant A as Coding agent
    participant S as Code Scan
    participant V as Independent verifier
    D->>A: Integrated dependency revision and remaining obligations
    A->>S: Full baseline B on that revision
    loop Each source repair batch
        A->>A: Inventory callers, change code and run behavior checks
        A->>S: Fresh scan of candidate C
        S-->>V: Pinned candidate bundle
        V->>V: Compare previous to C and B to C
        V-->>A: Remaining issues, new claims and missing evidence
    end
    A->>S: Fresh full scan of combined tree F
    D->>V: Rechecked dependency evidence on F
    S->>V: Full comparison B to F and controls on F
    V-->>A: Per-original evidence for review and outstanding work
```

1. **Start.** Default to dependency-first. Require the source baseline commit and
   tree to equal the integrated dependency handoff. Carry open dependency items
   separately and reconcile earlier source observations individually. A source-only
   run explicitly omits dependency claims. A subsequent dependency migration starts
   another linked baseline. Preserve old obligations until reconciled.
2. **Repair.** Set the initial objective to every confirmed finding and established
   poor practice. Inventory affected callers independently of scanner discovery.
   Review controls and expected behavior before edits. Keep Review items in the
   investigation queue. Group only compatible changes with the same correction.
   New actionable records enter the backlog with their own first-seen key.
3. **Rescan.** Request a fresh run for the candidate, retaining its independently
   captured commit, tree, policy and artifact pins. Repeat the initial checks and
   relevant judgments. An old export or copied receipt cannot serve as a new run.
   Targeted scans can inform a batch. They cannot retire unobserved work or qualify
   the final tree. Recompute 07 for each adjacent pair and baseline to candidate.
   Track claims introduced mid-run from their first observation, including those
   that disappear before the final comparison. Never sum overlapping comparisons.
4. **Verify.** Each complete work item requires a comparable rescan plus independent
   evidence for all affected callers. Check normal behavior, errors and intentional
   changes to protection against the reviewed assertions. Require test identity,
   expected and actual result, setup success, base and candidate commit/tree, evidence
   digest and reviewer reference. A newly authored test must distinguish the old
   behavior where applicable. A passing unrelated test or an empty suite cannot qualify.
5. **Repeat and finish.** Keep the original objective. Iterate on remaining,
   regressed and new actionable claims. Preserve holds with the next evidence needed.
   Require a fresh full-scope scan and behavior checks on the combined tree.
   Reassess both dependency scopes on that tree for a combined handoff. A different
   dependency commit or tree, even with unchanged totals, prevents combined readiness.
   Keep dependency and source outcomes independent.

### Outcome rules

| Observation | Required decision |
| --- | --- |
| Compatible control, no relevant blocker, all callers and independent tests covered | Mark the source evidence `ready_for_review` |
| Operation intentionally eliminated or replaced | Require a reviewed before/after mapping, explicit continued caller coverage or authorized caller retirement, comparable completed checks and tests proving the intended change. Only then may a 07 missing relation advance. Independent acceptance for each caller is required to count the repair or classify a later loss as recurrence |
| Same claim remains, newly observed actionable claim or lost protection | `open`, include the affected work and next repair or investigation |
| Unexplained disappearance, incomplete split, changed evaluator, stale receipt or missing behavior evidence | `held`, name the evidence needed and the affected callers |
| Complete zero-to-zero with no baseline work | `no_findings_in_scope`, zero repairs. An unmeasured zero stays `held` |

Record accepted residual risk separately with owner, reason, affected scope,
evidence and review trigger or expiry checked against the trusted capture's
`review_at`. Without that pin, a residual cannot qualify. Require expiry
strictly after the capture review instant. For a trigger-only disposition,
`trigger_checked_at` must denote that exact instant. Validate every supplied
timestamp even when both fields are present. Use one to nine fractional
digits when supplied, and compare equivalent offsets by instant. Keep
residuals visible and outside repair counts. Missing or expired acceptance
holds review. A valid exception permits review with residuals.
Retain outstanding investigations for each original and the exact
comparison and capture pair that observed the Review work. Check them
through every topology and across linked objectives. Later protection,
repair approval and retirement leave the original obligation open unless
its exact independent disposition is available. A disposition for a later
pair qualifies only that pair. Report retained investigations in the
receipt and withhold repair credit and readiness in final and affected
batch and change scopes. When a repair or control
maps exclusively to Review, retain any investigation disposition and keep
the original obligation held with `claim_outcome_uncertain`. Carry each
measured protection obligation through the subsequent history, including
protection first observed after an informational origin and protection
established by an independently accepted repair. An investigation disposition
can record review of a successor while the protection obligation stays held.
Require fresh independent caller proof from a positively protected capture
to the recovered comparable control after an interruption. Both executions
must match the reviewed `after_result` and `after_exit` and satisfy the
usual identity, caller, harness, test, artifact and execution checks. When
A was actionable, B showed protection, C interrupted it and D restored it,
require both B-to-D retention proof and separate discriminating A-to-D
repair proof for the original claim. Count a repair only if the actionable
claim independently qualifies and is accepted. An actionable counterpart
at a reviewed policy bridge supplies an anchor for the ordinary repair
rules. For a single, unambiguous, continuously comparable protected-to-actionable-to-protected
branch, use discriminating proof anchored at its first actionable capture.
Waive separate retention proof for that branch only with positive
independent proof and repair acceptance for every affected caller,
at least one actual discriminating observation per actionable caller,
and compatible baseline protection. Preserve the historical loss and
change holds. Require separate protection proof across missing or Review-only
observations, an interruption after the actionable capture, and on sibling
branches. A measured split with a new protected caller carries its own
obligation. Check its inventory and independent proof against the exact
source and split captures before evaluating the group. A positively
protected source requires the reviewed `after_result` and `after_exit`
at both endpoints. An informational, Review or actionable source
requires the reviewed `before_result` and `before_exit` at the source and
`after_result` and `after_exit` at the split. Equal observations qualify
only when the reviewed assertion allows a non-discriminating result.
Before evaluating the current relationship, verify the exact proof
obligations for every earlier split caller, including callers whose current
relationship is removal. Keep historical proof references and unresolved
holds independent of current-pair evidence. Use only current-pair behavior
references to qualify removal, retirement or repair acceptance. The new
protection earns no repair credit. Preserve the original split caller identity
across every reviewed reciprocal move, including intermediate moves while
the branch stays actionable. Use that identity for later inventory, behavior
proof and removal decisions. A substituted identity leaves the original
obligation held.

For delayed protection after the reviewed A-to-B split, require an
independently reviewed A-to-C mapping of that same split. Require unique,
measured, reciprocal matched or moved relations from B to C with complete
coverage and without ambiguity, conflict or gaps. For each actionable split
caller that reaches `candidate_resolved`, require independent discriminating
B-to-C proof and retain the B caller identity across a reviewed move. A
direct informational or independently investigated Review branch can gain
protection through the same measured adjacent continuation. Require exact
B-to-C behavior under the original caller and retain any required
investigation disposition. An intervening informational or Review
observation leaves earlier actionable and interruption obligations in force.
When an informational, independently investigated or protected original
becomes actionable in one or more branches at B, evaluate each branch
separately. The union of its unique, measured, reciprocal B-to-C
continuations must equal the protected candidate set in the reviewed A-to-C
split. Require discriminating B-to-C behavior for each actionable branch
and the trusted assertion expectations for each other branch. Require
separate A-to-C group assertions and per-caller approvals bound to that
pair. When A was protected, its group assertions must match the reviewed
`after_result` and `after_exit` at both endpoints. Partial approvals earn
zero repair credit. Complete proof and approvals count one accepted original.
After a reviewed same-tree evaluator bridge, use the effective reviewed
policy counterpart as the group comparison and proof anchor. After a
protected counterpart, require retention proof with the reviewed
`after_result` and `after_exit` at both endpoints. Require separate new
repair proof when the counterpart is actionable. Fully proved uninterrupted
protection preserves the earlier acceptance without issuing fresh repair
credit. If a reviewed protected counterpart at C becomes actionable at D
and is absent at E, require a measured D-to-E missing relation and exact
D-to-E behavior proof for all affected callers, with discrimination for
the actionable caller. Keep the C-to-E protected expectations and
independent removal or retirement review separate. Bind removal or
retirement and per-caller repair approvals only to the exact C-to-E
behavior references. An informational counterpart cannot supply actionable
proof. Continue to use ordinary removal rules when there is no intervening
actionable observation. Preserve the original work identity, earlier proofs,
the ordinary non-split path and all outstanding historical holds. An independently accepted repair remains the
basis for a later recurrence through uninterrupted protection when later
observations have complete proof. Preserve that basis even when a later
review has no fresh repair approval. Count current repair credit only when
its own approvals qualify. Apply the same historical rule to a previously
accepted removal that remains continuously absent. Require a full measured
comparison, unchanged caller scope and exact current-pair removal proof and
independent review. Preserve the earlier acceptance as the basis for a
later return when current repair approvals are absent. The later review
earns no new repair credit without those approvals. Bare absence or an
interruption leaves continuity unproved. An A-to-C mapping or proof cannot discharge a weak or missing
B-to-C comparison or proof. Check each earlier actionable branch before
deduplicating current candidate IDs. A many-to-one continuation of those
branches cannot satisfy this reciprocal requirement, even with complete
group approvals. Retain the earlier actionable branch identities through
intervening protection. Their later convergence holds with or without
independent acceptance at the intervening capture. Merges spanning distinct
original tickets still follow
the ordinary merge rules. Review or residual dispositions
on another branch leave the separate protected caller obligation in force,
including open or residual work outside the batch selection. Keep the
residual visible.
Any remaining actionable successor without an accepted exception keeps the
original open even alongside an evidence hold.

Return `kind: verification`, schema, mode, baseline and candidate pins, ordered
comparison IDs, each original's history, outstanding investigations, new and
regressed IDs, next actions, separate source and combined readiness and reasons. Keep integrated and current
dependency work in `dependency_baseline_open` and `dependency_open`. Retain
06 origin pins and tickets in `carry_forward`, with a hold for carried origins
that need a retained history reconciliation.
Return 0 for reviewable evidence or a measured zero, 2 with JSON for remaining
in-mode work or holds and 1 without partial JSON for invalid requests. Report
unselected debt separately. A binding failure blocks dependent comparisons. Return deterministic next
actions for early binding, lineage and missing-catalog holds. Enforce the
64-capture request cap before expanding a typed capture slice. For `batch`,
readiness covers the selection and all newly affected controls, including
unselected callers that became actionable or lost protection. An unselected
control with a new hold remains in scope if any retained capture established
that protection. Earlier independent acceptance remains part of the history.
Track each affected new protected branch and include its unproved caller
controls even when the original work ID falls outside the selection.
For `final`, it covers every original, additional issue, investigation disposition
and required dependency proof. For `change`, unchanged existing debt is reported
separately and does not count as a regression. Do not equate a clean change
with an empty backlog. Count a repair
only after independent acceptance in the owning workflow. This command does not
make a signed decision or turn supplied references into trusted proof.

### Maintenance after cleanup

Use `change` mode on a proposed change against the last reviewed base. Report
pre-existing debt separately. Any new actionable finding, increased exposure, lost protection,
unresolved comparison or narrower coverage prevents a clean regression result,
including when a residual disposition is valid. Preserve a change hold for
a regression observed since the active baseline even if recovery later
receives independent acceptance. Keep a resolved regression from an earlier
reviewed objective in history without applying its change hold to a later
clean objective. After independent reconciliation, classify new work and
unchanged debt in change mode against the active reviewed baseline. Require
measured, reciprocal continuity across adjacent observations and resolve
coverage and comparison holds before reporting unchanged debt. The historical
regression alone does not establish fresh loss. Keep measured losses since
the active baseline and returns after independently accepted removal in
scope. Preserve original work identity, prior observations, regression history
and independent dispositions. Batch and final continue to use the retained
work and evidence for review.
Do not silently accept a new baseline after a failed check. A scanner upgrade
requires an adjacent same-tree pair across linked objectives. Retain the
last full prior-policy execution and start the new objective with a fresh
full execution under the new policy. Require independently measured
full coverage on each side, even with zero observations, and the reviewed history prefix. Scope each
`reconcile` disposition to those adjacent capture references and their
comparison ID. Require a one-to-one successor for each retained original,
the original Finding ID and the continued caller obligations. Require reverse
uniqueness so two originals cannot share the same reviewed successor. Use the reviewed
new-policy counterpart as the comparison anchor for later executions
while preserving the original identity and first-seen history. Simultaneous
source and evaluator changes, ambiguous relationships and missing bridge
proof hold readiness. Track newly detectable issues separately from newly
introduced ones.

[Periodic Audit](../../../../docs/README.md#recurring-security-maintenance) uses fresh
advisories even on a stable tree. New dependency work returns to the first step.
Repeated coverage gaps in supported fixtures warrant a product regression test.
Keep scheduling and dependency detection changes outside this stack.

### Three-capture control

At A take the integrated baseline with two actionable callers in one group.
At B move the helper. Protect the first caller and obtain independent behavior
acceptance for that caller only. Hold the excluded second caller and add a new
observation under its own key. At C scan the integrated tree under equivalent
full coverage. Loss of the accepted protection is a recurrence linked to the
original ticket and B proof. The restored second caller remains unresolved.
Check the addition against its first observation even if absent at C.
Continuous exposure requires comparable positive observations at every step.
Missing B proof cannot establish recurrence. Without a prior match report a
new observation, subject to 07's introduction test. With uncertain history
report uncertainty. Apply the same logic to independently accepted removal
and later return. Only an independent reviewer can accept a repair again.

## Acceptance criteria

1. **AC1** — `TestScanDependencyFirst` rejects an obsolete pre-upgrade baseline,
   retains earlier observations and accepts the integrated pin. A later upgrade
   requires reconciliation. Missing combined proof holds combined readiness. Source-only mode never claims combined verification.
2. **AC2** — `TestScanRepairRescan` follows the shared helper through a partial
   repair, excluded caller, restored coverage and independently tested full result.
   Freshly verified removal advances. Bare disappearance, replay of old bytes,
   missing assertions, an independently inventoried third caller without proof,
   skipped checks or an unrelated test stay held.
3. **AC3** — `TestScanIntegratedHistory` fixes one original, introduces another
   issue and regresses the first during integration. Final comparison catches
   both. Exercise an informational, protected or Review original that first
   becomes actionable at B and is protected at C. Require comparable B-to-C
   evidence and retain the original work identity. Missing history, mismatched
   dependency proof, narrower final coverage and stale behavior evidence hold
   combined readiness. Exercise the
   three-capture control, absent acceptance, removal and return, duplicate
   operations, expired exceptions, changed evaluator and wrong-tree proof.
   Check capture, byte and edge bounds and one-over atomic rejection.
4. **AC4** — `TestScanChangeGate` covers complete zero-to-zero, zero-to-new,
   one repaired and one newly introduced, tool drift on unchanged code and a
   protected caller losing its control. Replaying identical inputs produces the
   same decisions. The signed dependency journey and repository remain unchanged.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code agent-scan-comparison...HEAD -- scan audit agent/internal/control agent/internal/comparison agent/internal/codescan/compare.go` and inspect
   `git diff --name-status agent-scan-comparison...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start `TestScanIntegratedHistory` with a failing final verification for a repaired helper whose second
   caller was excluded. Use the 05 synthetic repository, local judge stubs,
   temporary commits and independent expected outcomes for each step.
2. Implement `Verify(VerificationRequest) (Verification, error)` over 06 and
   07. Keep chronological comparison and checkpoint recomputation internal.
   Derive both from pinned inputs and the independently reviewed evidence.
3. Run the CLI end to end with offline fixtures and record a worked example for
   each mode. Check the last tree against both evidence sets, update the user
   guides, and rerun the full stack acceptance matrix.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `agent-scan-verification` on `agent-scan-comparison` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Keep the source report advisory. A request to wire signed closure needs a separate controller contract.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./agent/... ./scan/... -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/08-rescan-verification.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on agent-scan-verification. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). Two captures cannot establish prior acceptance. Retest history, exact final proof, residuals and the full offline journey.

2026-12-13 · Implementation · [Scope](#scope-and-review-shape),
[verification contract](#verification-contract) and [evidence references](#evidence-references).
Split same-package request handling, receipt encoding, history reconciliation and
proof validation to keep budget, chronology and independent evidence checks
reviewable. Make the operator's catalog and checkpoint pins explicit so the
reader can recompute the retained history without deriving trust from a report.
Retest request and receipt schema parity, all three exit paths, intermediate
capture retention, change debt and exact final-tree proof in the offline journey.

2026-12-13 · Implementation design · [Maintenance after cleanup](#maintenance-after-cleanup)
and [scope](#scope-and-review-shape). The implementation split evaluator
tests from ordinary chronology to isolate the same-tree bridge and retained
comparison anchor.

2026-12-13 · First independent review · [Evidence references](#evidence-references),
[outcome rules](#outcome-rules), [maintenance](#maintenance-after-cleanup)
and [acceptance criteria](#acceptance-criteria). Both reviewers found AC1–AC4
incomplete and passed the parent scope check. The first candidate allowed a
batch to stand in for a final scan and could reuse a prior Audit execution.
Transitions could lose caller obligations, accept ambiguous successors or
skip required coverage and inner checkpoint checks. Removal could be counted
without independent acceptance. The change gate and selected batch could
miss affected controls. The review also found missing recovery actions,
late capture-limit enforcement and gaps in residual validation and named
controls. Retest the bound records, same-tree bridge, acceptance rules,
control inventory, history recomputation and AC1–AC5.

2026-12-13 · Correction scope · [Test strategy and execution sequence](#test-strategy-and-execution-sequence).
Use retained sealed 07 captures and operator-synthetic proof for the offline
CLI replay. The native A/B/C capture generator remains paused under the
launch halt condition. The retained replay and in-memory controls provide
partial evidence for the integrated-history criterion.

2026-12-13 · Acceptance follow-up · [Evidence references](#evidence-references)
and [acceptance criteria](#acceptance-criteria). A history with an earlier
informational, protected or Review observation could qualify later repair
proof against the original capture while missing the actual actionable
behavior. Bind the proof to the first actionable capture and retain the
original identity and later policy continuity. Retest both proof bases,
missing proof, multiple transitions and retained history. Also align the
private schema and reader on review timestamp syntax for objectives and
residual dispositions. Retest zone offsets and fractional seconds,
unusable optional timestamps and the exact retained CLI replay.

2026-12-13 · Second independent review · [Evidence references](#evidence-references),
[outcome rules](#outcome-rules) and [acceptance criteria](#acceptance-criteria).
The contract reviewer passed AC1 and AC5. The standards reviewer passed AC1,
AC2, AC4 and AC5. Both withheld overall acceptance. Cap precision at nine
fractional digits to prevent rounded comparisons and evaluate residuals using
trusted capture review instants so an extension can preserve the earlier
review and check the current candidate independently. Keep a former repair
or protected control held when its only successor is an investigation.
Retest the missing pin, equivalent offsets, stale triggers and later expiry,
the retained prefix with an expired current exception, and the pure Review
successor with an investigation disposition. The native A/B/C journey
remains paused.

2026-12-13 · Third independent review · [Verification contract](#verification-contract),
[outcome rules](#outcome-rules) and [acceptance criteria](#acceptance-criteria).
The contract reviewer passed AC1 and AC5. The engineering reviewer passed
AC1, AC2, AC4 and AC5. Both withheld overall acceptance. An informational
origin could acquire protection and later lose it without holding review
or the selected batch. Carry obligations from intervening protected captures
and retain any earlier acceptance. Cached and nested evidence lookups
could undercount the reference budget. Charge each lookup before resolution
and verify dependency evidence once. Retest protection gained and lost after
the original observation, the unselected control with independent acceptance,
separate repair and retention proof across an interruption, split protection
obligations, and exact-fit and one-over reference budgets with repeated and
missing proof.
Both reviews confirmed the historical residual and timestamp corrections.
The native A/B/C journey remains paused.

2026-12-13 · Fourth independent review · [Outcome rules](#outcome-rules),
[maintenance after cleanup](#maintenance-after-cleanup) and
[acceptance criteria](#acceptance-criteria). Both reviewers passed AC1 and AC5
and withheld acceptance on AC2–AC4. A split could omit a new protected caller
when the original caller moved to investigation. Retain the new branch and
require its caller proof in both full and selected reviews. A single
continuously measured branch could qualify a repair without all independent
caller acceptances. Waive separate retention proof only after every affected
caller has independent acceptance. Preserve the change hold for a regression after the
active baseline even after accepted recovery. Retest missing new-branch
evidence, unselected batch obligations, missing caller acceptance, accepted
recovery in the same objective and a later reviewed objective. The paused
native A/B/C journey remains an acceptance evidence gap.

2026-12-13 · Fifth independent review · [Outcome rules](#outcome-rules),
[maintenance after cleanup](#maintenance-after-cleanup) and
[acceptance criteria](#acceptance-criteria). Both reviewers passed AC1 and
AC5 and withheld acceptance on AC2–AC4. A split could omit proof for a new
protected caller when the original was informational or under investigation,
or when an accepted residual covered an actionable sibling. Check the
protected caller independently of those outcomes. Change classification
could use the historical origin in place of the reconciled active baseline.
Use the active baseline for current decisions and retain the prior history
and approvals. Retest every affected split, missing proof, accepted residuals,
unchanged debt after earlier transitions, subsequent severity increases and
measured losses across the reviewed objective boundary. The native
A/B/C journey remains paused.

2026-12-13 · Sixth independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). The contract reviewer
passed AC1 and AC5. The engineering reviewer passed AC1, AC4 and AC5.
Both withheld overall acceptance. Later removal could clear missing proof
from an earlier split. Verify those historical obligations before the
current classification and keep approval references tied to their own
capture pair. Delayed protection could fail when a reviewed split continued
through reciprocal matches or moves. Require exact adjacent evidence through
the established split and retain independent group proof and approvals.
Retest missing and exact split proof with later removal, including unselected
batches, and positively measured delayed protection through a match or move.
The native A/B/C journey remains paused.

2026-12-13 · Seventh independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). Both reviewers passed AC1 and
AC5 and withheld acceptance on AC2–AC4. Two actionable branches from one
reviewed split could merge into a single protected candidate and bypass the
delayed-protection check after candidate IDs were deduplicated. Check the
earlier branches before deduplication and require reciprocal continuity.
Retest that topology even with full group approvals and retain ordinary
merge behavior for distinct original tickets. The native A/B/C journey
remains paused.

2026-12-14 · Eighth independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). Both reviewers passed AC1
and AC5 and withheld acceptance on AC2–AC4. A split branch could lose its
caller identity when it moved while still actionable. Preserve the original
caller through each reviewed reciprocal move so later proof and removal
address the correct obligation. Retest both later protection and removal
using the original and substituted caller identities. The prior
same-origin convergence correction was present. The native A/B/C journey
remains paused.

2026-12-14 · Ninth independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). Both reviewers passed AC1
and AC5 and withheld acceptance on AC2–AC4. The check could hold an
informational or reviewed Review branch that gained protection directly
after a split despite exact adjacent behavior and complete group proof.
Recognize the measured reciprocal continuation and preserve the original
caller, independent investigation and approvals. Retest matches and moves,
missing or substituted caller proof, later removal, change and unselected
batch. Preserve discrimination and interruption holds for earlier actionable
work. The native A/B/C journey remains paused.

2026-12-14 · Tenth independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). Both reviewers passed AC1
and AC5 and withheld acceptance on AC2–AC4. A later protected observation
could replace an unresolved one-to-one investigation in the active check.
Retain obligations by original and comparison across topology and
disposition changes. Retest absent earlier and later dispositions and both
present, ordinary moves, selected and unselected affected batches, later
protection, retirement and linked objectives. Check retained investigations,
readiness holds and zero repair credit. The native A/B/C journey remains
paused.

2026-12-14 · Eleventh independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). The engineering reviewer
passed implementation with AC1, AC2, AC4 and AC5. The contract reviewer
passed AC1 and AC5 and failed AC2–AC4. Both withheld overall acceptance.
An original that first became actionable during a reviewed split could
hold despite complete per-branch proof. Reconcile the full set of reciprocal
continuations and keep group evidence and approvals separate. Retest single
and multiple actionable branches, missing proof, partial and full approvals,
moves, convergence, investigated origins and linked baselines. Keep split
recovery logic and its focused matrix tests in two same-package files so the
existing matrix stays within its line limit. The native A/B/C journey
remains paused.

2026-12-14 · Twelfth independent review · [Outcome rules](#outcome-rules)
and [maintenance after cleanup](#maintenance-after-cleanup). The contract
reviewer passed AC1, AC2, AC4 and AC5 and failed AC3. The standards reviewer
passed AC1 and AC5 and failed AC2–AC4. A later fully proved protected review
without fresh approval could discard the earlier acceptance needed for
recurrence. Preserve the historical acceptance through continuous proved
protection while evaluating current credit separately. A reviewed same-tree
policy bridge could also leave a first-actionable split held despite exact
proof. Anchor the group to the effective reviewed policy counterpart and
retain the original work and prior evidence. Retest recurrence after
protected review, return after a fully reviewed continuous removal, and
split recovery with complete and missing proof across
a reviewed evaluator bridge. The native A/B/C journey remains paused.

2026-12-14 · Thirteenth independent review · [Outcome rules](#outcome-rules),
[maintenance after cleanup](#maintenance-after-cleanup) and
[scope](#scope-and-review-shape). Both reviewers passed AC1 and AC5 and
failed AC2–AC4. They confirmed the prior corrections and withheld acceptance.
A protected counterpart after a reviewed policy bridge could require
incompatible repair evidence. Use retention evidence for the protected
counterpart and preserve earlier acceptance without fresh credit. An
intervening protected observation could also erase earlier actionable split
lineage and allow later convergence. Check each earlier branch regardless
of approvals at the intervening capture. Retest protected bridge continuity
and convergence with and without earlier approval. Keep the focused
continuity cases in a new same-package test file so the existing matrix
stays within its 700-line limit. The native A/B/C journey remains paused.

2026-12-14 · Fourteenth independent review · [Outcome rules](#outcome-rules)
and [acceptance criteria](#acceptance-criteria). Both reviewers passed AC1
and AC5 and failed AC2 and AC3. The contract reviewer failed AC4 for
incorrect repair credit. The standards reviewer passed AC4 because the
recorded loss still held the change gate. Both withheld acceptance. A
reviewed removal could accept C-to-E protected proof after actionable D
without independent D-to-E evidence. Require measured absence and
discriminating actionable behavior on D-to-E while keeping C-to-E
protection, removal and approvals on that pair. Retest missing or
substituted proof, full and partial approvals, retirement, return, active
change loss and uninterrupted reviewed removal. Both reviewers confirmed
the prior corrections. The native A/B/C journey remains paused.
