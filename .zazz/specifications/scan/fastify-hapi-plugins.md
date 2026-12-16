# Fastify and Hapi: routes in plugins and on servers made in a function

## Capability and authorization

Fixes S15 of the [standalone fixes](detection-parity/standalone-fixes.md#s15-fastify-and-hapi-routes-in-a-plugin-or-on-a-server-made-in-a-function),
ordered by the owner on 2026-12-16, under the [shared contract](detection-parity/contract.md). Branch `scan-fastify-hapi-plugins`, one
draft pull request to `stage`.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md) and the [HTTP input guide](../../../docs/scan/analysis/node-inputs.md#supported-http-boundary).

## Problem

Plugins and a server inside a function are the usual way to write such an application. Neither gave an entry, a record or a gap, so a
report could look clean although no handler was read:

```js
async function routes(f) { f.get('/x', h) }
app.register(routes, { prefix: '/v1' })
const init = async () => { const server = Hapi.server(); server.route({ method: 'GET', path: '/x', handler: h }) }
```

## Approach, and why

Finding a route does not depend on knowing the server: [routes without the name of a framework](general-node-routes.md) are found by the form of the
call. This specification adds what belongs to Fastify and Hapi: the prefix and the hooks of plugins. For that the usual ways of a server are followed. A
way that is missing costs the prefix and the hooks, not the route. Add one only when it is common in real code, and no lists of harmless uses or
of packages. What was tried before: [routes of Node servers](../../learnings/detection-generalization/finding-routes-of-node-servers.md).

## Behavior

1. **A server is followed from the call that makes it** to the names that mean it: a variable, an import, `require`, and the result of a project
   function, `const app = build()`. What a name means is decided by the one resolver of names; there is no search for names that look
   like a server.
2. **It goes on in each function of the project that gets it:** the plugin that `register` gets, and a function with the server as an
   argument. In a plugin the first parameter is the server. Calls behind each other, `app.register(a).register(b)`, are read.
3. **The prefix of each `register` call is joined to the path.** `/` under a prefix is the prefix itself. A prefix that is not a literal
   with a `/` at its start keeps the entry and adds the gap `dynamic_path`. A plugin behind `fastify-plugin` gets no prefix. For Hapi the
   prefix of a list item counts when the item has its own `routes`, otherwise that of the options.
4. **The evidence** of a route shows the call that makes the server and each `register` call on the way. Two registrations of one
   plugin give two entries with their own IDs. IDs and evidence of routes on a server at the top level do not change.
5. **Hooks** count on the name that the route stands on: those of the own plugin and of each server above it. The hooks of a Fastify
   plugin stay in it, unless `fastify-plugin` wraps it. A hook counts only when it surely runs before the route or the `register` call, by the
   rule for [Express guards](express-dropped-routes.md#behavior-guards), rule 9. Otherwise the record has the gap `http_hook_unresolved`.
   Two results of one `build()` are two servers. So a hook under another name of the server, or on something that is not known, is not
   counted, and the record gets the same gap.
6. **A route on something that is not followed** is read as a route of an unknown framework.
7. **Code of a package that gets the server** leaves the gap `node_route_unresolved`, and `http_hook_unresolved` on the records of the server, because
   it can add routes and hooks. The same holds for a plugin that is not read.
8. Handlers and hooks that a plugin defines itself are read there, also when the file has a function of the same name at the top. This
   check of names holds for Express too: a local value with the name of a function at the top gives `unresolved_handler`, not that function.
9. Bounds: 8 plugins inside each other and 512 servers in functions; behind them stands the gap of rule 7. A plugin that registers itself is
    read once.

No question, choice, protocol, saved field or status rule changes.

## Out of scope

- Prefix and hooks of a server in a class field, assigned later, or handed on in an object, and of a plugin folder for `fastify-cli`: the routes are
  read with framework `unknown`. Lists of routes leave a gap ([issue 264](https://github.com/zazzcode/zazzles/issues/264)).
- An import of `./routes.js` that means `routes.ts`: the plugin gives its gap ([issue 265](https://github.com/zazzcode/zazzles/issues/265)).

## Tests

`node_servers_test.go` in `scan/internal/langjs`: each form with its records and gaps, other files, TypeScript, hooks of neighbors and of
the servers above, two results of one function, plugins of Hapi together, a prefix that is not read, and calls that look like a route on
something that is not known.

## Results
- 13 saved applications against `stage`: no change. None of them uses Fastify or Hapi, so the forms are held by the tests and by
  synthetic files.
- Generated files: 300 plugins in one file take 0.4 s and 120 MB, 200 plugin files 1 s and 330 MB, 100 wrapped plugins with a hook each
  1.9 s and 380 MB, because every route then shows 100 hooks. A test file with 500 servers takes 1.6 s; the first version needed 50 s.
- Paid, 9 requests with `gpt-6-luna`. The pass rule stood before the first request of the check. Four unsafe calls, in Fastify plugin
  files, a Hapi plugin and a Hapi server inside a function, are Confirmed. A query with a parameter and a program call without a shell
  are not; they get the same answer, "needs evidence", as the same code at the top level on `stage`.
