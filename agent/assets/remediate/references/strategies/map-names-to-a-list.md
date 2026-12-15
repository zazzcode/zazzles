# Map names to a fixed list

Strategy `map-names-to-a-list` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code chooses a name the code does not list: a field, column, table, collection, database,
sort order, projection or keyword. The caller can then read, sort by, write or create things the route never offered.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

Harmless inputs, against test data: the name of a field the route never returns, such as a password digest or a
token, used as the sort or projection. A changed order or a new field in the response shows the effect. Also the name
of another table or collection the application uses, and a name with a path separator such as `profile.secret`.

Protections that count: on every path the name comes from a list or table held in code, looked up as an own entry, or is
checked to equal one of its entries with the request stopped otherwise, or is a fixed prefix that only this route writes
plus the caller's value limited to letters, digits and a few safe separators. These do not count: quoting or escaping
the name, an identifier format or other filter of characters without the prefix, which still names any column, a
check that the name exists, a list of forbidden names, a type check alone, and a layer that only checks the name is a
column.

## Repair

- Hold the allowed names in code: a table from the request's word to the real name. Look the word up as an own entry
  of that table. An unknown word gets the route's default or a refusal, as sibling routes do.
- Build the table from every name the project itself sends, stores, documents or handles in a sibling route, so
  ordinary input keeps working. See [keep ordinary input working](../sources.md#keep-ordinary-input-working).
- Sort direction, projection and keywords get their own fixed tables. Mapping the field does not map the direction.
- A name the caller invents, such as the name of a new output: build it from a fixed prefix only this route writes,
  plus the caller's value limited to letters, digits and a few safe separators. Do not demand a format the project
  never stated.
- When the same statement also carries values, map the names first, then bind the values with
  [bind-values](bind-values.md). When the store evaluates the name as a field path inside an expression, map it here
  first, then keep every value literal with [remove-dynamic-code](remove-dynamic-code.md).
- Follow the indexed project standard; the starters are `query-binding.md` and `document-queries.md`.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- The name quoted as an identifier: no syntax is added, but a sort by the digest column still orders the rows by it,
  and the order reveals the hidden values one step at a time.
- A lookup that also finds names the table inherits rather than holds: an inherited name still passes.
- A list narrower than what callers already send: a page's ordinary sort by date is now refused. The repair broke
  ordinary behavior.
- A list of forbidden names: the next new column, or one the author forgot, still works.
- Characters filtered, or the name checked for existence: the name of a table or collection the application uses
  later still works.
- The sort field mapped, but the projection still read from the request: a projection naming the digest returns it.
- The name mapped, but the value next to it still placed in the statement text, or still evaluated: see
  [bind-values](bind-values.md) and [remove-dynamic-code](remove-dynamic-code.md).

## Find the intended limit

- Which names are offered: sort controls, column headers and filters of the pages, documented parameters, defaults,
  seeds and tests. A sibling route on the same data often holds the list already.
- Which fields the response should show: compare response shapes of sibling routes. A field they leave out is not a
  sort or projection choice either.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller: with a listed name,
  can a plain value still reach another owner's records?
- Sources that disagree or show nothing: take the narrowest set the project does show and set `needs_owner`. State
  which inputs you now refuse and the two or three plausible answers.

## Prove it

- Attack inputs: a hidden field as sort and projection, names the table inherits (see the language notes), the name
  of another table or collection, a name with a path separator, and an unlisted direction. Each shows the effect on
  the original code. After the repair each is refused or replaced by the default.
- Ordinary inputs: every name the project sends, one test for each distinct form, and the default when none is sent.
- Unaffected control: another owner's records stay out, and the response shape is unchanged for ordinary names.
- Prove each caller of the changed code on its own. A rescan says whether the record remains; it does not judge.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide. Where each layer takes names and what it does
with them: [JavaScript and TypeScript](data-layers-javascript.md), [Python](data-layers-python.md),
[PHP](data-layers-php.md).

**JavaScript and TypeScript.** Look up with `Object.hasOwn`. Trap: `table[word]` finds `constructor` and `__proto__`
on every plain object, so both pass a plain index lookup. Safe:

```js
const SORTS = { newest: "createdAt", title: "title" };
const word = String(req.query.sort ?? "newest");
const column = Object.hasOwn(SORTS, word) ? SORTS[word] : "createdAt";
```

**Python.** Look up in a dict literal with `.get`. Trap: `getattr(Model, word)` reaches any attribute of the class,
not only columns. Safe:

```python
SORTS = {"newest": "created_at", "title": "title"}
column = SORTS.get(request.args.get("sort", "newest"), "created_at")
```

**PHP.** Look up with `array_key_exists` on an array literal. Trap: query builders bind values, not column names; a
request-chosen sort column reaches the statement. Safe:

```php
<?php
$sorts = ['newest' => 'created_at', 'title' => 'title'];
$word = (string) ($_GET['sort'] ?? 'newest');
$column = array_key_exists($word, $sorts) ? $sorts[$word] : 'created_at';
```
