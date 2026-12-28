# Declared facts 07 — The builtin proof for PHP

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-07-php-builtin-proof`
**Initiative:** [Declared facts](index.md), deliverable 07 of the
[implementation plan](implementation-plan.md#07--the-builtin-proof-for-php), second in [the core](implementation-plan.md#the-core-to-build-now)
**Deliverable:** one function in the PHP reader that proves that a called name is PHP's own function,
used by every place of `callValues` and `guards.go` that credits a builtin
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree; this deliverable is one branch and one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "07" · **Tracking:** the run log only
**Implementation:** one Opus implementer. Review by Opus; Fable if a second pass finds one more hidden form
([the plan's table](implementation-plan.md#specifications-to-write))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [Accepted changes](#d-6--the-changes-that-the-owner-accepts) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function and test named here was read in this checkout at
`fb85dfe7b`. A name that does not exist yet is marked **new**. Nothing here was run: no test, no scan.

## 0. Capability

### Why we need this

`callValues` in `scan/internal/langphp/calls.go` credits a call by the spelling of the called name. Some arms
ask `builtin`, which looks only at the top-level functions of the same file. Four arms ask nothing. So a function
of the project that is named like a builtin gets the builtin's protection
([#809](https://github.com/zazzcode/zazzles/issues/809)):

```php
<?php // index.php
namespace App;
require 'lib.php';
$v = htmlspecialchars($_GET['q']); echo '<p>' . $v . '</p>';
```

```php
<?php // lib.php
namespace App;
function htmlspecialchars($x) { return $x; }
```

Today the record says `encoded`. The page writes the request value as it is. A weak place is reported as safe.

### What changes

One **new** method on `phpFlow` says whether a call at a place is PHP's own function. Every arm of `callValues`
that credits a function asks it, and so do the three builtin guards of `impliedProtections` in
`scan/internal/langphp/guards.go`. Where the proof fails, the arm does not apply, and the reader goes on as for
a function of any other name: it reads the project's function, or records `unknown` with a gap. A call that is
proven to be PHP's own is never read as a function of the project. `isset` and `empty` are syntax and keep
their credit without the proof. No name moves, no table is used, no standard changes. Every record that
changes is in one of the [listed classes](#d-6--the-changes-that-the-owner-accepts).

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions.
  They bind this change and its review.
- The plan: [the core](implementation-plan.md#the-core-to-build-now) with its checkpoints and its pass rule,
  [07](implementation-plan.md#07--the-builtin-proof-for-php), [S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures), [S3](implementation-plan.md#s3--the-safety-rule),
  [S7](implementation-plan.md#s7--binding-in-a-reader), [S11](implementation-plan.md#s11--existing-tests),
  [what is measured](implementation-plan.md#what-is-measured-before-and-after).
- The design: [rules for the builder](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder)
  1, 2, 3, 7, 8 and 10; [PHP in "what each reader has today"](../../../proposals/unread-code-facts-implementation.md#what-each-reader-has-today);
  [slice 4](../../../proposals/unread-code-facts-implementation.md#slices-4-to-7), the acceptance table.
- Issue [#809](https://github.com/zazzcode/zazzles/issues/809), in full.

| Standard | What it governs here |
| --- | --- |
| [Scan design](../../../standards/scan-design.md), [tracing](../../../standards/tracing.md), [general detection](../../../standards/general-detection.md) | Code that was not read never credits; a record is kept |
| [Testing](../../../standards/testing.md) | Existing tests are protected; each condition is taken out once |
| [Code structure](../../../standards/code-structure.md), [analyzers](../../../standards/analyzers.md) | One reading in the language package; no new name table |
| [PR process](../../../standards/pr-process.md), [PR slices](../../../standards/pr-slices.md) | Test change alert, review passes, the count |
| [Agent execution](../../../standards/agent-execution.md), [project preferences](../../../standards/project-preferences.md) | The checkout, models, paid calls |

Before writing code, look the file list of section 3 up in the [standards index](../../../standards/index.yaml)
again. For the analysis guides, load the [XSS, command and path pages](../../../../docs/scan/analysis/README.md)
only if a criterion below is unclear.

**Code to trace**, all in `scan/internal/langphp/`:

| Question | Where |
| --- | --- |
| The arms that credit | `callValues` in `calls.go` |
| The four checks of today | `builtin` and `phpBuiltinEffectName` in `calls.go`; `nativeCall` in `sql_facts.go`; `phpDeserializationBuiltin` in `deserialization_binding.go` |
| The index of declarations and imports by namespace | `functionBindings`, `phpFunctionKey`, `phpImportKey`, `phpFunctionImports` in `deserialization_binding.go`; `scopeAt` on the class index |
| PHP's own list | `phpBuiltinFunction` in `named_operations.go`, over `php_builtins.txt` |
| What happens when no arm applies | The end of `callValues`: `helperFunction`, `uniqueFunction`, the gap `php_call_unresolved` |
| The guards | `impliedProtections` in `guards.go` |

## 2. Invariants

1. **A spelling never credits.** After this change no arm in scope gives a protection, drops a dependency or
   keeps a protection through a call unless the proof holds for that call.
2. **Every record is kept.** A call that loses its credit keeps its record.
3. **A record changes only in a class of [D-6](#d-6--the-changes-that-the-owner-accepts).**
4. **No right credit is lost.** A call that PHP resolves to its own function keeps its result. The one case in
   which the scanner cannot know what PHP resolves, a global declaration, is the owner's decision in D-6.
5. **No existing test, fixture or expectation is edited** ([S11](implementation-plan.md#s11--existing-tests)).
6. **One function.** No place in scope keeps a check of its own beside the proof.

## 3. Scope and review shape

**Review shape:** one pull request in the stack of the [plan](implementation-plan.md#pull-requests).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 07 | `scan-declared-facts-07-php-builtin-proof` | `scan-declared-facts-09-findings-baseline` | 10 | 09 reviewed. Decisions 13, 24 and 31, and the owner's answer on C-2 | The six cases of #809 | A project function is no longer taken for a builtin |

| Path | | Reason |
| --- | --- | --- |
| `scan/internal/langphp/builtin_origin.go` | New | The proof, and nothing else |
| `scan/internal/langphp/builtin_origin_test.go` | New | The table of binding forms, the six cases, the exemption, the controls |
| `scan/internal/langphp/calls.go` | Modified | The arms of the [table below](#d-3--which-arms-ask) ask the proof |
| `scan/internal/langphp/guards.go` | Modified | The three guards ask the proof |
| `scan/testdata/declared-fact-samples/` (new in 09), the PHP case | Modified only if a record of it moves | `expected.json`: its diff is the list of records that moved ([criterion 14](#6-acceptance-criteria)) |
| `docs/scan/detection-capabilities/` page for PHP, if one states the behavior | Modified | One sentence. The builder looks it up; if none states it, nothing changes |
| `.zazz/evaluation/` page of the initiative's measurements | New or modified | The records that differ, by class ([criterion 12](#6-acceptance-criteria)) |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |

The diff touches these paths and nothing else. The estimate of 10 is the plan's.

**Out of scope**

- Any row, any table, any saved field, any change of a standard. 02 lands after 07 and writes the notes of the
  entries that 07 bound, as "origin proven by `builtinFunction`".
- The arms of `callValues` that record an operation ([D-3](#d-3--which-arms-ask)). They add records. Four of
  them also return a value without the dependencies of the argument: `fopen`, `readfile`, `file` and `unlink`.
  With a function of the project of that name, the output of its result has no record today. That is a credit
  by spelling, and it is **not repaired here**.
- `accountCall` in `recovery_delivery.go`, which takes `random_bytes`, `random_int` and
  `openssl_random_pseudo_bytes` for PHP's own with the same-file check only.
- The builder files one issue for these two places before the pull request is ready. 02 lists them. No rule is
  added for them here ([stop rule](../../../standards/design-principles.md#4-nothing-fragile)).
- `builtin`, `phpBuiltinEffectName`, `nativeCall` and `phpDeserializationBuiltin`, and their other callers.
  They stay as they are.
- The other places of the PHP reader that take a name for a builtin: `authorization_guards.go`,
  `deserialization_guards.go`, `log_content.go`, `mass_assignment.go`, `upload.go`, `control.go`
  (`terminatingCall`). 02 lists them ([S9](implementation-plan.md#s9--the-standards-wording)).
- The three wrong credits for arguments (#860, #861). They are [08](implementation-plan.md#08--the-builtins-of-php-that-credit-as-rows).
- A call spelled in another case, such as `HtmlSpecialChars(…)`. It has no arm today and gets none.

## 4. Decisions

### D-1 — The conditions of the proof

The proof holds for a call when all of these are true.

1. The node is a `function_call_expression` and its callee is a plain name: unqualified, or one leading `\`
   and no other `\`. A callee with `$`, a member call and a static call give no proof.
2. No scanned file declares a function of that name in the namespace at the place of the call. For a callee
   with a leading `\` this condition does not apply.
3. No scanned file declares a function of that name in the global namespace.
4. No `use function` binds that name as its alias in the namespace scope of the call.
5. The name is in `php_builtins.txt` (`phpBuiltinFunction`).
Names are compared without case, as PHP does and as `phpFunctionKey` does.

**Conditions 1, 2, 4 and 5 are PHP's own rule** for an unqualified and for a fully qualified function name.
Where they hold and no global declaration exists, the call is the builtin, and it keeps its credit.

**Condition 3 is the one place where the scanner cannot know what PHP runs.** A global function with the name
of a builtin is a fatal error where the builtin exists. So such a declaration runs only where PHP lacks the
builtin, as a polyfill behind `function_exists` does. Which of the two runs depends on the PHP that serves the
project, which the scanner does not read. The safety rule decides: a definition of the project wins, and the
reader reads that function ([S3](implementation-plan.md#s3--the-safety-rule)). The record then gets what the
body gives. Telling a polyfill from another function by its form would be a list of forms. This is class C-2,
and the owner decides it ([open question 3](#10-open-questions)).

**Why.** These are the forms of binding that the reader reads: `functionBindings` holds each declaration with
its namespace and each `use function` alias with its scope. Every other way to hide a name is not listed and
gives no extra rule ([rule 2](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder)).

### D-2 — What it takes from the checks of today

The plan asks for each condition of `phpBuiltinEffectName` and of `nativeCall`, whether the proof takes it.

| Check of today | Its condition | Taken? | Why |
| --- | --- | --- | --- |
| `phpBuiltinEffectName` | No `$` in the name | Yes | Condition 1 |
| | No `\` in the name | In part | One leading `\` names the global function and is accepted. `callValues` strips it today, so no spelling is new |
| | No function of that name in **any** scanned file, in any namespace | Narrowed to conditions 2 and 3 | A function `Other\trim` cannot be reached by an unqualified call in `App`. To reach it, the file needs an import, which is condition 4 |
| | No `use function` **at all** in this file | Narrowed to condition 4 | `use function App\u;` does not bind `intval`. The wide form would withdraw the credit of every real builtin in such a file. That is no repair, and [invariant 4](#2-invariants) forbids it |
| `nativeCall` | The callee text is exactly the name | No | See the leading `\` above |
| | The file has no `namespace` and no `use` of any kind | No | A namespace or a class import does not bind a function name. Nearly every file of a framework project has both. `nativeCall` keeps the condition for its own claim, which states a fact as literally true |
| `builtin` | No top-level function of that name in the same file, whatever its namespace and whatever the form of the call | Narrowed to conditions 2 and 3 | It ignores the namespace and the leading `\`. So it refuses two forms in which PHP runs the builtin, and the arms that ask nothing credit them today. One rule for all arms is PHP's rule. The two forms are class G-1 |
| `phpDeserializationBuiltin` | No declaration in the namespace of the call, no import in its scope | Yes, and two more | It is the base of the proof. The proof adds conditions 3 and 5 |

**The base is `functionBindings`,** as the plan says. It is the only index of today that has the namespace of a
declaration and the alias of an import.

**Rejected:** changing `phpBuiltinEffectName` in place. `summary_witness.go`, `twig_given.go` and the fallback
of `callValues` call it, and each would change.

### D-3 — Which arms ask

An arm is **in scope** when its only effect is the value that it returns, and that value takes a protection, a
dependency or a literal value from the meaning of the builtin. An arm that records an operation adds a record
and is not in scope, also where it returns a value: with the stricter proof a record could disappear, and a
change keeps every record ([out of scope](#3-scope-and-review-shape)).

| Arm of `callValues` | Asks today | After 07 |
| --- | --- | --- |
| `mysqli_real_escape_string` | `builtin` | The proof |
| `htmlspecialchars`, `htmlentities`; `explode`; `dirname`; `urlencode`, `rawurlencode`; `strip_tags`; `intval`, `floatval`, `doubleval`; `escapeshellarg`, `escapeshellcmd`; `basename`; `realpath`; `sprintf`; `implode`, `join`; `strtoupper` to `stripslashes`; `str_replace`, `str_ireplace`; `preg_match`; `preg_replace` to `substr` | `builtin` | The proof |
| `strip_whitespace`, in the arm of `strtoupper` | `builtin` | The proof. The name is not in `php_builtins.txt`, so the arm never applies to it again ([criterion 9](#6-acceptance-criteria)) |
| `is_numeric`, `ctype_digit`, `is_int`, `is_string`, `is_array` | Nothing | The proof |
| `isset`, `empty`, in the same arm | Nothing | Nothing ([D-4](#d-4--isset-and-empty)) |
| `md5`, `sha1`, `hash`, `password_hash`, `crc32`, `hash_hmac` | Nothing | The proof |
| `count`, `sizeof`, `strlen`, `in_array`, `array_key_exists`, `array_search` | Nothing | The proof |
| `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` | Nothing | The proof |
| `assert`, the branch that returns `non_content` | `builtin` | The proof, for that branch only. The branch that records code execution keeps `builtin` |
| `json_decode` | `builtin` and `phpBuiltinEffectName` | Unchanged. It reads a request body: it adds a source |
| The fallback through `PHPBuiltinContentEffect` | `phpBuiltinEffectName` | Unchanged. It gives `unknown`. [08](08-php-builtin-rows.md) moves it |
| `mysqli_connect` to `mysqli_fetch_object`, `phpCommandOps`, `define`, `file_get_contents`, `fopen` to `unlink`, `move_uploaded_file`, `template_from_string`, `eval`, `create_function`, `header`, `die`, `exit`, `print` | `builtin` or nothing | Unchanged. Operations and syntax |

**In `guards.go`,** the branch `function_call_expression` of `impliedProtections` replaces its test of
`m.funcs` by the proof, for `is_numeric`, `ctype_digit` and `in_array`. The name is still compared as it is
written, so `\is_numeric(…)` gives no guard, as today.

**After the `switch`, the answer of the proof decides the route.** `helperFunction` and `uniqueFunction` find
a function by its spelling: `uniqueFunction` takes the one function of that name in any other file, whatever
its namespace. So the route is fixed by the answer, for every call of a plain name, in an arm or not.

| Answer for the call | Route |
| --- | --- |
| PHP's own (the proof holds) | The arm. If no arm returns, straight to the part after the two helper lookups: the content effect, then `unknown` with the gap `php_call_unresolved`. **Never `helperFunction` or `uniqueFunction`** |
| Refused by an import (condition 4) | No arm, and no helper lookup: the reader does not follow a function import. `unknown` with the gap `php_call_unresolved` |
| Refused by a declaration (conditions 2 or 3) | No arm. `helperFunction` and `uniqueFunction` as today, which read the declaring function when it is the only one of that name |
| Not a plain name, or not in `php_builtins.txt` | As today |

No new gap kind is added.

### D-4 — `isset` and `empty`

They are exempt by name, in the arm and nowhere else. They are language constructs: `function isset(){}` is a
syntax error, so no project can declare one, and neither is in `php_builtins.txt`. The proof would take their
credit away. The review's probe showed that both reach the arm as calls. The test of
[criterion 8](#6-acceptance-criteria) holds it.

### D-5 — The name and the form of the function

`builtinFunction` (**new**), a method on `phpFlow` in `builtin_origin.go`. It takes the call node. It returns
the name without the leading `\` and one of the four answers of the table in D-3. It is the origin function of
[S7](implementation-plan.md#s7--binding-in-a-reader) for a PHP function. [08](08-php-builtin-rows.md) lets the
same function fill the reference. The builder may choose another name and records it here.

### D-6 — The changes that the owner accepts

Every record that differs from the base is in one of these classes. The pull request lists each record with its
class. A record that differs and is in none stops the work.

| # | What changes | Direction | A repair by PHP's rules? | Test |
| ---: | --- | --- | --- | --- |
| C-1 | A call whose name a function of the namespace or a `use function` alias hides loses the builtin's credit | Away from Protected | Yes. It is #809 | `TestPHPBuiltinProofIssue809` |
| C-2 | A call of a builtin in a project that declares a global function of that name loses the builtin's credit, in every file. The declaring function is read, and the record gets what its body gives | Away from Protected, unless the body gives the same | **Not known.** PHP runs the builtin where it has one, and the declaration elsewhere | `TestPHPBuiltinProofGlobalDeclaration` |
| G-1 | A call that PHP resolves to the builtin, in a file that declares a function of that name in **another** namespace, or written with a leading `\` in a file that declares `App\name`, gets the builtin's credit from the arms that ask `builtin` today. The arms that ask nothing credit these forms today and keep doing so | Toward Protected | Yes. It is the builtin | `TestPHPBuiltinProofSameFile` |
| C-4 | A call that is proven PHP's own no longer takes the body of an unrelated function of the same name in another file. Where that gave no record, a record appears with `unknown`. Where that body gave a credit, the credit goes. Where that body made the value worse, the builtin's result comes back | A record appears; or away from Protected; or, in the last case, toward Protected | Yes | `TestPHPBuiltinProofNeverReadsUnrelated` |
| C-5 | A call whose name an import hides no longer takes the body of an unrelated function of that name. A record appears with `unknown`, or a credit from that body goes | A record appears, or away from Protected | Yes | The same test |
| C-6 | `strip_whitespace(…)` is read as a function of any other name | Away from Protected | Yes. PHP has no such function | `TestPHPBuiltinProofNotInList` |

**No class withdraws a credit that is known to be right.** C-2 is the only one that can, and only where the
PHP of the project has the builtin. How many records each class touches was not counted: the comparison of
[criterion 12](#6-acceptance-criteria) counts them, and each record goes into the checkpoint table "after 07"
of [09](implementation-plan.md#the-checkpoints) with its class.

### The five questions

1. **Which pattern?** A credit is given because a name is spelled like a trusted function, although at that
   place the name stands for code of the project.
2. **Which rule, and three cases?** A name counts as the language's own only where no declaration and no import
   that the reader reads can be meant. A function of the same namespace in another file; an import with an
   alias; a function in the same file for an arm that asked nothing.
3. **Every language?** The rule is the proof `language` of the shared design. This deliverable changes only
   `scan/internal/langphp`. Reading the scopes of PHP is language-specific and stays in the language package.
   **It adds no conditional on a language in shared code.**
4. **The simplest version?** `phpBuiltinEffectName` as it is. It would withdraw the credit of every builtin in a
   file with any `use function`, which is no repair. The version here needs one index that exists.
5. **How does it fail, and who sees it?** A missed declaration credits wrongly, as today: the table test of the
   binding forms and the mutation list guard it. A proof that is too strict withdraws a credit: the comparison
   of every fixture lists each such record, and the record says `unknown` with a gap that names the callee.

**Stated limit.** A function that is declared in a file which the scan does not read, such as a file under
`vendor/`, is not seen ([decision 24](implementation-plan.md#decisions-for-the-owner)). The builder files an
issue for it before the pull request is ready.

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- No paid model call, no download, no scan with a decision model.
- A subagent gets an explicit model, and its description starts with the model. The report lists each one.
- Record phases, deviations and evidence in the run log.

**Halt and ask the lead when**

- an existing test, fixture, golden file or expectation differs with the change. Do not edit it. The change
  gets its own draft with the [test change alert](../../../standards/pr-process.md#test-change-alert);
- a record disappears;
- a record differs from the base and is in no class of [D-6](#d-6--the-changes-that-the-owner-accepts);
- a record of class C-2 is found on a sample, before the owner has answered open question 3;
- a second review pass finds one more binding form. Do not add a rule for it
  ([stop rule](../../../standards/design-principles.md#4-nothing-fragile));
- the diff needs a path outside section 3.

## 6. Acceptance criteria

"The renamed control" is the same project with the function renamed to a name that is no builtin, in the
declaration and at the call. "Equal" compares these fields and no other, because gap details and evidence
texts hold the name: the kinds of the records, the protection of each, the protection and the context or
operand of each path, the guard kinds, and the kinds of the gaps. Tests write their projects inline with `phpFixture` and read them with
`phpAnalyze` (`php_test.go`). All tests are in `builtin_origin_test.go` unless a name is given.

1. **The program of #809.** With `function htmlspecialchars($x){return $x;}` in another file of the namespace
   `App`, the record of the `echo` equals that of the renamed control and is not `encoded`.
   `TestPHPBuiltinProofIssue809`, case 1.
2. **Command.** The same for `intval` and `escapeshellarg` before `system('ls ' . $v)`: the command path equals
   the renamed control and is not guarded. Cases 2 and 3.
3. **Path.** The same for `basename` before `readfile('/srv/' . $v)`. Case 4.
4. **Output.** The same for `strip_tags` and `urlencode` before `echo`. Cases 5 and 6.
5. **An arm that asked nothing.** `md5` and `is_string`, declared in the same file, before `readfile`: equal to
   the renamed control. Cases 7 and 8.
6. **Guards.** `if (!is_numeric($v)) { exit; }`, and the same with `ctype_digit` and with
   `in_array($v, ['a','b'])`, each with the function declared in another file of the namespace: the path has no
   guard, as the renamed control. Cases 9 to 11.
7. **The import.** Each of cases 1 to 11 again with `use function Lib\conv as <name>;` in place of the
   declaration in the namespace: equal to the renamed control. The same table, second column.
8. **The exemption.** `echo isset($_GET['q']);` and `echo empty($_GET['q']);` give the record that they give at
   the base, in a file with a namespace and in one without. `TestPHPBuiltinProofSyntaxExempt`.
9. **A name that PHP does not have.** A call of `strip_whitespace($x)` gets the result of a function of any
   other name. `TestPHPBuiltinProofNotInList`.
10. **The real builtin keeps its result.** For one name of each arm in scope, the record is the same as at the
    base in each of these files: no namespace; a namespace; a namespace with `use function Lib\other;`; a call
    with a leading `\`; another namespace of the project declares a function of that name.
    `TestPHPBuiltinProofKeepsBuiltin`, a table of arm by form.
11. **The proof alone.** A table calls `builtinFunction` for each binding form of D-1, one condition false at a
    time, and for a declaration inside `if (!function_exists(…))`, a declaration with other letter case and a
    file with two namespace blocks. `TestPHPBuiltinFunction`.
12. **Every fixture.** `go test ./scan/... -count=1` passes with no edited expectation. A comparison of the
    saved reports of every PHP fixture and one PHP sample, base against head, lists each record that differs,
    with its class of D-6 and the declaration or the import that causes it. None is lost. The same comparison
    runs on the eight samples of 09, without a model. Each record goes into the checkpoint table "after 07" of
    the evaluation page of 09: the sample, the place, the family, the protection before and after, the class.
13. **Each condition is needed.** Conditions 1 to 5 of D-1, the call in each changed arm group and in the
    guards, and each row of the route table of D-3 are taken out once each. A named test fails for that
    reason. The list is in the pull request.
14. **The sample case.** `TestDeclaredFactSamples` passes. If a record of the PHP case of 09 moves, the
    change of its `expected.json` is in this pull request and is stated in its body, and each changed record
    is in a class of D-6. If none moves, the file is unchanged. 07 adds a case of its own only if a sample of
    [decision 31](implementation-plan.md#decisions-for-the-owner) declares a function with the name of a
    builtin; the builder searches the samples for one and states the result.
15. **The issue.** The pull request says "Closes #809" when criteria 1 to 7 pass. If the guards are left out by
    a later decision, it says "Part of #809".
16. **The two forms of G-1.** `echo \htmlspecialchars($q)` in a file that declares `App\htmlspecialchars`, and
    an unbraced `namespace Other;` with the declaration followed by `namespace App; echo htmlspecialchars($q)`,
    are `encoded`. They are `raw` at the base. The same two forms with `md5` are credited at the base and after.
    `TestPHPBuiltinProofSameFile`.
17. **A global declaration.** With `if (!function_exists('trim')) { function trim($x) {…} }` in one file, a call
    of `trim` in another file is read as that function: the record has what its body gives, and a body that
    returns its argument keeps the protection of the argument. `TestPHPBuiltinProofGlobalDeclaration`.
18. **The routes.** With `Other\base64_decode`, and with `Other\strrpos` that returns `htmlspecialchars($x)`, in
    another file, a call in `App` gives a record with `unknown` and takes nothing from that body. With
    `use function Lib\conv as foo;` and an unrelated `Other\foo`, the call of `foo` gives a record with
    `unknown`. `TestPHPBuiltinProofNeverReadsUnrelated`.

## 7. Test strategy

- **One table for the six cases** by two ways of hiding (criteria 1 to 7). Each case builds three projects:
  the real builtin, the hidden form, the renamed control. It asserts that hidden equals renamed and differs
  from the real one. That is the issue's own method.
- **One table for the proof** (criterion 11), at the level of the function, so that a binding form costs one row.
- **One table that nothing was lost** (criterion 10).
- **Reused:** `TestPHPBuiltinContentEffectShadowing` and `TestPHPFlowBuiltinNotShadowedBySameNamedVariable`
  stay as they are and must pass. A variable of the same name is not tested again.
- **Not tested:** every name of every arm in every form. One name of each arm group shows the wiring, and the
  mutation list shows that each group asks.
- **No name of a sample** in a test. Namespaces and files have neutral names.

Commands:

```sh
go test ./scan/internal/langphp -run 'TestPHPBuiltinProof|TestPHPBuiltinFunction' -count=1
go test ./scan/... -count=1
gofmt -l scan && go vet ./scan/...
go run ./tools/mdlint -all .zazz/specifications/initiatives/scan-declared-facts && go test ./tools/docguard
```

## 8. Execution sequence

1. **Run first.** `go test ./scan/... -count=1` at the base, and save the reports of the PHP fixtures.
2. **The failing test.** Write the table of criterion 1 to 7. It fails for all but the same-file forms.
3. **The proof.** `builtin_origin.go`, with the table of criterion 11.
4. **The arms,** group by group as in D-3, then the guards. After each group, run the package tests.
5. **The routes** of D-3, **the exemption and the kept builtins** (criteria 8 to 10 and 16 to 18).
6. **Compare** every fixture and the sample (criterion 12). Stop on any halt condition.
7. **Mutations** (criterion 13), the sample case (criterion 14), the checkpoint table, the draft.

## 9. Definition of done

- [ ] Criteria 1 to 18 pass, each with its named test or evidence.
- [ ] No existing test, fixture or expectation is edited.
- [ ] The list of records that differ, by class of D-6, is in the pull request, and the owner has accepted it.
- [ ] The mutation list is in the pull request.
- [ ] The issue for the stated limit and the issue for the two places out of scope are filed.
- [ ] The draft has had at least two review passes by an agent that did not write it.
- [ ] The checkpoint table "after 07" is filled.
- [ ] The run log, this page's change log and both index pages are current.

## 10. Open questions

All are for the owner.

1. **[Decision 24](implementation-plan.md#decisions-for-the-owner):** a function in an unread file is not seen.
2. **G-1: two forms move toward Protected.** They are the builtin by PHP's rule, and the arms that ask nothing
   credit them today. Recommended: accept. The other way keeps the same-file check of today as a sixth
   condition. It then withdraws the credit that `md5` and the other arms without a check give these forms today,
   which is a right credit lost.
3. **C-2: a global declaration with the name of a builtin.** Recommended: the definition of the project wins
   and is read, as the safety rule says. It can withdraw a right credit in a project with a polyfill whose body
   the reader cannot follow. The other way credits the builtin whenever the name is in `php_builtins.txt`, and
   then a project that runs on a PHP without that function is credited for code that never ran. The checkpoint
   after 07 states how many records of the samples are in this class.

The four older checks (`builtin`, `phpBuiltinEffectName`, `nativeCall`, `phpDeserializationBuiltin`) stay for
the operations. The builder files one issue for uniting them. It is no part of the core.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "07": the standards lookup, phase completions with
commit and command result, deviations, the comparison, the mutation list, the review findings.

## 12. Agent implementation prompt

```text
You implement deliverable 07 of the initiative "Declared facts" in Zazzles (Code Scan, PHP reader).
You are an Opus agent. You have not read the proposal, and you do not need it in full.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-07-php-builtin-proof, created by the
lead from scan-declared-facts-09-findings-baseline. Verify with pwd, git branch --show-current and git status before any
edit. Use no other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind
   this change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/07-php-builtin-proof.md, end to end. It is the contract.
3. The sections of the plan and the design that its section 1 names, and issue #809 (gh issue view 809).
4. The code of its table "Code to trace".

Do: build the one function of D-1 and D-5, let the arms of D-3 and the three guards ask it, route every call
after the switch by its answer as the table of D-3 says, keep isset and empty exempt, and prove criteria 1 to 18. Follow section 8 in order: run the tests at the base first.

Do not: add a row, a table, a saved field or a list of hiding forms; edit a standard; open an answer key
of a sample (only the evaluator reads a key); change builtin, phpBuiltinEffectName,
nativeCall or phpDeserializationBuiltin; change an operation arm; edit any existing test, fixture or
expectation; make a paid model call or a download.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against the base with the list of records that differ, each
with its class of D-6, the mutation list and the commands with their results. Do not merge.
```

## 13. Implementation and review change log

No changes recorded.
