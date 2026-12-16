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
| Recognized by | The **name of the field**, or a credential header | Its **use**: the same value is also sent to another service, or is used as a signing key or database password |
| Usual result without a decision model | Review | Review |

**Personal data is recognized by these words in a field name:** email, phone, mobile, ssn, dob, birthdate, birthday, iban, passport, credit
card and card number. `phone_number` and `phoneNumber` both count. Fields read from a database count in the same way, such as `row["email"]`.

**Other names are not found.** `full_name`, `street_address`, `diagnosis` or `contact` give no record, although they can be personal data.
The name of your variable does not help: `email = request.form["contact"]` is not found either. Search your log calls for such fields
yourself.

Only code that a route reaches is read. A log call in a nightly job or a command-line script is not found.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Protocol credentials | A verified logger writes the contents of an Authorization or Cookie credential | Can produce a practice finding. A complete consistent assessment can Confirm the exposure |
| Access logging of credentials in URLs | A verified morgan format includes a query value with credential-use evidence | Can produce a finding when access logging is registered on the path |
| Content-derived facts | A verified logger records the length or presence of a credential | May be Protected for content exposure |
| Symfony PSR-3 logging | A typed PSR-3 logger emits a credential sourced from a request argument or context item | Separate emission of credential content from logs of operational values |
| Configured credentials | A configured value reaches an outbound authorization header, signing key or driver password operand and a verified logger | The scanner links the configuration read to both operands. A consistent assessment can Confirm when credential content is logged |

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
| `LOG-N03` | Personal data under another name | `log.info(request.form["full_name"])` | The [words above](#what-to-expect) are the only hints. Nothing else tells the scanner what the field holds |
| `LOG-N04` | Other log libraries and direct output | `structlog`, `loguru`, Flask `app.logger`, `bunyan`, `debug`, PHP `syslog` and `trigger_error`, writing to a file or to standard output | Each library needs its own verified binding |
| `LOG-N05` | Whole request body in Python | `log.info(request.json)`, `log.info(request.form)` | A single field of it is found: `log.info(data["email"])` |
| `LOG-N06` | Value inside an exception | `raise ValueError(email)`, then `log.exception(e)` | Following a value through a raised exception |
| `LOG-N07` | Configured value from a table | `url = URLS[kind]` with values from `os.environ` in Python | Following a configured value through a table entry |

<a id="limits"></a>

## Limits for long code

Code Scan follows a limited number of ways in which one value can be set:

| Value | Limit | What happens above it |
| --- | --- | --- |
| Personal data or a credential of a request | 64 origins | The record stays. It says that not every origin was followed (`dependency_limit`) |
| Secret of the configuration, Python | 32 origins or 48 steps | **The record can be missing.** The entry says so with the gap `work_limit` |
| Secret of the configuration, JavaScript, TypeScript and PHP | 32 origins or 48 steps | **The record can be missing, and nothing in the report shows it** |

An origin is one place that sets the value. This handler has 33, one before the chain and 32 in it, so its log call is not found:

```python
url = os.environ["HOOK_URL"]
logging.warning(url)            # not found; the entry has the gap work_limit
if kind == "c0":
    url = os.environ["URL_0"]
elif kind == "c1":
    url = os.environ["URL_1"]
# ... 32 branches in all
requests.post(url, json=data)
```

**What you can do:** when an entry has this gap, read its log calls yourself. In the other languages, do so for handlers with very long chains.

The configured-value form covers route-reachable JavaScript and TypeScript reads from
`process.env` and bound `config.get`, Python reads from `os.getenv` and `os.environ`, and PHP reads
from `getenv` and `$_ENV`. Code Scan traces values in source and never reads the runtime environment
to obtain their contents.
