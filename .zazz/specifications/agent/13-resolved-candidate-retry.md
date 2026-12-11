# Framework 13 — Retry and verify resolved dependency candidates

## Capability

Given an operator-approved sequence of isolated native trials, the Framework uses Audit’s
resolved-lockfile gate to decide whether to advance, stop for evidence or owner review, or
verify a candidate. It retains the evidence for every attempted slot and reports the remaining
findings. A bounded repair and a whole-workspace production threshold can have different
outcomes for the same resolved candidate.

## Required reading

- [Framework 11 qualification, selection, and apply](11-native-candidate-planning.md#selection-planning-and-exact-apply)
  and [Framework 12 verification](12-compare-phase-verification.md#rules-the-skills-must-carry).
- [PR #113](https://github.com/zazzcode/zazzles/pull/113) and
  [PR #115](https://github.com/zazzcode/zazzles/pull/115).
- [Changed tree projection](../audit/13-agent-ready-output/06-changed-tree-projection.md)
  and [Audit comparison and capture](../../../docs/audit/query.md#capture-context).
- [Native helper architecture](../../architecture/remediation-skills.md#optional-native-candidate-helper),
  [standards index](../../standards/index.yaml), and
  [verification discipline](../../docs/agent-execution-discipline.md#verification-discipline).

## Invariants

- Every attempted slot uses the original verified baseline, pinned Audit binary, resolved
  dependency inputs and one frozen advisory feed. Rejected and successful postimages are never
  inputs to a later attempt in the same run.
- Only entries in the independently approved, hash-pinned plan may run. The gate cannot
  synthesize a version, change a scope or release policy, or grant owner approval.
- An Audit hold remains a hold even when the requested advisory clears. A bounded pass and
  passing behavior checks cannot satisfy an open whole-workspace production threshold.
- Evidence stays local and is bound to the evaluated bytes. VCX source, lockfiles, plans,
  diffs, receipts, logs, and the app candidate stay out of Git and remote review.
- Existing proposal issuance, exact reviewed apply, and fresh closeout requirements continue
  through their existing entry points.

## Scope and review shape

One draft PR from `agent-13-candidate-retry` to `fix-vcx-remediation-gaps`, based on PR #115
at `59eca9a7`. Both branches use the existing `remediation-agent-sca-mvp` worktree. PR #115
targets `stage`, which has merged PR #113.

| Path | Change | Purpose |
| --- | --- | --- |
| This spec | New | Retry, evidence, and acceptance contract |
| `agent/internal/nativecandidate/cli.go` | Modify | Route the opt-in `solve` command |
| `agent/internal/nativecandidate/solve*.go` | New | Plan validation, attempt selection, retained evidence and scoped verification |
| `agent/internal/nativecandidate/compare_gate*.go` | New | Read-only Audit gate and its contract tests |
| `agent/internal/nativecandidate/compare.go` | Modify if needed | Share the bounded Audit execution primitive |
| `agent/internal/nativecandidate/evidence.go` | Modify | Observe the solve deadline between bounded copy operations |
| `agent/assets/skills/zazzles-dependency-remediation/guides/native-candidates.md` and `docs/agent/running-a-remediation.md` | Modify | Describe invocation, receipt format, and routing |
| `agent/testdata/native-candidate/` | Add synthetic fixtures if needed | Exercise the supported replay contract |

Scope is restricted to the named paths. This slice uses the proposal’s frozen-feed retry idea
through a retained-evidence entry point. Operators prepare native trials individually using
qualified recipes and isolated tooling, then supply their sealed results. The command cannot
launch a new package-manager recipe. General resolver qualification, multi-batch accumulation
and bisection, adaptive ordering across runs, advisory-feed acquisition, and automatic app
publication are out of scope.

The December 11 cross-app handoff informs three boundaries here. D1 applies to retry inside
disposable trials. Any introduced advisory holds that candidate, even if a later PR could clear
it. E1 and E2 require the same baseline, objectives, binary and feed for the entire run. A
re-pin requires a separately approved plan and new output directory. This command retains
evidence on a handled stop. Resuming interrupted runs, combined-branch delivery and review
ordering belong to their own specifications. For F1–F5, a passing check requires a meaningful
observation on both sides. Request generation (B1), Composer counting and multi-range predicates
(A1–A2), a Composer ecosystem guide (C1), and hosted CI classification (G1) are follow-ons.

## Decisions

1. Keep an explicit ordered list because retry must never widen the owner’s allowed changes.
   Entry IDs must be unique. A slot marked as needing owner approval stops the loop before
   its bundle or behavior receipts are opened.
2. Prove the baseline by gated self-comparison without an objective. This lets a baseline
   carry genuine remaining findings while requiring complete, stable whole-workspace evidence.
3. Use the gate separately for the approved repair objective and a required final production
   threshold. This preserves the narrower promise while making a remaining production
   blocker visible. Use the same pair for both checks.
4. Use existing native trial and comparison boundaries. The retained-evidence controller
   consumes independently pinned observations so the opt-in npm fixture dispatcher and
   other ecosystems can keep their existing qualification policy.
5. Pick the first eligible slot in plan order whose repair gate and required behavior
   checks pass. This makes results repeatable even when several alternatives have already
   been materialized.

## Runtime and evidence contract

`native-candidate solve --plan FILE --plan-sha256 HEX --out NEW_DIR` is a local operator
command. Use a trusted Audit executable via the existing helper setup. The caller supplies the
SHA-256 from the approval record. The plan root and output directory are separate. Resolve
input handles beneath the plan directory using the existing bounded file readers, reject
symlinks and path traversal, disallow overlap with the output or Audit executable, and keep
output private. Validate the plan before attempting a slot. Use the helper’s existing
attempt and time ceilings. Count a started slot once and include the baseline and gate work
in the total deadline. Observe cancellation while copying multi-file evidence.

The strict JSON plan uses schema `zazzles.native.solve-plan/v1`. It pins the Audit binary
digest, baseline bundle identity and handle, the two objective files with their SHA-256 values
and canonical Audit objective IDs from a baseline self-comparison,
the baseline dependency input SHA-256s, the exact paths that may change, the required behavior
check IDs, and a bounded ordered list of slots. Each slot has a unique ID and approval status.
An approved slot identifies a baseline-derived isolated trial, its assessed capture, a complete
inventory of the resolved dependency inputs with SHA-256s, and the baseline and candidate
behavior observations for the required checks. A slot that requires approval carries only its
ID and approval status. Use strict decoding, bounded relative handles and size limits. The
documented concrete JSON shape and a test fixture must agree. The plan itself is the trusted
operator attestation that retained trials ran in isolation and that behavior receipts describe
actual checks. Bind its claim to bytes by matching capture input inventories, protected inputs,
the frozen feed and baseline bundle. A passing receipt supplies the check ID, exact baseline
and candidate input-set digest, and the observed exit status for each. Missing, duplicated,
skipped or mismatched observations cannot pass. Require the same pinned deciding-check
definition on both sides and a positive execution count for a check that selects tests. A
failed underlying step remains a failure even if a wrapper returns zero. A flaky check
needs an operator-pinned deterministic deciding form on both sides. Hosted CI state does
not count as a behavior receipt. The command reports what those receipts prove.

Use `audit compare --gate --format jsonl`. Exit 0 means pass. Exit 4 is a hold only when its
typed diagnostic accompanies a valid, identity-bound comparison. Retain the raw JSON lines
and reason codes, and check IDs, status and expected gate semantics before using them.
The response objective ID must equal the one approved in the plan. A diagnostic that conflicts
with the saved rows cannot authorize retry. Other exit statuses, missing evidence, changed
feed or build, scope or policy mismatches, inconclusive results, cancellation and invalid
tool output stop without selecting a candidate.
Never classify a malformed exit 4 as a known hold.

| Outcome | Next action |
| --- | --- |
| Repair gate holds only for new advisories, expanded affected production reach, or a still-open repair objective | Record the hold and try the next approved slot within the budget |
| Repair gate passes, required behavior check fails | Record the failed check and try the next approved slot within the budget |
| Repair gate and required behavior checks pass | Evaluate the production threshold on this same pair and stop |
| Production threshold holds only because it is open | Report the verified bounded repair and residuals, with the candidate still held |
| A slot requires owner approval, or evidence is incomplete or inconsistent | Stop immediately with a specific reason |
| No eligible slots remain, or the attempt/time budget has run out | Stop with the applicable exhaustion reason and retain completed attempt evidence |

Each started slot records its ID, preimage and postimage input digests, actual resolved
lockfile or Python pin bytes, available comparison and behavior receipts, and the reason for
its disposition. Record missing evidence explicitly. The report refers to the full raw
comparison rows for remaining findings, retaining scope, precision, advisory or row identities
and reasons using Audit’s output. On failure before a comparison, the baseline supplies the
last verified account of remaining findings. Publish attempt evidence and a versioned summary
with atomic writes. Reject an existing destination and keep completed records on handled
timeout or failure. Keep app bytes out of stdout. CLI exit 0 requires both an accepted repair
and a passed production threshold. Exit 4 represents a complete held result. Invalid input or
an operational failure exits nonzero without an eligible result.

## Agent implementation rules

Verify the same checkout, the stacked branch, the pinned parent, and the preexisting dirty
paths before editing. Use `spec-driven` and match the standards to touched files. Run scoped
commands from the worktree root. Keep the run log append-only. The lead owns commits, pushes,
draft creation, integration and evidence. Two contributors may work in parallel on this slice.
The gate contributor owns `compare_gate*.go` and any approved change to
`compare.go`. The loop contributor owns `solve*.go`, `cli.go`, and its documentation.
The lead serializes overlapping edits. An independent verifier and PR reviewer receive fresh
context. Stop and surface a contract-changing discovery, an unavailable required evidence source
or a request for an unapproved recipe.

## Acceptance criteria and test strategy

| ID | Behavior and verifying evidence |
| --- | --- |
| AC1 | `TestSolveRetryAndStops` rejects a first approved trial with a newly affected dependency, accepts the second under the repair objective, and leaves the production threshold open. All calls use the original baseline and same feed. A third slot is never evaluated. Run the same table through exhaustion, owner-required and evidence-error cases, including a failed behavior check followed by an eligible slot. |
| AC2 | `TestSolveEvidenceBinding` proves the CLI retains locks or pins, gated comparisons and behavior receipts by attempt and exposes remaining rows. Wrong digests, absent or empty checks, masked underlying failures, changed frozen evidence, and disallowed file writes cannot produce a selected candidate. Compare result paths and hashes to retained bytes. |
| AC3 | `TestAuditGateOutcome` exercises actual exit 0 and exit 4 handling, plus malformed diagnostics, mismatched comparison identity, and unexpected exits. Existing native replay and apply tests continue to pass. |
| AC4 | Run `python3 agent/testdata/native-candidate/solve-fixtures.py --audit <audit> --helper <native-candidate>` on saved npm, Python and Composer fixtures. Assert the achieved verdict and expected precision for each, including a residual or hold. Report a fixture capability hold where authoritative proof is unavailable. |
| AC5 | Run a local VCX pnpm replay with the known unsafe adapter resolution followed by the safe alternative under one pinned feed and from the same baseline. Show the first hold, the alternative’s bounded advisory-copy results, the matched behavior check set, and the still-open high or critical production threshold. Use the private PR #115 baseline and receipts. Record observed counts locally and report only a redacted outcome in the PR. |

Start with the smallest failing AC1 test. In parallel, implement AC3 against the Audit CLI’s
public contract. Then connect the CLI and evidence retention, run AC2, and exercise the saved
fixtures and local VCX replay. The final gate includes the applicable Go tests, vet, formatting
and scoped Markdown checks. Verification independently inspects receipt hashes and reproduces
the decision sequence, including the residual threshold.

Starting interfaces are adaptive. The gate adapter returns raw evidence and a validated verdict.
The controller takes an approved plan, records each decision and stops at the first terminal state.

```go
func (c AuditClient) gate(ctx context.Context, pair AuditPair, beforeID string) (gateEvidence, error)
func solve(ctx context.Context, client AuditClient, planPath, planSHA, out string) (solveResult, error)
```

## Definition of done

- [ ] One tracked contract and one draft based on PR #115 in the assigned worktree.
- [ ] Acceptance commands, receipt evidence, and uncovered cases recorded per AC.
- [ ] Independent verification and line-level PR review completed on the draft’s exact head.
- [ ] VCX acceptance checked locally and private app material excluded from the staged diff and PR.

## Open questions

None for the retained-evidence slice. A request for general live native dispatch changes scope
and requires a separately qualified recipe and explicit authorization.

## Run log protocol

Append check results, deviations and reviewer findings to the ignored
`.zazz/ephemeral/13-candidate-retry-run-log.md`. Read the latest entry when resuming work.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `agent-13-candidate-retry`.
> Read this specification, Framework 11 and 12, and the matched standards. Follow the named
> ownership split, the acceptance sequence and the run-log protocol. Keep VCX private. Return
> changed paths, AC evidence, limitations, and findings to the lead for the one stacked draft.
>
> Verifier prompt. From fresh context, identify the exact comparison base and head, run the
> named independent checks, assess each AC against the evidence, and report failures or gaps
> with affected paths. Read synthetic and public fixtures only. The lead verifies private VCX
> evidence locally. Make no implementation edits.

## Implementation and review change log

- 2026-12-11. Added the interim regression handoff boundaries for transient regressions,
  re-pinning, and deciding checks. Recorded follow-on Audit, Composer, workflow and CI scope.
- 2026-12-11. PR review added canonical objective pins, consistency checks for gate holds
  and cancellation during bounded bundle copying.
