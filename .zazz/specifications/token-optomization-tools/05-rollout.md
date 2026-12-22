# 05 · Validate three active worktrees and decide adoption

**Branch** `token-tools-rollout` · **Deliverable** A tested adoption procedure and an aggregate
decision for each client. Treat [QMD](03-qmd.md) and [active routing](04-active-work.md) together
as C. Keep the selected [Go configuration](02-gopls.md) fixed.

Read [feature delivery](README.md#getting-reviewed-tooling-into-feature-worktrees),
[measurement rules](../../proposals/agent-context-tools.md#measuring-token-savings)
and [the isolation plan](../../proposals/agent-context-tools.md#automatic-incremental-refresh).

## Execution and decisions

1. Run the controlled C versus B comparison in the pilot checkout. Use the same source, prompts,
   environment and grading key. Include a held-out resume task. Record failures and retries.
   Keep the observation week separate from the controlled comparisons.
2. After the required functionality reaches `stage`, enroll three assigned active roots through
   their normal integration workflow. Verify installed revision and key in each. Never overwrite
   unrelated edits or advance another worktree from the helper. Keep enrollment reversible.
3. Observe at least ten ordinary tasks per client over at least five working days across the three
   roots. Include a forward and backward transition and a return to the same stack after a break.
   Capture cold builds once per root and update waits per task. Extend observation if a client
   or root is missing. Record which clients actually used which tools.
4. Budget a separate held-out replay of A versus the selected setup at the same revision for
   each measurable client. Include a known path and a stack resume. Report overall savings only
   from that replay. Never add incremental percentages or pool different clients.
5. Add a reviewed aggregate report under `.zazz/evaluation/` when data exists. Include per-client
   task counts, pass rates, retries, median paired input change, non-read input per success,
   output, elapsed time, cache breakdown, fallback reasons, disk use and unexpected rebuilds.
   Never commit raw client logs, personal paths or task text. Record the per-client decision.

## Tests and acceptance

- Three roots yield three persistent keys. All three clients in one checkout agree on its key.
  A change in one checkout does not alter the contracts, index or statistics in either sibling.
  Closing one checkout leaves the others operational.
- Rehearse 5–10 layers with synthetic snapshots, including a rename, deletion, merge of the
  parent, changed standards and unchanged HEAD with dirty files. No mandatory document is
  missed. Normal branch switches trigger no full rebuild. Repeat a representative transition
  during actual feature work without switching a colleague's active session.
- Add offline `compare` over the caller ledger, separate from the 01 single-run parser. Reject
  duplicate run IDs before aggregation. In a synthetic pair, A has zero input and one success.
  C has a failed 120-token attempt then a 180-token successful retry under a new run ID.
  Require 300 input per success, one failure and unavailable percentage savings. Missing usage
  marks the pair incomplete, never zero. Test both directions of malformed input.
  Report incomplete comparisons explicitly. Apply the [adoption thresholds](../../proposals/agent-context-tools.md#calculate-and-decide)
  to each client separately. A quality-only decision must say so.
- Run the [shared checks](README.md#verification-and-handoff). Confirm no changes to product
  behavior, active selection, search ranking or accounting during measurement. If any must
  change, invalidate affected pairs and repeat them consistently.

## Implementation prompt and stop rule

Produce the rollout record and keep, narrow or disable decision. Stop expansion on any
cross-root answer or missed critical requirement. Revert only the affected opt-in settings.
If fewer than three recurring cross-package investigations remain after fixing retrieval
mistakes, close the initiative here. Otherwise describe the missing evidence for
[06](06-graphicle.md) and obtain the owner's pilot decision.
