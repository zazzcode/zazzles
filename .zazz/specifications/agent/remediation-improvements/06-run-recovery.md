# 06 — Run recovery and deciding-check evidence

## Capability

The remediation workflow resumes only work whose identity and saved evidence still verify.
It starts a successor run when a deciding pin changes, cleans up its owned processes and
records meaningful behavior checks and their failure propagation. This layer addresses E1–E4
and F1–F6 from the interim handoff. The [solve loop](01b-solve-loop.md) already requires F1 failure propagation, F3 deterministic deciding commands, F5 checksummed replay scripts and E4 teardown of disposable resources. Reuse those contracts for recovery and the wider workflow. For E1–E2, reconcile the ledger and last verified batch with the recorded base, tool, objective and evidence before resuming.

## Required reading

- [Prior exact-head workflow](05-phase-delivery.md#decisions-and-behavioral-contract) and
  [retry evidence contract](../13-resolved-candidate-retry.md#runtime-and-evidence-contract).
- Installed [run-state](../../../../agent/assets/skills/zazzles-dependency-remediation/templates/run-state.md)
  and [regression baseline playbook](../../../../agent/assets/skills/zazzles-dependency-remediation/playbooks/regression-baseline.md#verification).
- [Stack review procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md).

## Invariants

- Resume preserves the committed phase SHA, approved scope, resolved inputs, tool identities and exact verification identity.
- Any changed deciding pin begins a named successor. Reuse is evidence-scoped and recorded.
- A missing, vacuous, masked or environmentally incompatible check cannot establish a pass.
- Cleanup targets only owned resources that match the run's durable identity.

## Scope and review shape

One draft PR from `remediation-06-run-recovery` to `remediation-05-phase-delivery` in the existing
`remediation-agent-sca-mvp` worktree. This contract ships with its implementation. Scope is
restricted to this specification and the paths below.

| Paths | Change |
| --- | --- |
| Installed remediation skill `process/{01-intake,03-plan,05-implement,06-verify}.md`, `guides/{checkpoints,run-authority}.md` and `templates/{run-state,run-log,handoff-prompt}.md` | Add recovery routing, run identity, resource records and executor attribution. |
| The same skill's `playbooks/{regression-baseline,test-work-item}.md` and a narrowly scoped check/cleanup helper under `scripts/` if needed | Specify replayable evidence and prove worker teardown and test failure propagation. |
| `agent/{assets,plan_contract,phase_comparison}_test.go`, `agent/testdata/`, and `docs/agent/running-a-remediation.md` | Add synthetic recovery and verification examples. |

Changes to published commits, general process management and hosted CI classification are out
of scope. This layer records checks rather than repairing individual applications.

## Decisions and behavioral contract

1. Record run and phase identity, parent and committed HEAD, approved paths and objective digest,
   resolved inputs, framework, Audit, command, image and feed pins, pending verify steps and
   committed author/trailer evidence. On resume, revalidate those bindings, prior receipts and
   resource state. From a clean exact committed phase with incomplete Verify, rerun the pending
   verification from the same SHA and independently check prior evidence. If a dry run was
   interrupted, retain completed isolated receipts only when the full preimage and postimage
   identities still match. Rerun the interrupted step. Capture the actual executing contributor
   on any new commit and leave existing attribution intact.
2. When framework, Audit, feed, objective, accepted inputs or verification semantics change,
   write a successor run with a predecessor reference and record the old run as superseded.
   Carry over human decisions, plan prose or investigations only when the scope still matches.
   Carry over a harness definition if its content and environment pins are unchanged. Regenerate
   Audit evidence, objective bindings, dry-run verification and review decisions where their
   deciding identities have changed. Never rewrite a superseded log.
3. Persist owner tokens for workers, process groups, containers, service namespaces, checkout
   and port leases before progressing. Record termination and cleanup. A resume or stop rechecks
   ownership and startup identity before shutting down matching resources. Do not signal a
   reused PID, release someone else's port or remove an unrelated container. As a last check,
   verify deciding service endpoints are newly started for this run and probe the expected
   identity. A stale server or failed cleanup blocks verification.
4. Store the executable check definition, digest, runtime, environment, selected test count,
   stdout/stderr receipts and result for both baseline and candidate. Demonstrate that induced
   fixture failure reaches the producer, wrapper, runner hook, service start and reset response.
   An expected empty selection or a metadata-only validation warning is an explicit gap or
   unmeasured scope. Preserve actual failures even if a wrapper reports zero. Record flaky
   committed command numerator/denominator and choose a deterministic deciding form. Invoke
   the same form and pins for baseline and candidate. Treat a moved image tag as a changed
   environment.

## Agent implementation rules

Verify the assigned branch against its immediate base. Reuse the established entry points and
match the repository standards for touched paths. The lead owns branch changes, integration,
publication and evidence. Contributors edit disjoint paths if delegated. An independent verifier
reviews the exact implementation diff without editing it. Keep target evidence and run records
local. Surface missing evidence and halt when a required invariant cannot hold.

## Acceptance criteria and test strategy

| Acceptance | Evidence |
| --- | --- |
| A6.1 | Interrupted committed Verify resumes from the original SHA, with no extra application commit. A wrong SHA or digest refuses reuse. An interrupted dry run repeats only the unverified action. |
| A6.2 | Vary framework, Audit, feed, objective and environment pins in one successor matrix. Check predecessor immutability, exact carried artifacts and regenerated evidence. |
| A6.3 | An interrupted fixture leaves workers and a stale service. Cleanup stops only owned resources and works twice. A changed owner or reused PID is preserved and reported. |
| A6.4 | Inject each failure boundary in a synthetic baseline harness. Catch masked exit zero and zero tests. Reproduce one deterministic deciding form, record the original flake rate, and report a changed image digest as different evidence. |

Run `go test ./agent/...` and the scoped installed verification. Use temporary synthetic repositories,
processes and local loopback services. No hosted jobs are needed.

## TDD entry point and execution sequence

Start with a failing committed-but-unverified state replay. Add the checkpoint and successor rules,
wire stored identity and teardown into preflight, then extend the regression baseline contract.
If a helper is necessary, keep inputs as a bounded existing-run directory and two actions for
verifying ownership and releasing owned resources. Use mocked process/container adapters in tests
and keep destructive operations behind the ownership check.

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
`.zazz/ephemeral/remediation-improvements-06-run-log.md`. Read its latest entry when resuming.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `remediation-06-run-recovery`.
> Load the required reading, follow this contract and use the acceptance sequence. Keep a local run
> log and return changed paths, exact test results, and unresolved risks to the lead. Preserve the
> previous layer and existing user edits. Keep sample-specific policy and private evidence out of the diff.
>
> Verifier prompt. In fresh context, read this specification, pin the parent and exact head,
> reproduce the named checks from the synthetic fixtures and report evidence for every acceptance
> criterion. Report unverifiable or failing cases with paths. Make no source edits.

## Implementation and review change log

No contract changes recorded.
