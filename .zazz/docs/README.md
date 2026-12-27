# Zazzles working guides

[AGENTS.md](../../AGENTS.md#start-here) starts a session. The [standards](../standards/README.md#types)
own lasting project rules and [index.yaml](../standards/index.yaml) selects them by task. These
guides explain the workflow and commands. Open the section you need.

## Guides

- [zazzles-agent-orientation.md](zazzles-agent-orientation.md) — code layout, paths and document owners
- [openai-decisions-setup.md](openai-decisions-setup.md) — historical provider integration evidence and links to current setup
- [gopls-setup.md](gopls-setup.md) — Go navigation, verification and rollback for Claude Code, Codex and Antigravity
- [agent-tool-integrations.md](agent-tool-integrations.md) — per-tool session and worktree settings that keep each tool inside the sibling-worktree layout (repo-specific)
- [agent-execution-discipline.md](agent-execution-discipline.md) — worked checks, verification and a sample handoff entry
- [worktree-setup.md](worktree-setup.md) — setup, layout and recovery commands
- [terminal-cheat-sheet.md](terminal-cheat-sheet.md) — commands by purpose: Worktrunk, plain Git, build and test, disk space, pull requests (repo-specific)
- [using-gh-stack.md](using-gh-stack.md) — stacked PR lanes with `gh-stack`
- [scan-remediation-iterative-improvement-guide.md](scan-remediation-iterative-improvement-guide.md) — for zazzles developers: improve Code Scan and the Remediation Framework with a pilot on one application (repo-specific)
- [human-in-loop-pr-review-strategy.md](human-in-loop-pr-review-strategy.md) — human-in-the-loop PR review strategy
- [zazz-methodology.md](zazz-methodology.md) — methodology entry point (adapted: project-folder doc model)

## Sync discipline

These guides started from upstream `zazz-skills/docs/` (top-level `.md` files only) and have been
adapted. Preserve [startup](../../AGENTS.md#start-here), the
[assigned-worktree model](../standards/agent-execution.md#worktree-location),
[branch and review policy](../standards/pr-process.md#draft-first-human-merge) and the
[Git-backed document model](../../AGENTS.md#document-model). Check local skill availability and
the [standards changes](../standards/README.md#local-divergence-from-upstream) before importing.
Compare files individually with the following command.

```bash
# re-sync upstream top-level guides (review the diff before committing)
SRC=/path/to/zazz-skills/docs
DST=.zazz/docs
for f in "$SRC"/*.md; do cmp -s "$f" "$DST/$(basename "$f")" || echo "differs: $(basename "$f")"; done
```
