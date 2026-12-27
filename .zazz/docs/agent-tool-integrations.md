# Agent tool integrations

[AGENTS.md](../../AGENTS.md#start-here) routes all tools to the same
[worktree checks](../standards/agent-execution.md#worktree-location) and
[delegation rules](../standards/agent-execution.md#delegated-agents).
This guide only covers settings for tools that can otherwise break those rules.
Shared skills live under `.agents/skills/`. `CLAUDE.md` imports `AGENTS.md`.
For language servers see [gopls setup](gopls-setup.md).

## Claude Code

The desktop app can create its own worktrees, give each subagent its own worktree and start separate
sessions. Keep all of them inside the assigned sibling worktree:

- Start desktop sessions on the assigned sibling worktree folder with the app's worktree option off.
- The app creates its checkouts under `.claude/worktrees/` and its branches as `claude/*`. Both fall
  under the [worktree location](../standards/agent-execution.md#worktree-location) rules, which forbid using them and
  say what a session that finds itself in one does.
- Start subagents without the Agent tool's `isolation: "worktree"` option. It gives a subagent its own
  worktree, which the [delegated-agent rules](../standards/agent-execution.md#delegated-agents) forbid.
- When starting another session with `start_session`, set `cwd` to the assigned worktree and
  `use_worktree: false`.

## Worktree checks for Go sessions

Open one session at each assigned sibling root. Start gopls in that checkout.
Compare the physical path from the session with
the expected checkout before using navigation. The branch and module name alone do
not identify a worktree. After switching stacked branches, confirm the new HEAD and
recheck a symbol from the changed files. See [the common checks](gopls-setup.md#verify-the-checkout)
and [recovery steps](gopls-setup.md#switching-branches-and-rollback).

| Client | Session check |
| --- | --- |
| [Claude Code](gopls-setup.md#claude-code) | Verify a definition and references through the Go LSP plugin. |
| [Codex](gopls-setup.md#codex) | Check `go env GOMOD` and inspect the agent's direct gopls command and returned paths. |
| [Antigravity](gopls-setup.md#antigravity) | Verify agent-side LSP or run gopls directly from the workspace terminal. |

A configured plugin and a successful agent lookup are separate checks. Record which
surface actually returned paths. A CLI result does not establish desktop support.
