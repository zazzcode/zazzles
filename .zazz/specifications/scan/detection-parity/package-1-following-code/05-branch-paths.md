# 05 Values through choice statements

Branch `scan-branch-paths`, base `scan-work-budget`. Package 1, wave 3, lane A. Pattern 1, and the recall part of Zazzles issue 168.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

A value set in an arm of `switch` or `match` reaches every place it reaches when the program runs: the rest of the arm, the next arm
when the program falls through, and the code after the statement. This holds in JavaScript, TypeScript, Python and PHP.

## 2. Why

A command built in one arm and run in the same arm gives no record in JavaScript. In Python the last arm overwrites the first. In PHP a
value is lost when it falls through ([pattern 1](../01-patterns.md#1-choice-statements)). Python and PHP say nothing about it.

## 3. Required reading

[Shared contract](../contract.md) · [03](03-work-budget.md) ·
[JavaScript conditional flow](../../../../../docs/scan/analysis/README.md#javascript-conditional-flow) · Zazzles issue 168. Code:
`langjs/flow.go:340-430` (`branches`), `langjs/conditional_flow.go:36-140,291-420` (the join to reuse),
`langjs/conditional_flow_test.go` (`TestSwitchAndLoopBodies`); `langpy/control.go:8-141`, `langpy/join.go`, `langpy/flow.go:156-197`;
`langphp/control.go:416-512`, `langphp/flow.go:102-280` (no case for `match_expression`; the default case combines all children),
`langphp/values.go:288-312`.

## 4. Behavior

### 4.1 One neutral meaning

A choice statement has a **subject**, ordered **arms** and an optional **default** at any place. Several labels may share one arm. The
walk lives in each language package, with the same steps:

1. Evaluate the subject once.
2. Walk the arms in source order. An arm starts from the state before the statement. If the arm before it can fall through, the arm
   starts from the join of that state and the end state of the arm before it.
3. An arm ends by `break`, by `return` or `throw`, by leaving the loop around it, or by reaching its end.
4. After the statement comes the join of: the state at each `break`; the end state of the last arm if it is reached; and the state
   before the statement. JavaScript (`langjs/flow.go:440`) and PHP (`langphp/control.go:450`) always join that state today, so it
   stays in the join, also with a default. Python leaves it out when a pattern that always matches exists, because today's walk
   keeps no such state either (each arm overwrites the last).
5. If no arm reaches the code after the statement, that code is still read with **today's state** for it, and the result of step 4 is
   added. A value that is wrong at run time is then kept, never lost ([contract, rule 1.2](../contract.md#1-invariants)).
6. All states join **once**, with the join that the language already uses for `if`.

| Point | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Statement | `switch` | `match` | `switch`, and `match` as an expression |
| Fallthrough | yes | does not exist | `switch` yes, `match` no |
| Always matches | `default` | `case _` and `case name` without a guard | `default` |
| Result value | none | none | `match`: the join of the arm values |
| Guard | none | `if` after the pattern, evaluated in the arm | none |
| Names bound by the pattern | none | see 4.2 | none |
| Scope | `let` and `const` of the block belong to the whole `switch` | function | function |
| `continue` inside | leaves to the loop | leaves to the loop | in `switch` it acts like `break` |

### 4.2 Names bound by a Python pattern

| Pattern | Binding |
| --- | --- |
| `name`, `pattern as name` | the subject |
| `{"key": name}` | the field `key` of the subject, read as `subject["key"]` is read |
| `{..., **rest}`, `[first, *rest]`, `(a, b)` | an element or the rest: all dependencies of the subject |
| `Class(attr=name)` | the attribute `attr` of the subject |
| `a \| b` | the join of the alternatives |
| A literal, a dotted name | nothing is bound |
| Anything else | every name in it gets all dependencies of the subject and the gap `python_pattern_unresolved` |

### 4.3 What does not change here

- The gap `unsupported_control_flow` and the evidence `control_statement` of JavaScript stay on the records that have them today. No
  arm condition is sent, so no request of an unchanged record changes.
- PHP keeps its arm conditions and `switchFeasible`. An arm that cannot be reached contributes nothing and passes nothing on.
- The tested value of a PHP `match` is wrongly part of the result today. This change only adds, so the false source stays here, and
  [11](11-fixed-choices.md) removes it.

### 4.4 When unsure

A jump that the walk does not understand, such as `break label` to an outer statement, counts as both leaving and reaching the code
after the statement, and leaves the gap of today. A syntax error inside keeps today's reading.

## 5. Cost and bounds

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Arms | each statement once | the entry budget (03) | fallback of 03 |
| Join after the statement | one join of at most 65 states | 64 arms with a state of their own | later arms are walked in one shared state that started before the statement; gap `choice_arm_limit` |
| Fallthrough | one join for each arm that falls through | as above | as above |

No walk goes over combinations of arms. Two statements in a row cost twice one statement. The arms are walked today too, so 05 spends
from today's tier of the budget. More requests for a typical application: 0 to 2, for records that did not exist.

## 6. Code places

`langjs/switch_flow.go` (new; `branches` hands `switch_statement` over), `langpy/match_flow.go` (new; a case in `stmt`),
`langphp/control.go` (`switchStatement`) and `langphp/match_flow.go` (new; a case in `evalNative`). A small shared type `parse.ArmEnd`
names how an arm ends.

## 7. Tests

Each row in three languages, and TypeScript once, with a command, SQL text and an output:

| Form | Case |
| --- | --- |
| Set and used in one arm; set in one arm and used after the statement; used only in another arm | vulnerable, vulnerable, no new record |
| Two labels share one arm (`case 'a': case 'b':`, `case "a" \| "b":`, `case 1, 2:`) | vulnerable |
| Falls through one arm, two arms, into the default, out of a default in the middle | vulnerable (JavaScript, PHP) |
| `break` before the value is used | no new record |
| An arm ends with `throw`, another with `return`; the value is used after the statement | vulnerable through the arm that continues |
| Every arm returns or throws, and code follows | the code after keeps today's records |
| No default and no match: the earlier value survives | vulnerable |
| The request only selects the arm; every arm sets a constant | no new source from the subject |
| An earlier request value, then every arm and the default set a constant | JavaScript and PHP: the earlier source is kept, as today |
| Same field in two arms, one with a request value | vulnerable, both fields kept |
| Nested `switch` in an `if` and in a loop; `continue` inside | vulnerable |
| `return` inside an arm of a helper: the helper's result joins all returns | vulnerable |
| Python: each pattern of 4.2, a guard that calls a command, `case name` as the last arm | vulnerable |
| PHP `match`: value in the result, a call inside an arm, `match(true)` | vulnerable |
| Conversion to a number in one arm only | unclear: the other path stays open |
| A selector that is not a literal label (`case f(x):`) | today's result plus the arm values, gap kept |
| 64 and 65 arms; 10, 20, 40 statements in a row; nesting of 8 | steps within the contract |

Regression: `TestSwitchAndLoopBodies` and the PHP `switch` tests keep their results.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Rows of pattern 1 have no `now` | `TestParity` |
| AC-2 | A request value that only selects an arm does not become a source of the result | Package tests |
| AC-3 | No record and no source is lost | Test with the change off and on, `recorddiff` |
| AC-4 | IDs and requests of records outside choice statements do not change | `recorddiff --requests` |
| AC-5 | The steps of section 7 stay within the contract | Step tests |
| AC-6 | The analysis guide no longer says that case bodies are skipped | Review |

## 9. Measurement

New records, and records whose sources grew: at most 30 requests, standard pass rule.

## 10. Documents

[Analysis guide](../../../../../docs/scan/analysis/README.md#javascript-conditional-flow): one table for choice statements in the
three languages. Python and PHP support pages.

## 11. What stays specific, and why

Nothing. The languages define everything here.

## 12. Out of scope

Evidence for each arm (the second half of issue 168, cut from this plan); comparing scans of two revisions (issue 151); which arm a
literal can reach in JavaScript and Python; loops ([06](06-functions-and-elements.md)).

## 13. Change log

- 2026-12-15 · Drafted. About 14 counted files.
- 2026-12-15 · Review 1: shared labels and `throw`; code after arms that all leave keeps today's result; base is 03.
- 2026-12-15 · Review 2: the state before the statement stays in the join in JavaScript and PHP.
