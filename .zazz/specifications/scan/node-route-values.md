# The parts of a Node route are values

## Capability and authorization

Path, verb and handler of a route are read wherever they stand: in a constant, a list, an object, a table, another file or behind a mount. One
rule serves every Node framework in which a route is a call. Ordered by the owner on 2026-12-16 as a condition for release 1.1.0, Express first
([issue 271](https://github.com/zazzcode/zazzles/issues/271), patterns 1 to 4). It is the JavaScript part of
[handler registration](detection-parity/package-1-following-code/13-handler-registration.md#4-the-general-rule-13a), and stands on
[routes without the name of a framework](general-node-routes.md).

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [general detection](../../standards/general-detection.md),
[tracing](../../standards/tracing.md), [testing](../../standards/testing.md), and
[finding routes of Node servers](../../learnings/detection-generalization/finding-routes-of-node-servers.md).

## Problem

```js
const list = [mw, show]; app.get('/a', list)                     // route without its handler: exec() in show is not checked
app.get(`${v}/a`, show)                                          // a note, no route
table.forEach((r) => app[r.method](r.path, r.handler))           // a note, no route
server.route([{ method: 'GET', path: '/a', options: { handler: show } }])   // the same
const r = express.Router(); r.get('/b', show); app.use('/a', r)  // GET /b, right is GET /a/b
```

## Behavior

1. **One function gives the values of an expression,** for paths, verbs, handlers, route objects and lists: literal, constant, member of an
   object, element of a list, spread, `concat`, text joined with `+` or a template, a condition (both sides), an import. It uses the
   resolver that exists (`resolveRefs`) and adds no second one. Its answer says whether it is complete.
2. **A handler can be a member** of an object or of an instance, `c.show`, also from `module.exports = new C()`.
3. **A list gives one route for each element:** in the call, as a constant, from another file, in `for ... of`, `forEach` or `map` with a function
   written there. Path, verb and handler of one route come from the same element, so `r.path` and `r.handler` never mix two rows.
   `app[m]` and `app['get']` are read the same way.
4. **All functions of a handler list are handlers** in their order, as the arguments of a call are today.
5. **A pattern is a path.** A regular expression is shown as it is written.
6. **A mount joins its path.** When a router is handed to a call together with a path, its routes carry that path: in the same file or another
   one, nested, through `r.routes()`, with a list of paths, and with the prefix given when the router is made. Two mounts give two routes. What is
   handed over decides, a value that has routes of its own, and not the name of the method. A router that is mounted nowhere keeps its own path. A prefix that is not
   read gives the route with the path that is known, and a note.
7. **What is not complete leaves a note** at the call, as today, beside the routes that are read. A list or constant that is
   changed later (`push`, a second assignment) gives no route, only the note.
8. **Limits stay** as today: 128 routes for a place, 10,000 for a scan, mounts three levels deep or more. A circle ends with a note.

The special readers keep what only they can know: the order of logins and hooks, the request parts, the prefix of Fastify and Hapi plugins. Where the general
rule gives the same routes as `finiteRoutesAt` or `scanMounts` on all tests and saved applications, the older code is removed. Where it does not, the
pull request says why it stays.

**Entries get a new name** where today's path or verb is wrong (owner, 2026-12-16). Everything else about them stays, and the comparison lists old and
new names.

## Out of scope

- Code that runs before or beside the handler (`app.use(fn)`, `app.param`, Hapi `ext` and `pre`), a function whose registration is not read
  at all, and the note for every call that looks like a route: the next specification, which starts at the dangerous call.
- Next.js, decorators ([issue 237](https://github.com/zazzcode/zazzles/issues/237)), Python and PHP.
- No question, answer choice or protocol changes, and no saved field is added.

## Acceptance criteria

1. The 40 Express, 18 Hapi, 11 Fastify, 12 Koa, 10 Hono and 11 Restify forms of issue 271 are a table test with route, full path and record. All are
   right, except those that are out of scope (11 of them). Those keep what they have today.
2. Each rule 1 to 6 has the same test with an invented framework. It differs only in the limit `framework_unknown`.
3. Forms that must not give a route or a wrong pair stay without: `api.post(url, body)` of a client, `cache.get(KEY, done)`, a table whose rows
   are data, a list that is changed later.
4. Nothing that could hide a weakness: no record of the 13 saved applications or the 396 review samples is lost or moves closer to Protected. Renamed entries are listed. A login
   is credited to a route only as before.
5. 1,000 routes from a table, 300 mounted router files and a chain of 20 mounts stay within twice the time of the parent commit.
6. Full tests, `go vet`, and the documents that state the old limits are corrected.

## Tests

`route_values_test.go` (criteria 1 to 3) and the existing route, mount, guard and dynamic registration tests. Comparison and times are recorded in the pull request.
