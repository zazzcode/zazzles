---
last_updated_at: 2026-12-31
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

The [review-fix loop learnings](../learnings/pr-review-fix-loop/README.md) show why
the fixer needs the original claim, deliberate author scope limits and room to choose a
solution (owner, 2026-12-28 and 2026-12-31).

- The lead MUST assign a **fresh independent subagent** to Pass 1 and to every triggered
  fresh pass, even after a restart. This excludes the lead, authors, fixers and earlier
  reviewers of this PR (including axis delegates). Reviewers MAY reproduce failures and run
  checks. They MUST NOT edit the change, title or body or become its fixer. Without an
  eligible reviewer, keep the draft. An author self-check cannot count as Pass 1.
- **Same-reviewer verification** MAY verify Pass 1 fixes and answer written push-back:
  resuming the Pass 1 reviewer (still read-only) keeps context intact and prevents reopening
  settled items. A fresh Pass 2 reviewer is still required whenever a trigger in
  [Review passes run in series](#review-passes-run-in-series) applies.
- The reviewer MUST assess the approach, standards and contract, and **run a concrete check**
  where applicable (tests, generated inputs, timing checks, command replay or a trial merge
  with `stage`). Give each finding a stable ID, **observable effect** (product/runtime,
  verification/reproducibility, or text/metadata-only), impact and evidence. For a blocker,
  state the expected result and how to check it. A suggested solution is optional. Keep
  preferences (`[sand]`) and extensions separate from defects.
- Before any repair the reviewer or lead MUST post the review unchanged as its own PR comment.
  Confirm it is visible on the intended comparison.
- **Author-as-fixer is the default** for ordinary and narrow findings so deliberate scope
  limits stay intact. When a separate non-reviewer fixes instead (author session unavailable,
  or structural rebuild), its brief MUST name the author's deliberate limits and why they
  exist, with a fence to fix only the listed IDs and report broader issues.
- The fixer or lead MUST post a separate outcome linked to the review. Account for each ID
  with the decision, reason, commit when changed and evidence. Explain alternatives.
- **Written push-back:** for a disputed finding, the author posts evidence (test, measurement
  or contract quote). The **same reviewer** answers first during verification (accepting with
  reason or holding the ID). If disagreement persists after one exchange, an **uninvolved
  lead** decides narrow implementation or wording disputes (logged on the PR); if the lead
  acted as author or fixer for the disputed item, it MUST NOT decide its own challenge and
  MUST escalate to the **human owner**. The **human owner** MUST also decide any dispute
  affecting contract scope, acceptance criteria, existing test expectations or decided
  product behavior before Ready. A scope conflict or unresolved halt blocks the next pass. No
  agent can waive a behavioral blocker.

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

A pull request gets one review pass at a time (owner direction, 2026-12-15; updated 2026-12-31).
A pass is one complete review of one head commit; the Standards and Spec axes of one pass may
run side by side. Different pull requests may be reviewed at the same time.

- **Finish the [handoff](#who-reviews-and-who-fixes) before the next pass.**
  Resolve findings, push any fixes and post the outcome, even for a clean pass.
  If the comparison unexpectedly changes before the outcome outside the
  integration exceptions below, stop edits. Post a linked outcome identifying
  each unresolved defect for [recheck](../../.agents/skills/pr-review-fix-loop/SKILL.md#changed-comparison).
  Count this pass once. Preserve holds and IDs. Recheck the changed comparison
  in the next permitted pass before edits. All blockers stay on this PR.
- **Closed finding list from Pass 1.** Pass 1 is a full, fresh review of the whole PR and
  establishes the closed working list. Later verification and triggered fresh passes MUST check
  earlier outcomes by ID and the repair delta first, and MUST NOT reopen settled items or raise
  new text-only pebbles on untouched lines. New findings after Pass 1 MUST be either an
  incomplete fix, a new defect caused by a repair, or a missed substantive defect (product,
  performance, contract or reproducibility effect). Link recurring cases by the assumption they
  break.
- **Grade by effect; every finding but sand MUST be resolved in the same PR** (owner, 2026-12-17
  and 2026-12-31). Blocking findings are `[boulder]`, `[rock]` or `[pebble]`
  ([`pr-review` sizes](../../.agents/skills/pr-review/shared-rules.md#review-priorities--finding-sizing));
  only `[sand]` may stay, with one line of why in the outcome comment. Severe scan-time or
  latency regressions are `[rock]` or `[boulder]`, never `[pebble]`. Broken executable commands
  or operational instructions in PR bodies or docs are verification/reproducibility defects,
  never text-only. An out-of-scope extension is not a finding: the lead files a Feature issue
  (type via API, labels `enhancement` and area) before Ready and links it.
- **Line-by-line fast path for text/metadata-only pebbles.** When the only open items are
  wording-only or derived metadata-only pebbles (comment phrasing, prose polish, stale
  `metadata.json` counts/hashes, README counts, commit trailers — never code, test assertions,
  executable commands or contract scope), batch all fixes into one edit/commit, run
  deterministic cross-checks before pushing, and have the **same reviewer or lead** verify
  line by line and post a linked outcome. This does **not** consume a fresh counted pass (any
  pushed commit still requires green CI before Ready).
- **Target convergence: 1 pass for doc/prose-only PRs; 2–3 passes for code/behavior PRs; cap at 4**
  (owner, 2026-12-31).
  - **Doc/prose-only PRs** (no code, test or executable-command changes): one clean full Pass 1
    (or Pass 1 + same-reviewer/lead line-by-line verification of fixes) is sufficient unless
    Pass 1 uncovered structural, operational or policy defects.
  - **Code/behavior PRs** require a **fresh Pass 2** (once, when only one fresh pass has
    completed) if: (1) it is a code/behavior PR (ensuring at least two independent
    perspectives, including when Pass 1 was clean or found only text/metadata-only pebbles),
    (2) Pass 1 found a structural, operational or approach defect, or (3) the PR is
    large/high-risk (~800+ changed code lines, new status-deciding rule or shared walk,
    Critical/Large-exception tier, or security/data/saved-format contract). On any pass
    under the cap, another fresh pass is also required when: (4) a fix since the last fresh
    pass changed production code, test assertions, executable commands/evidence or approach,
    or (5) the base/parent changed since the last fresh pass outside trivial integration merges.
  - Merging `stage` or the parent branch with no semantic conflict (or keeping both sides of an
    index) does not trigger another pass; any other conflict resolution does. A `[sand]` left in
    place needs no pass; fixing it after all triggers verification. End every outcome comment
    with one line per pass so far: head commit and counts per size.
- **Fourth-pass cap and hard stop.** Pass 4 is allowed as a final cleanup or verification pass:
  - If **Pass 4 is clean** (`0` boulders/rocks/pebbles, green CI, no pending owner challenges
    or holds), the lead MUST mark the draft **Ready automatically** (unless the owner asks to
    wait) and include the pass summary.
  - If **Pass 4 still has any open blocker**, **hard stop in Draft** and ask the owner. Never
    start Pass 5+ automatically. Post the outcome, explain what failed to converge (approach
    flaw, scope mismatch or missing requirement), and recommend simplifying, splitting,
    redesigning or authorizing one bounded step. A restart or push never resets the count.
- **Stop rule on fix-induced regressions and recurring forms.**
  - When verification finds that a **repair itself** introduced a wrong decided result or
    behavioral regression, **stop patching forms immediately**. Compare simpler/general
    approaches or declare a bounded limit with a linked GitHub issue.
  - When a later review finds another form of the same broken assumption, flag and compare
    alternatives on the second occurrence and hard-stop patching forms by the third (or after
    two author repair rounds with an effect finding still open). Change the approach or split
    ([following more code](../learnings/detection-generalization/following-calls.md)).
- **Base-relative exit rule (`stage`).** Ready requires **no regression worse than the pinned
  base (`stage` or parent)**. Do not hold a PR indefinitely for pre-existing defects that are
  equally wrong on `stage`; state every known wrong result or limit in the PR description with
  base-vs-head comparison and a linked GitHub issue
  ([project preferences](project-preferences.md#specifications-and-review)).
- [Models for each role](project-preferences.md#models-for-each-role) governs model choice and
  optional cross-model review rotation.

### Desired ✅

```text
Code PR:
Pass 1 at commit A (fresh reviewer): one [rock] and two text [pebble]s, posted.
Author fixes all three in commit B, posts linked outcome.
Pass 2 at commit B (fresh reviewer, triggered by code fix): checks all Pass 1 IDs, reviews A..B
  and full PR with a different control; finds nothing blocking (0/0/0/1 sand left with reason).
  CI green. Marked Ready after 2 passes.

Doc-only PR:
Pass 1 at commit A (fresh reviewer): two wording [pebble]s, posted.
Author fixes both in commit B, runs mdlint/docguard, same reviewer verifies line by line
  and posts linked outcome. CI green. Marked Ready after 1 counted pass.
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
  says, every `[boulder]`, `[rock]` and `[pebble]` is fixed and verified (or resolved via
  same-reviewer push-back acceptance, uninvolved-lead decision on a narrow dispute, or owner
  acceptance on an owner-level challenge), each proposed extension has a linked issue, its
  gates passed and it has no conflict. Say which is missing.

## Zazzles checks for the PR skills

- **Pre-draft mechanical checks (`pr-builder`).** Before opening or refreshing a draft against
  its pinned base (`BASE=$(git merge-base origin/stage HEAD)` or parent tip), the author MUST:
  - Validate every bracketed scope label in the title against
    [PR titles](#pr-titles--bracketed-scope-labels) (no invented labels such as `[SCAN+DOC]`).
  - Run `go run ./tools/prsize -base "$BASE"` and include the summary line beside the planned
    estimate; follow the [declaration rules](pr-slices.md#declare-generated-output-and-exceptions).
    Reviewers MUST check [both counts](pr-slices.md#review-of-a-draft-pull-request).
  - Run `git diff "$BASE"...HEAD -- '*_test.go' '*testdata*'` (plus test helpers and CI test
    selection); if existing coverage changed, put the mandatory
    [test change alert](#test-change-alert) on **line 1** of the PR body.
  - Check commit trailers across the full PR range
    (`git log "$BASE"..HEAD --format='%h %s%n%(trailers:only)'`)
    when [Codex contribution credit](#codex-contribution-credit) or another trailer applies.
  - Run `go run ./tools/mdlint -base "$BASE"` and `go test ./tools/docguard -count=1` for doc
    or skill changes, and verify any fenced shell verification blocks published in the PR body
    (extract each shell block from the read-back PR body and run `bash -n`, use literal
    insertion for `$`-anchored Go test patterns, and confirm selected tests/benchmarks produced
    nonempty output).
- **Read-only sandbox loopback note (`pr-review`).** Go tests that bind `127.0.0.1` via
  `httptest.NewServer` (for example `scan/cli` parity tests such as
  `TestOperationFunctionParity`) fail inside read-only reviewer sandboxes that block loopback
  sockets. Reviewers MUST NOT spend retries on sandbox socket permission errors; record the
  skipped loopback tests in `Residual risk` and rely on CI or author-run evidence for them.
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
