# Data layers: JavaScript and TypeScript

Shared notes for the cards that touch a store, checked against the version in brackets. Check every value's type first.

**First rule.** Find the data layer the project already uses and repair with it. Do not add a library or mix in a
second one. Hold work that needs an unauthorized dependency. Using an ORM does not make a query safe by itself: each
layer below has a raw form that brings the weakness back.

**What a rescan shows.** Code Scan has contracts for Sequelize, Prisma raw queries, sql.js, better-sqlite3 and the
other adapters its SQL coverage lists, and records any other call when SQL statement text reaches it as an argument.
A query built with a builder, and a raw fragment without statement keywords, is not recorded: a rescan neither finds
nor confirms that repair, and behavior tests decide. Document queries are recorded for Mongoose, MarsDB and `mongodb`.

## Plain drivers: pg, mysql2

Safe: values go in the second argument, with `$1` for pg and `?` for mysql2 [pg 8, documentation; mysql2 3.9.3,
local]. A placeholder cannot name a column or table; PostgreSQL has no parameters for identifiers.

```js
const { rows } = await client.query("SELECT id FROM docs WHERE owner_id = $1 AND id = $2", [user.id, docId]);
```

Escape hatch: mysql2 `query` formats values on the client. An array bound to `?` becomes a list of values in every
version. An object becomes a column comparison in 3.9.3 and the text `[object Object]` in 3.24.6; the changelog names
an object-injection fix at 3.17.0. Check the type first in every version. `??` quotes an identifier, but a
request-chosen identifier still chooses any column.

## MongoDB driver

Safe: each compared value checked to be a string or number before the call; in a query filter `{ $eq: value }` keeps
an operator object literal [MongoDB manual 9.0]. Inside `$expr` and pipeline stages, wrap values in `$literal`.

```js
if (typeof status !== "string") throw new TypeError("status must be a string");
const list = await orders.find({ status: { $eq: status }, ownerId: user.id }).toArray();
```

Escape hatches: a request object as the filter, update or stage; request text in `$where`, `$function`,
`$accumulator` or `mapReduce`, which run JavaScript on the server.

## Drizzle

Safe: the query builder (`eq(users.name, value)`) and the `sql` tag bind values [drizzle-orm 0.45.2, local].

```js
const rows = await db.select().from(users).where(and(eq(users.id, docId), eq(users.ownerId, user.id)));
```

Escape hatch: `sql.raw(value)` puts text into the statement unchanged. `sql.identifier(name)` quotes a name, but a
request-chosen name still chooses any column; map it first.

## TypeORM

Safe: `find({ where: { name } })` and query-builder parameters `.where("u.name = :name", { name })` bind values
[typeorm 1.1.3, local]. A nested plain object in `find` reaches the driver as a value: sql.js refuses it, but mysql2
3.9.3 turns it into a column comparison that is always true. An `undefined` value in `where` is refused by default
in 1.1.3; some versions drop it and match every record. Check that the identity is set.

```js
const doc = await repo.findOne({ where: { id: docId, ownerId: user.id } });
```

Escape hatches: a template string inside `.where(...)` or `query(...)`; `orderBy(value)`, which places its argument in
the statement as an expression. `repo.create(req.body)` sets every column the body names, including a role.

## Prisma

Safe: `$queryRaw` as a tagged template, and `$queryRawUnsafe(text, ...values)` with `$1` placeholders, bind values
[Prisma ORM 7, documentation]. Placeholders cannot name a column, table or keyword.

```js
const rows = await prisma.$queryRaw`SELECT id FROM "Doc" WHERE "ownerId" = ${user.id}`;
```

Escape hatches: `$queryRawUnsafe` or `$executeRawUnsafe` with text joined from a value, and `Prisma.raw`. Filters are
plain objects with operator keys such as `endsWith`, `OR` and `NOT`, so a request object used as `where` adds filters.
A key whose value is `undefined` is left out unless the `strictUndefinedChecks` preview feature is on, which throws:
`where: { ownerId: undefined }` matches every record, and `deleteMany` with it deletes all. Check the identity is set.

## Knex

Safe: builder values and `knex.raw(text, bindings)` with `?` for values [knex 3, documentation].

```js
const rows = await knex("docs").where({ id: docId, owner_id: user.id });
```

Escape hatch: values joined into the text of `knex.raw`, `whereRaw` or `orderByRaw`. `??` quotes an identifier, but a
request-chosen identifier still chooses any column. Check each value's type before the call.

## Sequelize

Safe: finder `where` objects, and `sequelize.query` with `replacements` or `bind` [sequelize 6.37.8, local]. Version
6 refuses a string operator key such as `$ne`, and an empty object, as a `where` value. An array value becomes a list
match, so `name: ["a", "b"]` matches both; check the type.

```js
if (typeof title !== "string") throw new TypeError("title must be a string");
const doc = await Doc.findOne({ where: { id: docId, ownerId: user.id } });
await doc.update({ title }, { fields: ["title"] });
```

Escape hatches: `sequelize.literal(...)` with a joined value, and `sequelize.query` with a template string. A
request-chosen column in `order` is quoted, but still sorts by any column. `Model.create(req.body)` and the static
`Model.update(req.body, { where })` without `fields` set every attribute the body names.

## Mongoose

Safe: a filter built in code from type-checked values [mongoose 9.13.5, documentation and source on master; check
this in your version]. The `sanitizeFilter` option wraps a nested object with `$`-keys in `$eq` and throws on other
top-level `$` keys except `$and`, `$or` and `$nor`; `mongoose.trusted()` exempts one object. The option ends there:
an empty object, or a key that names the owner field, still widens or replaces the match.

```js
if (typeof docId !== "string") throw new TypeError("docId must be a string");
const doc = await Doc.findOne({ _id: docId, owner: user.id });
```

Escape hatches: request text in `$where`, and a request object as the filter, also with `sanitizeFilter` on. The
`strict` schema option drops only fields the schema does not define; it does not stop a `role` the schema has.
