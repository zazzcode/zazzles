# Choose a worktree operation

## Interaction Modes

### Mode A: New setup

Use this mode when the repo is adopting the opinionated layout for the first time.

Expected outcomes:

- a bare Git directory such as `.bare/`
- one integration worktree such as `main/` or `dev/`
- sibling worktrees for deliverables, proposals, or document efforts
- a documented branch/worktree naming convention

For a new local copy, verify the remote, starting branch and an empty
destination. Check `git clone --help` and `wt switch --help` for installed
options. From the empty container, after authorization, a typical setup is

```sh
git clone --bare "${REMOTE:?confirm the repository}" .bare
git -C .bare config remote.origin.fetch '+refs/heads/*:refs/remotes/origin/*'
git -C .bare fetch origin
wt -C .bare switch "${BASE:?confirm the existing integration branch}"
git -C .bare worktree list
```

Verify the resulting sibling location, local branch and remote tracking.
Use the configured Worktrunk path pattern only if it creates the intended
siblings. Check this **before** switching. Stop if the path or ref is uncertain.
For an existing checkout keep it intact and plan a separate migration with
the owner. Never run this initialization over an existing repository.

### Mode B: Ongoing management

Use this mode when the layout already exists and the user needs help with:

- adding a worktree
- listing worktrees
- pruning stale entries
- removing abandoned worktrees
- checking current branch/worktree state
- using the Worktrunk workflow correctly for day-to-day worktree management

### Mode C: Recovery / repair

Use this mode when Git worktree state is inconsistent or partially broken.

Examples:

- stale worktree records
- missing directories
- abandoned branches
- branch/worktree name mismatches

### Mode D: Guidance only

Use this mode when the user wants command examples, operating guidance, or methodology-aware recommendations without filesystem changes.

## What This Skill Produces

Depending on the task, this skill may produce:

- a working bare-repo + sibling-worktree layout
- new worktrees and branches following Zazz naming conventions
- repaired or pruned worktree state
- repo guidance for worktree usage in `AGENTS.md` or related docs when explicitly requested
- command examples for the Worktrunk workflow used by this skill
