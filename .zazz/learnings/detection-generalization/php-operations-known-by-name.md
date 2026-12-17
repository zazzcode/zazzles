# PHP operations known by their name

The PHP slice of [operations known by their name](../../specifications/scan/operations-known-by-name.md) (PR 285, 2026-12-16 and
2026-12-17). A call of a package that the scanner does not read is recorded when the words of its name, or of its object, say what it
does. These are the sets it was checked against, what was found, what stays quiet, and what review 1 changed.

**How firm.** Every set was written by the implementer or the reviewer, for this work; none is an application. The applications
below show only that nothing was lost. No set was judged by a model for this page.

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
at the slice and again after review 1. UnSAFE_Bank's Backend (CodeIgniter 3 with its vendor folder) was also unchanged after
review 1 (166 records).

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

## Open

- `new SplFileObject($path)` and `SplFileInfo::openFile` are PHP's own and are not covered by `php-filesystem-v1`, so they give no
  path record.
- `Requests::get($url)` of the Requests library (WordPress) is no longer read by name; `wp_remote_get` is.
- A call such as `Str::replace('a', 'b', $url)` puts the request value after a fixed first argument, so its result counts as chosen
  by a name.
- `Storage::download/get`, `Http::baseUrl`, `getimagesize`, Symfony `headers->set('Location', $u)` inside Symfony, an inherited
  static method, `'Hello ' . $name` without markup, and Laravel `e()` (known limits of the review).
- The question for `php-named-file-v1` is added at the merge-up with the shared part (PR 281).
