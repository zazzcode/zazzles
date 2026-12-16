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

1. **The callback** is a module-level function of two parameters that calls the second one, as today, that passes both on in one call, or
   that passes the second one alone to a function. The last two need a WSGI name that the function reads. A helper such as
   `value(environ, name)`, which looks `name` up, is no callback.
2. **The table is found by its use.** It is a mapping that the callback, or a function that it calls, reads with a value that comes from
   `PATH_INFO` of the first parameter. The value may pass through local names, string methods, a split and its elements, parameters and
   returns. Reads are `TABLE[key]`, `TABLE.get(key)`, `key in TABLE` and a comparison with its keys. The table may have any name, stand
   in the callback's module or an imported one, and be a literal or a value that the static reader can list.
3. **Two shapes.** One level: each value is a function. Two levels: each value is a mapping or list whose items are functions or select
   one, through a selecting function as today or by a second read. The selecting function may be imported or local.
4. **Entries.** One for each item, as today. A key that starts with `/` is the path. Other keys are joined with `/` after the literal
   prefix that the callback, or a function that it calls, compares with the first part of the path. In the branch of
   `path.startswith("/desk/")` that start is the prefix. A callback that reads two tables
   gives the entries of both. The same path in both gives two entries, each with its own function.
5. **The selected function is followed.** The item that the path selects is the item of this entry, whether it comes from a subscript,
   `get`, `items`, `values` or the selecting function. Calling it runs that function with the arguments of the call, so a handler that
   receives `environ` reads its query string. `environ.get(name)` counts like `environ[name]` for the names that are read today.
6. **Nothing silent.** A callback whose first parameter is read with a name that the WSGI standard defines, such as `PATH_INFO` or
   `QUERY_STRING`, and that gives no entry, leaves the report gap `python_wsgi_paths_unresolved` at the function. A table that can be
   listed only in part gives its entries and that gap. A function that an entry runs is no application of its own and leaves no gap. An
   entry of a table of functions whose selected function is never run gets the gap `python_dispatch_unresolved`.
7. **Evidence belongs to the module that owns the node.** No evaluation step names another module than the one its node comes from.
8. **One failure does not end the scan.** A panic while one Python module is read for entries, or while one entry is followed, is
   caught. The module or entry keeps what was complete before, and gets the gap `python_analysis_failed` with its position. Nothing that
   was half written for that entry stays in the report: records of the statement that failed are dropped. The gap names the kind of
   failure and no source text. The gap of an entry also stands in the report gaps, so a declared check of that file is not complete.
9. **Nothing else changes.** Entries, records and requests that exist today stay byte for byte, also for the fixed name. The exceptions
   are WSGI entries in which rule 5 now follows a function or reads `environ.get`. No record of them is lost, but a record that now
   has its request input gets new inputs, context, gaps and completeness, so its ID and its request change. The prefix of rule 4 no longer comes from an
   unrelated comparison elsewhere in the module.

No question, choice, protocol, saved field or status rule changes.

## Out of scope

A callback that has no table (`if path == "/x"`), a callback inside another function, class based callbacks, handlers that are classes,
lambdas or decorated functions, a table that is a local variable of the callback, a fixed second key (`TABLE[path]["run"]`), items that
are added after the definition of the table, ASGI, request bodies from `wsgi.input`, and tables of regular expressions. [Handler registration](detection-parity/package-1-following-code/13-handler-registration.md#46-server-callbacks) owns
them. Until then rule 6 makes a module-level function with one of these forms visible. An application class and a callback inside
another function stay silent.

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
| The path tests a table, a query value reads it; a selected function in an unknown wrapper | The entries with `python_dispatch_unresolved` |
| A callback with `if path == ...` only; a table filled in a loop from unknown data | No entry, the gap of rule 6 |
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
