# 11 A value picked from a fixed list

Branch `scan-fixed-choices`, base `scan-helper-results`. Package 1, wave 5. Pattern 29.
Parent: [package 1](README.md) · [shared contract](../contract.md)

It builds on the element rules of [06](06-functions-and-elements.md) and the shapes of [08](08-standard-operations.md).

## 1. Capability

When the request only selects one of the values that the code lists, the selected value is not request data. The same rule holds for a lookup, a search, a filter and a conditional, in three languages.

## 2. Why

`[s for s in ("a", "b") if s == x][0]` makes the request the file name. One such selection gave 64 false sources in one application. Lookups by key are right today; searches and membership tests are not
([pattern 29](../01-patterns.md#29-a-value-picked-from-a-fixed-list)).

## 3. Behavior

One neutral rule: **a value is fixed when every place it can come from is a literal of the source that no request can change.** The scanner proves where the value comes from and not what the condition means.

A **literal list** here is a list, tuple, set or array literal whose items are literals, or a name with exactly one such definition. A text literal is never a list: `x in "abc"` and `"abc".includes(x)` test for a part of the text, so the value can be any part of it.

| Form | Result |
| --- | --- |
| Lookup in a literal table; element of a literal list by index | an item of the list (today) |
| `find`, `filter(...)[0]`, `next(x for x in LIST if …)`, a comprehension over a literal list whose result is the element, `array_filter`, `array_search` followed by the lookup | an item of the list, whatever the condition is |
| `LIST.includes(x) ? x : 'a'`, `x if x in LIST else "a"`, `in_array($x, LIST, true) ? $x : 'a'`, and the same as an `if` that leaves | on the arm where the test holds: an item of the list |
| `in_array` without the strict flag, a comparison after a conversion, a test of another value | nothing proven: today's result |
| A list that code outside the statement can change, a list with a request value in it, a spread of unknown values | nothing proven |
| A membership test against a text literal (`x in "abc"`, `"abc".includes(x)`, `strpos`) | nothing proven |

- The proof reads the list from its one definition. A name that is reassigned, or a list that is passed to an unread function, proves nothing.
- A list of at most 256 items is read. The result is a constant with its alternatives: up to 64 are kept by name; a list of 65 to 256
  items gives a constant with the alternatives "one of N listed literals". The selecting value is saved as `selected_by`, not as a
  source; it is not sent.
- The gap `python_comprehension_unresolved` goes from a comprehension whose result this rule proves; any other comprehension keeps it.
- A membership test as a guard uses the guard kinds that the families have (`finite_allowlist` for a path). Go lists the guard and the model judges it, as today.
- An existing proof in Python (`langpy/finite_selection.go`) and the PHP tests (`langphp/guards.go`) are the base. JavaScript gets the same.

The tested value of a PHP `match` also stops being a source of the result here (today the default case of `evalNative`, `langphp/flow.go:274`, combines all children): the language defines that only the arm values are returned.

This is a **precision step**, one of the exceptions of [contract, rule 1.2](../contract.md#1-invariants), and the only specification in package 1 that takes sources away. It needs the owner's approval (decision 1 of [package 1](README.md#decisions-for-the-owner)). It acts in the first walk. It is allowed because the whole way was read: the list, the selection and the result. Anything unread on that way keeps the source.

## 4. Cost

Each proof reads one list of at most 256 items and one condition, once. Above that nothing is proven.

## 5. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Every row of the table in three languages, with a safe form and a twin where one literal is replaced by a request value |
| AC-2 | Records that lose a source: each one is read by a second person from the source of a fixture that has the same form. The lead explains each on the saved applications |
| AC-3 | No known vulnerable record is lost or becomes Protected |
| AC-4 | Mutated lists, loose comparisons, aliases and text literals keep the source |

AC-1, AC-3 and AC-4 are package tests; AC-3 also uses `recorddiff` on all saved applications.

## 6. Measurement

Records that lose a source need no request when they lose their record entirely; the lead lists them. Records that change: at most 60 requests. Pass: the standard pass rule, and every vulnerable twin of AC-1 stays a finding or Review.

## 7. What stays specific, and why

Nothing.

## 8. Change log

- 2026-12-15 · Drafted. About 18 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
