# Facts about code that is not read: one checked table, bound by where a name comes from

**Proposal · 2026-12-27 · Code Scan.** Nothing here is built or approved. The owner asked on
2026-12-27 whether a text file or a table can hold what the scanner must know about libraries,
frameworks and builtins, in a general way for every language. Statements about the code were read
on the branch `fix-785-php-emitted-twig-markup` at `f726a044b`, and line numbers are of that
commit. The counts are in the [inventory](../evaluation/unread-code-facts-inventory.md).

## Outcome

**Proposed, not decided.**

## Contents

- [Decision requested](#decision-requested)
- [The answer in short](#the-answer-in-short)
- [The need](#the-need)
- [The evidence: what the readers hold today](#the-evidence-what-the-readers-hold-today)
- [Two problems, not one](#two-problems-not-one)
- [The options](#the-options)
- [The design](#the-design)
  - [Words](#words)
  - [The kinds of fact](#the-kinds-of-fact)
  - [The format, and where the table lives](#the-format-and-where-the-table-lives)
  - [What a row holds](#what-a-row-holds)
  - [Three worked rows](#three-worked-rows)
  - [What a row may not hold](#what-a-row-may-not-hold)
  - [How a reader binds a name to a row](#how-a-reader-binds-a-name-to-a-row)
  - [Precedence and conflicts](#precedence-and-conflicts)
  - [The safety rule](#the-safety-rule)
  - [How a row is tested](#how-a-row-is-tested)
  - [What the report and the saved results show](#what-the-report-and-the-saved-results-show)
  - [How the table stays small](#how-the-table-stays-small)
  - [Language-specific conditionals](#language-specific-conditionals)
  - [Where the code lives](#where-the-code-lives)
- [Which names move first](#which-names-move-first)
- [The trial before a decision](#the-trial-before-a-decision)
- [The first slice](#the-first-slice)
- [The five questions](#the-five-questions)
- [Risks, and who sees a failure](#risks-and-who-sees-a-failure)
- [What we tried and what failed](#what-we-tried-and-what-failed)
- [What this proposal does not cover](#what-this-proposal-does-not-cover)
- [Open questions for the owner](#open-questions-for-the-owner)
- [Not checked](#not-checked)

## Decision requested

1. **A table, yes. A list of spellings, no.** Facts about code that the scanner does not read
   go into one typed table with a closed list of ten kinds. A row is bound to code by where the
   name comes from, never by how it is spelled.
2. **The direction of a fact decides its proof.** A fact that adds a record needs only the
   origin of the name. A fact that credits a protection needs the origin proven at that place,
   a version inside a checked range and a check of the row against the real library.
3. **The decision model proposes rows. It does not credit.** A model answer about code that
   the request does not show never moves a record toward Protected.
4. **A trial comes first,** on the output of Twig functions, with three arms: no facts, the
   table, and the model with the source of the called function.
5. **Only the names that can hide a weakness move,** in the [order below](#which-names-move-first).
   The other names stay where they are.

## The answer in short

The scanner needs such facts. Without them the result is right and of little use: in the sample
application vuln-symfony all 15 escaped Twig fields are `unknown` when two function names are
removed ([#788](https://github.com/zazzcode/zazzles/pull/788)).

A table is the right place for **what a named thing does**. It is the wrong tool for two other
jobs, and this session's bugs came from those two:

- **Whether a name at a place is that thing.** A parameter named `app`, a project function named
  `htmlspecialchars` and a destructured `escape` each got the credit of the real one
  ([#768](https://github.com/zazzcode/zazzles/issues/768),
  [#809](https://github.com/zazzcode/zazzles/issues/809),
  [#808](https://github.com/zazzcode/zazzles/issues/808)). A table keyed by spelling makes this
  worse. The reader must prove the origin, and without proof there is no fact.
- **How code can be written.** A list of forms is never complete
  ([what failed](../learnings/tried-and-dropped.md#finding-the-weak-code)). A row describes a
  package and a symbol. It never describes a form of code.

The format matters least. The parts that matter are the closed kinds, the binding by origin,
the proof by direction and the check of each row.

**Against the [Bitter Lesson](../standards/design-principles.md#the-bitter-lesson).** A table is
a rule made by hand, and such rules lose to general methods. So the table is the last layer and
stays small. The general rules come first for each kind, a missing row costs precision and never
a record, and the trial measures the table against the general method: the model that reads the
source of the called function.

## The need

**The pattern, without a name.** The scanner meets a call or a name whose code it does not read,
and a result depends on what that code does. Today the answer is a name written into the Go code
of one reader.

In one day of bug fixing the same need came up in six shapes:

| Need | Example | Issue or draft |
| --- | --- | --- |
| What a template function writes | `encore_entry_script_tags` writes complete elements | [#788](https://github.com/zazzcode/zazzles/pull/788) |
| Which value passes escaping | Handlebars `SafeString`, Jinja and Django `Markup`, Twig `Markup` | [#804](https://github.com/zazzcode/zazzles/issues/804), [#300](https://github.com/zazzcode/zazzles/issues/300), [#819](https://github.com/zazzcode/zazzles/issues/819) |
| Which name is a trusted encoder, converter or builtin | `escape-html`, `Number`, `htmlspecialchars`, `intval` | [#808](https://github.com/zazzcode/zazzles/issues/808), [#809](https://github.com/zazzcode/zazzles/issues/809) |
| Which call gives a root or a guard of a framework | Flask `send_from_directory`, Express `res.sendFile` with `root` | [#768](https://github.com/zazzcode/zazzles/issues/768), [#818](https://github.com/zazzcode/zazzles/issues/818), [#821](https://github.com/zazzcode/zazzles/issues/821) |
| Which argument is the template and which the data | `render_template_string(source=…)`, `render(view: …)` | [#766](https://github.com/zazzcode/zazzles/issues/766), [#798](https://github.com/zazzcode/zazzles/issues/798) to [#802](https://github.com/zazzcode/zazzles/issues/802) |
| What an unread call does at all | `Storage::put`, `$client->send(…)` | [#329](https://github.com/zazzcode/zazzles/issues/329) |

Each repair of this session ended with the same positive rule: **credit only what was read**
([#779](https://github.com/zazzcode/zazzles/pull/779),
[#781](https://github.com/zazzcode/zazzles/pull/781)). This proposal keeps that rule and says
what "read" means for a library: the origin of the name was read, and the fact about the library
was checked against the library.

## The evidence: what the readers hold today

A script and a reading of the four readers and the shared core gave these numbers. A **site** is
one function or one table. A **name** is one quoted word that names code outside the scanner.
The method, its limits and every site are in the
[inventory](../evaluation/unread-code-facts-inventory.md). Treat each number as approximate: the
kind of a site was read from its file and its function, not from each line.

| Kind of fact that the name encodes | `langjs` | `langpy` | `langphp` | `langjava` | `parse` | All |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| A call is an operation, with its operand | 97 / 437 | 38 / 246 | 59 / 295 | 11 / 28 | 2 / 2 | 207 / 1,008 |
| A call renders a template: template and data | 16 / 52 | 6 / 26 | 2 / 5 | 1 / 2 | 0 / 0 | 25 / 85 |
| What a function or filter of a template writes | 0 / 0 | 0 / 0 | 2 / 67 | 0 / 0 | 0 / 0 | 2 / 67 |
| A value passes escaping | 3 / 13 | 3 / 9 | 2 / 5 | 0 / 0 | 0 / 0 | 8 / 27 |
| A call escapes or sanitizes for a place of use | 9 / 17 | 3 / 5 | 2 / 12 | 0 / 0 | 0 / 0 | 14 / 34 |
| A result cannot carry the text of the request | 18 / 116 | 3 / 10 | 5 / 69 | 0 / 0 | 0 / 0 | 26 / 195 |
| A result keeps the content of an argument | 18 / 73 | 16 / 99 | 6 / 45 | 0 / 0 | 3 / 28 | 43 / 245 |
| A check, an exit or a root of a framework | 30 / 69 | 9 / 36 | 11 / 29 | 0 / 0 | 1 / 3 | 51 / 137 |
| A value is decided before a request arrives | 6 / 14 | 4 / 16 | 4 / 21 | 0 / 0 | 0 / 0 | 14 / 51 |
| **These nine kinds** (sites / names) | **197 / 791** | **82 / 447** | **93 / 548** | **12 / 30** | **6 / 33** | **390 / 1,849** |

The same count found 293 sites with 957 names for request inputs, entries, access rules and data
models of frameworks, and 201 sites with 686 names for the language itself and for public
standards. Those are [outside this proposal](#what-this-proposal-does-not-cover).

What the inventory shows:

- **Most names add records. Fewer credit a protection.** 240 sites with 1,120 names say "this is
  an operation", "this renders a template" or "this value is trusted markup". 150 sites with 729
  names can move a record toward Protected. Every bug of this session that gave a wrong
  protection is in the second group. The lost records of the render calls
  ([#766](https://github.com/zazzcode/zazzles/issues/766),
  [#798](https://github.com/zazzcode/zazzles/issues/798) to
  [#802](https://github.com/zazzcode/zazzles/issues/802)) are in the first.
- **Many names belong to the language.** At least 190 of the PHP names are in PHP's own list, and
  at least 174 of the Python names are in the standard library. A language's own list is closed
  and changes slowly. A list of third-party packages is open.
- **Part of this is already data.** `scan/internal/analysispacks` holds 91 operation contracts
  and 33 protection forms. The protection forms are a table of library, methods, contexts and
  effect, and tests compare the table with the recognizers in both directions
  ([specification](../specifications/scan/remediation-evidence/03a-protection-catalog.md)). They
  cover JavaScript and TypeScript only.
- **Each reader finds the origin of a name in its own way, and in several places.** The table in
  the [inventory](../evaluation/unread-code-facts-inventory.md#how-a-reader-knows-where-a-name-comes-from-today)
  lists them with the known gap of each.
- **The shared core has one table that decides by spelling.** `pathTransformKinds`
  (`scan/internal/parse/path_claims.go:47`) maps the last member name of a callee to a kind, for
  names of JavaScript and Python together.

## Two problems, not one

| | Question | Who can answer it | What went wrong this session |
| --- | --- | --- | --- |
| **Binding** | Is the name at this place the thing that the fact is about? | Only the reader: it knows the scopes and the imports of its language | A name was trusted by its spelling: [#768](https://github.com/zazzcode/zazzles/issues/768), [#808](https://github.com/zazzcode/zazzles/issues/808), [#809](https://github.com/zazzcode/zazzles/issues/809) |
| **Content** | What does the thing do? | Nobody inside the scan: the code is not read | A fact was a little wrong: the two Encore functions "count as exactly one element, but they can write none" (review pass 3 of [#788](https://github.com/zazzcode/zazzles/pull/788)) |

A table answers the second question. It cannot answer the first one. So the design has two
parts, and the binding part is the one that the positive rule of this session asks for.

## The options

Every option is compared on the same points. "Credit" means that a record moves toward
Protected.

| Point | A. Facts as data | B. Read the library's source | C. Ask the model, and keep the answer | Null. No facts | D. Proposed |
| --- | --- | --- | --- | --- | --- |
| Can a wrong fact credit a protection that the code does not have? | Yes, when a row is wrong or is bound by spelling | Yes, when the reading is wrong. Proving what a function returns lost records in three reviews | Yes. The nearest test had 8 wrong claims in 39 functions | No. Nothing is credited | Only when a checked row is wrong. A model answer and a name without a proven origin credit nothing |
| Who adds a fact, and how is it reviewed? | A pull request with the row and its check | Nobody. It is computed | The model. A person corrects a saved answer | Nobody | A pull request with the row and its check. The model and the gaps of scans propose rows |
| How is a fact proven? | A check against the real library, and fixtures | By the reading itself | By sampling answers | Not applicable | The check against the real library for a crediting row. Fixtures for every row |
| What happens when a library changes? | The row has a version range. Outside it there is no fact | It follows the installed version | The answer is tied to a version. It must be asked again | Nothing | The version range. Outside it the result is that of Null |
| Model calls and tokens | None | None. More scan time | One request for each called function and kind, in each scan or once | None | None for the table. The two existing questions for the adding kinds |
| One rule for every language? | Yes, when the kinds are shared | No. Each reader reads its own language, and builtins have no source in that language | Yes. One question | Yes | Yes for the kinds, the lookup and the saved field. Each reader finds the origin |
| What does the report show when a fact is missing? | `unknown` and a gap that names the callee | `unknown` and a gap | `unknown` when the model cannot tell | `unknown` and a gap, everywhere | `unknown` and a gap that names the callee |
| Fit with the packages | The catalog in `analysispacks` exists | The walk leaves out `vendor` and `node_modules` | Two closed questions about unread code exist | Removes code | It extends the catalog. No new package |

**A. Facts as data.** This is what the protection-form catalog does for six JavaScript packages,
and what `storePackages` does for `mongodb`. It works when a row names a package and a general
kind. It fails when rows turn into a list of the methods and forms of each library: 683 lines of
driver forms found 0 of 30 on code they were not written for
([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected)).

**B. Read the library's source.** It needs the installed packages, and none of our samples has
them ([other ways that were rejected](../learnings/report-shared-code-middleware/the-weak-line.md#other-ways-that-were-rejected)).
[The walk](../../scan/internal/walk/walk.go) leaves out `node_modules` and `vendor`. It can never
work for `htmlspecialchars`, `Number` or `len`, which have no source in the scanned
language. Where the source is there, following it adds records inside the library, which is
safe. Deriving a credit from it is the attempt to prove what a function's result contains, which
was dropped after three reviews and an exponential run time
([following calls](../learnings/detection-generalization/following-calls.md#what-it-teaches)). B
has one good use: a person or an agent reads the tagged source to **check a row**, as the builder
of [#788](https://github.com/zazzcode/zazzles/pull/788) did for the Encore bundle.

**C. Ask the model.** For facts that add a record this is the preferred way, and part of it
exists: `resolve_named_operation` asks whether a call known by its name is the operation, and
`resolve_unread_calls` asks what calls that were not followed let through
(`scan/internal/analysispacks/named_operation.go`, `unread_calls.go`). Issue
[#329](https://github.com/zazzcode/zazzles/issues/329) asks for one question for each called
function in place of word lists. For facts that credit, three findings speak against it:

- Protected needs evidence that the scanner read
  ([facts are true of the lines they cite](../standards/scan-design.md#facts-are-true-of-the-lines-they-cite)).
- A model must not judge code that it is not shown
  ([send everything the answer depends on](../standards/decision-model-requests.md#send-everything-the-answer-depends-on)).
- A question on what a function does had 8 wrong claims in 39 functions, where the limit was
  10 % ([the test](../learnings/detection-generalization/middleware-behavior-questions.md)).

A file of saved answers is also a new saved format, and an answer "this is no operation" in it
would close a record without a request. Today there is no cache between runs
([pipeline](../architecture/README.md#pipeline)). So no such file is proposed. If the owner wants
one later, this is its shape:

| Point | Answer |
| --- | --- |
| Key | Ecosystem, package, locked version, namespace, symbol, kind of fact, judge model and version of the question. An answer of one model is not that of another ([one judge per scan](../standards/scan-design.md#one-judge-per-scan)) |
| What it may hold | Answers that add. An answer that closes a record or credits a protection is asked again in each scan, or becomes a checked row |
| How an answer is verified | A person or an agent reads a sample of answers against the tagged source. An answer that passes becomes a row with its check |
| What an offline scan does | It asks nothing. The general records stay with `not_run`, and no saved answer credits anything |

**Null.** It is the base line, and it has a measured cost:

| Measured | Result |
| --- | --- |
| vuln-symfony without the two Encore names ([#788](https://github.com/zazzcode/zazzles/pull/788)) | 15 of 15 escaped Twig fields `unknown`. With them 9 keep their credit |
| The Django sample with every unread result kept `unknown` ([#300](https://github.com/zazzcode/zazzles/issues/300)) | 122 records became 212: 90 more in Review |
| Safe `send_from_directory` forms after [#781](https://github.com/zazzcode/zazzles/pull/781) ([#818](https://github.com/zazzcode/zazzles/issues/818)) | Review where `stage` said Protected |

Without the builtins of the language, no record behind `htmlspecialchars` or `intval` could be
Protected. That was not measured.

**D. The combination that is proposed.** A is the place of facts. C proposes rows and judges the
adding kinds at scan time, as it does today. B checks a row before it is merged. Null is what
every reader falls back to when a name has no proven origin or no row. The
[trial](#the-trial-before-a-decision) measures D against Null and against the model that reads
the source of the called function, which is the general method that the
[Bitter Lesson](../standards/design-principles.md#the-bitter-lesson) asks us to compare.

## The design

### Words

| Word | Meaning |
| --- | --- |
| **Unread code** | Code that a call runs and that the scanner did not read: a library, a framework, a builtin of the language |
| **Fact** | One statement of a closed kind about what a named piece of unread code does |
| **Row** | One fact in the table, for one symbol of one package |
| **Origin** | Where a name at a place comes from: the language itself, or a symbol of a package, with the proof |
| **Credit** | An effect that removes a dependency, a gap or an uncertainty, so that a record can move toward Protected |
| **Add** | An effect that only adds a record, a dependency or a `raw` |

### The kinds of fact

The list is closed. Each kind means the same in every language
([design principle 2](../standards/design-principles.md#2-one-rule-for-every-programming-language)).
A kind is allowed only where the general steps of
[when something is not detected](../standards/general-detection.md#when-something-is-not-detected)
cannot give the result. The last column says which general rule comes first.

| Kind | Meaning | Fields | Effect | Without the fact | The general rule that comes first |
| --- | --- | --- | --- | --- | --- |
| `operation` | A call on a value of this origin is an operation of one family | `family`; for a symbol also `operand` | Adds | The general records stay. A named operation keeps its question | SQL by its text, and one row for a package with the model's answer on what the call does (steps 1 and 3) |
| `render` | The call renders a template. One slot is the name or the text of the template, one is the data | `template`, `template_is`, `data` | Adds | The call is recorded with a gap at the call | A request value in any argument of a call that compiles template text ([#802](https://github.com/zazzcode/zazzles/issues/802)). The slots cannot be asked |
| `trusted_markup` | The result is a value that an escaping output writes as it is | `engine` | Adds: `raw` in place of `unknown` | A value with a step that was not read is `unknown` at an escaping output | The rule of [#819](https://github.com/zazzcode/zazzles/issues/819), which needs no name of a wrapper |
| `carries` | The result holds the content of the named slots and of nothing else | `from` | Credits: it removes the other arguments and the gap of an unread call | The result holds every argument, and the gap stays | None |
| `encodes` | The result is one argument, encoded or sanitized for the named places of use | `from`, `contexts` | Credits | Protection `unknown`. The model sees the call | None |
| `independent` | The result holds no text of its arguments beyond one class | `class`: number, boolean, digest, length, random | Credits | The result holds every argument | None |
| `writes` | In a template, the call writes plain text that the engine escapes, or zero or more complete elements | `output`: `text`, `balanced_markup` | Credits: the fields after it keep their place | The place after it is lost, and later escaped fields are `unknown` | Follow what the page writes while each piece is known ([#786](https://github.com/zazzcode/zazzles/pull/786)) |
| `contains` | The call refuses an operand that leaves the directory in another slot | `root`, `operand` | Credits | The path is raw | None |
| `settled` | The value is decided before a request arrives | none | Credits, together with another fact | The value is not settled | The forms that the reader reads ([#781](https://github.com/zazzcode/zazzles/pull/781)) |
| `stops` | The call does not return | none | Credits: a check before it holds on every way | The branch is no exit | `return`, `throw` and `exit` of the language are read as syntax |

Three points about this list:

- **`balanced_markup` is a property, not a sample text.** Draft
  [#788](https://github.com/zazzcode/zazzles/pull/788) models the Encore functions as one
  `<script>` element, and review pass 3 found that they can write none. The kind says "zero or
  more complete elements". In HTML text the place stays as it was. At any other place the place
  is lost.
- **What a check accepts is not a kind.** The texts of `guardSemantics`
  (`scan/internal/analysispacks/guard_contracts.go:27`) go to the model, which decides whether a
  check is enough ([how far to trace](../standards/tracing.md#how-far-to-trace)). They stay as
  they are.
- **No kind says "safe".** Each kind states what the code does. The policy of the family decides
  what follows.

### The format, and where the table lives

**Recommended: typed rows in Go in `scan/internal/analysispacks`, one file for each ecosystem,
with a generated page in `docs/scan/`.** This is the form that the protection-form catalog has
(`scan/internal/analysispacks/protection_forms.go`, with the generated
[protection forms](../../docs/scan/protection-forms.md)).

| Format | For | Against |
| --- | --- | --- |
| **Typed rows in Go, as the catalog today** | The compiler closes the list of kinds. A row can name a contract ID as a constant. No parser and no new saved format. The digest of the catalog exists (`ProtectionCatalogDigest`) | A project cannot bring rows of its own |
| A YAML file in the binary | A person who knows the library and not Go can review it. A project file can have the same form, as `.zazzles/policies/sensitive-data-fields.yaml` has ([reader](../../internal/sensitivefields/load.go)) | A loader, strict decoding and a test must do what the compiler does. Needed only when a second writer of rows exists |
| A text file with one name on a line | Simple. `php_builtins.txt` is one | It cannot hold a kind, a slot or a version. It leads to a list of spellings |
| TOML | None over YAML here | The repository has no TOML reader |

The fields below map one to one to YAML. So the table can move to a file when the owner allows a
[project file](#open-questions-for-the-owner) or rows that a run proposes. Until then a file
format is a part to build that nobody needs yet
([elegant before complex](../standards/design-principles.md#3-elegant-before-complex)).

The table ships with the scanner. Nothing is installed in a target application: the operator
runs the scanner, and the installer brings the remediation framework. If the Agent shows the new
saved field, its meaning must reach the target through the installer
([reaching a target application](../standards/scan-design.md#reaching-a-target-application)).

### What a row holds

| Field | Content | Closed? |
| --- | --- | --- |
| `id` | Ecosystem, package, symbol and kind, joined | Unique |
| `ecosystem` | The language itself (`php`, `javascript`, `python`, `java`) or a package registry (`composer`, `npm`, `pypi`, `maven`) | Yes |
| `package` | The name as the manifest writes it. Empty for the language itself | No |
| `versions` | The range for which the row was checked. Required for a crediting row of a package | Range syntax |
| `namespace` | Where the symbol lives: `function`, `method`, `class`, `constant`, `template_function`, `template_filter` | Yes |
| `symbol` | The name as the package exports it. A package row of `operation` has none | No |
| `kind` | One of the ten kinds | Yes |
| The fields of the kind | For example `from`, `contexts`, `output`, `root` | Yes, for each kind |
| `source` | A public address of the tagged source or of the documentation | Required for a crediting row |
| `checked` | How the row was checked (`run` or `source`), for which versions and when | Required for a crediting row |

A **slot** names one argument in a neutral way: its position, its parameter name, or a key of an
option object. The reader maps the arguments of a call to slots once. Issue
[#798](https://github.com/zazzcode/zazzles/issues/798) asks for that single reading in PHP.

### Three worked rows

The values are examples. No row here was checked against its library in this session.

```go
// PHP and Twig: what a function of a template writes. Need of draft #788.
{ID: "composer/symfony/webpack-encore-bundle/encore_entry_script_tags/writes",
	Ecosystem: Composer, Package: "symfony/webpack-encore-bundle", Versions: ">=2.0 <3.0",
	Namespace: TemplateFunction, Symbol: "encore_entry_script_tags",
	Kind: Writes, Output: BalancedMarkup,
	Source: "the tagged source of the Twig extension of the bundle", Checked: Check{How: "source"}},

// JavaScript: a call that encodes. The same content as the row xss.js.escape-html today.
{ID: "npm/escape-html/default/encodes",
	Ecosystem: NPM, Package: "escape-html", Versions: ">=1.0.3 <2.0",
	Namespace: Function, Symbol: "default",
	Kind: Encodes, From: Slot{Position: 0}, Contexts: []string{"html_text", "html_attribute"}},

// Python: a root that a framework enforces. Need of #768 and #818.
{ID: "pypi/flask/send_from_directory/contains",
	Ecosystem: PyPI, Package: "flask", Versions: ">=2.0 <4.0",
	Namespace: Function, Symbol: "send_from_directory",
	Kind: Contains, Root: Slot{Position: 0, Name: "directory"}, Operand: Slot{Position: 1, Name: "path"}},
```

How each one binds:

| Row | The reader must show | No fact when |
| --- | --- | --- |
| Encore | The `composer.json` of the project that owns the template requires the package, in a version inside the range. The reader read every Twig function that the project defines, and none has this name | A project function or a macro has the name, the template imports macros, or the package is not required |
| `escape-html` | The called name is bound by an import of `escape-html` that the reader resolved, and nothing binds the name again before the call | `const { escape } = req.app.locals` or a parameter hides it ([#808](https://github.com/zazzcode/zazzles/issues/808)) |
| `send_from_directory` | The called name resolves to `flask.send_from_directory` through the imports. The credit also needs the directory to be `settled` | The name is a parameter or a local, or the directory comes from the request ([#768](https://github.com/zazzcode/zazzles/issues/768)) |

A row of the language itself has no package and no version, for example `intval` of PHP with
`Kind: Independent, Class: Number`. Its binding is the test "this call is the builtin" that
[#809](https://github.com/zazzcode/zazzles/issues/809) asks for.

One example for each of the other kinds:

| Kind | Example origin | Language |
| --- | --- | --- |
| `operation` | The package `mongodb`, family document query. This is `storePackages` today | JavaScript |
| `render` | `flask.render_template_string`: the template text is slot 0 or `source`, the data are the keywords | Python |
| `trusted_markup` | The class `SafeString` of `handlebars`; `markupsafe.Markup` | JavaScript, Python |
| `carries` | `trim` of PHP: the result holds slot 0 | PHP |
| `independent` | `intval` of PHP; `Number` of JavaScript; `len` of Python | All three |
| `settled` | `process.cwd` of Node; `os.getcwd` of Python | JavaScript, Python |
| `stops` | `flask.abort`; `process.exit` | Python, JavaScript |

### What a row may not hold

- **No form of code.** No pattern, no wildcard in a name, no name of a variable or a receiver,
  no shape of a call.
- **No name without an origin.** A symbol always has a package, or it is the language's own.
- **No condition on a value.** Where the effect depends on an argument, as with the flags of
  `htmlspecialchars`, the reader keeps that reading and its gap. The row holds what is true of
  every call.
- **No verdict.** No status, no severity, no confidence, no "safe", no text for the model.
- **No name of a sample:** no application, route, file or field
  ([general patterns](../standards/general-detection.md#general-patterns-not-sample-fixes)).
- **No code of the project.** Project code is read. Where it is not, it stays `unknown`.
- **No second kind.** One row, one fact.
- **No crediting row of a package without a version range, a source and a check.**

### How a reader binds a name to a row

The reader gives the shared lookup an **origin**. The origin is a small shared type in
`scan/internal/analysis`, because it is saved with the record.

| Field | Content |
| --- | --- |
| Ecosystem, package, namespace, symbol | As in a row |
| Version | The locked or exact version that the reader read from the manifest of the project, or none |
| Proof | `language`, `import` or `manifest`, as below |
| Evidence | The line of the import or of the manifest |

| Proof | Meaning | Example |
| --- | --- | --- |
| `language` | The name is the language's own at this place. No definition of the project, no import and no local binding can be meant | `intval(…)` in a file of a namespace that declares no `intval` and imports none |
| `import` | An import that the reader resolved binds the name to the package, and nothing binds it again before this place | `from flask import send_from_directory` |
| `manifest` | The language has no import for this name. The manifest of the project that owns the file declares the package, and the reader read every place where the project can define such a name | A Twig function of a bundle |

Rules of the binding:

- **Accept only the binding forms that the reader reads.** Any other form gives no origin. This
  needs no list of the ways in which a name can be hidden, as
  [#808](https://github.com/zazzcode/zazzles/issues/808) says, and it is how `nameAt` of draft
  [#781](https://github.com/zazzcode/zazzles/pull/781) treats `with`, `match` and `:=`.
- **One function for each reader, used by every credit.** Today the same question is answered in
  several places of a reader, and some of them compare text. The algorithm is the reader's own.
  The result has the same type in every language.
- **The manifest is that of the project which owns the file.** When two projects in the
  repository can own it, there is no origin. Settings of another application once made a raw
  page Protected
  ([the shortcut](../learnings/held-back-findings/asking-about-a-page.md#the-shortcut-that-caused-both-boulders)).
- **The version comes from a lock file or an exact requirement.** A crediting row of a package
  applies only when that version lies inside the range of the row. Rows that move from today's
  code are an [open question](#open-questions-for-the-owner), because the catalog credits
  `sanitize-html` today when the project declares only a range.

### Precedence and conflicts

1. **A definition of the project wins.** When the project defines the name, the reader reads
   that code, and no row applies.
2. **A nearer binding wins:** a parameter, a local, an import of another package.
3. **No proven origin, no fact.** The result is what an unread call gives today.
4. **Two rows for one origin and kind make the table invalid.** The scanner refuses to start,
   as it does for an invalid catalog
   ([selection contract](../architecture/analysis-packs.md#descriptor-and-selection-contract)).
5. **The reader's own reading wins over a row.** A call whose arguments the reader cannot map to
   the slots of the row gets no fact and a gap at the call.

### The safety rule

**A fact may only add precision.** Without a crediting row the record is still there, with
`unknown` and a gap that names the callee. An adding row can only add a record, a dependency or
a `raw`.

| The row | Proof that the reader needs | Check that the row needs | From the model at scan time? |
| --- | --- | --- | --- |
| Adds (`operation`, `render`, `trusted_markup`) | An origin with any of the three proofs | Fixtures | Yes. This is what the two closed questions do today |
| Credits (the other seven kinds), language itself | Proof `language` at this place | Fixtures and a check against the language | No |
| Credits, a package | Proof `import` or `manifest` at this place, and a version inside the range | Fixtures and a check against the real library for the range | No |

Three more rules:

- **A crediting fact is a change that moves records toward Protected.** The slice that adds it
  shows every such record with the table off and on, and the owner accepts them, as for
  decision 3 of [#788](https://github.com/zazzcode/zazzles/pull/788)
  ([following more code only adds records](../standards/tracing.md#following-more-code-only-adds-records)).
- **A spelling may deny a credit. It may never give one.** `pyTrustedHTMLName`
  (`scan/internal/langpy/calls.go:302`) takes an unread call for trusted markup when the last
  part of its name is `Markup`, `mark_safe`, `SafeString` or `SafeText`. That is the safe
  direction and may stay.
- **A fact is saved, not sent.** It reaches a request only when a specification says so, with a
  new wire version and a paid measurement
  ([keep proven facts in the record](../standards/decision-model-requests.md#keep-proven-facts-in-the-record)).

### How a row is tested

| Test | What it shows | Where it runs |
| --- | --- | --- |
| **Three programs for each row and reader,** made by one generator for each namespace: the name bound, the name defined by the project, and the same spelling from another package | The row binds by origin and not by spelling | CI |
| **A check against the real library** for each crediting row: generated inputs, and the property that the kind claims. For `encodes` no markup character is left. For `writes` the HTML parser is in the same state after the output. For `contains` an operand that leaves the root is refused | The content of the row is true for the checked versions | A separate job with pinned versions, or by hand with the result recorded in `checked`. This session compared with the real EJS, Handlebars, Twig and parse5 in this way |
| **One program for each kind in each reader that has a row of it** | The same kind gives the same saved facts in every language | CI |
| **The table itself:** closed kinds, unique IDs, no two rows for one origin and kind, every crediting row with range, source and check | The rules of this page hold | CI, at build and at start |
| **Off and on:** every fixture and every saved sample scanned with the crediting rows off and on | No record is lost, and each record that moves toward Protected is listed | CI for fixtures; by hand for samples ([how to compare](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on)) |
| **Both directions,** as `TestProtectionCatalogBijection` does today | A reader accepts nothing of a moved kind that the table does not list | CI |

A test of a kind covers at least three packages, one of them made up
([the general rule first](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)).

### What the report and the saved results show

- **On the record.** One new optional field on the candidate use, `declared_facts`: for each fact
  that the record rests on, the ID of the row, the kind, the origin with its proof and version,
  and the place of the call. The field is additive. Both saved readers learn it in the same
  change ([saved records are contracts](../standards/scan-design.md#saved-records-are-contracts)).
  The Agent checks its structure only, because it does not know the table.
- **For the run.** One summary in `findings.json`, as `sensitive_fields` is today: the version
  and the digest of the table and the number of rows. `scan-run.json` gets no new field.
- **In the views.** A record that rests on a crediting fact says so in one line: the package,
  the symbol, what the fact states and the checked range.
- **When a fact is missing.** The record has `unknown` and the gap of an unread call, as today.
  The gap names the callee, so the callees that cost the most records can be counted from a
  saved report. That count is the input for the next rows.
- **Requests.** A record whose facts do not change keeps its request bytes. Moving a name from
  code to the table must change no byte (`TestArchitectureBaseline`).

### How the table stays small

1. **The kind comes with its general rule.** The [table of kinds](#the-kinds-of-fact) names the
   rule that is tried first.
2. **A row needs a reason and a check.** The pull request says which scan showed the gap, why the
   general steps do not close it, and how the row was checked. A measurement may name a sample.
   The row may not.
3. **A package before its symbols.** For `operation`, one row for the package comes first, as for
   `mongodb`. The model says what a call does. A symbol row is for the language itself and for a
   slot that a question cannot compute.
4. **Rows follow demand.** A row is added for a callee that a scan of a real application shows
   in its gaps, not for a library that somebody thinks of.
5. **The stop rule.** When a third row of one kind is asked for one package, stop. Ask whether
   the package declares the fact itself (Twig functions declare `is_safe`), or whether a closed
   question fits better ([nothing fragile](../standards/design-principles.md#4-nothing-fragile)).
6. **A kind enters the code with its first row.** The list of ten is the design. No kind is
   built before a row needs it ([anti-slop rules](../standards/code-structure.md#4-anti-slop-rules)).
7. **Every pull request with a row states the number of rows** for each kind and ecosystem.

### Language-specific conditionals

Every language-specific conditional in shared code needs a
[justification in the contract](../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles).
The table changes where such choices stand:

- **A row is data.** The rule that selects it, "a row binds only in code of its ecosystem", is
  justified once, in the contract of the table.
- **A row cannot bring a behavior of its own.** The effect of a kind is defined once for every
  language. So a row is no policy exception in a table.
- **The shared lookup has no branch on a language.** It gets an origin and returns rows.
- **Two things stay language-specific, each with its reason in the contract:** how a reader finds
  the origin, because the language defines scopes and imports, and how a reader applies a typed
  fact to its own values.
- **The test of principle 2 applies.** With the same origin and the same facts, changing only the
  name of the ecosystem must change no status, confidence, limit, reason, order or advice.

### Where the code lives

| Part | Package | Why |
| --- | --- | --- |
| The rows, the kinds, the lookup, the validation, the digest | `scan/internal/analysispacks` | It owns "what a library operation does", which "applies only after its binding is verified" ([terms](../architecture/README.md#analyzer-terminology)). It imports no reader |
| The origin and the saved reference to a fact | `scan/internal/analysis` | Shared records, without Tree-sitter |
| Finding the origin, mapping arguments to slots, applying a fact | Each language package | Reading stays in the reader ([where a rule belongs](../architecture/README.md#where-a-rule-belongs)) |
| Nothing | `scan/internal/parse` | No shared lookup of names is added |

No package is new, and no file moves.

**The Language Adapters proposal** made tables of syntax answers the structure of every language
package, and the owner declined it after a trial that proved too fragile
([outcome](language-adapters.md#outcome)). This proposal has no table of syntax and changes no
package structure. One thing is alike, and it is the main risk: every reader must answer the
same question, here "where does this name come from". The readers answer it with the lookups
that they have.

**The shared symbol index** was not built on 2026-12-25. It is to be taken up again when a second
user of the lookup needs it ([when to build it](shared-symbol-index.md#when-to-build-it)). This
proposal does not need it. If the trial shows that a reader cannot give the origin with its own
lookup, that is such a second user, and the owner decides again.

## Which names move first

The proposal does not ask to move every name. A move is worth its risk only where a wrong name
can hide a weakness, or where two readers hold the same fact.

| Order | What moves | From | Why first |
| ---: | --- | --- | --- |
| 1 | The output of Twig functions and filters: 30 names, among them the two of Encore | `scan/internal/langphp/twig_write.go:115` to `127` | The open decision of [#788](https://github.com/zazzcode/zazzles/pull/788). One kind, one reader, a real sample with a measured base line |
| 2 | The encoders, converters and tests of PHP itself: about 60 names in the arms that credit | `scan/internal/langphp/calls.go:140` to `267`, `guards.go:26` | One test "this call is the builtin" for every credit closes the class of [#809](https://github.com/zazzcode/zazzles/issues/809) |
| 3 | The trusted names of JavaScript: the six library rows of the catalog, `Number`, `Object.hasOwn`, `encodeURIComponent`, `process.cwd`, `__dirname` | `scan/internal/langjs/xss_protection.go:175`, `js_summary_witness.go:341`, `path_modeled.go:103` | The rows exist. One origin function for every credit closes the class of [#808](https://github.com/zazzcode/zazzles/issues/808) |
| 4 | The roots that a framework enforces: `send_from_directory` and `sendFile` with `root` | `scan/internal/langpy/path.go:269`, `scan/internal/langjs/path_node.go:256` | The first kind with rows in two languages. It shows whether the kind is really shared |
| Later | Trusted markup for each engine, with the shared judgment of [#819](https://github.com/zazzcode/zazzles/issues/819) | Three readers | It needs the measurement that [#300](https://github.com/zazzcode/zazzles/issues/300) asks for |

What does not move: the 1,008 names of operations, which add records and are mostly the
language's own; the entries, inputs, access rules and data models of frameworks; the words of
grammars and of public standards.

## The trial before a decision

**Question.** Does the table give the credits that Null loses, with no wrong credit? How far does
the model get when it reads the source of the called function?

| Arm | What it does |
| --- | --- |
| **N** | No names of packages in the Twig reader. An unread function ends the known part of a page |
| **T** | The rows of step 1, bound by the manifest |
| **M** | No rows. For each distinct unread function whose source is in the tree, one closed question with that source: does it write only complete elements, only text that the engine escapes, or something else |

- **Samples.** vuln-symfony, which has 15 escaped and 3 raw Twig fields. One more Symfony
  application of the series. Generated pages against the real Twig and parse5, with the
  generators of the reviews of [#788](https://github.com/zazzcode/zazzles/pull/788). Arm M needs
  the packages of the sample installed in the sample's own folder.
- **Counted for each arm.** Escaped fields that are `encoded` and that are `unknown`. Credits at
  a wrong place, against the real engine. Raw records that changed. Records nearer to Protected
  than on `stage`, one by one. Rows needed, or requests and tokens. Scan time.
- **The pass rule, fixed before the first run.** T passes with no wrong credit on the generated
  pages, no changed raw record, and at least the 9 fields of #788 credited with the names gone
  from the Go code. M passes with no wrong credit and at least as many credited fields as T.
- **Cost.** Arms N and T are offline. Arm M needs paid requests on `gemini-decision-1`: one for
  each distinct unread function, and the same number for a neutral control. The exact count is
  written before the first request. It needs the owner's word, because it is no judged scan
  ([experiments](../standards/scan-design.md#experiments-and-measurement)).
- **Then two more languages.** `encodes` in JavaScript and `contains` in Python, offline. The
  list of kinds is called shared only after three readers used it.

What the trial decides: T passes and M fails, build the table. Both pass, compare rows against
requests, and prefer the model where its cost is acceptable. T fails, keep Null and decide on
the two names of #788 alone.

## The first slice

**The output of Twig functions as facts.** It can be built and judged alone, after
[#788](https://github.com/zazzcode/zazzles/pull/788) is merged.

- The type of a row, the lookup and the validation in `analysispacks`, with the one kind
  `writes`.
- The origin with the proof `manifest` in `langphp`, from the project that owns the template.
  The PHP reader reads neither `composer.lock` nor `config/bundles.php` at this commit. The
  slice adds the reading of the locked version.
- The names of `callWrite` become rows. `raw` and `escape` stay in the reader: they are the
  language of Twig, and their effect depends on an argument.
- `declared_facts` on the record, in both saved readers.
- Accepted when: vuln-symfony has the records of the head of #788. A project function with the
  name of a row gets no fact. A project without the package gets no fact. A version outside the
  range gets no fact. The generated pages show no wrong credit.

## The five questions

The [five questions](../standards/design-principles.md#before-you-build-five-questions), answered
for this design:

1. **Which pattern is this?** The scanner meets a call or a name whose code it does not read, and
   a result depends on what that code does.
2. **Which rule finds it, and which three cases show that?** An unread callee gives `unknown` and
   a gap that names it. A fact of a closed kind applies only when the reader proves the origin of
   the name, and a crediting fact also needs its check. The cases: a Twig function of a bundle
   (`writes`), a PHP builtin that a project function hides (`encodes`,
   [#809](https://github.com/zazzcode/zazzles/issues/809)), and a Flask call whose application is
   a parameter (`contains` with `settled`, [#768](https://github.com/zazzcode/zazzles/issues/768)).
3. **Does it hold in every language?** The kinds, the lookup, the precedence and the saved field
   are shared, and `analysispacks` owns them. Finding the origin needs language-specific reading,
   because each language defines its scopes and imports.
4. **What is the simplest version, and what is lost with it?** Null: no facts. It loses 15 of 15
   credits in vuln-symfony and every protection behind a builtin. The next simplest is the first
   slice: one kind, one reader.
5. **How does it fail, and does somebody see it?** See the next section.

## Risks, and who sees a failure

| How it fails | Who sees it |
| --- | --- |
| **A row is wrong,** and a weakness is credited | The check against the real library, before the merge. After it, `declared_facts` on the record names the row |
| **A name is bound wrongly** | The three generated programs for each row and reader. A binding form that is not read gives no origin |
| **The library changes** | The version range. Outside it the fact does not apply, and the gap is visible |
| **A manifest of another project is read** | The rule of the owning project, with a test of two projects in one repository |
| **The table grows into a list** | The count of rows in each pull request, the check that each row costs, and the stop rule |
| **The origin functions of the readers drift apart** | The test of one kind in every reader. This is the risk that ended the Language Adapters trial, and the trial of this proposal must show it early |
| **A moved name changes a request** | The architecture baseline. A move changes no byte |
| **Less uncertainty hides a record elsewhere** | The comparison with the rows off and on ([what it teaches](../learnings/detection-generalization/following-calls.md#what-it-teaches)) |
| **A row is missing** | `unknown` and a gap on the record. Nothing is hidden |

## What we tried and what failed

Read with [what we tried and dropped](../learnings/tried-and-dropped.md).

| Tried | Result | What this proposal takes from it |
| --- | --- | --- |
| A list of the forms of a database driver, 683 lines | 0 of 30 on code that it was not written for ([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected)) | A row never describes a form of code |
| Word lists for calls known by their name | Python: a review found four names that passed both lists, and the lists were removed ([review 1](../learnings/detection-generalization/operations-known-by-name.md#what-review-1-changed-and-why)). PHP: 517 lines, and each review found more forms ([#329](https://github.com/zazzcode/zazzles/issues/329)) | Words are no origin. Adding kinds go to the closed question |
| Checks that accept only listed libraries | A repeated cause of misses in 12 applications ([what lists cost](../learnings/detection-generalization/package-knowledge.md#what-lists-of-libraries-cost-2026-12-15)) | A missing row must leave a record or a gap, never silence ([unknown names](../standards/analyzers.md#unknown-names-are-never-silent)) |
| Prove what the result of a function contains | Three reviews, each with a lost record, and exponential time ([following calls](../learnings/detection-generalization/following-calls.md)) | Reading the library's source does not credit |
| Settings of another file, used by the scanner to decide | A real weakness was Protected ([the shortcut](../learnings/held-back-findings/asking-about-a-page.md#the-shortcut-that-caused-both-boulders)) | The manifest of the owning project only. "A fact that the scanner concludes itself has the strongest effect, so it needs the strongest evidence" |
| Ask the model what a function does | 8 wrong claims in 39 functions ([the test](../learnings/detection-generalization/middleware-behavior-questions.md)) | The model does not credit until arm M passes |
| Let the project state its routes in a file | Refused: a saved format to keep for good, for very few lines ([other ways](../learnings/report-shared-code-middleware/the-weak-line.md#other-ways-that-were-rejected)) | No project file in the first design |
| Tables of syntax answers as the structure of every language package | Declined: the trial was too fragile ([outcome](language-adapters.md#outcome)) | No change to the package structure |
| Another tool with its own rules | "A second engine with its own lists" ([the numbers](../learnings/detection-generalization/same-weakness-same-result.md#another-tool-as-a-yardstick)) | The table stays small and holds no rules |

What worked, and is the model for this design:

- **One table line for a package, and the model says what the call does:** 0 to 57 of 57 lab
  routes recorded ([recording: what worked](../learnings/detection-generalization/database-package-operations.md#recording-what-worked)).
- **A rule from what the language or a standard defines:** SQL by its text, 159 of 159 in three
  languages ([SQL driver independence](../learnings/detection-generalization/sql-driver-independence.md)).
- **A catalog that tests tie to the recognizers in both directions**
  ([protection catalog](../specifications/scan/remediation-evidence/03a-protection-catalog.md)).

## What this proposal does not cover

- **Entries, request inputs, access rules and data models of frameworks:** 293 sites. Code for a
  kind of entry is allowed, and each has its own rules
  ([the general rule first](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)).
- **What a check accepts.** The texts for the model stay in `guardSemantics`.
- **The words of grammars, of the language's callbacks and of public standards.**
- **Replacing the word rules for unread calls.** That is [#329](https://github.com/zazzcode/zazzles/issues/329).
  It can use the kind `operation` and write its answers as proposed rows.
- **A cache of model answers between runs.**
- **A file of facts in the scanned project.**
- **A language for rules of flow,** as other scanners have.
- **A shared lookup of names in `parse`.**
- **The questions, the policies and the statuses.** No question and no status changes.
- **Dependency Audit.**

## Open questions for the owner

| # | Question | Recommendation |
| ---: | --- | --- |
| 1 | Typed rows in Go, or a YAML file in the binary? | Go rows now, with a generated page. YAML when a second writer of rows exists |
| 2 | Is the proof `manifest` enough for a credit? A Twig function has no import, so the binding rests on `composer.json` and on the reading of the project's own functions | Yes, with the proof saved on the record. Another bundle that registers the same name is a stated limit, until the dependency folder is read for names |
| 3 | Must the version be locked or exact for a crediting row of a package? | Yes for new rows. For the six JavaScript rows of the catalog keep today's behavior and state it as a limit, or accept that some records leave Protected. The owner chooses |
| 4 | Where does the check against the real library run? | A separate job with pinned versions. Until it exists, by hand, with the result in `checked` |
| 5 | May a project declare facts about its own packages in `.zazzles/policies/`? | Not now: nobody has asked. Later only adding kinds, and never an answer that closes a record |
| 6 | Does arm M get its paid requests? | Yes, with the count fixed first. It is the comparison with the general method |
| 7 | Does [#329](https://github.com/zazzcode/zazzles/issues/329) build on these kinds? | Yes. It stays its own issue. Its answers add records and never credit |
| 8 | Do the operation contracts and the protection forms join the new table, or stay beside it? | Stay beside it in the first slices. Join when a second kind has rows in two languages |

## Not checked

- No row was checked against a library in this session. The versions and slots in the examples
  are from memory.
- The counts come from a script and a rule for each file and function. A sample of 16 sites was
  read again. `langjs` was not checked for names of the language itself.
- Whether each reader can give the origin for every namespace with its own lookup. The trial
  shows it for Twig first.
- What a move does to request bytes, to scan time and to the saved readers.
- How other scanners keep such facts. They are known to hold models of libraries as data. No
  source was opened for this page.
- No scan was run and no model was asked. No answer key was opened.
