# 13 — Handlers, wherever they are registered

Branches `scan-handler-registration` (13a) and `scan-unknown-frameworks` (13b), base `stage` after wave 1. Wave 2, beside the flow lane. Patterns 12 to 14.
Parent: [plan](README.md) · [shared contract](contract.md)

## 1. Capability

An entry is found when a function is registered for a path: in a function that builds the application, from a table, for a handler that lives in another module or in a class, with or without a wrapper. A framework that Code Scan does not know still gives
entries, with a note.

## 2. Why

A Flask application that is created in a function, the form its documentation recommends, gives an empty and clean report. So does a Django project whose views are in `views.py`, the usual place
([patterns 12 to 14](01-patterns.md#12-registration-in-a-function-a-chain-or-a-table)). No other analysis can make up for a missing entry.

## 3. Required reading

[Shared contract](contract.md) · [entry adapters](../../../../docs/scan/analysis/README.md#entry-adapters) · [common entry dispatch](../../../architecture/common-entry-dispatch.md) · the boundary on connectors in the
[learnings index](../../../learnings/detection-generalization/README.md). Code: `langjs/analysis.go:105-133`, `langjs/modules.go:183-264`, `langjs/routes.go`, `langjs/route_analysis.go`, `langjs/router_mounts.go`,
`langjs/dynamic_registrations.go`, `langjs/express_passed_receiver.go`, `langjs/node_http.go`; `langpy/routes.go:37-342`, `langpy/entry_adapters.go`, `langpy/dynamic_registrations.go`, `langpy/dynamic_factories.go`;
`langphp/entries.go`, `langphp/symfony_entry.go`; `analysispacks/select.go:113-160` (which input components a framework name selects).

## 4. Behavior

### 4.1 The application object

- The receiver of a registration is followed as a value: created in a function, returned by it, passed to another function, held in a field or a closure, or taken from a project module. This uses the binding of helper parameters that exists (`passReceivers`, `invoke`).
- A function that builds an application is read once for each call site, and once alone if no call is found. Registrations inside are entries either way.
- The chain `app.route(path).get(h).put(h)` is standalone fix S3. If it is not merged, it is part of this specification.
- A loop over a literal table, also with a method name from the table (`app[r.method](r.path, r.handler)`), gives one entry for each item, up to the limits of today.

### 4.2 The handler

- The handler is resolved as any function of the project: imported name, module member, static or instance method, `bind`, a class with one method for each HTTP verb.
- Django: `path`, `re_path` and `url` accept a view of any module; `include(...)` adds its prefix; `V.as_view()` gives one entry for each verb method. `app.add_url_rule` and `MethodView` of Flask work the same way.
- A wrapper from the project is followed (today in JavaScript). A wrapper from a package that receives the handler as its only function argument gives an entry with the handler's body and the gap `handler_wrapper_unknown`. Its records are never Protected because of the wrapper.
- A decorator between the route and the function behaves as the wrapper.

### 4.3 Server callbacks

- WSGI and ASGI define the callable: two parameters, the second is called with a status and headers; or three for ASGI. Such a function is an entry `* <any path>` when the project passes it to a server or exports it under the name that the standard uses, `application` or `app`. `environ`, its query string and body
  are sources. The registry expansion of today stays for callables that pick a function by path, without its fixed name (standalone fix S6).
- `http.createServer(f)` of Node gives an entry with the request and response parameters of today's Node adapter.

### 4.4 A framework nobody knows

A **registration form** is: a call or decorator whose receiver or function comes from a package, with a literal text that begins with `/` (or a literal route table) and one function of the project. That is enough for an entry with framework `unknown`:

- The method name gives the HTTP verb if it is one, otherwise `*`.
- Every parameter of the handler, and every object imported from the same package and read inside the handler, is a source of kind `framework_value`: "may hold request data". Its shape is `any`.
- The entry has the gap `framework_unknown` with the package name. Every record of the entry carries it. It bars Protected, and the status is at most Review.
- The HTML report shows these entries with the note "Framework not known to Code Scan. Parameters of the handler are treated as request data."
- A known framework always wins. A registration that a connector already reads makes no second entry.

### 4.5 Nothing found

If the project imports a package that is known to serve HTTP in our connectors, or a registration form appears, and no entry came out, the report says so at the top with the positions. An empty report of a web project is never clean.

## 5. Cost and bounds

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Building functions | helper steps, once for each call site | 32 call sites, 8 levels, the registration limits of today (10,000 steps for each module) | gap on the report |
| Unknown registrations | one look at each call with a path text and a function | 1,000 entries for each project | gap with the count |

More requests: records of known families in new entries. For a project that was empty before, this is the whole scan. Records of unknown frameworks are sent to the model as others are; their status stops at Review. The pull request gives the count for each application.

## 6. Tests

| Form | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Application built in a function, returned, passed to a module that registers | yes | yes, also Blueprint and APIRouter in the function | does not exist for files; Symfony routes are configuration |
| Table, loop, computed verb | yes | yes | does not exist |
| Handler in another module, class method, static method, class with verb methods | yes | yes, with the same-file view of today as control | Symfony today |
| Wrapper from the project, from an invented package; two decorators | yes | yes | does not exist |
| Server callback | `http.createServer` | WSGI, ASGI, and a two-parameter function that is no server callback | every file is an entry |
| Invented framework: method call, decorator, static call; a command, a query and an output in the handler | yes | yes | yes, with a closure and with `[Class, 'method']` |
| Not a registration: `cache.get('/key', f)`, `fs.watch('/tmp', f)`, `fetch('/x').then(f)`, a test client | no entry, or an unknown entry that the comparison shows to be rare | yes | yes |

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Rows of patterns 12 to 14 have no `now` | `TestParity` |
| AC-2 | The invented framework gives entries and Review records in three languages, with the note in JSON and HTML | Package and report tests |
| AC-3 | No entry or record is lost, no entry appears twice | `recorddiff` |
| AC-4 | Unknown entries on the saved applications: each one is a real registration, or the form of 4.4 is made narrower and this file is corrected | Offline comparison by the lead |
| AC-5 | A web project without entries shows the notice | Report test |
| AC-6 | Scan time rises at most as the contract allows for applications whose entries did not change. For others, steps for each entry are reported | Offline comparison |

## 8. Measurement

New records of known frameworks: at most 60 requests, standard pass rule. Records of unknown frameworks: 30 requests on fixtures with invented names, to see that the model answers without the framework's name. Pass: at most 3 of 30 `unknown` or contradictory answers on vulnerable forms. Status stays Review whatever the result.

## 9. Documents

Entry adapters in the [analysis guide](../../../../docs/scan/analysis/README.md#entry-adapters), [Python](../../../../docs/scan/python-support.md) and [PHP support](../../../../docs/scan/php-support.md), [interpreting results](../../../../docs/scan/interpreting-results.md): the unknown
framework note.

## 10. What stays specific, and why

The connectors of known frameworks. They say exactly which value is a query field, a body or a path part, how it is parsed and which middleware ran. That precision allows Confirmed and Protected. For an unknown framework the rule of 4.4 applies: entries, records, Review, a visible note. No new connector is added. The fixed
registry name in WSGI goes.

## 11. Size

About 48 counted files. Two pull requests: 13a with 4.1 to 4.3, 13b with 4.4 and 4.5 on top.

## 12. Change log

- 2026-12-15 · Drafted.
