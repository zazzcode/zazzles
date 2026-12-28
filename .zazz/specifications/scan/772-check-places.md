# 772 · A check counts for a value when it reads a place that holds the value

Contract for the first part of [issue 772](https://github.com/zazzcode/zazzles/issues/772): a record
carries a check that never saw its value. It replaces
`.zazz/specifications/scan/772-check-scope.md` (unmerged, pull request 853), which was stopped after
three attempts. The owner asked for this contract on 2026-12-27 and agreed to its decisions 1 to 3
the same day. **State: phase 0, the trial. Nothing is built in the repository,** and no slice starts
before the trial's result and the owner's word.

[Capability](#capability) · [Required reading](#required-reading) ·
[What the first approach showed](#what-the-first-approach-showed) · [The rule](#the-rule) ·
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

A condition reads variables. For each one, the scanner looks at how it got its value **in the
function that holds the check**, and decides by the first line that applies:

| The checked variable is | The check counts for the path when | It is taken from the path when |
|---|---|---|
| **A local with a visible value:** each binding of it that the check can see is a declaration or an assignment in that function, with its right side | a right side is a place of the path, or is computed from one (as `clean = cmd.strip()` is today) | no right side is |
| **A parameter of that function** | the path enters the function through this parameter | the path's record shows it entering through another parameter, or shows that it never enters the function, and the record is [complete](#a-complete-record) |
| **Anything else:** a name from outside (a global, an import, the receiver), a form the scanner does not read, or a parameter when the record is not complete | the text comparison of today says so | never |

Three more lines complete it:

- **A member or element** (`row["prog"]`, `o.tool`, `self.tool`, `req.query.x`) follows its root.
  When the root is a local with a visible value, the member is judged with the root: `row = request.form`
  makes `row["prog"]` another value than a path from `request.args`. When the root is a parameter that
  the path enters through, the member counts. In every other case the expression is compared as today.
- **A check that several callers share** is judged for each path with the copy of the check that
  stands at the call site of that path, not with the copy of the first caller.
- **A check that counts for no path** stays in the context and in the evidence `guard`, and is no
  control of the record (as in the first approach).

"As today" means the comparison of `stage` at `2606ce8b9`: the text of the condition against the
names of the path from every function.

### A complete record

Whether a path "never enters a function" can only be read from a record that lists every function
the value passed. The scanner tests that on the record itself, the same way for every language:
each entry of the path into a function is a recorded binding of a parameter, and directly before
it the path has a recorded read in the calling function. A path that fails this test is not
complete, and the parameter line falls back to "anything else". Today the Python and PHP readers
record a read before each entry; the JavaScript reader records the entry without it, and nothing
for the parameter of a callback. So JavaScript and TypeScript paths start as not complete. That
costs nothing against today, and it is a property of the record, not of the language name.

### What this does to the known forms

Expected, to be measured in phase 0. "Lost before" names the review pass of pull request 853.

| Form | Today | Expected |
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
| The same variable gets another input after the check; a function entered with and without its check (Python) | `guarded`, false | `guarded`, false: needs the value, not the variable ([out of scope](#scope-and-slices)) |
| A check of another field of the same object (`self.other` for a path of `self.tool`) | `guarded`, false | `guarded`, false: compared as today |

## What a reader supplies

The decision is in `scan/internal/parse`. A reader supplies facts about its grammar and nothing
about a check:

| Fact | Meaning, the same for every language | State |
|---|---|---|
| The callables of a file | which function holds a place | built in pull request 853 for Python, JavaScript and TypeScript, PHP (`CallableIndex`); carried over |
| The bindings of a name | the places in a file where a name gets a value, and which of them a place can see | `parse.Bindings` exists for Python and for JavaScript and TypeScript; PHP has none and gets one |
| The parameters of a callable | which bindings are parameters | part of `BindingForms` (`Inner`); to be checked in phase 0 |
| The right side of a binding | the expression that a declaration or assignment gives the name | `GuardLang.Binding`, used by `Derive` today |
| The places of a path | where the path binds, reads and enters, each with its span | the transfers of today; no new kind is planned |

Java reads no condition ([issue 814](https://github.com/zazzcode/zazzles/issues/814)) and supplies
nothing here.

**Language-specific conditionals.** None is planned. The one in `CommandDepNames`
(`strings.HasSuffix(d.Source.Span.File, ".py")`: the Python reader records the request container as
source and the field as a transfer, so its source text is no name of the value) stays as it is and
is used only by the comparison "as today". If the build needs another, this contract gets the
branch, the difference it handles and why a shared fact cannot carry it, before the code is written.

## The five questions

1. **Which pattern is this?** A fact about one value (it passed a check) is attached to another,
   because the two are matched by a name without asking which place the name stands for.
2. **Which rule finds it, and which cases show that?** [The rule](#the-rule). Cases: a local that
   holds another input; a parameter that the path does not enter through; a member of a local
   object. Controls: every form that a review of pull request 853 found lost.
3. **Does it hold in every language? Which package owns it?** `scan/internal/parse` owns the
   decision. Readers supply the facts of the table above, each with one meaning.
4. **What is the simplest version, and what is lost with it?** Judging only locals with a visible
   value would be simpler and would need no complete record. It would leave the first form of the
   issue (`listed(w); run(z)`) unrepaired. Phase 0 measures both.
5. **How does it fail, and does somebody see it?** By design toward "as today": a variable that
   the scanner cannot place keeps today's answer. A wrong `raw` or a wrong `guarded` can come only
   from a wrong fact of a reader, and the fixed set of programs is there to show it.

## Invariants

1. A check is taken from a path only by the first or second line of [the rule](#the-rule). No
   other code path removes a control.
2. Every program of the [fixed set](#tests) that a review of pull request 853 found lost stays
   `guarded`.
3. A path may change from `raw` to `guarded` only where a true check was not shown before, and each
   such record of the samples is listed with its check.
4. No record, entry or gap of a sample application is lost.
5. No existing test, fixture or expected output is edited without the owner's approval in a draft
   of its own.
6. The decision does not depend on the language name: equal facts give equal answers.

## Decisions

| # | Decision | Proposed | Why this and not the alternative |
|---|---|---|---|
| 1 | Try the rule before building it | Yes: [phase 0](#order-of-the-work), with the gate below, and the owner's word after it | Three attempts failed on forms that nobody had listed. A trial on the 399 programs costs a day and shows the fourth before a pull request does |
| 2 | May this work show a true check that is not shown today (`raw` to `guarded`)? | Yes, each listed | The rule finds the parameter by its place, so the check in a JavaScript helper appears also when the caller uses another name. Forbidding it would need an extra rule to hide a right answer |
| 3 | Pull request 853 | Close it when slice 1 opens. Carry over the callable index and the tests of the false forms | Its rule is replaced. Its index, tests and programs are what the new rule is measured with |
| 4 | Value-level forms (the same variable set again; a function entered twice; the raising helper) | Out, a later contract | They need the value at the time of the check, which only a reader that follows the flow has. Mixing them in was the "second step" that never had a design |
| 5 | A check of another field of the same object | Out, stays as today | It needs a decision on whether a check of the whole object covers its fields |

The owner agreed to decisions 1 to 3 on 2026-12-27 ("Agree, start the trial").

## Scope and slices

In: every family whose paths go through `parse.FinishOperandPaths` (command, outbound request,
evaluated code, redirect, deserialization), in Python, JavaScript, TypeScript and PHP.

Out: decisions 4 and 5; families with a guard model of their own (file paths, SQL and document
queries, page output); which conditions a reader collects
([issue 852](https://github.com/zazzcode/zazzles/issues/852)); Java; the other parts of issue 772
(`match`, the silent limit, time).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| 0. Trial, no pull request | none: outside the checkout | `stage` | 0 | decisions 1 to 3 | the gate of [phase 0](#order-of-the-work), posted on issue 772 |
| 1. Facts: callable index, bindings for PHP, a shared check kept for each call site | `772-check-facts` | `stage` | 20 | the owner's word after phase 0 | The decision is unchanged: the fixed set gives today's protection for every path, and each sample record whose cited check moves to its own call site is listed |
| 2. The rule in `FinishOperandPaths`, tests, guide | `772-check-places` | `772-check-facts` | 30 | slice 1 reviewed | Acceptance 1 to 6 |

While only slice 1 is merged, `stage` decides as today. Slice 1 owns the shared facts; slice 2 only
reads them. The file list of each slice is added here when phase 0 has shown which files the rule
needs; the change stays inside `scan/internal/parse`, `scan/internal/langpy`, `scan/internal/langjs`,
`scan/internal/langphp`, `docs/scan/analysis` and `.zazz/specifications`.

## Acceptance

1. **False controls are gone.** Each form of the first four rows of
   [the table of forms](#what-this-does-to-the-known-forms) is `raw` in every reader that shows it
   today, and the check is not among its controls. Verified by table tests in `langpy`, `langjs`
   (as `.js` and `.ts`) and `langphp` that fail on `stage`.
2. **True checks stay.** Each form that a review of pull request 853 found lost is `guarded`, in
   the reader and layout in which it was found. Verified by table tests with those programs, which
   pass on `stage` and on the head.
3. **New true checks are listed.** Each path of the fixed set and of the samples that changes from
   `raw` to `guarded` is listed with the check that it now shows. Verified by the comparison of
   phase 0, repeated on the head of slice 2.
4. **One decision for every language.** The rule is in `scan/internal/parse`; a unit test runs each
   line of it with equal facts under the file names of five languages, and each line has a case
   that fails without it.
5. **The approved cost and the open forms are as stated.** The rows "raising helper", "set again",
   "entered twice" and "another field" behave as the table says. Verified by one test each, so that
   a later change of them is seen.
6. **Samples.** No record, entry or gap is lost, and each changed path is listed with its reason.
   Verified by a comparison of every record of every sample, and by `TestCompareApplications`
   over the samples that it gets through in its hour.
7. **Time.** The scan of each sample takes at most 10 percent more CPU time than on `stage`, and
   `TestALongSumIsReadInBoundedTime` and `TestManyFunctions` pass.
8. **Existing tests.** None is edited. `go test ./scan/...`, `go vet`, `gofmt`, `tools/docguard`
   and `tools/mdlint` pass.

## Tests

**The fixed set.** The three reviews of pull request 853 and its author wrote 399 small programs
with their results on the code before that pull request. They are local files. For this work they
become tracked table cases, one for each **class** of form and reader, not 399 folders:

- false controls: the four classes of acceptance 1, each in two shapes and with two sets of names;
- lost in pass 1: field in the method of the operation; request input read again (also in a nested
  function);
- lost in pass 2: the same with a space and with a line break before the member;
- lost in pass 3: helper that checks its parameter (function, arrow function, default parameter,
  member of the parameter, callback parameter, two levels, another file); two callers with the same
  check (`abort`, early return, enclosing `if`);
- kept in every pass: closures, lambdas, destructuring, typed and default parameters, tuple targets,
  values returned by a helper, a helper called twice, two files.

Omitted on purpose: forms for which neither `stage` nor the head gives a record (listed in the
reviews); they say nothing about this rule.

**The shared decision** gets a unit test with synthetic facts, one case for each line of the rule
and of "a complete record", each under five file names.

**First failing test:** the row `row = request.form … launch(request.args)` in Python. It fails on
`stage` and on the head of pull request 853, so it shows that the new rule does more than the old.

## Order of the work

**Phase 0, trial.** Outside the checkout (`go build -overlay`), build the rule as small as it can
be, scan the 399 programs and the samples, and compare each path with `stage`.

Gate, all four:

1. no program that a review found lost is `raw`;
2. every false form of acceptance 1 is `raw`;
3. every `raw` to `guarded` change is a true check, listed;
4. every other change is explained, and none is a lost true check.

The result goes to issue 772 as a checkpoint: the counts, each failed line, and what the facts of
the readers could not give. If the gate fails, the trial names the line of the rule that failed and
what a simpler rule (question 4) reaches, and the owner decides. No slice starts before the owner's
word.

**Slice 1, then slice 2,** each: tests first, failing; the code; the checks; a draft; review passes
in series; ready. Slice 2 starts when the passes of slice 1 have ended.

## Stop conditions

- A program of invariant 2 is `raw`: stop. Do not add a case; find which line of the rule or which
  fact was wrong.
- A sample record is lost, or a path becomes `guarded` without a true check: stop.
- A reader cannot supply a fact of the table with the stated meaning: stop and say which, before a
  language-specific branch is written.
- A review finds one more lost true check after phase 0 passed: the fixed set was not enough. Add
  the class to it, and decide with the owner whether the rule or the set failed, before any repair.
- An existing test fails: find the cause in the code; an expectation that looks wrong goes to the
  owner in a draft of its own.

## Done

- [ ] The owner agreed to decisions 1 to 3.
- [ ] Phase 0 passed its gate, and the owner gave the word for slice 1.
- [ ] Slice 1 merged; pull request 853 closed with a link to it.
- [ ] Slice 2 merged; acceptance 1 to 8 shown on its reviewed head.
- [ ] Issue 772 says which of its parts are repaired and which are open; issues 851 and 852 are
      updated with what this work changed for them.

## Open questions

1. Decisions 1 to 3: answered, see [decisions](#decisions).
2. Can `parse.Bindings` say, for a name at a place, which of its bindings are parameters and which
   have a right side, in Python, JavaScript and TypeScript, without a new reader? Phase 0 answers.
3. Does the PHP reader record a read before each entry, as the test for a complete record needs?
   Seen in single programs; phase 0 counts it over the set.

## Run log and prompt

The run log is the local, ignored file that the [execution standard](../../standards/agent-execution.md#execution-records)
names; nothing from it is committed. Checkpoints go to issue 772.

Prompt for the session that does the work: "Read `AGENTS.md`, the design principles and this
contract. Work only in the assigned checkout. Do phase 0 first and post its result on issue 772;
start no slice before the owner's word. Reviews are done by fresh agents, one pass at a time; pass
an explicit model to every agent and show it. No paid model call. The owner merges."

## History

- 2026-12-27: written after pull request 853 was stopped.
- 2026-12-27: the owner agreed to decisions 1 to 3 and to the start of phase 0.
