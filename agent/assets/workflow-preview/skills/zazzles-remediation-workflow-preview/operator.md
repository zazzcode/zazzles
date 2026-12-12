# Preview operation

Use the preview installer’s `.zazzles/bin/native-candidate` from the target root.
Check its SHA-256 against the receipt kept outside the target by the installer operator.
All examples below abbreviate that verified path as `native-candidate`. Use the full
path in jobs. Do not execute a launcher from an unreviewed checkout. The launcher
validates both tools and runs private copies outside the application. Set TMPDIR
to a private absolute directory outside the target if necessary. Keep the run
directory private. Store actor seed files away from the target and current run. Provision
distinct actor keys for the Lead, operator, executor, verifier and independent reviewers.
The journal uses those public keys to verify role and evidence assignments.

Initialize from a reviewed input and retain the printed SHA-256 in trusted operator state.
The input names project and finding IDs, paths, dependencies, available routes, local execution
authority and the refactor approval mode. The dependency profile recognizes both all-dependency
and production Audit receipts.

```sh
native-candidate workflow init --run RUN --input INTAKE.json
native-candidate workflow status --run RUN --pin PIN
native-candidate workflow sign --run RUN --pin PIN --head HEAD \
  --input EVENT.json --key PRIVATE_SEED >SIGNED.json
native-candidate workflow record --run RUN --pin PIN --input SIGNED.json
native-candidate workflow audit-objective --input OBJECTIVE.json
native-candidate workflow audit-relationships --input BASELINE.json
native-candidate workflow audit-compare --input COMPARISON.json
```

An unsigned event specifies its ID, actor, UTC time, action, data and finding where applicable.
Signing validates the transition and binds the current journal head. Recording revalidates
the signature, head and action before publishing the event. After contention, reread status
and the affected evidence before re-signing the intended decision.

Review the bounded objective before comparing. Use `audit-objective` to compute its
`objective_id` and `expected_targets`. Check these against the intended findings and pin
them in the comparison request with `before_bundle`, `after_bundle`, `objective_file`
(absolute paths), `before_id` and `after_id`. Computing a pin does not verify clearance.

For the pretrial [dependency loop](dependency-loop.md), BASELINE.json contains the
same before and objective fields plus `before_manifest_sha256` from the qualified
intake bundle. Omit both after fields. Use the same manifest pin for comparison
when you need the relationship report. The normal comparison can run without graph hints.

If Audit reports a v1 summary overflow, Agent divides the targets automatically. Each
part must independently pass on the same evidence. Retain the entire
`agent-partition-v1-` receipt including its `parts`. Each part has its own Audit ID.
A missing target, failed part or singleton overflow blocks the whole receipt.
The operator supplies the trusted binary and pin. It checks
the versioned public Audit detail stream and emits a digest of the complete qualifying result.
It supplies local objective evidence. The operator retains higher promotion proofs separately.

Create each actor under that actor's control. The command writes a new private
file and prints the public actor JSON to add to the reviewed intake.

```sh
native-candidate workflow actor --actor lead --role lead --key PRIVATE_SEED
```

Use the `zazzles.remediation.workflow/v1` schema, the `dependency` profile and
an explicit `refactor_approval` of `independent`, `consequential` or `all`.
Set `local_execution_grant` according to the operator's authorizations. A finding
has `id`, `project`, `audit_association`, `owner`, `routes` and repository-relative `paths`.
Use the association keys from qualified original Audit intake. The journal checks them
against the declared finding ledger before that project can advance.
The command reports the current head. Keep that head in trusted operator state
before a consequential handoff so a valid older journal prefix can be detected.

The installed launcher supplies `ZAZZLES_AUDIT_BIN` and `ZAZZLES_AUDIT_SHA256`.
An operator-supplied Audit digest must agree. A separately provisioned helper
requires both settings from trusted configuration. The comparison and intake JSON describe evidence. They supply
no executable configuration. `native-candidate workflow audit-intake --input
INTAKE_EVIDENCE.json` validates and replays the saved bundles through public Audit
commands. It reports expected scope coverage from pinned manifests, revisions,
workspace members and lock digests. The operator's capture process establishes
that the pinned locks came from the intended checkout.

The preview replays its signed history on each command. Measure replay time
before using it for large multi-project runs. The feature does not yet use saved
checkpoints to accelerate replay.

## Behavior and native apply

Run `workflow behavior-plan --input PLAN.json` to obtain the frozen check digest
for the `zazzles.remediation.behavior/v1` plan. Supply the pinned runner and harness
digests, planned case IDs, assertion counts and behavior boundaries. The
`workflow behavior-check` command compares observed setup, teardown, runner exit,
and every case and assertion on baseline and candidate. For a new test, supply a
negative control with one deliberately changed expectation on the baseline.

For qualified native apply, intake pins the approved physical target root and local
execution grant. The execution intent names the exact reviewed native item digest.
Keep the native helper's independent item and execution pins in the operator environment.
Use `workflow sign` for the executor's dispatch event, then submit it to
`workflow native-apply` with the current head, item file and pinned target.
The command records one claim before invoking the qualified writer. Resolve that claim
using independent observation of the resulting or restored tree. After an interruption
with mixed bytes, use the original signed claim, current journal head and `--recover`
to re-enter the existing native transaction. The per-finding lock protects recovery
while the earlier writer is still active.

## Draft decisions

Record independent `draft-review` and operator `draft-approve` events for the exact
packet. The packet records the destination, base, head, files, body digest and verified
finding scope. Use `workflow draft-check` with a saved provider observation. The command
returns the next create-only action or verifies exact readback. Live provider operations
remain a separate qualification step.

Use `workflow native-proposal --input RETAINED.json` to qualify a native proposal
without resolving again. Supply its retained directory, staged request ID and Git parent.
The existing trial-manifest pin applies. The result includes verified alternatives and
explicit holds. Keep the choice and its rationale in the run before reviewing the exact spec.

Set `ZAZZLES_GIT_BIN` to the operator-selected absolute Git path. The
`workflow draft-package --target REPO --input DRAFT.json` command verifies the named
commit ancestry and exact changed paths against the draft payload. Include its output
with the independent draft review. A separate provider observation proves the current
remote refs and draft body.
