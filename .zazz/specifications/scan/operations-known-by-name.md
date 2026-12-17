# Operations that are known by their name

## Capability and authorization

A dangerous call of a package is found although no list names the package. The owner asked on 2026-12-16 for general support with hardly any code for single frameworks, with extra
attention for Python and PHP. The bar is 80% of the weaknesses in each framework, and at most 25% more scan time.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [general detection](../../standards/general-detection.md), [scan design](../../standards/scan-design.md),
[how a status is decided](../../architecture/decisions.md), [functions called from outside](functions-called-from-outside.md), [testing](../../standards/testing.md).

## Problem

```python
httpx.AsyncClient().get(request.args["url"])   # nothing: only httpx.get was listed
redirect(request.query.next)                   # nothing in Bottle: only Flask, Django, Starlette and aiohttp were listed
```

Routes of every framework are found, but the dangerous call in them was found only for listed packages. 19 of 38 common dangerous Python calls gave a record.

## Behavior

1. **Operations of the language and its standard library** are listed, because their meaning is fixed: starting a process, opening and deleting files and directories,
   and the network clients whose names do not say HTTP. These connect to the host or URL of their first argument or keyword: `ftplib.FTP`, `smtplib.SMTP`,
   `poplib.POP3`, `imaplib.IMAP4` (with their TLS forms and `LMTP`), `telnetlib.Telnet`, `socket.create_connection`, `asyncio.open_connection`,
   `xmlrpc.client.ServerProxy` and `urllib.robotparser.RobotFileParser` (contract `python-network-client-v1`). They are not known by a name and have no
   `operation_from_name` gap.
2. **Operations of packages are known by two names:** what is called and what made the object. `get`, `post`, `request` and the like send a request when the object was made or
   imported by a name with `http`, `requests`, `urllib` or `fetch`. `requests` and `urllib` are names of a package and a module of the standard library; they stay in the name rule
   because the question of 6 cannot replace it: without a word, every `get(value)` would be sent. A name with `redirect` redirects. No other package is named. What a request
   returned (`requests.get(url).json()`) is not a client.
3. **HTML in a route of an unknown framework:** a text whose string literals hold a tag, which the handler returns or gives to a call named `html`, `HTMLResponse`, `Response` or
   `make_response`. A returned dictionary is JSON. A response that says it is not HTML gives no record: a string literal in it is, as a whole, a media type
   (`application/json`, `application/problem+json; charset=utf-8`, `text/plain`, `octet-stream`), or the body is what a call with `json` in its name returned (`json.dumps(...)`, `jsonify(...)`). A literal that holds markup or other words (`'<script type="application/ld+json">'`, `'JSON: <b>'`) and a header made by such a call say nothing.
   A name of a variable says nothing (`user_json` can hold markup), and markup around `json.dumps(value)` is still HTML.
4. **A function of the project is never taken for a package.** It is read instead. **A name of the standard library keeps its meaning** (Behavior 1) and is not read by name:
   `contextlib.redirect_stdout`, `http.cookies`. Its own HTTP clients in `http.client` and `urllib.request` are read as clients are.
5. **Limit.** Records of 2 have the gap `operation_from_name`, those of 3 `framework_unknown`. Both work alike: the record is sent, an unsafe answer can be Confirmed, and the record is never Protected.
   The request holds the line that makes the object, so the model sees what it is.
6. **The model is asked whether the code is the operation.** A name can mislead: `cache.get(key)` on a dictionary of a client package, `audit.record_redirect(url)`. The request of
   every record of 7 gets one closed question beside those of its family, `resolve_named_operation` (`named-operation-v1`): does the call send a request to the operand, send a
   redirect to it, or write the value to the response as HTML? The answers are that operation, `not_this_operation` and `unknown`. `not_this_operation` with a probability of at
   least 0.95, the floor of the SQL text request, gives Not Applicable, "the named call is not this operation". In a judged record every other answer, a weaker one
   or a response without this answer turns a finding into Review, also a poor practice that a scanner rule gave, such as raw HTML output. When the code is the
   operation, the family's questions and the scanner's rules decide as before. A record that was not judged, or whose judging failed, has no answer: it keeps the
   poor practice of a scanner rule, as every record does without a model. Requests of other records keep their bytes.
7. **Contracts** are shared by all languages: `package-http-client-v1`, `named-redirect-v1`, `unknown-framework-html-v1`.
8. Known operations keep their records, contracts and requests.

## Out of scope

Logs, SQL and files of packages. `marshal.loads`, the name of an archive given to `zipfile.ZipFile`, parts of SQL in Django's `extra(...)`.

## Acceptance

