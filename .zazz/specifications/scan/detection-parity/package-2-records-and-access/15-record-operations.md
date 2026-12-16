# 15 Operations on stored records

Branch `scan-record-operations`, base `stage` after [12](12-operation-names.md), [14](14-statement-columns.md) and [16](16-entry-access.md) (the origin type) are merged, and after the result of [29](29-experiment-package-operations.md). Package 2, wave 2. Base for patterns 17, 19 to 21, 23, 26 and 39.
Parent: [package 2](README.md) · [shared contract](../contract.md)

The result of 29 decides one point of section 2.4.

## 1. Capability

One neutral fact says: this code reads, creates, changes or deletes records of this container; these values select them; these values are written; this is where the result goes. It exists for SQL, document databases, ORMs and lists in memory, and for a database library with any name.

## 2. The fact

`parse.RecordOperation`, kept on the entry and not a finding by itself:

| Field | Content |
| --- | --- |
| `action` | `read`, `create`, `change`, `delete`, `unknown` |
| `container` | Table, collection, model or variable, with its kind |
| `selectors` | List of: field or empty, operator or empty, **origin** of the value |
| `selectors_complete` | Whether all conditions were read |
| `written` | List of: field or "name chosen by the request", origin |
| `result` | Where the result goes: `sent`, `compared`, `written`, `unused`, `unknown`, with position |
| `binding` | How the operation was recognized: `sql_text`, `contract`, `package_call`, `memory` |

**Origin** of a value: `request`, `caller` (the identity that the server established, from [16](16-entry-access.md)), `stored`, `constant`, `unknown`, each with evidence. A value with two origins has both. 15 saves these facts on the entry; it sends nothing.

### 2.1 SQL text

From [14](14-statement-columns.md), for any driver, with hole or placeholder.

### 2.2 Document databases and Prisma filters

From the records that exist: the filter object's fields, the update object's fields.

### 2.3 Lists in memory

Defined by the language: `find`, `findIndex` then `splice`, `filter`, `x[i]`, `del`, `unset`, `pop(key)`, and an assignment to a field of a found element, on a collection that lives longer than the request: declared at module level or held by a service object. A comparison inside the callback gives the
selectors.

### 2.4 ORMs and other database libraries

No list of methods. A call whose receiver comes from a package ([12](12-operation-names.md), with the superclass step) and that receives a request value is a candidate `package_call`:

- Object arguments give fields by structure: `{ where: { id } }`, `filter(id=id)`, `['id' => $id]`. Go states the names and values as written and does not say which is a selector.
- What the call does is the question `operation_kind` of [29](29-experiment-package-operations.md). **15 owns that request** if 29 passed: one request for each distinct package, version, member path and argument, in a new protocol that only these calls use. Its answer fills `action`, and records built on it stay at most Review. If 29 did not pass, no request is built, `action` is `unknown`, and the families may use the operation only for Review. [12](12-operation-names.md), [16](16-entry-access.md), [22](../package-3-check-families/22-settings.md) and [25](../package-3-check-families/25-service-replies.md) read the answer from this fact.
- **Models are read in general**, whatever form declares them: a class that extends a package class and lists its fields (`class Note extends Model` with `Note.init({...})`, a Django or SQLAlchemy model), or a call on a package object that receives a name and a literal map of fields and returns the model (`sequelize.define('Note', {...})`, `mongoose.model('Note', schema)`). Both forms give the same model with the same fields. Today a model declared by a call gives no authorization and no mass assignment record in JavaScript (pattern 39).
- A **reference** is a field whose definition names another model of the project. This replaces `belongsTo` and `ref` as fixed words.

### 2.5 Same operation, one fact

A call that a contract, the SQL text and the package origin all recognize gives one fact. The contract wins, then the SQL text. Existing SQL and NoSQL records do not change.

## 3. Cost and bounds

Facts are built where the flow already is. At most 200 operations for each entry. The backwards origin search of JavaScript (`maxOriginWork` 1,500 for each receiver) is replaced by origins carried in values; its time on the largest saved application must go down. Requests: only the `operation_kind` requests above, at most the count of step 1 of 29 for a saved application, if 29 passed.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | The same note application, written with SQL text and parameters, a document database, an ORM with a class model, the same ORM with a model declared by a call, an invented ORM and a list in memory, gives equal facts for read, create, change and delete, in JavaScript, Python and PHP |
| AC-2 | Origins: a path parameter, a session value, a value read from the database by the session value, a constant, a mix |
| AC-3 | A result that is sent through a helper, an object field or a list is `sent` |
| AC-4 | `cache.get(id)`, `array.find` on a local literal, `http.get(url)` and a query builder that is never run give no `change` or `delete` |
| AC-5 | No existing record and no existing request changes; the `operation_kind` requests are new |
| AC-6 | The contract's limits hold; scan time of the largest application is not higher than before |
| AC-7 | A model loaded in another file by `require` (`module.exports = User`), by an ES `import` and by a re-export gives the same facts as a model in the same file |

AC-1 to AC-4 and AC-7 are package tests; AC-5 is `recorddiff --requests` on all saved applications with zero differences.

## 5. Measurement

Only if 29 passed: the `operation_kind` requests of the saved applications, sent once, at most 100. Pass: the pass rule of 29 on the
calls whose kind the lead labeled from the library's documentation before the run. Otherwise none; the families measure.

## 6. What stays specific, and why

Contracts that exist, because moving their records to the general way lost findings ([why](../specific-code.md#where-this-does-not-work-with-the-measured-reason)). An unknown library is a `package_call` with unknown action. The fixed words of Sequelize and Mongoose for owners are removed when the general reference
gives the same records.

## 7. Out of scope

Deciding whether the selection is allowed ([18](18-record-access.md)); row identity over several queries; migrations.

## 8. Change log

- 2026-12-15 · Drafted. About 40 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
