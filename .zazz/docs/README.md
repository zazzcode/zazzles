# Scan methodology guides

Supporting methodology guides and workflow cheat sheets, vendored from the upstream
[zazz-skills](https://github.com/zazzcode/zazz-skills) `docs/` directory and **adapted for zazzles**.

Local deviations from upstream are deliberate. Known adaptations:

- the integration branch is **`stage`** (upstream examples use `dev`); `main` is release-only
- the doc model consolidates product orientation under `.zazz/project/` (see
  [zazz-methodology.md](zazz-methodology.md) § Core Model)
- zazz-board is not used in this project
- current concept/architecture definition and assigned methodology refinement explicitly use `stage/`;
  each spec is authored, refined, and implemented in its own sibling feature worktree and PR into `stage`

Feature documents, deliverable specifications, project/architecture docs, and ephemeral working
notes do not live under this directory — they live under `.zazz/project/`,
`.zazz/specifications/`, and `.zazz/ephemeral/` respectively.

## Guides

Load these on demand using [AGENTS.md](../../AGENTS.md#load-context-by-task); this directory is not an
automatic context bundle. Orientation is the session entry point, execution discipline governs active
work, and worktree setup owns layout/operations. The terminal cheat sheet lists commands by purpose;
load only the section you need.

- [zazzles-agent-orientation.md](zazzles-agent-orientation.md) — **first-read** agent orientation: repo layout, branch model, routing (repo-specific)
- [openai-decisions-setup.md](openai-decisions-setup.md) — key and Go setup for the OpenAI decision API
- [gopls-setup.md](gopls-setup.md) — Go navigation, verification and rollback for Claude Code, Codex and Antigravity
- [agent-tool-integrations.md](agent-tool-integrations.md) — per-tool session and worktree settings that keep each tool inside the sibling-worktree layout (repo-specific)
- [agent-execution-discipline.md](agent-execution-discipline.md) — agent execution discipline (vendored)
- [worktree-setup.md](worktree-setup.md) — worktree operating model setup (adapted: stage integration branch)
- [terminal-cheat-sheet.md](terminal-cheat-sheet.md) — commands by purpose: Worktrunk, plain Git, build and test, disk space, pull requests (repo-specific)
- [using-gh-stack.md](using-gh-stack.md) — stacked PR lanes with `gh-stack`
- [scan-remediation-iterative-improvement-guide.md](scan-remediation-iterative-improvement-guide.md) — for zazzles developers: improve Code Scan and the Remediation Framework with a pilot on one application (repo-specific)
- [human-in-loop-pr-review-strategy.md](human-in-loop-pr-review-strategy.md) — human-in-the-loop PR review strategy
- [zazz-methodology.md](zazz-methodology.md) — methodology entry point (adapted: project-folder doc model)

## Sync discipline

These guides started from upstream `zazz-skills/docs/` (top-level `.md` files only) and have been
adapted. When refreshing from upstream, review the diff against the local deviations listed above
before accepting it — do not blind-copy over local adaptations:

```bash
# re-sync upstream top-level guides (review the diff before committing)
SRC=/path/to/zazz-skills/docs
DST=.zazz/docs
for f in "$SRC"/*.md; do cmp -s "$f" "$DST/$(basename "$f")" || echo "differs: $(basename "$f")"; done
```
