# 07a — Label a judgment incomplete on both sides correctly

Parent: [Remediation evidence](README.md). Corrects one reason code in
[07 revision comparison](../remediation-reporting/07-revision-comparison.md#matching-and-outcome-rules).
Standalone: no dependency on any other slice. Branch `agent-judgment-incomplete-label`, base `stage`.
Recommendation: **1.0.0 release** — a one-case change that makes a comparison reason literally true; no hold,
outcome, relation, history or verification behaviour changes.

## 1. Capability

`scan-compare` reports `judgment_incomplete_both` instead of `judgment_lost` for a matched claim when neither
capture has a complete judgment for its use. `judgment_lost` keeps its meaning for the remaining case: the candidate's
judgment is incomplete, or its follow-up is missing, while the original's judgment was complete.

## Problem

In `agent/internal/codescan/coverage_delta.go`, `compareClaimPolicy` ends with:

```go
switch {
case !after.complete, before.followUp && !after.followUp:
	add("judgment_lost")
case !before.complete, before.model == "", after.model == "", before.question == "", after.question == "",
	!before.requestKnown, !after.requestKnown:
	add("judgment_unrecorded")
case before.model != after.model || before.question != after.question:
	add("judgment_policy_changed")
}
```

`complete` is `completeComparisonJudgment` (`coverage_policy.go`): outcome `completed`, or `reused` with inherited
`completed`, with every primary path group and any follow-up completed. When the original use was skipped, not run,
failed or partial, and the candidate is too, the first case still fires and reports `judgment_lost`, although the
original had no complete judgment to lose.

## 2. Required reading

- Code: `agent/internal/codescan/coverage_delta.go` (`compareClaimPolicy`), `coverage_policy.go` (`ownJudgment`,
  `comparisonJudgment`, `completeComparisonJudgment`), `comparison_outcome.go` (`successorOutcome`: outcomes depend
  on whether any hold exists, not on its code), `comparison_coverage_test.go` (`TestComparisonCoverageLocal`, case
  "judgment lost to a cap").
- [Agent guide: compare two saved runs](../../../../docs/agent/code-scan-evidence.md#compare-two-saved-runs).
- Standards: [testing](../../../standards/testing.md), [docs hygiene](../../../standards/docs-hygiene.md),
  [PR process](../../../standards/pr-process.md).

## 3. Invariants

1. The switch adds at most one reason, as today. The set of rows with holds, every outcome, relation, basis, history
   and verification result is unchanged.
2. No other comparison reason changes. `scan-inspect`, `scan-locate` and `scan-verify` are untouched.

## 4. Contract

Insert a first case into the existing switch, so no second reason can be added:

```go
switch {
case !before.complete && !after.complete:
	add("judgment_incomplete_both")
case !after.complete, before.followUp && !after.followUp:
	add("judgment_lost")
// remaining cases unchanged
}
```

Agent guide, section "Compare two saved runs": add one row or sentence: "`judgment_incomplete_both`: neither capture
has a complete judgment for this use. Read each side's `judgments` row from `scan-inspect --evidence` for the outcome
and reason. `judgment_lost`: the original capture has a complete judgment for this use and the candidate does not, or
the candidate lacks the original's follow-up."

No published schema enumerates comparison reasons, and no code outside `comparison_coverage_test.go` reads the string
`judgment_lost`.

## 5. Scope and review shape

**Allowed directories:** `agent/internal/codescan/`, `docs/agent/`. One draft PR to `stage`.

| File | New or modified | Reason |
| --- | --- | --- |
| `agent/internal/codescan/coverage_delta.go` | modified | The new first case |
| `agent/internal/codescan/comparison_coverage_test.go` | modified | New rows in `TestComparisonCoverageLocal` |
| `docs/agent/code-scan-evidence.md` | modified | Meaning of both reasons |

**Non-goals.** Any other reason, hold or outcome; installed guidance (it names neither code).

**Risk.** An external script matching `judgment_lost` for the both-incomplete case sees the new code; the reason was
untrue there.

## 6. Decisions

**D-1. A new code rather than suppressing the reason.**
**Why.** An incomplete candidate judgment still prevents comparison credit; only the word "lost" was untrue.
**Rejected alternative.** Report `judgment_unrecorded`. Lost because that code already means missing model, question
or request digest records.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). A `[sonnet]` implementer may do
the whole slice; the lead reviews. Halt if any existing comparison test other than the new rows changes result.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Original complete, candidate skipped at a cap: `judgment_lost` (the existing row) | `TestComparisonCoverageLocal` |
| AC-2 | Original and candidate both skipped (in each capture, the judgment row whose `use_id` is the `/one` item's use edited to `outcome: skipped`, reason and gate as the existing row): `judgment_incomplete_both`, and not `judgment_lost` | `TestComparisonCoverageLocal` (new row) |
| AC-3 | Original partial (a primary path group `failed` on the `/one` item's judgment row in the original capture), candidate complete: `judgment_unrecorded`, unchanged from today | `TestComparisonCoverageLocal` (new row) |
| AC-4 | Every other comparison test passes unchanged | `go test ./agent/... -count=1` |

## 9. Test strategy

Table rows in the existing `TestComparisonCoverageLocal`. Its cases mutate only the candidate (`change`); add a
`changeBefore func(*boundCapture)` field to the case struct, applied to the original capture, and in both captures
edit the judgment row whose `use_id` is the `/one` item's use, not `Uses[0]`. No new fixture.

## 10. TDD entry point and execution sequence

First failing test: the AC-2 row. Then the one-line switch case, then the guide text.

## 11. Definition of done

- [ ] AC-1 to AC-4 verified; scope diff lists only §5 files; run-log section complete; independent `[opus]` review PASS.

## 12. Open questions

None.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "07a judgment label".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md and 07a-judgment-incomplete-label.md in
.zazz/specifications/scan/remediation-evidence/. Branch agent-judgment-incomplete-label from stage.
Add the AC-2 row to TestComparisonCoverageLocal, see it fail, add the first switch case, update the guide.
Run go test ./agent/... -count=1. Report an agent/role/model table if you start agents (explicit models).
Append evidence to .zazz/ephemeral/remediation-evidence-run-log.md. Prepare a draft PR to stage.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Split from the former 07 as a standalone slice. Renamed the code to
`judgment_incomplete_both` because an incomplete judgment can be a partial or failed one, not only an absent one.
Specified as the first case of the existing switch so one reason is added. The packet's judgment view moved to
[01](01-work-item-packet.md#45-judgment).

2026-12-14 · Confirmation review r2 · Invariant 1 restated for the switch; the test harness gains `changeBefore` and
edits the `/one` item's judgment row.

2026-12-14 · Implementation · Implemented on `agent-judgment-incomplete-label`, stacked on the current stack tip
(`remediate-triage-mongoose` over `agent-scan-packet`) instead of `stage`, as the lead directed; the change changes
code and guide text only in the §5 files. `TestComparisonCoverageLocal` gains `changeBefore`, an `absent` reason and the `oneJudgment` helper,
which edits the `/one` item's row in each capture. A case may leave `change` unset. The AC-2 row failed before the
switch case and passes after; the AC-3 row reports `judgment_unrecorded` before and after. The existing AC-1 row
is unchanged: the candidate capture has one judgment row, the `/one` item's. The guide text is a paragraph before the
recovery table in "Compare two saved runs".
