# A shared symbol index: what a name refers to, asked the same way in every language

**Draft for the owner · 2026-12-25 · Code Scan.** Nothing here is approved or built. Statements about the code were read on `origin/stage` at `41ec794ca`, and line numbers are of that commit. Line counts of code that does not exist yet
are estimates. The traces of 2026-12-25 used another build, see [the evidence](#the-evidence).

## Decision requested

1. **Allow a throwaway trial first.** One lookup in `parse` says what a name refers to. The same strict lookup is written twice today, for Python and for JavaScript, and the trial replaces both without changing any answer.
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

As in [Language Adapters](language-adapters.md#one-meaning-for-each-word). That proposal is a draft too, and this one [depends on it](#is-an-adapter-needed):

- The **index** is shared code in `parse`. It holds the algorithm: follow a name from step to step, count the definitions, stop at a limit.
- Its **Language Adapter** is one table for each language, `SymbolForms`. It says how the language writes an import, a class or a type.
- That proposal leaves the reader of a language (`pythonSet`, `moduleSet`) where it is. This one agrees: the big readers stay. Only the question "which definition?" gets one shared answer.

[Python checks](python-checks.md) adds check families to Python. This proposal adds no family. It makes code readable that those families, and the ones of today, need.

## Why

Three Python sample applications were traced offline on 2026-12-25. Of 73 real weaknesses, 56 had no record. **47 of them are missing because Python has no code for the family, not because of a lookup.** So the index alone finds few new weaknesses in these
samples. What it repairs is this:

| Form | What happens today | Seen in |
|---|---|---|
| Method of a project class: made in the function, made once in a module, static, or on a parameter with a declared type | The dangerous call is recorded under `function X`, without its route or its request value. JavaScript, TypeScript and PHP follow the forms that were probed | capital: 24 calls of repository methods, all on typed parameters. 7 of its 9 missed weaknesses pass through one |
| Parameters after a bare `*` | The walk stops | capital: 22 of those 24 calls go to such a method |
| `from .views import *` | The route has no handler. The code is read as a function without a route | pygoat: 9 of 9 routes of `challenge/urls.py` |
| Constant from another project file | The value stays open and the record has a gap | DVGA: 1 record. The form also stands in vulnapp-python |

**Who needs the answer:**

- **Call following,** in `langpy/calls.go` and the route readers.
- **The code shown to the model for a call that was not followed.** `parse.ReadUnreadCalls` asks each language through `UnreadCallForms.Definition`. Both answer with a function named `calledDefinition`, built on the same rule: *only names with one definition*.
- **Later:** the source slice for the model (pull request 643), whose tier "shares a name" stops at the file, and the stored-record facts of [issue 645](https://github.com/zazzcode/zazzles/issues/645).

### The evidence

- **Build:** commit `0c5277ac7` of draft [pull request 643](https://github.com/zazzcode/zazzles/pull/643). It is not on `stage` and changes files in `langpy`. Step 0 repeats the four counts of the column "Seen in" on `stage`.
- **Method:** one agent for each application read the source by hand and scanned it once offline, without a model. Small programs with one form each showed which forms are followed.
- **Numbers and items:** draft [pull request 646](https://github.com/zazzcode/zazzles/pull/646) holds them in `.zazz/evaluation/python-sample-traces.md`, not yet merged.

| Application | Commit | Used for |
|---|---|---|
| [capital](https://github.com/Checkmarx/capital) | `70c0bfd` | Traced |
| [pygoat](https://github.com/adeyosemanputra/pygoat) | `2aa4cc1` | Traced |
| [DVGA](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) | `a961308` | Traced |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | `700c477` | One form, case 7 |
| [NodeGoat](https://github.com/OWASP/NodeGoat) | `c5cb68a` | One form, case 8 |

### There is more than one resolver already

| Language | Loose: the first match | Strict: one definition, or nothing |
|---|---|---|
| Python | `resolve` (`modules.go:398`), `definition` (`function_uses.go`) | `calledDefinition`, `boundTo`, `boundBy`, `bindingsIn` (`unread_calls.go`) |
| JavaScript, TypeScript | `resolve` and `resolveBase` (`modules.go`), `moduleMember` (`module_members.go`), `resolveRefs` (`package_origin.go`) | `calledDefinition`, `onlyValue`, `onlyExport`, `ownMethod` (`unread_calls.go`) |
| PHP | `classIndex` | None |

An index beside these is one more. It is worth building only when it **replaces** some. The strict pair is the place to start: both answer the same question, each has a table test, and no value flow depends on them. They [count definitions and steps differently](#what-stays-different-in-1a), and that is what the trial has to settle.

## Index or direct repairs

| | Direct repairs in `langpy` | Index |
|---|---|---|
| New lines without tests, estimated | 320 to 420 | 550 to 700, and it removes about 300 old ones |
| Risk | Low to medium. Each repair is local, but each needs its own guard against a wrong target | Medium. The move must not change an answer |
| JavaScript gets | Nothing | One rule with Python for the strict lookup. No new record in step 1 |
| The next consumer | Writes its own lookup for each language, or calls `langpy` | Asks the index |
| Python resolvers afterwards | As many as today, with new cases in several | As many as today: one moved, one rule |

The lines of the index, for each step. "Lines" are the added lines of Go files that are not tests, as `git diff --numstat` counts them:

| Step | Index and adapters | Callers | Stop above |
|---|---:|---:|---:|
| 1a | 330 to 400: about 200 shared, 65 to 100 for each adapter | 10 to 20 | 450 |
| 1b | 80 to 100: declared types, bases, overriding | 60 to 80, with the bare `*` | 220 |
| 1c | 40 to 50: the star rule | 10 to 20 | 90 |
| 1d | 0 | 20 to 30 | 50 |
| All | 450 to 550 | 100 to 150 | 810 |

**For Python alone the index does not pay for itself.** It costs about 1.7 times the code for the same records. It pays from the moment JavaScript answers through it too. Two rules of ours say the same:

- An adapter needs [two languages that write the form differently](language-adapters.md#the-test-is-an-adapter-needed).
- Code that one language uses [stays in that language's package](../standards/code-structure.md#1-package-layout).

So an index in `parse` with a Python reader only would break both. That is why the first pull request moves the strict lookup of **both** languages. It touches no JavaScript flow, so JavaScript and TypeScript reports and requests stay byte for byte.

### The smallest alternative: three direct repairs

A complete choice, without steps 1a, 2 and 3. It obeys the same [rules for callers](#how-the-callers-use-it): the old path first, own counters, and the call keeps its value.

1. **A second entry point, about 60 to 80 lines.** `followedDefinition` in `langpy` is asked only by the callers that follow code. It uses `boundTo` and `boundBy`. The new forms below stand behind an argument that `calledDefinition` leaves off, so the code
   shown for an unread call does not change, and the rows "import of everything" and "import of everything after the function" keep their answers.
2. **Methods, about 160 to 220 lines.** `followedDefinition` also accepts a parameter with a declared type, a call on the class itself and a method of a project base. It refuses a method that a class below defines again (`overridden`), or that
   any project file replaces. `calls.go` asks it after the old path, with own counters. `helperFrame` skips a bare `*` and binds what follows by keyword.
3. **Star imports, about 60 to 70 lines.** `boundBy` and `definitionAround` look a name up in the project modules that are imported with a star.
4. **Constants, about 40 to 50 lines.** A name without a value in the file is looked up with `boundTo`, literal text is used, and a write from any project file refuses it.

**Its gates.** The table `TestUnreadCallDefinition` of `langpy` and `TestArchitectureBaseline` pass unchanged after every repair. The [cases](#acceptance-cases) of 1b, 1c and 1d hold, and the [comparison](#the-comparison) as for those steps. The cases of 1a are then only a check
that nothing changed.

Choose this when the three repairs matter now and no second consumer is planned this quarter. What is lost: the lookup stays double, and the next consumer writes it once more.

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
- **`Steps`** becomes evidence on the record, and lets a caller refuse a kind of answer that it did not get before.

**The reasons are a closed list:**

| `Open` | Meaning |
|---|---|
| `not_defined` | No project file that was read gives this name |
| `several_definitions` | More than one statement can give it a value, or a local name and a later star import both do |
| `can_change` | The name or method is written elsewhere or by its text: `setattr`, `globals()`, `ledger.touch = f` |
| `file_not_read` | The file has a syntax error, is over 2 MiB, or is not loaded |
| `from_package` | The name, or a base that comes before the class with the method, belongs to a package, or a star import of a package can give the name |
| `overridden` | The class comes from a declared type, and a project class below it defines the method again |
| `form_not_read` | Any other form, also an object whose class neither a construction nor a declared type gives |
| `limit` | Too many steps |

**Who reads a reason in step 1:** the tests, and the list of names that are still open, which steps 0 to 1d put on the results page. No report shows it. A reason that no case and no list uses is removed.

**What an adapter supplies:**

| Field of `SymbolForms` | Answers | Python today | JavaScript today |
|---|---|---|---|
| `Root` | The tree of a file, nil when it was not read | `s.modules` | `s.modules`, under `summaryNoLoad` |
| `Bound` | Every statement that can give a name its value in the scope of a position | `bindingsIn`, on `parse.Bindings` | `nameDefs`, with `originIndex().assigned` |
| `Exported` | The same for a name of a module, with the rule for private names (`_x`, `__all__`) | `bindingsIn` for the module. New for star imports | `onlyExport`, `importRefs`, `exportRefs` |
| `Expression` | Which known form an expression has: name, member, construction, definition, other. In JavaScript also `require(…)` and an object with members | Inside `calledDefinition` and `boundTo` | Inside `onlyValue`, with `moduleLoad`, `memberKey`, `objectMember` |
| `File` | The project file of an import path | `importModule` | `importModule` |
| `Class` | The members of a class under a name, and its bases | `bindingsIn` for the class; `ownerOf` for bases | `ownMethod`, on `classMembers`. Bases are not read |
| `Declared` | The type name of a parameter | New | Not in step 1. `typedMethods` reads it for the flow |
| `CanChange` | Whether the module can replace a name or a method | `bindingIndex`, `runsAsWritten` | `contractStable`, `classReplaced`, `exportedObjectWritten` |

`Declared` and the bases in `Class` come with 1b, the star rule in `Exported` with 1c. `Root` and `File` ask the reader of the language, as `UnreadCallForms` does today. If a ninth question is needed for step 1, that is a [reason to stop](#steps-and-gates).

### What stays different in 1a

The two lookups share the question and the walk from step to step. They do not share the counting, and 1a keeps that:

| | Python | JavaScript |
|---|---|---|
| What counts as a definition | Every use that is not known as a plain read (`parse.Bindings`) | The declarations and assignments that `nameDefs` lists. `contractStable` refuses a name whose object is written, passed on or gets another name |
| Limit | 8 imports that are passed on (`boundBy`). The count starts again for the class of an object | 14 steps of any kind (`maxOriginDepth`), and 4 exports that are passed on (`exportRefs`) |

The adapter says what is a definition, and the index counts. The limits are numbers in the same table, one for each kind of step, and no ninth question. A limit of 8 for both would turn a JavaScript answer after 9 to 14 steps into `limit`. A shared counting rule is a change of its own, after 1a, with its own comparison.

### Is an adapter needed?

Language Adapters asks [four questions](language-adapters.md#the-test-is-an-adapter-needed) before a new one:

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

### How the callers use it

These rules keep [following more code only adds records](../standards/tracing.md#following-more-code-only-adds-records):

- **Beside the old path, not instead of it.** For a call, the old path runs first and gives the value. If it entered no project function, the index is asked. This order matters: `calls.go` answers a call named `join` or `split` by
  its name for every receiver, and `get` when the receiver carries request data or fields, as a FastAPI parameter does. Such a call returns before the end of the function. For a route handler or a constant, the index is asked only where the old lookup gives nothing.
- **Enter, record, and leave the call as it was.** Records inside the method are added. The value of the call, its gap `python_call_unresolved`, and the guards and context of the caller stay as today. Three attempts to use the result
  [lost records](../learnings/detection-generalization/following-calls.md#what-happened).
- **Own counters.** A handler may run 24 helper calls today (`flow.go`, `calls`). Newly followed methods, and all that runs inside them, get their own 24, with depth 3 as today. Otherwise they use up the budget of calls that are followed now, and old records vanish.
- **No writes into shared tables.** What the method stores in `pythonSet` (`writes`, `followed`) is taken back afterwards, as `readFunction` does with `writes`, so that no record of another entry changes. When the entry already has a record of the same kind at the same place, nothing is added.
- **`self` is an unknown value without a source.** In a FastAPI handler every parameter counts as a request source, so `repo` carries one too. It must not enter the method as `self`. What the fields of an object hold is for parity 07.

## What is not in it

| Subject | Where it belongs | Why |
|---|---|---|
| Parameters after a bare `*` | **Step 1, as a direct repair in `langpy/calls.go`.** Not in the index | It binds arguments and is no lookup. Without it 22 of the 24 calls of capital gain nothing |
| A function that the framework runs before the handler (`Depends(f)`) | The same contract, as a slice of its own | `f` resolves today. What is missing is that its result fills a parameter. Issue 645 needs it |
| The value that a method returns, fields set in a constructor | [Parity 07](../specifications/scan/detection-parity/package-1-following-code/07-bindings-and-objects.md), which can ask the index for the class | It is value flow |
| `self.repo.find()`, where the constructor makes `repo` | Counted in step 0, first candidate after step 1 | It needs a rule for who else writes the field |
| What a handler returns is the response | The exposure update: sensitive fields of a stored record in a response, a specification in draft [pull request 650](https://github.com/zazzcode/zazzles/pull/650) | It is a fact about the entry |
| A type that follows from other code: a function's result, a loop, a condition | Nowhere | This is the way to a type checker |
| Calls by text or key: `getattr(x, n)()`, `HANDLERS[n]()` | Nowhere here | The source does not name the target |
| PHP | Not built. It has its own class index and follows methods | No loss was shown. Its cell in the adapter list says "not built" |

### Relation to the "Python reading repairs"

The access check ([issue 645](https://github.com/zazzcode/zazzles/issues/645)) requires methods, the bare `*`, `Depends` and star imports before its first phase, and does not own that work. The exposure update would gain from it and does not wait for it.

**This proposal is the design for part of that contract.** The contract has four slices: methods with the bare `*`, star imports, constants, and functions that the framework runs. This page designs the first three. The fourth needs its own design and does not wait for the index.

| The contract | |
|---|---|
| File | `.zazz/specifications/scan/python-reading-repairs.md` |
| Author | The builder of this work, after the answer to decision 1. The owner approves it |
| Branch | `python-reading-repairs`, a draft pull request on `stage`: first the results page of step 0, then the contract |
| Merge | Before the code of 1a, or before the first direct repair |

## Steps and gates

Each row is one pull request. 0b shares its own with the [contract](#relation-to-the-python-reading-repairs), and step 3 needs several.

| Step | What is built | Evidence to go on | Stop when |
|---|---|---|---|
| **0a Comparison** | The test that [compares applications](#the-comparison). It has to be on `stage` first, because it runs on the old commit too | Two runs on one commit are equal | |
| **0b Census and trial** | Results page only. **Census:** calls and names that lead to a project definition but are not resolved, by form, language and reason; the four counts of "Seen in", on `stage`. **Trial:** a throwaway 1a for both languages, not merged | **Census:** each form of step 1 occurs in at least two applications outside tests, or costs a route. **Trial:** the page lists its lines (shared, Python, JavaScript, callers, removed) and every difference in the two tables, the baseline and the comparison. Then decision 1 | A form does not occur. It is left out, and the page says so |
| **1a Move** | `parse/symbols.go` and two adapters. `calledDefinition` of both languages asks the index. Only the forms that its language reads today. Each later slice adds its own, and `calledDefinition` refuses them by `Steps` until step 2 | Both `TestUnreadCallDefinition` tables pass unchanged. `TestArchitectureBaseline` passes without a new golden. The comparison shows no difference | A row or a byte changes and the reason is the shared rule. A ninth question. Too many lines. Then make the direct repairs |
| **1b Methods** | `calls.go` runs a method that the index finds. The bare `*` is bound | The cases of 1b. The comparison: no record lost, none closer to Protected, the added requests counted | A record is lost in a second form after one repair |
| **1c Star imports** | The handler of a route and a called function are found through a star | The same, with the cases of 1c. Nine routes of pygoat have their handler | The same |
| **1d Constants** | Literal text of a name from another project file | The comparison: every changed status is listed and read | A status moves to Protected and the value could change at run time |
| **2 Next consumer** | One that is ready: the cross-file tier of the source slice when pull request 643 is merged, or the code shown for an unread call through a star or a declared type | It changes requests, so it needs its own paid check and your word | No consumer is ready. Then do not build |
| **3 JavaScript and TypeScript** | One old lookup at a time moves behind the same questions, `typedMethods` first and `resolve` last | The comparison shows no difference, the module tests unchanged | A move is not equal. The old lookup stays, and the page says why |

**How the trial decides.** Take the index when the trial stays within 450 lines, shows no difference, and its shared part is at least as large as the two adapters together. Otherwise most of the work sits in the languages, and the direct repairs are better.

### The comparison

`tools/recorddiff` of the [parity plan](../specifications/scan/detection-parity/package-1-following-code/02-parity-table.md) is not built, and `TestArchitectureBaseline` covers only the fixtures. So step 0a adds a smaller tool:

```bash
ZAZZLES_COMPARE_APPS=<folder with one folder for each application> ZAZZLES_COMPARE_OUT=<file> \
  go test ./scan/cli -run TestCompareApplications -count=1
```

- **What it writes:** one line for each record: application, entry, kind, file and place, request sources, offline status, digest of the request; and one line for each application with the digest of its report. `architectureSnapshot` (`scan/cli`) makes the digests today, `lookupSignatures` (`langjs/module_lookup_property_test.go`) the rest. No model and no key.
- **Before and after:** it runs on the `stage` commit from which the branch starts, and on the head. With `ZAZZLES_COMPARE_WITH=<file of the first run>` the second run prints lost, new and changed lines.
- **Lost:** no line has the same entry, kind and place. **Moved,** allowed in 1c only: the same kind and place, now under the route that runs this function. **Closer to Protected:** a lower number in the order `statusDistance` of that property test. **Equal byte for byte:** the two files are the same.
- **One loss is accepted,** as in the [parity contract](../specifications/scan/detection-parity/contract.md#4-offline-comparison): a field validation record whose field now reaches a query that names it (`finishValidation`).
- **Applications:** all 12 of the [sample list](../project/vulnerable-sample-apps.md#applications) at the revisions pinned there, and pygoat, DVGA and NodeGoat at the commits [above](#the-evidence).
- **Result:** counts and explained differences go to `.zazz/evaluation/shared-symbol-index.md`, with both commits. The files themselves are not committed.

**Off and on for generated cases.** A field `symbolsOff` on `pythonSet`, set only by tests as `lookupOff` is in `langjs/modules.go`, switches the new following off. A test like `TestModuleLookupOnlyAdds` requires that
[only records are added](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on).

### What may change

Until step 3, no JavaScript, TypeScript or PHP report or request. In Python:

- **1b adds a second record beside the old one.** The operation keeps its record under `function X` and gets one under the route. `functionUses` (`function_uses.go`) does not resolve `repo.remove(…)`, so it marks every method with that name as `unclear`, and `isRoot` (`function_roots.go`)
  keeps reading the method on its own. `covered` drops that record only when another one carries all its values, and the record of the route starts elsewhere. This was read in the code, not run.
- **The price of 1b:** one more judged request for each added record, so about 24 in capital if each call leads to one operation. 1b counts them.
- **The other result is one record, not two.** `functionsNamedIn` would ask the index as well. A method whose calls are all resolved would then be no root, as a plain function is none today. It saves the requests and removes a record. That is [decision 9](#decisions-for-the-owner), and we
  recommend two records for step 1: it only adds, and the [parity merge](../specifications/scan/detection-parity/contract.md#1-invariants) also keeps records of different entries apart.
- **1c replaces for a handler.** A function that a route is known to run is not read as a function without a route (`done` in `functionRoots`). So its record moves to the route, and the comparison lists each pair. For a function that is only called through a star, both records stay.
- **1d is different.** A name that becomes known takes a gap away, which is less uncertainty, not a new record. The [tracing rule](../standards/tracing.md#following-more-code-only-adds-records) does not allow that by default, and the request of an old record changes, which needs a small paid check. So it is
  [your decision](#decisions-for-the-owner). For constants, `can_change` also covers a write from any other project file (`config.UPLOADS = x`).

### The exception to the parity contract

Steps 1b and 1c, and the direct repairs just as much, follow new code before the [parity plan](../specifications/scan/detection-parity/contract.md#2-performance) allows it. Decision 2 asks for the whole exception:

| Rule of the contract | What this work does instead |
|---|---|
| 03a, the work budget, before any specification that walks code (section 2) | Starts without it. A test counts steps on hostile input, as the contract asks |
| 03b, the two walks, before any that follows code in the second walk (section 2) | Starts without it |
| A second walk with its own caches and a scratch report (section 1, rule 2) | One walk. The new method runs after the old path, with its own counters and without writes into shared tables |
| An add-only merge by entry, kind and place (the same rule) | The same promise without the merge: 1b adds only where no such record exists. New sources of an operation that has a record are not shown. In 1c the handler's record moves to the route |
| The second walk may use 256 calls and depth 8 (section 2) | 24 calls and depth 3 |

**What it takes over from [parity 07, section 4.3](../specifications/scan/detection-parity/package-1-following-code/07-bindings-and-objects.md#43-objects-that-the-code-creates), for Python only:** finding the method of an object that the code creates, in the function or once in a module, also in a base class of the project, and running
it with its arguments. Declared types, static methods called on the class and star imports are not in 07.

**What stays with 07:** all of it for JavaScript; in Python the constructor, fields, what a method writes into its object, the value of the call, getters and properties, and objects that a function returns.

When 03b is built, the new following moves into the second walk. The index does not change. The contract of decision 4 adds this exception to section 9 of the parity contract and to the change log of 07.

## Acceptance cases

The shape comes from real code. Every name of an application, route, class, field and file is replaced, because [sample names may not enter fixtures](../standards/general-detection.md#general-patterns-not-sample-fixes). "Another way" is a test of its own. "Step" is the first step that must pass the case; every later one keeps it.

| # | Step | Modelled on | Shape that is kept | Another ordinary way | Expected |
|---:|---|---|---|---|---|
| 1 | 1b | capital `app/api/routes/comments.py:77`, to `app/db/repositories/comments.py:80` | `repo: Repo = Depends(get_repository(Repo))`, `await repo.remove(item=item)`, `async def remove(self, *, item)`; the class has a project base | `Annotated[Repo, Depends(…)]`; `Optional[Repo]`; type in quotes; class imported under another name | The operation in the method has a record with the route and the request value. The one under the function stays |
| 2 | 1b | capital `app/services/articles.py:9` | The typed parameter is in a helper that the handler calls | The helper is in the same file | As 1 |
| 3 | 1b | DVGA `core/views.py:105`, to `core/models.py:38` | `Log.add(info)`, a class method called on an imported class | Static method; called through the module, `models.Log.add(…)` | The method is entered |
| 4 | 1c | pygoat `challenge/urls.py:2` and `:6` | `from django.urls import path`, `from .views import *`, handlers in a list of routes | Named import; star through an `__init__.py`; a module with `__all__` | Each route has its handler; the operation is under the route, once |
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
| S5 | 1a | A chain of imports that are passed on, one longer than today's limit: 9 in Python, 5 `export … from` in JavaScript | Must end, and the limits stay | `limit`. One shorter: the definition |
| S6 | 1d | `X = 'a'` and then `X = 'b'` under an `if`; a write from a third file | A constant must be sure | `several_definitions`; `can_change` |
| S7 | 1b | A handler with 24 helper calls and one method call before them | The old calls must keep their budget | Every old record is there |
| S8 | 1b | A newly followed method that contains a check and returns a constant | Neither may make the caller look safer | The caller's records are unchanged |
| S9 | 1b | A method with a name that `calls.go` knows: `repo.get(name)`, `repo.join(name)` | The old path answers by the name | The method is entered; the value of the call is as today |
| S10 | 1b | The entered method calls `self.other()`, and a class below defines `other` again | Rule 4 | `overridden` for `other`; the first method is entered |
| S11 | 1b | A class whose base is not resolved, but has the name of the declared type, defines the method | Rule 4 | `overridden` |
| S12 | 1a | The file of the definition has a syntax error | It was not read whole | `file_not_read` |
| S13 | 1b | `repo = make()`; a parameter without a type; `repo: Union[A, B]` | Only stated classes count | `form_not_read` |
| S14 | 1b | The method is in a project base; a base from a package stands before that base | The package can have the method too | Entered; `from_package` |
| S15 | 1b | A FastAPI handler with `repo: Repo = Depends(…)`; the method uses `self.table` in SQL text and no argument | `repo` counts as a request source in the handler | No request source from `self` |
| S16 | 1c | `check` is defined, then `from b import *`, and `b.py` has no `check` | The row "import of everything after the function" | The index gives `check` with a star step; `calledDefinition` gives nothing, as today |
| S17 | 1c | Two modules that import each other with a star | Must end | One definition or `not_defined` |

## Same result every time, and the cost

- **Only the source decides.** No Node, pip, installed package or `tsconfig.json` of the target is needed. (`langjs` reads the path aliases of a `tsconfig.json` in the project as it does today.)
- **Built once, and lazily.** Each file's table is made when a question first needs it, and kept for the scan. An eager build of all files would be wrong for JavaScript: there, a lookup that loads a module can change which files the scan reports. So its adapter answers
  only from loaded files, as `readUnreadCalls` does today (`summaryNoLoad`).
- **Only facts of one file are kept, never an answer.** An answer that is given before a file is loaded would stay wrong afterwards. The index also writes into no table that an old lookup reads: that [lost a record before](../learnings/detection-generalization/following-calls.md#how-firm-it-is).
- **Cost.** One walk for each file, and a fixed limit of steps for each question. The classes below a class are collected once, for Python only, where all files are read before the first question. No cost grows with the number of paths.
- **Limits.** A file over 2 MiB is not read, as today. After the [limit of its language](#what-stays-different-in-1a) the answer is `limit`. No time limit, because it would make two runs differ.
- **Order.** Definitions are listed by file and position, never in the order of a Go map. A test counts steps while the number of files doubles.
- **Scan time.** At most 5 % more on the largest sample. The pull request reports it.

## Risks

| Risk | How it is seen | Answer |
|---|---|---|
| The index becomes one more resolver, and two disagree | `TestSymbolsAgree` in `langpy`: for every name and call in the fixtures where the old Python lookup and the index both answer, the definition is the same. The comparison shows the rest | The strict pair is replaced in 1a. The old answer comes first |
| A wrong target puts a weakness on the wrong route | S2, S3, and the lists of added records in 1b and moved records in 1c | One definition or none. `Steps` shows the line that led there |
| A safe-looking method hides a weakness | S8, and "none closer to Protected" in the comparison | The call keeps its value, gap and guards |
| It grows toward a type checker | A new form in `Declared` or `Expression` without a real case in the table above | The closed forms of [rule 3](#rules-of-the-lookup). A result, loop or condition is never a source of a type |
| The adapter becomes a list of all the ways | A review finds one more form that gives a **wrong** answer | A form that is missing gives `form_not_read`, never a wrong target. On the third wrong answer of one kind, [change the approach](../standards/design-principles.md#4-nothing-fragile) |
| The shared part turns out to be thin, and the work sits in the adapters | Line counts of the trial | [How the trial decides](#steps-and-gates) |
| A framework gives an object of another class than the declared one | Not visible in the source | Accepted. The record names the declared type in its steps |

## Considered and rejected

- **A full stack graph.** The engine is small; the rules for each language are the work, and most of them exist in our packages. It resolves names, not types, so `repo.find()` would still need question 3. A rewrite would put at risk what works today,
  such as the `this.x = function` methods of NodeGoat.
- **A SCIP index from the public indexers,** tested on 2026-12-25 with `scip-python` 0.6.8 and `scip-typescript` 0.6.2, on the commits [above](#the-evidence). The commit of juice-shop was not noted:

  | Lookup | Resolved |
  |---|---:|
  | capital, repository calls; names in `Depends(f)` | 24 of 24; 73 of 73 |
  | pygoat, handlers through a star import | 0 of 9 |
  | NodeGoat, methods set with `this.x =` | 0 of 35 |
  | juice-shop frontend, methods of injected services, Angular not installed | 0 of 251 |

  It needs Node, 110 MB of packages, pip and a usable `tsconfig.json`, so results depend on the machine. It has no call graph and no data flow. It skipped files and calls without a warning. It stays useful as a check during development.
- **C instead of Go.** The scanner is Go and Tree-sitter is bound there. A core in C adds a build step and gains nothing at these sizes.
- **An index of every method by name, with the model choosing.** [Rejected before](../learnings/tried-and-dropped.md#giving-the-model-more): the model would choose the class.

This is also not the [graph in memory](../learnings/tried-and-dropped.md#finding-the-weak-code) that was built and removed. That graph could not change one finding. Here the first consumers exist, and step 0 counts what they gain.

## The five questions

1. **Which pattern?** Code uses a name whose definition stands somewhere else in the project.
2. **Which rule finds it?** Follow the only definition, step by step. Three different cases: a typed parameter (1), a star import (4), a constant (6).
3. **Every language?** Python and JavaScript/TypeScript from 1a, with one adapter each, because imports, scopes and classes are written differently. PHP keeps its own.
4. **Simplest version?** The three direct repairs. Lost with them: one rule for two languages, and a lookup that the next consumer can use.
5. **How does it fail, and is it seen?** It answers "not resolved, because …". The user sees the old gap of the call, which stays on the record. The reason itself is seen only by us in step 1, in the tests and on the results page. A resolved call that is wrong shows its steps.

## Decisions for the owner

| # | Needed before | Decision | Choices | Recommendation |
|---:|---|---|---|---|
| 1 | 1a or the first direct repair, **after step 0** | Index or direct repairs? | Index; direct repairs | **Whatever the [trial](#steps-and-gates) says.** Its lines and differences are on the results page |
| 2 | 1b or the first direct repair | May this work follow new code before the parity plan's 03a and 03b, with the [whole exception](#the-exception-to-the-parity-contract): one walk, no merge, its own smaller limits, and a part of 07 section 4.3 taken over for Python? | Yes; no, build 03a and 03b first | **Yes.** The new calls cannot use up the old budget, and parity 07 can build on them |
| 3 | 0a | Base branch | `stage`; the open stack of pull request 635 | **`stage`.** The code that is needed is there |
| 4 | 1a or the first direct repair | Is this the "Python reading repairs" contract? | This page becomes it; a contract is written separately | **Separately, and short.** It names the four slices and links here |
| 5 | 1d | May 1d take a gap away when a constant is sure? | Yes, with every changed status listed and a small paid check; no, leave 1d out | **Yes, as the last slice.** It has the smallest gain and can be dropped |
| 6 | Nothing waits for it | Open a tracking issue? | Yes; no | **Yes, one,** linked from issue 645 |
| 7 | 0b | Include in step 0 a Python application that nobody used in development? | You name one; no | **Name one.** The forms were chosen from samples that we know |
| 8 | 1a | May this one adapter come before steps 1 to 4 of [Language Adapters](language-adapters.md#how-to-get-there)? That proposal recommends them first and is not approved | Yes, this one only; no, those steps first | **Yes, this one only.** It replaces a lookup that is written twice and changes no result. If pull request 635 merges first, most of those steps are done and the question is gone |
| 9 | 1b | One operation in a followed method: two records, or one? | Keep the record under the function and add one under the route; replace the first when every call of the method is resolved | **Two in step 1.** Look at it again with the counted requests of 1b |

## For the builder

This section is for the index. With the direct repairs, base, worktree and commands are the same.

**Base.** Branch from `origin/stage`. `langpy`, `langjs` and both strict lookups are there. The names of the adapter files come from pull request 635 (`scan-astra-modules`), a draft on top of 634 and 627 that is not on `stage`:

| | 635 is not merged | 635 is merged |
|---|---|---|
| New files | `parse/symbols.go`, `langpy/adapter_symbols.go`, `langjs/adapter_symbols.go` | The same |
| List of adapters | None on `stage`. Say in the pull request that PHP is "not built" | Three things in `parse/adapter_list_test.go`, see below |
| Conflicts to expect | When it merges later: `readUnreadCalls` in both `unread_calls.go`, small | The tables of `UnreadCallForms` stand in `adapter_unread_calls.go` then |

**When 635 is merged,** its tests ask for three things:

1. **The list:** a row for `SymbolForms` in `adapterFiles`.
2. **PHP:** `SymbolForms` in the case of `adapterLocation` for `langphp`, which means "not built".
3. **Fields:** `TestAdapterList` rejects a field that no code in `parse` reads. So `Declared` is added in 1b, not in 1a.

`TestAdaptersSpeakGrammar` rejects every string in an `adapter_*.go` file that is no word of the grammar, and has no exceptions. `Optional`, `Annotated`, `__all__` and `setattr` are none. (`require` is one, in the TypeScript grammar.) So the functions that know such words stand in `langpy/symbols.go`,
and the adapter file only hands them over. On `stage` they are placed in the same way.

Pull requests 640 to 643 change `langpy/calls.go` and `modules.go` in a few places. Look at them before 1b. `.zazz/proposals/language-modules/` is not yet on `stage` and is not needed.

**Worktree.** A new sibling under the container of the bare repository, registered with `.bare/` ([worktree setup](../docs/worktree-setup.md#creating-feature-deliverable-or-proposal-worktrees)). From the container:

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
git --git-dir=.bare worktree add scan-symbol-index -b scan-symbol-index origin/stage
```

**Before code:** each decision has its step in the [table](#decisions-for-the-owner). Step 0 needs decisions 3 and 7 only, and may start before decision 1. Code that stays needs decisions 1, 2, 4 and 8, and the merged contract.

**Read first,** in this order:

1. `AGENTS.md`, [design principles](../standards/design-principles.md), [tracing](../standards/tracing.md), [following calls](../learnings/detection-generalization/following-calls.md)
2. `scan/internal/langpy/unread_calls.go` and `scan/internal/langjs/unread_calls.go`, with their tests: the strict lookup, twice
3. `scan/internal/parse/unread_calls.go` and `bindings.go`: how a shared function asks a language today
4. `scan/internal/langpy/calls.go` (from line 240), `general_entries.go` (`owner`, `ownArguments`), `general_routes.go` (`handed`), `values.go` (`identifier`)
5. `scan/internal/langjs/module_lookup_property_test.go`: a lookup that was added before, with its switch and its off-and-on test. `lookupOnlyCall` (`helper_resolution.go`) is how its result is left unused
6. `scan/internal/langpy/function_uses.go` (`functionUses`, `functionsNamedIn`) and `function_roots.go` (`functionRoots`, `covered`, `isRoot`): why a function keeps its own record

**First test.** `TestSymbols`, once in `langpy` and once in `langjs`, because the module sets are not exported. Both have the same rows: "function of the file", "renamed import", "object of an imported file", "two definitions" and "method that is replaced". Each row
has the same name and the same expected answer in both. It does not compile before 1a.

**Commands** ([contributor guide](../../docs/contributing.md#verification)):

```bash
go test ./scan/internal/parse ./scan/internal/langpy ./scan/internal/langjs ./scan/cli -count=1   # while working
gofmt -l audit agent scan cmd tools internal                                                      # prints nothing
go vet ./...
go build ./...
go test -race ./... -count=1
```

**Step 1 is done when,** for both choices:

- its slices are merged, or stopped with their numbers on the results page;
- the cases 1 to 8 and S1 to S17 pass, each "another way" included, apart from those of a stopped slice;
- the comparison on all applications shows no record lost, none closer to Protected without your word, and JavaScript, TypeScript and PHP equal byte for byte;
- [Python support](../../docs/scan/python-support.md) says which forms are followed and which are not.

**With the index also:** the strict lookup exists once, and its old code is deleted in both languages.

**With the direct repairs instead:** `calledDefinition` gives the same answers as before in both languages. The reasons and the case S5 are not tested there, because no index gives them; the cases that expect a reason expect today's record.

No step needs a model or a key, except the paid checks of 1d and of step 2.

**Not checked.** The sketch is not compiled. No prototype of 1a exists before step 0, so all line counts are guesses until then. The counts of forms come from three traces and a rough count by name over the Python samples. How often `overridden` would stop a real application is not known. PHP was read only as far
as the names above.
