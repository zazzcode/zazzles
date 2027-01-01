# Code Scan remediation workflow

[Initiative](index.md) · [Implementation plan](implementation-plan.md) · [Mockups](mockups/README.md)

This document describes the end-to-end workflow for remediating Code Scan findings in a target application — from choosing phases on the plan page through parallel worktrees, two pull requests per card, and rescanning.

## Overview

```mermaid
flowchart TD
    S["1. Run Code Scan (findings.json)"] --> M["2. remediate scan-plan make"]
    M --> P["3. Owner chooses phases on remediation-plan.html\nand clicks Initialize plan (remediation-phases.json)"]
    P --> BP["4. Small PR: commit plan + phases to base branch"]
    BP --> L["5. Leading Agent opens Phase N branch\n(owns remediation-work.json, remediation-plan.html, specs-index.md)"]

    L --> IC["Independent card(s)\n1 worktree per card (parallel)"]
    L --> SC["Stacked cards (same_function / stands_on)\n1 shared worktree per stack"]

    IC --> SP1["PR 1: Spec only (.zazzles/specs/item.md)\nOwner reviews & merges -> card updates"]
    SP1 --> FX1["PR 2: Fix in same worktree\n(failing test -> fix -> revisions)\nOwner merges -> card updates"]

    SC --> SP2["Spec PRs cut from base branch\n(no code touched; reviewed in parallel)"]
    SP2 --> FX2["Fix PRs built serially in the stack worktree\n(revisions propagate in one place)"]

    FX1 --> RS["6. Rescan app (remediate scan-plan scanned)\nPlan checks off cleared items & flags anything remaining"]
    FX2 --> RS
    RS --> MR["7. Merge Phase N PR\nRelease now or continue to Phase N+1 (owner's choice)"]
```

## 1. Create the plan and choose phases

1. **Scan the target application** with Code Scan to produce `findings.json`.
2. **Generate the plan:** run `remediate scan-plan make --findings FILE` in the target application. This writes `remediation-plan.json` and `remediation-plan.html` into `.zazzles/plans/scan/` (or the folder configured by `plans.scan_folder` in `.zazzles/settings.yaml`).
3. **Choose phases on the page:** open `remediation-plan.html` in a browser and place items into ordered phases (Phase 1, Phase 2, ...). Phases are ordered batches of work to implement in sequence; whether you release after each phase or batch multiple phases into one release is up to you.
4. **Save phases for the Agent:** click **Initialize plan** once to save `remediation-phases.json` in `.zazzles/plans/scan/`. From then on, every change on the page auto-saves to that file.
5. **Commit the plan:** the leading Agent opens a small pull request committing `remediation-plan.json`, `remediation-phases.json`, and `remediation-plan.html` so every worktree starts from the same plan. You merge it.

## 2. Start a phase (Leading Agent + Phase branch)

When you tell your coding Agent `"do phase 1"` or simply `"go on with the plan"` (which picks the first incomplete phase via `remediate scan-plan show --phase next`):

- The **Leading Agent** opens one **Phase N branch and PR** dedicated to progress tracking:
  - `remediation-work.json`
  - `remediation-plan.html` (redrawn after each `set`)
  - `.zazzles/specs/specs-index.md`
  - Any phase edits made during the phase
- **Single writer rule:** card worktrees never write `remediation-work.json`, `remediation-plan.html`, or `specs-index.md`. They report PR URLs, test results, and states back to the Leading Agent, which runs `remediate scan-plan set` on the Phase branch. This prevents parallel cards from ever causing merge conflicts on plan files.

## 3. Worktree layout: independent cards vs. stacks

Within the active phase, items are grouped into **independent cards** and **stacks**:

| Item relationship | Worktree layout | Execution order |
|---|---|---|
| **Independent card** (no `stands_on` or `same_function` in this phase) | **One worktree per card** | Runs in **parallel** with other independent cards and stacks |
| **Stack** (`same_function` chain or linear `stands_on` stack in this phase) | **One shared worktree per stack** | Spec PRs cut cleanly from base; Fix PRs built **serially** on top of each other in that one worktree |

### Why one worktree per stack?

