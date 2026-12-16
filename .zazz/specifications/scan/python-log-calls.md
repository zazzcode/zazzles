# Missed log calls in Python, and no false "Protected"

## Capability and authorization

Owner direction, 2026-12-16: "Yes, add it". Fix S18 of the [standalone fixes](detection-parity/standalone-fixes.md), under the
[shared contract](detection-parity/contract.md). Branch `scan-python-log-calls`. No paid requests.

Owner direction, 2026-12-16, after two reviews had found the same kind of gap: do not trace how a value can change. Start at the log call. When
the call itself shows that everything in it is harmless, stop. Otherwise the line stays in Review, and the decision model judges it. The
question for the model is a change of its own, after this one.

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

1. **A log record of a configured value is Protected only when everything else in the line is visibly harmless.** In a line that writes
   `len(key)`, each other part has to be one of these, in the source of the call:
   - text, a number, a truth value or nothing: `"sent"`, `5`, `True`, `None`;
   - a length, a comparison, or a truth value of any value: `len(url)`, `url == ""`, `not url`, `strlen($url)`, `url.length`;
   - the host, port or scheme of an address, where the flow has recorded that projection: `urlparse(url).hostname`. A part of any other object
     does not count, also when the object was made with a length: `vault.open(len(key)).token`. When the address itself is sent in a
     recognized way, its host is recorded as a part of a configured address, and the line stays in Review as before;
   - in PHP, a hash that the flow records as a fact of its argument: `md5($url)`, `crc32($key)`, `hash('sha256', $key)`;
   - these joined, formatted, put in a list or dictionary in the line itself, or chosen by a condition: `f"{len(key)} of {5}"`,
     `"a" if url else "b"`, `{"n": len(key)}`. `str`, `json.dumps`, `String`, `JSON.stringify`, `sprintf` and `json_encode` of them count too;
   - **a name that is set once**, to one of these and not to a list or dictionary: `n = len(key)`, `LIMIT = 5`, `const n = key.length`, the
     counter of `for n in range(3)`.

   Anything else counts as a value that is not known: a parameter, an attribute, an entry, the result of any other call, a request field, a
   list in a variable. The record stays in Review and says "also writes a value that is not known". A line that also writes the content of a
   configured value whose use is not known stays in Review as well, with its own note.

   **No value is followed for this.** The check reads the arguments of the log call, and for a name its one assignment. It does not list the ways in which
   code can change a value, so a form that it does not know leads to Review. It lives beside each adapter as `visiblyHarmless`.

   **A name is set once** when each of its occurrences in the function, apart from one plain assignment, is in a place that only
   reads it. The list holds the places that read (an argument, an operand, a condition), so a form that is not in the list counts as a second
   write. A name that the function does not set is checked in the same way in the
   file, without the names that belong to other functions, such as their parameters. A builtin such as `len`, `print` or `String` counts only when the file binds its name nowhere, and an imported one only when nothing
   but its import binds the name. `parse.Bindings` holds the occurrences,
   read once for each file. In JavaScript and TypeScript only `const` counts. **In PHP no variable counts**: a function can change
   its argument, and `extract`, `$$x` and an included file can set any variable.

   **What a logger is made with is content of each of its lines**, such as the name in `logging.getLogger(name)`, and in JavaScript
   `child({…})` and the options of `pino(…)` and `createLogger(…)`. One call in the same file has to make the logger, and what it gets
   has to be harmless. In Python the call has to be of the module `logging`: a function of another package or folder, such as
   `get_logger()`, can bind a value that the line does not show. Every other logger stays in Review: `structlog.get_logger()`, `app.logger`,
   `from loguru import logger`, `import { log } from './log'`. In PHP a logger object is always a variable, so only `error_log` counts.
   Options that a line does not write, such as `level` and `transports`, may hold any value. Each other option has to be harmless.

   The level of a winston call is content, because the line writes it. Options of the call in Python (`level`, `stack_info`, `stacklevel`, `file` and `flush` of `print`) are no content. **A traceback is**:
   `log.exception(...)`, also as `from logging import exception`, a true `exc_info`, and `opt(exception=…)` of loguru write the text of the exception, for example the address of a
   failed request. `extra`, `sep`, `end`, `msg` and `args` are content.

   The rule decides about the records of configured values only. Records of request data keep their status.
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

   The origin must be an import that does not resolve to a file beside the importing module or in a folder above it, because Python looks
   beside the program first. An own module in any other folder (`libs/common/log.py`) is taken for a package: its record is one too many, and no
   record is missed. An own class with a method `info`, an own module named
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
- **A record can still be Protected beside a raw secret** that neither the line nor the making of its logger shows:
  - a logger that is configured or changed after it was made, or by functions that format or send its lines. Examples: `structlog.contextvars`,
    `logging.basicConfig(format=…)`, `log.name = …`, `setBindings`, a `format` function of winston, a processor of Monolog;
  - code that changes what `==`, `len` or a constant of this file means without binding the name in this file: an own class, another file (`config.LIMIT = …`),
    `sys.modules`, `builtins.len = …`, `globalThis.String = …`, a star import that brings its own `len`;
  - a second binding of `urlparse`, `URL` or `undefined` in the file: the host of an address is taken from the first two without this check.
