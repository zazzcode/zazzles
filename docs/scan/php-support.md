# PHP analysis

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Symfony](symfony-support.md) · [Twig](detection-capabilities/twig.md)

This page lists which entries and request values Code Scan reads in plain PHP, how it follows
values, what is checked there, and the limits. Routes, services and Doctrine are in
[Symfony](symfony-support.md). Routes of every other framework, such as Laravel or Slim, are found
[by their form](#routes-of-any-framework). The scan reads source only. It does not run PHP, install packages or open a database.

[Build the scanner](getting-started.md#compile) and
[set the key of a provider](decision-models.md#credentials-and-local-environment). Then
[run a scan](running-scans.md#run):

```sh
./bin/scan --routes /path/to/php-app
./bin/scan --analyze --judge gemini --entry admin/search.php --output-dir /path/to/findings /path/to/php-app
```

Without `--entry` every `.php` and `.phtml` file that a web server can serve is an entry.

## Entries and request values

| What | What is read |
| --- | --- |
| Entries | Each served `.php` and `.phtml` file, [routes of any framework](#routes-of-any-framework) and [functions without a route](#functions-without-a-route) |
| Request values | `$_GET`, `$_POST`, `$_REQUEST`, `$_COOKIE`, `$_SERVER` and `$_FILES`, by key or as a whole, such as `foreach ($_POST as …)`; the body from `php://input`, also after `json_decode` |
| Stored values | `$_SESSION`, linked to the writes of every entry; database columns, when the statements are literal |
| Configuration files | A fixed list: Apache, nginx, Dockerfile, cron and `php.ini` files, and two environment keys ([insecure configuration](detection-capabilities/insecure-configuration.md)) |

### Routes of any framework

A route is also found by the form of the code, whatever the framework is called:

| Form | Example |
| --- | --- |
| A mark with a path | `#[Get('/files')]` on a method |
| A call with a path and a handler | `Route::get('/files', [Files::class, 'show'])`, `$app->post('/files', function ($request) { ... })` |
| A group around calls | `Route::prefix('v1')->group(...)`, `$app->group('/v1', ...)` |
| A text with a slash before a path | `register_rest_route('myplugin/v1', '/author/(?P<id>\d+)', ...)` gives `/myplugin/v1/author/(?P<id>\d+)`; a prefix that the framework adds itself, such as `/wp-json`, is not shown |

A path needs a slash before it, or a call that names an HTTP verb or a route (`Route::get('profile', ...)` has a
route; `$routes->add('blog_list', '/blog')` reads `blog_list` as a name, not as a prefix). A path without a slash
in another call, such as `$router->register('profile', ...)`, gives no route: the dangerous calls of its handler are
found under the function, see [Functions without a route](#functions-without-a-route).

Such an entry carries the gap `framework_unknown`: each parameter of the handler can hold data from outside, and
so can what `request()`, `$this->request` or `Request::input('name')` gives where the project does not define it.
Code that runs before the handler is not read. Its results are never Protected.

The same form can hand a function to something that is no web server. So the decision model is asked about each
record of such a route what it is asked about a [function without a route](#functions-without-a-route): who can set
the values that the dangerous call receives. It sees the name and the source of the handler, the registration as the
line that hands it over, and that the scanner took it for a route only by that form. A method is named with its class
(`PingCtl::show`); a function written in the call has no name. With `operator` or
`project_code_only` the record is Not Applicable, with `cannot_tell` it is Review.

### Functions without a route

A dangerous call that no page and no route reaches is recorded under the nearest function that the project does
not call itself: a controller whose route is not read, a job, a message handler, a GraphQL resolver, a gRPC
method, a hook of WordPress. The entry has the kind `function`, for example
`function App\Jobs\Resize::handle (app/Jobs/Resize.php:6)`, and the gap `function_origin_unread`. The decision
model is asked who can set the values that the dangerous call of the record receives
([question](findings-schema.md)). Each parameter can hold data from outside, and so can a value that the
constructor takes, and a value that a closure takes with `use ($x)` from a function around it that the project does
not call (`return function (App $app, array $settings) { ... }`).

Such a function is one that the project does not call, or that it also hands over: as an argument, in an array
(`[$this, 'run']`, `[Job::class, 'run']`), by its name in a text, by a mark, or as a method of a class whose base
comes from a package. A function that a function of the language gets by its name (`array_map([$this, 'one'],
$rows)`, `call_user_func('run_cmd', $x)`, `array_walk($_POST, 'each_row')`) is read with the arguments of that call
where the call is read, and as a function of its own where it is not. A constructor is a function of its own when
the project makes no object of its class and no function of the class is read. An unused private method is left
out.

A record of a page, a route or another function does not stand for the path of a function: each function that reaches
a call gets its own record there, up to 4; a gap `work_limit` counts the others. Within one entry, a second way to the
same call adds no record. Across entries, a record stands for another only where each value of the other starts at, or
passes, a parameter of the record's own function (or of the constructor of its class, or of the handler of its route),
and from there takes the same steps to the call. That parameter holds data from outside by claim, so its record is the
raw way, and a caller's value passes it with the argument. A read of the request stands for no other entry, also when
both reach it through one helper: when `index.php` checks `$_GET['c']` with `ctype_alnum()` and then calls `handle()`,
which reads `$_GET['c']` and runs `system()`, a job that calls `handle()` keeps its own record, because the check
protects the page's way only. A value that reaches the call through a property, a global or a static passes no
parameter, and one that takes other steps after it may meet other code: its record stays. A closure has parameters of
its own: the record of the function around it does not stand for it. The reading of all such functions of a scan is
bounded (2,000 steps, each function and each helper that it follows one step; 24 helpers for each function); a gap
`work_limit` counts the functions that were left out. Where the flow of a page, a route or a function stops at a call,
past its helpers or the depth of 4, and the function that it calls leads to a dangerous call, that function is read as
a function of its own, also when another flow has read it with other values; its record stands for the path past the
stop. Such a function that is not read is a gap `work_limit`: past the bound it is counted with the functions that
were left out; when a scan reads one entry file, the gap is at the function and counts the calls where flows stopped.
A failure in one function is a gap `php_analysis_failed`, and the scan goes on.

**Found under the function instead of the route:** `Route::resource`, `Route::controller(...)->group(...)`,
routing by the name of the class (CodeIgniter, Yii, CakePHP), and routes in YAML files or comments outside Symfony.

**Not found:**

- A field that only a setter fills, or that the constructor of a subclass fills for a method of the base class.
- A public field of a class that extends no class of a package, and a field that the base class of a package makes
  (`class Job extends Model`, then `$this->dir`).
- An object in the constructor of a class that the project does not make: `__construct(private Video $v)`, then `$this->v->path`.
- Data that a service gives, such as `$this->queue->pop()`, and the arguments of a command line (`$argv`).
- Functions of a file with a syntax error.
- A function that only a function of a package calls, without a mark, an argument or a base class of that package.
- Functions beyond the bound of work in a large library: the gap `work_limit` names how many.

## What is checked

The [class table](detection-capabilities.md#vulnerability-families) shows which weaknesses are read
in PHP. Each links to its page with the recorded forms, the Review cases and the gaps. `nosql` and
`pollution` do not read PHP: a `MongoDB\Client` query gives no NoSQL record.

Details that apply to PHP only:

- **SQL.** mysqli (object and function style), PDO and SQLite3 are known drivers, with `prepare`,
  the bind calls and `execute`. A bound parameter does not repair a name that was put into the text.
- **Commands.** `escapeshellarg` is a control. Removing a few characters with `str_replace` is not, when a
  character that the shell acts on is left. `is_numeric` on the parts of an `explode` limits them.
- **HTML output.** `echo`, `print` and `<?= ?>` are read with the place in the surrounding HTML:
  text, attribute, URL, script or style. `htmlspecialchars` and `htmlentities` encode for HTML text.
  `urlencode` protects only in markup and URL positions, not in a script.
- **Files.** A variable `include` or `require` is a path operation. `move_uploaded_file` gives an
  upload record and a path record. `basename` and a fixed list of names are controls.
- **SSRF.** In plain PHP only a literal `curl` or `wget` shell command is recorded.
  `file_get_contents`, `fopen` and the cURL functions give an SSRF record only in a Symfony project.
- **Mass assignment.** `foreach ($_POST as $k => $v) { $obj->$k = $v; }` and the same with `set…`
  methods of a class of the project. Which fields are sensitive is only a hint from their names.
- **Authorization.** An address check as the only guard of a file that writes to the database or to
  files, and an `UPDATE` or `DELETE` whose `WHERE` uses a request value. Symfony routes get the
  fuller check.
- **Accounts.** Different answers after a lookup of an account, recovery secrets sent with `mail()`,
  and fast password digests.
- **Logging.** `error_log`, and PSR-3 and Monolog loggers.

## How values are followed

Values are followed through assignments, string building, conditions, `switch`, loops, `die` and
`exit`, helper functions with global variables, constants, and `include` and `require` with a path
that the source fixes.

**Classes.** A class is found by its namespace and `use` lines, when exactly one declaration has the
name. Otherwise `php_class_unresolved` gives the reason. `new C(...)`, `$obj->m()`, `$this->m()`,
`self::`, `static::` and `parent::` are followed through traits and up to 4 parent classes, and
properties are tracked. A class or property name that is chosen at run time is not followed.

**Stored values.** A read of a column is linked to the writes of the same column. The link shows
that the value can flow there, not that a row exists or which request came first. A write whose
values do not match its column list is not linked. A value with no known writer stays in Review, and
one that only the server generates is no request value.

## Limits

- **A record of a [route known by its form](#routes-of-any-framework) shows its registration only,** not the
  other lines that hand the handler over: a queue, a pool or a second registration. With
  `$app->get('/ping', [PingCtl::class, 'show'])` beside `$queue->consume('jobs', [PingCtl::class, 'show'])`, the
  model sees the route and not the queue ([issue 328](https://github.com/zazzcode/zazzles/issues/328)).
- Not followed completely: loops, references, functions called by a variable name, calls through an
  interface, and includes whose path is not fixed (`php_dynamic_include`). Composer's autoload
  mapping is not read; namespaces are. A limit that was reached stays visible as a gap and never
  counts as protection.
- Helper calls are followed to depth 4 and 256 calls per entry, includes to depth 8. A source file
  can have 2 MiB and a value 64 paths. [Limits for Symfony](symfony-support.md#bounds)
- A function without a route follows 24 helpers, and all such functions of a scan share 2,000 steps
  ([Functions without a route](#functions-without-a-route)). An argument of a constructor that
  nothing gives has the gap `php_argument_unresolved`; in a Symfony project the gap is
  `symfony_argument_unresolved`.
- **Scan time grows with optional conditions.** A file that adds 22 optional filters to one query
  scans in seconds; 26 take one to two minutes, and each further one multiplies the time.

References: [mysqli](https://www.php.net/manual/en/book.mysqli.php) ·
[PDO](https://www.php.net/manual/en/book.pdo.php) ·
[SQLite3](https://www.php.net/manual/en/book.sqlite3.php) ·
[escapeshellarg](https://www.php.net/manual/en/function.escapeshellarg.php) ·
[htmlspecialchars](https://www.php.net/manual/en/function.htmlspecialchars.php). Results on DVWA:
[PHP evaluation](../../.zazz/evaluation/php-support-results.md)
