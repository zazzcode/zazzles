---
name: bug-intake
description: "Pick up a GitHub bug issue, verify whether it still exists on the current integration branch, close it with evidence if already resolved, or align on open decisions and create an isolated Issue-<num>-<short-desc> worktree before handing off into spec-driven delivery; use whenever starting work on a bug issue where the issue itself serves as the implementation contract."
---

# Bug Intake

## Purpose and scope

Triage and start work on a single GitHub bug issue against the repository's
current integration branch (`stage`, `dev`, or `main` per `AGENTS.md`). The bug
issue itself is the implementation contract—no separate specification document
is required unless the owner decides the repair outgrows an issue.

This skill owns:
- syncing the integration base before assessing the issue
- reading the issue, comments, linked PRs, and existing worktrees
- verifying read-only whether the bug still exists, is resolved, or needs a rethink
- commenting and closing with evidence when already resolved
- aligning on open design choices, creating the isolated `Issue-<num>-<short-desc>` worktree, labeling active work when available, and posting the start checkpoint

Hand off after intake (or follow authorized local procedures if a companion
skill is not installed):
- implementation and TDD loop → `spec-driven` (using the issue as the contract)
- draft PR creation and refresh → `pr-builder`
- independent review passes and delegated Ready promotion → `pr-review-fix-loop`

Decisions that stay with the human owner: unresolved product or architecture
choices in the issue, whether a stale bug needs a rethink or standalone
specification, any edit to an existing test during a repair, and PR approval,
merge, or undelegated Ready promotion.

## Prerequisites

- `git` and GitHub CLI (`gh`) authenticated to the repository's account
- In a local bare-repo container (`.bare/` + sibling worktrees): Worktrunk (`wt`)
  is preferred so project hooks copy `.env` and other needed gitignored files;
  native `git worktree` is the fallback when `wt` is unavailable
- `direnv` when the repository contains `.envrc`
- In a cloud session (no local `.bare/` container): GitHub access to fetch the
  integration branch and create a working branch or checkout from `origin/<integration>`
- In a restricted terminal sandbox: `git pull`, `git fetch`, `gh`, `wt`, and
  `direnv allow` may require unsandboxed execution; check the sandbox note in
  `references/workspace-and-comments.md` before Step 1.3 or Step 2

## Workflow

### 1. Orient and update the integration branch

1. Read `AGENTS.md` and the repository's mandatory startup documents (design
   principles, agent execution standard, and bug-fix standard). Identify the
   declared integration branch (e.g., `stage`) and checkout rules.
2. **Never edit the integration checkout** for bug intake or implementation.
3. Verify cleanliness and update the integration base **before** reading code or
   reproducing the bug:
   - **Local `.bare/` container:** check `git -C <integration> status --short --branch`
     first; if any tracked or untracked changes appear, stop and report them.
     Otherwise fast-forward (`git -C <integration> pull --ff-only`) and run
     `git --git-dir=.bare fetch origin <integration>:refs/remotes/origin/<integration>`.
   - **Cloud session:** check `git status --short --branch` is clean, then fetch
     `origin/<integration>` from GitHub using the cloud procedure in
     `references/workspace-and-comments.md`.

### 2. Read the issue and surrounding history

Run `gh` commands from inside a worktree (for example `<integration>/` during
read-only triage and the new worktree in Step 4B.5) or pass `--repo <owner>/<repo>`
when running from `<repo-container>`, which is not itself a Git checkout.

1. Fetch the issue body, state, labels, and **all comments**
   (`gh issue view <num> --comments`).
2. Check whether the issue is already closed, already labeled as active work,
   already linked to an open or merged PR (checking both closing links and
   body/branch references such as `Refs #<num>` so paused drafts without a
   closing keyword are not missed; see `references/workspace-and-comments.md#checking-existing-prs-and-worktrees`),
   or already has an active sibling worktree (`git --git-dir=.bare worktree list`,
   or `wt -C .bare list`).
