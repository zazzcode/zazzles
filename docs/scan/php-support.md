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

A call can hold more than one function. The handler is then, in this order:

1. The function under the argument name or array key `handler`: `show` in `$app->get('/files', guard: 'audit', handler: 'show')`. The name
   counts beside the path and in an array beside the path. Deeper it is a name like any other: `['callback' => 'show', 'errors' => ['handler' => 'check']]` gives `show`.
2. The first function without a name or key: `show` in `$app->get('/files', 'show', guard: 'audit')`.
3. The first function under any other name or key: `show` in `['callback' => 'show', 'args' => ['id' => ['validate_callback' => 'check']]]`.

A value that the scan does not read as a function does not count. A function that is not the handler has no route of its own. A command, SQL or a
file path in it is found [under the function](#functions-without-a-route), and so are HTML that it returns with a value read from the request
([the forms](how-it-works/middleware-by-language.md#html-that-a-middleware-returns)) and a request to an address from the request, `file_get_contents($_GET['u'])`.

The form of a call does not always say which function is the handler. The scan takes the wrong one, `check`, in these calls:

- `check` has the name `handler`: `$app->get('/files', 'show', handler: 'check')`.
- `check` has no name and the handler has another one: `$app->get('/files', 'check', view: 'show')`, `['callback' => 'show', ['x' => 'check']]`.
- `handler` stands in an array of its own, where it only wins over functions of the same array: `$app->get('/files', 'check', ['handler' => 'show'])`,
  `$app->get('/files', guard: 'check', options: ['handler' => 'show'])`.
- The handler is not read: `['callback' => $unknown, 'args' => ['id' => ['validate_callback' => 'check']]]`.
- Both have another name and `check` is the first: `['before' => 'check', 'uses' => 'show']`, `['guard' => 'check', 'options' => ['handler' => 'show']]`.

A closure that only registers routes is the body of a group, not the handler of a route. The exact rule and its limits:
[a closure that only registers routes](how-it-works/entries.md#php-route-groups).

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
(`PingCtl::show`); a function written in the call has no name. With `outside` the record keeps its status, with
`cannot_tell` it is Review. The record shows the registration only ([why](how-it-works/following-values.md#routes-known-by-their-form)), so `operator` and
`project_code_only` do not close the record: an injection stays in Review.

### Functions without a route

A dangerous call that no page and no route reaches is recorded under the nearest function that the project does
not call itself: a controller whose route is not read, a job, a message handler, a GraphQL resolver, a gRPC
method, a hook of WordPress. The entry has the kind `function`, for example
`function App\Jobs\Resize::handle (app/Jobs/Resize.php:6)`, and the gap `function_origin_unread`. The decision
model is asked who can set the values that the dangerous call of the record receives
([question](findings-schema.md)). Each parameter can hold data from outside, and so can a value that the
constructor takes, and a value that a closure takes with `use ($x)` from a function around it that the project does
not call (`return function (App $app, array $settings) { ... }`).

HTML that such a function returns has a record when the text holds markup and a value that is read from a request:
`return '<b>' . $_GET['x']`, `"<b>$x</b>"` or `sprintf('<b>%s</b>', $x)` in a class of `$app->add(...)`. A value counts
when it comes from a superglobal, from `request()` or `$this->request`, or from a step below a parameter whose name or
type says request (`$req->query('x')`, `ServerRequestInterface $r`). A plain parameter does not count, because
`function badge($name) { return '<b>' . $name; }` is a helper. Whether the returned text is sent was not read (gap
`returned_text_unread`), so without a model the record is Review, and the decision model is asked whether the text is
written to the response as HTML. No record: a call of a helper that is returned as it is (`return page($_GET['x'])`),
in a route too, and a function that the project calls and hands to nobody. `file_get_contents`, `fopen` and the other
file functions ask SSRF beside the file path for the same values, when the value stands first in the address.

A closure that a function returns, such as the middleware of `$app->add(auth())`, is such an entry, `(no name)` with its
file and line. Its code is a function of its own: [Shared code and middleware](interpreting-results.md#shared-code) and
the [JSON reference](findings-schema.md#function-around-an-operation) name it `function returned by auth`, with its own
lines, never those of `auth`. Nothing links it to `$app->add(...)` or to the routes yet. A closure that a file returns
(`return function (App $app, array $settings) { ... }` at the top of a file) has no function with a name around it: it
and a closure it returns have the label of their file and line, `function (no name) (routes.php:3)`, as a closure
written in a call has.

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

What is found under the function instead of the route, and what is not found:
[other entries, PHP](how-it-works/other-entries.md#php).

### Registered functions

The saved file lists each line that hands a function of the project to other code, such as `$app->add([Auth::class, 'check'])`. What is saved
in PHP, and what it does not say: [middleware by language, PHP](how-it-works/middleware-by-language.md#php).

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
- **SSRF.** `file_get_contents`, `fopen` and the cURL functions with a value from the request, and a literal `curl`
  or `wget` shell command, in every framework. In a function that nobody calls, a file opened for reading asks
  SSRF only when its name is a request value or an address. In a joined text only the first value counts:
  `fopen($cache_path . md5($uri), 'rb')` names a file.
- **Redirects.** `header('Location: ' . $url)` in every form of the text: `"Location: $url"`, `"Location: {$url}"`,
  `sprintf('Location: %s', $url)`, and a variable that holds such a text. The fixed text before the first value
  names the header. A `Refresh` header whose text holds `url=` counts as well.
- **Mass assignment.** `foreach ($_POST as $k => $v) { $obj->$k = $v; }` and the same with `set…`
  methods of a class of the project. Which fields are sensitive is only a hint from their names.
- **Authorization.** An address check as the only guard of a file that writes to the database or to
  files, and an `UPDATE` or `DELETE` whose `WHERE` uses a request value. Symfony routes get the
  fuller check.
- **Accounts.** Different answers after a lookup of an account, recovery secrets sent with `mail()`,
  and fast password digests.
- **Logging.** `error_log`, `syslog`, and PSR-3 and Monolog loggers.

### Operations that are known by their name

A package that the scanner does not know can still redirect, send a request, use a file, write HTML or a log. These
calls are recorded in every framework when the words of the name say what they do, and the record has the gap
`operation_from_name` and is never Protected. The decision model sees the code. For a redirect, a request, a file or HTML it
is also asked whether the call is that operation; a sure "no" makes the record Not applicable
([SSRF](analysis/ssrf.md#verified-clients)). A function of the project is read instead, and so is a function or class of
PHP itself (`syslog`, `SplFileObject`): its meaning is fixed. Such calls are also found in a function that the project
does not call. The words below are a list for now; asking the model what an unread call does is
[#329](https://github.com/zazzcode/zazzles/issues/329).

- **Redirects:** `redirect($url)`, `redirect()->to($url)`, `new RedirectResponse($url)`, `$response->withLocation($url)`,
  `$this->response->location($url)`, and a word that starts with redirect (`$this->redirector->to($url)`, a parameter
  `Redirector $r`). A `Location` header counts only on a call whose name or object says header or headers
  (`->withHeader('Location', $url)`, `$response->headers->set('Location', $url)` outside Symfony), or whose name says
  response or redirect, where an array of headers comes after the body (`response('', 302, ['Location' => $url])`, or
  `$h` that holds such an array). A `Refresh` header whose text holds `url=` counts as a `Location` header.
  `where('location', $city)`, `session()->put('location', $x)` and `response()->json(['location' => $x])` are data.
  A destination that a fixed name chooses is no record: `redirect(route('posts.show', $post))`. That holds for an
  unread call whose name says route, URL or action and that gets a fixed text first and the request value only after
  it. Any other unread call can return a later argument (`session('url.intended', $url)`, `old('next', $url)`), and a
  function of PHP keeps its meaning (`vsprintf('%s', [$url])`). Such a getter hides the request value for now
  (`redirect(build_url('https://', $u))`, [#331](https://github.com/zazzcode/zazzles/issues/331)).
- **Requests to other servers:** `get`, `post`, `request` and the like on an object whose class or variable is named
  after HTTP or a client: `$client->get($url)`, `$this->httpClient->post($url)`, `Http::get($url)`. A variable named
  `$client` counts; a class named `Client` counts only with HTTP in its name (`GuzzleHttp\Client`, not `Predis\Client`).
  What a request returned is no client (`Http::get($url)->collect()->get($key)`), and an array is no URL
  (`$search->get(['index' => 'u', 'id' => $id])`). Without such a name, the value has to start with fixed text before
  outside text, as in `$api->get('https://' . $host . '/a')`.
- **Files:** `response()->download($path)`, `File::put($path, ...)`, `new LazyOpenStream($path, 'r')`. A cache or a
  stream alone is no file. The model is asked whether the call reads, writes, opens, deletes or sends a file in the file
  system at that path; a cache, a key of a storage service or a name only shown to the browser is not.
- **HTML:** `new HtmlResponse($html)`, and a text with markup given to a response, in every framework and in plain PHP,
  unless the reader of a framework records that call itself: Symfony's own `Response` in a Symfony project keeps its
  own record. A text with markup that a handler returns counts only in a route found by its form.
- **SQL parts:** `whereRaw('a = ' . $x)`, `DB::raw(...)`, and `where("a = '$x'")` when the text compares. A value
  in another argument is bound.
- **Logs:** `debug`, `info`, `warning`, `error` and the like on an object named after a logger.

Laravel's `e()` is not read as escaping yet, so such output stays in Review.

## How values are followed

Values, classes and stored values are followed as described in [following values, PHP](how-it-works/following-values.md#php).

## Limits

Each limit is explained on the page that describes the mechanism:

- A record of a route known by its form shows its registration only ([following values](how-it-works/following-values.md#routes-known-by-their-form)).
- A closure that only registers routes can be taken for a handler, and the other way round ([entries](how-it-works/entries.md#php-route-groups)).
- Loops, references, calls by a variable name or through an interface, and includes with a path that is not fixed are not followed completely
  ([following values](how-it-works/following-values.md#php)).
- Some routes are found under their function, and some calls are not found ([other entries](how-it-works/other-entries.md#php)).
- Helpers, includes, file size and functions without a route have fixed bounds ([limits by
  language](how-it-works/bounds-and-gaps.md#limits-by-language)).
- Scan time grows with optional conditions ([code that takes long](how-it-works/bounds-and-gaps.md#slow-code)).
- Middleware is not linked to the routes that it runs for ([why](how-it-works/middleware-routes.md)).
- Settings written in code are mostly not read ([settings](how-it-works/settings-and-configuration.md#limits-and-nuances)).

References: [mysqli](https://www.php.net/manual/en/book.mysqli.php) ·
[PDO](https://www.php.net/manual/en/book.pdo.php) ·
[SQLite3](https://www.php.net/manual/en/book.sqlite3.php) ·
[escapeshellarg](https://www.php.net/manual/en/function.escapeshellarg.php) ·
[htmlspecialchars](https://www.php.net/manual/en/function.htmlspecialchars.php). Results on DVWA:
[PHP evaluation](../../.zazz/evaluation/php-support-results.md)
