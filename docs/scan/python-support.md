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
| Flask | Decorators of the application and of a Blueprint, [generated routes](how-it-works/entries.md#python-generated-routes) | Route parameters (`<name>`), `request.args`, `form`, `values`, `json`, `get_json()`, `cookies`, `headers`, `data`, `files`; `session` |
| Flask-RESTX | Methods of a `Resource` | As Flask, and `api.payload` |
| Quart | Decorators | Route parameters, `request.args`, `form`, `values`, `json`, `get_json()`, `cookies`, `headers`, `data`, `files` |
| FastAPI | Decorators, [generated routes](how-it-works/entries.md#python-generated-routes) | Parameters of the handler |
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

<a id="which-function-is-the-handler"></a>

A call can hold more than one function. The handler is then, in this order:

1. The function under the keyword `handler`. No other keyword says what a function is for: `view` and `endpoint` mean a template or a name as often.
2. The last function without a keyword: `show` in `app.get('/files', check, show, guard=audit)`.
3. The last function under any other keyword: `show` in `app.route('/files', apply=audit, callback=show)`.

A value that the scan does not read as a function does not count: `show` is the handler in `app.add_url_rule('/files', name, view_func=show)`. When
the rule gives a class that has no method for a request, the last function or class of the call counts instead:
`app.post('/files', Item, view_func=show)` gives `show`.

A function that is not the handler, such as `audit`, has no route of its own. A command, SQL or a file path in it is found
[under the function](#functions-without-a-route), and so is HTML that it returns with a value read from the request
([the forms](how-it-works/middleware-by-language.md#html-that-a-middleware-returns)).

The form of a call does not always say which function is the handler. The scan takes the wrong one, `check`, in these calls:

- The handler has another keyword and `check` has none: `app.get('/files', check, view=show)`. It takes `show` in
  `app.get('/files', check, handler=show)`.
- `check` has the keyword `handler`: `app.get('/files', handler=check, view=show)`.
- The handler is not read, or its method for the request is inherited from a package: `app.get('/files', package.show, guard=check)`,
  `app.get('/files', login(show), guard=check)`,
  `app.get('/files', check, package.show)`, `app.get('/files', Edit.as_view(), guard=check)`.
- Both have another keyword and `check` is the last: `app.get('/files', run=show, guard=check)`.
- The handler stands in a list, a dictionary or parentheses, which are not read: `Router(path='/files', route_handlers=[show], before_request=check)`.

With `app.add_url_rule('/files', view_func=show, schema=Item)` the route is shown without code, because `Item` is the last.

One handler on one path has a route for each method when the same text stands before the method in the same block:
`app.get('/files', show)` and `app.post('/files', show)` give `GET /files` and `POST /files`, and so do two rows of one list. Any other line for
the same handler and path gives no further route, because it is often none: `cache.delete('/files', show)`. Limits:

- Missing: a method in another file, another function or method of the class, or under an `if` or `for` of its own; `router.get` with `app.post`;
  `APPS['a'].get` with `APPS['a'].post`; functions of a module, `kit.get` with `kit.post`, or `@get` with `@post` after `from kit import get, post`.
- Wrong: a line on the same object that registers nothing, `app.before_request('/files', show, methods=['POST'])`; a line after the name got a new
  value in the same block, `app = Cache()`.
- When the line of a cache or a check stands first, its methods count and those of the route are missing: `cache.get`, `cache.delete` and then
  `app.post` give `GET /files` and `DELETE /files`.
- A call without a method and one with a method are one route, the first. A handler that a framework's own reader has on the same full path gets no
  further method.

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
shows the registration only, not other lines that hand the handler over ([why](how-it-works/following-values.md#routes-known-by-their-form)), so `operator` and
`project_code_only` do not close the record: an injection stays in Review.

### Mounts and prefixes

A route of a Flask or Quart Blueprint, or of a FastAPI `APIRouter`, gets the prefix of the line that mounts it, and Django `include` adds the
prefix of the including file. The prefix must be a literal text, and the Blueprint or router must be mounted once. Every other case, with its
gap or without one: [Python: mounts and prefixes](how-it-works/entries.md#python-mounts-and-prefixes).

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

HTML that such a function returns has a record when the text holds markup and a value that is read from a request:
`return '<b>' + request.args['x']`, `(html, 403)`, `Response(html)` or `make_response(html)` in a hook of
`app.before_request`. A value counts when it comes from the request object of the framework (`request.args`), from a
parameter whose name or type says request, or from a step below such a name (`event.request.args`). A plain parameter
does not count, because `def badge(name): return '<b>' + name` is a helper. Whether the returned text is sent was not
read (gap `returned_text_unread`), so without a model the record is Review, and the decision model is asked whether the
text is written to the response as HTML. No record: `resp.set_data(html)`, `abort(403, html)`, a `lambda`, and a
function that the project calls and hands to nobody.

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

What is found under the function instead of the route, and what is not right or not found:
[other entries, Python](how-it-works/other-entries.md#python).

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

The saved file lists each line that hands a function of the project to other code, such as `app.before_request(check)`. What is saved in
Python, and what it does not say: [middleware by language, Python](how-it-works/middleware-by-language.md#python).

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

Values, tables of constants and stored values are followed as described in [following values,
Python](how-it-works/following-values.md#python). Flask and FastAPI routes that a loop or a factory function registers are in
[entries](how-it-works/entries.md#python-generated-routes).

<a id="stored-values"></a><a id="finite-generated-http-routes"></a><a id="generated-routes"></a>

## Limits

Each limit is explained on the page that describes the mechanism:

- A record of a route known by its form shows its registration only ([following values](how-it-works/following-values.md#routes-known-by-their-form)).
- Some mount prefixes are left out of the path, four of them with nothing that says so
  ([entries](how-it-works/entries.md#python-mounts-and-prefixes)).
- Loops, comprehensions, custom decorators, exceptions, shared objects and template inheritance are not followed completely
  ([following values](how-it-works/following-values.md#python)).
- Some routes are found under their function, and some calls are not found ([other entries](how-it-works/other-entries.md#python)).
- Helpers, file size, values and generated routes have fixed bounds ([limits by
  language](how-it-works/bounds-and-gaps.md#limits-by-language)).
- Packages without routes, generated files and optional conditions take longer ([code that takes
  long](how-it-works/bounds-and-gaps.md#slow-code)).
- Middleware is not linked to the routes that it runs for ([why](how-it-works/middleware-routes.md)).
- Settings are not read in Python ([settings](how-it-works/settings-and-configuration.md#how-it-works)).

References: [Flask templates](https://flask.palletsprojects.com/en/stable/templating/) ·
[sqlite3 parameters](https://docs.python.org/3/library/sqlite3.html#sqlite3.Cursor.execute) ·
[FastAPI HTML responses](https://fastapi.tiangolo.com/advanced/custom-response/#html-response) ·
[MarkupSafe escaping](https://markupsafe.palletsprojects.com/en/stable/escaping/). Results on sample
applications: [Python evaluation](../../.zazz/evaluation/python-support-results.md)
