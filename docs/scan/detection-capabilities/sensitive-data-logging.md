# Sensitive data in logs coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/sensitive-data-logging.md) · [CWE-532](https://cwe.mitre.org/data/definitions/532.html)

The claim concerns sensitive content reaching a verified log emission. Source data class and the effect of redaction or reduction determine the result.
In a judged scan, select this family with `--only-family logging`.

Verified bindings include the global console, supported pino, winston and morgan bindings, Python `print`, `logging` and
[loggers of installed packages](#python-loggers), and PHP PSR-3, `error_log`, `syslog` and a logger known by its name: `debug`, `info`,
`warning`, `error` and the like on an object or class named after a log (`$logger->info($text)`, `Log::error($text)`), with the gap
`operation_from_name`.

<a id="what-to-expect"></a>

## What to expect

A report without a logging finding does **not** show that your logs are free of personal data or secrets. Code Scan looks for two things,
and finds them in different ways:

| | Personal data and credentials of a request | Secrets of the configuration |
| --- | --- | --- |
| Example | `log.info(request.form["email"])` | `url = os.environ["HOOK_URL"]`, then `log.info(url)` and `requests.post(url)` |
| Recognized by | The **name of the field**, or a credential header | Its **use** in the same route, see [below](#configured-uses) |
| Usual result without a decision model | Review | Review |

**A field counts when its name is in the list of sensitive field names.** Zazzles brings a list of common names, such as email, phone,
password, token, full name, street address, bank account and tax ID. It is the
[foundation list](../../../internal/sensitivefields/foundation.yaml). Your project can have a list of its own, see
[Add the names of your project](#project-list).

**A field with another name is not found.** `contact` or `remarks` give no record, although they can hold personal data. The name of your
variable does not help: `email = request.form["contact"]` is not found either. Add such fields to the list of your project.

**Fields read from a database** count by the same list, but only in some forms, for example Python `row["email"]` after `fetchone()` with
`sqlite3`, or PHP `$row['email']` after `mysqli_fetch_assoc($r)`. JavaScript and TypeScript do not find them.

<a id="configured-uses"></a>

**A configured value counts only when the same route logs it and also uses it** in a way that Code Scan recognizes:

- as the address of a request to another service, with common clients such as Python `requests.post`, JavaScript `axios.post` or PHP `curl_init`
- in the `Authorization` header of such a request, in Python and JavaScript; in PHP only with the HTTP client of Symfony
- as a signing key in JavaScript `jsonwebtoken` or PHP `hash_hmac`
- as the password in PHP `mysqli_connect`

Another header, such as `X-Api-Key`, or the body of a request does not count in any language. A logged value without a recognized use
gives no record. These are the clients and calls that count:

| Language | Address of the request | `Authorization` header | Other uses | Examples that do not count |
| --- | --- | --- | --- | --- |
| Python | `requests` and `httpx` with `get`, `post`, `put`, `patch`, `delete`, `head` and `request`, and `urllib.request.urlopen` | The same calls of `requests` and `httpx`, with `headers={"Authorization": ...}` | None | `requests.Session()`, `httpx.Client()`, `aiohttp`, `urllib3`, the argument `auth`, `jwt.encode`, `hmac.new` |
| JavaScript and TypeScript | `fetch`, `axios(url)`, `axios` with `get`, `post`, `put`, `patch`, `delete`, `head` and `options`, and `get` and `request` of `http` and `https` | The same calls, in `headers` | `jsonwebtoken` `sign` | `axios.create()`, `axios({ url })`, `got`, `ky`, `undici`, `crypto.createHmac` |
| PHP | `curl_init`, `curl_setopt` with `CURLOPT_URL`, and `file_get_contents`, `fopen`, `readfile`, `file` and `copy` when the address begins with a fixed `http://` or `https://`. In a Symfony route also `curl_setopt_array` and the HTTP client of Symfony | Only the HTTP client of Symfony | `hash_hmac`, `mysqli_connect` | Guzzle, `CURLOPT_HTTPHEADER`, `new mysqli`, `new PDO` |

<a id="unknown-use"></a>

**One log line with two configured values:** the line is in Review when it writes the length of one secret and the whole text of another
value whose use is not recognized, for example `logging.info("%s %s", url, len(key))`. The other value can be a secret too. This also
happens with a harmless value, such as the name of a region.

**One log line with the length of a secret and something else:** the line can be Protected only when everything else in it is visibly
harmless, in the source of the line itself:

- a fixed text or number: `"sent"`, `5`
- a length or a comparison of any value: `len(url)`, `url == ""`, `$made === 'a'`, `made.length`
- the host, port or scheme of a configured address, such as `urlparse(url).hostname`, when Code Scan sees no use of that address. With a recognized
  use, such as `requests.post(url)`, the line is in Review
- in PHP, a hash such as `md5($url)` or `hash('sha256', $key)`
- these joined or formatted, also in a list or dictionary that stands in the line: `f"{len(key)} of {5}"`, `{"n": len(key)}`
- a name that is set only once, to one of these: `n = len(key)`, `VERSION = "1.2"`, the counter of `for attempt in range(3)`, and in JavaScript
  and TypeScript a `const`. PHP variables do not count

Everything else puts the line in Review, and the record says that the call "also writes a value that is not known": a table entry, an
attribute, an exception, a parameter, a field or other part of the request, the result of a function, or a list or dictionary in a variable. Any of them can be a secret.
Code Scan does not follow how such a value is built. So harmless values such as `uuid.uuid4()`, `time.time()` or `request.path` also lead to Review.

```python
logging.info("posted, key length %s", len(key))            # can be Protected
logging.info("posted %s, key length %s", payload, len(key)) # Review: payload can hold the key
```

In Python, `log.exception("failed, key length %s", len(key))` and `exc_info=True` count too, because the traceback contains the
text of the exception, for example the address of a failed request.

**What a logger was made with counts too**, because each of its lines can write it. `pino({ base: { hook } })`, `log.child({ token })` and
`logging.getLogger(name)` with an unknown name put their lines in Review. The call that makes the logger has to be in the same file, and
in Python it has to be of the module `logging`. So lines of `structlog`, `loguru`, `app.logger`, `import { log } from './log'` and of a
logger object in PHP are in Review as well.

<a id="python-loggers"></a>

**Python finds a logger by where it comes from**, not by a list of libraries. These count:

| Form | Example |
| --- | --- |
| `print` and the module `logging` | `logging.getLogger("shop").info(...)` |
| The name `logger` of an installed package | `from loguru import logger` |
| A function of an installed package whose name ends in `logger` | `structlog.get_logger()` |
| The attribute `logger` of an object that such a package made | `app.logger` with `app = Flask(...)`, `current_app.logger` |

The methods are `debug`, `info`, `warning`, `warn`, `error`, `exception`, `critical` and `log`, and for a package also `fatal`, `trace`,
`success` and `notice`. A logger of a package also writes its named arguments, and the values given to `bind` or a similar method:
`log.info("signup", email=email)` and `log.bind(email=email).info("signup")` are both found.

Your own classes do not count, and neither do your own modules that lie beside the importing file or in a folder above it, even when they are
named `logger`. A module of your own in another folder, such as `libs/common/log.py`, is taken for a package and can give a record. Messages for the user, such as `messages.error` of Django,
do not count either.

<a id="project-list"></a>

## Add the names of your project

Put `.zazzles/policies/sensitive-data-fields.yaml` in the project you scan. The remediation Agent and Code Scan
read the same YAML. The [installer](../../agent/installing.md) creates it. To start without the Agent, copy the
[foundation list](../../../internal/sensitivefields/foundation.yaml) to that path. For example, a small project list can contain

```yaml
version: 1
credentials:
  - "*_pin"
identifiers:
  - member_code
tax_ids: []
```

`credentials` is for secrets, `identifiers` for personal data and `tax_ids` for tax numbers.

| Entry | Finds | Does not find |
| --- | --- | --- |
| `member_code` | `member_code`, `memberCode`, `MEMBER-CODE`, `membercode` | `old_member_code` |
| `"*token"` | `API_TOKEN`, `resetToken`, `token` | `token_id` |
| `"token*"` | `token`, `token_id` | `api_token` |
| `"*token*"` | Every name that contains it | |
| `"*_pin"` | `user_pin`, `userPin`, `pin` | `shoppin` |
| `"*_email_*"` | The word email anywhere: `user_email_address` | `emails` |

- Upper and lower case, `_`, `-`, `.`, spaces, brackets and camel case make no difference: `email[]` is the name `email`.
- A star is allowed at the start and at the end. Put a name with a star in quotes. It needs at least three letters or digits.
- A name has only letters, digits, `_` and `-`, and at most 64 characters. A file has at most 1,000 names and 64 KiB.

**Your file replaces the foundation list.** A name that you leave out is no longer found. The report lists every entry of the foundation
list that your file does not have, or that you moved out of `credentials`, so you can see what is missing, also after an update of
Zazzles.

**The report says which list was used**, with its path, its number of entries and its SHA-256. A log record shows the entry that found the
field. When Code Scan cannot use your file, the scan still runs with the foundation list, and the report says why.

Without `sensitive-data-fields.yaml`, the scanner looks for `pii-redacted-fields.yaml` in the same directory.
With neither file it combines the original `redacted-fields.yaml`, if present, with the foundation list.
An invalid preferred list produces a warning and the foundation list applies. The scanner never merges two project lists.
Keep `pii-redacted-fields.yaml` for older tools. Changes to one file do not update the other.

The `Authorization`, `Proxy-Authorization` and `Cookie` headers and all cookies always count. No list changes that.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Protocol credentials | A verified logger writes the contents of an Authorization or Cookie credential | Can produce a Confirmed data exposure by the scanner's rule, without a model answer. A complete consistent assessment gives the same result |
| Access logging of credentials in URLs | A verified morgan format includes a query value with credential-use evidence | Can produce a Confirmed data exposure when access logging is registered on the path |
| Content-derived facts | A verified logger records the length or presence of a credential | May be Protected for content exposure |
| Symfony PSR-3 logging | A typed PSR-3 logger emits a credential sourced from a request argument or context item | Separate emission of credential content from logs of operational values |
| Configured credentials | A configured value reaches a verified logger and one of the [uses above](#configured-uses) that carries a credential | The scanner links the configuration read to both operands. A consistent assessment can give a Confirmed data exposure when credential content is logged |

## Recorded in Review

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `LOG-R01` | Sensitive-field hint | A log contains a field whose name suggests personal data, or a whole request body or query: `log.info(request.json)`, `console.log(req.body)` | Review when the actual data class is unestablished | Confirm the field’s application role and log content |
| `LOG-R02` | Unverified masking | A custom masking helper runs before the log call | Review when the helper’s effect on content is unknown | Verify the redaction output and its enforcement on every path |
| `LOG-R03` | Unresolved PHP sensitive-data class | A typed logger emits a whole request container | Review while the sensitive value within the container is unestablished | Trace the particular emitted field and any reduction |
| `LOG-R04` | Configured outbound URL | An environment-supplied URL is used as an HTTP destination and written to a log | A destination can be an ordinary endpoint or a capability URL. This record stays in Review without a model call when the destination is the only evidenced role | Verify whether the integration URL grants access and which parts the log emits |
| `LOG-R05` | Value written before the log | `if (h) h = "x"`, then `console.log(h)` | The code writes to the name or field that held the request value, so another value can be logged ([below](#written-before-the-log)) | Read which value reaches the log on each path |

<a id="written-before-the-log"></a>

### Values written before the log

When the code writes to the name or field of a request value before it is logged, the record of that value stays in Review. Without a
write, a credential header is a finding. The scanner does not look at what is written, so it neither calls a mask safe nor a masked value
a leak.

| Counts as a write to the value | Does not count |
| --- | --- |
| An assignment to the name, also under a condition, in a loop, in `try`, or of a part of itself: `h = h.slice(7)` | A write after the log in the same function |
| An assignment to the field or to the whole part: `req.headers = {}`. With a key that is not a fixed text, one to every field of the object: `req.headers[name.toLowerCase()] = "x"` | A write to another name or field, also to a copy of the value |
| `delete`, `del` and `unset` | An addition that keeps what was there: `line += h`, `$line .= $h`, `$list[] = $h` |
| The same through any other name of the object: a second name, a helper that gets it, a loop variable, or an object that holds it: `hide(entry)`, `for (const r of rows) r.token = "x"`, `delete ctx.req.headers.authorization` | The same through another object |
| A write in a part of the function that the scanner does not follow for values, such as `finally` in PHP, the header of a `for` loop, or `else` of a loop in Python | A new variable with the same name in an inner block or function |
| A write in a function inside the handler: to a field, or to a variable of the handler. In Python that is a name declared `nonlocal`, in PHP one taken by reference | A write in such a function that stands after the log |
| For a log in a function inside the handler, also a write that stands after this function: `const say = () => console.log(h)`, then `h = "x"`, then `say()` | In Python, a write after the call of a `def` that logs |
| A call whose result nothing uses, on the headers, query or body, or on an object or a dictionary that the code builds with named fields: `$request->headers->remove("Authorization")`, `on && data.pop("token")` | Such a call whose first argument is the fixed text of another field, `data.pop("size")`, or a call on a text, a list or the request itself. `data.update(at=2)` names no such text, so it counts for every field |

A name that was assigned a fixed value on every path gives no record, because nothing of the request is left in it.

**A real leak can be in Review for this reason:**

- `token = token.slice(7)` before the log, or a header that is copied, then deleted from the request, and the copy logged.
- The code copies an object, changes the copy and logs the original: `safe = dict(request.headers)`, then `safe["Authorization"] = "x"`.
  The scanner takes a change of `safe` as one of the original. The same holds for `{ ...entry }`, a JSON clone, `all()` in Symfony, a copy
  of an array in PHP, and what an unknown function makes of the object: `user = lookup(entry)`, then `user.token = "x"`.
- A write in one branch of an `if` counts for a log in the other branch, and after a branch that writes and returns.
- A function inside the handler is taken as one that can run at any time. A write in it counts although nothing calls it, and in JavaScript
  and TypeScript a function declaration counts from the start of the handler. In a function that logs, a write after it counts although it ran
  before: `say(); h = "x"`.
- In JavaScript and TypeScript a loop or `catch` whose own variable has the same name counts when its body writes to it.
- In PHP a reference counts as a write: `$other = &$h`.
- Above a limit every field counts as written: 4,096 writes in one function, 8,192 fields that a function and its calls write to, 32 things
  that one name can stand for, or 65,536 writes that the scanner lists for a route and does not come to itself. A field counts again for
  each call that leads to it. For calls within a group of functions that call each other it counts once, up to 65,536 listed writes. For
  example, a visitor with one function for each kind of node stays below the limits with 60 kinds.
- Of a write in a called function the scanner keeps eight keys behind the name. With more, it counts for every field below the seventh
  key, and for the part of the request that the path names, such as `headers` in `ctx.a.b.c.d.e.f.g.headers.authorization`. When functions
  call each other, it keeps only the field, and the part of the request that the path names, such as `headers`. So a write to `size`
  counts for a field `size` at any depth of the object.

**Not seen as a write.** The value is then reported as the request's value:

- a new object that copies the old one and gives the field another value: `const safe = { ...entry, token: "***" }`, then a log of `safe`,
  also `entry | {"token": "*"}` in Python ([#950](https://github.com/zazzcode/zazzles/issues/950)). With `safe.token = "***"` on a line of
  its own the record is in Review
- a function that gets the headers or the object and that the scanner does not read, such as `Object.assign(req.headers, other)`, also what
  a function gives back, such as `headersOf(req).authorization = "x"`
- a method of a class that the scanner does not follow
- a function inside the handler that an unknown function calls, when its code does not name a part of the request: `run((h) => { h[key] = "x" })`
- a call whose result is used or returned: `old = request.headers.pop("Authorization")`, `names.map((n) => req.headers.delete(n))`
- a method that changes a list or an object of a class, such as `values.clear()` for a list, and `parts.length = 0`
- a variable of the module that a function of the module changes: `last = h; hide(); console.log(last)`
- a name that a text gives in PHP, such as `$GLOBALS["h"] = "x"` or `$$name = "x"`
- code that runs before the handler, such as middleware

The Java reader follows a value only up to the first write or branch. After it there is no record.

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `LOG-N01` | Unverified logger binding | An arbitrary object has a method named `log` | Establish the actual logger binding and emitted argument |
| `LOG-N02` | Configuration logging without credential-use evidence | A configured port reaches a logger | The configured-secret claim requires a linked use in a credential-relevant operand |
| `LOG-N03` | Personal data under a name that is not in the list | `log.info(request.form["contact"])` | The [list of names](#project-list) is the only hint. Nothing else tells the scanner what the field holds |
| `LOG-N04` | Other log libraries and direct output | JavaScript `bunyan` and `debug`, PHP `trigger_error`, writing to a file, `sys.stdout.write`, `process.stdout.write`. `print` and `console.log` are found | Each library needs its own verified binding. Python needs none for the [forms above](#python-loggers) |
| `LOG-N05` | Whole request body in some Python forms | FastAPI `await request.json()` and a body parameter, aiohttp `await request.json()`, Django `request.body`, Flask `request.get_data()` | Reading the body in these forms as request data. Flask `request.json`, `form`, `data`, `values` and `args`, and Django `request.POST` and `request.GET` are found |
| `LOG-N06` | Value inside an exception | `raise ValueError(email)`, then `log.exception(e)` | Following a value through a raised exception |
| `LOG-N07` | Configured value from a table | `url = URLS[kind]` with values from the environment, in Python, JavaScript and TypeScript. PHP finds it | Following a configured value through a table entry |
| `LOG-N08` | Configured value read at the top of a Python file | `HOOK = os.environ["HOOK_URL"]` outside a function, logged and sent by a route | Following a configured value from module level into a route |
| `LOG-N09` | Python logger from your own module | `log = structlog.get_logger()` or `logging.getLogger("shop")` in `project/log.py`, used in another file | Following a logger through a name of another module. `from loguru import logger` in that file is found |
| `LOG-N10` | Python logger in an attribute or under another name | `self.logger.info(email)`, `from shop_log import audit` | Following attributes of an object. A package logger is recognized only by the name `logger` |

The values of `LOG-N06`, `LOG-N07` and `LOG-N08` give no record of their own. Beside the length of a secret they put the line
[in Review](#unknown-use).

**A line can still be Protected by mistake** when it writes the length of a secret, and also:

- the logger is configured or changed after it was made, or a function that formats or sends its lines adds a value. Examples:
  `structlog.contextvars`, `logging.basicConfig(format=...)`, `setBindings` of `pino`, a `format` function of `winston`, a processor of Monolog
- code changes what a name in the line means without binding it in this file, such as a constant that another file sets again
- the file gives `urlparse` or `URL` a second meaning and the line writes the host of an address

The record of a request field speaks of that field only: `log.info("%s %s", url, len(request.form["email"]))` can be Protected for the email.

<a id="limits"></a>

## Limits for long code

A value can be set in several ways: each branch that sets it adds one, and each `if` that changes it doubles them. Code Scan follows a
limited number of ways for each value, and a limited number of changes (assignments, joins, calls) on each way:

| Value | Limit |
| --- | --- |
| Personal data or a credential of a request | 64 ways |
| Secret of the configuration | 32 ways, and 48 recorded steps on each. One line such as `url = url + "/x"` takes two or three steps |

One configured value also has room for 48 sends, counted for each way. Branches after the first `elif` have 48 more.

**Above one of these limits, a log record can be missing:**

- **Python says so.** The entry or the record has the gap `work_limit` or `dependency_limit`, and a log record is not Protected when a way was
  left out. So a log of only the length of a value can be in Review. Branches after the first `elif` are left out before others.
- **PHP, JavaScript and TypeScript do not always say so.**

**Python also says so when it does not follow your own function.** This happens for a function more than three calls deep, after 24
calls of your functions in one route, for a function that calls itself, and for a function with `*args`. When a configured value goes into such a function and the
route logs a configured value, the entry has the gap `work_limit`, and no log record of a configured value in that route is Protected.

This JavaScript handler is short, but it has more than 32 ways, so its log call is not found:

```javascript
let url = process.env.HOOK_URL;
if (req.query.a) { url = url + "/a"; }   // 2 ways
if (req.query.b) { url = url + "/b"; }   // 4
if (req.query.c) { url = url + "/c"; }   // 8
if (req.query.d) { url = url + "/d"; }   // 16
if (req.query.e) { url = url + "/e"; }   // 32
if (kind === "test") { res.status(200); } else { url = process.env.OTHER_URL; console.log(url); }
await axios.post(url, {});
```

**What you can do:** read the log calls yourself in an entry that has one of these gaps. In JavaScript, TypeScript and PHP, do so for
handlers that change a value in many branches or in many `if`s.

The configured-value form covers route-reachable JavaScript and TypeScript reads from
`process.env` and bound `config.get`, Python reads from `os.getenv` and `os.environ`, and PHP reads
from `getenv` and `$_ENV`. Code Scan traces values in source and never reads the runtime environment
to obtain their contents.

## Java handlers

Code Scan recognizes a top-level controller with explicit imports or qualified annotations. The public method has
one GET or POST mapping with a literal path, optionally with a literal controller prefix. Other annotations on the
class, the method or a parameter, and other arguments of the mapping such as `consumes`, do not change that.

A `String` parameter with a query or header annotation is an input. A query parameter without a name in its
annotation, as in `@RequestParam String token`, takes the name of the parameter; a header needs its name in the
annotation. The servlet response is read for a redirect. Every other parameter, such as a number, a request body
or a model object, is not read: the handler stays an entry and the report has a gap `java_http_parameter_unread`
at that parameter. A method with more than 16 parameters gives no entry. A method with a PUT,
DELETE or PATCH mapping, a `RequestMapping` on the method, and a path with a variable or in a constant
give no entry. A [servlet](sql-injection.md#java-servlets) is an entry for SQL text only: logging in it is not recorded, and
no gap says so. For example, this method in a controller passes the query field `token` into a helper.

```java
private static final java.util.logging.Logger LOG = java.util.logging.Logger.getLogger("demo");

@GetMapping("/blue")
public void blue(@RequestParam("token") String label) {
    record(label);
}

private void record(String message) {
    LOG.info(message);
}
```

The reader follows a direct reference into a single message argument on a final logger field initialized by a
recognized factory. It can follow one call to a unique private, final or static helper in that class. For logging
it stops at branches, assignments and unsupported expressions; [SQL text](sql-injection.md#java-handlers) is
followed further. It skips wildcard annotation imports, dynamic paths,
overloads, formatted messages and runtime dispatch. A candidate records where the message goes in the source.
The enabled levels, log destinations and retention remain unknown.

When two handlers pass values to a helper such as `record`, the shared code card names the method and groups
its logging statements. Each statement lists the callers that reach it. Filtering to one handler keeps that
handler's records. The reader needs a method name that fits the saved label limit to group statements by method.

Java evaluation used inert examples and offline request previews. Model judgment quality on Java has not been measured.
