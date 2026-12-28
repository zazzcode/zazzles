---
name: pr-review
description: "Review a pull request, branch, or local diff once along two independent axes: Standards (does the code follow documented coding standards?) and Spec (does the code match what was asked for?). Use it for one review pass, a self-review of a draft, feedback on another author's PR, or a check whether a PR is approvable. It changes nothing: use pr-review-fix-loop to take a draft through all passes and fixes, and pr-fix-findings to resolve findings that exist."
---

# PR Review Skill

## Mission

Review a PR, branch, or local diff as an automated review pass along two independent axes:

- **Standards** — does the code conform to documented coding standards, test patterns, and architectural conventions?
- **Spec** — does the code faithfully implement the originating specification, issue, or stated intent?

A fresh independent reviewer subagent leads each counted pass. It keeps the axes
separate and aggregates their reports. Reporting them separately prevents one axis from masking the other: code that follows every standard but
implements the wrong thing is a Spec failure, not a pass. Code that does exactly what the issue asked but breaks the
project's conventions is a Standards failure, not a pass.

It can be used by the PR author during draft cleanup, or by a human reviewer evaluating someone else's PR.

Actor boundary:

- `pr-builder` drafts or updates the PR title/body from the author's evidence.
- `pr-review` inspects the code, tests, evidence, and standards alignment. It may run on the author's own draft branch
  or on someone else's submitted PR.
- `pr-fix-findings` resolves the findings, and `pr-review-fix-loop` runs both until the draft is ready.

This skill does not approve, merge, mark a PR ready, or replace human judgment.

## One Pass At A Time

