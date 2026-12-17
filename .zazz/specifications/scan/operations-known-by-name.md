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
