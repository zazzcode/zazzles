# Express: no route is dropped without a word

## Capability and authorization

Fix S13 of the [standalone fixes](detection-parity/standalone-fixes.md#s13-express-routes-that-are-dropped-without-a-word), ordered by
the owner on 2026-12-16, under the [shared contract](detection-parity/contract.md). Branch `scan-express-dropped-routes`, one draft
pull request to `stage`. It follows the [route chains](express-route-chains.md) and uses their one reader of a registration.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md) and the [HTTP input guide](../../../docs/scan/analysis/node-inputs.md#supported-http-boundary).

## Problem

On a verified application or router these forms gave no entry, no record and no gap, so a report could look clean:

```js
app.options('/x', h)
app.get(`/x`, h); app.get('/x', (h)); app.get('/x', h /* note */)
app.use(check).get('/x', h)
app.get(PATH, h); app.get(/^\/x/, h)
ROUTES.forEach(r => app.get(r.path, r.handler))
```

A guard was also credited where it does not run: the path of `` app.use(`/admin`, login) `` was not read, so `login` counted for every route.

## Behavior

1. **Read as the ordinary form.** The verbs `options` and `head`; a template string without a value; the path `'*'`; a handler in
   parentheses or under a TypeScript assertion. A comment is never a path or a handler.
2. **A registration behind others.** `app.use(a).get('/x', h)` has the receiver `app`, because a registration returns it.
   `app.get('name')` with one argument reads a setting and returns something else. What stands before the registration in the
   statement runs before it, and what stands after it never counts as a guard. Its evidence and its place start at the name of the verb.
3. **A handler that is not read** (`on ? a : b`, `...handlers`, `handlers[0]`) gives the entry with the gap `unresolved_handler`.
4. **One gap for each other form,** at its call, also when its file is selected and mounted: `dynamic_path`, or
   `dynamic_registration_unresolved` in a loop, in the function of `forEach` and `map`, and for a computed verb `app[verb](path, h)`.
5. **Silent as before:** a setting, plain middleware outside a loop, and each object that is not a verified receiver.
6. **Nothing else changes.** Records, requests and IDs of the ordinary form stay equal. No question, protocol, saved field or status
   rule changes.

A new `dynamic_path` gap keeps a logging check of the same file from being called complete, as that gap does everywhere.

## Out of scope

Reading the loops and tables, and an application that is created in a function: [handler
registration](detection-parity/package-1-following-code/13-handler-registration.md). The right order of guards in the direct form: S14.

## Tests

`express_dropped_routes_test.go` in `scan/internal/langjs`: each form with its records and gaps, handlers that are not read, guards
before and after a registration in one statement, a file that is selected and mounted twice.

## Results

- 13 saved applications against `stage`: no record lost, new or changed. One new entry, `OPTIONS *` with `cors()`.
- Paid check, 4 requests with `gpt-6-luna` on one synthetic file: both injections behind new forms are Confirmed; the query with a
  parameter and the program call without a shell are not. The pass rule stood before the first request. No other request was needed,
  because the request of a record keeps its form.
