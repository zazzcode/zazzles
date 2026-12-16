# Sensitive data in logs coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/sensitive-data-logging.md) · [CWE-532](https://cwe.mitre.org/data/definitions/532.html)

The claim concerns sensitive content reaching a verified log emission. Source data class and the effect of redaction or reduction determine the result.
In a judged scan, select this family with `--only-family logging`.

Verified bindings include the global console, supported pino, winston and morgan bindings, Python logging and print, and PHP PSR-3 and `error_log`.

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

Many other clients and forms are not recognized, for example `requests.Session()`, `axios.create()` and Guzzle. Another header, such as
`X-Api-Key`, or the body of a request does not count in any language. A logged value without a recognized use gives no record.

Only code that a route reaches is read. A log call in a nightly job or a command-line script is not found. In PHP every file counts as an
entry, so its scripts are read.

<a id="project-list"></a>

## Add the names of your project

Put the file `.zazzles/policies/pii-redacted-fields.yaml` into the folder that you scan. The remediation Agent masks the fields of the same
file, and its installation writes it for you with the foundation list. Without the Agent, copy the
[foundation list](../../../internal/sensitivefields/foundation.yaml) to this path and add your names:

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

A project that has only the older file `.zazzles/policies/redacted-fields.yaml` is scanned with the foundation list and the names of that
file together. When both files are there, only the new one counts.

The `Authorization`, `Proxy-Authorization` and `Cookie` headers and all cookies always count. No list changes that.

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
| `LOG-R01` | Sensitive-field hint | A log contains a field whose name suggests personal data, or in JavaScript and TypeScript a whole request body | Review when the actual data class is unestablished | Confirm the field’s application role and log content |
| `LOG-R02` | Unverified masking | A custom masking helper runs before the log call | Review when the helper’s effect on content is unknown | Verify the redaction output and its enforcement on every path |
| `LOG-R03` | Unresolved PHP sensitive-data class | A typed logger emits a whole request container | Review while the sensitive value within the container is unestablished | Trace the particular emitted field and any reduction |
| `LOG-R04` | Configured outbound URL | An environment-supplied URL is used as an HTTP destination and written to a log | A destination can be an ordinary endpoint or a capability URL. This record stays in Review without a model call when the destination is the only evidenced role | Verify whether the integration URL grants access and which parts the log emits |

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `LOG-N01` | Unverified logger binding | An arbitrary object has a method named `log` | Establish the actual logger binding and emitted argument |
| `LOG-N02` | Configuration logging without credential-use evidence | A configured port reaches a logger | The configured-secret claim requires a linked use in a credential-relevant operand |
| `LOG-N03` | Personal data under a name that is not in the list | `log.info(request.form["contact"])` | The [list of names](#project-list) is the only hint. Nothing else tells the scanner what the field holds |
| `LOG-N04` | Other log libraries and direct output | `structlog`, `loguru`, Flask `app.logger`, `bunyan`, `debug`, PHP `syslog` and `trigger_error`, writing to a file, `sys.stdout.write`, `process.stdout.write`. `print` and `console.log` are found | Each library needs its own verified binding |
| `LOG-N05` | Whole request body in Python | `log.info(request.json)`, `log.info(request.form)` | A single field of it is found: `log.info(data["email"])` |
| `LOG-N06` | Value inside an exception | `raise ValueError(email)`, then `log.exception(e)` | Following a value through a raised exception |
| `LOG-N07` | Configured value from a table | `url = URLS[kind]` with values from the environment, in Python, JavaScript and TypeScript. PHP finds it | Following a configured value through a table entry |
| `LOG-N08` | Configured value read at the top of a Python file | `HOOK = os.environ["HOOK_URL"]` outside a function, logged and sent by a route | Following a configured value from module level into a route |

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
