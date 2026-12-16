# 09 What a helper returns from code nobody models

Branch `scan-helper-results`, base `scan-standard-operations`. Package 1, wave 5. Pattern 9 (fix 1b of the queue, left out of the merged pull request 231).
Parent: [package 1](README.md) · [shared contract](../contract.md)

The merged form of behavior 6 in [following a function called through its module](../../js-module-member-calls.md) is the starting point. Read its last change log entry first.

## 1. Capability

When a helper returns something that came out of a call the scanner does not model, such as the rows of a query, the caller's value says so and keeps the sources that went into that call. An output of these
rows then has a record, at least in Review, however the helper is written or reached.

## 2. Why

Reached by a destructured name or in the same file, such a helper gives a value without any source. The page that prints the rows has no record. Three reviews rejected attempts to decide what such a result can contain.

## 3. Behavior

Marks are carried in the second walk of [03](03-work-budget.md); the first walk notes a helper whose result comes from an unmodeled
call. Code: JavaScript `langjs/flow.go:1351` (`unknown_call_result`), Python `langpy/calls.go:195-204` (`python_call_unresolved`, the
arguments combined), PHP `langphp/calls.go:356-364` (`php_call_unresolved`).

1. **Unknown result.** The result of a call that is neither modeled nor followed carries: the dependencies of its arguments and receiver, `unknown`, and the mark `unmodeled_result` with the position of the call. The mark is a fact about
   where the value comes from and not a claim that it is unsafe.
2. **The mark travels** like a dependency: through assignment, fields, joins, `await`, promises, returns and callbacks. A value holds at most 16 marks, then one mark "more".
3. **Helper return.** The marks of its returns, and the sources of the marked calls, travel beside it as a flat set and not with the structure of the arguments.
4. **Output of a marked value.** An output of a value that has a mark and no other source gives the record that a direct call gives today: origin `unmodeled_result`, Review, not sent to the model unless the family's evidence gate of today allows it.
5. **No narrowing.** No rule lists what a callback or an argument may contribute. The only results without a mark are values the scanner read completely: constants, modeled operations, effects of 08.
6. **Python and PHP**: first settle by test whether the loss exists. Python and PHP combine the arguments of an unknown call into its result, so the case is a call without request arguments, such as `cursor.fetchall()` in a helper of another module. The same three rules apply.

## 4. Cost

A mark is one position. No walk is added and no value is copied into another. The 24 result forms must cost less than 1.2 times the steps of the same forms without marks.

## 5. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | The 24 result forms of the earlier specification, reached through a module object, a destructured name, a default import and the same file, each give the output record. In Python and PHP the forms that exist there do too |
| AC-2 | A helper that returns a constant, a number conversion or a followed value gives no new record |
| AC-3 | A lookup by comparison keeps the facts that exist today, and a proven prototype write stays confirmed with a stubbed judge |
| AC-4 | No record is lost; new records are outputs of unmodeled results; at most 3% more records for each saved application, or each one explained |
| AC-5 | An invented database package in each language gives the output record |
| AC-6 | Steps as in section 4; the contract's limits hold |

Each criterion is a package test with the judge stubbed, except AC-4, which is `recorddiff` on all saved applications.

## 6. Measurement

None if the new records stay behind the evidence gate. If some are judged: at most 40 requests, standard pass rule.

## 7. What stays specific, and why

Nothing. The rule exists so that no database client has to be known.

## 8. Out of scope

Linking the rows to the statement that wrote them.

## 9. Change log

- 2026-12-15 · Drafted. About 16 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
