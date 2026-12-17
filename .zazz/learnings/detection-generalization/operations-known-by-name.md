# Operations that are known by their name

**Finding.** A dangerous call of a package that no list names can be found by two names: what is called and what made the object.
Offline, this took 38 common dangerous Python calls from 19 records to 35, and 18 of 20 calls that only look alike stayed quiet. A
name can mislead, so since review 1 the model is asked whether the code is the operation, and two of those 20 are records again that
the question decides. The paid check below measures how the model answers.

2026-12-16 and 2026-12-17. Python only. Offline scans with no model; the judge was a local stub. The forms are synthetic and written by
the implementer or by a reviewer of the same series. Specification:
[operations that are known by their name](../../specifications/scan/operations-known-by-name.md).

## What is built

- A call `get`, `post`, `request` and the like on an object that a name with `http`, `requests`, `urllib` or `fetch` made or
  imported is a request (`package-http-client-v1`). A name with `redirect` is a redirect (`named-redirect-v1`). In a route of an
  unknown framework, a returned text whose string literals hold a tag is HTML (`unknown-framework-html-v1`).
- Two rules of fixed meaning come first. A name of the Python standard library keeps its meaning, except its own clients in
  `http.client` and `urllib.request`. What a request returned (`requests.get(url).json()`) is a response, not a client.
- Every record of the three contracts asks one more closed question, `resolve_named_operation`: is this the operation?
  `not_this_operation` at 0.95 or more gives Not Applicable; any other answer but the operation turns a finding into Review.

## What review 1 changed, and why

The first version kept two word lists, one of names that are not clients (`response`, `cookie`, `header`, `.parse.`, five framework
names and more) and one of names that only say something about a redirect (`is_redirect`, `allow_redirects`, `redirect_uri` and
more). A review found four names that passed both lists: `requests.get(X).json().get(k)`, `CaseInsensitiveDict().get(k)` of
`requests.structures`, `audit.record_redirect(u)` and `contextlib.redirect_stdout(...)`. This is the warning sign of the
[general detection standard](../../standards/general-detection.md): a list of all the ways, and a review finds one more.
The lists were removed. The question settles what only looks like the operation; the two rules of fixed meaning keep the
standard library and results of requests out.

| Kept | Why |
|---|---|
| The words `http`, `requests`, `urllib`, `fetch`, `redirect` | They find the call at all. Without a word, every `get(value)` in a route would be sent to the model |
| The standard library's modules (a language fact, from `sys.stdlib_module_names`) | Their meaning is fixed, as for files and processes |

## The sets

The scripts are in the implementer's work folder (`.zazz/ephemeral/named-ops-281-r1/sets/`, not tracked). Each case is one route
of a small application; a case passes when the scan has, or has not, a record of the family.

**38 dangerous Python calls in a route** (Flask, or FastAPI for `await`): 10 command (`subprocess.getoutput`, `getstatusoutput`,
`check_output(shell=True)`, `Popen(shell=True)`, `os.popen`, `os.execl`, `os.spawnlp`, `pty.spawn`, `asyncio.create_subprocess_shell`,
`create_subprocess_exec`), 11 SSRF (`requests.get`, `requests.Session().get`, a session in a variable, `requests.request`,
`httpx.get`, `httpx.AsyncClient`, `aiohttp.ClientSession`, `urllib.request.urlopen`, `urlretrieve`, `urllib3.PoolManager().request`,
`http.client.HTTPConnection`), 6 path, 1 code, 5 deserialization, 5 SQL.

| Build | Recorded | Not recorded |
|---|---|---|
| Before the pull request | 19 | |
| The pull request | 35 | `zipfile.ZipFile(v).extractall`, `marshal.loads`, Django `extra(where=...)` (out of scope) |
| After review 1 | 35 | the same |

**20 calls that only look alike, 6 that are real** (Flask with `jsonify`, or Bottle):

| Case | The pull request | After review 1 |
|---|---|---|
| `redis.Redis().get(v)`, `Session().get(int, v)` of SQLAlchemy, `cache.get(v)`, `requests.Session().get(fixed, params=...)`, `s.headers.get(v)`, `http.cookies.SimpleCookie().get(v)`, `boto3.client("s3").get_object(Key=v)`, `session.get(v)`, `{}.get(v)`, `urllib.parse.urlparse(v).get(v)`, `redirect("/fixed")`, `return {"a": v}`, `return v`, `json.dumps({"a": "<b>" + v})`, two calls with fixed values | no record | no record |
| `is_redirect(v)`, `build_redirect_url(v)` | no record | a record; the question decides |
| Flask `redirect(url_for("f", a=v))`; `"<b>" + html.escape(v) + "</b>"` in Bottle | a record in Review | the same |
| Real: Bottle HTML and `redirect(v)`, `s.get(v)` of a module session, a client in a field of a class, `pty.spawn` twice | 6 of 6 | 6 of 6 |

**The reviewer's 15 probes** (`zz_probe_test.go` of review 1, one route each, stub judge):

