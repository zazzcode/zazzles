# Scan review finding reduction 01 · A Review reason that does not contradict the saved answer

[Initiative](index.md) · [Plan](implementation-plan.md#pull-requests) ·
[Rule](#the-rule) · [Records](#the-records-of-the-baseline) · [Acceptance](#6-acceptance-criteria) ·
[Tests](#7-test-strategy) · [Open questions](#10-open-questions)

**Branch:** `review-reduction-01-render-reason`, stacked on the plan's branch `scan-issues-350-429`, in the assigned worktree.
**Review shape:** one draft PR against its parent `scan-issues-350-429`. When the plan is merged, its base becomes `stage`.
One text rule in one function needs no split.
**Order:** first in the plan's order. **Project and deliverable owner:** the project owner.
**Prerequisite:** the owner's start ([decisions](implementation-plan.md#decisions-for-the-owner)). The draft opens when the review passes of the
[plan's PR](implementation-plan.md#pull-requests) have ended, and it merges after that PR.
**Run log:** `.zazz/ephemeral/scan-review-finding-reduction-run-log.md`, section 01. No other tracker.
**Drafted:** 2026-12-28
**State:** built on its branch on 2026-12-28, in review.

## 0. Capability

### Why we need this

In `vuln-symfony`, the record of `templates/user/index.html.twig:8` is in Review. Its report text reads:

> Decision XSS exposure: vulnerable. Scanner policy: The model answered that the page makes the request value safe;
> the scanner did not verify it.

The first sentence says vulnerable and the second says safe. Both are true: the model answered two questions and
the answers do not agree. The record does not say so, and a reader who sees only the reason can take the page for
safe. The judged [baseline](implementation-plan.md#the-baseline-and-the-measure) has 12 such records.

### What changes

When the answer about the output and the answer about the exposure disagree, the reason of the Review record names
both and says that they do not fit together. The blocking gap that repeats the reason says the same. Only this text
changes.

### What stays wrong

The 12 records stay in Review. This work does not find out which answer is right, ask again or prevent the
disagreement. It adds no Vulnerable or Protected result.

### The rule

`settleRenderOutput` in [render_output.go](../../../../scan/internal/judge/render_output.go) sets the reason and
appends the gap `render_output_unresolved` with the same text. The text comes from `outputDetail`, which reads the
answer to `resolve_render_output` and does not read the other answers. The rule adds one condition there:

| `resolve_render_output` | `xss_exposure` | Text |
| --- | --- | --- |
| `made_safe`, `cleaned_before`, `not_written` | `vulnerable` | **New:** "The model answered that *A*, and also that the output is vulnerable to XSS; the two answers do not fit together" |
| The same three | `protected`, `unknown`, `not_applicable` | As today: "The model answered that *A*; the scanner did not verify it" |
| `cannot_tell`, or no answer | Any | As today: "It is not known what the page does with the request value" |
| `written_raw`, `escaped_not_enough` | Any | As today: the reason of the XSS policy stands and no gap is added |

*A* is the wording of today: "the page makes the request value safe", "a step before the page cleans the request
value" or "the page does not write the request value". As today, the reason ends with a full stop and the gap does not.

The text names no status. `applyFunctionOrigin` in [function_origin.go](../../../../scan/internal/judge/function_origin.go)
runs later. When nobody outside sets the values of the function, it makes the record Not applicable and puts its own
sentence before this reason. A clause such as "so the record stays in Review" would then be false.

### The records of the baseline

Counted on 2026-12-28 from `findings.json` of the [judged baseline](implementation-plan.md#the-baseline-and-the-measure).
28 records have a reason that starts with "The model answered that". 12 change and 16 keep their text. All 28 stay
`needs_evidence`.

| Sample | `made_safe` | of them `vulnerable` | `cleaned_before` | of them `vulnerable` | Text changes |
| --- | ---: | ---: | ---: | ---: | ---: |
| vuln-symfony | 15 | 8 | 0 | 0 | 8 |
| vuln-django-play-plus | 9 | 2 | 2 | 1 | 3 |
| vulnapp-python | 2 | 1 | 0 | 0 | 1 |
| **Total** | **26** | **11** | **2** | **1** | **12** |

No record of the baseline has `not_written`. The other five samples have none of the 28. The 12 that change:

| Sample | Output |
| --- | --- |
| vuln-symfony | `templates/user/index.html.twig` lines 8, 11, 12, 14, 64; `templates/user/edit.html.twig` lines 14, 16; `templates/blog/index.html.twig` line 21 |
| vuln-django-play-plus | `accounts/audit.py` line 79 (two records, `made_safe`); `accounts/templates/accounts/contact.html` line 6 (`cleaned_before`) |
| vulnapp-python | `portal/routers/pages.py` line 31 |

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), [design principles](../../../standards/design-principles.md) and
  [agent execution](../../../standards/agent-execution.md).
- The [plan](implementation-plan.md), "The baseline and the measure" and "The checkpoint of every deliverable".
- [How a status is decided](../../../architecture/decisions.md): "The policies", the part on
  `render_protection_unresolved`, and "What must not break".
- [Unread page output](../../scan/unread-page-output.md), rules 6 and 7. Rule 7 asks for "the answer in its reason" and still holds.
- [Testing](../../../standards/testing.md): "Protect existing tests during a repair" and sections 3 and 7.
- [Scan design](../../../standards/scan-design.md), [analyzers](../../../standards/analyzers.md) and
  [PR process](../../../standards/pr-process.md). Check the [standards index](../../../standards/index.yaml) again before coding.
- Code: `applyHandlerPolicy` in [policy.go](../../../../scan/internal/judge/policy.go), `applyXSSPolicy` in
  [xss.go](../../../../scan/internal/judge/xss.go), and `judgePage` in
  [render_output_test.go](../../../../scan/internal/judge/render_output_test.go). `document_operation.go` in the same
  package already words a disagreement as "the two answers do not fit together".

## 2. Invariants

1. For the same record and answers, `finding_status`, `protection`, the kinds, places and order of `blocking_gaps`,
   the saved answers and the resolutions are the same before and after.
2. No request, question, answer choice, protocol version, saved field or schema changes.
3. `outputDetail` gives the reason and the detail of the gap `render_output_unresolved` the same text. A later step
   can put a sentence before the reason.
4. The rule reads two answers. It reads no language, framework, template engine or file name.
5. The new text names no status, because a later step can change it.

## 3. Scope

| Path | Change | Reason |
| --- | --- | --- |
| `scan/internal/judge/render_output.go` | Modified | The condition in `outputDetail` |
| `scan/internal/judge/render_output_test.go` | Modified, one test added | The answer pairs. Existing tests stay unchanged |
| `.zazz/specifications/initiatives/scan-review-finding-reduction/01-render-reason.md` | Modified | Evidence and change log |
| `.zazz/specifications/initiatives/scan-review-finding-reduction/index.md`, `.zazz/specifications/index.md` | Modified | State of the slice |

Five counted files at most, two of them code. Any other file stops the work.

**Consumers of the text, checked on `fb85dfe7b`. None has to change.**

| Consumer | What it does with the text |
| --- | --- |
| `scan/internal/report/findings.go`, `scoped_guidance.go`, `p5_explain.go` | Copy the reason and the gap detail into `use_protection`, the recommended actions and `blocking_evidence`. HTML and SARIF show those copies, so they follow |
| The scanner's reader of saved reports and the Agent (`agent/internal/codescan`) | Match only other reasons, such as "Not reachable from outside". They do not match this text, so old reports stay readable |
| `internal/scanmeaning` | Does not hold this text |
| Existing tests | `page_value_test.go` looks for "the page" in the reason, which the new text contains. No Go test holds the full sentence |
| [Interpreting results](../../../../docs/scan/interpreting-results.md) | Already lists "The answers contradict each other or the source" as a reason for Review |
| `docs/samples/` | Saved output of older scans. It keeps the old text until the refresh ([the plan's decision on the published sample reports](implementation-plan.md#decisions-for-the-owner)) |

**Out of scope**

- Any status change, and any new or repeated question.
- The two baseline records with `cannot_tell` beside `vulnerable`. "It is not known what the page does" does not claim safety.
- The one record with `written_raw` beside `protected`. Its reason comes from the XSS policy and does not say that the page is safe.
- The texts of `valueMissing` in `page_value.go`, which answer another question: does the value arrive? No baseline
  record has one of its "The model answered" texts.
- Disagreements between answers of the family itself, for example `vulnerable` beside `xss_all_paths_protected=yes`.

## 4. Decisions

**D-1 · The rule covers all three answers, not only `made_safe`.** Each names a reason why the
output is not shown to be unsafe, so each disagrees with `vulnerable`. One condition covers them. A rule for `made_safe` alone would need
an exception and leave the record at `contact.html` line 6 wrong.

**D-2 · Only `vulnerable` is a disagreement.** `protected` agrees with the three answers. `unknown` takes no side.
`not_applicable` says that there is no rendering claim, which does not say that the output is unsafe.

**D-3 · The text is changed where it is made.** `outputDetail` feeds the reason and the gap, and every report copies
those. A repair in the reports would need the same rule in several places and leave the saved record wrong.

**D-4 · No version changes.** No request or answer changes, and no reader reads this text as a value.

**The [five questions](../../../standards/design-principles.md#before-you-build-five-questions).**

1. Pattern: a reason reports one of two saved answers that contradict each other.
2. Rule: D-1 with D-2. The cases are a Twig output, a Django template and a Python response, in three samples.
3. It holds in every language, because it reads answers only. `scan/internal/judge` owns it. No language-specific
   conditional is added.
4. Simplest version: one condition on `xss_exposure`. Less than that leaves a contradiction.
5. How it fails: a new safe answer without its wording gives "It is not known what the page does". That claims nothing
   false. The status does not depend on the text.

## 5. Agent implementation rules

- Follow [authorization and delivery](../../../standards/agent-execution.md#authorization-and-delivery) and
  [delegated agents](../../../standards/agent-execution.md#delegated-agents). One implementer is enough. The reviewer and
  the agent that fixes findings are each a different agent from the author. Every agent has an explicit, visible model.
- Commit and push to the feature branch only. A person merges.
- Run commands from the repository root. Make no paid model call for this slice.
- **Stop and ask the owner** when a status or gap kind differs, an existing test needs an edit, a file outside
  section 3 is needed, or the baseline check in AC4 gives other records than the 12 listed.

## 6. Acceptance criteria

- **AC1 · The disagreement is named.** For each of `made_safe`, `cleaned_before` and `not_written` beside
  `xss_exposure=vulnerable`, the reason is the new text of [the rule](#the-rule) with the wording of that answer, and
  the status is `needs_evidence`. When the origin answer `operator` closes such a record, the status is
  `not_applicable` and the reason is the closing sentence followed by the same text, with no word about Review.
  Verified by `TestOutputReasonNamesADisagreement`.
- **AC2 · Every other pair keeps its text.** The same three answers beside `protected`, `unknown` and `not_applicable`,
  and `cannot_tell` and no answer beside `vulnerable`, give exactly the text of today. Verified by the same test.
- **AC3 · The gap says the same.** In every case of the test there is one gap `render_output_unresolved`, and its detail
  with a full stop is the reason. In the closed case it is the part after the closing sentence. Verified by the same test.
- **AC4 · The baseline moves as listed.** With the saved answers of the 28 records, the text changes for the
  [12 listed records](#the-records-of-the-baseline) and for no other, and 0 records change status, protection or gap
  kinds. Verified by the [check on saved answers](#check-on-saved-answers).
- **AC5 · Nothing moves offline.** Steps 1 to 3 of the
  [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable) show no difference on the eight samples,
  because this text exists only in judged records.
- **AC6 · The gates pass.** `gofmt -l scan` prints nothing. `go vet ./...` and `go test ./...` pass with every
  existing test unchanged.
- **AC7 · The scope is clean.** `git diff <parent>...HEAD --stat` lists only files of section 3. The parent is
  `scan-issues-350-429`, or `stage` once the plan is merged there. The files are counted against the same parent.

## 7. Test strategy

**One new table test**, `TestOutputReasonNamesADisagreement`, in `scan/internal/judge/render_output_test.go`. It uses the
existing helpers `unreadPage` and `judgePage`, so it runs the whole policy and not only `outputDetail`. The
expected texts are written out in the table. The 15 cases are:

- the three answers beside each of the four values of `xss_exposure` (12);
- `cannot_tell` and no answer beside `vulnerable` (2);
- `made_safe` beside `vulnerable` with the origin answer `operator` (1). It takes the function entry of the existing
  helper `functionUse` and calls `applyPolicy`, because `judgePage` sets no origin answer.

The four cases that expect the new text MUST fail on the base for their text, and the other 11 MUST pass there.

**Not tested again.** `TestUnreadPageAnswers` holds the statuses and the gap for each answer. `TestPageValueAnswers`
holds the records of one value. One language is enough here: the function receives no language.

### Check on saved answers

The baseline saved no request traces, and an offline scan has no answers. A second paid scan would mix this change
with the model's variation. So the policy runs again on the saved answers, at no cost, with a temporary test of the
package `judge`. The test stays outside the checkout: `go test -overlay <file.json>` maps it into `scan/internal/judge`.

1. Read `uses[]` of each judged `findings.json`. Take each record whose reason starts with "The model answered that".
2. Clear its status, protection, reason and blocking gaps. Keep its answers, resolutions and evidence omissions.
   Call `applyPolicy`.
3. **On the base**, status, protection, gaps and reason must equal the saved ones for all 28. A record that differs
   cannot be measured this way, because a field it needs is not saved. Report it. Do not count it as passed.
4. On the branch, compare again and list each record by id with its old and new text. Put the counts by sample in the PR.

The contract review of 2026-12-28 ran this check on `fb85dfe7b`. The base gave the saved status, protection, gaps and
reason for 28 of 28. The rule changed exactly the 12 listed records. The implementer runs it again on the real change.

This slice needs no judged scan ([the plan's checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable)). A later judged checkpoint shows
the text in a full report. Its answers can differ from the baseline, so its counts are no pass mark for this slice.

## 8. Execution sequence

1. Verify the checkout, the branch and the standards index. Record the answers to section 10 in the run log.
2. Add the test. Run `go test ./scan/internal/judge -run TestOutputReasonNamesADisagreement -count=1`. Expect the four
   cases with the new text to fail and the other 11 to pass. Run step 3 of the check on saved answers.
3. Change `outputDetail`. The shape, with names free to change:

   ```go
   // outputDetail names an answer about the output that is not unsafe, and says so when the
   // answer about the exposure contradicts it.
   func outputDetail(a *analysis.Assessment) string {
       said := "" // the clause of made_safe, cleaned_before or not_written
       // ... the existing loop and switch set it ...
       switch {
       case said == "":
           return "It is not known what the page does with the request value"
       case a.Answers["xss_exposure"] == "vulnerable":
           return "The model answered that " + said + ", and also that the output is vulnerable to XSS; the two answers do not fit together"
       }
       return "The model answered that " + said + "; the scanner did not verify it"
   }
   ```

4. Run the test, `go test ./scan/internal/judge ./scan/internal/report -count=1`, then the gates of AC6.
5. Run step 4 of the check on saved answers and the offline comparison of AC5.
6. Update the state in both indexes, open the draft PR and start the
   [review-fix loop](../../../../.agents/skills/pr-review-fix-loop/SKILL.md).

## 9. Definition of done

- [x] The open question is answered and logged.
- [x] AC1 to AC7 pass, with commands and results in the PR.
- [x] The PR lists the 12 records with old and new text, and says that all 12 stay in Review.
- [x] The temporary test was never in the checkout.
- [x] A fresh agent that did not write the change has verified each criterion.

## 10. Open questions

**Answered on 2026-12-28.** The answer is in the row named below.

1. **May the rule cover `cleaned_before` and `not_written` as well as `made_safe`?** It then changes 12 records. A rule
   for `made_safe` alone changes 11 and leaves `contact.html` line 6 of vuln-django-play-plus as it is. Recommended:
   yes (D-1). The owner answers it as [the plan's decision on the scope of 01](implementation-plan.md#decisions-for-the-owner).

## 11. Run log

Use section 01 of the shared run log named above. Record the answer to section 10, the red and green test runs, the
result of the check on saved answers, deviations and review findings.

## 12. Implementation prompt

```text
Implement .zazz/specifications/initiatives/scan-review-finding-reduction/01-render-reason.md on branch
review-reduction-01-render-reason, stacked on scan-issues-350-429, in the assigned worktree. Read AGENTS.md,
.zazz/standards/design-principles.md, .zazz/standards/agent-execution.md, the contract and section 01 of its run log
first. Do not start while its open question has no answer from the owner. Write the test first and show it failing
on the base. Change text only. Make no paid model call and edit no existing test. Stop on any condition of section 5.
Finish with a draft PR against scan-issues-350-429, or against stage once the plan is merged, that gives the evidence
for AC1 to AC7. Do not merge.
```

## 13. Implementation and review change log

### 2026-12-28 — Contract review

**Source.** A fresh agent (model: opus) that did not write the contract. A third agent (model: opus) made the corrections.

| Severity | Finding | Change |
| --- | --- | --- |
| Blocking | The new text ended with "so the record stays in Review". That is false when `applyFunctionOrigin` closes the record later | Clause removed. Invariant 5 and one test case added; AC1 and AC3 cover the closed record |
| Should fix | The refresh of the samples had a stale decision number | Named by its subject: [the published sample reports](implementation-plan.md#decisions-for-the-owner) |
| Minor | The open question compared itself with an older plan, and the plan had no row for it | Reworded, with a link to the plan's decision table |
| Minor | The temporary test was written into the shared checkout | It runs from outside with `go test -overlay` |

**Evidence.** The corrected rule and the 15 cases ran through `-overlay`. On the base, the four cases with the new text
failed and 11 passed. With the rule, all 15 passed, 12 of the 28 saved records changed their text, and none changed
its status, its protection or its number of gaps.

**2026-12-28.** Aligned with the reworked plan: release timing removed, plan references updated (routine edit, Sonnet).

**2026-12-28.** The base is the plan's branch and not `stage`, in the header, AC7 and the prompt (pass 1 of PR 901, Opus).

**2026-12-28.** The header and section 10 link to the owner's answers and do not repeat them (pass 4 of PR 901, Opus).

### 2026-12-28 — Implementation

**Source.** The implementer (model: opus). The rule, the criteria and the tests did not change.

| Criterion | Evidence |
| --- | --- |
| AC1 to AC3 | `TestOutputReasonNamesADisagreement`: on the base the four cases with the new text failed and 11 passed. With the rule all 15 pass |
| AC4 | Replay with `-overlay`: the base gave the saved result for 28 of 28. With the rule the 12 listed records changed their text. No status, protection or gap kind changed. The other 966 judged records gave the same result on the base and on the branch |
| AC5 | The offline reports of the eight samples are equal byte for byte. So are the digests of all requests that can be built for their 1,930 records (95 have none) |
| AC6 | `gofmt -l scan` prints nothing and `go vet ./...` passes. In `go test ./...` only `TestManyFunctions` in `scan/internal/langjs` failed, on its time limit under load. The full run passed in pass 1 of the PR |
| AC7 | `git diff scan-issues-350-429...HEAD --stat` lists the five files of section 3, after the plan's branch was merged in. Counted against the same parent: 5 files |
