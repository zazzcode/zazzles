# Sensitive data in logs coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/sensitive-data-logging.md) · [CWE-532](https://cwe.mitre.org/data/definitions/532.html)

The claim concerns sensitive content reaching a verified log emission. Source data class and the effect of redaction or reduction determine the result.
In a judged scan, select this family with `--only-family logging`.

Verified bindings include the global console, supported pino, winston and morgan bindings, Python `print`, `logging` and
[loggers of installed packages](#python-loggers), and PHP PSR-3 and `error_log`.

<a id="what-to-expect"></a>

## What to expect

A report without a logging finding does **not** show that your logs are free of personal data or secrets. Code Scan looks for two things,
and finds them in different ways:

| | Personal data and credentials of a request | Secrets of the configuration |
| --- | --- | --- |
| Example | `log.info(request.form["email"])` | `url = os.environ["HOOK_URL"]`, then `log.info(url)` and `requests.post(url)` |
| Recognized by | The **name of the field**, or a credential header | Its **use** in the same route, see [below](#configured-uses) |
| Usual result without a decision model | Review | Review |

**Personal data is recognized by these words in a field name:** email, phone, mobile, ssn, dob, birthdate, birthday, iban, passport, credit
card and card number. The words must be separate: `phone_number`, `phoneNumber` and `email_address` count, but `phonenumber`,
`creditcard` and `emails` do not.

**Other names are not found.** `full_name`, `street_address`, `diagnosis` or `contact` give no record, although they can be personal data.
The name of your variable does not help: `email = request.form["contact"]` is not found either. Search your log calls for such fields
yourself.

**Fields read from a database** count by the same words, but only in some forms, for example Python `row["email"]` after `fetchone()` with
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

**One log line with a value that Code Scan does not know:** the line is also in Review when it writes the length of a secret beside such a
value: a name from the top of a Python file or from another file, a table entry, an attribute, an exception, the result of a function
that Code Scan does not follow, or a dictionary, list or object that got such a value or the secret itself. Any of them can be a secret. The record says that the call "also writes a value that is not known".
In Python, `log.exception("failed, key length %s", len(key))` and `exc_info=True` count too, because the traceback contains the
text of the exception, for example the address of a failed request.

**Parts of the request count in the same way.** `req.user.token`, `req.session.token`, the whole request and its address (the query can hold
a token) put the line in Review. So does a field without a record of its own, such as `request.args["page"]`. A field with a record of its
own, such as `request.form["email"]`, does not change the record of the secret. The method, the path and the address of the client are
harmless.

**A line can be Protected** when everything beside the length is known: a fixed text, a number, the counter of a loop, a constant of the
same file such as `VERSION = "1.2"`, or a length or comparison of any value. A harmless value such as `uuid.uuid4()` puts the line in
Review, because Code Scan does not know what the call returns. So does a dictionary or list that went into a function before the line,
because the function can change it.

Only code that a route reaches is read. A log call in a nightly job or a command-line script is not found. In PHP every file counts as an
entry, so its scripts are read.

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

Your own classes and modules do not count, even when they are named `logger`. Messages for the user, such as `messages.error` of Django,
do not count either.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Protocol credentials | A verified logger writes the contents of an Authorization or Cookie credential | Can produce a practice finding. A complete consistent assessment can Confirm the exposure |
| Access logging of credentials in URLs | A verified morgan format includes a query value with credential-use evidence | Can produce a finding when access logging is registered on the path |
| Content-derived facts | A verified logger records the length or presence of a credential | May be Protected for content exposure |
| Symfony PSR-3 logging | A typed PSR-3 logger emits a credential sourced from a request argument or context item | Separate emission of credential content from logs of operational values |
| Configured credentials | A configured value reaches a verified logger and one of the [uses above](#configured-uses) that carries a credential | The scanner links the configuration read to both operands. A consistent assessment can Confirm when credential content is logged |

## Recorded in Review

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `LOG-R01` | Sensitive-field hint | A log contains a field whose name suggests personal data, or a whole request body or query: `log.info(request.json)`, `console.log(req.body)` | Review when the actual data class is unestablished | Confirm the field’s application role and log content |
| `LOG-R02` | Unverified masking | A custom masking helper runs before the log call | Review when the helper’s effect on content is unknown | Verify the redaction output and its enforcement on every path |
| `LOG-R03` | Unresolved PHP sensitive-data class | A typed logger emits a whole request container | Review while the sensitive value within the container is unestablished | Trace the particular emitted field and any reduction |
| `LOG-R04` | Configured outbound URL | An environment-supplied URL is used as an HTTP destination and written to a log | A destination can be an ordinary endpoint or a capability URL. This record stays in Review without a model call when the destination is the only evidenced role | Verify whether the integration URL grants access and which parts the log emits |

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `LOG-N01` | Unverified logger binding | An arbitrary object has a method named `log` | Establish the actual logger binding and emitted argument |
| `LOG-N02` | Configuration logging without credential-use evidence | A configured port reaches a logger | The configured-secret claim requires a linked use in a credential-relevant operand |
| `LOG-N03` | Personal data under another name | `log.info(request.form["full_name"])` | The [words above](#what-to-expect) are the only hints. Nothing else tells the scanner what the field holds |
| `LOG-N04` | Other log libraries and direct output | JavaScript `bunyan` and `debug`, PHP `syslog` and `trigger_error`, writing to a file, `sys.stdout.write`, `process.stdout.write`. `print` and `console.log` are found | Each library needs its own verified binding. Python needs none for the [forms above](#python-loggers) |
| `LOG-N05` | Whole request body in some Python forms | FastAPI `await request.json()` and a body parameter, aiohttp `await request.json()`, Django `request.body`, Flask `request.get_data()` | Reading the body in these forms as request data. Flask `request.json`, `form`, `data`, `values` and `args`, and Django `request.POST` and `request.GET` are found |
| `LOG-N06` | Value inside an exception | `raise ValueError(email)`, then `log.exception(e)` | Following a value through a raised exception |
| `LOG-N07` | Configured value from a table | `url = URLS[kind]` with values from the environment, in Python, JavaScript and TypeScript. PHP finds it | Following a configured value through a table entry |
| `LOG-N08` | Configured value read at the top of a Python file | `HOOK = os.environ["HOOK_URL"]` outside a function, logged and sent by a route | Following a configured value from module level into a route |
| `LOG-N09` | Python logger from your own module | `log = structlog.get_logger()` or `logging.getLogger("shop")` in `project/log.py`, used in another file | Following a logger through a name of another module. `from loguru import logger` in that file is found |
| `LOG-N10` | Python logger in an attribute or under another name | `self.logger.info(email)`, `from shop_log import audit` | Following attributes of an object. A package logger is recognized only by the name `logger` |

The values of `LOG-N06`, `LOG-N07` and `LOG-N08` give no record of their own. Beside the length of a secret they put the line
[in Review](#unknown-use).

**A line can still be Protected by mistake** when it writes the length of a secret, and also:

- a field of the request. The record of the field and the record of the secret speak of their own value only
- in Python, a value in `extra=...`, in `structlog.contextvars`, in `logger.configure(extra=...)` of `loguru`, or the traceback of its
  `logger.opt(exception=True)`
- in JavaScript and TypeScript, a value that the format function of `winston` adds, or that a logger gets after it is made, with
  `setBindings` or `log.defaultMeta = ...`
- in PHP, a variable that an included file sets, when Code Scan does not read that file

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
