# A shared symbol index: what a name refers to, asked the same way in every language

**Draft for the owner · 2026-12-25 · Code Scan.** Nothing here is approved or built. Statements about the code were read on `origin/stage` at `41ec794ca`, and line numbers are of that commit. Line counts of code that does not exist yet
are estimates. The evidence of 2026-12-25 comes from local reports that are not in the repository, so its numbers are repeated here.

## Decision requested

1. **Build one lookup in `parse` that says what a name refers to,** and use it first for three gaps in how Python code is read.
2. **Let it prove itself in the first pull request.** The same strict lookup is written twice today, for Python and for JavaScript. The index must replace both without changing any answer. If it cannot, stop and make
   [three direct repairs](#the-smallest-alternative-three-direct-repairs) in `langpy`.
3. **Settle one rule first:** the parity plan allows no new code that follows values before its work budget is built ([decision 2](#decisions-for-the-owner)).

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

As in [Language Adapters](language-adapters.md#one-meaning-for-each-word):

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
  This is the copy that a review found.
- **Later:** the source slice for the model (pull request 643), whose tier "shares a name" stops at the file, and the stored-record facts of the exposure update and of [issue 645](https://github.com/zazzcode/zazzles/issues/645).

### There is more than one resolver already

| Language | Loose: the first match | Strict: one definition, or nothing |
|---|---|---|
| Python | `resolve` (`modules.go:398`), `definition` (`function_uses.go`) | `calledDefinition`, `boundTo`, `boundBy`, `bindingsIn` (`unread_calls.go`) |
| JavaScript, TypeScript | `resolve` and `resolveBase` (`modules.go`), `moduleMember` (`module_members.go`), `resolveRefs` (`package_origin.go`) | `calledDefinition`, `onlyValue`, `onlyExport`, `ownMethod` (`unread_calls.go`) |
| PHP | `classIndex` | None |

An index beside these is one more. It is worth building only when it **replaces** some. The strict pair is the place to start: both do the same job, each has a table test, and no value flow depends on them.

## Index or direct repairs

| | Direct repairs in `langpy` | Index |
|---|---|---|
| New code without tests, estimated | 200 to 280 lines | 450 to 550 lines: about 250 shared and 150 for each of two adapters. It replaces about 300 |
| The repairs themselves | Included | About 100 lines more, in the callers |
| Risk | Low. Each repair is local | Medium. The move must not change an answer |
| JavaScript gets | Nothing | One rule with Python for the strict lookup. No new record in step 1 |
| The next consumer | Writes its own lookup for each language, or calls `langpy` | Asks the index |
| Python resolvers afterwards | As many as today, with new cases in several | As many as today: one moved, one rule |

**For Python alone the index does not pay for itself.** It costs about twice the code for the same records. It pays from the moment JavaScript answers through it too. Two rules of ours say the same:

- An adapter needs [two languages that write the form differently](language-adapters.md#the-test-is-an-adapter-needed).
- Code that one language uses [stays in that language's package](../standards/code-structure.md#1-package-layout).

So an index in `parse` with a Python reader only would break both. That is why the first pull request moves the strict lookup of **both** languages. It touches no JavaScript flow, so JavaScript and TypeScript reports and requests stay byte for byte.

### The smallest alternative: three direct repairs

A complete choice, with the same [cases](#acceptance-cases) and gates:

1. **Methods, about 120 to 160 lines.** `calls.go` asks `calledDefinition` before it gives up on a call. `calledDefinition` also accepts a parameter with a declared type and a call on the class itself. `helperFrame` skips a bare `*` and binds what follows by keyword.
2. **Star imports, about 60 to 80 lines.** `boundBy` and `definitionAround` look a name up in the project modules that are imported with a star.
3. **Constants, about 20 to 40 lines.** A name without a value in the file is looked up with `boundTo`, and literal text is used.

Choose this when the three repairs matter now and no second consumer is planned this quarter. What is lost: the lookup stays double, and the next consumer writes it once more.

## The interface

A sketch, not compiled. Names are free, meanings are not.

```go
// scan/internal/parse/symbols.go
type Place struct { File string; Node *sitter.Node }

// Symbol is the answer. Exactly one of At.Node, Package and Open is set.
type Symbol struct {
	At      Place        // the function, class or value in the project
	Package string       // "flask.request": it belongs to a package, whose code was not read
	Open    SymbolReason // why it is not known
	Steps   []SymbolStep // the lines on the way: import, star, construction, declared_type, base_class, class_itself
}

func (x *Symbols) Refers(file string, name *sitter.Node) Symbol                  // question 1
func (x *Symbols) Export(file, name string) Symbol                               // question 2
func (x *Symbols) Method(file string, call *sitter.Node) (method, class Symbol)  // question 3
```

`Export` takes one name. The full list of what a module gives out has no user, so it is not built. `Steps` becomes evidence on the record, and lets a caller refuse a kind of answer that it did not get before.

**The reasons are a closed list:**

| `Open` | Meaning |
|---|---|
| `not_defined` | No project file that was read gives this name |
| `several_definitions` | More than one statement can give it a value, or a local name and a star import both do |
| `can_change` | The name or method is written elsewhere or by its text: `setattr`, `globals()`, `ledger.touch = f` |
| `file_not_read` | The file has a syntax error, is over 2 MiB, or is not loaded |
| `package_star` | A star import of a package can give or replace the name |
| `type_not_stated` | Neither a construction nor a declared type gives the class |
| `overridden` | The class comes from a declared type, and a project class below it defines the method again |
| `outside_class` | The method is not in the class itself, and a base from a package comes before a project base that has it, or no project base has it |
| `form_not_read` | Any other form of expression or declaration |
| `limit` | More than 8 steps |

**What an adapter supplies:**

| Field of `SymbolForms` | Answers | Python today |
|---|---|---|
| `Root` | The tree of a file, nil when it was not read | `s.modules` |
| `Bound` | Every statement that can give a name its value in the scope of a position. An unknown use counts as one | `bindingsIn`, on `parse.Bindings` |
| `Exported` | The same for a name of a module, with the rule for private names (`_x`, `__all__`) | New for star imports |
| `Expression` | Which known form an expression has: name, member, construction, definition, other. In JavaScript also `require(…)` and an object with members | Inside `calledDefinition` |
| `File` | The project file of an import path | `importModule` |
| `Class` | The members of a class under a name, and its bases | `ownerOf` |
| `Declared` | The type name of a parameter | New |
| `CanChange` | Whether the module can replace a name or a method | `bindingIndex`, `runsAsWritten` |

`Declared` and the bases in `Class` come with 1b, the star rule in `Exported` with 1c. `Root` and `File` ask the reader of the language, as `UnreadCallForms` does today. If a ninth field is needed for step 1, that is a [reason to stop](#steps-and-gates).

### Rules of the lookup

1. **One definition or none.** Bindings are counted as `parse.Bindings` counts them: a use that is not known as a plain read is a binding. A form that nobody thought of can only make a name open. No list of all ways to assign is needed.
2. **A star import of a project file** counts as a definition only when that file gives the name. When it gives the same definition that is already known, there is still one. A search that comes back to a name it is already looking for adds nothing.
3. **A declared type** is read in the forms that the language defines: `X`, `"X"`, `mod.X`, `Optional[X]`, `X | None`, `Annotated[X, …]`. Everything else is `form_not_read`.
4. **A declared type can be a base class.** So the method counts only when no project class below it defines it again. The same holds for `self.other()` inside that method. A class whose base
   cannot be resolved but has the same name counts as below it.

### How the callers use it

These rules keep [following more code only adds records](../standards/tracing.md#following-more-code-only-adds-records):

- **Beside the old path, not instead of it.** For a call, the old path runs first and gives the value. If it entered no project function, the index is asked. This order matters: `calls.go` answers calls named `get`, `join` or `split` by
  their name, so `repo.get(name)` never reaches the end of the function. For a route handler or a constant, the index is asked only where the old lookup gives nothing.
- **Enter, record, and leave the call as it was.** Records inside the method are added. The value of the call, its gap `python_call_unresolved`, and the guards and context of the caller stay as today. Three attempts to use the result
  [lost records](../learnings/detection-generalization/following-calls.md#what-happened).
- **Own counters.** A handler may run 24 helper calls today (`flow.go`, `calls`). Newly followed methods, and all that runs inside them, get their own 24, with depth 3 as today. Otherwise they use up the budget of calls that are followed now, and old records vanish.

## What is not in it

| Subject | Where it belongs | Why |
|---|---|---|
| Parameters after a bare `*` | **Step 1, as a direct repair in `langpy/calls.go`.** Not in the index | It binds arguments and is no lookup. Without it 22 of the 24 calls of capital gain nothing |
| A function that the framework runs before the handler (`Depends(f)`) | The same contract, as a slice of its own | `f` resolves today. What is missing is that its result fills a parameter. Issue 645 needs it |
| The value that a method returns, fields set in a constructor | [Parity 07](../specifications/scan/detection-parity/package-1-following-code/07-bindings-and-objects.md), which can ask the index for the class | It is value flow |
| `self.repo.find()`, where the constructor makes `repo` | Counted in step 0, first candidate after step 1 | It needs a rule for who else writes the field |
| What a handler returns is the response | The exposure update | It is a fact about the entry |
| A type that follows from other code: a function's result, a loop, a condition | Nowhere | This is the way to a type checker |
| Calls by text or key: `getattr(x, n)()`, `HANDLERS[n]()` | Nowhere here | The source does not name the target |
| PHP | Not built. It has its own class index and follows methods | No loss was shown. Its cell in the adapter list says "not built" |

### Relation to the "Python reading repairs"

The drafts of 2026-12-25 need repairs in how Python is read, and none of them owns the work. The access check (issue 645) requires methods, the bare `*`, `Depends` and star imports before its first phase. The exposure update needs the star import before its final measurement.

**This proposal is the design for part of that contract.** The contract has four slices: methods with the bare `*`, star imports, constants, and functions that the framework runs. This page designs the first three. The fourth needs its own design and does not wait for the index.

## Steps and gates

Each row is one pull request, or one results page. "Off and on" is the [comparison of all records](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on) with the change switched off and on, without a model.

| Step | What is built | Evidence to go on | Stop when |
|---|---|---|---|
| **0 Census** | A throwaway count, not merged, on every sample application with Python, JavaScript or TypeScript: calls and names that lead to a project definition but are not resolved, by form and language. Result in `.zazz/evaluation/` | Each form of step 1 occurs in at least two applications outside tests, or costs a route | A form does not. It is left out, and the page says so |
| **1a Move** | `parse/symbols.go` and two adapters. `calledDefinition` of both languages asks the index. Only the forms that are read today; each later slice adds its own, and `calledDefinition` refuses them by `Steps` until step 2 | Both `TestUnreadCallDefinition` tables pass unchanged. `TestArchitectureBaseline` passes without a new golden. All sample reports and requests are equal byte for byte | A row or a byte changes and the reason is the shared rule. A ninth adapter field. More than 600 new lines. Then make the direct repairs |
| **1b Methods** | `calls.go` runs a method that the index finds. The bare `*` is bound | The cases below. Off and on: no record lost, none closer to Protected | A record is lost in a second form after one repair |
| **1c Star imports** | The handler of a route and a called function are found through a star | The same. Nine routes of pygoat have their handler | The same |
| **1d Constants** | Literal text of a name from another project file | Off and on: every changed status is listed and read | A status moves to Protected and the value could change at run time |
| **2 Next consumer** | One that is ready: the cross-file tier of the source slice when pull request 643 is merged, or the code shown for an unread call through a star or a declared type | It changes requests, so it needs its own paid check and your word | No consumer is ready. Then do not build |
| **3 JavaScript and TypeScript** | One old lookup at a time moves behind the same questions, `typedMethods` first and `resolve` last | Records and requests equal, the module tests unchanged | A move is not equal. The old lookup stays, and the page says why |

**What may change.** Until step 3, no JavaScript, TypeScript or PHP report or request. In Python, 1b and 1c may add records, and may replace a record under `function X` by the same operation under its route. The comparison lists each pair. When another caller of the function
is still not resolved, the function record stays.

**1d is different.** A name that becomes known takes a gap away, which is less uncertainty, not a new record. The [tracing rule](../standards/tracing.md#following-more-code-only-adds-records) does not allow that by default, so it is
[your decision](#decisions-for-the-owner). For constants, `can_change` also covers a write from any other project file (`config.UPLOADS = x`).

## Acceptance cases

The shape comes from real code. Every name of an application, route, class, field and file is replaced, because [sample names may not enter fixtures](../standards/general-detection.md#general-patterns-not-sample-fixes). "Another way" is a test of its own.

| # | Modelled on | Shape that is kept | Another ordinary way | Expected |
|---:|---|---|---|---|
| 1 | capital `app/api/routes/comments.py:77`, to `app/db/repositories/comments.py:80` | `repo: Repo = Depends(get_repository(Repo))`, `await repo.remove(item=item)`, `async def remove(self, *, item)`; the class has a project base | `Annotated[Repo, Depends(…)]`; `Optional[Repo]`; type in quotes; class imported under another name | The operation in the method has the route and the request value |
| 2 | capital `app/services/articles.py:9` | The typed parameter is in a helper that the handler calls | The helper is in the same file | As 1 |
| 3 | DVGA `core/views.py:105`, to `core/models.py:38` | `Log.add(info)`, a class method called on an imported class | Static method; called through the module, `models.Log.add(…)` | The method is entered |
| 4 | pygoat `challenge/urls.py:2` and `:6` | `from django.urls import path`, `from .views import *`, handlers in a list of routes | Named import; star through an `__init__.py`; a module with `__all__` | Each route has its handler; the operation is under the route, once |
| 5 | DVGA `app.py:23` and `:30`, `core/views.py:41` | An object made in `app`, then a star import of a module that itself imports that object from `app` | The star import stands first | One definition, and the search ends |
| 6 | DVGA `config.py:12`, to `core/helpers.py:4` and `:25` | `from config import FOLDER`, `open(FOLDER + name)` | `import config` and `config.FOLDER` | The text is known. The record keeps its request source |
| 7 | vulnapp-python `portal/config.py`, to `portal/routers/documents.py:50` | `Path(FOLDER) / "notes" / name`, with other settings of that file read from the environment | A setting with a default from the environment | The literal is known. The environment value stays open |
| 8 | NodeGoat `app/routes/allocations.js:23`, to `app/data/allocations-dao.js:57` | A constructor function sets `this.byLimit = (…) => {…}`, the route file calls `new ItemsDAO(db)` | A class with a method | Works today, must keep working. `TestExpressAppPassedToAnotherModule` has this shape |

**Synthetic cases,** because no traced sample has the form:

| # | Case | Why it is needed | Expected |
|---:|---|---|---|
| S1 | Object made in the handler, made inline, or made once in a module | capital makes repositories only through the framework. The trace showed this loss with probes | The method is entered |
| S2 | A project class below the declared type defines the method again | A wrong target would show the wrong code | `overridden`, today's record |
| S3 | The method is replaced: `Repo.find = other`, `setattr(Repo, 'find', other)` | As S2 | `can_change` |
| S4 | A star import of a package, before and after a local name | Nobody can say which names it brings | Star after the local name: `package_star`. Star before it: the local name counts |
| S5 | Two modules that import each other with a star; a chain of 9 re-exports | Must end | One definition or `not_defined`; `limit` |
| S6 | `X = 'a'` and then `X = 'b'` under an `if`; a write from a third file | A constant must be sure | `several_definitions`; `can_change` |
| S7 | A handler with 24 helper calls and one method call before them | The old calls must keep their budget | Every old record is there |
| S8 | A newly followed method that contains a check and returns a constant | Neither may make the caller look safer | The caller's records are unchanged |
| S9 | A method with a name that `calls.go` knows: `repo.get(name)`, `repo.join(name)` | The old path answers by the name | The method is entered; the value of the call is as today |

## Same result every time, and the cost

- **Only the source decides.** No Node, pip, installed package or `tsconfig.json` of the target is needed. (`langjs` reads the path aliases of a `tsconfig.json` in the project as it does today.)
- **Built once, and lazily.** Each file's table is made when a question first needs it, and kept for the scan. An eager build of all files would be wrong for JavaScript: there, a lookup that loads a module can change which files the scan reports. So its adapter answers
  only from loaded files, as `readUnreadCalls` does today (`summaryNoLoad`).
- **Cost.** One walk for each file, and at most 8 steps for each question. Answers are kept by file, position and name. The classes below a class are collected once. No cost grows with the number of paths.
- **Limits.** A file over 2 MiB is not read, as today. After 8 steps the answer is `limit`. No time limit, because it would make two runs differ.
- **Order.** Definitions are listed by file and position, never in the order of a Go map. A test counts steps while the number of files doubles.
- **Scan time.** At most 5 % more on the largest sample. The pull request reports it.

## Risks

| Risk | How it is seen | Answer |
|---|---|---|
| The index becomes one more resolver, and two disagree | `TestSymbolsAgree` in `langpy`: for every name and call in the fixtures where the old Python lookup and the index both answer, the definition is the same. Off and on shows the rest | The strict pair is replaced in 1a. The old answer comes first |
| A wrong target puts a weakness on the wrong route | S2, S3, and the list of replaced records in 1b and 1c | One definition or none. `Steps` shows the line that led there |
| A safe-looking method hides a weakness | S8, and "none closer to Protected" in off and on | The call keeps its value, gap and guards |
| It grows toward a type checker | A new form in `Declared` or `Expression` without a real case in the table above | The closed forms of [rule 3](#rules-of-the-lookup). A result, loop or condition is never a source of a type |
| The adapter becomes a list of all the ways | A review finds one more form that gives a **wrong** answer | A form that is missing gives `form_not_read`, never a wrong target. On the third wrong answer of one kind, [change the approach](../standards/design-principles.md#4-nothing-fragile) |
| The shared part turns out to be thin, and the work sits in the adapters | Line counts of 1a | The stop rule of 1a |
| A framework gives an object of another class than the declared one | Not visible in the source | Accepted. The record names the declared type in its steps |

## Considered and rejected

- **A full stack graph.** The engine is small; the rules for each language are the work, and most of them exist in our packages. It resolves names, not types, so `repo.find()` would still need question 3. A rewrite would put at risk what works today,
  such as the `this.x = function` methods of NodeGoat.
- **A SCIP index from the public indexers,** tested on 2026-12-25:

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
5. **How does it fail, and is it seen?** It answers "not resolved, because …". The old gap of the call stays on the record. A caller that needs the reason writes its own gap. A resolved call that is wrong shows its steps.

## Decisions for the owner

| # | Decision | Choices | Recommendation |
|---:|---|---|---|
| 1 | Index or direct repairs? | Index with the gate of 1a; direct repairs now | **Index with the gate.** If you want the three repairs first and soon, take the direct ones |
| 2 | The [parity contract](../specifications/scan/detection-parity/contract.md#2-performance) allows no new following before 03a, which is not built. May steps 1b and 1c go first, with their own counters? | Yes; no, build 03a first | **Yes.** The new calls cannot use up the old budget, and parity 07 can build on them |
| 3 | Base branch | `stage`; the open stack of pull request 635 | **`stage`.** The code that is needed is there |
| 4 | Is this the "Python reading repairs" contract? | This page becomes it; a contract is written separately | **Separately, and short.** It names the four slices and links here |
| 5 | May 1d take a gap away when a constant is sure? | Yes, with every changed status listed; no, leave 1d out | **Yes, as the last slice.** It has the smallest gain and can be dropped |
| 6 | Open a tracking issue? | Yes; no | **Yes, one,** linked from issue 645 |
| 7 | Include in step 0 a Python application that nobody used in development? | You name one; no | **Name one.** The forms were chosen from samples that we know |

## For the builder

**Base.** Branch from `origin/stage`. `langpy`, `langjs` and both strict lookups are there. The names of the adapter files come from pull request 635 (`scan-astra-modules`), a draft on top of 634 and 627 that is not on `stage`:

| | 635 is not merged | 635 is merged |
|---|---|---|
| New files | `parse/symbols.go`, `langpy/adapter_symbols.go`, `langjs/adapter_symbols.go` | The same |
| List of adapters | None on `stage`. Say in the pull request that PHP is "not built" | One row in `parse/adapter_list_test.go`; PHP is "not built" |
| Conflicts to expect | When it merges later: `readUnreadCalls` in both `unread_calls.go`, small | None |

Pull requests 640 to 643 change `langpy/calls.go` and `modules.go` in a few places. Look at them before 1b. `.zazz/proposals/language-modules/` is not yet on `stage` and is not needed.

**Worktree.** A new sibling under the container of the bare repository, registered with `.bare/` ([worktree setup](../docs/worktree-setup.md#creating-feature-deliverable-or-proposal-worktrees)). From the container:

```bash
git --git-dir=.bare fetch origin stage:refs/remotes/origin/stage
git --git-dir=.bare worktree add scan-symbol-index -b scan-symbol-index origin/stage
```

**Before code:** the owner's answers to decisions 1 to 3, and the short contract of decision 4.

**Read first,** in this order:

1. `AGENTS.md`, [design principles](../standards/design-principles.md), [tracing](../standards/tracing.md), [following calls](../learnings/detection-generalization/following-calls.md)
2. `scan/internal/langpy/unread_calls.go` and `scan/internal/langjs/unread_calls.go`, with their tests: the strict lookup, twice
3. `scan/internal/parse/unread_calls.go` and `bindings.go`: how a shared function asks a language today
4. `scan/internal/langpy/calls.go` (from line 240), `general_entries.go` (`owner`, `ownArguments`), `general_routes.go` (`handed`), `values.go` (`identifier`)
5. `scan/internal/langjs/module_lookup_property_test.go`: a lookup that was added before, with its switch and its off-and-on test. `lookupOnlyCall` (`helper_resolution.go`) is how its result is left unused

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

**Step 1 is done when:**

- 1a to 1d are merged, or stopped with their numbers on the results page;
- the cases 1 to 8 and S1 to S9 pass, each "another way" included;
- off and on, on all sample applications: no record lost, none closer to Protected without your word, JavaScript, TypeScript and PHP equal byte for byte;
- the strict lookup exists once, and its old code is deleted in both languages;
- [Python support](../../docs/scan/python-support.md) says which forms are followed and which are not.

No step needs a model or a key, except the paid check of step 2.

**Not checked.** The sketch is not compiled. No prototype of 1a exists, so its size is the weakest number here. The counts of forms come from three traces and a rough count by name over the Python samples. How often `overridden` would stop a real application is not known. PHP was read only as far
as the names above.
