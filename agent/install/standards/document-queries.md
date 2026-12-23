# Keep request values data in document database queries

Use this standard when a repair or a new route sends request values to a
document database such as MongoDB. Identify the driver and its version, the
caller, the authenticated identity, the collection and the records the route
is meant to return. Record project conventions for data access here.

A request value MUST reach the database as data. It MUST NOT choose an
operator, a stage, a field path, a name, server-side code or the shape of a
filter or update, except through a choice the project lists in code or a
new name built in code from a fixed prefix.

## Rules

1. **Types.** Every request value that ends up compared or stored MUST have
   the expected type, a primitive wherever a primitive is expected, checked
   before the call. In a query filter, `$eq` around the value has the same
   effect. A filter passed to find, update or delete and a `$match` stage
   without `$expr` are query filters. Inside `$expr` or any other aggregation
   expression, `$eq` compares expressions and the value stays open.
2. **Named fields.** Build every filter, update and stored document in code
   from named request fields. A request object MUST NOT be the filter, the
   update, an update operator's operand or the document.
3. **Fixed conditions.** Apply owner, tenant, visibility and state conditions
   last, outside every request-built part, so no request key can replace or
   widen them.
4. **Names.** Map a requested field, sort, projection, collection or database
   name to a name held in code with an own-property lookup: `constructor`
   passes a plain index lookup. A new name the caller invents, such as an
   output collection, MUST start with a fixed prefix only this route writes,
   followed by the caller's value limited to letters, digits and a few safe
   separators. Filtering alone still lets the caller name a collection the
   application uses.
5. **Expressions.** Inside an aggregation or update-pipeline expression,
   including `$expr`, a string that begins with `$` is a field path and an
   object is evaluated. Wrap the request value in `$literal` even after the
   type check. A `$match` stage without `$expr` is a query filter: check the
   type there, since `$literal` is an unknown operator in a filter. Only in `$set` and `$addFields` does a value checked to be a
   number or boolean need no wrapper; in `$project` a number or boolean means
   include or exclude.
6. **Patterns.** Escape every regular-expression metacharacter in a request
   value before it enters a pattern, or compare the whole value. `.*` matches
   every record, and nested quantifiers stall the server.
7. **Server-side JavaScript.** Pass no request text into `$where`,
   `$function`, `$accumulator` or `mapReduce`. Express a condition with query
   operators and a computation with aggregation stages.
8. **Stages.** When the request chooses aggregation steps, map each choice to
   a stage built in code. Put the fixed `$match` first, so no later stage
   sees another owner's records. The request MUST NOT supply a stage, a
   pipeline or a stage name that reads or writes another collection.

## Example

With the Node.js driver and illustrative names.

Desired:

```js
const { status, title, label, q, sort, name } = req.body;
if (![status, title, label, q, sort, name].every((v) => typeof v === "string")) return res.status(400).end();
const text = q.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
const sortFields = { newest: "createdAt", title: "title" };
const field = Object.hasOwn(sortFields, sort) ? sortFields[sort] : "createdAt";
await orders.find({ status, title: { $regex: text }, ownerId: user.id }).sort({ [field]: -1 }).toArray();
await orders.updateOne({ _id: orderId, ownerId: user.id }, { $set: { title } });
await orders.updateOne({ _id: orderId, ownerId: user.id }, [{ $set: { label: { $literal: label } } }]);
const limit = Number(req.body.limit);
if (!Number.isFinite(limit)) return res.status(400).end();
const steps = { large: () => ({ $match: { total: { $gt: limit } } }), top: () => ({ $limit: 10 }) };
const chosen = [].concat(req.body.step ?? []);
if (!chosen.every((s) => typeof s === "string" && Object.hasOwn(steps, s))) return res.status(400).end();
await orders.aggregate([{ $match: { ownerId: user.id } }, ...chosen.map((s) => steps[s]())]).toArray();
const output = db.collection("report_" + name.replace(/[^A-Za-z0-9_-]/g, ""));
```

Not desired:

```js
// {"status": {"$ne": null}} matches every order of the owner.
await orders.find({ ownerId: user.id, status: req.body.status }).toArray();
// ?ownerId[$ne]=x replaces the owner condition.
await orders.find({ ownerId: user.id, ...req.query }).toArray();
await orders.updateOne({ _id: orderId, ownerId: user.id }, { $set: req.body });
// "$secret" copies another field into label.
await orders.updateOne({ _id: orderId, ownerId: user.id }, [{ $set: { label } }]);
await orders.find({ $where: "this.total > " + req.query.limit }).toArray();
await orders.aggregate([{ $match: { ownerId: user.id } }, ...req.body.stages]).toArray();
```

## Prove it

Prove with the project's own driver, against a test database where
available, that every accepted value is read as a literal. Send an operator
object, a string that begins with `$`, regular-expression metacharacters,
`__proto__` or `constructor` as a name and an array where a scalar is
expected. Assert the rejection or the literal match and that another
owner's records stay out. Test each ordinary form as well. Report a mocked
driver as a substitute: it records arguments and cannot show how the server
reads them.
