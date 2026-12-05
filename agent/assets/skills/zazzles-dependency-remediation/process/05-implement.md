# Start implementation

Use `guides/roles.md` and `templates/handoff-prompt.md` to start a fresh implementer after C3. Send
only the greenlit specification and the files it names, including the playbook, ecosystem file,
and shared verification. Pin the approved starting base, check the intended checkout and item
branch, and mark the plan item `implementing`. Implement one item at a time in the checkout.
The implementer loads the `zazzles-spec-driven` skill's `SKILL.md`, runs the named checks and
change steps, and saves results using `templates/run-log.md`. The Lead never runs the implementation
commands.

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
