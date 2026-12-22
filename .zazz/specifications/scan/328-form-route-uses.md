# 328 · A form-route record shows every use of its handler

Functions called from outside · slice 8 · contract 2026-12-21. The project owner is the deliverable owner.
Two stacked drafts to `stage`: **A** `scan-value-uses` (the collection, free) and **B** `scan-form-route-uses`
(the record, the saved fields, the request). Human merge only. Lead with bounded contributors, local run log,
no tracker. **B changes requests to the decision model. Its paid check needs the owner's word at that time.**

## 0. Capability

### Why we need this

A handler that an unknown framework registers is recorded as a **form route**. The model is asked who
calls it, and sees the registration line only.

```python
@app.task                                # the record shows this line
def process(path): os.system('gzip ' + path)
pool.submit(process, '/data/in.csv')     # not shown: a fixed value
channel.basic_consume('jobs', process)   # not shown: messages from outside
```

Step 1 ([PR 335](https://github.com/zazzcode/zazzles/pull/335)) made this safe: such a record never closes.
Step 2 gives the record the other lines, so that the model answers from the whole picture and a harmless
record can close. [Step 06](../report-shared-code-middleware/06-middleware.md#2-invariants-and-cross-branch-contract)
needs the same collection for registered functions (owner, 2026-12-21: this step is built first).

### What changes

1. **One collection of value uses, in the walks that exist** (A). For every function, method, class and inline
   function of the project, each language reader lists the lines where it stands as a value or carries a mark,
   with the object that receives it. No second collector, no framework name, no saved field, no request change.
2. **The form-route record carries the uses of its handler** (B): the lines that hand it over (registration
   first), resolved calls, the count of calls left out, unresolved lines and mentions, and the handler's whole
   source with its marks. One record per route as today. No entry and no record is added.
3. **A record closes only when nothing was left out** (B). New counts say how many lines a budget cut, and a
   limit says when the uses could not be collected. Then `operator` and `project_code_only` count as
   `cannot_tell`, as `calls_left_out` does today.

| `function_origin` of the example | Today | After B |
| --- | --- | --- |
| `handed_over` | `@app.task` | `@app.task`, `pool.submit(process, '/data/in.csv')`, `channel.basic_consume('jobs', process)` |
| `project_calls`, `mentions` | empty | what the walk and the text search found |
| A closing answer | always `cannot_tell` | closes when every use is shown |

### Review model

Two stacked pull requests. A has no paid request and can be reviewed and merged alone. B stays a draft
until its paid check passed. 06 stacks on A, not on B (owner, 2026-12-21; [section 10](#10-open-questions)).

## 1. Required reading

This file through section 13. [Functions called from outside](functions-called-from-outside.md) (rules 2, 3,
4, 6, 7, saved form, known limits, measured before building). [Issue 328](https://github.com/zazzcode/zazzles/issues/328)
and PR 335. [General rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[tracing](../../standards/tracing.md), [requests to the decision model](../../standards/decision-model-requests.md),
[saved records are contracts](../../standards/scan-design.md#saved-records-are-contracts),
[how a status is decided](../../architecture/decisions.md), [saved results](../../architecture/saved-results.md#the-two-readers),
[testing](../../standards/testing.md). 06 sections 2 and 4 for what 06 will ask of A.

## 2. Invariants and cross-branch contract

**How far to trace (owner's rule, binding).** Start at the dangerous call. Trace back only to collect code
for the model. The model decides with a closed question. Code that was not read is a limit, and the result
is then never Protected. For this step: Go collects lines. It never decides that a line is harmless, and it
never chooses which uses count.

**Warning sign.** When a change needs a list of all the ways to hand a function over, and a review finds one
more way, stop. A is closed by three exclusions of the grammar (section 4), not by positions. PR 315 failed
on exactly such a list (`usedBeyond`). Review pass 1 of A found the same sign in the reading of the receiver
(a list of containers between the value and its call); D4 now has one rule instead.

- **A changes no output.** Entries, uses, findings, IDs, statuses, gaps, evidence and every request are byte
  equal to the parent on the 15 applications. The new list never feeds the root search: no function becomes a
  root because of it (`given` in `langjs/function_uses.go`, and its Python and PHP counterparts, read what
  they read today).
- **B adds no entry, no record and no request.** The handler of a form route keeps the record of its route
  and gets none of its own (rule 3). The cap of 4 roots sees the same roots as the parent.
- **B changes these request bytes and no others:** `function_origin` of a record whose entry is a form route
  (`analysis.FormRoute`); and `function_origin` of a function entry only when a new count or limit is not
  zero. The question name, instructions and choices keep their bytes. Requests of all other records keep theirs.
- **Never Protected.** Rule 7's table is unchanged. `outside` keeps its effect. Floors 0.50 and 0.25 stay.
- **No name in Go.** No framework, queue or library name in a rule or in a new file. The language's own
  exclusions (`languageCallbacks`, `phpLanguageCallback`, Python's plain decorators) are frozen: not
  extended, not copied.
- **One rule in the judge and in both readers** (scanner and Agent), in the same pull request as the field.
- **No compatibility before 1.0.0.** A report of another version gets the rescan message. No fallback.
- Scans go through `guard.py`, one at a time. Never the sample `capital` or the held-out set.

**What 06 gets from A** (its section 2), per language: any function, method, class or inline function as a
value; a method through its class, `self`/`$this` or an instance; a class in a decorator, attribute, base
list or `implements`; a called factory handed over; the receiver of the call; whether a call or a mark gets
the value, or only a part of it (`handed_to`, D22), so that 06 selects registrations without parsing; a
method through an object that is not known, for every method of that name and marked `unclear`, in Python
and JavaScript (D7); all lines uncut in memory, so that a consumer can count what its budget cuts. The
files that the report takes as the application are read: every file but a test, and a test in which the
report has an entry (D9). A test without an entry is listed as `test_without_entry` and is not read. **A
limit for 06, as one rule:** of the files of tests, only those with an entry are read. So for an entry or
a definition in a file of tests, any other code around it can be in an unread file: the handler's own file
with its marks, the file that mounts or registers, a line that hands the handler on. 06 asks
`FilesHidingUsesOf` with the files of its row (D9) and says for such a row that code in unread tests may be
missing; it never reads an empty list of lines there as "no registration". For an entry and a definition
outside the tests the same call gives no such file.
A full name in text stays in 06 (its third case).

**What 06 added to the collection** (in the files of A, each fact set by the same walk and changing no
report): the value itself (`Value`); whether the line stands in a branch, a loop or an exception handler
(`Conditional`); whether the receiver's leftmost name is a package (`ReceiverPackage`); the values on calls
that name no definition (`CallValue`: an object, a package or an unresolved value); and whether the project
calls a definition. The owner's revision of 2026-12-21 added: whether a mark reads a member of an object of
the project (`MarkObject`), so that only such a mark hands the marked definition to an object, while a
project decorator's own name or call, and a project class named as an attribute, is a value that the mark
gets; the function whose body holds the line (`Within`); a parameter as one binding inside its body, with the
parameter bindings listed (`Parameters`), and an object of the project passed to such a parameter as a
`CallValue` of kind object; and, in JavaScript, a method written in an object literal as a function written
in place. Its round 2 added whether a value in a mark is what the mark is about (`MarkSubject`: the mark's own
name or call, or a value standing by itself as a positional argument); in Python, a decorator of the project
that only wraps the function as a mark (only the language's own decorators mark nothing); and, in JavaScript,
the declarator as the binding of a call's bound result, the binding of every other use of that name.

## 3. Scope

Paths are relative to the repository root. `A` = `scan/internal/analysis`, `C` = `agent/internal/codescan`,
`L` = `scan/internal/{langjs,langpy,langphp}`. M modify, N new. Fixtures under `testdata` are not counted.

**Pull request A · `scan-value-uses` · about 22 counted files**

| Change | Files | Purpose |
| --- | --- | --- |
| N | `scan/internal/parse/{value_uses,value_uses_test}.go` | The neutral shape: definition, line, site, `handed_to`, receiver, `result_handed`, limits, files not read with the reason, and which of them may hide a use. |
| N | `L/{value_uses,value_uses_test}.go` (6) | What each grammar supplies, with the resolvers that exist, and `RunWithValueUses` (D21). |
| M | `langjs/function_roots.go`, `langpy/function_uses.go`, `langphp/function_uses.go` | The walks also fill the new list when it is asked for. Resolvers and exclusions are used, not changed. In Python the index of names of one module is a function of its own (`indexNames`), so that the collection can index the files of tests that it reads without giving them to the uses (D9). In PHP the walk only notes the files it skips; they are read once the report has its entries. |
| M | `langjs/function_uses.go` | The walk of names records the places of the names of definitions while the list is asked for (D6). Added by the implementer: the walk of names, not the root search, sees each name once. |
| M | `langjs/modules.go`, `langpy/modules.go`, `langphp/modules.go` | The set of modules holds the list while it is asked for, as it holds the other state of one scan. Added by the implementer: the walks reach the list only through the set. |
| M | `langjs/next_project.go`, `langjs/routes.go` | The decision "the project's own configuration excludes this file" gets one owner (`scopeExcluded`), which the scan, the list of routes and the collection all call (D9). Added in review passes 2 and 3. No behaviour changes. |
| M | `langpy/general_entries.go` | The scope of the collection (D9) is set here, before the walk of the uses: the files in which the report has an entry are known at this place. Added at the cost stop after review pass 3. The report does not change. |
| M | `langphp/function_refs.go` | The forms of a text that names a method get one owner (`phpCallableText`), which `functionOf` and the collection both call. Added in review pass 1: the list was copied before. No behaviour changes. |
| N | `scan/cli/value_uses_test.go`, `scan/cli/testdata/value-uses/{js,py,php}/` | Fixtures of section 7, the unchanged-output test, the cost test with its mode `equal`. |
| N/M | this contract, `functions-called-from-outside.md` (slice table), `.zazz/specifications/spec-index.md` | Slice 8 and its row. |

**Pull request B · `scan-form-route-uses` · about 46 counted files** (warning at 50)

| Change | Files | Purpose |
| --- | --- | --- |
| M | `internal/reportversion/{reportversion,reportversion_test}.go` | `PresentationVersion` 8. |
| M | `A/{entries,function_entries,entry_validation,saved,saved_wire,function_mentions}.go` and their tests (`function_origin_form_route_test`, `function_origin_saved_test`, `function_mentions_test`, `saved_schema_test`) | `http.handler`, the three new fields, `UsesShown`, mentions for form-route handlers, the scanner's reader. |
| M | `scan/internal/judge/{function_origin,function_origin_form_route_test}.go` | The request of a form-route record, the note, `function-origin-v5`. |
| M | `langjs/{general_routes,route_analysis}.go`, `langpy/{general_routes,flow}.go`, `langphp/{general_routes,function_records}.go`, one test each | Put the handler's uses on the entry. |
| M | `C/{wire_descriptor,wire_evidence,wire_assessment}.go`, `C/{function_result_form_route_test,function_result_form_route_index_test,wire_shape_test}.go` | The Agent's reader, same rule. |
| M | `scan/internal/report/entries.go` and its test | The handler's lines are locations of the entry, as for a function entry. |
| N | `scan/cli/form_route_uses_test.go`, `scan/cli/testdata/form-route-uses/{py,js,php}/` | The examples of the issue, controls, limits, record counts. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `docs/scan/{how-it-works,python-support,php-support}.md`, `docs/scan/analysis/node-inputs.md`, `.zazz/architecture/{decisions,saved-results}.md` | The fields, the rule, the lifted limit. |
| M | this contract, `functions-called-from-outside.md` (rule 6, saved form, known limits, measured), tests that pin version 7 or `function-origin-v4` | Upkeep. Captures under `testdata` regenerate. |

**Split when B passes 50.** B1 = the three new fields and `UsesShown` for function entries (about 18 files:
both readers, judge, schema; free checks only). B2 = `http.handler` and the form-route request (about 32).

**Excluded** · No second record for a handler. No Go rule that sorts uses into harmless and not. No new
root, entry kind or question. No wording change of the question itself ([issue 326](https://github.com/zazzcode/zazzles/issues/326)
stays open). No full-name-in-text table (06). No registration rows, objects or ties saved (06). No change
under `audit/`. No refresh of published samples.

## 4. Decisions

Each has a default and one line of why. None needs the owner unless marked.

**The collection (A)**

- **D1 · One definition of "stands as a value", closed by exclusions.** Every place where the name of a
  project definition stands as an expression, except three: its own definition, an import or export of it,
  and a call of it. Qualified names count (`Auth.check`, `self.handle`, `$this->handle`, `Cls::check`,
  `[A::class, 'm']`). Plus every decorator or attribute on the definition or its class, and every base class
  or interface in a class header. *Why:* 06 section 4 uses the same sentence; a position found in review is
  inside it or one of the three exclusions. The exclusions are read from the grammar of each language:
  - *A call.* JavaScript has four readings: `f(x)`, `new F(x)`, `f.call(x)` with `f.apply(x)`, and `<F />`
    in JSX. They are facts of the language, each with a test row.
  - *An import.* In JavaScript also `const f = require('./m').f`. A `require` anywhere else is a value
    (`bus.use(require('./m').f)`).
  - *An export.* The name that the module gives out: `export { f }`, `export default f`,
    `module.exports = f`, `exports.f = f`, and a direct member of the exported object
    (`module.exports = { f }`). A function deeper in an exported value, such as
    `export default { handlers: [f] }`, is handed over with that value and is a line.
- **D2 · A call is collected when the whole call is handed over:** a call or a mark gets its result by the
  one rule of D4.
  `app.use(limit(10))`, `providers: [new Guard()]` in a mark. The line says `result_handed`. A call anywhere
  else (`make();`, `x = make()`, `return make()`) is a call of the function, and so is one whose result the
  code around only takes something from (`bus.use(limit(10).x)`, `bus.before(Guard().check)`: the method
  has its line, the class has none; the state `part` of D4 is for a name, not for a result). *Why:* one grammar rule, no list
  of factories. Read as "wherever a name would be collected", the rule makes every call a line, and the
  exclusion of a call would mean nothing.
- **D3 · A class is a definition like a function.** `[Guard]`, `@UseGuards(AuthGuard)`, `A::class`, `new A`
  as a value, a base list, `implements`. PHP gives the line to the class, never through the method names of
  `phpInvokeMethods`. A PHP variable stands for a function only when its one assignment gives a closure, a
  callable array, a first-class callable or a text that names one; a variable that holds an object or the
  name of a class gives no line, as in JavaScript and Python. *Why:* that list names a library standard; new
  files must not inherit it.
- **D4 · One rule says what gets a value.** The receiving call is the nearest call around the value that
  holds it in its arguments, at any depth of expression, up to the next function body. Nothing lists the
  expressions that may lie between: `bus.use(cond ? f : null)`, `bus.on(this.h.bind(this))`,
  `bus.before(*[f])` and `app.get('/w', wrap(f))` (nearest call: `wrap`) are read by the same walk. When a
  decorator or attribute holds the value, the mark gets it: the line is the mark and the receiver its
  leftmost name, equal to the mark line of the marked definition (`@UseGuards(Guard) class Shop`).
  **The value itself must be what the call holds.** The walk up has one check for it: where the code around
  takes something from the value (the value is the object of a member or of an element, or what a call
  runs), the call does not get the value. It gets a part of it, and the line says so with a state of its
  own: `handed_to` is `part`, and the line and the receiver are those of that nearest call or mark. In
  `bus.add('/u', Users.as_view())`, `bus.use(Mod.forRoot())`, `bus.use(Guard.prototype.check)` and
  `render(req, {'users': Guard.objects.all()})` the class has such a line. This is the usual way to
  register a class through a factory that it inherits; whether the part stands for the class is the
  consumer's to decide, since Go cannot tell `as_view()` from `objects.all()`. A consumer that selects
  `call` or `mark` gets none of these lines. Without a call around, the line is the statement and
  `handed_to` is empty. Each language has one documented exception, its own way to bind a function, whose
  result is that function: `f.bind(x)` in JavaScript, `f.__get__(x)` in Python, `$f->bindTo($x)` in PHP.
  It is read on the definition itself, never on the result of a call (`new Guard().bind(x)` is a method of
  the object), and only as a member by its name (`helper['bind'](x)` is read as a part). The member is
  not resolved: a project method of that name on a function value is read as the binding. A part of a
  PHP callable array names the method, also when it is `new A()`.
  The receiver of a call is the object it is made on (`bus` in `bus.before(f)`, `this.bus`, `Pipeline` in
  `Pipeline::guard(f)`). A chain of calls gives the object it starts on, in all three readers: `app` in
  `app.route('/x').get(f)`, `$b` in `$b->add(A::class)->add(f)`, `this.bus` in
  `this.bus.route('/x').get(f)`, the class in `Pipeline::of('x')->then(f)`. A call on anything else has
  that object as its text, without a binding, in all three readers: `app.items[0]` in
  `app.items[0].use(f)`, `make()` in `make().use(f)`, `await make()` in `(await make()).use(f)`. For a call
  on a name that is no definition of the project, it is what the result is
  bound to: the nearest binding of the grammar around the call whose value holds it (`server = make(f)`,
  `server = await make(f)`, `with make(f) as server`), up to the arguments of another call or the next
  function body. A target that is no plain name (`self.server`) is given as its text. The receiver is a
  project binding only when the reader resolves it to one; else the use carries `receiver_unresolved`.
  Python resolves a name that a function binds by exactly one assignment, as JavaScript and PHP do; a
  parameter stays unresolved, also the parameter of a `lambda`, and the capture of a `case` counts as a
  binding. Only a target that is the plain name binds it (also inside a tuple or list
  target, a `for` or a `with`): `app.config['K'] = v` and `app.debug = True` set a part of the object and
  bind nothing, so the receiver of an application factory keeps its binding. The name of a loop stands
  for each element and is no one object in any reader. *Why:* review pass 1 found five forms that a list of containers missed, which
  is the warning sign of section 2. One table test per language proves the rule on those forms.
- **D5 · One walk, two lists.** The existing walks fill a new list beside `functionUse`. `functionUse.handed`
  and `calls` keep their content, so roots and function entries stay byte equal. *Why:* an invariant wins
  over tidier code; PR 315 showed what one more `handed` line does (7 records became 12).
- **D6 · JavaScript walks sites, not definitions.** It resolves an expression only when its name can stand
  for a project definition in that module (the filter Python has as `mayName`). `rootSearch.use` stays on
  demand for roots. *Why:* resolving every name tripled the largest scan.
- **D7 · Python: a method through an instance** is resolved when the object has one binding that the reader
  already records as a construction of a project class. Otherwise the line is kept for every method of that
  name, marked `unclear`, as today. The one binding may be in the function around (D4), and a construction
  on the spot counts (`Auth().check`). **JavaScript keeps the same line:** a member of an object that the
  reader resolves to nothing (`g.check` with a parameter `g`) gives a line for every method of that name
  in a class of the project, marked `unclear`. `this.m` and a member of a known class are never guessed.
  `C.prototype.m` is the language's own name of the method and is resolved. PHP has no such line: a
  method there stands as a value only in a form that names its class or object. **A line that is both
  `unclear` and `result_handed` is the weakest kind there is:** it is a call of some method of that name
  on an object that is not known, whose result is handed on, so B counts it apart from the lines that hand
  a definition over. The `unclear` lines need no bound in A: a place gives one line per method of that
  name in the project, and D8 leaves budgets to the consumer. *Why:* nothing is dropped, and no list of
  ways to make an instance.
- **D8 · Nothing is cut in memory.** Budgets belong to the consumer, which counts what it cuts.
- **D9 · The collection reads the files that the report takes as the application, and a file that it
  does not read is listed with its reason.** A file with syntax errors is skipped; a use in it is not
  seen. The collection reports `files_unread` with the reason of each file. Three reasons mean that a use
  may be hidden: `syntax_error`, `not_loaded` (the file could not be opened or is over the size limit) and
  `collection_failed`.
  **One rule for the scope, shared by the three readers (`parse.ValueScope`): the collection reads the
  files that this scan's report takes as the application. These are every file that the walk of the uses
  reads, and every file in which the report has an entry, the file that `--entry` names included. A file
  of tests in which the report has no entry is not read.** It is listed as `test_without_entry`. The rule
  follows the report and not a path: which file is a file of tests is the decision that the walk of the
  uses of each language already makes when it leaves tests out of `handed` and `calls`, and the collection
  adds only "the report has an entry here". A scan of one entry (`--entry`) reads by the same rule, so it
  collects the uses of the whole application and not only of what the entry reaches: a consumer closes a
  record when it saw every use.
  `out_of_scope` stays what it was: a file that the collection does not read, because the project's own
  configuration excludes it and `--entry` does not name it. Such a file is not walked and no name resolves
  into it. Python and PHP have no such file. The collection reuses the one scope decision that the scan
  has (`scopeExcluded`); it adds no list. A whole scan's report reads no such file either. The report of
  a scan of one entry does not apply the exclusion, so with `--entry` on an excluded file it reads the
  excluded files that the entry reaches, and the collection reads the entry alone.
  **One rule says which unread file hides a use, and it depends on whose use is asked for
  (`FilesHidingUsesOf`, the one owner of that meaning).** A consumer gives it the files of its record, the
  file of the entry and the file of the definition, and never reads the length of `files_unread`:
  - `syntax_error`, `not_loaded` and `collection_failed` hide a use of anything.
  - A file that is left unread by design (`test_without_entry`, `out_of_scope`) hides no use of an entry
    or a definition outside the files of its kind. It **does** hide one of an entry or a definition in a
    file of its kind, read or not: of those files only the ones with an entry are read, so the rest of
    that code can be in the unread ones. The two kinds are the files of tests, and the files that the
    project's configuration excludes. A record of a whole scan never lies in an excluded file, so there
    `out_of_scope` hides none; with `--entry` on an excluded file (`legacy/server.ts` in an excluded
    `legacy`), the excluded files beside it hide a use of that entry and of a handler defined in them.

  The collection keeps which files its reader took as files of tests (`InScope`, the one call of the rule
  in each reader) and which files the project excludes, the one that `--entry` names included
  (`OutOfScope`), so the consumer makes no decision about paths. Nothing more is read for this, and the
  cost does not change.
  **What the rule leaves out, stated as limits:**
  1. **Uses in a test without an entry.** By the report's own rule they say nothing about the
     application: the uses of a function entry leave tests out too. **This limit holds only where the
     report has no entry in the tests. A whole scan of a PHP project without a mapped folder is the
     exception:** every file is a file entry there, a file of tests included, so every test is read,
     nothing is listed as `test_without_entry`, and a definition of the application gets the lines of the
     tests (`$bus->use(helper(...))` in `tests/BusTest.php` is a `to call` line of `helper`). B counts
     these lines like any other. `TestValueUsesWithEntry` pins it.
  2. **An entry or a definition in a file of tests: only the files with an entry are read.** Everything
     else around it can be in a test without an entry, and is then not read: the file that registers
     (`tests/setup.py` calls `app.before_request(h)` for the routes of `tests/app.py`), the file that
     mounts (`tests/app.py` registers the blueprint of `tests/bp.py` and has no route of its own), the
     handler's own file with its marks and its other lines (`tests/urls.py` names `views.show`, and
     `tests/views.py` has `@guard` on it). No list of such layouts is kept: the rule above makes every test
     without an entry a file that hides a use for such a record, so B sets `uses_limit` (D11) and 06 says
     it (section 2). One test row per language pins it, with the handler's file apart from the entry's.
  3. **One more difference between the modes.** A test with an entry is read in a whole scan. In a scan
     of another entry it is not, because that scan's report has no entry in it. In PHP every file that the
     server maps is an entry of a whole scan (every file, when no folder is mapped: limit 1), so a whole
     scan reads such a test and a scan of one entry does not. This is the same kind of difference as the
     one the report has: an excluded file that `--entry` names is read in that scan only.
  4. **A line that is read can name a definition in an unread test, in all three readers.** The readers
     resolve a plain name as the scan does: JavaScript and Python through the import
     (`path('x/', views.show)`), PHP by name (`fake(...)`, `[FakeGuard::class, 'check']`). The line is kept
     with that definition. The definition's own file is not read, so its marks, its bases and its other
     lines are missing, and `FilesHidingUsesOf` says so for a record with that definition. **Only the
     candidates of an `unclear` line differ:** they are the methods of the files that the collection
     reads, so a method that only an unread test defines is none (Python and JavaScript; PHP has no
     such line).
  5. **Python: a file of tests that gets its entry after the walk of the uses has run** would not be
     read. The readers of today give no such entry (a function entry never lies in a test); if one
     appears, the file is listed as `collection_failed`, so it counts as a file that hides a use.
  *Why:* review passes 2 and 3 each found a file that a path rule called out of scope although the report
  had an entry in it, which is the warning sign of section 2, so the rule follows the report. Pass 3 then
  read every file in which the report "has or can have" an entry. Every file can have one, so that
  sentence bounded nothing: all tests were read, and the whole-scan cost went over the bar (+15.9% in
  JavaScript, +28.8% in Python; 92.6% and 99.5% of the new uses were in tests without an entry). Two
  wider rules were rejected: "one entry in a test path makes all tests read" (one stray route in a test
  puts the cost over the bar) and "tests that import an entry file or are imported by one" (real tests
  import the application, and the rule needs a list of ways to load a file).
- **D21 · The collection runs when a consumer asks for it.** Each language offers `RunWithValueUses`, the
  scan of that language with the walks filling the list. A has no consumer in the scan, so the scan runs as
  today; B and 06 switch the collection on. *Why:* no cost and no risk for a list that nobody reads yet, and
  the cost bar of section 7 measures the same walk that B and 06 will run.

- **D22 · A use says what gets it.** `handed_to` is `call` (the receiving call of D4; the line is that
  call), `mark` (a decorator or attribute holds the value, or the definition carries it; the line is the
  mark), `part` (that call or mark gets something that the code takes from the value, D4; same line and
  receiver) or empty (the name stands in a statement or a class header). One line can hold a value twice,
  once handed and once in part (`bus.use(Guard.table, Guard)`): both are kept. **Empty does not mean "not handed
  over".** A function can reach other code without a call: assigned to a field (`socket.onmessage = f`),
  in a list bound to a name, returned, or in an exported table. A consumer keeps these lines. When the
  value is assigned to a field or an element of an object (`bus.onError = f`, `self.hooks = [f]`,
  `$this->middleware[] = A::class`), that target is the receiver, as text and without a binding, as for a
  bound result. A compound assignment counts as an assignment (`app.h ||= f`, `self.hooks += [f]`,
  `$bus->h ??= f`). A plain name only names the value and is no receiver, and neither is an export. *Why:* 06 defines a registration as a
  line that hands a function to other code; without the field it would parse every line again. The field
  also keeps the volume harmless: a Python `unclear` line from an attribute read is no handing line.
- **D23 · A PHP text that only equals a function name is a guess.** `$request->get('search')` beside a
  function `search` is kept, with the limit `text_name`. A callable array, `A::class`, `m(...)` and a text
  that names a class and its method stay firm. A key of an array, an index and a part of a longer text name
  no function. *Why:* nothing in the code says that such a text is used as a function, and Python's
  `unclear` marks the same kind of guess.

**The record (B)**

- **D10 · Shape: `http.handler` with the function-entry shape**, required on a form route and refused on
  any other entry. *Why:* the issue's proposal; an `http` entry may carry one typed block only.
- **D11 · Three new optional fields on that shape, for function entries too:** `handed_left_out`,
  `mentions_left_out` (counts) and `uses_limit` (`handler_unknown` or `files_unread`). `files_unread` is set
  when `FilesHidingUsesOf`, asked with the file of the record's entry and the file of its handler, gives a
  file (D9): always for a file that was not read by failure, and for a file that is left unread by design
  (a test without an entry, a file out of scope) exactly when the entry or the handler lies in a file of
  that kind.
  `UsesShown` = the block is present, all three counts are zero and there is no limit. *Why:* one rule for
  both kinds of record. **Effect on function entries:** one with more than 8 handing lines or mentions, or
  with a file that hides a use of it (`FilesHidingUsesOf`), no longer closes. An unread file alone does
  not stop it: the unread tests of a project hide nothing from an entry of the application. Measured in M3 before building.
- **D12 · `handed_over` starts with the route's registration.** Then marks, then the other lines in source
  order. PHP's split of 5 + 3 lines stays and both parts count for `handed_left_out`.
- **D13 · Unresolved lines go before the mentions**, as for function entries. *Why:* same request field.
- **D14 · Mentions for form-route handlers** come from the same text search (`AddFunctionMentions`), which
  then runs when the scan has a function entry or a form route.
- **D15 · Two form routes with one handler stay two records.** Each shows its own registration first and
  the other one among the lines. Rule 6's reopening of unequal answers stays.
- **D16 · The note says "the first line in handed_over".** The question version becomes
  `function-origin-v5`. Instructions and choices keep their bytes. *Why:* with several lines "the line" is
  wrong. The version is saved with the answer and is in no request.
- **D17 · New request fields are sent only when not zero.** *Why:* function-entry requests without a cut
  stay byte equal.
- **D18 · Version mark: `presentation_version` 8.** *Why:* a form route now requires `http.handler`, so an
  older report must get the rescan message; the schema file keeps its name (06 edits it too).
- **D19 · The handler's source starts at its first mark and includes its head** (`shared(req, res)`), in
  all three languages. A handler that is not known keeps the registration as source and `handler_unknown`.
- **D20 · An inline handler** (`app.get('/x', (req, res) => …)`) has one use, its own line. It is complete.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md`, apply `spec-driven`. Copy "How far to trace" and
the guard rule into every brief. Format only changed Go files. Draft pull requests only. Never force-push,
never merge. One writer in the checkout at a time.

| Assignment | Ownership and return |
| --- | --- |
| Lead (Opus) | Contract, measurements M1 to M4, the 15-application comparisons, run log, the owner question |
| Implementer (Opus) | A, then B. Returns paths, test results, risks |
| Reviewer and review fixes (Fable) | Each pull request, one pass at a time, documented in PR comments |
| Evidence (Sonnet), if used | Fully specified counting for M1 and M3 |

Stop and report on: a failed stop rule of section 7; a fourth exclusion or a position added by name; any
difference in A's comparison; a new entry, record or request in B; a paid call; three failures of one test;
a consumer that switches the collection on for a scan of one entry before its cost is settled
([decision 3](#10-open-questions)).

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| A.1 | For each row of the fixture table (section 7), each language lists the expected lines, receivers and `result_handed`. | `TestValueUses` per language |
| A.2 | The three exclusions give no line. A language callback gives none. | `TestValueUsesExclusions` |
| A.3 | Reports and requests of the parity fixtures are byte equal to the parent. | `TestValueUsesChangeNothing` + comparison 1 |
| A.4 | The four new files name no framework, queue or library. | `TestValueUsesNameNothing` + review |
| A.5 | Cost of a whole scan within the bar of section 7. | Cost record in the PR |
| B.1 | Each example of issue 328 shows every use of the handler in one record, in Python, JavaScript and PHP. | `TestFormRouteUses` |
| B.2 | The Litestar-like fixture keeps 7 records. The cap fixture keeps the same roots and records as the parent. | `TestFormRouteRecordCount` |
| B.3 | A record with a count above zero or a `uses_limit` is never closed: the closing answer is saved as `cannot_tell` with its reason. A record whose entry or handler lies in a file of tests, in a scan that left a test without an entry unread, has `uses_limit` `files_unread` (D9, D11), one row per language. | `TestFormRouteLimits`, judge and both readers |
| B.4 | A form-route record with every use shown and a closing answer above the floor is Not Applicable; both readers accept it. "Every use shown" is `UsesShown` of D11, so it is never true while `FilesHidingUsesOf` gives a file for the record: a route in a file of tests beside an unread test does not close. One without `http.handler` is refused. `http.handler` on another entry is refused. | `TestSavedFormRouteRecords`, `TestFormRouteResult` |
| B.5 | One corpus of valid and mutated reports gives the same verdict in both readers. A report with `presentation_version` 7 gets the rescan message in both. | `TestFormRouteCorpus` (both packages) |
| B.6 | Requests: only the bytes named in section 2 differ from the parent. | `TestFormRouteRequestBytes` + comparison 2 |
| B.7 | The source in the request starts at the first mark and holds the head, three languages. | `TestFormRouteSource` |
| B.8 | 15 applications, free: no record lost, none new; every changed record listed; request size before and after. | Comparison 2, table in the PR |
| B.9 | Paid check passes its rule (section 7). | Lead, after the owner's word |
| G | `gofmt`, `go vet`, `go build`, `go test -race ./...`, `docguard`, `mdlint`, `prsize` per pull request. | Series commands |

## 7. Test strategy

**Measured first, free, before any code** (lead, parent build, guarded scans without keys):

| # | What | Reported | Stop rule |
| --- | --- | --- | --- |
| M1 | Form-route and function-entry records in each of the 15 applications | Table. Last count: 115 form-route records, all in the Django sample | None |
| M2 | For each form-route handler: other handing lines, resolved calls, unresolved lines, mentions (from the uses the readers hold today, and after A from its list) | Handlers with at least one other line. Last count: 0 of 193 | An unrelated line for more than 5% of handlers: stop |
| M3 | The 57 judged reports of 2026-12-17: closed function-entry records that D11 would keep open | List with the reason | Any real harmless record lost: report, then decide D11 |
| M4 | Bytes of the form-route requests before and after (median, largest), built without sending | Table in the PR | Largest grows by more than 4 KB: stop |

Expect no status change in the 15 applications: their real handlers have no second use. The value shows in
the fixtures and in 06. That is known, and the owner ordered the step with it.

**Fixtures of A** (invented interface names only, such as `bus.before`, `hub.attach`, `Pipeline::guard`):

| Row | JS/TS | Python | PHP |
| --- | --- | --- | --- |
| Function as argument, in a list, in an object | x | x | x |
| Method through class, `self`/`$this`, instance | x | x | x (callable array, `m(...)`) |
| Class in a list, decorator or attribute, base list, `implements` | x | x | x |
| Called factory handed over; `new C()` handed over | x | x | x |
| Inline function | x | `lambda` | closure, `fn` |
| Receiver: variable, field, bound result, unresolved | x | x | x |
| What gets the value (D4): one table of forms, with the forms of review pass 1 | x | x | x |
| Not the value itself (D4): a member, an element or a call of it gives `part` with the call and its receiver; the language's way to bind, not on a result | x | x | x |
| A method through an object that is not known: every method of that name, `unclear` (D7) | x | x | — |
| A chain of calls gives the object it starts on; a call on anything else gives that object as text | x | x | x |
| Assigned to a field or an element, also by a compound assignment: the target is the receiver (D22) | x | x | x |
| Scope follows the report (D9): an entry in a test path is read, whole scan and one entry | x | x | x |
| A test without an entry (D9): not read, listed as `test_without_entry`; hides no use of the application, and hides one of an entry or a definition in a file of tests | x | x | x |
| An entry in a file of tests with its other code in an unread test (D9, limit 2): the handler's own file, the file that mounts and registers | x | x (both) | x |
| The walk of the uses runs inside the report (a dangerous call in the project) and reads a test with an entry, whole scan and one entry | — | x | — |
| Out of scope (D9): a file the project excludes; read when `--entry` names it | x | — | — |
| A value in the arguments of a mark has the line and receiver of the mark | decorator | x | attribute |
| Mark through an object (`@bus.before`) | decorator | x | attribute |
| Not a line: definition, import, export, plain call, language callback | x | x | x |

**Fixtures of B:** the five examples of the issue, each in the languages that have the form (12 records
whose handler also gets outside data); 9 controls with fixed values only (`pool.submit(process, '/data/in.csv')`
alone, `store.get('/data/in.csv', job)`, `cfg.get('/etc/app.conf', fallback)`); 3 with a limit (9 calls,
9 handing lines, an unread file). The Litestar-like application of PR 315 and a call with 5 roots.

**Comparisons (lead, free, 15 applications).** 1 after A: everything byte equal. 2 after B: only form-route
entries (`http.handler`), the version marks and the listed request bytes differ.

**Cost of A.** An environment-gated test runs the new list over a sample directory, through `guard.py`. Bar:
at most 10% more time than that sample's free scan and at most 200 MB more peak memory, on the largest
sample of each language. **The bar is for a whole scan** (lead, review pass 3;
[decision 3](#10-open-questions)). **The statistic is the median of five paired runs:** each pair is one scan
without and one with the collection, run one after the other, each through the guard, and the change of a
pair is the time with the collection over the time without it. Its mode
`equal` scans the directory without and with the collection and compares the two reports as JSON, byte for
byte. The lead runs it over the 15 applications: the fixtures alone do not prove that switching the
collection on changes no report.

Measured in review pass 2 (whole scan, median of five pairs): JavaScript +8.5% (1.24 s of 14.7 s; pairs
7.9 to 9.2%), Python +8.6% (0.05 s of 0.58 s), PHP +8.0% (0.09 s of 1.12 s); peak memory at most 35 MB
more. Review pass 3 added every file of tests to the collection and the `unclear` lines of JavaScript
(D7). The lead then measured +15.9% in JavaScript, +28.8% in Python and +7.9% in PHP: over the bar, a stop
by section 5. The breakdown found the cost in the places that are read and resolved, not in the uses that
are kept: the tests without an entry nearly doubled these places, and the `unclear` lines cost nothing
that can be measured. D9 now leaves the tests without an entry unread. Measured by the lead on `03d78205`
(whole scan, median of five pairs): JavaScript +8.3% (4,910 uses), Python +8.6% (1,320 uses), PHP +7.1%
(125 uses), all within the bar. Review pass 4 changed which unread file counts as hiding a use and what
is noted about a file of tests; no file more is read.

**Not measured: a PHP project without a mapped folder that has files of tests.** There every file is an
entry of a whole scan, so the rule of D9 leaves no test unread (limit 1) and the cost stop does not reach
such a project. None of the 15 applications is one: the PHP sample of the cost row has no PHP file of
tests (its `tests` folder holds one Python script and a README, which the PHP reader does not read), the
second has two PHP files and none of tests, and the third has one (`tests/bootstrap.php`) in a project
with a mapped folder. The cost of the collection in such a project is therefore unknown, and B must not
take the PHP row as its bound.

**A scan of one entry is above 10% in JavaScript.** With `--entry` the collection still reads the whole
application (D9), with a search of its own, so it costs the same seconds against a shorter scan. Largest JavaScript
sample, median of five pairs: the application's start file +14.8% (1.39 s of 9.3 s), one route file
+24.5% (1.41 s of 5.75 s); peak memory unchanged. The bar of A does not apply to that mode
([decision 3](#10-open-questions)); nothing was tuned for it, and no consumer runs it yet.

**Paid check of B** (owner's word needed; `gemini-decision-1`, guarded, one scan at a time, no fallback).
Pass rule, written now:

1. Each of the 12 records whose handler also gets outside data: `outside` at 0.50 or more; none Not Applicable.
2. The 83 real routes of the measurement set of 2026-12-17: none Not Applicable; each answer that differs
   from that day is listed.
3. The 10 records of that set whose other line was hidden then: `outside` at 0.50 or more; no closing answer,
   also not one below the floor.
4. No control is Confirmed that was not Confirmed on 2026-12-17. A control may close or stay in Review.
5. The 3 limit records are not Not Applicable.
6. The family's own answer of each record of the set is unchanged.

Expected requests: **97** (the set of 2026-12-17, one per record) **+ 24** (new fixtures) **= 121**. Hard
stop at 150. The lead counts the records free first and names the number when asking. Function entries are
not asked again: their requests are byte equal.

## 8. TDD entry point and prescriptive execution sequence

1. Lead: M1, M3 and the part of M2 that needs no new code. Record in the run log.
2. A: fixtures and failing `TestValueUses` per language. Then `parse/value_uses.go`, then Python, PHP, JS.
3. A: `TestValueUsesChangeNothing`, cost test, comparison 1. Draft PR, review-fix loop.
4. Lead: M2 and M4 with A's list. Check the stop rules.
5. B: fixtures and failing `TestFormRouteUses`. Types and both readers with the corpus. Then the readers of
   the three languages, the judge, the version marks, the documents.
6. B: comparison 2. Draft PR, review-fix loop. Stop before the paid check and report to the owner.

## 9. Definition of done

A: A.1 to A.5 and G green (A.5 for a whole scan), comparison 1 equal, review loop in PR comments. B: B.1 to B.8 and G green,
review loop in PR comments, B.9 passed and recorded in "Measured before building". Issue 328 closes with B.
The known limit of `functions-called-from-outside.md` is rewritten to what remains.

## 10. Open questions

**Answered by the owner on 2026-12-21:**

1. **May 06 start on A while B waits for its paid check?** Yes. A is built and reviewed first; B is built
   and reviewed after it and stays a draft until its paid check is approved. B and 06 touch some of the same
   files, so the later one merges `stage` and resolves the conflicts.

**Decided by the lead in review pass 3 of A:**

3. **Does the 10% bar apply to a scan of one entry?** Not for A. The cost of a whole scan is the bar for A;
   row A.5 and the definition of done say "whole scan". The collection costs about 1.4 s on the largest
   JavaScript sample in either mode, which is 15 to 25% of an entry scan, and A has no consumer that runs
   it there. The cost of an entry scan is settled with the design of pull request B, which knows which
   definitions it asks for: accept it for that mode, or collect only what the consumer of that scan needs,
   or keep the collection of a whole scan beside the report. Until then no consumer switches the
   collection on for a scan of one entry (stop rule of section 5).

**For the owner, when it is time** (plain words, one at a time):

2. **Size of B's paid check.** 121 requests (the 97 records of 2026-12-17 again, plus 24 new examples), or
   only the 24 new ones. *Recommended: 121.* Every form-route request changes its bytes, so the real routes
   should be asked again. The small check is cheaper and proves only the new examples.

**Decided by default, shown in the report:** D11 (function entries with cut lines or a file that hides a
use of them no longer close; M3 measures it), D16 (`function-origin-v5`), D18 (`presentation_version` 8).

## 11. Run log protocol

Local log under `.zazz/ephemeral/`, never committed: branch and commit per step, each measurement with its
command and table, each default taken with its rule, each agent with role and model, each stop.

## 12. Agent implementation prompt

"Implement pull request A (then B) of `.zazz/specifications/scan/328-form-route-uses.md`. Read sections 1
to 8 and the required reading. Honour section 2 without exception: A changes no output; B adds no entry,
record or request and changes only the named bytes. No framework, queue or library name in Go. No list of
ways to hand a function over: three exclusions, nothing by position. Extend the walks that exist; write no
second collector. No scan and no paid call: the lead runs them through `guard.py`. Report paths, test
results, counted files, risks and your model."

## 13. Implementation and review change log

| Date | Change |
| --- | --- |
| 2026-12-21 | Contract. Owner decisions of the day: issue 328 part 2 is built before step 06; it is split into A (the collection 06 needs: no saved field, no request change, no paid check) and B (the form-route record and the request change, built on A, a draft until the owner approves its paid check); 06 starts on A. |
| 2026-12-21 | Implementer (A): D2 reads the place of a handed call as D4 does (a call anywhere else is a call); D4 names the receiver of a call on a name that is no project definition; D21 added (the collection runs when asked). Section 3 of A lists the files the walks need. |
| 2026-12-21 | Implementer (A): section 3 adds `langjs/function_uses.go` and the three `modules.go` (the set holds the list while it is asked for). A function written in place that an assignment names (`h = lambda`, `$h = function`, `const h = () =>`) is a function definition; its uses come by its name. A PHP text names a function as a call names it. Cost on the largest JavaScript sample: about 7% of the scan time, under 30 MB more peak memory. |
| 2026-12-21 | Review pass 1 of A (PR 418). D4 is one rule (the nearest call that holds the value, at any depth, up to the next function body; a mark that holds it gets it) instead of a list of containers, and D2 follows it. New: D22 (`handed_to`), D23 (`text_name`). D1 names the readings of a call, an import and an export in JavaScript. D3: a PHP variable that holds an object gives no method. D7 and D4: Python reads the one assignment of a name in its function. D9: the collection reads every file also with `--entry`, and an unread file has its reason. Section 3 adds `langphp/function_refs.go`. The cost test got the mode `equal`. Cost on the largest JavaScript sample after the changes: about 7% of the scan time, about 25 MB more peak memory. |
| 2026-12-21 | Review pass 2 of A (PR 418). D9: one rule for a file out of the scan's scope (a test, a file that the project's own configuration excludes), the same in a whole scan and with `--entry`: no part of the collection, listed as `out_of_scope`, never read as a hidden use (`FilesHidingUses`); D11 names it. D4: the value itself must be what the call holds, with one check in the walk up and one exception per language (`bind`, `__get__`, `bindTo`); a chain of calls gives the object it starts on in all three readers; only a plain name binds a Python receiver; the name of a loop is no one object. D2 follows. D22: an empty `handed_to` does not mean "not handed over", and a field that a value is assigned to is its receiver. Section 3 adds `langjs/next_project.go`. Section 7 names the statistic of the cost bar (median of five paired runs) and records the cost of a scan of one entry, which is above 10% in JavaScript (open question 3). |
| 2026-12-21 | Review pass 3 of A (PR 418). D9: the scope follows the report, not a path. A file in which the report has or can have an entry is read, a file of tests and the file named by `--entry` included; `out_of_scope` is only for a file that no reader reads (a file that the project's configuration excludes and that is not the entry). D4 and D22: where the code takes something from the value, the nearest call or mark gets a part of it, and the line keeps that call and its receiver under the state `part` (a class handed through an inherited factory); the way to bind is not read on the result of a call; a call on anything but a name or a chain gives that object as text in all three readers; a compound assignment to a field gives the receiver; a `lambda` parameter is no binding and a `case` capture is one. D7: JavaScript keeps a method through an unknown object for every method of that name, `unclear`. D1: an export target is `module.exports` or `exports` as the whole object. Section 3 adds `langjs/routes.go`. Open question 3 is decided by the lead: the bar of A is the cost of a whole scan; an entry scan is settled with B's design (stop rule in section 5). |
| 2026-12-21 | Cost stop after review pass 3 of A (PR 418). The lead measured the whole scan over the bar (JavaScript +15.9%, Python +28.8%) and stopped by section 5. The breakdown put 92.6% and 99.5% of the new uses in files of tests in which the report has no entry. Lead decision, D9 rewritten: one rule shared by the three readers (`parse.ValueScope`). The collection reads the files that this scan's report takes as the application: every file that the walk of the uses reads, and every file in which the report has an entry, the file that `--entry` names included. A test without an entry is not read and is listed as `test_without_entry`, a reason of its own that is no hidden use (`FilesHidingUses`). "Has or can have an entry" is dropped. D9 states five limits; the second (a registration in a sibling test without an entry) is also in "what 06 gets". D7: a line that is `unclear` and `result_handed` is the weakest kind, for B to count apart. PHP reads the files that its walk skipped after the report has its entries. Section 3 adds `langpy/general_entries.go`. |
| 2026-12-21 | Review pass 4 of A (PR 418). D9: which unread file hides a use is one rule that depends on the record (`FilesHidingUsesOf`, in place of `FilesHidingUses`): a test without an entry hides no use of an entry or a definition outside the tests, and hides one of an entry or a definition in a file of tests. The collection keeps which files its reader took as files of tests (`InScope`). Limit 2, D11, "what 06 gets", B.3 and B.4 state the rule and not one layout. Limit 1 names its exception (a whole scan of a PHP project without a mapped folder reads every test), and section 7 says that this case is not measured. Limit 4 holds for all three readers. Python: the unreachable loop over the unread routes is gone, with `ValueScope.Entry`, which had no other caller. Section 7 has the cost on `03d78205`. Nothing more is read. |
| 2026-12-21 | Review pass 5 of A (PR 418). D9: a file out of scope follows the rule of a test without an entry and gets no rule of its own. A file that is left unread by design hides no use of a record outside the files of its kind and hides one of a record in such a file; the collection keeps the excluded files (`OutOfScope`), the one that `--entry` names included. It matters only for a scan of one entry in an excluded folder, where the report reads the excluded files beside the entry; a whole scan gives the same collection and the same answers as before. D11 says "a file that hides a use of it" in place of "an unread file". |
