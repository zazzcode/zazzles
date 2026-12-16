# 06 Elements of collections, and functions as values

Three pull requests. **06a** `scan-loop-elements`, base `scan-handler-registration` (after 05 and 13a), package 1, wave 3, lane A:
section 4.1. **06b** `scan-function-values`, base `scan-visible-stops`, wave 4: sections 4.2, 4.3, 4.4 and 4.6. **06c**
`scan-callback-producers`, base `scan-function-values`, wave 4: section 4.5. Patterns 3 and 2, and the callback part of Zazzles
issue 224. Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

The element of a loop or a comprehension carries what the collection carries (06a). Code inside a function is read wherever the
function is written: in place as an argument, declared in the handler, held in a variable, or passed by name into another function. Its
parameters get the values the caller gives them, as far as the language says what those are (06b).

## 2. Why

In all three languages a command inside an array callback disappears without a word. In JavaScript a write of a record in any `.then`
disappears too ([patterns 2 and 3](../01-patterns.md#2-functions-as-values)). This is ordinary code and the largest loss in the flow.

## 3. Required reading

[Shared contract](../contract.md) · [03](03-work-budget.md), [04](04-visible-stops.md) (06b) · Zazzles issue 224 ·
[following a function called through its module](../../js-module-member-calls.md), behavior 4 to 6 and the reviews in its change log.
Code: `langjs/flow.go:209-245,785-791,1055-1080,1468-1517`, `langjs/helper_flow.go:36-197`, `langjs/xss_storage.go:147`,
`langjs/xss_server_output.go:163`, `langjs/query_shape.go:280`, `langjs/authorization.go:66-110`, `langjs/mass_assignment.go`,
`langjs/exposure.go:78-97`; `langpy/control.go:55-84`, `langpy/calls.go:163-190,222-322`, `langpy/values.go:210-236`,
`langpy/flow.go:16-21`; `langphp/calls.go:14-60,738-873`, `langphp/control.go:321-397`.

## 4. Behavior

### 4.1 Elements (06a)

- The name of `for (const x of v)`, of a Python `for x in v` and of a comprehension gets the element of `v`: the dependencies of `v`,
  and, if `v` is a literal list, the join of its items. `for (k in v)` gives the key names. `Object.entries(v)`, `v.items()` and
  `enumerate(v)` give pairs of key or index and element when the loop takes them apart.
- The body of a loop is read as today: once, with the loop gap, joined with the state before it. A value that a later round gives to an
  earlier statement is found by a second reading when, and only when, the body assigns a name that it read before. Never more than two
  readings. The second reading is new following: it runs only inside a followed region of [03](03-work-budget.md), while the allowance lasts; otherwise today's
  single reading stands.
- Comprehension: bind first, then the conditions, then the result expression. The gap `python_comprehension_unresolved` stays until
  [11](11-fixed-choices.md) reads its conditions.
- Records that exist today can gain sources here, because a loop name that had no value now has one. They keep every source and gap
  they had. The pull request lists them, and they are judged (section 9).

### 4.2 A function is a value (06b)

- A value can carry a **callable**: the function's position, its module and the environment where it was written. Python has this
  (`pythonBoundCallable`); JavaScript and PHP get the same.
- It is created by an inline function, a function declared in the handler, a name that stands for one function of the project, and in
  PHP also by `'name'`, `[$object, 'method']`, `Class::method(...)` and a closure in a variable.
- It moves as other values do: through assignment, as an argument, as a field, and through a join. A join of two callables keeps up to
  eight; a call then enters each one.
- A callable is never a source. Passing it does not make a value cleaner.
- **Outer variables** are read when the function runs. The captured environment is the state at the place of writing joined with the
  state at the end of the function that declares them. A variable that is never reassigned needs no join.
- Entering a callable body is new following: only while the allowance of 03 lasts; otherwise a stop `function_value` or `work_limit`.

### 4.3 Calling it

| Who calls | What the parameters get |
| --- | --- |
| Code that the scanner reads: `go(x)`, or `fn(v)` where `fn` is a parameter that holds the callable | the actual arguments, as for any helper |
| A function that the **language** defines as calling its argument (4.4) | what the language gives it |
| Anybody else: a package function, an event emitter, an unresolved call | every parameter gets the dependencies of all other arguments and of the receiver, with `unknown`; the body is read once; its records carry the gap `callback_caller_unknown` |

The third row is the general rule, and it needs no list. It keeps a command in the callback of a library that nobody modeled. Its
records are never Protected, because how the function is called was not read.

### 4.4 What the language defines

One neutral table in `parse`, and one binding in each language:

| Meaning | JavaScript | Python | PHP |
| --- | --- | --- | --- |
| Called with one element of the collection | `forEach map filter find findIndex findLast some every flatMap`, `Array.from(x, f)` | `map`, `filter`, `key=` of `sorted`, `min`, `max` | `array_map`, `array_filter`, `array_walk`, `iterator_apply` |
| Called with two elements | `sort`, `toSorted` | `functools.cmp_to_key` | `usort`, `uasort`, `uksort` |
| Called with the result so far and one element | `reduce`, `reduceRight` | `functools.reduce` | `array_reduce` |
| Called with a settled value | `then`, `catch`, `finally`, `new Promise(f)` | does not exist as a call; `await` is read today | does not exist |
| Called later with nothing of its own | `setTimeout`, `setInterval`, `setImmediate`, `process.nextTick`, `queueMicrotask` | `threading.Thread(target=...)` (exists), `Timer` | `register_shutdown_function` |
| Called with the arguments that follow it | `f.call`, `f.apply`, `f.bind` | `functools.partial` | `call_user_func`, `call_user_func_array` |

- A name that the project shadows or reassigns, or a method called on a value known not to be an array, falls back to the third row of
  4.3.
- A method such as `.map` on a receiver of unknown type counts as the array method when the argument is a function. A wrong guess only
  gives the element the receiver's dependencies, which the fallback does as well.
- **Result of the call** stays what it is today, with its gap. Only what happens inside the function is added. If the function returns
  a source that today's value does not hold, such as an outer variable, that source is added. What `map`, `filter`, `find` and `reduce`
  really return is [08](08-standard-operations.md); whether a test inside `filter` limits the result is [11](11-fixed-choices.md).
- The settled value of `then` is the awaited value of its receiver, with today's rules for `await`. If the receiver is unknown, the gap
  `async_result_unresolved` stays.

### 4.5 The families that walk syntax (06c)

Some JavaScript producers look only at calls written directly in the handler (`langjs/authorization.go:88-91`). The flow keeps the list
of functions it entered for an entry, with the position that led there. The producers of authorization, mass assignment, exposure and
enumeration look at the handler and at these functions. A value that such a producer needs, such as the selector, comes from the
parameters as the flow bound them. Where the producer cannot connect them, it records with `unknown` and a gap, never with a guess.
A guard that such a producer finds inside a followed function is added only to new records; records of today keep their guards and
facts.

### 4.6 What must not happen

- No record of today changes its operand facts because a callback is read now. The additions are new records and new gaps. This was the
  cause of three reviews on the last JavaScript fix.
- A callback that only compares, such as `users.find(u => u.name === name)`, does not put `name` into the result. A source added there
  once turned a confirmed finding into Review.
- Reading a callback for its records and for its result is one walk. There is no evaluation of a copy whose records are thrown away.

## 5. Cost and bounds

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Second reading of a loop body (06a) | the body once more | 2 readings; the allowance | today's result |
| Body of a callable (06b) | its nodes, once for each call that enters it | the allowance, the helper call limit, depth 8; a callable is not entered while it runs | stop record `function_value` or `work_limit` with the operations behind it |
| Joined callables | one walk each | 8 | the first 8 by position; stop record |
| Captured environment | one copy of the names the function uses | names used in the body | none |

Nested callbacks multiply only through the number of calls that enter them, which is under the call limit. Hostile test: callbacks
nested 2, 4 and 8 deep, each with 4 calls. More requests for a typical application: 0 to 10, for records that did not exist. The pull
request gives the count for each application.

## 6. Code places

06a: `langjs/flow.go` (loops), `langpy/control.go`, `langpy/values.go` (comprehension). 06b: `parse/callable_contract.go` (new: the
neutral table), `langjs/callable_value.go`, `langjs/callback_flow.go` (new; `flow.go` hands over); `langpy/callable_value.go` (new),
`calls.go`, `control.go`, `values.go`; `langphp/callable_value.go` (new), `calls.go`, `control.go`. The continuation code in
`langjs/flow.go:1468-1517` moves into the new file. 06c: `langjs/authorization.go`, `mass_assignment.go`, `exposure.go`,
`enumeration.go`, and the list of entered functions in `langjs/flow.go`.

## 7. Tests

For JavaScript, Python and PHP, with command, SQL text, file read, output and a record write, unless a form does not exist:

| Form | Pull request | Case |
| --- | --- | --- |
| Loop over a literal list, over a request list, over entries; comprehension with a condition, nested comprehension | 06a | safe, vulnerable |
| A loop body that reads a name it assigns later; the same with the allowance used up | 06a | vulnerable; today's result |
| Inline function with expression body and with block body; a named function; a function in a variable; a function declared after its use | 06b | vulnerable |
| Element parameter taken apart, index parameter, nested callbacks, callback in a callback that uses the outer element | 06b | vulnerable |
| A captured variable, reassigned after the function was written, and before | 06b | vulnerable, and the safe twin with a constant |
| A function passed to a project function that calls it once, twice, with another value, and never | 06b | vulnerable; never called: no record, a stop record |
| A function passed to an invented package | 06b | record with `callback_caller_unknown`, Review |
| `then` chain of three; `new Promise` with a callback API inside; an event handler inside a `then` | 06b | vulnerable (JavaScript); does not exist in the others |
| A command in a timer with a request value; a record write in a `.then` | 06b | vulnerable |
| Shadowed `map`, reassigned callback, recursion through a callback, a decorator around the callback | 06b | today's result or the fallback, with its gap |
| A lookup by comparison | 06b | the compared value is not in the result |
| Steps for 2, 4, 8 nested callbacks, for 10, 20, 40 callbacks in a row, and for 10 nested loops | both | within the contract |

Issue 224, inline callbacks: expression and block bodies, destructured and index parameters, nested callbacks, and imported or
reassigned callbacks that keep their limit. These criteria are rows of this table.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | 06a: rows of pattern 3 have no `now`. 06b: rows of pattern 2 have no `now` | `TestParity` |
| AC-2 | No record is lost. 06a: a record that gained sources keeps all earlier sources and gaps, and each one is listed. 06b: operand facts of existing records are equal | Test with the change off and on, `recorddiff` |
| AC-3 | Records of a callback with an unknown caller are never Protected | Judge test with stubbed answers |
| AC-4 | 06c: the four producers of 4.5 find an operation inside a followed callback and leave one outside it alone; guards of records of today are unchanged | Package tests, `recorddiff` |
| AC-5 | Steps, times and sizes of the [contract](../contract.md#2-performance) hold; the allowance of 03 is not used up on any saved application | Step tests, offline comparison |
| AC-6 | The inline callback criteria of issue 224 are met and marked in the pull request | Review |

## 9. Measurement

06a: new records and records whose sources grew, at most 30 requests. 06b: new records, at most 35 requests. 06c: new records, at
most 15 requests. Each with the standard pass rule. Records that leave Review because a callback was read are measured with the before and after run of
[08](08-standard-operations.md), since issue 224 asks for one measurement of both parts.

## 10. Documents

[Analysis guide](../../../../../docs/scan/analysis/README.md): which functions are read and who calls them. Python and PHP support
pages: loops and comprehensions are no longer unread.

## 11. What stays specific, and why

Nothing of a framework or library. The table of 4.4 holds functions of the languages. An unknown caller is the third row of 4.3. The
handling of Mongoose query callbacks (`modelCallback`) is removed if the general rule gives the same records, and stays otherwise, with
the reason in the register.

## 12. Out of scope

Class instances and their methods ([07](07-bindings-and-objects.md)); generators and `async` iterators beyond today; whether a test
inside a callback protects ([11](11-fixed-choices.md)).

## 13. Size

06a about 14 counted files, 06b about 18, 06c about 12.

## 14. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Review 1: split into 06a (elements) and 06b (functions); grown records listed and judged; new reading spends from the
  reserve.
- 2026-12-15 · Review 2: 4.5 split into 06c; 06a after 13a, because both edit `langpy/values.go`.
