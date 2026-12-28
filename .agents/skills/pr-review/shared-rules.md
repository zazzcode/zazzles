# Shared Review Rules

These rules apply to both the Standards axis and the Spec axis. Each sub-agent receives this file as part of its brief
alongside the axis-specific guidance.

## Diff Scope Discipline

Findings target only code added or modified in the PR diff. Pre-existing code that the PR did not touch is out of scope
— do not comment on it, even if it violates a standard. If pre-existing code adjacent to the diff creates context for a
finding (e.g., the new code copies a bad pattern from a neighbor), note the pattern but frame the ask around the new
code, not the old.

When a finding spans both new and pre-existing code (e.g., a function the PR added follows a convention that
pre-existing siblings also break), state clearly which part is in-scope (the new code) and which is context-only (the
pre-existing pattern). Do not ask the PR author to fix code they did not touch — that belongs in a separate cleanup
task.

Use the PR's actual base, including a parent in a stack. Treat a failure as
introduced by this change until a comparison proves otherwise. Check shared
dependencies even if the failing file is untouched. Report any baseline failure.

## Review Priorities — Finding Sizing

Lead with actionable findings, not a summary. Tag **every** finding with the team's geological sizing analogy. The tag
encodes the finding's **severity, importance, impact, and blast radius**, and draws a sharp line: a finding either
**must be fixed** (blocks approval) or it is the **author's discretion** (does not block). For a disputed finding, preserve the block until the owner accepts an evidence-backed rejection.

- **`[boulder]`** — critical: data loss, security vulnerability, production outage, or a broken core flow; large blast
  radius. **Must be fixed to gain approval.**
- **`[rock]`** — significant defect or standards violation: acceptance criterion not met, clear regression, unsafe
  migration, broken contract, missing required auth/authz, or a serious test gap. **Must be fixed to gain approval.**
  (Size by impact, not by whether a fix is expected: a pebble is also fixed.)
- **`[pebble]`** — a small real cost the reviewer can name: a later reader or maintainer is misled or slowed, an edge case
  is unhandled, the change holds something outside its scope, or a documented rule is not followed. **Must be fixed to gain
  approval.** It is small to fix, so it is fixed now rather than left as debt.
- **`[sand]`** — a preference: style, formatting, or another way to write or approach the same thing that works equally
  well. The reviewer can name no defect, no cost to a later reader and no broken rule. **Author's discretion.** Does not
  block approval; the fix comment says which sand stayed and why.

When in doubt between pebble and sand, name the cost; if there is none, it is sand.

**Approval rule:** any open `[boulder]`, `[rock]` or `[pebble]` ⇒ the PR is **not approvable** until resolved. Only
`[sand]` never blocks approval. "Blocking finding" in the review guides means boulder, rock or pebble.

**Not a finding: an extension.** When a reviewer sees an obvious extension or enhancement that goes beyond the PR's scope
(a new form, framework or capability the change was not meant to cover), it is not sized. List it apart from the findings
as a proposed issue with the case, checked example, current and expected behavior
and a general approach. The lead follows the project's tracker rules. Never
move a defect of this PR to an extension.

**Sizing spans axes — escalate when one finding hits more than one.** The tags above name a finding's worst *single*
dimension, but a defect often lives on several at once: a standards violation that is *also* a performance regression
on a hot path, or a broken contract that is *also* a correctness risk. Size by the combined blast radius, not the most
lenient lens. A useful tell: when the standards-correct fix is *also* the more efficient or simpler one — the
dimensions pull in the same direction — the finding is rarely a `[pebble]`, and is often a `[boulder]`, because it
signals the implementation *strategy* is wrong, not just a line. Findings like that need a rethink of the approach
rather than a local patch; say so explicitly and raise them early, before the structure is settled.

For blockers, specify the observable result that would resolve the problem.
A reviewer can suggest an approach. The fixer chooses the implementation. Avoid vague comments such as "consider refactoring" unless the
current code creates a real review or maintenance problem. Prefer silence over a low-confidence `[sand]`.

## Security, Data, And Operations

Escalate findings when the diff touches:

- authentication, authorization, tenant/project boundaries, or secrets
- persistence, migrations, destructive actions, idempotency, or transactions
- external API contracts, webhooks, background jobs, queues, or scheduled work
- logging, metrics, error reporting, or operational recovery paths
- generated artifacts, schema files, lockfiles, or large fixture changes

For these areas, review both code and tests. A passing happy path is not enough.

## Output Format

Use the standard code-review shape:

1. Findings first, ordered by size (largest first: boulders → rocks → pebbles → sand).
1. Open questions or assumptions.
1. Brief summary only after findings — include an approval verdict derived from the tags (not approvable while any
   `[boulder]`, `[rock]` or `[pebble]` is open).
1. Verification performed or not performed.
1. Proposed extensions, after the findings, never sized.

Use one self-contained code block per finding. Put size first and assign a stable
ID within the PR using pass, axis and sequence. Keep the same ID when citing
that finding later. A new related finding gets its own ID and refers back.
For an advisory review use a distinct review label in place of the pass.

```text
[rock] P1-Spec-1 exports.go:42 — a comma in a name splits a column
Why: the two-column contract breaks for "Lee, Pat".
Check: read it back and expect two fields with the name intact.
Suggestion: quote every field.
```

Name the evidence, impact, location when available and applicable rule.
Describe a failing example or missing proof and how to check the result.
The suggestion is optional. Separate preferences as `[sand]` and proposed
extensions as unsized ideas. An alternative that meets the requirement
does not reopen a finding just because it differs from the suggestion.

If there are no findings, say so clearly and mention residual risk or tests not run.

## Boundaries

- Do not approve or merge.
- Stay read-only for this PR. Return fix requests to the lead for a non-reviewer.
- Do not block on missing context if the diff can still be reviewed honestly; state the assumption.
- Do not pad the review with style nits. Prefer silence over low-confidence criticism.
- Do not require more tests by default. Require better evidence where the current evidence does not prove the behavior.
