# 772 · A check counts for a value when it reads a place that holds the value

Contract for the first part of [issue 772](https://github.com/zazzcode/zazzles/issues/772): a record
carries a check that never saw its value. It replaces
`.zazz/specifications/scan/772-check-scope.md` (unmerged, pull request 853), which was stopped after
three attempts. The owner asked for this contract on 2026-12-27 and agreed to its decisions 1 to 3
the same day. **State: paused by the owner on 2026-12-28, after phase 0 passed its gate. Nothing is
built in the repository.** What is open, and what a new start needs, is on issue 772 and under
[open questions](#open-questions).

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

The wording below is the rule as phase 0 tried it. It keeps the idea of the first draft and is
more exact about names ([history](#history)).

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
   | A local with a visible value: each binding that the check can see is a declaration or an assignment there, with its right side | no right side reads something of the path: not a name of line 1, not an expression of the path, not the source of the path again, and apart from that only names from outside, other such locals, and parameters of the next row |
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
complete, and the second half of the parameter row does not apply to it. Today the Python and PHP readers
record a read before each entry; the JavaScript reader records the entry without it, and nothing
for the parameter of a callback. So JavaScript and TypeScript paths start as not complete. That
costs nothing against today, and it is a property of the record, not of the language name.

### What this does to the known forms

Measured in [phase 0](#phase-0-result), in every reader that the row names. "Lost before" names the
review pass of pull request 853.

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

## What a reader supplies

The decision is in `scan/internal/parse`. A reader supplies facts about its grammar and nothing
about a check:

| Fact | Meaning, the same for every language | State |
|---|---|---|
| The callables of a file | which function holds a place | built in pull request 853 for Python, JavaScript and TypeScript, PHP (`CallableIndex`); carried over |
| The bindings of a name with their right sides, and its other writes | the declarations and assignments that give a plain name a value, and every other write to it | `GuardLang.Binding` and `GuardLang.Writes`, which `Derive` and the test for a reassignment use today for Python and for JavaScript and TypeScript. PHP has no such adapter and gets one (about 30 lines in the trial). The trial did not need `parse.Bindings` |
| The parameters of a callable | the names that a callable receives | a small function for each reader |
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
| 3 | Pull request 853 | Close it. Carry over the callable index and the tests of the false forms | Its rule is replaced. Its index, tests and programs are what the new rule is measured with |
| 4 | Value-level forms (the same variable set again; a function entered twice; the raising helper) | Out, a later contract | They need the value at the time of the check, which only a reader that follows the flow has. Mixing them in was the "second step" that never had a design |
| 5 | A check of another field of the same object | Out, stays as today | It needs a decision on whether a check of the whole object covers its fields |

The owner agreed to decisions 1 to 3 on 2026-12-27 ("Agree, start the trial"). Pull request 853 was
closed on 2026-12-28, when the work was paused. Its branch `fix-772-check-scope` stays for the
carry-over.

## Scope and slices

In: every family whose paths go through `parse.FinishOperandPaths` (command, outbound request,
evaluated code, redirect, deserialization), in Python, JavaScript, TypeScript and PHP.

Out: decisions 4 and 5; families with a guard model of their own (file paths, SQL and document
queries, page output); which conditions a reader collects
([issue 852](https://github.com/zazzcode/zazzles/issues/852)); Java; the other parts of issue 772
(`match`, the silent limit, time).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| 0. Trial, no pull request | none: outside the checkout | `stage` | 0 | decisions 1 to 3 | the gate of [phase 0](#order-of-the-work), posted on issue 772. Done |
| 1. The facts, the rule in `FinishOperandPaths` that reads them, tests, guide | `772-check-places` | `stage` | 30 | the owner's word for a new start; a reference build of the `stage` it branches from | Acceptance 1 to 8 |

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

1. **False controls are gone.** Each form of the first four rows of
   [the table of forms](#what-this-does-to-the-known-forms) is `raw` in every reader that shows it
   today, and the check is not among its controls. Verified by table tests in `langpy`, `langjs`
   (as `.js` and `.ts`) and `langphp` that fail on `stage`.
2. **True checks stay.** Each form that a review of pull request 853 found lost is `guarded`, in
   the reader and layout in which it was found. Verified by table tests with those programs, which
   pass on `stage` and on the head.
3. **New true checks are listed.** Each path of the fixed set and of the samples that changes from
   `raw` to `guarded` is listed with the check that it now shows. Verified by the comparison of
   phase 0, repeated on the head of the pull request.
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
what a simpler rule (question 4) reaches, and the owner decides. No code is built in the repository
before the owner's word.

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
| 4. Every other change is explained | Met, 4 folders: the raising helper, the approved cost |

- **In numbers:** 499 folders, 470 as on `stage` (59 of them give no record in either build), 29
  changed, none of them a lost true check. Eighteen more programs, written after the first run to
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

- [x] The owner agreed to decisions 1 to 3.
- [x] Phase 0 passed its gate.
- [x] Pull request 853 closed with a link to this contract's pull request.
- [ ] The owner gave the word for a new start.
- [ ] Slice 1 merged; acceptance 1 to 8 shown on its reviewed head.
- [ ] Issue 772 says which of its parts are repaired and which are open; issues 851 and 852 are
      updated with what this work changed for them.

## Open questions

1. Decisions 1 to 3: answered, see [decisions](#decisions).
2. Which fact gives the bindings of a name? Answered by phase 0: the adapter of the guard engine
   was enough, and `parse.Bindings` was not needed.
3. Does each reader record a read before each entry? Counted over the paths of the set that
   enter a function: Python 61 of 87 complete, PHP 27 of 50, JavaScript and TypeScript 0 of 118. A
   path that is not complete has the argument written at the call (`go(request.args['x'])`) or
   comes from the JavaScript reader. For those, the second half of the parameter row does not
   apply, and the result is as today.
4. The two samples that were still being scanned when the result was first written are done
   (2026-12-27). Nothing is open from phase 0 itself.
5. Open for a new start: does the rule give the same result on today's `stage`? The trial is
   measured against `2606ce8b9`. The Python reader's guard code has changed since. The first step
   of a new start is the comparison of phase 0 again, with the saved trial as a patch to read, not
   to apply.
6. Open for a new start: a fourth form. Phase 0 shows that the rule passes the set that defeated
   the first approach. A review of slice 1 that finds one more lost true check falls under the
   [stop conditions](#stop-conditions).

## Run log and prompt

The run log is the local, ignored file that the [execution standard](../../standards/agent-execution.md#execution-records)
names; nothing from it is committed. Checkpoints go to issue 772.

Prompt for the session that does the work: "Read `AGENTS.md`, the design principles and this
contract. Work only in the assigned checkout. Do phase 0 first and post its result on issue 772;
build nothing in the repository before the owner's word. Reviews are done by fresh agents, one pass at a time; pass
an explicit model to every agent and show it. No paid model call. The owner merges."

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
