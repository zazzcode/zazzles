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
./bin/scan --analyze --judge gemini --output-dir /path/to/findings /path/to/python-app
```

## Entries and request values

The frameworks of this table have their own reader. Every other route is found
[by its form](#routes-of-any-framework), and a dangerous call without a route
[under its function](#functions-without-a-route).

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
| WSGI | An application that picks its handler from a table by the request path, see [WSGI applications](#wsgi-applications) | `environ["QUERY_STRING"]` and `environ["PATH_INFO"]`, also with `environ.get`; query string values read with `parse_qs` |

### Routes of any framework

A route is also found by the form of the code, whatever the framework is called:

| Form | Example |
| --- | --- |
| A mark with a path | `@app.get('/files')`, `@routes.post('/files')` |
| A call with a path and a handler | `app.add_url_rule('/files', view_func=show)`, `router.add_get('/files', show)` |
| A row of a list | `('/files', show)` |
| A class as the handler | its methods `get`, `on_get`, `do_GET`, or `__call__` |

The handler can stand in another file. Django paths have no slash at the start, so `path`, `re_path`, `url` and
`include` are known by name, with the prefixes of included files.

Such an entry carries the gap `framework_unknown`: each parameter of the handler, and the `request` object of a
package, can hold data from outside, and code that runs before the handler is not read. Its results are never
Protected. A route whose handler is inherited from a package also has the gap `unresolved_handler`.

### Functions without a route

A dangerous call that no route reaches is recorded under the nearest function that the project does not call
itself: a GraphQL resolver, a gRPC method, a job, a message handler, a tool for an AI model. The entry has the
kind `function`, for example `function Query.files (schema.py:7)`, and the gap `function_origin_unread`. The
decision model is asked who can set the values that the dangerous call of the record receives
([question](findings-schema.md)). Each parameter can hold data from outside, and so can a value that the
constructor keeps (`self.host = host`) and a parameter of the function around a nested function.

Such a function is one that the project does not call, or that it also hands over: by a mark, as an argument, as a
method of a class whose base comes from a package (`_run` of a tool as well as `run`, also when the class calls it
itself), or by its module and name in a text (`send_task('tasks.job')`). A call that is not resolved but can be the
project's own (an import inside a function, a package that is not placed, `import *`) counts as handing it over, and so
does a method that is called on an object that is not resolved: `get_service().run(c)` and `svc.run(c)` with a
parameter `svc` can reach each method `run` of the project, public or private. A private function (`_name`) is left
out only when its name stands nowhere else in the project and no text starts it (`'_run_' + name`).

A dangerous call that an entry leads to, but that its value flow does not give a value, is recorded under its own
function with the gap `work_limit`: a callback (`map`, `Thread(target=...)`, `re.sub`, `sort(key=...)`), a lambda,
`async for`, a method that a subclass replaces, a helper beyond the [limits](#limits).
A function that the language calls is read so also when a route calls it elsewhere with a constant or with a value
that it made safe (`shlex.quote(c)`); only a record that starts in the function that hands it over, as a route
that follows `Thread(target=f, args=(c,))` has, stands for that way. A generator given to a call
(`''.join(run(x) for x in items)`) is the argument of that call, so its calls get the values of its loop.

A record of a route or of another function does not stand for the path of a function: each function that the
project does not call and that reaches a call, also through a helper that a route calls, gets its own record there,
up to 4 functions for each call beside the routes; a gap counts the others. Log calls are not recorded for such a
function.

**Found under the function instead of the route:**

- Pyramid: `with Configurator() as config:` and `@view_config`.
- WSGI: an application that picks its handler in another way than from a table, see [WSGI applications](#wsgi-applications).
- FastAPI: a function in `Depends(...)`.
- A router that gets its path without a slash and is not from Django: `router.register('hosts', Hosts)`.
- Paths as the keys of a dictionary: `serve({'/files': show})`.
- A module beside the file in a subfolder, imported as `import pages`.

**Not right or not found:**

- Bottle: a method written as a string (`"POST"`) instead of a list (`["POST"]`) gives a `GET` entry.
- The prefix of a router in an unknown framework: `Router(prefix='/v1')` with `/files` gives `/files`.
- A function that the project calls only with constants gives no record, also when a text names it without its
  module (`globals()['job']`).
- A function that only code outside of any function leads to gives no record. That is more than the helpers of a
  script that get constants or `sys.argv`: a server that a script starts, such as `main()` under
  `if __name__ == '__main__':` that hands each connection of a socket to `Thread(target=handle, args=(conn,))`, is
  not read either.
- A field of a class that no constructor takes from a parameter, such as a field of a dataclass or of a Pydantic model,
  or `self.host = host or 'b'`, is not data from outside in a method that has no other parameter.
- A call that a route has read with fixed values, or has a record of, is not read again for another way to it
  that the value flow does not follow, unless the language calls the function on that way (`map`, `Thread`) or a
  function that the project does not call is on it.
- When one function both records a call with a safe value (`go(shlex.quote(x))`) and hands the same function to
  `map` with raw values, the `map` way gets no record of its own: the existing record stands for it.
- A function that the project names only through the module object, `getattr(sys.modules[__name__], 'run')(c)`, is
  not found: the route gives no record there.
- A loop variable of a `while` with `:=` (`while (line := f.readline()):`) and a loop target that is an attribute or
  an item (`for s.c in items`, `for d['c'] in items`) do not carry the sources of the loop.
- A name that a text builds from `'_'` alone (`getattr(self, '_' + action)`) does not keep a private function.
- HTML that a Flask application made inside a function returns as text.
- `marshal.loads`, the name of an archive given to `zipfile.ZipFile`, and parts of SQL in Django's `extra(...)`.

**Values that are not read:**

- Quart: `session`.
- What the server sets from its own state is not data from outside in any framework: `method`, `remote_addr`,
  `scheme`, `is_secure`, `endpoint`, `url_rule`, `blueprint` and `resolver_match`. A value that the client sends,
  such as `request.path`, `url`, `host` or a header, is. So is `request.user`, because a user chooses the name and
  the address at sign-up. Behind `ProxyFix` or a proxy that the application trusts, `remote_addr` and `scheme` come
  from the headers `X-Forwarded-For` and `X-Forwarded-Proto`, which a client can set; such a value is still not
  read.

`--routes` lists Flask, Quart, FastAPI and RESTX routes only. The others appear with `--analyze`.

### WSGI applications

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

### When the analysis of a file fails

A failure of the scanner in one module or one entry does not end the scan. The report keeps what was complete and holds the gap
`python_analysis_failed` with the position and the kind of failure. Other entries are complete. Treat the named module or entry as not
fully analyzed.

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
- **Logging.** `print`, the `logging` module and [loggers of installed
  packages](detection-capabilities/sensitive-data-logging.md#python-loggers) are read. A line that holds only the length or presence of a
  secret is not an exposure.

### Operations that are known by their name

A package that the scanner does not know can still send a request or redirect. These calls are recorded when the
name says what they do, and the record then has the gap `operation_from_name` and is never Protected. The model is asked
whether the call is that operation; a sure "no" makes the record Not Applicable
([SSRF](analysis/ssrf.md#verified-clients)):

- **Requests to other servers:** `get`, `post`, `request`, `stream` and the like on an object whose class or module
  is named after HTTP, `requests`, `urllib` or `fetch`, such as `requests.Session()`, `httpx.AsyncClient()` or
  `aiohttp.ClientSession()`. The object can come from a `with` block, a typed parameter, a field of the class or another
  file. What a request returned, such as `requests.get(url).json()`, is not a client.
- **Redirects:** a function, method or class with `redirect` in its name.
- **HTML:** in a route of an unknown framework, a text whose string literals hold a tag, which the handler returns or
  gives to a response; a returned dictionary is JSON. The record has the gap `framework_unknown`.

Names of the standard library keep their meaning and are not read by name: `contextlib.redirect_stdout` is no redirect
and `http.cookies.SimpleCookie` no client. The standard library's own clients in `http.client` and `urllib.request` are
read as clients. Its network clients whose names do not say HTTP, such as `smtplib.SMTP`, `ftplib.FTP`,
`socket.create_connection` and `xmlrpc.client.ServerProxy`, are listed with their fixed meaning, so their records have no
`operation_from_name` gap ([SSRF](analysis/ssrf.md#verified-clients)).

### Families without Python support

`nosql`, `pollution`, `exposure`, `mass-assignment`, `authorization`, `account` and `configuration`
do not read Python. A PyMongo query, a Flask `debug=True`, an unauthenticated `DELETE` route or an
MD5 password digest gives no record of those kinds. Vulnerable packages are reported by [Dependency
Audit](../audit/README.md).

## How values are followed

Values are followed through assignments, string building (f-strings, `%`, `format`, `+`),
conditions, direct helper calls and imports of local modules. A loop variable carries the sources of what its loop
goes over, in a `for` statement and in a comprehension: `for c in request.args.getlist('c')`. A check of the request
method removes the branches that cannot run. The text of an HTTP response is a separate kind of source.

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
  64 paths with 48 steps each. At most 2,000 functions without a route are read, each once. Generated routes: 128 for each registration site, loops of 128
  members, 8 factory levels and 10,000 steps per module.
- **Packages take longer than applications.** A package without routes has many functions that the project does
  not call: pip, setuptools, conda and pydantic scan in 4 to 7 times the time without them, at most 2,000 such
  functions for each scan. Applications with routes take about the same time.
- **Generated files are slower.** One expression of 20,000 terms takes about 6 seconds, and a file of 10,000
  functions about 3 GB of memory.
- **Scan time grows with optional conditions.** A handler that adds 22 optional filters to one query
  scans in seconds; 26 take more than a minute, and each further one multiplies the time. The same
  handler in JavaScript takes less than a second.

References: [Flask templates](https://flask.palletsprojects.com/en/stable/templating/) ·
[sqlite3 parameters](https://docs.python.org/3/library/sqlite3.html#sqlite3.Cursor.execute) ·
[FastAPI HTML responses](https://fastapi.tiangolo.com/advanced/custom-response/#html-response) ·
[MarkupSafe escaping](https://markupsafe.palletsprojects.com/en/stable/escaping/). Results on sample
applications: [Python evaluation](../../.zazz/evaluation/python-support-results.md)
