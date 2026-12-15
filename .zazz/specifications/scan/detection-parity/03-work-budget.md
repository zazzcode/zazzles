# 03 — Work budget

Branch `scan-work-budget`, base `scan-parity-table`. Wave 1, second. Pattern 11, and the work budget of the fix queue.
Parent: [plan](README.md) · [shared contract](contract.md)

## 1. Capability

Every handler is analyzed within a fixed amount of counted work, in all three languages. A long or unusual handler gives the same
records as today, or a record with a visible limit. It never makes a scan run for minutes.

## 2. Why

A handler with 40 independent `if` statements that extend one string does not finish in two minutes in Python and PHP
([pattern 11](01-patterns.md#11-work-that-doubles)). That is an ordinary search page. Every later specification follows more code, so each would
make this worse. The last JavaScript fix needed a new design because its first version took exponential time.

## 3. Required reading

[Shared contract §2](contract.md#2-performance) · [testing §6](../../../standards/testing.md#6-concurrency) ·
[following a function called through its module](../js-module-member-calls.md), change log entries on time. Code:
`langpy/values.go:11-84`, `langpy/join.go`, `langpy/flow.go:156-209`, `langpy/calls.go:229-322`; `langphp/values.go:170-345`,
`langphp/control.go:23-96`, `langphp/calls.go:727-873`; `langjs/flow.go:916-973,1042-1351`, `langjs/conditional_flow.go:36-140,291-352`,
`langjs/helper_flow.go:14-197`; `langjs/package_origin.go:41-45` (a step limit that works today).

## 4. Behavior

### 4.1 Values do not grow by joining

- Joining or combining two values keeps equal gaps, evidence items, escapes, binding controls and SQL writes **once**, in the order of
  first appearance. Equal means the same kind, detail and position for a gap and the same kind and position for evidence.
- A value holds at most 64 different gaps and 128 different evidence items, in all three languages. The last gap says `gap_limit`, as JavaScript
  does today. A value that reached a limit is never clean: it keeps `unknown`.
- Dependency rules stay as they are, including the existing limit of 64.
- Evidence that a rule needs by role, such as the binding of a sink or a guard, is never dropped by the limit. Such a list
  is kept apart or comes first; the implementer lists the roles in the pull request.

### 4.2 One counter for each entry

`parse.WorkBudget` (new, `scan/internal/parse/work_budget.go`), shared by the flows of the three languages:

| Method | Meaning |
| --- | --- |
| `Spend(n int) bool` | Count `n` steps. False once the budget is used up |
| `Exhausted() bool` | Ask without spending |
| `Steps() int` | For tests and for the developer output |

- One step: a syntax node evaluated, a statement walked, a field joined, a dependency or an evidence item copied.
- One budget belongs to one entry and invocation. It is created where the flow is created
  (`langjs/route_analysis.go:93-95` and the other `flow{…}` literals, `langpy/flow.go:127-128`, `langphp/entries.go:70`) and shared by clones, forks,
  branches, helpers and side walks.
- The existing limits for helper calls (24 in JavaScript and Python, 256 in PHP) stay in this change.

**When the budget is used up:** the current expression returns the broad fallback: its arguments' dependencies, `unknown`, and the gap
`work_limit`. No further helper, branch body or callback is entered. The remaining statements of the handler are still read once, each with
the environment at the stop, so that operations written directly in the handler still give a record. That last pass has its own
allowance of one step for each syntax node of the handler. The entry gets one `work_limit` gap. Records keep the gap; it blocks Protected as
today.

### 4.3 The number

The implementer measures the steps for each entry on all saved applications and reports median, 99th percentile and maximum for each
language. The budget is the larger of 200,000 and four times the maximum. If four times the maximum is above 2,000,000, stop and ask: the
cause is then a slow walk and not the size of the code. The value is one constant with the measured figures in its comment.

### 4.4 The slow helper calls in Python

Five helpers that call each other four times each take over 40 seconds in Python. The cause was not isolated. Profile it
first. Expected, not proven: the prepared helper plans evaluate arguments again at each level
(`langpy/summary_witness.go`). Fix it there if so. The budget alone is not an accepted answer, because it would drop records.

## 5. Design decisions

- **D-1. Steps, not seconds.** *Why:* the same source must give the same report on every machine. *Rejected:* a time limit.
- **D-2. Remove copies first, then limit.** *Why:* with equal items kept once, the search page is cheap, and no record changes.
- **D-3. One budget for the entry, not for the function.** *Why:* the cost appears across helpers. A limit for each function multiplies.

## 6. Cost

| Walk | Before | After |
| --- | --- | --- |
| *n* sequential `if` with one growing value | doubles with each *n* in Python and PHP | at most *n* joins of at most 64 + 64 + 128 items |
| Helper calls | calls to the power of depth, up to the call limit | the same, and at most the budget |
| Removing equal items | none | one map for each join |

## 7. Tests

| Test | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| 10, 20, 40 and 80 sequential `if` that extend the operand of a command | record with all sources up to the limit; steps grow at most 2.5 times for each doubling | same | same |
| 40 sequential `if` with nested `if`, and an else-if chain of 40 | same | `elif` | `elseif` |
| Five helpers, each calling the next 4 and 16 times | record kept | record kept | record kept |
| A handler over the budget with one direct command at its end | record with `work_limit`, not Protected | same | same |
| Two branches that carry the same gap and evidence | kept once | kept once | kept once |
| A guard and a sink binding on a value at the limit | still there | still there | still there |

Package tests: `work_budget_test.go` in `parse`, `work_test.go` in each language package. The race test covers a scan with the three languages
at once.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Step growth for the hostile inputs stays at or under 2.5 for each doubling, and no input exceeds the budget | Tests of section 7 |
| AC-2 | Each hostile input finishes in at most 2 seconds | Measured, in the pull request |
| AC-3 | No saved application reaches the budget. Steps are reported for each language | Offline comparison |
| AC-4 | No record is lost. Records differ only in repeated gaps and evidence that are now kept once | `recorddiff` |
| AC-5 | Requests whose text changes only by removed repetition are counted. If any judged request changes, section 9 applies | `recorddiff --requests` |
| AC-6 | Scan time of the largest saved application is not higher than before | Offline comparison |
| AC-7 | A record at a limit is never Protected | Tests with a stubbed judge |

## 9. Measurement

Changed requests, if there are any, are resent once, at most 150, with `gpt-6-luna`. Pass: no finding becomes Review or Protected beyond the
moves of the neutral control on 30 of them. If more than 150 change, keep the old order and repetition in the request projection
and remove copies only inside the flow.

## 10. Documents

[Python support](../../../../docs/scan/python-support.md) and [PHP support](../../../../docs/scan/php-support.md): the limits.
[Request size](../../../architecture/request-size-and-evidence-relevance.md): one line in its ledger when bytes moved. Scan speed in
[running scans](../../../../docs/scan/running-scans.md#scan-speed).

## 11. What stays specific, and why

Nothing. No framework or library is named.

## 12. Out of scope

Deeper helpers and naming what was not read: [04](04-visible-stops.md). A budget for the whole scan.

## 13. Change log

- 2026-12-15 · Drafted. Times measured with the scanner of `e888efd1`.
