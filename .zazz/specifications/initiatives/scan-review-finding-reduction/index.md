# Scan review finding reduction

[Specification history](../../index.md#scan-review-finding-reduction) · Code Scan · Started 2026-12-28

**State:** planned on 2026-12-28. Deliverables 1 to 4 are started, and 1 to 3 are built. Nothing is merged. The
[table below](#specifications) has the state of each. The [implementation plan](implementation-plan.md)
orders the work by correct verdicts and by how sure each is. 05 is specified and
reviewed: the review advises against its full form. The small form is recommended, and the contract now specifies it.
Contracts 02, 03 and 04 are an alternative route that the plan does not recommend. The
[decisions of the owner](implementation-plan.md#decisions-for-the-owner) say what is answered. Each other step waits for them.
**Branch:** `scan-issues-350-429`, from `stage` at `fb85dfe7b`, holds the plan and the contracts.
**Owner:** the project owner.

## What it is

The owner's goal for Code Scan (2026-12-28): "we need less 'review' and more vulnerable or protected". A wrong
Protected or a wrong Confirmed is worse than a Review, so every record that leaves Review must be right.

On the eight sample applications, 1,128 of 1,930 records are in Review, at 915 places in the code. 787 records at 473
places have a verdict: Vulnerable, Exposed, Poor practice or Protected. For example, one line of Juice Shop logs a
configured webhook address and has 43 Review records, although the owner has decided that it is a Poor practice.

The initiative does three things, in this order:

- **Give the results with the best evidence.** Five deliverables repair a reason text, a regression and a reader gap, and
  apply two rules. Together they are expected to take verdicts from 787 to 842 records, but only from 473 to 477 places.
  All 55 new verdicts are Poor practice, and 43 of them are one line. Two records also go from Poor practice back to
  Vulnerable.
- **Measure where more verdicts could come from.** 215 judged records (179 places) were held back, and at most 131 field
  records are tested by the code itself. A label study and a paid probe say whether a rule or a question can decide them.
- **Say honestly what was not asked.** For 746 records Code Scan has no question today. The report should say so, without
  calling them safe.

## Scope

| In | Out |
|---|---|
| Records held in Review by a rule, a policy or a missing question | Names of libraries and functions: [Declared Facts](../../../proposals/unread-code-facts.md), a sibling initiative. Its plan and first contracts are on `stage` ([PR #894](https://github.com/zazzcode/zazzles/pull/894)) |
| The reason text of a record that stays in Review | The Twig placement cost on `vuln-symfony`: [issue 864](https://github.com/zazzcode/zazzles/issues/864), PHP reader work. The plan only tracks its [14 results](implementation-plan.md#results-that-differ-from-the-saved-reports) and does not expect them back |
| Results that the saved reports had and a scanner defect lost | Weaknesses that have no record today, such as the [two defects](implementation-plan.md#two-defects-that-this-work-found) that this work found |
| The measure in records and places against the [baseline of 2026-12-28](implementation-plan.md#the-baseline-and-the-measure) | One record per sink and source: [issue 330](https://github.com/zazzcode/zazzles/issues/330). The plan says [where it touches this work](implementation-plan.md#how-it-relates-to-other-work) |
| How records without a question are shown | A change of the six columns of [issue 350](https://github.com/zazzcode/zazzles/issues/350), unless the owner chooses a full form of 05 |

## Specifications

**The work in its order.** The [plan](implementation-plan.md#the-deliverables) gives the measure and the proof of each.

| Order | Work | Contract | State |
|---:|---|---|---|
| 1 | The reason text | [01](01-render-reason.md), below | Built. [PR #912](https://github.com/zazzcode/zazzles/pull/912) is Ready, not merged |
| 2 | The lost SQL definition | [Issue 896](https://github.com/zazzcode/zazzles/issues/896), under the bug process. Ordered here | Built. [PR #918](https://github.com/zazzcode/zazzles/pull/918) is a draft. The [paid twins](implementation-plan.md#paid-parts) of its point 7 are in the [decisions of the owner](implementation-plan.md#decisions-for-the-owner) |
| 3 | [The Python log repair, and test lines in a request](implementation-plan.md#the-python-log-repair-and-test-lines-in-a-request) | [Issue 905](https://github.com/zazzcode/zazzles/issues/905) and [issue 906](https://github.com/zazzcode/zazzles/issues/906), under the bug process | Built. Two drafts: [PR #927](https://github.com/zazzcode/zazzles/pull/927) for issue 905 and [PR #932](https://github.com/zazzcode/zazzles/pull/932) for issue 906 |
| 4 | A logged configured address | [350 L](../../report-shared-code-middleware/350-log-configured-address.md), in its own directory. Ordered here | Decided by the owner on 2026-12-21, started. The time of L.11 is in the [decisions of the owner](implementation-plan.md#decisions-for-the-owner). To be brought in line before it is built |
| 5 | [Mass assignment without a sensitive field](implementation-plan.md#mass-assignment-without-a-sensitive-field) | Outline | Needs the owner's decision |
| Beside | [Label study](implementation-plan.md#a-label-study-then-rules-only-where-it-passes) | Outline | Needs the pass marks |
| 6 | [Validation probe](implementation-plan.md#the-validation-probe) | Outline | Waits for the proposal |
| 7 | Records without a claim | [05](05-observed-records.md), below | Small form recommended |
| Tracked | Who chooses an outbound address | [350 O](../../report-shared-code-middleware/350-outbound-destination.md), in its own directory | Not planned. It adds no verdict |

**Follow-up log defects, not deliverables of this plan:**
[issue 908](https://github.com/zazzcode/zazzles/issues/908) has the draft [PR #939](https://github.com/zazzcode/zazzles/pull/939).
[Issue 936](https://github.com/zazzcode/zazzles/issues/936) and [issue 937](https://github.com/zazzcode/zazzles/issues/937)
share the draft [PR #946](https://github.com/zazzcode/zazzles/pull/946).

**The contracts of this directory.**

| First recorded | Contract | Role | State |
|---|---|---|---|
| 2026-12-28 | [01 · A Review reason that does not contradict the saved answer](01-render-reason.md) | Recommended, first | Specified, reviewed, corrected. Built, see the table above |
| 2026-12-28 | [05 · A Review record says when it has no claim to assess](05-observed-records.md) | Small form recommended, after the work that gives verdicts | Specified, reviewed, reworked to the small form. Pass 1 of the pull request read the rework. Needs the owner's decision |
| 2026-12-28 | [02 · An outbound call to a fixed address is Not applicable](02-fixed-outbound-destination.md) | Alternative route, not recommended | Specified, reviewed, corrected. The corrected proof needs a fresh review |
| 2026-12-28 | [03 · A JSON response is not an XSS claim by itself](03-json-response.md) | Alternative route, after 02, not recommended | Specified, reviewed, corrected. The corrected proof needs a fresh review |
| 2026-12-28 | [04 · A parameter that the framework fills is not a request field](04-framework-parameters.md) | Alternative route, or a small correction of its own. Not recommended now | Specified, reviewed, corrected. The corrected rule needs a fresh review |

## Sources

- Issues [896](https://github.com/zazzcode/zazzles/issues/896) (a lost SQL definition),
  [429](https://github.com/zazzcode/zazzles/issues/429) (a question about field validation),
  [291](https://github.com/zazzcode/zazzles/issues/291) (records held back by a scanner blocker) and
  [330](https://github.com/zazzcode/zazzles/issues/330) (one record per sink and source).
- The judged baseline of 2026-12-28 at `stage` `fb85dfe7b`, with `gemini-decision-1`. Its numbers are in the
  [plan](implementation-plan.md#the-baseline-and-the-measure). The raw reports are outside every worktree, under
  `_test-findings/sample-baseline/run-20261228-stage-fb85dfe7b/`.
- Two earlier contracts with owner decisions of 2026-12-21, not built:
  [350 L](../../report-shared-code-middleware/350-log-configured-address.md) (43 log records) and
  [350 O](../../report-shared-code-middleware/350-outbound-destination.md) (outbound records).
- A proposal on input validation without a field policy, `.zazz/proposals/input-validation-without-field-policy.md`
  (unmerged, no PR yet, not finished). The validation probe waits for it.
