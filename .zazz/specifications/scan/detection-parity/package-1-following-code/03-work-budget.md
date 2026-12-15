# 03 Work budget

Branch `scan-work-budget`, base `scan-parity-table`. Package 1, wave 2. Pattern 11, and fix 1c of the queue.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

Every handler is analyzed within a fixed amount of counted work, in all three languages. A long or unusual handler gives the same
records as today, or a record with a visible limit. It never makes a scan run for minutes. Later specifications follow more code only
from what is left above a reserve, so they never cut what is read today.

## 2. Why

A handler with 40 separate `if` statements that extend one string does not finish in two minutes in Python and PHP
([pattern 11](../01-patterns.md#11-work-that-doubles)). That is an ordinary search page. Every later specification follows more code
and would make this worse. The last JavaScript fix needed a new design because its first version took exponential time.

## 3. Required reading

[Shared contract, section 2](../contract.md#2-performance) · [testing, section 6](../../../../standards/testing.md#6-concurrency) ·
[following a function called through its module](../../js-module-member-calls.md), change log entries on time. Code:
`langpy/values.go:11-84`, `langpy/join.go`, `langpy/flow.go:156-209`, `langpy/calls.go:225-250`; `langphp/values.go:170-345`,
`langphp/control.go:23-96`, `langphp/calls.go:727-873`; `langjs/flow.go:916-973,1042-1351`, `langjs/conditional_flow.go:36-140,291-352`,
`langjs/helper_flow.go:14-197`; `langjs/package_origin.go:41-45` (a step limit that works today).

## 4. Behavior

### 4.1 Values do not grow by joining

- Joining or combining two values keeps equal gaps, evidence items, escapes, binding controls and SQL writes **once**, in the order of
  first appearance. Equal means the same kind, detail and position for a gap, and the same kind and position for evidence.
- A value holds at most 64 different gaps and 128 different evidence items, in all three languages. The last gap says `gap_limit`, as
  JavaScript does today. A value that reached a limit is never clean: it keeps `unknown`.
- Dependency rules stay, including the limit of 64.
- Evidence that a rule needs by role, such as the binding of a sink or a guard, is never dropped by the limit. Such items are kept
  apart or first; the pull request lists the roles.

### 4.2 One counter for each entry, with two tiers

`parse.WorkBudget` (new, `scan/internal/parse/work_budget.go`), shared by the flows of the three languages:

| Method | Meaning |
| --- | --- |
| `Spend(n int) bool` | Count `n` steps of today's walk. False once the whole budget is used |
| `MayFollow() bool` | True while the steps used are below the budget minus the reserve. Every later specification calls it before it enters code that today's walk does not enter |
| `Steps() int` | For tests and the developer output |

- One step: a syntax node evaluated, a statement walked, a field joined, a dependency or evidence item copied.
- One budget belongs to one entry and invocation. It is created where the flow is created (`langjs/route_analysis.go:93-95` and the
  other `flow{...}` literals, `langpy/flow.go:127-128`, `langphp/entries.go:70`) and shared by clones, forks, branches, helpers and
  side walks.
- The reserve is half the budget. New following ([04](04-visible-stops.md), [06](06-functions-and-elements.md),
  [07](07-bindings-and-objects.md) and later) spends only while `MayFollow` is true. When it is false, the new code is not entered, the
  call keeps today's value, and from 04 on the entry gets an `unfollowed` stop with reason `work_limit`. So today's walk always keeps
  at least half the budget.
- The existing limits for helper calls (24 in JavaScript and Python, 256 in PHP) stay in this change.

### 4.3 When the whole budget is used up

This happens only for hostile code; AC-3 shows that no saved application comes near it.

- The current expression returns the broad fallback: its arguments' dependencies, `unknown`, and the gap `work_limit`.
- No further helper or callback is entered.
- The remaining statements of the handler are still read once, with the environment at the stop. The bodies of branches and loops are
  read too, but without joining states: a name assigned in a branch gets its old value combined with the new one (dependencies of both,
  `unknown`), not a field-by-field join. Operations written in the handler, also inside an `if`, still give a record.
- That last pass has its own allowance of one step for each syntax node of the handler.
- The entry gets one `work_limit` gap. Records keep it; it blocks Protected as today.

**Gap name.** Python and PHP already use `work_limit` for the helper limit (`langpy/calls.go:243`, `langphp/calls.go:757`), and the
families already treat it as a reading limit (for example `langphp/command.go:149`). 03 reuses that kind with a detail that names the
entry budget. JavaScript gets the same kind; its `helper_call_limit` stays where it is.

### 4.4 The number

The implementer measures the steps of each entry on all saved applications and reports median, 99th percentile and maximum for each
language. The budget is the larger of 200,000 and four times the maximum. If four times the maximum is above 2,000,000, stop and ask:
the cause is then a slow walk and not the size of the code. The value is one constant with the measured figures in its comment.

### 4.5 The slow helper calls in Python

Five helpers that call each other four times each take over 40 seconds in Python. The cause was not isolated. Profile it first.
Expected, not proven: the prepared helper plans evaluate arguments again at each level (`langpy/summary_witness.go`). Fix it there if
so. The budget alone is not an accepted answer, because it would drop records.

## 5. Design decisions

- **D-1. Steps, not seconds.** *Why:* the same source must give the same report on every machine. *Rejected:* a time limit.
- **D-2. Remove copies first, then limit.** *Why:* with equal items kept once, the search page is cheap and no record changes.
- **D-3. One budget for the entry, not for the function.** *Why:* the cost appears across helpers. A limit for each function
  multiplies.
- **D-4. Two tiers.** *Why:* with one budget for everything, later following would use up the steps and cut records that today's walk
  gives later in the handler. *Rejected:* a separate budget for each later specification, which multiplies.

## 6. Cost

| Walk | Before | After |
| --- | --- | --- |
| *n* sequential `if` with one growing value | doubles with each *n* in Python and PHP | at most *n* joins of at most 64 + 64 + 128 items |
| Helper calls | calls to the power of depth, up to the call limit | the same, and at most the budget |
| Removing equal items | none | one map for each join |

Times in pattern 11 depend on the form of the code, more in PHP than elsewhere; the tests therefore use several forms.

## 7. Tests

| Test | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| 10, 20, 40 and 80 sequential `if` that extend the operand of a command | record with all sources up to the limit; steps grow at most 2.5 times for each doubling | same | same |
| 40 sequential `if` with nested `if`; an else-if chain of 40; 40 `if` that each assign a field | same | `elif` | `elseif` |
| Five helpers, each calling the next 4 and 16 times | record kept | record kept | record kept |
| A handler over the whole budget with one direct command at its end and one inside an `if` after the stop | both records, with `work_limit`, not Protected | same | same |
| A test-only follower that spends past the reserve | `MayFollow` false; today's records later in the handler all present | same | same |
| Two branches that carry the same gap and evidence | kept once | kept once | kept once |
| A guard and a sink binding on a value at the limit | still there | still there | still there |

Package tests: `work_budget_test.go` in `parse`, `work_test.go` in each language package. The race test covers a scan with the three
languages at once.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Step growth for the hostile inputs at or under 2.5 for each doubling; no input exceeds the budget | Tests of section 7 |
| AC-2 | Each hostile input finishes in at most 2 seconds | Measured, in the pull request |
| AC-3 | The largest entry of every saved application uses less than half the budget. Steps reported for each language | Offline comparison |
| AC-4 | No record is lost. Records differ only in repeated gaps and evidence that are now kept once | `recorddiff` |
| AC-5 | Requests whose text changes only by removed repetition are counted. If any judged request changes, section 9 applies | `recorddiff --requests` |
| AC-6 | Scan time of the largest saved application is not higher than before | Offline comparison |
| AC-7 | A record at a limit is never Protected | Tests with a stubbed judge |
| AC-8 | With `MayFollow` false, records of today's walk are equal to those with a budget that never ends | Section 7, test-only follower |

## 9. Measurement

Changed requests, if any, are sent once: at most 100, including a neutral control on 20. Pass: no finding becomes Review or Protected
beyond the moves of the neutral control. If more than 100 change, keep the old order and repetition in the request projection and
remove copies only inside the flow; then no request changes.

## 10. Documents

[Python support](../../../../../docs/scan/python-support.md) and [PHP support](../../../../../docs/scan/php-support.md): the limits.
[Request size](../../../../architecture/request-size-and-evidence-relevance.md): one line in its ledger when bytes moved. Scan speed in
[running scans](../../../../../docs/scan/running-scans.md#scan-speed).

## 11. What stays specific, and why

Nothing. No framework or library is named.

## 12. Out of scope

Deeper helpers and naming what was not read: [04](04-visible-stops.md). A budget for the whole scan.

## 13. Change log

- 2026-12-15 · Drafted. Times measured with the scanner of `e888efd1`.
- 2026-12-15 · Review 1: two tiers with a reserve; branch bodies read after the stop; `work_limit` reused.
