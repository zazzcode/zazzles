# Build query structure in code

Strategy `build-structure-in-code` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code supplies query operators, keys, or a whole filter, stage, pipeline or command document.
The caller can widen a match to every record, replace a fixed condition, or add steps that read other data.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

Harmless inputs, against test data with records of two owners: an operator object where a plain value belongs, such
as `{"$ne": null}` in a structured body or `status[$ne]=x` in a query string; an empty object as the whole filter;
and a key that names the owner field. More records, or another owner's record, show the effect.

Protections that count: on every path each compared or stored value is checked to have its expected primitive type, or
is parsed into the expected type by a parser that refuses anything else, such as a number, identifier or date parser,
with only the parsed value used, and the request stops otherwise; or the value sits under the store's explicit equality
operator in a query filter; and every key, operator and stage is written in code. These do not count: a check of a
converted copy while the original value reaches the call, a check whose failure answers but does not stop the request, a
type annotation, a filter that removes operator keys at the first level only, the equality operator inside an evaluated
expression, and an option that neutralizes operator keys while a request object is still the filter: an empty object or
a key naming the owner field still widens or replaces the match.

## Repair

- Check the type of every compared or stored value before the call, and stop the request when it is wrong. A request
  value is never an object, list or document where the code expects a primitive.
- Build every filter, update, stage and stored document in code from named request fields. A request object is never
  the filter, the update, an operator's operand, a stage or the document.
- Fixed owner, tenant, visibility and state conditions go last in a filter, after every request-built part, and first
  in a pipeline, as its first match stage. Map each step the request chooses to a stage built in code.
- A request that shapes a whole update: build its structure here first, then choose its fields with
  [copy-named-fields](copy-named-fields.md). Names: [map-names-to-a-list](map-names-to-a-list.md). Evaluated text:
  [remove-dynamic-code](remove-dynamic-code.md).
- Follow the indexed project standard; the starter is `document-queries.md`.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Operator keys removed at the first level only: `{"profile": {"$ne": null}}` still reaches a nested match.
- A check that sends an error answer but does not return: the request goes on to the call with the operator object.
- The owner condition written first and the request object spread after it: a request key named like the owner field
  replaces it.
- The type fixed, but an ordinary string identifier of another owner's record still selects it. That is the reach
  question below, not a finished repair.
- An allowed list of keys or stages narrower than what the project's own pages send: ordinary filtering breaks.
- The operator object replaced by request text in an evaluated condition: see
  [remove-dynamic-code](remove-dynamic-code.md).

## Find the intended limit

- Which records the operation should touch: compare an operation on the same collection or table first, then other
  routes. Look for the fixed owner, tenant or state condition they set and the fields they return.
- Which filters are ordinary: what pages, clients, seeds and tests send, including optional fields.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller: with a plain string or
  number, can the request still select, change, delete or confirm a record it should not reach?
- One consistent limit: apply it in the same repair with its own failing test, and name the route it came from.
  Sources that disagree or show nothing: keep the structure repair and set `needs_owner` with the question, its two or
  three plausible answers and an expected-fail test of what is still reachable.

## Prove it

- Attack inputs: an operator object in the body and in the query string, a nested operator one level down, an empty
  object as the filter, a key naming the owner field, and a list where a scalar belongs. Each shows the effect on the
  original code. After the repair each is refused or matched as a literal, and another owner's records stay out.
- Ordinary inputs: each distinct filter and update the project sends, and a stored value that begins with `$`.
  Unaffected control: a sibling operation on the same data behaves the same.
- Use the project's own driver against a test database where available. A mock records arguments and cannot show how
  the server reads them; report it as a substitute. Prove each caller of the changed code on its own.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide. Filters, operators and escape hatches by layer:
[JavaScript and TypeScript](data-layers-javascript.md), [Python](data-layers-python.md), [PHP](data-layers-php.md).

**JavaScript and TypeScript.** Check `typeof` before the call; in a query filter `{ $eq: value }` has the same effect.
The protection catalog lists the judged form `nosql.js.mongodb-data-only`. Trap: a nested query-string parser turns
`status[$ne]=x` into an operator object. Safe:

```js
async function handler(req, res) {
  if (typeof req.body.status !== "string") return res.status(400).end();
  const rows = await orders.find({ status: req.body.status, ownerId: user.id }).toArray();
}
```

**Python.** A parsed structured body yields dicts, so a document-store filter value can be an operator. Check with
`isinstance` first. Code Scan does not analyze Python document queries, so a rescan neither finds nor confirms this
repair; behavior tests decide. Safe:

```python
status = request.get_json().get("status")
if not isinstance(status, str):
    abort(400)
rows = list(orders.find({"status": status, "owner_id": user_id}))
```

**PHP.** `$_GET` and `parse_str` build nested arrays from `status[$ne]=x`; check with `is_string` first. Safe:

```php
<?php
$status = $_GET['status'] ?? null;
if (!is_string($status)) { http_response_code(400); exit; }
```
