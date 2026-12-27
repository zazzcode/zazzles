# Declared facts: one checked table for code that the scanner does not read

**Proposal · 2026-12-27, second version · Code Scan.** Nothing here is built or approved. The owner
asked on 2026-12-27 for "a txt file or table to deal with these situations in a more general and
flexible way across language". This page is what the owner reads to decide. The
[implementation plan](unread-code-facts-implementation.md) is what a new session reads to build
it. The counts come from the [inventory](../evaluation/unread-code-facts-inventory.md), which was
read at `f726a044b`. Every package, type, function and path named here was checked on the branch
`fix-785-php-emitted-twig-markup` at `914c77471`. That branch holds the drafts
[#786](https://github.com/zazzcode/zazzles/pull/786) and
[#788](https://github.com/zazzcode/zazzles/pull/788): `scan/internal/langphp/twig_write.go` and
`parse.HTMLPlacement` are not on `stage` yet.

## Outcome

**Proposed, not decided.**

## Contents

- [Recommendation](#recommendation)
- [Decisions for the owner](#decisions-for-the-owner)
- [General code and library-specific facts: the balance](#general-code-and-library-specific-facts-the-balance)
- [Does a new library need reader code?](#does-a-new-library-need-reader-code)
- [Why this did not exist before](#why-this-did-not-exist-before)
- [Where it applies and how it fits the architecture](#where-it-applies-and-how-it-fits-the-architecture)
  - [Where it applies](#where-it-applies)
  - [Which languages it serves](#which-languages-it-serves)
  - [The path of a fact through the scan](#the-path-of-a-fact-through-the-scan)
  - [The files, their size and the lookup](#the-files-their-size-and-the-lookup)
  - [What it sits beside and what it replaces](#what-it-sits-beside-and-what-it-replaces)
  - [What changes in each reader](#what-changes-in-each-reader)
  - [Three defects of this session, before and after](#three-defects-of-this-session-before-and-after)
- [The safety rule](#the-safety-rule)
- [What a row holds](#what-a-row-holds)
- [Changes to standards and architecture documents](#changes-to-standards-and-architecture-documents)
- [The options that were weighed](#the-options-that-were-weighed)
- [The trial and the first slice](#the-trial-and-the-first-slice)
- [The five questions](#the-five-questions)
- [Risks, and who sees a failure](#risks-and-who-sees-a-failure)
- [What we tried and what failed](#what-we-tried-and-what-failed)
- [What this proposal does not cover](#what-this-proposal-does-not-cover)
- [Not checked](#not-checked)

## Recommendation

**The purpose,** in the owner's words: "a flexible place to define libraries and allow us to
generalize and add easily but not hard code library names throughout the code". One place holds
what the scanner knows about libraries. The readers ask it through one lookup, and they no
longer name libraries in their own code.

**Build one table of declared facts as typed rows in Go, in `scan/internal/analysispacks`.** A
**declared fact** is one checked statement of a closed kind about a symbol that the scanner does
not read: a function of a package, a class of a framework, a builtin of the language.

- **The format: typed rows in Go.** The deciding fact: the rows ship with the scanner, live in
  this repository and change only through a pull request. No end user edits them. So a file
  format would have no second reader, and Go gives four things for free. The compiler closes the
  vocabulary: an unknown kind, a misspelled field or a wrong type does not build. A row names an
  operation contract as a Go constant, so a rename breaks the build. It is the form that the 91
  operation contracts and the 33 protection forms already have. No loader, no schema and no
  quoting rules have to be built and kept right.
- **Where the rows live.** One file is shared by all languages: `declared_facts.go` holds the
  kinds, the row type and the lookup. The rows stand in small files beside it, first by
  language group and then by package family: `declared_facts_php_twig.go`,
  `declared_facts_js_express.go`, `declared_facts_python_flask.go`.
- **What a row holds.** The ecosystem and the package, the version range that was checked, the
  namespace and the symbol, one of ten kinds with the fields of that kind, the source and the
  check. [The fields](#what-a-row-holds) are below.
- **Who changes it, and how a change is checked.** A pull request adds a row. The compiler checks
  its form. One test checks the rules that the compiler cannot. Generated programs check that
  the row binds by where the name comes from. A row that credits a protection carries its source
  and its check against the real library. A person who does not read Go reads the generated
  page `docs/scan/declared-facts.md`, as [protection forms](../../docs/scan/protection-forms.md)
  is generated today.
- **The safety rule.** A fact that only adds a record needs the origin of the name. A fact that
  credits a protection needs the origin proven at that place, a version inside the checked range
  and a check against the real library. It never comes from a model answer at scan time or from
  a file in the scanned project. Without a proven origin or without a row the result is as
  today: `unknown` with a gap.
- **The first slice.** What a Twig function or filter writes: 12 names of the PHP reader become
  rows of the kind `writes`. It is the open need of
  [#788](https://github.com/zazzcode/zazzles/pull/788), and it is one kind in one reader.

A YAML file in the binary was weighed and not chosen. YAML has one later use: a file of the
scanned project under `.zazzles/policies/`, if the owner allows one. Such a file may only add
records. [The options](#the-options-that-were-weighed) have the reasons.

## Decisions for the owner

| # | Decision | Recommendation |
| ---: | --- | --- |
| 1 | The format | Typed rows in Go now. YAML only if and when a project-side file is allowed |
| 2 | Run the trial on Twig output, and with which arms? | Yes. Arms N (no names) and T (the table) run offline inside the first slice. Arm M (the model with the source of the called function) is one paid probe after the first slice |
| 3 | The paid request count of arm M | 60 requests on `gemini-decision-1`: 30 functions and filters, each with one question and one neutral control, one attempt each. 56 when the Encore bundle is not installed in a copy of the sample |
| 4 | Is the manifest enough proof for a name that has no import, such as a Twig function? | Yes, when the lock file of the project that owns the template lists the package, and the reader read every place where the project can define such a name. Another package that registers the same name is a stated limit |
| 5 | May a project add a file of its own under `.zazzles/policies/`? | Later, and only kinds that add a record. A file in a scanned project never credits a protection |
| 6 | The first slice | The output of Twig functions and filters as rows, in the PHP reader |
| 7 | Must a crediting row of a package have a locked or exact version of the project? | Yes. A project without a lock file then loses the credit, and the record says why. Each slice counts these records on the samples before the merge. The Symfony sample has a lock file. For the six JavaScript packages of today's catalog, decide in their slice with that count |
| 8 | The changes to standards | Approve the [proposed wording](#changes-to-standards-and-architecture-documents). It is applied with the first slice. One new standard `declared-facts.md` and one linked sentence in each other standard, not full text in five places |

## General code and library-specific facts: the balance

The owner asked: "will this allow us to have a balance of general code but library specific
functionality to improve accuracy?" Yes. The two parts are kept apart, and each does one job.

| Part | What it is | How often it changes | Example |
| --- | --- | --- | --- |
| **General code** | The shared rules and the ten kinds | Rarely. Each rule is written and tested once, for every language | "An escaped value is protected in HTML text, but not inside a script" |
| **Library-specific knowledge** | Rows | Often, and cheaply: a few lines and their check | "The npm package `escape-html` escapes its first argument for HTML text" |

**The general code makes every decision. A row only supplies a fact.** So accuracy improves by
adding rows, and the logic stays in one place.

**Accuracy improves in both directions.**

| Direction | Kinds that serve it | Example from this session |
| --- | --- | --- |
| **Fewer false positives:** a safe record is no longer in Review | `encodes`, `writes`, `contains`, `settled`, `independent`, `carries`, `stops` | The two rows of the Encore bundle take a Symfony project that declares the bundle from 0 of 15 escaped Twig fields credited to 9 of 15 ([#788](https://github.com/zazzcode/zazzles/pull/788)) |
| **Fewer misses:** a weak place gets a record, or is no longer called safe | `trusted_markup`, `operation`, `render` | A helper that returns a `SafeString` or a `Markup` object is credited as escaped today ([#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819), [#300](https://github.com/zazzcode/zazzles/issues/300)). A template text that is rendered in code has no record ([#801](https://github.com/zazzcode/zazzles/issues/801)) |

Of the names that the inventory counted, 729 at 150 places can move a record toward Protected,
and 1,120 at 240 places only add a record. The first group is the lever against false
positives. It is also the risk: a wrong Protected hides a weakness.

**Three rules keep the balance.**

1. **A row holds data, never logic.** No pattern, no condition, no special case. Behavior that
   no kind can express is a design question for a new kind, decided once for every language.
2. **The general rule comes first.** A row stands only where the general rule cannot do the job
   without a name. SQL is found from the statement text and needs no row for a driver.
3. **A row that credits a protection is proven,** with its source and how it was checked.

**The limit.** The table makes the good path easy. It does not enforce discipline by itself. If
kinds multiply, or rows start to encode behavior, the result is the old lists in a new place.
Two guards make that visible: a test that holds the number of rows for each kind and language
group, and the owner's review of every new kind.

## Does a new library need reader code?

**For most libraries, no. Rows are enough:** a sanitizer or encoder package, a call that sends
files or runs commands, a template helper that writes markup, a type that passes escaping. The
plan has the [checklist](unread-code-facts-implementation.md#checklist-add-a-library).

Reader code is still needed in four cases.

| Case | Example | Why |
| --- | --- | --- |
| A new kind of fact | "This call checks a signature" has no kind today | The shared rule that uses a kind is written once, for every language ([checklist](unread-code-facts-implementation.md#checklist-add-a-kind)) |
| The reader cannot yet prove where a name comes from | A Twig function of a bundle has no import. A Python name that only an `import *` gives | Binding is reading, and only the reader knows the scopes and imports of its language. The first slice adds the proof for Twig |
| New syntax | A new template engine, such as Blade. A language feature that the reader does not read, such as a named argument in PHP ([#798](https://github.com/zazzcode/zazzles/issues/798)) | A row describes a symbol. It cannot read a form of code |
| The routes and request inputs of a new web framework | A new router | Outside this proposal. The inventory counted 293 places with 957 names there. Each kind of entry brings its input in its own way, so code for a kind of entry is allowed ([the general rule first](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)) |

## Why this did not exist before

Parts of it did. The 91 operation contracts and the 33 protection forms are data, the second
for JavaScript and TypeScript only. Issue [#329](https://github.com/zazzcode/zazzles/issues/329)
asks for one question in place of word lists. The standards say since 2026-12-16 that a library
name may only add precision. What did not exist is one place for every kind across every
reader, bound by where a name comes from. The evidence of this session supports two reasons,
and no more is claimed. Each name was added where it was needed, and nobody had counted them
until the inventory. And the pattern shows only across languages: this session compared each
bug across the readers, and found the same defect in more than one of them
([#808](https://github.com/zazzcode/zazzles/issues/808),
[#809](https://github.com/zazzcode/zazzles/issues/809)).

## Where it applies and how it fits the architecture

### Where it applies

The inventory counted names of unread code in the Go code of the four readers and the shared
core. A **place** is one function or one table. Each cell is places / names, at `f726a044b`.

| Kind of fact | Families it serves | `langjs` | `langpy` | `langphp` | `langjava` | `parse` | Representative places today | Can a wrong fact move a record toward Protected? |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- | --- |
| `operation`: a call is an operation of one family | Every family: `sql`, `nosql`, `command`, `code`, `path`, `ssrf`, `redirect`, `deserialization`, `logging` | 97 / 437 | 38 / 246 | 59 / 295 | 11 / 28 | 2 / 2 | `storePackages` in `scan/internal/langjs/package_origin.go`, `pythonCommandOps` in `scan/internal/langpy/command.go`, `scriptBinding` in `scan/internal/langjava/code.go` | No. It adds a record |
| `render`: a call renders a template | `xss`, `code` (template injection), `path` | 16 / 52 | 6 / 26 | 2 / 5 | 1 / 2 | 0 / 0 | `jsTemplateEngines` in `scan/internal/langjs/code_redirect.go`, `frameworkCall` in `scan/internal/langpy/frameworks.go`, `templateBinding` in `scan/internal/langjava/template.go` | No. It adds a record |
| `writes`: what a function or filter of a template writes | `xss` | 0 / 0 | 0 / 0 | 2 / 67 | 0 / 0 | 0 / 0 | `twigMarkupFunctions` and `callWrite` in `scan/internal/langphp/twig_write.go` | **Yes** |
| `trusted_markup`: a value that passes escaping | `xss` | 3 / 13 | 3 / 9 | 2 / 5 | 0 / 0 | 0 / 0 | `handlebarsSafeString` in `scan/internal/langjs/xss_protection.go`, `pyTrustedHTMLName` in `scan/internal/langpy/calls.go` | No. It turns `unknown` into `raw` |
| `encodes`: a call escapes or sanitizes for a place of use | `xss`, `path`, `command`, `sql`, `redirect` | 9 / 17 | 3 / 5 | 2 / 12 | 0 / 0 | 0 / 0 | `verifiedOutputProtection` in `scan/internal/langjs/xss_protection.go`, `callValues` in `scan/internal/langphp/calls.go` | **Yes** |
| `independent`: a result cannot carry the text of the request | Every family that follows a value | 18 / 116 | 3 / 10 | 5 / 69 | 0 / 0 | 0 / 0 | `jsIndependentResults` in `scan/internal/langjs/call_effects.go`, `callValues` in `scan/internal/langphp/calls.go` | **Yes** |
| `carries`: a result keeps the content of an argument | `path`, `deserialization`, `logging`, `redirect`, `xss` | 18 / 73 | 16 / 99 | 6 / 45 | 0 / 0 | 3 / 28 | `pyModeledPathCalls` in `scan/internal/langpy/path.go`, `PHPBuiltinContentEffect` in `scan/internal/analysispacks/php_effects.go`, `pathTransformKinds` in `scan/internal/parse/path_claims.go` | **Yes**. It removes the other arguments and a gap |
| `stops` and `contains`: a call does not return; a call keeps a path inside a directory | `path`, and every family with a check | 30 / 69 | 9 / 36 | 11 / 29 | 0 / 0 | 1 / 3 | `pythonExitCalls` in `scan/internal/langpy/guard_lang.go`, `pathCall` in `scan/internal/langpy/path.go`, `attachImplicitGuards` in `scan/internal/langjs/path_guards.go` | **Yes** |
| `settled`: a value is decided before a request arrives | `path`, `upload`, `redirect`, `ssrf` | 6 / 14 | 4 / 16 | 4 / 21 | 0 / 0 | 0 / 0 | `constantPathValue` in `scan/internal/langjs/path_modeled.go`, `pyConstantPath` in `scan/internal/langpy/path_guards.go` | **Yes**, together with another fact |
| **All** (390 places, 1,849 names) | | 197 / 791 | 82 / 447 | 93 / 548 | 12 / 30 | 6 / 33 | | 150 places with 729 names can. 240 places with 1,120 names cannot |

The inventory counts `stops` and `contains` in one group with the checks. Of its 51 places, 9
name a call that ends the request, 1 names a root that a framework enforces, and 41 name a check.
What a check accepts is not a kind: the model decides that.

**Where it does not apply.** Request inputs, entries, access rules and data models of frameworks
(293 places, 957 names) stay code. The words of a grammar and of public standards (201 places,
686 names) stay with the readers. What the general rules already find without a name stays as
it is: SQL by its statement text, the project's own code, and a package with a closed question
([the order of decisions](../standards/general-detection.md#when-something-is-not-detected)).

### Which languages it serves

The owner asked whether it applies "to Java and PHP mostly". It does not: it serves every
supported language, and JavaScript has the most names.

| Reader | Places | Names | What that means |
| --- | ---: | ---: | --- |
| JavaScript and TypeScript | 197 | 791 | The largest share, and the most to gain |
| PHP | 93 | 548 | Second |
| Python | 82 | 447 | Third |
| Java | 12 | 30 | The smallest. The Java reader is young, and all its names add a record |
| Shared code | 6 | 33 | One table keyed by spelling holds names of JavaScript and Python together |

- **It is a solid addition for the supported languages as they are.** Every reader has names
  that credit, except Java.
- **Java starts on the table.** When support for Spring, JSP or Thymeleaf is added, their names
  are rows from the start, and the Java reader grows no lists of its own.
- **A future language needs one thing:** a reader that resolves imports and gives the origin of
  a name. Then every kind works for it, with no new code for a library.

### The path of a fact through the scan

```mermaid
flowchart TD
    Name["1. A reader meets a name at a place"] --> Origin["2. The reader proves where the name comes from:<br/>analysis.NameOrigin"]
    Origin --> Lookup["3. analysispacks.FactFor(origin, kind):<br/>a typed row, or nothing"]
    Lookup -->|"nothing"| Unknown["unknown and a gap that names the callee, as today"]
    Lookup -->|"a row"| Apply["4. The reader applies the fact to its values<br/>and hands them to the shared rule"]
    Apply --> Record["5. analysis.CandidateUse:<br/>the effect in the existing fields, the reference in declared_facts"]
    Unknown --> Record
    Record --> Saved["6. findings.json: declared_facts on the record,<br/>declared_fact_table for the run"]
    Saved --> Views["7. Report: one line. Request to the model: nothing new"]
    Saved --> Agent["8. Agent reader: accepts the fields, checks their structure"]
```

1. **A reader meets a name at a place.** This is in a language package: `callWrite` in
   `langphp`, `verifiedOutputProtection` in `langjs`, `frameworkCall` in `langpy`.
2. **The reader proves where the name comes from.** Each reader has the parts today:
   `sourceModule.imports`, `shadowed`, `bindingReassigned`, `callResolution` and `resolvePackage`
   in `langjs`; `builtin`, `nativeCall`, `symfonyProject.requires` and `twigExtensions` in
   `langphp`; `qualified` in `langpy`; `source.resolve` in `langjava`. The proposal adds one
   function in each reader that returns a shared `analysis.NameOrigin`: ecosystem, package,
   namespace, symbol, version, and the proof with its line.
3. **One shared lookup.** `analysispacks.FactFor(origin, kind)` returns a typed row or nothing.
   `scan/internal/analysispacks` owns it. That package imports `analysis`, `guidelines`, `lang`
   and two shared packages under `internal/`. It imports no reader and not `parse`. The readers,
   `parse`, `judge`, `pipeline` and `report` import it today. Nothing changes in these
   directions ([import directions](../architecture/README.md#language-adapters-and-the-shared-core)).
4. **The reader applies the fact and hands the result to the shared rule.** No shared rule
   changes. `writes` moves a `parse.HTMLPlacement`. `encodes` and `trusted_markup` set
   `analysis.XSSPath.Protection`, which `applyXSSPolicy` in `judge` reads. `contains`, `settled`
   and `stops` give the guards that `parse.FinishPathFlows` and `parse.ClassifyPathGuardAST`
   read, and then `applyPathPolicy`. `operation` and `render` give the `analysis.APIModel` that
   `analysispacks.Attach` selects components for. `carries` and `independent` change the
   `Dependencies` of the record.
5. **The record.** The effect stands in the fields that exist. One new optional field,
   `DeclaredFacts` on `analysis.CandidateUse`, names each row that the record rests on, with the
   origin and the place of the call.
6. **The saved result.** `declared_facts` on the record and `declared_fact_table` for the run
   (version, digest, number of rows) are additive, as `sensitive_field_entries` and
   `sensitive_fields` are. Both saved readers learn them in the same change
   ([saved records are contracts](../standards/scan-design.md#saved-records-are-contracts)).
   `scan-run.json` gets no new field.
7. **The report and the request.** The HTML and text views say in one line which declared fact a
   record rests on. The request to the decision model says nothing about it: a fact is saved,
   not sent ([keep proven facts in the record](../standards/decision-model-requests.md#keep-proven-facts-in-the-record)).
   Moving a name from code to a row changes no request byte.
8. **The installed Agent.** `agent/internal/codescan` accepts both fields and checks their
   structure. It does not know the table, and it shows nothing new in the first slice. If the
   Agent shows the field later, its meaning reaches a target application through the installer
   ([reaching a target application](../standards/scan-design.md#reaching-a-target-application)).

### The files, their size and the lookup

**Two levels of files,** both in the file name, because Go keeps one package in one directory.

| Level | Rule | Reason |
| --- | --- | --- |
| The language group: `js`, `php`, `python`, `java` | JavaScript and TypeScript are one group: they use the same npm packages | Nothing in a row is shared across languages except the vocabulary |
| The package family | The language's own library first, then one file for each family | A small file gives a small diff, and two authors do not collide |

Examples: `declared_facts_js_builtins.go`, `declared_facts_js_express.go`,
`declared_facts_php_builtins.go`, `declared_facts_php_symfony.go`, `declared_facts_php_twig.go`,
`declared_facts_python_stdlib.go`, `declared_facts_python_flask.go`,
`declared_facts_java_jdk.go`. The package name inside a row is the truth. The file name is only
a place.

**The size.** The inventory has 1,849 names. At three to five lines for a row that is about
6,000 to 10,000 lines in a few dozen files, if every name moved. They do not move at once, and
the 1,008 names of operations move last or never. Three things keep the table small: a row
only where the general rule cannot do the job without a name; no row for one sample
application; and `TestDeclaredFactsCount`, which holds the number of rows for each kind and
language group, so that growth is visible in review.

**Performance.** The rows are compiled into the binary. On the first lookup they are put once
into a map in memory, keyed by ecosystem, package, namespace, symbol and kind. A lookup is then
one map read. Building the map refuses a second row with the same key, and
`TestDeclaredFactsValid` fails on it. A few thousand rows cost microseconds and a few hundred
kilobytes. A scan spends its time on parsing source files. No special file structure is needed.

### What it sits beside and what it replaces

| Data that exists | Where | What happens | When |
| --- | --- | --- | --- |
| 91 operation contracts (`analysis.APIModel`) | `scan/internal/analysispacks/contracts.go` and 13 more files | Stay. A row of the kind `operation` names a contract as a constant | Never moves |
| 33 protection forms | `scan/internal/analysispacks/protection_forms*.go` | Stay: a form is a repair shape with an example, not a fact about a symbol. Its six library rows are also read through the lookup | Slice 3 |
| The contracts of an operation known by its name, and the two closed questions | `scan/internal/analysispacks/named_operation.go`, `unread_calls.go` | Stay. They judge the adding kinds at scan time | Never moves |
| `guardSemantics`: what a check accepts | `scan/internal/analysispacks/guard_contracts.go` | Stays. It is text for the model | Never moves |
| `storePackages`: a package and its query language | `scan/internal/langjs/package_origin.go` | Moves into the table as a package row of `operation` | With the first second package |
| `PHPBuiltinContentEffect`: 6 names | `scan/internal/analysispacks/php_effects.go` | Moves into the table as rows of `carries` | Slice 2 |
| `php_builtins.txt`: PHP's own names | `scan/internal/langphp/php_builtins.txt` | Stays. It is the list that the proof `language` uses | Never moves |
| `pathTransformKinds`: a kind by the last member name | `scan/internal/parse/path_claims.go` | Read through the lookup: the reader gives the origin, and the spelling no longer decides | Slice 5 |
| The sensitive-fields policy | `internal/sensitivefields`, `.zazzles/policies/sensitive-data-fields.yaml` | Stays as it is. It is a file of the project, and it only adds records | Never moves |

### What changes in each reader

Each reader gets one function that returns the origin of a name, and one call of the lookup.
Every place that credits a name uses them.

| Reader | How a name is bound today | What is missing | First moves, with the names that leave the code |
| --- | --- | --- | --- |
| JavaScript and TypeScript | `sourceModule.imports` gives module and export. `shadowed` and `bindingReassigned` check the scope. `resolvePackage` reads the version from `package-lock.json`, `pnpm-lock.yaml` or `yarn.lock` | Some places compare text without a scope check ([#808](https://github.com/zazzcode/zazzles/issues/808)) | `xssLibraryForms` (6 packages); `conversionCallees` (6); `constantPathValue` and `coreModuleReference` (10); `jsIndependentResults` (56) |
| PHP | `builtin` reads the functions of the same file. `nativeCall` also reads namespaces and imports. `symfonyProject.requires` holds the `require` of `composer.json` | The crediting arms have no namespace check ([#809](https://github.com/zazzcode/zazzles/issues/809)). `composer.lock` is not read | `twigMarkupFunctions` and the plain arm of `callWrite` (12); the crediting arms of `callValues` (37); `PHPBuiltinContentEffect` (6) |
| Python | `qualified` resolves a name through the imports to `flask.send_from_directory` | A parameter or a local with the name of an import ([#768](https://github.com/zazzcode/zazzles/issues/768)). The lock reader reads one package only | `pathCall` and `verifiedSanitizers` (2); the encoders and markup wrappers of `frameworkCall` (6); `pythonExitCalls` (4); `pyConstantPath` (7) |
| Java | `source.resolve` gives the full class name from the imports | No manifest is read. Only one form of each call is read ([#802](https://github.com/zazzcode/zazzles/issues/802)) | `templateBinding` (2) and `scriptBinding` (2), when a second package needs them. Java has no crediting name today |

The [plan](unread-code-facts-implementation.md#binding-in-each-reader) has a worked example for
each reader, from the source line to the fact.

### Three defects of this session, before and after

| Defect | What the code does | Which step fails | With the table and the binding rule |
| --- | --- | --- | --- |
| The two Encore names ([#788](https://github.com/zazzcode/zazzles/pull/788)) | `twigMarkupFunctions` holds two function names and their package. The first draft counted them as exactly one element | Step 3: the fact was a little wrong, because the functions can write no element. Step 2 in the first draft: the name counted by its spelling | A row of `writes` says "zero or more complete elements", with its source and check. It binds only when the lock file of the owning project lists the bundle. vuln-symfony does not list it, so its 15 fields stay `unknown`, as at the head of the draft |
| A project function with the name of a builtin ([#809](https://github.com/zazzcode/zazzles/issues/809)) | The crediting arms of `callValues` give `encoded` for `htmlspecialchars`. `builtin` reads the same file only | Step 2: a declaration in another file of the namespace, or `use function`, is not seen | The origin has the proof `language` only when no scanned file declares the name in that namespace and no import binds it. Otherwise the project's function is read, and no row applies |
| The framework root of `send_from_directory` ([#768](https://github.com/zazzcode/zazzles/issues/768)) | `pathCall` gave the guard `framework_root` when the directory was `app.config[…]` of any name spelled `app` | Step 2, for the directory: `app` was a parameter | The row of `contains` credits only together with a directory that the reader read as settled. A parameter has no proven origin, so the path is raw with a gap. The table does not repair this one: the binding rule does, as draft [#781](https://github.com/zazzcode/zazzles/pull/781) shows |

## The safety rule

**A declared fact may only add precision.** Without a row the record is still there, with
`unknown` and a gap that names the callee.

| The row | Kinds | Proof that the reader needs | Check that the row needs | From the model at scan time? |
| --- | --- | --- | --- | --- |
| Adds a record, a dependency or a `raw` | `operation`, `render`, `trusted_markup` | An origin | The generated programs | Yes. The two closed questions do this today |
| Credits, the language itself | The other seven | The proof `language` at this place | The generated programs and a run against the language | No |
| Credits, a package | The other seven | The proof `import` or `manifest` at this place, and a locked version inside the range | The generated programs and a check against the real library for the range | No |

- **Two rules hold in any format.** A row that credits a protection carries its source and how
  it was checked. A file in a scanned project never credits a protection.
- **A spelling may deny a credit. It may never give one.** `pyTrustedHTMLName` takes an unread
  call for trusted markup when its name ends in `Markup`. That is the safe direction and stays.
- **A crediting row is a change that moves records toward Protected.** The slice that adds it
  lists every such record with the row off and on, and the owner accepts them
  ([following more code only adds records](../standards/tracing.md#following-more-code-only-adds-records)).
- **Precedence.** A definition of the project wins, and the reader reads it. A nearer binding
  wins. No proven origin, no fact. Two rows for one origin and kind do not pass the test.

## What a row holds

| Field | Go type | Required | Content |
| --- | --- | --- | --- |
| `Ecosystem` | closed set | Yes | The language's own library (`php`, `javascript`, `python`, `java`) or a registry (`composer`, `npm`, `pypi`, `maven`) |
| `Package` | `string` | For a registry | The name as the manifest writes it. Empty for the language itself |
| `Versions` | `string` | For a crediting row of a package | The range that was checked: `>=3.21.1 <3.32.0` |
| `Namespace` | closed set | Yes | `function`, `method`, `class`, `constant`, `template_function`, `template_filter`, or `package` for a row about the whole package |
| `Symbol` | `string` | Unless the namespace is `package` | The name as the code imports it |
| `Kind` | closed set | Yes | One of the ten kinds |
| The fields of the kind | typed | By kind | `Family` and `Contract`; `Template`, `TemplateIs` and `Data`; `Engine`; `From`; `Contexts`; `Class`; `Output`; `Root` and `Operand` |
| `Source` | `string` | For a crediting row | A public address of the tagged source or of the manual |
| `Check` | `FactCheck` | For a crediting row | How it was checked (`run` or `source`), for which versions, and the date |
| `Limit` | `string` | No | One sentence: what the fact does not say |

A **slot** names one argument: its position, its parameter name, or a key of an option object.
One row, as it stands in `declared_facts_php_twig.go`:

```go
// What the filter writes. Checked: twig/twig 3.31.1, src/Extension/CoreExtension.php,
// where length returns int and has no is_safe option.
{Ecosystem: analysis.EcosystemComposer, Package: "twig/twig", Versions: ">=3.31.1 <3.32.0",
	Namespace: analysis.NamespaceTemplateFilter, Symbol: "length",
	Kind: FactWrites, Output: WritesText,
	Source: "https://github.com/twigphp/Twig/blob/v3.31.1/src/Extension/CoreExtension.php",
	Check:  FactCheck{How: CheckSource, Versions: "3.31.1", Date: "2026-12-27"}},
```

The plan has the [Go types](unread-code-facts-implementation.md#the-types),
[each kind](unread-code-facts-implementation.md#the-ten-kinds) with three example rows, and
[six example files](unread-code-facts-implementation.md#example-files). It says for each row
whether it was checked against the library, and with which version.

**What a row may not hold.** The plan shows one refused example for each.

| Not in a row | Refused by |
| --- | --- |
| A regular expression, a wildcard or a form of code | The compiler: no field can hold one. The test: a symbol is a plain name |
| A bare spelling without an origin | The test: a registry row without a package does not pass |
| A protection without a source and a check | The test |
| An entry for one sample application: a file, a route, a field | The compiler: no such field |
| A list of the forms of a call | The compiler: one row is one symbol and one kind |
| A verdict: a status, a severity, "safe", a text for the model | The compiler: no such field |
| A condition on a value | The reader keeps that reading. The row holds what is true of every call |

**A bad row cannot reach a user.** It does not build, or it fails `TestDeclaredFactsValid`. The
scanner reads no fact file at run time, so there is nothing to refuse at start. If the owner
later allows a project file, that file is read at run time, and the rule of the sensitive-fields
policy applies: the scan goes on without the file and says why.

## Changes to standards and architecture documents

This pull request changes none of these documents. The
[proposed wording](unread-code-facts-implementation.md#proposed-wording-for-standards-and-architecture-documents)
is in the plan, in marked blocks. Recommended: one new standard, `declared-facts.md`, holds the
rules, and each other standard gets one sentence with a link. Five places with full text would
drift apart, and a standard covers one topic that an agent can load alone
([one topic per standard](../standards/markdown-structure.md#one-topic-per-standard)).

| Document | Section | The change in one line | When |
| --- | --- | --- | --- |
| This proposal and the [index](proposals.imdex.md) | Outcome | The owner's decision | With the acceptance |
| `.zazz/standards/declared-facts.md` (new) and `index.yaml` | The whole standard | What a row may hold, the binding, the safety rule, the tests | First slice |
| [General detection](../standards/general-detection.md) | The general rule first; when something is not detected | A name that Go needs is a row, not a string in a reader. A declared fact is a step of its own, before specific code | First slice |
| [Design principles](../standards/design-principles.md) | Principles 1 and 2 | A name that adds precision is a declared fact. A row for one package is data, and the lookup has no branch on a language | First slice |
| [Code structure](../standards/code-structure.md) | Shared decisions and readers; package layout | Finding the origin is reading: one function in each reader. Where the table and the origin live | First slice |
| [Analyzers](../standards/analyzers.md) | What Protected needs; unknown names; add a form | A crediting fact counts as evidence only with its origin. A new name is a row | First slice |
| [Scan design](../standards/scan-design.md) | Facts are true of the lines they cite | What a declared fact cites, and why a crediting fact is the one stated exception | First slice |
| [Tracing](../standards/tracing.md) | How far to trace; following more code | Unread code bars Protected unless a crediting fact applies. A crediting row is listed off and on | First slice |
| [Testing](../standards/testing.md) | Evidence for readers and shared decisions | The evidence for a row | First slice |
| [Spec hygiene](../standards/spec-hygiene.md) | Scope and exclusions | A contract lists the rows it adds, with the gap and the check | First slice |
| [Architecture](../architecture/README.md) | Analyzer terminology; where a rule belongs; packages | The word, the layer and the two packages | First slice |
| [Saved results](../architecture/saved-results.md) and [decisions](../architecture/decisions.md) | A new section; what must not break | The two saved fields, and what the readers check | First slice |
| `docs/scan/` | The generated page, the README, the findings schema, the Twig page | The page and its link. The members of the two fields. Which Twig names are rows | First slice |
| `AGENTS.md` | The task table | One row: add or change a fact about a library, a framework or a builtin | First slice |
| The analysis guides in `docs/scan/analysis/` | The guide of the family | One sentence when names of that family move | The slice that moves them |

## The options that were weighed

**The format.**

| Format | For | Against | Decision |
| --- | --- | --- | --- |
| **Typed rows in Go** | The compiler closes the vocabulary. A row names a contract as a constant. One form with the contracts and the protection forms. No loader | A person who does not read Go needs the generated page. A check that runs in PHP, Node or Python needs an export | **Chosen.** The page and a JSON export are part of the first slice |
| A YAML file in the binary | A person who knows a library and not Go can read and correct a row. A row that the model proposes is a small text change | A loader with strict decoding, a schema test that does what the compiler does, quoting rules (`1.10` is a number, `>=3.0` starts a block), a second form beside the contracts. Its one advantage needs a writer outside this repository, and there is none | Not chosen |
| A text file with one name on a line | Simple. `php_builtins.txt` is one | It cannot hold a kind, a slot or a version. It is a list of spellings | Not chosen |
| A YAML file of the scanned project | The project knows its own packages. `.zazzles/policies/sensitive-data-fields.yaml` is the model | The project is not trusted, so it cannot credit. A new saved format to keep | Later, by decision 5. The [mapping](unread-code-facts-implementation.md#the-later-step-a-project-file) is ready |

**The way to know a fact.** "Credit" means that a record moves toward Protected.

| Way | Can a wrong fact credit? | What speaks against it |
| --- | --- | --- |
| A. Facts as data | Yes, when a row is wrong or bound by spelling | A list of the forms of a driver, 683 lines, found 0 of 30 on other code ([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected)) |
| B. Read the library's source | Yes, when the reading is wrong | None of our samples has its packages installed. Builtins have no source in their language. Proving what a result contains lost records in three reviews ([following calls](../learnings/detection-generalization/following-calls.md#what-it-teaches)) |
| C. Ask the model and keep the answer | Yes. 8 wrong claims in 39 functions ([the test](../learnings/detection-generalization/middleware-behavior-questions.md)) | Protected needs evidence that the scanner read. A model must not judge code that it is not shown. There is no cache between runs |
| Null. No facts | No | 15 of 15 escaped Twig fields `unknown`. On the Django sample 122 records became 212 ([#300](https://github.com/zazzcode/zazzles/issues/300)) |
| **D. Proposed** | Only when a checked row is wrong | The rows are a rule made by hand. So the table is the last layer, and the trial compares it with the model |

D combines them. A is the place of facts. C judges the adding kinds at scan time, as today, and
proposes rows as Go literals in a pull request. B checks a row before it is merged. Null is what
every reader falls back to.

**Against the [Bitter Lesson](../standards/design-principles.md#the-bitter-lesson).** A table is
a rule made by hand, and such rules lose to general methods. So the general rule of each kind
comes first, a missing row costs precision and never a record, and arm M of the trial measures
the table against the general method: the model that reads the source of the called function.

## The trial and the first slice

**The first slice** moves 12 names from `scan/internal/langphp/twig_write.go` into rows of the
kind `writes`: the two Encore functions, and ten functions and filters that always write a
string or a number. It adds the types, the lookup, the origin with the proof `manifest` from
`composer.lock`, the two saved fields, the generated page and the export. `raw` and `escape`
stay in the reader: they are the language of Twig. The
[plan](unread-code-facts-implementation.md#slice-1-what-a-twig-function-writes) has the files,
the acceptance criteria and what must not change.

**The trial** is the measurement of that slice, plus one paid probe.

| Arm | What it does | Cost |
| --- | --- | --- |
| **N** | No package names in the Twig reader. An unread function ends the known part of a page | Offline |
| **T** | The rows of the first slice, bound by the lock file | Offline |
| **M** | No rows. For each function or filter, one closed question with its source: does it write only complete elements, only text that cannot change the place, or something else | 60 paid requests, by decision 3 |

- **Samples.** vuln-symfony as it is, a copy that declares the Encore bundle, and generated
  pages against the real Twig. The generator reports how many of its pages are different.
- **The pass rule, fixed before the first run.** T passes with no credit at a wrong place on the
  generated pages, no changed raw record, 0 of 15 fields credited in vuln-symfony as it is, and
  9 of 15 in the copy. M passes with no wrong answer on the 30 names and at least the credits
  of T.
- **What it decides.** T passes and M fails: go on with the slices. Both pass: the owner
  compares rows against requests for the next kind. T fails: keep the two names in the reader
  and stop.

The later slices, in order: the builtins of PHP that credit; the trusted names of JavaScript;
the roots that a framework enforces, in two languages; the shared table of path transformations.

## The five questions

The [five questions](../standards/design-principles.md#before-you-build-five-questions):

1. **Which pattern is this?** The scanner meets a call or a name whose code it does not read, and
   a result depends on what that code does.
2. **Which rule finds it, and which three cases show that?** An unread callee gives `unknown` and
   a gap that names it. A fact of a closed kind applies only when the reader proves the origin of
   the name, and a crediting fact also needs its check. The cases: a Twig function of a bundle,
   a PHP builtin that a project function hides, and a Flask call whose application is a
   parameter.
3. **Does it hold in every language?** The kinds, the lookup, the precedence and the saved fields
   are shared, and `analysispacks` owns them. Finding the origin is language-specific reading,
   because each language defines its scopes and imports. It stays in the language package.
4. **What is the simplest version, and what is lost with it?** Null: no facts. It loses every
   credit behind a Twig function and behind a builtin. The next simplest is the first slice.
5. **How does it fail, and does somebody see it?** See the next section.

## Risks, and who sees a failure

| How it fails | Who sees it |
| --- | --- |
| **A row is wrong,** and a weakness is credited | The check against the real library, before the merge. After it, `declared_facts` on the record names the row |
| **A name is bound wrongly** | The three generated programs for each row and reader. A binding form that is not read gives no origin |
| **The library changes** | The version range. Outside it the fact does not apply, and the gap is visible |
| **A manifest of another project is read** | The rule of the owning project, with a test of two projects in one repository |
| **The table grows into a list of libraries.** A row is easy to add | `TestDeclaredFactsCount`, the check that a crediting row costs, and the stop rule: at the third row of one kind for one package, change the approach |
| **Rows start to encode behavior, or kinds multiply** | The owner's review of every new kind. A row has no field for a pattern or a condition |
| **The origin functions of the readers drift apart** | One program for each kind in each reader. This is the risk that ended the Language Adapters trial |
| **A moved name changes a request** | `TestArchitectureBaseline`. A move changes no byte |
| **Less uncertainty hides a record elsewhere** | The comparison with the rows off and on |
| **A row is missing** | `unknown` and a gap on the record. Nothing is hidden |

## What we tried and what failed

Read with [what we tried and dropped](../learnings/tried-and-dropped.md).

| Tried | Result | What this proposal takes from it |
| --- | --- | --- |
| A list of the forms of a database driver | 0 of 30 on other code ([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected)) | A row never describes a form of code |
| Word lists for calls known by their name | Each review found more names ([review 1](../learnings/detection-generalization/operations-known-by-name.md#what-review-1-changed-and-why), [#329](https://github.com/zazzcode/zazzles/issues/329)) | Words are no origin |
| Checks that accept only listed libraries | A repeated cause of misses in 12 applications ([what lists cost](../learnings/detection-generalization/package-knowledge.md#what-lists-of-libraries-cost-2026-12-15)) | A missing row leaves a record or a gap ([unknown names](../standards/analyzers.md#unknown-names-are-never-silent)) |
| Prove what the result of a function contains | Three reviews with lost records, and exponential time ([following calls](../learnings/detection-generalization/following-calls.md)) | Reading the library's source does not credit |
| Settings of another file, used to decide | A real weakness was Protected ([the shortcut](../learnings/held-back-findings/asking-about-a-page.md#the-shortcut-that-caused-both-boulders)) | The manifest of the owning project only |
| Ask the model what a function does | 8 wrong claims in 39 functions ([the test](../learnings/detection-generalization/middleware-behavior-questions.md)) | The model does not credit until arm M passes |
| Let the project state its routes in a file | Refused: a saved format to keep, for few lines ([other ways](../learnings/report-shared-code-middleware/the-weak-line.md#other-ways-that-were-rejected)) | No project file in the first design |
| Tables of syntax answers as the structure of every language package | Declined as too fragile ([outcome](language-adapters.md#outcome)) | No change to the package structure. The [shared symbol index](shared-symbol-index.md#when-to-build-it) is not needed either |

What worked, and is the model: one table line for a package with the model's answer, 0 to 57 of
57 lab routes ([what worked](../learnings/detection-generalization/database-package-operations.md#recording-what-worked));
SQL by its text, 159 of 159
([SQL driver independence](../learnings/detection-generalization/sql-driver-independence.md)); a
catalog that tests tie to the recognizers in both directions
([protection catalog](../specifications/scan/remediation-evidence/03a-protection-catalog.md)).

## What this proposal does not cover

- Entries, request inputs, access rules and data models of frameworks.
- What a check accepts. The texts for the model stay in `guardSemantics`.
- The words of grammars and of public standards.
- Replacing the word rules for unread calls. That is
  [#329](https://github.com/zazzcode/zazzles/issues/329). It can use the kind `operation`.
- A cache of model answers between runs, and a file of facts in the scanned project.
- A language for rules of flow, and a shared lookup of names in `parse`.
- The questions, the policies and the statuses. None changes.
- Dependency Audit.

## Not checked

- **Example rows.** Checked against the source or by a run: `twig/twig` 3.31.1,
  `symfony/twig-bridge` 6.4.51, `escape-html` 1.0.3, `handlebars` 4.7.8, `ejs` 3.1.10, `express`
  5.3.0 with `send` 1.2.1, PHP 8.6.0, Python 3.14.7 and Node 24.21.0. Not checked, because the
  package is not on this computer: `symfony/webpack-encore-bundle`, `flask`, `werkzeug`,
  `markupsafe`, `django` and every Maven package. The plan marks each row.
- **One version of each library was read.** No range was checked at both ends, so the example
  ranges are narrow. The source addresses in the example rows were not opened.
- **The names in the Go sketches are proposed.** `DeclaredFact`, `FactFor`, `analysis.NameOrigin`,
  the constants, the tests and the file names do not exist. The plan
  [lists them](unread-code-facts-implementation.md#names-that-do-not-exist-yet), with what could
  not be confirmed in the code.
- **The counts** are those of the first version, at `f726a044b`. The readers changed since then:
  the two Encore names moved from `callWrite` into `twigMarkupFunctions`. The counts were not
  made again.
- Whether each reader can give the origin for every namespace with the functions it has. The
  first slice shows it for Twig.
- What a move does to request bytes, to scan time and to the saved readers. The figures for the
  size of the table and for the cost of a lookup are estimates. Nothing was measured.
- How other scanners keep such facts. One file of a CodeQL checkout on this computer was opened:
  it holds library models as YAML rows of package, access path and kind. Nothing else was read.
- No scan was run and no model was asked. No answer key was opened.
