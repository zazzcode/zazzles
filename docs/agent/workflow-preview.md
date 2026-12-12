# Remediation workflow preview

Use the opt-in preview to evaluate dependency fixes with a signed history and
reproducible local checks. The installed [automation router](../../agent/assets/workflow-preview/skills/zazzles-remediation-workflow-preview/automation.md)
is the entry for a coding agent running unattended. The default installation
still uses the [existing program](remediation-program.md). Keep each run in one
workflow with its own evidence.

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

## Try the read-only commands

From a Zazzles checkout, build the helper outside the target and preview installation.
Set TARGET to an authorized checkout and BIN to a trusted, existing tools directory.

```sh
go build -o "$BIN/native-candidate" ./agent/cmd/native-candidate
agent/install/install.sh --target "$TARGET" --skills-dir .agents/skills --workflow-preview --dry-run
```

Review the destination before installing. Use the same installer arguments with
`--yes` in place of `--dry-run` for an authorized installation. Provision
`ZAZZLES_AUDIT_BIN` and `ZAZZLES_AUDIT_SHA256` from trusted operator settings.
Keep the saved evidence directory private and immutable. The commands below use
existing input files. Stop on a failed command and inspect its diagnostic.

```sh
"$BIN/native-candidate" workflow audit-intake --input intake-evidence.json
"$BIN/native-candidate" workflow audit-objective --input objective.json
"$BIN/native-candidate" workflow audit-relationships --input baseline.json
"$BIN/native-candidate" workflow audit-compare --input candidate.json
```

| Input | Required contents |
|---|---|
| `intake-evidence.json` | Revision and tree, expected projects with members and lock digests, saved bundles and manifest and findings digests for both scopes. See [AuditIntakeRequest](../../agent/internal/workflow/intake.go). |
| `objective.json` | Reviewed bounded Audit v1 objective. Include the baseline side ID, scope, project selections and exact copy or record targets. The identity command returns the canonical objective ID and expected target keys. |
| `baseline.json` | Absolute `before_bundle` and `objective_file`, `before_manifest_sha256` from the baseline intake, `before_id`, `objective_id` and `expected_targets`. Discovery checks the side ID by comparing the saved baseline with itself. |
| `candidate.json` | The baseline fields plus absolute `after_bundle` and exact `after_id`. Side IDs come from public Audit comparisons. They are distinct from Git revisions, manifest hashes and journal pins. |

For example, a declaration can reach three selected copies while an upgrade is
projected to address only two. Inspect `parents[].reachable_copies` and
`projected_copies` separately. Trial the proposed release and keep the third
copy in scope. Compare the candidate's `verified_targets` with the reviewed keys.
Each reported declaration counts `verified_target_count` on that candidate.
`verified_outside_projection` counts verified targets on copies outside the predicted
set only when an eligible upgrade projection exists. Without a recommendation,
coverage by that upgrade is unknown. Zero counts are omitted.
A verified combined change establishes the outcome for that tree. It cannot prove
which single edit caused the improvement.

## How grouping works

1. The [evidence reader](../../agent/internal/workflow/relationship_evidence.go)
   uses a private snapshot of the baseline for both Audit and graph reads.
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
   full objective. Only an explicit v1 summary overflow permits a split. It tries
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

## Unattended operation and extension

Follow the [operator commands](../../agent/assets/workflow-preview/skills/zazzles-remediation-workflow-preview/operator.md)
for actor setup, signing, recovery, behavior proof and draft checks. The
[dependency pass](../../agent/assets/workflow-preview/skills/zazzles-remediation-workflow-preview/dependency-loop.md)
uses the signed journal. The [Code Scan pass](../../agent/assets/workflow-preview/skills/zazzles-remediation-workflow-preview/code-scan-loop.md)
uses a separate evidence ledger and the configured Code Scan workflow.
The current journal accepts only the dependency profile. Source-changing execution
and live hosted writes require separately authorized workflows.

For a future code adapter, keep scanner identity, coverage and repair proof in
the adapter. Reuse the review, design, behavior and recovery rules. Require tests
that a missing surface stays open and that dependency proof cannot close a code
finding. For a mixed run, reconcile both sources on one final revision.

## Contributor checks

Run the following from the repository root. Include a failing control for each
new decision and an installation check for any new agent card.

```sh
go test ./agent/...
go test -race ./agent/internal/workflow ./agent/internal/nativecandidate
go vet ./agent/...
go run ./tools/mdlint -all agent/assets
```

Keep the architecture, command examples and affected agent cards in the same
change as the implementation. Verify ordinary and interrupted runs, document
any missing capability and record the exact revision reviewed.
