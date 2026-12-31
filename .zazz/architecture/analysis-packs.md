# Analyzers and embedded analysis packs

[Architecture overview](README.md#overview)

<a id="embedded-analysis-components"></a>

An **analyzer** finds and judges one weakness. An **analysis pack** is its versioned knowledge: contracts, guidance, questions and
evidence requirements. Packs are composed of **components** from one catalog, `scan/internal/analysispacks`, and use one **shared engine**
([terms](README.md#analyzer-terminology)).

This document owns which analyzers exist, how components are selected, and the bounds and compatibility of that selection. When to
change or create an analyzer, and what such a change must touch, is in the [analyzer standard](../standards/analyzers.md). What each
analyzer covers is in the [detection capabilities](../../docs/scan/detection-capabilities.md). The
[original design](../project/analysis-pack-mvp.md) records why packs exist.

## Current implementation status

The family declarations live in `scan/internal/analysispacks/families.go`. Every judged family uses the catalog.
"All" means JavaScript and TypeScript, Python and PHP. A listed language has an adapter; which forms it reads differs, and the coverage
pages say so.

| Analyzer | Family | Languages | Pack and protocols | Analysis guide |
| --- | --- | --- | --- | --- |
| SQL Injection | `sql` | All plus Java (statement text only) | `pack.sql`: `sql-components-v4`; `sql-text-operation-v1` for a call that no driver contract records | [Database injection](../../docs/scan/analysis/database-injection.md) |
| NoSQL Injection | `nosql` | JS/TS | `pack.nosql`: `nosql-components-v2`; `document-operation-v3` for native MongoDB calls | [Database injection](../../docs/scan/analysis/database-injection.md) |
| XSS (reflected, stored, client-side) | `xss` | All | `pack.xss`: `xss-components-v4` | [XSS](../../docs/scan/analysis/xss.md) |
| Command Injection, with argument injection | `command` | All plus Java | `pack.command`: `command-components-v5` | [Command injection](../../docs/scan/analysis/command-injection.md) |
| Code Injection; Template Injection | `code` | All plus Java | `pack.code`: `code-components-v2` | [Code and template injection](../../docs/scan/analysis/code-injection.md) |
| Path Traversal | `path` | All plus Java | `pack.path`: `path-components-v3` | [Path traversal](../../docs/scan/analysis/path-traversal.md) |
| File Upload | `upload` | All | `pack.upload`: `upload-components-v2` | [File upload](../../docs/scan/analysis/file-upload.md) |
| Server-Side Request Forgery | `ssrf` | All | `pack.ssrf`: `ssrf-components-v2` | [SSRF](../../docs/scan/analysis/ssrf.md) |
| Open Redirect | `redirect` | All plus Java | `pack.redirect`: `redirect-components-v1` | [Open redirect](../../docs/scan/analysis/open-redirect.md) |
| Unsafe Deserialization | `deserialization` | All plus Java | `pack.deserialization`: `deserialization-components-v1` | [Deserialization](../../docs/scan/analysis/deserialization.md) |
| Prototype Pollution | `pollution` | JS/TS | `pack.pollution`: `pollution-components-v1` | [Prototype pollution](../../docs/scan/analysis/prototype-pollution.md) |
| Sensitive Data Logging | `logging` | All plus Java | `pack.logging`: `log-components-v2`; `log-components-v3` for configured values | [Logging](../../docs/scan/analysis/sensitive-data-logging.md) |
| Information Exposure | `exposure` | JS/TS, PHP | `pack.exposure`: `exposure-components-v1`; `exposure-rendered-document-v1` for documentation pages | [Information exposure](../../docs/scan/analysis/information-exposure.md) |
| Mass Assignment | `mass-assignment` | JS/TS, PHP | `pack.mass-assignment`: `mass-assignment-components-v1`; `mass-assignment-components-v2` when a field is an owner reference | [Mass assignment](../../docs/scan/analysis/mass-assignment.md) |
| Missing Authorization, with credential response disclosure and address-based access | `authorization` | JS/TS, PHP | `pack.authorization`: `authorization-components-v9`; `authorization-response-disclosure-v1`; `authorization-participation-v1` | [Authorization](../../docs/scan/analysis/authorization.md) |
| Account Enumeration; Weak Password Recovery; Weak Password Hashing | `account` | JS/TS, PHP | `pack.account`: `account-components-v2`, one question set for each kind | [Account security](../../docs/scan/analysis/account-security.md) |
| Insecure Configuration | `configuration` | JS/TS, PHP and deployment files | `pack.configuration`: `configuration-components-v7`; `configuration-listing-disclosure-v1` for directory listings | [Configuration](../../docs/scan/analysis/configuration.md) |
| Input Validation | `input-validation` (registered as `validation`) | All | `pack.validation`: `validation-components-v2` | [Input validation](../../docs/scan/analysis/input-validation.md) |
| Observation, not an analyzer: outbound calls | `outbound` | All plus Java | `pack.outbound`: no questions, `not_run` | [Destination origin](../../docs/scan/analysis/ssrf.md#destination-origin) |

**How one record is judged.** A language adapter establishes the operation, its values and its controls. The catalog selects the pack's
components for the verified language, entry, contract and claim. The judge asks the questions of the record's protocol. The family's
policy checks the answers against the evidence and sets the status. The reporter adds the finding type, the advice and the strategy.

A protocol is chosen for each record. A family can have more than one, when some of its records carry evidence that another question
fits better. `scan/internal/judge/validation.go` (`protocolVersion`) makes the choice.

Several families are designed around an operation and not around a flow: [application-security analyzers](application-security-analyzers.md).
Evidence is explained in [evidence and claims](evidence-and-claims.md), the request in [trace judgment](trace-judgment.md), and the policy
in [how a status is decided](decisions.md). General Inspect, public pack loading and executable plugins
do not exist.

## Node input interpretation and generic sink contracts

`source.node-input-v2` is selected only for Node candidates carrying versioned shared input facts.
It interprets transport-neutral origin, initial/sink type, transformations, lifecycle stages and
source-present controls. It does not supply source edges or security verdicts. Python, PHP and Symfony have
input components of their own, and several families use copies with their own IDs. Fresh Mongoose lookups use `mongoose-find-by-id-objectid-v1` for the
verified pinned default-ObjectId operation; the historical Express-coupled contract remains readable.
Neither a framework name nor a schema declaration establishes protection.

A request that the browser sends is not server-side request forgery. The `ssrf` family therefore has no browser entry.

Acquisition adapters lower bounded syntax/configuration into common evidence. The judge reasons
about supplied application logic; Go requires complete witnesses and consistent outcomes. The
separate `node-route-discovery-v1` protocol selects source-backed binding proposals under an explicit
additional cap. It is not a security pack or an alternate vulnerability pipeline. The engine checks
source snapshots and dispatch; unknown suggestions remain provisional coverage. See the
[Node input contract](../specifications/scan/node-http-input-refactor.md) and
[public guidance](../../docs/scan/analysis/node-inputs.md).

## Boundary and ownership

`scan/internal/analysispacks` owns scanner-authored component descriptors, dependency validation,
deterministic selection and bounded interpretation material. Components describe existing compiled
capabilities; they do not load or execute adapters. The package does not import an adapter, judge or report.
Shared serializable references live in `scan/internal/analysis`; extraction is in the language packages and their
shared core `scan/internal/parse`, transport and mandatory claim gates in `scan/internal/judge`, and presentation in
`scan/internal/report`.

| Knowledge | Owner | What the catalog adds |
| --- | --- | --- |
| Syntax, entries and flow of JavaScript and TypeScript | `scan/internal/langjs` | References to the compiled capabilities and their limits |
| The same for Python | `scan/internal/langpy` | The same |
| The same for PHP and Symfony | `scan/internal/langphp` | The same |
| Names of libraries and builtins moved to [Declared Facts](#declared-facts) | Typed tables in `scan/internal/analysispacks` | Each language reader looks up the properties it uses for that name |
| Java HTTP handlers and their method calls | `scan/internal/langjava` | Logging guidance, file reads, statement text, process arguments, script and template source, object decoding, servlet destinations and fixed outbound calls |
| Deployment files | `scan/internal/deployconf`, read by `langphp` | Nothing; the configuration family uses the facts |
| Language interpretation | [guidelines](../../scan/internal/guidelines/families.go) and family documents for command, path, SSRF and logging | Family selection can use a named section or a dedicated document such as [Java logging](../../scan/internal/guidelines/logging_java.md). Go guidance establishes no runner support |
| Operation contracts | The family's file in `scan/internal/analysispacks`, for SQL `contracts.go` and `sql_text.go` | The contract's semantics. The adapter still proves the binding of receiver, import and operand |
| Questions and answer choices | The family's file in `scan/internal/analysispacks` | The text that is sent. The judge encodes and decodes it |
| Required evidence | The family's roles in the catalog, plus the core roles in the judge's policy | Obligations can only be added, never removed |
| Policy | The family's file in `scan/internal/judge` | The catalog names the owner |
| Destination of outbound calls | Language adapters; shared provenance in `scan/internal/parse` | Observation descriptors (`outbound.go`) and the SSRF contracts (`ssrf.go`) |
| Findings and exports | `scan/internal/report`, `scan/cli` | JSON carries the detailed selection provenance |

A material item has one runtime owner. A family reuses selected shared language sections and does not create a second policy path.

Catalog identities are `pack.<family>`, `claim.<family>`, `evidence.<family>`, `flow.<family>` or `flow.local`, `language.<language>` for SQL
and `language.<family>.<language>` for the others, `entry.<kind>`, `source.<input>` and `api.<operation-contract-id>`. Each family projection
has its own component identity, because its selected bytes differ. A language version identifies the underlying guidance; the digest also
covers the selected text.

### Declared Facts

See the [table definitions](declared-facts.md) for the schema, examples by language and
[one lookup with two uses](declared-facts.md#one-lookup-two-uses). The [extension guide](declared-facts.md#adding-a-role)
explains when to share a lookup and when to keep roles separate.

**The tables tell Code Scan what a known call means so it can follow the right value through
the program.** Each language has one file with several small tables. JavaScript and TypeScript
share a file. Each table answers a specific question.

| Language | What the table records | What the reader checks in the program |
| --- | --- | --- |
| [JavaScript and TypeScript](../../scan/internal/analysispacks/declared_facts_javascript.go) | Node’s `readFileSync` returns the contents directly. `readFile` delivers them later through a callback or a promise, depending on the API. | Which function the program calls and where it receives the contents. |
| [Python](../../scan/internal/analysispacks/declared_facts_python.go) | `pathlib.Path` constructs a path object. | Which later method calls use that object. |
| [PHP](../../scan/internal/analysispacks/declared_facts_php.go) | `intval($x)` returns an integer. `is_numeric($x)` returns yes or no. | Whether the program uses the converted value or tests the original, and which branch uses it. |
| [Java](../../scan/internal/analysispacks/declared_facts_java.go) | A servlet request’s `getParameter` can return input from the caller. | Whether the object receiving the call is a servlet request. |

Several readers can share one definition while keeping their own context checks. For example,
after `$n = intval($x)`, the conversion describes `$n`. A later use of `$x` still needs its own
evidence.

**Where the table’s job ends.** The [design goal](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
is to find operations through patterns shared across libraries and database drivers. A known
name can add precision. Some [readers still depend on names](../../docs/scan/how-it-works/static-analysis.md#the-general-rule-first).
Moving those names into tables preserves that behavior and makes the dependencies visible.

A table entry alone neither sends code to the model nor assigns a finding. The scanner builds
a record from the operation, values, checks and gaps. When an answer could change the result,
the scanner can send selected evidence to the [Judge](trace-judgment.md), the decision model,
with a specific question. The scanner checks the answer against the evidence and applies
its [decision policy](decisions.md#the-steps-and-their-code).

**Why the names moved.** A library, validator or sanitizer can appear in a call switch, a list
of helper functions and a template reader. Editing one list can leave another using the old
spelling. Even a complete search can leave a maintainer guessing whether a missing entry was
intentional. Declared Facts puts the spelling and the properties each reader uses together so
that a reviewer can see which uses should agree and which should differ.

For example, the PHP reader used to spell `in_array` in eight places across seven files. One
was inside a regular expression. Both predicates below return a boolean. The logging reader
treats them alike, but the other two readers need different answers. Those differences are
explicit in the `PHPValidators` rows.

| PHP predicate | Logging sees no content (`LogNonContent`) | Only tests presence (`PresenceOnly`) | Twig text set (`TwigText`) |
| --- | --- | --- | --- |
| `in_array` | Yes | No | Yes |
| `array_key_exists` | Yes | Yes | No |

**How a lookup works.** The [shared Go code](../../scan/internal/analysispacks/declared_facts.go)
defines `Table[T]`, which holds a map from names to rows of type `T`. At startup, `declare` registers
the language, category tag, row type and sorted keys for tests. The language reader calls its
table directly. Each key has the spelling the reader already matches.

Most tags name an existing family. A result used by several families can have its own
category. For example, `numeric_result` covers conversions, counts and lengths. The PHP
reader uses `PHPNumberResults` to distinguish `intval`, which converts its first argument,
from `strlen`, which measures length. Both return a value. A predicate such as `is_numeric`
answers a question about its argument and belongs in `PHPValidators`. A category by itself
grants no credit to the input or the result.

The [JavaScript and TypeScript tables](../../scan/internal/analysispacks/declared_facts_javascript.go)
separate module spellings from member names. The [Python tables](../../scan/internal/analysispacks/declared_facts_python.go)
use qualified names for process calls and record how each function takes its arguments.
The [PHP tables](../../scan/internal/analysispacks/declared_facts_php.go) use bare builtin names.
Where an existing catalog owns a name, a table can derive its rows from that catalog.

A function, a method and a saved label can have the same spelling. For example,
`PHPDigestCalls` owns the bare function `hash`. Use its key constant in a check for
that function. Keep the method `hash` and the SQL operand label `hash` separate so
a change to the list of functions cannot rename either one. Check each consumer
when adding a row. Both `md5` and `sha1` belong to unary summaries, but only
`md5` belongs in the Twig text set. The row records those answers independently.

The [Java bindings](../../scan/internal/analysispacks/declared_facts_java.go) share receiver
and operation constants with the catalog. Each method name also appears in two switches in
the [reader](../../scan/internal/langjava/invocation.go). Use the table key constant in both
switches so that a spelling change reaches both. The reader loads each fixed row once at
startup. It still checks the receiver and arguments at each call.

Each of the [Java instance method tables](../../scan/internal/analysispacks/declared_facts_java.go)
pairs a receiver name with the operation spelling used in reports. The Java reader loads each
fixed row at startup and uses the key constants in comparisons. Keep the response class name
used for servlet parameters separate from the qualified Jakarta name used for binding.
The outbound table shares the client name with the observation catalog.

The [Java runtime and file tables](../../scan/internal/analysispacks/declared_facts_java.go)
use the reported method as the key. A getter or factory used in the same expression belongs
in the row as supporting information. The Java reader loads the fixed rows once at startup
and checks each name at its original call site. Keep class and package names shared with
their catalogs so that the reader and the report use the same spellings.

The reader still resolves imports, receivers and local definitions and checks the arguments.
It asks the appropriate table at the point where it used to compare names. A row describes
the known operation. A name alone cannot establish which function a program called or what
effect the call had. An unknown name follows the reader's existing fallback.

**Checking a resolved receiver.** The JavaScript reader checks the same method in
[ordinary flow](../../scan/internal/langjs/call_effects.go), callable summaries and witness
compilation. They resolve calls at different times. Keep their cache rules separate and
use `callResolution.independentResult` to check the resulting pair. For instance, `Date.now()`
matches but `new Date().now()` does not. The call reads no request source of its own.
A summary still evaluates the receiver and arguments.

Each method in `JSIndependentResults` currently belongs to one receiver. This lets the
reader look up the method once and compare the receiver stored on that row. If a second
receiver needs the same method, change the key and test both receivers and a third that
must miss. Keep the receiver comparison even when a name looks unique.

**Keeping lookups cheap.** `Get` performs one map lookup with no allocations. `Names` allocates
a sorted list, so readers use it to build indexes at startup. In PHP, the [call reader](../../scan/internal/langphp/calls.go)
combines the disjoint builtin tables into one index. An unrelated call costs one miss even as
more tables contribute names. The [Twig reader](../../scan/internal/langphp/twig_given.go)
includes only predicates marked `TwigText` in its text set. The [upload reader](../../scan/internal/langphp/upload.go)
uses the same membership key when it compiles its expression. None needs to walk the tables
for each call in the scanned project.

**Callbacks.** The `callback` category means that the reader treats the operation as
one that can invoke a supplied callable. The [PHP callback table](../../scan/internal/analysispacks/declared_facts_php.go)
registers the keys of the [reader’s switch](../../scan/internal/langphp/function_uses.go).
Keep the compiled switch to avoid a map read on every free function call.
Both `call_user_func` and `call_user_func_array` belong to the table. Only the
first key participates in the [separate method dispatch check](../../scan/internal/langphp/mass_assignment.go).
That check also requires an unshadowed builtin and the existing argument shape.
Membership alone says nothing about which argument is called or when.

**Maintaining an existing catalog.** The PHP reader uses a content effect to
retain argument dependencies and to tell whether a call changes an argument.
[The catalog](../../scan/internal/analysispacks/php_effects.go) supplies the rows of
`PHPContentEffects`. Edit the ordinary call and summary bounds there together.
For example, `base64_decode` takes one or two arguments in the ordinary reader
and only one in a summary. At startup the reader copies the two summary bounds
into the call index so summaries can read them directly. Ordinary calls keep the
matched row until the fallback, after the special case for a decoded request body.
A match alone says nothing about the binding or the suitability of an encoding.

**Keeping finder lists separate.** A JavaScript method such as `findOne` has a single
spelling but several meanings. The [model reader](../../scan/internal/langjs/authorization_reads.go)
looks up `JSModelReads` after binding a model. Both membership and the `PrimaryKey`
flag matter. For example, only a Mongoose model uses `findById` here. The
[account reader](../../scan/internal/langjs/enumeration.go) uses `JSAccountFinders`
before resolving the model. The [suffix check](../../scan/internal/langjs/query_shape.go)
groups the keys of `JSSequelizeFinderSuffixes` by their last byte once at startup.
Each group currently has at most two suffixes. Keep the leading dot on each key to accept
`a.findOne` and reject bare `findOne`. When adding a member, decide each membership
independently and test a different receiver and argument form. Keep the five middleware
names independent of those decisions.

**Database package names.** The [JavaScript reader](../../scan/internal/langjs/package_origin.go)
uses the keys of `JSStorePackages` in two ways. It reads the names once at startup for
the quoted text check and the set of record kinds. Even a comment can pass the text
check. The reader must trace the receiver to an exact import path before returning a
package. The [record reader](../../scan/internal/langjs/package_origin_records.go)
uses the kind and contract from that same row. Keep the pair together and test both
a quoted mention and an actual import when maintaining the table.

**Prisma methods.** The [JavaScript reader](../../scan/internal/langjs/sql_libraries.go)
asks `JSPrismaRawMethods` about the client and `JSPrismaFilterMethods` about a model.
Keep the two sets separate. The filter contract belongs to the NoSQL family, even
though both checks live in the same Go file. The path reader checks the last segment
of a call. The model reader also requires a bound client and a filter object.
The [storage reader](../../scan/internal/langjs/xss_storage.go) shares spellings but
chooses its own read and write sets. For example, `count` is in the filter table
and absent from both storage sets. Test each list separately when editing the rows.
The `update` field of an upsert remains an object key.

**Model and document writes.** A single set would make `save` look like
a static model method. In [the JavaScript reader](../../scan/internal/langjs/authorization.go),
each receiver uses its own operation from `JSModelWrites`. Leave fields empty
for receivers that lack a method. Keep operation labels separate from method
names. The [document reader](../../scan/internal/langjs/document_operand_facts.go)
uses `JSDocumentUpdates` for a different question, whether the second argument
may be a pipeline. Test each receiver and both argument positions when editing
the lists. Share the method constants at individual comparisons and keep
object keys and Prisma calls separate.

**SQL method names.** The [JavaScript statement reader](../../scan/internal/langjs/account.go)
checks `JSSQLMethods` by final member name. Other checks share individual names.
For example, [PGlite](../../scan/internal/langjs/pglite.go) uses only `query`
and `exec` from this set and checks its own receiver. Keep those comparisons
separate when changing the table. Reuse the constants in dotted method
suffixes, retaining the dot and any required prefix. Leave HTTP verbs,
request fields and other unrelated names with their own readers.

**Servlet request methods.** An input table describes how a framework exposes
request data to an application. This category can serve several families.
The [Java table](../../scan/internal/analysispacks/declared_facts_java.go) distinguishes
a read from the kind of result. For example, `getParameter` and `getAttribute`
both return objects. Only the first counts as a read. When adding a name, set
both properties and extend the independent interface lists in
[the servlet tests](../../scan/internal/langjava/servlet_test.go).
The [reader](../../scan/internal/langjava/flow_calls.go) checks the receiver
first. On a miss, the zero row preserves ordinary call handling.

**Python function selection.** The [Python reader](../../scan/internal/langpy/dangerous_calls.go)
checks final names before it decides which functions to read.
It builds its index once. Some names come from the ends of qualified
calls. The [six additional tables](../../scan/internal/analysispacks/declared_facts_python.go)
give unqualified names grouped by family. For example, `compile`,
`eval` and `exec` all appear in the index. Of those three, only `eval`
and `exec` mark a module as having dynamic writes. When adding a name,
check the [consumers separately](../../scan/internal/langpy/declared_final_names_test.go).
A match in the index does not establish the call's binding or result.

**Qualified Python calls.** The [framework reader](../../scan/internal/langpy/frameworks.go)
uses the keys of the [Python tables](../../scan/internal/analysispacks/declared_facts_python.go)
in its existing switch. Both FastAPI and Starlette supply an HTML response
class. The [route reader](../../scan/internal/langpy/routes.go) checks only the
FastAPI name for the response class option. Keep that narrower comparison
when changing the table.

**Symfony input methods.** The [PHP declarations](../../scan/internal/analysispacks/declared_facts_php.go)
own the exact names for requests, bags and uploaded files. The
[method reader](../../scan/internal/langphp/symfony_request.go) retains
its compiled comparisons. A request and an uploaded file both accept
`getContent` but name different inputs. A bag accepts `has` only for
the query. Check each receiver separately when adding a method.
The [upload reader](../../scan/internal/langphp/upload.go) and
[guard reader](../../scan/internal/langphp/authorization_guards.go)
also use folded spellings. Keep their original case checks. Verify each
folded constant against the corresponding exact spelling. A
[scoped exception](../../scan/cli/testdata/reader-names-other-meanings.txt)
for a prefix such as `get` covers a whole declaration. Check each
literal in that declaration independently.

**PHP string functions.** A single list would lose distinctions between readers.
In `PHPStringTransforms`, `strrev` has a unary helper summary and `number_format`
belongs to the PHP text set for Twig. Only `trim` and `stripslashes` from the group
appear in the plain call and transfer lists. Keep the two flags independent and use
the shared constants for those narrower lists. Twig filter names have their own meaning.

**PHP calls with unknown string effects.** None of the six names in
`PHPUnknownStringEffects` belongs to a helper summary. Keep their keys in
the ordinary switch so a summary pays no additional lookup cost. Only
`substr` also appears in the recovery reader and the PHP text set for Twig.
Use its constant for the separate comparison and the row's `TwigText` flag
when building the text set at startup.

**PHP file functions.** The [function selection list](../../scan/internal/langphp/function_danger.go)
needs all six keys of `PHPFileCalls` at startup. The helpers need only five.
For example, `fopen` has an option slot and no helper summary. Use the
same key constants for the separate comparisons so each consumer keeps
its own argument rules. A controller method called `file` and words such
as `file` in report text have separate meanings and stay in the reader.

**Procedural MySQLi calls.** When adding a key to `PHPMySQLiCalls`,
check the [function selection list](../../scan/internal/langphp/function_danger.go)
separately from the helper summaries. Only four rows set `SelectFunction`.
A fifth, `mysqli_real_escape_string`, has a helper summary but stays out
of that list. Use key constants in the reader's direct comparisons so
each caller keeps its existing binding and argument checks.

**Adding a name to an existing group.** First check which consumers need the name.
For example, the Python reader looks up a qualified path function or constructor once in
`PythonPathTransforms`. A match tells the reader it knows the operation. Only rows with
`Constructor` set bind a path object. File operations on that object have their own
`PythonFileMethods` rows. Only those methods enter the file operation index at startup.
Test each consumer against independent examples, including a similar name that should miss.

**Validation and returned values.** A table lookup returns the row and whether it matched.
The application call can have a different result. For example, PHP's `is_numeric` returns a
boolean. The reader must track which value was tested, whether the program used the answer
and which branch ran. In `y = clean(x)`, a transformation applies to the returned value
assigned to `y`. A later use of `x` needs its own evidence. A library that returns a result
object can require separate evidence for the success flag and the value the caller extracts.

Use the [existing value facts](evidence-and-claims.md#input-and-value-facts) to follow the
source, transformations and use. The reader can retain these relationships even when the
exact runtime string is unknown. Go establishes the binding and records gaps. The decision
model can answer [specific questions about unresolved steps](trace-judgment.md#questions-about-what-the-scanner-could-not-resolve)
when the request includes the necessary source. Go checks the cited evidence and applies
the [decision policy](decisions.md#the-steps-and-their-code). Registering a name alone
neither sends a new request nor proves the value is suitable for a particular use.

**How to check a move.** First pin each name's behavior in tests against the original reader.
Run them unchanged after moving the names. Check identical fixture reports, the architecture
baseline, lookup allocations and repeated timings on the same inputs. The [table inventory test](../../scan/internal/analysispacks/declared_facts_test.go)
makes changes in row counts visible. The [reader names test](../../scan/cli/reader_names_test.go)
checks one-word literals in their own language and the shared parser. Review patterns and
names assembled from parts separately because the literal check can miss them.

Migration proceeds one group of names at a time. The [initiative plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#shared-design)
keeps these moves separate from changes to which calls the scanner recognizes or how it interprets them.

## Descriptor and selection contract

Each embedded component has a stable ID, explicit version, kind, domains, applicability,
compatibility, pinned dependencies, compiled/source owner, required roles, limits and test references.
Its SHA-256 covers content and metadata, including compiled-owner references, so changing bytes
without bumping a version still changes identity. Ordered dependency closure produces a stable selection digest. Pack identity is versioned
independently of a target application or dependency version.

Language, entry framework, verified library operation and claim compose independently. Selection
uses supported source facts and scanner configuration. Installed packages, helper names and target
comments do not enable trusted contracts or define policy. Unknown application library versions
retain the contract's bounded assumptions; a scanner contract version is not an installed version.

Static registered-family assembly records its selection and effective obligations on the candidate. Existing
`completeness.required` and source gaps are preserved; `analysis_components.required` records selected
obligations. Evidence validation checks their union with core/claim roles and consumes that same
selection. Mandatory engine obligations are unioned with component roles;
component content cannot remove evidence gates, invent an edge or clear a blocker. Caller-specific
controls remain attached to invocation contexts, including shared callables exposed through several
entries. Protection cannot transfer from one caller, field, operand or branch to another.

Invalid embedded catalog configuration fails before model requests. Missing or ambiguous candidate
applicability retains the candidate and an explicit unresolved state, without generic fallback.
Selected-for-analysis provenance is distinct from a completed model assessment.

The model receives selected interpretation and the actual trace. Compiled-owner identifiers,
regression labels/test names and unrelated catalog entries are metadata, not model instructions.
No catalog-wide list or expected result is sent. Existing source deduplication and lossless compact
wire encoding are retained; neither removes controls or obligations.

### Java statement text

The [Java reader](../specifications/scan/java-sql-text.md) supplies ordered literal pieces and value
positions to the shared statement test. Only `sql-text-v1` on a Java HTTP entry selects this binding.
The component selection includes [Java SQL guidance](../../scan/internal/guidelines/sql_java.md).
The existing question sends query-language notes and the source excerpts. It does not send a new Java
prompt. The file index is built once on demand. Each record retains its own call, source ranges and
relationship to the incoming invocation.

The reader finishes existing logging and file-read work before spending the remaining file budget on
statement text. It inserts resumed calls at their recorded positions. An unsupported nested expression
ends that prefix. An earlier operation on the same request field still matters to a later read.

## Bounds and compatibility

The selection closure is limited to 32 components and selected interpretation material to 16 KiB.
These bounds prevent unrestricted catalog expansion into a request. The 64 KiB final provider-body
bound remains authoritative for every provider encoder; source and selected material count toward it. Requests may use existing
lossless compaction. Excess material or a still-oversize body remains unresolved with no HTTP call;
required content is never truncated. Measurements of November 2026 are in the [migration
results](../evaluation/analysis-pack-migration-results.md).

Fresh analysis JSON uses schema 4 and model-facing evidence version 9, which the run manifest records. Version 9 changed only the SQL text request, so the
body that the other families share still carries `evidence_version` 8. The protocol of each family is in the
[analyzer table](#current-implementation-status); a record outside every family uses `candidate-use-v11`. Resolution questions carry their own
versions (`flow-gap-v2`, `stored-origin-v2`, `witness-citation-v2`, `bypass-citation-v2`,
`needed-evidence-v1`); a change to one bumps its family protocol.
Historical reports keep their original answers and protocols but cannot replay onto
changed requests. Route-inventory schema 1 is independent.

A selection's component references are family-scoped: a shared component (an input or flow
capability) is digested with its compatibility list narrowed to the selecting family's
protocol, so one family's protocol bump moves only that family's selections and requests
(`TestFamilyDigestIsolation`).

Every request uses compact evidence rows, one evidence coverage ledger and the
original dependency/control-edge witnesses. Model-facing components list IDs;
full versions and digests remain in report/trace provenance. Snapshot hashes and
byte offsets remain local, with file/line ranges in requests. Command, Path and
SSRF context references are evidence IDs; Path flow controls still index Path guards.

The candidate's `analysis_components` records pack/component IDs, versions, digests, effective
required roles, limits and optional `failure` coverage provenance, separately from original source
gaps. `assessment.request_digest` records the effective request for assessed registered-family claims. Decision traces carry
`analysis_components` and `request_digest` alongside the exact request/response bodies. Exact effective provider-body matching and protocol checks still gate Replay. Changing
selected content/metadata, evidence, instructions, questions/choices or model rejects an old response,
even if someone forgot to bump a material version. No automatic persistent decision cache is added.

Saved schema-1/2/3 reports remain exportable through the existing compatibility boundary. Export
preserves original answers and source-schema provenance; it does not invent a component selection or
claim that a saved result was freshly judged. JSON is canonical provenance. HTML/SARIF retain existing
issue counts and status semantics, including a construction-practice concern beside protected SQL.

## Command execution components (2026-11-07)

The command family added components without touching existing descriptors: command-only embedded guidance
(`scan/internal/guidelines/command*.go`, never in default language selection), the catalog-owned operation contracts
(Node shell and argv, Python `os` and `subprocess`, PHP programs, Symfony processes and the Java runtime vector) selected only after a verified binding, and
reused `entry.http/graphql/grpc` descriptors. The adapter attaches the same selection the judge revalidates with `ForUse`;
`CommandFacts` (operation, shell modes, ordered operands, per-path protection and controls, with index-validated
references into the deduplicated evidence table) travel in the wire bundle. Control-kind evidence in a command use is
namespaced so invocation identity, and therefore every existing candidate ID, is unchanged. Limits: POSIX assumption,
bounded transfers, adapter-specific entry models (see the [public guide](../../docs/scan/analysis/command-injection.md)).

The [Java binding](../evaluation/java-command.md) admits only a verified HTTP launch. It shares
static receiver resolution with the file reader. The array retains the executable at zero and every
later string at its original index. Both saved readers check the operation, Java source and API
identity even when there is no manifest. Only a report that retains a Java launch extends its command
coverage text.

**Guard reach (2026-11-20, `command-components-v5`).** A model answer about a guarded path is
checked against that path's own facts ([contract](../specifications/scan/command-bypass-support.md)):

- **One listing, two readers.** `scan/internal/analysispacks/guard_reach.go` holds every character a
  guarded value can hold where the scanner knows it exactly: a PHP `is_numeric`, `ctype_digit` or
  number-conversion path, or a regex capture with a complete explicit alphabet. The path reason
  sent to the model and the policy check both read it.
- **The path names its guard.** A PHP numeric path's control is the check or conversion itself.
  The adapter records the class on `CommandPath.Class`, which is extraction-only and never sent.
- **The question states the claim.** `guard_bypass` asks for command text of the request's
  choosing; a line or word break alone is not a bypass. The choice names are unchanged.
- **Policy withholds, never grants.** `bypass_identified` on a path whose listed characters cannot
  carry command text is Review (`command_bypass_unsupported`). Protection still needs the model's
  protected answers, and a Protected record keeps a `Hardening:` note for what its guard lets
  through.

## Path traversal components (2026-11-14)

The Java HTTP adapter verifies the two Java NIO types in `Files.readString(Path.of(value))`.
Its `java-nio-read-string-v1` contract and `language.path.java` guidance use the existing path protocol.
The file operand indexes the outer argument, and the dependency keeps the inner string and any
helper transfer. Request input comes from the bound HTTP invocation. There is no Node input component.

The path family follows the command pattern: path-only embedded guidance (`scan/internal/guidelines/path*.go`, never in
default language selection), catalog-owned contracts selected only after verifying the operation binding,
reused `entry.http/graphql/grpc` descriptors, and `PathFacts` (operation, role, operand slots, per-flow protection,
transformations, base, classified guards) in the wire bundle. Two decisions are architectural. First, the shared
`source.node-input-v2` component is not widened: adding the path kind to its applicability would change its digest and
therefore every existing Node family's selected request, so a path-only twin `source.node-input-path-v2` shares the
same material constant. Second, claim assembly (entry scoping, supplied route/middleware context, handler control flow,
guards, completeness) is now one hook-driven routine (`scan/internal/langjs/claim_assembly.go`) used by the command and path
families; the command tests, including the source cases on the pinned targets, are unchanged by the refactor. Only request
`input_source` dependencies are path flows; stored, file, API and browser values are not. Path-scoped second-pass URL/file
members (`req.path`/`url`/`originalUrl`/`file(s)`), non-final Express route-chain handlers, explicit local export lists and
mounted router parameters extend path coverage without altering any existing analyzer's evidence (see the [results](../evaluation/path-traversal-results.md)).

## Code and redirect components

The `code` and `redirect` families select independent packs, claim questions, evidence obligations,
language guidance and verified API contracts. Their current protocols are in the
[table of analyzers](#current-implementation-status).
Their Node/Python input components and browser-entry capabilities have family-specific identities,
so adding these families preserves previously selected component bytes. The decoder retains the
selected protocol's choices even where question names overlap with SSRF. Operand paths preserve
control indices through budgeting and wire projection; final decisions require source-established
binding, origins and claim completeness. See the [implementation contract](../specifications/scan/nextjs-phase-2-and-code-redirect.md).

The [Java script binding](../../docs/scan/analysis/code-injection.md#java-script-source)
adds `language.code.java` and `java-script-engine-v1` to the existing code protocol.
Require the script claim and server context together. The separate
[inline compiler](../../docs/scan/analysis/code-injection.md#java-inline-templates)
uses `java-handlebars-inline-v1` with the template claim and engine context.
Compilation alone cannot establish a browser output. The [field index](../../scan/internal/langjava/fields.go)
collects shadowing declarations once per class. Both readers check the receiver,
input and last transfer against the [saved citations](../../internal/scanreceipt/java_code.go).

For [Java fixed destinations](../../docs/scan/analysis/ssrf.md#java-fixed-destinations),
the [invocation walk](../../scan/internal/langjava/invocation.go) visits each operation.
[Helper binding](../../scan/internal/langjava/helper.go) pairs each caller's arguments
with the shared declaration. The [Java reader](../../scan/internal/langjava/outbound.go)
checks the client and ordered arguments before assigning the destination role.
`java-spring-head-observation-v1` records the operation without asking questions.
[Scan](../../scan/internal/analysis/saved_operations.go) and
[Agent](../../agent/internal/codescan/wire_operations.go) convert their own report types
for [one check](../../internal/scanreceipt/java_outbound.go) of the receiver and literal.
Parameterless handlers spend only the expansion budget left by the other handlers.

The [Java decoder](../../docs/scan/analysis/deserialization.md#java-http-strings) shares the
string and field binding. It selects `java-xstream-string-v1` and a single data path.
The [saved check](../../internal/scanreceipt/java_deserialization.go) requires the unresolved
version and a separate type policy gap. The glossary reflects those limits when a selected
use carries this contract.

The [Java servlet binding](../evaluation/java-redirect.md) selects only the redirect contract.
The HTTP invocation supplies the query or header origin when one declaration matches the source
exactly. The receiver declaration and its transfers establish the API separately. Both saved
readers require one destination and agreement between its citation and last transfer.

## Standards of a team are not packs

Scan, Inspect, Audit and the Remediation Framework are separate product goals. Validation and construction practice can share components
without a general quality engine. A team standard needs explicit trusted selection and evidence for its claim. The `.zazz/` rules of this
repository are not a policy for scanned applications. Downloaded packs, plugins and independent Findings Review do not exist.

## Dated migration results

<a id="fresh-paid-component-e2e-2026-11-06"></a>
<a id="merge-readiness-recheck-2026-11-06"></a>
<a id="session-02-closeout-and-session-03-starting-point"></a>
<a id="migration-ledger"></a>
<a id="extension-risks-recorded-by-source-review"></a>
<a id="verification-and-limits"></a>
<a id="sql-migration-verification-2026-11-05"></a>
<a id="nosql-and-standalone-validation-migration-verification-2026-11-05"></a>
<a id="xss-migration-verification-2026-11-05"></a>
<a id="outbound-observation-verification-2026-11-06"></a>
<a id="juice-shop-full-e2e-follow-up-2026-11-06"></a>

The migration ledger, the paid run of 2026-11-06, the session checkpoints, the first ownership table and the verification of each
migration stood here. They are in
[analysis pack migration: dated results](../evaluation/analysis-pack-migration-results.md), under the same headings.
