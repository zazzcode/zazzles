# Specify a refactor

Use this file only for a phase whose refactor a person sized large, or that the plan marks under
`## Depends on` as needing a specification. Every other phase document is its own work order; write
no specification for it.

Write one specification with the `zazzles-spec-builder` skill's `SKILL.md` from the phase document and
the person's sizing answer. Name the exact playbook, ecosystem file, allowed changes, commands and
halt conditions, and keep deferred work visible. Follow the target's declared location and template,
or use `.zazzles/specs/<run-id>-<nn>-<slug>.md`. Keep the draft in
`.zazzles/runs/<run-id>/specs-draft/` until it is greenlit, so the working tree stays clean for the
baseline and the other phases; the executor copies the greenlit specification to its tracked path as
the first commit of that phase. A `replacement` design uses `playbooks/no-upgrade-replacement.md` and
ends at implementation approval. Behavior proof that a refactor needs comes first
(`playbooks/test-work-item.md`).

When a phase combines several commands, run the exact sequence once in a disposable copy outside the
target with lockfile-only resolution and install scripts disabled, and write the lockfile change
the preview shows into the specification.

## Review and greenlight

Use a separate spec reviewer (`guides/roles.md`, `templates/handoff-prompt.md`) and the
`zazzles-spec-builder` skill's `review-checklist.md`. The Lead resolves or answers each finding and
runs a second round if a blocker remained; ask the committer how to proceed when one survives two
rounds. Present the specification, the reviewed findings and any choice the playbook leaves, then
record a greenlight, revision or deferral per `guides/checkpoints.md`. By default
(`guides/run-authority.md`) the Lead records the greenlight after resolving findings and checking the
contract stays in scope.

## Plan changes

When the executor returns a question, show the evidence, what changed, the affected scope, options and
a recommendation (`guides/checkpoints.md`). Update the phase document and the specification in
place, add a row under `## Revisions` in `plan.md`, and give the executor the updated documents.
Keep the phase blocked while a required decision is pending.
