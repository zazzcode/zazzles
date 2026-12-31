# Declared Facts table definitions

[Analysis packs](analysis-packs.md#declared-facts) · [Adding a role](#adding-a-role) · [Python](#python) · [JavaScript and TypeScript](#javascript-and-typescript) · [PHP](#php) · [Java](#java)

A language reader asks a question about a name it has resolved.
A typed Go table supplies the answer. The [shared definitions](../../scan/internal/analysispacks/declared_facts.go)
separate the data a reader needs for a lookup from the inventory used
by tests. The tables are compiled into Code Scan. They require no database.

## Schema

| Part | Type | Example | Where it lives |
| --- | --- | --- | --- |
| Language | `lang.Language` | `python` | The declaration selects the language. JavaScript covers TypeScript too. |
| Category | `Tag` | `control_flow` | An existing family or a meaning shared across families. |
| Role | Go type `T` | `PythonExitCall` | The row type names the exact question. Its exported name appears as `TableInfo.Row`. |
| Key | `string` | `flask.abort` | Unique within this table. Use the spelling and form the reader already matches. |
| Value | `T` | `PythonExitCall{}` | The fields the reader consumes. An empty struct means membership alone is the answer. |
| Found | `bool` | `true` | Returned by `Get` alongside the value. On a miss the reader takes its usual fallback. |

The inventory identifies a table by **language, category and row type**.
One category can have several roles. Each table holds a `map[string]T`.
At startup `declare` records the identity and a sorted list of keys in
`TableInfo`. The reader already knows which table to ask. It never searches
that inventory to resolve a call.

## One lookup, two uses

For `from flask import abort as stop`, read the first row from left to right.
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
the reader. Here the table describes the reader's treatment of the call.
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
The [Java servlet table](#java) depends on the receiver. A future Go
reader would have to recognize when a local declaration shadows a
builtin. Adding a name alone cannot add support for a language.

Use the direct lookup for row data. A small compiled comparison can
reuse the table's key constants when measurements in the caller justify
it. Check agreement with the registered names and an independent set of
examples. [Working on Code Scan](../../scan/AGENTS.md#adding-or-reviewing-a-name)
shows the focused checks.

## Reading the definitions

Each row below describes one table. Follow the link for the full set of keys.
A dash means that the row has no fields. The lookup still distinguishes a
known name from a miss. For example, both Java `getParameter` and
`getAttribute` return an object. Only the former has `Read` set.
The reader checks that the call is on a servlet request. A response
method with the same name does not acquire that property.

## Python

[Source declarations](../../scan/internal/analysispacks/declared_facts_python.go)

| Category | Row type | Example key | Stored fields and Go types |
| --- | --- | --- | --- |
| `code` | `PythonCodeRoot` | `Template` | — |
| `code` | `PythonTemplateSource` | `jinja2.Environment` | — |
| `command` | `PythonCommandCall` | `subprocess.run` | `Contract string`, `Shell bool`, `Param string`, `Args PythonArguments`, `ModeFirst bool`, `EnvLast bool`, `ExecutableAt, ShellAt int`, `Summarized bool` |
| `control_flow` | `PythonExitCall` | `flask.abort` | — |
| `deserialization` | `PythonDeserializationRoot` | `decode` | — |
| `input` | `PythonFrameworkInput` | `flask.request.get_json` | — |
| `path` | `PythonFileMethod` | `open` | `Role string`, `Content string` |
| `path` | `PythonFileResponse` | `fastapi.responses.FileResponse` | — |
| `path` | `PythonPathCall` | `bz2.BZ2File` | `Contract string`, `Keyword string`, `Destination string`, `Role string`, `TarReceiver bool` |
| `path` | `PythonPathMethod` | `absolute` | — |
| `path` | `PythonPathRoot` | `FileResponse` | — |
| `path` | `PythonPathTransform` | `os.getcwd` | `Constructor bool` |
| `redirect` | `PythonRedirect` | `aiohttp.web.HTTPFound` | `Keyword string` |
| `sql` | `PythonConnectionCall` | `mysql.connector.connect` | — |
| `sql` | `PythonSQLRoot` | `execute` | — |
| `ssrf` | `PythonNetworkClient` | `asyncio.open_connection` | `Keyword string`, `QualifiedOnly bool` |
| `ssrf` | `PythonNetworkRoot` | `urlopen` | — |
| `xss` | `PythonFrameworkOutput` | `aiohttp.web.Response` | — |
| `xss` | `PythonPageRoot` | `HTMLResponse` | — |

## JavaScript and TypeScript

[Source declarations](../../scan/internal/analysispacks/declared_facts_javascript.go)

| Category | Row type | Example key | Stored fields and Go types |
| --- | --- | --- | --- |
| `account` | `JSAccountFinder` | `find` | — |
| `authorization` | `JSModelRead` | `findOne` | `Sequelize bool`, `Mongoose bool`, `PrimaryKey bool` |
| `authorization` | `JSModelWrite` | `decrement` | `Static string`, `Instance string`, `Collection string` |
| `code` | `NodeTemplateEngine` | `ejs` | `Methods []string`, `Itself bool` |
| `command` | `NodeCommandCall` | `exec` | `Contract string`, `Shell bool` |
| `command` | `NodeCommandModule` | `child_process` | — |
| `independent_result` | `JSIndependentResult` | `UTC` | `Receiver string` |
| `nosql` | `JSDocumentUpdate` | `findOneAndUpdate` | — |
| `nosql` | `JSPrismaFilterMethod` | `aggregate` | — |
| `nosql` | `JSStorePackage` | `mongodb` | `Kind string`, `Contract string` |
| `path` | `NodeFSCall` | `appendFile` | `Role string`, `Write bool`, `Promises bool`, `DualPath bool`, `Content NodeFSContent` |
| `path` | `NodeFSModule` | `fs` | `Promises bool`, `ServerOnly bool` |
| `sql` | `JSPrismaRawMethod` | `$executeRawUnsafe` | — |
| `sql` | `JSSQLMethod` | `all` | — |
| `sql` | `JSSequelizeFinderSuffix` | `.count` | — |
| `xss` | `NodeOutputLibrary` | `dompurify` | `Itself bool`, `Methods []string`, `Mode string` |
| `xss` | `NodePageCompiler` | `ejs` | `Methods []string` |
| `xss` | `NodeUnescapedMarkup` | `handlebars` | `Class []string` |
| `xss` | `NodeViewEngine` | `ejs` | `Extension string`, `Methods []string`, `Itself bool` |

## PHP

[Source declarations](../../scan/internal/analysispacks/declared_facts_php.go)

| Category | Row type | Example key | Stored fields and Go types |
| --- | --- | --- | --- |
| `account` | `PHPDigestCall` | `crc32` | `Witness bool`, `TwigText bool` |
| `callback` | `PHPCallback` | `array_all` | — |
| `command` | `PHPCommandCall` | `exec` | `Witness bool` |
| `command` | `PHPShellQuote` | `escapeshellarg` | `Protection, Evidence string` |
| `content_effect` | [`PHPContentEffect`](../../scan/internal/analysispacks/php_effects.go) | `addslashes` | `Argument int`, `MutatesArgument bool`, `MinArgs, MaxArgs int`, `SummaryMin int`, `SummaryMax int` |
| `content_effect` | `PHPStringTransform` | `ltrim` | `Witness bool`, `TwigText bool` |
| `content_effect` | `PHPUnknownStringEffect` | `preg_replace` | `TwigText bool` |
| `input` | `PHPSymfonyInputMethod` | `all` | — |
| `numeric_result` | `PHPNumberResult` | `count` | `Length bool`, `Witness bool`, `TwigText bool` |
| `path` | `PHPFileCall` | `file` | — |
| `sql` | `PHPMySQLiCall` | `mysqli_connect` | `SelectFunction bool` |
| `validation` | `PHPValidator` | `is_numeric` | `Guard string`, `LogNonContent bool`, `PresenceOnly bool`, `TwigText bool` |
| `xss` | `PHPOutputTransform` | `htmlentities` | `Protection, Evidence string`, `Flags bool`, `Transfer bool` |

## Java

[Source declarations](../../scan/internal/analysispacks/declared_facts_java.go)

| Category | Row type | Example key | Stored fields and Go types |
| --- | --- | --- | --- |
| `code` | `JavaCodeMethod` | `compileInline` | `Receiver string`, `Operation string`, `Contract string`, `Kind string`, `Context string` |
| `command` | `JavaCommandMethod` | `exec` | `Receiver string`, `Getter string`, `Operation string` |
| `deserialization` | `JavaDeserializationMethod` | `fromXML` | `Receiver string`, `Operation string` |
| `input` | `JavaRequestMethod` | `getParameter` | `Returns JavaRequestReturn`, `Read bool` |
| `outbound` | `JavaOutboundMethod` | `headForHeaders` | `Receiver string`, `Operation string` |
| `path` | `JavaPathMethod` | `readString` | `Class string`, `FactoryClass string`, `Factory string`, `Operation string` |
| `redirect` | `JavaRedirectMethod` | `sendRedirect` | `SimpleReceiver string`, `Operation string` |
