# Python reading repairs

Four repairs of how Code Scan reads Python: methods of a project class, imports of everything, constants of another file, and functions that a
framework runs before the handler. The design and the reasons are in the proposal [A shared symbol index](../../proposals/shared-symbol-index.md),
section [the three direct repairs](../../proposals/shared-symbol-index.md#the-smallest-alternative-three-direct-repairs). The counts are in its
[results page](../../evaluation/shared-symbol-index.md). This page says what is built, in which order, and how it is accepted.

## Problem

A route calls a method, and the method runs the SQL. Today the scanner does not enter the method, so the SQL has a record of its own function and none
under the route. The request value is missing from it:

```python
async def students(request):
    data = await request.post()
    await Student.create(conn, data['name'])      # the route: no SQL record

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
   value alone would make it look safe. This fits [640](https://github.com/zazzcode/zazzles/pull/640), which gives each way to an operation a record.
   The arguments of a noted call keep the value and the records that they had before.
4. In `parse`, the inputs, controls and IDs of an entry are taken from the old records only. A check inside the new method stays in the context of its own record.

New following has its own limit for each entry: 24 calls, with the depth of today (3). When calls are left over, the report says so with one `work_limit` gap.

## Slices

Each is one pull request on `stage`, and each is complete alone: with only some of them merged, the forms of the others are read as today.

| Slice | Branch | Base | Est. counted files | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| Contract | `python-reading-repairs` | `stage` | 5 | none | Links resolve |
| 1. Methods, with the bare `*` | `python-class-methods` | `stage` | 12 | Contract | Cases 1 to 3, S1 to S3, S7 to S11, S13 to S15, S18 to S20; the comparison |
| 2. Imports of everything | `python-star-imports` | `stage` | 8 | Slice 1, for the noted calls | Cases 4 and 5, S4, S16, S17; the comparison with its named exception |
| 3. Functions that the framework runs | `python-framework-functions` | `stage` | to be estimated | A design of its own, approved by the owner | Set by that design |
| 4. Constants | `python-file-constants` | `stage` | 7 | Slice 1, for the list of attributes that any file writes | Cases 6 and 7, S6; its own rules below |

The cases are the [acceptance cases of the proposal](../../proposals/shared-symbol-index.md#acceptance-cases). Where one of them expects a reason such as `overridden`, today's record is expected. S14 has no `limit`: a base at any level is found.

### Slice 1: methods of a project class

A call `object.name(…)` is entered when `object` is one of these, and only then:

| Form | Example | Seen in |
|---|---|---|
| The class itself | `Student.create(conn, name)`, `models.Log.add(info)` | dvpwa, pygoat |
| An object that the code makes, in the call, in the function or once in the module | `Repo(conn).find(x)`, `repo = Repo(conn)` | pygoat, capital, vuln-django-play-plus |
| A parameter with a declared type: `X`, `"X"`, `mod.X`, `Optional[X]`, `X \| None`, `Annotated[X, …]` | `repo: Repo = Depends(…)` | capital |
| The first parameter of a method, `self` or `cls` | `self.other()` in an entered method | capital |

- **One method or none.** The class must have one definition of the method, directly in its body, or the first of its project bases that has it. A base from a package that stands before it, a decorator that can replace it,
  and two bases that give different methods all mean: not entered. The same holds when the class or a project base has a metaclass that is not from `abc`, `__new__` or `__getattribute__`, or stands in a file that sets names by their text
  (`setattr`, `globals()`, `exec`).
- **A class below can replace it.** For a declared type and for `self` or `cls`, every project class below must find the same method. A class whose base is not known can be below any class, so it must not have a method of this name.
  A file that cannot be read and a class made with `type(…)` mean: not entered.
- **Code can replace it.** An assignment to an attribute of that name on any object (`Repo.find = other`, `x.find = 1`), or `setattr` with that name, in any project file that is no test, means: not entered.
  This is wider than needed. It costs records, never a wrong target.
- **Known limit:** a function that gets the class as an argument and sets its methods by a computed name is not seen.
- **The bare `*`:** parameters after it are bound by keyword. This also holds for a plain function that is called by name. A real `*args` or `**kwargs`, in the function or in the call, is not entered.
- **`self` and `cls` are unknown values without a source.**
- **Routes only.** A call is followed from an entry that has a route. The record under the function already treats its parameters as outside data.

### Slice 2: imports of everything

`from .views import *` gives a name. The [rules of the lookup](../../proposals/shared-symbol-index.md#rules-of-the-lookup), number 2, apply:

- **When:** the file does not bind the name, or binds it before the star.
- **For what:** the handler of a route, a called function, and the class of slice 1. The code shown for an unread call (`calledDefinition`) does not look through a star, so old requests stay. The two share `boundTo`, so the star is an argument that `calledDefinition` leaves off.
- **Order:** the routes found this way are read after every old record is finished. The functions that are read on their own are chosen with the old list of routes. With 643, which reads the list of entries for each request, the new entries join that list only then.
- **Exception:** an entry without a handler, or its gap, is replaced by the entry with the handler. An entry that only this slice made takes its controls from all its records, because it has no old one.
- **Case S16:** the function is followed, and `calledDefinition` gives nothing.

### Slice 3: functions that the framework runs

`Depends(f)` in a parameter, and decorators and view classes that ask the same question: a function runs before the handler, and what it returns or a declared type fills a parameter. It needs its own design first. Read
[partial text checks](../../learnings/detection-generalization/partial-text-checks.md) before it.

### Slice 4: constants

`FOLDER = 'uploads'` in `config.py`, used as `config.FOLDER` or after `from config import FOLDER`. The text is used when the name has one value, is written once, and no project file writes it.

- **Only a literal text.** Every other expression stays open: `BASE + '/x'`, a value from the environment, also with a default beside it.
- **Each changed line is listed and read.** No record moves to Protected unless the reading shows that the value cannot change at run time. Otherwise the slice stops.
- **Paid check:** the [standard pass rule](detection-parity/contract.md#5-measurement-with-the-model) of the parity contract. The owner approves the number of requests first.

## Files of slice 1

| File | Change |
|---|---|
| `scan/internal/langpy/followed_methods.go` | New. All of the new following: which method, noting a call, running it, adding records |
| `scan/internal/langpy/calls.go`, `flow.go`, `modules.go` | One line to note a call, the bare `*` when parameters are bound, fields of the state, one line to run what was noted |
| `scan/internal/langpy/unread_calls.go` | The search for the binding of a name becomes a function of its own. No answer changes |
| `scan/internal/parse/entry_context.go`, `scan/internal/analysis/analysis.go` | The mark on an added record, which is not saved, and rule 4 above |
| `scan/internal/langpy/followed_methods_test.go` | The cases |
| `docs/scan/python-support.md`, `docs/scan/how-it-works/following-values.md`, `bounds-and-gaps.md` | Which forms are followed, and the limit |
| `scan/cli/testdata`, `agent/cli` | Saved results that the added records change, and one test that used such a record |

The diff stays inside `scan/internal/langpy`, `scan/internal/parse`, `scan/internal/analysis`, `scan/cli/testdata`, `agent/cli` and `docs/scan`.
Slice 2 changes `langpy/unread_calls.go`, `modules.go`, `general_entries.go`, `followed_methods.go` and `parse/entry_context.go`; slice 4 changes `langpy/values.go` and `unread_calls.go`; both with tests and `docs/scan`.

## Overlap with open pull requests

The state is that of 2026-12-25. Nothing in these pull requests or their branches is touched by this work.

The three are parts of one stack: 627 → 634 → 635 → 639 → 640 → 642 → 643. Each part has the one before it as its base, so 640 reaches `stage` after 627, 634, 635 and 639.
A trial merge with slice 1 (`git merge-tree`) gave the conflicts.

| Pull request | Shared files | What meets |
|---|---|---|
| [635](https://github.com/zazzcode/zazzles/pull/635), language adapters | `langpy/unread_calls.go` | No conflict. It rewrites `readUnreadCalls`, slice 1 changes `boundTo`, further down |
| [640](https://github.com/zazzcode/zazzles/pull/640), one SQL use for each call path | `analysis/analysis.go`, `langpy/flow.go`, `langpy/calls.go` | **Two small conflicts:** both add a field to `CandidateUse` and one to `pythonFlow`, at the same place. Keep both. `calls.go` merges by itself, and an added record gets its call path from the line that 640 adds in `helperFrame` |
| [642](https://github.com/zazzcode/zazzles/pull/642), the call path in the question | Saved results in `agent/cli` and `scan/cli/testdata` | No conflict, but digests: generate them again |
| [643](https://github.com/zazzcode/zazzles/pull/643), a slice of source for SQL text | `langpy/modules.go`, saved results | **One conflict** in a saved result, `page-pin.json`: generate it again. In `report()` it notes the entries before the routes are analyzed, slice 1 adds its call at the end |
| [644](https://github.com/zazzcode/zazzles/pull/644), another way to do 640 | `langpy/calls.go`, `flow.go` | No conflict |

**Proposal for the merge, for the owner to decide:**

1. The slices merge to `stage` when they are ready. They do not wait for the stack, and the stack does not wait for them.
2. When a slice is on `stage` first, the stack takes it in at its lowest open branch and passes it upward. The session of the stack does that; the table says what to keep. When a part of the stack is first, the slice takes in the new `stage`.
3. A slice then runs the [comparison](../../../docs/contributing.md#verification) against the new `stage`: nothing may be gone. In 642 and 643 requests change on purpose, and the digest of a request is part of the line. There a gone line counts as lost only when no new line has the same entry, kind and place.
4. Saved results are generated again after each merge, never merged by hand.
5. Slice 1 creates no adapter file. When 635 is on `stage`, `followed_methods.go` stays in `langpy` as one piece, and a later change can move the part that reads forms.

## Out of scope

- The value that a method returns, fields that a constructor sets, and `self.repo.find()`:
  [parity 07](detection-parity/package-1-following-code/07-bindings-and-objects.md).
- JavaScript, TypeScript and PHP. Their reports do not change.
- The shared symbol index.
- An import that stands in both branches of an `if`: [issue 655](https://github.com/zazzcode/zazzles/issues/655), a pull request of its own. It takes away a guess of the old path, so it cannot follow the one rule.
- A user's own check (`--checks`) on a record that only new following adds.

## Exception to the parity contract

Slices 1 and 2 follow new code before the parity plan's 03a and 03b. The rules that this replaces are in
[the exception to the parity contract](../../proposals/shared-symbol-index.md#the-exception-to-the-parity-contract). It is listed in
[section 9 of the parity contract](detection-parity/contract.md#9-exceptions-and-replaced-code). When 03b is built, the new following moves into its second walk.

## Acceptance

1. **The cases** of each slice pass as tests, each "another way" included. Names of samples do not enter fixtures.
2. **`TestUnreadCallDefinition` and `TestArchitectureBaseline`** pass without a change.
3. **Off and on:** with new following switched off by a test, each line of a report is still there when it is on. For slice 1, each case of `TestFollowedMethods` compares both reports.
4. **`TestCompareApplications`** against the `stage` commit from which the branch starts, on all sample applications that may be scanned, with capital, pygoat and dvpwa: for slice 1, no old record, entry or gap line is gone. For slice 2, only those of its exception, each listed with its replacement. For slice 4, each gone line is listed with the new one. The applications without Python run with
   `ZAZZLES_COMPARE_EQUAL=1`. The added records are counted, because each is one request more.
5. **Hostile input:** a test with many classes, bases and calls reads at most 2,000 statements, and the lookup visits each class once for a method name.
6. **Review:** two to four passes by an agent that did not write the change. Each writes programs of its own, with chains and calls on the result of a call: in step 0, passing tables and equal reports
   [did not prove a lookup](../../evaluation/shared-symbol-index.md#step-0b-the-trial-of-step-1a).
7. **No paid request** in slices 1 and 2: old requests do not change. The paid check of slice 4 needs the owner's word, with the number of requests.

## The five questions

The [design principles](../../standards/design-principles.md#before-you-build-five-questions) ask them.

1. **Pattern:** a call whose target the source names, through a class, an object of it, or a declared type.
2. **Rule and three cases:** one binding for each name on the way, or nothing. Cases 1, 3 and S1.
3. **Every language:** JavaScript and PHP follow methods already. No adapter is needed: the forms are read in Python only.
4. **Simplest version:** only the class itself, which is dvpwa. It would leave capital, whose methods issue 645 needs to enter. capital gets no new record from slice 1: its SQL runs through an object of a package that has no operation today.
5. **How it fails:** a call that is not resolved keeps today's gap on its record. A call beyond the limit is counted in the report. A wrong target would show the wrong code, and its record names the steps.
