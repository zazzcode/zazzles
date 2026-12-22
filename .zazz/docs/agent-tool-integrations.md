# Agent tool integrations

This guide owns the settings a specific coding tool needs so its sessions and subagents stay inside
this repository's sibling-worktree layout. [AGENTS.md](../../AGENTS.md#start-here) stays
tool-neutral and owns the rules every tool follows: the
[worktree location](../../AGENTS.md#worktree-location), the
[delegated-agent rules](../../AGENTS.md#delegated-agents) and the context-loading table. Skills live in
tool-neutral `.agents/skills/`, and `CLAUDE.md` only imports `AGENTS.md`.

A tool gets a section here only when its own features would otherwise break those rules. A tool
without a section follows `AGENTS.md` as written. Language-server setup per tool lives in
[gopls setup](gopls-setup.md).

## Claude Code

The desktop app can create its own worktrees, give each subagent its own worktree and start separate
sessions. Keep all of them inside the assigned sibling worktree:

- Start desktop sessions on the assigned sibling worktree folder with the app's worktree option off.
- The app creates its checkouts under `.claude/worktrees/` and its branches as `claude/*`. Both fall
  under the [worktree location](../../AGENTS.md#worktree-location) rules, which forbid using them and
  say what a session that finds itself in one does.
- Start subagents without the Agent tool's `isolation: "worktree"` option. It gives a subagent its own
  worktree, which the [delegated-agent rules](../../AGENTS.md#delegated-agents) forbid.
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
