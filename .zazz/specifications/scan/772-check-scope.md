# 772 part 1 · A check counts for a value only where the value has the checked name

This is the contract for the first part of [issue 772](https://github.com/zazzcode/zazzles/issues/772):
a record carries a check that never saw its value. The owner approved the rule and the build
on 2026-12-27. The issue keeps the discussion and the checkpoints. This page governs what is built.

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

**A condition counts for a path only through a name that the path has where the condition stands:
a name that the path's value is bound to in the function that holds the condition, or in a function
around that one.**

- A name bound in a function around the condition counts, because an inner function reads the
  names of the functions around it.
- A name bound in another function, in a function inside, or in another file does not count.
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
4. **What is the simplest version, and what is lost with it?** This is it. The alternative keeps
   the names as they are and adds a list of forms in which a name is not valid; each review would
   find one more. Lost: a true check that is linked to the operation only by a name of another
   function ([below](#what-is-lost-and-what-stays-wrong)).
5. **How does it fail, and does somebody see it?** Toward `raw`: a path loses a control and the
   record says so. The control stays in the context and in the evidence `guard` of the record. It
   cannot fail toward `guarded`.

## What each reader supplies

| Reader | Callables of the grammar | Where |
| --- | --- | --- |
| Python | `function_definition`, `lambda` | `pythonSet.callables` in `scan/internal/langpy/guard_lang.go` |
| JavaScript and TypeScript | `function_declaration`, `function_expression`, `function`, `arrow_function`, `generator_function`, `generator_function_declaration`, `method_definition` | `moduleSet.callables` in `scan/internal/langjs/guard_lang.go` |
| PHP | `function_definition`, `method_declaration`, `anonymous_function`, `anonymous_function_creation_expression`, `arrow_function` | `phpSet.callables` in `scan/internal/langphp/modules.go` |
| Java | none: the Java reader reads no condition and does not use the per-path rule ([issue 814](https://github.com/zazzcode/zazzles/issues/814)) | — |

Each is the same fact with the same meaning: the innermost callable that holds a place, found by
the shared `parse.CallableIndex`. The node kinds are the closed set of each grammar, not a list of
ways to write code. The index is built with one walk of a file and kept with it, so a lookup does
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

## Scope

In: every family whose paths go through `parse.FinishOperandPaths`: command, outbound request,
evaluated code, redirect and deserialization, in Python, JavaScript, TypeScript and PHP.

Out, each with its own record:

- The two Python forms of [what stays wrong](#what-is-lost-and-what-stays-wrong). They need the
  reader to record which value a condition read (second step, issue 772).
- Families with a guard model of their own: file paths, SQL and document queries, page output. A
  probe of a file path showed no false guard for the forms above.
- Which conditions a reader collects, and which names it records. JavaScript and TypeScript show
  no check inside a helper on its parameter, and PHP shows no allow list for a command. Both are
  open defects with their own issues ([evidence](#the-same-failure-in-every-reader)).
- Existing tests, fixtures and expected output. None is changed.

## What is lost and what stays wrong

**Lost on purpose (owner approved, 2026-12-27).** A true check in a helper that raises, when the
operation stands in another function:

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

**Still wrong after this part** (Python, measured on the build of this part):

| Form | Result | Why this rule does not reach it |
| --- | --- | --- |
| `cmd = a; if cmd not in ALLOWED: return; cmd = b; os.system(cmd)` | `b` is `guarded` | The path of `b` has the name `cmd` in the function of the check |
| `step(w, True); y = step(z, False); os.system(y)`, where `step` checks only when its flag is set | `z` is `guarded` | The path of `z` has the name `cmd` in `step`, from another call of it |
| `self.path = value`, then a condition on another attribute, `name in self.other`, in the same function | `value` would be `guarded` | The name taken from an assignment is its first word, here `self`. Seen in a sample record across two functions, where this part removes it; not reproduced in one function |

**Limits of the reading**, all toward keeping a control that the old code also kept:

- A nested function that binds the checked name again hides the outer one. The rule still counts
  the outer name.
- A PHP function does not read the names of the file around it, and a PHP closure reads them only
  through `use`. The rule counts them as for the other languages.
- A JavaScript class method has no scope of its own in the guard engine, so names derived for an
  operation in a method count for conditions in the whole file.

## Acceptance

1. A path whose value has the checked name only in another function is `raw`, and the check is
   not among its controls. Verified for Python by `TestPythonCheckOfAnotherValueIsNoGuard`
   (eight routes: parameter, local, returned call, raising call, `abort`, derived name), for
   JavaScript and TypeScript by `TestCheckOfAnotherValueIsNoGuard` (three routes, each as `.js`
   and `.ts`), for PHP by `TestPHPCheckOfAnotherValueIsNoGuard` (three cases).
2. A check that read the value stays a control: in the function of the operation, in its caller,
   around a nested function, on a value derived beside the check. Verified by
   `TestPythonCheckOfTheSameValueStaysAGuard` and the control routes and cases of the two other tests.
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
   changes is listed with its reason. Verified by `TestCompareApplications` and a comparison of
   every record, both in the pull request ([evidence](#sample-applications)).

## Evidence

### The same failure in every reader

Offline scans, no model. Before: `c1de19772`. After: the head of this part.

| Form | Python | JavaScript | TypeScript | PHP | Java |
| --- | --- | --- | --- | --- | --- |
| Another value passes a function with a parameter of the checked name | `guarded` → `raw` | no record of a parameter name, `raw` before and after | the same | `guarded` → `raw` (`unserialize`) | reads no condition |
| Another value passes a function with a local of the checked name | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | reads no condition |
| Another value is derived under the checked name in another function | `guarded` → `raw` | `guarded` → `raw` | `guarded` → `raw` | not run | reads no condition |
| Control: check and value in one function, or around a nested one | `guarded` | `guarded` | `guarded` | `guarded` | — |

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
