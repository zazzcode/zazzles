# Bind values through the database driver

Use this standard when a repair or a new route puts outside values into an
SQL statement. Record this project's conventions for repositories and
database access here.

## Rules

- Identify the driver, caller, authenticated identity, expected result set
  and existing transaction boundary first.
- Bind values with the driver's parameter API. Keep SQL structure fixed.
  Map supported sort and column choices to reviewed identifiers. Preserve
  account restrictions and intended wildcard, ordering and paging behavior.

Desired:

```js
await db.query("SELECT id FROM orders WHERE owner_id = ? AND status = ?", [user.id, status]);
```

Not desired:

```js
await db.query("SELECT id FROM orders WHERE status = '" + status + "'");
```

## Prove it

- Check the statement and parameter order. Include ordinary punctuation,
  empty results and separate accounts with overlapping data. Exercise the
  real driver when available and report any substitutes.
- Verify the actual rendered results and echoed search term. Recheck the
  original operation and caller. Record separately whether the original
  finding remains, the same query was covered and its behavior passed.
