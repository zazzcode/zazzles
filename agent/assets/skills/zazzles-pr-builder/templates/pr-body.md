# Draft pull request body

Save the body with `# <conventional-commit title>` as its first line. The four sections after the
title come first, in this order, and must be understandable on their own. Cite base, head and
commits through `{{BASE}}`, `{{HEAD}}` and `{{COMMITS}}`, which the Lead fills from Git just before
publishing.

## Summary

Two to four sentences: the findings cleared, the route, and the outcome, such as records and
paths cleared and gates green. Say plainly what was verified and what was only previewed, and
what remains.

## What was done

List every concrete change. Manifest edits with package, old and new version and range; the exact
package-manager commands; the lockfile effect as added, removed or changed packages; and code,
configuration, test, CI and documentation edits by file. Include anything removed. Nothing changed
may be left unlisted. List test changes on their own line, including any payload test commented
out and the replacement added.

## Why (justification)

For each change give:

- **Finding and route.** The advisory or finding it clears and the dependency or parent that
  controls the affected path. Why this route: in-range refresh, major, parent-led, replacement or
  removal. Cite the audit and release, preview or behavior evidence.
- **Alternatives.** The other viable candidates and why each was rejected, citing a lock entry, the
  manifest or other evidence, or marked "to verify".
- **Behavior and risk.** Behavior changes and their risk. Where the target is a training app,
  the preservation decision and the teaching behavior that changes.
- **Scope, grouping and base.** What the item can clear, why it is batched or standalone, what
  owns each remaining path, and why it verifies on the integration branch or requires an
  unmerged parent. For a stack cite the prerequisite and the re-verification needed when the base
  changes.
- **Decisions made for you.** Each decision the agent settled for this item (route, grouping, a
  default for a question, an accepted risk) in one line, linked to its row in the plan's
  Decisions, with the committer's answer or delegated authority behind it and any accepted
  contract revision that affects the diff.

State a cause only when it is verified; otherwise write "not root-caused".

## Incidental security effects

Code-level weaknesses the change fixes or alters, with the check that showed it, for the run's
carry-forward list. Write `none` when there are none.

Left for the code scan: <each `defer to code scan` row of this pull request's phases (location, weakness), or `none`>

## Specification and work items

Link the specification in this branch and its track. Name the work item, kind, tier and units.
State whether the PR is independent on the integration branch or stacked, and for a stacked PR
name the parent branch and commit and that its checks ran on top of that parent. Summarize the
spec review and resolutions. Give the decision trail to the tracked specification. Link to
evidence the reviewer can access. Summarize local-only checks inline and label them "not in the
repository".

## Advisories and versions

| Unit | Package and workspace | Version before and after | Advisory IDs and aliases cleared or remaining |
| --- | --- | --- | --- |

| Package | Installed path | Version before | Version after | State | Controlling parent of any remaining copy |
| --- | --- | --- | --- | --- | --- |

List every installed copy of each targeted package, so a fixed copy and a still-affected copy are
both visible. Say plainly when a finding is only partially fixed and which item owns the rest.

List genuinely new advisories and the comparison scope. Give each count with its unit and keep
native and enriched audit results apart. Describe outstanding work or verification
limits next to any advisory whose clearance could not be established.

## Usage and test coverage

Summarize relevant call sites and behavior. List untested call sites as known gaps. For a
replacement refactor, link the approved design, name the selected option, and summarize the
observed before-and-after behavior, graph changes and rollback.

## Lockfile changes

State what changed beyond the targeted packages, with the reason, or explicitly record `none`.
For a parent-led change, state that the lockfile equals the reviewed preview and summarize the
candidates examined and rejected.

**Sequence.** Name the item or starting commit this PR starts from, and state that its lockfile was
generated on that start. Merge order follows the sequence.

## Verification

| Acceptance check | Command and scope | Baseline result | After result | Evidence |
| --- | --- | --- | --- | --- |

Cite the baseline revision, lockfile digest and harness checksum. Include the build, test or
manual checks, and re-audit that actually ran. State any accepted
baseline and what is not verified. Name missing build, tests, audit coverage or evidence explicitly.

## Draft review and reviewer notes

- List remaining author-side verification, review or sign-off.
- Name what the reviewer should inspect, the checks to repeat, and the expected results.
- Name target conventions already checked and validation that still needs a human.
- Give the rollback: the change to revert and the checks that confirm the restored state.
