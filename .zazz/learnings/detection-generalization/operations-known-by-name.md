# Operations that are known by their name

**Finding.** A dangerous call of a package that no list names can be found by two names: what is called and what made the object.
Offline, this took 38 common dangerous Python calls from 19 records to 35, and 18 of 20 calls that only look alike stayed quiet. A
name can mislead, so since review 1 the model is asked whether the code is the operation, and two of those 20 are records again that
the question decides. How well the model answers is not measured yet (see the paid check).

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

To be filled by the lead: model, request count, the records asked, the answers to `resolve_named_operation`, and the statuses.

## Limits

- `httplib2.Http().request(url, 'POST')`: the URL is argument 0 of `request` there, the name rule takes argument 1.
- `fsspec.filesystem('http').open(url)`: the object is made by a name without a word.
- A `Response` without markup in an unknown framework.
- A client package's module that only holds data, such as `requests.structures`, gives a record that the question has to close.
- How often the model answers the question right is not measured.
