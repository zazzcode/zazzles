# Declared facts 07 — The origin proof for a PHP function name

**Status:** active. A track 2 contract, to be built before the v1.0.0 launch by the owner's decision of 2026-12-28:
"adopt the fresh 07 and include it before launch". It was written from scratch on that day and replaces the earlier
contract of the same name, which is in git before the commit that adds this one.

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-07-php-builtin-proof`
**Initiative:** [Declared facts](index.md), item T2-5 of [track 2](implementation-plan.md#the-ordered-list). It needs nothing from track 1
**Milestone:** none assigned
**Deliverable:** one question, "is this function name PHP's own at this call?", and the places of the PHP reader that
credit a value by the spelling of a name ask it
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch, one pull request, on the branch of the plan and the contracts
**Base of the pull request:** `scan-declared-facts-plan`, which is a documentation-only pull request to `stage`. Contract 09 is not built, and 07 does not wait for it
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable), written new from the code and from the evidence of two reviews. It replaces
the first contract of this deliverable, which two reviews did not close ([section 13](#13-implementation-and-review-change-log))
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "07" · **Tracking:** the run log only
**Implementation:** one lead (Opus). It needs no subagent but the verifier
**Review:** Opus, in two to four passes on the draft pull request. Fable if a second pass finds one more form of one
problem ([models for each role](../../../standards/project-preferences.md#models-for-each-role))
**Closes:** [#809](https://github.com/zazzcode/zazzles/issues/809)

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [the question](#d-1--the-question) · [who asks](#d-2--who-asks) ·
[after a no](#d-3--what-follows-a-no) · [records that move](#d-4--the-records-that-move) ·
[known wrong, not moved](#d-5--known-wrong-and-not-moved) · [limits](#d-6--what-the-proof-cannot-see) ·
[checkpoint](#d-7--the-checkpoint-and-the-sample-case) · [seam](#the-seam-what-02-and-08-rely-on) ·
[conditionals](#language-specific-conditionals) · [five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout on 2026-12-28; `scan/internal/langphp` was last changed
at `ab64ec619`. *Run*: run for this contract on 2026-12-28, on current code in a scratch copy outside the checkout, or
on PHP 8.6.0 of this computer. *Prototype*: the change of [section 8](#8-execution-sequence), built in that scratch
copy and run. *New*: a name that this deliverable creates; `rg` finds none in `scan/` today.

## 0. Capability

### Why we need this

`callValues` in `scan/internal/langphp/calls.go` (*code*) gives a value a protection because the called name is
spelled `htmlspecialchars`, `intval` or `md5`. Some arms ask `builtin`, which sees only the top-level functions of
the same file. Four arms ask nothing. `impliedProtections` in `guards.go` does the same for `is_numeric`,
`ctype_digit` and `in_array`. So a function of the project with such a name, declared in another file of the
namespace or bound by `use function`, gets the protection of PHP's function
([#809](https://github.com/zazzcode/zazzles/issues/809)). A weak place is reported as safe.

### What changes

One function answers one question: **is the function that this call names PHP's own?** It follows PHP's rule for
the resolution of a function name. Each place in scope asks it, in addition to what it asks today.

- **Yes:** the place does what it does today.
- **No:** the place does not answer. The call is handled as a call of a name that the reader has no list for is
  handled today. No route is changed, added or closed.

That is the whole deliverable. It needs no table and no standard. No name is added to the reader and none leaves.

### What it gives up, said plainly

- It repairs no route. Where today's handling of an unlisted name is wrong, it stays wrong, and
  [D-5](#d-5--known-wrong-and-not-moved) names it with an issue.
- It gives no new credit. Two forms that PHP resolves to its own function, and that some arms refuse today, stay
  refused ([D-5](#d-5--known-wrong-and-not-moved), N-1).
- It binds the arms that return a value. The arms that record an operation, such as `system` or `header`, keep
  their test of today ([D-2](#d-2--who-asks)).

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.** Then
  [agent execution](../../../standards/agent-execution.md).
- The plan: [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second),
  [track 2](implementation-plan.md#track-2--one-change-of-behavior-at-a-time) with [its list](implementation-plan.md#the-ordered-list),
  [the headline number](implementation-plan.md#the-headline-number-the-decided-share) and
  [the checkpoints](implementation-plan.md#the-checkpoints). Where the plan's line on T2-5 differs from this page,
  this page holds, and [section 10](#10-open-questions) lists what the plan must change.
- The judged baseline of 2026-12-28, outside the repository:
  `<container>/_test-findings/sample-baseline/run-20261228-stage-fb85dfe7b/`, with `report.md`, `commands.txt` and
  `judged/<sample>/`. [D-7](#d-7--the-checkpoint-and-the-sample-case) uses it.
- The issue [#809](https://github.com/zazzcode/zazzles/issues/809), with its table of rows.
- Standards: [scan design](../../../standards/scan-design.md), [tracing](../../../standards/tracing.md),
  [the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
  [testing](../../../standards/testing.md#evidence-for-readers-and-shared-decisions),
  [code structure](../../../standards/code-structure.md), [pull request process](../../../standards/pr-process.md)
  and [sizes](../../../standards/pr-slices.md). Look the final file list up in `.zazz/standards/index.yaml`.
- Code, all in `scan/internal/langphp` (*code*):

| What | Where |
| --- | --- |
| The arms that answer for a listed name; the handling of any other name after them | `callValues` in `calls.go` |
| The same-file test of today | `builtin` in `calls.go` |
| The guards | `impliedProtections` in `guards.go` |
| PHP's resolution of a function name, built already: declarations with their namespace, `use function` with its alias and scope | `phpDeserializationBuiltin`, `functionBindings`, `phpFunctionKey`, `phpImportKey` and `phpFunctionImports` in `deserialization_binding.go`; `scopeAt` in `class_index.go` |
| How an unlisted name is handled | `helperFunction` and `uniqueFunction` in `call_helpers.go`, then the end of `callValues` |
| The pattern for a test on a set without a scan | `TestPHPBuiltinContentEffectShadowing` in `effects_test.go` |
| The helpers for a test with a scan | `phpFixture` and `phpAnalyze` in `php_test.go` |

## 2. Invariants

1. **One question, one function.** Every place in scope asks `builtinFunction`. No place in scope has a second test
   of its own for where a name comes from, but for the test that it has today.
2. **07 only takes away.** A place in scope answers after 07 only where it answers today. So no call gets a credit
   from 07 that it does not have today.
3. **After a no, nothing is special.** The call takes the path that the same call takes today under a name that no
   list has. `helperFunction`, `uniqueFunction` and the end of `callValues` are not edited.
4. **A real builtin keeps what it has.** Where the project declares and imports no function of the name, no record
   changes.
5. **The proof says what it read.** It reads the scanned files. It claims nothing about a file that was not scanned
   ([D-6](#d-6--what-the-proof-cannot-see)).
6. **No name is added.** The diff adds no string of a function, a library or a namespace to a file that is no test.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 07 | `scan-declared-facts-07-php-builtin-proof` | `scan-declared-facts-plan` | 7 | [Start gates](#start-gates) | Criteria 8, 10 and 11 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/langphp/builtin_origin.go` | New | `builtinFunction` |
| `scan/internal/langphp/builtin_origin_test.go` | New | The four tests of [section 7](#7-test-strategy) |
| `scan/internal/langphp/calls.go` | Modified | One line that asks, and 21 arms that use the answer ([D-2](#d-2--who-asks)) |
| `scan/internal/langphp/guards.go` | Modified | One condition in `impliedProtections` |
| This page, `index.md`, `implementation-plan.md` | Modified | The change log, the state, and the points of [section 10](#10-open-questions) that the owner answered |

**Strict scope.** Product code changes only in the three Go files above. Nothing under `scan/internal/analysis`,
`analysispacks`, `judge`, `report` or `pipeline` changes.

**Out of scope.** Each stays as it is today.

- Every route for an unlisted name: `helperFunction`, `uniqueFunction`, `resolveFunction`, the fallback at the end of
  `callValues`, and `declarations` in `modules.go`.
- The arms of `callValues` that record an operation, and every other place of [D-2](#d-2--who-asks) that is marked
  "not in 07".
- `phpDeserializationBuiltin` and its callers; `phpBuiltinEffectName`, `nativeCall`, `phpPlainCalls`, `operandValue`
  and `phpWitnessBuiltin`.
- Any table, row, saved field or standard. Track 1 and 08 own those.
- Any fixture cut from a sample application ([D-7](#d-7--the-checkpoint-and-the-sample-case)).
- Any change of an existing test, fixture or golden file.

### Start gates

1. The owner answered [OQ-1 to OQ-4](#10-open-questions), and accepted [the table of D-4](#d-4--the-records-that-move).
   The lead is asking now.
2. `php --version` prints 8.6.0 or later.

## 4. Decisions

### D-1 · The question

`builtinFunction` (*new*) is a method of `phpSet` with the module and the callee node of a call, as
`phpDeserializationBuiltin` has them. It returns true when both hold:

1. **PHP resolves the written name to the global function.** That is what `phpDeserializationBuiltin` answers
   today, and 07 calls it and does not change it:
   - a name with a leading `\` and no other `\` is the global function;
   - a plain name is the global function unless a scanned file declares a function of that name in the namespace of
     the call, or a `use function` of the call's file and namespace scope binds the name, also by an alias;
   - any other callee, such as `Lib\f()`, `namespace\f()` or `$f()`, is not.
2. **No scanned file declares a global function of that name.** This is the one condition that 07 adds. It reads
   `declared` of `functionBindings` with the empty namespace. A declaration inside `if (!function_exists(…))` or
   inside a function body counts, because `functionBindings` walks the whole tree.

Names compare without regard to letter case, as PHP does and as `phpFunctionKey` does.

**It does not ask whether PHP has a function of that name.** The place that asks holds the name, and in 08 the
checked row does. So the proof needs no list, and `isset` and `empty` need no exception: nothing can declare or
import them, so the answer for them is always yes.

**Each part of the rule was run on PHP 8.6.0** (*run*; the programs are `r1.php` to `r7.php`):

| Program | PHP prints or says |
| --- | --- |
| In `namespace App` with `function trim` there: `\trim(" a ")` and `trim("b")` | `a` and the project's value |
| In `namespace App` without such a function: `trim(" x ")` | PHP's value: the call falls back to the global function |
| `use function Lib\conv as trim`: `trim(…)` and `\trim(…)` | The value of `Lib\conv`, and PHP's value |
| `use function Lib\{a, b as strlen}` and `use Lib\{function b as md5}` | `strlen(…)` and `md5(…)` are `Lib\b`; `\strlen` and `\md5` are PHP's |
| `use function Lib\trim`: `TRIM(…)` | The value of `Lib\trim`: the case of the letters does not count |
| A function that is declared after the call, and one inside `if (true) { … }`, both in the namespace | The project's function runs |
| `function trim($x){}` in the global namespace | Fatal error: "Cannot redeclare function trim()" |
| `if (!function_exists('trim')) { function trim … }` | PHP's `trim` runs. The declaration never runs on a PHP that has the function |
| `function isset`, `function empty`, `function eval`, `function print`, `function exit` in a namespace; `use function B\c as isset` | Parse error, each |

**The answer of the function, for one name** (*prototype*, run for `strrev`; criterion 1 fixes these rows):

| The call and the scanned code | Answer |
| --- | --- |
| A plain call in a file without a namespace; in a namespace that declares no such function | Yes |
| The namespace of the call declares it, in another file; with other letter case; inside a function body | No |
| Only a parent namespace or another namespace declares it; a class has a method of that name; a variable of that name holds a closure | Yes |
| `\name(…)`, and the namespace of the call declares it or imports an alias of that name | Yes |
| `use function Lib\name`; `use function Lib\f as name`, also in a group, in a mixed group, with other letter case, and in a file without a namespace | No |
| `use Lib\name` for a class; `use const Lib\name`; the import stands in another file, or in another namespace block | Yes |
| A global declaration at the top level, inside `if (!function_exists(…))` or in `namespace { … }`, seen from a plain call without a namespace, from a namespace, and from `\name(…)` | No, all three |
| `Lib\name(…)`, `namespace\name(…)`, `\Lib\name(…)`, `$f(…)` | No |
| `isset(…)` and `empty(…)` in a namespace with an unrelated `use function` | Yes |

**Why not `phpBuiltinEffectName`.** It refuses any file with a `use function` and any name that any namespace
declares (*code*). It would take the credit from real builtins in most files of a modern project.

**Why one condition more, and not `phpDeserializationBuiltin` alone.** For a file without a namespace it already
refuses a global declaration. For a call in a namespace, or with `\`, it does not. One program written in two
ordinary ways would then get two answers ([nothing fragile](../../../standards/design-principles.md#4-nothing-fragile)).

**Why `phpDeserializationBuiltin` itself is not changed.** Its 13 call sites, in nine files, mostly record operations: a call of
`unserialize`, a log, an upload. For an operation a wrong no loses a record, and nobody sees it. For a credit a
wrong no costs one record in Review, which a person reads. The two need different care, and the owner was asked
about credits only. [OQ-4](#10-open-questions) names the follow-up.

### D-2 · Who asks

`callValues` computes the answer once, in a local `own`, before its first `switch`. An arm in scope adds `own` to
its condition. Nothing else in the arm changes.

**The rule for an arm.** An arm is in scope when it only returns a value that it builds from the arguments. An arm
that records an operation, reads a source, or sets a constant is not: [D-1](#d-1--the-question) gives the reason.
The table applies that rule to the code of today. It is the list of places, and it is complete for `callValues`
(*code*).

| Place, by the first name of the arm | What it gives today | In 07 |
| --- | --- | --- |
| `mysqli_real_escape_string` · `htmlspecialchars` · `explode` · `dirname` · `urlencode` · `strip_tags` · `intval` · `escapeshellarg` · `basename` · `realpath` · `sprintf` · `implode` · `strtoupper` · `str_replace` · `json_decode` · `preg_match` · `preg_replace` | A protection, or the value of an argument passed on. Each asks `builtin` today | **Yes.** The condition becomes `own && f.builtin(…) && …`: 17 arms |
| `is_numeric` (with `isset` and `empty`) · `md5` · `count` · `is_uploaded_file` | `non_content`. They ask nothing today | **Yes.** The `return` stands inside `if own { … }`: 4 arms |
| `impliedProtections` in `guards.go`: `is_numeric`, `ctype_digit`, `in_array` | A guard on the tested variable. It asks only for a function of the same file | **Yes.** The existing `return` for a hidden name also runs when the answer is no |
| `mysqli_connect`, `mysqli_query`, `mysqli_prepare`, `mysqli_fetch_assoc`; the names of `phpCommandOps`; `define`, `file_get_contents`, `fopen`, `move_uploaded_file`, `template_from_string`, `eval`, `assert`, `create_function`, `header`, `print` | A record of an operation, a source or a constant | Not in 07 |
| `die`, `exit` | Nothing. PHP lets nobody declare them (*run*) | Not in 07 |

**Other places of `scan/internal/langphp` that decide by the name of a function of PHP** (*code*). None is edited.
[The issues](#d-5--known-wrong-and-not-moved) carry them.

| Place | What it asks today | Why not in 07 |
| --- | --- | --- |
| `nativeCall`, `phpPlainCalls` and `operandValue` in `sql_facts.go`; `digitGuard` in `sql_digit_guard.go`; `phpWitnessBuiltin` in `summary_witness.go`; the content effects at the end of `callValues`; `twig_given.go` | `phpBuiltinEffectName`, and for some no namespace in the file | Stricter than the proof. They never credit a hidden name. 08 moves their names |
| `phpFilterPredicate` in `guards.go`; `deserialization_guards.go`; `log_content.go`; `upload.go`; `named_operations.go`; `logging.go`; `configured_logging.go`; `php_url_open.go`; `deserialization.go` | `phpDeserializationBuiltin` | They differ from the proof in one case: a global declaration seen from a namespace or from `\`. [OQ-4](#10-open-questions) |
| `accountCall` in `recovery_delivery.go`; `keyConditionGuards` and the other three places in `mass_assignment.go`; `exposure.go`; `page_maps.go`; `page_calls.go`; `command.go`; `terminatingCall` in `control.go` | `builtin`: the same file only | Credits and operations by spelling. The same defect as #809 for other families. One issue, I-3 |
| `passwordHashCall` in `security_fields.go`; `password_hash.go`; `account_plain.go`; `authorization_guards.go` | The same file, or nothing | They report a weakness or a guard of another analyzer. I-3 names them |

### D-3 · What follows a no

Nothing new. When `own` is false, no arm in scope returns, the `switch` ends, and `callValues` goes on as it does
today for any name without an arm (*code*):

1. `helperFunction`: a top-level function of that name in the same file is read.
2. `uniqueFunction`: one top-level function of that name in exactly one other file is read.
3. Otherwise the result depends on the arguments with the protection `unknown`, and the record gets the gap
   `php_call_unresolved`.

**The one property that the tests assert:** after 07, a program in which the project declares or imports the name
gives the same records as the same program with that name changed, in every file, to a name that no list has. The
compared fields are: the kind of each record, the file and line of its operation, the protection of each path, the
kinds of its gaps and the kinds of its guards. Texts and details hold the name and are not compared. All 61 names
of the arms in scope, bound as an alias of `use function`, gave the same record as the control name (*prototype*).

For a guard the same holds: after a no, the condition implies nothing, as a call of any other function implies
nothing today.

### D-4 · The records that move

Every record that moves has one cause: **a place in scope answered by the spelling and no longer answers.** What
the record becomes is what [D-3](#d-3--what-follows-a-no) gives. Each row was run at the base and with the prototype,
with a control under another name (*run*, *prototype*; the 94 programs are in `probe_test.go`).

"Right" means right by PHP's rule, for the code that the scanner read.

| # | The project's code | Today | After 07 | Direction | Right? |
| --- | --- | --- | --- | --- | --- |
| W-1 | Declares the name in the namespace of the call, in another file. The body returns its argument. The rows of #809: `htmlspecialchars`, `strip_tags`, `urlencode` to an output; `intval`, `escapeshellarg` to `system`; `basename` to `readfile` | `encoded` or `guarded` | `raw` | Away from Protected | Yes |
| W-2 | Declares a name of an arm that asks nothing, in the same file or another: `md5`, `is_string` | `guarded` | `raw` | Away from Protected | Yes |
| W-3 | Tests with `is_numeric`, `ctype_digit` or `in_array` under a name that it declares in another file, imports, or declares globally | `guarded` | `raw` | Away from Protected | Yes |
| W-4 | `use function Lib\name;` and `Lib\name` returns its argument | `encoded` | `raw`: the body is read | Away from Protected | Yes |
| W-5 | `use function Lib\f as name;`, also in a group. The same for two declarations of the name in two other files | `encoded` or `guarded` | `unknown`, with `php_call_unresolved` | Away from Protected | Yes. The route does not follow an alias (I-1) |
| W-6 | Declares the name, and the body returns a constant | An `encoded` record | **No record** | A record leaves | Yes. The control has none |
| W-7 | Declares a name of an arm that passes its argument on, such as `trim`, and the body escapes with `\htmlspecialchars` | `raw` | `encoded` | **Toward Protected** | Yes. The body was read |
| W-8 | Declares such a name, and the body calls `system` with the argument | No record | A command record in the body | A record appears | Yes |
| W-9 | Declares `preg_match` with a parameter by reference that it fills | An `unknown` record at `echo $m[1]` | **No record** | A record leaves | **No.** The route does not bind a parameter by reference. The control has none either (I-2) |
| W-10 | Declares a global function of the name at the top level of another file | `encoded` | `raw`: the body is read | Away from Protected | Yes, on a PHP without the function. See [OQ-1](#10-open-questions) |
| W-11 | Declares it inside `if (!function_exists('name')) { … }`, a polyfill. The call is plain, in a namespace, or with `\` | `encoded`; `raw` for `trim` | `unknown`, with `php_call_unresolved` | Away from Protected; for `trim` from `raw` to `unknown` | **The owner decides,** [OQ-1](#10-open-questions): on a PHP that has the function this credit was right |
| W-12 | `use function Lib\f as name;`, and one unrelated function `name` in another namespace of another file | `encoded` | What the unrelated body gives: no record for a constant, `raw` when it returns its argument | A record leaves, or away from Protected | **No.** The route takes a function by its bare name (I-1). The record of today was a wrong credit. The control gives the same |

**What the owner is asked to accept.** The table as a whole, and in it three things by name: the rows in which a
record can leave (W-6, W-9, W-12), the row toward Protected (W-7), and the polyfill (W-11). No other class exists. A moved
record that fits no row halts the work ([section 5](#5-agent-implementation-rules)).

**On the samples.** The offline report of DVWA at its pin `a1978a2` is the same file, byte for byte, with and
without the prototype (*prototype*). DVWA declares no function with the name of an arm. vuln-symfony was not
scanned for this contract; [the checkpoint](#d-7--the-checkpoint-and-the-sample-case) shows it.

### D-5 · Known wrong and not moved

These forms are wrong today and are the same after 07 (*run*, *prototype*). 07 does not repair them: each is a
defect of a route or of a place that is out of scope, and a repair here would be one more rule for each
([the stop rule](../../../standards/design-principles.md#4-nothing-fragile)). The lead files the issues before the
pull request is ready and links them.

| # | Form | Today and after | Issue |
| --- | --- | --- | --- |
| N-1 | `\htmlspecialchars($q)` in a file whose namespace declares that name; a plain call in `namespace App` after `namespace Other; function htmlspecialchars…` in the same file | `raw`: the function of the same file is read, though PHP runs its own. An arm that asks nothing, such as `md5`, credits these forms, rightly | I-1 |
| N-2 | A call that is PHP's own and has no arm, such as `strrpos`, and one unrelated function of that name in another namespace | The unrelated body is read | I-1 |
| N-3 | The name is declared in the call's namespace in another file, and in another namespace in the same file | No record: the wrong body is read | I-1 |
| N-4 | `App\system`, `App\header`, `App\file`, `App\mysqli_query`, declared in another file | The record of PHP's operation | I-3 |
| N-5 | `if (!\is_numeric($v)) { exit; }` | No guard: the guards do not read a name with `\` | I-3 |
| N-6 | A call of `unserialize` in a namespace, and a global polyfill of it | The record of PHP's operation | I-3, [OQ-4](#10-open-questions) |
| N-7 | Code inside `namespace App { … }` | No record at all, for `echo htmlspecialchars($_GET['q'])` | I-4 |

- **I-1:** the helper lookup finds a function by its bare name. It ignores the namespace, an import and an alias.
- **I-2:** a followed function does not bind an argument that it gets by reference.
- **I-3:** the other places of [D-2](#d-2--who-asks) decide by spelling. The operations need their own table of moved
  records, because there a no removes a record.
- **I-4:** the braced form of a namespace. Observed in two probes and not examined.

`strip_whitespace`, `template_from_string` and `twig_template_from_string` are names of arms and no functions of
PHP. 07 does not treat them differently: the proof does not ask for a list. 08 gives them no checked row.

### D-6 · What the proof cannot see

| It does not see | So |
| --- | --- |
| A file that is not scanned: `vendor/`, generated code, code that `eval` declares | A function declared there is taken for PHP's own. [OQ-2](#10-open-questions), with an issue |
| Which files are loaded together | A declaration anywhere in the scanned set counts for every call in that namespace. This errs toward a no |
| The PHP that runs the project | A global declaration counts, though a PHP that has the function never runs it. [OQ-1](#10-open-questions) |
| A callee that is no name: `$f(…)`, a string, a first-class callable | No arm has such a callee today. Nothing changes |

### D-7 · The checkpoint and the sample case

- **The baseline.** A judged scan of the eight samples at `stage` `fb85dfe7b`, with `gemini-decision-1`, was run on
  2026-12-28 and is kept in the folder that [section 1](#1-required-reading) names. Its Go code is that of the base.
- **The checkpoint.** After the change, the builder scans the two PHP samples, DVWA and vuln-symfony, offline: the
  two commands of `commands.txt` for them, without `--judge` and `--judge-model`, into a new folder beside the
  baseline, from the same pinned sources. No other sample has PHP code that the change can reach.
- **The comparison** is record by record with `findings.json` of the baseline, paired by the `id` of the record. The
  compared fields are those of [D-3](#d-3--what-follows-a-no): the kind, the file and line of the operation, the
  protection of each path, the kinds of the gaps and the kinds of the guards. A record that differs in one of them,
  that is gone, or that is new, is a **moved record**. The builder reads its source and names its row of
  [D-4](#d-4--the-records-that-move).
- **Expected:** no moved record. Then no request changed, and no paid call is made.
- **A judged scan** of a PHP sample runs only if a record of it moved, with
  `--judge gemini --judge-model gemini-decision-1` and no other provider or model. The owner approved that for
  checkpoints. The [rules on secrets, providers and retries](../../../standards/agent-execution.md#credentials-and-live-model-calls)
  hold.
- **The headline measure** goes into the pull request body, for each of the two samples and before and after: the
  records decided against the records in Review, as [the plan defines them](implementation-plan.md#the-headline-number-the-decided-share),
  and each moved record with its row and its direction. The numbers before are those of `report.md`. With no moved
  record the numbers after are the same, and the body says so.
- **What stops it.** A moved record that fits no row of D-4. A weakness that the baseline reports and that is
  Protected after. A lost record is accepted only in W-6, W-9 and W-12, once the owner accepted the table.
- **The sample case.** A fixture cut from a sample application waits for the owner's decision on the licences
  ([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)). Before the launch 07 has synthetic
  fixtures only: the programs of [section 7](#7-test-strategy), written in the test, with other names and other
  shapes than the issue. The pull request says so. No answer key is opened.

### The seam: what 02 and 08 rely on

Contract 02 is superseded by the plan and relies on nothing here. The heading keeps its name for the links.

| Who | Relies on |
| --- | --- |
| 08, item T2-6 | `builtinFunction(m, callee)` is the one function of the PHP reader that says where a function name comes from. Because the proof asks for no list, "PHP has this function" comes from the row, which was checked on the interpreter. After a no, 08 does what [D-3](#d-3--what-follows-a-no) says and adds no route |
| 08, item T2-6 | The local `own` in `callValues`. An arm that asks the table keeps it |
| T2-2 and T2-4, for JavaScript | Nothing of the code. The rule is the model: the language's own resolution, asked before the credit |

### Language-specific conditionals

None in shared code. Every changed line is in `scan/internal/langphp`. No shared type, function, table or status
changes, and no shared code learns the language.

### The five questions

1. **Which pattern?** A value is credited because a called name is spelled like a trusted function, though at that
   place the name means code of the project.
2. **Which rule finds it?** The language's own rule for what a name means at a call, applied before the credit.
   Three cases: a function declared in the namespace in another file (W-1); a name bound by an import with an alias
   (W-5); a tested condition under a declared name (W-3). Each was run with five or more names.
3. **Every language? Which package?** The rule is a rule of PHP, and it lives in `langphp`, where the names and the
   credits by spelling are. The fact it gives, "the name is the language's own", is one that every reader can give. JavaScript gets its own with
   [T2-2 and T2-4](implementation-plan.md#the-ordered-list). Nothing here needs reading that `functionBindings` does not do already.
4. **The simplest version, and what is lost?** One function and one more condition at each place. Lost: the wrong
   routes of [D-5](#d-5--known-wrong-and-not-moved) stay, and the credit under a polyfill goes (W-11).
5. **How does it fail, and who sees it?** A wrong no gives `raw` or `unknown` with a gap: a record in Review that a
   person reads. A wrong yes needs code that was not scanned ([D-6](#d-6--what-the-proof-cannot-see)); nobody sees
   that, and the limit is stated with an issue. A no can remove a record only in W-6, W-9 and W-12, and the checkpoint
   lists every lost record.

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-07-php-builtin-proof`, created from the tip of
  `scan-declared-facts-plan`. Verify `pwd`, `git branch --show-current`, `git status --short --branch`
  and `git worktree list` first. No other worktree, clone or copy.
- Push that branch only. Open a **draft** pull request against `scan-declared-facts-plan`. Never merge, never force-push.
- **May be adapted:** the names of unexported helpers in the test, the layout of the test tables, the wording of
  comments. **May not:** the invariants, the two conditions of [D-1](#d-1--the-question), the table of
  [D-2](#d-2--who-asks), the compared fields of [D-3](#d-3--what-follows-a-no), the scope, the meaning of a test.
- **Add nothing.** No new route, no list of names, no exception for a name, no repair of a row of
  [D-5](#d-5--known-wrong-and-not-moved), though each is in reach.
- No comment in Go names this specification, an issue or a pull request
  ([comment discipline](../../../standards/code-structure.md#7-comment-and-naming-discipline)).
- The lead builds it alone. The one agent that it starts is the verifier (Opus). An agent that is started gets an
  explicit model, its description starts with the model in brackets, its brief names
  [design principles](../../../standards/design-principles.md) as required reading, it gets no checkout of its own,
  and the run log and the report list it with its model.
- Count with `go run ./tools/prsize` before the draft is opened and after each push.
- The pull request title starts with `[PARSE+DOC]`. Its body links this page and gives the evidence for each
  criterion, the headline measure and the checkpoint table of [D-7](#d-7--the-checkpoint-and-the-sample-case), the mutation list, the links to the issues I-1 to I-4 and to the issue of
  [OQ-2](#10-open-questions), and the `pr-size` block. It needs no test change alert: every test is new.
- **Review:** at least two passes and at most four, each by a fresh agent on Opus that did not write or fix the
  change ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)). If the second pass finds
  one more form of one problem, the next pass is on Fable. Recommended human review: Standard, with attention on the
  table of [D-4](#d-4--the-records-that-move).

**Halt, and tell the owner through the lead, when:**

1. A [start gate](#start-gates) has no answer.
2. An existing test fails, or an existing test, fixture or golden file would have to change.
3. A record moves, in a test or at the checkpoint, that fits no row of [D-4](#d-4--the-records-that-move), or a row of
   [D-5](#d-5--known-wrong-and-not-moved) moves.
4. A record at a place where the project declares and imports nothing of the name changes.
5. A file outside [section 3](#3-scope) is needed, or `phpDeserializationBuiltin`, `helperFunction` or
   `uniqueFunction` seems to need an edit.
6. A program of [D-1](#d-1--the-question) gives another answer on the PHP of this computer.
7. A review finds a third form of one problem. The approach changes; the form is not repaired.
8. The same test fails three times without a clear next step.

## 6. Acceptance criteria

"The control" of a program is the same program with the name changed in every file to `zzq`. "Equal" means equal in
the compared fields of [D-3](#d-3--what-follows-a-no). `<base>` is the tip of `scan-declared-facts-plan`.

| # | Criterion | Test or check |
| ---: | --- | --- |
| 1 | `builtinFunction` gives the answer of each row of the second table of [D-1](#d-1--the-question), for a name that is no name of #809 | `TestBuiltinFunction` |
| 2 | **#809.** Each row of the issue's table, with the function in another file of the namespace, gives `raw` at the operation that the issue names, and equals its control: `htmlspecialchars`, `strip_tags`, `urlencode`, `intval`, `escapeshellarg`, `basename`; `md5` and `is_string` also declared in the same file | `TestHiddenBuiltinReadsAsProjectCode` |
| 3 | **Other names and shapes.** For each row W-1 to W-12 of [D-4](#d-4--the-records-that-move), with at least two names of arms that the issue does not name and with namespaces of two levels, the program equals its control | `TestHiddenBuiltinReadsAsProjectCode` |
| 4 | **The stated directions.** W-5 and W-11 give `unknown` with `php_call_unresolved`. W-6 and W-9 give no record. W-7 gives `encoded`. W-8 gives one command record whose operation is in the file of the declaration | `TestHiddenBuiltinReadsAsProjectCode`, literal values |
| 5 | **A real builtin keeps its credit.** Each gives the value that it has at the base, as a literal: a plain call in a namespace; `\name(…)`; a namespace with an unrelated `use function`; `\name(…)` beside an alias of that name; `\name(…)` where another file declares it in the namespace; a class import of the same word; one unrelated function of the name in another namespace of another file; `\md5(…)` in a file whose namespace declares `md5` | `TestBuiltinKeepsCredit` |
| 6 | `isset($x)` and `empty($x)` give `encoded` at an output, in a namespace with a `use function` | `TestBuiltinKeepsCredit` |
| 7 | **Guards.** `if (!g($v)) { exit; }` before `readfile` gives `guarded` for PHP's `is_numeric`, `ctype_digit` and `in_array`, and equals its control when the name is declared in another file, imported by an alias, or declared globally inside `if (!function_exists(…))` | `TestBuiltinGuardNeedsOrigin` |
| 8 | **07 only takes away.** `git diff <base> -- scan/internal/langphp/calls.go` shows one added line that sets `own`, 17 conditions that gained `own &&`, 4 `return` lines that moved into `if own { … }`, and no other change. `git diff <base> -- scan/internal/langphp/guards.go` shows one changed condition. `git diff --stat <base> -- scan/internal/langphp` names only the four files of [section 3](#3-scope) | The three commands, in the pull request |
| 9 | No existing test, fixture or golden file changed, and `go test ./scan/... ./agent/... -count=1` passes | `git diff --name-status <base>` and the test run |
| 10 | **Nothing else moves.** The programs N-1 to N-7 of [D-5](#d-5--known-wrong-and-not-moved), and the four control operations `system`, `header`, `file` and `mysqli_query` under a function of that name in another file, give equal records at `<base>` and at the head | A scratch test outside the checkout, run on both; its output in the pull request. It is not committed |
| 11 | **The checkpoint.** DVWA and vuln-symfony were scanned offline after the change and compared with the baseline, record by record, as [D-7](#d-7--the-checkpoint-and-the-sample-case) says. No record moved, or each moved record names its row of D-4 and the builder read its source. The headline measure is stated before and after | The two commands, the comparison and the numbers, in the pull request |
| 12 | **Synthetic fixtures only.** The diff adds no file under a `testdata` folder and no file cut from a sample, and the pull request says that a sample case waits for the licence decision | `git diff --name-status <base>` and the sentence in the pull request |
| 13 | **Each condition is covered.** Each line of the [mutation table](#7-test-strategy) was taken out once, alone, and the named case failed for that reason | The list in the pull request |
| 14 | **PHP's rule.** Each program of the first table of [D-1](#d-1--the-question) gives the stated output on the PHP of this computer | The output of `php`, in the run log and the pull request |
| 15 | `gofmt -l scan/internal/langphp` prints nothing. `go vet ./scan/internal/langphp`, `go test -race ./scan/internal/langphp -count=1`, `go run ./tools/mdlint -base <base>`, `go test ./tools/docguard -count=1` and `go run ./tools/prsize -base <base> -body <body file>` are clean, and the count is at or near 7 | The commands |
| 16 | The issues I-1 to I-4 and the issue of [OQ-2](#10-open-questions) exist and are linked | The links |

## 7. Test strategy

All tests are new, in `scan/internal/langphp/builtin_origin_test.go`. No test names a sample application. The
programs are written in the test and placed with `phpFixture`; no fixture file is added.

| Test | Layer | What it proves |
| --- | --- | --- |
| `TestBuiltinFunction` | Unit, one table, on a set without a scan | Criterion 1. It walks the calls of `index.php` and asks the function for each callee |
| `TestHiddenBuiltinReadsAsProjectCode` | A scan of a small program, one table | Criteria 2 to 4. A helper writes the control by replacing the name as a whole word in every file, scans both, and compares the fields of [D-3](#d-3--what-follows-a-no). So a row states a program and, where criterion 4 asks, a literal value |
| `TestBuiltinKeepsCredit` | A scan, one table | Criteria 5 and 6, with literal values |
| `TestBuiltinGuardNeedsOrigin` | A scan, one table | Criterion 7 |

```sh
go test ./scan/internal/langphp -run 'TestBuiltinFunction|TestHiddenBuiltinReadsAsProjectCode|TestBuiltinKeepsCredit|TestBuiltinGuardNeedsOrigin' -count=1
```

**Reference data.** The expected answers of criterion 1 and the literals of criteria 4 to 7 are in this page and
were run. The control of a program is made by the test, so no expected record of a hidden form is written by hand.

**Names and shapes.** The rows of #809 are in the test under the issue's names, because the issue is the reproducer.
Every other row uses other names (`strrev`, `nl2br`, `rawurlencode`, `floatval`, `sha1`, `is_array`, `realpath`) and
other namespaces (`Shop`, `Acme\Util`) than the issue.

**Left out on purpose.** No test pins a row of [D-5](#d-5--known-wrong-and-not-moved): a test of a known defect
would have to be edited by its repair. Criterion 10 shows by a run on both builds that those rows did not move. No
test of a judged scan.

**Mutation checks.** Each is made once, alone, in the working tree, and restored
([proof of coverage](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).

| Taken out or changed | Must fail |
| --- | --- |
| `own &&` in the arm of `htmlspecialchars` · in the arm of `intval` | Criterion 2, those rows |
| `if own` in the arm of `md5` | Criterion 2, the rows of `md5` |
| The new condition in `impliedProtections` | Criterion 7, the rows of another file, of an import and of a polyfill |
| Condition 2 of [D-1](#d-1--the-question), the global declaration | Criterion 1, the three rows of a global declaration with a namespace or `\`; criterion 3, W-10 and W-11 from a namespace |
| `builtinFunction` returns false for every file with a `use function` | Criterion 5, the unrelated import; criterion 6 |
| `builtinFunction` returns false for every name with a leading `\` | Criterion 5, the rows with `\` |
| `own` is computed as `true` | Criteria 2, 3 and 7 |

## 8. Execution sequence

**First failing test:** `TestHiddenBuiltinReadsAsProjectCode`, the first row of #809.

1. **The gates and the base.** Log the answers and `php --version`. Run the programs of the first table of
   [D-1](#d-1--the-question) once and log their output.
2. **The four tests,** red: criteria 2, 3, 4 and 7 fail, and criteria 5 and 6 pass already.
3. **`builtinFunction`.** `TestBuiltinFunction` goes green.

   ```go
   // builtinFunction reports whether the function that a call names is PHP's own at that place:
   // PHP resolves the written name to the global function, and no scanned file declares a
   // global function of that name.
   func (s *phpSet) builtinFunction(m *phpModule, callee *sitter.Node) bool {
       if callee == nil || !s.phpDeserializationBuiltin(m, callee) {
           return false
       }
       return !s.functionBindings().declared[phpFunctionKey("", strings.TrimPrefix(phpText(m, callee), `\`))]
   }
   ```

4. **`callValues`.** One line before the first `switch`, then the 21 arms of [D-2](#d-2--who-asks).

   ```go
   own := f.set.builtinFunction(f.module, phpCallee(n))
   // an arm that asks builtin today:
   if own && f.builtin(qname) && len(values) >= 1 {
   // an arm that asks nothing today:
   if own {
       return phpTransfer(phpProtect(all, "non_content"), f.module.evidence("non_content", n))
   }
   ```

5. **`impliedProtections`.**

   ```go
   if _, shadow := m.funcs[name]; shadow || !f.set.builtinFunction(m, phpCallee(c)) {
       return
   }
   ```

6. **The whole suite,** then the mutation checks, then criterion 10 in a scratch copy of both builds.
7. **The checkpoint** ([D-7](#d-7--the-checkpoint-and-the-sample-case)).
8. **The pages:** the change log here, and the state in `index.md` and the plan.
9. **The verifier,** then the draft pull request.

The prototype of steps 3 to 5 passed every test of `scan/internal/langphp` and left the result of every package
of `./scan/...` as it is at the base (*prototype*).

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every [start gate](#start-gates) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 16 hold, each with its evidence in the pull request.
- [ ] The headline measure and the checkpoint table are in the pull request, each moved record with its row of D-4.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only, with the summary line of `tools/prsize` beside the estimate.
- [ ] The issues are filed and linked. #809 is linked as closed by the pull request.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The review passes ended as [review passes](../../../standards/pr-process.md#review-passes-run-in-series) says.
- [ ] Both indexes name the state. The pull request is a draft and links this page.

## 10. Open questions

**Answered by the owner on 2026-12-28:** "spec 07 - I agree with your recommendations". OQ-1 to OQ-4 are each
accepted as recommended: a global declaration takes the credit, unscanned files are a stated limit with an
issue, no new credit is given, and the operations get a deliverable of their own. The questions stay below as
the record of what was asked.

**OQ-1, for the owner: a global declaration, and the polyfill.** PHP refuses a second global function of a name that it has, so a project declares
one only inside `if (!function_exists(…))`, or for a PHP that lacks the function. The scanner does not know which
PHP runs the project. With this contract such a declaration in a scanned file takes the credit from every call of
that name in the project: the record becomes `unknown` with a gap, or the body is read when it stands at the top
level (W-10, W-11). On a PHP that has the function, that credit was right. *Recommendation:* accept. It is the safe
side, it is one rule, and it is what `builtin` does today for the same file. The checkpoint says how many records of
the samples it touches; on DVWA it is none. *The other way:* a global declaration does not count when the name is in
`php_builtins.txt`. That keeps the credit. It costs a second rule and a list in the proof, and a project on a PHP
without the function is credited for code that never ran.

**OQ-2, for the owner: unscanned files.** A
function declared under `vendor/` is not seen, and the name is taken for PHP's own.
*Recommendation:* accept as a stated limit, with an issue before the pull request is ready.

**OQ-3, for the owner: no new credit.**
The 17 arms keep their same-file test beside the proof, so the two forms of N-1 stay `raw` though PHP runs its own
function there. *Recommendation:* accept, with I-1. Then nothing moves toward Protected but W-7, where a body was
read. *The other way:* the 17 arms ask the proof alone. That is simpler code, and the two forms move to `encoded`.

**OQ-4, for the owner: the operations.** 07 binds the places that credit a value. The arms that record an
operation, and the 13 call sites of `phpDeserializationBuiltin`, keep their test (N-4, N-6).
*Recommendation:* accept, with I-3 as a track 2 item of its own. There a no removes a record, so it
needs its own table and its own acceptance. All rows of #809 are credits, so the issue closes here.

**The four questions are the questions.** The plan lists them as
[waiting for track 2](implementation-plan.md#waiting-for-track-2), and the lead is asking the owner now. The numbers
that the first plan gave to such decisions are not used here.

**What the plan and 08 must change, now that this contract is taken.**

| Where | Change |
| --- | --- |
| The plan, [the list of track 2](implementation-plan.md#the-ordered-list), T2-5 | It needs no baseline of 09: its base is the branch of the plan, and its checkpoint is [D-7](#d-7--the-checkpoint-and-the-sample-case). The contract is written, not "being rewritten". It is built before the launch |
| The plan, [waiting for track 2](implementation-plan.md#waiting-for-track-2) and [the existing contracts](implementation-plan.md#the-existing-contracts) | "The three decisions of the builtin proof" are OQ-1 to OQ-4 of this page. The row for 07 names this contract as adopted |
| The plan, where it lists places that credit by a name | The places of [D-2](#d-2--who-asks) that are not in 07, and the issues I-1 to I-4 |
| 08, item T2-6 | It reads `own` and keeps it in each arm. "PHP has this function" comes from the row. After a no it follows [D-3](#d-3--what-follows-a-no) and adds no route. A proven builtin can still reach `helperFunction` after an arm declines for its arguments (N-2): 08 says so or waits for I-1 |

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "07", appended and never rewritten: the standards that were
checked, the answers to the start gates and to section 10, the PHP version and the output of the programs of D-1, the
phase results with their commands, the checkpoint table, deviations, the mutation checks, the verifier's report, and
each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 07 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Branch: scan-declared-facts-07-php-builtin-proof, created from the tip of
scan-declared-facts-plan. Verify pwd, the branch, git status and git worktree list first. Use no
other worktree, clone or copy.

Contract: .zazz/specifications/initiatives/scan-declared-facts/07-php-builtin-proof.md. Read it end to end. You have
not read the proposal, and you do not need it: the contract is complete, and section 1 lists what else to read.
Required reading before any code: AGENTS.md, .zazz/standards/design-principles.md (its four principles, its stop
rule and its five questions bind this work), .zazz/standards/agent-execution.md, then section 1 of the contract.
Then read section "07" of .zazz/ephemeral/scan-declared-facts-run-log.md, if it exists.

1. Stop if a start gate of section 3 has no answer. Log the answers and the output of php --version.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first. Tracking is the run log only.
4. The whole change is one small function, one line that calls it, one more condition in 21 arms of callValues,
   and one condition in impliedProtections. Change nothing else. Do not edit phpDeserializationBuiltin,
   helperFunction, uniqueFunction or any other route. Do not repair a row of the table "Known wrong and not moved",
   though you will see how. Add no list of names and no exception for a name. Change no existing test, fixture or
   golden file.
5. The tests compare a program with its control, which the test makes by renaming. Do not write the expected
   record of a hidden form by hand, but for the literal values that criterion 4 names.
6. Run the checkpoint of D-7: an offline scan of DVWA and vuln-symfony, compared record by record with the judged
   baseline of 2026-12-28. No moved record is expected. A moved record that fits no row of D-4 is a halt. A judged
   scan runs only for a PHP sample with a moved record, and only with --judge gemini --judge-model
   gemini-decision-1, under the rules of agent-execution.md on secrets and retries. Make no other paid call. Open
   no answer key. Add no fixture cut from a sample: the fixtures are synthetic. No download. No force push. Do not
   merge.
7. Halt on any condition of section 5 and report it.
8. Run the mutation checks of section 7, criterion 10 in a scratch copy outside the checkout, and the checks of
   section 9.
9. Start a verifier (model: Opus) that did not write the code, with the description "[opus] verifier 07":
   "Verify deliverable 07 of Declared facts against section 6 of its specification. Required reading:
   .zazz/standards/design-principles.md and the specification. Run the test or command of each criterion yourself.
   Read the diff of calls.go line by line against criterion 8. Write three hidden forms of your own, with names
   and namespaces that the tests do not use, and check each against its control in a scratch copy. Take one
   condition out, see the named case fail, and restore it. Change nothing in the checkout. Return PASS or FAIL for
   each criterion with evidence." It is the only agent you start. Pass its model explicitly, and list it with its
   model in the run log and in your report. If you start any other agent, the same holds: an explicit model, the
   model in brackets at the start of its description, design-principles.md named as required reading, and no
   checkout of its own.
10. Ask the lead of the initiative to file the issues I-1 to I-4 and the issue of OQ-2, and link them.
11. Open a draft pull request against scan-declared-facts-plan. Title:
    "[PARSE+DOC] Declared facts 07: the origin proof for a PHP function name". Give the evidence for each
    criterion, the headline measure (records decided against Review, before and after, for the two PHP samples),
    each moved record with its direction, the mutation list and the pr-size block. Write "Closes #809". The two
    to four independent review passes (model: Opus; Fable if a second pass finds one more form) are started by
    the lead of the initiative, not by you.
```

## 13. Implementation and review change log

**2026-12-28, written new** (model: Fable, on the lead's instruction; no subagent). Before approval and before any
build. The first contract of this deliverable had two reviews. Each found new forms of one problem: the contract
changed what happens after the proof fails, and each changed route lost or wrongly kept records
(S1D-01, S1D-02, S2E-01 to S2E-05). By [the stop rule](../../../standards/design-principles.md#4-nothing-fragile) the
approach changed and the forms were not repaired. This page was written from the code and from the reviews'
evidence, without the first contract.

| What the reviews found | How this page answers |
| --- | --- |
| S2E-01: every ordinary `use function` stopped being followed | No route changes ([D-3](#d-3--what-follows-a-no)). An import with a sink in its body gave the same record at the base and with the prototype |
| S1D-02, S2E-05: an unrelated body is read | Named, with I-1. Not moved: N-2 and N-3. Moved, and stated as not right: W-12 |
| S2E-02: the polyfill is not read | Stated as it is: W-11 gives `unknown`. [OQ-1](#10-open-questions) asks with that fact |
| S2E-03: the list of classes was incomplete, with wrong directions | One cause and one table, each row run on both builds ([D-4](#d-4--the-records-that-move)) |
| S2E-04: `\name` beside an alias lost its credit | The leading `\` is decided first; criterion 5 has the row |
| S1D-01: two forms moved toward Protected | They do not move (N-1, [OQ-3](#10-open-questions)) |
| S1D-06: a global declaration withdraws a right credit | W-10, W-11 and [OQ-1](#10-open-questions) |
| S1D-07: `file` and `accountCall` credit by spelling | Named, with I-3 ([D-2](#d-2--who-asks), N-4) |
| S1D-11: "equals the renamed control" had no fields | The compared fields of [D-3](#d-3--what-follows-a-no) |

**2026-12-28, adopted and adapted for the launch** (model: Fable, on the lead's instruction; no subagent). The owner
adopted this contract: "adopt the fresh 07 and include it before launch". Before any build. No decision D-1 to D-6
and no row W, N or I changed.

| Section | Change | Reason |
| --- | --- | --- |
| Header, 3, 5, 12 | The status line. The base is `scan-declared-facts-plan`. The start gates are the four questions and the PHP version | 09 is not built, and 07 needs nothing from track 1 |
| 1, 4, 10 | Every link to the plan points to the plan of 2026-12-28. The decision numbers of the first plan are gone | The plan was replaced |
| D-7, criteria 11 and 12 | The checkpoint is an offline scan of the two PHP samples against the judged baseline of 2026-12-28, with the headline measure in the pull request. Synthetic fixtures only | The baseline exists. A sample case waits for the licence decision |
| The seam | 08 is item T2-6. 02 is superseded | The plan |
