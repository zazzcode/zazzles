# 772 part 1 · A check counts for a value only where the value has the checked variable

This is the contract for the first part of [issue 772](https://github.com/zazzcode/zazzles/issues/772):
a record carries a check that never saw its value. The owner approved the rule and the build
on 2026-12-27. The issue keeps the discussion and the checkpoints. This page governs what is built.

**Stopped, and no longer the governing contract (2026-12-27).** Three review passes each found a
true check that this rule takes away, so the work stopped after the third attempt
([history](#history)). The owner asked for a contract for another approach. It is
`.zazz/specifications/scan/772-check-places.md` (unmerged, pull request 859), and it governs
from now on. This page stays as the record of what was tried in pull request 853.

[Problem](#problem) · [The rule](#the-rule) · [The five questions](#the-five-questions) ·
[What each reader supplies](#what-each-reader-supplies) · [Scope](#scope) ·
[What is lost and what stays wrong](#what-is-lost-and-what-stays-wrong) ·
[Acceptance](#acceptance) · [Evidence](#evidence) · [Stop conditions](#stop-conditions) · [History](#history)

## Problem

A source-to-operand path is `guarded` when a condition that the code passes on its way mentions a
name of the path's value. Until this change, the names of a path were collected over **every**
function that the value passed. The text of a condition was compared with all of them, wherever the
condition stood. So a condition counted for a value that it never read, when another function used
the same name for it.

```python
def run(cmd):
    os.system(cmd)            # the record of z here was "guarded"

def view():
    w = request.args['w']
    z = request.args['z']
    cmd = w
    if cmd not in ALLOWED:    # tests w
        return 'no'
    run(z)                    # z gets the name cmd only inside run
```

`guarded` tells the decision model and the reader of a report that a control stands on the path. A
wrong one can turn a weak operation into a protected one. The same happened in JavaScript,
TypeScript and PHP ([reader comparison](#the-same-failure-in-every-reader)).

## The rule

**A condition counts for a path through a variable only where the path has that variable: in the
function that holds the condition, or in a function around that one.**

- A variable is a name that stands by itself: a local, a parameter. A variable bound in a function
  around the condition counts, because an inner function reads the variables of the functions around it.
- A variable bound in another function, in a function inside, or in another file does not count.
- An expression that reads a request input, a field of an object or an element
  (`request.args['x']`, `req.query.x`, `self.tool`, `$this->v`, `row[0]`) is no variable of one
  function. It is compared as before this part: in every function. For a request input and for a
  field of one object that is right, because it is the same place wherever it stands, and review
  pass 1 showed that tying it to one function loses true checks ([history](#history)). For a member
  or element of a local object it is not right, and the false control of this issue stays there
  ([still wrong](#what-is-lost-and-what-stays-wrong)).
- A name counts as a variable only when its text surely is one: nothing follows the name, or a
  value, a type or a neighbour does (`cmd = w`, `cmd: str`, `a, b = pair`). Every other form,
  also one that the test does not know, is compared as before. So a mistake of this test keeps an
  old control and loses none.
- A value computed from the path's value (`clean = cmd.strip()`) counts in the scope where it was
  computed, and starts from the names that the path has there.
- Code outside every function, and a file that was not parsed, is held by the whole file.
- A condition that counts for no path of a record is no control of that record. It stays in the
  context and in the evidence `guard`, and the control list of a deserialization record leaves it out.

The rule can only take a control away from a path. It adds none, because the names that it compares
are a part of the names that were compared before.

## The five questions

1. **Which pattern is this?** A fact about one value (it passed a check) is attached to another
   value, because the two were matched by a name without asking where the name is valid.
2. **Which rule finds it, and which cases show that?** The rule above. Cases: another value passes
   a function with a parameter of the checked name; another value passes a function with a local of
   that name; another value is derived under the same name in another function. Controls: the check
   in the function of the operation, in its caller, around a nested function, and on a value derived
   beside the check.
3. **Does it hold in every language? Which package owns it?** Yes. `scan/internal/parse` owns the
   rule (`FinishOperandPaths`, `Callables.NamesAt`, `CommandGuardScan.Derived`, `CallableIndex`). A reader supplies
   one fact: which callable holds a place ([below](#what-each-reader-supplies)). No reader decides
   whether a check counts.
4. **What is the simplest version, and what is lost with it?** This is it: only what is surely
   local to one function is tied to it, and every other name is compared as before. The alternative
   keeps the names as they are and adds a list of forms in which a name is not valid; each review
   would find one more. Lost: a true check that is linked to the operation only by an equal variable
   name in another function ([below](#what-is-lost-and-what-stays-wrong)).
5. **How does it fail, and does somebody see it?** Toward `raw`: a path loses a control and the
   record says so. The control stays in the context and in the evidence `guard` of the record. It
   cannot fail toward `guarded`.

## What each reader supplies

| Reader | Callables of the grammar | Where |
| --- | --- | --- |
| Python | `function_definition`, `lambda` | `pythonSet.callables` in `scan/internal/langpy/guard_lang.go` |
| JavaScript and TypeScript | `function_declaration`, `function_expression`, `arrow_function`, `generator_function`, `generator_function_declaration`, `method_definition` | `moduleSet.callables` in `scan/internal/langjs/guard_lang.go` |
| PHP | `function_definition`, `method_declaration`, `anonymous_function`, `anonymous_function_creation_expression`, `arrow_function` | `phpSet.callables` in `scan/internal/langphp/modules.go` |
| Java | none: the Java reader reads no condition and does not use the per-path rule ([issue 814](https://github.com/zazzcode/zazzles/issues/814)) | — |

Each is the same fact with the same meaning: the innermost callable that holds a place, found by
the shared `parse.CallableIndex`. The node kinds are the closed set of each grammar, not a list of
ways to write code. Only a named node counts, because a keyword can have the kind of its node.
The index is built with one walk of a file and kept with it, so a lookup does
not depend on how deep a place lies (`TestALongSumIsReadInBoundedTime` in `scan/internal/langpy`
fails when it does).

**No new language-specific conditional.** The change edits `depNames` in
`scan/internal/parse/command_completeness.go`, which holds one that existed before
(`strings.HasSuffix(d.Source.Span.File, ".py")`). Its meaning is unchanged: the Python reader
records the request container as the source (`request.args`) and the field as a transfer, so the
source text is not a name of the value; the other readers record the read expression itself. The
new rule applies before that branch and in the same way on both sides. For equal transfers the
answer is the same under each language's file name
(`TestGuardCountsThroughANameOfItsOwnCallable` runs every case with `.py`, `.js`, `.ts`, `.php`
and `.java`).

Whether a name is a variable is read from its text by one test for every language
(`variableName`): after the name, and after white space, the text ends or goes on with `=`, `:`
or `,`, and not with `==`, `=>` or `::`. The test names the few forms that bind or read a
variable, not the many that build an expression.

## Scope

| File | State | Why |
| --- | --- | --- |
| `scan/internal/parse/guard_names.go` | new | `Callables`, `CallableIndex`, `ScopeNames`, the names of a path at a place |
| `scan/internal/parse/command_completeness.go` | changed | `depNames` and `variableName`; `FinishOperandPaths` compares each guard with the names at its place and says which guards count |
| `scan/internal/parse/command_guards.go` | changed | `Derived` gives the derived names of each scope |
| `scan/internal/parse/core_api.go` | changed | the list of the package's names |
| `scan/internal/langpy/guard_lang.go`, `modules.go` | changed | the callables of a Python file |
| `scan/internal/langpy/command.go`, `code_redirect.go`, `frameworks.go`, `deserialization.go` | changed | pass the callables and the scoped names; list only counting checks as controls |
| `scan/internal/langjs/guard_lang.go`, `modules.go` | changed | the callables of a JavaScript or TypeScript file |
| `scan/internal/langjs/command_claims.go`, `outbound_ssrf.go`, `code_redirect.go`, `deserialization.go`, `redirect_normalization.go` | changed | the same for JavaScript and TypeScript |
| `scan/internal/langphp/modules.go`, `deserialization.go` | changed | the callables of a PHP file; the same for PHP |
| `scan/internal/parse/guard_names_test.go`, `guard_scope_test.go` in `langpy`, `langjs`, `langphp` | new | the tests of [Acceptance](#acceptance) |
| `docs/scan/analysis/command-injection.md` | changed | the rule, for the reader of the guide |
| `.zazz/specifications/scan/772-check-scope.md`, `.zazz/specifications/index.md` | new, changed | this contract and its row |

The change stays inside `scan/internal/parse`, `scan/internal/langpy`, `scan/internal/langjs`,
`scan/internal/langphp`, `docs/scan/analysis` and `.zazz/specifications`.

In: every family whose paths go through `parse.FinishOperandPaths`: command, outbound request,
evaluated code, redirect and deserialization, in Python, JavaScript, TypeScript and PHP.

Out, each with its own record:

- The forms of [what stays wrong](#what-is-lost-and-what-stays-wrong). They need the reader to
  record which value a condition read (second step, issue 772).
- Families with a guard model of their own: file paths, SQL and document queries, page output. A
  probe of a file path showed no false guard for the forms above.
- Which conditions a reader collects, and which names it records. JavaScript and TypeScript show
  no check inside a helper on its parameter, and PHP shows no allow list for a command. Both are
  open defects with their own issues ([evidence](#the-same-failure-in-every-reader)).
- Existing tests, fixtures and expected output. None is changed.

## What is lost and what stays wrong

**Lost on purpose (owner approved, 2026-12-27).** A true check that was linked to the operation
only by an equal variable name in another function. The approved example is a check in a helper
that raises, when the operation stands in another function:

```python
def check(cmd):
    if cmd not in ALLOWED:
        raise ValueError('no')

def view():
    w = request.args['w']
    check(w)
    run(w)        # was "guarded" only when run's parameter is also named cmd; now "raw"
```

Before, this was `guarded` by accident of the names and `raw` with another parameter name. Now it
is `raw` in both. The second step brings it back for both.

Review pass 1 ran a second form of the same kind. The handler checks a variable that it took
from the request by destructuring, and the helper reads the request again into a variable of the
same name:

```js
function launch(req, res) { const tool = req.query.tool; exec(tool); }
app.get('/b', (req, res) => { const { tool } = req.query; if (!TOOLS.has(tool)) return res.end(); launch(req, res); });
```

It was `guarded` only because both variables are called `tool`, and is `raw` now. With
`const tool = req.query.tool` in the handler it is `guarded` before and after, because the
variable is then derived from the input that the helper reads.

**Still wrong after this part** (measured on the build of this part; the first three in Python,
the last in every reader):

| Form | Result | Why this rule does not reach it |
| --- | --- | --- |
| `cmd = a; if cmd not in ALLOWED: return; cmd = b; os.system(cmd)` | `b` is `guarded` | The path of `b` has the name `cmd` in the function of the check |
| `step(w, True); y = step(z, False); os.system(y)`, where `step` checks only when its flag is set | `z` is `guarded` | The path of `z` has the name `cmd` in `step`, from another call of it |
| `self.path = value`, then a condition on another field of the same object, `name in self.other` | `value` is `guarded`, as before this part | The name taken from an assignment to a field is the first word, here `self`, and it is no variable of one function. Seen in a sample record (`modulefinder.py` of Python's own library) |
| A member or element of a local object, with the same name in two functions: `row = request.form; if row["prog"] not in OK: return; launch(request.args)`, and `def launch(row): os.system(row["prog"])` | the path of `request.args` is `guarded`, as before this part; with another parameter name it is `raw` | `row["prog"]` is no variable, so it is compared in every function, but `row` in `launch` is another object. The same in PHP (`$r['a']`, `$o->a`) and in JavaScript and TypeScript (`o.tool`). Found by review pass 2 |

The last row means that this part repairs the false control for variables only. Acceptance 1
says so. The owner accepted that limit on 2026-12-27 ([history](#history)).

**Limits of the reading**, all toward keeping a control that the old code also kept:

- A nested function that binds the checked name again hides the outer one. The rule still counts
  the outer name.
- A PHP function does not read the names of the file around it, and a PHP closure reads them only
  through `use`. The rule counts them as for the other languages.
- A JavaScript class method has no scope of its own in the guard engine, so names derived for an
  operation in a method count for conditions in the whole file.

## Acceptance

1. A path whose value has the checked variable only in another function is `raw`, and the check is
   not among its controls. A member or element of an object is no variable and is not covered
   ([still wrong](#what-is-lost-and-what-stays-wrong)). Verified for Python by
   `TestPythonCheckOfAnotherValueIsNoGuard` (eight routes: parameter, local, returned call, raising
   call, `abort`, derived name), for JavaScript and TypeScript by `TestCheckOfAnotherValueIsNoGuard`
   (three routes, each as `.js` and `.ts`), for PHP by `TestPHPCheckOfAnotherValueIsNoGuard`
   (four cases).
2. A check that read the value stays a control: in the function of the operation, in its caller,
   around a nested function, on a value derived beside the check, on a field of an object in the
   method of the operation, and on a request input that the called function reads again. Verified by
   `TestPythonCheckOfTheSameValueStaysAGuard`, `TestPythonCheckOfAFieldStaysAGuard` and the control
   routes and cases of the two other tests. The field and the input cases fail on the head of
   review pass 1 and pass on the code before this part.
3. The rule is the same for another family, and a deserialization record lists a control only
   when the check counts for a path. Verified by `TestPythonCheckScopeHoldsForDeserialization`,
   `TestCheckScopeHoldsForDeserialization` (JavaScript) and the PHP test, which uses `unserialize`.
4. The shared decision does not depend on the language name, and each line of the rule has a case.
   Verified by `TestGuardCountsThroughANameOfItsOwnCallable` and `TestCallableIndexFindsTheHolder`
   in `scan/internal/parse`.
5. Each test of 1 and 3 fails on the code before this change for the stated reason, and no existing
   test changes. Verified by running them with `go test -overlay` over the old files, and by
   `go test ./scan/...`.
6. In the sample applications no record, entry or gap is lost, and each path whose protection
   changes is listed with its reason. Verified by a comparison of every record of every sample,
   and by `TestCompareApplications` over the samples that it gets through within its limit of one
   hour; both are in the pull request ([evidence](#sample-applications)).

## Evidence

### The same failure in every reader

Offline scans, no model. Before: `c1de19772`. After: the head of this part.

| Form | Python | JavaScript | TypeScript | PHP | Java |
| --- | --- | --- | --- | --- | --- |
| Another value passes a function with a parameter of the checked name | `guarded` → `raw` | no record of a parameter name, `raw` before and after | the same | `guarded` → `raw` (`unserialize`) | reads no condition |
| Another value passes a function with a local of the checked name | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | reads no condition |
| Another value is derived under the checked name in another function | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | reads no condition |

Controls, each run before and after with the same result:

| Control | Python | JavaScript and TypeScript | PHP |
| --- | --- | --- | --- |
| Check and operation in one function | `guarded` | `guarded` | `guarded` |
| Check in the handler, operation in a called function with the checked variable as argument | `guarded` | `guarded` | `raw` before and after: PHP does not show a check in the caller of the function that holds the operation ([issue 852](https://github.com/zazzcode/zazzles/issues/852)) |
| Check inside a nested function or callback on a variable of the function around it | `guarded` | `guarded` | not run: a PHP closure reads outer variables only through `use` |
| Check in the function around, operation inside a nested function or callback | `guarded` (lambda and nested `def`) | `raw` before and after: the check outside a callback is not shown ([issue 851](https://github.com/zazzcode/zazzles/issues/851)) | `raw` before and after, closure with `use` ([issue 852](https://github.com/zazzcode/zazzles/issues/852)) |
| Check of a field of the object in the method of the operation | `guarded` | no record before or after for `this.tool` | `guarded` |
| Check of a request input in the caller, and the called function reads the input again | `guarded` | `guarded` | not run: PHP shows no check in the caller |

The Python forms are false on `stage` at `b0b76f94c` too. Open defects found by the comparison,
outside this part:

- JavaScript and TypeScript: a check inside a helper on its parameter is not shown
  ([issue 851](https://github.com/zazzcode/zazzles/issues/851)). The reader records a parameter
  under a kind that gives the path no name. Counting it became safe with this part.
- PHP: an allow list that rejects is not shown as a control of a command
  ([issue 852](https://github.com/zazzcode/zazzles/issues/852)).
- Java: no condition is read ([issue 814](https://github.com/zazzcode/zazzles/issues/814)).

### Sample applications

The comparison of the sample applications before and after, with each changed record and its
reason, is in the description of the pull request of this part. It is evidence of one build and
is not repeated here.

## Stop conditions

- A sample record changes from `raw` or `unknown` to `guarded`, or a record, entry or gap is
  lost: stop, the rule is wrong.
- An existing test fails: find the cause in the code. An expectation that looks wrong goes to the
  owner in a draft of its own ([test rule](../../standards/testing.md#protect-existing-tests-during-a-repair)).
- A review finds a third form of a wrong control that this rule should have covered: change the
  approach instead of adding a case ([stop rule](../../standards/design-principles.md#4-nothing-fragile)).

## History

- 2026-12-27: written with the build. The owner approved the rule and its cost on the same day.
- 2026-12-27, after review pass 1 of pull request 853: the first build tied every name of a path
  to the function that binds it. That lost two true checks: of a field of an object in the method
  of the operation, and of a request input in the caller when the called function reads the input
  again. The rule now ties only variables to their function and compares every other name as
  before. This removes fewer controls than the first build and adds none. The destructuring form
  under [what is lost](#what-is-lost-and-what-stays-wrong) was added as a second example of the
  approved cost.
- 2026-12-27, after review pass 2: the test for a variable looked for a member sign directly
  after the name, so `$this -> v` or a line break before `.query` was taken for a variable and its
  true check was lost. The test now names what surely is a variable, and every other form is
  compared as before. Pass 2 also showed that the false control stays for a member or element of
  a local object with the same name in two functions. Acceptance 1 was narrowed to variables.
- 2026-12-27: the owner accepted that limit for this part ("Accept the limit"). The repair of
  all four rows of "still wrong" is the second step of issue 772.
- 2026-12-27, after review pass 3: two more true checks are lost, a JavaScript or TypeScript
  helper that checks its own parameter and a check that two callers share. It was the third pass
  with one more form of the same problem and the third attempt, so nothing more was repaired.
  The owner chose a new contract ("Write the contract").
