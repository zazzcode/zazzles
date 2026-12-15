# 11 — A value picked from a fixed list

Branch `scan-fixed-choices`, base `scan-helper-results`. Wave 3. Pattern 29.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter: it builds on the element rules of [06](06-functions-and-elements.md) and the shapes of [08](08-standard-operations.md).

## 1. Capability

When the request only selects one of the values that the code lists, the selected value is not request data. The same rule holds for a lookup, a search, a filter and a conditional, in three languages.

## 2. Why

`[s for s in ("a", "b") if s == x][0]` makes the request the file name. One such selection gave 64 false sources in one application. Lookups by key are right today; searches and membership tests are not
([pattern 29](01-patterns.md#29-a-value-picked-from-a-fixed-list)).

## 3. Behavior

One neutral rule: **a value is fixed when every place it can come from is a literal of the source that no request can change.** The scanner proves where the value comes from and not what the condition means.

| Form | Result |
| --- | --- |
| Lookup in a literal table; element of a literal list by index | an item of the list (today) |
| `find`, `filter(...)[0]`, `next(x for x in LIST if …)`, a comprehension over a literal list whose result is the element, `array_filter`, `array_search` followed by the lookup | an item of the list, whatever the condition is |
| `LIST.includes(x) ? x : 'a'`, `x if x in LIST else "a"`, `in_array($x, LIST, true) ? $x : 'a'`, and the same as an `if` that leaves | on the arm where the test holds: an item of the list |
| `in_array` without the strict flag, a comparison after a conversion, a test of another value | nothing proven: today's result |
| A list that code outside the statement can change, a list with a request value in it, a spread of unknown values | nothing proven |

- The proof reads the list from its one definition. A name that is reassigned, or a list that is passed to an unread function, proves nothing.
- The result is a constant with up to 64 alternatives. The selecting value is kept as `selected_by`, not as a source.
- A membership test as a guard uses the guard kinds that the families have (`finite_allowlist` for a path). Go lists the guard and the model judges it, as today.
- An existing proof in Python (`langpy/finite_selection.go`) and the PHP tests (`langphp/guards.go`) are the base. JavaScript gets the same.

The tested value of a PHP `match` also stops being a source of the result here (`langphp/flow.go:274`): the language defines that only the arm values are returned.

This is a **precision step** ([contract, rule 2](contract.md#1-invariants)) and the only specification that takes sources away. It is allowed because the whole way was read: the list, the selection and the result. Anything unread on that way keeps the source.

## 4. Cost

Each proof reads one list of at most 256 items and one condition, once. Above that nothing is proven.

## 5. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Every row of the table in three languages, with a safe form and a twin where one literal is replaced by a request value |
| AC-2 | Records that lose a source: each one is read by a second person from the source of a fixture that has the same form. The lead explains each on the saved applications |
| AC-3 | No known vulnerable record is lost or becomes Protected |
| AC-4 | Mutated lists, loose comparisons and aliases keep the source |

## 6. Measurement

Records that disappear need no request. Changed ones: at most 60, standard pass rule.

## 7. What stays specific, and why

Nothing.

## 8. Change log

- 2026-12-15 · Drafted. About 18 counted files.
