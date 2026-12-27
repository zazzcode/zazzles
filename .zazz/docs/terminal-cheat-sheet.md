# Zazzles terminal cheat sheet

> **Agents: any addition or edit MUST follow the existing styling and structure.** One heading and one copy block for each
> command, no tables.

The container is the folder that holds `.bare/` and `stage/`. Replace `<repo-container>` with its absolute path, and every
other `<...>`, `my-feature` and `123` with your own.

## Index

- [Update stage](#update-stage)
- [List and check worktrees](#list-and-check-worktrees)
- [New worktree](#new-worktree)
- [PR review](#pr-review)
- [Two agents on one PR](#two-agents-on-one-pr)
- [Clean up](#clean-up)
- [Branches](#branches)
- [Pull requests](#pull-requests)
- [Stacked pull requests](#stacked-pull-requests)
- [Build and test](#build-and-test)
- [Disk space](#disk-space)
- [Worktrunk and ignored files](#worktrunk-and-ignored-files)
- [Appendix](#appendix): background and setup details, such as [`wt.toml`](#local-files-and-hooks)

## Update stage

### Update your local stage

From the container. If your `stage` has commits of its own, this changes nothing there.

```bash
git -C stage pull --ff-only
```

### Update stage from inside the stage folder

```bash
git pull --ff-only
```

### Update stage from any other folder

```bash
git -C "<repo-container>/stage" pull --ff-only
```

## List and check worktrees

### List worktrees

From the container.

```bash
wt -C .bare list
```

### List worktrees from inside a worktree

```bash
wt -C ../.bare list
```

### List worktrees and all local branches

From the container.

```bash
wt -C .bare list --branches
```

### Check where you are before you edit

Inside the worktree. The last command must show `<repo-container>/.bare`.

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

## New worktree

Run these from the container.

### Create a worktree

First update the base, then create the worktree, then go into it. [Details](#before-you-create-a-worktree).

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
```

```bash
wt -C .bare switch --create my-feature --base origin/stage --path "<repo-container>/my-feature"
```

```bash
cd <repo-container>/my-feature
```

## PR review

Run these from the container. Replace `123` with the number of the pull request.

### Open a PR for review

[Details](#before-you-review-a-pull-request). If `wt` says that the branch already has a worktree, use the next command.

```bash
wt -C .bare switch pr:123 --path "<repo-container>/review-123"
```

### Open a PR for review when its branch is already open

Git allows a branch in one worktree only. This opens the PR's newest commit without a branch: read and test there, but do
not commit. Fetch the PR, then open it:

```bash
git --git-dir=.bare fetch origin pull/123/head
```

```bash
git --git-dir=.bare worktree add --detach review-123 FETCH_HEAD
```

### Remove the review worktree

```bash
wt -C .bare remove "<repo-container>/review-123" --foreground
```

## Two agents on one PR

For subagents, follow [delegation](../standards/agent-execution.md#delegated-agents).
The second-checkout example below applies only to separately assigned independent sessions.
`<pr-branch>` is the branch of the pull request on GitHub.

### Take turns in one worktree

Before the other agent starts, the first one commits and stops. This must show no changed files:

```bash
git status --short --branch
```

### Give the second agent its own worktree

Only for an independent session explicitly assigned a second sibling by the owner.
A delegated agent stays in the original checkout. Run these from the container.

```bash
git -C .bare fetch origin
```

```bash
wt -C .bare switch --create my-review --base origin/<pr-branch> --path "<repo-container>/my-review"
```

```bash
git -C my-review branch -u origin/<pr-branch>
```

### Copy the .env file if it is missing

From the container. The [hook of `wt`](#local-files-and-hooks) normally copies it from `stage`.

```bash
cp stage/.env my-review/.env
```

### Get the work of the other agent

Inside the assigned worktree, before starting and before each push. Commit first.
If the branches have diverged, inspect the differences and follow the
[update rules](../standards/pr-process.md#review-before-stacking).

```bash
git pull --ff-only
```

### Push to the shared branch

Inside the assigned checkout. If Git refuses, check for divergence before trying again.

```bash
git push origin HEAD:<pr-branch>
```

## Clean up

Run these from the folder containing `.bare/` and `stage/`. Keep `-C .bare` on the `wt` commands so they find the repository.

### Check the branch and local files

Replace `my-checkout` with the folder name. The branch name can differ. If the first line reads
`## my-feature...origin/my-feature`, use `my-feature` in the commands below.

```bash
git -C my-checkout status --short --branch --ignored
```

### Save the .env file before you remove a worktree

Save any changes and ignored files (`!!`) you need. Keeping the branch saves only committed work.
For example, replace `other-checkout` with the destination folder to copy your `.env`.

```bash
cp -i my-checkout/.env other-checkout/.env
```

### Remove a worktree and its merged branch

[Update stage](#update-your-local-stage) first. This removes the folder and deletes the local branch if Worktrunk
considers it merged. To keep the branch, use the next command instead.

```bash
wt -C .bare remove my-feature --foreground
```

### Remove a worktree and keep its branch

Use this to free disk space while keeping the local branch.

```bash
wt -C .bare remove my-feature --no-delete-branch --foreground
```

### Verify removal and find retained branches

Check that the folder is gone. A branch you kept still appears in the list.

```bash
wt -C .bare list --branches
```

### Delete merged branches

To delete a branch you kept, [update stage](#update-your-local-stage) after the merge and run the command below.
“No worktree found” is expected. The next line says whether `wt` deleted the branch.
If it says unmerged, stop and [check the commits](#see-which-commits-of-a-branch-are-not-in-stage).

```bash
wt -C .bare remove my-feature --foreground
```

### Clean up worktree entries without a folder

Preview, then clean up. `wt` has no command for this: `wt step prune` removes merged worktrees with their folders.

```bash
git -C .bare worktree prune --dry-run
```

```bash
git -C .bare worktree prune
```

## Branches

Run these from the container. They compare with your local `stage`, so [update it](#update-your-local-stage) first.

### Find branches that are already in stage

```bash
git -C .bare branch --merged stage
```

### Find branches that are not in stage

Look at these before you delete anything.

```bash
git -C .bare branch --no-merged stage
```

### See which commits of a branch are not in stage

No output means that the branch is fully merged.

```bash
git -C .bare log --oneline stage..<branch>
```

### Check if the pull request of a branch was merged

A squash or rebase merge on GitHub can leave a branch looking unmerged.

```bash
gh pr list --repo <owner>/<repo> --state merged --head <branch>
```

### Show the branches that a worktree had checked out

```bash
git -C <worktree> reflog | grep "checkout: moving" | head -20
```

## Pull requests

Run these inside a worktree. Elsewhere, add `--repo <owner>/<repo>`. The [PR process](../standards/pr-process.md) owns
titles, drafts, reviews and merging. Agents never merge.

### Open a draft

```bash
gh pr create --draft --base stage
```

### Open a draft on top of another branch

```bash
gh pr create --draft --base <parent-branch>
```

### Read a pull request

```bash
gh pr view <number>
```

### See the checks of a pull request

```bash
gh pr checks <number>
```

### Read the log of a failed check

```bash
gh run view <run> --job <job> --log-failed
```

## Stacked pull requests

For pull requests that build on each other. Run these inside the worktree of the stack. [Using
gh-stack](using-gh-stack.md) gives the commands. Check the
[review order and update restrictions](../standards/pr-process.md#review-before-stacking)
before adding branches or publishing drafts.

### Show the stack

```bash
gh stack view
```

### Start a stack

```bash
gh stack init --base stage <branch>
```

### Add a branch on top

```bash
gh stack add <branch>
```

### Go to the bottom branch

```bash
gh stack bottom
```

### Go to the top branch

```bash
gh stack top
```

### Push the stack

```bash
gh stack push
```

### Open drafts for the whole stack

```bash
gh stack submit --auto
```

### Carry a change to the branches above

Only for never-pushed branches. [Read this first](using-gh-stack.md).

```bash
gh stack rebase --upstack
```

### Sync the stack with GitHub

This rewrites branches and pushes them. For published branches follow
[review before stacking](../standards/pr-process.md#review-before-stacking) instead.

```bash
gh stack sync
```

## Build and test

Run these from the folder with `go.mod`. The [contributor guide](../../docs/contributing.md#verification) owns the
checks.

### Build Audit

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
```

### Build remediate

```bash
go build -o bin/remediate ./agent/cmd/remediate
```

### Build Code Scan

```bash
go build -o bin/scan ./scan/cmd/scan
```

### Test some packages

```bash
go test ./scan/internal/judge ./scan/cli -count=1
```

### Test everything

With the race detector.

```bash
go test -race ./... -count=1
```

### Check the Go format

No output is good.

```bash
gofmt -l audit agent scan cmd tools internal
```

### Look for suspicious Go code

```bash
go vet ./...
```

### Check the documents

```bash
go test ./tools/docguard
```

### Check changed Markdown

Commit first.

```bash
go run ./tools/mdlint -base "$(git merge-base origin/stage HEAD)"
```

### Count the size of a pull request

Commit first.

```bash
go run ./tools/prsize -base "$(git merge-base origin/stage HEAD)"
```

### See which tests CI will choose

Commit first.

```bash
go run ./tools/testselect -base "$(git merge-base origin/stage HEAD)"
```

## Disk space

### See the free space

On macOS.

```bash
df -h /System/Volumes/Data
```

### See the size of the Go build cache

```bash
du -sh "$(go env GOCACHE)"
```

### Clean the Go build cache

[Details](#before-you-clean-the-go-build-cache).

```bash
go clean -cache
```

### Clean only the saved Go test results

The next test run starts every test again. This frees little space.

```bash
go clean -testcache
```

## Worktrunk and ignored files

### Show the Worktrunk configuration

From the container.

```bash
wt -C .bare config show
```

### Show which hooks are approved

From the container. This changes nothing.

```bash
wt -C .bare config approvals list
```

### See which rule ignores a file

```bash
git -C <worktree> check-ignore -v <path>
```

## Appendix

Background and setup details.

### Worktrees with Worktrunk

The commands are under [list and check worktrees](#list-and-check-worktrees), [new worktree](#new-worktree),
[PR review](#pr-review) and [clean up](#clean-up).

Worktrunk is optional. The [worktree setup guide](worktree-setup.md#worktrunk-usage) owns the
recommendation, local-file rationale and expected `.bare/` sibling layout. Native Git is fully
supported there. Contributors choosing another local setup can still submit feature-branch PRs;
agents in the maintained workspace MUST follow [AGENTS.md](../../AGENTS.md#worktree-location).

This page covers the optional CLI, not a different repository layout. Commands were checked
against installed `wt v0.81.0` and the official [switch](https://worktrunk.dev/switch/),
[remove](https://worktrunk.dev/remove/) and [configuration](https://worktrunk.dev/config/) references.
Check your installed `wt <command> --help` before using version-dependent flags.

### Before you create a worktree

- A new session or a new step in the same deliverable does not require another checkout. If the assigned worktree
  already exists, enter it and [check where you are](#check-where-you-are-before-you-edit). The assigned path takes
  precedence over an old handoff.
- `wt switch` can create a checkout even without `--create` when a branch has no worktree, so
  [list the worktrees](#list-worktrees) first.
- `--path` is available in the checked CLI version; use the
  [native Git procedure](worktree-setup.md#creating-feature-deliverable-or-proposal-worktrees) if yours lacks that option.
- Configured path templates, hooks and tool defaults MUST NOT place a checkout outside the required sibling layout.
- Use flat branch names for new branches. Preserve existing local changes and never use `--clobber` to resolve a path
  collision blindly.
- Shell directory switching requires Worktrunk shell integration; verify `pwd` rather than assuming that a command
  changed the calling shell's directory.
- A stack does not authorize extra checkouts for steps of one active deliverable. Stacks are a separate, explicitly
  scoped workflow: see [using gh-stack](using-gh-stack.md).

### Before you review a pull request

- Reuse its assigned local worktree when one exists. Otherwise inspect the PR branch and the existing checkouts first.
- The PR shortcut may fetch a branch and create a checkout; it is not merely a read-only view. Verify the actual path
  and branch before reviewing.
- A review worktree without a branch has no copied ignored files, such as `.env`, because the hooks of `wt` do not run.
- PRs target `stage`; humans approve and merge. Agents MUST NOT use `wt merge` or `wt step push` to integrate into
  `stage` or `main`. Publish feature commits using ordinary `git push` from the assigned checkout.

### Before you remove a worktree

The [setup guide](worktree-setup.md#remove-a-worktree) owns preservation and removal checks. Verify the exact checkout,
uncommitted and ignored files and whether its branch is still needed. Save handoffs and replay evidence first.
`wt` judges "merged" against local branches, so [update stage](#update-your-local-stage) before.

| Flag | Effect |
|---|---|
| `--force` / `-f` | Removes a dirty checkout, including uncommitted and untracked files |
| `--force-delete` / `-D` | Allows deletion of an unmerged branch |
| `--no-delete-branch` | Keeps the branch when removing the checkout |
| `--foreground` | Waits for removal to finish |

Force flags are deliberate cleanup choices, not routine fixes for a failing command. Do not remove unrelated active
worktrees. [List the worktrees](#list-worktrees) to verify the result; review the preview before you
[clean up entries](#clean-up-worktree-entries-without-a-folder).

### Before you clean the Go build cache

The cache can grow beyond 100 GB when many agents build at once. It holds only what Go can make again, so cleaning it
loses no work. The next builds take longer. Do not clean it while other agents test, unless the disk is almost full. A
test that runs at that moment may have to run again. The message "directory not empty" only means that a build was
writing at the same time.

### Local files and hooks

Inspect the configuration locally; do not publish credential-bearing hook commands. Keep machine-local configuration
out of tracked `.gitignore` changes. Shared local exclusions live in `<repo-container>/.bare/info/exclude`.

A `.config/wt.toml` that copies ignored files into each new worktree can look like this. `exclude` names what stays out:

```toml
pre-start = "wt step copy-ignored"

[step.copy-ignored]
exclude = ["graphify-out/"]
```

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
