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

The desktop app can create its own worktrees and start separate sessions. Keep both inside the
assigned sibling worktree:

- Start desktop sessions on the assigned sibling worktree folder with the app's worktree option off.
- Never use app-created `.claude/worktrees/` checkouts or `claude/*` branches. These are the
  tool-created checkouts and branches of the
  [worktree location](../../AGENTS.md#worktree-location) stop rule: a session that finds itself in
  one MUST stop and ask the owner instead of working around the edit guard.
- When starting another session with `start_session`, set `cwd` to the assigned worktree and
  `use_worktree: false`.
