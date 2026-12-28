# A shared symbol index: what a name refers to, asked the same way in every language

**Proposal · 2026-12-25 · Code Scan.** Step 0 is done and the owner has decided ([status](#status-2026-12-25)); the index itself is not built. Statements about the code were read on `origin/stage` at `41ec794ca`, and line numbers are of that commit. Line counts of code that does not exist yet
are estimates. The traces of 2026-12-25 used another build, see [the evidence](#the-evidence).

## Status, 2026-12-25

**Step 0 is done, and the index is not built now.** The owner chose the [direct repairs](#the-smallest-alternative-three-direct-repairs) for the three Python gaps. This page stays as the design of the index, for the time when a second user of the lookup is ready.

- **The trial worked on every test and on 18 applications,** whose reports do not differ. One lookup in `parse` answered for Python and for JavaScript.
- **It is not equal to the two old lookups.** Seven differences are known that the tests and the applications had passed: two from reading the code, five from two reviews that wrote their own programs. Two are repaired in the trial, [five are listed](#five-answers-that-differ), one of them a wrong answer, and others may exist.
- **It did not pass its own rule.** It needs 412 new lines, of which 186 are shared and 209 belong to one language. The rule asked for a shared part that is at least as large.
- **What was learned** is in [What the trial built](#what-the-trial-built). The numbers, the census and the decisions are in the [results of step 0](../evaluation/shared-symbol-index.md).
- **When to take it up again** is in [When to build it](#when-to-build-it).

The sections below are the proposal as it was written before the trial. Where the trial showed something else, [What the trial built](#what-the-trial-built) says so.

## Decision requested

1. **A throwaway trial comes first** ([decision 10](#decisions-for-the-owner)). One lookup in `parse` says what a name refers to. The same strict lookup is written twice today, for Python and for JavaScript, and the trial replaces both without changing any answer.
2. **Then choose, with the measured lines and differences:** build this index and use it for three gaps in how Python code is read, or make [three direct repairs](#the-smallest-alternative-three-direct-repairs) in `langpy`.
3. **Allow one exception:** both choices follow new code before the parity plan has built its work budget and its second walk ([what the exception covers](#the-exception-to-the-parity-contract)).

## What it is

The index answers three questions about the project's own source. A call, an import and a type annotation all lead to the same question: *which definition is meant?*

| # | Question | Example |
|---:|---|---|
| 1 | What does this name, at this position, refer to? | `start_lab` in a route table is the function at `views.py:349` |
| 2 | What does this module give out under this name, also through a star import or a re-export? | `from .views import *` gives `start_lab` and keeps back `_helper` |
| 3 | Which class does this object have, when a construction or a declared type says so, and where is its method? | `repo: ItemRepo` and `repo.find(…)` lead to `ItemRepo.find` |

It says "not resolved, because …" when the source does not settle the answer. It never picks the likely one.

**It is not** a type checker, a call graph or a data flow. It finds no weakness and writes no record.

### Words

As in [Language Adapters](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#one-meaning-for-each-word), a draft that this page [depends on](#is-an-adapter-needed):

- The **index** is shared code in `parse`. It holds the algorithm: follow a name from step to step, count the definitions, stop at a limit.
- Its **Language Adapter** is one table for each language, `SymbolForms`. It says how the language writes an import, a class or a type. The big readers (`pythonSet`, `moduleSet`) stay where they are.

[Python checks](python-checks.md) adds check families to Python. This proposal adds none. It makes code readable that those families, and the ones of today, need.

## Why

Three Python sample applications were traced offline on 2026-12-25. Of 73 real weaknesses, 56 had no record. **47 of them are missing because Python has no code for the family, not because of a lookup.** So the index alone finds few new weaknesses in these
samples. What it repairs is this:

| Form | What happens today | Seen in |
|---|---|---|
| Method of a project class: made in the function, made once in a module, static, or on a parameter with a declared type | The dangerous call is recorded under `function X`, without its route or its request value. JavaScript, TypeScript and PHP follow the forms that were probed | capital: 26 calls of repository methods, all on typed parameters. 7 of its 9 missed weaknesses pass through one |
| Parameters after a bare `*` | The walk stops | capital: 24 of those 26 calls go to such a method |
| `from .views import *` | The route has no handler. The code is read as a function without a route | pygoat: 9 of 9 routes of `challenge/urls.py` |
| Constant from another project file | The value stays open and the record has a gap | DVGA: 1 record. The form also stands in vulnapp-python |

**Who needs the answer:**

- **Call following,** in `langpy/calls.go` and the route readers.
- **The code shown to the model for a call that was not followed.** `parse.ReadUnreadCalls` asks each language through `UnreadCallForms.Definition`. Both answer with a function named `calledDefinition`, built on the same rule: *only names with one definition*.
- **Later:** the source slice for the model (pull request 643), whose tier "shares a name" stops at the file, and the stored-record facts of [issue 645](https://github.com/zazzcode/zazzles/issues/645).

### The evidence

- **Build:** commit `0c5277ac7` of draft [pull request 643](https://github.com/zazzcode/zazzles/pull/643). It is not on `stage` and changes files in `langpy`.
- **Method:** one agent for each application read the source by hand and scanned it once offline, without a model. Small programs with one form each showed which forms are followed.
- **Weaknesses and routes:** draft [pull request 646](https://github.com/zazzcode/zazzles/pull/646) lists them in `.zazz/evaluation/python-sample-traces.md`, not yet merged.
- **The 26 calls, the 24 of them and the DVGA record are in no list.** The calls were counted by reading every call on a parameter with a repository type in `app/api` and `app/services` of capital, and the signature of each method. (An earlier count, 24 and 22, missed two calls in
  `app/services/authentication.py`.) The DVGA record is the `open` in `core/helpers.py:25`. Step 0 repeats the counts and lists the items.
- **Commits:** [capital](https://github.com/Checkmarx/capital) `70c0bfd`, [pygoat](https://github.com/adeyosemanputra/pygoat) `2aa4cc1` and [DVGA](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) `a961308` were traced. One form each comes from [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) `700c477` (case 7)
  and [NodeGoat](https://github.com/OWASP/NodeGoat) `c5cb68a` (case 8).

## Index or direct repairs

| | Direct repairs in `langpy` | Index |
|---|---|---|
| New lines without tests, estimated | 380 to 500 | 610 to 780, and it removes about 200 old ones |
| Risk | Low to medium. Each repair is local, but each needs its own guard against a wrong target | Medium. The move must not change an answer |
| JavaScript gets | Nothing | One rule with Python for the strict lookup. No new record in step 1 |
| The next consumer | Writes its own lookup for each language, or calls `langpy` | Asks the index |

The lines of the index, for each step. Only new lines of Go files that are not tests count. A line that the old files already hold is not new, wherever it stands afterwards; about 140 such lines of the strict lookup stay in use (`bindingsIn`, `onlyExport`, `ownMethod` and
their helpers).

| Step | Index and adapters | Callers | Stop above |
|---|---:|---:|---:|
| 1a | 330 to 400: about 200 shared, 65 to 100 for each language | 10 to 20 | 450 |
| 1b | 80 to 100: declared types, bases, overriding | 100 to 130, with the bare `*` and a report of its own | 260 |
| 1b, shared `parse` | 0 | 10 to 20: [controls](#the-one-rule-for-new-following) | 30 |
| 1c | 40 to 50: the star rule | 20 to 30, with the entry that is replaced | 100 |
| 1d | 0 | 20 to 30 | 50 |
| All | 450 to 550 | 160 to 230 | 890 |

**For Python alone the index does not pay for itself.** It costs about 1.6 times the code for the same records, and two rules of ours are against it: an adapter needs [two languages that write the form differently](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#the-test-is-an-adapter-needed), and code that one language uses
[stays in that language's package](../standards/code-structure.md#1-package-layout). So the first pull request moves the strict lookup of **both** languages. It touches no JavaScript flow, so JavaScript and TypeScript reports and requests stay byte for byte.

### The smallest alternative: three direct repairs

A complete choice, without steps 1a, 2 and 3. It obeys the same [one rule for new following](#the-one-rule-for-new-following).

1. **A second entry point, about 60 to 80 lines.** `followedDefinition` in `langpy` is asked only by the callers that follow code. It uses `boundTo` and `boundBy`. The new forms below stand behind an argument that `calledDefinition` leaves off, so the code
   shown for an unread call does not change, and the rows "import of everything" and "import of everything after the function" keep their answers.
2. **Methods, about 160 to 220 lines.** `followedDefinition` also accepts a parameter with a declared type, a call on the class itself and a method of a project base. It refuses a method that a class below defines again (`overridden`), or that
   any project file replaces. (Decided otherwise on 2026-12-25: a replacement at run time is not looked for.) New following binds what comes after a bare `*` by keyword.
3. **Star imports, about 70 to 80 lines.** `boundBy` and `definitionAround` look a name up in the project modules that are imported with a star. (In the contract, `definitionAround` stays as it is.) An entry is replaced as in 1c.
4. **Constants, about 40 to 50 lines.** A name without a value in the file is looked up with `boundTo`, literal text is used, and a write from any project file refuses it.
5. **The one rule, about 50 to 70 lines:** a report of its own in `langpy`, and the change in `parse`.

**Its gates.** The table `TestUnreadCallDefinition` of `langpy` and `TestArchitectureBaseline` pass unchanged after every repair. The [cases](#acceptance-cases) and the [comparison](#the-comparison) of 1b, 1c and 1d hold.

Choose this when no second consumer is planned this quarter. What is lost: the lookup stays double, and the next consumer writes it once more.

## The interface

A sketch, not compiled. Names are free, meanings are not.

```go
// scan/internal/parse/symbols.go
type Place struct { File string; Node *sitter.Node }

// Symbol is the answer. Exactly one of At.Node and Open is set.
type Symbol struct {
	At    Place        // the function, class or value in the project; a module is the root of its tree
	Open  SymbolReason // why it is not known
	Steps []SymbolStep // the lines on the way: import, star, construction, declared_type, base_class, class_itself
}

func (x *Symbols) Refers(file string, name *sitter.Node) Symbol                  // question 1
func (x *Symbols) Export(file, name string) Symbol                               // question 2
func (x *Symbols) Method(file string, call *sitter.Node) (method, class Symbol)  // question 3
```

- **A module is an answer too,** for `import config` or `models.Log.add`. `boundTo` returns it in the same way today.
- **`class` is the class in which the method stands,** because its code is what `calledDefinition` shows. For an inherited method that is the base. The class of the object is in `Steps`.
- **`Export` takes one name.** The full list of what a module gives out has no user, so it is not built.
- **`Steps`** becomes evidence on the record, and lets a caller refuse a new kind of answer.

**The reasons are a closed list:**

| `Open` | Meaning |
|---|---|
| `not_defined` | No project file that was read gives this name |
| `several_definitions` | More than one statement can give it a value, or a local name and a later star import both do |
| `can_change` | The name or method is written elsewhere or by its text: `setattr`, `globals()`, `ledger.touch = f` |
| `file_not_read` | The file is over 2 MiB, is not loaded, or has a syntax error that [its language refuses](#what-stays-different-in-1a) |
| `from_package` | The name, or a base that comes before the class with the method, belongs to a package, or a star import of a package can give the name |
| `overridden` | The class comes from a declared type, and a project class below it defines the method again |
| `form_not_read` | Any other form, also an object whose class neither a construction nor a declared type gives |
| `limit` | Too many steps |

**Who reads a reason in step 1:** the tests, and the list of names that are still open, which steps 0 to 1d put on the results page. No report shows it. A reason that no case and no list uses is removed.

**What an adapter supplies:**

| Field of `SymbolForms` | Answers | Python today | JavaScript today |
|---|---|---|---|
| `Root` | The tree of a file, nil when it was not loaded | `s.modules` | `s.modules`, under `summaryNoLoad` |
| `Bound` | Every statement that can give a name its value in the scope of a position | `bindingsIn`, on `parse.Bindings` | `nameDefs`, with `originIndex().assigned` |
| `Exported` | The same for a name of a module, with the rule for private names (`_x`, `__all__`) | `bindingsIn` for the module. New for star imports | `onlyExport`, `importRefs`, `exportRefs` |
| `Expression` | Which known form an expression has: name, member, construction, definition, other. In JavaScript also `require(…)` and an object with members | Inside `calledDefinition` and `boundTo` | Inside `onlyValue`, with `moduleLoad`, `memberKey`, `objectMember` |
| `File` | The project file of an import path | `importModule` | `importModule` |
| `Class` | The members of a class under a name, and its bases | `bindingsIn` for the class; `ownerOf` for bases | `ownMethod`, on `classMembers`. Bases are not read |
| `Declared` | The type name of a parameter | New | Not in step 1. `typedMethods` reads it for the flow |
| `CanChange` | Whether the module can replace a name or a method | `bindingIndex`, `runsAsWritten` | `contractStable`, `classReplaced`, `exportedObjectWritten` |

`Declared` and the bases in `Class` come with 1b, the star rule in `Exported` with 1c. `Root` and `File` ask the reader of the language, as `UnreadCallForms` does today. If a ninth question is needed for step 1, that is a [reason to stop](#steps-and-gates).

### What stays different in 1a

The two lookups share the question, not the counting, and 1a keeps that:

| | Python | JavaScript |
|---|---|---|
| What counts as a definition | Every use that is not known as a plain read (`parse.Bindings`) | The declarations and assignments that `nameDefs` lists. `contractStable` refuses a name whose object is written, passed on or gets another name |
| Limit | 8 imports in a row, the one in the calling file included (`boundBy`). The count starts again for the class of an object | 14 steps of any kind (`maxOriginDepth`), and 4 exports that are passed on (`exportRefs`) |
| File with a syntax error | Refused when it is imported. A call in such a file still gets an answer | Always refused, also the file with the call (`onlyValue`) |

The adapter says what is a definition, and the index counts. The limits are numbers in the same table, one for each kind of step, and no ninth question. A limit of 8 for both would turn a JavaScript answer after 9 to 14 steps into `limit`. A shared counting rule is a change of its own, after 1a, with its own comparison. Base classes come with 1b and get a limit of 8 levels, as in parity 07.

### Is an adapter needed?

Language Adapters asks [four questions](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#the-test-is-an-adapter-needed) before a new one:

1. **One neutral definition and a shared function?** A definition is a file and a position; `Symbols` in `parse` finds it. It is no saved fact, so it has no type in `analysis`.
2. **Would a closed question to the model settle it?** No. Go must first find the code that the model is shown, and with several candidates the model [would choose the class](../learnings/tried-and-dropped.md#giving-the-model-more).
3. **Does an adapter that exists give the answer?** Only a part. `BindingForms` says where a name gets a value in one file, and nothing about imports, classes and types. `UnreadCallForms.Definition` is the whole question, answered twice.
4. **Do two languages write it differently?** Yes: `from b import check` and `const { check } = require('./b')`. The rows "renamed import" and "object of an imported file" stand in both tests today; as rows of `TestSymbols` they fail in each language until its adapter exists.

Its decision 4 recommends its own steps 1 to 4 before any new adapter. This work would come first, so that is [decision 8](#decisions-for-the-owner).

### Rules of the lookup

1. **One definition or none.** Each language counts as [the table above](#what-stays-different-in-1a) says. In Python a form that nobody thought of can only make a name open. No list of all ways to assign is needed.
2. **A star import** is looked at when the file does not bind the name, or binds it before the star, as `Opened` decides today. One that stands before the only binding changes nothing.
   - The star import of a project file counts as a definition only when that file gives the name. When it gives the same definition that is already known, there is still one. A search that comes back to a name it is already looking for adds nothing.
   - **Every star that was looked at is a step, also when it gave nothing.** So `calledDefinition` can refuse the answer. Today `check` with a later `from b import *` is open even if `b.py` has no `check`, and that stays so until step 2.
3. **A declared type** is read in the forms that the language defines: `X`, `"X"`, `mod.X`, `Optional[X]`, `X | None`, `Annotated[X, …]`. Everything else is `form_not_read`.
4. **A declared type can be a base class.** So the method counts only when no project class below it defines it again. The same holds for `self.other()` inside that method. A class whose base
   cannot be resolved but has the same name counts as below it.

### The one rule for new following

**Everything that the old path produces is taken from the old path, unchanged:** each record with its ID and request bytes; the inputs, controls and gaps of each entry; the value, gap and guards of each call; the counters and the shared tables.
**The new following only adds records and entries, under its own counters.**

The rule holds for 1b, 1c and the direct repairs. It is the [tracing rule](../standards/tracing.md#following-more-code-only-adds-records) in a form that can be checked, because attempts to use the new result [lost records](../learnings/detection-generalization/following-calls.md#what-happened). 1d breaks it on purpose
([decision 5](#decisions-for-the-owner)). **1c has one named exception:** what says today that the handler of a route is not read is replaced by the entry with the handler. That is an entry with the gap `unresolved_handler`, or the gap `python_registration_unresolved` of the registration. Such an entry is never analyzed and has no record, so no record is lost. As in the parity contract, only links between records, such as `grouped_into`, may change. The rows below follow from it. A new case is checked against the rule, not against the rows.

| Old result | What follows | Case |
|---|---|---|
| Value, gap and guards of a call | The old path runs first and gives them. Then the index is asked, if no project function was entered. `calls.go` answers `join` and `split` by their name for every receiver, and `get` when the receiver carries request data or fields, so the question comes after that answer, not at the end of the function | S8, S9 |
| A call by name of a function with a bare `*` | Today `helperFrame` stops at the `*` and gives an unknown value with the gap `python_parameter_unresolved`. Both stay. Entering the function because the `*` can now be bound is new following | S18 |
| The 24 helper calls of a handler (`flow.go`, `calls`) | New following, with all that runs inside it, has its own 24, with depth 3 as today. Routes found through a star are read after all old ones, so that they use up no old limit | S7 |
| Records | New following writes into a report of its own, which is added after all old records when the old path has finished the whole application. Finishing stages such as `finishValidation`, `functionRoots` and `linkStorage` never mix the two. It adds nothing where the **old path** has a record of the same entry, kind and place. (The direct repairs compare the values too: a record with other values is added.) All its other records are kept, also two at one place | S8, S19 |
| Inputs, controls, gaps and invocation ID of an entry | They come from old records only. Today `enrichInvocationEvidence` (`parse/entry_context.go`) collects controls from every record, and `rekeyInvocations` puts them into every record ID of the route; many requests send both. This **changes shared `parse` code**: `enrichInvocationEvidence` collects controls from old records only; in an entry that only new following made, from all its records. Added records and entries carry a mark for that, which is not saved. `rekeyInvocations` stays as it is. A check inside the new function stays in the `Context` of its own record | S8, 4 |
| Tables that other entries read, for example `writes` and `followed` of `pythonSet` | New following leaves them as they were | S20 |

**`self` is an unknown value without a source** in a newly followed method. In a FastAPI handler every parameter counts as a request source, so `repo` carries one too. It must not enter as `self`. What the fields of an object hold is for parity 07.

## What is not in it

| Subject | Where it belongs | Why |
|---|---|---|
| Parameters after a bare `*` | **Step 1, as a direct repair in `langpy/calls.go`.** Not in the index | It binds arguments and is no lookup. Without it 24 of the 26 calls of capital gain nothing |
| A function that the framework runs before the handler (`Depends(f)`) | The same contract, as a slice of its own | `f` resolves today. What is missing is that its result fills a parameter. Issue 645 needs it |
| The value that a method returns, fields set in a constructor | [Parity 07](../specifications/scan/detection-parity/package-1-following-code/07-bindings-and-objects.md), which can ask the index for the class | It is value flow |
| `self.repo.find()`, where the constructor makes `repo` | Counted in step 0, first candidate after step 1 | It needs a rule for who else writes the field |
| What a handler returns is the response | The exposure update: sensitive fields of a stored record in a response, a specification in draft [pull request 650](https://github.com/zazzcode/zazzles/pull/650) | It is a fact about the entry |
| A type that follows from other code: a function's result, a loop, a condition | Nowhere | This is the way to a type checker |
| Calls by text or key: `getattr(x, n)()`, `HANDLERS[n]()` | Nowhere here | The source does not name the target |
| PHP | Not built. It has its own class index and follows methods | No loss was shown. Its cell in the adapter list says "not built" |

### Relation to the "Python reading repairs"

The access check ([issue 645](https://github.com/zazzcode/zazzles/issues/645)) requires methods, the bare `*`, `Depends` and star imports before its first phase, and does not own that work. The exposure update does not wait for it.

**This proposal is the design for part of a contract with four slices:** methods with the bare `*`, star imports, constants, and functions that the framework runs. The fourth needs its own design and does not wait for the index.

The contract is [Python reading repairs](../specifications/scan/python-reading-repairs.md). Its first slice merged before it.

## Steps and gates

Each row is one pull request. 0b shares its own with the [contract](#relation-to-the-python-reading-repairs), and step 3 needs several.

| Step | What is built | Evidence to go on | Stop when |
|---|---|---|---|
| **0a Comparison** | The test that [compares applications](#the-comparison). It has to be on `stage` first, because it runs on the old commit too | Two runs on one commit are equal | |
| **0b Census and trial** | Results page only. **Census:** calls and names that lead to a project definition but are not resolved, by form, language and reason; the four counts of "Seen in", on `stage`. **Trial:** a throwaway 1a for both languages, not merged | **Census:** each form of step 1 occurs in at least two applications outside tests, or costs a route. **Trial:** the page lists its lines (new: shared, Python, JavaScript, callers; removed; kept or moved, for each language) and every difference in the two tables, the baseline and the comparison. Then decision 1 | A form does not occur. It is left out, and the page says so |
| **1a Move** | `parse/symbols.go` and two adapters. `calledDefinition` of both languages asks the index. Only the forms that its language reads today. Each later slice adds its own, and `calledDefinition` refuses them by `Steps` until step 2 | Both `TestUnreadCallDefinition` tables pass unchanged. `TestArchitectureBaseline` passes without a new golden. The comparison shows no difference | A row or a byte changes and the reason is the shared rule. A ninth question. Too many lines. Then make the direct repairs |
| **1b Methods** | `calls.go` runs a method that the index finds. The bare `*` is bound | The cases of 1b. The comparison: **every old line is still there,** so old records, entries and request digests are equal. The added lines are counted | An old line is lost in a second form after one repair |
| **1c Star imports** | The handler of a route and a called function are found through a star | The same, with the cases of 1c. The only old lines that may go are those of the named exception; each is listed with the entry that replaces it. Nine routes of pygoat have their handler | The same |
| **1d Constants** | Literal text of a name from another project file | The comparison: every changed line is listed and read. A small paid check | A status moves to Protected and the value could change at run time |
| **2 Next consumer** | One that is ready: the cross-file tier of the source slice when pull request 643 is merged, or the code shown for an unread call through a star or a declared type | It changes requests, so it needs its own paid check and your word | No consumer is ready. Then do not build |
| **3 JavaScript and TypeScript** | One old lookup at a time moves behind the same questions, `typedMethods` first and `resolve` last | The comparison shows no difference, the module tests unchanged | A move is not equal. The old lookup stays, and the page says why |

**How the trial decides.** Take the index when the trial stays within 450 lines, shows no difference, and its shared part is at least as large as the new code of both languages together. All code of one language that the index calls belongs to that language, in whatever file it stands. Kept and moved lines are shown and not counted. Otherwise take the direct repairs.

### The comparison

`tools/recorddiff` of the [parity plan](../specifications/scan/detection-parity/package-1-following-code/02-parity-table.md) is not built, and `TestArchitectureBaseline` covers only the fixtures. So step 0a adds a smaller tool:

```bash
ZAZZLES_COMPARE_APPS=<folder with one folder for each application> ZAZZLES_COMPARE_OUT=<file> \
  go test ./scan/cli -run TestCompareApplications -count=1 -timeout 60m
```

- **What it writes,** each line with application and language:
  - for each **record:** entry, kind, file and place, request sources, offline status, record ID, digest of the request, and digest of the saved record without its links to other records;
  - for each **entry:** route, place, handler, gaps and invocation IDs, which hold its inputs and controls;
  - for each **gap of the report** its kind and place, and for each application the digest of the whole report. `architectureSnapshot` (`scan/cli`) makes the digests of requests and reports today. No model and no key.
- **Before and after:** it runs on the `stage` commit from which the branch starts, and on the head. With `ZAZZLES_COMPARE_WITH=<file of the first run>` the second run prints the lines that are gone and those that are new, counted one by one: when two equal lines become one, one is lost.
- **No difference** (1a, step 3): the two files are the same.
- **Every old line is still there** (1b, 1c): nothing is gone, apart from the named exception of 1c. Only the report digests of applications with Python may differ.
- **JavaScript, TypeScript and PHP** in 1b to 1d: their lines are the same, and so is the report digest of each application without Python.
- **Applications:** all 12 of the [sample list](../project/vulnerable-sample-apps.md#applications) at the revisions pinned there, and pygoat, DVGA and NodeGoat at the commits [above](#the-evidence).
- **Result:** counts and explained differences go to `.zazz/evaluation/shared-symbol-index.md`, with both commits. The files themselves are not committed.

**Generated cases.** A field `symbolsOff` on `pythonSet`, set only by tests as `lookupOff` is in `langjs/modules.go`, switches new following off. A test like `TestModuleLookupOnlyAdds` requires the same: every line of the run with the switch off is there with it on
([why](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on)).

### What may change

In step 1, no JavaScript, TypeScript or PHP report or request. In Python:

- **1b and 1c add a second record beside the old one,** by the [one rule](#the-one-rule-for-new-following). The operation keeps its record under `function X` and gets one under the route. A method keeps its own record today because `functionUses` does not resolve `repo.remove(…)` and marks every method
  with that name as `unclear`, and `isRoot` then reads it on its own. For a handler found through a star, `functionRoots` would skip the function, so 1c leaves the list of known routes for that step as it was. Read in the code, not run.
- **1c replaces an entry without a handler** by the one with it, the [named exception](#the-one-rule-for-new-following). Otherwise the report would show the route twice, once with a statement that is no longer true.
- **The price:** one more judged request for each added record, in capital 20 to 30 if each call leads to one operation. 1b and 1c count them ([decision 9](#decisions-for-the-owner)). Old requests stay as they are, so no paid check is due.
- **1d is different.** A name that becomes known takes a gap away, which is less uncertainty, not a new record, and the request of an old record changes. For constants, `can_change` also covers a write from any other project file (`config.UPLOADS = x`).

### The exception to the parity contract

Steps 1b and 1c, and the direct repairs just as much, follow new code before the [parity plan](../specifications/scan/detection-parity/contract.md#2-performance) allows it. Decision 2 asks for the whole exception:

| Rule of the contract | What this work does instead |
|---|---|
| 03a, the work budget, before any specification that walks code (section 2) | Starts without it. A test counts steps on hostile input, as the contract asks |
| 03b, the two walks, before any that follows code in the second walk (section 2) | Starts without it |
| A second walk with its own caches and a scratch report (section 1, rule 2) | One walk. New following runs at the call, on a copy of the state, into a report of its own |
| An add-only merge by entry, kind and place (the same rule) | The same comparison. New sources of an operation that has an old record are not shown, because `added_dependencies` is not built. (The direct repairs show them in a record of their own.) 1c replaces an entry without a handler |
| Inputs, controls, gaps and IDs from the first walk only (03, section 4.3) | Kept, by the change in `parse`. What only new following finds for an old entry is not saved |
| The second walk may use 256 calls and depth 8 (section 2) | 24 calls and depth 3 |

**The other way: build the Python part of 03b first.** Then the one rule holds by construction. Our estimate, not measured: 600 to 900 new lines, against 50 to 70 here: the runner, copies of the tables and caches, the merge, the saved lists `added_dependencies`, `added_inputs` and `added_controls`, the policy check
and both report readers. 03a comes before it, and it needs a specification, a prototype and a review of its own. It pays when the other parity specifications follow soon.

**What it takes over from [parity 07, section 4.3](../specifications/scan/detection-parity/package-1-following-code/07-bindings-and-objects.md#43-objects-that-the-code-creates), for Python only:** finding the method of an object that the code creates, in the function or once in a module, also in a base class of the project, and running
it with its arguments. Declared types, static methods called on the class and star imports are not in 07.

The rest of 07 stays there: all of it for JavaScript; in Python the constructor, fields, what a method writes into its object, the value of the call, getters and properties, and objects that a function returns.

When 03b is built, the new following moves into the second walk, and the index does not change. The contract of decision 4 adds this exception to section 9 of the parity contract and to the change log of 07.

## Acceptance cases

The shape comes from real code. Every name of an application, route, class, field and file is replaced, because [sample names may not enter fixtures](../standards/general-detection.md#general-patterns-not-sample-fixes). "Another way" is a test of its own. "Step" is the first step that must pass the case; every later one keeps it.

| # | Step | Modelled on | Shape that is kept | Another ordinary way | Expected |
|---:|---|---|---|---|---|
| 1 | 1b | capital `app/api/routes/comments.py:77`, to `app/db/repositories/comments.py:80` | `repo: Repo = Depends(get_repository(Repo))`, `await repo.remove(item=item)`, `async def remove(self, *, item)`; the class has a project base | `Annotated[Repo, Depends(…)]`; `Optional[Repo]`; type in quotes; class imported under another name | The operation in the method has a record with the route and the request value. The one under the function stays |
| 2 | 1b | capital `app/services/articles.py:9` | The typed parameter is in a helper that the handler calls | The helper is in the same file | As 1 |
| 3 | 1b | DVGA `core/views.py:105`, to `core/models.py:38` | `Log.add(info)`, a class method called on an imported class | Static method; called through the module, `models.Log.add(…)` | The method is entered |
| 4 | 1c | pygoat `challenge/urls.py:2` and `:6` | `from django.urls import path`, `from .views import *`, handlers in a list of routes | Named import; star through an `__init__.py`; a module with `__all__` | Each route has its handler, and the operation has one record under the route. The one under the function stays, with the same line in the comparison. The entry without a handler is gone, and no route stands twice |
| 5 | 1c | DVGA `app.py:23` and `:30`, `core/views.py:41` | An object made in `app`, then a star import of a module that itself imports that object from `app` | The star import stands first | One definition, and the search ends |
| 6 | 1d | DVGA `config.py:12`, to `core/helpers.py:4` and `:25` | `from config import FOLDER`, `open(FOLDER + name)` | `import config` and `config.FOLDER` | The text is known. The record keeps its request source |
| 7 | 1d | vulnapp-python `portal/config.py`, to `portal/routers/documents.py:50` | `Path(FOLDER) / "notes" / name`, with other settings of that file read from the environment | A setting with a default from the environment | The literal is known. The environment value stays open |
| 8 | 1a | NodeGoat `app/routes/allocations.js:23`, to `app/data/allocations-dao.js:57` | A constructor function sets `this.byLimit = (…) => {…}`, the route file calls `new ItemsDAO(db)` | A class with a method | Works today, must keep working. `TestExpressAppPassedToAnotherModule` has this shape |

**Synthetic cases,** because no traced sample has the form:

| # | Step | Case | Why it is needed | Expected |
|---:|---|---|---|---|
| S1 | 1b | Object made in the handler, made inline, or made once in a module | capital makes repositories only through the framework. The trace showed this loss with probes | The method is entered |
| S2 | 1b | A project class below the declared type defines the method again | A wrong target would show the wrong code | `overridden`, today's record |
| S3 | 1b | The method is replaced, `Repo.find = other` or `setattr(Repo, 'find', other)`: in the calling file, in the file of the class, and in a third file | As S2. Today only the first two files are looked at | `can_change` |
| S4 | 1c | A star import of a package, before and after a local name | Nobody can say which names it brings | Star after the local name: `from_package`. Star before it: the local name counts |
| S5 | 1a | A chain one longer than today's limit: 9 imports in Python, the one in the calling file included; 5 `export … from` in JavaScript | Must end, and the limits stay | `limit`. One shorter: the definition |
| S6 | 1d | `X = 'a'` and then `X = 'b'` under an `if`; a write from a third file | A constant must be sure | `several_definitions`; `can_change` |
| S7 | 1b | A handler with 24 helper calls and one method call before them | The old calls must keep their budget | Every old record is there |
| S8 | 1b | A newly followed method that contains a check, returns a constant, reads a field of the request, and has an operation behind an `if`. The route has records of its own | None of it may touch an old record | Each old record of the route, and its entry, has the same line in the comparison |
| S9 | 1b | A method with a name that `calls.go` knows: `repo.get(name)`, `repo.join(name)` | The old path answers by the name | The method is entered; the value of the call is as today |
| S10 | 1b | The entered method calls `self.other()`, and a class below defines `other` again | Rule 4 | `overridden` for `other`; the first method is entered |
| S11 | 1b | A class whose base is not resolved, but has the name of the declared type, defines the method | Rule 4 | `overridden` |
| S12 | 1a | A syntax error in the imported file, and in the calling file | The languages differ today | Imported: `file_not_read`. Calling: an answer in Python, `file_not_read` in JavaScript |
| S13 | 1b | `repo = make()`; a parameter without a type; `repo: Union[A, B]` | Only stated classes count | `form_not_read` |
| S14 | 1b | The method is in a project base; a base from a package stands before that base | The package can have the method too | Entered; `from_package`. A base at the ninth level: `limit` |
| S15 | 1b | A FastAPI handler with `repo: Repo = Depends(…)`; the method uses `self.table` in SQL text and no argument | `repo` counts as a request source in the handler | No request source from `self` |
| S16 | 1c | `check` is defined, then `from b import *`, and `b.py` has no `check` | The row "import of everything after the function" | The index gives `check` with a star step; `calledDefinition` gives nothing, as today |
| S17 | 1c | Two modules that import each other with a star | Must end | One definition or `not_defined` |
| S18 | 1b | A plain function `def check(a, *, b)`, called by name, that contains a check, calls helpers and returns a constant | It is reached by the old path today and stops at the `*` | Its operations are added. Value and gap of the call, the old counter and all old records are as today |
| S19 | 1b | `repo.find(checked)` and then `repo.find(raw)`, and the other order | The order must not decide what is shown | Both records, in both orders |
| S20 | 1b | A newly followed method stores a request value that a page of another route prints | Tables are shared by all entries | The old record of the other route is unchanged |

## Same result every time, and the cost

- **Only the source decides.** No Node, pip, installed package or `tsconfig.json` of the target is needed. (`langjs` reads the path aliases of a `tsconfig.json` in the project as it does today.)
- **Built once, and lazily.** Each file's table is made when a question first needs it. In JavaScript a lookup that loads a module can change which files the scan reports, so its adapter answers only from loaded files, as `readUnreadCalls` does today (`summaryNoLoad`).
- **Only facts of one file are kept, never an answer.** An answer that is given before a file is loaded would stay wrong afterwards. The index also writes into no table that an old lookup reads: that [lost a record before](../learnings/detection-generalization/following-calls.md#how-firm-it-is).
- **Cost.** One walk for each file, and a fixed limit of steps for each question. The classes below a class are collected once, for Python only, where all files are read before the first question. No cost grows with the number of paths.
- **Limits.** A file over 2 MiB is not read, as today. No time limit, because it would make two runs differ.
- **Order.** Definitions are listed by file and position, never in the order of a Go map. A test counts steps while the number of files doubles.
- **Scan time.** At most 5 % more on the largest sample. The pull request reports it.

## Risks

| Risk | How it is seen | Answer |
|---|---|---|
| The index becomes one more resolver, and two disagree | `TestSymbolsAgree` in `langpy`: for every name and call in the fixtures where the old Python lookup and the index both answer, the definition is the same | The strict pair is replaced in 1a. The old answer comes first |
| A wrong target puts a weakness on the wrong route | S2, S3, and the lists of added records in 1b and 1c | One definition or none. `Steps` shows the line that led there |
| It grows toward a type checker | A new form in `Declared` or `Expression` without a real case in the table above | The closed forms of [rule 3](#rules-of-the-lookup). A result, loop or condition is never a source of a type |
| The adapter becomes a list of all the ways | A review finds one more form that gives a **wrong** answer | A form that is missing gives `form_not_read`. On the third wrong answer of one kind, [change the approach](../standards/design-principles.md#4-nothing-fragile) |
| A framework gives an object of another class than the declared one | Not visible in the source | Accepted. The record names the declared type in its steps |

## What the trial built

The trial was step 1a for both languages: `parse/symbols.go`, one adapter in `langpy` and one in `langjs`, and `calledDefinition` of both languages asking the index. The code is not merged and not kept in the repository. This section holds what is needed to build it again. The lines and the comparison are in the [results](../evaluation/shared-symbol-index.md#step-0b-the-trial-of-step-1a).

### The interface as it was built

It differs from [the sketch above](#the-interface). One question, `Refers`, was enough: a method is the answer for a member of a constructed object, so questions 2 and 3 became steps inside it.

```go
// scan/internal/parse/symbols.go
type Place struct { File string; Node *sitter.Node }

// Symbol: a function, a class or a module of the project, or the reason why not.
// For a method of a constructed object At is the class and Method the member in it.
type Symbol struct { At Place; Method *sitter.Node; Open SymbolReason; Steps []string }

// Definition is one statement that can give a name its value. With a Path it is an
// import of Name from that path. With Open the language does not read it.
// Declared marks a function or class that the statement itself declares.
type Definition struct { At Place; Fields []string; Path, Name string; Open SymbolReason; Declared bool }

// ExpressionForm: name, member, loaded module, construction, written object,
// definition, module, or other.
type ExpressionForm struct { Kind int; Node *sitter.Node; Key string }

type SymbolForms struct {
	Root       func(file string) *sitter.Node                         // nil: the language does not answer from this file
	Expression func(p Place, fields []string) ExpressionForm          // the form of an expression
	Bound      func(p Place) []Definition                             // every statement that can give the name its value
	Exported   func(module Place, name string) []Definition           // the same for a name of a module
	Imported   func(d Definition, fields []string) []Definition       // what stands behind an import
	Class      func(class Place, name string) *sitter.Node            // the member that defines a method
	CanChange  func(what int, p Place, name string) bool              // can other code replace it?
	MaxSteps, MaxImports int                                          // zero is no limit
}

func (x Symbols) Refers(p Place) Symbol
```

### The walk

The shared code keeps a list of members that are still to be read, and takes one step at a time:

| Form of the expression | Step |
|---|---|
| Name | Ask `Bound`. With exactly one definition, go on with it. With none or several, stop |
| Member, `a.b` | Go on with `a`, and put `b` in front of the members to read |
| Definition with an import path | Count one import, ask `Imported`, and go on with the one definition that it gives |
| Loaded module as a value (JavaScript `require`) | Ask `Imported` for the whole module |
| Construction | Exactly one member must be left. Resolve the class, ask `Class` for that member as a method |
| Written object (JavaScript) | Take the member with the first name, go on with the rest |
| Function or class | The answer, when no member is left and `CanChange` says no |
| Module (Python) | The answer when no member is left. Otherwise ask `Exported` for the first member |
| Anything else | `form_not_read` |

`CanChange` is asked at five places: the object of a name whose member is read, a member by its name (in the file of the expression), a definition, the class of a construction, and a member of a written object.

**Rules of the walk that the first version got wrong or that the table does not show:**

- **The members of a definition come first.** When a definition is followed, its own `Fields` are put in front of the members that are still to be read, also when the definition is an import. The first version dropped them for an import.
- **A step is counted** for a member, a construction, a written object and a followed value. An import is counted as an import and not as a step. A definition with `Declared` is no step.
- **The limit of imports must not apply to a module that an import gives.** `stage` follows a ninth import only when it gives a module. When it gives any name of a module, also a function or a class, it stops. The trial checks the limit when a definition is looked at, also for that module, so it stops one import too early ([difference 3](#five-answers-that-differ)).
- **A construction whose callee is a method is `form_not_read`.** The trial does not have this rule: it resolves the callee, gets a class with a method, ignores the method and looks the next member up in the same class. That gives a wrong answer ([difference 4](#five-answers-that-differ)).
- **A construction with no member left to read, or with more than one, is `form_not_read`.**
- **A method that is the answer for a plain name** (`const t = ledger.touch` and `t(name)`) is new: `stage` gives nothing there. A build decides whether the caller keeps or refuses it ([difference 5](#five-answers-that-differ)).
- **The count of imports starts again** for the class of a construction and for a member of a module.
- **Which answers are `form_not_read`.** JavaScript: a name that is a parameter, and a declaration that is no plain pattern (a default, a rest, an element of a list). Python: an assignment whose value is not a construction, and every binding that is no function, class, assignment or import.
- **Python only:** a module that sets names by their text (`setattr`, `globals()`) gives `can_change` for each of its names that has one binding; a name with several is `several_definitions`. For `from lib import b`, the name of `lib` counts when the file `lib/b.py` does not exist, the file counts when `lib` does not give the name, and with both the answer is open.

### What is shared and what is not

| | Lines of 186, estimated from reading |
|---|---:|
| Used by both languages: the types, the walk over name, member, construction and definition, "one definition or none" | about 145 |
| Used by JavaScript only: a loaded module as a value, a written object, the limit of all steps | about 22 |
| Used by Python only: a module as an answer, `Exported`, the limit of imports in a row | about 19 |

Of the five `CanChange` questions, three are answered by JavaScript only and one, a member by its name, by Python only.

- **The counting stays in the adapter,** as [the table of differences](#what-stays-different-in-1a) expected. Python follows an assigned value only when it is a construction. JavaScript follows every value. So the adapter says what is a step, and the shared code counts.
- **The limits could not be one number.** JavaScript limits all steps to 14. Python limits imports in a row to 8 and starts the count again for a member of a module and for the class of an object.
- **JavaScript keeps its own code for exports.** `onlyExport` and `importRefs` use up members while they follow an export, so `Imported` hands them the members and gets complete definitions back. `Exported` is asked by Python only.
- **The syntax-error rule fits into `Root`:** the JavaScript adapter gives no tree for a file with an error; the Python adapter refuses such a file only when it is imported.
- **Old code that went:** `boundTo`, `boundBy`, `memberOf` and `moduleDefinition` in `langpy`, `onlyValue` and `onlyValueOf` in `langjs`, 145 lines. `bindingsIn`, `runsAsWritten`, `onlyExport`, `ownMethod`, `classReplaced` and `plainPattern` stay and are called by the adapters.

### Three defects of the first version

A first review that wrote its own programs found them. They are listed because **both tables and 18 applications passed with them.** The first two are repaired in the trial. The repair of the third did not hold.

| Defect | Example | What a build needs |
|---|---|---|
| Members dropped when an import led to another import | `from lib import ledger` and `ledger.touch(name)`, where `lib/__init__.py` has `from .b import ledger` | A row with a member behind two imports, in each language |
| A declared function at the end of a chain cost a step | 14 JavaScript names in a row for one function | A row at each limit, and one longer |
| The limit of imports was checked one import too early | A ninth Python import that gives a module | The same |

### Five answers that differ

No test of the repository has them, and no report of the 18 compared applications shows them. The trial does not repair them. A second review found the last two, and showed that the repair of the third did not hold. **The list is not complete:** equality was shown only for the shapes that someone ran. A real build has a row for each, and pins or removes the difference.

1. **Python, a module name in brackets:** `(b).check(name)`. `stage` reads the brackets away in one place and not in another, and gives nothing. The trial reads them away everywhere and gives the function.
2. **JavaScript, a member call that reaches a class which has a method with the name of that member,** such as `b.Ledger()` for a class `Ledger` with a method `Ledger`. `stage` takes the last name of the call as the method and shows it. The trial shows nothing, because the call constructs no object.
3. **Python, a ninth import in a row that gives a module,** with a member read from it. `stage` gives the function, the trial gives nothing. This is the third defect above; its repair did not hold.
4. **Python, a method called on the result of a method: a wrong answer.** `Ledger().make().touch(name)`, or `item = ledger.make()` and then `item.touch(name)`, where `make` returns an object of another class. `stage` gives nothing. The trial gives `touch` of `Ledger`, which is code that the call does not run. The walk takes every call for a construction and does not see that the callee is a method.
5. **JavaScript, a method that is taken out of its object and called by a plain name:** `const { touch } = new Ledger()` and `touch(name)`, or `const t = ledger.touch` and `t(name)`. `stage` gives nothing, the trial gives the method.

### What the census adds

- **Methods called on the class itself** are the form of an application that nobody had used: in dvpwa, 16 handler calls go to static methods of five imported classes, and the 10 SQL operations that are recorded behind them have no route. [Case 3](#acceptance-cases) has this shape.
- **Methods on a parameter with a declared type, and the bare `*`,** were seen in capital only.
- **The reasons** of 31,651 calls in three languages are in the [results](../evaluation/shared-symbol-index.md#what-every-call-refers-to-by-language-and-reason). No call reached a limit.

## When to build it

**Not for Python alone.** By the [estimate above](#index-or-direct-repairs), the direct repairs give the same records with less code, and step 1b needs nothing from JavaScript.

Build it when one of these is true:

| Reason | What it gains |
|---|---|
| A second user needs the lookup: the cross-file tier of the source slice (pull request 643), the stored-record facts of [issue 645](https://github.com/zazzcode/zazzles/issues/645), or the code shown for an unread call through a star or a declared type | It asks one function, and gets the same answer and the same reasons in each language |
| A third language needs a strict lookup | It writes one adapter and no third lookup |
| The direct repairs have made `langpy` hold a second copy of the walk | The copy goes |

**How to start then.** Build step 1a from the interface above. The gates are those of [Steps and gates](#steps-and-gates): both `TestUnreadCallDefinition` tables unchanged, and the comparison of whole applications with no difference. The trial passed both and still had [three defects](#three-defects-of-the-first-version) and [five differences](#five-answers-that-differ), so add their rows to both tables before the move, and let a reviewer write programs of its own. If the direct repairs were built in the meantime, their entry point `followedDefinition` becomes one more caller of the index, and the forms that it reads become forms of the Python adapter.

**Other languages.** These are estimates. No code was written for them.

| Language | What the index would mean |
|---|---|
| PHP | Nothing now. It has its own class index and follows methods, and no loss was shown. It can move behind the same questions later, without a finding to gain |
| Java, when it is supported | The walk carries over: a name, a member, an import, a construction, a method of a class. The adapter will be larger than the two that exist, because Java resolves names by packages, declares a type for every value and can have several methods with one name. The shape was fitted to two languages that resolve names by files and assignments, so expect a new form and perhaps a new question |

**The cost of waiting:** the strict lookup stays written twice, and a consumer that comes before the index writes its own or calls `langpy`.

## Considered and rejected

- **A full stack graph.** The rules for each language are the work, and most of them exist in our packages. It resolves names, not types, so `repo.find()` would still need question 3. A rewrite would put at risk what works today.
- **A SCIP index from the public indexers,** tested on 2026-12-25 with `scip-python` 0.6.8 and `scip-typescript` 0.6.2, on the commits [above](#the-evidence) (the commit of juice-shop was not noted). It resolved 24 of 24 repository calls and 73 of 73 names in `Depends(f)` in capital, but 0 of 9 handlers through a star import in pygoat,
  0 of 35 methods set with `this.x =` in NodeGoat, and 0 of 251 methods of injected services in the juice-shop frontend without Angular installed. It needs Node, 110 MB of packages, pip and a usable `tsconfig.json`, so results depend on the machine. It has no call graph and no data flow, and skipped files
  without a warning.
- **C instead of Go.** The scanner is Go and Tree-sitter is bound there. A core in C adds a build step and gains nothing at these sizes.
- **An index of every method by name, with the model choosing.** [Rejected before](../learnings/tried-and-dropped.md#giving-the-model-more): the model would choose the class.

This is also not the [graph in memory](../learnings/tried-and-dropped.md#finding-the-weak-code) that was built and removed. That graph could not change one finding.

## The five questions

The [design principles](../standards/design-principles.md#before-you-build-five-questions) ask them. The answers to 1 to 4 stand above: [the pattern](#what-it-is), [three different cases](#acceptance-cases) (1, 4 and 6), [every language](#is-an-adapter-needed), and [the simplest version](#the-smallest-alternative-three-direct-repairs) with what is lost.
**5. How does it fail, and is it seen?** It answers "not resolved, because …". The user sees the old gap of the call, which stays on the record. The reason itself is seen only by us in step 1, in the tests and on the results page. A resolved call that is wrong shows its steps.

## Decisions for the owner

| # | Needed before | Decision | Choices | Recommendation |
|---:|---|---|---|---|
| 1 | 1a or the first direct repair, **after step 0** | Index or direct repairs? | Index; direct repairs | **Whatever the [trial](#steps-and-gates) says.** Its lines and differences are on the results page |
| 2 | 1b or the first direct repair | May this work follow new code before the parity plan's 03a and 03b, with the [whole exception](#the-exception-to-the-parity-contract): one walk, no full merge, its own smaller limits, and a part of 07 section 4.3 taken over for Python? | Yes; no, build 03a and the [Python part of 03b](#the-exception-to-the-parity-contract) first | **Yes,** under the [one rule](#the-one-rule-for-new-following). It is about a tenth of the code, and parity 07 can build on it |
| 3 | 1a or the first direct repair; step 0 uses `stage` | Base branch | `stage`; the open stack of pull request 635 | **`stage`.** The code that is needed is there |
| 4 | 1a or the first direct repair | Is this the "Python reading repairs" contract? | This page becomes it; a contract is written separately | **Separately, and short.** It names the four slices and links here |
| 5 | 1d | May 1d take a gap away when a constant is sure? | Yes, with every changed status listed and a small paid check; no, leave 1d out | **Yes, as the last slice.** It has the smallest gain and can be dropped |
| 6 | Nothing waits for it | Open a tracking issue? | Yes; no | **Yes, one,** linked from issue 645 |
| 7 | The end of 0b | Include in step 0 a Python application that nobody used in development? | You name one; no | **Name one.** The forms were chosen from samples that we know |
| 8 | 1a | May this one adapter come before steps 1 to 4 of [Language Adapters](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#how-to-get-there)? That proposal recommends them first and is not approved | Yes, this one only; no, those steps first | **Yes, this one only.** It replaces a lookup that is written twice and changes no result. If pull request 635 merges first, most of those steps are done and the question is gone |
| 9 | 1b | One operation in a function that is now followed, or that a route is now known to run: two records, or one? | Keep the record under the function and add one under the route; replace the first when every call of the function is resolved | **Two in step 1.** One record saves requests, but breaks the one rule. For it, `functionsNamedIn` would ask the index as well. Look at it again with the counted requests |
| 10 | 0a | May step 0 start, with the comparison test and the throwaway trial, once this page is merged? | Yes; no | **Yes. Decided by the lead.** It changes no shipped behavior |

**Decided by the lead** on the owner's direction to follow the recommendation, 2026-12-25, and reversible: decision 10, the one rule for new following with its named exception in 1c, and its change in shared `parse` code.

**Decided by the owner, 2026-12-25,** after step 0:

| # | Answer |
|---:|---|
| 7 | The unused application is [dvpwa](../evaluation/shared-symbol-index.md#the-unused-application-decision-7) |
| 1 | **Direct repairs.** The index is not built now |
| 8 | No answer needed. It follows from decision 1: no adapter is built |
| 2 | **Yes,** new following may start before 03a and 03b, under the one rule |
| 9 | **Two records.** The one under the function stays, and each route that calls the operation adds one |
| 5 | **Yes,** a sure constant may take a gap away, as the last slice |

Decision 4 is answered by the contract, [Python reading repairs](../specifications/scan/python-reading-repairs.md), and 3 by its base, `stage`. Decision 6 is open.

## For the builder

This section is for the index. With the direct repairs, base, worktree and commands are the same.

**Base.** Branch from `origin/stage`. `langpy`, `langjs` and both strict lookups are there. The names of the adapter files come from pull request 635 (`scan-astra-modules`), a draft on top of 634 and 627 that is not on `stage`:

New files: `parse/symbols.go`, `langpy/adapter_symbols.go`, `langjs/adapter_symbols.go`. **While 635 is not merged,** say in the pull request that PHP is "not built", and expect a small conflict in `readUnreadCalls` of both `unread_calls.go` later. **When it is merged,** its tests ask for three things in `parse/adapter_list_test.go`:

1. **The list:** a row for `SymbolForms` in `adapterFiles`.
2. **PHP:** `SymbolForms` in the case of `adapterLocation` for `langphp`, which means "not built".
3. **Fields:** `TestAdapterList` rejects a field that no code in `parse` reads. So `Declared` is added in 1b, not in 1a.

`TestAdaptersSpeakGrammar` rejects every string in an `adapter_*.go` file that is no word of the grammar, and has no exceptions. `Optional`, `Annotated`, `__all__` and `setattr` are none. (`require` is one, in the TypeScript grammar.) So the functions that know such words stand in `langpy/symbols.go`,
and the adapter file only hands them over. On `stage` they are placed in the same way.

Pull request 640 changes `langpy/calls.go` and 643 changes `langpy/modules.go`. Look at them before 1b. `.zazz/proposals/language-modules/` is not yet on `stage` and is not needed.

**Worktree.** A new sibling under the container of the bare repository, registered with `.bare/` ([worktree setup](../docs/worktree-setup.md#creating-feature-deliverable-or-proposal-worktrees)). From the container:

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
git --git-dir=.bare worktree add scan-symbol-index -b scan-symbol-index origin/stage
```

**Before code:** each decision has its step in the [table](#decisions-for-the-owner). Code that stays needs the merged contract too.

**Read first,** in this order:

1. `AGENTS.md`, [design principles](../standards/design-principles.md), [tracing](../standards/tracing.md), [following calls](../learnings/detection-generalization/following-calls.md)
2. `scan/internal/langpy/unread_calls.go` and `scan/internal/langjs/unread_calls.go`, with their tests: the strict lookup, twice
3. `scan/internal/parse/unread_calls.go` and `bindings.go`: how a shared function asks a language today
4. `scan/internal/langpy/calls.go` (from line 240), `general_entries.go` (`owner`, `ownArguments`), `general_routes.go` (`handed`), `values.go` (`identifier`)
5. `scan/internal/langjs/module_lookup_property_test.go`: a lookup that was added before, with its switch and its off-and-on test. `lookupOnlyCall` (`helper_resolution.go`) is how its result is left unused
6. `scan/internal/langpy/function_uses.go` (`functionUses`, `functionsNamedIn`) and `function_roots.go` (`functionRoots`, `covered`, `isRoot`): why a function keeps its own record
7. `scan/internal/parse/entry_context.go` (`FinalizeEntries`): how a record changes the IDs of its route. `general_entries.go` (`generalEntries`) and `general_routes.go` (`generalRoute`): the entry without a handler

**First test.** `TestSymbols`, once in `langpy` and once in `langjs`, because the module sets are not exported. Both have the same rows: "function of the file", "renamed import", "object of an imported file", "two definitions" and "method that is replaced". Each row
has the same name and the same expected answer in both. It does not compile before 1a.

**Commands.** While working: `go test ./scan/internal/parse ./scan/internal/langpy ./scan/internal/langjs ./scan/cli -count=1`. Before each push: all checks of the [contributor guide](../../docs/contributing.md#verification).

**Step 1 is done when,** for both choices:

- its slices are merged, or stopped with their numbers on the results page;
- the cases 1 to 8 and S1 to S20 pass, each "another way" included, apart from those of a stopped slice;
- the comparison on all applications shows every old line still there, apart from the listed ones of the named exception in 1c and of 1d, and no difference in JavaScript, TypeScript and PHP;
- [Python support](../../docs/scan/python-support.md) says which forms are followed and which are not.

With the index, the strict lookup also exists once, and its old code is deleted in both languages. With the direct repairs, `calledDefinition` gives the same answers as before; S5 is not tested, and the cases that expect a reason expect today's record.

No step needs a model or a key, except the paid checks of 1d and of step 2.

**Not checked.** The sketch of [the interface](#the-interface) was not compiled; [the one of the trial](#the-interface-as-it-was-built) was, and its line counts for step 1a are measured. The counts for 1b, 1c and 1d are still guesses. How often `overridden` would stop a real application is not known. PHP was read only as far as the names above. Nothing was tried for Java.
