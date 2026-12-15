# Keep outside values out of evaluated code and expressions

Strategy `remove-dynamic-code` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code becomes code, a template, a database-side script, or an expression or field path that
the database evaluates. The caller can run its own logic on the server, read other fields, or change every match.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

Harmless inputs, in a test environment, chosen by what evaluates the value:

- Code: `7*7` where the route expects text; a quote and `+` that break out of a string in the code, such as `'+7*7+'`.
- Template source: `{{7*7}}`, `${7*7}` and `<%= 7*7 %>`. A `49` in the output shows the effect.
- Database-side script: a condition that is always true, such as `0 || true`, where a number belongs.
- Expression or field path: a string that begins with `$`, such as `$secret`, where a label belongs. Another field's
  value in the result shows the effect.

Protections that count: on every path the value is passed as data and never as evaluated text: a parameter or render
variable, the output of a parser that builds data only, a whole-value number conversion, with only the number used, an
entry of a list in code, or, inside a database expression, the store's literal wrapper. These do not count: quoting the
value inside code, a list of forbidden words, a sandbox or isolated context, escaping, truncation, stripping new lines,
a type annotation, a string type check inside an expression, and an equality operator inside an expression.

## Repair

- Code: remove the evaluation. Parse data with a parser that builds data only, then check the type and fields of the
  result: the parser accepts any shape, also an empty object or extra keys. Choose behavior with a table of functions
  held in code, looked up as an own entry. Do arithmetic in code on a parsed number.
- Template source: compile only templates held in code or project files. Pass outside values as render variables.
  Their output encoding is [encode-for-the-output](encode-for-the-output.md).
- Database-side script: express the condition with the store's query operators and the computation with its stages.
  No outside text reaches a server-side script operator.
- Expression or field path: wrap every outside value in the store's literal wrapper inside each expression, also after
  a type check. Map a request-chosen field name with [map-names-to-a-list](map-names-to-a-list.md) first, then wrap the
  values.
- If the project needs user-written formulas or templates as a feature, that is the owner's decision: `needs_owner`.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- The value placed inside a quoted string in the code: `'+7*7+'` still breaks out and runs.
- A list of forbidden words: the same object reached by joining two strings still works.
- A sandbox or isolated context: the value is still code, and an escape from the sandbox still reaches the server.
- A number conversion of part of the value, while the raw value is also placed: the raw part still runs.
- The value passed as a render variable in one place but still joined into template source in another: `{{7*7}}`
  still prints `49` on that path.
- A string type check before an expression: `$secret` is a string and still copies the hidden field.
- Evaluation removed, but an ordinary value still selects another owner's record. That is the reach question below.
- One evaluator replaced by another, or by request text placed into a query statement: see
  [bind-values](bind-values.md).

## Find the intended limit

- What the evaluation was for: the formulas, filters, labels or templates the pages, seeds and tests use. Often a short
  fixed list covers every ordinary use; build the table from all of them.
- Which fields an expression may read: the fields sibling routes return.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller that touches stored
  records.
- When ordinary use needs more than a fixed list and the project shows no data-only grammar, keep the evaluation out
  and set `needs_owner` with the plausible answers: a fixed list, a parser the project already has, or no such input.

## Prove it

- Attack inputs: the probes above for the evaluator in question, plus one that would read a hidden field or a marker
  the test seeds; never read the real environment as evidence. Each shows the effect on the original code. After the
  repair each is refused or returned as text.
- Ordinary inputs: every formula, filter, label or template value the project sends, one test per distinct form, and
  a stored label that begins with `$`.
- Unaffected control: a sibling route that uses the same data or template behaves the same.
- Prove each caller of the changed code on its own. A rescan says whether the record remains; it does not judge.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide. Data-layer expressions and escape hatches:
[JavaScript and TypeScript](data-layers-javascript.md), [Python](data-layers-python.md), [PHP](data-layers-php.md).

**JavaScript and TypeScript.** Parse with `JSON.parse`, not `eval` or `Function`. Trap: Node documents `node:vm` as
no security mechanism. In a MongoDB expression wrap the value in `$literal`; a string that passes `typeof` and
begins with `$` is still a field path without it. Safe:

```js
async function handler(req, res) {
  if (typeof label !== "string") return res.status(400).end();
  await items.updateOne({ _id: itemId, ownerId: user.id }, [{ $set: { label: { $literal: label } } }]);
}
```

**Python.** Parse with `json.loads`. Trap: `eval` and `exec` run any expression, and the documentation advises against
`ast.literal_eval` on untrusted data, because a small input can exhaust memory or the stack. Safe:

```python
import json
values = json.loads(text)
```

**PHP.** Parse with `json_decode`, not `eval`. Trap: `eval('return ' . $expr . ';')` runs the request's code. Safe:

```php
<?php
$values = json_decode($text, true, 512, JSON_THROW_ON_ERROR);
```
