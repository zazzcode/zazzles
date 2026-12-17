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
| 14 routes judged by `gemini-decision-1`, real weaknesses beside safe twins | 9 of 9 real ones Confirmed, 0 of 5 safe ones |
| Django sample | 1 new record, `redirect_to_login(request.get_full_path())`, harmless, in Review |

The first slice is the shared part and Python. PHP and JavaScript follow in their own pull requests.
