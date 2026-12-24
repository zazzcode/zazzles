# Zazzles terminal cheat sheet

Commands to copy and paste, one in each block.

## Update your local stage

This brings your `stage` folder up to date with GitHub. If your `stage` has commits of its own, it changes nothing there.

In the repository container, the folder that holds `.bare/` and `stage/`:

```bash
git -C stage pull --ff-only
```

Inside the `stage` folder:

```bash
git pull --ff-only
```

From any other folder, with the container's absolute path:

```bash
git -C "<repo-container>/stage" pull --ff-only
```

## All sections

| Section | Use it to |
|---|---|
| [Worktrees with Worktrunk](#worktrees-with-worktrunk) | List, create, review and remove checkouts with the optional `wt` |
| [Worktrees and branches with plain Git](#worktrees-and-branches-with-plain-git) | Do the same without `wt`, and see what is merged |
| [Build and test](#build-and-test) | Build the tools and run the checks |
| [Disk space](#disk-space) | See what is free, and clear Go's build cache |
| [Pull requests with gh](#pull-requests-with-gh) | Open, read and check a pull request |
| [Worktrunk rules and background](#worktrunk-rules-and-background) | Read what to check first, and how hooks and removal flags work |

Replace every `<...>`, and names such as `my-feature` and `123`. `<repo-container>` is the folder that holds `.bare/`;
use its absolute path. The guide linked in each section owns the rules. Agents load only the section they need.

## Worktrees with Worktrunk

Run these from the container. From a sibling checkout, use `wt -C ../.bare ...`.

List the worktrees:

```bash
wt -C .bare list
```

List every local branch, also those without a worktree:

```bash
wt -C .bare list --branches
```

Show the configuration:

```bash
wt -C .bare config show
```

Show which hooks are approved, without changing it:

```bash
wt -C .bare config approvals list
```

Create an authorized worktree. First update the base:

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
```

Then create it:

```bash
wt -C .bare switch --create my-feature --base origin/stage --path "<repo-container>/my-feature"
```

Go into it:

```bash
cd my-feature
```

Check out a pull request for review:

```bash
wt -C .bare switch pr:123 --path "<repo-container>/review-123"
```

Copy an ignored file that you still need, before you remove its worktree:

```bash
cp <old-worktree>/.env <new-worktree>/.env
```

Remove a worktree and keep its branch:

```bash
wt -C .bare remove my-feature --no-delete-branch --foreground
```

Remove a worktree and, if it is merged, its local branch:

```bash
wt -C .bare remove <worktree-or-branch> --foreground
```

[Worktrunk rules and background](#worktrunk-rules-and-background) has the hooks, the flags and what to check before you
create or remove a worktree.

## Worktrees and branches with plain Git

The [worktree setup guide](worktree-setup.md) owns the layout, the checks and the
[creation steps](worktree-setup.md#creating-feature-deliverable-or-proposal-worktrees).

### Check a worktree before you edit

Run these inside the worktree.

Show the folder:

```bash
pwd
```

Show the branch:

```bash
git branch --show-current
```

Show local changes and the distance to the remote:

```bash
git status --short --branch
```

Show the shared Git folder; it must be `<repo-container>/.bare`:

```bash
git rev-parse --path-format=absolute --git-common-dir
```

List all worktrees:

```bash
git worktree list
```

### Create, list and clean up

Run these from the container.

Update the base before you create a worktree:

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
```

Create an authorized worktree:

```bash
git --git-dir=.bare worktree add my-feature -b my-feature origin/stage
```

List all worktrees:

```bash
git -C .bare worktree list
```

Remove a worktree; its branch stays:

```bash
git --git-dir=.bare worktree remove my-feature
```

See which entries have no folder any more:

```bash
git -C .bare worktree prune --dry-run
```

Remove those entries:

```bash
git -C .bare worktree prune
```

Branches whose work is already in `stage`:

```bash
git -C .bare branch --merged stage
```

Branches with commits that `stage` does not have:

```bash
git -C .bare branch --no-merged stage
```

Commits of a branch that are not in `stage`; no output means fully merged:

```bash
git -C .bare log --oneline stage..<branch>
```

Branches that a worktree had checked out:

```bash
git -C <worktree> reflog | grep "checkout: moving" | head -20
```

Delete merged branches:

```bash
git -C .bare branch -d <branch-1> <branch-2>
```

See which rule ignores a file:

```bash
git -C <worktree> check-ignore -v <path>
```

- These commands compare with your local `stage`. A squash or rebase merge on GitHub can leave a branch looking
  unmerged: [check its pull request](#pull-requests-with-gh).
- `-d` refuses branches that Git does not see as merged. Use `-D` only for branches you have confirmed are merged, for
  example by their pull request.
- Keep machine-local configuration out of tracked `.gitignore` changes. Shared local exclusions live
  in `<repo-container>/.bare/info/exclude`.

### Stacked branches

A worktree has only one branch checked out; the rest of a stack are plain local branches. Stacks are a separate,
explicitly scoped workflow: see [using gh-stack](using-gh-stack.md). A stack does not authorize extra checkouts for
steps of one active deliverable, and any worktree it uses still follows the same sibling layout.

Show the stack, if it was made with `gh stack`; run it inside the worktree:

```bash
gh stack view
```

To remove a finished stack, remove its worktree and checked-out branch first, then delete the other branches, with the
commands above.

## Build and test

The [contributor guide](../../docs/contributing.md#verification) owns the checks. Run these from the folder with `go.mod`.

Build Audit:

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
```

Build the `remediate` tool:

```bash
go build -o bin/remediate ./agent/cmd/remediate
```

Build Code Scan:

```bash
go build -o bin/scan ./scan/cmd/scan
```

Test the packages you work on:

```bash
go test ./scan/internal/judge ./scan/cli -count=1
```

Test everything, with the race detector:

```bash
go test -race ./... -count=1
```

List Go files with wrong format; no output is good:

```bash
gofmt -l audit agent scan cmd tools internal
```

Look for suspicious code:

```bash
go vet ./...
```

Check the living documents:

```bash
go test ./tools/docguard
```

Check changed Markdown; commit first:

```bash
go run ./tools/mdlint -base "$(git merge-base origin/stage HEAD)"
```

Count the size of the pull request; commit first:

```bash
go run ./tools/prsize -base "$(git merge-base origin/stage HEAD)"
```

See which tests CI will choose; commit first:

```bash
go run ./tools/testselect -base "$(git merge-base origin/stage HEAD)"
```

## Disk space

See the free space on macOS:

```bash
df -h /System/Volumes/Data
```

See the size of Go's build cache:

```bash
du -sh "$(go env GOCACHE)"
```

Clear Go's build cache:

```bash
go clean -cache
```

Go's build cache can grow beyond 100 GB when many agents build at once. It holds only what Go can make again, such
as compiled code and saved test results, so clearing it loses no work. The next builds take longer.

- Do not clear it while other agents test, unless the disk is almost full. A test that runs at that moment may have to
  run again.
- The message "directory not empty" only means that a build was writing at the same time.

## Pull requests with gh

The [PR process](../standards/pr-process.md) owns titles, drafts, reviews and merging. Agents never merge.
Run these inside a worktree. Elsewhere, also in the container, add `--repo <owner>/<repo>`.

Open a draft:

```bash
gh pr create --draft --base stage
```

Open a draft on top of another branch:

```bash
gh pr create --draft --base <parent-branch>
```

Read a pull request:

```bash
gh pr view <number>
```

See its checks:

```bash
gh pr checks <number>
```

Read the log of a failed job:

```bash
gh run view <run> --job <job> --log-failed
```

Find the merged pull request of a branch:

```bash
gh pr list --state merged --head <branch>
```

## Worktrunk rules and background

Worktrunk is optional. The [worktree setup guide](worktree-setup.md#worktrunk-usage) owns the
recommendation, local-file rationale and expected `.bare/` sibling layout. Native Git is fully
supported there. Contributors choosing another local setup can still submit feature-branch PRs;
agents in the maintained workspace MUST follow [AGENTS.md](../../AGENTS.md#worktree-location).

This section covers the optional CLI, not a different repository layout. Commands were checked
against installed `wt v0.81.0` and the official [switch](https://worktrunk.dev/switch/),
[remove](https://worktrunk.dev/remove/) and [configuration](https://worktrunk.dev/config/) references.
Check your installed `wt <command> --help` before using version-dependent flags.

### Inspect and reuse first

Inspect configuration locally; do not publish credential-bearing hook commands. The assigned path takes
precedence over an old handoff. If the assigned worktree already exists, enter it directly and
[verify it](#worktrees-and-branches-with-plain-git).

A new session or a new step in the same deliverable does not require another checkout. `wt switch` can create a
checkout even without `--create` when a branch has no worktree, so inspect the list and destination before switching.
Shell directory switching requires Worktrunk shell integration; verify `pwd` rather than assuming
that a command changed the calling shell's directory.

### Create an authorized independent worktree

First update the remote base, then give Worktrunk an explicit direct sibling destination. `--path`
is available in the checked CLI version; use the native Git procedure if yours lacks that option.

The commands are under [Worktrees with Worktrunk](#worktrees-with-worktrunk).

Then [verify the checkout](#worktrees-and-branches-with-plain-git). Configured path templates, hooks and tool
defaults MUST NOT place a checkout outside the required sibling layout. Use flat branch names for new branches.
Preserve existing local changes and never use `--clobber` to resolve a path collision blindly.

### Review an existing PR

Reuse its assigned local worktree when one exists. If an independent review checkout is needed,
inspect the PR branch and existing checkouts before creating a direct sibling review directory.

The PR shortcut may fetch a branch and create a checkout; it is not merely a read-only view.
Verify the actual path and branch before reviewing. PRs target `stage`; humans approve and merge.
Agents MUST NOT use `wt merge` or `wt step push` to integrate into `stage` or `main`. Publish feature
commits using ordinary `git push` from the assigned checkout.

### Local files and hooks

Native Git does not copy ignored files. Worktrunk can copy them with an optional `copy-ignored` hook,
configured in the machine-local `.config/wt.toml`. Inspect the source checkout and selected files;
copy only task-required configuration, never overwrite a contributor's existing `.env`, and never
print credentials. Later edits are not synchronized between worktrees.

A local hook may also copy `.zazz/ephemeral/`; copied handoffs are historical context and MUST NOT
change the active assignment. Preserve useful records and start the current task's own run log.
Generated binaries, installed dependencies and stale analysis output should be rebuilt or kept out
of the copy. Inspect hook templates before running them; hook setup is not required to contribute.

Some existing bare-workspace configurations use worktree-specific `core.bare=false` and
`core.worktree` overrides with `extensions.worktreeConfig=true`. If Git reports that the command
must run in a worktree, inspect this configuration and the common Git directory before changing it.
Do not turn the shared `.bare/` into a non-bare repository to work around a checkout error.

### Hook approvals

A contributor may review and approve the declared commands through Worktrunk's normal interactive
flow. For an agent, existing session authorization still governs each hook's actions. Do not silently
rewrite the approval file or approve unrelated commands to get past a prompt. Native Git remains
available when optional hooks are not configured or approved.

### Remove a worktree

The [setup guide](worktree-setup.md#remove-a-worktree) owns preservation and removal checks. Verify
the exact checkout, uncommitted/ignored files and whether its branch is still needed. Save handoffs
and replay evidence before removing a finished checkout, and copy an ignored file that you still need, such as `.env`.

`wt remove` judges "merged" against local branches, so fast-forward local `stage` first.

| Flag | Effect |
|---|---|
| `--foreground` | Waits for removal to finish |
| `--no-delete-branch` | Keeps the branch when removing the checkout |
| `--force-delete` / `-D` | Allows deletion of an unmerged branch |
| `--force` / `-f` | Removes a dirty checkout and deletes its uncommitted and untracked files |

Force flags are deliberate cleanup choices, not routine fixes for a failing command. Do not remove
unrelated active worktrees. Use `git -C .bare worktree list` to verify the result; review a prune dry run before
removing stale registrations.
