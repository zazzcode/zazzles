# Missed log calls in Python, and no false "Protected"

## Capability and authorization

Owner direction, 2026-12-16: "Yes, add it". Fix S18 of the [standalone fixes](detection-parity/standalone-fixes.md), under the
[shared contract](detection-parity/contract.md). Branch `scan-python-log-calls`, stacked on `scan-python-elif-chains`
([pull request 255](https://github.com/zazzcode/zazzles/pull/255)), because both change the Python adapter and the
[user page](../../../docs/scan/detection-capabilities/sensitive-data-logging.md). No paid requests.

## Problem

**1. A log record is Protected although the same call writes a secret.** This is the serious one, and it is also on `stage`:

```python
url, key = os.environ["HOOK_URL"], os.environ["API_KEY"]
Client().send(url)                                                   # requests.post(url) inside a method
requests.get("https://h.io", headers={"Authorization": key})
logging.info("posted to %s, key length %s", url, len(key))           # Protected: "only the length of key is logged"
```

A webhook address can itself be a secret. Code Scan knows the use of `key`, but not that of `url`, so it speaks only of `key`. Measured on
small handlers: the same happens when the send is behind more than three helpers, after 24 helper calls, in a method, in a recursive
helper, in a helper with `*args`, in a loop over `[url]`, through `map`, and through `requests.Session()`.

**2. Common log calls give no record:**

| Form | Example |
| --- | --- |
| Logger of the web application | `app.logger.info(request.form["email"])`, `current_app.logger` |
| Other log libraries | `structlog.get_logger()`, `from loguru import logger` |
| The fields of a structured log | `slog.info("signup", email=...)`, `slog.bind(email=...).info("signup")` |
| A whole request body or query | `log.info(request.json)`, `log.info("body %s", request.form)`, `request.get_json()`, `request.args` |

JavaScript records the last one in Review, with the gap `log_request_container`. Python does so for `request.headers` only.

## Behavior

1. **A log call that also writes the content of a configured value without a known use is never Protected.** When one value of the call has
   a known use, and another has none and is written unchanged or after a call whose effect is not known, such as `json.dumps(url)`, the
   derived facts of the record count as unknown content, as they do today when a limit left something out. The record stays in Review and
   says why. A log line that runs more than once, in a helper, is one record, so all its runs count together. The rule looks at the log call alone. It needs no list of the ways in which a
   send can be missed, so a new client or a new form of call cannot bring the error back. It lives in `parse/configured_logging.go` and
   holds for JavaScript, TypeScript, Python and PHP.
   A call that writes only `len(key)` stays Protected.

   **The same holds beside a value that Code Scan does not know at all**: a name that is not resolved, a table entry, an attribute, an
   exception, or the result of a call that is not followed. Its gap says "also writes a value that is not known". Each adapter keeps one
   state for a value, `parse.Content`: not stated, known, or unknown. A value that is built from others has the highest state of its
   parts. A literal, a constant of the module that is set once, a length, a comparison and a boolean are known, whatever they are made
   of. Content that only changes its form (`str`, `json.dumps`, `JSON.stringify`, `json_encode`, formats and joins) keeps the state of
   its parts. Every other call that is not followed gives an unknown result. `ConfiguredLogging.UnknownContent` marks the log call, also
   when that run of it writes no configured value. The state changes nothing but this mark.

   **A name is trusted only when the flow reads every write of it.** The flow reads plain assignments in order. Any other form leaves an
   older value in place: a pattern, a walrus, `with … as`, `match`, a local import, `x[k] = v`, `x.update(v)`, a second name of a list, a
   list that goes into a call, a write in an inner function or in a later round of a loop. A list of the missed forms can never be
   complete, and each gap in it is a false Protected. So `parse.NameWrites` holds all writes of a function, and an adapter says for each
   one whether its flow reads it. When one of the others can come before the log call, the name is unknown, unless all values that it
   gets are built of literals and derived facts. A name whose every value is built so is known, for example the counter of a loop. A
   change of the object counts only for a name that can hold a container, because text cannot change.

   **A part of the request is trusted only when it has a log record of its own**, such as `request.form["email"]`, or is one of a few facts:
   method, path, address of the client, host. Everything else of the request object is unknown, for example `req.user.token`, the session
   object of JavaScript, the whole request, and a field such as `request.json["id"]`. The URL is unknown too, because its query can hold a
   token and it gives no record. The path can also hold one (`/reset/<token>`); it counts as harmless, because almost each access line
   writes it.

   **What a logger is made with is content of each of its lines**: `bind` and `get_logger(token=…)` in Python; in JavaScript `child({…})`,
   `base` and `mixin` of pino, and `defaultMeta` of winston.

   Options of the call (`level`, `stack_info`, `stacklevel`) are no content. **A traceback is**: `log.exception(...)` and a true
   `exc_info` write the text of the exception, the same text as `log.info("%s", e)`. The exception of a failed request contains its
   address, so `log.exception("%s", len(key))` can write a webhook address. A log call in an `except` block without them stays Protected.
   `sep` and `end` of `print` and `args` of `logging` are content.
2. **A configured value that goes into project code which is not followed leaves a gap on the entry**, when the entry logs a configured
   value: at the helper depth, at the limit of helper calls, at a recursive call and at a helper with `*args`. It is the gap
   `work_limit` of `ConfiguredLogging.Incomplete`. It covers the case in which the address is logged in a call of its own, which has no
   record at all. As with the other limits, no log record of a configured value in that entry is then Protected, also not one of `len(key)`
   alone: the function can reach the same log line with the content. A function that gets only a length leaves no gap. At the limits, the
   result of a small function that only returns its argument keeps the configured value; today the value is lost there without a sign.
3. **A logger is recognized by where it comes from.** Today only `logging` counts. From now on also an object of an installed package that
   the package itself offers as a logger:
   - its last name in that package is `logger`, or is a function whose name ends in `logger` when `_` and case are ignored
     (`structlog.get_logger()`, `loguru.logger`, `sanic.log.logger`, `get_task_logger(...)`);
   - or it is the attribute `logger` of an object that such a package made (`app.logger` with `app = Flask(...)`, `current_app.logger`).

   The origin must be an import that does not resolve to a file of the project. A file in a folder above the importing module counts too,
   because Python looks beside the program first. An own class with a method `info`, an own module named
   `logger`, and other objects with methods of these names (`messages.error(request, text)` of Django, `st.error(text)` of Streamlit) stay out.
   An own module that only passes on such a logger (`log = structlog.get_logger()` in `project/log.py`, imported elsewhere) does not count,
   because module-level values are not followed across files for `logging` either. Two forms do: a logger that the own module imports
   itself (`from loguru import logger`), and `app.logger` with an application of another module, like the routes of that application.
4. The emitting methods are those of today, and `fatal`, `trace`, `success` and `notice` for a logger of rule 3. Any other method of a logger
   gives a logger again (`getChild`, `bind`, `new`, `opt`). Values given to it are written by each later call, so they count as its content.
5. For a logger of rule 3 every named argument is content, except `exc_info`, `stack_info` and `stacklevel`. For `logging` nothing changes.
6. **A whole request container is recorded** like in JavaScript: `json`, `form`, `data`, `values`, `args` and the names that other Python
   frameworks have for them. `LogDataClass` decides with neutral names; the Python adapter maps its names to them with the mapping
   that `pythonInputOrigin` already has, so there is one table. Not recorded: uploads, and a field with an unknown name (`request.json[k]`),
   because that is not the whole body. A header or cookie with an unknown name keeps the record that it has today. A value that an unknown call made of a body follows the rule of JavaScript.

## What stays specific, and why

The words `logger` and the method names in rules 3 and 4. They are the interface that Python log libraries share, not a list of
libraries. Asking the decision model "is this object a logger?" would find more. It needs a new question and paid requests, and is left out.

## Limits

- A logger whose package gives it another name (`from pkg import audit`) is not found. Nor is a logger in an attribute of an own object
  (`self.logger`), a value that a context gives to a logger (`with logger.contextualize(email=...)`), or an emitting method with another
  name (`await log.ainfo(...)`).
- The whole body is recorded only where Python already reads it as request data. `await request.json()` of FastAPI and aiohttp, a body
  parameter of FastAPI, `request.body` of Django and `request.get_data()` of Flask are not, in any family.
- An operation in a loop over a collection, a class method, a generator and `for … else` are read as before. The plan owns them:
  [collections](detection-parity/package-1-following-code/06-functions-and-elements.md),
  [objects](detection-parity/package-1-following-code/07-bindings-and-objects.md) and
  [visible stops](detection-parity/package-1-following-code/04-visible-stops.md). A log call there can be missed. After rule 1, a send there
  cannot make another record Protected.
- **A record can still be Protected beside a raw secret** in these forms. Python: a value in `extra` of `logging` (the default format does
  not write it), in `structlog.contextvars`, in `logger.configure(extra=…)`, and the traceback of `logger.opt(exception=True)`. JavaScript:
  a value that the format function of winston adds, that `setBindings` or `log.defaultMeta = …` gives to a logger later, or that a
  `toString` of an own object returns. PHP: a variable that an included file sets, when that file is not read.
- The price: these lines are in Review although they can be harmless. A call result such as `uuid.uuid4()`, `time.time()`,
  `response.status_code`, `type(e).__name__` or `isinstance(x, str)`; `int(x)` of an unknown `x`, because a number can be a credential; a
  request field without a record of its own, such as a page number; a list or dictionary that went into a call which is not known to
  leave it as it is, before the line; a name that a nested function binds as well.
- The record of a request field speaks of that field only. `log("%s %s", url, len(request.form["email"]))` stays Protected for the field.
- Rule 1 also puts a harmless mix in Review, for example a region name beside the length of a key. The scanner cannot know that the
  region is harmless.
- A configured value that is logged in a call of its own and sent in a way that Code Scan does not see gives no record. Rule 2 covers only
  project code that is not followed.

## User page

`sensitive-data-logging.md`: the rows `LOG-N04`, `LOG-N05` and `LOG-R01`, the verified bindings in the introduction, and the statement on
Protected under "Limits for long code". New: a table of the clients that count as a use of a configured value, for each language. Every
statement about a form is checked with a small scan first.

## Tests and acceptance

1. For each form of problem 1, in Python, and for a method and an unknown client in JavaScript and PHP: not Protected. With the rule
   removed, each test fails. A call that logs only `len(key)` stays Protected.
2. Rule 2: an entry gap for each of its four forms, and none in an entry that logs no configured value.
3. A vulnerable and a safe case for each form of problem 2. Own class, own module named `logger`, Django `messages` and Streamlit: no record.
   One package name that occurs nowhere in `scan/`: recorded.
4. Rule 6: each container, through a variable, an f-string and `%s`; no record for `request.json["id"]`, `request.json[k]` and `len(request.json)`
   as content.
5. The 13 saved applications before and after: no record lost. Each new record and each changed status is looked at and listed in the
   pull request.
6. 1,000 random handlers with sends and logs in the forms of problem 1, executed: no record is Protected on a line that writes a raw value.
   The same with the values of rule 1 that are not known.
7. Each form of a value that is not known, and each known form, beside `len(key)`, in Python, JavaScript and PHP.

## Change log

- 2026-12-16, while building: rule 1 also counts content after an unknown call, and all runs of one log line; rule 2 names its cost and
  the lost result at the limits; rule 3 says which forms work across files; rule 6 and the limits name what stays missed.
- 2026-12-16, after the first check by the lead: rule 1 also covers a value that is not known at all, in all three adapters, because a
  scan confirmed the error in each. It decides that a traceback is content. 2,400 random handlers, executed: 333 Protected records on lines
  that write a raw value before, 0 after. 88 more records moved from Protected to Review although their line wrote no raw value.
- 2026-12-16, after review 1 of [pull request 258](https://github.com/zazzcode/zazzles/pull/258): the state of a name comes from all writes
  of the function (`parse.NameWrites`) and no longer from single forms that were added to the flow. The request object, values given to a
  JavaScript logger, and `sep` and `args` count as content. Counters, `min`, constants such as `60 * 5`, `PHP_EOL` and `new Date()` are
  known. A logger that a module makes from an imported one (`logger = logger.bind(…)`) and `getLogger("a").getChild("b")` are found.
  1,000 random handlers with these forms, executed: 60 Protected records on lines that write a raw value before, 0 after. 18 records moved
  to Review and 45 back to Protected on lines that write no raw value.
