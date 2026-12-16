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

## Behavior

1. **A server is followed from the call that makes it.** What a name means is decided by the one resolver of names, so a name in another
   function is another value. There is no search for names that look like a server.
2. **It goes on in each function of the project that gets it:** the plugin that `register` gets, and a function with the server as an
   argument. In a plugin the first parameter is the server. A package function that wraps exactly such a function is read through.
3. **The prefix of each `register` call is joined to the path.** `/` under a prefix is the prefix itself. A prefix that is not a literal
   keeps the entry and adds the gap `dynamic_path`.
4. **The evidence** of a route shows the call that makes the server and each `register` call on the way. Two registrations of one
   plugin give two entries with their own IDs. IDs and evidence of routes on a server at the top level do not change.
5. **Hooks:** those of the own plugin and of each server above it. The hooks of a Fastify plugin stay in it, unless a package function
   wraps it. A plugin under a condition, or one that is not read, gives `http_hook_unresolved`.
6. **A plugin that is not read gives one gap at its `register` call,** also one of a package. There is no list of packages: some of
   them load route files of the project.
7. **A server of which no route and no plugin is found gives one gap where it is made.** This covers the forms that nobody thought of.
8. Bounds: 8 plugins inside each other and 512 servers; behind them stands the gap of rule 6. A plugin that registers itself is read once.

No question, choice, protocol, saved field or status rule changes.

## Out of scope

The server in a class field, assigned later, or returned by a function and used elsewhere (rule 7 reports it). A plugin folder for
`fastify-cli`, where no call makes a server. Lists of routes and registrations behind other ones; they keep their gap.

## Tests

`node_servers_test.go` in `scan/internal/langjs`: each form with its records and gaps, other files, TypeScript, hooks of neighbors and of
the servers above, plugins of Hapi together, a prefix that is not read.

## Results
- 13 saved applications against `stage`: no change. None of them uses Fastify or Hapi, so the forms are held by the tests and by
  synthetic files.
- Generated files: 300 plugins in one file take 2 s and 120 MB, 200 plugin files 1 s and 350 MB, 100 wrapped plugins with a hook each
  1.5 s and 430 MB, because every route then shows 100 hooks.
- Paid, 9 requests with `gpt-6-luna`. The pass rule stood before the first request of the check. Four unsafe calls, in Fastify plugin
  files, a Hapi plugin and a Hapi server inside a function, are Confirmed. A query with a parameter and a program call without a shell
  are not; they get the same answer, "needs evidence", as the same code at the top level on `stage`.