- **The price: more lines in Review**, also harmless ones. Examples: `uuid.uuid4()`, `time.time()`, `response.status_code`, a request field, a parameter
  of a helper that logs, the result of a project function, a dictionary that is built before the line, a counter of `while`, each variable
  in PHP. The decision model gets a question for these lines in the next change; without the model they stay in Review.
- **A second use of a trusted name in the file can lead to Review**, when the check does not know it as a plain read: a destructured parameter
  or a parameter name in a type (`run(log: pino.Logger): void`), a `match` pattern, JSX, the same `from` import twice. No form is added for these.
- A configured value that is logged in a call of its own and sent in a way that Code Scan does not see gives no record. Rule 2 covers only
  project code that is not followed.

## User page

`sensitive-data-logging.md`: the rows `LOG-N04`, `LOG-N05` and `LOG-R01`, the verified bindings in the introduction, and which parts of a line keep
it Protected. New: a table of the clients that count as a use of a configured value, for each language. Every
statement about a form is checked with a small scan first.

## Tests and acceptance

1. Each visibly harmless form of rule 1 beside `len(key)` stays Protected, in Python, JavaScript and PHP.
2. Each form of both reviews of [pull request 258](https://github.com/zazzcode/zazzles/pull/258) that writes a raw value: not Protected, with the note. With the
   rule removed, the tests fail.
3. Rule 2: an entry gap for each of its four forms, and none in an entry that logs no configured value.
4. A vulnerable and a safe case for each form of problem 2. Own class, own module named `logger`, Django `messages` and Streamlit: no record.
   One package name that occurs nowhere in `scan/`: recorded.
5. Rule 6: each container, through a variable, an f-string and `%s`; no record for `request.json["id"]`, `request.json[k]` and `len(request.json)`
   as content.
6. The 13 saved applications before and after: no record lost, none closer to Protected. Each new record and each changed status is looked at
   and listed in the pull request.
7. Random handlers, executed: no record is Protected on a line that writes a raw value.
8. A file with 1,000 functions scans as fast as before the change.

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
- 2026-12-16, after review 2: rule 1 is replaced, by owner direction. The state of each value (`parse.Content`) and the list of all writes of a
  function (`parse.NameWrites`), together about 1,900 lines, are removed. Both reviews had found one more way in which a value changes. The
  check now reads the log call itself and, for a name, its one assignment. Lines that the check does not settle go to the decision model in a
  change of its own.
  Checked: the cases of both reviews, 13 applications with 4,706 records (none lost, new or changed), and random Python handlers, executed. With one set
  of handlers, 197 records on `stage` were Protected on a line that wrote a raw value, 28 before this step, and 0 after it. Harmless lines in
  Review rose from 363 to 687 of 1,908 records. The handlers are built of such forms, so this is not a rate for real code.
- 2026-12-16, after review 3: a part of an object that was made with a length counted as a fact of the secret (`vault.open(len(key)).token`). Only
  the recorded parts of an address count now. A logger has to be visibly harmless, where before only named options were looked at. The level
  of winston is content. `getLogger(name)`, an imported `exception`, a logger that a file passes on, `require('winston')` and an own `strlen` in a
  PHP namespace are covered by tests.
- 2026-12-16, after review 4: a Python logger is harmless only when the call that makes it is read in the file; before, an attribute or imported
  logger counted without a look. A name of a builtin that the file binds in any form is no builtin. Parameters of other functions and default
  values no longer make a constant unknown. The limits name one cause each, not a list of forms.
  Random handlers, executed, with three generators: 0 of about 2,100 Protected records on a line that wrote a secret.
- 2026-12-16, after review 5: the same rule for a logger in every language: one call in the same file makes it. Before, a logger of another
  JavaScript file was read there, and each review found one more way in which that file can give another logger than the one that was read.
- 2026-12-16, after review 6: in Python only the module `logging` makes a harmless logger. The name of a trusted function or logger has
  only its own import or no binding in the file.
- 2026-12-16, after review 7: the name of a type is no binding, except that of a class; a parameter name in a type still counts. `print` is trusted only as the builtin.