| Check | Result |
| --- | --- |
| 38 dangerous Python calls in a route | 35 recorded, 19 before |
| Ten weaknesses in Flask, FastAPI, Django, Bottle, aiohttp | 50 of 50 |
| 18 calls that only look alike (`redis.get`, `cache.get`, `is_redirect`, JSON with markup) | 18 quiet |
| 13 applications | no record lost, new or changed; same time |
| 14 routes judged by `gemini-decision-1`, real weaknesses beside safe twins | 8 of 8 real ones Confirmed, 0 of 6 safe ones |
| Django sample | 1 new record, `redirect_to_login(request.get_full_path())`, harmless, in Review |
| Review 1: the question about the operation | Asked for the three contracts and nothing else: of every parse fixture, only the named redirect of `form-routes` changes its request; `not_this_operation` gives Not Applicable, `unknown` Review (offline stubs) |
| Review 1: names that only look like the operation | `.json().get(k)`, `contextlib.redirect_stdout`, a comparison `<limit` and a returned dictionary give no record; `CaseInsensitiveDict().get(k)`, `is_redirect(u)` and `audit.record_redirect(u)` are left to the question |
| Review 1: 13 applications, Django sample, `urllib`, `http`, `xmlrpc` and `pip` of the standard library | no record lost, new or changed; same time |
| Paid check: raw HTML with `mimetype="text/csv"` in an unknown framework, `not_this_operation` at 0.91 | Review, not Poor practice; with no answer Review, with `writes_html` the rule's Poor practice (offline stubs) |
| Paid check fix: 13 applications | no record lost, new or changed |
| Review 2: `user_json = k; return '<p>' + user_json + '</p>'`, `Response('<p>' + data_json + '</p>')`, markup around `json.dumps(k)`, a literal `'jsonish'` | XSS records; `content_type='application/json'`, `mimetype='text/plain'`, `Response(json.dumps(...))` and `jsonify(...)` stay quiet |
| Review 3: `'<a href="/api/json">' + k`, `'<script type="application/ld+json"></script><p>' + k`, `'JSON: <b>' + k`, `Response('<p>' + k, headers={'X-Kind': 'json'})`, `headers=json_headers()` | XSS records; `content_type='application/problem+json; charset=utf-8'` and `Response(body=json.dumps(...))` stay quiet |
| Review 2: the standard library's network clients of 1 | 13 forms recorded as `python-network-client-v1` without `operation_from_name`; a fixed server and a project module named `smtplib` are not |
| Review 2: 13 applications, architecture baseline | no record lost, new or changed; same time; no fixture request changes |

The sets, requests and results are in the [learnings](../../learnings/detection-generalization/operations-known-by-name.md).

The first slice is the shared part and Python. PHP and JavaScript follow in their own pull requests.

### PHP slice

PHP reads redirects, requests, files, HTML, SQL parts and logs by name (`langphp/named_operations.go`, `sql_fragment.go`). Files use the contract
`php-named-file-v1`, which only PHP needs so far; it becomes a shared name when a second language uses it. `file_get_contents`, `fopen` and cURL
ask SSRF in every framework, not only in Symfony. Redirects, requests and HTML use the shared contracts of 7, so their records get the question
of 6. `php-named-file-v1` gets it too: does the call read, write, open, delete or send to the client a file in the file
system whose path is the operand (`uses_file_path`)? A cache, a key or bucket of a storage service, settings, a log or a
name only shown to the browser is `not_this_operation`. The answers decide as in 6.

Rules from review 1 of the PHP slice:

- A function or class of PHP itself is never read by its name (`syslog`, `SplFileObject`, a method of `SplFileInfo`); the list
  is PHP's own (`langphp/php_builtins.txt`). `syslog` is a known log call.
- A `Location` header needs a call whose name or object says header or headers, or whose name says response or redirect;
  for the latter an array of headers comes after the body.
- What an unread call returns when its first argument is fixed text and the request value comes in only after it is
  chosen by that name: `redirect(route('posts.show', $post))` is no record.
- Object words stop at a call named after an HTTP verb (what a request returned is no client), and an array is no URL.
- HTML is read by name only in a route found by its form (a framework that is not known). Review 2 replaced this rule
  (below).

Rules from review 2:

