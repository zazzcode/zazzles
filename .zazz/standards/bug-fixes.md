---
last_updated_at: 2026-12-27
---

# Zazzles bug fixes

Use this standard when taking, resuming, reproducing, fixing, reviewing or closing a Zazzles
bug, including a regression found during another repair. Start before changing code or
opening a PR. The lead owns the issue record, the author owns reproducible evidence and
the reviewer checks both. Only Code Scan tracing bugs need the language comparison below.
This standard governs Zazzles development. It is separate from the standards installed in
target applications.

## Define the contract

For a narrow bug the linked issue MAY serve as the
[implementation contract](agent-execution.md#authorization-and-delivery)
when it names observed and expected behavior, a reproduction or diagnostic evidence, pass
criteria, required proof and regression coverage. The lead MUST fill missing details before
implementation and resolve any product or architecture decision in the governing contract.
Include the [issue evidence](agent-execution.md#evidence-for-bugs-and-simple-tasks).
For a complex repair that exceeds the issue, link a standalone specification or the
relevant initiative specifications [before continuing](spec-hygiene.md#where-the-contract-lives).
Repository standards and issue checkpoints still apply.

For a code fix the author MUST preserve [existing tests](testing.md#protect-existing-tests-during-a-repair)
and show the new regression fails on the original and passes on the fix. A proposed exception
needs its own draft and the [test change alert](pr-process.md#test-change-alert).
The repair MUST link that decision. Approval of the repair alone never permits a test edit.

## Issue checkpoints

The lead MUST read the issue and prior comments, then post comments on the GitHub issue as work progresses.
Keep private data and raw logs out of the public record.

1. At the start or resumption, record the base, reproduction or investigation plan and scope.
2. At a change of approach, failed attempt, question or blocker, record what was tried, the
   observed result, what remains and the next check. Link related defects and the draft.
3. Before Ready, link the PR and reviewed head, summarize the fix and test results, link any
   [test decision](testing.md#protect-existing-tests-during-a-repair) and the
   [reader comparison](#compare-tracing-defects-across-readers) when applicable.
   The reviewer MUST be able to verify the investigation and evidence from the PR and issue.
4. After the owner merges, verify the merged revision, PR link and issue state. Record the
   outcome and close as completed only when the full issue is resolved and closure is authorized.
   Keep partial work open with a linked next step. A closing keyword alone is not evidence of closure.

## Count attempts separately from reviews

For each bug, allow **three implementation attempts** by default, including the initial fix.
An attempt is a distinct proposed fix evaluated against the reproduction and controls.
A test rerun, diagnostic probe or independent review alone does not consume one. After two
unsuccessful attempts the lead MUST reassess the failed assumption and explain the third
approach. When the same gap repeats, change the approach or narrow the claim without losing
required behavior. An unmet criterion or regression still blocks Ready.

After three unsuccessful attempts, the lead MUST leave the PR in draft, post the attempts,
remaining reproducer, results, risk and next approach to the issue, then continue independent
work. Further attempts require owner direction. The [independent review limits](pr-process.md#review-passes-run-in-series)
apply separately. A review can verify the third fix without consuming another attempt.
A limit, hold or unresolved finding cannot waive a required pass.

## Review evidence

Missing required evidence or an unauthorized test change is a blocking `[rock]`. The author
MUST correct it before Ready. A later reconstruction MUST identify itself and any missing facts.
These checkpoints follow the owner's bug review direction.

### Desired ✅

The [issue handoff](https://github.com/zazzcode/zazzles/issues/784#issuecomment-8120979502) shows
the tests, the remaining failures and where to resume. For a completed repair the issue records the first failure, why a second approach kept the missing input and which
cases passed on the reviewed head. A reviewer can replay the comparison.

## Compare tracing defects across readers

For each static application security testing (SAST) tracing fix the author MUST state the failure without language
syntax. Which input, operation, protection or limit changes or disappears? The author MUST
reproduce it and pair it with a working control, then compare the equivalent operation in every
supported reader. A shared reader still needs each applicable language exercised.

Use the [scan design rule](scan-design.md#one-rule-for-every-language). For each language the PR MUST name
the tested revision, command or named test, and observed evidence. Compare source and sink, dependencies, context, protection and gaps as applicable.
A reader without the operation needs a concrete reason. An untested applicable reader MUST
be identified as unverified and blocks Ready. Offline evidence says nothing about a paid verdict.

The author MUST explain whether a shared rule can consume the same facts from multiple readers.
Shared code SHOULD operate on proven facts. Syntax, binding and evaluation order belong to the
reader that can establish them.

Apply the [three-attempt rule](#count-attempts-separately-from-reviews) separately to each confirmed related
defect. The author MUST link an issue for each unresolved defect in another reader. The
handoff MUST include revision, minimal inputs, expected and actual evidence, working control,
code locations, attempts and their results, remaining risk and the next check. A regression or unmet criterion in this PR still blocks it.

### Desired ✅

[Template placement](https://github.com/zazzcode/zazzles/issues/784) depends on what an earlier
field writes. JS and TS use EJS and Handlebars. [PHP](https://github.com/zazzcode/zazzles/issues/785)
uses Twig. Compare an emitted script opener with a literal opener and an escaped one. Share
tracking of emitted markup. Keep each engine's escape rules local. For [a Python closure](https://github.com/zazzcode/zazzles/issues/745),
compare rebinding after creation in JS and TS with PHP capture by value and by reference.
Keep Python's lookup timing local when the evidence shows different rules.