| Probe | The pull request | After review 1 |
|---|---|---|
| `requests.get(FIXED).json()` then `.get(k)` | SSRF record | no record |
| `contextlib.redirect_stdout(open(f, 'w'))` | redirect record (and the path record of `open`) | only the path record |
| `n if len(n)<limit else 'x'`, unknown framework | XSS record | no record |
| `{'html': '<b>' + k + '</b>'}` returned, unknown framework | XSS record | no record |
| `CaseInsensitiveDict().get(k)`, `audit.record_redirect(u)` | record | record; Not Applicable when the model answers `not_this_operation` |
| Real: `requests.Session()` in a module, a client in a field, `go_back_redirect(u)` | record | record; the family decides when the model answers that it is the operation |
| A class, module or factory of the project with `http` in its name; a project method `redirect` | no SSRF or redirect record | the same |
| `httplib2.Http().request(url, 'POST')`, `fsspec.filesystem('http').open(url)` | no record (known limit) | the same |

**Ten weaknesses in Flask, FastAPI, Django, Bottle and aiohttp:** 48 of 50 before, 50 of 50 with the pull request. The set was run
from a session folder that was not kept; only these numbers remain.

**13 saved applications, the Django sample, three checks of WSGI and of chained calls, and the standard library's `urllib`, `http`,
`xmlrpc` and `pip` scanned as projects:** no record lost, new or changed between the pull request and review 1; the same time
(Juice Shop 12.9 s and 12.8 s, vulnpy 4.9 s and 5.2 s, pip 4.7 s both).

**Requests.** Of every parse fixture of the repository, only one request changes: the named redirect of `langpy/testdata/form-routes`
gets the question. The requests of all other records keep their bytes (architecture baseline).

## Paid check

2026-12-17, `gemini-decision-1`, 8 requests, one judged scan of the 8 named records in `named-ops-app` (labels written before the
answers). The model's first answer was right for all 8.

| Call | Label | Answer | Probability | Status |
|---|---|---|---|---|
| `web.get(url)` on `requests.Session()` | request | `sends_request` | 0.79 | Confirmed |
| `go_back_redirect(next)` | redirect | `sends_redirect` | 0.67 | Confirmed |
| `kernel.redirect(next)` | redirect | `sends_redirect` | 0.78 | Confirmed |
| `return "<p>Hello " + name + "</p>"`, unknown framework | HTML | `writes_html` | 0.70 | Confirmed |
| `CACHE.get(key)` on `CaseInsensitiveDict()` | not the operation | `not_this_operation` | 0.47 | Needs evidence |
| `audit.record_redirect(next)` | not the operation | `not_this_operation` | 0.45 | Needs evidence |
| `is_redirect(next)` | not the operation | `not_this_operation` | 0.60 | Needs evidence |
| `kernel.response("<td>"+name+"</td>", mimetype="text/csv")` | not HTML | `not_this_operation` | 0.91 | Poor practice (wrong: see below) |

What worked: the question tells real operations from look-alikes; real ones are Confirmed. What did not: the model is never sure enough
for the floor of 0.95, so a look-alike stays in Review and never becomes Not Applicable. That is the safe side, and it is kept. The
`text/csv` record keeps Poor practice although its answer was rejected: a closing status should turn into Review, so this is a bug.

## What review 2 changed

- A variable whose name holds `json` hid HTML: `user_json = k; return '<p>' + user_json + '</p>'` gave no record, because the
  words for other content were matched in the whole text. They now count only in a string literal that names a media type
  (`application/json`, `text/plain`) or as the name of the call that returns the whole text (`json.dumps`, `jsonify`). The
  reviewer's probes: 3 are records now, one of them with a literal `'jsonish'`; no other probe changed.
- The standard library's network clients whose names do not say HTTP (`smtplib.SMTP`, `ftplib.FTP`, `socket.create_connection`,
  `xmlrpc.client.ServerProxy`, `urllib.robotparser.RobotFileParser` and the rest) gave no record: the name rule skips the
  standard library. They are now listed with their fixed meaning (`python-network-client-v1`), as processes and files are; 6
  of the reviewer's probes are records now.
- A record that was not judged keeps the poor practice of a scanner rule; only an answer changes it.
- 13 applications offline: no record lost, new or changed, the same time (Juice Shop 14 s and 13 s, vulnpy 5 s both); no
  request of a parse fixture changes.

### Standard-library network clients

2026-12-17, `gemini-decision-1`, 2 requests, one Flask app with two records of `python-network-client-v1`: `smtplib.SMTP(request.form["smtp_host"], 25)` is Confirmed, and `socket.create_connection((host, 443))` after `if host not in ALLOWED: return` is Protected for its claim. Both are right.

## Limits

- `httplib2.Http().request(url, 'POST')`: the URL is argument 0 of `request` there, the name rule takes argument 1.
- `fsspec.filesystem('http').open(url)`: the object is made by a name without a word.
- A `Response` without markup in an unknown framework.
- A client package's module that only holds data, such as `requests.structures`, gives a record that the question has to close.
- The question was measured once, on 8 records: 8 answers right, and no look-alike reached the floor of 0.95.
- `logging.handlers.HTTPHandler(host, url)` of the standard library sends log records to a host and is not listed.
