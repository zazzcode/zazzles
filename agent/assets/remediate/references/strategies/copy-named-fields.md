# Copy only named fields

Strategy `copy-named-fields` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code chooses which fields or properties a write sets. The caller can set a role, an owner,
a price, a verified flag or an identifier that the route never meant to let it change.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

Harmless inputs, on a test account: the ordinary body plus one field the page never sends, such as `role` set to an
administrator value, an owner field set to another test account, or a verified flag set to true. Read the stored
record afterwards; the extra field stored shows the effect.

Protections that count: on every path the write sets only fields named in code: one by one, through a literal list of
fields the data layer enforces on that write, or from the output of a validation schema in code that lists only the
allowed fields and removes or refuses every other key. These do not count: an option that only hides fields from reads,
a list of forbidden fields, a schema that drops unknown fields while the privileged field is part of the schema, a form
that does not show the field, and a validator that lets unknown keys through.

## Repair

- Copy each allowed field by name from the request into the write, after checking its type. Or pass a literal list of
  allowed fields to the data layer's write, where the layer enforces it.
- Set owner, role, state and other privileged fields in code from the session or the stored record, never from the
  request.
- When some callers may set more fields, such as administrators, keep a separate named list for them and check the
  caller's role before using it, as the project's own administrative routes do.
- When a request shapes a whole update, build its structure in code first with
  [build-structure-in-code](build-structure-in-code.md), then choose the fields here.
- The record written must belong to the caller: answer the reach question with
  [limit-records-to-the-caller](limit-records-to-the-caller.md).
- Follow the indexed project standard for the boundary; the starter is `input-validation.md`.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- A list of forbidden fields: `role` is removed, but an alias, a related field or a column added later still works.
- Unknown fields dropped by the schema: `role` is in the schema, so it is still stored.
- An option that hides `role` from responses: it is still written.
- The create path limited, the update path not: the same extra field sent to the update still works.
- A whole nested object accepted: a privileged field inside it, such as `profile.role`, still works.
- A list narrower than what the project's pages send: an ordinary edit of a display name is now dropped. The repair
  broke ordinary behavior.
- The fields fixed, but the record still chosen by an identifier in the request: an ordinary identifier of another
  owner's record still updates it. That is the reach question below, not a finished repair.

## Find the intended limit

- Which fields callers set: the form fields and client calls of the pages, documented parameters, tests and seeds.
- Which fields are privileged: fields that only seeds, defaults, migrations or administrative routes set; fields the
  session or a sign-up step sets; fields the response of a sibling route leaves out.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller: with the named fields
  only, can the request still write another owner's record?
- Sources that disagree, for example a page that sends a field only an administrative route should set: keep the
  narrowest list the project shows, set `needs_owner`, and state which fields you now drop and the two or three
  plausible answers.

## Prove it

- Attack inputs: each privileged field the record has, sent on create, on update and inside nested objects. Each is
  stored on the original code. After the repair the stored record keeps its previous or default value.
- Ordinary inputs: every field the pages send, one test for each distinct form, and an update with only some fields.
- Unaffected control: an administrative route that may set the field still can, and another owner's record is
  unchanged.
- Read the stored record from the database, not only the response. Prove each caller of the changed code on its own.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide. Field lists and the writes that ignore them:
[JavaScript and TypeScript](data-layers-javascript.md), [Python](data-layers-python.md), [PHP](data-layers-php.md).

**JavaScript and TypeScript.** Copy named fields, or pass `fields` with a literal list to a Sequelize write. Trap:
the static `Model.update(req.body, { where })` without `fields` sets every attribute the body names, and a schema
strict about unknown fields still stores `role` when the schema has it. Safe:

```js
async function handler(req, res) {
  const { displayName } = req.body;
  if (typeof displayName !== "string") return res.status(400).end();
  await user.update({ displayName }, { fields: ["displayName"] });
}
```

**Python.** List the fields of a Django `ModelForm` in `fields`. Trap: a mapped class's keyword constructor accepts
every mapped attribute, so `User(**payload)` sets any of them. Code Scan does not analyze this family in Python, so a
rescan neither finds nor confirms the repair; behavior tests decide. Safe:

```python
name = payload.get("display_name")
if not isinstance(name, str):
    abort(400)
user.display_name = name
```

**PHP.** Name the fields in Eloquent's `$fillable`; it applies to `create`, `fill` and a model's own `update`. Trap: a
query's `update($request->all())` never reads `$fillable`, and `$guarded = []` makes every attribute fillable. Safe:

```php
<?php
$name = $request->input('display_name');
if (!is_string($name)) { abort(400); }
$user->display_name = $name;
$user->save();
```
