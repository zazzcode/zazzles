# Bind outside values apart from the statement

Strategy `bind-values` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code is placed inside the text of a query statement. The caller can end the value and add
conditions, clauses or statements, and so read or change records the route never meant to reach.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

Harmless inputs, against a test database with rows of two owners: a lone quote such as `O'Hara`, where an error or a
changed result shows that the value is statement text; and a condition that is always true, `x' OR '1'='1` inside
quotes or `0 OR 1=1` outside them, where more rows than an ordinary value returns show the effect.

Protections that count: on every path the value reaches the statement only through the layer's parameter slot; or the
whole value is converted to a number, or checked to equal one of a fixed set of values or to fully match a format that
admits no statement syntax, such as an identifier format, the request stops otherwise and only the checked or converted
value is used; or the layer's own escape function for that connection places it inside the quoted literal it was made
for. These do not count: a type annotation, a length limit, a list of forbidden words or characters, a check whose
failure does not stop the request, a check on another route, and escaping when the value is not inside the quoted
literal that escape was made for. A repair the protection catalog does not list can still be correct.

## Repair

- Keep the statement text fixed in code. Pass every outside value, also one read from storage, the session or a file,
  through the parameter slot of the data layer the project already uses: a placeholder in the text, the value apart.
- Check the type the column expects before binding: some layers expand an object or list bound to one placeholder
  into several terms. A list of values gets one placeholder per element, built in code from the count.
- A pattern search binds the whole pattern and adds wildcards in code. If the route means literal text, escape the
  escape character and the wildcard characters in the value, and name the escape character in the statement, because
  some databases have no default one.
- A part that names something (a column, table, sort direction or keyword) cannot be bound. When one statement has
  both, map the names first with [map-names-to-a-list](map-names-to-a-list.md), then bind the values.
- Keep every owner, tenant and state condition of the original statement, fixed in code.
- Follow the indexed project standard for database access; the starter is `query-binding.md`.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Quotes escaped or doubled while the value stays outside quotes: `0 OR 1=1` still returns every row.
- Values bound, but the sort part still built from the request: `(CASE WHEN 1=1 THEN secret END)` still runs there.
- A placeholder put where a name belongs: the statement now sorts by a constant, and the ordinary sort silently breaks.
- A value bound without a type check in a layer that formats values itself: an array where a string belongs becomes
  a list of values, and in some versions an object becomes a column comparison.
- The cited statement bound while a sibling statement in the same handler or helper still concatenates the value: the
  lone quote still errors on that path.
- The concatenation moved into a helper or into a query builder's raw-fragment method: the same inputs work.
- The injection removed, but an ordinary identifier of another owner's row, such as the next number, still returns
  it. That is the reach question below, not a finished repair.
- The value moved into a filter document or evaluated expression the request shapes: another injection. See
  [build-structure-in-code](build-structure-in-code.md) and [remove-dynamic-code](remove-dynamic-code.md).

## Find the intended limit

- Which rows the statement should return: compare routes on the same table for an owner, tenant or state condition,
  a flag such as "published", and the columns the response returns.
- Which values are ordinary: read callers, pages, seeds, fixtures and defaults. Apostrophes, accents and empty strings
  are ordinary and must keep working.
- Answer the [reach question](../sources.md#check-what-a-plain-value-reaches) for each caller: can a plain,
  well-typed value still reach another owner's rows?
- One consistent limit in the project: apply it in the same repair with its own failing test, and name the route it
  came from. Sources that disagree or show nothing: keep the binding repair and set `needs_owner` with the question,
  its two or three plausible answers and an expected-fail test of what is still reachable.

## Prove it

- Attack inputs: the lone quote, the always-true condition inside and outside quotes, a terminator followed by a
  second statement, and an object or list where a scalar belongs. Each shows the effect on the original code. After
  the repair each is rejected or matched as literal text, and returns no more rows than an ordinary value.
- Ordinary inputs: each distinct form callers send, including an apostrophe, an empty result and, for a search,
  a percent sign, an underscore and a backslash, each found as literal text.
- Unaffected control: another owner's rows stay out, and a sibling route that was safe behaves the same.
- Use the real driver against a test database where available. A mock cannot show how the database reads the
  arguments; report it as a substitute. Prove each caller of the changed code on its own.
- A rescan says whether the record remains. It does not judge the repair.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair; behavior tests decide. Safe forms and escape hatches by layer:
[JavaScript and TypeScript](data-layers-javascript.md), [Python](data-layers-python.md), [PHP](data-layers-php.md).

**JavaScript and TypeScript.** Drivers take a placeholder and a value list; the protection catalog lists this as
`sql.js.bound-parameters`. Trap: a driver that formats on the client expands an array bound to `?` into a list of
values, and some versions (mysql2 3.9.3) turn an object into a column comparison; check the type. Safe:

```js
if (typeof req.query.name !== "string") throw new Error("name must be a string");
const rows = await pool.query("SELECT id FROM users WHERE name = ?", [req.query.name]);
```

**Python.** DB-API drivers bind through the second argument of `execute`: `?` for `sqlite3`, `%s` for psycopg. Trap:
`%` or an f-string inside the first argument formats text, not parameters. Safe:

```python
rows = conn.execute("SELECT id FROM users WHERE name = ?", (name,)).fetchall()
```

**PHP.** PDO and mysqli prepare the text and bind values at execute. Trap: `real_escape_string` adds no quotes, so an
escaped value placed outside quotes stays open. Safe:

```php
<?php
$stmt = $pdo->prepare('SELECT id FROM users WHERE name = ?');
$stmt->execute([$name]);
```
