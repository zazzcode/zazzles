# Pull request topology

Decide at C2 where each planned PR starts and what it targets. Record the answer in the plan's
**Work items** notes and repeat it in the specification and PR body.

## Default: independent PRs

Ask one question for each item: can it build, pass its checks and satisfy its specification on
the target's integration branch as that branch is today? If yes, branch from the integration
branch and target it. Two items that edit the same lockfile can still be independent when each
passes alone on the common base. Expect a lockfile conflict on the second merge and plan to
regenerate that item's lockfile change with the package manager after the first merges, then
repeat its verification.

## Stack only on a real prerequisite

Stack an item on another item's branch only when a named, unmerged parent supplies something the
child needs: safety tests it must pass, a qualified runtime, a driver bridge, or a migrated API.
Convenience, shared files or review order are not reasons. Record for every stacked item:

- The reason, the integration branch, the parent branch and its commit.
- The checks run on this layer and the parent-to-child diff that was reviewed.
- What happens to the item if the parent is rejected.

Reuse the target's own stack and base conventions when its rules name them. For the mechanics,
every agent that touches a stacked item loads the `zazzles-stacked-prs` skill's `SKILL.md`. It
uses the GitHub CLI `gh stack` extension when installed and explicit parent bases otherwise, as
`pull_requests.stacking` in `.zazzles/config.json` selects. When the extension reports no
registration for a branch, check Git ancestry and set each PR's base explicitly to its parent
branch. Keep the stack map the skill describes in the run directory.

## Keep layers honest

- An item verified only on top of its parent says so. It is not presented as an independent
  application change, and its evidence names the parent commit it was tested on.
- When a lower layer changes, restack, review the new parent-to-child diff and rerun the child's
  affected functional checks and audits before its evidence is used again.
- After a parent merges, retarget the child to the integration branch, confirm the diff is
  unchanged in substance and rerun its checks on the new base.
- C5 and C6 apply to each layer separately. A submit, sync or restack command that can push is a
  publication and needs the same explicit yes as a push. With C5 or C6 answered no, use only
  local operations and confirm that nothing was written to the remote.
