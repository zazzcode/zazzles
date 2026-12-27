---
last_updated_at: 2026-12-27
---

# PR process

This standard governs how PRs are titled, scoped, structured, and merged in this repository. It covers
the bracketed scope-label format used in every PR title, the one-logical-change-per-PR rule, the
prohibition on transitional cruft that lands dead on merge, and the CVE-prefix convention for security
remediations.

## PR titles — bracketed scope labels

Every PR title begins with one or more bracketed scope labels, before any descriptive text. Labels map to
the package layout in [architecture package map](../architecture/README.md#11-implemented-package-boundaries), so a reader can tell which part of
the tool a PR touches before opening it.

| Label | Scope |
|---|---|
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
| `AGENT` | Agent skills and agent configuration under `.agents/` |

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

One logical change can still be too large to review in one pass. Authors MUST plan the slices of
a multi-PR deliverable before implementation and MUST count each draft against its pinned base
with `go run ./tools/prsize`. At the warning limit the author plans a split at the next green
checkpoint. At the cap the pull request MUST be split or declare an exception; the review of
the draft reports it as a `[rock]` and the CI `size` check is red until then. The
limits are settings in `.zazz/settings.yaml`. [PR slices and file counts](pr-slices.md) owns the slice table, the
file classes, the limits, the exception format and the stack rules.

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

This applies to zazzles's own code, dependencies, and build tooling. Maintaining zazzles's dependencies is
distinct from the excluded product capability of scanning target repositories for vulnerable dependencies
(see [scope exclusions](../project/02-project-scope.md#current-delivery-exclusions-and-limits)).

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

## Bug fixes

For a narrow bug the linked issue MAY serve as the
[implementation contract](../docs/human-in-loop-pr-review-strategy.md#simple-bugs-and-tasks)
when it names observed and expected behavior, a reproduction or diagnostic evidence, pass
criteria, required proof and regression coverage. The lead MUST fill missing details before
implementation and resolve any product or architecture decision in the governing contract.
An issue describes the outcome. Repository standards still apply.

The lead MUST post comments on the GitHub issue while the work is in progress.

1. At the start or resumption, record the base, reproduction or investigation plan and scope.
2. At a change of approach, failed attempt, question or blocker, record what was tried, the
   observed result, what remains and the next check. Link related defects and the draft.
3. Before Ready, link the PR and reviewed head, summarize the fix and test results, link any
   [test decision](testing.md#protect-existing-tests-during-a-repair) and the
   [reader comparison](scan-design.md#compare-tracing-defects-across-readers) when applicable.
   The reviewer MUST be able to verify the investigation and evidence from the PR and issue.
4. After the owner merges, verify the merged revision, PR link and issue state. Record the
   outcome and close as completed only when the full issue is resolved and closure is authorized.
   Keep partial work open with a linked next step. A closing keyword alone is not evidence of closure.

For each bug, allow **three implementation attempts** by default, including the initial fix.
An attempt is a distinct proposed fix evaluated against the reproduction and controls.
A test rerun, diagnostic probe or independent review alone does not consume one. After two
unsuccessful attempts the lead MUST reassess the failed assumption and explain the third
approach. When the same gap repeats, change the approach or narrow the claim without losing
required behavior. An unmet criterion or regression still blocks Ready.

After three unsuccessful attempts, the lead MUST leave the PR in draft, post the attempts,
remaining reproducer, results, risk and next approach to the issue, then continue independent
work. Further attempts require owner direction. The [independent review limits](#review-passes-run-in-series)
apply separately. A review can verify the third fix without consuming another attempt.
A limit, hold or unresolved finding cannot waive a required pass.

Missing required evidence or an unauthorized test change is a blocking `[rock]`. The author
MUST correct it before Ready. A later reconstruction MUST identify itself and any missing facts.
These checkpoints follow the owner's bug review direction.

### Desired ✅

The issue records the first failure, why a second approach kept the missing input and which
cases passed on the reviewed head. A reviewer can replay the comparison.

### Not desired ❌

A draft says “fixed” with no investigation on the issue. The author closes it while review is open.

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

### Not desired ❌

The last bullet of a repair PR mentions an updated expected file. The author claims that
approval of the implementation also authorized the baseline change.

## Draft-first, human merge

- Open PRs as drafts. A draft PR is the normal working state, and CI runs on it.
- CI runs on every pull request against its own base, stacked ones included. A ruleset on `stage` requires the CI `result`
  check to pass before a merge; a repository admin can bypass it on purpose.
- When a parent merges and its branch is deleted, GitHub points the pull request above it at `stage` without a new run, and
  the result of its run against the parent counts. If the parent's branch is kept, the pull request above still targets it:
  check that its base reads `stage` before merging it.
- To test a pull request against `stage` itself, merge `stage` into its branch and push, or close and reopen it.
  Re-running the jobs keeps the old base.
- Feature/deliverable PRs target `stage`; human release promotion alone targets `main`.
- **Agents do not merge PRs.** A human reviewer approves and merges.
- Do not merge locally into `stage`; the PR is the integration path.
- Release promotion (`stage` → `main` plus a version tag) is human-operated.

## Review passes run in series

A pull request gets one review pass at a time (owner direction, 2026-12-15). A pass is one complete review of one head commit; the
Standards and Spec axes of one pass may run side by side. Different pull requests may be reviewed at the same time.

- **Finish a pass before the next one starts.** Its findings are posted on the pull request. Each one is fixed or rejected with evidence, or,
  for `[sand]`, left with a reason; the fixes are committed and pushed, and the outcome is posted.
- **The next pass starts from the fixed head.** Its reviewer reads the posted findings of all earlier passes, checks in the code that
  each is really fixed, and then reviews what changed since the last pass and what earlier passes may have missed.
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
- **Stop after the fourth pass.** If it still finds something that needs a change, do not fix it yet. The author's lead
  tells the owner in a few lines what is open and why, and proposes a way on: split the change, simplify it, or fix it and
  do one more pass. Fixes and further passes wait for the owner's word. A pull request with an open `[boulder]`, `[rock]`
  or `[pebble]` is never called ready, whatever the number of passes.
- **An independent agent reviews.** It also says whether the approach is right, not only whether the code is.
  [Models for each role](project-preferences.md#models-for-each-role) says which model reviews, builds and fixes. That table
  takes precedence over a model named in an older specification.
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
