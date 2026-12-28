---
last_updated_at: 2026-12-28
---

# PR process

This standard governs how PRs are titled, scoped, structured, and merged in this repository. It covers
the bracketed scope-label format used in every PR title, the one-logical-change-per-PR rule, the
prohibition on transitional cruft that lands dead on merge, and the CVE-prefix convention for security
remediations. It also defines [who reviews and who fixes](#who-reviews-and-who-fixes).

## PR titles — bracketed scope labels

Every PR title begins with one or more bracketed scope labels, before any descriptive text. Labels map to
the package layout in [architecture package map](../architecture/README.md#11-implemented-package-boundaries), so a reader can tell which part of
the tool a PR touches before opening it.

| Label | Scope |
|---|---|
| `AUDIT` | Dependency Audit under `audit/` ([example](https://github.com/zazzcode/zazzles/pull/723)) |
| `CLI` | `scan/cmd/scan`, `cmd/scan`, `scan/cli` — entry points, flags, output formats, exit codes |
| `PARSE` | `scan/internal/parse`, `scan/internal/lang`, `scan/internal/lang*` language packages (e.g. `scan/internal/langphp`) — Tree-sitter integration, grammars, parsing, language adapters |
| `PIPELINE` | `scan/internal/pipeline` — one walk, language-runner selection and concurrency, fixed-order assembly |
| `ANALYSIS` | `scan/internal/analysis` — shared route, candidate, evidence and assessment records |
| `GUIDELINES` | `scan/internal/guidelines` — embedded language Analysis Guidelines |
| `TRACE` | Bounded flow and witnesses currently in `scan/internal/parse`; future dedicated packages |
| `SCOPES` | future bounded scope checks, if separately approved |
| `JUDGE` | `scan/internal/judge` — provider transport, questions, answers, evidence and claim policy |
| `LLM` | Planned independent Findings Reviewer; no implemented reviewer package |
| `CONTEXT` | Evidence assembly in `scan/internal/parse` and `scan/internal/judge`; dedicated packages are planned |
| `FIND` | Planned finding identity/baseline/diffing; presentation currently lives in `scan/internal/report` |
| `REPORT` | `scan/internal/report` — JSON, HTML and SARIF emitters |
| `CI` | GitHub Actions, tooling, and format gates |
| `DOC` | Documentation, standards, and specifications |
| `AGENT` | Remediation Framework under `agent/`, agent skills and configuration under `.agents/` |

Cross-cutting PRs combine labels with `+` and **no spaces** inside the brackets. The canonical form is
`[ANALYSIS+TRACE]`, never `[ANALYSIS + TRACE]` or `[ANALYSIS] + [TRACE]`.

A label that maps to a package does not mean every change in that package needs every label — use the
labels for the packages the PR actually changes.

### Desired ✅

```text
[PARSE] Add TypeScript grammar and extension registry
[PARSE] Resolve barrel re-exports through index.ts
[TRACE] Bound path search depth and report dropped candidates
[GUIDELINES] Clarify SQL parameter-binding analysis guidelines
[JUDGE] Validate typed answers and uncertainty outcomes
[FIND] Fingerprint findings from rule identity and scoped sink site
[CI] Add race-detector test job
[DOC] Add path-tracking standard and register in index
[ANALYSIS+TRACE] Add argument bindings and consume them in path search
[CLI+REPORT] Report incomplete analysis and candidate evidence
```

### Not desired ❌

```text
Add TypeScript grammar
# missing scope label entirely

[ANALYSIS] + [TRACE] Add argument bindings
# split brackets; canonical form is [ANALYSIS+TRACE]

[ANALYSIS + TRACE] Add argument bindings
# spaces around +; canonical form is [ANALYSIS+TRACE]
```

## PR scope — one logical change per PR

A single PR scopes one logical change: one feature, one fix, one refactor, or one migration. Incidental
fixes discovered while working on a feature go in their own one-liner PR, or at minimum an isolated commit
on a separate PR. Drive-by edits ("while I'm here") go in their own PR.

Multi-scope PRs are reserved for changes that are genuinely cross-cutting — a graph change plus the
tracker code that consumes it — not for bundling unrelated work behind a multi-scope label. The label
declares cross-cutting *coupling*, not "I happened to touch all of these this week."

The rule extends to commits inside a PR: when a feature commit unavoidably includes an unrelated fix, the
fix lands in its own commit with a clear message so `git revert` and `git blame` work cleanly.

### Desired ✅

```text
[TRACE] Fix depth bound excluding sinks at the boundary
# one-liner extracted from a feature PR

[ANALYSIS+TRACE] Track paths across resolved barrel imports
# feature only, no bundled refactors or drive-by fixes
```

### Not desired ❌

```text
[ANALYSIS+TRACE] Track barrel-import paths + rename Node.Role + reformat package
# three logically distinct changes bundled into one PR
```

## PR size and slices

Before implementation, plan dependent and independent deliverables under
[PR slices](pr-slices.md#plan-the-slices-before-implementation). For every draft, use the
[pinned base count](pr-slices.md#count-each-draft-against-its-pinned-base) and follow the
[checkpoint](pr-slices.md#limits-and-checkpoints), [exception](pr-slices.md#declare-generated-output-and-exceptions)
and [review](pr-slices.md#review-of-a-draft-pull-request) rules there.

Check [document length, exemptions and navigation](markdown-structure.md#document-length)
separately from the PR file count. A document exemption does not change how a PR is counted.

## No transitional cruft on merge

Transitional types, parameters, and interfaces added "for the migration" are removed in the same PR if
they offer no value after merge. If the only reason the code exists is "support for the previous
signature," update the callers in the same PR and delete the bridge.

Concrete patterns to remove before merge:

- An unused parameter retained "for compatibility" with a previous signature.
- An exported symbol kept only because one caller has not been updated yet.
- A deprecated struct field the new implementation never reads.
- A legacy adapter type whose only consumer is the code this PR replaces.

### Desired ✅

```go
// walk.Walk emits jobs on the channel; the consumer owns closing it.
func Walk(root string, jobs chan<- Job) error {
	// ...
}
```

### Not desired ❌

```go
// _ignorePaths is retained "for compatibility" with the previous signature.
// The new implementation never reads it; it becomes cruft the moment this
// PR merges.
func Walk(root string, _ignorePaths []string, jobs chan<- Job) error {
	// ...
}
```

```go
// LegacyNode is kept only so the old builder still compiles.
type LegacyNode struct {
	// shape matches the pre-refactor model, not the new one
}
```

## CVE remediation PR titles

PR titles that remediate a published CVE include the CVE identifier in the descriptive portion of the
title, after the scope label, in the form `[<scope>] <CVE-ID>: <human description>`. The identifier in the
title is what makes PR-list grep, dashboards, and post-incident audits work — burying it in the body
breaks all three.

This applies to Zazzles code, dependencies and build tooling. Dependency Audit reports
dependency issues in target projects ([product scope](../project/02-project-scope.md#current-delivery-exclusions-and-limits)).

### Desired ✅

```text
[PARSE] CVE-2026-12345: bump tree-sitter runtime past parser overflow
[CI] CVE-2026-99999: pin actions/checkout to a patched release
```

### Not desired ❌

```text
[PARSE] Bump tree-sitter
# no CVE identifier; remediation context is invisible in PR lists
# and the changelog
```

## Test change alert

The author MUST compare against the pinned base, including test helpers, fixtures, baselines,
runner configuration and CI selection. For a proposed or actual change to existing tests the
**first line of the PR body** MUST be the matching warning below. Keep scope labels in the title.
The warning MUST precede the usual links and summary, including after every PR body refresh.

- **🚨 Test change requested — owner approval required** for a proposal before edits.
- **🚨 Existing tests changed — additional review required** for a diff that changes existing coverage.

Immediately below it, the author MUST identify affected tests, old and proposed expectations or
selection, why, evidence, risks and replacement coverage. Link the owner decision or explicitly
say approval is pending. The reviewer MUST compare the notice to the diff, verify authorization
where required and report an absent or misleading warning as a blocking `[rock]`. An unapproved
repair edit MUST be held under [testing](testing.md#protect-existing-tests-during-a-repair).
An owner decision sought by a proposal-only draft MAY remain pending at Ready for that
proposal. The repair MUST wait for any decision that affects its acceptance. After approval
the author MUST return the proposal to draft before editing, update the alert and renew review
and checks on the changed head. A warning grants no permission. A PR adding only new cases SHOULD identify them as new coverage
in verification and needs no alert. Editing an existing assertion in a new file still counts.

### Desired ✅

> **🚨 Test change requested — owner approval required**
>
> The invoice case expects another customer's record. The report requires a refusal. The
> reproduction shows access today. Keep a control for the owner to catch denial to both users.
> Approval pending. This draft contains only the request.

## Draft-first, human merge

- Open PRs as drafts. A draft PR is the normal working state, and CI runs on it.
- CI runs on every pull request against its own base, stacked ones included. A ruleset on `stage` requires the CI `result`
  check to pass before a merge; a repository admin can bypass it on purpose.
- When a parent merges and its branch is deleted, GitHub points the pull request above it at `stage` without a new run, and
  the result of its run against the parent counts. If the parent's branch is kept, the pull request above still targets it:
  check that its base reads `stage` before merging it.
- To test a pull request against `stage` itself, merge `stage` into its branch and push, or close and reopen it.
  Re-running the jobs keeps the old base.
- All fixes go through `stage`. Standalone and bottom PRs target `stage`. For dependent PRs
  use [stack bases](pr-slices.md#stacks). Human release promotion alone targets `main`.
- **Agents do not merge PRs.** A human reviewer approves and merges.
- Do not merge locally into `stage`; the PR is the integration path.
- Release promotion (`stage` → `main` plus a version tag) is human-operated.

## Evidence and human review

Each draft MUST link the [contract](agent-execution.md#authorization-and-delivery) and
show which acceptance criteria have automated or manual evidence, missing checks and risk.
Include reviewer instructions with the areas that need attention, steps and expected results,
standards checked, provenance affecting trust, and any clarification to the contract.
For broad changes explain the decomposition. For a stack include the order, parent assumptions
and checks per layer. Apply [test change alerts](#test-change-alert) first.

Use the [review strategy](../docs/human-in-loop-pr-review-strategy.md#risk-signals) to recommend
the level of human review and explain why. These tiers come from that guide. Changing the
tier requires a visible explanation. Every tier retains independent passes and human approval.
Prefer an owner with relevant domain knowledge. Reviewers can raise or lower the tier to
reflect actual risk.

| Tier | Human review |
| --- | --- |
| Automated | A human verifies low-risk, well-tested mechanical work or documentation with the help of deterministic checks. |
| Standard | Normal behavior changes need complete evidence and one human approval. Bring in a module owner for specialized or fragile areas. |
| Critical | Significant data, production, security or external contract risk requires owner or CODEOWNER approval, stronger regression evidence and another reviewer or domain lead for wide impact. |
| Large exception | Explain why a split is impractical, get reviewer consent and supply a review map, hotspots and stronger tests and runtime evidence. Follow the separate [size exception rules](pr-slices.md#declare-generated-output-and-exceptions) when applicable. |

Before merge the human verifies approvals, current base or equivalent validation, resolution
of blocking feedback and rollback or monitoring plans where relevant.

## Who reviews and who fixes

The [December review sample](../learnings/pr-review-fix-loop/README.md) shows why
the fixer needs the original claim and room to choose a solution (owner, 2026-12-28).

- The lead MUST assign a **fresh independent subagent** to each counted pass, even
  on an unchanged head or after a restart. This excludes the lead, authors,
  fixers and all earlier reviewers of this PR. The same exclusions apply to
  delegates on either axis. Reviewers MAY reproduce failures and run checks.
  They MUST NOT edit the change, title or body or become its fixer. Without an eligible reviewer,
  keep the draft. An author self-check or a patch confirmation cannot count.
- The reviewer MUST assess the approach, standards and contract. Give each finding
  a stable ID, impact and evidence. For a blocker, state the expected result and
  how to check it. A suggested solution is optional. Keep preferences and
  extensions separate from defects.
- Before any repair the reviewer or lead MUST post the review unchanged as its
  own PR comment. Confirm it is visible on the intended comparison. The author
  or another agent outside the review team MUST independently check the claims
  and MAY choose a different in-scope fix even when the suggestion works.
- The fixer or lead MUST post a separate outcome linked to the review. Account for each ID with the
  decision, reason, commit when changed and evidence. Explain alternatives.
  A rejection needs a separate challenge with evidence and the human owner's
  decision before Ready. A pending rejection permits an otherwise due pass.
  A scope conflict or an unresolved question blocking a fix holds the next pass.
  Continue independent work. No agent can waive a blocker.

### Desired ✅

[PR #803](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8125807227)
has a numbered review and a [separate response](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126184116)
with commits and checks. On [PR #781](https://github.com/zazzcode/zazzles/pull/781#issuecomment-8135208737)
the reviewer verified a simpler alternative.

### Not desired ❌

```text
| # | Size | Finding | Outcome |
# The first review already contains completed repairs. PR #824, comment 8128868623.
```

## Review passes run in series

A pull request gets one review pass at a time (owner direction, 2026-12-15). A pass is one complete review of one head commit; the
Standards and Spec axes of one pass may run side by side. Different pull requests may be reviewed at the same time.

- **Finish the [handoff](#who-reviews-and-who-fixes) before the next pass.**
  Resolve findings, push any fixes and post the outcome, even for a clean pass.
  If the comparison unexpectedly changes before the outcome outside the
  integration exceptions below, stop edits. Post a linked outcome identifying
  each unresolved defect for [recheck](../../.agents/skills/pr-review-fix-loop/SKILL.md#changed-comparison).
  Count this pass once. Preserve holds and IDs. Recheck the changed comparison
  in the next permitted pass before edits. All blockers stay on this PR.
- **Review the current head.** Check earlier outcomes against the requirements and
  evidence, then the delta and the full PR. Distinguish a failed repair from a
  new defect or changed requirement. Link recurring cases by the assumption
  they break, even if the files or examples differ.
- **Every finding but sand MUST be fixed in the same pull request** (owner, 2026-12-17: the project is too young to carry
  review debt). A blocking finding is a `[boulder]`, `[rock]` or `[pebble]` of the
  [`pr-review` sizes](../../.agents/skills/pr-review/shared-rules.md#review-priorities--finding-sizing); only `[sand]` may stay, with one line of
  why in the fix comment. A finding is fixed or rejected with evidence, never deferred. An extension beyond the pull request's
  scope is not a finding: the author's lead creates a Feature issue for it (type set through the API, labels `enhancement`
  and the area) before the pull request is called ready, and links it.
- **At least two passes, at most four** (owner, 2026-12-23). The last pass finds nothing that needs a change, and nothing
  is changed after it. So a pass that led to a change is followed by another one, also when it found only a `[pebble]`,
  and pass 2 runs even when pass 1 found nothing. A `[sand]` that stays needs no change; if it is fixed after all, another
  pass follows. Merging `stage` or the parent branch is no such change, and neither is a conflict that is resolved by
  keeping both sides, such as two new rows of an index. Any other resolved conflict is a change, and another pass follows.
  The fix comment of each pass ends with one line per pass so far: its head commit and its counts per size.
- **Stop after the fourth pass.** The lead MUST keep the draft and ask the
  owner even on a clean fourth pass (owner, 2026-12-28). Post the outcome and
  what the passes reveal about the requirements or design. Recommend checking
  readiness if clean. Otherwise explain what remains, impact, evidence and
  whether to simplify, split, redesign or authorize a specific fix and further
  review. No repairs, additional passes or promotion until the owner decides.
  Record the decision and any new cap on the PR. A restart or push never
  resets the count. No decision waives unresolved blockers or required gates.

- [Models for each role](project-preferences.md#models-for-each-role) governs review, building
  and fixes and takes precedence over older specifications.
- **When a third pass finds one more form of the same problem, do not fix that form: change the approach.** Use a
  simpler rule that accepts only known safe forms, record less, or split that part off, and post the decision. A fix that had to prove
  what a function's result contains lost one more form in each of three passes; the version that stopped proving it lost none in the
  forms and applications that were compared, after one fix in its implementation ([following more code](../learnings/detection-generalization/following-calls.md);
  [working with agents](../learnings/remediation-framework/working-with-agents.md#reviews)).

### Desired ✅

```text
Pass 1 at commit A: one [rock] and one [pebble], posted. Fixes pushed as commit B, outcome posted.
Pass 2 at commit B: checks both fixes, then reviews A..B and what pass 1 may have missed.
  It finds one [pebble], one [sand] and one proposed extension. Pebble fixed as commit C. Sand left, with the reason
  in the fix comment. Extension filed as a Feature issue and linked.
Pass 3 at commit C: checks the fix and finds nothing that needs a change. Nothing is changed. The review has ended.
```

## Review before stacking

- Every draft is reviewed by someone who did not write the change, in the passes that the
  [rule above](#review-passes-run-in-series) asks for. Findings and fixes are posted as comments on that pull request.
- Finish the passes of a draft, as the rule above ends them, before starting the next branch on top of it. Do not stack several unreviewed drafts.
- Before starting a branch, check that the lowest open draft still merges with `stage`. A stacked pull request is compared
  with its parent and can look clean while it conflicts with `stage`.
- Resolve such a conflict once, on the lowest affected branch, with a merge of `stage`. Run the tests before pushing and
  trial-merge the branches above it.
- Agents MUST NOT force-push, with or without an open pull request. Carry a lower fix upward by merging the lower branch into
  the one above it. Rebase only branches that were never pushed. This rule takes precedence over the stack guides.
- A pull request is ready for the owner when its review passes ended as [Review passes run in series](#review-passes-run-in-series)
  says, every `[boulder]`, `[rock]` and `[pebble]` is fixed and checked or its rejection is accepted by the owner, each proposed
  extension has a linked issue, its gates passed and it has no conflict. Say which is missing.

## Zazzles checks for the PR skills

- Before opening or updating a draft, the author MUST give the [size summary](pr-slices.md#count-each-draft-against-its-pinned-base)
  beside the planned estimate. Follow the [declaration rules](pr-slices.md#declare-generated-output-and-exceptions).
  Reviewers MUST check [both counts](pr-slices.md#review-of-a-draft-pull-request).
- For a language choice in shared code, trace flags and helpers. Check the
  [rationale](spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles),
  [reader selection](code-structure.md#shared-decisions-and-readers) and
  [equivalent inputs](testing.md#evidence-for-readers-and-shared-decisions).
  Size by impact and list pending owner decisions and exit conditions.
- For bugs check the [issue checkpoints](bug-fixes.md#issue-checkpoints) on both axes.
  Report missing required evidence as a `[rock]`, even with a lightweight contract.
  For tracing repairs, name each missing or unverified reader, unsupported exclusion
  or missing [comparison](bug-fixes.md#compare-tracing-defects-across-readers)
  and the control and evidence needed to clear the `[rock]`.
  Verify the final issue update before Ready.
- Apply the [test alert](#test-change-alert) and [test protection](testing.md#protect-existing-tests-during-a-repair)
  independently. Hidden changes, unauthorized repair edits or a missing or
  misleading required warning are a `[rock]`.
- Only drafts from the [improvement loop](../specifications/agent/zazzles-improvement-loop.md)
  require the coordinator's posted phase 8 comparison. Require it again if either
  branch or commit moves, even when another review pass is unnecessary.

The lead completing the [review and fix loop](../../.agents/skills/pr-review-fix-loop/SKILL.md#ready)
MUST mark a verified draft Ready automatically after all conditions hold unless the owner asks to wait.
No other agent may do so. A green check or a single review cannot do that alone.

## Codex contribution credit

Commits with material Codex contributions MUST carry
`Co-authored-by: Codex <noreply@openai.com>`. The PR description MUST credit
Codex alongside any earlier agent attribution. Use the repository's normal Git
author identity.

## Related standards

- [`code-structure.md`](code-structure.md) — the package layout the scope labels map to.
- [`pr-slices.md`](pr-slices.md) — slice planning, file counts, exceptions and stacks.
- [`spec-hygiene.md`](spec-hygiene.md) — the quality bar for the specification a deliverable PR
  implements.
- [`docs-hygiene.md`](docs-hygiene.md) — `[DOC]`-scoped conventions for standards documents and READMEs.
