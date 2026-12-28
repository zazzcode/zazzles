# Declared facts 07 — The builtin proof for PHP

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-07-php-builtin-proof`
**Initiative:** [Declared facts](index.md), deliverable 07 of the
[implementation plan](implementation-plan.md#the-existing-contracts), second in [the core](implementation-plan.md#the-existing-contracts)
**Deliverable:** one question in the PHP reader, whether a called name is PHP's own function at that place,
used by every place of `callValues` and `guards.go` that credits a builtin
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree; this deliverable is one branch and one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "07" · **Tracking:** the run log only
**Implementation:** one Opus implementer. Review by Opus; Fable if a second pass finds one more hidden form
([the plan's table](implementation-plan.md#specifications-to-write))

[Status: rework needed](#status-rework-needed) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [Records that move](#d-6--the-one-class-of-records-that-move) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function and test named here was read in this checkout at
`fb85dfe7b`. A name that does not exist yet is marked **new**. Nothing here was run: no test, no scan.

## Status: rework needed

**A contract of track 2 that needs rework before it is built (T2-5), as of the new plan on 2026-12-28.** Written for the earlier plan, which is in git at commit `e5306342e`.

The new plan changes one behavior at a time, after the names are centralized. This proof uses no
table, so it does not wait for track 1.
See [the existing contracts](implementation-plan.md#the-existing-contracts) in the new plan.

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

07 does one thing. A crediting arm asks one **new** question before it credits: is this name, at this place,
PHP's own function by PHP's rule for resolving a function name? `callValues` asks it in every arm that
credits, and so do the three builtin guards of `impliedProtections` in `scan/internal/langphp/guards.go`.

- **Yes:** the arm does what it does today.
- **No:** the arm does not apply. The call is then handled exactly as a call whose name is in no arm is handled
  today. 07 changes none of those routes and adds none.

So every record that moves is one where an arm credited by a spelling and no longer does.
`isset` and `empty` are syntax and keep their credit without the question. No name moves, no table is used,
no standard changes.

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions.
  They bind this change and its review.
- The plan: [the core](implementation-plan.md#the-existing-contracts) with its checkpoints and its pass rule,
  [07](implementation-plan.md#the-existing-contracts), [S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures), [S3](implementation-plan.md#the-existing-contracts),
  [S7](implementation-plan.md#the-existing-contracts), [S11](implementation-plan.md#the-existing-contracts),
  [what is measured](implementation-plan.md#findings-metrics).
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

1. **A spelling never credits.** No arm in scope applies unless the answer is yes for that call.
2. **07 only refuses.** An arm that does not apply today does not apply after 07. Every check that an arm makes
   today stays, and the question is asked beside it.
3. **No route changes.** `helperFunction`, `uniqueFunction`, the content effect and the unresolved fallback
   are not edited. What a refused call gets is what a call of an unlisted name gets today.
4. **No right credit is lost where the scanner can know it.** A call that PHP resolves to its own function
   keeps its result. The one exception is a global declaration, which is the owner's decision
   ([D-6](#d-6--the-one-class-of-records-that-move)).
5. **No existing test, fixture or expectation is edited** ([S11](implementation-plan.md#the-existing-contracts)).

## 3. Scope and review shape

**Review shape:** one pull request in the stack of the [plan](implementation-plan.md#pull-requests).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 07 | `scan-declared-facts-07-php-builtin-proof` | `scan-declared-facts-09-findings-baseline` | 10 | 09 reviewed. Decisions 13, 24, 31 and 37 | The six cases of #809, and no changed route | An arm no longer credits a name that is not PHP's own at that place |

| Path | | Reason |
| --- | --- | --- |
| `scan/internal/langphp/builtin_origin.go` | New | The question, and nothing else |
| `scan/internal/langphp/builtin_origin_test.go` | New | The table of binding forms, the six cases, the outcomes, the exemption, the controls |
| `scan/internal/langphp/calls.go` | Modified | The arms of the [table below](#d-3--which-arms-ask) ask the question |
| `scan/internal/langphp/guards.go` | Modified | The three guards ask the question |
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
- `builtin`, `phpBuiltinEffectName`, `nativeCall` and `phpDeserializationBuiltin`, and their callers. They
  stay as they are, also in the arms in scope.
- **The routes for a name that no arm takes.** They are wrong in three ways today, for any name, and 07
  repairs none. The builder files one issue for them before the pull request is ready:
  `uniqueFunction` takes the one function of that name in another file, whatever its namespace;
  `helperFunction` takes a function of the same file, whatever its namespace; and neither follows a
  `use function` import to its target or finds a function that is declared inside an `if`.
- The other places of the PHP reader that take a name for a builtin: `authorization_guards.go`,
  `deserialization_guards.go`, `log_content.go`, `mass_assignment.go`, `upload.go`, `control.go`
  (`terminatingCall`). 02 lists them ([S9](implementation-plan.md#the-standards)).
- The three wrong credits for arguments (#860, #861). They are [08](implementation-plan.md#the-existing-contracts).
- A call spelled in another case, such as `HtmlSpecialChars(…)`. It has no arm today and gets none.

## 4. Decisions

### D-1 — The question

`builtinFunction` (**new**), a method on `phpFlow` in `builtin_origin.go`, takes a call node. It returns the
name without a leading `\`, and yes or no. It answers yes when all of these hold.

1. The node is a `function_call_expression` and its callee is a plain name: unqualified, or one leading `\`
   and no other `\`.
2. The name is in `php_builtins.txt` (`phpBuiltinFunction`).
3. No scanned file declares a function of that name in the global namespace.
4. For an unqualified callee: no scanned file declares a function of that name in the namespace at the place
   of the call, and no `use function` binds that name as its alias in the namespace scope of the call.

Names are compared without case, as PHP does and as `phpFunctionKey` does.

**This is PHP's rule.** A name with a leading `\` is the global function: neither a namespace nor an import
can change it, so condition 4 does not apply to it. An unqualified name is the function of an import, else of
the current namespace, else the global one.

**Condition 3 is the one place where the scanner cannot know what PHP runs.** A global function with the name
of a builtin is a fatal error where the builtin exists. So such a declaration runs only on a PHP that lacks
the builtin, as a polyfill behind `function_exists` does. Which of the two runs depends on the PHP that serves
the project, which the scanner does not read. So the answer is no: the name is not provably PHP's own. The
index sees a declaration at any depth, also inside `if (!function_exists(…))`.
[D-6](#d-6--the-one-class-of-records-that-move) says what this costs, and the owner decides it.

**The base is `functionBindings`** in `deserialization_binding.go`. It holds each declaration with its
namespace and each `use function` alias with its scope, from every scanned file. These are the forms of
binding that the reader reads. No other way to hide a name gets a rule
([rule 2](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder)).

### D-2 — Beside the checks of today, not in place of them

| Check of today | Where it stays | Why the question is still needed, or why the check is |
| --- | --- | --- |
| `builtin`: no top-level function of that name in the same file, whatever its namespace and whatever the form of the call | In every arm that asks it today, unchanged | It refuses two forms in which PHP runs the builtin: `\name(…)` in a file that declares `App\name`, and a call in `App` in a file that also declares `Other\name`. Taking it out would let those arms credit where they do not today. 07 only refuses, so it stays. The arms that ask nothing today do not get it: they credit these forms today, rightly |
| `phpBuiltinEffectName` | In the `json_decode` arm and the fallback, unchanged | It knows no namespace and no alias, and it counts any `use function` of the file. As the question it would withdraw the credit of every builtin in such a file |
| `nativeCall` | In `sql_facts.go`, unchanged | It also refuses a file with a namespace or an import. As the question it would withdraw most credits of a modern project |
| `phpDeserializationBuiltin` | Its callers, unchanged | It is the same rule without conditions 2 and 3. The question is built from the same index |

**What this gives up.** One function for every arm: an arm that asks `builtin` today asks two things after 07.
And the right credit of the two forms above, in the arms that ask `builtin`: they stay as today, not credited.
Uniting the checks is a change of its own, with its own list of records that move toward Protected.

### D-3 — Which arms ask

An arm is **in scope** when what it gives takes a protection, a dependency or a literal value from the
meaning of the builtin: the value that it returns, or, for `preg_match`, the matches that it binds. An arm that records an operation adds a record
and is not in scope, also where it returns a value: with the stricter proof a record could disappear, and a
change keeps every record ([out of scope](#3-scope-and-review-shape)).

| Arm of `callValues` | Asks today | After 07 |
| --- | --- | --- |
| `mysqli_real_escape_string` | `builtin` | `builtin` and the question |
| `htmlspecialchars`, `htmlentities`; `explode`; `dirname`; `urlencode`, `rawurlencode`; `strip_tags`; `intval`, `floatval`, `doubleval`; `escapeshellarg`, `escapeshellcmd`; `basename`; `realpath`; `sprintf`; `implode`, `join`; `strtoupper` to `stripslashes`; `str_replace`, `str_ireplace`; `preg_match`; `preg_replace` to `substr` | `builtin` | `builtin` and the question |
| `strip_whitespace`, in the arm of `strtoupper` | `builtin` | `builtin` and the question. The name is not in `php_builtins.txt`, so the arm never applies to it again ([criterion 8](#6-acceptance-criteria)) |
| `is_numeric`, `ctype_digit`, `is_int`, `is_string`, `is_array` | Nothing | The question |
| `isset`, `empty`, in the same arm | Nothing | Nothing ([D-4](#d-4--isset-and-empty)) |
| `md5`, `sha1`, `hash`, `password_hash`, `crc32`, `hash_hmac` | Nothing | The question |
| `count`, `sizeof`, `strlen`, `in_array`, `array_key_exists`, `array_search` | Nothing | The question |
| `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` | Nothing | The question |
| `assert`, the branch that returns `non_content` | `builtin` | `builtin` and the question, for that branch only. The branch that records code execution keeps `builtin` alone |
| `json_decode` | `builtin` and `phpBuiltinEffectName` | Unchanged. It reads a request body: it adds a source |
| The fallback through `PHPBuiltinContentEffect` | `phpBuiltinEffectName` | Unchanged. It gives `unknown`. [08](08-php-builtin-rows.md) moves it |
| `mysqli_connect` to `mysqli_fetch_object`, `phpCommandOps`, `define`, `file_get_contents`, `fopen` to `unlink`, `move_uploaded_file`, `template_from_string`, `eval`, `create_function`, `header`, `die`, `exit`, `print` | `builtin` or nothing | Unchanged. Operations and syntax |

**In `guards.go`,** the branch `function_call_expression` of `impliedProtections` keeps its test of `m.funcs`
and asks the question beside it, for `is_numeric`, `ctype_digit` and `in_array`. The name is still compared as
it is written, so `\is_numeric(…)` gives no guard, as today.

**When the answer is no,** the arm is left as if its name were not in the `switch`, and the code after the
`switch` runs as it does today. Nothing there is edited. No gap kind is added.

### D-4 — `isset` and `empty`

They are exempt by name, in the arm and nowhere else. They are language constructs: `function isset(){}` is a
syntax error, so no project can declare one, and neither is in `php_builtins.txt`. The question would take their
credit away. The review's probe showed that both reach the arm as calls. The test of
[criterion 7](#6-acceptance-criteria) holds it.

### D-5 — One function, and what 08 does with it

`builtinFunction` is the origin function of [S7](implementation-plan.md#the-existing-contracts) for a PHP
function. In 07 it answers yes or no. 08 lets the same function fill the reference. The builder may choose
another name and records it here.

### D-6 — The one class of records that move

**A record moves only where an arm in scope applied at the base and the answer is now no.** What the record
then is, is what today's code gives a call of a name that is in no arm. The pull request lists each record with
the declaration or the import that makes the answer no, and with its outcome.

| Why the answer is no | What today's code does with such a call | Outcomes that the review's probes showed |
| --- | --- | --- |
| A function of the call's namespace is declared, at the top level of another file, and it is the only function of that name in the other files | `uniqueFunction` reads it | The record has what the body gives. A body that returns its argument: the credit goes, which is #809. A body that returns a constant: **the record goes.** A body that escapes: the record can move toward Protected. A body with a sink: **a record appears** |
| The same, declared in the same file | `helperFunction` reads it. The arms that ask `builtin` do this today | No move in those arms. In an arm that asks nothing, as the row above |
| An import binds the name as its alias | Nothing follows the import. `unknown` with the gap `php_call_unresolved` | The credit goes |
| A global declaration at the top level of another file | `uniqueFunction` reads it | As the first row |
| A global declaration inside an `if`, such as a polyfill | Nothing finds it: the reader indexes top-level functions only. `unknown` with the gap | The credit goes, in every file of the project |
| The name is not PHP's: `strip_whitespace` | As any other name | The credit goes |

**Where today's route is wrong, the outcome is wrong in the same way,** and 07 does not repair it
([out of scope](#3-scope-and-review-shape)): a function of another namespace with the same name, in the same
file or as the only one in another file, is read in place of the right one.

**Three statements of the plan that this corrects.** "Records leave Protected, and each is a repair": most
do, but a record can also go, appear or move toward Protected, each by reading the project's function. "None
moves toward Protected": one outcome does. "No record is lost": a record goes where the function that hides
the builtin returns nothing of the request.

**The global declaration, in true words** ([decision 37](implementation-plan.md#decisions-for-the-owner)).
Where the PHP of the project has the builtin, the builtin runs and its credit is right. 07 withdraws it all
the same, in every file, because the scanner cannot know that PHP. A top-level declaration is then read. A
declaration inside `function_exists`, which is the usual polyfill, is **not read**: the record is `unknown`
with a gap. The checkpoint after 07 states how many records of the samples this touches.

### The five questions

1. **Which pattern?** A credit is given because a name is spelled like a trusted function, although at that
   place the name stands for code of the project.
2. **Which rule, and three cases?** A name counts as the language's own only where no declaration and no import
   that the reader reads can be meant. A function of the same namespace in another file; an import with an
   alias; a function in the same file for an arm that asked nothing.
3. **Every language?** The rule is the proof `language` of the shared design. This deliverable changes only
   `scan/internal/langphp`. Reading the scopes of PHP is language-specific and stays in the language package.
   **It adds no conditional on a language in shared code.**
4. **The simplest version?** This one: one question beside the checks of today, and no change of a route. A
   simpler question, `phpBuiltinEffectName` as it is, would withdraw the credit of every builtin in a file with
   any `use function`. An earlier draft also changed the routes after a refusal, and two reviews found five
   more forms in it.
5. **How does it fail, and who sees it?** A missed declaration credits wrongly, as today: the table test of the
   binding forms and the mutation list guard it. A question that is too strict withdraws a credit: the
   comparison of every fixture and sample lists each record that moved, with the reason for the no.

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
- a record differs from the base and is not a call where an arm in scope applied at the base and the answer is
  now no;
- an arm applies after 07 where it did not at the base;
- a record moves because of a global declaration on a sample, before the owner has answered decision 37;
- a review pass finds one more form. Do not add a rule for it
  ([stop rule](../../../standards/design-principles.md#4-nothing-fragile));
- the diff needs a path outside section 3, or an edit of a route after the `switch`.

## 6. Acceptance criteria

Tests write their projects inline with `phpFixture` and read them with `phpAnalyze` (`php_test.go`). All tests
are in `builtin_origin_test.go`. "The renamed control" is the same project with the function renamed to a name
that is no builtin, in the declaration and at the call. "Equal" compares these fields and no other, because
gap details and evidence texts hold the name: the kinds of the records, the protection of each, the protection
and the context or operand of each path, the guard kinds, and the kinds of the gaps.

1. **The question.** `TestPHPBuiltinFunction` calls `builtinFunction` on a table of calls and expects yes or
   no for each: an unqualified call and a `\` call with no declaration (yes); a declaration in the namespace of
   the call, in another file (no); a declaration in another namespace only (yes); an import with that alias
   (no); `\name` under such an import (yes); `\name` in a file that declares `App\name` (yes); a global
   top-level declaration (no); a global declaration inside `if (!function_exists(…))` (no); a declaration
   with other letter case (no); two namespace blocks in one file, each asked; a name that is not in
   `php_builtins.txt` (no); a callee with `$`, a member call and `Ns\name` (no).
2. **The six cases of #809, hidden by a declaration.** With the function declared in another file of the
   namespace `App` and returning its argument: `htmlspecialchars` before `echo`; `intval` and `escapeshellarg`
   before `system('ls ' . $v)`; `basename` before `readfile('/srv/' . $v)`; `strip_tags` and `urlencode`
   before `echo`; `md5` and `is_string` declared in the same file before `readfile`. Each is equal to its
   renamed control and differs from the real builtin. `TestPHPBuiltinProofIssue809`.
3. **The guards.** `if (!is_numeric($v)) { exit; }`, and the same with `ctype_digit` and with
   `in_array($v, ['a','b'])`, each with the function declared in another file of the namespace: the path has
   no guard. `TestPHPBuiltinProofGuards`.
4. **Hidden by an import.** `use function Lib\conv as htmlspecialchars;` and `echo htmlspecialchars($q)`: the
   record is `unknown` with the gap `php_call_unresolved`. The same for one arm that asks nothing today.
   `TestPHPBuiltinProofImport`.
5. **The outcomes of reading the project's function.** With `App\htmlspecialchars` that returns a constant:
   no record. With `App\trim` that returns `\htmlspecialchars($x)`: `encoded`. With `App\trim` that calls
   `system`: a command record. With `App\preg_match` that fills `$m`, then `echo $m[1]`: no record of the
   arm's capture. Each of the four is equal to its renamed control. `TestPHPBuiltinProofOutcomes`.
6. **A global declaration.** With a top-level `function trim($x) { return $x; }` in another file of a project
   without namespaces, `echo trim($q)` is equal to its renamed control. With the same function inside
   `if (!function_exists('trim'))`, the record is `unknown` with the gap `php_call_unresolved`.
   `TestPHPBuiltinProofGlobalDeclaration`.
7. **The exemption.** `echo isset($_GET['q']);` and `echo empty($_GET['q']);` give the record that they give at
   the base, in a file with a namespace and in one without. `TestPHPBuiltinProofSyntaxExempt`.
8. **A name that PHP does not have.** `echo strip_whitespace($q)` is equal to `echo frob($q)`.
   `TestPHPBuiltinProofNotInList`.
9. **The real builtin keeps its result.** For one name of each arm group of D-3, the record is the same as at
   the base in each of these files: no namespace; a namespace; a namespace with `use function Lib\other;`; a
   call with a leading `\`; a call with a leading `\` under `use function Lib\conv as <name>;`; another
   namespace of the project declares a function of that name in another file.
   `TestPHPBuiltinProofKeepsBuiltin`, a table of arm by form.
10. **07 only refuses.** `echo \htmlspecialchars($q)` in a file that declares `App\htmlspecialchars`, and an
    unbraced `namespace Other;` with the declaration followed by `namespace App; echo htmlspecialchars($q)`,
    are `raw`, as at the base. The same two forms with `md5` are credited, as at the base.
    `TestPHPBuiltinProofOnlyRefuses`.
11. **No route changed.** Each of these gives the same records as at the base: an ordinary import whose target
    has a sink (`use function Lib\run_it; run_it($q);`); an ordinary import whose target returns its argument;
    `strrpos($q, 'x')` with an unrelated `Other\strrpos` in another file that calls `system`; the same with
    `Other\strrpos` in the same file. The expected records are those of the base, written into the test.
    `TestPHPBuiltinProofRoutesUnchanged`. And the diff of `calls.go` has no changed line after the `switch` of
    the transforms.
12. **Every fixture and sample.** `go test ./scan/... -count=1` passes with no edited expectation. A
    comparison of the saved reports of every PHP fixture and of the eight samples of 09, without a model, base
    against head, lists each record that differs: the place, the arm, the declaration or the import that makes
    the answer no, and the outcome of D-6. Each goes into the checkpoint table "after 07" of the evaluation
    page of 09.
13. **Each condition is needed.** Conditions 1 to 4 of D-1, the exception of condition 4 for a leading `\`,
    and the question in each changed arm group and in the guards are taken out once each. A named test fails
    for that reason. The list is in the pull request.
14. **The sample case.** `TestDeclaredFactSamples` passes. If a record of the PHP case of 09 moves, the
    change of its `expected.json` is in this pull request and is stated in its body. If none moves, the file is
    unchanged. 07 adds a case of its own only if a sample of
    [decision 31](implementation-plan.md#decisions-for-the-owner) declares a function with the name of a
    builtin; the builder searches the samples for one and states the result.
15. **The issue.** The pull request says "Closes #809" when criteria 2 to 4 pass.

## 7. Test strategy

- **One table for the question** (criterion 1), at the level of the function, so that a binding form costs
  one row.
- **Tables of whole programs** for what a record then is (criteria 2 to 6 and 8). Each case with a renamed
  control builds both projects and compares the named fields. The programs are those of #809 and of the two
  reviews.
- **Tables that nothing else moved** (criteria 9 to 11). Their expectations are the records of the base.
- **Reused:** `TestPHPBuiltinContentEffectShadowing` and `TestPHPFlowBuiltinNotShadowedBySameNamedVariable`
  stay as they are and must pass.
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

1. **Run first.** `go test ./scan/... -count=1` at the base. Save the reports of the PHP fixtures and of the
   samples. Write criteria 10 and 11 now, with the records of the base as their expectations: they pass.
2. **The failing tests.** Criteria 2 to 6 and 8.
3. **The question.** `builtin_origin.go`, with the table of criterion 1.
4. **The arms,** group by group as in D-3, then the guards. After each group, run the package tests.
5. **The exemption and the kept builtins** (criteria 7 and 9).
6. **Compare** every fixture and sample (criterion 12). Stop on any halt condition.
7. **Mutations** (criterion 13), the sample case (criterion 14), the checkpoint table, the draft.

## 9. Definition of done

- [ ] Criteria 1 to 15 pass, each with its named test or evidence.
- [ ] No existing test, fixture or expectation is edited.
- [ ] The list of records that differ, each with its reason and its outcome, is in the pull request, and the
      owner has accepted it.
- [ ] The mutation list is in the pull request.
- [ ] Three issues are filed: the function in an unread file, the two other places that credit by a name,
      and the routes for a name that no arm takes.
- [ ] The draft has had at least two review passes by an agent that did not write it.
- [ ] The checkpoint table "after 07" is filled.
- [ ] The run log, this page's change log and both index pages are current.

## 10. Open questions

All are for the owner.

1. **[Decision 24](implementation-plan.md#decisions-for-the-owner):** a function in an unread file is not seen.
2. **[Decision 37](implementation-plan.md#decisions-for-the-owner), asked again in true words.** A project
   declares a global function with the name of a builtin. 07 then withdraws the builtin's credit for that name
   in every file. A top-level declaration is read. A polyfill inside `function_exists` is not read, and the
   record is `unknown` with a gap. Where the project's PHP has the builtin, that is a right credit lost.
   Recommended: accept, and read the count at the checkpoint after 07. The other way credits the builtin
   whenever the name is PHP's, and then a project on a PHP without that function is credited for code that
   never ran.
3. **The outcomes of [D-6](#d-6--the-one-class-of-records-that-move):** a record can go, appear or move toward
   Protected when the project's function is read. Each is today's result for that function under another
   name. Recommended: accept, and correct the three sentences of the plan.
4. **Decision 36 is no longer asked.** The two forms stay as they are today.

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

Do: build the one function of D-1, let the arms of D-3 and the three guards ask it beside the checks that
they have, keep isset and empty exempt, and prove criteria 1 to 15. Follow section 8 in order: run the tests
at the base first.

Do not: remove or change a check that an arm makes today; edit any line of callValues after the switch of the
transforms; edit helperFunction, uniqueFunction, builtin, phpBuiltinEffectName, nativeCall or
phpDeserializationBuiltin; change an operation arm; add a row, a table, a saved field or a list of hiding
forms; edit a standard; open an answer key of a sample (only the evaluator reads a key); edit any existing
test, fixture or expectation; make a paid model call or a download.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against the base with the list of records that differ, each
with its reason and its outcome, the mutation list and the commands with their results. Do not merge.
```

## 13. Implementation and review change log

No changes recorded.
