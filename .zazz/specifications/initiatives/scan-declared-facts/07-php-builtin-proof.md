# Declared facts 07 — The origin proof for a PHP function name

**Status:** held on 2026-12-28, and not built before the v1.0.0 launch
([the plan](implementation-plan.md#contract-07-is-held)). The second independent review of the corrected prototype
found further forms in which a record is lost or appears, and it was the fourth review of this deliverable over two
contracts, so the stop rule applies and the approach changes. The contract was written from scratch on that day, the
owner adopted it ("adopt the fresh 07 and include it before launch"), and it replaces the earlier contract of the
same name, which is in git before the commit that adds this one.

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-07-php-builtin-proof`
**Initiative:** [Declared facts](index.md), item T2-5 of [track 2](implementation-plan.md#the-ordered-list). It needs nothing from track 1
**Milestone:** none assigned
**Deliverable:** one question, "is this function name PHP's own at this call?", and the places of the PHP reader that
add a protection by the spelling of a name ask it. After a no the call is left unresolved, and its record stays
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

**How statements are marked.** *Prototype* below means the second prototype, `prototype.diff` of 2026-12-28, after the
independent review. *Code*: read in this checkout on 2026-12-28; `scan/internal/langphp` was last changed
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
- **No:** the place gives no protection. The result of the call is `unknown`, with the gap `php_call_unresolved`,
  as for any call that the reader cannot resolve today. **No body is read in place of the arm.**

So a record never leaves, no record appears, and nothing moves toward Protected. A record that was credited by
the spelling goes to Review, where a person or the model reads it. That is the whole change at the places in
scope. It needs no table and no standard. No name is added to the reader and none leaves.

Two repairs of the resolution rule itself come with it, because without them the question gives a wrong no on
ordinary code ([D-1](#d-1--the-question)): `use function trim;` imports PHP's own function, and a function that a
test file declares does not count for a call outside the test files.

### What it gives up, said plainly

- **The project's function is not read.** The rows of #809 become `unknown`, not `raw` as the issue expects. A
  weak function of the project is then in Review and not reported as a finding. Reading the body was tried first:
  it lost records and read unrelated functions ([section 13](#13-implementation-and-review-change-log)).
- It repairs no route. Where today's handling of a name is wrong, it stays wrong, and
  [D-5](#d-5--known-wrong-and-not-moved) names it with an issue.
- It gives no new credit at the places in scope.
- It binds the arms that **add a protection**. The arms that pass a value on, such as `trim`, and the arms that
  record an operation, such as `system`, keep their test of today ([D-2](#d-2--who-asks)).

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
2. **07 only takes a protection away.** A place in scope gives its protection after 07 only where it gives it
   today.
3. **No record leaves and none appears at a place in scope.** After a no, the result has every dependency that
   the arguments have, with the protection `unknown` and the gap `php_call_unresolved`. No function body is read
   in place of the arm.
4. **A real builtin keeps what it has.** Where the project declares and imports no function of the name, no record
   changes. An import of PHP's own function, `use function trim;`, is no such import.
5. **Test code does not change the result of other code.** A declaration in a test file counts only for a call
   in a test file.
6. **The proof says what it read.** It reads the scanned files. It claims nothing about a file that was not scanned
   ([D-6](#d-6--what-the-proof-cannot-see)).
7. **No name is added.** The diff adds no string of a function, a library or a namespace to a file that is no test.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 07 | `scan-declared-facts-07-php-builtin-proof` | `scan-declared-facts-plan` | 8 | [Start gates](#start-gates) | Criteria 8, 10 and 11 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/langphp/builtin_origin.go` | New | `builtinFunction` |
| `scan/internal/langphp/builtin_origin_test.go` | New | The tests of [section 7](#7-test-strategy) |
| `scan/internal/langphp/deserialization_binding.go` | Modified | `functionBindings`: an import of the global function itself is no binding, and declarations of test files are kept apart ([D-1](#d-1--the-question)) |
| `scan/internal/langphp/calls.go` | Modified | One line that asks, 12 arms that use the answer, and two conditions ([D-2](#d-2--who-asks), [D-3](#d-3--what-follows-a-no)) |
| `scan/internal/langphp/guards.go` | Modified | One condition in `impliedProtections` |
| This page, `index.md`, `implementation-plan.md` | Modified | The change log, the state, and the points of [section 10](#10-open-questions) that the owner answered |

**Strict scope.** Product code changes only in the four Go files above. Nothing under `scan/internal/analysis`,
`analysispacks`, `judge`, `report` or `pipeline` changes.

**Out of scope.** Each stays as it is today.

- The bodies of `helperFunction`, `uniqueFunction` and `resolveFunction`, the fallback at the end of `callValues`,
  and `declarations` in `modules.go`.
- Every arm of `callValues` and every other place of [D-2](#d-2--who-asks) that is marked "not in 07".
- The text of `phpDeserializationBuiltin`, but for the one lookup that [D-1](#d-1--the-question) names;
  `phpBuiltinEffectName`, `nativeCall`, `phpPlainCalls`, `operandValue` and `phpWitnessBuiltin`.
- Any table, row, saved field or standard. Track 1 and 08 own those.
- Any fixture cut from a sample application ([D-7](#d-7--the-checkpoint-and-the-sample-case)).
- Any change of an existing test, fixture or golden file.

### Start gates

1. The owner answered [OQ-1 to OQ-4](#10-open-questions) **as they stand after the review**, and accepted
   [the table of D-4](#d-4--the-records-that-move). The lead is asking again.
2. `php --version` prints 8.6.0 or later.

## 4. Decisions

### D-1 · The question

`builtinFunction` (*new*) is a method of `phpSet` with the module and the callee node of a call, as
`phpDeserializationBuiltin` has them. It returns true when both hold:

1. **PHP resolves the written name to the global function.** That is what `phpDeserializationBuiltin` answers,
   and 07 calls it:
   - a name with a leading `\` and no other `\` is the global function;
   - a plain name is the global function unless a scanned file declares a function of that name in the namespace of
     the call, or a `use function` of the call's file and namespace scope binds the name to another function, also
     by an alias;
   - any other callee, such as `Lib\f()`, `namespace\f()` or `$f()`, is not.
2. **No scanned file declares a global function of that name.** It reads the declarations of `functionBindings`
   with the empty namespace. A declaration inside `if (!function_exists(…))` or inside a function body counts,
   because `functionBindings` walks the whole tree.

**Two repairs of `functionBindings`,** which both conditions read. The independent review found each by a run.

- **An import of the global function itself is no binding.** `use function trim;` in a namespace names PHP's
  `trim` (*run*: PHP reports the function as internal, also when another file declares `App\trim`). Such lines
  are common style: the review counted 1,131 in a vendored copy of Doctrine. `functionBindings` kept only the
  alias and so took the line for a binding to other code. Now a clause is skipped when it stands outside a group
  and its target, without a leading `\`, equals its alias without regard to letter case. A clause of a group,
  `use function Lib\{trim}`, has the prefix of the group and stays a binding: `phpFunctionImports` drops that
  prefix, so the rule asks for "outside a group" and does not compare the names alone.
- **A declaration in a test file counts only for a call in a test file.** A test that replaces a builtin declares
  a function of that name in the namespace of the code under test. PHP loads it only in the test run. The
  declarations of files for which `phpTestFile` holds go into a second set, `testDeclared` (*new*), and one new
  method `declares` (*new*) reads both sets for a call in a test file and the first set for any other call.
  `functionUses` in `function_uses.go` leaves test files out in the same way (*code*).

Both repairs are in the index, so `phpDeserializationBuiltin` gets them too. Its text changes in one place: the
lookup of the declaration goes through `declares`. What that moves at its 13 call sites is rows W-4 and W-5 of
[D-4](#d-4--the-records-that-move), and [OQ-4](#10-open-questions) asks the owner.

**One answer errs toward a no:** `use function trim;` in a namespace of which another scanned file declares
`trim`. PHP runs its own function (*run*). The proof says no, because condition 1 still sees the declaration.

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

**The answer of the function, for one name** (run for `strrev` with the first prototype; the three rows on the
identity import and the test files with the second, through scans. Criterion 1 fixes these rows):

| The call and the scanned code | Answer |
| --- | --- |
| A plain call in a file without a namespace; in a namespace that declares no such function | Yes |
| The namespace of the call declares it, in another file; with other letter case; inside a function body | No |
| Only a parent namespace or another namespace declares it; a class has a method of that name; a variable of that name holds a closure | Yes |
| `\name(…)`, and the namespace of the call declares it or imports an alias of that name | Yes |
| `use function Lib\name`; `use function Lib\f as name`, also in a group, in a mixed group, with other letter case, and in a file without a namespace; `use function Lib\{name}`; `use function strlen as name` | No |
| `use function name;`, also in a list, with a leading `\`, and in a file without a namespace | Yes |
| The namespace of the call declares it only in a file under `tests/`, or in a file named `…Test.php`: a call outside the test files | Yes |
| The same declaration: a call in a test file | No |
| `use Lib\name` for a class; `use const Lib\name`; the import stands in another file, or in another namespace block | Yes |
| A global declaration at the top level, inside `if (!function_exists(…))` or in `namespace { … }`, seen from a plain call without a namespace, from a namespace, and from `\name(…)` | No, all three |
| `Lib\name(…)`, `namespace\name(…)`, `\Lib\name(…)`, `$f(…)` | No |
| `isset(…)` and `empty(…)` in a namespace with an unrelated `use function` | Yes |

**Why not `phpBuiltinEffectName`.** It refuses any file with a `use function` and any name that any namespace
declares (*code*). It would take the credit from real builtins in most files of a modern project.

**Why one condition more, and not `phpDeserializationBuiltin` alone.** For a file without a namespace it already
refuses a global declaration. For a call in a namespace, or with `\`, it does not. One program written in two
ordinary ways would then get two answers ([nothing fragile](../../../standards/design-principles.md#4-nothing-fragile)).

**Why the repairs are in the index, and not beside it.** A second index for `builtinFunction` alone would leave
two answers to "what does this name mean here" in one reader. The older call sites have the same defect: after
`use function unserialize;` a call of `unserialize` has no record today (*run*).

### D-2 · Who asks

`callValues` computes the answer once, in a local `own`, before its first `switch`.

**The rule for an arm.** An arm is in scope when it **adds a protection that its argument did not have**, and does
nothing else. Then replacing its result by `unknown` over the same arguments loses no dependency, and so no
record. An arm that passes a value on, binds a variable, computes a constant, reads a source or records an
operation is not in scope: there a no can lose a record or weaken a true finding, and each needs its own table.
The table applies that rule to the code of today. It is complete for `callValues` (*code*).

| Place, by the first name of the arm | What it gives today | In 07 |
| --- | --- | --- |
| `mysqli_real_escape_string` · `htmlspecialchars` (with `htmlentities`) · `urlencode` (with `rawurlencode`) · `strip_tags` · `intval` (with `floatval`, `doubleval`) · `escapeshellarg` (with `escapeshellcmd`) · `basename` · `realpath` | A protection: `escaped_routine`, `encoded`, `url_encoded`, `sanitized`, numeric, `shell_quoted`, `component`, `resolved`. Each asks `builtin` today | **Yes:** 8 arms |
| `is_numeric` (with `ctype_digit`, `is_int`, `is_string`, `is_array`, `isset`, `empty`) · `md5` (with `sha1`, `hash`, `password_hash`, `crc32`, `hash_hmac`) · `count` (with `sizeof`, `strlen`, `in_array`, `array_key_exists`, `array_search`) · `is_uploaded_file` (with `is_file`, `file_exists`, `is_dir`) | `non_content`. They ask nothing today | **Yes:** 4 arms |
| `impliedProtections` in `guards.go`: `is_numeric`, `ctype_digit`, `in_array` | A guard on the tested variable. It asks only for a function of the same file | **Yes.** The existing `return` for a hidden name also runs when the answer is no |
| `strtoupper` (with `trim`, `nl2br`, `strrev`, `stripslashes` and seven more) · `explode` · `implode` · `str_replace` · `preg_replace` (with `substr`, `strpos` and three more) | The value of an argument passed on, with what it had, or `unknown` already. No protection is added | Not in 07. A no would turn a `raw` record into `unknown` |
| `sprintf` | Passes on, and gives numeric for `%d` | Not in 07: a mixed arm. The SQL reader also reads `sprintf`, `vsprintf`, `implode` and `join` by name (`sqlTextBuiltinName`) |
| `preg_match` | `unknown`, and it binds the matches variable, whose captures can be credited | Not in 07. Without the binding the record at a later use of the variable is lost (*run*) |
| `dirname` | A constant path for an include | Not in 07. Without it an include is not followed (*run*, by the review) |
| `json_decode` | The request body as a source | Not in 07. It asks `phpBuiltinEffectName` already, which is stricter |
| `assert` | A code record for a string. For any other value `non_content`, which is a credit | Not in 07: a mixed arm, with I-3 |
| `mysqli_connect`, `mysqli_query`, `mysqli_prepare`, `mysqli_fetch_assoc`; the names of `phpCommandOps`; `define`, `file_get_contents`, `fopen`, `move_uploaded_file`, `template_from_string`, `eval`, `create_function`, `header`, `print` | A record of an operation, a source or a constant | Not in 07 |
| `die`, `exit` | Nothing. PHP lets nobody declare them (*run*) | Not in 07 |

**In an arm in scope,** the first statement of the branch that gives the protection is new:

```go
if !own {
    hidden = true
    break
}
```

`break` leaves the `switch`. Nothing else in the arm changes. An arm of the first row is entered only when
`builtin` holds, as today: with a function of that name at the top level of the same file, the arm declines as it
does today and that function is read.

**Other places of `scan/internal/langphp` that decide by the name of a function of PHP** (*code*). None is edited.
[The issues](#d-5--known-wrong-and-not-moved) carry them.

| Place | What it asks today | Why not in 07 |
| --- | --- | --- |
| `nativeCall`, `phpPlainCalls` and `operandValue` in `sql_facts.go`; `digitGuard` in `sql_digit_guard.go`; `phpWitnessBuiltin` in `summary_witness.go`; the content effects at the end of `callValues`; `twig_given.go` | `phpBuiltinEffectName`, and for some no namespace in the file | Stricter than the proof. They never credit a hidden name. 08 moves their names |
| `phpFilterPredicate` in `guards.go`; `deserialization_guards.go`; `log_content.go`; `upload.go`; `named_operations.go`; `logging.go`; `configured_logging.go`; `php_url_open.go`; `deserialization.go` | `phpDeserializationBuiltin` | They get the two repairs of [D-1](#d-1--the-question) through the index (W-4, W-5). They do not get condition 2: a global declaration seen from a namespace or from `\` (N-6) |
| `accountCall` in `recovery_delivery.go`; `keyConditionGuards` and the other three places in `mass_assignment.go`; `exposure.go`; `page_maps.go`; `page_calls.go`; `command.go`; `terminatingCall` in `control.go` | `builtin`: the same file only | Credits and operations by spelling. The same defect as #809 for other families. I-3 |
| `sqlTextBuiltinName` in `sql_text_follow.go`, with its callers in `sql_text_pieces.go`, `sql_text_record.go` and `named_operations.go`; `array_push` in `sql_text_follow.go` | The same file only, or nothing | They read SQL text by the name of the call. I-3 |
| `phpLanguageCallback` in `function_uses.go` | Nothing | It decides which calls hand a function on. I-3 |
| `passwordHashCall` in `security_fields.go`; `password_hash.go`; `account_plain.go`; `authorization_guards.go` | The same file, or nothing | They report a weakness or a guard of another analyzer. I-3 |

### D-3 · What follows a no

One thing, for every arm in scope: **the call is left unresolved.** `hidden` is true, the `switch` ends, and
`callValues` goes to its end as it does today for a call that it cannot resolve. The two lookups before that end
get one condition each, so that no body is read for a hidden name:

```go
if fn := f.helperFunction(qname); fn != nil && !hidden {
if target := f.uniqueFunction(qname); target != nil && !hidden {
```

The end of `callValues` is not edited (*code*). For a call whose arguments depend on input it returns those
dependencies with the protection `unknown` and the gap `php_call_unresolved`. For a call with no such argument it
returns the arguments as they are, and no record depends on it.

**The property that the tests assert.** Take a program in which the name is PHP's own, and the same program with
one of the hiding forms of [D-1](#d-1--the-question) added. The two give the same records by kind, by file and line
of the operation, and by sources. In the second, the protection of each path through the call is `unknown`, and
the record has the gap `php_call_unresolved`. This was run on the base and on the prototype with 4,020 programs: the 34 names of the 12 arms and 15 names of
arms that are not in 07, in 20 forms of which 12 hide the name, before an output, a command, a file read and an
SQL query (*prototype*; `probe2_test.go`). No record left and none appeared, and no name outside the 12 arms
moved. Taking `&& !hidden` out of either lookup loses a record (*prototype*).

**Why no body is read.** The first design read the project's function after a no. The review showed by runs that a
record then leaves when that function returns a constant, and that `uniqueFunction` takes an unrelated function of
the same bare name, so a true `raw` finding vanished. Each such form would have needed its own rule. Not reading
gives one result for every form.

**For a guard** the same holds in its own terms: after a no the condition implies nothing, as a call of any other
function implies nothing today. The record stays, with the protection that it has without the guard.

### D-4 · The records that move

**At the places in scope a record moves in one way only: a protection that was given by the spelling of the name
becomes `unknown` with a gap, or a guard is no longer seen.** No record leaves, none appears, none moves toward
Protected. Rows W-4 and W-5 are the two repairs of [D-1](#d-1--the-question) at the older call sites.

Each row was run on the base and on the prototype (*prototype*: `probe2_test.go`, `probe_test.go`,
`b_probe_test.go`, and the reviewer's two probe files). The rows are new; the letters of the first table of this
section are not kept.

| # | The code | Today | After 07 | Direction |
| --- | --- | --- | --- | --- |
| W-1 | A call of one of the 8 arms that ask `builtin`, under a name that is not PHP's own by [D-1](#d-1--the-question): declared in the namespace of the call in another file (the rows of #809), also in other letter case, inside an `if`, inside a function body or in the braced form; imported by `use function`, with or without an alias, in a group, from scanned or unscanned code; or declared globally, at the top level or as a polyfill. With or without an unrelated function of that name elsewhere | The arm's protection where it counts for the operation: `encoded`, `guarded`. `raw` where it does not, such as `htmlspecialchars` before `system` | `unknown`, with `php_call_unresolved`. The same record, the same sources | Away from Protected, or from `raw` to `unknown` |
| W-2 | A call of one of the 4 arms that ask nothing, in the same forms, and also with the function declared in the same file | `encoded` or `guarded` | The same as W-1 | Away from Protected |
| W-3 | A condition with `is_numeric`, `ctype_digit` or `in_array` under such a name, before an operation | `guarded` | `raw`: the guard is not seen. The same record | Away from Protected |
| W-4 | One of the 13 older call sites after `use function name;`, such as `use function unserialize;` and a call of `unserialize` | No record, or a guard of `filter_var` that is not seen | The record of PHP's operation, or the guard | **A record appears,** or toward Protected for the guard. Right by PHP |
| W-5 | One of the 13 older call sites, and a test file declares the name in that namespace | No record | The record of PHP's operation | **A record appears.** Right by PHP |

**In the SQL reader** the record keeps its place and its two gaps `query_text_interpolated` and
`input_validation_absent`, and gains `php_call_unresolved`. For `intval` the gap `validation_type_only` of today
becomes `input_validation_absent`.

**What does not move, though the name is involved** (each *run* on both builds, equal):

| Form | Why |
| --- | --- |
| `use function name;`, also in a list, with `\`, without a namespace, with an unrelated function elsewhere | The identity import is PHP's own function |
| A mock of the name in `tests/`, for a call or a guard outside the test files | Test declarations do not count there |
| `\name(…)` beside a declaration in the namespace or an alias; an unrelated function of the name in another namespace | PHP's own by the rule |
| `trim`, `nl2br`, `strtolower`, `stripslashes`, `substr`, `preg_replace`, `preg_match`, `sprintf`, `explode`, `implode`, `dirname`, `str_replace`, `json_decode`, `assert`, in every hiding form | Their arms are not in 07 |
| A function at the top level of the same file, for the 8 arms that ask `builtin` | The arm declines today and that function is read. Unchanged |
| A method, a static method, `$f(…)`, a string callable, `name(...)`, a class or constant of the name | No arm has such a callee |

**What the owner is asked to accept.** W-1 to W-3 as the purpose. W-4 and W-5 as corrections that add records. No
other class exists. A moved record that fits no row halts the work ([section 5](#5-agent-implementation-rules)).

**On real code** (*prototype*, offline, base against prototype). Byte-identical reports on 13 trees: DVWA and
vuln-symfony at the pins of the baseline, VulnerableSymfony, vuln-drupal, php-goof, VulnerableApp-php,
laravel-vuln-lab, a small SQL sample, and the vendored packages Doctrine, Monolog, Nikic, Sebastian and Twig.
Doctrine differed with the first prototype, by the identity import, and is equal now. Not scanned: PHPUnit, whose
scan does not end on the base either, WordPress and the Laravel framework.

### D-5 · Known wrong and not moved

These forms are wrong today and are the same after 07 (*run*, *prototype*). 07 does not repair them: each is a
defect of a route or of a place that is out of scope, and a repair here would be one more rule for each
([the stop rule](../../../standards/design-principles.md#4-nothing-fragile)). The lead files the issues before the
pull request is ready and links them.

| # | Form | Today and after | Issue |
| --- | --- | --- | --- |
| N-1 | `\htmlspecialchars($q)` in a file whose namespace declares that name; a plain call in `namespace App` after `namespace Other; function htmlspecialchars…` in the same file | `raw`: the function of the same file is read, though PHP runs its own. An arm that asks nothing, such as `md5`, credits these forms, rightly | I-1 |
| N-2 | A call that has no arm in 07, such as `strrpos` or `trim`, and one unrelated function of that name in another namespace | The unrelated body is read | I-1 |
| N-3 | The name is declared in the call's namespace in another file, and in another namespace in the same file | No record: the wrong body is read | I-1 |
| N-4 | `App\system`, `App\header`, `App\file`, `App\mysqli_query`, declared in another file | The record of PHP's operation | I-3 |
| N-5 | `if (!\is_numeric($v)) { exit; }` | No guard: the guards do not read a name with `\` | I-3 |
| N-6 | A call of `unserialize` in a namespace, and a global polyfill of it | The record of PHP's operation | I-3 |
| N-7 | Code inside `namespace App { … }` | No record at all, for `echo htmlspecialchars($_GET['q'])` | I-4 |
| N-8 | `App\trim`, `App\sprintf`, `App\preg_match`, `App\dirname`, `App\assert`: an arm that is not in 07, under a name of the project | The arm answers by the spelling: the value is passed on, the matches are bound, the path is computed, `assert` credits | I-3 |
| N-9 | A function of the project behind a name of W-1 | Its body is not read: a sink in it is not found, today and after | I-1 |

- **I-1:** the helper lookup finds a function by its bare name. It ignores the namespace, an import and an alias.
- **I-2:** a followed function does not bind an argument that it gets by reference.
- **I-3:** the other places of [D-2](#d-2--who-asks) decide by spelling. Each needs its own table of moved records,
  because there a no removes a record or weakens a true finding.
- **I-4:** the braced form of a namespace. Observed in two probes and not examined.

`strip_whitespace`, `template_from_string` and `twig_template_from_string` are names of arms and no functions of
PHP. 07 does not treat them differently: the proof does not ask for a list. 08 gives them no checked row.

### D-6 · What the proof cannot see

| It does not see | So |
| --- | --- |
| A file that is not scanned: `vendor/`, generated code, code that `eval` declares | A function declared there is taken for PHP's own. [OQ-2](#10-open-questions), with an issue |
| Which files are loaded together | A declaration anywhere in the scanned set, outside the test files, counts for every call in that namespace. This errs toward a no |
| A test file that `phpTestFile` does not know: another folder name, another suffix | Its declarations count for all code. This errs toward a no |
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
  Protected after. Any lost record: no row of D-4 loses one.
- **The sample case.** A fixture cut from a sample application waits for the owner's decision on the licences
  ([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)). Before the launch 07 has synthetic
  fixtures only: the programs of [section 7](#7-test-strategy), written in the test, with other names and other
  shapes than the issue. The pull request says so. No answer key is opened.

### The seam: what 02 and 08 rely on

Contract 02 is superseded by the plan and relies on nothing here. The heading keeps its name for the links.

| Who | Relies on |
| --- | --- |
| 08, item T2-6 | `builtinFunction(m, callee)` is the one function of the PHP reader that says where a function name comes from. Because the proof asks for no list, "PHP has this function" comes from the row, which was checked on the interpreter. After a no, 08 leaves the call unresolved as [D-3](#d-3--what-follows-a-no) says, and reads no body |
| 08, item T2-6 | The locals `own` and `hidden` in `callValues`. An arm that asks the table keeps them |
| T2-2 and T2-4, for JavaScript | Nothing of the code. The rule is the model: the language's own resolution, asked before the credit |

### Language-specific conditionals

None in shared code. Every changed line is in `scan/internal/langphp`. No shared type, function, table or status
changes, and no shared code learns the language.

### The five questions

1. **Which pattern?** A value is credited because a called name is spelled like a trusted function, though at that
   place the name means code of the project.
2. **Which rule finds it?** The language's own rule for what a name means at a call, asked before the credit.
   Three cases: a function declared in the namespace in another file; a name bound by an import with an alias; a
   tested condition under a declared name. Each was run with all 34 names of the arms in scope.
3. **Every language? Which package?** The rule is a rule of PHP, and it lives in `langphp`, where the names and the
   credits by spelling are. The fact it gives, "the name is the language's own", is one that every reader can give.
   JavaScript gets its own with [T2-2 and T2-4](implementation-plan.md#the-ordered-list). Nothing here needs reading
   that `functionBindings` does not do already.
4. **The simplest version, and what is lost?** One function, one statement in 12 arms, two conditions. Lost: the
   project's function is not read, so #809's rows are `unknown` and not `raw`; the arms that add no protection keep
   their spelling; the credit under a polyfill goes.
5. **How does it fail, and who sees it?** A wrong no gives `unknown` with a gap, or `raw` after a guard: a record in
   Review that a person reads. It cannot remove a record. A wrong yes needs code that was not scanned
   ([D-6](#d-6--what-the-proof-cannot-see)); nobody sees that, and the limit is stated with an issue.

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-07-php-builtin-proof`, created from the tip of
  `scan-declared-facts-plan`. Verify `pwd`, `git branch --show-current`, `git status --short --branch`
  and `git worktree list` first. No other worktree, clone or copy.
- Push that branch only. Open a **draft** pull request against `scan-declared-facts-plan`. Never merge, never force-push.
- **May be adapted:** the names of unexported helpers in the test, the layout of the test tables, the wording of
  comments. **May not:** the invariants, the two conditions and the two repairs of [D-1](#d-1--the-question), the table of
  [D-2](#d-2--who-asks), the result of [D-3](#d-3--what-follows-a-no), the scope, the meaning of a test.
- **Add nothing.** No new route, no reading of a body after a no, no list of names, no exception for a name, no
  further arm, no repair of a row of [D-5](#d-5--known-wrong-and-not-moved), though each is in reach.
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
   [D-5](#d-5--known-wrong-and-not-moved) moves. **A record that leaves is always a halt.**
4. A record at a place where the project declares and imports nothing of the name changes.
5. A file outside [section 3](#3-scope) is needed, or the body of `helperFunction` or `uniqueFunction` seems to need
   an edit, or `phpDeserializationBuiltin` more than its one lookup.
6. A program of [D-1](#d-1--the-question) gives another answer on the PHP of this computer.
7. A review finds a third form of one problem. The approach changes; the form is not repaired.
8. The same test fails three times without a clear next step.

## 6. Acceptance criteria

"The plain program" has the name as PHP's own. "A hiding form" is one of: the name declared in the namespace of the
call in another file; imported by an alias; declared globally inside `if (!function_exists(…))`. "Unresolved"
means: the same records as the plain program by kind, file, line and sources; the protection of each path through
the call is `unknown`; the record has the gap `php_call_unresolved`. `<base>` is the tip of
`scan-declared-facts-plan`.

| # | Criterion | Test or check |
| ---: | --- | --- |
| 1 | `builtinFunction` gives the answer of each row of the second table of [D-1](#d-1--the-question), for a name that is no name of #809 | `TestBuiltinFunction` |
| 2 | **#809.** Each row of the issue's table, with the function in another file of the namespace, is unresolved at the operation that the issue names: `htmlspecialchars`, `strip_tags`, `urlencode`, `intval`, `escapeshellarg`, `basename`; `md5` and `is_string` also declared in the same file. No function body is read: with a body that returns a constant the record stays, and with a body that calls `system` no record appears in the declaring file | `TestHiddenBuiltinIsUnresolved` |
| 3 | **Each arm, by name.** One named row for each of the 12 arms of [D-2](#d-2--who-asks), with a name that #809 does not use where the arm has one (`htmlentities`, `rawurlencode`, `floatval`, `escapeshellcmd`, `realpath`, `mysqli_real_escape_string`, `ctype_digit`, `sha1`, `strlen`, `is_file`), in each of the three hiding forms, in namespaces of two levels: unresolved | `TestHiddenBuiltinIsUnresolved` |
| 4 | **No record leaves.** For each row of criterion 3, also with one unrelated function of the name in another namespace that returns a constant: unresolved, and the record count equals that of the plain program | `TestHiddenBuiltinIsUnresolved` |
| 5 | **A real builtin keeps its credit.** Each gives the value that it has at the base, as a literal: a plain call in a namespace; `\name(…)`; a namespace with an unrelated `use function`; `use function name;`, also in a list, with a leading `\` and without a namespace; `\name(…)` beside an alias of that name; `\name(…)` where another file declares it in the namespace; a class import of the same word; one unrelated function of the name in another namespace; a declaration of the name in `tests/` and in a file named `…Test.php`; `\md5(…)` in a file whose namespace declares `md5` | `TestBuiltinKeepsCredit` |
| 6 | `isset($x)` and `empty($x)` give `encoded` at an output, in a namespace with a `use function` | `TestBuiltinKeepsCredit` |
| 7 | **Guards.** `if (!g($v)) { exit; }` before `readfile` gives `guarded` for PHP's `is_numeric`, `ctype_digit` and `in_array`, also after `use function g;` and with a mock of `g` in `tests/`. It gives `raw`, with the same record, when `g` is declared in another file, imported by an alias, or declared globally inside `if (!function_exists(…))` | `TestBuiltinGuardNeedsOrigin` |
| 8 | **The shape of the diff.** `git diff <base> -- scan/internal/langphp/calls.go` shows one added line that sets `own` and `hidden`, with its comment, 12 added statements `if !own { hidden = true; break }`, and two conditions that gained `&& !hidden`: no removed line but those two. `guards.go` shows one changed condition. `deserialization_binding.go` shows the second set, the skipped clause, the method `declares` and its one use. `git diff --stat <base> -- scan/internal/langphp` names only the five files of [section 3](#3-scope) | The commands, in the pull request |
| 9 | No existing test, fixture or golden file changed, and `go test ./scan/... ./agent/... -count=1` passes | `git diff --name-status <base>` and the test run |
| 10 | **Nothing else moves.** The programs N-1 to N-9 of [D-5](#d-5--known-wrong-and-not-moved), the names `trim`, `nl2br`, `strtolower`, `substr`, `preg_replace`, `preg_match`, `sprintf`, `explode`, `implode`, `dirname`, `str_replace`, `json_decode` and `assert` in the three hiding forms, and the four operations `system`, `header`, `file` and `mysqli_query` under a function of that name in another file, give equal records at `<base>` and at the head | A scratch test outside the checkout, run on both; its output in the pull request. It is not committed |
| 11 | **The checkpoint.** DVWA and vuln-symfony were scanned offline after the change and compared with the baseline, record by record, as [D-7](#d-7--the-checkpoint-and-the-sample-case) says. No record moved, or each moved record names its row of D-4 and the builder read its source. The headline measure is stated before and after | The two commands, the comparison and the numbers, in the pull request |
| 12 | **Synthetic fixtures only.** The diff adds no file under a `testdata` folder and no file cut from a sample, and the pull request says that a sample case waits for the licence decision | `git diff --name-status <base>` and the sentence in the pull request |
| 13 | **Each condition is covered.** Each line of the [mutation table](#7-test-strategy) was taken out once, alone, and the named case failed for that reason | The list in the pull request |
| 14 | **PHP's rule.** Each program of the first table of [D-1](#d-1--the-question), and `use function trim;` in a namespace of which another file declares `trim`, gives the stated output on the PHP of this computer | The output of `php`, in the run log and the pull request |
| 15 | `gofmt -l scan/internal/langphp` prints nothing. `go vet ./scan/internal/langphp`, `go test -race ./scan/internal/langphp -count=1`, `go run ./tools/mdlint -base <base>`, `go test ./tools/docguard -count=1` and `go run ./tools/prsize -base <base> -body <body file>` are clean, and the count is at or near 8 | The commands |
| 16 | The issues I-1 to I-4 and the issue of [OQ-2](#10-open-questions) exist and are linked | The links |
| 17 | **The older call sites.** `unserialize($_GET['q'])` in a namespace gives one deserialization record after `use function unserialize;`, and with a function `unserialize` of that namespace in `tests/`. It gives none after `use function Lib\{unserialize};`. `TestDeserializationPHPBindingAcrossFiles` passes unedited | `TestIdentityImportAndTestFiles` |

## 7. Test strategy

All tests are new, in `scan/internal/langphp/builtin_origin_test.go`. No test names a sample application. The
programs are written in the test and placed with `phpFixture`; no fixture file is added.

| Test | Layer | What it proves |
| --- | --- | --- |
| `TestBuiltinFunction` | Unit, one table, on a set without a scan | Criterion 1. It walks the calls of `index.php` and asks the function for each callee |
| `TestHiddenBuiltinIsUnresolved` | A scan of a small program, one table with one named row for each arm | Criteria 2 to 4. A helper scans the plain program and the program with the hiding form, and compares them as the definition of "unresolved" says. So no expected record is written by hand |
| `TestBuiltinKeepsCredit` | A scan, one table | Criteria 5 and 6, with literal values |
| `TestBuiltinGuardNeedsOrigin` | A scan, one table | Criterion 7 |
| `TestIdentityImportAndTestFiles` | A scan, one table | Criterion 17 |

```sh
go test ./scan/internal/langphp -run 'TestBuiltinFunction|TestHiddenBuiltinIsUnresolved|TestBuiltinKeepsCredit|TestBuiltinGuardNeedsOrigin|TestIdentityImportAndTestFiles' -count=1
```

**Reference data.** The expected answers of criterion 1 and the literals of criteria 5 to 7 and 17 are in this page
and were run. The plain program is the reference of a hidden one.

**Names and shapes.** The rows of #809 are in the test under the issue's names, because the issue is the reproducer.
Every arm has a row of its own under another name where it has one, and the namespaces (`Shop`, `Acme\Util`) are
not those of the issue.

**Left out on purpose.** No test pins a row of [D-5](#d-5--known-wrong-and-not-moved): a test of a known defect
would have to be edited by its repair. Criterion 10 shows by a run on both builds that those rows did not move. No
test of a judged scan.

**Mutation checks.** Each is made once, alone, in the working tree, and restored
([proof of coverage](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).

| Taken out or changed | Must fail |
| --- | --- |
| The new statement, in each of the 12 arms in turn | Criterion 3, the row of that arm: 12 checks |
| `&& !hidden` at `uniqueFunction` | Criterion 2, the body that returns a constant; criterion 4 |
| `&& !hidden` at `helperFunction` | Criterion 2, `md5` declared in the same file with a body that returns a constant |
| The new condition in `impliedProtections` | Criterion 7, the rows of another file, of an import and of a polyfill |
| Condition 2 of [D-1](#d-1--the-question), the global declaration | Criterion 1, the three rows of a global declaration with a namespace or `\`; criterion 3, the polyfill rows |
| The skipped clause of the identity import | Criteria 5 and 7, the rows of `use function name;`; criterion 17 |
| "Outside a group" in that rule | Criterion 1, `use function Lib\{name}`; criterion 17, its last row |
| The second set for test files: all declarations in one set | Criteria 5 and 7, the rows of a mock; criterion 17 |
| `declares` reads the second set for every call | The same rows |
| `builtinFunction` returns false for every name with a leading `\` | Criterion 5, the rows with `\` |
| `own` is computed as `true` | Criteria 2, 3 and 7 |

## 8. Execution sequence

**First failing test:** `TestHiddenBuiltinIsUnresolved`, the first row of #809.

1. **The gates and the base.** Log the answers and `php --version`. Run the programs of criterion 14 once and log
   their output.
2. **The five tests,** red: criteria 2, 3, 4, 7 and 17 fail in the rows that move, and the rows that exist to hold
   pass already.
3. **`functionBindings`.**

   ```go
   type phpFunctionBindings struct {
       declared     map[string]bool // outside test files
       testDeclared map[string]bool // in test files; they count only there
       imported     map[string]bool
   }

   // in the walk, for a function_definition:
   into := b.declared
   if phpTestFile(file) {
       into = b.testDeclared
   }
   // in the walk, for a use declaration:
   for alias, target := range phpFunctionImports(m, n) {
       if strings.EqualFold(alias, target) && phpField(n, "body") == nil {
           continue // use function trim: the global function itself
       }
       b.imported[phpImportKey(file, start, alias)] = true
   }

   // declares reports a declaration of the function that counts for a call in the given file.
   func (b *phpFunctionBindings) declares(file, namespace, name string) bool {
       key := phpFunctionKey(namespace, name)
       return b.declared[key] || phpTestFile(file) && b.testDeclared[key]
   }
   ```

   `phpDeserializationBuiltin` reads `b.declares(m.file, scope.namespace, name)` in place of `b.declared[…]`.
   Criterion 17 goes green.
4. **`builtinFunction`.** `TestBuiltinFunction` goes green.

   ```go
   // builtinFunction reports whether the function that a call names is PHP's own at that place:
   // PHP resolves the written name to the global function, and no scanned file declares a
   // global function of that name.
   func (s *phpSet) builtinFunction(m *phpModule, callee *sitter.Node) bool {
       if callee == nil || !s.phpDeserializationBuiltin(m, callee) {
           return false
       }
       return !s.functionBindings().declares(m.file, "", strings.TrimPrefix(phpText(m, callee), `\`))
   }
   ```

5. **`callValues`.** One line before the first `switch`, the statement of [D-2](#d-2--who-asks) in 12 arms, and the
   two conditions of [D-3](#d-3--what-follows-a-no).

   ```go
   own, hidden := f.set.builtinFunction(f.module, phpCallee(n)), false
   ```

6. **`impliedProtections`.**

   ```go
   if _, shadow := m.funcs[name]; shadow || !f.set.builtinFunction(m, phpCallee(c)) {
       return
   }
   ```

7. **The whole suite,** then the mutation checks, then criterion 10 in a scratch copy of both builds.
8. **The checkpoint** ([D-7](#d-7--the-checkpoint-and-the-sample-case)).
9. **The pages:** the change log here, and the state in `index.md` and the plan.
10. **The verifier,** then the draft pull request.

The prototype of steps 3 to 6 is `prototype.diff` beside the scratch copy of this page. With it every test of
`scan/internal/langphp` passes, and `scan/cli` fails only the five tests that need files which the scratch copy
does not have, as on the base (*prototype*).

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every [start gate](#start-gates) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 17 hold, each with its evidence in the pull request.
- [ ] The headline measure and the checkpoint table are in the pull request, each moved record with its row of D-4.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only, with the summary line of `tools/prsize` beside the estimate.
- [ ] The issues are filed and linked. #809 is linked as closed by the pull request.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The review passes ended as [review passes](../../../standards/pr-process.md#review-passes-run-in-series) says.
- [ ] Both indexes name the state. The pull request is a draft and links this page.

## 10. Open questions

**Answered by the owner on 2026-12-28, before the independent review:** "spec 07 - I agree with your
recommendations". That answer was given to the questions as they stood then. The review changed what the contract
does, so **the four questions are asked again below, as they stand now.** The first answer is kept as the record
and is no start gate.

**Answered again by the owner on 2026-12-28, after the review and the corrections:** "yes to all four", on the
lead's condition that the second independent review of the corrected prototype finds nothing that needs a change.
OQ-1 to OQ-4 below are each accepted as recommended.

**The condition of the second answer was not met (2026-12-28).** The second independent review of the corrected
prototype found changes that are needed. So the acceptance does not stand, the contract is held, and the four
questions are asked anew when it reopens.

**OQ-1, for the owner: a project that declares a global function with the name of a PHP function.** PHP refuses a
second global function of a name that it has, so this is a polyfill inside `if (!function_exists(…))`, in older
code or in code that must run without an extension. The scanner does not know which PHP runs the project. With
this contract, every call of that name in the project loses the protection: the record stays and goes from
Protected to Review, with the gap that names the call. On a PHP that has the function, that protection was right.
No record disappears. It concerns the 34 names of the 12 arms, such as `htmlspecialchars`, `intval`, `md5`,
`hash_hmac`, `ctype_digit`; a polyfill of another name changes nothing. None of the 13 scanned trees has such a
record. *Recommendation:* accept. *The other way:* a global declaration does not count when the name is in
`php_builtins.txt`. That keeps the protection. It costs a second rule and a list in the proof, and a project on a
PHP without the function is credited for code that never ran.

**OQ-2, for the owner: unscanned files.** A function that is declared only in a file that is not scanned, such as
one under `vendor/`, and called without an import, is taken for PHP's own and keeps the protection. That is
today's behavior, and it stays. *Recommendation:* accept as a stated limit, with an issue before the pull request
is ready.

**OQ-3, for the owner: the project's own function is not read.** Where a project gives one of the 34 names to its
own function, by a declaration in the namespace or by an import, the record of a call goes to Review as `unknown`.
It does not become a finding, though #809 expected `raw`: the scanner does not read that function. The reason is
the review: reading it made records disappear, and read unrelated functions of the same name, so a true finding
vanished. This way nothing disappears, nothing becomes Protected, and the decision model sees the record with the
gap. On a project that does this, the decided share falls by those records. *Recommendation:* accept, and close
#809 with a note that the result is Review. Reading the right function needs I-1 first. *The other way:* read the
body where exactly one function of that name exists in the namespace of the call. That is a new rule on a route
that two reviews found faulty; not before the launch.

**OQ-4, for the owner: what 07 leaves alone, and the two corrections that reach further.**

- *Left alone:* the arms that add no protection (`trim`, `sprintf`, `preg_match`, `dirname` and the like) and every
  operation (`system`, `header`, `unserialize`). A project function with such a name is still taken for PHP's.
  There a no would weaken a true finding or lose a record, so they wait for I-3 with their own table.
- *Reaching further:* the two corrections of [D-1](#d-1--the-question) are in the shared index. So at the 13 older
  call sites a record **appears** where it was missed: a call of `unserialize` after `use function unserialize;`,
  or in a namespace in which a test declares a mock of it. A `filter_var` guard after `use function filter_var;`
  is seen, which moves that record toward Protected, rightly. This concerns projects that import PHP's functions
  by `use function`, a common modern style. None of the 13 scanned trees changed.

*Recommendation:* accept both. *The other way for the second:* a second index for the new function only. Then no
record appears, and the reader has two answers to one question.

**The four questions are the questions.** The plan lists them as
[waiting for track 2](implementation-plan.md#waiting-for-track-2). The numbers that the first plan gave to such
decisions are not used here.

**What the plan and 08 must change, now that this contract is taken.**

| Where | Change |
| --- | --- |
| The plan, [the list of track 2](implementation-plan.md#the-ordered-list), T2-5 | It needs no baseline of 09: its base is the branch of the plan, and its checkpoint is [D-7](#d-7--the-checkpoint-and-the-sample-case). The contract is written, not "being rewritten". It is built before the launch. Its result is "the credit is withdrawn and the record is in Review", not "the project's function is read" |
| The plan, [waiting for track 2](implementation-plan.md#waiting-for-track-2) and [the existing contracts](implementation-plan.md#the-existing-contracts) | "The three decisions of the builtin proof" are OQ-1 to OQ-4 of this page. The row for 07 names this contract as adopted |
| The plan, where it lists places that credit by a name | The places of [D-2](#d-2--who-asks) that are not in 07, and the issues I-1 to I-4 |
| 08, item T2-6 | It reads `own` and `hidden`. "PHP has this function" comes from the row. After a no it leaves the call unresolved and reads no body. The arms that 07 leaves out (`trim`, `sprintf` and the like) are not bound: 08 says so or waits for I-3 |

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
4. The whole change is: two repairs in functionBindings with one new method, one small function, one line in
   callValues that calls it, one statement in 12 arms, two conditions before the helper lookups, and one condition
   in impliedProtections. Section 8 has each as a skeleton. Change nothing else. After a no the call is left
   unresolved: never read a function body in its place. Do not edit the bodies of helperFunction or
   uniqueFunction. Add no further arm, though trim and its like look the same: D-2 says why they wait. Do not
   repair a row of the table "Known wrong and not moved". Add no list of names and no exception for a name.
   Change no existing test, fixture or golden file.
5. The tests compare a hidden program with its plain program. Do not write the expected record of a hidden form
   by hand. A record that leaves, in any test or scan, is a halt.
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
   and namespaces that the tests do not use, and check in a scratch copy that each keeps its record as unknown. Take one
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

| What the reviews found | How this page answered then. The W rows are those of the first table of D-4, which the review of the same day replaced |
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

**2026-12-28, the independent review of the contract and its prototype** (reviewer model: Opus; repaired by the
author, model: Fable, on the lead's instruction; no subagent). Before any build. Verdict of the review: "ready
after the listed changes; do not build it as written". Each finding was first reproduced by a run on the base and
on the first prototype, then answered, and every probe of the author and of the reviewer was run again on the
second prototype.

| Finding | Verified | Answer |
| --- | --- | --- |
| F7-01 · `use function trim;` was taken for project code | Yes: seven rows of the review reproduce | Fixed in `functionBindings`, as the review showed, with "outside a group" kept. All rows return to the base, and Doctrine is byte-identical. The older call sites get it too: W-4, OQ-4 |
| F7-02 · `raw` and `unknown` records disappeared, and the owner was not told | Yes | Fixed by the reviewer's second option, as the lead directed: after a no the arm leaves the call unresolved and no body is read ([D-3](#d-3--what-follows-a-no)). 4,020 programs on both builds: no record left, none appeared. The arms that add no protection left the scope, because there the same answer turns `raw` into `unknown` or loses a binding ([D-2](#d-2--who-asks)) |
| F7-03 · a mock in `tests/` changed the result of production code | Yes, through the command line too | Fixed: declarations of test files count only for calls in test files. The review's program keeps its record and its guard |
| F7-04 · ten arms had no named test | Yes | Criterion 3 has one named row for each arm, and the mutation table one check for each |
| F7-05 · the SQL reader keys on `sprintf`, `vsprintf`, `implode`, `join` | Yes | Those arms are not in 07. `sqlTextBuiltinName` is named in [D-2](#d-2--who-asks) |
| F7-06 · unnamed places, and the credit of `assert` | Yes | Named in D-2 and N-8 |
| F7-07 · forms that moved without a row | Yes | Each form of the review's table is in W-1, or in "what does not move" of [D-4](#d-4--the-records-that-move) |

| Section | Change |
| --- | --- |
| 0, 2, D-3 | After a no: unresolved, no body read. The invariants say that no record leaves or appears |
| D-1, 3, 8 | The two repairs of `functionBindings`; `deserialization_binding.go` joins the file list |
| D-2 | 12 arms, by the rule "adds a protection and does nothing else", in place of 21 |
| D-4 | Rewritten: W-1 to W-5, with new numbers. The twelve rows of the first table do not apply |
| D-5 | N-2 reworded, N-8 and N-9 added. N-1, N-3 to N-7 keep their numbers |
| 6, 7 | Criteria 2 to 5, 7, 8 and 10 reworded, 17 added. `TestHiddenBuiltinReadsAsProjectCode` is `TestHiddenBuiltinIsUnresolved`; `TestIdentityImportAndTestFiles` is new |
| 10 | The four questions are reworded for what the contract does now. The owner's first answer is kept and is asked again |

