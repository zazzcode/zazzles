# 03 Work budget

Branch `scan-work-budget`, base `scan-parity-table`. Package 1, wave 2. Pattern 11, and fix 1c of the queue.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

Every handler is analyzed within a fixed amount of counted work, in all three languages. A long or unusual handler gives the same
records as today, or a record with a visible limit. It never makes a scan run for minutes. Later specifications follow more code only
from an allowance of their own, so they never cut what is read today.

## 2. Why

A handler with 40 separate `if` statements that extend one string does not finish in two minutes in Python and PHP
([pattern 11](../01-patterns.md#11-work-that-doubles)). That is an ordinary search page. Every later specification follows more code
and would make this worse. The last JavaScript fix needed a new design because its first version took exponential time.

## 3. Required reading

[Shared contract, section 2](../contract.md#2-performance) · [testing, section 6](../../../../standards/testing.md#6-concurrency) ·
[following a function called through its module](../../js-module-member-calls.md), change log entries on time. Code:
`langpy/values.go:11-84`, `langpy/join.go`, `langpy/guards.go:30-46`, `langpy/control.go:43-60,170-225`, `langpy/flow.go:156-209`, `langpy/calls.go:225-250`; `langphp/values.go:170-345`,
`langphp/control.go:23-96`, `langphp/calls.go:727-873`; `langjs/flow.go:916-973,1042-1351`, `langjs/conditional_flow.go:36-140,291-352`,
`langjs/helper_flow.go:14-197`; `langjs/package_origin.go:41-45` (a step limit that works today).

## 4. Behavior

### 4.1 Nothing grows by joining

Every list or map that a branch merge copies or joins keeps equal items **once**, in the order of first appearance, and each copied
item costs one step. Equal means the same kind, detail and position for a gap, and the same kind and position for evidence. These are
all the structures today (read on `origin/stage` at `85ba6329`):

| Language | Structure | Copied at | Joined at | Today | After 03 |
| --- | --- | --- | --- | --- | --- |
| Python | Flow: names, gaps, context, guards, imports | `clone`, `langpy/flow.go:156-175` | `merge`, `langpy/flow.go:176-196` | gaps kept once (`langpy/evidence_merge.go:8`); context not joined back; **guards appended whole for each branch** (`langpy/guards.go:43-46`), so they triple with every `if` | guards kept once for each source |
| Python | Value: dependencies, gaps, evidence, fields, returns | | `pyCombine`, `langpy/values.go:11-41`; `pyJoin`, `langpy/join.go:5-45` | dependencies kept once, at most 64; **gaps and evidence appended** (`values.go:31,37`); fields field by field, 8 levels | gaps and evidence kept once; at most 64 gaps and 128 evidence items |
| Python | Prefix states of a `try` body | `tryBlock`, `langpy/control.go:170-196` | `base.merge(prefixes...)`, `:196` | one clone for each statement of the body, then one join of all | the same, with the joins above |
| PHP | Flow: names, globals, gaps, context, constants | `clone`, `langphp/control.go:23-46` | `merge`, `langphp/control.go:48-95` | gaps kept once (`langphp/values.go:449`); context not joined back | unchanged |
| PHP | Value: dependencies, gaps, escapes, binding controls, evidence, SQL writes, literals, fields, properties | | `phpCombine`, `langphp/values.go:218-268`; `phpJoin`, `:290-312`; `phpJoinSide`, `:144` | dependencies kept once, at most 64; literals at most 16; **gaps, escapes, binding controls, evidence and SQL writes appended** (`:246-251`); fields of the first branch only (S5); properties field by field (`:270`) | all appended lists kept once; at most 64 gaps and 128 evidence items |
| JavaScript | Flow: names, context, gaps, heap writes | `fork`, `langjs/conditional_flow.go:157-167` | `conditional`, `:63-130` | gaps kept once by key (`:66-75`); context joined once (`joinArmContext`, `:170-198`); equal values not joined (`:124-128`) | unchanged |
| JavaScript | Value | | `joinConditionalValues`, `langjs/conditional_flow.go:291`; `combine`, `langjs/flow.go:924` | dependencies kept once; gaps kept once above 64 (`flow.go:916-973`); fields 8 levels | unchanged |

- A value holds at most 64 different gaps and 128 different evidence items, in all three languages. The last gap says `gap_limit`,
  as JavaScript does today. A value that reached a limit keeps `unknown`. `gap_limit` is added to the reading limits of every family
  that lists `work_limit`, so it blocks Protected.
- Dependency rules stay, including the limit of 64.
- Evidence that a rule needs by role, such as the binding of a sink or a guard, is never dropped by the limit. Such items are kept
  apart or first; the pull request lists the roles.

### 4.2 Two counters for each entry

`parse.WorkBudget` (new, `scan/internal/parse/work_budget.go`), shared by the flows of the three languages. It holds two counters:

| Method | Meaning |
| --- | --- |
| `Spend(n int) bool` | Count `n` steps. Outside a followed region it charges today's walk, which has the whole budget. Inside a followed region it charges the allowance. False when the counter it charges is used up |
| `Follow() (end func(), ok bool)` | Opens a followed region, if the allowance is not used up. Every later specification calls it before it enters code that today's walk does not enter, and calls `end` when it leaves |
| `Steps() (walk, followed int)` | For tests and the developer output |

- One step: a syntax node evaluated, a statement walked, a field joined, a dependency or evidence item copied.
- One budget belongs to one entry and invocation. It is created where the flow is created (`langjs/route_analysis.go:93-95` and the
  other `flow{...}` literals, `langpy/flow.go:127-128`, `langphp/entries.go:70`) and shared by clones, forks, branches, helpers and
  side walks.
- **Today's walk** charges the whole budget. **New following**, from every later specification together, charges one shared
  allowance of half the budget. When the allowance is used up inside a region, the region stops: the call keeps today's value and, from
  [04](04-visible-stops.md) on, the entry gets an `unfollowed` stop with reason `work_limit`. Today's walk then goes on with its own
  counter, so new following can never cut a record that today's walk gives.
- The existing limits for helper calls (24 in JavaScript and Python, 256 in PHP) stay in this change.

### 4.3 When the whole budget of today's walk is used up

This happens only for hostile code that today's walk itself cannot finish.

- The current expression returns the broad fallback: its arguments' dependencies, `unknown`, and the gap `work_limit`.
- No further helper or callback is entered. Records inside helpers called after this point are lost; the entry's `work_limit` gap
  says so. This is a named loss of [contract, rule 1.2](../contract.md#1-invariants).
- The remaining statements of the handler are still read once, with the environment at the stop. The bodies of branches and loops are
  read too, but without joining states: a name assigned in a branch gets its old value combined with the new one (dependencies of both,
  `unknown`). Operations written in the handler, also inside an `if`, still give a record.
- That last pass has its own allowance of one step for each syntax node of the handler.
- The entry gets one `work_limit` gap. Records keep it; it blocks Protected as today.

**Gap name.** Python and PHP already use `work_limit` for the helper limit (`langpy/calls.go:243`, `langphp/calls.go:757`), and the
families treat it as a reading limit (for example `langphp/command.go:149`). 03 reuses that kind with a detail that names the entry
budget. JavaScript gets the same kind; its `helper_call_limit` stays where it is.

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
- **D-4. One shared counter for new following, beside the counter of today's walk.** *Why:* with one budget for everything, later
  following would use up the steps and cut records that today's walk gives later in the handler. A reserve that is only checked before
  a region is entered does not help, because a region entered just below it can spend the rest. *Rejected:* one counter for each later
  specification, which multiplies.

## 6. Cost

### Measured today

Wall time of one offline scan, scanner built from `origin/stage` at `85ba6329`, one handler, *n* statements of the form in a row,
each extending the operand of a command (in the second row: unrelated statements after one unresolved call). A dash means the form does
not exist. More than 40 seconds was stopped.

| Form | Python 8 / 16 / 24 | PHP 8 / 16 / 24 | JavaScript 8 / 16 / 24 |
| --- | --- | --- | --- |
| `if` | 0.25 / 0.10 / 3.05 s | 0.02 / 0.02 / 0.03 s | 0.04 / 0.07 / 0.11 s |
| One unresolved call on the value, then unrelated `if` | 0.02 / 11.6 / over 40 s | 0.01 / 0.01 / 0.01 s | 0.02 / 0.02 / 0.02 s |
| `try` with `except` or `catch` | 0.07 / 11.1 / over 40 s | 0.01 / 0.02 / 1.98 s | 0.03 / 0.07 / 0.11 s |
| `switch` with `default` | - | 0.02 / 2.98 / over 40 s | 0.04 / 0.08 / 0.15 s |
| `match` (Python: not walked as a choice today, see 05) | 0.03 / 0.06 / 0.11 s | 0.01 / 0.02 / 0.02 s | - |
| Nested `if`, *n* deep | 0.02 / 0.04 / 0.08 s | 0.02 / 0.02 / 0.02 s | 0.02 / 0.05 / 0.08 s |
| `if` around a helper call | 0.06 / 0.30 / 36.3 s | 0.01 / 0.03 / 3.41 s | 0.04 / 0.10 / 0.15 s |
| Loop over a request list | 0.04 / 1.18 / over 40 s | 0.04 / 0.02 / 0.02 s | 0.03 / 0.05 / 0.07 s |

JavaScript is linear in every form. Python doubles or triples in five forms, PHP in three. The cause is the lists of section 4.1 that
are appended at each merge: Python guards and value gaps and evidence, PHP value gaps and evidence. The times depend on the form of
the code; pattern 11 used another `if` form and saw 7.4 seconds for Python at 24. A Python `match` is fast today only because it is not
walked as a choice; after [05](05-branch-paths.md) it joins like `switch`, so 05 has its own step tests.

### After 03

| Walk | Bound |
| --- | --- |
| *n* statements of any form above | at most *n* merges, each over lists of at most 64 gaps, 128 evidence items and the guards of each source once |
| Helper calls | calls to the power of depth, up to the call limit, and at most the budget |
| Removing equal items | one map for each merge |

## 7. Tests

Each row at three sizes; steps grow at most 2.5 times for each doubling, and the record keeps all sources up to the limits.

| Test | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| 10, 20, 40 and 80 sequential `if` that extend the operand of a command; 40 `if` with nested `if`; an else-if chain of 40; 40 `if` that each assign a field | yes | yes, with `elif` | yes, with `elseif` |
| One unresolved package call on the value, then 10, 20, 40 unrelated `if` | yes | yes | yes |
| 16 and 32 `try` with `except` or `catch` | yes | yes | yes |
| 16 and 32 `switch` with `default` | yes | does not exist | yes |
| 16 and 32 `if` around a helper call; 16 loops over a request list | yes | yes | yes |
| Five helpers, each calling the next 4 and 16 times | record kept | record kept | record kept |
| A handler over the whole budget with one direct command at its end and one inside an `if` after the stop | both records, with `work_limit`, not Protected | same | same |
| A test-only follower that opens a region, uses the whole allowance, then a direct command in the handler | the command's record equals the record with no follower | same | same |
| Two branches that carry the same gap, evidence and guard | kept once | kept once | kept once |
| A guard and a sink binding on a value at the limit | still there | still there | still there |

Package tests: `work_budget_test.go` in `parse`, `work_test.go` in each language package. The race test covers a scan with the three
languages at once.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Step growth for every form of section 7 at or under 2.5 for each doubling; no input exceeds the budget | Tests of section 7 |
| AC-2 | Each form of the measured table at 24 finishes in at most 2 seconds; the pull request repeats the table with the new times | Measured, in the pull request |
| AC-3 | Steps of every entry of all saved applications reported for each language; the budget constant cites them | Offline comparison, comment of the constant |
| AC-4 | No record is lost. Records differ only in repeated gaps and evidence that are now kept once | `recorddiff` |
| AC-5 | Requests whose text changes only by removed repetition are counted. If any judged request changes, section 9 applies | `recorddiff --requests` |
| AC-6 | Scan time of the largest saved application is not higher than before | Offline comparison |
| AC-7 | A record at a limit is never Protected | Tests with a stubbed judge |
| AC-8 | With the allowance used up by a test-only follower, records of today's walk are equal to those with a budget that never ends | Section 7, test-only follower |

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
- 2026-12-15 · Review 2: two counters instead of a reserve; every structure a merge copies or joins listed; guards; measured table.