- Items in a `same_function` chain edit the exact same function and cannot be patched concurrently anyway.
- Sharing one worktree avoids duplicate checkouts, dependency installs, and build caches.
- If an earlier Fix PR in the stack receives review revisions, updating the upper branches happens in one place.
- **Fan-out nuance:** if two independent cards `A` and `B` both stand on the same shared function `X`, once `X`'s Fix PR is merged, `A` and `B` become independent and can either run in parallel in their own worktrees or finish sequentially in the same worktree.
- **Worktree tooling (optional):** [Worktrunk](https://worktrunk.dev) is recommended for creating, switching, and cleaning up per-card and per-stack worktrees, though it is optional — plain `git worktree` commands work equally well.
- **Worktree cleanup after merge:** once a card's Fix PR (or a stack's final Fix PR) is merged and recorded on the Phase branch, remove its temporary worktree (with Worktrunk or `git worktree remove`) so the repository does not accumulate stale worktrees across phases.

## 4. Two pull requests per card

Every remediation card follows a strict two-PR gate inside its worktree (no code is written before you approve its specification):

### PR 1 — Specification only

1. **Pre-check:** run `remediate scan-plan check --source`. If the item's source file changed since the scan, stop and ask before proceeding.
2. **Draft spec:** read the code for every finding and Review item on the card and write `.zazzles/specs/<item>.md` (one row per finding/Review item, explicit owner decisions needed, expected rework and tests).
3. **Open Spec PR:** cut `spec/<item>` from the base branch containing **only** `.zazzles/specs/<item>.md`.
   - For stacked cards, each `spec/<item>` branch still cuts directly from the base branch so Spec PRs never stack on each other and can all be reviewed immediately.
   - Leading Agent updates `remediation-work.json` + page (`specification: open`, `answers`, `decision`, and `fix-1: planned` when a repair is needed).
4. **Review & merge:** revise the spec with new commits if you leave comments. When satisfied, you merge (or approve) the Spec PR.
   - Leading Agent updates the card's Spec PR status to `merged` (and records your answers + `approve`).

### PR 2 — Implementation (same worktree)

1. **Sync & re-check before coding:** in the **same worktree**, fast-forward/pull the latest base branch (or the parent fix branch if part of an unmerged stack) and re-run `remediate scan-plan check --source` in case another card or teammate modified that file while the Spec PR was waiting for review. Then cut `fix/<item>`.
2. **TDD + fix:** write a failing test first (commit 1), then the repair (commit 2), keeping each repair clean and verifiable.
3. **Open Fix PR & review:** open the Implementation PR, run tests, complete independent review, and push any review revisions to this PR.
   - Leading Agent updates the card's Fix PR status (`open` -> `ready` with test evidence).
4. **Merge & clean up:** you review and merge the Implementation PR.
   - Leading Agent updates the card's Fix PR status to `merged`.
   - Once the card's Fix PR (or the stack's final Fix PR) is merged and recorded on the Phase branch, remove the temporary worktree (`git worktree remove`).

### Special card cases

- **Review-only card with nothing to repair:** no Fix PR is needed. If a Review item turns out to be already protected, add a regression test proving the protection as a commit on the Spec PR after your approval, verify tests, and close the item once that PR merges.
- **Repair that does not clear on rescan:** the item returns to `look` on the plan page, and the Agent opens a follow-up Fix PR (`fix-2`) under the same approved specification unless the specification itself must change.

## 5. Rescan and phase completion

1. **Rescan anytime (mid-phase or at phase end):** when all items in the active phase are merged — or mid-phase if you have merged a subset of cards and want to verify or ship them early — scan the target application again. `remediate scan-plan scanned` handles partial progress cleanly without requiring every card in the phase to finish first.
2. **Record scan results:** run `remediate scan-plan scanned` against the new `findings.json`:
   - Findings that disappeared are checked off automatically on the plan page.
   - Findings still present are flagged under **To look at**.
3. **Complete the phase:** once the phase's cards are settled, you merge the **Phase N PR** (carrying the final `remediation-work.json`, `remediation-plan.html`, and `specs-index.md` for that phase).
4. **Release cadence is yours:** you can release after each phase, mid-phase, or batch multiple phases before cutting a release.

## Guardrails

- **No code before spec approval:** a comment from someone else or silence never counts as approval.
- **Human merge authority:** the Agent never merges pull requests and never force-pushes.
- **Public repository safety:** before the first commit of a plan or specification, the Agent flags whether the repository is public because plans and specifications describe unfixed weaknesses, and waits for your go-ahead.
