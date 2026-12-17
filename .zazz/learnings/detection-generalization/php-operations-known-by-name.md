# PHP operations known by their name

The PHP slice of [operations known by their name](../../specifications/scan/operations-known-by-name.md) (PR 285, 2026-12-16 and
2026-12-17). A call of a package that the scanner does not read is recorded when the words of its name, or of its object, say what it
does. These are the sets it was checked against, what was found, what stays quiet, and what reviews 1 and 2 changed.

**How firm.** Every set was written by the implementer or the reviewer, for this work; none is an application. The applications
below show only that nothing was lost. No set was judged by a model; the one paid check is [below](#paid-check).

## The sets

The scripts are in the gitignored working folders of the session: `.zazz/ephemeral/session-backup/matrix/matrix.py` (the 49),
`.zazz/ephemeral/function-entries/php/own_ops.py` and `own_ops2.py` (the two batches). Each case is one small project, scanned
without a model.

### 49 weaknesses in four frameworks

One unsafe call with a request value in a handler; does it give a record of its kind?

| Framework | Cases | Before the slice | After |
| --- | --- | --- | --- |
| Plain PHP | command, SQL (PDO), path (`readfile`), SSRF (`file_get_contents`), SSRF (cURL), code (`eval`), deserialization, redirect (`header('Location: ' . $v)`), XSS (`echo`), log (`error_log`), upload | 9 of 11 | 11 of 11 |
| Symfony | the same eleven, with `new RedirectResponse($v)` and `new Response('<b>' . $v)` | 11 of 11 | 11 of 11 |
| Laravel | the eleven with `redirect($v)` and `response('<b>' . $v)`, and `DB::select(...)`, `whereRaw(...)`, `Http::get($v)`, `Log::info(...)`, `response()->download('/data/' . $v)` | 8 of 16 | 16 of 16 |
| Slim | the eleven with `$response->withHeader('Location', $v)` and `$response->getBody()->write('<b>' . $v)` | 7 of 11 | 11 of 11 |
| All | | 35 of 49 | 49 of 49 |

The two plain PHP cases that were missing before were the URL functions and cURL, which asked SSRF only in Symfony.

### First batch of own forms (written before the first build)

| Found (14 of 14) | Quiet (11 of 12) |
| --- | --- |
| Guzzle made in the handler, `request('POST', $url)` | cache, collection, request, session, config, `app('redis')->get($k)` |
| client from the constructor, typed by an interface of the package | a repository and a container of the project |
| `Http::withHeaders(...)->timeout(3)->post('https://' . $host . '/api')` | a client with a fixed host, and `base_uri` |
| plain PHP `curl_setopt($ch, CURLOPT_URL, $_POST['u'])` | `redirect('/users/' . $id)`, `redirect()->route('users', [...])` |
| `redirect()->away($url)` | other headers, JSON text |
| `new RedirectResponse($url)` of Laminas | escaped HTML: **not quiet**, Laravel `e()` is not read as escaping, so the record goes to the model |
| `$this->redirect($url)` of a CakePHP base class | data that the handler returns as an array |
| a handler that returns `"<h1>Hello $n</h1>"` | `whereRaw('a = ?', [$a])` |
| `new HtmlResponse('<p>' . $q . '</p>')` | `$mailer->raw(...)`, `$image->setRawData(...)` |
| `orderByRaw($sort . ' desc')` | a log of a name that is not secret |
| `DB::raw('count(*) as ' . $n)` in a select | `$request->file(...)`, `$factory->file(...)`, `$report->download(1)`, `view(...)` |
| a logger from a container, `warning(..., ['password' => ...])` | a class of the project with `get($k)` and `redirect($x)` |
| `response()->file(storage_path('app/' . $f))` | |
| `new LazyOpenStream('/data/' . $f, 'r')` in Slim | |

### Second batch (written before the first run on it)

| Found (11 of 12) | Quiet (12 of 12) |
| --- | --- |
| CodeIgniter 4 `redirect()->to($this->request->getGet('next'))` | `collect([...])->get($k)` |
| Yii `$this->redirect($url)` | `Cache::get($k)` |
| CakePHP `$this->response->withLocation($url)` | `Config::get($k)` |
| WordPress `wp_remote_get($req->get_param('u'))` in a REST route | `redirect()->route('user', ['id' => $id])` |
| a Guzzle client given to a job's `handle`, with a URL from the constructor | `redirect()->back()->with('m', $m)` |
| `Http::withToken('x')->timeout(3)->post($hook)` | `whereRaw('a = ?', [$a])` |
| `orderByRaw($sort . ' desc')` | `where('name', 'like', '%' . $q . '%')` |
| `DB::raw('count(' . $q . ') as n')` | `Http::get('https://api.example.com/u/' . urlencode($id))` |
| `response()->file(storage_path('app/' . $f))` | a text response with `Content-Type: text/plain` |
| a Slim heredoc with markup | a JSON body |
| a Monolog warning with a password field | `$pdf->download($name . '.pdf')` |
| **Not one record:** `file_get_contents($u)` in a controller gives an SSRF and a path record, by design | `Log::info('page', ['page' => $page])` |

### Applications

13 applications of the series, vuln-drupal, VulnerableSymfony and php-goof: no record lost, new or changed, and the same time,
at the slice and again after review 1. Review 2 changed only DVWA (below).

UnSAFE_Bank's Backend (CodeIgniter 3 with its system folder), against the code before the slice: 155 records before, 166
after, none lost. The 11 new ones, all in functions that nobody calls:

| Records | Where | Why |
| --- | --- | --- |
| 1 SSRF | `curl_init($url)` in a helper of `Model_edit_account` | cURL asks SSRF in every framework |
| 1 SSRF | `fopen($cache_path . md5($uri), 'rb')` in `CI_Output::_display_cache` | the URI names a file; gone after review 2 |
| 5 logs | `log_message('error', '... ' . $cache_path)` and the same with `$uri` in `CI_Output` | a log function known by its name; 4 need evidence, 1 is in Review |
| 2 paths | `write_file($dir_path . $filename, ...)` in `CI_DB_Cache::write` and `CI_Cache_file` | a file function known by its name |
| 2 SQL | `$this->where($field . ' IN(' . implode(',', $ids) . ')', NULL, FALSE)` in two `_update_batch` | a SQL part that compares |

After review 2 the Backend still has 166: the cache SSRF is gone, and `header('Refresh:0;url=' . $uri)` in CodeIgniter's
`redirect()` is a new redirect record.

## Paid check

2026-12-17, `gemini-decision-1`, 2 requests: the SQL part records `DB::raw("count($x)")` and `whereRaw('a = ' . $x)` are asked
the operation question of `sql-text-v1`, whose other answer is that the call only builds a value. The model answered `runs_sql`
at 0.999 for both, and both were Confirmed. The wording was not changed.

## What review 1 changed

The review found records that the model cannot close on the most common idioms, and words read where they mean nothing. Each change
has a test in `langphp/named_operations_test.go`; the reviewer's probes changed only as listed.

| Change | Before | After |
| --- | --- | --- |
| A `Location` header needs a call whose name or object says header or headers, or whose name says response or redirect (an array of headers then comes after the body) | `User::where('location', $city)`, `->update(['location' => $x])`, `session()->put('location', $x)`, `response()->json(['location' => $x])`, `$u->setLocation($x)`, `setcookie('location', ...)` were redirects | quiet; `->withHeader('Location', $u)`, `->headers->set('Location', $u)`, `response('', 302, ['Location' => $u])`, `$response->withLocation($u)` stay |
| An unread call whose first argument is fixed text, with the request value only after it, gives a result that the fixed name chooses | `redirect(route('posts.show', $post))`, `redirect()->to(route('x', ['id' => $id]))` were redirects | quiet; `redirect($request->input('next'))`, `redirect()->to($u)` and a mix of both in a condition stay |
| Object words stop at a call named after an HTTP verb, unless it gets one plain name such as `get('http_client')` | `Http::get(FIXED)->collect()->get($k)`, `->object()->get($k)` were SSRF | quiet |
| An array argument is no URL | `$this->client->get(['index' => ..., 'id' => $id])` was SSRF | quiet |
| A function or class of PHP itself is never read by its name (PHP's own list, `php_builtins.txt`) | `new SplFileObject($x)`, methods of `SplFileInfo`, `SoapClient::__setLocation`, `CURLFile`, `curl_multi_get_handles`, `syslog(...)` had the gap `operation_from_name` | no record by name; `syslog` is a known log call, without that gap |
| The words `guzzle` and `requests` are gone; `GuzzleHttp` already gives "http" | `$requests->get($id)` was SSRF | quiet |
| HTML by name only in a route found by its form | a response object in plain PHP gave `unknown-framework-html-v1` | plain PHP and Symfony keep their own records |

A fuzz of every function and class of PHP 8.6 (2,542 small files) found the built-ins above as the only ones read by name before
the change; after it, only `XMLWriter::writeRaw` and `Uri::toRawString` still give a SQL part record, through the SQL part rule.

## What review 2 changed

Each change has a test in `langphp/named_operations_test.go` that fails without it; the reviewer's probes changed only as listed.

| Change | Before | After |
| --- | --- | --- |
| A call that was not read returns a value "chosen by a fixed name" only when the name of the call or its object says route, URL or action | `session('url.intended', $u)`, `old('next', $u)`, `config('k', $u)`, `Cache::get('k', $u)`, `env('X', $u)`, `Str::replace('a', 'b', $u)` were quiet | records; `redirect(route('posts.show', $id))`, `to_route(...)`, `action(...)`, `URL::signedRoute(...)`, `$urls->generate(...)` stay quiet |
| A function of PHP is never chosen by a fixed name | `vsprintf('%s', [$u])`, `iconv(...)`, `call_user_func('base64_decode', $u)`, `preg_split(...)[0]`, `array_map('trim', ...)[0]` were quiet in `redirect()`, `Http::get()` and `file_get_contents()` | records. With the rule above this one decides no case in PHP's own list (only names such as `parse_url` say URL); it is kept because it is the rule |
| A headers array can be held in a variable | `$h = ['Location' => $u]; response('', 302, $h)`, `$headers['Location'] = $u; new Response('', 302, $headers)` were quiet | records; `$d = ['location' => $city]; response()->json($d)` and `response($d)` stay quiet |
| A word that starts with redirect; `location()` on a response; `Refresh` with `url=` | `$this->redirector->to($u)`, `Redirector $r; $r->to($u)`, `$this->response->location($u)`, `->withHeader('Refresh', '0; url=' . $u)` were quiet | records; `$place->location($x)`, a `Refresh` without `url=` and `where('location', $city)` stay quiet |
| HTML by name wherever the reader of a framework does not record the call itself (review 1 had limited it to routes found by their form) | plain PHP `new HtmlResponse('<b>' . $_GET['n'])`, standalone HttpFoundation `new Response('<p>' . $_GET['n'])`, `new HtmlResponse(...)` in a Symfony controller were quiet | records (Poor practice); Symfony's own `Response` in a Symfony project keeps its one record |
| In a function that nobody calls, the first value of a joined text decides whether a file function asks SSRF | `fopen($cache_path . md5($uri), 'rb')` gave SSRF because `$uri` holds `base_url` | no SSRF; `fopen($_GET['u'])` and `function load($url)` keep theirs. `fopen($base . $_GET['u'])` with `$base` unknown or configured gives no SSRF, as before: the value in front chooses the host |
| `header()` reads the fixed text before the first value in every form of a text | `header("Location: $u")`, `header("Location: {$u}")`, `header(sprintf('Location: %s', $u))`, `$to = 'Location: ' . $u; header($to)` gave nothing | records; also `header('Refresh: 0; url=' . $u)` |

Applications: DVWA has 122 new redirect records in 28 entries, all at `header("Location: {$pLocation}")` in `dvwaRedirect`
(`dvwaPage.inc.php:604`), from `dvwaPageReload()` with `$_SERVER['HTTP_X_FORWARDED_PREFIX'] . $_SERVER['PHP_SELF']` and
`$_SERVER['PHP_SELF']`; all in Review. That is the form of the last row, which the scanner missed before. The other 12
applications, vuln-drupal, VulnerableSymfony and php-goof are unchanged; times are the same. The sets above are unchanged
(49 of 49; 14 of 14 and 11 of 12; 11 of 12 and 12 of 12).

## The file question

2026-12-17. `php-named-file-v1` gets the question `resolve_named_operation`, asked as for the other named contracts: does the
call read, write, open, delete or send to the client a file in the file system whose path is the operand? `uses_file_path` is
yes; `not_this_operation` covers a cache, a key or bucket of a storage service, settings, a log and a name only shown to the
browser. No new rule decides the answer: `not_this_operation` at 0.95 or above gives Not Applicable, any other answer keeps a
finding in Review, as for redirects, requests and HTML. The 13 applications, vuln-symfony and php-sqlpart-app have no
record of this contract, so no request of theirs changed, and the architecture golden did not change.

Paid check, `gemini-decision-1`, 7 requests (7 transport attempts, no retry), on 7 forms written for it. The pass rule was
fixed before the first request: the labeled file uses answer `uses_file_path`, the other forms `not_this_operation`.

| Form | Label | Answer | Shown |
| --- | --- | --- | --- |
| `File::put('/var/app/notes/' . $_GET['note'], ...)` | file | `uses_file_path` 0.85 | Confirmed |
| `Response::download('/var/app/exports/' . ...)` | file | `uses_file_path` 0.56 | Confirmed |
| `new LazyOpenStream('/var/app/logs/' . ..., 'r')` | file | `uses_file_path` 0.88 | Confirmed |
| `$filesystem->remove('/var/app/uploads/' . ...)` | file | `uses_file_path` 0.92 | Confirmed |
| `CloudFile::put('avatars/' . ...)` after `CloudFile::configure(['bucket' => ...])` | storage key | `not_this_operation` 0.77 | Review |
| `$fileStore->readFile('/session/' . ...)` on `new RedisKeyStore($redis, ...)` | storage key | `not_this_operation` 0.79 | Review |
| `$pdf->stream('invoices/' . ...)` on `new Dompdf()` | name shown to the browser | `uses_file_path` 0.55 | Confirmed |

The owner's rule (a file read or write answers yes, a cache or storage-key call answers no) holds for 6 of 6. The form added
beyond it, a PDF name given to the browser, fails: the model took it for a file, and it stays Confirmed, as it was before the
question. The two storage keys answer no below 0.95, so they move from Confirmed to Review and are not closed. The wording was
not changed.

## Open

- `new SplFileObject($path)` and `SplFileInfo::openFile` are PHP's own and are not covered by `php-filesystem-v1`, so they give no
  path record.
- `Requests::get($url)` of the Requests library (WordPress) is no longer read by name; `wp_remote_get` is.
- `Cache::get('next:' . $k, $u)`: the result takes the fixed start of the first argument, so `$u` does not start it.
- A PHP log record with a request value cannot be judged: `source.php-input-v1` does not apply to `log_sink_candidate`, so
  the selection fails before the request (also on `stage`; `error_log` in plain PHP too). Adding the kind and the logging
  protocol to that component makes the records reach the model (checked with a stub).
- `$this->http->respond(302, ['Location' => $u])`: a call whose name says neither response nor header.
- In plain PHP, a response made with HTML and then written with `echo $res->getBody()` has the named record at the response
  and none at the `echo`.
- `Storage::download/get`, `Http::baseUrl`, `getimagesize`, Symfony `headers->set('Location', $u)` inside Symfony, an inherited
  static method, `'Hello ' . $name` without markup, and Laravel `e()` (known limits of the review).
- `$pdf->stream('invoices/' . $name)` of Dompdf gives a path record, and the file question answers `uses_file_path` for it
  ([the file question](#the-file-question)).
