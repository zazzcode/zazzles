---
name: pr-review
description: "Review a pull request, branch, or local diff once along two independent axes: Standards (does the code follow documented coding standards?) and Spec (does the code match what was asked for?). Use it for one review pass, a self-review of a draft, feedback on another author's PR, or a check whether a PR is approvable. It changes nothing: use pr-review-fix-loop to take a draft through all passes and fixes, and pr-fix-findings to resolve findings that exist."
---

# PR Review Skill

## Purpose and scope

Assess a change once and report observable effects, evidence, impact and checks
for success. Only a fresh independent reviewer subagent can lead Pass 1 or any
triggered fresh pass (Pass 1's reviewer may also be resumed read-only to verify
Pass 1 fixes and answer push-back). Author self-checks are advisory. Never
repair the PR, approve, promote or merge it.

Report **Standards** (local conventions, quality, commands and tests) and
**Spec** (contract, issue or stated intent) separately. Check each even if the
other passes. Use `pr-builder` for presentation, `pr-fix-findings` for the
response and `pr-review-fix-loop` for coordination.

## One Pass At A Time

For a counted pass, use the [review loop](../pr-review-fix-loop/SKILL.md#one-pass).
The lead, authors, fixers and previous reviewers cannot run a new fresh pass on
this PR. Check eligibility for both axes, including any delegates. Pass 1's
reviewer may still run read-only fix verification and answer written push-back
without counting as a fresh pass. If no eligible subagent is available for a
required fresh pass, leave it open. Label a self-check, local diff or partial
review as advisory.

- Read the repository's PR standard and assigned contract when present. Apply
  the project's pass limits, optional cross-model rotation and halt rules. Keep
  passes on this PR serial. Other PRs may proceed independently.
- **Pass 1 establishes the closed working list.** Run at least one concrete check
  where applicable (tests, generated inputs, timing checks, command replay or a
  trial merge with the base) and report what you actually executed. Assign any
  shared expensive checks up front so Standards, Spec and the lead do not repeat
  the exact same command needlessly.
- **Later passes & fix verification:** Require the previous review and a separate
  outcome before starting. Check fixes, evidence, owner decisions and written
  push-back by ID. Test the original claim even when the fixer chose another
  solution. Do **not** reopen settled items or raise new text-only pebbles on
  untouched lines. For a [changed comparison](../pr-review-fix-loop/SKILL.md#changed-comparison)
  recheck every carried ID first.
- Review the repair delta and the full PR with a different discriminating control
  from Pass 1. Classify any new finding as a missed substantive defect, an
  incomplete repair, a **new effect of a repair** or a changed input. Link
  recurring examples to earlier IDs and name the failed assumption. Flag the
  Stop Rule immediately if a repair introduced a behavioral regression or
  repeated the same broken assumption.
- **Read-only sandbox loopback constraint:** Some read-only review sandboxes
  block local loopback sockets (`127.0.0.1` / `::1`). When a test fails with a
  sandbox bind/connect permission error rather than a product failure, do **not**
  retry-loop — record the skipped test in `Residual risk` and rely on CI or
  author-run logs for that check.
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
