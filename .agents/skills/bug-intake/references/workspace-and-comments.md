# Workspace Setup and GitHub Comment Reference

Load the relevant section on demand during Steps 1–5 as linked from `SKILL.md`
(cloud/sandboxed setup, PR/worktree checks, multi-issue batch intake, tracker
status, worktree creation, GitHub comment templates, and the pre-draft PR
self-check).

## GitHub CLI working directory

`<repo-container>` and `.bare/` are not Git checkouts. Run `gh` commands either:
- from inside a worktree (for example `<repo-container>/<integration>/` during
  read-only triage, or `<repo-container>/Issue-<num>-<three-to-four-words>/`
  after creation), or
- from `<repo-container>` with `--repo <owner>/<repo>` explicitly set.

## Checking existing PRs and worktrees

Check both closing links and non-closing references (`Refs #<num>`, branch
names, or PR titles) so a paused draft PR without a closing keyword is never
duplicated:

```bash
# Inspect all PRs mentioning the issue number (filter incidental matches via git log)
gh pr list --repo <owner>/<repo> --state all --search "<num>" \
  --json number,state,isDraft,headRefName,title,closingIssuesReferences

# Also scan open PR branch names (headRefName) and bodies for single-issue
# triage or batch selection, since --search does not match branch names
gh pr list --repo <owner>/<repo> --state open --limit 100 \
  --json number,isDraft,headRefName,title,body,closingIssuesReferences

# Check existing sibling worktrees (fast and sandbox-safe)
git --git-dir=.bare worktree list
```

## Tracker labels and Project board status

- Verify existing repository labels with `gh label list --repo <owner>/<repo>`
  before applying an active-work label (for example `in work`). Never invent or
  create labels unasked.
- If the owner tracks issues on a GitHub Project board (for example
  `In Progress` when work starts and `In Review` when a PR becomes Ready),
  verify that `gh auth status` includes the `project` scope before calling
  `gh project`. If `project` scope is absent, apply the verified repository
  active-work label and tell the owner that `gh auth refresh -s project` is
  needed to update Project board status.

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

**Environment note for sandboxed agents:** `git fetch`, `git pull`, `git push`,
`gh`, `wt` (reads user Worktrunk config and hooks), and `direnv allow` (writes
allow state under the user's home directory) may require elevated/unsandboxed
execution when running inside a restricted terminal sandbox. Never let `wt`
fall back to an unconfigured path (such as `.bare.<branch>`) if it cannot read
its config. Run each unsandboxed `git push`, `gh pr`, and `gh issue` call as
its own single command without `&&` chaining so prefix-based command approval
works reliably during unattended runs.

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

## Pre-draft PR self-check

Before opening a draft PR, run three quick checks that catch the most common
Pass 1 review pebbles:

1. **Invariant-focused comments:** Ensure new code and test comments explain
   the rule or invariant rather than citing raw issue numbers (unless the
   repository's standard specifically asks for an issue link).
2. **Contract completeness:** Record required contract justifications (such as
   language-specific conditional rationales or scope choices) on the governing
   issue comment, not only in the PR description.
3. **PR metadata:** Include the planned vs. actual file count when the
   repository checks PR size, and place the repository's mandatory test-change
   alert at the top of the PR body whenever an authorized edit to an existing
   test is included.

## Multi-issue batch intake

When triaging and delivering several bug issues in one session:

1. **Phase 1 — Parallel read-only triage:** Assign one worker per issue against
   the updated integration checkout (`<integration>/`, never edited). Give each
   worker a unique scratch directory (`/tmp/triage-issue-<num>/`, deleted when
   done) and have every worker report its outcome classification and evidence
   to the lead before mutating GitHub or creating worktrees.
2. **Phase 2 — Lead-gated execution:** The lead verifies Path 4A evidence
   before closure, pauses Path 4B decision/test-approval items without
   creating worktrees, and **serializes** all `wt switch --create` +
   `direnv allow` commands so `.bare/` and hooks never race. Per-issue delivery
   then runs in parallel inside each isolated sibling worktree, with serial
   independent review passes per PR.
3. **Safe resume after interruption:** If a worker stops mid-run (rate limit,
   network error, or session restart), inspect `git status --short --branch`,
   `git log`, the ignored run log (e.g., `.zazz/ephemeral/issue-<num>-run-log.md`),
   existing issue comments, and `gh pr list --state open` before acting so no
   duplicate PRs, comments, or review passes are posted.
