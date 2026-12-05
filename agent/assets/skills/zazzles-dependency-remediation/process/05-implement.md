# Start implementation

Use `guides/roles.md` and `templates/handoff-prompt.md` to start a fresh implementer after C3. Send
only the greenlit specification and the files it names, including the playbook, ecosystem file,
and shared verification. Pin the approved starting base, check the intended checkout and item
branch, and mark the plan item `implementing`. Implement one item at a time in the checkout.
The implementer loads the `zazzles-spec-driven` skill's `SKILL.md`, runs the named checks and
change steps, and saves results using `templates/run-log.md`. The Lead never runs the implementation
commands.

## Several agents

Keep the **Agents** table in the plan current. Investigators and reviewers only read and may run
in parallel, each with its own result file. Implementers that write the same checkout or the same
lockfile run one at a time. A second implementer may run in parallel only in a separate checkout
the committer provides and on a different lockfile. Run resource-heavy checks one at a time. Read
every result file and check its claims against the saved evidence before updating the plan. A
report is not proof.

## Reopen blocked work

When the environment changes, for example a container runtime, a fixture or a narrower
package-manager strategy becomes available, recheck every `blocked` item and every baseline gap
that named the missing piece. Return the affected items to investigation or verification and add
a **Revisions** row.

## C4 contract changes

When the implementer returns a question, show the evidence, what changed, the affected scope or
acceptance criterion, options and a recommendation. Wait for the committer's explicit decision.
Record it in the plan and specification. If a split or deferral was approved, update the units,
work items and dependencies while keeping every original finding accounted for.

Update the affected specification sections in place. Append a dated change-log entry with source,
rationale, changed sections and verification impact. Give the updated specification and approved
scope to the implementer to continue and redo affected checks. Keep a blocked item waiting if
no decision arrives. Check the returned evidence and mark an item `verified` only when its required
checks have evidence. Carry any still-unverified condition forward explicitly.
