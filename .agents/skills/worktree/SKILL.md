---
name: worktree
description: "Set up or manage worktrees for a Zazz-style repo; use when the user wants the opinionated bare-repo plus sibling-worktree pattern, needs help creating or repairing worktrees and flat branch names, or wants guidance on the Worktrunk workflow used with the Zazz methodology."
---

# Worktree Skill

## Prerequisites

This skill requires:

- `git` installed
- `worktrunk` installed

Methodology note:

- Worktrees are required by the Zazz methodology.
- Worktrunk is optional at the methodology level.
- This specific skill requires Worktrunk because it assumes the `wt` workflow for setup, switching, cleanup, and day-to-day management.

## Startup Sequence

Before doing any work:

1. Read `AGENTS.md` if it exists and use it as the source of truth for repo-specific worktree, branch, docs-root, and tracking rules.
2. Read local checkout and branch rules when present. Identify the approved integration branch.
3. Use [command guidance](#command-guidance) and installed help. If `wt` is
   missing, report that limitation. Use `git worktree list` for inspection only.
   Do not provision, switch or clean up through this skill without Worktrunk.
4. Determine whether the user wants:
   - a new opinionated worktree setup
   - management of an existing worktree layout
   - repair or cleanup of a broken worktree state
   - command guidance only
5. Inspect current Git reality before making recommendations or changes:
   - current branch
   - current worktree list
   - whether the repo is already using a bare-repo container with sibling worktrees
   - whether Worktrunk is installed
6. Prefer the repo's existing declared pattern when it already matches the methodology. Do not "upgrade" a repo into the opinionated layout unless the user wants that change.

## Purpose

This skill exists to solve two related problems:

1. How to establish a clean, opinionated bare-repo container with sibling worktrees.
2. How to operate that layout safely over time with a consistent Worktrunk workflow.

Its value is consistency, isolation, and recoverability. It helps teams keep one active deliverable or document effort per branch/worktree in the normal case, avoid naming patterns that fight the filesystem layout, and preserve a clear rollback path when execution goes wrong.

It is also a convenience skill for humans. Most of the underlying work can be done directly by a human with the right commands; this skill exists to make that workflow easier for people who want the methodology behavior without having to remember or type every command themselves.

That includes simple human requests such as "I need to review PR 193" or "create a deliverable worktree for me" where the skill can translate the request into the right Worktrunk flow and explain the next command or action clearly.

## Methodology Alignment

- Worktrees are required by the methodology.
- The required model is a bare-repo container with sibling worktrees.
- Durable docs belong in Git; execution artifacts follow the repo's declared active-artifact policy.
- One active deliverable or document effort maps to one branch and one worktree in the normal case.
- A complex initiative may use one shared gh-stack lane worktree for multiple dependent deliverables; each deliverable still maps to its own branch and PR within that lane.
- Flat branch names are preferred because they map cleanly to sibling worktree directory names.
- Worktrunk is optional in the methodology, but required to use this skill.

## Choose a mode

Use the [operation guide](references/modes.md) for first setup, ongoing
management, recovery or advice. For guidance only, make no changes.

## Core Rules

1. Inspect before changing anything.
2. Prefer non-destructive commands.
3. Do not remove a worktree or branch unless the user clearly intends that cleanup.
4. Keep branch names flat when using sibling worktrees.
5. Keep the integration worktree clean; do not use it as the default place for feature implementation.
6. Use Worktrunk for routine worktree management through this skill.
7. If the repo is already using a different but stable layout, explain the tradeoff before trying to reshape it.

## Required Layout

```text
repo-container/
├── .bare/
├── dev/
├── proposal-role-management-options/
├── feature-rbac/
└── deliverable-zazz-142-role-management-ui/
```

Conventions:

- `.bare/` is the shared Git directory
- the container directory is not itself the active checkout
- every active worktree is a sibling directory
- one active effort maps to one branch and one worktree in the normal case

For ordinary deliverables, do not create multiple worktrees for one active deliverable. If several agents are working different tasks from the same deliverable, they coordinate inside that single deliverable worktree.

For a gh-stack initiative, create one dedicated **stack-lane worktree** and keep every branch in that stack available to that worktree. Each dependent deliverable has its own branch and PR, while the lead navigates inside the shared lane. Merge lower changes into published branches. Never rewrite published history. Do not separately check out those stack branches into sibling worktrees: Git prevents gh-stack from navigating to a branch already checked out elsewhere.

If the user wants multiple versions, competing implementations, or independent concurrent deliverables, treat them as separate deliverables. Each gets its own sibling worktree and ordinary PR; do not use a locally managed gh-stack lane for that work.

## Branch Naming Guidance

Preferred examples:

- `feature-rbac`
- `proposal-role-management-options`
- `docs-reorg-mw1`
- `deliverable-zazz-142-role-management-ui`

Avoid when using sibling worktrees:

- `feature/rbac`
- `docs/reorg-mw1`
- `deliverable/ZAZZ-142-role-management-ui`

## Command Guidance

### Worktrunk guidance

This skill assumes Worktrunk is installed and uses it for:

- creating worktrees
- switching between active efforts
- keeping worktree naming and lifecycle consistent

Check `wt --help` and `wt switch --help` first. From the container choose
only the requested operation. Set `BASE` to the confirmed starting ref.
Check the worktree list before and after. Removal requires the cleanup checks below.

```bash
wt -C .bare list
wt -C .bare switch --create feature-rbac --base "${BASE:?confirm the base}"
wt -C .bare switch proposal-role-management-options
wt -C .bare switch pr:193
# Only for separately requested cleanup of a verified inactive worktree
wt -C .bare remove --no-delete-branch feature-rbac
```

Verify the checkout path and branch after switching. For a new layout use
[setup](references/modes.md#mode-a-new-setup) first.

For requests to classify, see [examples](references/examples.md).

## Safety Checks

Before creating or modifying worktrees, confirm:

- the intended base branch
- the intended branch name
- whether the target directory already exists
- whether the worktree is for a deliverable, proposal, feature, or document effort
- whether the repo has a declared integration branch such as `main` or `dev`

Removal keeps the branch. Deleting it needs separate authorization. Check
`wt remove --help` first. Stop if branch preservation is unavailable.
Before cleanup actions, confirm the worktree is inactive, including other
sessions. Stop if uncertain. Also check these conditions.

- whether unmerged, ignored, untracked or uncommitted work exists and is preserved
- whether the branch is still needed
- whether the worktree record is stale or genuinely active

## Recovery Guidance

When a worktree effort goes wrong:

1. Stop forcing the bad path forward.
2. Return to the governing issue, proposal, initiative or specification.
3. Decide whether to repair the same worktree or abandon it.
4. If abandoning, preserve the work. Follow the cleanup checks and user authorization before removal or replacement.

## Practical Worktrunk Note

Check the project hooks and required local files after creation. Never assume
ignored files were copied or transfer credentials automatically.

## When To Escalate

Escalate to the user when:

- the repo's existing layout conflicts with the preferred Zazz pattern
- cleanup would delete or orphan work
- the base branch is unclear
- the branch naming policy is inconsistent with existing team practice
- Worktrunk is not installed but the user is trying to use this skill
