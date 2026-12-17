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
8. **Limits:** 128 routes for a call, 64 handlers in one argument, 2,000 routes in a scan beyond the first one of each call (rows, lists
   and mounts), of which the first 128 of each file do not count, 3,300 such routes in a scan in all (review 3), 32 levels of mounts and 128 mounts for a router. A circle ends with a note; the mounts that are not followed get one note
   for each file, with their number. When a limit stops the routes of an Express call, or a limit of the scan those of any call, each route that the call already
   made carries the limit gap on its entry, and its access is `unresolved` with `access_guard_uncertain`, never `required`: the route that was not made perhaps has no login (review 4).
   The same holds for each route of a router when a limit leaves one of its mounts out, with the gap `router_mount_limit` (review 5).
   That a way was lost is kept with the router, also when no way to it is left, and each router mounted below it inherits it, in whichever
   order the files are read (review 1 of PR 308). The lost way reaches the router through one of its mounts, so a login in the route's own
   call, `r.post('/x', login, show)`, in a `use` of the route's own router, `r.use(login)`, or in a `use` that runs before every mount of the
   router (see below) stays `required`, with the gap. The login of a mount call is not credited (owner, 2026-12-17, review 1 of PR 311).

**Known limits,** without a note in the report:

- A list that is changed under another name, `const K = L; K.pop()`, or by a function that gets it, `strip(L)`, is read as it was written.
  A login in it is not credited (see below).
- In a loop with `break` each element counts as registered.
- A mount is read in a function that gets application and router only when a name is called that another file exports, and only for Express. In
  `m(app, r)` with a function of the same file, in `require('./m')(app, r)` and in `app.group('/v1', (g) => {})` the path stays without the prefix.

The special readers keep what only they can know: the order of logins and hooks, the request parts, the prefix of Fastify and Hapi plugins. The older
readers of literal tables and of mounts, `finiteRoutesAt`, `scanMounts` and `pathConfiguredMounts`, are replaced and removed.

**A login is credited** to a route only when it is written in the call that registers the route and stands before any part of that call that is
not read, as before, or when a `use` call without a path (or with `/`) surely runs before the route. A `use` call with a path counts only for a route
whose path the registering call writes as text; before a path that is a name, a member, an import, a row or the value of `app.route(...)` it perhaps
runs, as before a pattern (owner, 2026-12-17, review 5). Behind the `use` path the route text has to be plain: letters, digits, `/ - _ . ~ %`,
`:name` (with `?` only at the end) and `*`. Express reads anything else perhaps as a pattern, `/admin/?x` also matches `/adminx`, so the login
perhaps runs, unless the `use` path is the same text; a route whose text does not start with the `use` path stays without it. The cost: an
Express 5 optional part, `/admin/x{/:id}`, is `unresolved`, not `required` (owner, 2026-12-17, review 1 of PR 311). A `use` call on a receiver
that mounts the router counts only when every mount that the scan knows of the router, also one that a limit left out, is one that it guards
in that file. An export no longer counts as surely no mount: another file can mount the router without the login (review 1 of PR 311).
Such a `use` counts only for a router made in the file of that `use`: a router that arrives as a parameter or an import perhaps has
the login, because the file that makes it can also serve it or mount it without the `use` (owner, review 3 of PR 311). The cost: the
`setup(app, router)` style, a function that gets the application and the router and adds the login and the mount, gives `unresolved`
with `access_guard_uncertain`, also when nothing else mounts the router. Such a `use` also loses its middleware records: before an exported router a body parser or an input check of
`app.use` is not shown with the route's records, so a check of the input reads as `input_validation_unresolved` (review 2 of PR 311).
A login that the call reaches through a name, a list in a constant, a member, an import or a row, perhaps runs: the code can
change what a name holds in more ways than a list of them would hold (owner, 2026-12-17, review 2). Its access is `unresolved` with the gap
`access_guard_uncertain`; the route and its records stay.

**A login in a mounting call** counts in the innermost mount, for the routers behind it that are named by a default (or namespace) import of
another file. Any other login of that call, behind the router or behind a spread or a call that is not read (owner, 2026-12-17, review 3), or
of a mount of a router of the same file, of a named import, of `require('./r')` or of a router chosen by a condition, perhaps runs. Each router of a condition is mounted. In outer mounts a login is not credited.

**Entries get a new name** where today's path or verb is wrong (owner, 2026-12-16). Everything else about them stays, and the comparison lists old and
new names.

## Out of scope

- Code that runs before or beside the handler (`app.use(fn)`, `app.param`, Hapi `ext` and `pre`), a function whose registration is not read
  at all, and the note for every call that looks like a route: the next specification, which starts at the dangerous call.
