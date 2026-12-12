# Remediation workflow preview

Use the opt-in preview to evaluate dependency fixes with a signed history and
reproducible local checks. The installed [automation router](../../agent/assets/workflow-preview/skills/zazzles-remediation-workflow-preview/automation.md)
is the entry for a coding agent running unattended. The default installation
still uses the [existing program](remediation-program.md). Keep each run in one
workflow with its own evidence.

See [how it works](how-it-works.md) for authority boundaries, signed replay,
the grouping algorithm and evidence limits.

## Try the read-only commands

[Install the preview](installing.md#install-the-workflow-preview) and verify the
launcher. Run these examples from the application root with existing private
evidence files. Stop on a failed command and inspect its diagnostic.

```sh
.zazzles/bin/native-candidate workflow audit-intake --input intake-evidence.json
.zazzles/bin/native-candidate workflow audit-objective --input objective.json
.zazzles/bin/native-candidate workflow audit-relationships --input baseline.json
.zazzles/bin/native-candidate workflow audit-compare --input candidate.json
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
