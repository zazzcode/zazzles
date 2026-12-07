# Start implementation

Use `guides/roles.md` and `templates/handoff-prompt.md` to start one implementer per track after
the first item receives implementation approval. Send the track document, the context file, the greenlit
specifications and the files they name, including the playbook, ecosystem file and shared
verification. Pin the approved starting base, check the intended checkout and item branch, and
mark each plan item `implementing` as the track reaches it. The implementer loads the
`zazzles-spec-driven` skill's `SKILL.md`, runs the named checks and change steps, and saves results
per item using `templates/run-log.md`. The Lead never runs the implementation commands.

## One agent per track, end to end

The track agent works through its eligible items in order from their reviewed starts. Record a held
item's blocker and resume condition, then dispatch the next authorized item with satisfied
prerequisites. It owns each item through implementation, body fixes from review,
hosted CI repair and reporting to the Lead. Advance integration only with a candidate verified
and reviewed on that integration start. Each item has its own branch, specification, run log, evidence and draft.
Reviews always go to separate reviewers. When the Lead's
tool cannot be woken by hosted CI on a draft, the track agent waits on and triages its own checks.

## Several agents and resource lanes

Keep the **Agents** table in the plan current. Concurrency, checkout and resource-lane rules are in
`guides/parallel-work.md`. Read every result file and check its claims against the saved evidence
before updating the plan. A report is not proof.

## Keep the Lead thin and resumable

- After every event, rewrite `.zazzles/runs/<run-id>/run-state.md` in full, not by appending: for
  each item its phase, branch, head SHA, PR, base, open findings and next action, and every
  running agent with its ID. A fresh session must be able to resume from it alone.
- The Lead never reads raw logs, diffs or CI output. Agent reports are capped at about 15 lines:
  verdict, SHA, deltas, blockers. Detail goes to the item directory.
- Record each committer directive in the context file the moment it arrives.
- Hand off at each wave boundary, or at about 60% of the context budget or about 15 agent reports,
  whichever comes first. Finish the current event, write
  `.zazzles/runs/<run-id>/handoff-<n>.md` from the run state, open decisions and directives, and
  continue in a new session before automatic compaction.
- Prefer scripts that emit one status line for publish and verify, ledger compare, rebase with a
  digest re-check, and CI triage.

## Reopen blocked work

When the environment changes, for example a container runtime, a fixture or a narrower
package-manager strategy becomes available, recheck every `blocked` item and every baseline gap
that named the missing piece. Return the affected items to investigation or verification and add
a **Revisions** row.

## Plan changes

When the implementer returns a question, show evidence, what changed, the affected scope or
acceptance criterion, options and a recommendation. Follow the plan change procedure in `guides/checkpoints.md`.
The Lead decides within its authority (`guides/run-authority.md`). Keep the affected item blocked when a required
committer decision is pending. Record the decision in the plan and specification. If a split or deferral was approved, update the units,
work items and dependencies while keeping every original finding accounted for.

Update the affected specification sections in place. Append a dated change-log entry with source,
rationale, changed sections and verification impact. Give the updated specification and approved
scope to the implementer to continue and redo affected checks. Keep a blocked item waiting if
no decision arrives. Check the returned evidence and mark an item `verified` only when its required
checks have evidence. Carry any still-unverified condition forward explicitly.
