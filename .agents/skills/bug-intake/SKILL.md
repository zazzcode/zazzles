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
- reading the issue, comments, linked PRs, and recent commits
- verifying read-only whether the bug still exists, is resolved, or needs a rethink
- commenting and closing with evidence when already resolved
- aligning on open design choices, creating the isolated `Issue-<num>-<short-desc>` worktree, labeling the issue in work, and posting the start checkpoint

Hand off after intake:
- implementation and TDD loop → `spec-driven` (using the issue as the contract)
- draft PR creation and refresh → `pr-builder`
- independent review passes and promotion to Ready → `pr-review-fix-loop`

Decisions that stay with the human owner: unresolved product or architecture
choices in the issue, whether a stale bug needs a rethink rather than a direct
fix, any edit to an existing test during a repair, and PR approval or merge.

## Prerequisites

- `git` and GitHub CLI (`gh`) authenticated to the repository's account
- In a local bare-repo container (`.bare/` + sibling worktrees): Worktrunk (`wt`)
  is preferred so project hooks copy `.env` and other needed gitignored files;
  native `git worktree` is the fallback when `wt` is unavailable
- `direnv` when the repository contains `.envrc`
- In a cloud session (no local `.bare/` container): GitHub access to fetch the
  integration branch and create a working branch or checkout from `origin/<integration>`

## Workflow

### 1. Orient and update the integration branch

1. Read `AGENTS.md` and the repository's mandatory startup documents (design
   principles, agent execution standard, and bug-fix standard). Identify the
   declared integration branch (e.g., `stage`) and checkout rules.
2. **Never edit the integration checkout** for bug intake or implementation.
3. Update the integration base **before** reading code or reproducing the bug:
   - **Local `.bare/` container:** fast-forward the local integration worktree
     (`git -C <integration> pull --ff-only`) and fetch
     `origin <integration>:refs/remotes/origin/<integration>`.
   - **Cloud session:** fetch `origin/<integration>` from GitHub using the cloud
     branch/worktree procedure in `references/workspace-and-comments.md`.
   - If the local integration checkout has uncommitted changes or cannot
     fast-forward cleanly, stop and report it rather than discarding work.

### 2. Read the issue and surrounding history

1. Fetch the issue body, state, labels, and **all comments**
   (`gh issue view <num> --comments`).
2. Check whether the issue is already closed, already labeled as active work,
   already linked to an open/merged PR (`gh pr list --state all --search "<num>"`),
   or already has an active sibling worktree (`wt -C .bare list` or
   `git --git-dir=.bare worktree list`).
3. If an active worktree or open PR already exists for this issue, stop and
   report it before creating a second worktree or branch.

### 3. Assess whether the bug still exists (read-only)

Inspect the owning code and recent commits since the issue was opened in the
updated integration checkout (read-only). Check any linked specifications,
evaluations, or sample fixtures referenced by the issue.

Reproduce or verify directly against the integration head whenever feasible,
writing temporary artifacts outside every worktree (for example under `/tmp/`).
Classify the issue into one of three outcomes:

| Outcome | Meaning | Next step |
| --- | --- | --- |
| **Already resolved** | Later work fixed the full defect, verified on the current integration head | Go to [Step 4A](#4a-already-resolved-comment-and-close) |
| **Needs rethink or decision** | Open design choices remain in the issue, the subsystem changed enough that the original premise no longer holds, or scope outgrows an issue | Go to [Step 4B](#4b-still-exists-align-then-create-worktree) and **pause before creating a worktree** |
| **Still exists and actionable** | Observed vs. expected behavior, reproduction, and acceptance criteria are clear with no unresolved owner decision | Go to [Step 4B](#4b-still-exists-align-then-create-worktree) |

### 4A. Already resolved: comment and close

1. Verify `gh auth status` matches the repository's expected account.
2. Gather public-safe evidence: resolving commit(s) or PR(s), the exact
   verification command run on the current integration head, and the observed
   result. Keep secrets, raw logs, and machine-local paths out of public comments.
3. Confirm closure is authorized (explicitly requested in the intake instruction
   or confirmed by the owner). If only part of the issue is resolved, keep the
   issue open, post what was resolved, and state the remaining gap.
4. Post the resolution comment using the template in
   `references/workspace-and-comments.md`, remove any active-work label if
   present, and close as completed (`gh issue close <num> --reason completed`).
5. Stop. Do not create a worktree.

### 4B. Still exists: align, then create worktree

1. **Check for blockers before creating a worktree:**
   - If the issue leaves the approach open ("to be decided" or multiple options),
     the subsystem changed materially so the issue needs a rethink, or the user
     asked to discuss first: present your findings against the repo's design
     principles and architecture, recommend a concrete option, and **wait for
     the owner's decision** before creating a worktree or coding.
   - If the issue is clear and the user authorized proceeding unattended, fill
     any minor missing contract details (reproduction command, pass criteria,
     edge cases) in the start comment and continue.
2. **Verify Git and GitHub identity:** check `git config user.name`,
   `gh auth status`, and the repo's exact active-work label via `gh label list`
   (never guess label spelling; for example, `in work` vs. `in-progress`).
3. **Create the isolated worktree and branch** from `origin/<integration>` using
   the flat naming convention:

   `Issue-<issue-number>-<three-to-four-word-description>`

   Load `references/workspace-and-comments.md` now for the exact local Worktrunk
   commands (`wt switch --create` + `direnv allow`), native Git fallback, and
   cloud-session workflow.
4. **Verify checkout state** before any edits: run `pwd`,
   `git branch --show-current`, `git status --short --branch`, and
   `git rev-parse --path-format=absolute --git-common-dir` inside the new
   worktree.
5. **Update the GitHub issue:** add the verified active-work label and post the
   start checkpoint comment (base commit, branch/worktree, confirmation on the
   integration branch, approved approach, and verification plan) using the
   template in `references/workspace-and-comments.md`.

### 5. Hand off to delivery

Proceed with `spec-driven` using the bug issue (and its decision comments) as
the implementation contract:

- **TDD baseline:** write a small deterministic regression test first, confirm
  it fails on the base revision, then implement the fix and confirm it passes.
- **Protect existing tests:** never edit an existing test during a repair
  without explicit owner approval under the repo's test-protection rules. If an
  existing test contradicts the approved fix, pause or hold the draft PR and
  request owner approval before changing it.
- **Execution log:** record investigation, commands, decisions, and review
  passes in the repo's ignored run log (e.g., `.zazz/ephemeral/issue-<num>-run-log.md`).
- **PR and review loop:** open a draft PR with `pr-builder`, run independent
  review passes with `pr-review-fix-loop`, ensure CI is green and the branch is
  current with `origin/<integration>` (merge, never force-push), post the
  pre-Ready summary on the issue, and mark the PR Ready when all gates pass.

## Stop conditions

Stop and report to the owner when:
- the local integration checkout is dirty or cannot fast-forward
- an active worktree or open PR already exists for the issue
- the bug requires an owner design decision, rethink, or separate specification
- fixing the bug requires modifying an existing test whose change is not yet approved
- required credentials, sample data, or GitHub/Worktrunk access are unavailable
