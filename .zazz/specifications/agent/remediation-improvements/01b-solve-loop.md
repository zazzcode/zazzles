# 01b — Dependency-remediation solve loop

## Capability

Apply inexpensive, approved dependency changes in batches on disposable copies. Resolve each batch
once, compare its actual dependency inputs against a frozen advisory feed and keep only verified
progress. Split failing batches to learn which changes are viable. Run the full behavior suite on
the combined result and hand measured residuals to planning and independent review. Use the private
attempt ledger to order tactics on later runs.

## Required reading

- [Framework 13 retained trials](../13-resolved-candidate-retry.md#runtime-and-evidence-contract)
  and [the frozen Audit profile](01a-audit-loop-profile.md).
- [Native candidate isolation and exact apply](../11-native-candidate-planning.md#selection-planning-and-exact-apply),
  [resolved verification](../12-compare-phase-verification.md#rules-the-skills-must-carry), and
  [plan review](../09-plan-review-gate.md).
- [Agent execution discipline](../../../docs/agent-execution-discipline.md#verification-discipline)
  and [testing standard](../../../standards/testing.md).

## Invariants

- A run pins its starting revision, authoritative inputs, complete Audit build and source coverage,
  frozen snapshot, objective, allowlist, isolated resolver recipe and deciding checks.
- The controller tries only approved actions. Release-age and supported stable-version policies
  apply to every result. Runtime and major-line changes, out-of-range overrides, application edits
  and unsupported recipes become residuals. Their approval belongs to a separately reviewed plan.
- Every batch starts at the last accepted checkpoint. Rejected trials and their writes remain
  disposable. A retained checkpoint has zero introduced or inconclusive whole-workspace findings,
  zero expansion of affected production reach and no disallowed writes.
- Full behavior verification and a fresh independent whole-project Audit gate the exact combined
  head through the established review and closeout process.
- Evidence and learned ordering are private by default. A ledger can reorder permitted work.

## Scope and review shape

One draft PR from `remediation-01b-solve-loop` to `remediation-01a-audit-loop-profile` in the
same worktree as PR #115. The Audit profile lands in its own parent review unit. Later specs
consume measurable results and retain ownership of hosted CI and publication policy.

| Path | Change | Purpose |
| --- | --- | --- |
| This spec | New | Framework solve-loop contract |
| `agent/internal/nativecandidate/cli.go` | Modify | Expose batch mode without changing Framework 13 retained replay |
| `agent/internal/nativecandidate/batch*.go` | New | Deterministic planning, checkpoint transitions, bisect, verification and ledger |
| `agent/testdata/native-candidate/` | Add fixtures | Offline execution, rollback and repeat-run ordering |
| `agent/assets/skills/zazzles-dependency-remediation/process/` and its plan templates | Modify intake, planning and verification routing | Produce a residual plan using measured batch evidence |
| `docs/agent/running-a-remediation.md` | Modify | Document invocation, outcomes and evidence |

Keep the diff in those paths. Cross-run publishing, remote automation, general package-manager
qualification and enabling a recipe that lacks trusted execution evidence belong to their owning
contracts. An unsupported recipe can never claim savings or a verified clear.

## Decisions and behavioral contract

1. **Pin before planning.** Verify the original capture through a gated self-comparison,
   freeze its complete advisory snapshot with the separate Audit profile, and bind a deterministic
   check harness and resolver recipe. A missing frozen source or deciding check ends the run as
   unmeasured with evidence. Store the check script and its hash, observation criteria, exact tool
   and image identifiers, and an explicit per-run service and scratch lifetime.
2. **Derive approved work from Audit.** Map exact advisory and installed-copy IDs to approved
   recipes using the validated digest and remediation facts. The default tiers are lock-only
   refresh within range, parent patch or minor, then an explicitly approved in-range override.
   Tie-break by advisory priority, route and stable ID. Keep an atomic action group when several
   selectors must move together and give every skipped item a reason. No network research or
   model is needed to select actions.
3. **Keep only measured progress.** Run each group in a disposable replay of the checkpoint,
   verify the actual managed inputs and compare against both the checkpoint and original
   baseline with the same snapshot. Require strict progress on at least one outstanding
   approved unit, preservation of previously verified clears, and the whole-workspace gate.
   Run fast checks only when the dependency evidence passes. Preserve the exact successful
   postimages and one checkpoint per retained batch. If a larger batch regresses or fails fast
   checks, split its ordered atomic groups into deterministic halves and test them within the
   remaining budget. If the first half is kept, test the second half from the updated checkpoint.
   A singleton, unchanged candidate, exhausted branch of the split or owner-policy hold yields
   a named residual. Missing or inconsistent evidence stops the run instead of bisecting it.
4. **Make behavior failures observable.** Capture deciding command, input digest, underlying
   step status, counts and exit code. Refuse an empty test selection and any masked lower-level
   failure despite a zero wrapper status. Pin a deterministic deciding form when as-written
   checks are flaky and retain the observed instability separately. Clean up child
   processes, services and trial trees on every exit, including cancellation.
5. **Verify the combined state.** Run the full pinned deciding suite once on the combined
   checkpoint after normal success. If it fails, use bounded replay of exact accepted changes to
   isolate the failure, retaining the actual commands and evidence. Record interactions that
   cannot be isolated without exceeding budget. A derived prefix or replay can be offered only
   if the whole-workspace gate and full deciding suite pass for its final bytes. An exhausted
   or failed recovery keeps the inspected result as evidence and withholds selection.
6. **Use the ledger for ordering.** Write a versioned append-only record per attempt with
   ecosystem, compatible resolver and scope, route, batch size, policy and input identity,
   outcome, cleared count, resolver/Audit/check wall time, and optional measured token use.
   A later run may use only compatible records to break ties inside approved tiers. Order by
   measured success and cost per verified clear with a stable initial default. A prior clear
   cannot satisfy a gate on the current bytes. Consume a sealed ledger snapshot per run to
   avoid concurrent changes to order. Malformed or incompatible history falls back to the
   deterministic default and is logged.
7. **Plan the residue.** Output accepted checkpoints with exact postimages, a complete list of
   remaining Audit units with disposition, the full-suite receipt and review links. Route only
   remaining unresolved or owner-held work into phase planning. Independent review checks
   exact-head proofs, override rationale and residual dispositions. The fresh closeout Audit and
   the existing publication controls still apply to the resulting head.

The run stops when the objective is verified, when no approved group can make progress, at the
attempt or elapsed-time limit, or on evidence failure. The pinned run request requires explicit
attempt and wall-time ceilings, charges failed and bisected attempts, and reserves time for the
full suite and cleanup. A checkpoint is durable only when its complete receipt and exact postimages
have been saved. Report the reason, state and residue even on handled timeout or cancellation.
Record routine decisions and gaps in the run evidence so the run proceeds unattended.

## Agent implementation rules

Work on this layer only after its immediate parent's interface is verified. The lead assigns the
controller and installed workflow documentation to disjoint contributors, owns integration and the
PR, and obtains a fresh verification and review. Use the same worktree for phases and keep benchmark
apps independent and disposable. Consume existing Audit outputs and safe-apply boundaries. If
a qualified recipe lacks evidence, log the hold and continue other approved groups. Ask the owner
only for a contract or authorization change outside this run.

## Acceptance criteria and test strategy

| ID | Verification |
| --- | --- |
| AC1 | `TestBatchSolveKeepsOnlyVerifiedProgress` uses synthetic approved actions. One unsafe group introduces a dependency and splits. Only a safe half advances the checkpoint. A remaining held unit is explained. Wrong inputs, a moved policy, new production reach, no progress and exhausted budget hold or stop with the expected reason. |
| AC2 | `TestBatchChecksAndRollback` injects a masked fixture failure and an empty test command, then a combined-only interaction. Verify failure propagates, the normal full suite runs once, and each recovery candidate gets a fresh gate and full check before selection. A canceled attempt leaves no child or disposable service running. |
| AC3 | `TestBatchLedgerReplay` runs the same eligible work twice. A sealed compatible ledger changes order deterministically, while a corrupt or incompatible ledger uses default order. An earlier success cannot select a currently failing result. Check stop accounting and record replay against saved checksums. |
| AC4 | Use the built Audit profile and a qualified frozen native fixture. Review an exact checkpoint, reapply the reviewed bytes on an independent disposable base and re-audit it. Assert the new and inconclusive counts, residual plan and receipt hashes. This is the gate before paid or hosted fixture work. |
| AC5 | Run vulnerable-node-fixed, then vuln-nextjs-fixed, then NodeGoat-fixed from its saved Audit bundle and baseline. NodeGoat-fixed is the main acceptance run. Pair the current and proposed flows on the same base SHA, Audit build and source coverage, objective, environment, check definitions and stop conditions. Use the December 11 timing records and collect a matched control when a record is partial or the current run stopped before execution. Compare findings-available to verified-candidate time, separating hosted wait, and record approved/cleared/residual/new/inconclusive counts, behavior and review results. The target is at most 50% of the paired current time, at least equal clearance, no new check failures and zero false clears after fresh independent re-audit. An interrupted control is separate evidence. Repeat NodeGoat with the first run's ledger and report time and result deltas. |

Record cold and warm cache measurements separately. Use application names and timing only in
acceptance evidence. Synthetic fixtures represent reusable dependency and behavior patterns.

## TDD entry point and execution sequence

1. Start with AC1's newly affected group and safe half. Implement the decision function and bind
   it to the A8 offline comparison and Framework 13 evidence readers.
2. Add checkpoint replay under budget, then fault propagation, teardown and combined verification.
3. Add the ledger reader and writer, then residual handoff and the workflow entry point.
4. Run the offline fixture, verify the exact committed implementation independently and start the
   ordered benchmark. Keep the PR draft with any unsupported recipes or unmatched controls recorded.

Starting interface, with internal names adaptable to existing abstractions:

```go
func runBatches(ctx context.Context, run approvedBatchRun) (batchRunReceipt, error)
func nextBatch(queue []approvedActionGroup, history ledgerSnapshot) approvedBatch
```

Keep the mutable queue inside a run. Isolate resolver scratch state from retained inputs and evidence.

## Definition of done

- [ ] A8 and Framework 13 interfaces are verified at the immediate parent.
- [ ] AC1–AC4 pass, including fresh independent verification and exact-head PR review.
- [ ] AC5 has matched, independently verified evidence and reports all acceptance measures.
- [ ] Every residual, failed check and missed benchmark has a cause and an evidence link.
- [ ] The draft includes only this review unit and contains no private benchmark artifacts.

## Open questions

None for authoring. Log unsupported recipe or missing control evidence as a benchmark gap.

## Run log protocol

Append commands, resource bounds, checkpoints, trial cleanup, ledger snapshots and independent
results to `.zazz/ephemeral/remediation-01b-solve-loop-run-log.md`. Keep account and app metadata
in that record and attach only redacted summaries to the draft.

## Agent implementation prompt

> In `remediation-agent-sca-mvp`, verify branch `remediation-01b-solve-loop` is based on
> `remediation-01a-audit-loop-profile`. Read this spec and the prerequisites, then work through AC1–AC5.
> The lead owns branch state and uses disjoint contributors for the controller and workflow.
> Record decisions, outages and evidence in the local run log. Keep the run unattended and private.
>
> Verifier prompt. Read this spec independently and pin the reviewed head and immediate parent.
> Reproduce AC1–AC4 and independently compare the paired AC5 records. Check an unsafe batch,
> a combined-only failure, ledger-driven ordering, an exact replay and a fresh closeout Audit.
> Report command outcomes, missing evidence and residuals. Leave implementation files untouched.

## Implementation and review change log

The initial operator entry point is `native-candidate batch` with a pinned
`zazzles.native.batch-plan/v1` document. It uses a trusted offline OCI driver and
explicit release approval for lock-only npm refreshes. The controller records other
route dispositions until their isolated resolver profiles qualify.
