# How the remediation framework works

[Framework overview](README.md) · [Run a remediation](running-a-remediation.md) ·
[Command reference](workflow-preview.md)

The default skills guide a coding agent through a plan and reviewed phases.
The opt-in workflow adds a Go controller and a signed record for each dependency
finding. This page describes that redesign and the boundary with Code Scan.

## Follow one finding

```text
Saved Audit evidence → qualified associations → strategy and reviewed plan
                                                  ↓
                         baseline behavior → candidate trial
                                                  ↓
                 caller changes needed? → design → API coverage → migration
                                                  ↓
                      reviewed spec → authorized change → independent checks
                                                  ↓
                          verified on the final tree or held with recovery steps
```

The agent can discover a migration before a trial or during one. If no caller
changes are needed, it skips the design branch. Each failed check leaves a
reason and the next eligible action. A refactor request starts work.

## Architecture and ownership

| Component | Responsibility | Evidence to inspect |
|---|---|---|
| Coding agent | Recognize the pattern, compare alternatives, choose work and explain tradeoffs | Reviewed plan and selected trial |
| Dependency adapter | Replay saved Audit inputs and identify common upgrade opportunities | Qualified scopes, manifest and declaration paths |
| Go controller | Check actor, signed history, workflow order, group eligibility and retry conditions | Pinned genesis, current head and next action per finding |
| Executor | Apply an authorized native dependency transaction or hand off a source change | Recorded intent, exact changed tree and recovery state |
| Independent verifier | Reconcile all targets, coverage and expected behavior on the same candidate | Detailed comparison receipts and paired checks |
| Human owner | Decide consequential specifications and publication under the selected policy | Approval of the exact reviewed artifact |

A direct version change can proceed through the ordinary trial path. If a trial
reveals a caller break, the finding stays open while the agent designs a migration,
checks API coverage and closes test gaps. For an obsolete component, compare an
alternative library with owned application code. A failed review sends the affected
artifact back for revision. Independent work continues while the decision waits.

## What the journal protects

The operator pins the starting revision, public actor keys, findings and policy.
The helper returns a digest of that initial input. Each signed event names the
previous head. The controller replays the chain and checks the role, prerequisites
and exact artifact before accepting a transition. Keep the accepted head outside
the checkout so an older valid prefix can be detected on resume.

A writer records its intent before an effect. After interruption, inspect the
actual tree and dispatch claim before retrying. A new base requires fresh evidence.
A local journal governs the integrated commands. Repository permissions and
independent reviewers still govern other edits and external publication.

## What stays local

The installer supplies a launcher, Agent and Audit executables, setup and the
same run guides in the target's skills and `.zazzles/docs/remediation/`.
The operator checks the launcher against an independently retained digest.
It verifies the tool bytes and runs temporary copies outside the target so
the native writer can enforce its tool boundary. No additional model service
is required. The application still needs its own toolchain and test harness.

## How grouping works

1. The [evidence reader](../../agent/internal/workflow/relationship_evidence.go)
   uses private snapshots of the baseline and candidate for both Audit and graph reads.
   It checks the run manifest and referenced file digests. It reads installed
   paths and full single-controller recommendations from `remediation.json`.
   Look up `recommendation_id` and include all supporting resolution or refresh
   steps in the trial. Ordered summary credits can include joint changes or
   omit copies and are unsuitable for predicting one recommendation.
   Project, ecosystem, declaring manifest and package identify a parent. A shared
   child may occur under multiple parents. Never sum those lists to count findings.
2. The [relationship index](../../agent/internal/workflow/relationships.go) joins
   copies that share a boundary. For example, if A and B share one parent and B
   and C share another, the three copies stay together while that group fits.
   Unknown paths and record-only targets retain their own unit identities.
3. The [partitioner](../../agent/internal/workflow/partition.go) first submits the
   full objective. Only an explicit v1 summary overflow on that fixed pair permits a split.
   A large unpinned request is replayed on private snapshots before splitting. It tries
   projects, workspace manifests, connected parents, shared upgrade projections,
   installed units and finally single advisories. It packs the largest estimated
   blocks first into the lighter of two requests, breaking ties by canonical key.
   Only an overflowing request is split again. A singleton overflow stays held.
4. The [verifier](../../agent/internal/workflow/comparison.go) checks every child
   against the same pinned sides, binding, detail hashes, rows and outcomes. It
   requires an exact union of the parent targets. If one child fails, the command
   emits no partial receipt. Retain the entire `parts` array for replay.

An explicit manifest pin rejects missing or altered referenced files. A valid
manifest without a graph falls back to project and unit grouping. The private
reader currently accepts up to 64 MiB per artifact and 256 MiB in total.
For older comparison requests without this pin, a successful single comparison
keeps its original output. An overflow uses available graph hints or falls back
to grouping by project and unit. Missing hints never waive verification.
The public 1 MiB objective input and detail limits remain in force.

## Where Code Scan fits

The [mixed program](remediation-program.md#unattended-mixed-runs) preserves two
sets of evidence. The dependency controller understands Audit scopes and versions.
Code Scan findings require their own identifiers, coverage checks, behavior tests
and independent rescan evidence. The current integration is a handoff. A common
revision links the results without converting a code finding into a dependency.
