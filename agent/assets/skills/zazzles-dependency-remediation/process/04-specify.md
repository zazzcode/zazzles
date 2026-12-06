# Specify the work item

After C2, start the baseline item `W00` with `playbooks/regression-baseline.md` and read its
record before greenlighting any other item. Then select the next item with satisfied
prerequisites. The Lead may draft later specifications while an item is implemented. Read the
playbook for entry criteria, specification sections and exit conditions. A `replacement` design
uses `playbooks/no-upgrade-replacement.md` and ends at C3. Send only the greenlit `refactor` item
to a dependency implementer after its behavior proof is in place. Use the `zazzles-spec-builder`
skill's `SKILL.md` to write a specification per item from its plan row. Follow the target's declared location and
template, or use `.zazzles/specs/<run-id>-<item-id>-<slug>.md`. Keep the draft in
`.zazzles/runs/<run-id>/specs-draft/` until it is greenlit, so the working tree stays clean for
the baseline and for other items. The implementer copies the greenlit specification to its
tracked path as the first commit on the item branch. Set the plan state to `specifying` and
record both paths.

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
and lockfile-only items the track document had the deep review at C2; generate their
specifications from its table and previews and spot-check them. Reviewers give findings with exact
replacement text, so a non-author editor can apply them and the Lead can check blocking items by
search.

At C3, show the specification, review report and answers, and any playbook-specific choice. Ask for
an explicit greenlight, changes or deferral, with the recommendation and its effect. Group C3
only when the playbook allows it and the committer selected grouping. Show every specification
in the group and record which items the one explicit yes covers. A request for changes goes back
through review as applicable. Record the decision in the plan and specification and mark approved
items `greenlit`. Wait on unanswered decisions. Consult the playbook for an item whose approved
output is the specification itself.
