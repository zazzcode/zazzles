# Specify the work item

After plan approval, start the baseline item `W00` with `playbooks/regression-baseline.md` and record
its exit and any item blockers under W00 setup and exit in `templates/plan.md` before
greenlighting any other item. Then select the next item with satisfied prerequisites. The Lead may draft later specifications while an item is implemented. Read the
whole playbook for the item's kind, past its Planning card, for specification sections and exit
conditions. A `replacement` design
uses `playbooks/no-upgrade-replacement.md` and ends at implementation approval. Send only the greenlit `refactor` item
to a dependency implementer after its behavior proof is in place. Use the `zazzles-spec-builder`
skill's `SKILL.md` to write a specification per item from its plan row. Follow the target's declared location and
template, or use `.zazzles/specs/<run-id>-<item-id>-<slug>.md`. Keep the draft in
`.zazzles/runs/<run-id>/specs-draft/` until it is greenlit, so the working tree stays clean for
the baseline and for other items. The implementer copies the greenlit specification to its
tracked path as the first commit on the item branch. Set the plan state to `specifying` and
record both paths.

An approved fixture prerequisite refactor can start from W00's recorded blocked exit. Its separate
specification names the failing hook, the producer status contract and the test dispositions. Hold
dependent work until the affected baseline passes on the original dependencies with the reviewed
fixture change. Record both baseline revisions and keep their dependency inputs identical.

When an item combines several commands, or commands taken from different investigations, the Lead
runs the exact sequence once on a disposable copy outside the audited target, with lockfile-only
resolution and install scripts disabled, and writes the expected lockfile change into the
specification from that preview. A spec reviewer may repeat the preview in its own directory.
Keep the preview command, lockfile diff and acceptance evidence in the run directory. Name the
exact playbook, ecosystem file, allowed changes, commands and halt conditions. Keep deferred work and gaps visible.

## Review and greenlight

Set the plan state to `spec-review`. Select the review mode from the playbook and recorded
committer preferences. In a separate review, use `guides/roles.md` and `templates/handoff-prompt.md`
to start a spec reviewer. Use the `zazzles-spec-builder` skill's `review-checklist.md` in either
mode. The Lead resolves or answers each finding. Run a second round if a blocking finding remained
from the first review. Ask the committer how to proceed if a blocker remains after two rounds.

A parent-led, migration, replacement design or replacement refactor item always gets a separate
spec reviewer. So does every runtime migration, override, removal and test change. For in-range
and lockfile-only items the track document had the deep review at plan approval; generate their
specifications from its table and previews and spot-check them. Reviewers give findings with exact
replacement text, so a non-author editor can apply them and the Lead can check blocking items by
search.

At implementation approval, present the specification, reviewed findings and their dispositions, and any
playbook-specific choice. Record a greenlight, revision or deferral per `guides/checkpoints.md`.
By default (`guides/run-authority.md`) the Lead records that greenlight after resolving review findings
and verifying the contract remains in scope. Group decisions only when the playbook and
committer allow it. Record the items covered in the plan and specification. Hold an affected
item while a required decision remains open.
