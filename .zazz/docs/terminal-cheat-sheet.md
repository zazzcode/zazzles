<!-- DO NOT CHANGE THE FORMAT OR LAYOUT OF THIS FILE. -->

# Zazzles terminal cheat sheet

> **Do not change the format or layout of this file.** People copy commands from it. Every command has its own
> `bash` block with a copy button, and a short line above says what it does. Never move commands into tables. The command
> that updates `stage` stays first. To add a command, add a block in the same style at the end of the matching section.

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

## Worktrees with Worktrunk

Worktrunk is optional. The [worktree setup guide](worktree-setup.md#worktrunk-usage) owns the
recommendation, local-file rationale and expected `.bare/` sibling layout. Native Git is fully
supported there. Contributors choosing another local setup can still submit feature-branch PRs;
agents in the maintained workspace MUST follow [AGENTS.md](../../AGENTS.md#worktree-location).

This reference covers the optional CLI, not a different repository layout. Resolve `<repo-container>`
to the existing container; use an absolute path when substituting it below. Commands were checked
against installed `wt v0.81.0` and the official [switch](https://worktrunk.dev/switch/),
[remove](https://worktrunk.dev/remove/) and [configuration](https://worktrunk.dev/config/) references.
Check your installed `wt <command> --help` before using version-dependent flags.

## Inspect and reuse first

From the container:

```bash
wt -C .bare list
```

```bash
wt -C .bare config show
```

From a sibling checkout, use `wt -C ../.bare ...`. Inspect configuration locally; do not publish
credential-bearing hook commands. The assigned path takes precedence over an old handoff.

If the assigned worktree already exists, enter it directly and verify it:

```bash
cd <repo-container>/nextjs-support-mvp
```

```bash
pwd
```

```bash
git branch --show-current
```

```bash
git status --short --branch
```

```bash
git rev-parse --path-format=absolute --git-common-dir
```

```bash
git worktree list
```

The common directory must resolve to `<repo-container>/.bare`. A new session or a new step in the
same deliverable does not require another checkout. `wt switch` can create a checkout even without
`--create` when a branch has no worktree, so inspect the list and destination before switching.
Shell directory switching requires Worktrunk shell integration; verify `pwd` rather than assuming
that a command changed the calling shell's directory.

## Create an authorized independent worktree

First update the remote base, then give Worktrunk an explicit direct sibling destination. `--path`
is available in the checked CLI version; use the native Git procedure if yours lacks that option.

```bash
cd <repo-container>
```

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
```

```bash
wt -C .bare switch --create my-feature --base origin/stage --path "<repo-container>/my-feature"
```

```bash
cd <repo-container>/my-feature
```

Run the verification commands above. Configured path templates, hooks and tool defaults MUST NOT
place a checkout outside the required sibling layout. Use flat branch names for new branches.
Preserve existing local changes and never use `--clobber` to resolve a path collision blindly.

## Review an existing PR

Reuse its assigned local worktree when one exists. If an independent review checkout is needed,
inspect the PR branch and existing checkouts before creating a direct sibling review directory:

```bash
wt -C <repo-container>/.bare switch pr:123 --path "<repo-container>/review-123"
```

The PR shortcut may fetch a branch and create a checkout; it is not merely a read-only view.
Verify the actual path and branch before reviewing. PRs target `stage`; humans approve and merge.
Agents MUST NOT use `wt merge` or `wt step push` to integrate into `stage` or `main`. Publish feature
commits using ordinary `git push` from the assigned checkout.

## Local files and hooks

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

Inspect approval state without modifying it:

```bash
wt -C <repo-container>/.bare config approvals list
```

A contributor may review and approve the declared commands through Worktrunk's normal interactive
flow. For an agent, existing session authorization still governs each hook's actions. Do not silently
rewrite the approval file or approve unrelated commands to get past a prompt. Native Git remains
available when optional hooks are not configured or approved.

## Cleanup

The [setup guide](worktree-setup.md#remove-a-worktree) owns preservation and removal checks. Verify
the exact checkout, uncommitted/ignored files and whether its branch is still needed. Save handoffs
and replay evidence before removing a finished checkout. To remove the checkout while retaining its
branch and wait for completion:

```bash
wt -C <repo-container>/.bare remove my-feature --no-delete-branch --foreground
```

The flags have different scopes:

| Flag | Effect |
|---|---|
| `--force` / `-f` | Removes a dirty checkout, including uncommitted and untracked files |
| `--force-delete` / `-D` | Allows deletion of an unmerged branch |
| `--no-delete-branch` | Keeps the branch when removing the checkout |
| `--foreground` | Waits for removal to finish |

Force flags are deliberate cleanup choices, not routine fixes for a failing command. Do not remove
unrelated active worktrees. Use `git worktree list` to verify the result; review a prune dry run before
removing stale registrations.

## Local excludes and advanced workflows

Keep machine-local configuration out of tracked `.gitignore` changes. Shared local exclusions live
in `<repo-container>/.bare/info/exclude`; inspect a specific rule with `git check-ignore -v <path>`.

Dependent PR stacks are a separate, explicitly scoped workflow: see
[using gh-stack](using-gh-stack.md). A stack does not authorize extra checkouts for steps of one
active deliverable, and any worktree it uses still follows the same sibling layout.

## Cleaning up worktrees and stacked branches

Run these from the repository container (the folder that holds `.bare/`).

### Remove one worktree

`wt remove` deletes the worktree and, if its branch is merged, the local branch too. Run it after
fast-forwarding local `stage`, because `wt` judges "merged" against local branches.

```bash
wt -C .bare remove <worktree-or-branch> --foreground
```

| Flag | Effect |
|---|---|
| `--foreground` | Wait until removal finishes |
| `--no-delete-branch` | Keep the branch |
| `-D` | Delete the branch even if Git thinks it is unmerged |
| `-f` | Remove a worktree with uncommitted or untracked changes (deletes them) |

Before removing, copy anything Git-ignored that you need, such as `.env`:

```bash
cp <old-worktree>/.env <new-worktree>/.env
```

### Find the branches in a stack

A worktree has only one branch checked out; the rest of a stack are plain local branches.

List every local branch, including ones with no worktree:

```bash
wt -C .bare list --branches
```

Show the stack, bottom to top (if it was made with `gh stack`):

```bash
cd <worktree> && gh stack view
```

Show the branches a worktree has had checked out (works without `gh stack`):

```bash
git -C <worktree> reflog | grep "checkout: moving" | head -20
```

### Check what is safe to delete

Branches whose work is already in `stage`:

```bash
git -C .bare branch --merged stage
```

Branches with commits `stage` does not have (look before deleting):

```bash
git -C .bare branch --no-merged stage
```

Commits on a branch that are not in `stage` (no output means it is fully merged):

```bash
git -C .bare log --oneline stage..<branch>
```

A squash or rebase merge on GitHub can leave a branch looking unmerged. Check its PR:

```bash
gh pr list --repo <owner>/<repo> --state merged --head <branch>
```

### Remove a stack

Remove the worktree and its checked-out branch, then delete the other stack branches:

```bash
wt -C .bare remove <worktree> --foreground
```

```bash
git -C .bare branch -d <branch-1> <branch-2> <branch-3>
```

`-d` refuses branches Git does not see as merged. Use `-D` only for branches you have confirmed
are merged, for example by their PR.

### Clean up stale worktree entries

Preview, then prune entries whose folders no longer exist:

```bash
git -C .bare worktree prune --dry-run
```

```bash
git -C .bare worktree prune
```

Confirm what is left:

```bash
git -C .bare worktree list
```

## More Git commands

Run these from the container.

Update the base before you create a worktree:

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
```

Create an authorized worktree without `wt`:

```bash
git --git-dir=.bare worktree add my-feature -b my-feature origin/stage
```

Remove a worktree without `wt`; its branch stays:

```bash
git --git-dir=.bare worktree remove my-feature
```

See which rule ignores a file:

```bash
git -C <worktree> check-ignore -v <path>
```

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
