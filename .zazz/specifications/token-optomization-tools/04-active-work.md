# 04 · Prioritize the active PR contract and standards

**Branch** `token-tools-active-work` · **Deliverable** A short, client-neutral reading map for
the current task, with direct access to mandatory documents even when QMD is unavailable.

Read [the shared contract](README.md#how-the-pieces-fit), [index refresh](03-qmd.md),
[the standards index](../../standards/index.yaml), [stack workflow](../../docs/using-gh-stack.md)
and [the current startup rules](../../../AGENTS.md#start-here).

## Execution and decisions

1. Extend the helper with `active`. Use an explicit assignment and a private branch-to-parent,
   spec-path and heading map. Validate all paths against the verified checkout and current files.
   The bottom branch compares with its integration base. Higher branches compare with their
   immediate parents. Recompute after a parent lands or its tip moves. Do not infer assignment
   from a filename, newest timestamp or highest-ranked snippet.
2. Match the current PR's paths, planned files, local edits and task activities against the
   standards index. Preserve all matches. Treat ambiguous activities as requiring review of
   the original index. Resolve the current layer and shared obligations from the actual contract.
   Keep concurrent clients' task inputs private to each invocation.
3. Return short, ordered links to the active contract and its required sections, matched
   standards and owning guides. Read required documents directly. Open a required local log
   separately. Locate untracked assigned drafts explicitly without adding them to the index.
   Use QMD for additional discovery only. Never let a result cap discard a required standard.
4. Add a short opt-in pointer in the shared agent instructions and put setup and troubleshooting
   in one internal guide. The existing Claude entry point inherits those instructions.
   Do not inject a large startup packet or require the helper on a fresh checkout.

## Tests and acceptance

- Simulate PR 4 → PR 5 → PR 4 at one root. Use one unchanged spec path with different headings,
  plus a changed acceptance criterion. Each transition returns the right layer and parent.
  Repeat after the bottom layer lands. No lookup returns a stale heading.
- Test a code-only branch switch, an unstaged path, overlapping standards, an activity-only
  standard and an edited YAML rule. The matched set equals the reviewer-prepared set even
  when Markdown fingerprints stay unchanged. Do not rebuild QMD for a YAML-only change.
- Three clients on one root get different task-specific results without overwriting one another.
  A missing contract, detached branch or ambiguous parent returns unresolved scope, no guessed
  assignment and a path back to the direct reading workflow.
- With QMD absent, active paths still resolve. With the helper absent, startup still works.
  Check the parent diff preserves the index lock, exclusion rules and measurement schema.
  Run the [shared checks](README.md#verification-and-handoff), then replay a layer transition
  in each client. Record cited sources, required reads and any missed obligation.

## Implementation prompt and stop rule

Build and test active selection independently of retrieval ranking. Stop automated selection
on conflicting assignments. Roll back by removing the optional pointer and using the current
task table. No changes to feature worktrees are part of this phase.
