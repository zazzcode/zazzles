# Keep request values data in document database queries

Use this standard when a repair or a new route sends request values to a
document database such as MongoDB. Identify the driver and its version, the
caller, the authenticated identity, the collection and the records the route
is meant to return. Record project conventions for data access here.

A request value MUST reach the database as data. It MUST NOT choose an
operator, a stage, a field path, a name, server-side code or the shape of a
filter or update, except through a choice the project lists in code or a
new name built in code from a fixed prefix.
Examples use the Node.js driver and illustrative names.

## Check types before the query

Every request value that ends up compared or stored MUST have the expected
type, a primitive wherever a primitive is expected, checked before the call.
In a query filter, `$eq` around the value has the same effect. A filter
passed to find, update or delete and a `$match` stage without `$expr` are
query filters. Inside `$expr` or any other aggregation expression, `$eq`
compares expressions and the value stays open.

Desired:

```js
if (typeof req.body.status !== "string") return res.status(400).end();
await orders.find({ ownerId: user.id, status: req.body.status }).toArray();
```

Not desired:

```js
// {"status": {"$ne": null}} matches every order of the owner.
await orders.find({ ownerId: user.id, status: req.body.status }).toArray();
```

## Build filters and updates from named fields

Build every filter, update and stored document in code from named request
fields. A request object MUST NOT be the filter, the update, an update
operator's operand or the document.

Desired:

```js
const { title, note } = req.body;
if (typeof title !== "string" || typeof note !== "string") return res.status(400).end();
await notes.updateOne({ _id: noteId, ownerId: user.id }, { $set: { title, note } });
```

Not desired:

```js
await notes.updateOne({ _id: noteId, ownerId: user.id }, { $set: req.body });
await notes.find(req.query).toArray();
```

## Apply fixed conditions last

Apply owner, tenant, visibility and state conditions last, outside every
request-built part, so no request key can replace or widen them.

Desired:

```js
const filter = { ...filterFromNamedFields(req.query), ownerId: user.id };
```

Not desired:

```js
// ?ownerId[$ne]=x replaces the owner condition.
const filter = { ownerId: user.id, ...req.query };
```

## Map names through an own-property lookup

Map a requested field, sort, projection, collection or database name to a
name held in code with an own-property lookup, so only a listed name can be
chosen. A new name the caller invents, such as an output collection, MUST
start with a fixed prefix only this route writes, followed by the caller's
value limited to letters, digits and a few safe separators.

Desired:

```js
const sortFields = { newest: "createdAt", title: "title" };
const field = Object.hasOwn(sortFields, req.query.sort) ? sortFields[req.query.sort] : "createdAt";
await orders.find(filter).sort({ [field]: -1 }).toArray();
const output = db.collection("report_" + String(req.body.name).replace(/[^A-Za-z0-9_-]/g, ""));
```

Not desired:

```js
await orders.find(filter).sort({ [req.query.sort]: -1 }).toArray();
// "constructor" passes a plain index lookup.
const field = sortFields[req.query.sort];
// Filtering alone still lets the caller name a collection the application uses.
const output = db.collection(String(req.body.name).replace(/[^A-Za-z0-9_-]/g, ""));
```

## Keep values literal in expressions and update pipelines

Inside an aggregation or update-pipeline expression, including `$expr`, a
string that begins with `$` is a field path and an object is evaluated.
Wrap the request value in `$literal` even after the type check. A `$match`
stage without `$expr` is a query filter: check the type there, since
`$literal` is an unknown operator in a filter. Only in `$set` and
`$addFields` does a value checked to be a number or boolean need no wrapper;
in `$project` a number or boolean means include or exclude.

Desired:

```js
if (typeof label !== "string") return res.status(400).end();
await items.updateOne({ _id: itemId, ownerId: user.id }, [{ $set: { label: { $literal: label } } }]);
```

Not desired:

```js
// "$secret" copies another field into label.
await items.updateOne({ _id: itemId, ownerId: user.id }, [{ $set: { label } }]);
await items.find({ ownerId: user.id, $expr: { $eq: ["$label", label] } }).toArray();
```

## Escape patterns or compare whole values

Escape every regular-expression metacharacter in a request value before it
enters a pattern, or compare the whole value.

Desired:

```js
if (typeof req.query.q !== "string") return res.status(400).end();
const text = req.query.q.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
await products.find({ name: { $regex: text, $options: "i" } }).toArray();
```

Not desired:

```js
// ".*" matches every product; nested quantifiers stall the server.
await products.find({ name: { $regex: req.query.q } }).toArray();
```

## Keep request text out of server-side JavaScript

Pass no request text into `$where`, `$function`, `$accumulator` or
`mapReduce`. Express a condition with query operators and a computation with
aggregation stages.

Desired:

```js
const limit = Number(req.query.limit);
if (!Number.isFinite(limit)) return res.status(400).end();
await orders.find({ ownerId: user.id, total: { $gt: limit } }).toArray();
```

Not desired:

```js
await orders.find({ $where: "this.total > " + req.query.limit }).toArray();
```

## Allow only listed stages

When the request chooses aggregation steps, map each choice to a stage built
in code. Put the fixed `$match` first, so no later stage sees another
owner's records. The request MUST NOT supply a
stage, a pipeline or a stage name that reads or writes another collection.

Desired:

```js
const steps = { newest: () => ({ $sort: { createdAt: -1 } }), top: () => ({ $limit: 10 }) };
const chosen = [].concat(req.query.step ?? []);
if (!chosen.every((name) => typeof name === "string" && Object.hasOwn(steps, name))) return res.status(400).end();
await orders.aggregate([{ $match: { ownerId: user.id } }, ...chosen.map((name) => steps[name]())]).toArray();
```

Not desired:

```js
await orders.aggregate([{ $match: { ownerId: user.id } }, ...req.body.stages]).toArray();
```

## Prove values are read as literals

Prove with the project's own driver, against a test database where
available, that every accepted value is read as a literal. Send an operator
object, a string that begins with `$`, regular-expression metacharacters,
`__proto__` or `constructor` as a name and an array where a scalar is
expected. Assert the rejection or the literal match and that another
owner's records stay out. Test each ordinary form as well. Report a mocked
driver as a substitute.

Desired:

```js
await orders.insertMany([{ ownerId: "a", status: "$open" }, { ownerId: "b", status: "$open" }]);
expect((await listOrders("a", { status: { $ne: null } })).status).toBe(400);
expect((await listOrders("a", { status: "$open" })).body).toHaveLength(1);
```

Not desired:

```js
// A mock records arguments. It cannot show how the server reads them.
expect(find).toHaveBeenCalledWith({ ownerId: "a", status: "open" });
```
