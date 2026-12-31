# Workspace Setup and GitHub Comment Reference

Load this reference during Step 1 (cloud or sandboxed sessions) or Step 4
(closing an issue, creating the worktree, and posting the start checkpoint).

## GitHub CLI working directory

`<repo-container>` and `.bare/` are not Git checkouts. Run `gh` commands either:
- from inside a worktree (for example `<repo-container>/<integration>/` during
  read-only triage, or `<repo-container>/Issue-<num>-<three-to-four-words>/`
  after creation), or
- from `<repo-container>` with `--repo <owner>/<repo>` explicitly set.

## Worktree creation

### Local bare-repo container (Worktrunk preferred)

Run from the repository container (the folder holding `.bare/` and the
integration worktree such as `stage/`). Worktrunk is preferred because its
`copy-ignored` hook copies `.env` and other gitignored local files into the new
sibling checkout automatically.

```bash
# 1. Confirm the local integration worktree is clean (stop if any tracked or untracked changes appear)
git -C <integration> status --short --branch

# 2. Update local integration worktree and bare remote-tracking ref
git -C <integration> pull --ff-only
git --git-dir=.bare fetch origin <integration>:refs/remotes/origin/<integration>

# 3. Check existing worktrees so you do not duplicate active work (fast and sandbox-safe)
git --git-dir=.bare worktree list

# 4. Create the sibling worktree and flat branch
wt -C .bare switch --create Issue-<num>-<three-to-four-words> \
  --base origin/<integration> \
  --path "<repo-container>/Issue-<num>-<three-to-four-words>"
```

If Worktrunk (`wt`) is unavailable, use native `git worktree` and copy only the
required gitignored local files deliberately without printing secrets:

```bash
git --git-dir=.bare worktree add Issue-<num>-<three-to-four-words> \
  -b Issue-<num>-<three-to-four-words> origin/<integration>
```

After either creation method, run `direnv allow` when the repository has `.envrc`:

```bash
direnv allow "<repo-container>/Issue-<num>-<three-to-four-words>"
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
git worktree list
```

Confirm `git rev-parse --path-format=absolute --git-common-dir` resolves to
`<repo-container>/.bare` and `git worktree list` shows the new sibling checkout.

### Cloud sessions

When working in a cloud checkout that does not use a local `.bare/` sibling
container:

1. Confirm the working tree is clean (`git status --short --branch`); stop if
   uncommitted work exists.
2. Fetch the integration branch directly from GitHub:
   `git fetch origin <integration>`
3. Assess and reproduce read-only against `origin/<integration>` (for example on
   a clean detached checkout at `origin/<integration>`).
4. When authorized to fix, create the flat branch directly from
   `origin/<integration>`:
   `git checkout -b Issue-<num>-<three-to-four-words> origin/<integration>`
   (or a linked worktree beside the repo root if the cloud environment uses
   worktrees, keeping the same `Issue-<num>-<three-to-four-words>` name).
5. Verify `git branch --show-current`, `git status --short --branch`, and the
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

Repeat the `Command` / `Observed` bullets when combining multiple checks (for
example, regression unit tests plus an end-to-end reproduction). Write the
comment to a temporary or scratch file and publish with `--body-file` to avoid
brittle shell quoting (add `--repo <owner>/<repo>` when running outside a
worktree):

```bash
gh issue comment <num> --body-file <comment-file>
gh issue close <num> --reason completed
gh issue view <num> --json state,stateReason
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

Publish with `--body-file` from inside the new worktree (or with `--repo <owner>/<repo>`):

```bash
gh issue comment <num> --body-file <comment-file>
```
