# Disposition of the existing Zazzles PRs

**Recommendation based on a read-only GitHub inspection on 12 December 2026.**
All ten were drafts in one linear stack. No PR was merged, closed, edited or formally
approved during this assessment. Refresh the facts before acting. These are engineering
recommendations based on branch ancestry, changed files, CI, review records and stated
acceptance criteria. They do not constitute a full code review.

## Keep the working foundation

| PR and observed head | Evidence | Recommended decision |
|---|---|---|
| [#115](https://github.com/zazzcode/zazzles/pull/115) `59eca9a7` | 65 files. Audit gate, changed-tree projection, comparison integrity, skill rules, batching, schemas and tests. Four successful checks. | **First merge candidate.** Independently review the gate and projection, verify the current integration diff, and confirm legacy behavior and held live evidence. Retain the Go work even if the skill layer is later rewritten. |
| [#116](https://github.com/zazzcode/zazzles/pull/116) `02a9ace2` | Retry over retained candidates, objective identity, evidence and threshold rules. Three checks passed. Three unresolved review threads, one outdated. A follow-up reports fixes. | **Keep and hold.** Verify each correction against the reviewed head, including objective binding, impossible reach holds and cancellation. Resolve the threads with evidence before recommending merge. Preserve the difference between a bounded repair and release eligibility. |
| [#117](https://github.com/zazzcode/zazzles/pull/117) `82563e13` | Four checks passed. Implements frozen npm snapshot export and local replay despite a specification-style title. | **Keep for merge after prerequisites.** Reproduce fresh and stale lock, negative coverage, unrelated development regression, conflicting inputs and offline isolation tests. Keep npm-only scope explicit. Consider extracting the Audit change from #116 only if independently rebuilt and verified on #115. |
| [#118](https://github.com/zazzcode/zazzles/pull/118) `d97bcb93` | Three checks passed. Contains the real batch controller, driver, fixtures and ledger. Application benchmark remains pending per draft. | **Keep as an experimental draft.** Reuse behind an optional adapter. Do not claim completion or merge it solely for the rebuild. Require its AC5 experiment or separately approved scope and review of a smaller deliverable. |

For #118, [the solve-loop contract](https://github.com/zazzcode/zazzles/blob/d97bcb930d7e25e0e09e6abcad1aef9dd72d87ba/.zazz/specifications/agent/remediation-improvements/01b-solve-loop.md)
requires a paired comparison with equivalent starting conditions, at most half the
baseline time, at least equal clearance, no additional check failures, zero false clears
and a repeat with the ledger. The five field runs are not that controlled benchmark.
The base rebuild must continue to work without this optional acceleration.

## Retire duplicate specifications after preserving their requirements

The six upper branches have seven Markdown files in total. Their immediate diffs contain
no product code. Their CI summaries showed cancelled check/test jobs and a failed
aggregate result. The sampled #119 result log confirmed cancellation. This is insufficient
evidence of a code regression. The reason to retire the drafts is duplicate ownership.

| PR and observed head | Preserve in the new series | Recommendation |
|---|---|---|
| [#119](https://github.com/zazzcode/zazzles/pull/119) `4bb596d2` | Composer precision, aliases, predicates, abandonment, override proof, output limits and tool identity in 03, 04, 10 and 11 | Close as superseded after mapping A2.1–A2.5. Retain its Audit-specific work independently. |
| [#120](https://github.com/zazzcode/zazzles/pull/120) `571b4cb1` | Deterministic native requests, trusted recipe qualification and runtime binding in 03, 04 and 11 | Close after mapping A3.1–A3.3. |
| [#121](https://github.com/zazzcode/zazzles/pull/121) `9942ddcc` | Composer platform and plugin behavior, protected manifest bytes, image and architecture checks in 03, 04, 08 and 11 | Close after mapping A4.1–A4.4. |
| [#122](https://github.com/zazzcode/zazzles/pull/122) `b7e58c58` | Residual work orders, exact head review, intermediate holds and grouped delivery in 01, 05–08 and 12 | Close after mapping A5.1–A5.5. |
| [#123](https://github.com/zazzcode/zazzles/pull/123) `9c8c3f6e` | Interrupted work, pin changes, owned cleanup, fixture failures and deciding checks in 02, 05 and 06 | Close after mapping A6.1–A6.4. |
| [#124](https://github.com/zazzcode/zazzles/pull/124) `415aeeb9` | Hosted outcome classification, feed drift, unattended install and series inventory in 07, 09 and 12 | Close after mapping A7.1–A7.3 and replacing the stack index. |

**Before closing:** verify the [24 mapped criteria](acceptance.md#existing-draft-requirements)
against the exact diffs. Confirm that no new implementation commits or unresolved review
requirements have appeared. Preserve the original texts by retaining the immutable tip
and branches until the replacement is durably available on the remote. Publish a reviewed
supersession reference with explicit authorization. Close from #124 down through #119.
Keep any branch whose criteria are missing or disputed. Do not delete branches as part
of this operation.

**Before merging:** verify each PR against its actual immediate parent, starting with
#115. After any lower merge, account for squash or rebase history, update the next base
deliberately, inspect the new diff and run fresh CI. A green check on the old parent
does not qualify a rewritten head. Only the authorized human integrates changes.

## Selected worktree base

The local branch `remediation-framework-redesign` starts at `stage` snapshot
`4863d1d3c7aa4f87507cdf45c86516147bc95c92` including #114. Its initial handoff
adds only the two planning directories and index references. **No PR merge is
needed to start.** Keep #115–118 available for selective reuse. Compare recovery
guidance at `bd6bdea4` and `619517b9` by content. Inspect old sources with
`git show <commit>:<path>`. Reimplement only the capabilities required by an
approved unit, recording provenance, tests and any deviations. Check for later
upstream integration before porting code to avoid duplicate implementations.

Do not automatically restack, merge or delete any branch.