3. Stop and report before taking action when:
   - the issue is already closed (unless explicitly asked to verify a regression or reopen)
   - the issue is already labeled as active work (unless explicitly resuming existing work)
   - an active worktree or open PR already exists for this issue

### 3. Assess whether the bug still exists (read-only)

Inspect the owning code and recent commits since the issue was opened in the
updated integration checkout (read-only). Check any linked specifications,
evaluations, or sample fixtures referenced by the issue.

Reproduce or verify directly against the integration head whenever feasible,
writing temporary artifacts outside every worktree (for example under
`/tmp/triage-issue-<num>/` so parallel triage runs never collide) and removing
them once verification finishes. When triaging multiple issues in one batch,
follow `references/workspace-and-comments.md#multi-issue-batch-intake`. Before classifying an issue as
**Already resolved**, verify every contract requirement in the issue (expected
behavior, regression test coverage, and any linked cleanup or spec notes—not
only whether the runtime symptom disappeared). If only part of the issue is
resolved, do not close under Step 4A: keep the issue open and route into
Step 4B (**Still exists and actionable** when the remaining gap is clear and
authorized, noting what is already resolved and what remains in the start
comment, or **Needs rethink, decision, or spec** when owner input is needed).
Classify the issue into one of three outcomes:

| Outcome | Meaning | Next step |
| --- | --- | --- |
| **Already resolved** | Later work satisfied the full issue contract (behavior, tests, and cleanup), verified on the current integration head | Go to [Step 4A](#4a-already-resolved-comment-and-close) |
| **Needs rethink, decision, or spec** | Open design choices remain, the premise changed, scope outgrows an issue, or a partial resolution needs owner direction | Go to [Step 4B](#4b-still-exists-align-then-create-worktree) and **pause before creating a worktree** |
| **Still exists and actionable** | Observed vs. expected behavior, reproduction, and acceptance criteria for the issue (or remaining gap) are clear with no unresolved owner decision | Go to [Step 4B](#4b-still-exists-align-then-create-worktree) |

### 4A. Already resolved: comment and close

1. Verify `gh auth status` matches the repository's expected account.
2. Gather public-safe evidence: resolving commit(s) or PR(s), the exact
   verification command run on the current integration head, and the observed
   result. Keep secrets, raw logs, and machine-local paths out of public comments.
3. Confirm closure is authorized (explicitly requested in the intake instruction
   or confirmed by the owner) and the full issue contract is satisfied (partial
   resolution routes to Step 4B, not Step 4A).
4. Post the resolution comment using the template and `gh issue comment <num> --body-file <file>`
   pattern in `references/workspace-and-comments.md`, remove any active-work label
   if present, and close as completed (`gh issue close <num> --reason completed`,
   from inside `<integration>/` or with `--repo <owner>/<repo>`).
5. Verify the final issue state (`gh issue view <num> --json state,stateReason`)
   and confirm `<integration>` remains clean (`git -C <integration> status --short --branch`).
   Stop. Do not create a worktree or ephemeral run log; the public resolution
   comment is the durable record.

### 4B. Still exists: align, then create worktree

1. **Check authorization and blockers before creating a worktree** (while paused
   under any bullet below, do not create a worktree or mutate GitHub issue
   labels or state):
   - If the issue leaves the approach open ("to be decided" or multiple options)
     or the subsystem changed materially so the bug needs a rethink: present
     your findings against the repo's design principles and architecture,
     recommend a concrete option, and **wait for the owner's decision**.
   - If scope outgrows an issue: pause before creating a worktree and recommend
     escalating to a standalone specification or proposal (`spec-builder` or
     `proposal-builder` per the repository's contract rules).
   - If fixing the bug requires modifying or inverting an existing test—even when
     the issue body names existing known-limit pin tests that a repair would
     turn around—confirm explicit owner authorization for those exact test
     changes before editing them (or before creating a worktree when the whole
     repair depends on them), and include the repository's PR test-change alert
     once authorized.
   - If the bug is actionable, but the user asked only to triage/discuss or has
     not yet authorized creating a worktree and starting work: pause, report the
     assessment and proposed plan, and wait for go-ahead.
   - If the bug is actionable and the user authorized proceeding: fill any minor
     missing contract details (reproduction command, pass criteria, edge cases)
     in the start comment and continue.
2. **Verify Git and GitHub identity:** from inside a worktree (for example
   `<integration>/` in a local `.bare/` container, or the checkout root in a
   cloud session)—or passing `--git-dir=.bare` / `--repo <owner>/<repo>` from
   `<repo-container>`—check `git config user.name`, `gh auth status`, and the
   repo's exact active-work label via `gh label list` (never guess label
   spelling, e.g., `in work` vs. `in-progress`). Running bare `git config` from
   `<repo-container>` skips `.bare/config`. If the repo defines no active-work
   label, skip labeling and note the gap rather than creating a new label
   unasked. If the owner also uses a GitHub Project board for issue status
   (`In Progress` / `In Review`), check `gh auth status` for the `project`
   token scope before attempting board updates (see
   `references/workspace-and-comments.md#tracker-labels-and-project-board-status`).
3. **Create the isolated worktree and branch** from `origin/<integration>` using
   the flat naming convention:

   `Issue-<issue-number>-<three-to-four-word-description>`

   In a multi-issue batch, serialize worktree creation through the lead so
   Worktrunk hooks and `.bare/` metadata never race. Load
   `references/workspace-and-comments.md` now for the exact local Worktrunk
   commands (`wt switch --create` + `direnv allow`), native Git fallback, and
   cloud-session workflow.
4. **Verify checkout state** inside the new worktree before any edits: run
   `pwd`, `git branch --show-current`, `git status --short --branch`,
   `git rev-parse --path-format=absolute --git-common-dir`, and
   `git worktree list`.
5. **Update the GitHub issue** (from inside the new worktree or with
   `--repo <owner>/<repo>`): add the verified active-work label when one exists,
   and post the start checkpoint comment using the template in
   `references/workspace-and-comments.md`.

### 5. Hand off to delivery

Proceed with `spec-driven` (or authorized local procedures when companion skills
are absent) using the bug issue and its decision comments as the contract:

- **TDD baseline:** write a small deterministic regression test first, confirm
  it fails on the base revision, then implement the fix and confirm it passes.
- **Protect existing tests:** never edit an existing test during a repair
  without explicit owner approval under the repo's test-protection rules. If an
  existing test contradicts the approved fix, pause or hold the draft PR and
  request owner approval before changing it.
- **Execution log:** record investigation, commands, decisions, and review
  passes in the repo's ignored run log (e.g., `.zazz/ephemeral/issue-<num>-run-log.md`).
- **PR and review loop:** run the short pre-draft self-check in
  `references/workspace-and-comments.md#pre-draft-pr-self-check`, open a draft
  PR with `pr-builder`, keep the branch current with `origin/<integration>`
  (merge, never force-push), and run independent review passes with
  `pr-review-fix-loop`. Post the pre-Ready summary on the issue. Promote the
  draft to Ready **only** when delegated by the repository's PR rules /
  `pr-review-fix-loop` and all gates pass; otherwise (or if required review
  roles/skills are unavailable) leave the PR in draft and report its verified
  state. When a GitHub Project board is used and `project` scope is available,
  update the issue's board status on start and Ready; otherwise report the
  missing scope without creating unrequested labels.

## Stop conditions

Stop and report to the owner when:
- the local integration checkout is dirty or cannot fast-forward
- the issue is already closed (unless asked to verify a regression or reopen) or already labeled as active work (unless resuming)
- an active worktree or open PR already exists for the issue
- the bug requires an owner design decision, rethink, or standalone specification, or worktree creation is not yet authorized
- fixing the bug requires modifying an existing test whose change is not yet approved
- required credentials, sample data, or GitHub/Worktrunk access are unavailable
