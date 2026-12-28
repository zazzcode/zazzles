# 772 · A check counts for a value when it reads a place that holds the value

Contract for the first part of [issue 772](https://github.com/zazzcode/zazzles/issues/772): a record
carries a check that never saw its value. It replaces
`.zazz/specifications/scan/772-check-scope.md` (unmerged, pull request 853), which was stopped after
three attempts. The owner asked for this contract on 2026-12-27 and agreed to its decisions 1 to 3
the same day. The rule was tried outside the repository and is not built. **It is not to be built
as it is written here:** two reviews of this text found seven forms in which the rule as tried
takes a true check away ([what the review found](#what-the-review-of-this-text-found)).

[Capability](#capability) · [Required reading](#required-reading) ·
[What the first approach showed](#what-the-first-approach-showed) · [The rule](#the-rule) ·
[What the review of this text found](#what-the-review-of-this-text-found) ·
[What a reader supplies](#what-a-reader-supplies) · [The five questions](#the-five-questions) ·
[Invariants](#invariants) · [Decisions](#decisions) · [Scope and slices](#scope-and-slices) ·
[Acceptance](#acceptance) · [Tests](#tests) · [Order of the work](#order-of-the-work) ·
[Stop conditions](#stop-conditions) · [Done](#done) · [Open questions](#open-questions) ·
[Run log and prompt](#run-log-and-prompt) · [History](#history)

## Capability

A source-to-operand path is `guarded` when a check on its way read the value. Today the scanner
decides that by comparing the text of the condition with every name the value had in any function.
After this work it decides it by **where the checked variable got its value**: a check counts when
it reads a place that holds the path's value, and it is taken from a path only when the scanner
can see that the place holds something else. Where it cannot see that, the answer stays as it is
today.

## Required reading

- [Design principles](../../standards/design-principles.md), all four, and the five questions.
- [Bug fixes](../../standards/bug-fixes.md): reader comparison, attempts, issue checkpoints.
- [Testing](../../standards/testing.md#evidence-for-readers-and-shared-decisions) and
  [existing tests](../../standards/testing.md#protect-existing-tests-during-a-repair).
- [Scan design](../../standards/scan-design.md#one-rule-for-every-language) and
  [tracing](../../standards/tracing.md).
- [Command injection analysis](../../../docs/scan/analysis/command-injection.md), the paragraph on
  guards under "Facets and outcomes".
- The stopped contract `.zazz/specifications/scan/772-check-scope.md` (unmerged, pull request 853):
  its history, and the comments of the three review passes on that pull request.
- Code: `FinishOperandPaths` and `CommandDepNames` in `scan/internal/parse/command_completeness.go`;
  `CommandGuardScan` in `scan/internal/parse/command_guards.go`; `GuardLang` and `commonGuardSites`
  in `scan/internal/parse/guard_climb.go`; `Bindings` in `scan/internal/parse/bindings.go`.

## What the first approach showed

The first approach tied each recorded name of a path to the function that binds it. It repaired the
false controls, and no path became `guarded` in 399 small programs and fifteen sample applications.
But each of three reviews found a **true** check that it took away:

| Pass | True check that was lost | Why |
|---|---|---|
| 1 | A field of an object, checked in the method of the operation; a request input that the called function reads again | A field and a request input are no variables of one function |
| 2 | The same with white space before the member | The rule read "variable or not" from the text of a name |
| 3 | A JavaScript or TypeScript helper that checks its own parameter; a check that two callers share | The JavaScript reader records no name for a parameter; a shared check is stored at the first caller |

**The assumption that failed:** "the path has no recorded name here, so the check tested another
value". The recorded names were never complete, and each gap cost a true check. Two things
follow for this contract:

1. A check is taken from a path only on what the scanner can **see**, never on what a record lacks.
2. A place is identified by where it was bound in the source, not by the text of a name.

## The rule

The wording below is the rule as phase 0 tried it. It keeps the idea of the first draft and is
more exact about names ([history](#history)). The rows for a local and for a parameter, and line 3
on members, do not keep the promise "only on what the scanner can see":
[what the review found](#what-the-review-of-this-text-found) says where.

The text of a condition is compared with the names of the path, as today. What changes is which
names count:

1. **A name that the path has where the check stands counts.** That is a variable or an expression
   that the path binds or reads in the function that holds the check, or in a function around it,
   and a name that is computed from one of them there (as `clean = cmd.strip()` is today). A
   parameter that the path enters through is such a name, also in JavaScript and TypeScript.
2. **A name that the path has only in another function counts as today, unless the scanner can see
   that it stands for another value in the function of the check:**

   | In the function of the check, the name is | It is another value when |
   |---|---|
   | A local with a visible value: each binding that the check can see is a declaration or an assignment there, with its right side | every right side reads only things that the rule takes for another value. A right side that reads a name of line 1, an expression of the path or the source of the path again holds the path, and the name counts. The rule takes three things for another value: a name from outside the function (`request`, a helper that is called), another such local, and a parameter of the next row. Example: `row = request.form` for a path from `request.args` |
   | A parameter | the record says how the path came to be in that function without it (the source is read there, or the path enters there through another parameter), or the record is [complete](#a-complete-record) and the path never passes that function |
   | Anything else: a name from outside, the receiver, a variable with a write that the scanner does not read | never: it counts as today |

3. **A member or element** (`row["prog"]`, `o.tool`, `self.tool`, `req.query.x`) follows its root
   only when the root is a local with a visible value: `row = request.form` makes `row["prog"]`
   another value than a path from `request.args`. A member of a parameter, of the receiver or of a
   name from outside is compared as today.
4. **A check that several callers share** is kept once for each caller, so that a path is judged
   with the copy at its own call site.
5. **A check that counts for no path** stays in the context and in the evidence `guard`, and is no
   control of the record (as in the first approach).

"As today" means the comparison of `stage` at `2606ce8b9`: the text of the condition against the
names of the path from every function.

### A complete record

Whether a path "never enters a function" can only be read from a record that lists every function
the value passed. The scanner tests that on the record itself, the same way for every language:
each entry of the path into a function is a recorded binding of a parameter, and directly before
it the path has a recorded read in the calling function. A path that fails this test is not
complete, and the second half of the parameter row does not apply to it. Today the Python and PHP
readers record a read before an entry when the argument is a variable, and none when the argument
is written at the call ([counts](#open-questions)). The JavaScript reader records the entry without
a read, and nothing for the parameter of a callback. So a JavaScript or TypeScript path with a
recorded entry is not complete. That costs nothing against today, and it is a property of the
record, not of the language name. A path with no recorded entry passes this test with nothing
tested; that is one of the [defects](#what-the-review-of-this-text-found).

### What this does to the known forms

Measured in [phase 0](#phase-0-result), in every reader that the row names. "Lost in pass 1" and the
like name the review pass of pull request 853 that found the form.

| Form | Today | Phase 0 |
|---|---|---|
| `cmd = w; if cmd not in ALLOWED: return; run(z)`, and `run` has a parameter or local `cmd` (Python, JavaScript, TypeScript, PHP) | `guarded`, false | `raw` |
| The same with a derived name in another function | `guarded`, false | `raw` |
| `listed(w); run(z)`, where `listed` checks its parameter (Python) | `guarded`, false | `raw` |
| `row = request.form; if row["prog"] not in OK: return; launch(request.args)` (every reader) | `guarded`, false | `raw` |
| A field of the object, checked in the method of the operation (lost in pass 1) | `guarded` | `guarded` |
| A request input checked in the caller and read again in the called function (lost in pass 1) | `guarded` | `guarded` |
| The same two with white space before the member (lost in pass 2) | `guarded` | `guarded` |
| A JavaScript or TypeScript helper that checks its own parameter, caller's variable of the same name (lost in pass 3) | `guarded` | `guarded` |
| The same with another name in the caller ([issue 851](https://github.com/zazzcode/zazzles/issues/851)) | `raw`, a true check is not shown | `guarded` |
| Two callers that each make the same check (lost in pass 3) | `guarded` | `guarded` |
| A helper that raises, with the operation in another function: `check(w); run(w)` (Python) | `guarded` only with equal parameter names | `raw`: the cost the owner approved on 2026-12-27 |
| The handler checks a variable from `const { tool } = req.query`, and the helper reads `req.query.tool` again into `tool` | `guarded` | `guarded`: the scanner does not read a destructuring, so the name counts as today |
| The same variable gets another input after the check; a function entered with and without its check (Python) | `guarded`, false | `guarded`, false: needs the value, not the variable ([out of scope](#scope-and-slices)) |
| A check of another field of the same object (`self.other` for a path of `self.tool`) | `guarded`, false | `guarded`, false: compared as today |

## What the review of this text found

Two reviews of this contract (2026-12-28, after phase 0) read the rule against the code and wrote
forms that the 499 programs of the trial did not hold. Run on `stage` at `2606ce8b9` and on the
trial build, seven of them lose a true check:

| Program | `stage` | Trial | What the rule as tried took for another value |
|---|---|---|---|
| Python. The handler does `tool = current()`, checks `tool` and calls `launch()`. `launch` does `tool = current()` again and runs it. `current()` returns the request input | `guarded` | `raw` | A helper that is called: a name from outside |
| Python. `a = <input>; run(a, a)`, and `run(a, b)` checks `a` and runs `b` | `guarded` | `raw` | A parameter that the path did not come through |
| Python. `cmd = "ls"`, then `with Ctx() as cmd:` gives `cmd` the input, then the check; the called function reads the input again | `guarded` | `raw` | A local whose later write the adapter does not list |
| Python. `cmd = "ls"`, then a called function sets the global `cmd` to the input, then the check | `guarded` | `raw` | A local whose later write is in another function |
| JavaScript. `const o = {}; o.tool = req.query.tool;`, a check of `o.tool`, then a called function does the same and runs `o.tool` | `guarded` | `raw` | A container that is filled after its declaration: its visible value is `{}` |
| Python. `row = {}; row.update(request.args)`, a check of `row["prog"]`, then a called function reads the input again | `guarded` | `raw` | The same, filled by a method call |
| Python. The handler checks `tool = request.values["tool"]`, and the called function runs `request.args["tool"]` | `guarded` | `raw` | Another expression for the same input |

Two more points:

- **A complete record** (from the text; no program shows it). The test looks only at recorded
  entries. A path with no recorded entry, such as a JavaScript path that enters a function only
  through a callback, counts as complete.
- **The raising helper** (`check(w); run(w)`), shown by four folders of phase 0. The parameter of
  `check` holds the same value, and the rule takes the check away because the path never passes
  `check`. That is a true check lost, at a cost that the owner approved
  ([decision 6](#decisions)). Here every fact of the reader is right and the answer is wrong.

**One cause.** Each of these lines reads "it looks different" or "nothing of the path is visible
here" as "it is another value". That is the error of the first approach in a smaller place.

### No corrected rule is written here

After the first review this section stated three lines for a corrected rule. The second review
found two forms that those lines get wrong (the filled container and the two expressions for one
input, above). So this contract states **no rule to build.** A rule is written, reviewed as text
against the code, and tried, in that order, in the [steps before slice 1](#order-of-the-work).

What the trial and the reviews have shown is this:

| Not evidence that the checked name holds another value | Shown by |
|---|---|
| Its right side is a call that the scanner did not follow, or a name from outside the function | row 1 |
| The path did not come into the function through this parameter | row 2, the raising helper |
| It has a visible first value, and a later write in a form that the reader does not list, or in another function | rows 3 and 4 |
| It is a container with a visible first value. A member write, a method call or a call that receives it can fill it | rows 5 and 6 |
| Its right side reads an input through another expression than the path does | row 7 |

A rule to build has to hold at least this, and this is not known to be enough:

1. A check is taken from a path only when the **whole value** of the checked name is known and is
   another value. Everything else counts as today.
2. A name is known only when every occurrence of it in its function is a declaration or an
   assignment whose right side is read, the condition itself, or a read that can neither change
   the value nor pass it on. Any other occurrence makes it unknown, and so does a binding outside
   the function (`global`, `nonlocal`, a name of the file). `parse.Bindings` fails toward
   "unknown" for a name that is bound again. It does not do so for a change of the content: it
   takes a name inside a member, an element or an argument as a plain read.
3. Whether two reads of an input can be the same value is a fact that a reader has to state. Two
   different expressions are no such fact.
4. The recorded source of a path depends on the reader and on the form of the read. Scans on
   `stage` show:

   | Read | Recorded source | Recorded step for the key |
   |---|---|---|
   | Python `request.args["tool"]`, `request.args.get("tool")` | `request.args` | the keyed expression, then the bare key |
   | JavaScript `const tool = req.query.tool` | `req.query.tool` | none |
   | JavaScript `const { tool } = req.query` | `req.query` | the bare key |
   | PHP `$_POST['x']` | `$_POST['x']` | none |
   | PHP `$row = $_POST; … $row['x']` | `$_POST` | the keyed expression, then the bare key |

   A rule that compares "the source" needs one meaning for every reader and every form.

The parameter row and the test for a complete record are parts of the rule as tried. Whether a
rule to build has a parameter row at all is open. The simplest version, which judges only locals
whose whole value is known, is tried first ([question 4](#the-five-questions)).

## What a reader supplies

The decision is in `scan/internal/parse`. A reader supplies facts about its grammar and nothing
about a check:

| Fact | Meaning, the same for every language | State |
|---|---|---|
| The callables of a file | which function holds a place | built in pull request 853 for Python, JavaScript and TypeScript, PHP (`CallableIndex`); carried over |
| The bindings of a name with their right sides, and its other writes | the declarations and assignments that give a plain name a value, and every other write to it | **Not supplied with this meaning today.** The trial used `GuardLang.Binding` and `GuardLang.Writes`, which `Derive` and the test for a reassignment use for Python and for JavaScript and TypeScript, and wrote such an adapter for PHP (about 30 lines). They list some forms only. Python: `Binding` reads an assignment to a plain name; `Writes` adds an augmented assignment, `for` and `:=`; `with … as`, `except … as`, `import` and a `case` capture are in neither. JavaScript and TypeScript: `Binding` reads a declarator with a plain name; `Writes` adds an assignment, without its right side; a destructuring declaration and `for (x of …)` are in neither. A write in another function is in neither. A rule that takes a check away needs a fact that fails toward "unknown" ([line 2 of the minimum](#no-corrected-rule-is-written-here)) |
| The parameters of a callable | the names that a callable receives | a small function for each reader |
| The places of a path | where the path binds, reads and enters, each with its span | the transfers of today. The source does not have one meaning yet: it is the container in some forms and the keyed read in others ([the table in point 4 of the minimum](#no-corrected-rule-is-written-here)) |
| Whether two reads of an input can be the same value | for two expressions that read request input: they cannot hold the same value (two different constant keys of one container, for example), or that is not known | **Not supplied today.** [Point 3 of the minimum](#no-corrected-rule-is-written-here) needs it. Every false form of [acceptance 1](#acceptance) compares two request inputs, so without this fact a rule that holds the minimum repairs none of them |

Java reads no condition ([issue 814](https://github.com/zazzcode/zazzles/issues/814)) and supplies
nothing here.

**Language-specific conditionals.** One exists and is not settled. `CommandDepNames` has
`strings.HasSuffix(d.Source.Span.File, ".py")` and uses it for two decisions:

1. **Whether the source text is a name of the path.** For a Python file it is not; for every other
   file it is.
2. **How the text of a field step is read.** For a Python file the whole text counts, and only
   when it holds `(` or `[`, so the keyed expression counts and the bare key does not. For every
   other file the first identifier of the text counts.

The comparison "as today" uses both. The trial copied both into the code that sorts the names of a
path into variables and expressions. So shared code would hold the test on a file name in two
places, and neither has a justification here.

The two decisions are different facts. The first asks whether the source text names the value or
a container of it. The second asks what the text of a field step is: an expression, a name that
the step binds, or a bare key. Neither follows the language: JavaScript records the container
`req.query` with the bare key `tool` for `const { tool } = req.query`, and that key is the
variable the check reads. Three builds of `CommandDepNames`, each scanned on that program with a
check of `tool`, show which decision the check depends on:

| Build | The path |
|---|---|
| As on `stage` | `guarded` |
| Only the first decision as for a Python file: the source text is no name | `guarded` |
| Only the second decision as for a Python file: the bare key is dropped | `raw`, a true check lost |
| Both as for a Python file | `raw`, a true check lost |

In this program, reading `req.query` as a container changes nothing. Dropping the bare key loses
the check (builds and scans of review pass 5 of pull request 859, repeated by the author).

Before the build, this contract gets, for each of the two decisions, either a fact of the reader
with one meaning for every language or the
[justification that the standard asks for](../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles).
Which of the two it is, is [open](#open-questions).

## The five questions

1. **Which pattern is this?** A fact about one value (it passed a check) is attached to another,
   because the two are matched by a name without asking which place the name stands for.
2. **Which rule finds it, and which cases show that?** No rule is settled.
   [The rule as tried](#the-rule) finds the cases (a local that holds another input; a parameter
   that the path does not enter through; a member of a local object) and fails seven controls.
   Controls: every form that a review of pull request 853 or of this text found lost.
3. **Does it hold in every language? Which package owns it?** `scan/internal/parse` owns the
   decision. Readers supply the facts of the table above, each with one meaning. Two of them are
   not supplied today, and the source has two meanings.
4. **What is the simplest version, and what is lost with it?** Judging only locals whose whole
   value is known. It needs no complete record and no parameter row. It leaves the first form of
   the issue (`listed(w); run(z)`) unrepaired. It repairs the other false forms only with the fact
   on two reads of an input, which no reader supplies today; without that fact it repairs none.
   Phase 0 did not measure this version; a new trial does.
5. **How does it fail, and does somebody see it?** The aim is to fail toward "as today": a variable
   that the scanner cannot place keeps today's answer. The rule as tried does not reach that aim:
   it gives a wrong `raw` in the
   [forms of the review](#what-the-review-of-this-text-found), in some with right facts and in
   some because a write is not supplied. Nobody sees such a failure in a
   report, because a missing control looks like code without a check. Only a program with a known
   answer shows it, which is why the fixed set grows with each form that a review finds.

## Invariants

1. A check is taken from a path only by the rule that was reviewed and tried, in one place in
   `scan/internal/parse`. No other code path removes a control.
2. Every program of the [fixed set](#tests) that a review of pull request 853 found lost stays
   `guarded`.
3. A path may change from `raw` to `guarded` only where a true check was not shown before, and each
   such record of the samples is listed with its check.
4. No record, entry or gap of a sample application is lost.
5. No existing test, fixture or expected output is edited without the owner's approval in a draft
   of its own.
6. The decision does not depend on the language name: equal facts give equal answers. This holds
   only when the [conditional on the file name](#what-a-reader-supplies) is settled.
7. Each of the seven programs in the table of
   [the review of this text](#what-the-review-of-this-text-found) stays `guarded`. The raising
   helper is governed by decision 6.

## Decisions

| # | Decision | Proposed | Why this and not the alternative |
|---|---|---|---|
| 1 | Try the rule before building it | Yes: [phase 0](#order-of-the-work), with the gate below, and the owner's word after it | Three attempts failed on forms that nobody had listed. A trial on the programs of the reviews (399 then, 499 at the end of phase 0) costs a day and shows the fourth before a pull request does |
| 2 | May this work show a true check that is not shown today (`raw` to `guarded`)? | Yes, each listed | The rule as tried finds the parameter by its place, so the check in a JavaScript helper appears also when the caller uses another name. Forbidding it would need an extra rule to hide a right answer. Whether a rule to build still shows it is not known |
| 3 | Pull request 853 | Close it. Carry over the callable index and the tests of the false forms | Its rule is replaced. Its index, tests and programs are what the new rule is measured with |
| 4 | Value-level forms (the same variable set again; a function entered twice; showing the check of a raising helper when the parameter names differ) | Out, a later contract | They need the value at the time of the check, which only a reader that follows the flow has. Mixing them in was the "second step" that never had a design |
| 5 | A check of another field of the same object | Out, stays as today | It needs a decision on whether a check of the whole object covers its fields |
| 6 | A helper that raises, with the operation in another function (`check(w); run(w)`): the rule as tried changes it from `guarded` to `raw` when the parameter names are equal | Accepted as a cost by the owner on 2026-12-27 | It is a true check that is lost. To keep it, the scanner has to know that the argument of both calls is one value. This decision belongs to the rule as tried. It applies to a rule to build only if that rule has a parameter row and the owner confirms the cost again |

The owner agreed to decisions 1 to 3 on 2026-12-27 ("Agree, start the trial"). Pull request 853 was
closed on 2026-12-28, when the work was paused. Its branch `fix-772-check-scope` stays for the
carry-over.

## Scope and slices

In: every family whose paths go through `parse.FinishOperandPaths`. Today these are command,
outbound request, evaluated code, redirect and deserialization in Python, JavaScript and
TypeScript, and deserialization alone in PHP. A PHP command does not go through it
([issue 852](https://github.com/zazzcode/zazzles/issues/852)).

Out: decisions 4 and 5; families with a guard model of their own (file paths, SQL and document
queries, page output); which conditions a reader collects
([issue 852](https://github.com/zazzcode/zazzles/issues/852)); Java; the other parts of issue 772
(`match`, the silent limit, time).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| 0. Trial, no pull request | none: outside the checkout | `stage` | 0 | decisions 1 to 3 | the gate of [phase 0](#order-of-the-work), posted on issue 772. Done |
| 1. The facts, the rule in `FinishOperandPaths` that reads them, tests, guide | `772-check-places` | `stage` | 30 | the [steps before slice 1](#order-of-the-work): a rule written and reviewed, tried on the `stage` it branches from, the owner's word | Acceptance 1 to 8 |

One pull request holds the facts and the rule. The first plan had the facts in a slice of their own
with the decision unchanged. Nothing in that slice would have read the callable index, the adapter
for PHP or the parameters, and the [code rules](../../standards/code-structure.md#4-anti-slop-rules)
allow no code without a present caller. Thirty counted files are below the size at which a split is
planned.

Files, as the trial changed them. The change stays inside these directories and `.zazz/specifications`.

| Path | New or modified | Reason |
|---|---|---|
| `scan/internal/parse/guard_names.go` | new | the callable index, carried over from pull request 853 |
| `scan/internal/parse/check_places.go` | new | the rule: which names of a path count for a check |
| `scan/internal/parse/command_completeness.go`, `command_guards.go`, `core_api.go` | modified | `FinishOperandPaths` and the derived names ask the rule |
| `scan/internal/parse/guard_climb.go` | modified | a shared check is kept for each caller |
| `scan/internal/parse/guard_names_test.go`, `check_places_test.go` | new | the index, and the rule with synthetic facts under five file names |
| `scan/internal/langpy/guard_lang.go`, `modules.go` | modified | the callables and parameters of a Python file |
| `scan/internal/langjs/guard_lang.go`, `modules.go` | modified | the same for JavaScript and TypeScript |
| `scan/internal/langphp/modules.go` | modified | the same for PHP, and its adapter for bindings and writes |
| `scan/internal/langpy/command.go`, `code_redirect.go`, `frameworks.go`, `deserialization.go` | modified | the call sites of `FinishOperandPaths` pass the facts |
| `scan/internal/langjs/command_claims.go`, `outbound_ssrf.go`, `code_redirect.go`, `deserialization.go`, `redirect_normalization.go` | modified | the same |
| `scan/internal/langphp/deserialization.go` | modified | the same |
| `scan/internal/langpy/guard_scope_test.go`, `scan/internal/langjs/guard_scope_test.go`, `scan/internal/langphp/guard_scope_test.go` | new | the table tests of the [fixed set](#tests) |
| `docs/scan/analysis/command-injection.md` | modified | the paragraph on guards |
| This contract and `.zazz/specifications/index.md` | modified | the result and the state |

The list is from the trial against `stage` at `2606ce8b9`. `stage` has changed
`scan/internal/langpy/path_guards.go` and other files of the Python reader since. A new start reads
that code first and corrects this list before it writes code.

## Acceptance

Lines 2 to 4 and 6 to 8 hold for any rule. Lines 1 and 5 depend on the rule, which is not
settled; they say what the owner decides with the result of the repeated trial.

1. **False controls.** For each form of the first four rows of
   [the table of forms](#what-this-does-to-the-known-forms) and each reader that shows it today,
   the repeated trial says whether the rule repairs it (`raw`, and the check is not among its
   controls) or leaves it as today. The owner decides which of them the build has to repair.
   Verified by table tests in `langpy`, `langjs` (as `.js` and `.ts`) and `langphp`: a repaired
   form has a test that fails on `stage`, and a form that stays has a test that fixes today's
   result.
2. **True checks stay.** Each form that a review of pull request 853 found lost, and each of the
   seven programs of [the review of this text](#what-the-review-of-this-text-found), is `guarded`,
   in the reader and layout in which it was found. Verified by table tests with those programs, which
   pass on `stage` and on the head.
3. **New true checks are listed.** Each path of the tracked tests and of the samples that changes
   from `raw` to `guarded` is listed with the check that it now shows. Verified by the tracked
   table tests, which hold one case for each such class, and by the comparison of every sample
   record on the head of the pull request. The 499 folders of phase 0 are local files of the
   session that ran it and are not in the repository; no acceptance depends on them.
4. **One decision for every language.** The rule is in `scan/internal/parse`; a unit test runs each
   line of it with equal facts under the file names of five languages, and each line has a case
   that fails without it.
5. **The open forms are as stated.** The rows "set again", "entered twice" and "another field"
   behave as the table says. The raising helper is `guarded` as on `stage`, or `raw` only if the
   owner confirms decision 6 again. Verified by one test each, so that a later change of them is
   seen.
6. **Samples.** No record, entry or gap is lost, and each changed path is listed with its reason.
   Verified by a comparison of every record of every sample, and by `TestCompareApplications`
   over the samples that it gets through in its hour.
7. **Time.** The scan of each sample takes at most 10 percent more CPU time than on `stage`, and
   `TestALongSumIsReadInBoundedTime` and `TestManyFunctions` pass.
8. **Existing tests.** None is edited. `go test ./scan/...`, `go vet`, `gofmt`, `tools/docguard`
   and `tools/mdlint` pass.

## Tests

**The fixed set.** The three reviews of pull request 853 and its author wrote 399 small programs
with their results on the code before that pull request. Phase 0 added 100 more, so its counts are
of 499 folders. They are local files. For this work they become tracked table cases, one for each
**class** of form and reader, not 499 folders:

- false controls: the four classes of acceptance 1, each in two shapes and with two sets of names;
- lost in pass 1: field in the method of the operation; request input read again (also in a nested
  function);
- lost in pass 2: the same with a space and with a line break before the member;
- lost in pass 3: helper that checks its parameter (function, arrow function, default parameter,
  member of the parameter, callback parameter, two levels, another file); two callers with the same
  check (`abort`, early return, enclosing `if`);
- lost in the trial build, found by the review of this text: a local set from a helper that is
  called in both functions; the same value passed twice; a write by `with … as`; a global written
  by a called function; a container filled by a member write and by a method call; two expressions
  for one input;
- kept in every pass: closures, lambdas, destructuring, typed and default parameters, tuple targets,
  values returned by a helper, a helper called twice, two files.

Omitted on purpose: forms for which neither `stage` nor the head gives a record (listed in the
reviews); they say nothing about this rule.

**The shared decision** gets a unit test with synthetic facts, one case for each line of the rule
that is built, each under five file names.

**First failing test:** the row `row = request.form … launch(request.args)` in Python, if the rule
that is built repairs it. It fails on `stage` and on the head of pull request 853.

## Order of the work

**Phase 0, trial.** Done on 2026-12-27; the next trial uses the gate of step 3 below. The plan
was: outside the checkout (`go build -overlay`), build the rule as small as it can be, scan the
programs of the fixed set and the samples, and compare each path with `stage`.

Its gate, all four:

1. no program that a review found lost is `raw`;
2. every false form of acceptance 1 is `raw`;
3. every `raw` to `guarded` change is a true check, listed;
4. every other change is explained, and none is a lost true check.

The result went to issue 772 as checkpoints, and the [result](#phase-0-result) is below. No code is
built in the repository before the owner's word.

**Before slice 1,** in this order:

1. Write the rule, starting with the simplest version, so that it holds
   [the minimum of the review](#no-corrected-rule-is-written-here). Decide how a reader states
   whether two reads of an input can be the same value; without that fact the simplest version
   repairs nothing. Settle both decisions of the test on the file name. Have the text reviewed against the
   code before it is tried.
2. Try it against the `stage` of that day, with the seven programs of the review in the set.
   The set, the trial code and the scripts of phase 0 are local files of the session that ran it.
   Without them, write the programs again from the classes under [Tests](#tests), the programs in
   the reviews of pull requests 853 and 859, and the table of the review above; the counts then
   differ from 499. Issue 772 has the checkpoint of the pause and its correction.
3. The gate of this trial: no program of invariants 2 and 7 is `raw`; each false form is listed as
   repaired or not; every change from `raw` to `guarded` is a true check, listed; every other
   change is explained and none is a lost true check. Correct the file list of the slice.
4. Post the result on issue 772. The owner decides whether what the rule repairs is enough, and
   gives the word for the build. If it is not enough, the alternative to a wider rule is a closed
   question to the decision model about the check and the value
   ([design principles](../../standards/design-principles.md#4-nothing-fragile), first row).

**Slice 1:** tests first, failing; the code; the checks; a draft; review passes in series; ready.

### Phase 0 result

Tried on 2026-12-27 outside the checkout: `stage` at `2606ce8b9` with the code of pull request 853
and the rule above (about 300 lines in `scan/internal/parse`, and a small function in each of the
three readers). The base for every comparison is a build of `stage`.

| Gate | Result |
|---|---|
| 1. No program that a review found lost is `raw` | Met. The builds of the three review passes changed 98, 53 and 45 of the 499 program folders. In the 73 folders that hold a true check or the destructuring form, the trial gives the result of `stage` |
| 2. Every false form of acceptance 1 is `raw` | Met, 21 folders: a parameter or local of the checked name in another function (Python, JavaScript, TypeScript, PHP), a derived name in another function (Python, JavaScript, PHP), a check in a call that returned (Python), a member or element of a local object (Python, JavaScript, TypeScript, PHP). Not in the set: the derived name in TypeScript |
| 3. Every `raw` to `guarded` change is a true check | Met, 4 folders, all JavaScript: a helper that checks its own parameter, or a member of it, when the caller uses another name ([issue 851](https://github.com/zazzcode/zazzles/issues/851)) |
| 4. Every other change is explained, and none is a lost true check | **Not met as worded:** 4 folders are the raising helper, a true check that is lost. The owner had approved that cost ([decision 6](#decisions)) |

- **In numbers:** 499 folders, 470 as on `stage` (59 of them give no record in either build), 29
  changed: 21 false forms repaired, 4 new true checks, and 4 true checks lost at the approved cost.
  Eighteen more programs, written after the first run to
  break the rule (an alias of a parameter, a callback with a derived local, a shadowed name, the
  same value passed twice, a destructured parameter, a value returned by a helper, a keyword
  argument, a method parameter, two assignments, PHP function locals), all give the result of `stage`.
- **Existing tests:** `go test` for `parse`, `langpy`, `langjs`, `langphp`, `pipeline`, `cli` and
  `judge` passes in the trial copy, apart from the unit test of pull request 853 for its own rule,
  which the new rule replaces, and `TestManyFunctions`, which failed once under machine load and
  takes 5.8 s alone (6.5 s on `stage`).
- **Samples:** sixteen applications compared record by record: 3,103 records, none lost, none
  added, 2 changed. Both are the `spawn.py` records of Python's own library copy that pull request
  853 also changed: 4 listed controls become 2, the path is `unknown` before and after. NodeGoat
  (241 records) and VCX-nestjs (785 records) give the same output as `stage`, byte for byte.
- **Time:** CPU time of the fourteen smaller scans is 122.2 s on `stage` and 120.9 s in the trial.
  The two large scans ran while the machine was loaded by other work, four scans at once: NodeGoat
  2,795 s on `stage` and 2,437 s in the trial, VCX-nestjs 691 s and 557 s. That shows no slowdown.
  It is not a measurement of a speedup, because the `stage` scans ran under the higher load.
- **What the trial is not:** it is not reviewed, its code is not written to the project's standards,
  and the classes of the fixed set are not yet tracked tests. It shows that the rule passes the set
  that defeated the first approach. It does not show that no fourth form exists.
- **After the trial:** a fourth form exists. Two reviews of this text found
  [seven programs](#what-the-review-of-this-text-found) outside the set in which the trial build
  loses a true check. Of the eighteen programs above, the one with the same value passed twice was
  JavaScript, where the parameter row does not apply; the same program in Python loses its check.

## Stop conditions

- A program of invariant 2 or 7 is `raw`: stop. Do not add a case; find which line of the rule or which
  fact was wrong.
- A sample record is lost, or a path becomes `guarded` without a true check: stop.
- A reader cannot supply a fact of the table with the stated meaning: stop and say which, before a
  language-specific branch is written.
- A review finds one more lost true check after phase 0 passed: the fixed set was not enough. Add
  the class to it, and decide with the owner whether the rule or the set failed, before any repair.
- An existing test fails: find the cause in the code; an expectation that looks wrong goes to the
  owner in a draft of its own.

## Done

The work is done when all of these hold. The state of the work is in the
[index](../index.md) and on issue 772.

- A rule is written and reviewed as text, and its trial passes the gate with the programs of the
  reviews.
- Slice 1 is merged, with acceptance 1 to 8 shown on its reviewed head.
- Issue 772 says which of its parts are repaired and which are open, and issues 851 and 852 are
  updated with what this work changed for them.

## Open questions

1. Decisions 1 to 3: answered, see [decisions](#decisions).
2. Which fact gives the bindings and writes of a name? **Open again.** Phase 0 used the adapter of
   the guard engine. The review showed that a write which the adapter does not list makes the rule
   take a true check away. `parse.Bindings` fails toward "unknown" for a name that is bound again,
   has no forms for PHP, and does not see a change of the content of a container.
3. Does each reader record a read before each entry? Counted in phase 0 over the paths of the set
   that enter a function: Python 61 of 87 complete, PHP 27 of 50, JavaScript and TypeScript 0 of
   118. A path that is not complete has the argument written at the call
   (`go(request.args['x'])`) or comes from the JavaScript reader.
4. What is a path with no recorded entry? The test for a complete record says nothing about it.
5. Are the two decisions that the test on the file name makes each replaced by a fact of the
   reader, or justified?
6. Which of the 21 repaired folders stay repaired under the rule that is written, and does the simpler
   version of question 4 of [the five questions](#the-five-questions) reach the same?
7. Does that rule give the same result on the `stage` of the day? The trial is measured
   against `2606ce8b9`, and the guard code of the Python reader has changed since.
8. How does a reader state whether two reads of an input can be the same value, with one meaning
   for every language, and which meaning does "the source of a path" get?

## Run log and prompt

The run log is the local, ignored file that the [execution standard](../../standards/agent-execution.md#execution-records)
names; nothing from it is committed. Checkpoints go to issue 772.

Prompt for the session that does the work: "Read `AGENTS.md`, the design principles and this
contract. Work only in the assigned checkout. Do the steps before slice 1 first and post the result
on issue 772; build nothing in the repository before the owner's word. Reviews are done by fresh
agents, one pass at a time; pass an explicit model to every agent and show it. No paid model call.
The owner merges."

## History

- 2026-12-27: written after pull request 853 was stopped.
- 2026-12-27: the owner agreed to decisions 1 to 3 and to the start of phase 0.
- 2026-12-27, phase 0: the first draft of the rule judged each checked variable by its kind. The
  trial showed two things it had left open, and "The rule" now says them. First, the names that the
  path has at the check have to count before anything is judged, expressions included; otherwise a
  field that the path writes in the same function is lost. Second, "a right side that is no place of
  the path" needs a meaning for what the right side reads: an outside name is no carrier, a
  parameter is one unless the record explains the path without it, and the source read again is the
  path. Without the second, the trial lost one true check of the set (a JSON body parsed in the
  handler and again in the helper). The contract's idea is unchanged: a check is taken from a path
  only on what the scanner can see.
- 2026-12-28: the owner paused the work on bugs. Pull request 853 was closed. The plan of two
  slices became one: a slice of facts that nothing reads is not allowed by the code rules, and the
  whole change is about thirty counted files. The file list of the trial was added.
- 2026-12-28, first review of this text: four programs outside the set lose a true check in the
  trial build, by the rows for a local and for a parameter. The text now says so, states what a
  corrected rule has to hold, and puts the correction and a repeated trial before any build. The
  cost of the raising helper became decision 6, and the sentence "no true check lost" was corrected.
- 2026-12-28, second review: the three lines for a corrected rule were themselves wrong in two
  forms, which the trial build also loses (seven programs in all). The contract now states no rule
  to build, only what is no evidence of another value and a minimum that is not known to be enough.
  Acceptance 1 and 5, the gate of the next trial and decision 6 no longer assume the rule as tried.
- 2026-12-28, third review: invariant 1 no longer names lines of the rule as tried; the table of
  facts has the fact on two reads of an input, which no reader supplies and without which the
  simplest version repairs nothing; question 5 names both causes of a wrong `raw`.
- 2026-12-28, fourth review: the recorded source depends on the form of the read as well as on the
  reader, shown as a table of scans; the test on the file name makes two decisions, and each needs
  its own fact or justification.
- 2026-12-28, fifth review: the example for the two decisions named the wrong one as the cause of
  the lost check. It is now a table of three builds: the bare key carries the check, not the way
  the source is read.
