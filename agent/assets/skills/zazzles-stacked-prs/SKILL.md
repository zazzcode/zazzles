---
name: zazzles-stacked-prs
description: "Build, verify, restack and publish dependent remediation pull requests as a stack, with the GitHub CLI stack extension when it is installed or explicit base branches when it is not. Use only when the approved plan stacks a work item on a named, unmerged prerequisite."
---

# Stack dependent remediation pull requests

Adapted from `gh-stack` at commit `18dc3bb68c9c324f24779ef9c7950e1329516622`.

The plan's items are an ordered local sequence on one integration branch, each item branched from
the previous reviewed head. Load this skill when draft publication authorizes publishing that sequence as a stack,
using the `zazzles-dependency-remediation` skill's `guides/pr-topology.md`, or for an item stacked
on a named unmerged parent. Record every stack
from `templates/stack-map.md`. When the run has a plan set, the track document written from
the `zazzles-spec-builder` skill's `templates/track.md` carries these tables once draft publication authorizes a stack.
Otherwise use `.zazzles/runs/<run-id>/stack.md`. One agent owns a track end to end.

| Role | Uses this skill to |
| --- | --- |
| Lead | Check the tooling, record the stack map, publish layers after draft publication and review follow-up, retarget after a merge |
| Implementer | Create the child branch on its parent, keep each layer's commits apart, restack locally |
| PR reviewer | Review one layer's parent-to-child diff and check the map against the remote |

## Check the tooling first

1. Read the target's `AGENTS.md`, `CLAUDE.md` and `CONTRIBUTING.md` for its own stack or base
   conventions. They take precedence.
2. Read `pull_requests.stacking` in `.zazzles/config.json`.

   | Value | Effect |
   | --- | --- |
   | `null` | Use the stack extension when `gh stack --version` works. Otherwise use explicit bases. |
   | `gh-stack` | Require the extension. When it is missing, stop and tell the committer. |
   | `explicit-bases` | Never use the extension. Set each pull request's base by hand. |
   | `off` | No stacks. A dependent item waits for its parent to merge. |

3. Run `gh stack --version` and `gh stack <command> --help` for each command you will use.
   Command forms differ between versions, so follow the installed help. Never install or upgrade
   the extension yourself. When it is missing, show the committer
   `gh extension install github/gh-stack` and continue with explicit bases unless they install it.
4. Record the mode, the extension version and the integration branch in the stack map.

## Build the layers locally

- A layer is one work item: its own branch, specification, commits and acceptance evidence. The
  bottom layer starts from the integration branch. Each higher layer starts from its parent's tip.
- **With the extension.** From the parent branch, register the existing bottom branch with
  `gh stack init --base <integration-branch> <bottom-branch>`, then add each child with
  `gh stack add <child-branch>`. Move with `gh stack down` and `gh stack up`. These are local.
- **With explicit bases.** Create the child with `git switch -c <child-branch> <parent-branch>`
  and record the parent commit.
- Before every commit, confirm the checked-out branch owns the files being committed. Fix
  misplaced work before going on. A dependency change never lands on a test layer.
- Verify each layer on its own: its checks run on its branch, and its evidence names the parent
  commit it ran on. Review `git diff <parent-branch>...<child-branch>` and confirm it holds only
  that item's changes.

## When a lower layer changes

Rebuild every layer above it on the new parent. With the extension use `gh stack rebase` with
the flag the installed help gives for rebasing upward. With explicit bases use
`git rebase --onto <new-parent-tip> <old-parent-tip> <child-branch>`. For a lockfile conflict,
take the parent's lockfile and regenerate the child's dependency change with the package manager.
Never resolve a lockfile conflict by hand. Then review the new parent-to-child diff and rerun the
child's affected functional checks and audits before any of its evidence is used again. Record
the old and new parent commits in the stack map.

## Publish only after draft publication and review follow-up

These commands write to the remote: `git push`, `gh pr create`, `gh pr edit`, `gh stack push`,
`gh stack submit`, `gh stack sync` and `gh stack link`. Each needs the start request's draft grant or the committer's own later
answer for every layer it would publish. Without either, run none of them and confirm
afterward with `git status -sb` and `git branch -vv` that no branch gained or moved an upstream.

Only the Lead publishes, bottom layer first:

- **With the extension.** Check `gh stack view --json`, then use the non-interactive draft form
  of `gh stack submit` from the installed help. It pushes every active branch in the stack, so
  use it only when draft publication covers all of them. Otherwise publish layer by layer with explicit bases.
- **With explicit bases.** Push one approved branch and run
  `gh pr create --draft --base <parent-branch> --head <child-branch>` with the saved title and
  body. The bottom layer's base is the integration branch.

After publishing, read back each pull request's real base and head and compare them with the
stack map. A successful exit is not proof. Pull requests stay drafts. Never mark one ready, and
never use `gh stack merge` or any other merge.

## After the parent merges

The committer merges. Then, with approval for review follow-up for the child, move the child onto the integration
branch: `gh stack sync` with the extension, or a rebase onto the updated integration branch and
`gh pr edit <number> --base <integration-branch>` without it. Confirm the child's diff is still
only its own change, rerun its checks on the new base and update the stack map. If the parent is
rejected or closed, return the child to the Lead as a question about changing the plan.

## Boundaries

- Never stack for convenience or review order, and never stack unrelated fixes that share nothing.
  Stack the plan's ordered sequence, whose items share a lockfile or generated files or need an
  unmerged prerequisite.
- Never push, submit, sync or link a stack without the start request's draft grant or the committer's own later answer for each
  layer.
- Never install the extension, mark a pull request ready, or merge.
- Never present a layer verified only on its parent as verified on the integration branch.
