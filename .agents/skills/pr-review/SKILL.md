---
name: pr-review
description: "Review a pull request, branch, or local diff once along two independent axes: Standards (does the code follow documented coding standards?) and Spec (does the code match what was asked for?). Use it for one review pass, a self-review of a draft, feedback on another author's PR, or a check whether a PR is approvable. It changes nothing: use pr-review-fix-loop to take a draft through all passes and fixes, and pr-fix-findings to resolve findings that exist."
---

# PR Review Skill

## Mission

Review a PR, branch, or local diff as an automated review pass along two independent axes:

- **Standards** — does the code conform to documented coding standards, test patterns, and architectural conventions?
- **Spec** — does the code faithfully implement the originating specification, issue, or stated intent?

Both axes run as **parallel sub-agents** so they don't pollute each other's context, then this skill aggregates their
findings. Reporting them separately prevents one axis from masking the other: code that follows every standard but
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

One run of this skill is one review pass over one head commit. Its two axes run side by side and belong to the same pass.
In [pr-review-fix-loop](../pr-review-fix-loop/SKILL.md#one-pass), a fresh independent subagent leads each pass.
Self-review and a review missing either axis cannot satisfy that loop. Report a missing contract to its lead.
The repo's PR process standard has the rules for review passes. If it differs from this list, it wins.

- Do not start a pass on a PR while an earlier pass is open. An earlier pass is open until its findings are posted, fixed or
  challenged, committed, pushed, and the outcome is posted. If one is open, stop and say what is missing.
- Passes on different PRs may run at the same time.
- On a later pass, first read the findings and outcomes posted on the PR. Check in the code that each earlier finding is
  really fixed; a reply that says so is not evidence. Then review what changed since the last reviewed commit, and what
  earlier passes may have missed.
- How many passes a PR gets, and what ends the review, stands in the
  [PR process](../../../.zazz/standards/pr-process.md#review-passes-run-in-series). When this is the last allowed pass or a
  later one and it finds something that needs a change, recommend that the author's lead stops and asks the owner: split the
  change, simplify it, or do one more pass.
- When this is the third pass that finds one more form of the same problem, say so in the summary. Do not ask for a fix of that
  form: recommend another approach.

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

Do not infer that a directory literally named `docs/` is the docs root when a repo has a
declared Zazz root such as `.zazz/`. In those repos, `.zazz/docs/` may be imported
reference material while review standards and specifications live under sibling
methodology directories such as `.zazz/standards/` and `.zazz/specifications/`.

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

For a PR, record the head commit under review and the number of this pass. Read the earlier review comments and their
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

When the standards index lists `pr-slices.md`, size the review with
`go run ./tools/prsize -base $MERGE_BASE -body <pr-body-file>` instead of the raw count, record its summary line and
signals, and assign review areas as that standard describes. Report the size result on the Standards axis as that
standard's "Review of a draft pull request" section requires: a pull request over the cap without a declared
exception, or with an exception its specification did not plan, is a `[rock]`; a `generated` declaration that covers
a hand-written file, or whose command or check does not hold, is a `[rock]`; a count in the warning band with no
recorded split plan or reason is a `[pebble]`. Run the counter without the body too, so declarations that keep the
pull request under the cap are visible.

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

### 7. State The Preamble

Before dispatching, state what was discovered. Put it at the top of the review too. Then dispatch without waiting. If a person
corrects something, update the context.

```
**Review preamble:**

- **Target**: <branch/PR> against `<base-branch>` (merge base: `<short-sha>`)
- **Pass**: <N> at head `<short-sha>`; earlier findings: <none, or N to check>
- **Standards**: <N standards matched from `<docs-root>/standards/index.yaml`> [or "none found — running with general judgment"]
- **Spec**: <tier> — <spec source description> [or "none found — Spec axis will be skipped"]
- **Changed files**: <N files> across <services/areas>
- **Assumed or missing**: <what no source answered, or none>
```

### 8. Dispatch Sub-Agents

When the active runtime supports parallel delegates, dispatch the two axes concurrently using its native mechanism.
Otherwise, run the axes sequentially while keeping their inputs and findings separate. The review contract is the two
independent axes and a separate aggregation, not a particular agent API or delegate type.

Read the following files from this skill's directory:

- `shared-rules.md` — both sub-agents receive this
- `standards-axis.md` — Standards sub-agent only
- `spec-axis.md` — Spec sub-agent only

**Standards sub-agent prompt — include:**

- The pinned merge base, diff command, commit list, and changed-files list from step 3
- The changed-file groups from step 4
- On a later pass, the earlier findings with their outcomes and the last reviewed commit
- The list of matched standards files and their contents from step 5
- The full text of `shared-rules.md`
- The full text of `standards-axis.md`
- Instruction: "You are the Standards axis reviewer. Review the diff using the shared rules and the standards-axis
  brief. Produce findings in the specified output format. Focus exclusively on standards conformance, code quality,
  test value, agentic slop, and redundant computation. Do not assess specification compliance — the Spec axis handles
  that independently."

**Spec sub-agent prompt — include:**

- The pinned merge base, diff command, commit list, and changed-files list from step 3
- The changed-file groups from step 4
- On a later pass, the earlier findings with their outcomes and the last reviewed commit
- The spec contents or path from step 5, with the tier classification from step 6
- The full text of `shared-rules.md`
- The full text of `spec-axis.md`
- Instruction: "You are the Spec axis reviewer. Review the diff using the shared rules and the spec-axis brief. The
  spec availability tier for this review is: [tier]. Produce findings in the specified output format. Focus exclusively
  on specification compliance, scope drift, acceptance-criteria coverage, and methodology. Do not assess coding
  standards or test quality patterns — the Standards axis handles that independently."

If the Spec axis is being skipped (tier 3 with no usable context), send only the Standards sub-agent and note the skip
in the aggregation.

### 9. Aggregate

Present the two reports under separate headings. Do **not** merge or rerank findings across axes — the two axes are
deliberately separate so the user sees them independently.

#### Cross-Axis Overlap

If both axes flag the same `file:line`, they are flagging it for different reasons (one for standards, one for spec
compliance). This is a signal the issue is important, not a duplicate. Note the overlap: "Both axes flagged `file:line`
— this may indicate a systemic issue worth prioritizing."

Do not deduplicate across axes. Do not merge findings from different axes into one block.

#### Final Output Structure

```markdown
## Standards Review

[Standards sub-agent findings, verbatim or lightly cleaned]

## Spec Review

[Spec sub-agent findings, verbatim or lightly cleaned]
[Or: "Skipped — no spec, PRD, or linked issue available. Residual risk: ..." ]

## Earlier Findings

[From pass 2 on: each earlier finding with "fixed", "not fixed" or "challenge accepted", and the evidence in the code]

## Cross-Axis Overlap

[Any file:line locations flagged by both axes, if applicable]
[Omit this section if there is no overlap]

## Summary

- **Reviewed**: pass N at head `<short-sha>`
- **Standards axis**: N findings (X boulders, Y rocks, Z pebbles, W sand)
- **Spec axis**: N findings (X boulders, Y rocks, Z pebbles, W sand) [or "skipped — no spec"]
- **Verdict**: [Approvable | Not approvable — N blocking findings remain]
- **Residual risk**: [anything not checked, tests not run, spec gaps, standards gaps]

## Proposed Extensions

[Each as a ready issue: title, area label, case, checked example, today, expected, approach. Omit when none.]
```

**Approval rule:** any open `[boulder]`, `[rock]` or `[pebble]` from *either* axis means the PR is **not approvable**
until resolved. Only `[sand]` never blocks. Proposed extensions are listed after the summary, never sized.

#### Targeted Tests And Static Checks

Run targeted tests or static checks only when they are necessary and reasonable for the review. If not run, state that
clearly in the residual risk. Prefer running checks before dispatch so both sub-agents benefit from the results.
