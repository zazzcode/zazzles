# Data layers: Python

Shared notes for the cards that touch a store: [bind-values](bind-values.md),
[map-names-to-a-list](map-names-to-a-list.md), [build-structure-in-code](build-structure-in-code.md),
[copy-named-fields](copy-named-fields.md), [limit-records-to-the-caller](limit-records-to-the-caller.md) and
[remove-dynamic-code](remove-dynamic-code.md). The card says what must hold. This page says how each layer does it.

**First rule.** Find the data layer the project already uses and repair with it. Do not add a library or mix in a
second one. Hold work that needs an unauthorized dependency. Using an ORM does not make a query safe by itself: each
layer below has a raw form that brings the weakness back.

**What a rescan shows.** Code Scan has contracts for `sqlite3`, psycopg, PyMySQL and MySQL Connector, and records any
other call when SQL statement text reaches it as an argument. A query built with an ORM or expression builder is not
recorded. Code Scan does not analyze document queries, mass assignment or record access in Python. In each of these
cases a rescan neither finds nor confirms the repair; behavior tests decide.

Each note was checked against the version named in brackets, by a local run or the library's documentation.

## DB-API drivers: sqlite3, psycopg

Safe: values go in the second argument of `execute`, with `?` for `sqlite3` [Python 3.14, local] and `%s` for psycopg
[psycopg 3, documentation]. A placeholder cannot name a column: with `sqlite3`, `ORDER BY ?` sorts by a constant.

```python
rows = conn.execute("SELECT id FROM docs WHERE id = ? AND owner_id = ?", (doc_id, user_id)).fetchall()
```

Escape hatch: `%`, `.format` or an f-string inside the first argument. psycopg quotes a name with
`psycopg.sql.Identifier`, but a request-chosen name still chooses any column; map it first.

## SQLAlchemy Core and ORM

Safe: column expressions such as `Doc.owner_id == user_id` and `text()` with `:name` parameters passed apart from the
text [SQLAlchemy 2.0, documentation]. A string given to `order_by` must match a label or column of the statement, or
the statement raises an error. That check is not a protection: a request-chosen string still names any selected
column, so map it first.

```python
from sqlalchemy import select, text
stmt = select(Doc).where(Doc.id == doc_id, Doc.owner_id == user_id)
rows = conn.execute(text("SELECT id FROM docs WHERE owner_id = :owner"), {"owner": user_id}).all()
```

Escape hatches: a value joined into the string given to `text()`, and `literal_column(value)`, which applies no
quoting. The keyword constructor of a mapped class accepts every mapped attribute, so `Doc(**payload)` sets any of them.
`filter_by(**payload)` lets the request choose which mapped attribute each value is compared with; map the keys.

## Django ORM

Safe: `filter` and `get` keyword lookups, and `raw(sql, params)` or `cursor.execute(sql, params)` with unquoted `%s`
placeholders [Django 5.2, documentation].

```python
doc = Doc.objects.filter(pk=doc_id, owner=request.user).first()
people = Person.objects.raw("SELECT * FROM myapp_person WHERE last_name = %s", [last_name])
```

Escape hatches: string formatting in `raw`, `extra` or `cursor.execute`, and a quoted placeholder such as `'%s'`.
`order_by(value)` follows relations through `__`, so a request-chosen value can sort by a field of a related model.
A `ModelForm` without an explicit `fields` list, or with `"__all__"` or `exclude`, can let a request set fields the
page does not show. Request-chosen keyword names in `filter(**payload)` follow relations and lookups, such as
`owner__password__startswith`; map the keys to a fixed list first.

## PyMongo

Safe: check that each compared value is a `str` or number before the call; in a query filter `{"$eq": value}` keeps an
operator object literal [PyMongo 4.20, MongoDB manual 9.0, documentation]. A parsed structured body yields dicts.
Inside `$expr` and pipeline stages, wrap each value in `{"$literal": value}`.

```python
status = payload.get("status")
if not isinstance(status, str):
    abort(400)
rows = list(orders.find({"status": {"$eq": status}, "owner_id": user_id}))
```

Escape hatches: a request dict as the filter or update, and request text in `$where`, `$function` or `$accumulator`,
which run JavaScript on the server.
