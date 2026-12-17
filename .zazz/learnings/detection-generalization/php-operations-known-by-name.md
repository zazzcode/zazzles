# PHP operations known by their name

The PHP slice of [operations known by their name](../../specifications/scan/operations-known-by-name.md) (PR 285, 2026-12-16 and
2026-12-17). A call of a package that the scanner does not read is recorded when the words of its name, or of its object, say what it
does. These are the sets it was checked against, what was found, what stays quiet, and what reviews 1 to 3 changed.

**How firm.** Every set was written by the implementer or the reviewer, for this work; none is an application. The applications
below show only that nothing was lost. The sets were scanned without a model. Five small paid checks on `gemini-decision-1`
asked the model about forms written for them: [SQL parts](#paid-check), [the file question](#the-file-question), and in
review 3 [redirects, requests and HTML](#paid-check-of-redirects-requests-and-html) (sent again for HTML in review 4) and
[a wording round for the file question](#a-wording-round-for-the-file-question).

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
| A headers array can be held in a variable | `$h = ['Location' => $u]; response('', 302, $h)`, `$headers = []; $headers['Location'] = $u; new Response('', 302, $headers)` were quiet (an array that is filled without `$headers = []` first is not followed) | records; `$d = ['location' => $city]; response()->json($d)` and `response($d)` stay quiet |
| A word that starts with redirect; `location()` on a response; `Refresh` with `url=` | `$this->redirector->to($u)`, `Redirector $r; $r->to($u)`, `$this->response->location($u)`, `->withHeader('Refresh', '0; url=' . $u)` were quiet | records; `$place->location($x)`, a `Refresh` without `url=` and `where('location', $city)` stay quiet |
| HTML by name wherever the reader of a framework does not record the call itself (review 1 had limited it to routes found by their form) | plain PHP `new HtmlResponse('<b>' . $_GET['n'])`, standalone HttpFoundation `new Response('<p>' . $_GET['n'])`, `new HtmlResponse(...)` in a Symfony controller were quiet | records (Poor practice); Symfony's own `Response` in a Symfony project keeps its one record |
| In a function that nobody calls, the first value of a joined text decides whether a file function asks SSRF | `fopen($cache_path . md5($uri), 'rb')` gave SSRF because `$uri` holds `base_url` | no SSRF; `fopen($_GET['u'])` and `function load($url)` keep theirs. `fopen($base . $_GET['u'])` with `$base` unknown or configured gives no SSRF, as before: the value in front chooses the host |
| `header()` reads the fixed text before the first value in every form of a text | `header("Location: $u")`, `header("Location: {$u}")`, `header(sprintf('Location: %s', $u))`, `$to = 'Location: ' . $u; header($to)` gave nothing | records; also `header('Refresh: 0; url=' . $u)` |

Applications: DVWA has 122 new redirect records in 28 entries, all at `header("Location: {$pLocation}")` in `dvwaRedirect`
(`dvwaPage.inc.php:604`), from `dvwaPageReload()` with `$_SERVER['HTTP_X_FORWARDED_PREFIX'] . $_SERVER['PHP_SELF']` and
`$_SERVER['PHP_SELF']`; all in Review. That is the form of the last row, which the scanner missed before. The other 12
applications, vuln-drupal, VulnerableSymfony and php-goof are unchanged; times are the same. The sets above are unchanged
(49 of 49; 14 of 14 and 11 of 12; 11 of 12 and 12 of 12). One record per sink and source would make the 122 two:
[#330](https://github.com/zazzcode/zazzles/issues/330).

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

## What review 3 changed

**Functions that nobody calls.** The merge with `stage` brought a list of names of dangerous calls
(`langphp/function_danger.go`): only a function that holds such a call, or leads to one, is read as a root. A call known by
its words was not on the list, so in a function that nobody calls it gave no record: of the reviewer's 20 forms, 18 gave
a record at 56d8d170 and 3 at 29124628 (lost: `response()->download(...)`, `Http::get`, `wp_remote_get`, `File::get`, `new HtmlResponse`, `withHeader('Location', ...)`,
`whereRaw`, `DB::raw`, `Log::info`, ...). The list was not extended. `phpDangerousNode` now asks the same word test as the
recorders: `phpNamedWords` (named operations; `namedUse` asks it first) and `phpSQLFragmentWords` (`sqlFragment` asks it
first). It reads the words of the chain of the object, the qualified class of a static call, and the classes that the class
or function around the call declares or makes, because the flow can know the class of an object. A call whose arguments are
all fixed text is no such operation (`Cache::get('key')`). Functions that lead only to a call known by its words are read
after the others, with what is left of the root work, so no record that the list found is lost to the bound.

| Check | Result |
| --- | --- |
| The reviewer's 20 forms in a function that nobody calls | 18 records, the same 18 as at 56d8d170. The two others are quiet there too: `private Client $client` is no HTTP client by its name (a class named `Client` counts only with HTTP in its name), and a parameter named `$password` logged in a function that nobody calls is not a secret field (`error_log('login ' . $password)` too, also on `stage`) |
| The reviewer's other probe sets (p1, p2, p3, p5, p6) | nothing lost; 5 new records in functions that nobody calls (`Redirector $r; $r->to($u)`, a promoted `Redirector`, `response()->download(...)`, a Guzzle client in a job) |
| 49 weaknesses; the two batches of own forms | 49 of 49; 14 of 14 and 11 of 12 quiet; 11 of 12 found (12 of 12 quiet), as before the merge (9 of 12 at 29124628) |
| Time | Doctrine (1,229 files of `vendor/doctrine`) 3.1–3.3 s to 3.5–3.7 s, about +12%; DVWA 1.4–1.5 s to 1.4 s; UnSAFE_Bank 1.8–1.9 s to 1.9 s. Within +25% |
| UnSAFE_Bank | 184 records before and after, none lost. Before the order above, up to 16 were lost to the root work bound |

**The HTML question** says that the framework is not known only for a record with the gap `framework_unknown`. Otherwise
it says: "The scanner took this value for HTML because a call named after a response gets it and it holds markup; the code
of that call was not read." The requests of Python and of PHP routes found by their form keep their bytes (pinned by a
test). Review 4 does the same for the contract text of `unknown-framework-html-v1`, in the guidance and in the record of the
request: without `framework_unknown` its first sentence is "A call named after a response gets text with HTML markup."
The saved record keeps its contract; only the request changes, as for the sentences of coded facts.

### Paid check of redirects, requests and HTML

2026-12-17, `gemini-decision-1`, 10 requests (10 transport attempts), PHP forms written for it, rule fixed first: each real
call answers the operation, each look-alike `not_this_operation`.

| Form | Label | Answer | Shown |
| --- | --- | --- | --- |
| `return redirect($_GET['next'])` | redirect | `sends_redirect` 0.64 | Confirmed |
| `$response->withStatus(302)->withHeader('Location', $_GET['to'])` | redirect | `sends_redirect` 0.97 | Confirmed |
| `$audit->recordRedirect($_GET['next'])` on `new AuditTrail($pdo)` | not | `not_this_operation` 0.46 | Review |
| `$runner->redirectOutput($_GET['target'])` on `new ProcessRunner([...])` | not | `not_this_operation` 0.95 | Review |
| `Http::get($_GET['url'])->body()` | request | `sends_request` 0.96 | Confirmed |
| `$client->post($_GET['hook'], ...)` on `new \GuzzleHttp\Client(...)` | request | `sends_request` 0.97 | Confirmed |
| `$httpSettings->get($_GET['key'])` on `app('settings.http')` | not | `not_this_operation` 0.97 | Not Applicable |
| `new HtmlResponse('<b>Hello ' . $_GET['n'] . '</b>')`, emitted | HTML | `writes_html` 0.92 | Confirmed |
| `response('<p>' . $_GET['q'] . '</p>')` | HTML | `writes_html` 0.67 | Confirmed |
| a body written with markup, then `Content-Type: text/plain` | not | `not_this_operation` 0.93 | Review |

10 of 10 pass. The three HTML requests carried the new basis. `redirectOutput` answered 0.949, just below the floor of 0.95,
so it stays in Review.

Review 4 sent the three HTML forms again with the new contract text, 3 requests (3 transport attempts), same rule:
`HtmlResponse` `writes_html` 0.91, `response('<p>' ...)` `writes_html` 0.63, the `text/plain` body `not_this_operation` 0.94.
3 of 3 pass; the answers and shown statuses are the same as with the old contract text.

### A wording round for the file question

The reviewer found that the yes choice nearly fits a download name (Dompdf `stream` 0.55 against a real download 0.56). One
round, rule fixed first: keep the new choices only if every real file use still answers yes, both storage keys answer no,
and the gain over today's wording is larger than that of a neutral control. 10 records: the 7 forms above and three more
download names (Dompdf `download('statements/' . ...)`, a CSV export `download('reports/' . ...)`, an invoice
`download('invoices/' . ...)`).

- A, today's wording: the 7 saved answers (same request bytes) and 3 new requests.
- C, control: today's wording with one neutral sentence ("The call is shown in named_operation."), 10 requests.
- B, new choices: yes "The call reads, writes, opens or deletes a file on the server's disk at this path, also when it then
  sends that file."; no leads with "The call makes or sends content, and the operand only names it for the browser". 10
  requests.

| Record | Label | A | C | B |
| --- | --- | --- | --- | --- |
| `File::put` | file | yes 0.85 | yes 0.87 | yes 0.87 |
| `Response::download('/var/app/exports/' . ...)` | file | yes 0.56 | yes 0.50 | **no 0.59** |
| `new LazyOpenStream` | file | yes 0.88 | yes 0.89 | yes 0.86 |
| `$filesystem->remove` | file | yes 0.92 | yes 0.90 | yes 0.87 |
| `CloudFile::put` (bucket) | storage key | no 0.77 | no 0.67 | no 0.85 |
| `RedisKeyStore::readFile` | storage key | no 0.79 | no 0.74 | no 0.84 |
| Dompdf `stream` | browser name | yes 0.55 | yes 0.66 | no 0.54 |
| Dompdf `download` | browser name | no 0.68 | no 0.72 | no 0.87 |
| CSV export `download` | browser name | yes 0.72 | yes 0.70 | no 0.57 |
| invoice `download` | browser name | yes 0.75 | yes 0.84 | yes 0.52 |
| Right | | 7 of 10 | 7 of 10 | 8 of 10 |

Reverted. B names two more download names right, but it takes a real download from disk (`Response::download` of an
export file) for content made for the browser, so a true finding would drop to Review. The control moved nothing, so the
other changes are a result of the wording. Today's wording stays; a download name of a package is a known false finding in
Review or Confirmed, which the recall-first rule accepts.

Paid requests in review 3: 10 + 3 + 10 + 10 = 33 of the 40 allowed; review 4: 3.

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
- `$pdf->stream('invoices/' . $name)` of Dompdf and other download names give a path record, and the file question often
  answers `uses_file_path` for them ([the wording round](#a-wording-round-for-the-file-question)).
- The word rules miss forms (`Storage::put`, a `Client` without HTTP in its name); asking the model once per callee instead
  is [#329](https://github.com/zazzcode/zazzles/issues/329).
- One shared helper reached from many entries gives a record per path (DVWA: 122 for one `header()` line); one record per
  sink and source is [#330](https://github.com/zazzcode/zazzles/issues/330).
- A getter whose name says URL and whose first text is fixed hides input passed to it (`redirect(build_url('https://', $u))`):
  [#331](https://github.com/zazzcode/zazzles/issues/331).
