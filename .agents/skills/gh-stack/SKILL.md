---
name: gh-stack
description: "Plan, implement, verify, or maintain dependent pull requests in one assigned worktree when the owner or contract calls for dependent drafts."
---

# GitHub stacked pull requests

## Purpose and scope

Manage dependent draft PRs in one assigned worktree. Verify order,
parent branches and publication. Use a single branch for a single review
unit. Follow local permissions and readiness rules. This skill grants no
approval, promotion or merge authority. Use Git and authenticated GitHub CLI.

This skill adapts the [Zazz upstream gh-stack skill](https://github.com/zazzcode/zazz-skills/tree/b97bfc7165f5d45e35bd93176f8df2299e58cd33/.agents/skills/gh-stack).

## Establish the lane

- From the assigned worktree, verify the physical path, branch, worktree list,
  clean state and GitHub identity. If `gh stack --help` is unavailable,
  use [explicit bases](#explicit-bases-and-recovery) after these checks. Confirm
  that the owner or contract assigns the stack and names its review layers.
- Keep all stack branches in that one worktree. Use an assigned checkout.
  If none is available, follow local provisioning rules or request one.
- Read the integration branch from the project or explicit assignment. Stop if
  unclear. The bottom PR targets that branch and each higher
  PR targets its immediate parent branch. Each layer contains only its own
  slice commits and records its acceptance evidence.

## Deliver the layers

1. Initialize or adopt the bottom branch with the installed `gh stack init`
   syntax, an explicit `--base <integration>`, and a branch name. Add each higher branch
   by name from its parent tip after completing parent review. Use flat names.
   For example, `gh stack init --base develop report-data` then, after the
   parent review gates, `gh stack add report-view`. Check `--help` first.
2. Before switching layers or placing a commit, verify branch ownership and
   inspect the staged diff. After changing a lower branch, carry the change into the
   affected upper layers and rerun their gates: rebase layers that were never pushed,
   and merge the lower branch into layers that were pushed. Never force-push.
3. Before publishing, inspect `gh stack view --json` and every consecutive
   parent-to-child diff with `git diff <parent>...<child>`.
   Check `gh stack submit --help` for draft behavior. Submission can push every active branch
   and update existing PR bases. Stop if that exceeds the assignment. When publication is authorized, use the installed
   noninteractive draft form of `gh stack submit --auto`. On current versions
   that creates drafts by default. Verify the actual remote base of every PR and
   record a compact stack map and slice evidence.
4. Verify `sync` effects before running it on shared state. It can rebase and push
   stack branches, so do not run it on a stack with pushed layers. When multiple remotes are configured, name the intended remote
   on commands that support it. Check `gh stack view --json` after synchronization
   because a successful exit alone does not establish that the stack was updated.
   Surface unexpected divergence without discarding work. After a parent lands,
   check the updated base, pins and remaining child diff against integration.
   Reapply the project's gates. Stop if a lower change appears twice.

## Explicit bases and recovery

When stacks are unavailable, keep the approved order in one checkout.
After the parent review, start its authorized child at the verified parent
with `git switch -c <child> <parent>`. Check each diff and apply the same gates. For each
authorized publication push only that branch and name the immediate base
explicitly, for example

```sh
git push origin HEAD:refs/heads/report-view
gh pr create --draft --base report-data --head report-view --title "$TITLE" --body-file "$BODY"
```

Use the verified remote and repository. Supply a reviewed title and body.
Apply the same update and verification rules. Merge into published children,
never force-push, and recheck the direct child after its parent lands.
If a push or draft result is uncertain, inspect the remote ref, PRs by head
and existing stack before retrying. Compare both branch names, commits,
draft state and parent relationships. Preserve existing drafts and history.
Retry only a confirmed missing step. Without GitHub access report the local
map and missing actions. Never infer publication, approval or merge.
