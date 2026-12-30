# Workspace Setup and GitHub Comment Reference

Load this reference during Step 1 (cloud sessions) or Step 4 (closing an issue,
creating the worktree, and posting the start checkpoint).

## Worktree creation

### Local bare-repo container (Worktrunk preferred)

Run from the repository container (the folder holding `.bare/` and the
integration worktree such as `stage/`). Worktrunk is preferred because its
`copy-ignored` hook copies `.env` and other gitignored local files into the new
sibling checkout automatically.

```bash
# 1. Update local integration worktree and bare remote-tracking ref
git -C <integration> pull --ff-only
git --git-dir=.bare fetch origin <integration>:refs/remotes/origin/<integration>

# 2. Check existing worktrees so you do not duplicate active work
wt -C .bare list

# 3. Create the sibling worktree and flat branch
wt -C .bare switch --create Issue-<num>-<three-to-four-words> \
  --base origin/<integration> \
  --path "<repo-container>/Issue-<num>-<three-to-four-words>"

# 4. Allow .envrc when direnv is used
direnv allow "<repo-container>/Issue-<num>-<three-to-four-words>"
```

If Worktrunk (`wt`) is unavailable, use native `git worktree` and copy only the
required gitignored local files deliberately without printing secrets:

```bash
git --git-dir=.bare worktree add Issue-<num>-<three-to-four-words> \
  -b Issue-<num>-<three-to-four-words> origin/<integration>
```

**Environment note for sandboxed agents:** `git fetch`, `git pull`, `gh`, `wt`
(reads user Worktrunk config and hooks), and `direnv allow` (writes allow state
under the user's home directory) may require elevated/unsandboxed execution when
running inside a restricted terminal sandbox. Never let `wt` fall back to an
unconfigured path (such as `.bare.<branch>`) if it cannot read its config.

### Verify checkout before editing

Run inside `<repo-container>/Issue-<num>-<three-to-four-words>`:

```bash
pwd
git branch --show-current
git status --short --branch
git rev-parse --path-format=absolute --git-common-dir
```

Confirm `git rev-parse --path-format=absolute --git-common-dir` resolves to
`<repo-container>/.bare`.

### Cloud sessions

When working in a cloud checkout that does not use a local `.bare/` sibling
container:

1. Fetch the integration branch directly from GitHub:
   `git fetch origin <integration>`
2. Assess and reproduce read-only against `origin/<integration>` (for example on
   a clean detached checkout at `origin/<integration>`).
3. When authorized to fix, create the flat branch directly from
   `origin/<integration>`:
   `git checkout -b Issue-<num>-<three-to-four-words> origin/<integration>`
   (or a linked worktree beside the repo root if the cloud environment uses
   worktrees, keeping the same `Issue-<num>-<three-to-four-words>` name).
4. Verify `git branch --show-current`, `git status --short --branch`, and the
   toolchain declared by the repo's linked-computer or cloud setup guide before
   editing.

## GitHub comment templates

Keep public comments concise and free of secrets, raw logs, and machine-local
paths.

### Already resolved (before closing)

```markdown
## Verified resolved on `<integration>`

- **Checked base:** `<integration>` (`<commit-sha>`)
- **Resolved by:** <PR/commit link(s) or summary of later work>
- **Verification:**
  - Command: `<exact verification or reproduction command>`
  - Observed: `<concise result proving the defect no longer reproduces>`

Closing as completed because the full issue is resolved on `<integration>`.
```

### Start checkpoint (when work begins)

```markdown
## Starting work

- **Base:** `<integration>` (`<commit-sha>`)
- **Branch / worktree:** `Issue-<num>-<three-to-four-words>`
- **Confirmed on `<integration>`:** <concise reproduction command and observed failure>

### Approach

<Brief summary of the approved fix or contract scope; link owner decision comment if applicable.>

### Verification plan

- <Regression test(s) that fail on `<commit-sha>` and pass on the fix>
- <Scoped vet/test/manual checks>
```
