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

The same form also hands a function to something that is no web server: `pool.submit(process, '/data/in.csv')`,
`atexit.register(cleanup, '/tmp/work')`. So the decision model is asked about each record of such a route what it is
asked about a [function without a route](#functions-without-a-route): who can set the values that the dangerous call
receives. It sees the name and the source of the handler (`show`, or `PingView.get` for a method), the registration as
the line that hands it over, and that the scanner took it for a route only by that form. With `outside` the record
keeps its status, with `cannot_tell` it is Review. A route of a framework with its own reader is not asked. The record
shows the registration only, not other lines that hand the handler over ([Limits](#limits)), so `operator` and
`project_code_only` do not close the record: an injection stays in Review.

### Mounts and prefixes

A route of a Flask or Quart Blueprint, or of a FastAPI `APIRouter`, gets the prefix of the line that mounts it:
`app.register_blueprint(files, url_prefix='/v1')` or `app.include_router(router, prefix='/v1')`. As in the
frameworks, `url_prefix` takes the place of the Blueprint's own prefix, and `prefix` comes before the router's own.
Django `include` adds the prefix of the including file.

The prefix must be a literal text. A prefix that is not literal, at the mount or where the Blueprint or router is
made, such as `url_prefix=os.environ.get('API_PREFIX')`, is left out of the path, and the route has the gap
`route_mount_unresolved`: a part of the prefix is not read and the path is shown without it. On a Blueprint mount a
prefix that is not literal also takes away the Blueprint's own prefix, so `/own/list` is shown as `/list`. On
`include_router` the router's own prefix stays. Compare the paths of such routes with your application.

Options passed as `**options`, at the mount or where the Blueprint or router is made, can hold a prefix and give the
same gap, unless the call names the prefix itself: `app.include_router(router, prefix='/v1', **options)` is read as
`/v1` with no gap. With `**options` alone on a Blueprint mount the Blueprint's own prefix stays: `/own/list` with the
gap. Options of the application itself, `app = FastAPI(**settings)`, hold no prefix of its routes and give no gap.
`url_prefix=None` where a Blueprint is made is no prefix. `None` at a mount or as the `path` of a Flask-RESTX
namespace counts as not literal.

A Blueprint or router must be mounted exactly once. When it is mounted twice or more, or no mount is found, each of
its routes is listed once and has the gap `route_mount_unresolved`. A Blueprint mounted at `/v1` and at `/v2` gives
`/v2/list` only: the path has the prefix of the last mount that names one. One that is never mounted keeps its own
prefix: `Blueprint('files', __name__, url_prefix='/files')` gives `/files/list`. Compare such routes with your
application. One entry for each mount is planned as a step of its own, which follows each chain of mounts that is read
([issue 444](https://github.com/zazzcode/zazzles/issues/444)).

Four prefixes are still left out with nothing that says so: the prefix of a Blueprint mounted once on a Blueprint, the
path below which an application is mounted when its Blueprint or router is mounted once
(`sub.include_router(router)` and `app.mount('/v2', sub)` give `/list`, not `/v2/list`), the prefix of a
router of an unknown framework, `Router(prefix='/v1')` with `/files` gives `/files`, and that of a Django `include` below
a path that is not text. Routes that a function of your code adds to a Blueprint, `bp.add_url_rule(...)` in a
function, get one entry for each mount with a literal prefix on a name of the file as before, with nothing that says
whether that name is the outermost object. A mount of such a Blueprint that is not read gives one more entry with the
path that is known and the gap.

### Decorators on a route

Each other decorator on the handler of a route that a decorator registers gives the gap
`python_decorator_unresolved`, with the text of the decorator: `@login_required`, `@cache.cached()`. What it checks
or changes is not read, so it never counts as protection, and HTML and log records of the route are not Protected.
A second decorator of the same application or Blueprint, such as another `@app.route`, gives no gap.

### Functions without a route

A dangerous call that no route reaches is recorded under the nearest function that the project does not call
itself: a GraphQL resolver, a gRPC method, a job, a message handler, a tool for an AI model. The entry has the
kind `function`, for example `function Query.files (schema.py:7)`, and the gap `function_origin_unread`. The
decision model is asked who can set the values that the dangerous call of the record receives
([question](findings-schema.md)). Each parameter can hold data from outside, and so can a value that the
constructor keeps (`self.host = host`) and a parameter of the function around a nested function.

A `lambda` that a function returns, such as the hook of `app.before_request(require_role('admin'))` with
`def require_role(role): return lambda: ...`, is recorded under the entry `require_role`, the function that the project
hands over. Its code is a function of its own: [Shared code and middleware](interpreting-results.md#shared-code) and the
[JSON reference](findings-schema.md#function-around-an-operation) name it `function returned by require_role`, with its
own lines, never those of `require_role`. So the entry and the function of one operation have different names here. A
returned inner `def` keeps its own name. Nothing links it to `app.before_request(...)` or to the routes yet.

Such a function is one that the project does not call, or that it also hands over: by a mark, as an argument, as a
method of a class whose base comes from a package (`_run` of a tool as well as `run`, also when the class calls it
itself), or by its module and name in a text (`send_task('tasks.job')`). A call that is not resolved but can be the
project's own (an import inside a function, a package that is not placed, `import *`) counts as handing it over, and so
does a method that is called on an object that is not resolved: `get_service().run(c)` and `svc.run(c)` with a
parameter `svc` can reach each method `run` of the project, public or private. The model sees up to 8 such calls as
mentions. A private function (`_name`) is left out only when its name stands nowhere else in the project and no text
starts it (`'_run_' + name`).

Code outside of any function is not read. A function that it calls is such a function too, also when the call passes
fixed values: the code around the call can change them (`CMD += input()`, `global CMD`, `ARGS.append(sys.argv[1])`,
`if` and `else`), and a stub often calls a handler that a platform calls when the program runs
(`lambda_handler({'d': '.'}, None)`). The model sees the call among the calls of the function and decides who sets
the values: a command line tool is `operator`. `build('all')` with a fixed text stayed in Review in the paid check
([issues 325](https://github.com/zazzcode/zazzles/issues/325) and [319](https://github.com/zazzcode/zazzles/issues/319)).
A decorator with arguments is such a call too (`@register(sys.argv[1])`), and so is a line that hands the function to the
language there: `Thread(target=handle, args=(c,))` in a loop that accepts connections, `map(run, sys.stdin)`,
`atexit.register(cleanup)`. Only a decorator without arguments gets a function and no data.

A method of a class with a route that the project calls itself, as a view calls `self._export('csv')`, is such a
function as well: its parameters are set by its callers, not by the request. The model sees the registration of the
route as a mention. What the request brings in such a method (`self.request.POST`) stays with the route, and so does a
method that only the package calls, such as `get_context_data`.

A dangerous call that an entry leads to, but that its value flow does not give a value, is recorded under its own
function with the gap `work_limit`: a callback (`map`, `Thread(target=...)`, `re.sub`, `sort(key=...)`), a lambda,
`async for`, a method that a subclass replaces, a helper beyond the [limits](#limits).
A function that the language calls is read so also when a route calls it elsewhere with a constant or with a value
that it made safe (`shlex.quote(c)`); only a record that starts in the function that hands it over, as a route
that follows `Thread(target=f, args=(c,))` has, stands for that way. A generator given to a call
(`''.join(run(x) for x in items)`) is the argument of that call, so its calls get the values of its loop.

A record of a route or of another function does not stand for the path of a function: each function that the project
does not call and that reaches a call, also through a helper that a route calls, gets its own record there, up to 4
functions for each call beside the routes; a gap counts the others. A log call is recorded for such a function only
when it writes a credential, a field of the project's sensitive list, a whole part of a request, or a value through a
call that was not read (the gap `log_transform_unresolved`).

**Found under the function instead of the route:**

- Pyramid: `with Configurator() as config:` and `@view_config`.
- WSGI: an application that picks its handler in another way than from a table, see [WSGI applications](#wsgi-applications).
- FastAPI: a function in `Depends(...)`.
- A router that gets its path without a slash and is not from Django: `router.register('hosts', Hosts)`.
- Paths as the keys of a dictionary: `serve({'/files': show})`.
- A module beside the file in a subfolder, imported as `import pages`.

**Not right or not found:**

- Bottle: a method written as a string (`"POST"`) instead of a list (`["POST"]`) gives a `GET` entry.
- The prefix of a router in an unknown framework, see [mounts and prefixes](#mounts-and-prefixes).
- A function that the project calls only with constants gives no record, also when a text names it without its
  module (`globals()['job']`).
- A dangerous call whose value a root reads itself from a package, with no helper in between, gives no record:
  `serve(9000)` under `if __name__ == '__main__':` with `os.system(conn.recv(1024).decode())` in `serve`, or
  `poll('https://x')` with `os.system(cmd)` for each `cmd` of `requests.get(url).json()` (the request of `poll`
  has a record).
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
- `marshal.loads` and the name of an archive given to `zipfile.ZipFile`.

**Values that are not read:**

- Quart: `session`.
- What the server sets from its own state is not data from outside in any framework: `method`, `remote_addr`,
  `scheme`, `is_secure`, `endpoint`, `url_rule`, `blueprint` and `resolver_match`. A value that the client sends,
  such as `request.path`, `url`, `host` or a header, is. So is `request.user`, because a user chooses the name and
  the address at sign-up. Behind `ProxyFix` or a proxy that the application trusts, `remote_addr` and `scheme` come
  from the headers `X-Forwarded-For` and `X-Forwarded-Proto`, which a client can set; such a value is still not
  read.

`--routes` lists Flask, Quart, FastAPI and RESTX routes only. The others appear with `--analyze`.

### Registered functions

The saved file lists each line that hands a function of the project to other code under
`shared_code.registrations`, with the object it is handed to and the entries tied to it
([JSON reference](findings-schema.md#registered-functions)). A row is a fact: it changes no status
and no page shows it yet. The rows are found by the grammar, with no list of frameworks:

- **A name as a value**, `app.before_request(check)`, and a decorator that hands the function to an
  object, `@bus.before` on `check_token`. A decorator of the project that wraps a function, such as
  `@login_required` defined in the project, gives a row of that decorator tied to the route it marks,
  when it is written below the decorator that registers the route. Python applies decorators from the
  nearest one upward, so `@login_required` written above `@app.route('/x')` wraps the function after
  it was registered and does not run for `/x`: it gets no tie by its own line. It can still be a row
  without a tie, or tied through its object.
- **A called factory**, `app.before_request(require_role('admin'))`: the row has `result_handed`.
- **An inline `lambda`**, `bus.use(lambda req: req)`.
- **A full dotted name in a text**, `MIDDLEWARE = ["accounts.middleware.Trace"]`: a row of the site kind
  `text`. Such a row is tied to no entry: it is saved, but no route list shows it.

A row is tied to the entries that have the line as their own, and else to the entries registered
on the same object, such as the routes of `app`. A tie is not a call: it says that the function is
registered beside the routes, not that it runs for them. A value under a keyword, `sender=Model`,
is no row of its own, and a decorator of a package gives none. A value that names no definition is
counted on the object (`unresolved_values`); a name that Python binds in every module, as `__name__`
in `Flask(__name__)`, is no such value.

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
  A call of another driver is recorded when its text looks like SQL. Text from outside without SQL of its own
  is recorded when the call's name says SQL (`cursor.execute(q)`, `objects.raw(q)`, `RawSQL(q)`) or when it is a
  `where`, `select`, `order_by`, `having`, `group_by` or `tables` part of a query (`extra(where=[...])`; a `tables`
  part only when its text compares or orders); the record has the gap `operation_from_name`. When a call of the project
  gets SQL text, `fetch_all(sql)`, its record holds the data, and a call named `execute` inside it with the same data
  gets no record of its own. That holds only for data in the SQL text of the call: a value that it binds as a parameter,
  `run('… = %s', q)`, keeps the record of a call inside that runs it as text, and so does another field of the
  request, `run("… '" + request.GET['a'] + "'", request.GET['b'])`: only the same field on the same way is the
  same data.
- **Templates by name.** A call that names a template file and hands values over renders it in any framework:
  `render(request, 'polls/x.html', {'q': q})` in Django, `TemplateResponse('x.html', {...})` in FastAPI. The template
  name may be a keyword (`template_name=`, `name=`), and a dictionary may come by keyword as well as by position:
  `render(request, 'x.html', context={'q': q})` and
  `TemplateResponse(request=request, name='t.html', context={...})` give the template the name `q`. The file is
  looked up in the folders named `templates`. When a value handed over is not a name, a literal or a dictionary,
  such as a call (`build(request)`), `dict(q=...)`, a splat (`**ctx`, `{**extra}`) or a name whose value is not
  known, its names are not known: the template is not read by name, and the call keeps the data on its way, as a
  call that is not read. Data that no read output writes goes on the same way: a name written only in an
  `{% include %}`, a parent's own output, a loop or a `with`, a value built by `dict(...)`, or a dictionary
  key that is not a literal; a list of dictionaries or a nested dictionary counts as data, only the context
  dictionary is read through its fields. A template settles data only when it is read whole: its tags write
  nothing and pull in no other text, its outputs are fields with literal filter arguments, and no parent writes a
  value handed over. A template with an include, a loop or a `with` lets every value go on as unknown. A name from a table of constants, `PAGES.get(key, 'a.html')`, is any of
  its values, and each template is read. A call of a function of the project is followed instead, and a template
  name that the function gets is read where it renders. In a template read this way, an output that the template
  escapes in HTML text or a quoted attribute gives no record; Flask's `render_template` keeps a record of such an
  output, marked as escaped. Tags and outputs are read with and without Jinja's whitespace control
  (`{%- autoescape false -%}`). These do: `|safe`, `{% autoescape off %}`, a value marked
  as markup (`mark_safe`, `SafeString`, `SafeText`, `Markup`, the `safe` filter called as a function, also under the
  name another package gives it, such as `flask.Markup`), a value that passes a function past the limit of followed
  calls, outputs in scripts, URLs and unquoted attributes, and outputs whose escaping or place is not known: a template
  that extends one that changes escaping, cannot be read or is more than 4 levels up, an output whose block no parent
  places, or a project whose code sets `autoescape` to `False`. In a template that extends another, an output is where
  the parents place its block: in a `<script>` it is a script output.
- **HTML output.** These are read: string returns in Flask, Quart and Bottle, Jinja templates,
  FastAPI HTML responses, Django and Pyramid responses, aiohttp and Falcon responses with a literal
  HTML content type, and WSGI output with a literal HTML type.
- **Escaping in Jinja** counts as protection only for HTML text and quoted attributes that cannot
  run code, and only when autoescaping is on. A constant template rendered with `.render()` alone is
  not protected. Script, URL and style positions and custom filters stay in Review. `Markup` and
  `|safe` mark text as trusted, and `escape` does not escape such a value again; `forceescape` does.
  An output that escapes decides only when the value's own way was read: a value that passes a function past the
  limit of followed calls, or more paths or steps than are followed, stays unknown.
- **Browser code in templates.** Inline scripts are read like other browser code. jQuery is
  recognized when a versioned `code.jquery.com` script tag loads it.
- **Logging.** `print`, the `logging` module and [loggers of installed
  packages](detection-capabilities/sensitive-data-logging.md#python-loggers) are read. A line that holds only the length or presence of a
  secret is not an exposure. A whole part of a request, such as `request.POST` or `request.headers`, counts as every field
  of it; one field of it, `request.POST['data']`, is one field, whatever its name. A log in middleware that the
  framework calls is read when it writes a credential or such a part.

### Operations that are known by their name

A package that the scanner does not know can still send a request or redirect. These calls are recorded when the
name says what they do, and the record then has the gap `operation_from_name` and is never Protected. The model is asked
whether the call is that operation; a sure "no" makes the record Not applicable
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

A lookup in a table of the module whose values are all constants, `COLUMNS.get(request.GET['sort'], 'votes')` or
`COLUMNS[key]`, gives one of those constants, so it carries no request data; a call in the key keeps its own records.
It is no single one of them: a template name from it is each of its values, up to 8.
The table must only be read: every use of its name in every module of the scan is its definition, an import,
`TABLE[key]` that nothing assigns or deletes, `TABLE.get(...)` or `key in TABLE`, and no module that sees it uses
`globals()`, `vars()`, `__dict__`, `setattr`, `getattr` or the name in a text. Any other use, such as an alias or
passing the table to a function, keeps the request data.

Values are followed through assignments, string building (f-strings, `%`, `format`, `+`),
conditions, direct helper calls and imports of local modules. A loop variable carries the sources of what its loop
goes over, in a `for` statement and in a comprehension: `for c in request.args.getlist('c')`. A check of the request
method removes the branches that cannot run. The text of an HTTP response is a separate kind of source.

<a id="stored-values"></a>

**Stored values.** A value that one entry writes to a SQLite table with `sqlite3` is linked to an entry
that reads the same table and column and shows it on a page. The statements must be literal: an
`INSERT INTO t (col) VALUES (?)` or an `UPDATE t SET col = ? WHERE ...` with the values as parameters,
and a `SELECT ... FROM t`. The link is made for cross-site scripting records. It shows that the value
can flow there, not that a row exists. Joins, ORM calls and the other database drivers are not linked;
such a value stays in Review.

<a id="finite-generated-http-routes"></a>

### Generated routes

Flask `GET` and `POST` routes and FastAPI `GET` routes that a loop or a factory function registers
are found when the source lists their members: a fixed registry, a list of local modules or a
captured literal. Each route keeps its own values and conditions. A registry that changes at run
time, an unresolved callback or a member from another package leaves a gap.

## Limits

- **A record of a [route known by its form](#routes-of-any-framework) shows its registration only,** not the
  other lines that hand the handler over: a queue, a pool or a second registration. With `pool.submit(process,
  '/data/in.csv')` beside `channel.basic_consume('jobs', process)`, the model sees the fixed path and not the
  message. So an answer that nobody outside sets the values does not close such a record; it stays in Review
  ([issue 328](https://github.com/zazzcode/zazzles/issues/328)).
- Not followed completely: loops, comprehensions, [custom decorators](#decorators-on-a-route),
  [mounts](#mounts-and-prefixes) that are not read or not made once, exceptions,
  shared objects, template inheritance, macros and extensions of libraries. A call that could not be
  read and a limit that was reached stay visible as gaps and never count as protection.
- A [mount prefix](#mounts-and-prefixes) that is not a literal text is left out of the path, with the gap
  `route_mount_unresolved`. Four prefixes are left out with nothing that says so: that of a Blueprint mounted on a
  Blueprint, the path below which an application is mounted, that of a router of an unknown framework, and that of a
  Django `include` below a path that is not text.
- Helper calls are followed to depth 3 and 24 calls per route. A source file can have 2 MiB, a value
  64 paths with 48 steps each. At most 2,000 functions without a route are read, each once. Generated routes: 128 for each registration site, loops of 128
  members, 8 factory levels and 10,000 steps per module.
- **The time follows the number of functions that the project does not call**, at most 2,000 for a scan. A package
  without routes has many: pip, setuptools, conda and pydantic scan in 4 to 7 times the time without them. So does an
  application with many service methods: 300 routes and 3,000 such methods took 2.3 s instead of 0.5 s, and 495 MB
  instead of 135 MB. The 13 sample applications take the same time.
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
