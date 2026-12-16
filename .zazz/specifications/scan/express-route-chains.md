# Read the handlers of an Express route chain

## Capability and authorization

Owner direction, 2026-12-15: fix this early, before the user pages. It is fix S3 of the detection parity plan
([standalone fixes](detection-parity/standalone-fixes.md#s3-chained-route-registration)) and follows its
[shared contract](detection-parity/contract.md). Branch `scan-express-route-chains`, one draft pull request to `stage`.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md), [code structure](../../standards/code-structure.md),
[evidence rules of decision-model requests](../../standards/decision-model-requests.md) and the
[HTTP input guide](../../../docs/scan/analysis/node-inputs.md#supported-http-boundary).

## Problem

```js
app.get('/plain', (req, res) => exec('ls ' + req.query.a))        // found
app.route('/one').get((req, res) => exec('ls ' + req.query.b))    // no entry, no record, no gap
```

`--routes` lists both. `routesFromCall` (`scan/internal/langjs/routes.go`) reads a chain correctly. `--analyze` drops it, because the
walk in `analysis.go` and the readers after it accept only `<name>.<verb>(...)`. They also assume three things that are false in a chain:

| Assumption | In a chain |
| --- | --- |
| Handlers start at argument 1 | They start at argument 0; the path belongs to `route()` |
| The start of the call gives its order | Every verb call of a chain starts at the same byte, at the receiver |
| The text of the call is the text of the registration | The call of a later verb contains the handlers of all earlier verbs |

## Behavior

1. **One reader of a registration.** One function in `langjs` turns a call into receiver, paths, first handler argument, position and
   evidence, for `<receiver>.<verb>(path, ...)` and for `<receiver>.route(path).<verb>(...).<verb>(...)`. Every reader of Express
   registrations uses it. No reader gets its own second rule for chains. `routeChainPath` and the chain walk in
   `sameGeneratedRoute` use it too, where that leaves their results equal.
2. **Entries.** One entry for each verb and path, also for `all`, for a path array, for an application and a router, for a receiver
   passed as a parameter, and below a mounted router with the mount prefix. Several handlers of one verb behave as they do in
   `app.get(path, a, b)`. A comment is no handler. A verb whose first argument is a literal path names its own path and is no part of
   the chain: in Hono, `app.route('/a', sub).get('/b', h)` registers `/b`, and `--routes` lists it.
3. **Verified receivers only.** The base of the chain must be a receiver that the direct form accepts today. A chain on any other
   object gives nothing.
4. **Order as Express runs it.** For one verb, the stages before its last handler are the applicable `use` registrations, then the
   handlers of earlier `all` calls and earlier calls of the same verb in the chain, then its own earlier arguments. A later call, and a
   call of another verb, never counts as a stage or a guard. A stage of the chain is credited by the rules that the
   direct form has for its own arguments, not by looser ones. The position of a verb is that of its name. What stands before the
   chain is decided by the start of the chain, so a `use` call inside a handler of the chain is never credited. A handler that is not
   the last one is credited only with what runs before it. The direct form also credits it with itself and the arguments after it;
   that is wrong for a guard, but item 7 keeps it.
5. **Evidence of one verb.** The registration evidence of a verb shows the `route(path)` call and that verb with its arguments. It does
   not show the handlers of another verb as if they were its own. Entry IDs differ for every verb.
6. **Nothing silent.** On a verified receiver, a chain with a path that is not a literal gives the report gap `dynamic_path` at the
   `route()` call. A `route(path)` result that is stored, passed or returned instead of being chained gives the report gap
   `route_object_unresolved`. The same gap is given when the result of the last verb is kept, because it is the same route object.
   One gap for each `route()` call, also in a router file that is read only because a selected file mounts it. A chain in a loop over a
   literal table is expanded as the direct form is. Verbs that the direct form does not read (`options`, `head`) and a chain behind
   another call (`app.use(a).route('/x')`) stay silent, as the direct form does: fix S13.
7. **Nothing else changes.** Entries, records, requests and IDs of direct registrations stay byte for byte. Chains that the reader of
   generated REST endpoints already uses as guards keep that effect, and are listed next to the generated endpoint, as the direct
   form is. A chain before a direct registration of the same path is not added to the evidence of that registration.
   A new gap `dynamic_path` keeps a logging check of the same file from being called complete, as that gap does everywhere.

No question, choice, protocol, saved field or status rule changes.

## Out of scope

Following a stored route object, a chain of `use` calls, registrations on a path that is not a literal in the direct form, and
frameworks other than Express. [Handler registration](detection-parity/package-1-following-code/13-handler-registration.md) owns
general registration.

## Tests

In `scan/internal/langjs`, small sources with invented names. No name from a saved application.

| Case | Expected |
| --- | --- |
| `get` and `put` in one chain, each with its own command call | Two entries, one record each, different IDs |
| The same two handlers registered directly | The same kinds, sources and statuses as the chain |
| `all(guard).post(h)`; `post(h).all(guard)`; `get(guard).post(h)` | The guard counts for `post` in the first only |
| `post(guard, h)`; `post(guard).post(h)` | The guard counts in both |
| Router in the same file, router mounted from another file, two mounts of one router, receiver as a parameter | As the direct form |
| Path array; multi-line chain with comments between the calls | One entry for each path and verb |
| Upload middleware, error handler and response rendering in a chained handler | The same records as the direct form |
| Chain on an object that is not a verified receiver; shadowed receiver | As the direct form |
| Path from a variable; stored route object | One gap each, no entry |
| Comment before, between and after the handlers | No handler, no second entry, the same records |
| Gaps of a mounted router with only the mounting file selected | As without a selection |
| Evidence of the second verb | Does not contain the body of the first handler |

A property test registers every handler of a table both ways and compares kinds, sources, gaps on the record, access and statuses.

## Acceptance

1. The tests above pass, with the checks of the [contributor guide](../../../docs/contributing.md#verification).
2. Offline comparison of all saved applications, parent commit and head: no record lost, no changed request of an unchanged record,
   every new entry and record explained.
3. Paid check: the new records of the one saved application that uses chains, and of one synthetic application. Before the first
   request the run log holds the exact count and the pass rule. At most 30 requests with `gpt-6-luna`, standard
   [pass rule](detection-parity/contract.md#5-measurement-with-the-model).
4. Pages that state the limit are corrected in the same pull request: detection capabilities, running scans, the HTTP input guide
   and the limitation text of the report. S3 is marked as done in the plan.
5. Scan time of the largest saved application rises by at most 5%.