- Next.js, decorators ([issue 237](https://github.com/zazzcode/zazzles/issues/237)), Python and PHP.
- No question, answer choice or protocol changes, and no saved field is added.

## Acceptance criteria

1. The 40 Express, 18 Hapi, 11 Fastify, 12 Koa, 10 Hono and 11 Restify forms of issue 271 are right with route, full path and
   record, except 14. Ten are out of scope and keep what they have today. Four need a rule of their own and are left for the table of facts for
   each framework: Hapi `options` as a function, a name before the path (Koa), `on()` (Hono) and an object as the path (Restify). Left for it
   too: a default value in the pattern of a loop, `{ p, v = 'put' }`, and rows read by index, `R[i].p`. The table test holds the forms by rule.
2. Each rule 1 to 6 has the same test with an invented framework. It differs only in the limit `framework_unknown`.
   The one exception is the mount in a function of another file, see the known limits.
3. Forms that must not give a route or a wrong pair stay without: `api.post(url, body)` of a client, `cache.get(KEY, done)`, a table whose rows
   are data, a list that is changed later.
4. Nothing that could hide a weakness: no record of the 13 saved applications or the 396 review samples is lost or moves closer to Protected. Renamed entries are listed. A login
   is credited to a route only when it is written in the registering call, and in a mount only for the routers behind it.
5. 1,000 routes from a table, 300 mounted router files and a chain of 20 mounts stay within twice the time of the parent commit.
6. Full tests, `go vet`, and the documents that state the old limits are corrected.

## Tests

`route_values_test.go` (criteria 1 to 3) and the existing route, mount, guard and dynamic registration tests. `router_mounts_test.go` holds
rule 6, the logins of mounts and mounts that grow. `route_reading_test.go` holds which login is credited, the limits and their notes.

## Results

Compared with the parent commit on 2026-12-16, without a request to a model:

| Forms that are right | Before | Now |
| --- | --- | --- |
| Express | 16 | 37 of 40 |
| Hapi | 5 | 14 of 18 |
| Fastify | 6 | 10 of 11 |
| Koa | 3 | 10 of 12 |
| Hono | 3 | 8 of 10 |
| Restify | 3 | 9 of 11 |

**13 saved applications:** 12 are unchanged. In `juice-shop` the entries `GET /` and `POST /` of one mounted router are gone, because the same routes
stand there as `GET /dataerasure` and `POST /dataerasure`. With them 7 records go. Four are the same input checks. Three are XSS records at
`render`, which existed because the template engine was not known without the mount. Under the right name the template is read: one route
keeps two XSS records at its variables, and the other template shows no request value. So criterion 4 is met in substance and not to the letter.

Times after review 4, on 2026-12-17, one scan at a time without a model; the parent as measured by review 4. The table it replaces was
measured before reviews 1 to 3.

| Time | Parent | Now |
| --- | --- | --- |
| `juice-shop` | 15 s | 13 s |
| 1,000 routes with constant paths | 3.6 s, 1,000 records | 4.6 s, 2,000 records |
| 1,000 routes with literal paths | 24.7 s | 4.5 s |
| 100 loops with 10 rows | 0.4 s, no route read | 0.7 s, 1,000 routes |
| One router mounted 3,000 times | 7.2 s | 0.7 s, 128 mounts and a note |
| A chain of 3,000 mounts | 63.4 s | 1.1 s, 32 levels and a note |
| One router mounted 200 times after `app.use(login)` (review 2 of PR 311; stage at 48421c3b as the parent) | 0.4 s | 0.1 s, 128 mounts and a note (over 120 s before the fix) |
| 200 generated router files of 5 routes, each imported with `require` and mounted 5 times (200 × 5 × 5) | 7.1 s, 5,000 routes, 10,000 records, 1.6 GB | 2.8 s, 4,300 routes, 8,600 records, 1.2 GB, 175 notes |
| 10 generated files, each with a table of rows | 0.2 s, no route read | 2.8 s, 3,480 routes, 1.1 GB |

The last two reach the limit of 3,300 routes in a scan. Each route made costs about 0.3 MB. The row of 200 generated files was measured
again after review 5 with the reviewer's generator, two runs each, against stage at the parent commit: 700 of its routes lie past the limit, and
each call that loses routes has a note.

After review 1 of PR 308 and review 1 of PR 311 (2026-12-17) the 13 saved applications give byte-identical results to stage, `juice-shop` in
13 s as before, and two runs are identical. The reviewers' cases change only where they should: the deep chain read in any file order, route
text that is not plain behind a `use` path, a `use` before the mounts of a router that is exported or mounted elsewhere, and the logins past a
mount limit (the route's call and its router's `use` stay `required`, a mount call's login does not).

After review 2 of PR 311 the 13 applications are still byte-identical to stage (`juice-shop` 14 s, stage 16 s in the same run), two runs
are identical, and of the reviewer's cases only the router handed to a function in another file changes: its routes, open mount or not,
are `unresolved` instead of `required`.

After review 3 of PR 311 the 13 applications are still byte-identical to stage (`juice-shop` 13 s, stage 14 s in the same run), two runs
are identical, and of the reviewer's cases only the routers that arrive as a parameter change: `setup(app, router)` with the router served
or mounted through a function elsewhere, and without anything else, is `unresolved` instead of `required`.