For a counted pass, use the [review loop](../pr-review-fix-loop/SKILL.md#one-pass).
The lead, authors, fixers and previous reviewers cannot review this PR independently.
Check eligibility for both axes, including any delegates. If no eligible subagent
is available, leave the pass open. Label a self-check, local diff or partial review
as advisory. It cannot replace an independent pass.

- Read the repository's PR standard and assigned contract when present. Apply
  the project's pass limits and halt rules. Keep passes on this PR serial.
  Other PRs may proceed independently.
- Require the previous review and a separate outcome before the next pass.
  Check fixes, evidence, owner decisions and pending challenges by ID. Test
  the original claim even when the fixer chose another solution. A reply alone
  proves nothing. A pending evidence-backed rejection may accompany a due pass,
  but a halted finding blocks it. For a [changed comparison](../pr-review-fix-loop/SKILL.md#changed-comparison)
  recheck every carried ID first. Preserve its ID and report the evidence.
- Review the delta and the whole PR. Distinguish a failed repair, a new defect
  and an owner change. Link recurring examples to the earlier IDs and name the
  failed assumption. At the project's stop rule recommend a different approach.
  At its review limit report remaining changes for the owner to decide.
- Return a complete, public-safe report. The reviewer or lead posts it unchanged
  as its own comment before any repair. The reviewer never becomes the fixer.

## Work Without Questions

Most reviews run with no person present. Find the target, base, standards and spec from the PR and the repo, and do not wait
for an answer. State in the review what you assumed and what was missing. Ask only when a person is there and the answer
changes the review. Each "ask the user" below means this.

## Startup Sequence

### 1. Read Repo Context And Discover Standards

Read `AGENTS.md` (or `CLAUDE.md`) for repo-specific review workflow, docs root, standards, target branch, and tracking
conventions when available.

**Standards discovery cascade** — resolve the docs root and standards index using this order. Stop at the first hit:

1. `AGENTS.md` or `CLAUDE.md` declares a docs root (e.g., `.zazz/` or `docs/`) → look for `<docs-root>/standards/index.yaml`.
1. The environment variable `ZAZZ_DOCS_ROOT` is set → use its value as the docs root.
1. Convention: check `.zazz/standards/index.yaml`, then `docs/standards/index.yaml`, at the repo root.
1. If none of the above finds a standards index, run without one and report the gap, or ask the user where the standards
   are.

Honor the declared root. A directory named `docs/` may hold a project's public guides.

Record the resolved docs root and standards index path. If no standards are available, the Standards axis still runs
using general engineering judgment but notes the gap as residual risk.

**Integration branch discovery** — resolve using this order:

1. The base of the PR. A stacked PR is reviewed against its parent branch.
1. Without a PR, the integration/target branch that `AGENTS.md` declares.
1. If neither answers it, use the repo's default branch and say so, or ask the user.

### 2. Identify The Review Target

Determine what is being reviewed:

- a GitHub PR URL/number
- the current draft branch against the integration branch
- another author's branch against the integration branch
- a stack branch or dependent PR
- a local diff before a PR exists

For a PR, record the base and head branches and commits, reviewer label, model and pass number. Read the earlier review comments and their
outcomes, and confirm that no earlier pass is open. Give the earlier findings and the last reviewed commit to both
sub-agents.

### 3. Pin The Comparison Base

Establish the fixed point for the diff. Whatever the user said is the fixed point — a commit SHA, branch name, tag,
`main`, `HEAD~5`, etc. Don't be opinionated; pass it through.

If none was given, use the PR's base, or the integration branch when there is no PR, and name it in the review.

Once established, pin the merge base:

```bash
MERGE_BASE=$(git merge-base <fixed-point> HEAD)
```

All diff commands in both sub-agents use this identical pinned base. This prevents drift if the integration branch
advances between when the two sub-agents start. Capture:

- **Diff command:** `git diff $MERGE_BASE...HEAD`
- **Commit list:** `git log $MERGE_BASE..HEAD --oneline`
- **Changed files:** `git diff $MERGE_BASE...HEAD --name-only`
- **Changed file count:** `git diff $MERGE_BASE...HEAD --name-only | wc -l`

### 4. Size The Review

Use the changed-file count from step 3 as a cheap sizing gate before reading broad file contents. For a large diff,
read the diff stat and the commit list first, group the changed files by area, and give each sub-agent the groups it
needs. Record the count in the preamble.

When the project specifies a counter or size rules, apply them to the pinned
comparison. Include its summary and signals on the Standards axis, check body
declarations against the contract, and repeat without the body to expose
exclusions. Follow any area and severity rules. Otherwise report the raw count
and review boundaries.

### 5. Gather Governing Context

Collect the inputs each sub-agent will need.

**For the Standards axis:**

1. Load the standards index from the resolved docs root (step 1).
1. Match the changed file paths and activity to standards entries using the index's `applies_to` rules.
1. Read only the matched standards files.
1. Note machine-enforced config files (eslint, prettier, tsconfig, editorconfig) — the sub-agent should not re-check
   what tooling already checks.

**For the Spec axis**, search for the originating spec in this order:

1. A deliverable specification or external specification record linked in the PR body or branch name.
1. A specification file in `<DOCS_ROOT>/specifications/` matching the branch
   name, feature name, or linked work item.
1. Issue references in the commit messages (`#123`, `Closes #45`, etc.) — fetch via the repo's issue tracker workflow
   if available.
1. A path the user passed as an argument.
1. A PRD/spec file under `docs/`, `specs/`, or a project-specific location matching the branch name or feature.
1. The PR body and linked work item as a lightweight spec substitute.

### 6. Determine Spec Availability

Classify the spec situation into one of three tiers:

- **Tier 1 — Full spec**: a deliverable specification, PRD, or detailed issue with acceptance criteria exists. The Spec
  sub-agent reviews against it with full methodology checks.
- **Tier 2 — Lightweight spec**: only a PR description, brief issue, or user-stated intent exists. The Spec sub-agent
  reviews against it but frames findings as lower-confidence.
- **Tier 3 — No spec**: nothing found. The Spec sub-agent runs in reduced mode
  or is skipped if there is literally no PR body and no issue context.

If no spec source is found, review against the PR description or the stated intent, and say in the review that no spec was
found, or ask the user for one. If the description is too thin to review against, skip the Spec axis and note it as residual
risk.

### 7. Run the review

Follow [dispatch and reporting](references/report.md) for steps 7–9.
Use the shared rules and each axis brief there, even when the independent reviewer
runs both axes sequentially. A skipped axis makes the review advisory only.
