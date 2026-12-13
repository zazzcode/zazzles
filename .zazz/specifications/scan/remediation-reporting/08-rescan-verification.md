# 08 — Verify repairs by rescanning and keep regressions out

## Capability and required reading

Give a coding agent a repeatable way to decide what to fix next and what is
ready for independent verification. Read [07](07-revision-comparison.md#comparison-contract),
[the typical workflow](../../../../docs/dependency-remediation-flow.md#from-prediction-to-verified-repair),
[behavior requirements](../../agent/framework-rebuild/application-verification.md#acceptance-contract)
and [Agent boundaries](audit-review.md#agent-boundary).

## Scope and review shape

One final read-only Agent PR. Add `agent/internal/codescan/{verification,history}.go`,
`agent/internal/codescan/verification_test.go`, `agent/cli/scan_journey_test.go` and
`docs/agent/schema/zazzles.agent.scan-verification.v1.schema.json`. Modify `agent/cli/cli.go`,
`docs/agent/{code-scan-evidence,how-it-works}.md`, `docs/dependency-remediation-flow.md`
and `docs/scan/ci.md` for usage and evidence limits.
No background scheduler, CI workflow changes, application edits, automated model
calls, test runner, signing keys or changes to the dependency engine.

## Verification contract

`remediate scan-verify REQUEST.json` accepts schema `zazzles.agent.scan-verification/v1`,
`mode` (`batch`, `final` or `change`), repository identity, ordered `captures`
(06 binding requests), selected work IDs, trusted capture references, reviewed
relationships, `behavior` evidence references and optional `dependency` references.
The first capture is the immutable source baseline. The last is the exact candidate.
Every intermediate accepted capture is retained. Reject reversed lineage, duplicate
steps, a skipped parent, an empty candidate sequence or substituted objective.
Bind the ordered chain to the trusted run record supplied independently of the reports.

Apply [06 bounds and ordering](06-agent-intake.md#shared-agent-limits-and-results).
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
from the retained job record. Each step names the prior capture ID. A fresh
run on identical inputs can yield identical artifact bytes. Require distinct
trusted execution records for the final and batch scans, even on the same commit.
A second invocation of the renderer has no scan execution record.

Each behavior reference binds work ID, caller, assertion ID, expectation,
before and after observations, test artifact SHA-256 and verifier identity.
Each dependency reference pins an existing independently accepted Audit result,
its coverage scopes, revision and tree. Missing references or assertions that
cannot be checked remain holds. Do not authorize actions from these references.
The new command emits review evidence only.

The trusted operator supplies a private catalog keyed by digest from independent
job and review records. Resolve all evidence by exact reference, without fetching
URLs or executing tests. Verify the expected caller set even for callers absent
from Scan. Match each assertion to both run pins, commit/tree pairs, harness,
test identity, successful setup and teardown, execution count, no skips,
expected and actual exits and results, and a discriminating control where
applicable. Require independent review of behavior, mapping exceptions, removal,
retirement, investigation and acceptance. Reject self-asserted pass flags as proof.
Unverifiable references hold the affected item. Reuse the existing workflow's
decisions by reference. This adapter neither signs nor grants authority.

The operator retains append-only `history` in private storage, including items
removed from active work. Supply its independently pinned head and prior records
for later changes. Keep each original work and ticket reference, side pins, ordered
comparison IDs, zero or more candidate Finding IDs per observation, reverse links,
relationship basis, holds, proof and independent disposition. A missing caller
has an observation with an empty candidate set. Recompute from bound inputs,
including the first-seen base of every addition. A linked new objective after an
upgrade preserves previous obligations and accepted outcomes. Missing continuity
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
| Operation intentionally eliminated or replaced | Require a reviewed before/after mapping, explicit continued caller coverage or authorized caller retirement, comparable completed checks and tests proving the intended change. Only then may a 07 missing relation advance |
| Same claim remains, newly observed actionable claim or lost protection | `open`, include the affected work and next repair or investigation |
| Unexplained disappearance, incomplete split, changed evaluator, stale receipt or missing behavior evidence | `held`, name the evidence needed and the affected callers |
| Complete zero-to-zero with no baseline work | `no_findings_in_scope`, zero repairs. An unmeasured zero stays `held` |

Record accepted residual risk separately with owner, reason, affected scope,
evidence and review trigger or expiry checked against a pinned review instant.
Keep it visible and outside repair counts. Missing or expired acceptance holds
review. A valid exception permits review with residuals, never a clean result.
Unresolved investigations block final readiness. Any remaining actionable
successor without an accepted exception keeps the original open even alongside
an evidence hold.

Return `kind: verification`, schema, mode, baseline and candidate pins, ordered
comparison IDs, each original's history, outstanding investigations, new and
regressed IDs, next actions, separate source and combined readiness and reasons.
Return 0 for reviewable evidence or a measured zero, 2 with JSON for remaining
in-mode work or holds and 1 without partial JSON for invalid requests. Report
unselected debt separately. A binding failure blocks dependent comparisons. For `batch`, readiness covers the selection and all newly affected controls.
For `final`, it covers every original, additional issue, investigation disposition
and required dependency proof. For `change`, unchanged existing debt is reported
separately and does not count as a regression. Do not equate a clean change
with an empty backlog. Count a repair
only after independent acceptance in the owning workflow. This command does not
make a signed decision or turn supplied references into trusted proof.

### Maintenance after cleanup

Use `change` mode on a proposed change against the last reviewed base. Report
pre-existing debt separately. Any new actionable finding, lost protection,
unresolved comparison or narrower coverage prevents a clean regression result.
Do not silently accept a new baseline after a failed check. A scanner upgrade
requires a same-tree comparison under both policies before comparing the change.
Track newly detectable issues separately from newly introduced ones.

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
   both. Missing history, mismatched dependency proof, a narrower final scan and
   a stale behavior record cannot produce combined readiness. Exercise the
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
2. Implement `Verify(VerificationRequest) (Verification, error)` and
   `History(captures []Intake) ([]Comparison, error)` over 06 and 07. Recompute
   comparisons from pinned inputs. Never accept an externally supplied pass flag.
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
