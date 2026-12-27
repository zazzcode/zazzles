# Zazzles worktree setup

Use this guide for commands and recovery. Follow the
[assigned worktree rules](../standards/agent-execution.md#worktree-location) and
[authorization](../standards/agent-execution.md#authorization-and-delivery).

Native `git worktree` is fully supported. Worktrunk is **optional but recommended**, especially for
its configured copy hook that carries `.env` and other needed gitignored local files into new
worktrees. Its commands and hooks are in the [cheat sheet](terminal-cheat-sheet.md#worktrees-with-worktrunk). Both tools use the existing
`.bare/` repository in the layout below.

## Required Model

The preferred workflow for **all contributors** is a bare-repo container with sibling worktrees,
following the maintainer's setup for consistency. Contributors can use another local layout and submit feature-branch PRs; this convention is not a PR acceptance requirement.
They adapt the setup, paths and commands for their environment. For agents, the
[assigned checkout](../standards/agent-execution.md#worktree-location) controls.

Zazzles's container layout (resolve the development root using the
[orientation](zazzles-agent-orientation.md#portable-workspace-and-dev_root)):

```text
zazzles/                         # container; not a development checkout
├── .bare/                    # shared Git directory
├── stage/                    # integration and current definition worktree
├── feature-<spec>/           # assigned feature worktree, possibly several branches
└── main/                     # optional release worktree; need not exist now
```

Use the existing assigned checkout. For multiple PRs, the [slice plan](../standards/pr-slices.md#plan-the-slices-before-implementation)
shows which branches are independent and which depend on a parent. The assigned checkout
can host a sequence of either kind.

### Start or resume in an existing worktree

Run these read-only checks from the assigned checkout before editing:

```bash
pwd
git branch --show-current
git status --short --branch
git rev-parse --path-format=absolute --git-common-dir
git worktree list
```

Compare the working directory, branch and common Git directory to the assignment. Check
for local or ignored files and inspect any divergence before switching branches or recovering
work. For an unexpected checkout or a stale handoff follow the
[worktree rules](../standards/agent-execution.md#worktree-location).

Example: a contributor assigned `<repo-container>/nextjs-support-mvp` works there. A handoff naming
`<repo-container>/.claude/worktrees/...` does not authorize using that nested checkout.

## Why This Pattern

This pattern gives the methodology three important properties:

- isolation: each active effort has its own checkout and branch
- recoverability: a failed line of work can be abandoned cleanly
- consistency: builders and AI agents can use the same branch/worktree mental model

It also pairs well with the methodology's document model:

- durable docs stay in Git
- durable specs stay tracked; transient execution artifacts stay local under the declared document model
- worktrees keep those transient artifacts scoped to one effort at a time

## Integration Worktree

The `stage/` checkout tracks reviewed work. See the
[integration checkout exception](../standards/agent-execution.md#worktree-location)
for explicitly assigned documentation and [PR process](../standards/pr-process.md#draft-first-human-merge)
for integration and releases.

## New Setup Paths

The maintained workspace already has `.bare/`. Do not rerun conversion
or create another clone there. These examples are for an explicitly requested initial workspace
setup. Conversion requires a full clone whose `.git` is a directory, not a linked worktree's `.git`
file. Preserve existing work and configuration before conversion.

### Option A: Convert an existing clone

If you already have a normal clone and want to convert it into the bare + sibling-worktree layout:

1. Make sure your current checkout is clean or intentionally stashed/committed.
2. Rename `.git` to `.bare`.
3. Mark `.bare` as a bare repository.
4. Create the integration worktree from the repo's declared integration branch.

Example:

```bash
cd <repo-container>
git status

mv .git .bare
git --git-dir=.bare config --bool core.bare true

git --git-dir=.bare worktree add stage -b stage origin/stage
# or, if that branch does not exist yet:
git --git-dir=.bare worktree add stage -b stage origin/main
```

### Option B: Fresh setup

If you are starting from scratch:

```bash
mkdir -p <repo-container>
cd <repo-container>
git clone --bare <repo-url> .bare
git --git-dir=.bare worktree add stage -b stage origin/stage
# or, if that branch does not exist yet:
git --git-dir=.bare worktree add stage -b stage origin/main
```

## Verification Checklist

After setup, verify:

- `.bare/` exists and is the shared Git directory
- the integration worktree exists
- `git --git-dir=.bare rev-parse --is-bare-repository` returns `true`
- `git --git-dir=.bare worktree list` shows the expected worktrees
- the integration worktree is on the expected base branch

Useful commands:

```bash
git --git-dir=.bare rev-parse --is-bare-repository
git --git-dir=.bare worktree list
git -C stage branch -vv
```

## Reference application checkout

Juice Shop has a separate checkout. See the
[reference sample rules](../standards/run-artifacts.md#reference-samples) and
[typical locations](zazzles-agent-orientation.md#available-vulnerable-sample-apps).
There is no fixture root flag or environment contract today.

The [acceptance-target plan](../project/implementation-plan.md#acceptance-targets) owns revision and
challenge mapping, inclusion/exclusion, and fixture evaluation scope.

## Linked-computer agent toolchain

A cloud agent session linked to the user's computer runs shell commands in a Linux arm64 VM. That
VM has a C compiler but no Go toolchain and no network, so it cannot download Go or modules. A shared,
untracked `.tools/` directory in the container root (beside `.bare/`, outside every worktree) supplies
both. Human contributors on macOS do not need it; see [contributing](../../docs/contributing.md).

One-time setup on the user's computer, from the container root (repeat the last line after `go.mod`
changes; use the Go version that `go.mod` declares):

```bash
mkdir -p .tools && cd .tools
curl -LO https://go.dev/dl/go1.27.2.linux-arm64.tar.gz
tar -xzf go1.27.2.linux-arm64.tar.gz && rm go1.27.2.linux-arm64.tar.gz
cd ../<worktree> && GOMODCACHE="$(cd .. && pwd)/.tools/gomod" go mod download
```

Agent environment for each VM command (the container is mounted at `$HOME/mnt/<container>`):

```bash
T=$HOME/mnt/zazzles/.tools
export GOROOT=$T/go PATH=$T/go/bin:$PATH GOMODCACHE=$T/gomod GOCACHE=$HOME/.cache/zazzles-go \
  GOTOOLCHAIN=local GOPROXY=off GOFLAGS='-mod=readonly -buildvcs=false' CGO_ENABLED=1
```

The worktree's `.git` file names a macOS path the VM cannot see; set
`GIT_DIR=$HOME/mnt/zazzles/.bare/worktrees/<worktree>` and `GIT_WORK_TREE=<worktree path>` for Git.
VM results are Linux results, matching CI; a macOS run before a PR remains worthwhile.

## Branch Naming Rules

Follow the [flat branch naming rule](../standards/agent-execution.md#worktree-location).
For example, `feature-rbac` and `docs-reorg-mw1` can also name sibling directories.
A name like `feature/rbac` would create nested paths if used as a directory name.

## Creating Feature, Deliverable, or Proposal Worktrees

First list existing worktrees and reuse the assigned checkout if it exists. For an authorized new
independent deliverable, run from the container and name an explicit direct sibling destination:

```bash
git --git-dir=.bare worktree list
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
git --git-dir=.bare worktree add feature-rbac -b feature-rbac origin/stage
```

Then `cd <repo-container>/feature-rbac` and run the start/resume checks above. Do not use a nested
or external destination. Native Git does not copy ignored `.env`, local tool configuration or
handoffs: inspect and copy only the required files deliberately, preserving credentials and existing
content. Worktrunk users can follow the [optional hook setup](terminal-cheat-sheet.md#local-files-and-hooks).

## Deliverables Directory Policy

Keep [tracked contracts](../specifications/README.md#storage-policy) with their changes.
Use [execution records](../standards/agent-execution.md#execution-records) for notes and handoffs.
Machine-local files can use local exclude rules. See the
[handoff example](agent-execution-discipline.md#execution-records).

## Daily Operations

### List worktrees

```bash
git --git-dir=.bare worktree list
git --git-dir=.bare worktree list --verbose
```

### Keep a branch current

For a standalone feature branch after checking the diff. For a stack, use the
[parent update rules](../standards/pr-process.md#review-before-stacking).

```bash
cd <repo-container>/feature-rbac
git fetch origin
git merge origin/stage
```

### Commit and push

```bash
cd <repo-container>/feature-rbac
git add <changed-paths>
git commit -m "[DOC] Describe the change"
git push origin feature-rbac
```

### Remove a worktree

Before removal, verify the exact path, branch, uncommitted changes and ignored files. Preserve
handoffs and replay evidence outside the checkout if needed after cleanup. Remove only the assigned
finished/redundant checkout; removing a worktree and deleting its branch are separate decisions.

```bash
git -C <repo-container>/feature-rbac status --short --ignored
cd <repo-container>
git --git-dir=.bare worktree remove feature-rbac
git --git-dir=.bare worktree prune --dry-run
```

Use forced removal only after intentionally preserving or discarding the local files it would
remove. Prune stale registrations after reviewing the dry run; pruning does not remove live checkouts.

## Worktrunk Usage

Worktrunk is optional but recommended for local-file setup: its configured `copy-ignored` hook can
carry `.env` and other needed gitignored files into a new sibling checkout. Native Git above supports
the complete workflow; copy the needed local files deliberately when using it.
If using `wt`, first inspect existing worktrees and configuration:

```bash
wt -C <repo-container>/.bare list
wt -C <repo-container>/.bare config show
```

A Worktrunk switch can create a checkout when none exists. For authorized creation, explicitly set a
direct sibling path and base; verify the resulting checkout before editing. The
[cheat sheet](terminal-cheat-sheet.md#worktrees-with-worktrunk) owns commands, local file copying, approval handling and cleanup flags.
Publish with `git push` from the feature checkout. See the
[integration restrictions](../standards/agent-execution.md#worktree-location) for Worktrunk.

## Review and PR Flow

See [publication checks](../standards/agent-execution.md#worktree-location),
[draft PRs](../standards/pr-process.md#draft-first-human-merge) and
[branch targets](../standards/pr-slices.md#stacks).

## Recovery Model

One of the reasons the methodology requires worktrees is recovery.

If a session of work:

- goes down the wrong path
- fails owner review
- reveals that the proposal, feature requirements document, or deliverable specification is wrong

first repair the assigned checkout when safe. If replacement is explicitly warranted, preserve its
work and execution records, revise the governing contract, and use a direct sibling registered with
the same `.bare/`. Do not create a tool-specific or external fallback checkout.

Useful commands:

```bash
git --git-dir=.bare worktree remove my-failed-branch
git --git-dir=.bare worktree prune
```

## Operational Rules

See [agent execution](../standards/agent-execution.md#worktree-location)
and [PR process](../standards/pr-process.md#draft-first-human-merge).

## Relationship to the Methodology

The [delivery cycle](zazz-methodology.md#specification-driven-delivery-cycle)
shows how the checkout, contract, evidence and human decision fit together.