- What an unread call returns is chosen by a fixed name only when the name of the call or of its object says route, URL
  or action (`route`, `to_route`, `URL::signedRoute`, `$urls->generate`), a fixed text comes first and the request value
  only after it. Any other unread call can return a later argument (`session('url.intended', $u)`, `old('next', $u)`,
  `Cache::get('k', $u)`), and a function of PHP is never chosen by a name (`vsprintf`, `iconv`, `preg_split`). A getter
  named after a URL that gets the request value after a fixed text still hides it: [#331](https://github.com/zazzcode/zazzles/issues/331).
- A headers array can be held in a variable (`$h = ['Location' => $u]; response('', 302, $h)`).
- A word that starts with redirect counts (`Redirector`); `location($u)` on an object named response counts; a `Refresh`
  header whose text holds `url=` counts as a `Location` header, in `header()` too.
- HTML is read by name wherever the reader of a framework does not record the call itself: plain PHP, standalone
  HttpFoundation, and a response class of another package in a Symfony controller.
- In a function that nobody calls, only the first value of a joined text decides whether a file function asks SSRF.
- `header()` reads the fixed text before the first value in every form: `"Location: $u"`, `"Location: {$u}"`,
  `sprintf('Location: %s', $u)`, and a variable that holds such a text.

Rules from review 3:

- A function that nobody calls is read when it holds, or leads to, a call that the word tests of the recorders accept
  (`phpNamedWords`, `phpSQLFragmentWords`) with at least one argument that is not fixed text. Those functions are read
  after the functions that the list of dangerous names finds, within the same bound of work.
- The HTML question names a framework that is not known only for a record with `framework_unknown`. Review 4: so does
  the contract text of `unknown-framework-html-v1` in the request; otherwise its first sentence is "A call named after a
  response gets text with HTML markup."
- The word lists stay until [#329](https://github.com/zazzcode/zazzles/issues/329) asks the model once per callee instead.

| Check | Result |
| --- | --- |
| 49 weaknesses in plain PHP, Symfony, Laravel and Slim | 49 of 49 (35 before) |
| Two batches of own forms written before the build | 14 of 14 and 11 of 12 found; 11 of 12 and 12 of 12 quiet |
| 13 applications, vuln-drupal, VulnerableSymfony, php-goof | no record lost, new or changed; same time |
| Golden | 4 new records in `path`, `shell-url-client` and `symfony/logging`, all right |
| Review 1 | 49 of 49, own forms unchanged; 13 applications, vuln-drupal, VulnerableSymfony, php-goof and UnSAFE_Bank unchanged; golden unchanged. [Sets and changes](../../learnings/detection-generalization/php-operations-known-by-name.md) |
| Review 2 | 49 of 49, own forms unchanged; DVWA 122 new redirect records at `header("Location: {$pLocation}")`, all in Review; UnSAFE_Bank 155 before the slice, 166 after, none lost; other applications unchanged; same times. A paid check of two SQL part records: both Confirmed. [Sets and changes](../../learnings/detection-generalization/php-operations-known-by-name.md) |
| File question | `php-named-file-v1` asks `resolve_named_operation`; offline stubs: `uses_file_path` keeps the path status, `not_this_operation` at 0.97 gives Not Applicable, at 0.80 or `unknown` Review. Only file records change their request; 13 applications, vuln-symfony and php-sqlpart-app have none, golden unchanged. Paid, `gemini-decision-1`, 7 requests: 4 of 4 file uses `uses_file_path`, 2 of 2 storage keys `not_this_operation` (0.77, 0.79: Review), a Dompdf name `uses_file_path`. [Results](../../learnings/detection-generalization/php-operations-known-by-name.md#the-file-question) |
| Review 3 | A call known by its words is found in a function that nobody calls again: `phpDangerousNode` asks the recorders' word tests (`phpNamedWords`, `phpSQLFragmentWords`), and those functions are read after the others. The reviewer's 20 forms: 18 records, as at 56d8d170 (3 at 29124628). 49 of 49; own forms 14 of 14 and 11 of 12 quiet, 11 of 12 and 12 of 12. Doctrine +12% time, DVWA and UnSAFE_Bank the same; UnSAFE_Bank 184 records, none lost. The HTML question says "framework not known" only with `framework_unknown`; Python and form-route requests unchanged. Paid, `gemini-decision-1`, 33 requests: redirects, requests and HTML 10 of 10; a wording round for the file question reverted (7, 7 and 8 of 10, but a real download answered no). [Results](../../learnings/detection-generalization/php-operations-known-by-name.md#what-review-3-changed) |
| Review 4 | The contract text of `unknown-framework-html-v1` follows the gap as the basis does; `TestNamedHTMLBasisFollowsTheGap` checks it in the guidance and the record. Python and form-route requests and those of the 13 applications keep their bytes. Paid, `gemini-decision-1`, 3 requests: the three PHP HTML forms 3 of 3, same answers. [Results](../../learnings/detection-generalization/php-operations-known-by-name.md#paid-check-of-redirects-requests-and-html) |
