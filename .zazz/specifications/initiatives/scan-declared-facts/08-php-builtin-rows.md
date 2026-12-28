# Declared facts 08 — The builtins of PHP that credit, as rows

**Worktree / branches:** `scan-app-iteration` · 08a `scan-declared-facts-08a-php-first-consumer`, then 08b `scan-declared-facts-08-php-builtin-rows`
**Initiative:** [Declared facts](index.md), deliverable 08 of the
[implementation plan](implementation-plan.md#the-existing-contracts), the last of [the core](implementation-plan.md#the-existing-contracts)
**Deliverable:** 33 builtins of PHP credit through rows of the table, and their names leave the crediting code
of the PHP reader: one generic step asks the table and records what the row says
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree; this deliverable is two branches and two pull requests, 08a and 08b
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable), rewritten after two reviews and the owner's decision on centralization.
Not approved
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, sections "08a" and "08b" · **Tracking:** the run log only
**Implementation:** one Opus implementer for each pull request. Review by Fable ([the plan's table](implementation-plan.md#specifications-to-write))

[Status: rework needed](#status-rework-needed) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [What 01 must have](#the-seam-with-01-and-03) ·
[Records that move](#d-7--the-records-that-move) · [The rows](#the-rows) · [Names left in the reader](#d-13--the-names-that-are-left-in-the-reader) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function and test named here was read in this checkout at
`fb85dfe7b`. A name that does not exist yet is marked **new**. "Probe" is a run of the current code by a
reviewer, in `review-r2-D` of the lead's records. Nothing else here was run. The runs on PHP 8.6.0 are the
proposal's and the reviewers'. The builder runs each row again.

## Status: rework needed

**A contract of track 2 that needs rework before it is built (T2-6), as of the new plan on 2026-12-28.** Written for the earlier plan, which is in git at commit `e5306342e`.

T1-4 first moves the 33 names with no change of behavior. This contract then only checks the rows and
repairs the two filed issues, so its redesign takes T1-4 as its base.
See [the existing contracts](implementation-plan.md#the-existing-contracts) in the new plan.

The owner decided on one rows file for each language (`declared_facts_php.go` and so on).
File names in the body below are from the earlier plan.

## 0. Capability

### Why we need this

The owner's purpose, 2026-12-28: "the idea was to centralize names for functions and libraries in the Go data
structure instead of scattered through the code", and "I do not want any library or function names hard
coded". Today `callValues` in `scan/internal/langphp/calls.go` holds 30 of the 33 names of this deliverable as
strings in a `switch`, and each arm decides by itself what the call means. Nobody recorded a check, and three
calls are credited wrongly ([#860](https://github.com/zazzcode/zazzles/issues/860),
[#861](https://github.com/zazzcode/zazzles/issues/861)):

```php
<?php
$q = $_GET['q'];
echo md5($q, true);                              // raw bytes, recorded as encoded
echo strip_tags($q, '<a>');                      // keeps <a onclick=…>, recorded as sanitized
echo '<a title="' . strip_tags($q) . '">x</a>';  // keeps the quote, recorded as sanitized
```

### What changes

- **One generic step.** For a call of a function, the reader proves the origin (07), asks the table, and
  applies the fact. The row says which arguments the fact covers and what the reader saves. A name without a
  row is a name that the reader does not know.
- **The arms go.** After 08a the six names of `encodes` are in no arm of `callValues`. After 08b the 27 others
  are gone too. No arm, no selector and no fallback names one of the 33 functions.
- **A record names its row,** and a scan that asked the table says so.
- **The three calls above lose their credit.** So does a call that unpacks its arguments with `...`.
- **What is left, said plainly.** The same names stand at other places of the PHP reader that mean other
  things. [D-13](#d-13--the-names-that-are-left-in-the-reader) counts them by file: 60 occurrences after 08b,
  of 105 today.

**Two pull requests.** 08a builds the generic step for the kind `encodes`, whose six rows 01 has. 08b adds two
kinds and 27 rows. [Section 3](#3-scope-and-review-shape) says which part each one builds.

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions.
- The plan: [the core](implementation-plan.md#the-existing-contracts), in full: it holds where an older section
  differs. [08](implementation-plan.md#the-existing-contracts), [S1](implementation-plan.md#the-row-and-the-table)
  to [S5](implementation-plan.md#deferred), [S7](implementation-plan.md#the-existing-contracts),
  [S8](implementation-plan.md#the-existing-contracts), [S10](implementation-plan.md#the-existing-contracts),
  [S11](implementation-plan.md#the-existing-contracts), [S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures),
  [the state of the decisions](implementation-plan.md#decisions-for-the-owner),
  [pull requests](implementation-plan.md#pull-requests), [conditionals](implementation-plan.md#language-specific-conditionals-in-shared-code).
- The contracts below this one, as merged: [01](01-table-and-lookup.md) (types, lookup, six rows, row tests,
  check script), [02](02-standard-and-known-exceptions.md), [03](03-saved-fields-and-readers.md) (saved fields),
  [07](07-php-builtin-proof.md), and `09-findings-baseline.md` for the sample cases and the checkpoint table.
- [04](04-twig-lock-proof.md) is deferred. Read only its D-6, D-7 and D-10: this contract takes those designs
  over, as far as the core needs them.
- The plan's [centralization metric](implementation-plan.md#centralization) and its decision 45.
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
| A path of a value | `phpDep` and `phpMergeDeps` in `values.go`; `linkStorage` in `sql.go` |
| Where the summary of a run is written | `scan/internal/pipeline/pipeline.go`, beside the summary of the sensitive-field list |
| The report digest | `scan/cli/architecture_baseline_test.go`, the lines that clear `SensitiveFields` and `SensitiveFieldEntries` |
| The other places of the same names | `phpWitnessBuiltin` and `phpWitnessValue` in `summary_witness.go`; `operandValue` and `phpPlainCalls` in `sql_facts.go`; `impliedProtections` in `guards.go` |

## 2. Invariants

1. **No arm of `callValues` names one of the 33 functions** after the pull request that moves it. The one
   exception is the arm that reads a request body through `json_decode`, which adds a source.
2. **A row never credits a call that its check did not cover.**
3. **The reader never names a row.** It hands in the reference of 07's function and a kind.
4. **A row holds data.** What the reader saves follows from typed fields of the row, by one table in the reader
   that is keyed by those fields and by no name.
5. **A record changes only in a class of [D-7](#d-7--the-records-that-move).**
6. **No record is lost, and no dependency of a record is lost.**
7. **A credit from a row is visible:** the record lists the row in `declared_facts`.
8. **No request byte, Finding ID or Use ID changes** for a record that is in no class of D-7.
   `TestArchitectureBaseline` passes with its golden file unchanged.
9. **No existing test, fixture or expectation is edited,** except those that [D-9](#d-9--existing-tests) names.

## 3. Scope and review shape

**Review shape:** two pull requests, split by review concern
([the plan](implementation-plan.md#the-existing-contracts)). Each is built, checked and reviewed alone on
what is below it. 08b starts after the review passes of 08a.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 08a | `scan-declared-facts-08a-php-first-consumer` | `scan-declared-facts-03-saved-fields` | 24 | 03 reviewed, with 09, 07, 01 and 02 below it. 01 has the fields of [the seam](#the-seam-with-01-and-03) | A record differs from the base only by its entries, or it is in a class of D-7 that is 08a's. Six names are in no arm | Six builtins credit as checked rows. A record names its row |
| 08b | `scan-declared-facts-08-php-builtin-rows` | `scan-declared-facts-08a-php-first-consumer` | 18 | 08a reviewed | The check script for 27 rows. The same for 08b's classes. No arm names one of the 33 | 33 builtins credit as checked rows |

The estimates are the plan's. Both are below `warn_files_per_pr`.

**Which part is whose.**

| Part of this page | 08a | 08b |
| --- | --- | --- |
| D-1, the types | | The two kinds and `Class` |
| D-2, the generic step; D-3, what the reader saves | All, for `encodes` | The rows of the saving table for `independent` and `carries` |
| D-4, the contexts; D-5, the references | All | |
| D-6, the witnesses | The six names | The rest |
| D-7, the classes | M-1 to M-5 for the six names, M-7 | M-1, M-4 and M-5 for the 27 names, M-6, M-8, M-9, M-10 |
| D-8, the check script | | All |
| D-9, existing tests | The two baseline lines; `expected.json` | The count table; `expected.json` |
| D-10 summary, D-11 conformance, D-12 comparison | All ([if 08 is not the first consumer](#if-08-is-not-the-first-consumer)) | Nothing: their tests take the new rows by themselves |
| D-13, the names left; the list | The six names | The 27 names and the names that stay |
| The rows | It reads the six of 01 | The 27 |

Until 08b lands, the 27 names keep what 07 left: their arms ask the question of 07, and the fallback asks
`PHPBuiltinContentEffect`.

**Start gates,** each with [the plan's state](implementation-plan.md#decisions-for-the-owner).

- **08a:** decision 1 (a row may credit); decision 12, with 02 landed; decisions 6 and 17 (the two test lines,
  no pin); decision 45 (the row says what the reader saves); decision 23, asked again here (an unpacked
  argument gets no fact); decision 31 (the sample case); decisions 38 and 39; and the owner's word on the
  classes of [D-7](#d-7--the-records-that-move) that are 08a's.
- **08b:** the same, and decision 25 (the count table), and the owner's word on 08b's classes.
- Decisions 22 and 44 are not needed: no selector and no fallback is left.

| Path | | Reason | Slice |
| --- | --- | --- | --- |
| `scan/internal/analysispacks/declared_facts.go` (new in 01) | Modified | `FactIndependent`, `FactCarries`, `ResultClass` with four classes, `Class`; their validation, export members and sentences | 08b |
| `scan/internal/analysispacks/declared_facts_php.go` (new in 01) | Modified | 27 rows beside the six of 01 | 08b |
| A small new file in `scan/internal/analysispacks` | New | The constant of the summary's `version` | 08a |
| `scan/internal/analysispacks/declared_facts_test.go` (new in 01) | Modified | New cases of `TestDeclaredFactsValid`; the count | 08b |
| `scan/internal/analysispacks/testdata/declared-facts.json` | Generated fixture | The export | 08b |
| `docs/scan/declared-facts.md` | Generated | Written by `go test ./scan/internal/analysispacks -run TestDeclaredFactsDocCurrent -update`, checked by the same test | 08b |
| `scan/internal/analysispacks/php_effects.go` | Modified | Four names leave `PHPBuiltinContentEffect` | 08b |
| `scan/internal/analysispacks/factstest/` | New | The generator of three programs for a function of the language | 08a |
| `tools/factcheck/php.php` (new in 01) | Modified | The properties of `independent` and `carries` | 08b |
| `scan/internal/langphp/builtin_origin.go` (new in 07) | Modified | The function of 07 fills the reference | 08a |
| `scan/internal/langphp/declared_call.go`, `declared_call_test.go` | New | The generic step and the saving table | 08a, 08b |
| `scan/internal/langphp/calls.go` | Modified | The arms of the six names go, and the step is called | 08a. 08b: the other arms go |
| `scan/internal/langphp/values.go`, `flow.go`, `xss.go`, `command.go`, `sql.go` | Modified | The references and the contexts on a path and where paths merge; the record; the contexts at the place of use; the read of a stored value | 08a |
| `scan/internal/langphp/summary_witness.go` | Modified | The names with a row leave `phpWitnessBuiltin` ([D-6](#d-6--the-witnesses-of-a-helper)) | 08a, 08b |
| `scan/internal/langphp/declared_facts_conformance_test.go` | New | `TestDeclaredFactsConformance` | 08a |
| `scan/internal/pipeline/pipeline.go`, and its test | Modified | The summary of the assembled report | 08a |
| `scan/cli/architecture_baseline_test.go` | **Modified, existing test** | Two lines ([D-9](#d-9--existing-tests)) | 08a |
| `scan/cli/compare_declared_facts_test.go` | New | `TestCompareDeclaredFacts` and `TestCompareDeclaredFactsLines` | 08a |
| `scan/testdata/declared-fact-samples/` (new in 09), the PHP case | Modified | `expected.json` | 08a, 08b |
| `.zazz/standards/declared-facts.md` (new in 02) | Modified | 08a: the PHP reader is the first consumer. 08b: the two kinds are built | 08a, 08b |
| `.zazz/standards/declared-facts-known-exceptions.md` (new in 02) | Modified | The entries of the arms that went leave | 08a, 08b |
| `.zazz/standards/analyzers.md` | Modified | The paragraph "what Protected needs" of the [proposed wording](../../../proposals/unread-code-facts-implementation.md#zazzstandardsanalyzersmd) | 08a |
| `docs/scan/README.md` | Modified | The link to the generated page | 08a |
| `docs/scan/analysis/` pages for XSS and command injection | Modified | One sentence each: which calls are credited through a row | 08a |
| The evaluation page of 09 under `.zazz/evaluation/` | Modified | The checkpoint tables "after 08a" and "after 08b", with C1 and C2 | 08a, 08b |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State | 08a, 08b |

The diff of each pull request touches its paths and nothing else.

**Out of scope**

- The fields that 01 owns ([the seam](#the-seam-with-01-and-03)). 08 changes no row of 01.
- The package step and the version step of the lookup, a collector of misses, a lock file. `misses` stays
  empty: a row of the language cannot miss for a package.
- **The other places of the PHP reader that hold the same names** ([D-13](#d-13--the-names-that-are-left-in-the-reader)).
  They are the plan's R1. In particular `guards.go`, `sql_facts.go` and the request-body arm of `json_decode`.
- A row for any name of [the names that stay](#the-names-that-stay). `array_search` keeps its wrong credit.
- The routes for a name that no row has: `helperFunction`, `uniqueFunction`, the unresolved fallback. As in
  [07](07-php-builtin-proof.md#3-scope-and-review-shape), they are not edited.
- A slot for an option or a receiver. `ClassRandom`. Any other kind.
- The place of built PHP output ([#792](https://github.com/zazzcode/zazzles/issues/792)).
- A judged scan. The lead runs the judged checkpoint after 08b, and only the evaluator reads an answer key.

### If 08 is not the first consumer

The owner may have another slice built first, such as the command operations of Python. That slice is then
the first writer, and it builds what belongs to every reader. 08a keeps only what is the PHP reader's.

| Part | If another slice is first |
| --- | --- |
| The constant of `version`; the writer in `pipeline.go` (D-10) | That slice builds them. 08a only sets its reader's summary |
| The two lines of `TestArchitectureBaseline`, with their alert (D-9) | That slice. 08a edits no existing test, and runs the mutation of the line for the entries of a use if no fixture of that slice could fail it |
| `TestCompareDeclaredFacts` and its line test (D-12) | That slice. 08a uses them |
| The package `factstest` (D-11) | That slice creates it with its own generator. 08a adds the generator for a function of PHP |
| `TestDeclaredFactsConformance` in `langphp` | 08a, always: one test for each reader |
| The paragraph of `analyzers.md`, and the link from `docs/scan/README.md` | That slice |

This contract is revised for its file list and its alert before 08a starts in that order.

## 4. Decisions

### The seam with 01 and 03

08 builds on these names. Those marked **needed** are not in 01 as it stands. Writer A aligns 01, and 08a
does not start before they are merged. If a name differs at the base, the builder uses the merged name and
records it. If a meaning differs, the builder stops.

| From | Name | What 08 relies on |
| --- | --- | --- |
| 01 | `analysispacks.FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss)` | Steps 1 and 2 of [S2](implementation-plan.md#the-lookup-and-its-cost). On a miss the row and the origin are empty |
| 01 | `NameRef` with `Group`, `Namespace`, `Symbol`, `Proof`; `GroupPHP`, `NamespaceFunction`, `ProofLanguage` | |
| 01 | `DeclaredFact` with `From`, `Free`, `Contexts`, `Check`, `ID`; `FactKind` with `FactEncodes`; `MissNone`, `MissNoRow`, `MissNoProof`; `DeclaredFacts()`, `DeclaredFactsDigest()` | |
| 01, **needed** | The rows file is `declared_facts_php.go` | One rows file for each language (the owner, 2026-12-28) |
| 01, **needed** | A slot has a parameter name: `ArgNamed(position int, name string) FactSlot`, with `Position()` and `Name()`. Every slot of a PHP row has the name that PHP gives the parameter | A call that passes an argument by name maps to its slot. The script checks each name by reflection |
| 01, **needed** | `Off []FactSlot` on `DeclaredFact`: the arguments that the check covered only when they are switched off | The reader accepts such an argument only as a literal `false`, `null`, `0`, empty string or empty array. The script runs the row with each of these literals that the parameter accepts |
| 01, **needed** | A typed field of `encodes` that says how the function protects, here called `Effect`, with `EffectEscapes` and `EffectRemoves` | `EffectRemoves`: the result is its argument with characters taken out, and nothing is put in. It is true of the function in every language. The reader saves `sanitized` for it ([D-3](#d-3--what-the-reader-saves)) |
| 01, **needed** | The six rows as [the rows](#the-rows) gives them: `strip_tags` has `Off` for `allowed_tags` and `EffectRemoves`; the others `EffectEscapes`; the contexts of today | With fewer contexts a credit of today is lost, and the builder stops |
| 03 | `analysis.DeclaredFactRef` with `ID`, `Kind`, `Origin`, `At`; `analysis.DeclaredFactTable`; the fields `DeclaredFacts` of `CandidateUse` and `DeclaredFactTable` of `AnalysisReport`; `DescribeDeclaredFact` | |
| 07 | `builtinFunction` on `phpFlow`: the name, and yes or no | |

### D-1 — What is built of the types

*08b.* Only what 27 rows use ([S1](implementation-plan.md#the-row-and-the-table)): `FactIndependent` and `FactCarries`
with their saved words, the type `ResultClass`, the field `Class`, and `ClassNumber`, `ClassBoolean`,
`ClassDigest`, `ClassLength`.

- `TestDeclaredFactsValid` learns: a row of these kinds has `From`; `Class` is set on a row of `independent`
  and on no other; `Contexts` and `Effect` are not set on these kinds.
- **The export** gets the member of `Class`, with the saved words `number`, `boolean`, `digest` and `length`.
  The script reads it.
- **The sentence of a row,** which the generated page and `DescribeDeclaredFact` of 03 print, is written for
  both kinds: "the result holds no text of its arguments beyond a …", and "the result holds the content of
  arguments … and of nothing else; a protection that the value had is lost".

### D-2 — The generic step

One **new** method in `declared_call.go`, here called `declaredCall(call, nodes, values)`. `callValues` calls
it once for a `function_call_expression`, before the `switch` of the transforms. It gets the values that
`call` evaluated, so nothing is evaluated twice. It has two outcomes for a call that it knows, and it leaves
every other call alone.

1. **The origin.** Ask `builtinFunction` of 07. No: the step does nothing, and `callValues` goes on as today.
   The table was not asked.
2. **The row.** Fill the reference: the group `php`, the namespace `function`, the name, the proof
   `language`. Ask `FactFor` for each kind that the reader applies to a call: `encodes` in 08a, and from 08b
   also `independent` and `carries`. Note that the table was asked. No row of any kind: the step does nothing.
   **A name without a row is a name that the reader does not know.**
3. **The arguments.** Read them from the `argument` nodes of the call. A comment is no argument. An argument
   with a name goes to the slot of that name. An argument without a name goes to the slot of its position.
4. **A fact,** when every argument has a slot of the row, every slot of `From` has an argument, and every
   argument of a slot in `Off` is a literal `false`, `null`, `0`, empty string or empty array. The step
   returns the value that [D-3](#d-3--what-the-reader-saves) gives, with the reference of the row on its
   paths.
5. **No fact,** in every other case: an argument that the row does not name, an argument in `Off` that is
   anything else, a name that no slot has, or an unpacking with `...`. The step returns the value of
   D-3 for "no fact", and one gap at the call: `php_declared_fact_arguments` (**new**), which names the
   function and says that an argument is outside the checked form.

**A call that is PHP's own and has a row never reaches the routes for a name that the reader does not know:**
not `helperFunction`, not `uniqueFunction`, not the gap `php_call_unresolved`. The reader knows which function
runs. That gap would turn a whole record `unknown` although a later call protects every path (probe:
`htmlspecialchars(md5($q, true))`). The new gap is in no list that blocks a status.

**Why two outcomes and not three.** An earlier draft had a third, "as today", for the calls that it could not
map. It kept a copy of every name in the reader as a fallback. With a name on each slot and with `Off`, a
named argument and a literal `false` map to the row, so the fallback has nothing left to do but `...`.

**An unpacked argument gets no fact** ([decision 23](implementation-plan.md#decisions-for-the-owner), asked
again). With `md5(...$a)` the reader cannot know whether the raw-output argument is set. Today such a call is
credited, and for that reason wrongly (probe).

### D-3 — What the reader saves

One table in `declared_call.go`, keyed by fields of the row. It names no function.

| The row | The paths of the result | Saved as | Evidence kind, as today |
| --- | --- | --- | --- |
| `encodes`, `EffectRemoves` | Those of the `From` argument | A path without a protection gets `sanitized`. **A path that has a protection keeps it** | `sanitize_transform` |
| `encodes`, `EffectEscapes`, with `analysis.CommandSlotShell` in `Contexts` | The same | `shell_quoted` | `shell_quote` |
| `encodes`, `EffectEscapes`, with `url` in `Contexts` | The same | `url_encoded` | `url_encode_transform` |
| `encodes`, `EffectEscapes`, any other | The same | `encoded`, and the gap `php_escape_flags` with the source text of the argument in the first slot of `Free`, as today | `escape_transform` |
| `independent`, `ClassNumber` | Those of the `From` arguments | `numeric`, by `phpNumeric` with `analysis.CommandValueNumber` | `numeric_conversion` |
| `independent`, any other class | The same | `non_content` | `non_content` |
| `carries` | The same | `unknown`, by `phpContentValue` | `call_argument_dependency` |
| **No fact,** a row with `EffectRemoves` | Those of all arguments | Each path keeps what it had. Nothing is added | None |
| **No fact,** any other row | Those of all arguments | `unknown` | `call_argument_dependency` |

- **For a fact the saved value is the one that the arm of today gives,** in the protection, the evidence, the
  transfers and the gaps. [Criterion 5](#6-acceptance-criteria) compares every one of the 33 with the base.
  The three exceptions are classes of D-7: a path that already had a protection before a removing function
  (M-7), `crc32` (M-8), and a comment among the arguments (M-5).
- **Why a removing function keeps a protection.** `strip_tags(htmlspecialchars($q))` holds no `<` and no
  quote, with or without allowed tags. Today the arm overwrites `encoded` with `sanitized`, and the credit in
  an attribute would then go with M-3. The rule holds for a fact and for no fact.
- **Why "no fact" is `unknown` otherwise.** A hash with raw output does not keep an encoding: its bytes are new.
- **The paths.** `From` is chosen in each row so that the result has the paths that the arm of today gives it
  ([the rows](#the-rows)). So no dependency is lost.
- **The names are gone.** The arms of the 33 names, the four names in `PHPBuiltinContentEffect` and the test
  of `phpBuiltinEffectName` before it are removed. `array_shift` and `strrpos` keep that function.

**This reverses decision 22.** The plan asks it as [decision 45](implementation-plan.md#decisions-for-the-owner).

### D-4 — The contexts belong to the current protection

*08a.* `phpDep` gets one **new** field: the contexts of the row that gave the path its current protection.

- A fact of `encodes` that sets the protection of a path sets these contexts with it.
- **Any later change of the protection replaces or clears them.** They never outlive the protection that they
  belong to. A removing function that leaves a protection as it is leaves its contexts too.
- **A merge.** `phpMergeDeps` joins two paths with the same source and protection. Their contexts become the
  intersection.
- **At the place of use,** a protection with contexts holds in a context that the row names. In another
  context it holds only where the reader has a reading of its own. There is one, as today: `encoded` in
  `html_attribute`, with the gap that shows the flags. It is keyed by the saved word and stays on the list of
  known exceptions.
- A protection without contexts is handled as today.

| Row | Saved word | In the row's contexts | Elsewhere |
| --- | --- | --- | --- |
| `htmlspecialchars`, `htmlentities` | `encoded` | `html_text`: as today | `html_attribute`: as today, by the reader's reading. Any other: `unknown`, as today |
| `strip_tags` | `sanitized` | `html_text`: as today | `html_attribute`: **`unknown`. This is M-3.** Any other: `unknown`, as today |
| `urlencode`, `rawurlencode` | `url_encoded` | The four contexts of today | `unknown`, as today |
| `escapeshellarg` | `shell_quoted` | A shell command operand: as today | As today |

### D-5 — How a row reaches the record

*08a.* `phpDep` gets a second **new** field: the references of the declared facts that this path passed. It
travels with the path. The step adds the reference to every path of a result that it made from a fact. Where
a record is made from paths, the references of its paths are written to `DeclaredFacts` of the record, each
row once, sorted by its ID ([S5](implementation-plan.md#deferred)). When a record passed two
calls of one row, the entry has the `at` of the first by file and position.

- **Where two paths become one,** in `phpMergeDeps`, the kept path gets the references of both.
- **Where a stored value is read,** `linkStorage` in `sql.go` builds the paths of the read record from the
  paths of the writer. The references and the contexts of the writer's paths go with them.

The references are not the contexts. An entry says that a row was used. Only D-4 decides a protection.

**Not verified:** that `addUseAt`, the four other places that append to `report.Uses` and `linkStorage` are
all the places that make or change a record from paths. The builder lists them in the pull request.

### D-6 — The witnesses of a helper

`phpWitnessBuiltin` in `summary_witness.go` says which calls the witness of a helper may hold, each with a
fixed number of arguments. 16 of the 33 names are in it. The value of such a call comes from `callValues`, so
it goes through the generic step already.

**The names with a row leave that list.** A call is allowed in a witness when the first four points of D-2
give a fact for it, read from the source alone. The names without a row stay in the list.

**What this changes.** The list allows one argument for most names. A row also allows its `Free` arguments,
so the witness of a helper that calls `htmlspecialchars($x, ENT_QUOTES)` is now built. Whether that moves a
record was not probed. It is class M-9, and the comparison shows it.

**Not moved here:** `operandValue` and `phpPlainCalls` in `sql_facts.go`, and `guards.go`
([D-13](#d-13--the-names-that-are-left-in-the-reader)).

### D-7 — The records that move

Every record that differs from the base is in one of these classes. The pull request lists each record with its
class, and each goes into the checkpoint table of its pull request. A record that differs and is in none
stops the work.

**Credits that are withdrawn.**

| # | Call | Today | After | A repair? | Test |
| ---: | --- | --- | --- | --- | --- |
| M-1 | Any of the 33 with `...`: `htmlspecialchars(...$a)`, `md5(...$a)`, `strip_tags(...$a)` | The credit of the arm | No fact | **Not known.** The call may or may not set an argument that changes the result. The owner decides ([open question 1](#10-open-questions)) | `TestPHPDeclaredCallUnpacked` |
| M-2 | `strip_tags` with a second argument that is not literally empty, by position or by name | `sanitized` | No fact: a raw path stays raw | Yes. Row 3 of #860 | `TestPHPDeclaredCallRepairs` |
| M-3 | `strip_tags` whose path is `sanitized`, used in `html_attribute` | `sanitized` | `unknown` | Yes. The quotes stay. Row 5 of #860, only where the reader records `html_attribute` (#792) | The same |
| M-6 | `md5`, `sha1`, `hash` or `hash_hmac` whose argument for raw output is not a literal `false`, by position or by name | `non_content` | No fact: `unknown` | Yes. Row 3 of #861 | The same |

**Records that move toward Protected, or appear.** Each is right against the source.

| # | Call | Today | After | Test |
| ---: | --- | --- | --- | --- |
| M-4 | A call that PHP resolves to the builtin, in a file that declares that name in another namespace, or written with a leading `\`, for a name whose arm asks `builtin` today | Not credited: the same-file check refuses it | Credited through the row. The step asks the question of 07 alone ([decision 36](implementation-plan.md#decisions-for-the-owner)) | `TestPHPDeclaredCallSameFile` |
| M-5 | A comment among the arguments. Before the first: `htmlspecialchars(/* x */ $q)`. After it: `htmlspecialchars($q /* x */, ENT_QUOTES)` | No record, because the comment is taken for argument 0. Or the comment is the "flags" in the gap | The record of the call without the comment | `TestPHPDeclaredCallComments` |
| M-9 | A helper whose witness is now built ([D-6](#d-6--the-witnesses-of-a-helper)) | Not probed | The comparison lists each record. A record that loses a credit stops the work | The comparison |
| M-8, 08b | `crc32` | `non_content` | `numeric`. It is a decimal integer. Where a family credits a number and not `non_content`, the record moves toward Protected | `TestPHPDeclaredCallCRC32` |
| M-10, 08b | A row of `carries` where `phpBuiltinEffectName` refuses today: the file has any `use function`, or any scanned file declares a function of that name in another namespace | The gap `php_call_unresolved`, which makes the record `unknown` even when a later call encodes every path. With an unrelated function of that name in another file: its body is read, and there can be no record | The fact. `htmlspecialchars(base64_decode($q))` becomes `encoded`. A record appears where the unrelated body gave none | `TestPHPDeclaredCallCarries` |

**A saved word changes, and no status.**

| # | Call | Today | After | Test |
| ---: | --- | --- | --- | --- |
| M-7 | `strip_tags` over a path that already has a protection: `strip_tags(htmlspecialchars($q))`, `strip_tags(intval($q))` | The path is `sanitized` | The path keeps `encoded` or `numeric`. In `html_attribute` the credit stays, which is right | `TestPHPDeclaredCallRemoves` |

**What does not move, and has a test:** a named argument that maps (`md5(string: $q)`,
`htmlspecialchars($q, double_encode: false)`); a literal that switches an argument off (`md5($q, false)`,
`strip_tags($q, null)`, `strip_tags($q, '')`, `strip_tags($q, [])`); a repaired call inside a crediting call
(`htmlspecialchars(strip_tags($q, '<a>'))`, `htmlspecialchars(md5($q, true))`, `md5(hash('sha256', $q, true))`,
`intval(strip_tags($q, '<a>'))`, `escapeshellarg(strip_tags($q, '<a>'))`); request data in a `Free` argument.

**Wrong credits that 08 keeps.** `array_search`, which has no row (row 5 of #861). `strip_tags` in a quoted
attribute where the reader records `html_text` (#792). The reader's reading of `encoded` in an attribute
without reading the flags. No other is known. The named and unpacked forms that an earlier draft kept are
M-1, M-2 and M-6 now.

08a says **"Part of #860"**, and 08b says **"Part of #861"**.

### D-8 — The check script

*08b.* 01 built `tools/factcheck/php.php`, with the property of `encodes`, the names of the parameters and the
literals of `Off`. 08b adds the properties of `independent` and `carries`
([the tests](../../../proposals/unread-code-facts-implementation.md#the-tests)): the result has only the
characters of its class; a marker in an argument that is not in `From` never appears in the result. It runs each
row over generated inputs, with every value of the arguments in `Free` and every literal of `Off`, and states
the number of different inputs. It installs nothing. PHP 8.6.0 is on this computer.

**A check can change a row.** A row that its run refuses stops 08b: the set of credited records would change.

### D-9 — Existing tests

| Test or file | The change | Standing |
| --- | --- | --- |
| `scan/cli/architecture_baseline_test.go` | Two lines. `report.DeclaredFactTable` is set to nothing beside `report.SensitiveFields`, and `DeclaredFacts` of each use is cleared beside `SensitiveFieldEntries`. No expectation changes, and the golden file stays as it is | **08a. An existing test changes.** [Decision 6](implementation-plan.md#decisions-for-the-owner). Only 08a carries the [test change alert](../../../standards/pr-process.md#test-change-alert). Both lines can fail in 08a: `testdata/xss/escaped.php` calls one of the six names (a reviewer's reading). Each is taken out once |
| The count table in `TestDeclaredFactsCount`, the export and the generated page | 27 more rows in two kinds | **08b.** [Decision 25](implementation-plan.md#decisions-for-the-owner) |
| `expected.json` of the PHP sample case of 09 | The entries of the pull request's names, and any record of its classes | **Both.** That edit is the purpose of the file ([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)) |
| A test of 08a | None by 08b. The tests of 08a state nothing about a name of the 27: "every hash is as at the base" is evidence of the comparison in the pull request of 08a, and no test | |
| `TestPHPBuiltinContentEffects`, `TestPHPBuiltinContentEffectShadowing`, `summary_witness_test.go` and the tests of 07 | None is planned. They are run first. A test of 07 that asserts the same-file refusal of an arm that went (M-4) is an existing expectation that changes: it stops the work and is brought to the owner with decision 36 | |
| Every other test | None is known ([S11](implementation-plan.md#the-existing-contracts)) | A difference stops the work |

**[Decision 17](implementation-plan.md#decisions-for-the-owner):** no pin of the entries in
`TestArchitectureBaseline`.

### D-10 — The summary of a run

*08a, as the first writer.*

03 defines `declared_fact_table` and leaves the writer. 08 is the first writer
([S4](implementation-plan.md#the-existing-contracts), [S5](implementation-plan.md#deferred)).

- **The constant.** A **new** constant in `scan/internal/analysispacks`, in its own small file, with the value
  1, here called `DeclaredFactTableVersion`. Every reader writes the same number.
- **The reader.** The PHP reader keeps, in `phpSet`, that it asked the table at least once. "Asked" is a call
  of `FactFor`, whatever its answer. When it asked, it puts the summary into the report of its own runner:
  the constant, `DeclaredFactsDigest()` and the number of rows of the table.
- **The pipeline.** `scan/internal/pipeline/pipeline.go` writes the summary of the assembled report after
  `parse.Assemble`, beside the summary of the sensitive-field list. It takes the summary of any runner report
  that has one. No runner asked: no summary. The code there names no reader and no language.
- **`misses` is absent.** No collector is built: a row of the language cannot miss for a package
  ([the core](implementation-plan.md#the-existing-contracts)).

### D-11 — The conformance programs

A **new** test helper package `scan/internal/analysispacks/factstest`, in the form of
`internal/sensitivefields/fieldstest`. It holds one generator, for the namespace `function` of the group `php`.
It takes a row and returns three small projects as maps of files, in the form that `phpFixture` takes. Each
calls the function with one neutral request value in every slot of `From` and writes the result with `echo`. It
reads the slots with `Position()`.

| Program | The project | Expected |
| --- | --- | --- |
| **Bound** | The call, in a file with a namespace | The record has the entry of the row |
| **Project** | The same, and another file of the namespace declares a function of that name that returns its first argument | No entry, **and** the protection is that of the returned argument, not the builtin's |
| **Other** | The same call, and `use function Lib\conv as <name>;` | No entry, and `unknown` with the gap `php_call_unresolved` |

One **new** test, `TestDeclaredFactsConformance` in `langphp`, takes **every** row of the group `php` from
`analysispacks.DeclaredFacts()` and runs the three programs of each. A row of a namespace without a generator
fails with "build the binding first". The test hashes each project and asserts that the number of different
ones is three times the number of rows. The number is computed, so 08b edits no line of this test. The
helper imports no language package.

### D-12 — The comparison of records

The records of two builds must be compared with `declared_facts` left out, and `TestCompareApplications`
counts a record that gains an entry as gone. So 08 builds the part of
[04, D-10](04-twig-lock-proof.md#d-10--the-comparison-of-records) that the core needs.

- **`TestCompareDeclaredFacts`, in `scan/cli`,** skipped unless a folder is named. It scans every application
  of the folder without a model and writes one line for each record: the application, the record ID, the
  kind, the place, the protection, the context, the kinds of the gaps, the digest of the record after
  `DeclaredFacts` is cleared, and the IDs of the entries. With the file of an earlier run it prints each
  record that differs. It fails on a record that is gone, and on a record that is new and is in no class of D-7.
- **`TestCompareDeclaredFactsLines`** always runs and tests the comparing function with hand-made records: two
  that differ only in `declared_facts` are equal; a changed protection is found; a gone record fails.
- Not built: the classes of the Twig trial, the list of misses and `TestTwigFactMisses`.

### D-13 — The names that are left in the reader

The strict measure is C2 of the [plan](implementation-plan.md#centralization): a row's symbol as a quoted
string in a Go file of `scan/internal/langphp` or `scan/internal/parse` that is no test. Counted for this
contract at `fb85dfe7b` with one search for each name, by lines: **105 occurrences in 18 files**, none in
`parse`. The plan says 12 files. The script of 09 gives the exact number.

| File | Today | After 08a | After 08b | What is left, and why |
| --- | ---: | ---: | ---: | --- |
| `calls.go` | 30 | 24 | **1** | `json_decode` in the arm that reads a request body. It adds a source and credits nothing |
| `summary_witness.go` | 16 | 10 | **0** | |
| `log_content.go` | 9 | 9 | 9 | Which calls give a value that is no content for a log line. R1 |
| `password_hash.go` | 9 | 9 | 9 | Which hash is a password hash. No kind says that |
| `sql_facts.go` | 8 | 8 | 8 | `operandValue` states "an integer" and "hexadecimal", which are narrower than `ClassNumber` and `ClassDigest`: `floatval` and `password_hash` would get a false fact. `phpPlainCalls` means "runs no code of the program". R1, with a decision on two finer classes |
| `recovery_delivery.go`, `deserialization_guards.go` | 16 | 16 | 16 | Account recovery; what a check accepts. R1 |
| `guards.go` | 4 | 4 | 4 | What a check accepts: `is_numeric`, `ctype_digit`, `in_array` as a condition. No kind says that, and the proposal leaves it code |
| Ten other files | 13 | 13 | 13 | One or two each. R1 |
| **All** | **105** | **93** | **60** | |

**Names with no occurrence left in `langphp`:** 6 after 08a, the six of `encodes`. 13 after 08b: those six,
`floatval`, `doubleval`, `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` and `addslashes`. The other 20
leave only with R1. `PHPBuiltinContentEffect` in `analysispacks` loses four names, which C2 does not count.

**The lead's target** was zero in the crediting path of `callValues`, `guards.go`, `sql_facts.go` and
`summary_witness.go`. It holds for `callValues` and `summary_witness.go`. It does not hold for `guards.go`
and `sql_facts.go`, for the reasons in the table.

**The list of known exceptions.** The entries of the arms of the 33 names and of the fallback for the four
names of `carries` leave the list: 08a the six, 08b the rest. No fallback credits without a row. The entries
of the places in the table above stay. The names that stay keep their reason, with the note "origin proven by
`builtinFunction`".

### The rows

All are of the ecosystem `php`, namespace `function`, with the proof `language` and no version
([decision 39](implementation-plan.md#decisions-for-the-owner)). `Source` is the page of the function in the
PHP manual. `Check` is a run on PHP 8.6.0 with the date of the builder's run. Each slot is written with its
position and the name of the parameter, as `ArgNamed`. `From` is chosen so that the result has the paths that
the arm of today gives it. The builder's run decides each row.

**The six rows of 01 that 08a reads,** as this contract needs them
([decision 38](implementation-plan.md#decisions-for-the-owner)).

| Symbols | `From` | `Free` | `Off` | `Effect` | `Contexts` |
| --- | --- | --- | --- | --- | --- |
| `htmlspecialchars`, `htmlentities` | 0 `string` | 1 `flags`, 2 `encoding`, 3 `double_encode` | | Escapes | `html_text` |
| `urlencode`, `rawurlencode` | 0 `string` | | | Escapes | `html_text`, `html_attribute`, `unquoted_attribute`, `url` |
| `escapeshellarg` | 0 `arg` | | | Escapes | `analysis.CommandSlotShell` |
| `strip_tags` | 0 `string` | | 1 `allowed_tags` | Removes | `html_text` |

**The 27 rows of 08b.** The parameter names are those of the PHP manual and are checked by reflection.

| Kind | Symbols | `From` | `Free` | `Off` | `Class` |
| --- | --- | --- | --- | --- | --- |
| `independent` | `intval` | 0 | 1 `base` | | Number |
| `independent` | `floatval`, `doubleval`, `crc32` | 0 | | | Number |
| `independent` | `is_numeric`, `ctype_digit`, `is_int`, `is_string`, `is_array`, `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` | 0 | | | Boolean |
| `independent` | `array_key_exists` | 0, 1 | | | Boolean |
| `independent` | `in_array` | 0, 1, 2 | | | Boolean |
| `independent` | `strlen` | 0 | | | Length |
| `independent` | `count`, `sizeof` | 0, 1 | | | Length |
| `independent` | `md5`, `sha1` | 0 | | 1 `binary` | Digest |
| `independent` | `hash` | 0, 1 | | 2 `binary`, 3 `options` | Digest |
| `independent` | `hash_hmac` | 0, 1, 2 | | 3 `binary` | Digest |
| `independent` | `password_hash` | 0, 1, 2 | | | Digest |
| `carries` | `json_decode` | 0, 1, 2, 3 | | | |
| `carries` | `base64_decode` | 0, 1 | | | |
| `carries` | `base64_encode`, `addslashes` | 0 | | | |

- The rows of `carries` have every argument in `From`, because the fallback of today keeps the paths of every
  argument (probe: `json_decode('1', $_GET['a'])` gives a record). That says more than is true, on the
  careful side: the result holds the content of these arguments and of nothing else.
- After 08b the group `php` has 6, 23 and 4: **33 rows.**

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
names of the proposal's lists. They stay as 07 left them, on the list of known exceptions. Each is a
candidate for a later row.

### The five questions

1. **Which pattern?** A call of code that the scanner does not read returns its argument protected, or a value
   of a narrow class, or the content of its arguments. Whether that holds depends on which arguments are passed.
2. **Which rule, and three cases?** A checked row states it for named arguments, and the reader saves what the
   row says. An encoder with free flags; a digest whose switch for raw output must be off; a function that only
   removes, which never takes a protection away.
3. **Every language?** The kinds, the slots, `Off` and `Effect` mean the same in every language. `analysispacks`
   owns them. Mapping a call to slots and the table of what is saved are reading and stay in `langphp`.
4. **The simplest version?** This one: one step and one table of nine lines. The draft before it kept 29 arms
   as selectors and all 33 names in a fallback, with a step of three outcomes. It lost nothing that this one
   keeps, and it left every name in the reader.
5. **How does it fail, and who sees it?** A wrong row is refused by the script before the merge, and after it
   every record that it touched names it. A call outside the checked form shows a gap that blocks nothing. A
   saved value that differs from the arm of today fails the comparison of all 33. A name that comes back into
   the reader raises C2 at the next checkpoint.

### Language-specific conditionals in shared code

This deliverable adds no branch on a language.

| What | Where | Justification |
| --- | --- | --- |
| The kinds `independent` and `carries`, with `Class` | `analysispacks`, the row type | The meaning names no language. Only PHP rows set them on the day they land. Exit: the first row of another group. 01 records the same for `encodes`, `Off` and `Effect` |
| The summary in `pipeline.go` | Shared code | It takes the summary of any runner report. It names no reader and no language |

## 5. Agent implementation rules

- Work only in the assigned checkout and on the branch of your pull request. 08a and 08b are two sessions.
  The builder of 08b changes nothing that 08a owns, except to add its lines where this page says so.
- No paid model call, no download, no install. The script uses the `php` that is on the machine.
- A subagent gets an explicit model, and its description starts with the model. The report lists each one.
- Record phases, deviations and evidence in the run log.

**Halt and ask the lead when**

- a record differs from the base and is in no class of [D-7](#d-7--the-records-that-move), or a record or a
  dependency is lost;
- a credit is withdrawn that is right against the source, in a class other than M-1;
- a function name of the 33 seems to be needed in `declared_call.go` or in an arm;
- in 08a, a field or a row of [the seam](#the-seam-with-01-and-03) is missing at the base; in 08b, the run
  refuses a row;
- `TestArchitectureBaseline` needs a changed golden file, or an existing expectation differs beyond D-9;
- a row seems to need a condition that `From`, `Free` and `Off` cannot say;
- the lookup or a saved field needs a change;
- a third review pass finds one more form of the same problem.

## 6. Acceptance criteria

Tests write their projects inline with `phpFixture` and read them with `phpAnalyze`. Tests of the reader are
in `declared_call_test.go` unless a name is given. Each criterion is marked with its pull request. One marked
with both is proven in 08a for the six names and in 08b for the 27: its test reads the rows from
`analysispacks.DeclaredFacts()`, so 08b edits no test of 08a. "The base" is the branch below the pull request.

1. *[08b]* **The rows are valid and counted.** `TestDeclaredFactsValid` passes with 27 more rows and refuses,
   as new cases: a row of `independent` without `Class`; `Class` on a row of `carries`; `Effect` on a row of
   `independent`. `TestDeclaredFactsCount` holds 6, 23 and 4 for the group `php`.
2. *[08b]* **The page, the export and the sentence are current.** `TestDeclaredFactsDocCurrent`,
   `TestDeclaredFactsExportCurrent`. `TestDescribeDeclaredFact` of 03 passes for a row of each of the two
   kinds, and the export has the member of `Class`.
3. *[08b]* **Each row is checked.** `tools/factcheck/php.php` passes for all 33 on PHP 8.6.0. Its output, with
   the version and the number of different inputs for each row, is in the pull request.
4. *[08b]* **The examples that must fail do.** The script, given `md5` with `binary` in `Free`, `array_search`
   as `independent` and `number_format` as `carries` of argument 0, refuses each. Three recorded runs.
5. *[08a, 08b]* **The step saves what the arm saved.** For every row of the pull request, one generated call
   with only its `From` arguments, and one with every `Free` argument, written with `echo`: the record equals
   the record of the base in everything but `declared_facts`, and has one entry with the ID of the row, the
   kind, the proof `language` and `at` on the call. The one exception is `crc32` (M-8).
   `TestPHPDeclaredCallSavesAsBefore`, whose expected records are made at the base and written into the test
   by the builder before any arm is removed.
6. *[08a]* **Every family writes the entry.** An XSS record whose path passed a row carries the entry. So do a
   command record, a path record and an SQL record whose value passed `htmlspecialchars`, although the row
   credits nothing there. So does the record at the read of a stored value: `htmlspecialchars($_POST['n'])`
   in an INSERT, then SELECT and `echo`. And `$c ? htmlspecialchars($q) : htmlentities($q)` before `echo`
   gives one record with both entries. `TestPHPDeclaredCallFamilies`.
7. *[08b]* **A row of `independent` credits in each family.** `intval($q)` before `system`, `md5($q)` before
   `readfile` and `intval($q)` in an SQL text give the protection of the base, with the entry.
   `TestPHPDeclaredCallIndependentFamilies`.
8. *[08a]* **The repairs of `strip_tags`.** `strip_tags($q, '<a>')`, `strip_tags($q, $tags)` and
   `strip_tags($q, allowed_tags: '<a>')` before `echo` are raw, with the gap `php_declared_fact_arguments`, no
   gap `php_call_unresolved` and no entry (M-2). `strip_tags($q)` in a record whose context is
   `html_attribute` is `unknown` (M-3). `TestPHPDeclaredCallRepairs`.
9. *[08b]* **The repair of the hashes.** `md5($q, true)`, `md5($q, $flag)`, `md5($q, binary: true)`,
   `hash('sha256', $q, true)` and `hash_hmac('sha256', $q, 'k', true)` before `echo` are `unknown`, with the
   gap `php_declared_fact_arguments`, no gap `php_call_unresolved` and no entry (M-6). The same test.
10. *[08a, 08b]* **What must not move.** Each has the protection of the base, and the entry.
    08a: `htmlspecialchars($q, double_encode: false)`, `htmlspecialchars(string: $q)`, `strip_tags($q, null)`,
    `strip_tags($q, '')`, `strip_tags($q, [])`, `htmlspecialchars(strip_tags($q, '<a>'))`,
    `escapeshellarg(strip_tags($q, '<a>'))` before `system`.
    08b: `md5(string: $q)`, `md5($q, false)`, `hash('sha256', $q, false)`, `htmlspecialchars(md5($q, true))`,
    `md5(hash('sha256', $q, true))`, `intval(strip_tags($q, '<a>'))`, and
    `password_hash(base64_encode(hash('sha384', $q, true)), PASSWORD_DEFAULT)`.
    `TestPHPDeclaredCallKept`.
11. *[08a]* **A removing function keeps a protection.** `strip_tags(htmlspecialchars($q))`,
    `strip_tags(htmlspecialchars($q), '<a>')` and `strip_tags(intval($q), '<a>')` before `echo`: the record is
    `encoded` as at the base, and the path keeps `encoded` or `numeric` (M-7). In `html_attribute`,
    `strip_tags(htmlspecialchars($q))` stays credited, `strip_tags($q)` and `strip_tags($q, null)` are both
    `unknown`, and `htmlspecialchars(strip_tags($q))` stays credited. `TestPHPDeclaredCallRemoves`.
12. *[08a, 08b]* **An unpacked argument.** `htmlspecialchars(...$a)` and `strip_tags(...$a)` in 08a, `md5(...$a)`
    in 08b: no fact, the gap, no entry, and the record and its dependencies are kept (M-1).
    `TestPHPDeclaredCallUnpacked`.
13. *[08a]* **The contexts.** Two paths of one source, one from `strip_tags($q)` and one from
    `urlencode($q)` joined in a conditional, hold in a context only where both rows name it. A protection that
    a later call replaces has the contexts of the later row. `TestPHPDeclaredCallContexts`.
14. *[08a]* **Comments and the same-file forms.** `htmlspecialchars(/* x */ $q)` and
    `htmlspecialchars($q /* x */, ENT_QUOTES)` give the record of the call without the comment (M-5).
    `echo \htmlspecialchars($q)` in a file that declares `App\htmlspecialchars` is `encoded` (M-4).
    `TestPHPDeclaredCallComments`, `TestPHPDeclaredCallSameFile`.
15. *[08b]* **The content effect.** For the four rows of `carries`, criterion 5 holds.
    `base64_decode(htmlspecialchars($q))` is `unknown`. `json_decode('1', $_GET['a'])` keeps its record. In a
    file with an unrelated `use function`, `htmlspecialchars(base64_decode($q))` is `encoded`; with a function
    `Other\base64_decode` in another file, `base64_decode($q)` in `App` has the entry and takes nothing from
    that body (both M-10). `crc32($q)` before `echo` has a path with `numeric`. `PHPBuiltinContentEffect` knows
    `array_shift` and `strrpos` and no other name. `TestPHPBuiltinContentEffects` passes unchanged.
    `TestPHPDeclaredCallCarries`, `TestPHPDeclaredCallCRC32`.
16. *[08a, 08b]* **The witnesses.** A helper whose body returns `htmlspecialchars($x)` gives the caller's
    record the entry. The tests of `summary_witness_test.go` pass unchanged. `phpWitnessBuiltin` names no
    function that has a row. `TestPHPDeclaredCallWitness`.
17. *[08a, 08b]* **The names are gone.** `TestPHPDeclaredNamesNotInCallValues` reads the source of `calls.go`,
    `declared_call.go` and `summary_witness.go` and fails when the symbol of a row of the group `php` stands
    there as a quoted string. Its one allowed place is `json_decode` in the arm of the request body. In 08a it
    covers the six rows, and from 08b all 33, with no edit.
18. *[08a, 08b]* **Conformance.** `TestDeclaredFactsConformance` runs the three programs of D-11 for each row,
    with the expectations of that table: 18 different projects in 08a, 99 after 08b.
19. *[08a]* **The summary.** A scan of a PHP project that calls a builtin that has a row has
    `declared_fact_table` with the constant, the digest of this build and the number of rows of the table, and
    no `misses`. A scan of a project whose only call is of a function of the project has no summary. A saved
    report of each passes the saved reader of 03. A test in `scan/internal/pipeline`, and one in `langphp`.
20. *[08a]* **The baseline.** `TestArchitectureBaseline` passes with
    `scan/cli/testdata/architecture-baseline.json` unchanged. With either of the two lines of D-9 taken out, it
    fails for a PHP fixture. 08b runs it and edits nothing.
21. *[08a, 08b]* **Nothing else moves, on fixtures and samples.** `go test ./scan/... -count=1` passes with no
    edited expectation except those of D-9. `TestCompareDeclaredFacts`, base against head, on every PHP
    fixture and on the eight samples of 09, lists each record that differs, with a class of D-7 that belongs
    to that pull request. None is lost. Each record goes into the checkpoint table "after 08a" or "after 08b"
    of the evaluation page of 09, with C1 and C2 from the script of 09. `TestCompareDeclaredFactsLines` passes.
22. *[08a, 08b]* **The sample case.** `TestDeclaredFactSamples` passes with the changed `expected.json` of the
    PHP case of 09. Its diff has the entries of that pull request's names, and any record of its classes, and
    nothing else.
23. *[08a, 08b]* **Each condition is needed.** Taken out once each, with a named test that fails: the question
    of 07 in the step; "every argument has a slot"; "every slot of `From` has an argument"; the literal of
    `Off`; the slot by name; the refusal of `...`; each line of the table of D-3; "a removing function keeps a
    protection"; the contexts at the place of use; the contexts replaced by a later protection; the
    intersection in a merge; the reference on the path; the union in `phpMergeDeps`; `linkStorage`; the write
    to the record; "asked" before the summary; each of the two lines of D-9. The list is in the pull request.
24. *[08a, 08b]* **The documents.** The entries of the arms that went have left the list. In 08a the standard
    names the PHP reader as the first consumer, `analyzers.md` has the paragraph on what Protected needs, and
    `docs/scan/README.md` links the generated page. In 08b the standard marks `independent` and `carries` as
    built. `go run ./tools/mdlint` and `go test ./tools/docguard` pass.

## 7. Test strategy

- **The saved value:** one generated test over every row, against records of the base (criterion 5). It is
  the proof that the table of D-3 saves what 33 arms saved.
- **The argument rule:** tables of the forms that the reviews probed (criteria 8 to 12 and 14).
- **Contexts and references:** criteria 6, 11 and 13.
- **Rows:** the tests of 01, with new refusing cases for the new fields. The truth of a row is the script's.
- **Centralization:** a test that reads the source (criterion 17), and C2 at the checkpoint.
- **The writer:** the summary and the baseline (criteria 19 and 20).
- **No change elsewhere:** the comparison and the sample case (criteria 21 and 22).
- **No name of a sample** in a row, in runtime code or in a generated program.

Commands:

```sh
go test ./scan/internal/analysispacks/... -count=1
go test ./scan/internal/langphp ./scan/internal/pipeline -count=1
go test ./scan/cli -run 'TestArchitectureBaseline|TestDeclaredFactSamples|TestCompareDeclaredFactsLines' -count=1
go test ./scan/... ./agent/... -count=1
gofmt -l scan tools && go vet ./scan/... ./tools/...
go run ./tools/mdlint -all .zazz docs/scan && go test ./tools/docguard
```

The script, in 08b: `php tools/factcheck/php.php --export scan/internal/analysispacks/testdata/declared-facts.json`.
The folder of the samples for `TestCompareDeclaredFacts` is the one that 09 names.

## 8. Execution sequence

**08a**

1. **Run first.** All tests at the base. Check [the seam](#the-seam-with-01-and-03). Write
   `TestCompareDeclaredFacts` and its line test, and save the lines of the PHP fixtures and of the samples.
   Make the expected records of criterion 5 for the six rows, with the arms still in place.
2. **The failing tests.** Criteria 8, 10, 11, 12 and 14.
3. **The step** for `encodes`, with the table of D-3, called before the `switch`. Then remove the six arms.
4. **The contexts and the references** (criteria 6, 11, 13).
5. **The witnesses** for the six names, and the test that the names are gone (criteria 16 and 17).
6. **The writer:** the summary and its constant, then the two baseline lines (criteria 19 and 20).
7. **`factstest` and conformance** (criterion 18).
8. **Compare** (criteria 21 and 22). Stop on any halt condition.
9. **Mutations,** the list, the standards, the guides, the checkpoint table with C1 and C2, the draft with
   its alert.

**08b,** after the review passes of 08a

1. **Run first.** All tests at the base, which is 08a. Save the comparison lines. Make the expected records of
   criterion 5 for the 27 rows, with their arms still in place.
2. **The script and the rows.** Extend the script, run it for each of the 27 candidate rows, then write the
   kinds and the rows with the date of the run. Criteria 1 to 4.
3. **The failing tests.** Criteria 9, 10, 12 and 15.
4. **The table of D-3** for the two kinds. Then remove the arms, the four names of `PHPBuiltinContentEffect`
   and the names of `phpWitnessBuiltin`.
5. **Compare** (criteria 21 and 22). Stop on any halt condition.
6. **Mutations,** the list, the standard, the checkpoint table with C1 and C2, the draft. Tell the lead that
   the tip is ready for the judged checkpoint.

## 9. Definition of done

For each pull request:

- [ ] Its criteria pass, each with its named test or evidence.
- [ ] No arm, selector or fallback names a function that has a row.
- [ ] The comparison lists each record that differs by class of D-7, its checkpoint table is filled with C1
      and C2, and the owner has accepted the list.
- [ ] The mutation list is in the pull request.
- [ ] No existing test, fixture or expectation is edited beyond its part of D-9.
- [ ] The draft has had at least two review passes by a Fable reviewer that did not write it.
- [ ] The run log, this page's change log and both index pages are current.

08a also:

- [ ] The pull request starts with the test change alert for the two baseline lines, and says "Part of #860"
      with the row that remains.

08b also:

- [ ] The output of the script for 33 rows and the number of rows for each kind and group are in the pull
      request, which says "Part of #861" with the row that remains.
- [ ] The lead has been told that the tip is ready for the judged checkpoint.

## 10. Open questions

All are for the owner.

1. **An unpacked argument gets no fact** (M-1, decision 23 asked again). Cost: every call of one of the 33
   builtins with `...` loses the credit that it has today. How many records that is on the samples is counted
   at the checkpoint after 08a and is not known now. Recommended: accept. The other way is reader code that
   follows the unpacked array, or a second copy of the names in a fallback, which is what the purpose forbids.
2. **[Decision 45](implementation-plan.md#decisions-for-the-owner):** the row says what the reader saves, by
   `Effect` for `encodes` and by the class for `independent`. `crc32` is then saved as `numeric` (M-8).
3. **[Decision 36](implementation-plan.md#decisions-for-the-owner), asked here and no longer in 07:** the two
   forms of M-4 move toward Protected, because one generic step cannot keep a check that only some arms had.
   Recommended: accept. They are the builtin by PHP's rule.
4. **Decisions 6, 17 and 25:** the two baseline lines with their alert in 08a, no pin, the count table in 08b.
5. **`From` of the four rows of `carries` names every argument** (the rows), so that no record is lost.
   Recommended: accept. The other way moves the flags to `Free`, and then a record whose only request value
   is such a flag goes.
6. **The other classes of [D-7](#d-7--the-records-that-move),** and the count of
   [D-13](#d-13--the-names-that-are-left-in-the-reader): 60 occurrences are left after 08b, for R1.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, sections "08a" and "08b": the standards lookup, the answers to the open
questions, the output of the script, phase completions, deviations, the comparison, the mutation list, the
review findings.

## 12. Agent implementation prompt

Two prompts, one for each pull request. The second is given only after the review passes of 08a.

**08a**

```text
You implement pull request 08a of the initiative "Declared facts" in Zazzles (Code Scan, the PHP reader as
the first consumer of the table of declared facts). You are an Opus agent. You have not read the proposal.

The purpose, in the owner's words: no library or function name is hard coded in a reader. After your change
the six functions htmlspecialchars, htmlentities, urlencode, rawurlencode, escapeshellarg and strip_tags are
named in no arm of callValues. One generic step asks the table and saves what the row says.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-08a-php-first-consumer, created by
the lead from scan-declared-facts-03-saved-fields, with 09, 07, 01 and 02 below it. Verify with pwd,
git branch --show-current and git status before any edit. Use no other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind
   this change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/08-php-builtin-rows.md, end to end. It is the
   contract. Section 3 says which parts are 08a.
3. In the same directory: "The core, to build now" and "Centralization" of implementation-plan.md, the
   contracts 01, 02, 03, 07 and 09 for the names that you build on, and D-6, D-7 and D-10 of 04.
4. Issue #860 (gh issue view 860).
5. The code of the table "Code to trace".

Do: check the seam first, and stop if a field of 01 is missing. Make the expected records of criterion 5
while the arms are still there. Build the step of D-2 for the kind encodes with the table of D-3, the
contexts of D-4, the references of D-5, the witnesses of D-6 for the six names, the summary of D-10, the
conformance programs of D-11, the comparison of D-12 and the two test lines of D-9. Remove the six arms.
Prove every criterion marked 08a. Follow the sequence of section 8 for 08a.

Do not: write a function name of a row into declared_call.go or into an arm; keep an arm as a selector or a
fallback; add a row or a kind; change a row of 01; touch the arms of the 27 names of 08b, sql_facts.go,
guards.go, helperFunction or uniqueFunction; build a collector of misses, a package step or a lock-file
reader; change the lookup, a saved field or the golden file; edit an existing test beyond the two lines;
open an answer key of a sample; run a scan with a decision model; make a download or an install.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against scan-declared-facts-03-saved-fields that starts
with the test change alert, with the comparison (each record that differs and its class of D-7), C1 and C2,
the mutation list and the commands with their results. Do not merge.
```

**08b**

```text
You implement pull request 08b of the initiative "Declared facts" in Zazzles (Code Scan, two kinds of
declared facts and 27 rows for builtins of PHP). You are an Opus agent. You have not read the proposal.

The purpose, in the owner's words: no library or function name is hard coded in a reader. After your change
no arm of callValues names one of the 33 functions that have a row.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-08-php-builtin-rows, created by the
lead from scan-declared-facts-08a-php-first-consumer after its review. Verify with pwd,
git branch --show-current and git status before any edit. Use no other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind
   this change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/08-php-builtin-rows.md, end to end. It is the
   contract. Section 3 says which parts are 08b.
3. In the same directory: "The core, to build now" and "Centralization" of implementation-plan.md, and the
   contracts 01 and 07.
4. Issue #861 (gh issue view 861).
5. The code of 08a on your base: declared_call.go and its tests, factstest, the conformance test.

Do: make the expected records of criterion 5 while the arms are still there. Extend tools/factcheck/php.php
and run it for each candidate row before you write the row. Build the kinds independent and carries (D-1),
the 27 rows, and their lines of the table of D-3. Remove the arms of the 27 names, the four names of
PHPBuiltinContentEffect and the names of phpWitnessBuiltin that have a row. Prove every criterion marked
08b. Follow the sequence of section 8 for 08b.

Do not: write a function name of a row into declared_call.go or into an arm; change the step beyond the two
kinds; change a row of 01, the summary, the comparison, the conformance test or the baseline lines; edit a
test of 08a; give a row to a name of "the names that stay"; repair array_search; touch sql_facts.go or
guards.go; edit an existing test beyond the count table; open an answer key of a sample; run a scan with a
decision model (the lead runs the judged checkpoint); make a download or an install.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against scan-declared-facts-08a-php-first-consumer,
with the output of the script, the row counts, the comparison (each record that differs and its class of
D-7), C1 and C2, the mutation list and the commands with their results. Do not merge.
```

## 13. Implementation and review change log

No changes recorded.
