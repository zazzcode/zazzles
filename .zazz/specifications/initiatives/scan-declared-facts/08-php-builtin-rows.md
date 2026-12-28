# Declared facts 08 — The builtins of PHP that credit, as rows

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-08-php-builtin-rows`
**Initiative:** [Declared facts](index.md), deliverable 08 of the
[implementation plan](implementation-plan.md#08--the-builtins-of-php-that-credit-as-rows)
**Deliverable:** the kinds `encodes`, `independent` and `carries`, 33 checked rows for builtins of PHP, and the
PHP reader that credits those names only through a row
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree; this deliverable is one branch and one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "08" · **Tracking:** the run log only
**Implementation:** one Opus implementer. Review by Fable ([the plan's table](implementation-plan.md#specifications-to-write))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [The rows](#the-rows) ·
[The names that stay](#the-names-that-stay) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function and test named here was read in this checkout at
`fb85dfe7b`. A name that does not exist yet is marked **new**. Names that 01, 03, 04 and 07 build are cited as
the plan gives them: their contracts were not written when this one was drafted. Nothing here was run. The runs
on PHP 8.6.0 are the proposal's, of 2026-12-27. The builder runs each again.

## 0. Capability

### Why we need this

After [07](07-php-builtin-proof.md) a builtin is bound by its origin. What it does is still a string in the
reader, and nobody recorded a check. The checks of the proposal found three calls that are credited wrongly:

```php
<?php
$q = $_GET['q'];
echo md5($q, true);                              // raw bytes, recorded as encoded
echo strip_tags($q, '<a>');                      // keeps <a onclick=…>, recorded as sanitized
echo '<a title="' . strip_tags($q) . '">x</a>';  // keeps the quote, recorded as sanitized
```

`callValues` looks at the name and not at the arguments
([#860](https://github.com/zazzcode/zazzles/issues/860), [#861](https://github.com/zazzcode/zazzles/issues/861)).

### What changes

The table gets its first three kinds about arguments. 33 builtins of PHP become rows, each checked by a run on
PHP 8.6.0. A row names the arguments that its check covered. The PHP reader credits these names only where the
origin function of 07 gives the proof, the lookup gives the row, and every argument of the call is one that the
row names. The record lists the row. 10 names stay in the reader, each with its reason. The three calls above
lose their credit. No other record changes its protection.

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions.
- The plan: [08](implementation-plan.md#08--the-builtins-of-php-that-credit-as-rows), [S1](implementation-plan.md#s1--the-types)
  to [S5](implementation-plan.md#s5--the-saved-fields), [S7](implementation-plan.md#s7--binding-in-a-reader),
  [S8](implementation-plan.md#s8--no-table-moves-as-a-whole), [S10](implementation-plan.md#s10--the-evidence-of-a-row),
  [S11](implementation-plan.md#s11--existing-tests), [decisions 2, 5, 6 and 17](implementation-plan.md#decisions-for-the-owner),
  [pull requests](implementation-plan.md#pull-requests), [conditionals](implementation-plan.md#language-specific-conditionals-in-shared-code).
- The contracts below this one, as merged: 01 (types, lookup, row tests, check script), 03 (saved fields),
  04 (collector of misses, `factstest`, the conformance test of `langphp`), [07](07-php-builtin-proof.md).
- The design: [rules for the builder](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder);
  [the types](../../../proposals/unread-code-facts-implementation.md#the-types), the fields `From`, `Free`,
  `Contexts`, `Class` and `FactSlot`; the kinds [`carries`](../../../proposals/unread-code-facts-implementation.md#carries),
  [`encodes`](../../../proposals/unread-code-facts-implementation.md#encodes) and
  [`independent`](../../../proposals/unread-code-facts-implementation.md#independent);
  [what the checks found](../../../proposals/unread-code-facts-implementation.md#what-the-checks-found), rows 7 and 10 to 13;
  [the PHP lists, name by name](../../../proposals/unread-code-facts-implementation.md#the-php-lists-name-by-name);
  [the tests](../../../proposals/unread-code-facts-implementation.md#the-tests);
  [slice 4](../../../proposals/unread-code-facts-implementation.md#slices-4-to-7);
  [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not).
- Issues #860 and #861, in full.

| Standard | What it governs here |
| --- | --- |
| `.zazz/standards/declared-facts.md` (new in 02) | The safety rule, the checklists, the list of known exceptions |
| [Scan design](../../../standards/scan-design.md), [tracing](../../../standards/tracing.md), [general detection](../../../standards/general-detection.md), [analyzers](../../../standards/analyzers.md) | Saved records, unread code, one rule for every language |
| [Saved results](../../../architecture/saved-results.md) | `declared_facts` on a record |
| [Testing](../../../standards/testing.md), [code structure](../../../standards/code-structure.md) | Protected tests, mutation checks, no new name table |
| [PR process](../../../standards/pr-process.md), [PR slices](../../../standards/pr-slices.md), [spec hygiene](../../../standards/spec-hygiene.md) | The alert, the passes, the count, the conditionals |
| [Agent execution](../../../standards/agent-execution.md), [project preferences](../../../standards/project-preferences.md) | The checkout, models, measured changes |

Before writing code, look the file list of section 3 up in the [standards index](../../../standards/index.yaml)
again, and load the [analysis guides](../../../../docs/scan/analysis/README.md) for XSS, command and database
injection.

**Code to trace:**

| Question | Where |
| --- | --- |
| The arms that hold the 43 names | `callValues` in `scan/internal/langphp/calls.go` |
| The content effect | `PHPBuiltinContentEffect` in `scan/internal/analysispacks/php_effects.go`; `phpContentValue` in `calls.go` |
| Where a protection meets its context | `phpRenderProtection` and the loop above it in `scan/internal/langphp/xss.go`; the `switch d.protection` in `command.go` |
| Where a record is made | `addUseAt` in `scan/internal/langphp/flow.go`, and the four other places that append to `report.Uses` |
| A path of a value | `phpDep` in `values.go` |
| The other consumers | `phpPlainCalls`, `operandValue`, `nativeCall` in `sql_facts.go`; `phpWitnessBuiltin` and `phpWitnessValue` in `summary_witness.go` |

## 2. Invariants

1. **A row never credits a call that its check did not cover.** A call with an argument that the row does not
   name gets no fact.
2. **The reader never names a row.** It hands in the reference of 07's function and the kind.
3. **Three losses of credit, and no other change of a protection** ([D-7](#d-7--the-three-losses)).
4. **No record moves toward Protected, and none is lost.**
5. **A credit from a row is visible:** the record lists the row in `declared_facts`.
6. **No request byte, Finding ID or Use ID changes.** `TestArchitectureBaseline` passes with its golden file
   unchanged.
7. **No existing test, fixture or expectation is edited,** except those that this contract names in
   [D-9](#d-9--existing-tests).
8. **A row holds data.** No condition, no pattern, no word of the PHP reader.

## 3. Scope and review shape

**Review shape:** one pull request in the stack of the [plan](implementation-plan.md#pull-requests).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 08 | `scan-declared-facts-08-php-builtin-rows` | The top of the stack then, with 04 and 07 below it. It is not always the branch of 07 ([the other order](implementation-plan.md#pull-requests)) | 22 | 07 reviewed; 01, 03 and 04 below; decisions 1, 6 and 12 | The check script for 33 rows, and the three listed losses | 33 builtins credit as checked rows |

**Start gates.** Decision 1 (a row may credit), decision 12 (the standard of 02 has landed), decision 6 through
04. **If decision 2 or 5 is a no,** the order is 07, 01, 02, 03, 08. Then 08 is the first writer and takes over
what 04 owns for every reader: the collector of misses, the helper `factstest` with the conformance test of
`langphp`, the two test lines of decision 6, the paragraph of `analyzers.md` on what Protected needs, and the
link to the generated page from `docs/scan/README.md`
([decision 2](implementation-plan.md#decisions-for-the-owner)). 01 then already holds some rows of `encodes`
from the list below. This contract is revised before 08 starts in that order: its size and its file list change.

| Path | | Reason |
| --- | --- | --- |
| `scan/internal/analysispacks/declared_facts.go` | Modified | `FactEncodes`, `FactIndependent`, `FactCarries`; `FactSlot` with `Arg`; `ResultClass` with four classes; `From`, `Free`, `Contexts`, `Class`; their validation; the line for the new file |
| `scan/internal/analysispacks/declared_facts_php_builtins.go` | New | The 33 rows |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | New cases of `TestDeclaredFactsValid`; the count ([D-9](#d-9--existing-tests)) |
| `scan/internal/analysispacks/testdata/declared-facts.json` | Generated fixture | The export |
| `docs/scan/declared-facts.md` | Generated | Written by `go test ./scan/internal/analysispacks -run TestDeclaredFactsDocCurrent -update`, checked by the same test |
| `scan/internal/analysispacks/php_effects.go` | Modified | Four names leave `PHPBuiltinContentEffect` |
| `scan/internal/analysispacks/factstest/` | Modified | The generator for a function of the language, PHP |
| `tools/factcheck/` script for the ecosystem `php` | New | The run of each row on the interpreter |
| `scan/internal/langphp/builtin_origin.go` | Modified | The function of 07 fills the reference |
| `scan/internal/langphp/declared_call.go`, `declared_call_test.go` | New | The one place that applies a fact to a call |
| `scan/internal/langphp/calls.go`, `values.go`, `flow.go`, `xss.go`, `command.go` | Modified | The arms; the references on a path; the record; the contexts |
| `scan/internal/langphp/sql_facts.go` | Modified | `operandValue` |
| The conformance test of `langphp` (new in 04) | Modified only if it does not pick up the rows by itself | [Criterion 12](#6-acceptance-criteria) |
| `.zazz/standards/declared-facts-known-exceptions.md` | Modified | The entries of the 33 names leave. The entries of the names that stay keep their reason |
| `docs/scan/analysis/` pages for XSS and command injection | Modified | One sentence each: which calls are credited through a row |
| `.zazz/evaluation/` page of the initiative's measurements | Modified | The comparison and the three losses |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |

The diff touches these paths and nothing else. The estimate of 22 is the plan's, below `warn_files_per_pr`.

**Out of scope**

- A row for any name of [the names that stay](#the-names-that-stay). `array_search` keeps its wrong credit: that
  is the rest of #861.
- `FactSlot` by name, by option or for a receiver. `ClassRandom`. Any other kind.
- `phpTextFunctions` in `twig_given.go`, which means something that no kind means.
- The place of built PHP output ([#792](https://github.com/zazzcode/zazzles/issues/792)).
- A row for a builtin that has no arm today. A new credit needs its own list of records.
- The flags of `htmlspecialchars` in an attribute. The reader keeps what it does today.

## 4. Decisions

### D-1 — What is built of the types

Only what 33 rows use ([S1](implementation-plan.md#s1--the-types)): the three kind constants with their saved
words, `From`, `Free`, `Contexts`, `Class`, `Arg(position)`, and `ClassNumber`, `ClassBoolean`, `ClassDigest`,
`ClassLength`. `TestDeclaredFactsValid` learns: a row of these kinds has `From`; `Free` and `From` share no
slot; `Contexts` is set only for `encodes`, with words of `XSSOutputContexts()` or operand slots of `analysis`;
`Class` is set only for `independent`. **Why:** a field without a row is unused code.

### D-2 — One place applies a fact

A **new** method in `declared_call.go`, here called `declaredCall(call, nodes, kind)`. It does five things in
this order, and no other place of the reader does any of them for a builtin.

1. Ask `builtinFunction` of 07 for the reference. No proof: no fact, and nothing is recorded.
2. Ask `analysispacks.FactFor(ref, kind)`. No row: no fact. A row that does not bind: the miss goes to the
   collector of 04.
3. Map the arguments. Every argument of the call is positional, without a name and without `...`. Every
   position is in `From` or in `Free`. Every slot of `From` is present. Otherwise: no fact.
4. On a fact, return it with its `analysis.DeclaredFactRef`, whose `at` is the call.
5. On a row that was found and not applied at step 3, add a gap at the call that names the function and says
   that an argument is outside the checked form. The gap kind is new: `php_declared_fact_arguments`.

**Why one place:** the argument rule is the new condition of these kinds, and a second copy would drift.
**A failure at step 3 is not a `FactMiss`** and is not counted in `misses`: the lookup did bind. The gap shows it.

### D-3 — The arm records, the row credits

For `encodes` and `independent`, the arm of `callValues` stays and asks `declaredCall` in place of the proof of
07. With a fact, it records what it records today: the same protection word, the same evidence kind, the same
gap for the flags of `htmlspecialchars`. The value is built from the arguments in `From` only. Without a fact
the arm does not apply, as in 07.

For `carries`, there is no arm. The fallback at the end of `callValues` asks `declaredCall` with `FactCarries`
before it asks `PHPBuiltinContentEffect`, and with a fact it does what it does today: `phpContentValue` over
the arguments in `From`. The fallback asks `phpBuiltinEffectName` for these four names today, which refuses
any file with a `use function`. The proof of 07 does not. So in such a file a call can lose the gap
`php_call_unresolved`, while its protection stays `unknown` ([criterion 10](#6-acceptance-criteria)).

**Why.** A row cannot say which word the PHP reader saves. `htmlspecialchars` and `strip_tags` have the same
`Contexts` and are saved as `encoded` and `sanitized`. `intval` and `crc32` have the same `Class` and are saved
as `numeric` and `non_content`. A rule from the fields alone would change saved words, and with `crc32` it
would move records toward Protected. Invariants 3 and 4 forbid both.

**What this costs, said plainly.** The 29 names of these two kinds still stand in the `switch`, as the selector
of how the reader records them. The credit no longer comes from there. A new PHP encoder still needs an arm.
[Open question 1](#10-open-questions) asks the owner whether a later change may move the recording into a
shared rule.

**Rejected:** a new map from a name to a word beside the lookup
([do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not)). The arms exist.

### D-4 — The contexts of an `encodes` row are used where the value is used

A path whose protection came from a row of `encodes` carries the contexts of that row. At the place of use the
protection holds in a context that the row names. In another context it holds only where the reader has a
reading of its own. After 08 the reader has exactly one such reading: `encoded` in `html_attribute`, with the
gap `php_escape_flags` that shows the flags, as today. It stays on the list of known exceptions.

| Row | Protection word | In the row's contexts | Elsewhere |
| --- | --- | --- | --- |
| `htmlspecialchars`, `htmlentities` | `encoded` | `html_text`: as today | `html_attribute`: as today, by the reader's reading. Any other: `unknown`, as today |
| `strip_tags` | `sanitized` | `html_text`: as today | `html_attribute`: **`unknown`. This is loss 3.** Any other: `unknown`, as today |
| `urlencode`, `rawurlencode` | `url_encoded` | The four contexts of today | `unknown`, as today |
| `escapeshellarg` | `shell_quoted` | A shell command operand: as today | As today |

**Why not in `phpRenderProtection` by the word alone:** the row would then state a context that no code reads,
and the next row with `sanitized` would inherit a rule that nobody checked for it.

### D-5 — How a row reaches the record

`phpDep` gets one **new** field: the references of the declared facts that this path passed. It travels with
the path exactly as its protection does. `declaredCall` adds the reference to the paths of the arguments in
`From`. Where a record is made from paths, the references of its paths are written to `DeclaredFacts` of the
record, each row once, sorted by its ID ([S5](implementation-plan.md#s5--the-saved-fields)).

**Why on the path:** the record that gains is the record at the place of use, which can be far from the call.
The path already carries what the call did to it. **The bound:** a path holds at most one reference for each
row. **Not verified:** that `addUseAt` and the four other places that append to `report.Uses` are all the
places. The builder lists them in the pull request, and a test for each family of
[criterion 6](#6-acceptance-criteria) guards them.

### D-6 — The other consumers of the same names

| Consumer | What it means today | In 08 |
| --- | --- | --- |
| `operandValue` in `sql_facts.go` | `intval` gives a number, `md5` and `sha1` give a hash, each with one argument, bound by `nativeCall` | The three calls also need a fact from `declaredCall` with `FactIndependent`. `nativeCall` stays as a further condition: its claim is stated as literally true. The words `number` and `hash` stay with the name, for the reason of D-3. `mysqli_real_escape_string` has no row and stays as it is |
| `phpPlainCalls` in `sql_facts.go` | "The call writes no variable and runs no code of the program." 10 names | **It stays, whole.** No kind says that. `trim`, `stripslashes`, `is_object` and `trigger_error` are in it and have no row. Its three names with a row credit only in `operandValue` |
| `phpWitnessBuiltin` in `summary_witness.go` | "The witness of a helper may hold this call, with this many arguments." The value comes from `callValues` | **It stays, whole.** No kind says that. A name with a row is read through the lookup because `phpWitnessValue` calls `callValues`, which asks `declaredCall`. A test shows it ([criterion 9](#6-acceptance-criteria)) |
| `PHPBuiltinContentEffect` | The content effect of six names | `json_decode`, `base64_decode`, `base64_encode` and `addslashes` leave it. `array_shift` and `strrpos` stay |

### D-7 — The three losses

| # | Call | Today | After 08 | Why it is right | Issue |
| ---: | --- | --- | --- | --- | --- |
| 1 | `md5`, `sha1`, `hash` or `hash_hmac` with the argument for raw output, whatever its value | `non_content` | No fact: `unknown`, with the gap of D-2 | With `true` the result is raw bytes. The row does not name the argument | Row 3 of #861 |
| 2 | `strip_tags` with a second argument | `sanitized` | No fact: `unknown`, with the gap | The named tags stay with all their attributes | Row 3 of #860 |
| 3 | `strip_tags` with one argument, used in `html_attribute` | `sanitized` | `unknown` | The quotes stay | Row 5 of #860, only where the reader records `html_attribute`. With #792 open, the program of the issue is still recorded as `html_text` |

The pull request says **"Part of #860"** and **"Part of #861"**. `array_search` (row 5 of #861) is not repaired.

**One more class is possible, and the builder counts it before anything else:** a call that passes an argument
by name or with `...`. `FactSlot` has `Arg` only, so such a call gets no fact. If the comparison of
[criterion 10](#6-acceptance-criteria) finds one record of this class, the builder stops
([open question 2](#10-open-questions)).

### D-8 — The check script

One script for the ecosystem `php` under `tools/factcheck/`, in the form that 01 gave the script for `writes`.
It reads the export, runs each row on the `php` of the machine and prints the version. It checks the property
of the kind ([the tests](../../../proposals/unread-code-facts-implementation.md#the-tests)) over generated
inputs, with every value of the arguments in `Free`, and it states the number of different inputs. It also
checks, by reflection, that the function has no required parameter beyond the slots of the row. It installs
nothing and exits with a clear message without `php`. PHP 8.6.0 is on this computer.

**A check can change a row.** A row that its run refuses changes, or the name stays in the reader with its
reason. If that changes which records are credited, the builder stops.

### D-9 — Existing tests

| Test or file | The change | Standing |
| --- | --- | --- |
| The count table in `TestDeclaredFactsCount`, the export and the generated page | 33 more rows in three kinds | The design of 01 makes this edit the way a new row shows in review. The pull request names it under the [test change alert](../../../standards/pr-process.md#test-change-alert) unless the contract of 01 says that it needs none |
| `TestPHPBuiltinContentEffects` and `TestPHPBuiltinContentEffectShadowing` in `effects_test.go` | None. Both must pass as they are | |
| Every other test | None is known ([S11](implementation-plan.md#s11--existing-tests)). The first step is to run them | A difference stops the work |

**Decision 17 is asked again here.** Recommended: still no pin of the entries in `TestArchitectureBaseline`.
The entries are proven by the tests of this contract, and a pin changes the golden file of every PHP fixture.

### The rows

All are of the ecosystem `php`, namespace `function`, with the proof `language` and no version. `Source` is the
page of the function in the PHP manual. `Check` is a run on PHP 8.6.0 with the date of the builder's run.
`From` is chosen so that the paths of the result are those of today's arm. The builder's run decides each row.

| Kind | Symbols | `From` | `Free` | Further field |
| --- | --- | --- | --- | --- |
| `encodes` | `htmlspecialchars`, `htmlentities` | 0 | 1, 2, 3 | `Contexts`: `html_text`. `Limit`: a quoted attribute needs flags that convert the quote |
| `encodes` | `urlencode`, `rawurlencode` | 0 | | `Contexts`: `html_text`, `html_attribute`, `unquoted_attribute`, `url`. These are the contexts of today. The proposal's run did not name them: each needs its run |
| `encodes` | `escapeshellarg` | 0 | | `Contexts`: `analysis.CommandSlotShell` |
| `encodes` | `strip_tags` | 0 | | `Contexts`: `html_text`. `Limit`: quotes stay, and `<` without a tag stays |
| `independent` | `intval` | 0 | 1 | `ClassNumber` |
| `independent` | `floatval`, `doubleval`, `crc32` | 0 | | `ClassNumber` |
| `independent` | `is_numeric`, `ctype_digit`, `is_int`, `is_string`, `is_array`, `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` | 0 | | `ClassBoolean` |
| `independent` | `array_key_exists` | 0, 1 | | `ClassBoolean` |
| `independent` | `in_array` | 0, 1, 2 | | `ClassBoolean` |
| `independent` | `strlen` | 0 | | `ClassLength` |
| `independent` | `count`, `sizeof` | 0, 1 | | `ClassLength` |
| `independent` | `md5`, `sha1` | 0 | | `ClassDigest`. Argument 1 is not named |
| `independent` | `hash` | 0, 1 | | `ClassDigest`. Arguments 2 and 3 are not named |
| `independent` | `hash_hmac` | 0, 1, 2 | | `ClassDigest`. Argument 3 is not named |
| `independent` | `password_hash` | 0, 1, 2 | | `ClassDigest` |
| `carries` | `json_decode` | 0 | 1, 2, 3 | |
| `carries` | `base64_decode` | 0 | 1 | |
| `carries` | `base64_encode`, `addslashes` | 0 | | |

The count: 6 of `encodes`, 23 of `independent`, 4 of `carries`. **33 rows.**

### The names that stay

| Name | Where it stays | Reason |
| --- | --- | --- |
| `escapeshellcmd` | Its arm, bound by the proof of 07 | It does not quote: the value can add arguments. No context word says what it does |
| `basename`, `realpath` | Their arms, bound by the proof | Shapes of a path transformation. A row has no field for that |
| `mysqli_real_escape_string` | Its arm, bound by the proof | Recorded as evidence, never as a protection. Not run: it needs a connection |
| `array_search` | Its arm, bound by the proof | It returns a key and is not `independent`. **It keeps its wrong credit.** #861 stays open for it |
| `isset`, `empty` | Their arm, exempt | Syntax |
| `assert` | Its arm | The same arm records code execution |
| `array_shift` | `PHPBuiltinContentEffect` | It changes its argument. No kind says that |
| `strrpos` | `PHPBuiltinContentEffect` | It returns a position. As a row of `independent` it would be a new credit |

The other arms of `callValues` that 07 bound, such as `trim`, `sprintf` and `explode`, are not among the 43
names of the proposal's lists. They stay as 07 left them, on the list of known exceptions.

### The five questions

1. **Which pattern?** A call of code that the scanner does not read returns its argument encoded, or a value of
   a narrow class, or the content of one argument. Whether that holds depends on which arguments are passed.
2. **Which rule, and three cases?** A checked row states it for named arguments, and a call with any other
   argument gets no fact. An encoder with free flags; a digest with a switch for raw output that is not named;
   a decoder whose result keeps the content and loses the protection.
3. **Every language?** The three kinds mean the same in every language, and the proposal shows rows of each for
   JavaScript and Python. `analysispacks` owns the rows and the lookup. Mapping a call to slots and recording
   the result is reading and stays in `langphp`. See the conditionals below.
4. **The simplest version?** 07 alone: the names stay bound and unchecked, and the three wrong credits stay.
   The version here keeps the arms and adds one function.
5. **How does it fail, and who sees it?** A wrong row is refused by the script before the merge, and after it
   every record that it touched names it. A call outside the checked form shows a gap. A reader place that
   forgets the references fails a named test. Growth shows in `TestDeclaredFactsCount`.

### Language-specific conditionals in shared code

This deliverable adds no branch on a language. It adds fields to the shared row type that only PHP rows set on
the day it lands.

| What | Where | Justification |
| --- | --- | --- |
| The kinds `encodes`, `independent`, `carries`, with `From`, `Free`, `Contexts`, `Class` | `analysispacks`, the row type | The meaning names no language. The design has checked candidate rows of each kind for JavaScript and Python, which the [JavaScript outline](implementation-plan.md#outlines) builds. Until then only the PHP reader consumes them. The plan lists this for `writes` as items 1 and 2; this contract records the same exception for the three kinds, with the same exit: the first row of another group |
| `Contexts` holds `analysis.CommandSlotShell` for one row | A PHP row | The word is shared and exists. Data, no branch |
| `FactSlot` has `Arg` only | `analysispacks` | Not specific to a language. A reader whose call has a named argument gives no fact |

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- No paid model call, no download, no install. The script uses the `php` that is on the machine.
- A subagent gets an explicit model, and its description starts with the model. The report lists each one.
- Record phases, deviations and evidence in the run log.

**Halt and ask the lead when**

- a record changes its protection and is none of the three losses, or a record moves toward Protected, or a
  record is lost;
- a record loses a credit because an argument has a name or `...`;
- the run refuses a row, or a context of a row, and the set of credited records changes by that;
- `TestArchitectureBaseline` needs a changed golden file, or any existing expectation differs;
- a row seems to need a condition on the value of an argument, such as a flag;
- the shared lookup, a saved field or the collector of 04 needs a change;
- a third review pass finds one more form of the same problem.

## 6. Acceptance criteria

Tests write their projects inline with `phpFixture` and read them with `phpAnalyze`. Tests of the reader are
in `declared_call_test.go` unless a name is given.

1. **The rows are valid and counted.** `TestDeclaredFactsValid` passes with 33 more rows and refuses, as new
   cases: a row of these kinds without `From`; a slot in both `From` and `Free`; `Contexts` on a row of
   `independent`; an unknown context word. `TestDeclaredFactsCount` holds 6, 23 and 4 for the group `php`.
2. **The page and the export are current.** `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent`.
3. **Each row is checked.** The script of D-8 passes for all 33 on PHP 8.6.0. Its output, with the version and
   the number of different inputs for each row, is in the pull request. Each row has the date of that run.
4. **The examples that must fail do.** The script, given `md5` with `Free: 1`, `strip_tags` with `Free: 1`,
   `array_search` as `independent` and `number_format` as `carries` of argument 0, refuses each. A test of the
   script, or four recorded runs in the pull request.
5. **A credited call names its row.** For one symbol of each line of [the rows](#the-rows), the record at the
   place of use has the same protection as at the base and one entry in `declared_facts`, with the ID of the
   row, the kind, the proof `language` and `at` on the call. `TestPHPDeclaredCallCredits`.
6. **Every family writes the entry.** An XSS record, a command record, a path record and an SQL record that
   each rest on a row carry the entry. The same test, by family.
7. **The three losses.** `md5($q, true)`, `md5($q, false)`, `hash('sha256', $q, true)` and
   `hash_hmac('sha256', $q, 'k', true)` before `echo`; `strip_tags($q, '<a>')` before `echo`; and
   `strip_tags($q)` in a record whose context is `html_attribute`: each is `unknown`, has no entry, and the
   first five have the gap `php_declared_fact_arguments`. The controls `md5($q)`, `strip_tags($q)` in
   `html_text` and `htmlspecialchars($q)` in `html_attribute` are as at the base. `TestPHPDeclaredCallLosses`.
8. **The content effect.** For the four names of `carries`, the record has the dependencies of the first
   argument, the protection `unknown` and no gap `php_call_unresolved`, as today, and the entry. An encoder
   before the call does not survive: `base64_decode(htmlspecialchars($q))` is `unknown`.
   `TestPHPBuiltinContentEffects` passes unchanged. `PHPBuiltinContentEffect` knows `array_shift` and `strrpos`
   and no other name.
9. **The other consumers.** An SQL operand built with `intval`, `md5` or `sha1` states the same operand fact as
   at the base. The same call with a function of the project of that name states none, as at the base. A helper
   whose witness holds `htmlspecialchars` gives the caller's record the entry. `TestPHPDeclaredCallConsumers`,
   and the tests of `sql_facts_test.go` and `summary_witness_test.go` unchanged.
10. **Nothing else moves.** `go test ./scan/... -count=1` passes with no edited expectation except the count
    of D-9. A comparison of the saved reports of every PHP fixture and one PHP sample, base against head, with
    `declared_facts` and `declared_fact_table` left out, lists each record that differs. Each is one of the
    three losses, or a record whose only difference is the gap `php_call_unresolved` that a row of `carries`
    removed while the protection stays `unknown`. Before the comparison the builder counts the calls of the 33
    names with a named argument or `...` in the same projects and states the number.
11. **The baseline.** `TestArchitectureBaseline` passes with `scan/cli/testdata/architecture-baseline.json`
    unchanged.
12. **Conformance.** The conformance test of `langphp` runs the three programs of 04 for each of the 33 rows:
    bound, defined by the project, another origin. It states the number of different programs.
13. **Each condition is needed.** Taken out once each, with a named test that fails: the proof in
    `declaredCall`; "every argument is in `From` or `Free`"; "every slot of `From` is present"; the refusal of a
    named argument; the contexts of the row at the place of use; the reference on the path; the write to the
    record; the fact in `operandValue`. The list is in the pull request.
14. **The documents.** The entries of the 33 names are gone from the list of known exceptions, and the entries
    of the names that stay give the reasons of this page. `go run ./tools/mdlint` and `go test ./tools/docguard`
    pass.

## 7. Test strategy

- **Rows:** the tests of 01, with new refusing cases only for the new fields (criterion 1).
- **Truth of a row:** the script, not `go test` (criteria 3 and 4).
- **The reader:** one table by row line and family (criteria 5 and 6), one table of losses with their controls
  (criterion 7), one of consumers (criterion 9). The conformance test covers "defined by the project" and
  "another origin" for all 33, so those are not written again by hand.
- **No change elsewhere:** the comparison (criterion 10) and the baseline (criterion 11).
- **Not tested:** each of 33 symbols in each family. One symbol of each row line shows the wiring.
- **No name of a sample** in a row, a fixture or a test.

Commands:

```sh
go test ./scan/internal/analysispacks -count=1
go test ./scan/internal/langphp -count=1
go test ./scan/cli -run TestArchitectureBaseline -count=1
go test ./scan/... -count=1
gofmt -l scan tools && go vet ./scan/... ./tools/...
go run ./tools/mdlint -all .zazz/specifications/initiatives/scan-declared-facts docs/scan && go test ./tools/docguard
```

The command of the script is the one that 01 defined for `tools/factcheck/`, with the ecosystem `php`.

## 8. Execution sequence

1. **Run first.** All tests at the base. Save the reports of the PHP fixtures and the sample. Count the calls
   with a named argument or `...` (criterion 10). Stop if there is one.
2. **The script and the rows.** Write the script, run it for each candidate row of the table, then write the
   rows with the date of the run. Criteria 1 to 4.
3. **The failing test.** The table of losses (criterion 7).
4. **`declaredCall`,** then `carries` at the fallback, then the arms of `independent`, then `encodes` with the
   contexts. Run the package tests after each.
5. **The references** on the path and in the record (criteria 5 and 6).
6. **The consumers** (criterion 9), **conformance** (criterion 12).
7. **Compare** (criteria 10 and 11). Stop on any halt condition.
8. **Mutations,** the list, the guides, the evaluation page, the draft.

## 9. Definition of done

- [ ] Criteria 1 to 14 pass, each with its named test or evidence.
- [ ] The output of the script for 33 rows is in the pull request.
- [ ] The comparison lists the three losses, and the owner has seen the list.
- [ ] The number of rows for each kind and group is in the pull request.
- [ ] The mutation list is in the pull request.
- [ ] The pull request says "Part of #860" and "Part of #861" and names the rows that remain.
- [ ] No existing test, fixture or expectation is edited beyond D-9.
- [ ] The draft has had at least two review passes by a Fable reviewer that did not write it.
- [ ] The run log, this page's change log and both index pages are current.

## 10. Open questions

1. **For the owner: where the recording lives.** A row of `encodes` cannot tell an encoder from a sanitizer,
   and a row of `independent` cannot say `numeric` or `non_content`. So D-3 keeps the arms as selectors.
   Recommended: accept this for 08. A shared rule from the fields needs either a field for it or the owner's
   word that saved words may change, with the list of records that move.
2. **For the owner: a call with a named argument.** The plan builds `Arg` only, so such a call loses its
   credit. The plan also allows three losses and no other. Recommended: keep `Arg` only if the count is zero;
   otherwise stop and decide between a fourth listed loss and building `ArgNamed`.
3. **For the owner: decision 17,** as D-9 recommends.
4. **For the owner: the count table of `TestDeclaredFactsCount`.** Is its edit by each row-adding pull request
   approved once, or does each need the alert?
5. **For the lead:** the contexts of `urlencode` and `rawurlencode` have no recorded run. If a run refuses one
   of today's four contexts, that is a fourth loss and needs the owner.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "08": the standards lookup, the answers to the open
questions, the output of the script, phase completions, deviations, the comparison, the mutation list, the
review findings.

## 12. Agent implementation prompt

```text
You implement deliverable 08 of the initiative "Declared facts" in Zazzles (Code Scan, PHP reader and the
shared table of declared facts). You are an Opus agent. You have not read the proposal in full.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-08-php-builtin-rows, created by the
lead from the top of the stack, with deliverables 01, 03, 04 and 07 below it. Verify with pwd,
git branch --show-current and git status before any edit. Use no other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind
   this change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/08-php-builtin-rows.md, end to end. It is the contract.
3. The contracts 01, 03, 04 and 07 in the same directory, for the names that you build on, and the sections
   of the plan and the design that section 1 names.
4. Issues #860 and #861 (gh issue view).
5. The code of the table "Code to trace".

Do: build the three kinds with the fields of D-1, the check script, the 33 rows of the table, the one function
of D-2, the arms as D-3 says, the contexts as D-4, the references as D-5 and the consumers as D-6. Prove
criteria 1 to 14. Follow section 8 in order: run the tests at the base first, and count the calls with a named
argument before any change.

Do not: write a row before its run; put a condition or a reader's word into a row; add a map of names to the
reader; give a row to a name of "the names that stay"; repair array_search; change the lookup, the saved
fields or the golden file; edit an existing test beyond D-9; make a paid model call, a download or an install.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against the base with the output of the script, the row
counts, the comparison with the three losses, the mutation list and the commands with their results. Do not
merge.
```

## 13. Implementation and review change log

No changes recorded.
