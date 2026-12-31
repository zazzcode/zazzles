# Declared Facts table definitions

[Analysis packs](analysis-packs.md#declared-facts) · [Schema](#schema) · [Worked example](#one-lookup-two-uses) · [Adding a role](#adding-a-role) · [Examples by language](#examples-by-language)

A language reader can look up a name to answer a specific question.
A typed Go table supplies the answer. The [shared definitions](../../scan/internal/analysispacks/declared_facts.go)
separate the data a reader needs for a lookup from the inventory used
by tests. Code Scan compiles the tables into the program.

## Schema

| Part | Type | Example | Where it lives |
| --- | --- | --- | --- |
| Language | `lang.Language` | `python` | The declaration selects the language. JavaScript covers TypeScript too. |
| Category | `Tag` | `control_flow` | An existing family or a meaning shared across families. |
| Role | Go type `T` | `PythonExitCall` | The row type names the exact question. Its exported name appears as `TableInfo.Row`. |
| Key | `string` | `flask.abort` | Unique within this table. Use the spelling and form the reader already matches. |
| Value | `T` | `PythonExitCall{}` | The fields the reader consumes. An empty struct means membership alone is the answer. |
| Found | `bool` | `true` | Returned by `Get` alongside the value. On a miss the reader takes its usual fallback. |

The [inventory test](../../scan/internal/analysispacks/declared_facts_test.go) identifies a table by **language, category and row type**.
One category can have several roles. Each table holds a `map[string]T`.
At startup `declare` records the identity and a sorted list of keys in
`TableInfo`. The reader already knows which table to ask. It never searches
that inventory to resolve a call.

## One lookup, two uses

After `from flask import abort as stop`, the [statement check](../../scan/internal/langpy/guard_lang.go)
and [import collector](../../scan/internal/langpy/path_guards.go) both use the first row.
The last two columns describe what the reader does with a match.

| Source call after import | Qualified key in `PythonExitCalls` | Statement check | Original import root for evidence |
| --- | --- | --- | --- |
| `stop(400)` | `flask.abort` | Ends the path | `stop` |
| `responses.abort(400)` | `werkzeug.exceptions.abort` | Ends the path | `responses` |
| `system.exit()` | `sys.exit` | Ends the path | `system` |
| `Fail(404)` | `fastapi.HTTPException` | Ends the path in the current reader | `Fail` |

The other examples assume `import werkzeug.exceptions as responses`,
`import sys as system` and `from fastapi import HTTPException as Fail`.
A bare constructor call and a `raise` statement have different paths through
the reader. The table describes the reader’s treatment of the call.
It cannot establish what a library does at runtime.

```text
stop(400)  →  resolve stop in this scope  →  flask.abort  →  PythonExitCalls.Get
                                                              │
                             ┌────────────────────────────────┴──────────────┐
                      statement check                               import collector
                      inspect the statement                         keep the original root
                      and surrounding branches                      and declaration span
```

If `stop` resolves to `other.abort`, the lookup misses. A separate
`return` can still end the block. The reader can then collect that guard
without attaching the unrelated import. If two matched names came from
a single import statement, it records the declaration once.

## Adding a role

Start with the question and the key at the call site. A **category**
groups related tables. A **role** is the particular answer supplied by
one row type. The same spelling can serve several roles.

| What the callers need | Where to put it |
| --- | --- |
| Same question, same key and same set of names | One membership lookup shared by both callers |
| Same operation, different properties that the reader needs | A typed field for each independent answer |
| Different questions or different key forms | Separate tables. Reuse a key constant where the spelling should change together. |
| Context such as a receiver, import, alias or local definition | Resolve it in the language reader. Keep its existing behavior on a miss. |

For a new language, first identify the reader that can establish the
binding. Add its rows in that language's file and include the reader
in the [ownership checks](../../scan/cli/reader_names_test.go).
A future Go reader would have to recognize when a local declaration shadows a
builtin. Adding a name alone cannot add support for a language.

Use the direct lookup for row data. A small compiled comparison can
reuse the table's key constants when measurements in the caller justify
it. Check agreement with the registered names and an independent set of
examples. [Working on Code Scan](../../scan/AGENTS.md#adding-or-reviewing-a-name)
shows the focused checks.

## Examples by language

Follow each link to the declaration for that example. The PHP file also
registers a [separate content table](../../scan/internal/analysispacks/php_effects.go).
The reader still has to establish which operation the program uses.

| Source | Category and role | Example key | What the row supplies | What the reader checks |
| --- | --- | --- | --- | --- |
| [Python](../../scan/internal/analysispacks/declared_facts_python.go) | `control_flow` · `PythonExitCall` | `flask.abort` | Membership only | Does the name resolve to that import in this scope? |
| [JavaScript and TypeScript](../../scan/internal/analysispacks/declared_facts_javascript.go) | `authorization` · `JSModelRead` | `findOne` | Both `Sequelize` and `Mongoose` are true | Which model owns the method? |
| [PHP](../../scan/internal/analysispacks/declared_facts_php.go) | `validation` · `PHPValidator` | `is_numeric` | `Guard` is `numeric` and `TwigText` is true | Which value was tested and which branch uses it? |
| [Java](../../scan/internal/analysispacks/declared_facts_java.go) | `input` · `JavaRequestMethod` | `getParameter` | `Returns` is `JavaRequestObject` and `Read` is true | Is the receiver a servlet request? |

The Java method `getAttribute` also returns an object, but its `Read`
field is false. The return type alone cannot answer the question.
