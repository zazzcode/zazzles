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

1. **Operations of the language and its standard library** are listed, because their meaning is fixed: starting a process, opening and deleting files and directories.
2. **Operations of packages are known by two names:** what is called and what made the object. `get`, `post`, `request` and the like send a request when the object was made by something
   named after HTTP. `redirect` redirects. No package is named in the code.
3. **HTML in a route of an unknown framework:** a text with markup that the handler returns or gives to a response.
4. **A function of the project is never taken for a package.** It is read instead.
5. **Limit.** Records of 2 have the gap `operation_from_name`, those of 3 `framework_unknown`. Both work alike: the record is sent, an unsafe answer can be Confirmed, and the record is never Protected.
   The request holds the line that makes the object, so the model sees what it is.
6. **Contracts** are shared by all languages: `package-http-client-v1`, `named-redirect-v1`, `unknown-framework-html-v1`.
7. Known operations keep their records, contracts and requests.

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

The first slice is the shared part and Python. PHP and JavaScript follow in their own pull requests.

### PHP slice

PHP reads redirects, requests, files, HTML, SQL parts and logs by name (`langphp/named_operations.go`, `sql_fragment.go`). Files use the contract
`php-named-file-v1`, which only PHP needs so far; it becomes a shared name when a second language uses it. `file_get_contents`, `fopen` and cURL
ask SSRF in every framework, not only in Symfony.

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
  `Cache::get('k', $u)`), and a function of PHP is never chosen by a name (`vsprintf`, `iconv`, `preg_split`).
- A headers array can be held in a variable (`$h = ['Location' => $u]; response('', 302, $h)`).
- A word that starts with redirect counts (`Redirector`); `location($u)` on an object named response counts; a `Refresh`
  header whose text holds `url=` counts as a `Location` header, in `header()` too.
- HTML is read by name wherever the reader of a framework does not record the call itself: plain PHP, standalone
  HttpFoundation, and a response class of another package in a Symfony controller.
- In a function that nobody calls, only the first value of a joined text decides whether a file function asks SSRF.
- `header()` reads the fixed text before the first value in every form: `"Location: $u"`, `"Location: {$u}"`,
  `sprintf('Location: %s', $u)`, and a variable that holds such a text.

| Check | Result |
| --- | --- |
| 49 weaknesses in plain PHP, Symfony, Laravel and Slim | 49 of 49 (35 before) |
| Two batches of own forms written before the build | 14 of 14 and 11 of 12 found; 11 of 12 and 12 of 12 quiet |
| 13 applications, vuln-drupal, VulnerableSymfony, php-goof | no record lost, new or changed; same time |
| Golden | 4 new records in `path`, `shell-url-client` and `symfony/logging`, all right |
| Review 1 | 49 of 49, own forms unchanged; 13 applications, vuln-drupal, VulnerableSymfony, php-goof and UnSAFE_Bank unchanged; golden unchanged. [Sets and changes](../../learnings/detection-generalization/php-operations-known-by-name.md) |
| Review 2 | 49 of 49, own forms unchanged; DVWA 122 new redirect records at `header("Location: {$pLocation}")`, all in Review; UnSAFE_Bank 155 before the slice, 166 after, none lost; other applications unchanged; same times. A paid check of two SQL part records: both Confirmed. [Sets and changes](../../learnings/detection-generalization/php-operations-known-by-name.md) |
