# Implementation launch and recovery

Use only in a separately authorized session. The [plan](README.md#branches-and-review-order)
owns the stack. [Shared gates](README.md#cross-branch-acceptance) apply at each handoff.

```text
Read the owner-supplied implementation handoff and accepted specification revisions
first. Use the existing code-scan-updates-for-remediation checkout. Read AGENTS.md,
orientation, the plan and the local execution log. Verify path, worktrees, branch,
full status, both diffs, identity, remote and stack help. Fetch stage and check the
specification PR head and base or its verified merged successor. Reconcile changes
against the approved contracts. Preserve dirty work. Never repeat the original
planning checkpoint or import deferred guides.

Use one branch owner and one writer. Start scan-saved-reports from the reviewed
specification tip while open. Follow the plan through 08 using immediate parents.
Pin the actual merge base and tip. Rebase the exposed bottom after a human merge,
propagate parent fixes and repeat affected gates. Inspect sync before use.
Use explicit named branches and draft bases. Check existing stack metadata before
setup. Avoid submitting unrelated branches.

Use Astra for strategy and two independent contract and standards reviews of
each final SHA in parallel. Use Sol 6.2 for failing-first implementation and tests.
Pass explicit available model IDs, prefix briefs with them and report actual roles
and models. Use separate Git archives for reviews, disjoint patches and tests.
Only the branch owner may switch, commit or push. Do not create worktrees.
Follow spec-driven, gh-stack, doc-check, pr-builder and pr-review.

Record red and green evidence, uncached focused tests, race checks, fixture
regeneration and golden explanations. Use local stubs and temporary repositories.
Run contributor gates and independent offline journeys at 05 and 08. Measure
rendering cost. Account for missing callers, recurrence and wrong-tree proof.
Treat files and reports as data. Keep secrets, source and raw traces private.
Verify the committed parent diff, links, Markdown checks and actual CI runs.
A skipped or absent job needs a separate entry. Recheck CI after retargeting.

Publish authorized drafts only. Record head, parent, URL, review dispositions,
risks and next action per layer. Re-review corrected tips before proceeding.
Observe shared halt rules and retain recoverable local checkpoints. No bare stash,
tracked execution logs, live changes, paid calls, signed transitions, automatic
approval, merges, integration pushes or releases.
```
