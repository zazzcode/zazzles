# Inventory: names of code that the scanner does not read

This is the raw inventory behind the proposal
[Declared facts](../proposals/unread-code-facts.md). It lists the places in the four
language readers and in the shared core where Go code names a library, a framework, a package,
a function, a method, a class, a filter or a builtin, and what kind of fact each place holds.

Read on 2026-12-27 on the branch `fix-785-php-emitted-twig-markup` at `f726a044b`. That is
`stage` at `eb1a0cf9d` with the drafts [#786](https://github.com/zazzcode/zazzles/pull/786) and
[#788](https://github.com/zazzcode/zazzles/pull/788). Line numbers are of that commit. Nothing
was scanned and no model was asked. Since this reading, #786 was merged into `stage`
(`af5aedea5`). #788 is still a draft.

## Contents

- [How it was counted](#how-it-was-counted)
- [Totals](#totals)
- [Facts that already live in data](#facts-that-already-live-in-data)
- [How a reader knows where a name comes from today](#how-a-reader-knows-where-a-name-comes-from-today)
- [The places of this session's issues](#the-places-of-this-sessions-issues)
- [Sites by kind](#sites-by-kind)
- [Every place that can credit from a name of unread code](#every-place-that-can-credit-from-a-name-of-unread-code)
  - [Places with names of the crediting kinds](#places-with-names-of-the-crediting-kinds)
  - [Places that the check of the code added](#places-that-the-check-of-the-code-added)
  - [Places for the inputs, entries, access rules and data models of frameworks](#places-for-the-inputs-entries-access-rules-and-data-models-of-frameworks)

## How it was counted

A **site** is one function or one table in a Go file that is not a test. A **name** is one
quoted word in that site that names code outside the scanner. The count has four steps:

1. A script took every quoted string in `scan/internal/langjs`, `langpy`, `langphp`, `langjava`
   and `parse` that stands in a comparison, a `case`, a table or a text test and has the form
   of a name (`intval`, `os.path.join`, `Twig\Environment`, `express-jwt`).
2. It removed the node kinds and field names of the five Tree-sitter grammars (782 words), the
   strings that `analysis`, `judge` and `report` also use, and the evidence kinds, gap codes and
   protection words of the readers (862 words).
3. The 983 sites that were left were given one kind each, by a rule for the file and the
   function. Eight large functions hold names of several kinds. Their names were counted by
   reading the `switch` arms, and the tables below mark them "mixed site". The Twig `switch` in
   `twig_write.go` was added by hand, because its keys have a space.
4. A sample of 16 sites of the fact kinds was read again against the source. All 16 name code
   that the scanner does not read. The kind is arguable for two of them.

Limits of the count:

- **A name that two sites list counts twice.** `htmlspecialchars` stands in `calls.go` and in
  `summary_witness.go`. So each number of names here is a number of occurrences. For the nine
  fact kinds, the script holds the names of 357 of the 390 sites: their 1,604 occurrences are
  1,005 different spellings. The other 33 sites hold names of several kinds or were counted by
  hand, with 245 occurrences, and their names were not compared. The nine kinds have between
  1,005 and 1,250 different names.
- **The kind of a site is not the meaning of each of its names.** `jsIndependentResults` is
  counted under `NOCONTENT`, and it means "this call reads no request source of its own". The
  [implementation plan](../proposals/unread-code-facts-implementation.md#moving-a-name-out-of-a-reader)
  classifies each name again before it moves.
- **The count is too low where a name is also a word of a grammar.** `print`, `exit`, `join` and
  `trim` were removed in step 2. In `callValues` the script kept 80 names, and the arms hold 89.
- **The kind is a reading of the file and the function,** not of each line. Treat each number
  as approximate. The sample in step 4 found 2 of 16 sites with an arguable kind.
- **Names in comments, in tests and in the guidance texts are not counted.**

## Totals

Each cell is sites / names.

| Code | Kind in the proposal | langjs | langpy | langphp | langjava | parse | All |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `OP` | `operation` | 97 / 437 | 38 / 246 | 59 / 295 | 11 / 28 | 2 / 2 | 207 / 1008 |
| `RENDER` | `render` | 16 / 52 | 6 / 26 | 2 / 5 | 1 / 2 | 0 / 0 | 25 / 85 |
| `WRITES` | `writes` | 0 / 0 | 0 / 0 | 2 / 67 | 0 / 0 | 0 / 0 | 2 / 67 |
| `TRUSTED` | `trusted_markup` | 3 / 13 | 3 / 9 | 2 / 5 | 0 / 0 | 0 / 0 | 8 / 27 |
| `ESCAPE` | `encodes` | 9 / 17 | 3 / 5 | 2 / 12 | 0 / 0 | 0 / 0 | 14 / 34 |
| `NOCONTENT` | `independent` | 18 / 116 | 3 / 10 | 5 / 69 | 0 / 0 | 0 / 0 | 26 / 195 |
| `KEEPS` | `carries` | 18 / 73 | 16 / 99 | 6 / 45 | 0 / 0 | 3 / 28 | 43 / 245 |
| `GUARD` | `stops`, `contains` and checks | 30 / 69 | 9 / 36 | 11 / 29 | 0 / 0 | 1 / 3 | 51 / 137 |
| `ROOT` | `settled` | 6 / 14 | 4 / 16 | 4 / 21 | 0 / 0 | 0 / 0 | 14 / 51 |
| `SOURCE` | not proposed | 35 / 143 | 18 / 71 | 29 / 112 | 1 / 4 | 0 / 0 | 83 / 330 |
| `ENTRY` | not proposed | 57 / 184 | 15 / 89 | 6 / 9 | 2 / 12 | 0 / 0 | 80 / 294 |
| `CONFIG` | not proposed | 35 / 109 | 0 / 0 | 29 / 63 | 0 / 0 | 0 / 0 | 64 / 172 |
| `MODEL` | not proposed | 51 / 113 | 0 / 0 | 15 / 48 | 0 / 0 | 0 / 0 | 66 / 161 |
| `LANG` | not proposed | 61 / 163 | 49 / 168 | 17 / 46 | 1 / 8 | 0 / 0 | 128 / 385 |
| `STD` | not proposed | 28 / 108 | 22 / 76 | 16 / 73 | 0 / 0 | 7 / 44 | 73 / 301 |
| `SKIP` | not a fact | 49 / 81 | 10 / 15 | 46 / 65 | 4 / 4 | 21 / 26 | 130 / 191 |

A site with names of several kinds counts once in each kind.

| Group | Codes | Sites | Names |
| --- | --- | ---: | ---: |
| The nine kinds that the proposal is about | `OP`, `RENDER`, `WRITES`, `TRUSTED`, `ESCAPE`, `NOCONTENT`, `KEEPS`, `GUARD`, `ROOT` | 390 | 1,849 |
| Of these, kinds that can move a record toward Protected | `WRITES`, `ESCAPE`, `NOCONTENT`, `KEEPS`, `GUARD`, `ROOT` | 150 | 729 |
| Of these, kinds that only add a record, a dependency or a `raw` | `OP`, `RENDER`, `TRUSTED` | 240 | 1,120 |
| Inputs, entries, access rules and data models of frameworks | `SOURCE`, `ENTRY`, `CONFIG`, `MODEL` | 293 | 957 |
| The language itself and public standards | `LANG`, `STD` | 201 | 686 |

| Reader | Sites of the nine fact kinds | Names |
| --- | ---: | ---: |
| `langjs` | 197 | 791 |
| `langpy` | 82 | 447 |
| `langphp` | 93 | 548 |
| `langjava` | 12 | 30 |
| `parse` | 6 | 33 |
| All | 390 | 1,849 |

Of the 51 `GUARD` sites, 9 name a call that ends the request (21 names, such as `die`,
`process.exit`, `flask.abort`). One names a root that a framework enforces
(`flask.send_from_directory`). The other 41 name checks: a membership test, a prefix test, a
validation library, a signature check.

**Whose names they are.** A mechanical check gives lower bounds. In `langphp`, at least 190 of
the names in the nine fact kinds are functions and classes of PHP's own list
(`scan/internal/langphp/php_builtins.txt`). In `langpy`, at least 174 are names of the standard
library, and 54 are qualified names of third-party packages such as `flask.send_from_directory`
or `jinja2.Template`. The rest are method names and words that this check cannot attribute.
`langjs` was not checked this way.

## Facts that already live in data

| Where | What it holds | Rows | How a reader uses it |
| --- | --- | ---: | --- |
| `scan/internal/analysispacks/contracts.go` and 13 more files | `analysis.APIModel`: an operation contract with an ID, a library, a text of its semantics and a reference | 91 literals | The reader proves the binding and names the contract ID. The text goes to the model |
| `scan/internal/analysispacks/protection_forms_xss.go`, `protection_forms_paths.go`, `protection_forms_other.go` | `ProtectionForm`: a repair form for JavaScript and TypeScript with library, methods, contexts, effect, limit and an example | 33 (17, 8, 8) | `xssLibraryForms` in `scan/internal/langjs/xss_protection.go:217` reads the module and method table from it. Tests compare the catalog and the recognizers in both directions |
| `scan/internal/analysispacks/named_operation.go:37` | The contracts of an operation known by its name only, with one closed question | 5 | A record of such a contract gets the question `resolve_named_operation` |
| `scan/internal/analysispacks/unread_calls.go` | One closed question about calls that were not followed | 1 | A record with such calls gets the question `resolve_unread_calls` |
| `scan/internal/analysispacks/guard_contracts.go:27` | `guardSemantics`: what a recognized check accepts, as text for the model | 6 | Matched by a pattern on the text of the check |
| `scan/internal/analysispacks/php_effects.go:13` | Which argument of a PHP builtin the result holds | 6 names | `PHPBuiltinContentEffect`, after the caller excluded project functions |
| `scan/internal/langjs/package_origin.go:34` | `storePackages`: a package and its query language | 1 (`mongodb`) | The receiver is followed back to the import |
| `scan/internal/langphp/php_builtins.txt` | The functions and classes of PHP itself, as plain text in the binary | 2,570 lines | A name of this list is never read by its words |
| `internal/sensitivefields/foundation.yaml` | Names of sensitive fields, as YAML in the binary. A project can replace it with `.zazzles/policies/sensitive-data-fields.yaml` | 3 groups | Strict decoding. The saved report has a summary with source, path, digest and problem |

The 1,849 names of the nine kinds are in Go code of a reader or of the shared core.

## How a reader knows where a name comes from today

| Reader | The check | Where | Known gap |
| --- | --- | --- | --- |
| `langjs` | The import table of the module, `shadowed`, `bindingReassigned`; `callResolution` gives a call one of six kinds, among them `builtin_method` and `package_member` | `scan/internal/langjs/call_index.go:16`, `xss_protection.go:175` | Some places compare text without a scope check ([#808](https://github.com/zazzcode/zazzles/issues/808)) |
| `langpy` | A qualified name such as `flask.send_file`, resolved through the imports; `nameAt` in draft [#781](https://github.com/zazzcode/zazzles/pull/781) | `scan/internal/langpy/frameworks.go:13`, `values.go:561` | A name spelled like the Flask application counted as that application ([#768](https://github.com/zazzcode/zazzles/issues/768)) |
| `langphp` | `builtin` reads the functions of the same file; `nativeCall` also reads namespaces and imports | `scan/internal/langphp/calls.go:18`, `sql_facts.go:187` | The arms that give `non_content` have no check at all ([#809](https://github.com/zazzcode/zazzles/issues/809)) |
| `langjava` | The imports give a full class name, and a table binds a receiver class to an operation | `scan/internal/langjava/template.go:7`, `source.go:200` | Only one form of each call is read ([#802](https://github.com/zazzcode/zazzles/issues/802)) |
| `parse` | None. `pathTransformKinds` maps the last member name of a callee to a kind, for names of JavaScript and Python in one table | `scan/internal/parse/path_claims.go:47` | The spelling decides |

Each reader also has the list of its own language: `php_builtins.txt`, `standardModules` in
`scan/internal/langpy/http_clients.go:39` and `nodeStandard` with `languageGlobals` in
`scan/internal/langjs/page_calls.go:636`.

## The places of this session's issues

| Need | Place | Issue or draft |
| --- | --- | --- |
| What a template function writes | `scan/internal/langphp/twig_write.go:115` to `127`: 30 Twig filters and functions, among them `encore_entry_script_tags` (`:118`) and `encore_entry_link_tags` (`:120`) | [#788](https://github.com/zazzcode/zazzles/pull/788) |
| Which value passes escaping | `scan/internal/langjs/xss_protection.go:249` (`SafeString`), `scan/internal/langpy/calls.go:302` and `frameworks.go:64` (`Markup`, `mark_safe`, `SafeString`, `SafeText`), `scan/internal/langphp/twig_functions.go:322` (`is_safe`) | [#804](https://github.com/zazzcode/zazzles/issues/804), [#300](https://github.com/zazzcode/zazzles/issues/300), [#819](https://github.com/zazzcode/zazzles/issues/819) |
| Which name is a trusted encoder, converter or builtin | `scan/internal/langphp/calls.go:140` to `214`, `guards.go:26`; `scan/internal/langjs/js_summary_witness.go:341`, `document_operand_checks.go:181`, `pollution_guard.go:349`, `next_practice.go:404` | [#808](https://github.com/zazzcode/zazzles/issues/808), [#809](https://github.com/zazzcode/zazzles/issues/809) |
| Which call gives a root or a guard of a framework | `scan/internal/langpy/path.go:269` and `path_guards.go:169`; `scan/internal/langjs/path_modeled.go:103` and `:289`; `scan/internal/parse/path_guard_classify.go:233` | [#768](https://github.com/zazzcode/zazzles/issues/768), [#818](https://github.com/zazzcode/zazzles/issues/818), [#821](https://github.com/zazzcode/zazzles/issues/821) |
| Which argument is the template and which the data | `scan/internal/langpy/frameworks.go:28` and `code_redirect.go:15`; `scan/internal/langjs/code_redirect.go:476` and `xss_template_flow.go:106`; `scan/internal/langphp/symfony_controller.go:210`; `scan/internal/langjava/template.go:7` | [#766](https://github.com/zazzcode/zazzles/issues/766), [#798](https://github.com/zazzcode/zazzles/issues/798) to [#802](https://github.com/zazzcode/zazzles/issues/802) |
| An unread call known by the words of its name | `scan/internal/langphp/named_operations.go:134`; `scan/internal/langpy/http_clients.go:23` | [#329](https://github.com/zazzcode/zazzles/issues/329) |

## Sites by kind

For each kind, the sites with the most names come first. The fact kinds show up to ten sites
for each reader, and `OP` twelve. The other kinds show three. The line of a site is that of its
first counted name.

### OP

A call is an operation of one family, and one argument is its operand. Kind in the proposal: `operation`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/code_redirect.go:21` `interpreterCall` | 45 | `eval`, `globalThis.eval`, `window.eval`, `globalThis.Function`, `window.Function`, `setTimeout` |
| langjs | `scan/internal/langjs/xss_client_calls.go:21` `clientCall` (mixed site) | 27 | `setTimeout`, `eval`, `insertAdjacentHTML`, `createContextualFragment`, `append`, `writeln` |
| langjs | `scan/internal/langjs/path_chain.go:15` `sensitiveMiddlewareCallees` | 25 | `sendFile`, `sendfile`, `download`, `render`, `extractAllTo`, `extractAllToAsync` |
| langjs | `scan/internal/langjs/path_node.go:22` `nodeFSOps` | 22 | `readFile`, `readFileSync`, `writeFile`, `writeFileSync`, `appendFile`, `appendFileSync` |
| langjs | `scan/internal/langjs/configured_logging.go:194` `configuredOutbound` | 11 | `axios.post`, `axios.put`, `axios.patch`, `axios.postForm`, `axios.putForm`, `axios.patchForm` |
| langjs | `scan/internal/langjs/sql_libraries.go:279` `prismaFilterMethods` | 11 | `findUnique`, `findUniqueOrThrow`, `findFirst`, `findFirstOrThrow`, `findMany`, `count` |
| langjs | `scan/internal/langjs/code_libraries.go:142` `interpreterMemberMutated` | 10 | `eval`, `runIn`, `Script`, `compile`, `evaluate`, `setTimeout` |
| langjs | `scan/internal/langjs/flow_calls.go:150` `evalCall` | 10 | `server_action`, `find`, `findOne`, `findById`, `updateOne`, `deleteOne` |
| langjs | `scan/internal/langjs/command_node.go:245` `commandCall` | 9 | `cwd`, `env`, `sh`, `bash`, `cmd`, `cmd.exe` |
| langjs | `scan/internal/langjs/deserialization.go:84` `jsDeserializationFacts` | 9 | `node-serialize`, `unserialize`, `funcster`, `deepDeserialize`, `js-yaml`, `load` |
| langjs | `scan/internal/langjs/next_pages.go:79` `serverJSX` | 9 | `page_metadata`, `dangerouslySetInnerHTML`, `srcDoc`, `href`, `src`, `action` |
| langjs | `scan/internal/langjs/deserialization.go:170` `jsYAMLDeserialization` | 8 | `safe`, `js-yaml`, `CORE_SCHEMA`, `JSON_SCHEMA`, `FAILSAFE_SCHEMA`, `DEFAULT_FULL_SCHEMA` |
| langjs | 85 more sites | 241 | |
| langpy | `scan/internal/langpy/command.go:21` `pythonCommandOps` | 30 | `os.system`, `os.popen`, `cmd`, `subprocess.run`, `subprocess.Popen`, `subprocess.call` |
| langpy | `scan/internal/langpy/deserialization.go:188` `deserializationYAML` | 16 | `unsafe_load`, `unsafe_load_all`, `full_load`, `full_load_all`, `load`, `load_all` |
| langpy | `scan/internal/langpy/frameworks.go:18` `frameworkCall` (mixed site) | 16 | `sqlite3.connect`, `psycopg2.connect`, `flask.redirect`, `flask.send_file`, `flask.send_from_directory`, `django.http.HttpResponse` |
| langpy | `scan/internal/langpy/http_clients.go:247` `pyNetworkClients` | 16 | `ftplib.FTP`, `ftplib.FTP_TLS`, `smtplib.SMTP`, `smtplib.SMTP_SSL`, `smtplib.LMTP`, `poplib.POP3` |
| langpy | `scan/internal/langpy/path.go:44` `pyDirectoryOps` | 14 | `os.listdir`, `os.scandir`, `os.walk`, `top`, `os.mkdir`, `os.makedirs` |
| langpy | `scan/internal/langpy/path.go:151` `pathOperation` | 14 | `io.open`, `os.remove`, `os.unlink`, `flask.send_file`, `flask.send_from_directory`, `starlette.responses.FileResponse` |
| langpy | `scan/internal/langpy/code_redirect.go:69` `pythonRedirects` | 10 | `flask.redirect`, `django.shortcuts.redirect`, `django.http.HttpResponseRedirect`, `redirect_to`, `django.http.HttpResponsePermanentRedirect`, `starlette.responses.RedirectResponse` |
| langpy | `scan/internal/langpy/command.go:300` `commandCall` | 10 | `subprocess.Popen`, `cwd`, `env`, `sh`, `bash`, `cmd` |
| langpy | `scan/internal/langpy/http_clients.go:23` `clientMethods` | 10 | `post`, `put`, `patch`, `head`, `options`, `fetch` |
| langpy | `scan/internal/langpy/path.go:37` `pyArchiveOpens` | 10 | `tarfile.open`, `tarfile.TarFile`, `tarfile.TarFile.open`, `bz2.open`, `filename`, `bz2.BZ2File` |
| langpy | `scan/internal/langpy/summary_witness.go:278` `nativeCall` (mixed site) | 10 | `eval`, `os.system`, `os.popen`, `os.execl`, `os.execv` |
| langpy | `scan/internal/langpy/calls.go:94` `call` (mixed site) | 9 | `cursor`, `fetchone`, `fetchall`, `logging.log`, `logging.getLogger`, `threading.Thread` |
| langpy | 26 more sites | 81 | |
| langphp | `scan/internal/langphp/calls.go:105` `callValues` (mixed site) | 21 | `mysqli_query`, `mysqli_prepare`, `file_get_contents`, `fopen`, `unlink`, `eval` |
| langphp | `scan/internal/langphp/doctrine_sql.go:174` `doctrineORMCall` | 21 | `doctrine_registry`, `getmanager`, `getentitymanager`, `createquerybuilder`, `doctrine_manager`, `getconnection` |
| langphp | `scan/internal/langphp/call_methods.go:56` `methodCall` | 18 | `real_query`, `multi_query`, `prepare`, `mysqli`, `pdo`, `bindParam` |
| langphp | `scan/internal/langphp/named_operations.go:150` `phpNamedWords` | 15 | `post`, `put`, `patch`, `head`, `fetch`, `download` |
| langphp | `scan/internal/langphp/summary_witness.go:305` `phpWitnessBuiltin` | 13 | `system`, `shell_exec`, `passthru`, `htmlspecialchars`, `htmlentities`, `mysqli_query` |
| langphp | `scan/internal/langphp/exposure.go:37` `diagnosticCall` | 12 | `phpinfo`, `debug_print_backtrace`, `var_dump`, `debug_zval_refcount`, `print_r`, `var_export` |
| langphp | `scan/internal/langphp/summary_witness.go:287` `phpWitnessSinkFamily` | 12 | `system`, `shell_exec`, `passthru`, `mysqli_query`, `mysqli_real_query`, `mysqli_multi_query` |
| langphp | `scan/internal/langphp/doctrine_sql.go:283` `doctrineBuilderText` | 11 | `where`, `andwhere`, `orwhere`, `having`, `andhaving`, `orhaving` |
| langphp | `scan/internal/langphp/doctrine_sql.go:122` `doctrineDBALCall` | 8 | `doctrine_connection`, `prepare`, `doctrine_statement`, `bindparam`, `bindvalue`, `executequery` |
| langphp | `scan/internal/langphp/named_operations.go:411` `namedLog` | 8 | `debug`, `info`, `notice`, `warn`, `critical`, `alert` |
| langphp | `scan/internal/langphp/doctrine_sql.go:114` `doctrineDBALFetch` | 7 | `fetchone`, `fetchassociative`, `fetchnumeric`, `fetchallassociative`, `fetchallnumeric`, `fetchfirstcolumn` |
| langphp | `scan/internal/langphp/exposure.go:105` `internalStateArgument` | 7 | `_SERVER`, `_ENV`, `GLOBALS`, `getenv`, `get_defined_vars`, `ini_get_all` |
| langphp | 47 more sites | 142 | |
| langjava | `scan/internal/langjava/logging.go:57` `recordLog` | 8 | `info`, `warn`, `debug`, `trace`, `fine`, `severe` |
| langjava | `scan/internal/langjava/invocation.go:393` `unboundOperations` | 5 | `headForHeaders`, `fromXML`, `compileInline`, `eval`, `sendRedirect` |
| langjava | `scan/internal/langjava/invocation.go:251` `recordOperation` | 4 | `fromXML`, `compileInline`, `eval`, `sendRedirect` |
| langjava | `scan/internal/langjava/code.go:18` `scriptBinding` | 2 | `javax.script.ScriptEngine`, `ScriptEngine.eval` |
| langjava | `scan/internal/langjava/command.go:214` `commandInterpreter` | 2 | `sh`, `bash` |
| langjava | `scan/internal/langjava/redirect.go:51` `recordRedirect` | 2 | `sendRedirect`, `Redirect` |
| langjava | `scan/internal/langjava/command.go:120` `commandBinding` | 1 | `getRuntime` |
| langjava | `scan/internal/langjava/invocation.go:335` `nestedCall` | 1 | `readString` |
| langjava | `scan/internal/langjava/logging.go:15` `loggerFactory` | 1 | `getLogger` |
| langjava | `scan/internal/langjava/outbound.go:68` `recordOutbound` | 1 | `headForHeaders` |
| langjava | `scan/internal/langjava/path.go:17` `recordPath` | 1 | `readString` |
| parse | `scan/internal/parse/xss_claims.go:96` `AssembleXSSClaims` | 1 | `innerHTML` |
| parse | `scan/internal/parse/xss_claims.go:130` `navigationSink` | 1 | `location.href` |

### RENDER

A call renders a template: which argument is the template, and which is the data. Kind in the proposal: `render`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/xss_template_flow.go:121` `templateCall` | 14 | `readFile`, `readFileSync`, `String`, `fs`, `node:fs`, `fs/promises` |
| langjs | `scan/internal/langjs/code_redirect.go:477` `jsTemplateEngines` | 10 | `ejs`, `render`, `compile`, `handlebars`, `pug`, `nunjucks` |
| langjs | `scan/internal/langjs/xss_templates.go:446` `verifiedTemplateEngine` | 7 | `engine`, `ejs`, `ejs-locals`, `__express`, `renderFile`, `hbs` |
| langjs | `scan/internal/langjs/template_tags.go:60` `readTemplate` | 5 | `ejs`, `hbs`, `handlebars`, `pug`, `jade` |
| langjs | `scan/internal/langjs/path_render.go:68` `pathRenderCall` | 3 | `render`, `hbs`, `engine` |
| langjs | `scan/internal/langjs/xss_templates.go:134` `staticPath` | 2 | `node:path`, `__dirname` |
| langjs | `scan/internal/langjs/xss_templates.go:295` `renderFields` | 2 | `pug`, `jade` |
| langjs | `scan/internal/langjs/code_redirect.go:495` `templateEngineCall` | 1 | `lodash.template` |
| langjs | `scan/internal/langjs/page_calls.go:55` `pageCall` | 1 | `render` |
| langjs | `scan/internal/langjs/page_templates.go:254` `walkReplacedRender` | 1 | `render` |
| langjs | 6 more sites | 6 | |
| langpy | `scan/internal/langpy/frameworks.go:28` `frameworkCall` (mixed site) | 6 | `flask.render_template`, `flask.render_template_string`, `jinja2.Environment`, `jinja2.sandbox.SandboxedEnvironment`, `jinja2.Template` |
| langpy | `scan/internal/langpy/code_redirect.go:31` `interpreterOperation` | 5 | `jinja2.Template`, `jinja2.environment.Template`, `flask.render_template_string`, `mako.template.Template`, `compile` |
| langpy | `scan/internal/langpy/calls.go:18` `call` (mixed site) | 4 | `flask.render_template`, `from_string`, `get_template`, `render` |
| langpy | `scan/internal/langpy/html_responses.go:97` `jinjaFileTemplate` | 4 | `jinja2.Environment`, `True`, `False`, `jinja2.FileSystemLoader` |
| langpy | `scan/internal/langpy/values.go:604` `madeObject` | 4 | `logging.getLogger`, `jinja2.Environment`, `jinja2.environment.Environment`, `jinja2.sandbox.SandboxedEnvironment` |
| langpy | `scan/internal/langpy/templates.go:304` `rendererUnknown` | 3 | `jinja_env`, `jinja_options`, `select_jinja_autoescape` |
| langphp | `scan/internal/langphp/symfony_controller.go:210` `symfonyControllerCall` (mixed site) | 3 | `render`, `renderView`, `renderBlock` |
| langphp | `scan/internal/langphp/calls.go:312` `callValues` (mixed site) | 2 | `template_from_string`, `twig_template_from_string` |
| langjava | `scan/internal/langjava/template.go:8` `templateBinding` | 2 | `com.github.jknack.handlebars.Handlebars`, `Handlebars.compileInline` |

### WRITES

What a function or a filter of a template writes. Kind in the proposal: `writes`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langphp | `scan/internal/langphp/twig_functions.go:32` `apply` | 36 | `escape`, `nl2br`, `spaceless`, `upper`, `lower`, `capitalize` |
| langphp | `scan/internal/langphp/twig_write.go:115` `callWrite` (mixed site) | 31 | `filter date`, `filter length`, `function path`, `function asset`, `function encore_entry_script_tags`, `function encore_entry_link_tags` |

### TRUSTED

A value that an escaping output does not escape. Kind in the proposal: `trusted_markup`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/xss_angular.go:197` `trustBypassContext` | 5 | `bypassSecurityTrustHtml`, `bypassSecurityTrustScript`, `bypassSecurityTrustStyle`, `bypassSecurityTrustUrl`, `bypassSecurityTrustResourceUrl` |
| langjs | `scan/internal/langjs/xss_client_calls.go:69` `clientCall` (mixed site) | 5 | `bypassSecurityTrustHtml`, `bypassSecurityTrustScript`, `bypassSecurityTrustUrl`, `bypassSecurityTrustResourceUrl`, `bypassSecurityTrustStyle` |
| langjs | `scan/internal/langjs/xss_protection.go:260` `handlebarsSafeString` | 3 | `SafeString`, `handlebars`, `hbs` |
| langpy | `scan/internal/langpy/calls.go:304` `pyTrustedHTMLName` | 4 | `Markup`, `mark_safe`, `SafeString`, `SafeText` |
| langpy | `scan/internal/langpy/frameworks.go:64` `frameworkCall` (mixed site) | 4 | `markupsafe.Markup`, `django.utils.safestring.mark_safe`, `django.utils.safestring.SafeString`, `django.template.defaultfilters.safe` |
| langpy | `scan/internal/langpy/templates.go:242` `templateOutputs` (mixed site) | 1 | `safe` |
| langphp | `scan/internal/langphp/twig_functions.go:322` `readOptions` | 4 | `is_safe`, `needs_environment`, `needs_context`, `needs_charset` |
| langphp | `scan/internal/langphp/twig_write.go:99` `callWrite` (mixed site) | 1 | `filter raw` |

### ESCAPE

A call that escapes or sanitizes for a place of use. Kind in the proposal: `encodes`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/code_stored_links.go:211` `htmlSanitizerCall` | 2 | `sanitize-html`, `replace` |
| langjs | `scan/internal/langjs/js_summary_witness.go:341` `nativeCall` (mixed site) | 2 | `encodeURI`, `encodeURIComponent` |
| langjs | `scan/internal/langjs/prisma_sql_literal_escape.go:196` `isQuoteDoubling` | 2 | `replace`, `replaceAll` |
| langjs | `scan/internal/langjs/xss_protection.go:195` `verifiedOutputProtection` | 2 | `marked`, `parse` |
| langjs | `scan/internal/langjs/xss_protection.go:294` `replacementMode` | 2 | `replace`, `replaceAll` |
| langjs | `scan/internal/langjs/xss_protection.go:443` `jsonStringifyCall` | 2 | `JSON.stringify`, `JSON` |
| langjs | `scan/internal/langjs/xss_protection.go:450` `scriptAngleEscape` | 2 | `u003c`, `x3c` |
| langjs | `scan/internal/langjs/xss_versions.go:15` `sanitizerAdvisories` | 2 | `marked`, `sanitize-html` |
| langjs | `scan/internal/langjs/next_practice.go:433` `practiceClientRequest` | 1 | `encodeURIComponent` |
| langpy | `scan/internal/langpy/frameworks.go:50` `frameworkCall` (mixed site) | 2 | `markupsafe.escape`, `html.escape` |
| langpy | `scan/internal/langpy/templates.go:246` `templateOutputs` (mixed site) | 2 | `escape`, `forceescape` |
| langpy | `scan/internal/langpy/path.go:259` `verifiedSanitizers` | 1 | `werkzeug.utils.secure_filename` |
| langphp | `scan/internal/langphp/calls.go:140` `callValues` (mixed site) | 10 | `htmlspecialchars`, `htmlentities`, `urlencode`, `strip_tags`, `escapeshellarg`, `basename` |
| langphp | `scan/internal/langphp/twig_write.go:105` `callWrite` (mixed site) | 2 | `filter e`, `filter escape` |

### NOCONTENT

A result that cannot carry the text of the request. Kind in the proposal: `independent`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/call_effects.go:16` `jsIndependentResults` | 56 | `module:os`, `hostname`, `release`, `platform`, `arch`, `cpus` |
| langjs | `scan/internal/langjs/crypto_transfer.go:15` `nativeHashHex` | 8 | `hex`, `utf8`, `crypto`, `node:crypto`, `createHash`, `md5` |
| langjs | `scan/internal/langjs/document_operand_checks.go:181` `conversionCallees` | 6 | `String`, `Number`, `Boolean`, `parseInt`, `parseFloat`, `JSON.stringify` |
| langjs | `scan/internal/langjs/helper_flow.go:344` `contentNeutral` | 6 | `length`, `indexOf`, `lastIndexOf`, `includes`, `startsWith`, `endsWith` |
| langjs | `scan/internal/langjs/code_constraints.go:36` `codeOperandConstraint` | 5 | `Number`, `parseInt`, `parseFloat`, `JSON.stringify`, `json_literal` |
| langjs | `scan/internal/langjs/document_operand_values.go:122` `convertedTo` | 5 | `Number`, `parseInt`, `parseFloat`, `Boolean`, `String` |
| langjs | `scan/internal/langjs/js_summary_witness.go:341` `nativeCall` (mixed site) | 4 | `Number`, `Boolean`, `parseInt`, `parseFloat` |
| langjs | `scan/internal/langjs/query_evidence.go:27` `refineQueryEvidence` | 4 | `scope_apollo_resolver`, `scope_grpc_unary`, `scope_express_direct`, `Number` |
| langjs | `scan/internal/langjs/express_access.go:485` `randomGenerators` | 3 | `randomBytes`, `randomUUID`, `randomInt` |
| langjs | `scan/internal/langjs/log_content.go:21` `visiblyHarmless` | 3 | `Boolean`, `String`, `JSON.stringify` |
| langjs | 8 more sites | 16 | |
| langpy | `scan/internal/langpy/log_content.go:92` `harmless` | 8 | `__name__`, `__file__`, `range`, `len`, `isinstance`, `str` |
| langpy | `scan/internal/langpy/calls.go:214` `call` (mixed site) | 1 | `len` |
| langpy | `scan/internal/langpy/summary_witness.go:278` `nativeCall` (mixed site) | 1 | `len` |
| langphp | `scan/internal/langphp/calls.go:189` `callValues` (mixed site) | 27 | `intval`, `floatval`, `is_numeric`, `ctype_digit`, `md5`, `hash_hmac` |
| langphp | `scan/internal/langphp/log_content.go:35` `visiblyHarmless` | 22 | `PHP_EOL`, `PHP_VERSION`, `__LINE__`, `__FILE__`, `__DIR__`, `__FUNCTION__` |
| langphp | `scan/internal/langphp/sql_facts.go:14` `phpPlainCalls` | 9 | `mysqli_real_escape_string`, `md5`, `stripslashes`, `trim`, `intval`, `isset` |
| langphp | `scan/internal/langphp/deserialization_guards.go:128` `phpPresenceOnly` | 8 | `isset`, `empty`, `is_null`, `is_string`, `is_array`, `is_scalar` |
| langphp | `scan/internal/langphp/sql_facts.go:174` `operandValue` | 3 | `intval`, `mysqli_real_escape_string`, `md5` |

### KEEPS

A result that keeps the content of an argument. Kind in the proposal: `carries`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/deserialization.go:334` `jsDeserializationTransfer` | 13 | `Buffer.from`, `String`, `atob`, `decodeURIComponent`, `decodeURI`, `unescape` |
| langjs | `scan/internal/langjs/log_classes.go:183` `contentPreservingCall` | 12 | `String`, `JSON.stringify`, `JSON`, `toString`, `trim`, `trimStart` |
| langjs | `scan/internal/langjs/configured_logging.go:135` `configuredContentCall` | 9 | `String`, `JSON.stringify`, `bold`, `dim`, `italic`, `underline` |
| langjs | `scan/internal/langjs/configured_logging.go:101` `configurationProjection` | 7 | `length`, `hostname`, `port`, `href`, `username`, `pathname` |
| langjs | `scan/internal/langjs/query_evidence.go:150` `nativeStringOperation` | 5 | `Number`, `String`, `substr`, `replace`, `trim` |
| langjs | `scan/internal/langjs/path_modeled.go:11` `pathModuleOps` | 4 | `basename`, `dirname`, `extname`, `isAbsolute` |
| langjs | `scan/internal/langjs/js_summary_witness.go:341` `nativeCall` (mixed site) | 3 | `String`, `decodeURI`, `decodeURIComponent` |
| langjs | `scan/internal/langjs/path_modeled.go:81` `nodeDecodeCall` | 3 | `decodeURIComponent`, `decodeURI`, `unescape` |
| langjs | `scan/internal/langjs/pollution.go:254` `pollutionJSONParse` | 3 | `JSON`, `parse`, `JSON.parse` |
| langjs | `scan/internal/langjs/redirect_normalization.go:186` `bindOperand` | 3 | `decodeURIComponent`, `decodeURI`, `unescape` |
| langjs | 8 more sites | 11 | |
| langpy | `scan/internal/langpy/path.go:25` `pyModeledPathCalls` | 21 | `os.path.join`, `os.path.abspath`, `os.path.normpath`, `os.path.realpath`, `os.path.basename`, `os.path.dirname` |
| langpy | `scan/internal/langpy/general_entries.go:104` `textMethods` | 13 | `replace`, `translate`, `removeprefix`, `removesuffix`, `lstrip`, `rstrip` |
| langpy | `scan/internal/langpy/wsgi_tables.go:124` `wsgiPassThrough` | 10 | `str`, `sorted`, `reversed`, `iter`, `next`, `dict` |
| langpy | `scan/internal/langpy/calls.go:56` `call` (mixed site) | 9 | `urllib.parse.urlparse`, `urllib.parse.urlsplit`, `str`, `format`, `strip`, `lower` |
| langpy | `scan/internal/langpy/deserialization.go:301` `isDeserializationTransfer` | 9 | `io.BytesIO`, `io.StringIO`, `base64.b64decode`, `base64.urlsafe_b64decode`, `base64.b32decode`, `base64.b16decode` |
| langpy | `scan/internal/langpy/path.go:32` `pyPathMethods` | 7 | `joinpath`, `absolute`, `with_name`, `with_suffix`, `expanduser`, `relative_to` |
| langpy | `scan/internal/langpy/summary_witness.go:278` `nativeCall` (mixed site) | 6 | `str`, `format`, `strip`, `lower`, `upper`, `replace` |
| langpy | `scan/internal/langpy/decode.go:10` `pyDecodeCalls` | 5 | `urllib.parse.unquote`, `urllib.parse.unquote_plus`, `urllib.parse.unquote_to_bytes`, `urllib.parse.parse_qs`, `urllib.parse.parse_qsl` |
| langpy | `scan/internal/langpy/path_claims.go:117` `modeledPathGap` | 5 | `flask.Flask`, `os.path`, `posixpath`, `pathlib`, `urllib.parse` |
| langpy | `scan/internal/langpy/command.go:591` `supportedCommandGap` | 4 | `urllib.parse.parse_qs`, `urllib.parse.parse_qsl`, `readline`, `encode` |
| langpy | 6 more sites | 10 | |
| langphp | `scan/internal/langphp/calls.go:151` `callValues` (mixed site) | 26 | `explode`, `sprintf`, `implode`, `strtolower`, `trim`, `str_replace` |
| langphp | `scan/internal/langphp/deserialization.go:167` `phpDeserializationTransfer` | 9 | `base64_decode`, `urldecode`, `rawurldecode`, `hex2bin`, `gzuncompress`, `gzinflate` |
| langphp | `scan/internal/langphp/sql_text_record.go:109` `sqlTextCall` | 5 | `sprintf`, `vsprintf`, `implode`, `bindParam`, `bindValue` |
| langphp | `scan/internal/langphp/sql_text_pieces.go:172` `sqlTextSyntax` | 3 | `sprintf`, `vsprintf`, `implode` |
| langphp | `scan/internal/langphp/command.go:250` `literalRemovals` | 1 | `array_keys` |
| langphp | `scan/internal/langphp/sql_text_follow.go:266` `sqlTextList` | 1 | `append` |
| parse | `scan/internal/parse/path_claims.go:49` `pathTransformKinds` | 20 | `basename`, `dirname`, `extname`, `realpathSync`, `decodeURIComponent`, `decodeURI` |
| parse | `scan/internal/parse/path_claims.go:60` `pathOperationNames` | 5 | `basename`, `dirname`, `extname`, `abspath`, `normpath` |
| parse | `scan/internal/parse/path_claims.go:62` `pathReceivers` | 3 | `posixpath`, `ntpath`, `fs` |

### GUARD

A check, a call that ends the request, or a root that a framework enforces. Kind in the proposal: `stops`, `contains` and checks.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/outbound_nonenforcing_checks.go:19` `urlCheckCallMethods` | 8 | `test`, `startsWith`, `endsWith`, `includes`, `indexOf`, `toLowerCase` |
| langjs | `scan/internal/langjs/deserialization.go:363` `jsDeserializationGuard` | 5 | `crypto`, `node:crypto`, `createHmac`, `timingSafeEqual`, `createHash` |
| langjs | `scan/internal/langjs/next_pages.go:65` `nextNavigationExit` | 5 | `next/navigation`, `permanentRedirect`, `notFound`, `forbidden`, `unauthorized` |
| langjs | `scan/internal/langjs/redirect_guards.go:116` `interpreterGuards` | 5 | `test`, `includes`, `startsWith`, `endsWith`, `has` |
| langjs | `scan/internal/langjs/redirect_normalization.go:231` `callAtom` | 5 | `test`, `startsWith`, `https`, `includes`, `indexOf` |
| langjs | `scan/internal/langjs/redirect_guards.go:47` `redirectRestrictionEvidence` | 4 | `includes`, `indexOf`, `startsWith`, `https` |
| langjs | `scan/internal/langjs/zod_validation.go:25` `zodParseMethods` | 4 | `safeParse`, `safeParseAsync`, `parse`, `parseAsync` |
| langjs | `scan/internal/langjs/pollution_membership.go:37` `pollutionMembershipGuard` | 3 | `has`, `Set`, `includes` |
| langjs | `scan/internal/langjs/ssrf_scheme_tests.go:51` `urlSchemeOnlyTests` | 3 | `test`, `startsWith`, `https` |
| langjs | `scan/internal/langjs/express_contracts.go:104` `inputPredicateEvidence` | 2 | `validator`, `isEmail` |
| langjs | 20 more sites | 25 | |
| langpy | `scan/internal/langpy/deserialization.go:337` `deserializationGuard` | 7 | `hmac.compare_digest`, `hmac.new`, `hmac.digest`, `django.core.signing.loads`, `django.core.signing.unsign`, `itsdangerous.loads` |
| langpy | `scan/internal/langpy/validation.go:27` `formPolicies` | 6 | `flask.render_template`, `email`, `minlength`, `maxlength`, `min`, `max` |
| langpy | `scan/internal/langpy/validation.go:129` `validationClaim` | 6 | `email`, `minlength`, `maxlength`, `min`, `max`, `source-field-policy` |
| langpy | `scan/internal/langpy/deserialization.go:354` `itsdangerousControl` | 4 | `loads`, `unsign`, `itsdangerous.Signer`, `itsdangerous.TimestampSigner` |
| langpy | `scan/internal/langpy/guard_lang.go:50` `pythonExitCalls` | 4 | `flask.abort`, `werkzeug.exceptions.abort`, `sys.exit`, `fastapi.HTTPException` |
| langpy | `scan/internal/langpy/path_guards.go:355` `pythonPathGuards` | 4 | `flask.abort`, `werkzeug.exceptions.abort`, `sys.exit`, `fastapi.HTTPException` |
| langpy | `scan/internal/langpy/regex_values.go:21` `regexMatch` | 3 | `re.match`, `re.fullmatch`, `re.search` |
| langpy | `scan/internal/langpy/path.go:336` `pathCall` | 1 | `flask.send_from_directory` |
| langpy | `scan/internal/langpy/path_guards.go:55` `pyConstantCollection` | 1 | `frozenset` |
| langphp | `scan/internal/langphp/guards.go:305` `phpFilterPredicate` | 7 | `filter_var`, `FILTER_VALIDATE_URL`, `FILTER_VALIDATE_EMAIL`, `FILTER_VALIDATE_INT`, `FILTER_VALIDATE_IP`, `FILTER_VALIDATE_BOOLEAN` |
| langphp | `scan/internal/langphp/deserialization_guards.go:182` `phpDeserializationGuard` | 5 | `hash_hmac`, `hash_equals`, `sodium_crypto_auth_verify`, `md5`, `crc32` |
| langphp | `scan/internal/langphp/authorization_guards.go:177` `addressGuard` | 3 | `in_array`, `str_starts_with`, `preg_match` |
| langphp | `scan/internal/langphp/guards.go:63` `impliedProtections` | 3 | `is_numeric`, `ctype_digit`, `in_array` |
| langphp | `scan/internal/langphp/calls.go:344` `callValues` (mixed site) | 2 | `die`, `exit` |
| langphp | `scan/internal/langphp/mass_assignment.go:59` `keyGuardCall` | 2 | `array_intersect_key`, `array_flip` |
| langphp | `scan/internal/langphp/mass_assignment.go:402` `keyConditionGuards` | 2 | `in_array`, `property_exists` |
| langphp | `scan/internal/langphp/symfony_controller.go:242` `symfonyControllerCall` (mixed site) | 2 | `createNotFoundException`, `createAccessDeniedException` |
| langphp | `scan/internal/langphp/authorization_guards.go:608` `authzExits` | 1 | `die` |
| langphp | `scan/internal/langphp/branch_responses.go:148` `phpExitCall` | 1 | `die` |
| langphp | 1 more sites | 1 | |
| parse | `scan/internal/parse/path_guard_classify.go:282` `evalAtomicGuard` | 3 | `is_relative_to`, `isAbsolute`, `isabs` |

### ROOT

A value that is decided before a request arrives. Kind in the proposal: `settled`.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/path_modeled.go:126` `constantPathValue` | 6 | `__dirname`, `__filename`, `path.sep`, `import.meta.dirname`, `import.meta.filename`, `process.cwd` |
| langjs | `scan/internal/langjs/path_modeled.go:293` `coreModuleReference` | 4 | `process`, `process.cwd`, `promises`, `sep` |
| langjs | `scan/internal/langjs/configured_logging.go:36` `configurationRead` | 1 | `config` |
| langjs | `scan/internal/langjs/exposure.go:237` `mentionsNodeEnv` | 1 | `process.env.NODE_ENV` |
| langjs | `scan/internal/langjs/outbound_ssrf.go:154` `environmentRead` | 1 | `process.env` |
| langjs | `scan/internal/langjs/upload_served_directories.go:98` `resolveDirectory` | 1 | `__dirname` |
| langpy | `scan/internal/langpy/path_guards.go:189` `pyConstantPath` | 7 | `stem`, `suffix`, `sep`, `os.sep`, `__file__`, `config` |
| langpy | `scan/internal/langpy/redirect_start.go:105` `ownAddress` | 5 | `base_url`, `url_root`, `host_url`, `str`, `build_absolute_uri` |
| langpy | `scan/internal/langpy/calls.go:51` `call` (mixed site) | 2 | `os.getenv`, `os.environ.get` |
| langpy | `scan/internal/langpy/html_responses.go:144` `moduleRelativePath` | 2 | `Path`, `pathlib.Path` |
| langphp | `scan/internal/langphp/input_facts.go:77` `phpServerDetermined` | 13 | `SCRIPT_NAME`, `SCRIPT_FILENAME`, `DOCUMENT_ROOT`, `CONTEXT_DOCUMENT_ROOT`, `SERVER_ADDR`, `SERVER_PORT` |
| langphp | `scan/internal/langphp/configured_logging.go:23` `phpConfigurationCall` | 5 | `getenv`, `parse_url`, `PHP_URL_HOST`, `hash_hmac`, `mysqli_connect` |
| langphp | `scan/internal/langphp/modules.go:514` `constant` | 2 | `__DIR__`, `__FILE__` |
| langphp | `scan/internal/langphp/symfony_controller.go:229` `symfonyControllerCall` (mixed site) | 1 | `getParameter` |

### SOURCE

An expression that is a request value. Kind in the proposal: not proposed.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/web_request.go:285` `webValue` | 15 | `pageSearch`, `formDataPromise`, `searchParams`, `formData`, `getAll`, `has` |
| langjs | `scan/internal/langjs/web_request.go:72` `webRecv` | 14 | `validated.data`, `request.nextUrl`, `request.headers`, `request.cookies`, `nexturl.searchParams`, `url.searchParams` |
| langjs | `scan/internal/langjs/web_request.go:206` `webMember` | 14 | `nextUrl`, `nexturl`, `searchParams`, `pathname`, `href`, `search` |
| langjs | 32 more sites | 100 | |
| langpy | `scan/internal/langpy/values.go:457` `project` | 19 | `flask.request`, `files`, `META`, `_params`, `forms`, `remote_addr` |
| langpy | `scan/internal/langpy/input_adapters.go:72` `parameters` | 10 | `cls`, `UploadFile`, `fastapi.UploadFile`, `starlette.datastructures.UploadFile`, `files`, `django` |
| langpy | `scan/internal/langpy/input_facts.go:80` `pythonInputOrigin` | 7 | `_params`, `META`, `files`, `session`, `environ`, `QUERY_STRING` |
| langpy | 15 more sites | 35 | |
| langphp | `scan/internal/langphp/symfony_request.go:32` `requestCall` | 31 | `getPayload`, `toArray`, `getContent`, `getUri`, `getRequestUri`, `getPathInfo` |
| langphp | `scan/internal/langphp/authorization_guards.go:289` `addressKey` | 9 | `REMOTE_ADDR`, `HTTP_X_FORWARDED_FOR`, `HTTP_CLIENT_IP`, `HTTP_X_REAL_IP`, `HTTP_FORWARDED`, `X_FORWARDED_FOR` |
| langphp | `scan/internal/langphp/input_facts.go:21` `superscriptOrigin` | 7 | `_GET`, `_POST`, `_REQUEST`, `_COOKIE`, `_FILES`, `_SERVER` |
| langphp | 26 more sites | 65 | |
| langjava | `scan/internal/langjava/http.go:200` `requestField` | 4 | `RequestParam`, `QueryValue`, `RequestHeader`, `Header` |

### ENTRY

Routes, registrations and objects of a framework. Kind in the proposal: not proposed.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/react_flow.go:227` `reactCall` | 28 | `react-redux`, `useSelector`, `useStore`, `fetch`, `useSearchParams`, `useParams` |
| langjs | `scan/internal/langjs/node_http_controls.go:71` `nodeHTTPControls` | 23 | `validate`, `onRequest`, `preParsing`, `preValidation`, `preHandler`, `ext` |
| langjs | `scan/internal/langjs/routes.go:21` `methods` | 13 | `post`, `put`, `PUT`, `patch`, `PATCH`, `DELETE` |
| langjs | 54 more sites | 120 | |
| langpy | `scan/internal/langpy/dynamic_values.go:465` `libraryCall` | 22 | `falcon.API`, `falcon.App`, `falcon.asgi.App`, `flask.Flask`, `flask.Blueprint`, `fastapi.FastAPI` |
| langpy | `scan/internal/langpy/entry_adapters.go:96` `adapterCall` | 17 | `aiohttp.web.get`, `aiohttp.web.post`, `post`, `aiohttp`, `django.urls.re_path`, `django.conf.urls.url` |
| langpy | `scan/internal/langpy/routes.go:158` `routeEntries` | 12 | `add_url_rule`, `post`, `put`, `patch`, `options`, `head` |
| langpy | 12 more sites | 38 | |
| langphp | `scan/internal/langphp/function_refs.go:49` `phpInvokeMethods` | 3 | `__invoke`, `handle`, `process` |
| langphp | `scan/internal/langphp/symfony_route_source.go:39` `symfonyClassRoutes` | 2 | `__invoke`, `annotation_route` |
| langphp | `scan/internal/langphp/general_routes.go:580` `phpRouteName` | 1 | `addroute` |
| langphp | 3 more sites | 3 | |
| langjava | `scan/internal/langjava/http.go:46` `httpHandler` | 11 | `GetMapping`, `Get`, `PostMapping`, `Post`, `PutMapping`, `Put` |
| langjava | `scan/internal/langjava/http.go:109` `readController` | 1 | `RequestMapping` |

### CONFIG

Middleware, access rules, cookies and settings. Kind in the proposal: not proposed.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/middleware_context.go:229` `transportMiddleware` | 9 | `body-parser`, `cookie-parser`, `compression`, `morgan`, `cors`, `helmet` |
| langjs | `scan/internal/langjs/next_practice.go:283` `practiceClientModule` | 9 | `next`, `react`, `localStorage.setItem`, `sessionStorage.setItem`, `window.localStorage.setItem`, `window.sessionStorage.setItem` |
| langjs | `scan/internal/langjs/next_practice.go:317` `serverOnlyReason` | 8 | `fs`, `node:fs`, `fs/promises`, `child_process`, `node:child_process`, `PrismaClient` |
| langjs | 32 more sites | 83 | |
| langphp | `scan/internal/langphp/address_trust.go:96` `readServer` | 5 | `remoteipheader`, `remoteiptrustedproxy`, `real_ip_header`, `set_real_ip_from`, `remoteip` |
| langphp | `scan/internal/langphp/configuration_deploy.go:254` `emitIni` | 5 | `php.ini`, `display_errors`, `session.cookie_httponly`, `session.cookie_secure`, `allow_url_include` |
| langphp | `scan/internal/langphp/symfony_access.go:172` `readAccessRules` | 5 | `ips`, `port`, `allow_if`, `requires_channel`, `request_matcher` |
| langphp | 26 more sites | 48 | |

### MODEL

Finders, writes and associations of a data model. Kind in the proposal: not proposed.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/xss_storage.go:128` `modelCallValue` | 12 | `find`, `findOne`, `findByPk`, `findById`, `findAll`, `populate` |
| langjs | `scan/internal/langjs/xss_storage.go:355` `prismaModelCall` | 8 | `findMany`, `findUnique`, `findFirst`, `findUniqueOrThrow`, `findFirstOrThrow`, `upsert` |
| langjs | `scan/internal/langjs/mass_assignment.go:246` `massCall` | 6 | `Object`, `assign`, `build`, `bulkCreate`, `findByIdAndUpdate`, `updateOne` |
| langjs | 48 more sites | 87 | |
| langphp | `scan/internal/langphp/doctrine_storage.go:271` `doctrineFinder` | 7 | `findall`, `findby`, `find`, `findoneby`, `count`, `doctrine\orm\entitymanagerinterface` |
| langphp | `scan/internal/langphp/mass_assignment.go:119` `massAssignmentCall` | 7 | `setValue`, `getProperty`, `handleRequest`, `submit`, `deserialize`, `denormalize` |
| langphp | `scan/internal/langphp/authorization_guards.go:476` `storedGetter` | 5 | `getid`, `getuser`, `getowner`, `getclientip`, `getclientips` |
| langphp | 12 more sites | 29 | |

### LANG

Callbacks, builtin objects and module names of the language itself. Kind in the proposal: not proposed.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/function_uses.go:64` `languageCallbacks` | 20 | `map`, `forEach`, `some`, `every`, `reduceRight`, `find` |
| langjs | `scan/internal/langjs/callable_summary_scan.go:274` `summaryBuiltinConstants` | 10 | `Math`, `JSON`, `Number`, `String`, `Boolean`, `Array` |
| langjs | `scan/internal/langjs/node_builtins.go:32` `nodeCompletion` | 10 | `timers`, `setTimeout`, `setInterval`, `setImmediate`, `fs`, `fs/promises` |
| langjs | 58 more sites | 123 | |
| langpy | `scan/internal/langpy/function_uses.go:340` `languageCallbacks` | 21 | `map`, `sorted`, `min`, `max`, `iter`, `isinstance` |
| langpy | `scan/internal/langpy/dynamic_mutations.go:88` `indexStaticMutations` | 10 | `len`, `str`, `append`, `extend`, `insert`, `pop` |
| langpy | `scan/internal/langpy/general_routes.go:515` `languageModules` | 10 | `shutil`, `pathlib`, `posixpath`, `glob`, `subprocess`, `re` |
| langpy | 46 more sites | 127 | |
| langphp | `scan/internal/langphp/function_uses.go:171` `phpLanguageCallback` | 9 | `array_map`, `array_filter`, `array_walk`, `array_walk_recursive`, `array_reduce`, `array_find` |
| langphp | `scan/internal/langphp/deserialization.go:205` `phpHasDeserializationHook` | 8 | `__wakeup`, `__unserialize`, `__destruct`, `__toString`, `__call`, `__get` |
| langphp | `scan/internal/langphp/twig_template.go:112` `tag` | 6 | `autoescape`, `endautoescape`, `macro`, `apply`, `spaceless`, `verbatim` |
| langphp | 14 more sites | 23 | |
| langjava | `scan/internal/langjava/value_uses.go:94` `inheritedObjectMethod` | 8 | `equals`, `finalize`, `getClass`, `hashCode`, `notify`, `notifyAll` |

### STD

Words of a public standard or names of project files. Kind in the proposal: not proposed.

| Reader | Site | Names | First names |
| --- | --- | ---: | --- |
| langjs | `scan/internal/langjs/mass_assignment.go:25` `securityNameHints` | 16 | `isadmin`, `issuperuser`, `superuser`, `isstaff`, `permissions`, `privileges` |
| langjs | `scan/internal/langjs/grpc_proto.go:186` `read` | 12 | `service`, `returns`, `int32`, `int64`, `uint32`, `uint64` |
| langjs | `scan/internal/langjs/document_operand_facts.go:138` `expressionPositions` | 7 | `aggregate`, `pipeline`, `$lookup`, `$unionWith`, `$facet`, `$literal` |
| langjs | 25 more sites | 73 | |
| langpy | `scan/internal/langpy/wsgi_tables.go:129` `wsgiStandardNames` | 17 | `start_response`, `PATH_INFO`, `QUERY_STRING`, `REQUEST_METHOD`, `SCRIPT_NAME`, `CONTENT_TYPE` |
| langpy | `scan/internal/langpy/regex_values.go:14` `pythonRegexFlags` | 10 | `re.I`, `re.IGNORECASE`, `re.X`, `re.VERBOSE`, `re.A`, `re.ASCII` |
| langpy | `scan/internal/langpy/wsgi_walk.go:409` `pathMethod` | 9 | `startswith`, `strip`, `lstrip`, `rsplit`, `partition`, `rpartition` |
| langpy | 19 more sites | 40 | |
| langphp | `scan/internal/langphp/security_fields.go:24` `securityNameHints` | 16 | `isadmin`, `issuperuser`, `superuser`, `isstaff`, `permissions`, `privileges` |
| langphp | `scan/internal/langphp/twig.go:343` `twigURLProtection` | 12 | `area`, `img`, `video`, `audio`, `track`, `button` |
| langphp | `scan/internal/langphp/function_danger.go:221` `phpStatementWord` | 7 | `select`, `insert`, `replace`, `merge`, `alter`, `drop` |
| langphp | 13 more sites | 38 | |
| parse | `scan/internal/parse/sql_text.go:148` `sqlProse` | 24 | `AN`, `THE`, `YOUR`, `YOU`, `THIS`, `THAT` |
| parse | `scan/internal/parse/html_placement.go:306` `closeTag` | 9 | `svg`, `select`, `textarea`, `xmp`, `iframe`, `noembed` |
| parse | `scan/internal/parse/html_context.go:33` `attributeContext` | 6 | `on`, `srcdoc`, `href`, `src`, `action`, `formaction` |
| parse | 4 more sites | 5 | |

## Every place that can credit from a name of unread code

This section was added on 2026-12-27 for the fourth version of the proposal. It is the
source of the list "known exceptions, not yet proven" in the proposed standard
`declared-facts.md`
([proposed wording](../proposals/unread-code-facts-implementation.md#new-zazzstandardsdeclared-factsmd)).
A place is here when it holds the name of a function, a class or a method that the scanner does
not read, and uses that name so that a record can move toward Protected. **No place here is
checked against its library, and many prove no origin of the name.**

The places were read on `stage` at `3fe716b27`. The Twig files were read on the branch of the
draft [#788](https://github.com/zazzcode/zazzles/pull/788) at `31f505985`. The counts of names are those of the inventory, at `f726a044b`.

**How the list was made, and how it was made sure.**

1. **From the names to the places.** The inventory took every quoted name of outside code in the
   four readers and in `parse`: 984 places. All 150 places of the six crediting kinds are in the
   first table, and all 293 places of the four groups about frameworks are in the third. Each
   of these 443 places was looked up again by its file and its name: all exist.
2. **From the code to the places.** A script took every top-level declaration of `langjs`,
   `langpy`, `langphp`, `langjava`, `parse`, `analysispacks` and `judge`: 6,538. It kept those
   whose text has a word that states a credit: `encoded`, `sanitized`, `non_content`, `numeric`
   and the other protection words of the PHP and Python readers, the words of the JavaScript
   XSS modes, and a constant `analysis.PathGuard…`, `analysis.Guard…`, `analysis.Key…` or
   `analysis.CommandValue…`. That gave 135 declarations. 17 were in the first table already, 38
   are places of the inventory under another kind, and 80 are no place of the inventory. The
   lines with the word were read in each of the 118. Most only pass a credit on, compare it or
   apply a policy. The second table has those that credit by a name or by what a framework does.
   This way does not see a place that keeps the place of a later field without one of the
   words: the fourth way found such places.
3. **From the protection catalog to the places.** Each of the 33 protection forms in
   `scan/internal/analysispacks/protection_forms*.go` names its recognizer. Each recognizer was
   looked up. Those that were in neither table before are in the second table.
4. **From the files of the draft #788 to the places.** The draft adds or changes twelve files
   under `scan/` that are no test, at `31f505985`: `sql.go`, `symfony_controller.go`,
   `symfony_project.go`, `twig.go`, `twig_expr.go`, `twig_functions.go`, `twig_given.go`,
   `twig_layout.go`, `twig_template.go`, `twig_write.go` and `xss.go` in
   `scan/internal/langphp`, and `scan/internal/parse/html_placement.go`. In every function or
   table that the draft adds or changes there, each comparison with a name, each `case` and
   each list of names was read. That found four places that the first three ways had missed,
   and they are in the second table: `phpTextFunctions`, `text`, the rule for the variable
   `app` in `value`, and `twigLoopValues`. `phpTextFunctions` was missed because it is one
   string of 41 names that is split at run time, in a file that is newer than the inventory,
   and it writes none of the searched words. The rule for included templates of `31f505985`
   adds no name.
5. **Java.** No place of the Java reader was found by any way.

**What this does not make sure.**

- The second way finds only places that write one of the words. Of the 140 functions of the
  first table, 123 write none of them: they answer with a boolean, or a table is read elsewhere.
  So a place that credits without a quoted name and without one of the words is not found. The
  JavaScript reader is the most likely to have one.
- The third table is not sorted place by place. Most of its places only add a record or an
  input. Some credit: an access rule, a typed input, a typed field. All are listed, so that the
  list has no gap.
- The kind in the first table is the reading of the inventory, by file and function.
- A place that is found later belongs on the list in the change that finds it.

**What is not on the list, and why.** The meaning of syntax that a reader parses is not unread
code: a cast such as `(int) $x`, a comparison, a type that the language enforces. `castValue`
and `binaryValues` in `scan/internal/langphp/flow.go` and `evalNative` in
`scan/internal/langpy/values.go` credit in that way. The words of a grammar and of public
standards are not on it either. The contract of the dangerous call itself, such as a bound
parameter, is the first point of "how far to trace" and not an exception to the fourth.

### Places with names of the crediting kinds

The 150 places of the inventory whose kind can move a record toward Protected. The last column
says what the [implementation plan](../proposals/unread-code-facts-implementation.md#the-slices)
does with the place. "Stays" means that the place is no kind of the table and stays in the
reader for good. "No slice yet" means that its names can become rows, and no slice of the plan
does that.

**JavaScript and TypeScript, in `scan/internal/langjs`:** 81 places, 289 occurrences.

| File and function or table | What it credits | Occurrences | First names | What happens to it |
| --- | --- | ---: | --- | --- |
| `call_effects.go` `jsIndependentResults` | A result without content | 56 | `module:os`, `hostname`, `release`, `platform`, `arch` | Stays: no kind says "reads no request source of its own" |
| `code_constraints.go` `codeOperandConstraint` | A result without content | 5 | `Number`, `parseInt`, `parseFloat`, `JSON.stringify`, `json_literal` | No slice yet |
| `code_stored_links.go` `htmlSanitizerCall` | An encoder or a sanitizer | 2 | `sanitize-html`, `replace` | No slice yet |
| `command_claims.go` `jsRegexCall` | A check | 1 | `test` | Stays: what a check accepts is not a kind |
| `configured_logging.go` `configurationRead` | A settled value | 1 | `config` | No slice yet |
| `configured_logging.go` `configurationProjection` | A result that carries an argument | 7 | `length`, `hostname`, `port`, `href`, `username` | No slice yet |
| `configured_logging.go` `boundURL` | A result that carries an argument | 2 | `node:url`, `URL` | No slice yet |
| `configured_logging.go` `configuredContentCall` | A result that carries an argument | 9 | `String`, `JSON.stringify`, `bold`, `dim`, `italic` | No slice yet |
| `crypto_transfer.go` `nativeHashHex` | A result without content | 8 | `hex`, `utf8`, `crypto`, `node:crypto`, `createHash` | No slice yet |
| `deserialization.go` `jsDeserializationTransfer` | A result that carries an argument | 13 | `Buffer.from`, `String`, `atob`, `decodeURIComponent`, `decodeURI` | No slice yet |
| `deserialization.go` `jsDeserializationGuard` | A check | 5 | `crypto`, `node:crypto`, `createHmac`, `timingSafeEqual`, `createHash` | Stays: what a check accepts is not a kind |
| `document_operand_checks.go` `conversionCallees` | A result without content | 6 | `String`, `Number`, `Boolean`, `parseInt`, `parseFloat` | Stays: no kind says "the result is no object" |
| `document_operand_shapes.go` `prunedEntries` | A result that carries an argument | 1 | `Object.fromEntries` | No slice yet |
| `document_operand_shapes.go` `helperKeyFacts` | A result that carries an argument | 1 | `JSON.parse` | No slice yet |
| `document_operand_values.go` `convertedTo` | A result without content | 5 | `Number`, `parseInt`, `parseFloat`, `Boolean`, `String` | No slice yet |
| `exposure.go` `mentionsNodeEnv` | A settled value | 1 | `process.env.NODE_ENV` | No slice yet |
| `express_access.go` `inlineRandom` | A result without content | 2 | `Math`, `random` | No slice yet |
| `express_access.go` `randomGenerators` | A result without content | 3 | `randomBytes`, `randomUUID`, `randomInt` | No slice yet |
| `express_contracts.go` `inputPredicateEvidence` | A check | 2 | `validator`, `isEmail` | Stays: what a check accepts is not a kind |
| `guard_lang.go` `nodeProcessExit` | A call that stops | 1 | `process` | No slice yet. It is of the kind `stops` |
| `helper_flow.go` `contentNeutral` | A result without content | 6 | `length`, `indexOf`, `lastIndexOf`, `includes`, `startsWith` | No slice yet |
| `helper_resolution.go` `inputHelperGaps` | A result without content | 2 | `Number`, `String` | No slice yet |
| `js_summary_witness.go` `nativeCall` | An encoder or a sanitizer | 2 | `encodeURI`, `encodeURIComponent` | Slice 5 |
| `js_summary_witness.go` `nativeCall` | A result without content | 4 | `Number`, `Boolean`, `parseInt`, `parseFloat` | Slice 5 |
| `js_summary_witness.go` `nativeCall` | A result that carries an argument | 3 | `String`, `decodeURI`, `decodeURIComponent` | Slice 5 |
| `log_classes.go` `nonContentNode` | A result without content | 2 | `length`, `Boolean` | No slice yet |
| `log_classes.go` `contentPreservingCall` | A result that carries an argument | 12 | `String`, `JSON.stringify`, `JSON`, `toString`, `trim` | No slice yet |
| `log_content.go` `visiblyHarmless` | A result without content | 3 | `Boolean`, `String`, `JSON.stringify` | No slice yet |
| `next_pages.go` `nextNavigationExit` | A call that stops | 5 | `next/navigation`, `permanentRedirect`, `notFound`, `forbidden`, `unauthorized` | No slice yet. It is of the kind `stops` |
| `next_practice.go` `practiceClientRequest` | An encoder or a sanitizer | 1 | `encodeURIComponent` | No slice yet |
| `node_input_facts.go` `nativeSinkInputType` | A result without content | 2 | `Number`, `String` | No slice yet |
| `outbound_nonenforcing_checks.go` `urlCheckCallMethods` | A check | 8 | `test`, `startsWith`, `endsWith`, `includes`, `indexOf` | Stays: what a check accepts is not a kind |
| `outbound_ssrf.go` `environmentRead` | A settled value | 1 | `process.env` | No slice yet |
| `path_component.go` `excludesSlash` | A check | 1 | `includes` | Stays: what a check accepts is not a kind |
| `path_component_reducer.go` `componentPureExpression` | A result without content | 3 | `includes`, `indexOf`, `lastIndexOf` | No slice yet |
| `path_guards.go` `nonContainingTest` | A check | 1 | `success` | Stays: what a check accepts is not a kind |
| `path_modeled.go` `pathModuleOps` | A result that carries an argument | 4 | `basename`, `dirname`, `extname`, `isAbsolute` | No slice yet |
| `path_modeled.go` `nodeDecodeCall` | A result that carries an argument | 3 | `decodeURIComponent`, `decodeURI`, `unescape` | No slice yet |
| `path_modeled.go` `nodeRealpathCall` | A result that carries an argument | 1 | `realpathSync` | No slice yet |
| `path_modeled.go` `constantPathValue` | A settled value | 6 | `__dirname`, `__filename`, `path.sep`, `import.meta.dirname`, `import.meta.filename` | Slice 5 |
| `path_modeled.go` `constantCollection` | A check | 1 | `Set` | Stays: what a check accepts is not a kind |
| `path_modeled.go` `coreModuleReference` | A settled value | 4 | `process`, `process.cwd`, `promises`, `sep` | Slice 5 |
| `pglite_storage.go` `jsonRoundTrip` | A result that carries an argument | 2 | `JSON.parse`, `JSON` | No slice yet |
| `pollution.go` `pollutionJSONParse` | A result that carries an argument | 3 | `JSON`, `parse`, `JSON.parse` | No slice yet |
| `pollution_guard.go` `pollutionContainsTests` | A check | 1 | `includes` | Stays: what a check accepts is not a kind |
| `pollution_guard.go` `pollutionKeyPredicate` | A check | 2 | `Object.hasOwn`, `Object.prototype.hasOwnProperty.call` | Stays: what a check accepts is not a kind |
| `pollution_guard.go` `pollutionOwnMethod` | A check | 1 | `hasOwnProperty` | Stays: what a check accepts is not a kind |
| `pollution_lodash.go` `pollutionNullTarget` | A check | 2 | `Object.create`, `Object` | Stays: what a check accepts is not a kind |
| `pollution_map_guard.go` `pollutionNewMap` | A check | 1 | `Map` | Stays: what a check accepts is not a kind |
| `pollution_map_guard.go` `pollutionMapMethodsStable` | A check | 1 | `has` | Stays: what a check accepts is not a kind |
| `pollution_map_guard.go` `pollutionMapAllocation` | A check | 1 | `has` | Stays: what a check accepts is not a kind |
| `pollution_membership.go` `pollutionMembershipGuard` | A check | 3 | `has`, `Set`, `includes` | Stays: what a check accepts is not a kind |
| `prisma_sql_literal_escape.go` `isQuoteDoubling` | An encoder or a sanitizer | 2 | `replace`, `replaceAll` | No slice yet |
| `query_constraints.go` `numericQueryValue` | A result without content | 1 | `Number` | No slice yet |
| `query_evidence.go` `refineQueryEvidence` | A result without content | 4 | `scope_apollo_resolver`, `scope_grpc_unary`, `scope_express_direct`, `Number` | No slice yet |
| `query_evidence.go` `nativeStringOperation` | A result that carries an argument | 5 | `Number`, `String`, `substr`, `replace`, `trim` | No slice yet |
| `query_shape.go` `noteInputTouch` | A result without content | 3 | `String`, `Number`, `trunc` | No slice yet |
| `redirect_fixed_origin.go` `fixedOriginDestination` | A check | 1 | `URL` | Stays: what a check accepts is not a kind |
| `redirect_guards.go` `redirectRestrictionEvidence` | A check | 4 | `includes`, `indexOf`, `startsWith`, `https` | Stays: what a check accepts is not a kind |
| `redirect_guards.go` `interpreterGuards` | A check | 5 | `test`, `includes`, `startsWith`, `endsWith`, `has` | Stays: what a check accepts is not a kind |
| `redirect_guards.go` `redirectHelperRestrictions` | A check | 2 | `includes`, `indexOf` | Stays: what a check accepts is not a kind |
| `redirect_normalization.go` `bindOperand` | A result that carries an argument | 3 | `decodeURIComponent`, `decodeURI`, `unescape` | No slice yet |
| `redirect_normalization.go` `callAtom` | A check | 5 | `test`, `startsWith`, `https`, `includes`, `indexOf` | Stays: what a check accepts is not a kind |
| `redirect_normalization.go` `originAtom` | A check | 2 | `hostname`, `URL` | Stays: what a check accepts is not a kind |
| `redirect_normalization.go` `fixedOriginOperand` | A check | 1 | `hostname` | Stays: what a check accepts is not a kind |
| `response_disclosure.go` `disclosureProperty` | A result without content | 1 | `length` | No slice yet |
| `ssrf_scheme_tests.go` `urlSchemeOnlyTests` | A check | 3 | `test`, `startsWith`, `https` | Stays: what a check accepts is not a kind |
| `upload_served_directories.go` `resolveDirectory` | A settled value | 1 | `__dirname` | No slice yet |
| `xss_protection.go` `verifiedOutputProtection` | An encoder or a sanitizer | 2 | `marked`, `parse` | Slice 5, for the symbols that pass the check |
| `xss_protection.go` `neutralStringCall` | A result that carries an argument | 2 | `toString`, `trim` | No slice yet |
| `xss_protection.go` `replacementMode` | An encoder or a sanitizer | 2 | `replace`, `replaceAll` | No slice yet |
| `xss_protection.go` `jsonStringifyCall` | An encoder or a sanitizer | 2 | `JSON.stringify`, `JSON` | No slice yet |
| `xss_protection.go` `scriptAngleEscape` | An encoder or a sanitizer | 2 | `u003c`, `x3c` | No slice yet |
| `xss_tokens.go` `noteTokenSigning` | A result that carries an argument | 1 | `jsonwebtoken` | No slice yet |
| `xss_tokens.go` `tokenClaimCall` | A result that carries an argument | 1 | `jwt-decode` | No slice yet |
| `xss_versions.go` `sanitizerAdvisories` | An encoder or a sanitizer | 2 | `marked`, `sanitize-html` | No slice yet |
| `zod_validation.go` `zodParseMethods` | A check | 4 | `safeParse`, `safeParseAsync`, `parse`, `parseAsync` | Stays: what a check accepts is not a kind |
| `zod_validation.go` `zodHelperSummary` | A check | 1 | `formData` | Stays: what a check accepts is not a kind |
| `zod_validation.go` `validationHelperCall` | A check | 2 | `http.body`, `formData` | Stays: what a check accepts is not a kind |
| `zod_validation.go` `directZodParse` | A check | 1 | `safeParse` | Stays: what a check accepts is not a kind |
| `zod_validation.go` `zodBuilt` | A check | 1 | `zod` | Stays: what a check accepts is not a kind |

**PHP, in `scan/internal/langphp`:** 30 places, 243 occurrences.

| File and function or table | What it credits | Occurrences | First names | What happens to it |
| --- | --- | ---: | --- | --- |
| `authorization_guards.go` `addressGuard` | A check | 3 | `in_array`, `str_starts_with`, `preg_match` | Stays: what a check accepts is not a kind |
| `authorization_guards.go` `authzExits` | A call that stops | 1 | `die` | No slice yet. It is of the kind `stops` |
| `branch_responses.go` `phpExitCall` | A call that stops | 1 | `die` | No slice yet. It is of the kind `stops` |
| `calls.go` `callValues` | An encoder or a sanitizer | 10 | `htmlspecialchars`, `htmlentities`, `urlencode`, `rawurlencode`, `strip_tags` | Slice 4: 6 of the 10 names become rows, 4 stay |
| `calls.go` `callValues` | A result without content | 27 | `intval`, `floatval`, `is_numeric`, `md5`, `count` | Slice 4: 23 of the 27 names become rows, 4 stay |
| `calls.go` `callValues` | A result that carries an argument | 26 | `explode`, `sprintf`, `implode`, `strtolower`, `trim` | No slice yet |
| `calls.go` `callValues` | A call that stops | 2 | `die`, `exit` | Stays: `die` and `exit` are syntax |
| `command.go` `literalRemovals` | A result that carries an argument | 1 | `array_keys` | No slice yet |
| `configured_logging.go` `phpConfigurationCall` | A settled value | 5 | `getenv`, `parse_url`, `PHP_URL_HOST`, `hash_hmac`, `mysqli_connect` | No slice yet |
| `control.go` `terminatingCall` | A call that stops | 1 | `die` | No slice yet. It is of the kind `stops` |
| `deserialization.go` `phpDeserializationTransfer` | A result that carries an argument | 9 | `base64_decode`, `urldecode`, `rawurldecode`, `hex2bin`, `gzuncompress` | No slice yet |
| `deserialization_guards.go` `phpPresenceOnly` | A result without content | 8 | `isset`, `empty`, `is_null`, `is_string`, `is_array` | No slice yet |
| `deserialization_guards.go` `phpDeserializationGuard` | A check | 5 | `hash_hmac`, `hash_equals`, `sodium_crypto_auth_verify`, `md5`, `crc32` | Stays: what a check accepts is not a kind |
| `guards.go` `impliedProtections` | A check | 3 | `is_numeric`, `ctype_digit`, `in_array` | Stays: a check. Slice 4 gives it the binding |
| `guards.go` `phpFilterPredicate` | A check | 7 | `filter_var`, `FILTER_VALIDATE_URL`, `FILTER_VALIDATE_EMAIL`, `FILTER_VALIDATE_INT`, `FILTER_VALIDATE_IP` | Stays: a check. Slice 4 gives it the binding |
| `input_facts.go` `phpServerDetermined` | A settled value | 13 | `SCRIPT_NAME`, `SCRIPT_FILENAME`, `DOCUMENT_ROOT`, `CONTEXT_DOCUMENT_ROOT`, `SERVER_ADDR` | No slice yet |
| `log_content.go` `visiblyHarmless` | A result without content | 22 | `PHP_EOL`, `PHP_VERSION`, `__LINE__`, `__FILE__`, `__DIR__` | No slice yet |
| `mass_assignment.go` `keyGuardCall` | A check | 2 | `array_intersect_key`, `array_flip` | Stays: what a check accepts is not a kind |
| `mass_assignment.go` `keyConditionGuards` | A check | 2 | `in_array`, `property_exists` | Stays: what a check accepts is not a kind |
| `modules.go` `constant` | A settled value | 2 | `__DIR__`, `__FILE__` | No slice yet |
| `sql_facts.go` `phpPlainCalls` | A result without content | 9 | `mysqli_real_escape_string`, `md5`, `stripslashes`, `trim`, `intval` | Slice 4, for the names that have a row |
| `sql_facts.go` `operandValue` | A result without content | 3 | `intval`, `mysqli_real_escape_string`, `md5` | Slice 4, for the names that have a row |
| `sql_text_follow.go` `sqlTextList` | A result that carries an argument | 1 | `append` | No slice yet |
| `sql_text_pieces.go` `sqlTextSyntax` | A result that carries an argument | 3 | `sprintf`, `vsprintf`, `implode` | No slice yet |
| `sql_text_record.go` `sqlTextCall` | A result that carries an argument | 5 | `sprintf`, `vsprintf`, `implode`, `bindParam`, `bindValue` | No slice yet |
| `symfony_controller.go` `symfonyControllerCall` | A call that stops | 2 | `createNotFoundException`, `createAccessDeniedException` | No slice yet. It is of the kind `stops` |
| `symfony_controller.go` `symfonyControllerCall` | A settled value | 1 | `getParameter` | No slice yet |
| `twig_functions.go` `apply` | What a call in a template writes | 36 | `nl2br`, `spaceless`, `upper`, `date`, `length` | No slice yet. It gives the value of a Twig filter or function, not what it writes |
| `twig_write.go` `callWrite` (draft #788) | What a call in a template writes | 31 | `filter date`, `filter length`, `function path`, `function asset`, `filter upper` | Slices 1 and 2 for seven names. Slice 3 for the two Encore names, which the draft #788 now keeps in `twigMarkupFunctions`. `path`, `url`, the function `date` and the 18 names that pass their arguments on: no slice yet |
| `twig_write.go` `callWrite` (draft #788) | An encoder or a sanitizer | 2 | `filter e`, `filter escape` | Stays: the language of Twig |

**Python, in `scan/internal/langpy`:** 35 places, 166 occurrences.

| File and function or table | What it credits | Occurrences | First names | What happens to it |
| --- | --- | ---: | --- | --- |
| `calls.go` `call` | A result without content | 1 | `len` | No slice yet |
| `calls.go` `call` | A result that carries an argument | 9 | `urllib.parse.urlparse`, `str`, `format`, `strip`, `lower` | No slice yet |
| `calls.go` `call` | A settled value | 2 | `os.getenv`, `os.environ.get` | No slice yet |
| `command.go` `supportedCommandGap` | A result that carries an argument | 4 | `urllib.parse.parse_qs`, `urllib.parse.parse_qsl`, `readline`, `encode` | No slice yet |
| `decode.go` `pyDecodeCalls` | A result that carries an argument | 5 | `urllib.parse.unquote`, `urllib.parse.unquote_plus`, `urllib.parse.unquote_to_bytes`, `urllib.parse.parse_qs`, `urllib.parse.parse_qsl` | No slice yet |
| `deserialization.go` `isDeserializationTransfer` | A result that carries an argument | 9 | `io.BytesIO`, `io.StringIO`, `base64.b64decode`, `base64.urlsafe_b64decode`, `base64.b32decode` | No slice yet |
| `deserialization.go` `deserializationGuard` | A check | 7 | `hmac.compare_digest`, `hmac.new`, `hmac.digest`, `django.core.signing.loads`, `django.core.signing.unsign` | Stays: what a check accepts is not a kind |
| `deserialization.go` `itsdangerousControl` | A check | 4 | `loads`, `unsign`, `itsdangerous.Signer`, `itsdangerous.TimestampSigner` | Stays: what a check accepts is not a kind |
| `frameworks.go` `frameworkCall` | An encoder or a sanitizer | 2 | `markupsafe.escape`, `html.escape` | No slice yet |
| `general_entries.go` `textMethods` | A result that carries an argument | 13 | `replace`, `translate`, `removeprefix`, `removesuffix`, `lstrip` | No slice yet |
| `guard_lang.go` `pythonExitCalls` | A call that stops | 4 | `flask.abort`, `werkzeug.exceptions.abort`, `sys.exit`, `fastapi.HTTPException` | Slice 6: 3 of the 4 names become rows of `stops`. `fastapi.HTTPException` stays and needs an issue |
| `html_responses.go` `moduleRelativePath` | A settled value | 2 | `Path`, `pathlib.Path` | No slice yet |
| `log_content.go` `harmless` | A result without content | 8 | `__name__`, `__file__`, `range`, `len`, `isinstance` | No slice yet |
| `path.go` `pyModeledPathCalls` | A result that carries an argument | 21 | `os.path.join`, `os.path.abspath`, `os.path.normpath`, `os.path.realpath`, `os.path.basename` | No slice yet |
| `path.go` `pyPathMethods` | A result that carries an argument | 7 | `joinpath`, `absolute`, `with_name`, `with_suffix`, `expanduser` | No slice yet |
| `path.go` `verifiedSanitizers` | An encoder or a sanitizer | 1 | `werkzeug.utils.secure_filename` | Slice 6, if its name fits a kind |
| `path.go` `pathCall` | A root that a framework enforces | 1 | `flask.send_from_directory` | Slice 6 |
| `path_claims.go` `modeledPathGap` | A result that carries an argument | 5 | `flask.Flask`, `os.path`, `posixpath`, `pathlib`, `urllib.parse` | No slice yet |
| `path_guards.go` `pyConstantCollection` | A check | 1 | `frozenset` | Stays: what a check accepts is not a kind |
| `path_guards.go` `pyConstantPath` | A settled value | 7 | `stem`, `suffix`, `sep`, `os.sep`, `__file__` | Slice 6, for the names that fit `settled` |
| `path_guards.go` `pythonPathGuards` | A check | 4 | `flask.abort`, `werkzeug.exceptions.abort`, `sys.exit`, `fastapi.HTTPException` | Stays: what a check accepts is not a kind |
| `redirect_start.go` `ownAddress` | A settled value | 5 | `base_url`, `url_root`, `host_url`, `str`, `build_absolute_uri` | No slice yet |
| `redirect_start.go` `pyKeepsOrigin` | A result that carries an argument | 1 | `fragment` | No slice yet |
| `regex_values.go` `regexMatch` | A check | 3 | `re.match`, `re.fullmatch`, `re.search` | Stays: what a check accepts is not a kind |
| `sql_text.go` `sqlBuilderCall` | A result that carries an argument | 1 | `format` | No slice yet |
| `sql_text.go` `sqlPieces` | A result that carries an argument | 1 | `format` | No slice yet |
| `sql_text_follow.go` `sqlListElements` | A result that carries an argument | 1 | `splat` | No slice yet |
| `sql_text_follow.go` `sqlListVariable` | A result that carries an argument | 3 | `add`, `extend`, `append` | No slice yet |
| `sql_text_follow.go` `sqlCollectListSteps` | A result that carries an argument | 3 | `append`, `extend`, `insert` | No slice yet |
| `summary_witness.go` `nativeCall` | A result without content | 1 | `len` | No slice yet |
| `summary_witness.go` `nativeCall` | A result that carries an argument | 6 | `str`, `format`, `strip`, `lower`, `upper` | No slice yet |
| `templates.go` `templateOutputs` | An encoder or a sanitizer | 2 | `escape`, `forceescape` | No slice yet |
| `validation.go` `formPolicies` | A check | 6 | `flask.render_template`, `email`, `minlength`, `maxlength`, `min` | Stays: what a check accepts is not a kind |
| `validation.go` `validationClaim` | A check | 6 | `email`, `minlength`, `maxlength`, `min`, `max` | Stays: what a check accepts is not a kind |
| `wsgi_tables.go` `wsgiPassThrough` | A result that carries an argument | 10 | `str`, `sorted`, `reversed`, `iter`, `next` | No slice yet |

**Shared code, in `scan/internal/parse`:** 4 places, 31 occurrences.

| File and function or table | What it credits | Occurrences | First names | What happens to it |
| --- | --- | ---: | --- | --- |
| `path_claims.go` `pathTransformKinds` | A result that carries an argument | 20 | `basename`, `dirname`, `extname`, `realpathSync`, `decodeURIComponent` | Slice 7 |
| `path_claims.go` `pathOperationNames` | A result that carries an argument | 5 | `basename`, `dirname`, `extname`, `abspath`, `normpath` | Slice 7 |
| `path_claims.go` `pathReceivers` | A result that carries an argument | 3 | `posixpath`, `ntpath`, `fs` | Slice 7 |
| `path_guard_classify.go` `evalAtomicGuard` | A check | 3 | `is_relative_to`, `isAbsolute`, `isabs` | Stays: what a check accepts is not a kind |

### Places that the check of the code added

These places credit by a name, or by what a framework or a template engine does, and are not
in the first table.

| Package, file and function or table | What it credits | Names | What happens to it |
| --- | --- | --- | --- |
| `analysispacks`, `php_effects.go` `PHPBuiltinContentEffect` | A result that carries an argument | `json_decode`, `base64_decode`, `base64_encode`, `addslashes`, `array_shift`, `strrpos` | Slice 4: 4 names become rows, 2 stay |
| `langphp`, `summary_witness.go` `phpWitnessBuiltin` | The names of PHP builtins again, for the witness of a helper. Whether each name credits there was not read | 13 occurrences | Slice 4, for the names that have a row |
| `langphp`, `symfony_request.go` `requestCall` | A typed read of a request value counts as a number or as a boolean | `getInt`, `getDigits`, `getBoolean` | Stays: an input of a framework |
| `langphp`, `symfony_entry.go` `symfonyParameter` with `symfonyDigitsRequirement` | A route parameter counts as a number when the route lets only digits through | The requirement of the route | Stays: an entry of a framework |
| `langphp`, `upload.go` `symfonyUploadMove` | The name argument of `move` counts as one path component | `move` | No slice yet |
| `langphp`, `doctrine_storage.go` `symfonyEntityDepth` | A stored field with a number type counts as a number | The column types of Doctrine | Stays: a data model of a framework |
| `langphp`, `twig_given.go` `phpTextFunctions` with `textFunction` (draft #788) | The result of a PHP builtin counts as text and never as a `Twig\Markup` object. So a value made with it is text, and the fields after it keep their place and their credit | 41 names, such as `md5`, `date`, `substr`, `strip_tags`, `sprintf`, `json_encode` | Stays: no kind says "the result is text and never an object". It asks `phpBuiltinEffectName` for the binding. The declared return types of the 41 were read by reflection on PHP 8.6.0: 26 give a string, 4 an integer, 7 a boolean, 1 an array, 1 a string or `false`, and `empty` and `isset` are syntax |
| `langphp`, `twig_given.go` `text` (draft #788) | A read of the request of Symfony counts as text | The request reads that `requestCall` records | Stays: an input of a framework |
| `langphp`, `twig_expr.go` `value` (draft #788) | A read of the request through the Twig variable `app` counts as text | `app`, with `request` and its bags | Stays: an input of a framework |
| `langphp`, `twig_write.go` `twigLoopValues` (draft #788) | The numbers and booleans of the Twig variable `loop` count as text without markup | `index`, `index0`, `revindex`, `revindex0`, `length`, `first`, `last` | Stays: the language of a template |
| `langphp`, `twig.go` `protection` (draft #788) and `twigURLProtection` | The escaping of a Twig output: autoescaping, and the filter `e` with its strategies | None | Stays: the language of a template |
| `langjs`, `path_guards.go` `attachImplicitGuards` with `sendRootOption` | A root that a framework enforces: `res.sendFile` with the option `root` | The Express send contract | Slice 6 |
| `langjs`, `path_archive.go` `archiveExtract`, used by `attachImplicitGuards` | An archive library that checks its entries itself, by its version | The assessment `fixed_version` | No slice yet |
| `langjs`, `xss_angular.go` `angularPathProtection` with `plainFrameworkInput` | The default sanitization of an Angular binding | None | Stays: the language of a template |
| `langjs`, `xss_protection.go` `xssPathProtection`, with the escaped tags of `template_tags.go` | The escaping output of EJS, Handlebars, Vue and React | None | Stays: the language of a template |
| `langjs`, `path_guards.go` `separatorStrippingReplace`, `path_component.go` `pathComponentProof`, `code_redirect.go` `fixedLiteralPrefixRedirect` | Three checks that the protection catalog names as recognizers | None | Stays: what a check accepts is not a kind |
| `langpy`, `input_adapters.go` `parameters` | A typed parameter of FastAPI, and a route converter `<int:…>`, count as a number | `int`, `float`, `bool` | Stays: an input of a framework |
| `langpy`, `html_responses.go` `jinjaFileTemplate` | Jinja autoescaping that the environment sets | `jinja2.Environment` | Stays: the language of a template |
| `parse`, `path_guard_classify.go` `ClassifyPathGuardAST` and `classifyPathGuardText` | The kind of a path check. `evalAtomicGuard` in the first table belongs to them | None | Stays: what a check accepts is not a kind |

### Places for the inputs, entries, access rules and data models of frameworks

The 293 places of the four groups that the proposal leaves as code. They are listed whole. A
place here can credit, for example by an access rule or by a typed input, and most only add.
All stay: they are outside the proposal.

**JavaScript and TypeScript, in `scan/internal/langjs`:** 178 places, 549 occurrences.

| File and function or table | Group | Occurrences | First names |
| --- | --- | ---: | --- |
| `account.go` `credentialSite` | A finder, a write or a field of a data model | 1 | `setDataValue` |
| `account.go` `mongooseSchemaField` | A finder, a write or a field of a data model | 2 | `mongoose`, `Schema` |
| `authorization.go` `sequelizeStaticWrites` | A finder, a write or a field of a data model | 2 | `destroy`, `decrement` |
| `authorization.go` `instanceWrites` | A finder, a write or a field of a data model | 2 | `destroy`, `save` |
| `authorization.go` `collectionWrites` | A finder, a write or a field of a data model | 1 | `remove` |
| `authorization.go` `authzSelectorOf` | A finder, a write or a field of a data model | 4 | `decrement`, `save`, `findByPk`, `findOne` |
| `authorization.go` `writtenValues` | A finder, a write or a field of a data model | 1 | `decrement` |
| `authorization_participation.go` `participationEvidence` | A finder, a write or a field of a data model | 4 | `$inc`, `$set`, `includes`, `push` |
| `authorization_participation.go` `participationList` | A finder, a write or a field of a data model | 1 | `findOne` |
| `authorization_reads.go` `sequelizeReads` | A finder, a write or a field of a data model | 3 | `findOne`, `findByPk`, `findAll` |
| `authorization_reads.go` `mongooseReads` | A finder, a write or a field of a data model | 2 | `findById`, `findOne` |
| `authorization_reads.go` `tokenClaimMembers` | A request input | 3 | `auth`, `user`, `oidc` |
| `authorization_reads.go` `authzReadOf` | A finder, a write or a field of a data model | 2 | `findByPk`, `findById` |
| `authorization_reads.go` `ownedModels` | A finder, a write or a field of a data model | 1 | `belongsTo` |
| `browser_events.go` `newBrowserEvents` | A request input | 1 | `addEventListener` |
| `browser_events.go` `browserEvent` | A request input | 5 | `window`, `document`, `click`, `change`, `submit` |
| `browser_events.go` `domReceiver` | A request input | 7 | `window`, `document`, `document.body`, `document.documentElement`, `document.querySelector` |
| `code_stored_links.go` `htmlOnlySetter` | A finder, a write or a field of a data model | 1 | `this.setDataValue` |
| `command_claims.go` `commandTransportMiddleware` | Middleware, an access rule, a cookie or a setting | 2 | `express-session`, `express-rate-limit` |
| `configuration.go` `configurationCandidates` | Middleware, an access rule, a cookie or a setting | 3 | `serve-index`, `express-session`, `cookie-session` |
| `directory_artifacts.go` `rotatingFileStream` | Middleware, an access rule, a cookie or a setting | 2 | `file-stream-rotator`, `getStream` |
| `enumeration.go` `enumerationFinders` | A finder, a write or a field of a data model | 4 | `findOne`, `findAll`, `findByPk`, `find` |
| `enumeration.go` `criteriaKeys` | A finder, a write or a field of a data model | 1 | `where` |
| `enumeration.go` `isLogin` | A finder, a write or a field of a data model | 1 | `where` |
| `exposure.go` `expressEnvSetting` | Middleware, an access rule, a cookie or a setting | 1 | `env` |
| `express_access.go` `authMiddlewareContracts` | Middleware, an access rule, a cookie or a setting | 6 | `express-jwt`, `expressjwt`, `passport`, `authenticate`, `express-openid-connect` |
| `express_access.go` `libraryCallEvidence` | Middleware, an access rule, a cookie or a setting | 1 | `express-jwt` |
| `express_contracts.go` `literalContractOptions` | Middleware, an access rule, a cookie or a setting | 6 | `secret`, `cookie`, `resave`, `saveUninitialized`, `rolling` |
| `express_contracts.go` `middlewareAdapterEvidence` | Middleware, an access rule, a cookie or a setting | 3 | `method-override`, `express-fileupload`, `express-session` |
| `express_generated_dispatch.go` `generatedStorageCall` | A finder, a write or a field of a data model | 3 | `findByPk`, `findOne`, `findAll` |
| `flow_calls.go` `call` | A finder, a write or a field of a data model | 1 | `this.setDataValue` |
| `flow_expressions.go` `evalNode` | A request input | 4 | `length`, `window.location`, `window.location.href`, `location.href` |
| `flow_expressions.go` `isRequestField` | A request input | 1 | `payload` |
| `framework_models.go` `sequelizeBinding` | A finder, a write or a field of a data model | 1 | `Sequelize` |
| `framework_models.go` `persistenceEvidence` | A finder, a write or a field of a data model | 1 | `finale-rest` |
| `general_routes.go` `readRouteShape` | A route, a registration or an object of a framework | 1 | `all` |
| `general_routes.go` `resultUsed` | A route, a registration or an object of a framework | 1 | `all` |
| `graphql_entries.go` `graphqlEntries` | A route, a registration or an object of a framework | 1 | `ApolloServer` |
| `graphql_entries.go` `graphqlServer` | A route, a registration or an object of a framework | 2 | `typeDefs`, `resolvers` |
| `graphql_entries.go` `graphqlFieldEntry` | A route, a registration or an object of a framework | 3 | `Query`, `Mutation`, `Subscription` |
| `graphql_entries.go` `graphqlBindingEscapes` | A route, a registration or an object of a framework | 1 | `ApolloServer` |
| `graphql_inputs.go` `graphqlInputs` | A request input | 1 | `info` |
| `grpc_entries.go` `grpcDescriptor` | A route, a registration or an object of a framework | 1 | `loadPackageDefinition` |
| `grpc_entries.go` `grpcEntries` | A route, a registration or an object of a framework | 2 | `addService`, `Server` |
| `grpc_entries.go` `grpcService` | A route, a registration or an object of a framework | 3 | `service`, `loadSync`, `keepCase` |
| `grpc_entries.go` `grpcBindingEscapes` | A route, a registration or an object of a framework | 5 | `addService`, `bindAsync`, `start`, `forceShutdown`, `tryShutdown` |
| `grpc_entries.go` `grpcVerifiedServiceCall` | A route, a registration or an object of a framework | 1 | `Server` |
| `grpc_inputs.go` `grpcInputs` | A request input | 1 | `metadata` |
| `guard_order.go` `registersOn` | A route, a registration or an object of a framework | 2 | `all`, `param` |
| `log_access.go` `requestContainers` | A request input | 4 | `payload`, `originalUrl`, `baseUrl`, `files` |
| `mass_assignment.go` `massNew` | A finder, a write or a field of a data model | 1 | `mongoose` |
| `mass_assignment.go` `massCall` | A finder, a write or a field of a data model | 6 | `Object`, `assign`, `build`, `bulkCreate`, `findByIdAndUpdate` |
| `mass_assignment.go` `instanceModel` | A finder, a write or a field of a data model | 4 | `findByPk`, `findOne`, `build`, `findById` |
| `middleware_context.go` `transportMiddleware` | Middleware, an access rule, a cookie or a setting | 9 | `body-parser`, `cookie-parser`, `compression`, `morgan`, `cors` |
| `middleware_summary.go` `headerOnlyMiddleware` | Middleware, an access rule, a cookie or a setting | 1 | `setHeader` |
| `mongoose_path_id.go` `mongoosePathIDFacts` | A finder, a write or a field of a data model | 2 | `mongoose-model-query-v2`, `findById` |
| `mongoose_path_id.go` `hasParamRegistration` | A route, a registration or an object of a framework | 1 | `param` |
| `mongoose_query_context.go` `mongooseQueryContext` | A finder, a write or a field of a data model | 1 | `mongoose` |
| `mongoose_query_context.go` `mongooseSchemaBehaviorGaps` | A finder, a write or a field of a data model | 2 | `mongoose`, `plugin` |
| `mongoose_query_context.go` `mongooseSchemaRegistration` | A finder, a write or a field of a data model | 2 | `mongoose`, `Schema` |
| `next_actions.go` `actionParameters` | A request input | 1 | `FormData` |
| `next_boundary.go` `prismaSchemaFields` | A finder, a write or a field of a data model | 1 | `sqlite` |
| `next_class_pages.go` `reactBase` | A route, a registration or an object of a framework | 1 | `react` |
| `next_class_pages.go` `renderPage` | A route, a registration or an object of a framework | 1 | `props` |
| `next_class_pages.go` `unreadThis` | A route, a registration or an object of a framework | 1 | `props` |
| `next_class_pages.go` `unreadMethods` | A route, a registration or an object of a framework | 2 | `render`, `getInitialProps` |
| `next_config.go` `nextConfig` | Middleware, an access rule, a cookie or a setting | 1 | `module.exports` |
| `next_config.go` `nextMiddlewareFor` | Middleware, an access rule, a cookie or a setting | 1 | `proxy` |
| `next_gssp.go` `pagesPageEntries` | A route, a registration or an object of a framework | 4 | `getStaticProps`, `getInitialProps`, `getServerSideProps`, `req` |
| `next_gssp.go` `serverReactState` | A route, a registration or an object of a framework | 2 | `useState`, `useOptimistic` |
| `next_pages.go` `nextPageEntries` | A route, a registration or an object of a framework | 1 | `generateMetadata` |
| `next_practice.go` `nextPractice` | Middleware, an access rule, a cookie or a setting | 1 | `layout` |
| `next_practice.go` `practiceSecurityHeaders` | Middleware, an access rule, a cookie or a setting | 2 | `content-security-policy`, `x-frame-options` |
| `next_practice.go` `practiceEnvFiles` | Middleware, an access rule, a cookie or a setting | 1 | `NEXT_PUBLIC_` |
| `next_practice.go` `practiceClientModule` | Middleware, an access rule, a cookie or a setting | 9 | `next`, `react`, `localStorage.setItem`, `sessionStorage.setItem`, `window.localStorage.setItem` |
| `next_practice.go` `serverOnlyReason` | Middleware, an access rule, a cookie or a setting | 8 | `fs`, `node:fs`, `fs/promises`, `child_process`, `node:child_process` |
| `next_practice.go` `practiceRouteModule` | Middleware, an access rule, a cookie or a setting | 1 | `NextResponse.json` |
| `next_practice.go` `practiceGatedRendering` | Middleware, an access rule, a cookie or a setting | 2 | `next/headers`, `cookie` |
| `next_practice.go` `browserDerived` | Middleware, an access rule, a cookie or a setting | 1 | `useParams` |
| `next_practice_authorization.go` `practiceClientAuthorization` | Middleware, an access rule, a cookie or a setting | 2 | `localStorage`, `jwtDecode` |
| `next_practice_cache.go` `practicePersonal` | Middleware, an access rule, a cookie or a setting | 3 | `next/headers`, `auth`, `getServerSession` |
| `next_practice_cache.go` `practiceCacheBoundaries` | Middleware, an access rule, a cookie or a setting | 5 | `dynamic`, `revalidate`, `fetch`, `next/cache`, `unstable_cache` |
| `next_practice_cache.go` `practiceContextKind` | Middleware, an access rule, a cookie or a setting | 3 | `next/headers`, `auth`, `getServerSession` |
| `next_practice_controls.go` `practiceMessageUnenforced` | Middleware, an access rule, a cookie or a setting | 1 | `https` |
| `next_practice_controls.go` `practiceServerRoleEnforced` | Middleware, an access rule, a cookie or a setting | 2 | `auth`, `getServerSession` |
| `next_practice_controls.go` `practiceRejectResponse` | Middleware, an access rule, a cookie or a setting | 4 | `Response.json`, `NextResponse.json`, `next/server`, `NextResponse` |
| `next_practice_controls.go` `practiceRoleIdentity` | Middleware, an access rule, a cookie or a setting | 2 | `next-auth:getServerSession`, `next-auth/next:getServerSession` |
| `next_practice_extended.go` `practiceModuleBoundaries` | Middleware, an access rule, a cookie or a setting | 4 | `postMessage`, `window.postMessage`, `addEventListener`, `window.addEventListener` |
| `next_practice_extended.go` `practiceSensitiveResponses` | Middleware, an access rule, a cookie or a setting | 1 | `server_action` |
| `next_practice_extended.go` `verifiedCookieWrite` | Middleware, an access rule, a cookie or a setting | 3 | `next/headers`, `next/server`, `NextResponse` |
| `next_practice_values.go` `practiceCookieOptions` | Middleware, an access rule, a cookie or a setting | 6 | `httpOnly`, `secure`, `sameSite`, `NODE_ENV`, `strict` |
| `next_practice_values.go` `practiceOptionValues` | Middleware, an access rule, a cookie or a setting | 3 | `httpOnly`, `secure`, `sameSite` |
| `next_project.go` `wireInputType` | A request input | 3 | `URLSearchParams`, `FormData`, `URL` |
| `next_project.go` `nextConfigNames` | Middleware, an access rule, a cookie or a setting | 5 | `next.config.ts`, `next.config.mjs`, `next.config.js`, `next.config.cjs`, `next.config.mts` |
| `next_project.go` `detectNextProjects` | A route, a registration or an object of a framework | 10 | `src/app`, `src/pages`, `middleware.ts`, `middleware.js`, `src/middleware.ts` |
| `next_project.go` `rootDeclaresNext` | A route, a registration or an object of a framework | 1 | `next` |
| `next_routes.go` `nextRoutePattern` | A route, a registration or an object of a framework | 2 | `parallel`, `intercept` |
| `next_stages.go` `pageLayoutStages` | A route, a registration or an object of a framework | 1 | `layout` |
| `node_http.go` `nodeRoute` | A route, a registration or an object of a framework | 1 | `hapi` |
| `node_http_controls.go` `nodeHTTPControls` | A route, a registration or an object of a framework | 23 | `validate`, `onRequest`, `preParsing`, `preValidation`, `preHandler` |
| `node_http_controls.go` `nodeStageOrder` | A route, a registration or an object of a framework | 4 | `onRequest`, `preParsing`, `preValidation`, `preHandler` |
| `node_input_facts.go` `hapiPayload` | A request input | 2 | `hapi`, `HEAD` |
| `node_input_facts.go` `nodeInputFacts` | A request input | 4 | `payload`, `files`, `originalUrl`, `baseUrl` |
| `node_input_facts.go` `nodeURLUploadOrigin` | A request input | 7 | `originalUrl`, `baseUrl`, `files`, `originalname`, `filename` |
| `node_input_facts.go` `namedHTTPParameter` | A request input | 1 | `hapi` |
| `node_input_facts.go` `nodeFieldAvailable` | A request input | 4 | `fastify`, `hapi`, `HEAD`, `payload` |
| `node_servers.go` `nodeFactory` | A route, a registration or an object of a framework | 2 | `fastify`, `hapi` |
| `node_servers.go` `importsNodeFramework` | A route, a registration or an object of a framework | 2 | `fastify`, `hapi` |
| `node_servers.go` `frameworkPackage` | A route, a registration or an object of a framework | 2 | `fastify`, `hapi` |
| `node_servers.go` `chainable` | A route, a registration or an object of a framework | 9 | `register`, `addHook`, `withTypeProvider`, `decorate`, `decorateRequest` |
| `node_servers.go` `changesHooks` | A route, a registration or an object of a framework | 7 | `addHook`, `ext`, `plugin`, `setValidatorCompiler`, `setSchemaController` |
| `node_servers.go` `serverCalls` | A route, a registration or an object of a framework | 3 | `register`, `fastify`, `all` |
| `node_servers.go` `strayHooks` | A route, a registration or an object of a framework | 2 | `addHook`, `ext` |
| `node_servers.go` `registerPlugin` | A route, a registration or an object of a framework | 4 | `hapi`, `plugin`, `skip-override`, `fastify` |
| `node_servers.go` `pluginWrapOf` | A route, a registration or an object of a framework | 2 | `fastify-plugin`, `encapsulate` |
| `node_servers.go` `pluginFunctions` | A route, a registration or an object of a framework | 2 | `plugin`, `register` |
| `node_servers.go` `pluginMembers` | A route, a registration or an object of a framework | 2 | `register`, `plugin` |
| `node_servers.go` `pluginPrefix` | A route, a registration or an object of a framework | 1 | `hapi` |
| `owner_reference.go` `ownerKeys` | A finder, a write or a field of a data model | 1 | `belongsTo` |
| `path_chain.go` `pathRequestParts` | A request input | 1 | `files` |
| `path_guards.go` `lookupPreconditions` | A finder, a write or a field of a data model | 1 | `where` |
| `pollution.go` `pollutionHTTPKeyCapacity` | A request input | 3 | `payload`, `originalUrl`, `baseUrl` |
| `query_evidence.go` `authenticationAdapter` | Middleware, an access rule, a cookie or a setting | 4 | `express-jwt`, `secret`, `algorithms`, `credentialsRequired` |
| `query_shape.go` `requestFieldNode` | A request input | 1 | `payload` |
| `react_flow.go` `reactClientModule` | A route, a registration or an object of a framework | 3 | `react`, `next/navigation`, `client-only` |
| `react_flow.go` `reactHook` | A route, a registration or an object of a framework | 1 | `react` |
| `react_flow.go` `nextNavigation` | A route, a registration or an object of a framework | 1 | `next/navigation` |
| `react_flow.go` `reactState` | A route, a registration or an object of a framework | 4 | `useState`, `useReducer`, `useTransition`, `useActionState` |
| `react_flow.go` `reactCall` | A route, a registration or an object of a framework | 28 | `react-redux`, `useSelector`, `useStore`, `fetch`, `useSearchParams` |
| `react_shared_sources.go` `zustandHook` | A route, a registration or an object of a framework | 3 | `zustand`, `zustand/traditional`, `createWithEqualityFn` |
| `resources.go` `generatedResources` | A route, a registration or an object of a framework | 2 | `finale-rest`, `epilogue` |
| `response_disclosure_credentials.go` `noteDisclosureVerifier` | A finder, a write or a field of a data model | 6 | `bcrypt`, `bcryptjs`, `compare`, `compareSync`, `otplib` |
| `response_disclosure_models.go` `sequelizeDisclosureRelations` | A finder, a write or a field of a data model | 4 | `belongsTo`, `hasOne`, `hasMany`, `belongsToMany` |
| `response_disclosure_models.go` `disclosureFinder` | A finder, a write or a field of a data model | 1 | `findByPk` |
| `response_disclosure_models.go` `sequelizeDisclosureRows` | A finder, a write or a field of a data model | 1 | `unscoped` |
| `response_disclosure_mongoose.go` `disclosureMongooseSchema` | A finder, a write or a field of a data model | 2 | `mongoose`, `Schema` |
| `response_disclosure_mongoose.go` `mongooseHidden` | A finder, a write or a field of a data model | 1 | `select` |
| `route_registration.go` `earlier` | A route, a registration or an object of a framework | 1 | `all` |
| `route_rows.go` `objectParts` | A route, a registration or an object of a framework | 2 | `options`, `config` |
| `router_mounts.go` `holdsRouters` | A route, a registration or an object of a framework | 1 | `all` |
| `router_mounts.go` `readMount` | A route, a registration or an object of a framework | 1 | `all` |
| `router_objects.go` `expressConstructor` | A route, a registration or an object of a framework | 1 | `Router` |
| `router_objects.go` `routeReceiver` | A route, a registration or an object of a framework | 1 | `all` |
| `router_places.go` `creditedMount` | A route, a registration or an object of a framework | 1 | `router_mount` |
| `routes.go` `methods` | A route, a registration or an object of a framework | 13 | `post`, `put`, `PUT`, `patch`, `PATCH` |
| `routes.go` `routesFromCall` | A route, a registration or an object of a framework | 3 | `USE`, `HEAD`, `OPTIONS` |
| `upload_multer.go` `recordUpload` | A request input | 1 | `disk` |
| `upload_multer.go` `multerDisk` | A request input | 2 | `originalname`, `mimetype` |
| `upload_multer_callbacks.go` `uploadClientFields` | A request input | 2 | `originalname`, `mimetype` |
| `upload_multer_callbacks.go` `storedName` | A request input | 3 | `mimetype`, `basename`, `originalname` |
| `upload_multer_callbacks.go` `clientName` | A request input | 1 | `originalname` |
| `web_request.go` `webKindOrigin` | A request input | 9 | `searchParams`, `http.headers`, `http.cookies`, `formData`, `http.body` |
| `web_request.go` `webRecv` | A request input | 14 | `validated.data`, `request.nextUrl`, `request.headers`, `request.cookies`, `nexturl.searchParams` |
| `web_request.go` `webMember` | A request input | 14 | `nextUrl`, `nexturl`, `searchParams`, `pathname`, `href` |
| `web_request.go` `webValue` | A request input | 15 | `pageSearch`, `formDataPromise`, `searchParams`, `formData`, `getAll` |
| `web_request.go` `webAwaitable` | A request input | 6 | `request.json`, `request.text`, `request.arrayBuffer`, `request.blob`, `request.bytes` |
| `xss_angular.go` `clientClass` | A route, a registration or an object of a framework | 1 | `inject` |
| `xss_angular_links.go` `linkAngularDialogs` | A route, a registration or an object of a framework | 1 | `MAT_DIALOG_DATA` |
| `xss_client_http.go` `clientHTTPValue` | A request input | 1 | `localhost` |
| `xss_client_http.go` `clientServiceCall` | A request input | 4 | `HttpClient`, `PUT`, `DELETE`, `PATCH` |
| `xss_client_http.go` `responseProjection` | A request input | 3 | `map`, `rxjs`, `rxjs/operators` |
| `xss_client_http.go` `ownAPIHelperCall` | A request input | 2 | `fetch`, `localhost` |
| `xss_client_values.go` `clientValue` | A request input | 10 | `window`, `document`, `window.location`, `window.name`, `document.URL` |
| `xss_client_values.go` `clientConstructor` | A request input | 2 | `URLSearchParams`, `Range` |
| `xss_model_semantics.go` `registerRESTResources` | A finder, a write or a field of a data model | 1 | `finale-rest` |
| `xss_model_semantics.go` `finaleCall` | A finder, a write or a field of a data model | 1 | `finale-rest` |
| `xss_sql_storage.go` `sqlJSDatabase` | A finder, a write or a field of a data model | 1 | `sql.js` |
| `xss_sql_storage.go` `sqlJSCall` | A finder, a write or a field of a data model | 1 | `prepare` |
| `xss_sql_storage.go` `sqlJSBinding` | A finder, a write or a field of a data model | 1 | `sql.js` |
| `xss_sql_storage.go` `sqlRead` | A finder, a write or a field of a data model | 1 | `sequelize.query` |
| `xss_sql_storage.go` `sequelizeTable` | A finder, a write or a field of a data model | 1 | `tableName` |
| `xss_sql_storage.go` `sqlCensus` | A finder, a write or a field of a data model | 1 | `Database` |
| `xss_storage.go` `storedProperty` | A finder, a write or a field of a data model | 2 | `length`, `dataValues` |
| `xss_storage.go` `xssConstructor` | A finder, a write or a field of a data model | 1 | `String` |
| `xss_storage.go` `modelCallValue` | A finder, a write or a field of a data model | 12 | `find`, `findOne`, `findByPk`, `findById`, `findAll` |
| `xss_storage.go` `recordStorageWrite` | A finder, a write or a field of a data model | 5 | `updateMany`, `createMany`, `upsert`, `save`, `updateOne` |
| `xss_storage.go` `modelIdentity` | A finder, a write or a field of a data model | 2 | `mongoose`, `Model` |
| `xss_storage.go` `prismaModelCall` | A finder, a write or a field of a data model | 8 | `findMany`, `findUnique`, `findFirst`, `findUniqueOrThrow`, `findFirstOrThrow` |

**PHP, in `scan/internal/langphp`:** 79 places, 232 occurrences.

| File and function or table | Group | Occurrences | First names |
| --- | --- | ---: | --- |
| `account_enumeration.go` `lookupCriteria` | A finder, a write or a field of a data model | 4 | `find`, `findoneby`, `findby`, `count` |
| `account_enumeration.go` `resultTest` | A finder, a write or a field of a data model | 3 | `count`, `mysqli_num_rows`, `empty_expression` |
| `account_plain.go` `plainRequestText` | A request input | 4 | `$_POST`, `$_GET`, `$_REQUEST`, `$_COOKIE` |
| `address_trust.go` `readServer` | Middleware, an access rule, a cookie or a setting | 5 | `remoteipheader`, `remoteiptrustedproxy`, `real_ip_header`, `set_real_ip_from`, `remoteip` |
| `authorization.go` `noteFinderSubject` | A finder, a write or a field of a data model | 1 | `findall` |
| `authorization_guards.go` `addressExpr` | A request input | 3 | `getclientip`, `getclientips`, `_SERVER` |
| `authorization_guards.go` `addressKey` | A request input | 9 | `REMOTE_ADDR`, `HTTP_X_FORWARDED_FOR`, `HTTP_CLIENT_IP`, `HTTP_X_REAL_IP`, `HTTP_FORWARDED` |
| `authorization_guards.go` `isRoleGuard` | Middleware, an access rule, a cookie or a setting | 2 | `ROLE_`, `IS_AUTHENTICATED` |
| `authorization_guards.go` `isAuthenticatedGuard` | Middleware, an access rule, a cookie or a setting | 1 | `getUser` |
| `authorization_guards.go` `mentionsGetUser` | Middleware, an access rule, a cookie or a setting | 1 | `getUser` |
| `authorization_guards.go` `phpMentionsSession` | A request input | 2 | `_SESSION`, `$_SESSION` |
| `authorization_guards.go` `identityChain` | A finder, a write or a field of a data model | 2 | `getid`, `getowner` |
| `authorization_guards.go` `storedGetter` | A finder, a write or a field of a data model | 5 | `getid`, `getuser`, `getowner`, `getclientip`, `getclientips` |
| `authorization_plain.go` `plainPartDeps` | A request input | 1 | `_SESSION` |
| `calls.go` `phpRequestBody` | A request input | 1 | `INPUT` |
| `configuration.go` `dockerFile` | Middleware, an access rule, a cookie or a setting | 1 | `Dockerfile` |
| `configuration.go` `falseLiteral` | Middleware, an access rule, a cookie or a setting | 1 | `off` |
| `configuration_cookies.go` `sourceCookies` | Middleware, an access rule, a cookie or a setting | 3 | `session_set_cookie_params`, `setcookie`, `setrawcookie` |
| `configuration_cookies.go` `cookieOptions` | Middleware, an access rule, a cookie or a setting | 2 | `secure`, `httponly` |
| `configuration_deploy.go` `emitListings` | Middleware, an access rule, a cookie or a setting | 3 | `Options`, `autoindex`, `on` |
| `configuration_deploy.go` `documentRoot` | Middleware, an access rule, a cookie or a setting | 1 | `DocumentRoot` |
| `configuration_deploy.go` `listingScope` | Middleware, an access rule, a cookie or a setting | 1 | `autoindex` |
| `configuration_deploy.go` `emitDebug` | Middleware, an access rule, a cookie or a setting | 3 | `APP_DEBUG`, `APP_ENV`, `dev` |
| `configuration_deploy.go` `emitIni` | Middleware, an access rule, a cookie or a setting | 5 | `php.ini`, `display_errors`, `session.cookie_httponly`, `session.cookie_secure`, `allow_url_include` |
| `configuration_deploy.go` `iniOn` | Middleware, an access rule, a cookie or a setting | 1 | `on` |
| `configuration_deploy.go` `requestIncludes` | Middleware, an access rule, a cookie or a setting | 1 | `php-include-v1` |
| `configuration_deploy.go` `debugOn` | Middleware, an access rule, a cookie or a setting | 2 | `on`, `stdout` |
| `configuration_schedule.go` `scheduledJobs` | Middleware, an access rule, a cookie or a setting | 2 | `crontab`, `cron.d` |
| `configuration_schedule.go` `chain` | Middleware, an access rule, a cookie or a setting | 3 | `cd`, `bash`, `sh` |
| `configuration_symfony.go` `falseScalar` | Middleware, an access rule, a cookie or a setting | 1 | `off` |
| `configuration_symfony.go` `trueScalar` | Middleware, an access rule, a cookie or a setting | 1 | `on` |
| `configuration_symfony.go` `projectSourceSettings` | Middleware, an access rule, a cookie or a setting | 1 | `csrf_token_id` |
| `doctrine_storage.go` `symfonyEntityDepth` | A finder, a write or a field of a data model | 1 | `Column` |
| `doctrine_storage.go` `doctrineStorageCall` | A finder, a write or a field of a data model | 4 | `doctrine\\orm\\entitymanagerinterface`, `doctrine\\orm\\entitymanager`, `persist`, `remove` |
| `doctrine_storage.go` `doctrineRepositoryEntity` | A finder, a write or a field of a data model | 2 | `__construct`, `repositoryClass` |
| `doctrine_storage.go` `doctrineFinder` | A finder, a write or a field of a data model | 7 | `findall`, `findby`, `find`, `findoneby`, `count` |
| `doctrine_storage.go` `doctrineKnownNaming` | A finder, a write or a field of a data model | 3 | `doctrine.orm.naming_strategy.default`, `doctrine.orm.naming_strategy.underscore`, `doctrine.orm.naming_strategy.underscore_number_aware` |
| `doctrine_storage.go` `doctrineAssociation` | A finder, a write or a field of a data model | 5 | `ManyToOne`, `OneToOne`, `OneToMany`, `ManyToMany`, `targetEntity` |
| `flow.go` `assignValue` | A request input | 2 | `GLOBALS`, `_SESSION` |
| `flow.go` `subscript` | A request input | 3 | `_ENV`, `SERVER`, `GLOBALS` |
| `function_refs.go` `phpInvokeMethods` | A route, a registration or an object of a framework | 3 | `__invoke`, `handle`, `process` |
| `general_routes.go` `phpRouteName` | A route, a registration or an object of a framework | 1 | `addroute` |
| `input_facts.go` `superscriptOrigin` | A request input | 7 | `_GET`, `_POST`, `_REQUEST`, `_COOKIE`, `_FILES` |
| `input_facts.go` `phpRequestContainer` | A request input | 3 | `REQUEST`, `COOKIE`, `FILES` |
| `input_facts.go` `serverKeyOrigin` | A request input | 6 | `HTTP_`, `REQUEST_URI`, `PATH_INFO`, `PHP_SELF`, `QUERY_STRING` |
| `input_facts.go` `source` | A request input | 2 | `_SESSION`, `_parameter` |
| `input_facts.go` `phpUploadOrigin` | A request input | 2 | `full_path`, `tmp_name` |
| `logging.go` `phpLogOrigin` | A request input | 3 | `post`, `cookie`, `_session` |
| `mass_assignment.go` `phpWholeBag` | A request input | 1 | `REQUEST` |
| `mass_assignment.go` `massAssignmentCall` | A finder, a write or a field of a data model | 7 | `setValue`, `getProperty`, `handleRequest`, `submit`, `deserialize` |
| `mass_assignment.go` `formData` | A finder, a write or a field of a data model | 1 | `createForm` |
| `outside_entry.go` `outsideEntry` | A route, a registration or an object of a framework | 1 | `__construct` |
| `outside_entry.go` `phpRequestName` | A request input | 1 | `currentrequest` |
| `outside_entry.go` `phpInputName` | A request input | 1 | `param` |
| `security_fields.go` `securityCensus` | A finder, a write or a field of a data model | 2 | `getUserIdentifier`, `getUsername` |
| `security_fields.go` `passwordHashCall` | A finder, a write or a field of a data model | 1 | `hashPassword` |
| `sql_facts.go` `phpRequestArrays` | A request input | 4 | `_GET`, `_POST`, `_REQUEST`, `_COOKIE` |
| `superglobal_state.go` `phpRequestElementPrefix` | A request input | 5 | `_GET`, `_POST`, `_REQUEST`, `_COOKIE`, `_FILES` |
| `symfony_access.go` `readAccessRules` | Middleware, an access rule, a cookie or a setting | 5 | `ips`, `port`, `allow_if`, `requires_channel`, `request_matcher` |
| `symfony_access.go` `readAccessFirewalls` | Middleware, an access rule, a cookie or a setting | 4 | `form_login`, `http_basic`, `json_login`, `custom_authenticators` |
| `symfony_access.go` `attachFirewallEvidence` | Middleware, an access rule, a cookie or a setting | 1 | `custom_authenticators` |
| `symfony_access_attr.go` `isGrantedAccess` | Middleware, an access rule, a cookie or a setting | 2 | `ROLE_`, `IS_AUTHENTICATED` |
| `symfony_access_attr.go` `grantedDocblock` | Middleware, an access rule, a cookie or a setting | 2 | `ROLE_`, `IS_AUTHENTICATED` |
| `symfony_access_attr.go` `leadingDeny` | Middleware, an access rule, a cookie or a setting | 3 | `denyAccessUnlessGranted`, `ROLE_`, `IS_AUTHENTICATED` |
| `symfony_controller.go` `symfonyControllerCall` | Middleware, an access rule, a cookie or a setting | 1 | `render`, `renderView`, `renderBlock`, `addFlash`, `getParameter` |
| `symfony_request.go` `symfonyRequestProperty` | A request input | 1 | `files` |
| `symfony_request.go` `requestCall` | A request input | 31 | `getPayload`, `toArray`, `getContent`, `getUri`, `getRequestUri` |
| `symfony_request.go` `symfonyBagInput` | A request input | 1 | `files` |
| `symfony_route_source.go` `symfonyClassRoutes` | A route, a registration or an object of a framework | 2 | `__invoke`, `annotation_route` |
| `symfony_route_source.go` `symfonyRouteDeclarations` | A route, a registration or an object of a framework | 1 | `methods` |
| `symfony_route_source.go` `symfonyAnnotations` | A route, a registration or an object of a framework | 1 | `methods` |
| `symfony_security.go` `loginRoute` | Middleware, an access rule, a cookie or a setting | 4 | `form_login`, `json_login`, `check_path`, `login_path` |
| `twig_functions.go` `property` | A request input | 3 | `user`, `flashes`, `has` |
| `upload.go` `phpUploadProjection` | A request input | 1 | `FILES` |
| `upload.go` `symfonyUploadFacts` | A request input | 4 | `getclientoriginalname`, `getclientoriginalextension`, `client_extension`, `guessextension` |
| `upload.go` `symfonyUploadNameCall` | A request input | 2 | `PATHINFO_EXTENSION`, `getclientoriginalname` |
| `upload.go` `symfonyUploadTypeTest` | A request input | 3 | `getclientmimetype`, `getmimetype`, `guessextension` |
| `upload.go` `symfonyUploadFinalExtension` | A request input | 3 | `getclientoriginalextension`, `client_extension`, `guessextension` |
| `upload.go` `symfonyUploadControlMethod` | A request input | 3 | `getclientmimetype`, `getmimetype`, `guessextension` |

**Python, in `scan/internal/langpy`:** 33 places, 160 occurrences.

| File and function or table | Group | Occurrences | First names |
| --- | --- | ---: | --- |
| `calls.go` `call` | A request input | 3 | `flask.render_template`, `os.getenv`, `os.environ.get`, `urllib.parse.urlparse`, `urllib.parse.urlsplit` |
| `control.go` `methodCondition` | A request input | 1 | `flask.request.method` |
| `dynamic_registrations.go` `registration` | A route, a registration or an object of a framework | 7 | `quart`, `post`, `put`, `patch`, `head` |
| `dynamic_values.go` `libraryCall` | A route, a registration or an object of a framework | 22 | `falcon.API`, `falcon.App`, `falcon.asgi.App`, `flask.Flask`, `flask.Blueprint` |
| `entry_adapters.go` `adapterCall` | A route, a registration or an object of a framework | 17 | `aiohttp.web.get`, `aiohttp.web.post`, `post`, `aiohttp`, `django.urls.re_path` |
| `entry_adapters.go` `adapterEntries` | A route, a registration or an object of a framework | 2 | `urlpatterns`, `add_routes` |
| `entry_adapters.go` `pyramidInclude` | A route, a registration or an object of a framework | 3 | `pyramid.config.Configurator`, `pyramid`, `includeme` |
| `finite_selection.go` `finiteEnvironment` | A request input | 2 | `wsgi`, `PATH_INFO` |
| `finite_selection.go` `selectorMatches` | A request input | 2 | `environ`, `PATH_INFO` |
| `finite_selection.go` `provenImportPlan` | A request input | 2 | `environ`, `PATH_INFO` |
| `frameworks.go` `frameworkCall` | A request input | 1 | `flask.request.get_json`, `sqlite3.connect`, `psycopg.connect`, `psycopg2.connect`, `pymysql.connect` |
| `general_entries.go` `generalRequestCall` | A request input | 3 | `wsgi`, `flask.request`, `get_json` |
| `general_paths.go` `relativePaths` | A route, a registration or an object of a framework | 3 | `django.urls.path`, `django.urls.re_path`, `django.conf.urls.url` |
| `general_paths.go` `mounts` | A route, a registration or an object of a framework | 2 | `django.urls.include`, `django.conf.urls.include` |
| `general_routes.go` `handlers` | A route, a registration or an object of a framework | 2 | `on_`, `do_` |
| `input_adapters.go` `source` | A request input | 3 | `flask.request`, `flask.session`, `session` |
| `input_adapters.go` `parameters` | A request input | 10 | `cls`, `UploadFile`, `fastapi.UploadFile`, `starlette.datastructures.UploadFile`, `files` |
| `input_facts.go` `pythonDependencyBinding` | A route, a registration or an object of a framework | 4 | `fastapi.Depends`, `fastapi.Security`, `fastapi.params.Depends`, `fastapi.params.Security` |
| `input_facts.go` `pythonInputOrigin` | A request input | 7 | `_params`, `META`, `files`, `session`, `environ` |
| `input_facts.go` `pythonUploadOrigin` | A request input | 2 | `filename`, `stream` |
| `logging.go` `pyWholeRequestPart` | A request input | 4 | `post`, `query_params`, `query_string`, `environ` |
| `modules.go` `isMountCall` | A route, a registration or an object of a framework | 2 | `register_blueprint`, `include_router` |
| `path.go` `uploadReceiver` | A request input | 1 | `files` |
| `redirect_start.go` `requestObject` | A request input | 6 | `flask.request`, `fastapi.Request`, `starlette.requests.Request`, `fastapi.requests.Request`, `flask.Request` |
| `routes.go` `receiver` | A route, a registration or an object of a framework | 7 | `flask.Flask`, `quart.Quart`, `quart.Blueprint`, `flask.Blueprint`, `fastapi.FastAPI` |
| `routes.go` `routeEntries` | A route, a registration or an object of a framework | 12 | `add_url_rule`, `post`, `put`, `patch`, `options` |
| `routes.go` `mountsOf` | A route, a registration or an object of a framework | 2 | `register_blueprint`, `include_router` |
| `routes.go` `madeRouter` | A route, a registration or an object of a framework | 3 | `flask.Blueprint`, `fastapi.APIRouter`, `quart.Blueprint` |
| `routes.go` `routeFromRegistration` | A route, a registration or an object of a framework | 1 | `fastapi.responses.HTMLResponse` |
| `values.go` `evalNative` | A request input | 2 | `flask.request`, `flask.session` |
| `values.go` `project` | A request input | 19 | `flask.request`, `files`, `META`, `_params`, `forms` |
| `values.go` `projectValue` | A request input | 1 | `session` |
| `values.go` `qualified` | A request input | 2 | `quart.request`, `bottle.request` |

**Java, in `scan/internal/langjava`:** 3 places, 16 occurrences.

| File and function or table | Group | Occurrences | First names |
| --- | --- | ---: | --- |
| `http.go` `httpHandler` | A route, a registration or an object of a framework | 11 | `GetMapping`, `Get`, `PostMapping`, `Post`, `PutMapping` |
| `http.go` `readController` | A route, a registration or an object of a framework | 1 | `RequestMapping` |
| `http.go` `requestField` | A request input | 4 | `RequestParam`, `QueryValue`, `RequestHeader`, `Header` |
