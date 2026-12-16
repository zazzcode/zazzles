# Find the path table of a WSGI application by its use

## Capability and authorization

Owner direction, 2026-12-15: fix this early, before the user pages. It is fix S6 of the detection parity plan
([standalone fixes](detection-parity/standalone-fixes.md#s6-wsgi-fixed-registry-name-and-a-crash)) and follows its
[shared contract](detection-parity/contract.md). Branch `scan-wsgi-path-registry`, one draft pull request to `stage`.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md), [code structure](../../standards/code-structure.md) and the
[Python support page](../../../docs/scan/python-support.md).

## Problem

A WSGI application is a function of two parameters, `environ` and `start_response`. It often picks its handler from a table by path:

```python
PAGES = {"/show": show}

def application(environ, start_response):
    page = PAGES.get(environ["PATH_INFO"])
    return page(environ, start_response)
```

Offline scans of small applications with `b1c17d36`:

| Application | Result |
| --- | --- |
| Table of two levels named `TRIGGER_MAP`, read by an imported function | Two entries. The call of the selected function is not followed: no command or SQL record |
| The same table under another name | No entry, no record, no gap |
| `PAGES` as above | No entry, no record, no gap |
| The first one, with a callback that sits further down its file than the other module is long | The scan ends with a panic, no report |

Causes in `scan/internal/langpy`: `wsgiRegistry` (`entry_adapters.go`) looks up one fixed name, which comes from a sample. It also
evaluates a call of one module as if it stood in another, so evidence slices the wrong file (`dynamic_factories.go`, `invoke`). And an
item read by subscript loses the fact that the request path selected it.

## Behavior

1. **The callback** is a module-level function that can be called with two arguments; further parameters have a default. Three things
   make it one:
   - it reads the first parameter, with any key or method, or gives it away;
   - it calls the second parameter with a status and headers, or gives it away. Another name for it, and an inner function that calls it,
     count as the parameter. One that is not named `start_response` must be given away together with the first one;
   - something shows the standard: the second parameter has the name `start_response`, the first one is read with a key that PEP 3333
     names, or the second one is called with the text of a status, or with a list that holds a pair starting with a text, as
     `[("Content-Type", kind)]`. Any other list, also an empty one, and request headers (`HTTP_`) do not count.

   To give away means to hand it to code that is not read, in any argument, or to store it in an object. `print` does not count. A
   helper such as `value(environ, name)` is no callback. A function that is too long to be read counts when its own text has
   `start_response` or a key that PEP 3333 names.
2. **The table is found by its use.** It is a mapping that the callback, or a function that it calls, reads with a value that comes from
   `PATH_INFO` of the first parameter. The value may pass through local names, string methods, a split and its elements, parameters and
   returns. Reads are `TABLE[key]`, `TABLE.get(key)`, `key in TABLE` and a comparison with its keys. The table may have any name, stand
   in the callback's module or an imported one, and be a literal or a value that the static reader can list. Comments in it are skipped.
3. **Two shapes.** One level: each value is a function. Two levels: each value is a mapping or list whose items are functions or select
   one, through a selecting function as today or by a second read. The selecting function may be imported or local.
4. **Entries.** One for each item. An item that a table holds twice is one entry. A callback that reads two tables gives the entries of
   both; the same path in both gives two entries, each with its own function. A callback that another one calls or names, and whose
   tables that one reads too, gives no entries of its own, so each path comes once.
5. **The start of a path** is a literal that the path is compared with: `path.startswith("/desk/")`, `parts[0] == "desk"`, `case "desk"`.
   It holds in the branch where the comparison is true. For `!=` and `not` it holds in the other branch, and after an `if` that leaves
   the function. A key gets the start when the part of the path that reads the table was cut, as `path[6:]` or `parts[1]` are. The whole
   path and its first part get none. When the first slash was not removed, part 1 of a split is the first part.
6. **The selected function is followed.** The item that the path selects is the item of this entry, whether it comes from a subscript,
   `get`, `items`, `values` or the selecting function. Calling it runs that function with the arguments of the call, so a handler that
   receives `environ` reads its query string. `environ.get(name)` counts like `environ[name]` for the names that are read today. Another
   function that can replace it, from a branch, `or`, a conditional value or the default of `get`, is run in the same entry too.
   This holds for a function from a table and for one from a selecting function. Any other value that is not `None`, a text or a number
   can be a function that is not known, such as an object of a class.
7. **Nothing silent.** The report gap `python_wsgi_paths_unresolved` stands at the callback, once for each reason:
   - it has no entry. A function that it calls or names, for example in its table, has no gap of its own. One that it gives to a
     library has, because nothing tells what the library does with it. Callbacks that only name each other all have the gap;
   - only a part is listed: an item cannot be read, one table is read under two starts, a call with the request is more than four deep,
     or a path is handled without a listed table. That is a branch for literal paths that answers or names a function, a call of
     something that the path selected from no table, or any code that is not read and gets both parameters;
   - the table can change after its definition. The text says that a listed path can have another function, and its entries have this
     gap too.

   An entry gets the gap `python_dispatch_unresolved` when its selected function is never run, or when a function that can replace it is
   not known or not run. When the path itself selects that function from something else, the gap stands at the callback instead.
   The entry gets it too when the table is read with another value than the path, as in `PAGES[desk]["audit"]`, when an argument of the
   selecting function does not come from the path, and when the result of a call that is not followed is called directly with the request as a
   positional argument. The gap also stands when this happens in a branch that returns.
8. **Evidence belongs to the module that owns the node.** No evaluation step names another module than the one its node comes from.
9. **One failure does not end the scan.** A panic while one Python module is read for entries, or while one entry is followed, is
   caught. The module or entry keeps what was complete before, and gets the gap `python_analysis_failed` with its position. Nothing that
   was half written for that entry stays in the report: records of the statement that failed are dropped. The gap names the kind of
   failure and no source text. The gap of an entry also stands in the report gaps, so a declared check of that file is not complete.
10. **Nothing else changes.** Entries, records and requests that exist today stay byte for byte, also for the fixed name. The
    exceptions are WSGI entries in which rule 6 now follows a function or reads `environ.get`. No record of them is lost, but a record
    that now has its request input gets new inputs, context, gaps and completeness, so its ID and its request change. The start of rule
    5 no longer comes from an unrelated comparison elsewhere in the module.

No question, choice, protocol, saved field or status rule changes.

## Out of scope

A callback that has no table (`if path == "/x"`), a callback inside another function, class based callbacks, handlers that are classes,
lambdas or decorated functions, a table that is a local variable of the callback or a list of pairs, a fixed second key
(`TABLE[path]["run"]`), items that are added after the definition of the table, ASGI, request bodies from `wsgi.input`, and tables of
regular expressions. [Handler registration](detection-parity/package-1-following-code/13-handler-registration.md#46-server-callbacks) owns
them. Until then rule 7 makes a module-level function with one of these forms visible.

An application for which rule 1 does not hold stays silent. Examples:

- an application class, and a callback inside another function;
- a callback that takes both parameters as `*args`;
- a callback with other parameter names that only gives both to a library;
- a project in which no file names `start_response` or a key of the standard: no function is read there.

The start of a path is missing, without a gap, when the code treats it in any other way than rule 5 says. Examples: a function checks or
removes it and returns the rest, it is compared with a value that is no literal, or the code outside the application adds it. Of two
starts that are compared one after the other, only the first is added.

These gaps can stand where nothing is missing: a branch that only refuses a literal path, for example with status 404; an answer of a
library beside the table, as in `NotFound()(environ, start_response)`; and `ready() and PAGES.get(path)`, where the first value is taken
for one that can replace the function. A page for unknown paths, as in `if page is None: return NotFound()(environ, start_response)`,
gives each entry the gap `python_dispatch_unresolved`. A function of other code that gives a text and a list of such pairs to its second
parameter looks like a callback too.

More limits:

- A table that is a variable of the callback gives no entries. When the callback has a listed table too, the functions of the local
  table are followed in each entry of the listed one, so their records stand on a path that may not run them.
- With the key in a constant (`PLACE = "PATH_INFO"`, then `environ[PLACE]`), the entries are listed, but their handlers are not followed.
  They have the gap `python_dispatch_unresolved`.
- A selecting function that gets a value of a loop, as in `for name in DESKS[desk]: if name == wanted: return pick(desk, name)(...)`, is
  not followed. The entry has the gap `python_dispatch_unresolved`.
- A callback with other parameter names stays silent when only its headers could show the standard and they are built in another way,
  as `list(headers.items())` or with the name of a header in a constant.

## Tests

In `scan/internal/langpy`, small sources with invented names. No name from a saved application.

| Case | Expected |
| --- | --- |
| One level, subscript and `get`, table in the same and in an imported module | One entry for each key; the handler's command and SQL records with the query string as source |
| Two levels: direct reads, imported selecting function, local selecting function | The same |
| Table under three different names, one of them `TRIGGER_MAP` | Equal apart from the name |
| Key through a helper's parameter and return | As read directly |
| A mapping read with a query value, a header or a constant | Not a path table, no entry |
| A two-parameter function that calls its second parameter and reads no WSGI name | No entry, no gap |
| Two tables that hold the same path | Two entries, each with its own function |
| A start in one branch, after a refusal, with `else`, `match`, `and`; a key that equals the start; the uncut path; a path with its first slash | The start on the keys it belongs to, and on no other |
| Another function from a branch, `get`, `or`; one that is not known, a lambda, an object of a class; the same after a selecting function | The other function's records on the entry; else `python_dispatch_unresolved` |
| A fixed second key or name, a name from another table, an unknown wrapper, each beside the selected function and in a branch that returns | `python_dispatch_unresolved` on each entry |
| Annotated, keyword and default parameters, another name for the callback | As the plain form |
| Functions of two parameters that are no WSGI: a writer of values, a handler of an event, a copy, a reader of headers, a value with a default, one that gives a list on, many that call each other | No gap |
| `environ` read with `pop`, `setdefault`, `items`, a constant or another key; given to a library in any argument or in an object | The gap of rule 7 |
| A library or a wrapped application beside a table; three callbacks that name each other | The entries, and the gap of rule 7; a gap for each of the three |
| A dictionary of 9,000 texts beside the table; a callback that is too long to be read | The entries; the gap of rule 7 |
| An item listed twice; comments on both levels; a function around the application | Each path once, no gap |
| A literal path, a local table or a deep call beside a table; a changed table | The entries, and the gap of rule 7 |
| The path tests a table, a query value reads it; a selected function in an unknown wrapper | The entries with `python_dispatch_unresolved` |
| A callback with `if path == ...` only; a table filled in a loop from unknown data | No entry, the gap of rule 7 |
| Item A is safe, item B runs a command | The record is on B's entry only |
| Callback module longer than the module of the selecting function, and the reverse | No panic; evidence text equals the source at its span |
| A forced panic in one entry and in one module (test hook) | The gap, the other entries complete |

## Acceptance

1. The tests above pass, with the checks of the [contributor guide](../../../docs/contributing.md#verification).
2. Offline comparison of all saved applications, parent commit and head: no record lost, no changed request of an unchanged record,
   every new entry and record explained.
3. Paid check: new records of saved applications, and of one synthetic application. Before the first request the run log holds the
   exact count and the pass rule. At most 30 requests with `gpt-6-luna`, standard
   [pass rule](detection-parity/contract.md#5-measurement-with-the-model).
4. The Python support page states the new boundary, and S6 is marked as done in the plan.
5. No production file of `scan/` contains the fixed name.
