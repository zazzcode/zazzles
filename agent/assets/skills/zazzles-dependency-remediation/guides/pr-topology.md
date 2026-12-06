# Pull request topology

The plan's items are an ordered local sequence on one integration branch (`process/03-plan.md`,
Choose each pull request's base). This guide decides how that sequence is published, which is a draft publication
decision recorded with the destination and refs. Record the answer in the plan's **Work items**
notes and repeat it in the specification and PR body.

## Default: deliver the sequence as a stack

When publication is authorized, the ordered sequence goes out as a stack: the bottom PR targets
the repository's integration branch and every higher PR targets its immediate predecessor. The
alternative is sequential PRs, each opened against the repository's integration branch after its
predecessor merges. Independent PRs from the starting base are valid only for items that share no
file at all. The `zazzles-stacked-prs` skill holds the mechanics.

## Independent delivery from a different framework setup

Record both the tested base and intended integration base when a pilot has a different
framework-only setup commit. Check the live integration ref and inspect the three-dot diff
before offering it at draft publication. If it would include setup work outside the item, preserve the tested
branch and replay only the approved item commits on the pinned integration base in disposable
local staging.

Compare the exact `git diff --binary` for each base and head and record both digests, merge
bases and allowed paths. Compare application input paths, file modes and blob IDs between
the tested and staged heads, including relevant configuration, fixtures and test files. Reuse
verification only when the approved delta and all executed inputs match. Reverify any changed
input and review the final staged head before offering it. This remains independent when the
base already supplies everything the item needs.

## Record each layer

Convenience or review order alone is not a reason to stack; the sequence is stacked because its
items share a lockfile or generated files, or an item needs an unmerged prerequisite. Record for
every layer:

- The reason, the integration branch, the parent branch and its commit.
- The checks run on this layer and the parent-to-child diff that was reviewed.
- What happens to the item if the parent is rejected.

Reuse the target's own stack and base conventions when its rules name them. For the mechanics,
the Lead loads the `zazzles-stacked-prs` skill's `SKILL.md`. It
uses the GitHub CLI `gh stack` extension when installed and explicit parent bases otherwise, as
`pull_requests.stacking` in `.zazzles/config.json` selects (`off` means sequential PRs). When the extension reports no
registration for a branch, check Git ancestry and set each PR's base explicitly to its parent
branch. Keep the stack map the skill describes in the run directory.

## Keep layers honest

- An item verified only on top of its parent says so. It is not presented as an independent
  application change, and its evidence names the parent commit it was tested on. Its scope gate
  is `git diff --name-only --no-renames <layer base>..HEAD`, and it runs its own committed checks.
- When a lower layer changes, restack, review the new parent-to-child diff and rerun the child's
  affected functional checks and audits before its evidence is used again.
- After a parent merges, retarget the child to the integration branch, confirm the diff is
  unchanged in substance and rerun its checks on the new base.
- draft publication and review follow-up apply to each layer separately. A submit, sync or restack command that can push is a
  publication and needs the same explicit yes as a push. With no grant and draft publication or review follow-up answered no, use only
  local operations and confirm that nothing was written to the remote.
