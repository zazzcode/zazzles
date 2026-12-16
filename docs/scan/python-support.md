# Python analysis

[Documentation](../README.md) · [Analysis rules](analysis/README.md) · [Python sample reports](../samples/README.md)

Zazzles analyzes a bounded Python subset through the same evidence, decision and reporting pipeline
as JavaScript/TypeScript. It reads source; it does not run the application, install its dependencies,
open its database, or make the outbound requests found in the code.

[Build the scanner](getting-started.md#compile) and configure a decision-model provider before running
the security assessment. [Provider setup](decision-models.md#credentials-and-local-environment)

```sh
./bin/scan --routes --json /path/to/python-app
./bin/scan --analyze --judge openai --entry server/routes.py --output-dir /path/to/findings /path/to/python-app
```

Omit `--entry` to discover all supported registration files, including mixed JS/TS/Python repositories.
The output directory receives `<app>/run-<id>/findings.json`, `findings.html` and `findings.sarif`.
The judge assesses supported claims from bounded source evidence. For local development
and troubleshooting, use [offline evidence inspection](running-scans.md#offline-development-and-troubleshooting).

| Area | Implemented subset |
| --- | --- |
| Entries | Verified Flask/Blueprint, Quart and FastAPI decorators, bounded generated Flask add_url_rule/FastAPI registrations, separate verified generated-route application mounts, RESTX Resource methods; Django URLconf, Falcon, Bottle, Pyramid and aiohttp route registrations and WSGI dispatch, with the [forms below](#entries-and-request-values) |
| Sources | Flask args/form/values/JSON/cookies/headers/data/files/session; the members of the same names except `session`, and `GET`, `POST` and `META`, of the request in Django, Pyramid, Bottle, aiohttp and Falcon handlers; Falcon `get_param`, aiohttp `request.rel_url.query`, RESTX payload, FastAPI parameters; HTTP response text is a separate source |
| Flow | Assignments/reassignments, f-strings, percent/format/concatenation, output alternatives, bounded direct helpers and local imports; explicit request-method guards exclude impossible method branches |
| SQL | sqlite3 connection/cursor provenance, SQL text versus parameter tuple/list, statement construction and separate validation evidence |
| Validation | Policy-backed standalone field judgments and SQL facets; actual handler/helper guards and matching forms' field requirements are evidence. A browser constraint is not server enforcement. Missing policy stays uncertain. |
| Logging | Unshadowed print/logging bindings, credential/personal field hints, HTTP credentials, literal email and verified database-result candidates; length/presence/comparison controls |
| XSS | Flask HTML string returns, render_template/render_template_string, Jinja template variables and source construction, safe/Markup/escape/forceescape, autoescape blocks, explicit FastAPI HTML, `jinja2.Environment` file templates, Django and Pyramid responses, aiohttp and Falcon responses with a literal HTML content type, Quart and Bottle string returns, WSGI appends under a dispatch test for a literal HTML response, bounded sqlite table/field stored-origin links |
| Browser XSS | Literal inline scripts in resolved templates reuse the browser adapter. Canonical versioned code.jquery.com script tags establish bounded jQuery bindings; input val() → append()/html() and nested callbacks are modeled. Native DOM append(string) is text. |
| Deserialization | Verified Pickle, PyYAML and jsonpickle calls, with exact-version loader defaults, data paths and controls ([analysis rules](analysis/deserialization.md#python)) |
| Command | `os.system`, `os.popen` and `subprocess.run/Popen/call/check_call/check_output` ([command rules](analysis/command-injection.md)) |
| Path | `open`, `io.open`, `pathlib` reads and writes, `tarfile` and compressed-file opens, `os.remove`, Flask `send_file`/`send_from_directory`, `FileResponse`, `shutil` copies and moves, `TarFile.extractall` ([path rules](analysis/path-traversal.md)) |
| Upload | Werkzeug `FileStorage.save` on a `request.files` value ([file upload rules](analysis/file-upload.md)) |
| Code and templates | `eval`, `exec` and `compile`; `jinja2.Template`, `render_template_string` and Mako `Template` take a template-source operand ([code injection rules](analysis/code-injection.md)) |
| Redirect | Flask and Django redirects, Starlette/FastAPI `RedirectResponse` and aiohttp redirect exceptions ([redirect rules](analysis/open-redirect.md)) |
| SSRF and outbound | Request-influenced URL slots for requests/httpx functions and urllib.request.urlopen; method/body/response slots stay separate ([SSRF rules](analysis/ssrf.md)) |

SQL construction is a practice finding independently of an injection judgment. Bound parameters
protect their data slots, not interpolated identifiers. Input-validation policy, injection protection,
HTML context and sensitive-data classification remain distinct questions.

Default Flask/Jinja escaping is trusted only in HTML text and quoted non-active attributes with a
verified binding and supported configuration. Script, URL, style, custom filters/options and unresolved
origins stay Review. Markup and safe mark text as trusted; applying escape to a trusted value does
not necessarily escape it. Forceescape and an already-escaped value are distinct controls.

Stored links use supported literal sqlite table/column writes and reads, retaining writing entries,
source hashes and transfer evidence. They are potential field flows, not proof that a particular row
was written or a deployed database matches the source. Row identity, migrations, arbitrary SELECT
projections/joins, ORM dispatch and mutation remain limitations. Unlinked origins remain Review.

Helper expansion is bounded to depth 3 and 24 calls per route, source files to 2 MiB, dependency paths
to 64 and transfers to 48. Loops, comprehensions, custom decorators, dynamic mounts, arbitrary
exceptions/heap aliases, template inheritance/macros and library extensions are incomplete. Reached
bounds and unresolved pre-use calls remain visible and cannot establish protection. Source-only
exception paths carry explicit preconditions; runtime feasibility still needs separate confirmation.

Scan time grows quickly with the number of independent optional branches in one handler. A handler
that adds 22 optional request filters to one query scans in seconds; 26 take more than a minute, and
each further filter multiplies the time. The same handler in JavaScript scans in under a second.

### Entries and request values

A Django, Falcon, Bottle, Pyramid or aiohttp handler is an entry only when it is defined in the
module that registers it. A Django view imported into `urls.py` (`from . import views`, then
`path("run/", views.run)`) gives no entry and no record. Bottle entries come only from
`app.route(path, method, callback)`; the `@route` and `@app.route` decorators give no entry, and a
method written as a string (`"POST"`) instead of a list (`["POST"]`) gives a `GET` entry. aiohttp
entries come only from `web.get(path, handler)` and `web.post(path, handler)`, not from
`app.router.add_get`, `add_route` or route-table decorators. Pyramid entries come only from
`config.add_route` with `config.add_view(view, route_name=...)`, the view as the first positional
argument, on a variable set by `config = Configurator()`, not from `with Configurator() as config:` or `@view_config`.

A WSGI application gives entries when it picks its handler from a table by the request path:

```python
PAGES = {"/show": show, "/list": list_all}

def application(environ, start_response):
    page = PAGES.get(environ["PATH_INFO"])
    return page(environ, start_response)
```

Each item of the table is one entry, and the handler of that item is followed. The application is a function at module level that can
be called with two arguments: further parameters have a default. It calls the second parameter, under this or another name, or hands it
to a handler, also as a keyword argument. The table may have any name. It stands in the same or an imported module, and is
a dictionary of functions, or a dictionary whose values are dictionaries or lists of functions, or of names that a function of the
project turns into a function. The path may be split, stripped or passed to a function of the project first. `environ["QUERY_STRING"]`,
`environ["PATH_INFO"]` and the same names with `environ.get` are request values. When another function can run instead, as in
`PAGES.get(path, missing)`, it is followed in each entry too. If it cannot be followed, for example an object of a class, a lambda or a
function of a library, the entry has the gap `python_dispatch_unresolved`. It has the same gap when the application also calls a
function that the path does not select, as in `PAGES[desk]["audit"](environ, start_response)`.

**The start of a path can be missing.** The path of an entry is the key of the table. A start such as `/api` is added only when the
application compares it as a text in a condition around the read, or in an earlier `if` that returns: `path.startswith("/api/")`,
`parts[0] == "api"`, `parts[0] != "api"` or `case "api"`. A start that the code treats in any other way is missing, and no gap says so.
For example:

- a web server or another application adds it;
- a function checks or removes it and returns the rest;
- the code compares it with a value that is not a plain text;
- it has two parts that are compared one after the other: only the first one is added.

The report gap `python_wsgi_paths_unresolved` at the application says that paths have no entry:

- No path is found: the application only tests the path with `if`, its table is filled at run time, is a list of pairs or a local
  variable, it reads the path with a library, as in `Request(environ)`, or it is too long to be read. Its handlers have no gap of their
  own.
- Only a part is listed: a key or a value of the table cannot be read, other code handles a path beside the table, such as
  `if path == "/admin"`, a function that gets the path is more than four calls away, or one table is read under two starts. A library
  that gets both parameters beside the table counts too, as in `return NotFound()(environ, start_response)`, also when it only answers
  that a page is missing. Each entry then has the gap `python_dispatch_unresolved` too.
- The table can change after its definition, as with `PAGES["/show"] = other`. The change is not read, so a listed path can have another
  function. The entries of this table have the same gap.

Decorated functions, lambdas and classes as handlers are not read.

A function counts as a WSGI application only when it uses both parameters and something shows the WSGI standard: the second parameter has
the name `start_response`, the first one is read with a key of the standard such as `PATH_INFO`, or the second one is called with a status
such as `"200 OK"` or a list of headers such as `[("Content-Type", "text/html")]`. Another list, an empty one and a request header
(`HTTP_...`) show nothing. An application without such a sign gives neither an entry nor a gap. For example:

- an application class, or an application inside another function;
- a function that takes both parameters as `*args`;
- `def app(env, reply)` that only gives `env` and `reply` to a library;
- an application in a project where no file names `start_response` or an environment key.

A request value is read only under the names in the Sources row, and in a WSGI application under the two names above. Not read are Bottle's
`request.query`, `request.forms` and `request.params`, Pyramid's `request.params`, `json_body` and
`matchdict`, aiohttp's `request.query`, `match_info`, `await request.post()` and
`await request.json()`, Django's `request.COOKIES`, `request.FILES` and `request.body`, Falcon's
`req.params`, `get_header` and `media`, and `request.session` in all five.

`--routes` lists Flask, Quart, FastAPI and RESTX routes only; the other adapters'
entries appear in `--analyze`.

### When the analysis of a file fails

A failure of the scanner in one module or one entry does not end the scan. The report keeps what was complete and holds the gap
`python_analysis_failed` with the position and the kind of failure. Other entries are complete. Treat the named module or entry as not
fully analyzed.

### Families without Python support

Python has no adapter for the `nosql`, `pollution`, `exposure`, `mass-assignment`, `authorization`,
`account` and `configuration` families. A PyMongo query, a Flask `debug=True`, an unauthenticated
`DELETE` route or an MD5 password digest gives no record of those kinds. Dependency vulnerabilities
are reported by [Dependency Audit](../audit/README.md). See the
[Python evaluation](../../.zazz/evaluation/python-support-results.md) for actual sample coverage,
comparator observations and remaining gaps.

Library contracts: [Flask templates](https://flask.palletsprojects.com/en/stable/templating/),
[sqlite3 parameters](https://docs.python.org/3/library/sqlite3.html#sqlite3.Cursor.execute),
[FastAPI HTML responses](https://fastapi.tiangolo.com/advanced/custom-response/#html-response),
[MarkupSafe escaping](https://markupsafe.palletsprojects.com/en/stable/escaping/).

The shared [trace judgment design](../../.zazz/architecture/trace-judgment.md) documents evidence
roles, trace/control edges, exact named-field policies, model consistency gates and reporting.
Verified Psycopg 2/3, PyMySQL and MySQL Connector cursor bindings use driver-specific
parameter contracts. SQLite storage correlation remains SQLite-only. Request aliases and
relative package imports are bounded; variadic helper binding stays explicit uncertainty.
Constant Jinja templates require autoescaping for substituted HTML variables; `.render()` alone
does not establish XSS protection. Reports provide source-specific preservation, repair or
investigation guidance according to the final claim status. Only Protected is green.

## Finite generated HTTP routes

Finite source-backed registries, local registration factories and captured literal values can
expose generated Flask GET/POST and FastAPI GET handlers. Selected local module/member inventories
and supported name transformations are derived from parsed source, without importing Python modules
or executing discovery/reflection. Every registration retains generation, member, factory and mount
provenance; different application instances and closure values have separate contexts.

Nested local callbacks preserve captured request values and actual argument bindings, including
SQLite connections returned by helpers and cursors passed to callbacks. SQL construction uses the
executable-text slot; a separate bound parameter does not repair interpolated SQL. Constant setup
queries do not become request-controlled findings. Literal factory conditions exclude impossible
raw-output branches while unknown conditions remain explicit.

Discovery is bounded to 128 generated registrations per site before mount projection, finite loops
of 128 members, eight discovery-factory levels, 10000 syntax steps per registration module and 10000
new entry/binding/context records per scan. Runtime helper depth 3 / work 24 and existing path/transfer
limits remain. Unsupported registry/member mutation, shadowed lookups, unresolved callbacks,
external members and reached bounds leave gaps; absence of a use is not evidence of protection.
The source-backed glob/member subset is an analysis of selected files, not general Python reflection.
Other VulnPy families remain outside this subset.
