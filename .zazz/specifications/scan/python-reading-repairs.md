# Python reading repairs

Four repairs of how Code Scan reads Python: methods of a project class, imports of everything, constants of another file, and functions that a
framework runs before the handler. The design and the reasons are in the proposal [A shared symbol index](../../proposals/shared-symbol-index.md),
section [the three direct repairs](../../proposals/shared-symbol-index.md#the-smallest-alternative-three-direct-repairs). The counts are in its
[results page](../../evaluation/shared-symbol-index.md). This page says what is built, in which order, and how it is accepted.

## Problem

This section describes the scanner before slice 1. A route calls a method, and the method runs the SQL. The scanner did not enter the method, so the SQL had a record of its own function and none
under the route. The request value was missing from it:

```python
async def students(request):
    data = await request.post()
    await Student.create(conn, data['name'])      # the route had no SQL record

class Student(NamedTuple):
    @staticmethod
    async def create(conn, name):
        await cur.execute("INSERT ... '%s'" % name)   # recorded under "function Student.create"
```

In dvpwa, an application that nobody used in development, 16 calls in the handlers have this form.
**What to expect:** these repairs find few new weaknesses. They show the route and the request value for operations that are already recorded, and the access check
([issue 645](https://github.com/zazzcode/zazzles/issues/645)) needs them.

## Decisions

The numbers are those of the [table in the proposal](../../proposals/shared-symbol-index.md#decisions-for-the-owner). The owner decided all of them on 2026-12-25.

| # | Decision | Answer | Why |
|---:|---|---|---|
| 1 | Index or direct repairs | Direct repairs in `langpy` | The trial's own rule: the shared part was smaller than the code of the two languages |
| 2 | New following before the work budget and the second walk of the parity plan | Yes, under the one rule below | About a tenth of the code, and the parity work can take it over |
| 9 | One operation that a route now reaches: two records or one | **Two.** The record under the function stays, and each route that calls the operation adds one | Nothing can get lost. It costs one request for each added record; looked at again with the counted requests |
| 5 | May a sure constant take a gap away | **Yes, as the last slice** | It is the only repair that changes old records. It can be dropped |

## The rule for all slices

[The one rule for new following](../../proposals/shared-symbol-index.md#the-one-rule-for-new-following): everything that the old path produces stays as it is, and new following
only adds records, entries and gaps. Links between records, such as one row that stands for several, may change. Slice 2 has the one named exception of that section, and slice 4 breaks the rule on purpose.

**How slice 1 keeps it:** by the order of the work, not by a list of tables to protect.

1. While the old path reads an entry, a call that only the new rules resolve is **noted** with a copy of the state at the call. Its value, gap and guards stay those of today.
2. When every old record of the application is finished, the noted calls run, each into a report of its own.
3. A record is added when the entry has no old record of the same kind at the same place with the same values. A route that calls `load(int(q))` and, in a method, `load(q)` shows both: the checked
   value alone would make it look safe.
   The arguments of a noted call keep the value and the records that they had before.
4. The inputs, controls and IDs of an entry come from the old records only. For the controls, `parse` skips the added records. A check inside the new method stays in the context of its own record.

New following has its own limit for each entry: 24 calls, with the depth of today (3). When calls are left over, the report says so with one `work_limit` gap.

## Slices

Each is one pull request on `stage`, and each is complete alone: with only some of them merged, the forms of the others are read as today.

| Slice | State | Branch | Counted files | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| Contract | [666](https://github.com/zazzcode/zazzles/pull/666) | `python-reading-repairs` | 5 | none | Links resolve |
| 1. Methods, with the bare `*` | Merged, [668](https://github.com/zazzcode/zazzles/pull/668) | `python-class-methods` | 14 (planned 12) | none | Cases 1 to 3, S1, S2, S7 to S11, S13 to S15, S18 to S20; the comparison |
| 2. Imports of everything | Merged, [739](https://github.com/zazzcode/zazzles/pull/739) | `python-star-imports` | 10, estimated | Slice 1, for the noted calls; 684, for its import rule | Cases 4 and 5, S4, S16, S17; the comparison with its named exception |
| 3. Functions that the framework runs | Needs a design | `python-framework-functions` | to be estimated | A design of its own, approved by the owner | Set by that design |
| 4. Constants | Not started | `python-file-constants` | 7, estimated | none. It gathers the attributes that any file writes from the binding index of each file | Cases 6 and 7, S6; its own rules below |
| 5. Calls that were missing | In review | `python-missing-calls` | 10 | none | The two tables of its tests; the comparison |

Slice 1 has 14 counted files, and 11 fixtures that [count apart](../../standards/pr-slices.md). The estimates of slices 2 and 4 hold the code and its tests only; pages of `docs/scan` come on top.

The cases are the [acceptance cases of the proposal](../../proposals/shared-symbol-index.md#acceptance-cases). Where one of them expects a reason such as `overridden`, today's record is expected. S14 has no `limit`: a base at any level is found.

### Slice 1: methods of a project class

A call `object.name(…)` is entered when `object` is one of these, and only then:

| Form | Example | Seen in |
|---|---|---|
| The class itself | `Student.create(conn, name)`, `models.Log.add(info)` | dvpwa, pygoat |
| An object that the code makes, in the call, in the function or once in the module | `Repo(conn).find(x)`, `repo = Repo(conn)` | pygoat, capital, vuln-django-play-plus |
| A parameter with a declared type: `X`, `"X"`, `mod.X`, `Optional[X]`, `X \| None`, `Annotated[X, …]` | `repo: Repo = Depends(…)` | capital |
| The first parameter of a method, `self` or `cls` | `self.other()` in an entered method | capital |

- **The method that the class statements name.** The class must have one definition of the method, directly in its body, or the first of its project bases that has it. A base from a package that stands before it, a decorator that is not known
  to keep the code, and two bases that give different methods all mean: not entered.
- **A class below can replace it.** For a declared type and for `self` or `cls`, every project class below must find the same method. A class whose base is not known can be below any class, so it must not have a method of this name.
  A file that cannot be read means: not entered.
- **Code that changes at run time which method runs is not read, and not looked for** (owner decision, 2026-12-25): `Store.find = other`, `setattr`, `type(…)`, a metaclass, `__new__`, `self.__class__ = Other`. Three reviews of a search for them each found
  further ways. PHP and JavaScript follow the named method in the same way.
  - **Cost of a wrong target:** a record under the route for code that this route does not run, and at most one request. No old record changes.
  - **Cost of a call that is not entered:** the request value is missing, and the weakness can be missing. Six of the 25 records that slice 1 adds in the samples are the only record of their SQL call.
- **The bare `*`:** parameters after it are bound by keyword. This also holds for a plain function that is called by name. A real `*args` or `**kwargs`, in the function or in the call, is not entered.
- **`self` and `cls` are unknown values without a source.**
- **Routes only.** A call is followed from an entry that has a route. The record under the function already treats its parameters as outside data.

### Slice 2: imports of everything

`from .views import *` gives a name. The [rules of the lookup](../../proposals/shared-symbol-index.md#rules-of-the-lookup), number 2, apply:

- **When:** the file does not bind the name, or binds it before the star. A star that a later import or definition replaces changes nothing. In another branch, as in `try: from a import *` and `except: from b import go`, it raises
  doubt, as an import by name does there.
- **Several stars, or a star and an import by name:** the rule for [two imports of one name](../../../docs/scan/how-it-works/following-values.md#python). A star counts as an import of the name only when its file gives the name. The last import is followed; when another one can apply and leads to different code, there is a gap.
  A handler that only a star gives is taken from the last import without a gap, and a class is entered only when its name has one import. This rule is in [684](https://github.com/zazzcode/zazzles/pull/684), so slice 2 starts after it is merged.
- **Where the gap goes:** on the entry and each of its records, by the rule of 684. This also holds for an old entry when a star can replace a function that it follows: before this slice, such an entry could have a Protected record for code
  that does not run ([issue 685](https://github.com/zazzcode/zazzles/issues/685), form 1). This is the second named exception of this slice.
- **What a star gives:** the names in the literal `__all__` of its file. Without `__all__`, each name of the file that does not start with `_`. `__all__` is known when the file has one use of it, the assignment of a literal list. Otherwise a name that the file has is followed with a gap. A file of a package is a name too: known when `__all__` lists it, else with a gap.
- **A star under `if TYPE_CHECKING:`** never runs and is left out.
- **A star of a package, or of a project file that cannot be read,** gives no name that we know. A definition of the file before it keeps today's record (S4). A name that a project star gives is followed: without a gap beside a package, as in 684, and with a gap beside a file that cannot be read.
- **Limits:** slice 1 counts as the old path. The calls that only a star resolves have a limit of their own, 24 with depth 3, and run after all noted calls of slice 1. The search for a name visits each file once and stops after 64 places, as in 684. A name beyond that is not followed, and the report has a gap.
- **What the file itself has before a star that gives the same name:**
  - A function, a class or an assigned value: when the star leads back to the same definition, there is one (case 5). When it gives another function, that one is followed in addition and the entry has the gap. The record of today stays.
  - An import by name: the old path keeps what it follows, and the function of the star is followed in addition. This is for a called function: a route that has a handler today keeps its entry and gets no second one. It gets the gap when a star can put other code in the place of the handler: the same question as for a called function. A base class of the handler's class counts too.
- **For what:** the handler of a route, a called function, and the class of slice 1. The code shown for an unread call (`calledDefinition`) does not look through a star, so old requests stay. `boundTo` itself does not know a star.
- **Order:** the routes found this way are read after every old record is finished. The functions that are read on their own are chosen with the old list of routes. When [672](https://github.com/zazzcode/zazzles/pull/672) is merged, which reads the list of entries for each request, the new entries join that list only then.
- **Exception:** an entry without a handler, or its gap, is replaced by the entry with the handler. The new entry has the same records and controls as with an import by name, and a test compares them. One form is left out: a class with only a method for its package (`get_queryset`) keeps the entry without a handler. The record under the function stays (decision 9).
- **The question behind the gap:** is the code that is followed the code that the last import gives? When the last import is a star, a package function behind it, or a name whose code is not found, is other code. Without a star on the way, the rule of 684 for package imports stays. These readers ask this question: a called function, a handler, a base class, the class of a method, and the static reading of a registration, which keeps the doubt in the value of a variable, a table or a function result. A reader of texts and constants does not ask it.
- **What only reads a name** (a base class, the target of a thread, a constant, the static reading of tables) does not look through a star. It is as before: nothing is followed and there is no gap.
- **Case S16:** the function is followed, and `calledDefinition` gives nothing.

### Slice 3: functions that the framework runs

`Depends(f)` in a parameter, and decorators and view classes that ask the same question: a function runs before the handler, and what it returns or a declared type fills a parameter. It needs its own design first. Read
[partial text checks](../../learnings/detection-generalization/partial-text-checks.md) before it.

### Slice 4: constants

`FOLDER = 'uploads'` in `config.py`, used as `config.FOLDER` or after `from config import FOLDER`. The text is used when the name has one value, is written once, and no project file writes it.

- **Only a literal text.** Every other expression stays open: `BASE + '/x'`, a value from the environment, also with a default beside it.
- **Writes by text** refuse the constant too, because the owner's decision not to look for them is about methods, and a constant can make a record look safe:
  - `exec`, `eval`, `globals`, `locals`, `vars` or `setattr` in the file that uses the constant, in the file that has it, or in one that hands it on (`dynamic` in the binding index).
  - In any other project file, `setattr` with this name as its text, or with a name that is not a literal text.
  - Each of these places is a test case beside S6.
  - The second rule can cost much: one `setattr(object, key, value)` refuses every constant of another file. Two of the sample applications with Python call `setattr`. The builder counts first how many constants are left.
- **Each changed line is listed and read.** No record moves to Protected unless the reading shows that the value cannot change at run time. Otherwise the slice stops.
- **Paid check:** the [standard pass rule](detection-parity/contract.md#5-measurement-with-the-model) of the parity contract. The owner approves the number of requests first.

### Slice 5: calls that were missing

[Issue 736](https://github.com/zazzcode/zazzles/issues/736): an operation had no record under its route, and nothing said so. There were two causes, and each gets one rule that names no place and no operation. The third rule keeps a checked call from hiding another one.

**1. A branch is left out only when its condition is decided by known values.** Before, each value made of constants counted as known, also when its text was not: one of a table, the result of a call, `p + 'b'`, `-1`.

- A value is known when it is a literal that came here through plain names: an assignment, a parameter, two branches that set the same. Every other expression takes the mark away. So no list of operations is needed, and a new one is safe by default.
- A name is known only when its parameters and plain assignments are all that binds it, and each assignment stands in straight code or in an `if`. In any other place (a loop, `try`, `with`, `match`) and with any other binding (`import`, `:=`, `nonlocal`, an unpacking) the name is not known.
  This is asked at each use of the name, also when its value is copied or given to a function.
- The question goes to the function that binds the name, also when it stands further in. A function, a lambda or a generator between the two can run later, so there the name must have one binding only. The same holds for a name of the file.
- Not known either: a name that a lambda binds; a parameter of a function that calls itself, or of a call with `*` or `**`; a text with an escape, and bytes.
- The default value of a parameter is known when this call surely uses it. It is not known when other code can stand between: a mark on the function that the scan does not know, and a thread.
- Decided are `==`, `!=`, `and`, `or`, `not` and the truth of a value, for texts, integers, `True`, `False` and `None`. Values of different kinds compare as in Python, and where that is not clear (`1 == True`) the branch is read.

**2. After a statement, each of its calls that no reader has read is read by itself.** The flow notes which calls it reads. A statement asks for the others, wherever they stand: a key, a slice, an unpacking, a target, a default value, a decorator, the body of a class.

- Under a route, such a call is noted and runs after all old records, as in slice 1. It gets the values from before the statement, also in a `match`, whose cases are read statement by statement. Its result goes nowhere.
- Under a route, each function that is entered gives its own records, also when two calls look equal. Joining them was built and taken out again: it kept `go(int(w))` and dropped `go(w)`, and a condition such as `check(w) and go(w)` stands in no record. The limit of 24 bounds the number.
- A lambda, a comprehension or a class around it has its own names.
- In a function that is read without a route, these calls run at once in the second walk, because such an entry exists only when it has a record. The function that it calls keeps its own record, and where only four functions get a record of one operation, the old ones go first.
- Limits for each entry, with one `work_limit` gap that names the limit: 256 such calls, 24 functions entered with depth 3 (after them none is entered in any other way either), 8 comprehensions around one call.

**The name of a called function.** The grammar reads `[*go(w)]` as a call of `*go`. The file is parsed once more with a space for such a star, and no place moves. Only the second walk and the search for dangerous calls read this tree; every other reader keeps the tree of `stage`. For `(go)(w)` the second walk takes the name in the parentheses.
The `else` of a loop and `except*` were not read at all. The second walk reads them.

**3. An operation has one record for each way of calls that leads to it in an entry.** In Python, commands and file paths had one for each place, and a function without a route had one for each place of any kind. So a checked call hid one that is not checked, `rd(int(name))` before `rd(name)`, and a branch that is read now could hide a record of `stage`.
SQL under a route, JavaScript and PHP had this rule already. The owner decided it on 2026-12-26. A function that calls itself is no other way. The limit of four functions for one operation counts functions, not records. For a command and a file path, the calls that the flow follows in order give up to 24 such records in an entry, and then a `work_limit` gap. Other operations, and the calls of rule 2, have only the limits on calls.

**Two walks keep the one rule.** The owner decided this on 2026-12-27, after six reviews. Code that was read now used up a limit, an order or a place that a record of `stage` needed, and each repair of one form left another one. It is the design of the [parity contract](detection-parity/contract.md#1-invariants), without its saved list of added sources.

1. The first walk reads an entry with the conditions and calls that it read before slice 5. Its records, gaps and IDs stay as they are.
2. Where it meets a condition that rule 1 decides in another way, a call of rule 2, a call behind a star or in parentheses, the `else` of a loop or `except*`, a second walk reads the whole entry again with both rules. It has a report and limits of its own. A method call of slice 1 is walked again in the same way.
3. All routes are read by the first walk, also those that an `import *` brings, before any second walk of a route starts. A report has all routes, and a reader may look at the records of the others: a page record
   that the second walk gave one route once took the place of a record of a later route (review pass 8; owner, 2026-12-27). A function that is read without a route has a report of its own, so its second walk follows at once.
   What else a second walk leaves behind (calls that it followed, stored values, values that it gave the object of a page) is kept away from the first one.
4. A record of the second walk is added when the first one has no record with the same ID, the same calls and all its values. Nothing is replaced. When a branch that was left out gives one more source, there is a second record beside the old one.
5. The report is linked (pages with outputs, stored values with pages) before the second walks. The added records are linked with a copy of its records, so no old record changes.
6. A function that only the second walk reaches keeps its own entry. An uncertain import that only the second walk finds goes to the entry, as in slice 2, and a limit that it meets goes to the report.

What this costs: a condition that is decided now, and was not before, takes no old record away; and most of an entry is read twice where the second walk runs.
`TestSecondWalkOnlyAdds` compares 30 random programs with the second walk off and on, line by line, and `TestSecondWalkOnlyAddsPages` 40 short ones whose routes show the same pages.

**What changes in old records:** rule 3 adds records in the first walk. A new record can bring a condition that its entry did not have. Then the ID of the invocation is another one, and so are the IDs of the records of that entry. Everything else is added.

**Not done:** a value that only the second walk sees going into a database is not linked to the page that shows it, as with a method; the value of a key does not reach the result (`y = kept[go(w)]`); a name set by `:=` in such a place keeps its value from before; the parameters of a lambda that is called at once, `(lambda q: go(q))(w)`, get no values; two functions that call each other, where only the inner call takes the branch.
A lambda or a comprehension that the old path reads still uses the outer value of a name that it binds itself. It decides no branch any more, but the record can name a source that is not the right one, and removing it would change old records.
A function that only such a call reaches keeps its old gap "its value flow did not reach the dangerous call" beside the new record of the route. Taking it away would change an old record.
What `stage` misses too and this slice leaves to [issue 772](https://github.com/zazzcode/zazzles/issues/772): a `for`, `with` or function inside a `case`, and the names that a `case` binds, have no values there; an argument of a function whose decorator is not known counts as known; a default value that has the name of an earlier parameter gets its value.

**The five questions:** (1) A call runs, and the reader did not look there or took its branch for dead. (2) The two rules; a key, a decorator and `while` for the second, a table, a call and a loop for the first.
(3) The question is the same in every language. Of 19 small programs in each language, JavaScript, TypeScript and PHP miss four each: [issue 789](https://github.com/zazzcode/zazzles/issues/789). (4) The simplest version repairs the table and the ten places that the issue names. Of the small programs written for this slice, stage missed 31 conditions and 30 places; that version leaves 22 and 20 of them.
(5) A call that cannot be followed is as before: the function keeps its own record. A limit is a gap.

## Files

New code goes into a file of its own concern beside the reader that calls it, by the [file size rules](../../standards/code-structure.md#2-file-size-thresholds): about 400 lines, and never by adding to a file near 700. All paths are in `scan/internal`.

| Slice | File | Change |
|---|---|---|
| 1, as merged | `langpy/followed_methods.go` | Notes a call, runs it, adds the records |
| | `langpy/followed_classes.go` | Finds the method that a class has |
| | `langpy/unread_calls.go` | `boundTo`, the one lookup of what the only binding of a name stands for |
| | `langpy/calls.go`, `flow.go`, `modules.go`, `command.go` | The places that note a call and run what was noted; the bare `*` |
| | `parse/entry_context.go`, `analysis/analysis.go` | The mark on an added record, which is not saved, and rule 4 above |
| 2 | `langpy/star_imports.go`, new | Which file gives a name through a star, and the end of a search that comes back |
| | `langpy/star_routes.go`, new | The routes that are read after the old records, and the entry that replaces one without a handler |
| | `langpy/import_certain.go` | Whether a name leads to one function only: it asks `star_imports.go` for the imports of a name |
| | `langpy/followed_methods.go` | Notes a call of a plain name for which a star gives a function, and the class of a method |
| | `langpy/general_routes.go`, `general_entries.go` | Keep the registrations without a handler. `definition` and `resolve` stay as they are, because the old path uses them |
| | `langpy/modules.go`, `browser.go` | The star kept with the imports of a file, the order of the work, and the templates that only a new route loads |
| 4 | `langpy/file_constants.go`, new | Whether a name of another file has one literal text that nothing writes |
| | `langpy/values.go` | One call of it. The file has 584 lines, so nothing else goes in |
| 5 | `langpy/known_values.go`, new | What a known value is, and the condition that it decides |
| | `langpy/statement_calls.go`, new | Which calls of a statement were read, and the reading of the others |
| | `langpy/second_walk.go`, new | When an entry is read again, and what is added |
| | `langpy/called_names.go`, new | The marks around the name of a called function |
| | `langpy/control.go`, `flow.go`, `values.go`, `calls.go`, `modules.go`, `followed_methods.go`, `dynamic_factories.go`, `entry_adapters.go`, `contain.go` | The places that ask them |
| | `langpy/ways_of_calls.go`, new; `command.go`, `path.go`, `function_roots.go` | One record for each way of calls |

Each slice also changes its tests, and the pages of `docs/scan` that say what is followed. Saved results are generated again, never merged by hand.

## Overlap with open pull requests

The state is that of 2026-12-25. Slice 1 is on `stage`. The branches of the other pull requests are not touched by this work.

- **The stack [670](https://github.com/zazzcode/zazzles/pull/670) → [671](https://github.com/zazzcode/zazzles/pull/671) → [672](https://github.com/zazzcode/zazzles/pull/672)** has two code conflicts with `stage` since slice 1: `analysis/analysis.go` and `langpy/flow.go`. Both sides add a field to `CandidateUse` and to `pythonFlow`: keep both.
  - An added record of slice 1 must get its call path, and one call must not give two records.
  - The [comparison](../../../docs/contributing.md#verification) against the new `stage` shows it. Where the stack changes requests on purpose, a gone line counts as lost only when no new line has the same entry, kind and place.
- **[684](https://github.com/zazzcode/zazzles/pull/684)** changes how two imports of one name are read. Slice 2 uses its rule and starts after it.
- **Slice 2 and 672 both change `langpy/modules.go` and `general_entries.go`.** The one that merges second takes in `stage` and runs the comparison. With 672, `modules.go` has more than 700 lines: then the star is kept in `star_imports.go`, or `modules.go` is split first.

## Out of scope

- The value that a method returns, fields that a constructor sets, and `self.repo.find()`:
  [parity 07](detection-parity/package-1-following-code/07-bindings-and-objects.md).
- JavaScript, TypeScript and PHP. Their reports do not change.
- The shared symbol index.
- Two imports of one name ([issue 655](https://github.com/zazzcode/zazzles/issues/655)) and two imports of one package that count as one name ([issue 674](https://github.com/zazzcode/zazzles/issues/674)): [684](https://github.com/zazzcode/zazzles/pull/684), a pull request of its own. It lowers records that a guess of the old path had made safe, so it cannot follow the one rule.
  A method of a class that has two imports is not entered; that the route has no gap for it is [issue 690](https://github.com/zazzcode/zazzles/issues/690).
- A user's own check (`--checks`) on a record that only new following adds.

## Exception to the parity contract

Slices 1 and 2 follow new code before the parity plan's 03a and 03b. The rules that this replaces are in
[the exception to the parity contract](../../proposals/shared-symbol-index.md#the-exception-to-the-parity-contract). It is listed in
[section 9 of the parity contract](detection-parity/contract.md#9-exceptions-and-replaced-code). When 03b is built, the new following moves into its second walk.

## Acceptance

1. **The cases** of each slice pass as tests, each "another way" included. Case S3 of the proposal, a method that is replaced at run time, no longer holds: the named method is entered. Names of samples do not enter fixtures.
2. **`TestUnreadCallDefinition` and `TestArchitectureBaseline`** pass without a change. Slice 5 changes the second in one fixture, `path-traversal`: its route `helper-two-callers` gets the record of its second call.
3. **Off and on,** for slices 1, 2 and 5: with new following switched off by a test, each line of a report is still there when it is on, apart from the exception of slice 2. For slice 2 the switch turns off the star only, and one case has a star call before 24 method calls. For slice 1, each case of `TestFollowedMethods` compares both reports.
4. **`TestCompareApplications`** against the `stage` commit from which the branch starts, on all sample applications that may be scanned, with capital, pygoat and dvpwa: for slice 1, no old record, entry or gap line is gone. For slice 2, only those of its exception, each listed with its replacement. For slice 4, each gone line is listed with the new one. The applications without Python run with
   `ZAZZLES_COMPARE_EQUAL=1`. The added records are counted, because each is one request more.
5. **Hostile input:** a test with many classes, bases and calls reads at most 2,000 statements, and the lookup visits each class once for a method name. For slice 2, a test with many files that import each other with stars shows that each file is visited once for a name.
6. **Review:** two to four passes by an agent that did not write the change. Each writes programs of its own, with chains and calls on the result of a call: in step 0, passing tables and equal reports
   [did not prove a lookup](../../evaluation/shared-symbol-index.md#step-0b-the-trial-of-step-1a).
7. **No paid request** in slices 1 and 2: old requests do not change. The paid check of slice 4 needs the owner's word, with the number of requests.

## The five questions

The [design principles](../../standards/design-principles.md#before-you-build-five-questions) ask them.

For slices 2 and 4, see also [the answers of the proposal](../../proposals/shared-symbol-index.md#the-five-questions).

1. **Pattern:** a call whose target the source names, through a class, an object of it, or a declared type.
2. **Rule and three cases:** one binding for each name on the way, or nothing. Cases 1, 3 and S1.
3. **Every language:** JavaScript and PHP follow methods already. No adapter is needed: the forms are read in Python only.
4. **Simplest version:** only the class itself, which is dvpwa. It would leave capital, whose methods issue 645 needs to enter. capital got no new record from slice 1: its SQL runs through an object of a package that has no operation today.
5. **How it fails:** a call that is not resolved keeps today's gap on its record. When calls are left over, the report says so with one gap for the entry. Where other code replaces the method at run time, the record shows the method that the source names, and it names the steps. A reader sees it there. No old record changes.
