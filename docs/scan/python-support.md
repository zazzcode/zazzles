# Python analysis

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Python sample reports](../samples/README.md)

This page lists which entries and request values Code Scan reads in Python, what is checked there, and
the limits. It reads source only. It does not import modules, install packages or open a
database.

[Build the scanner](getting-started.md#compile) and
[set the key of a provider](decision-models.md#credentials-and-local-environment). Then
[run a scan](running-scans.md#run):

```sh
./bin/scan --routes /path/to/python-app
./bin/scan --analyze --judge openai --output-dir /path/to/findings /path/to/python-app
```

## Entries and request values

An entry that has none of these forms is not found, and code that only it reaches is not checked.

| Framework | Entries | Request values that are read |
| --- | --- | --- |
| Flask | Decorators of the application and of a Blueprint, [generated routes](#finite-generated-http-routes) | Route parameters (`<name>`), `request.args`, `form`, `values`, `json`, `get_json()`, `cookies`, `headers`, `data`, `files`; `session` |
| Flask-RESTX | Methods of a `Resource` | As Flask, and `api.payload` |
| Quart | Decorators | Route parameters, `request.args`, `form`, `values`, `json`, `get_json()`, `cookies`, `headers`, `data`, `files` |
| FastAPI | Decorators, [generated routes](#finite-generated-http-routes) | Parameters of the handler |
| Django | `path(...)`, `re_path(...)` and `django.conf.urls.url(...)` in the URLconf, when the view is defined in the same file | Route parameters (`<name>`, `<str:name>`), `request.GET`, `POST`, `META`, `headers` |
| Falcon | `add_route` with a resource | `req.get_param`, `cookies`, `headers` |
| Bottle | `app.route(path, [methods], callback)` | Route parameters, `request.GET`, `POST`, `json`, `files`, `cookies`, `headers` |
| Pyramid | `config.add_route` with `config.add_view(view, route_name=...)`, on `config = Configurator()` | `request.GET`, `POST`, `cookies`, `headers` |
| aiohttp | `web.get(path, handler)` and `web.post(path, handler)` | `request.rel_url.query`, `cookies`, `headers` |
| WSGI | Only an application that picks its handler from a registry in a variable named `TRIGGER_MAP` | Query string values read with `parse_qs` |

**Entries that are not found:**

- Django, Falcon, Bottle, Pyramid and aiohttp: a handler that is defined in another module than its
  registration. A Django view imported into `urls.py` (`from . import views`, then
  `path("run/", views.run)`) gives no entry and no record.
- Django: a regular expression with groups.
- Flask: `app.add_url_rule(path, view_func=handler)` outside a loop or a factory. It leaves the gap
  `python_registration_unresolved`.
- Bottle: the `@route` and `@app.route` decorators. A method written as a string (`"POST"`) instead of a
  list (`["POST"]`) gives a `GET` entry.
- aiohttp: `app.router.add_get`, `add_route` and route-table decorators.
- Pyramid: `with Configurator() as config:`, `@view_config`, and a view that is not the first positional
  argument.
- Any other WSGI application.

**Values that are not read:**

- Flask: `request.get_data()`, `path`, `url`, `query_string` and `view_args`. Quart: `session`.
- Django: `request.COOKIES`, `request.FILES`, `request.body` and `request.session`.
- Falcon: route parameters (`{name}`), `req.params`, `get_header` and `media`.
- Bottle: `request.query`, `request.forms`, `request.params` and `get_cookie`.
- Pyramid: `request.params`, `json_body`, `matchdict` and `session`.
- aiohttp: `request.query`, `match_info`, `await request.post()` and `await request.json()`.

`--routes` lists Flask, Quart, FastAPI and RESTX routes only. The others appear with `--analyze`.

## What is checked

The [class table](detection-capabilities.md#vulnerability-families) shows which weaknesses are read
in Python. Each links to its page with the recorded forms, the Review cases and the gaps. The exact
Python calls are in the analysis guides: [SQL](analysis/database-injection.md#python-adapter) ·
[XSS](analysis/xss.md) · [commands](analysis/command-injection.md) ·
[paths](analysis/path-traversal.md) · [uploads](analysis/file-upload.md) · [code and
templates](analysis/code-injection.md) · [redirects](analysis/open-redirect.md) ·
[SSRF](analysis/ssrf.md) · [deserialization](analysis/deserialization.md#python) ·
[logging](analysis/sensitive-data-logging.md#python-sources-and-bindings) · [input
validation](analysis/input-validation.md).

Details that apply to Python only:

- **SQL.** `sqlite3`, Psycopg 2 and 3, PyMySQL and MySQL Connector are known drivers. The text and
  the parameters are separate: a bound parameter does not repair a name that was put into the text.
  A call of another driver is recorded when its text looks like SQL.
- **HTML output.** These are read: string returns in Flask, Quart and Bottle, Jinja templates,
  FastAPI HTML responses, Django and Pyramid responses, aiohttp and Falcon responses with a literal
  HTML content type, and WSGI output with a literal HTML type.
- **Escaping in Jinja** counts as protection only for HTML text and quoted attributes that cannot
  run code, and only when autoescaping is on. A constant template rendered with `.render()` alone is
  not protected. Script, URL and style positions and custom filters stay in Review. `Markup` and
  `|safe` mark text as trusted, and `escape` does not escape such a value again; `forceescape` does.
- **Browser code in templates.** Inline scripts are read like other browser code. jQuery is
  recognized when a versioned `code.jquery.com` script tag loads it.
- **Logging.** `print` and the `logging` module are read. A line that holds only the length or presence of a
  secret is not an exposure.

### Families without Python support

`nosql`, `pollution`, `exposure`, `mass-assignment`, `authorization`, `account` and `configuration`
do not read Python. A PyMongo query, a Flask `debug=True`, an unauthenticated `DELETE` route or an
MD5 password digest gives no record of those kinds. Vulnerable packages are reported by [Dependency
Audit](../audit/README.md).

## How values are followed

Values are followed through assignments, string building (f-strings, `%`, `format`, `+`),
conditions, direct helper calls and imports of local modules. A check of the request method removes
the branches that cannot run. The text of an HTTP response is a separate kind of source.

A value that one entry writes to a SQLite table is linked to an entry that reads the same table and
column, when the statements are literal. The link shows that the value can flow there, not that a
row exists. Joins, ORM calls, and the other database drivers are not linked; such a value stays in
Review.

<a id="finite-generated-http-routes"></a>

### Generated routes

Flask `GET` and `POST` routes and FastAPI `GET` routes that a loop or a factory function registers
are found when the source lists their members: a fixed registry, a list of local modules or a
captured literal. Each route keeps its own values and conditions. A registry that changes at run
time, an unresolved callback or a member from another package leaves a gap.

## Limits

- Not followed completely: loops, comprehensions, custom decorators, dynamic mounts, exceptions,
  shared objects, template inheritance, macros and extensions of libraries. A call that could not be
  read and a limit that was reached stay visible as gaps and never count as protection.
- Helper calls are followed to depth 3 and 24 calls per route. A source file can have 2 MiB, a value
  64 paths with 48 steps each. Generated routes: 128 for each registration site, loops of 128
  members, 8 factory levels and 10,000 steps per module.
- **Scan time grows with optional conditions.** A handler that adds 22 optional filters to one query
  scans in seconds; 26 take more than a minute, and each further one multiplies the time. The same
  handler in JavaScript takes less than a second.

References: [Flask templates](https://flask.palletsprojects.com/en/stable/templating/) ·
[sqlite3 parameters](https://docs.python.org/3/library/sqlite3.html#sqlite3.Cursor.execute) ·
[FastAPI HTML responses](https://fastapi.tiangolo.com/advanced/custom-response/#html-response) ·
[MarkupSafe escaping](https://markupsafe.palletsprojects.com/en/stable/escaping/). Results on sample
applications: [Python evaluation](../../.zazz/evaluation/python-support-results.md)
