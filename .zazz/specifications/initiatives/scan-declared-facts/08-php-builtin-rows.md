# Declared facts 08 — The builtins of PHP that credit, as rows

**Worktree / branches:** `scan-app-iteration` · 08a `scan-declared-facts-08a-php-first-consumer`, then 08b `scan-declared-facts-08-php-builtin-rows`
**Initiative:** [Declared facts](index.md), deliverable 08 of the
[implementation plan](implementation-plan.md#08--the-builtins-of-php-that-credit-as-rows), the last of [the core](implementation-plan.md#the-core-to-build-now)
**Deliverable:** the kinds `independent` and `carries` with 27 checked rows, the PHP reader that credits 33
builtins only through a row, and the parts of a first writer: the run summary, the conformance programs and
the two lines of `TestArchitectureBaseline`
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree; this deliverable is two branches and two pull requests, 08a and 08b
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, sections "08a" and "08b" · **Tracking:** the run log only
**Implementation:** one Opus implementer for each pull request. Review by Fable ([the plan's table](implementation-plan.md#specifications-to-write))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [Accepted changes](#d-7--the-changes-that-the-owner-accepts) · [The rows](#the-rows) ·
[The names that stay](#the-names-that-stay) · [Summary](#d-10--the-summary-of-a-run) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function and test named here was read in this checkout at
`fb85dfe7b`. A name that does not exist yet is marked **new**. Names that 01, 03 and 07 build are cited as the
plan's core gives them ([the seam](#the-seam-with-01-and-03)). Nothing here was run. The runs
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

01 ships the kind `encodes` with six checked rows of PHP, and nothing asks the table. This deliverable is the
first consumer and the first writer.

- The table gets the kinds `independent` and `carries`, and 27 more rows, each checked by a run on PHP 8.6.0.
- The PHP reader credits the 33 names only where the origin function of 07 gives the proof, the lookup gives
  the row, and the arguments of the call are those that the row names. The record lists the row.
- The three calls above lose their credit. **No right credit is lost:** where the reader cannot map the
  arguments of a call to the row, the arm answers as it does today.
- A scan that asked the table says so in `declared_fact_table`.
- 10 names stay in the reader, each with its reason.

Every record that changes is in one of the [listed classes](#d-7--the-changes-that-the-owner-accepts).

**Two pull requests.** 08a is the mechanism: the reader asks the table for the six rows that 01 has, a record
names its row, and the scan writes its summary. 08b is data: two kinds, 27 rows and the consumers of the same
names. [Section 3](#3-scope-and-review-shape) says which part of this page each one builds.

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions.
- The plan: [the core](implementation-plan.md#the-core-to-build-now), in full: it holds where an older section
  differs. [08](implementation-plan.md#08--the-builtins-of-php-that-credit-as-rows), [S1](implementation-plan.md#s1--the-types)
  to [S5](implementation-plan.md#s5--the-saved-fields), [S7](implementation-plan.md#s7--binding-in-a-reader),
  [S8](implementation-plan.md#s8--no-table-moves-as-a-whole), [S10](implementation-plan.md#s10--the-evidence-of-a-row),
  [S11](implementation-plan.md#s11--existing-tests), [S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures),
  [the state of the decisions](implementation-plan.md#the-state-after-the-pivot),
  [pull requests](implementation-plan.md#pull-requests), [conditionals](implementation-plan.md#language-specific-conditionals-in-shared-code).
- The contracts below this one, as merged: [01](01-table-and-lookup.md) (types, lookup, six rows, row tests,
  check script), [02](02-standard-and-known-exceptions.md), [03](03-saved-fields-and-readers.md) (saved fields),
  [07](07-php-builtin-proof.md), and `09-findings-baseline.md` for the sample cases and the checkpoint table.
- [04](04-twig-lock-proof.md) is deferred. Read only its D-6, D-7 and D-10: this contract takes those designs
  over, as far as the core needs them.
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
| The other consumers | `phpPlainCalls`, `operandValue`, `nativeCall` in `sql_facts.go`; `phpWitnessBuiltin` and `phpWitnessValue` in `summary_witness.go` |

## 2. Invariants

1. **A row never credits a call that its check did not cover.**
2. **The reader never names a row.** It hands in the reference of 07's function and the kind.
3. **A record changes only in a class of [D-7](#d-7--the-changes-that-the-owner-accepts).** Three classes
   withdraw a credit, and each is a repair.
4. **No right credit is lost.** Where the arguments cannot be mapped to the row, the arm answers as today.
5. **No record is lost, and no dependency of a record is lost.**
6. **A credit from a row is visible:** the record lists the row in `declared_facts`, and the report has
   `declared_fact_table`.
7. **No request byte, Finding ID or Use ID changes.** `TestArchitectureBaseline` passes with its golden file
   unchanged.
8. **No existing test, fixture or expectation is edited,** except those that [D-9](#d-9--existing-tests) names.
9. **A row holds data.** No condition, no pattern, no word of the PHP reader.

## 3. Scope and review shape

**Review shape:** two pull requests, split by review concern
([the plan](implementation-plan.md#08-is-two-pull-requests)). Each is built, checked and reviewed alone on
what is below it. 08b starts after the review passes of 08a.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 08a | `scan-declared-facts-08a-php-first-consumer` | `scan-declared-facts-03-saved-fields` | 24 | 03 reviewed, with 09, 07, 01 and 02 below it | A record differs from the base only by its entries, or it is R-2, R-3 or A-1 | Six builtins credit as checked rows. A record names its row, and a scan that asked the table says so |
| 08b | `scan-declared-facts-08-php-builtin-rows` | `scan-declared-facts-08a-php-first-consumer` | 18 | 08a reviewed | The check script for 27 rows. A record differs from 08a only by its entries, or it is R-1 or A-2 | 33 builtins credit as checked rows |

The estimates are the plan's. Both are below `warn_files_per_pr`.

**Which part is whose.**

| Part of this page | 08a | 08b |
| --- | --- | --- |
| D-1, the types | | All |
| D-2, `declaredCall` | All of it, used for `encodes`. The own reading of step 6 for `strip_tags` | The own reading of step 6 for the hashes |
| D-3, the arms | The six arms of `encodes` | The 23 arms of `independent`, and the fallback for `carries` |
| D-4, the contexts; D-5, the references | All | |
| D-6, the other consumers | | All |
| D-7, the classes | R-2, R-3, K-1 and A-1 for the six names, K-3 | R-1, K-1 for the 27 names, K-2, A-2 |
| D-8, the check script | | All |
| D-9, existing tests | The two baseline lines; `expected.json` | The count table; `expected.json` |
| D-10 summary, D-11 conformance, D-12 comparison | All | Nothing: their tests take the new rows by themselves |
| D-13, the list | The six names | The 27 names and the names that stay |
| The rows | It reads the six of 01 | The 27 |

Until 08b lands, the 27 names keep what 07 left: their arms ask the proof of 07, and the fallback asks
`PHPBuiltinContentEffect`.

**Start gates,** each with [the plan's state](implementation-plan.md#the-state-after-the-pivot).

- **08a:** decision 1 (a row may credit); decision 12, with 02 landed; decisions 6 and 17 (the two test lines,
  no pin); decision 22 (the selectors); decision 31 (the sample case); decision 38 (the contexts of 01's rows);
  decision 39 (a row of the language has no version); decision 44 (the entries stay listed); and the owner's
  word on the classes of [D-7](#d-7--the-changes-that-the-owner-accepts) that are 08a's.
- **08b:** the same, and decision 25 (the count table), and the owner's word on R-1, K-2 and A-2.
- Decision 23 is not needed: a named or unpacked argument loses nothing.

In the table below, the last column says which pull request touches the path.

| Path | | Reason | Slice |
| --- | --- | --- | --- |
| `scan/internal/analysispacks/declared_facts.go` (new in 01) | Modified | `FactIndependent`, `FactCarries`, `ResultClass` with four classes, `Class`, and their validation | 08b |
| `scan/internal/analysispacks/declared_facts_php_builtins.go` (new in 01) | Modified | 27 rows beside the six of 01 | 08b |
| A small new file in `scan/internal/analysispacks` | New | The constant of the summary's `version` ([D-10](#d-10--the-summary-of-a-run)) | 08a |
| `scan/internal/analysispacks/declared_facts_test.go` (new in 01) | Modified | New cases of `TestDeclaredFactsValid`; the count ([D-9](#d-9--existing-tests)) | 08b |
| `scan/internal/analysispacks/testdata/declared-facts.json` | Generated fixture | The export | 08b |
| `docs/scan/declared-facts.md` | Generated | Written by `go test ./scan/internal/analysispacks -run TestDeclaredFactsDocCurrent -update`, checked by the same test | 08b |
| `scan/internal/analysispacks/php_effects.go` | Modified | Four names leave `PHPBuiltinContentEffect` | 08b |
| `scan/internal/analysispacks/factstest/` | New | The generator of three programs for a function of the language ([D-11](#d-11--the-conformance-programs)) | 08a |
| `tools/factcheck/php.php` (new in 01) | Modified | The properties of `independent` and `carries` | 08b |
| `scan/internal/langphp/builtin_origin.go` (new in 07) | Modified | The function of 07 fills the reference | 08a |
| `scan/internal/langphp/declared_call.go`, `declared_call_test.go` | New | The one place that applies a fact to a call | 08a, 08b |
| `scan/internal/langphp/calls.go`, `values.go`, `flow.go`, `xss.go`, `command.go`, `sql.go` | Modified | The arms; the references on a path and where paths merge; the record; the contexts; the read of a stored value | 08a; `calls.go` also 08b |
| `scan/internal/langphp/sql_facts.go` | Modified | `operandValue` | 08b |
| `scan/internal/langphp/declared_facts_conformance_test.go` | New | `TestDeclaredFactsConformance` | 08a |
| `scan/internal/pipeline/pipeline.go`, and its test | Modified | The summary of the assembled report | 08a |
| `scan/cli/architecture_baseline_test.go` | **Modified, existing test** | Two lines ([D-9](#d-9--existing-tests)) | 08a |
| `scan/cli/compare_declared_facts_test.go` | New | `TestCompareDeclaredFacts` and `TestCompareDeclaredFactsLines` ([D-12](#d-12--the-comparison-of-records)) | 08a |
| `scan/testdata/declared-fact-samples/` (new in 09), the PHP case | Modified | `expected.json` gets the entries and the repairs ([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)) | 08a, 08b |
| `.zazz/standards/declared-facts.md` (new in 02) | Modified | `independent` and `carries` are marked as built, and the PHP reader as the first consumer | 08a: the first consumer. 08b: the two kinds |
| `.zazz/standards/declared-facts-known-exceptions.md` (new in 02) | Modified | The entries of the 33 names change as [D-13](#d-13--the-list-of-known-exceptions) says | 08a, 08b |
| `.zazz/standards/analyzers.md` | Modified | The paragraph "what Protected needs" of the [proposed wording](../../../proposals/unread-code-facts-implementation.md#zazzstandardsanalyzersmd): a crediting fact counts only when the record names the row | 08a |
| `docs/scan/README.md` | Modified | The link to the generated page | 08a |
| `docs/scan/analysis/` pages for XSS and command injection | Modified | One sentence each: which calls are credited through a row | 08a |
| The evaluation page of 09 under `.zazz/evaluation/` | Modified | The checkpoint tables "after 08a" and "after 08b" | 08a, 08b |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State | 08a, 08b |

The diff of each pull request touches its paths and nothing else.

**Out of scope**

- The kind `encodes` and its six rows. They are 01's. 08 changes none of them.
- The package step and the version step of the lookup, a collector of misses, `FactMissDetail`, `Module`,
  `Bound`, a lock file. `misses` stays empty: a row of the language cannot miss for a package.
- A judged scan. The lead runs the judged checkpoint after 08, and only the evaluator reads an answer key.
- A row for any name of [the names that stay](#the-names-that-stay). `array_search` keeps its wrong credit: that
  is the rest of #861.
- `FactSlot` by name, by option or for a receiver. `ClassRandom`. Any other kind.
- `phpTextFunctions` in `twig_given.go`, which means something that no kind means.
- The place of built PHP output ([#792](https://github.com/zazzcode/zazzles/issues/792)).
- A row for a builtin that has no arm today. A new credit needs its own list of records.
- The flags of `htmlspecialchars` in an attribute. The reader keeps what it does today.

## 4. Decisions

### The seam with 01 and 03

This contract builds on these names. If one differs at the base of 08, the builder uses the merged name and
records it. If a meaning differs, the builder stops.

| From | Name | What 08 relies on |
| --- | --- | --- |
| 01 | `analysispacks.FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss)` | Three results. Steps 1 and 2 of [S2](implementation-plan.md#s2--the-lookup). On a miss the row and the origin are empty. The reasons are `no_row` and `no_proof` |
| 01 | In `scan/internal/analysis/name_origin.go`: `NameRef` with `Group`, `Namespace`, `Symbol`, `Proof`; `NameOrigin` with `Ecosystem`, `Namespace`, `Symbol`, `Proof`; `GroupPHP`, `EcosystemPHP`, `NamespaceFunction`, `ProofLanguage` | The reference has no function about packages in the core |
| 01 | `DeclaredFact` with `Ecosystem`, `Namespace`, `Symbol`, `Kind`, `From`, `Free`, `Contexts`, `Source`, `Check`, `Limit` and `ID`; `FactSlot` with `Arg(position int)` and `Position() int`; `FactKind` with `FactEncodes`; `FactCheck`, `CheckRun`; `FactMiss` with `MissNone`, `MissNoRow`, `MissNoProof`; `factsPHPBuiltins` | 08b adds one field and constants and changes none. An ID reads `php/function/htmlspecialchars/encodes` |
| 01 | `DeclaredFacts()`, `DeclaredFactsDigest()`, `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, the export and the page | |
| 01 | The six rows of `encodes`: `htmlspecialchars`, `htmlentities`, `urlencode`, `rawurlencode`, `escapeshellarg`, `strip_tags`, with the fields of [the rows](#the-rows) | The contexts of each row are those that 01's run showed |
| 03 | `analysis.DeclaredFactRef` with `ID`, `Kind`, `Origin`, `At`; `analysis.DeclaredFactTable` with `Version`, `SHA256`, `Rows`, `Misses`; the fields `DeclaredFacts` of `CandidateUse` and `DeclaredFactTable` of `AnalysisReport` | 03 leaves the writer and the constant of `version` to the first writer |
| 07 | `builtinFunction` on `phpFlow`, with its four answers | |

### D-1 — What is built of the types

*08b.*

Only what 27 rows use ([S1](implementation-plan.md#s1--the-types)): `FactIndependent` and `FactCarries` with
their saved words, the type `ResultClass`, the field `Class`, and `ClassNumber`, `ClassBoolean`, `ClassDigest`, `ClassLength`.
`TestDeclaredFactsValid` learns: a row of these kinds has `From`; `Class` is set on a row of `independent` and
on no other; `Contexts` is not set on these kinds. **Why:** a field without a row is unused code.

### D-2 — One place applies a fact

A **new** method in `declared_call.go`, here called `declaredCall(call, kind)`. It has three answers: **a
fact**, **as today**, and **no fact**. No other place of the reader does any of its steps for a builtin.

1. Ask `builtinFunction` of 07. Any answer but "PHP's own": **no fact.** This is no miss. The table was not
   asked, so nothing is counted, and the call takes the route that 07 gives it, which leaves a record.
2. Fill the reference: the group `php`, the namespace `function`, the name, the proof `language`. Ask
   `analysispacks.FactFor(ref, kind)`, and note that the table was asked
   ([D-10](#d-10--the-summary-of-a-run)). A miss: **no fact.** The reference always has the proof, so the only
   miss that a test of 08 expects is `no_row`.
3. Read the arguments from the `argument` nodes of the call. A comment is no argument and is skipped.
   Position 0 is the first `argument` node. `phpArgs` is not used for this: it counts a comment as an argument
   and gives the name node of a named argument.
4. **An argument with a name, or an unpacking with `...`: as today.** The reader cannot map such a call to
   the slots, and PHP runs the same builtin. The arm does what it does at the base of 08, and the record gets
   no entry.
5. Map the positions. Every position is in `From` or in `Free`, and every slot of `From` is present: **a
   fact**, with its `analysis.DeclaredFactRef`, whose `at` is the call, and with the value of each position,
   so that an arm never counts positions itself.
6. A position that the row does not name: the arm may have **its own reading of that one argument**
   ([D-7](#d-7--the-changes-that-the-owner-accepts) names the two arms that do: `strip_tags` in 08a, the hashes in 08b). Where that reading shows the
   builtin's meaning unchanged: **as today.** Otherwise: **no fact,** and a gap at the call that names the
   function and says that an argument is outside the checked form. The gap kind is new:
   `php_declared_fact_arguments`.

**Why one place:** the argument rule is the new condition of these kinds, and a second copy would drift.

**"As today" is a credit without a row.** It is the price of losing no right credit. The record has no entry,
so it does not claim a check that was not made. Each arm that can answer so stays on the list of known
exceptions with a note ([D-13](#d-13--the-list-of-known-exceptions)). A call with `binary: true` by name keeps
the wrong credit of today: that is a stated limit
([decision 44](implementation-plan.md#decisions-for-the-owner)), and the builder of 08b files an issue for it.

**After "no fact" the call is still PHP's own.** It takes the first route of
[07, D-3](07-php-builtin-proof.md#d-3--which-arms-ask): `unknown` with its dependencies and the gap
`php_call_unresolved`. It never reaches `helperFunction` or `uniqueFunction`.

### D-3 — The arm records, the row credits

For `encodes` and `independent`, the arm of `callValues` stays and asks `declaredCall` in place of the proof of
07. With a fact, it records what it records today: the same protection word, the same evidence kind, the same
gap for the flags of `htmlspecialchars`. It builds the value from the same arguments as today, taken by
position from `declaredCall`. With the answer "as today" it does the same and adds no reference. With "no
fact" the arm does not apply.

For `carries`, there is no arm. The part of `callValues` after the helper lookups asks `declaredCall` with
`FactCarries` before it asks `PHPBuiltinContentEffect`. A call that is PHP's own comes there directly
([07, D-3](07-php-builtin-proof.md#d-3--which-arms-ask)), so a function `Other\base64_decode` of the project
never comes before the row. With a fact it does what the code does today: `phpContentValue` over **all**
arguments of the call.

**`From` and `Free` decide whether the fact applies. They drop no dependency in 08.** Today the fallback keeps
the paths of every argument: `json_decode('1', $_GET['a'])` gives a record with `unknown`. By the meaning of
the kind the path of a `Free` argument could go, and that record with it. A change keeps every record, so the
paths stay, and [criterion 9](#6-acceptance-criteria) holds them. Which paths a result keeps is a part of the
recording, like the saved word. The fallback asks `phpBuiltinEffectName` for these four names today, which refuses
any file with a `use function`. The proof of 07 does not. So in such a file a call can lose the gap
`php_call_unresolved`, while its protection stays `unknown` (class A-2).

**Why.** A row cannot say which word the PHP reader saves. `htmlspecialchars` and `strip_tags` have the same
`Contexts` and are saved as `encoded` and `sanitized`. `intval` and `crc32` have the same `Class` and are saved
as `numeric` and `non_content`. A rule from the fields alone would change saved words, and with `crc32` it
would move records toward Protected. Neither is a class of D-7.

**What this costs, said plainly.** The 29 names of `encodes` and `independent` still stand in the `switch`, as the selector
of how the reader records them. The credit no longer comes from there. A new PHP encoder still needs an arm.
This is [decision 22](implementation-plan.md#decisions-for-the-owner).

**The drift that is left** is an arm whose word does not fit its row. A missing row and a missing arm both
fail closed. One test holds the two sides together ([criterion 11](#6-acceptance-criteria)).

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
the path exactly as its protection does. `declaredCall` adds the reference to every path of the result. Where
a record is made from paths, the references of its paths are written to `DeclaredFacts` of the record, each
row once, sorted by its ID ([S5](implementation-plan.md#s5--the-saved-fields)).

Two places need care, and each has a test ([criterion 6](#6-acceptance-criteria)).

- **Where two paths become one.** `phpMergeDeps` in `values.go` keeps one of two paths with the same source and
  protection. The kept path gets the references of both. The key of the merge does not hold the references.
- **Where a stored value is read.** `linkStorage` in `sql.go` builds the paths of the read record from the paths
  of the writer, after the flow has ended. The references of the writer's paths go to the read record.

**Why on the path:** the record that gains is the record at the place of use, which can be far from the call.
The path already carries what the call did to it. **The bound:** a path holds at most one reference for each
row. **Not verified:** that `addUseAt`, the four other places that append to `report.Uses` and `linkStorage` are
all the places that make or change a record from paths. The builder lists them in the pull request.

### D-6 — The other consumers of the same names

| Consumer | What it means today | In 08 |
| --- | --- | --- |
| `operandValue` in `sql_facts.go` | `intval` gives a number, `md5` and `sha1` give a hash, each with one argument, bound by `nativeCall` | The three calls also need a fact from `declaredCall` with `FactIndependent`. `nativeCall` stays as a further condition: its claim is stated as literally true. The words `number` and `hash` stay with the name, for the reason of D-3. `mysqli_real_escape_string` has no row and stays as it is |
| `phpPlainCalls` in `sql_facts.go` | "The call writes no variable and runs no code of the program." 10 names | **It stays, whole.** No kind says that. `trim`, `stripslashes`, `is_object` and `trigger_error` are in it and have no row. Its three names with a row credit only in `operandValue` |
| `phpWitnessBuiltin` in `summary_witness.go` | "The witness of a helper may hold this call, with this many arguments." The value comes from `callValues` | **It stays, whole.** No kind says that. A name with a row is read through the lookup because `phpWitnessValue` calls `callValues`, which asks `declaredCall`. A test shows it ([criterion 9](#6-acceptance-criteria)) |
| `PHPBuiltinContentEffect` | The content effect of six names | `json_decode`, `base64_decode`, `base64_encode` and `addslashes` leave it. `array_shift` and `strrpos` stay |

### D-7 — The changes that the owner accepts

Every record that differs from the base is in one of these classes. The pull request lists each record with its
class, and each goes into the checkpoint table of its pull request, "after 08a" or "after 08b", of 09. A record that differs and is in none stops
the work.

**Withdrawals. Each is a repair.** R-2 and R-3 are 08a's. R-1 is 08b's.

| # | Call | Today | After 08 | Why it is right | Issue | Test |
| ---: | --- | --- | --- | --- | --- | --- |
| R-1 | `md5`, `sha1`, `hash` or `hash_hmac` whose argument for raw output is `true`, or is anything that the reader cannot read as the literal `false` | `non_content` | No fact: `unknown`, with the gap of D-2 | The result is raw bytes, or may be | Row 3 of #861 | `TestPHPDeclaredCallRepairs` |
| R-2 | `strip_tags` whose second argument is anything but literally empty | `sanitized` | No fact: `unknown`, with the gap | The named tags stay with all their attributes | Row 3 of #860 | The same |
| R-3 | `strip_tags` with one argument, used in `html_attribute` | `sanitized` | `unknown` | The quotes stay | Row 5 of #860, only where the reader records `html_attribute`. With #792 open, the program of the issue is still recorded as `html_text` | The same |

**Kept as today, without an entry.** No record of these moves. K-1 holds in each pull request for the names
that it moves. K-3 is 08a's, K-2 is 08b's.

| # | Call | Why it is kept | Test |
| ---: | --- | --- | --- |
| K-1 | Any of the 33 builtins with an argument by name or with `...` | The reader cannot map the call, and PHP runs the same builtin | `TestPHPDeclaredCallKeptAsToday` |
| K-2 | A hash whose argument for raw output is the literal `false` | The result is hexadecimal. The arm reads that one literal. #861 expects this form to keep its credit | The same |
| K-3 | `strip_tags` whose second argument is a literal `null`, an empty string literal or an empty array literal | No tag is allowed. The arm reads that the literal is empty | The same |

K-2 and K-3 are one property each of one argument, read by the arm that has the argument. They are not a list
that grows: any other form of that argument is R-1 or R-2.

**Corrections that add.** A-1 is 08a's, for the six names, and 08b's for its 27. A-2 is 08b's.

| # | Call | Today | After 08 | Direction | Test |
| ---: | --- | --- | --- | --- | --- |
| A-1 | A comment before the first argument: `htmlspecialchars(/* x */ $q)` | No record. `phpArgs` takes the comment for argument 0 | The record of `htmlspecialchars($q)` | A record appears, with the credit of the row | `TestPHPDeclaredCallCredits` |
| A-2 | A row of `carries` in a file with an unrelated `use function` | `unknown`, with the gap `php_call_unresolved`: `phpBuiltinEffectName` refuses the file | `unknown`, without that gap | A gap leaves. The protection stays `unknown` | `TestPHPDeclaredCallCarries` |

**What also stays as it is,** and has a test: a comment after an argument (`md5($q /* x */)`); request data in
a `Free` argument, which keeps its record; `htmlspecialchars(string: $q)`, which gives no record today and is
not this deliverable's.

08a says **"Part of #860"**, and 08b says **"Part of #861"**. `array_search` (row 5 of #861) is not repaired.

### D-8 — The check script

*08b.* 01 built `tools/factcheck/php.php`, with the property of `encodes`. 08b adds
the properties of `independent` and `carries`
([the tests](../../../proposals/unread-code-facts-implementation.md#the-tests)): the result has only the
characters of its class; a marker in an argument that is not in `From` never appears in the result. It runs each
row over generated inputs, with every value of the arguments in `Free`, and states the number of different
inputs. It checks by reflection that the function has no required parameter beyond the slots of the row. It
installs nothing. PHP 8.6.0 is on this computer.

**A check can change a row.** A row that its run refuses stops 08b: the set of credited records would change.

### D-9 — Existing tests

| Test or file | The change | Standing |
| --- | --- | --- |
| `scan/cli/architecture_baseline_test.go` | Two lines. `report.DeclaredFactTable` is set to nothing beside `report.SensitiveFields`, and `DeclaredFacts` of each use is cleared beside `SensitiveFieldEntries`. No expectation changes, and the golden file stays as it is | **08a. An existing test changes.** [Decision 6](implementation-plan.md#decisions-for-the-owner). Only 08a carries the [test change alert](../../../standards/pr-process.md#test-change-alert): 08b edits no existing test beyond the count table. Both lines can fail in 08a, if a PHP fixture calls one of the six names; the builder states which fixture. Each is taken out once ([criterion 17](#6-acceptance-criteria)) |
| The count table in `TestDeclaredFactsCount`, the export and the generated page | 27 more rows in two kinds | **08b.** [Decision 25](implementation-plan.md#decisions-for-the-owner) |
| `expected.json` of the PHP sample case of 09 | 08a: the entries of the six names, and any record of R-2 and R-3. 08b: the entries of the 27 names, and any record of R-1 | **Both.** That edit is the purpose of the file ([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)). The pull request states it |
| `TestPHPBuiltinContentEffects` and `TestPHPBuiltinContentEffectShadowing` in `effects_test.go`, and the tests of 07 | None. They must pass as they are | |
| Every other test | None is known ([S11](implementation-plan.md#s11--existing-tests)). The first step is to run them | A difference stops the work |

**[Decision 17](implementation-plan.md#decisions-for-the-owner):** no pin of the entries in
`TestArchitectureBaseline`. The entries are proven by the tests of this contract.

### D-10 — The summary of a run

03 defines `declared_fact_table` and leaves the writer. 08 is the first writer
([S4](implementation-plan.md#s4--a-miss-is-never-silent), [S5](implementation-plan.md#s5--the-saved-fields)).

- **The constant.** A **new** constant in `scan/internal/analysispacks`, in its own small file, with the value
  1, here called `DeclaredFactTableVersion`. Every reader writes the same number.
- **The reader.** The PHP reader keeps, in `phpSet`, that it asked the table at least once. "Asked" is a call
  of `FactFor`, whatever its answer. When it asked, it puts the summary into the report of its own runner:
  the constant, `DeclaredFactsDigest()` and the number of rows: 6 after 08a, 33 after 08b.
- **The pipeline.** `scan/internal/pipeline/pipeline.go` writes the summary of the assembled report after
  `parse.Assemble`, beside the summary of the sensitive-field list. It takes the summary of any runner report
  that has one. No runner asked: no summary. The code there names no reader and no language.
- **`misses` is absent.** No collector is built: a row of the language cannot miss for a package
  ([the core](implementation-plan.md#what-the-core-changes-in-the-contracts)).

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
| **Other** | The same call, and `use function Lib\conv as <name>;` | No entry, and `unknown` |

One **new** test, `TestDeclaredFactsConformance` in `langphp`, takes **every** row of the group `php` from
`analysispacks.DeclaredFacts()` and runs the three programs of each. A row of a namespace without a generator
fails with "build the binding first". The test hashes each project and asserts that the number of different
ones is three times the number of rows: 18 in 08a, and 99 after 08b. The number is computed, so 08b edits
no line of this test. The
helper imports no language package.

### D-12 — The comparison of records

The records of two builds must be compared with `declared_facts` left out, and `TestCompareApplications`
counts a record that gains an entry as gone. So 08 builds the part of
[04, D-10](04-twig-lock-proof.md#d-10--the-comparison-of-records) that the core needs.

- **`TestCompareDeclaredFacts`, in `scan/cli`,** skipped unless a folder is named. It scans every application
  of the folder without a model and writes one line for each record: the application, the record ID, the
  kind, the place, the protection, the context, the kinds of the gaps, the digest of the record after
  `DeclaredFacts` is cleared, and the IDs of the entries. With the file of an earlier run it prints each
  record that differs. It fails on a record that is gone, and on a record that is new and is not of class A-1.
- **`TestCompareDeclaredFactsLines`** always runs and tests the comparing function with hand-made records: two
  that differ only in `declared_facts` are equal; a changed protection is found; a gone record fails.
- Not built: the classes of the Twig trial, the list of misses and `TestTwigFactMisses`.

### D-13 — The list of known exceptions

| Entry of the list | After 08 |
| --- | --- |
| The arms of the 29 names of `encodes` (08a) and `independent` (08b) | The entry stays, with the note: "credits through a declared fact; without a row only for a call with a named or unpacked argument". The hash arm and the arm of `strip_tags` also name their one literal |
| The fallback of the four names of `carries` (08b) | The same note |
| The names that stay (08b) | Their reason, and "origin proven by `builtinFunction`" where 07 bound them |

**Why they stay:** with the owner's rule that no right credit is lost, each arm keeps one way to credit
without a row, and the standard says that such a place is listed
([decision 44](implementation-plan.md#decisions-for-the-owner)). The entries leave when a slot by name is built.

### The rows

All are of the ecosystem `php`, namespace `function`, with the proof `language` and no version. `Source` is the
page of the function in the PHP manual. `Check` is a run on PHP 8.6.0 with the date of the builder's run.
`From` has the arguments that the fact is about, and `Free` those that the run showed cannot change it. Neither
drops a path in 08 ([D-3](#d-3--the-arm-records-the-row-credits)). The builder's run decides each row.

**The 27 rows of 08b.**

| Kind | Symbols | `From` | `Free` | Further field |
| --- | --- | --- | --- | --- |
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

The count: 23 of `independent` and 4 of `carries`.

**The six rows of 01 that 08a reads,** as this contract needs them. 01 owns them
([decision 38](implementation-plan.md#decisions-for-the-owner)).

| Symbols | `From` | `Free` | `Contexts` that the reader relies on |
| --- | --- | --- | --- |
| `htmlspecialchars`, `htmlentities` | 0 | 1, 2, 3 | `html_text` |
| `urlencode`, `rawurlencode` | 0 | | `html_text`, `html_attribute`, `unquoted_attribute`, `url`: the contexts of today |
| `escapeshellarg` | 0 | | `analysis.CommandSlotShell` |
| `strip_tags` | 0 | | `html_text` |

If a merged row of 01 has fewer contexts than this table, a credit of today would be lost. The builder stops.

After 08b the group `php` has 6, 23 and 4: **33 rows.** A row has no version: it was checked on PHP 8.6.0 and
applies to a project on any PHP ([decision 39](implementation-plan.md#decisions-for-the-owner)).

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
4. **The simplest version?** 07 and 01 alone: the names stay bound, the table has no reader, and the three
   wrong credits stay.
   The version here keeps the arms and adds one function.
5. **How does it fail, and who sees it?** A wrong row is refused by the script before the merge, and after it
   every record that it touched names it. A call outside the checked form shows a gap. A reader place that
   forgets the references fails a named test. Growth shows in `TestDeclaredFactsCount`.

### Language-specific conditionals in shared code

This deliverable adds no branch on a language. It adds fields to the shared row type that only PHP rows set on
the day it lands.

| What | Where | Justification |
| --- | --- | --- |
| The kinds `independent` and `carries`, with `Class` | `analysispacks`, the row type | The meaning names no language. The design has checked candidate rows of each kind for JavaScript and Python (`Number`, `decodeURIComponent`, `len`), which the deferred deliverables 11 and 17 would add. Until then only PHP rows set them. Exit: the first row of another group. 01 records the same for `encodes` |
| The summary in `pipeline.go` | Shared code | It takes the summary of any runner report. It names no reader and no language |

## 5. Agent implementation rules

- Work only in the assigned checkout and on the branch of your pull request. 08a and 08b are two sessions.
  The builder of 08b changes nothing that 08a owns, except to add its names where this page says so. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- No paid model call, no download, no install. The script uses the `php` that is on the machine.
- A subagent gets an explicit model, and its description starts with the model. The report lists each one.
- Record phases, deviations and evidence in the run log.

**Halt and ask the lead when**

- a record differs from the base and is in no class of [D-7](#d-7--the-changes-that-the-owner-accepts), or a
  record or a dependency is lost;
- a credit is withdrawn that is right against the source. That breaks the owner's rule, whatever its class;
- in 08a, a merged row of 01 lacks a context of [the rows](#the-rows); in 08b, the run refuses a row;
- a name or a meaning of [the seam](#the-seam-with-01-and-03) differs at the base;
- `TestArchitectureBaseline` needs a changed golden file, or an existing expectation differs beyond D-9;
- a row seems to need a condition on the value of an argument;
- the lookup or a saved field needs a change;
- a third review pass finds one more form of the same problem.

## 6. Acceptance criteria

Tests write their projects inline with `phpFixture` and read them with `phpAnalyze`. Tests of the reader are
in `declared_call_test.go` unless a name is given.

Each criterion is marked with its pull request. One marked with both is proven twice: in 08a for the six names
of `encodes` and what 08a builds, in 08b for the 27 names. Where the two differ, the criterion says so. "The
base" is the branch below the pull request: for 08b that is 08a.

1. *[08b]* **The rows are valid and counted.** `TestDeclaredFactsValid` passes with 27 more rows and refuses, as new
   cases: a row of `independent` without `Class`; `Class` on a row of `carries`; `Contexts` on a row of
   `independent`. `TestDeclaredFactsCount` holds 6, 23 and 4 for the group `php`.
2. *[08b]* **The page and the export are current.** `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent`.
3. *[08b]* **Each row is checked.** `tools/factcheck/php.php` passes for all 33 on PHP 8.6.0. Its output, with the version and the
   number of different inputs for each row, is in the pull request. Each of the 27 has the date of that run.
4. *[08b]* **The examples that must fail do.** The script, given `md5` with `Free: 1`, `array_search` as `independent`
   and `number_format` as `carries` of argument 0, refuses each. A test of the script, or three recorded runs.
5. *[08a, 08b]* **A credited call names its row.** For one symbol of each line of both tables of [the rows](#the-rows), the
   record at the place of use has the same protection as at the base and one entry in `declared_facts`, with
   the ID of the row, the kind, the proof `language` and `at` on the call. `htmlspecialchars(/* x */ $q)` gives
   the record of `htmlspecialchars($q)` (A-1). `TestPHPDeclaredCallCredits`.
6. *[08a]* **Every family writes the entry.** An XSS record, a command record, a path record and an SQL record that
   each rest on a row carry the entry. So does the record at the read of a stored value:
   `htmlspecialchars($_POST['n'])` in an INSERT, then SELECT and `echo`. And
   `$c ? htmlspecialchars($q) : htmlentities($q)` before `echo` gives one record with both entries.
   `TestPHPDeclaredCallFamilies`.
7. *[08a, 08b]* **The three repairs.** 08a proves R-2 and R-3, and in 08a every call of a hash is as at the
   base. 08b proves R-1. `md5($q, true)`, `md5($q, $flag)`, `hash('sha256', $q, true)` and
   `hash_hmac('sha256', $q, 'k', true)` before `echo` (R-1); `strip_tags($q, '<a>')` and
   `strip_tags($q, $tags)` before `echo` (R-2): each is `unknown`, has no entry, has the gap
   `php_declared_fact_arguments`, and keeps its record and its dependencies. `strip_tags($q)` in a record whose
   context is `html_attribute` is `unknown` without that gap (R-3). The controls `md5($q)`, `strip_tags($q)` in
   `html_text` and `htmlspecialchars($q)` in `html_attribute` are as at the base. `TestPHPDeclaredCallRepairs`.
8. *[08a, 08b]* **No right credit is lost.** 08a proves the cases of `htmlspecialchars` and `strip_tags`, 08b
   those of the hashes. Each of these has the protection that it has at the base, and no entry:
   `htmlspecialchars($q, double_encode: false)`, `htmlspecialchars(...$a)`, `md5(string: $q)` (K-1);
   `md5($q, false)`, `hash('sha256', $q, false)` (K-2); `strip_tags($q, null)`, `strip_tags($q, '')`,
   `strip_tags($q, [])` (K-3). `md5($q /* x */)` and `strip_tags($q /* x */)` are as at the base, with the
   entry. `TestPHPDeclaredCallKeptAsToday`.
9. *[08b]* **The content effect.** For the four names of `carries`, the record has the dependencies of today, the
   protection `unknown`, no gap `php_call_unresolved`, and the entry. An encoder before the call does not
   survive: `base64_decode(htmlspecialchars($q))` is `unknown`. `json_decode('1', $_GET['a'])` and
   `base64_decode('eA==', $_GET['a'])` keep their record with `unknown`, and `json_decode(/* c */ $q, true)`
   keeps the dependency of `$q`. With a function `Other\base64_decode` in another file, `base64_decode($q)` in
   `App` has the entry and takes nothing from that body, and `md5($q, true)` with a function `Other\md5` gives
   `unknown` and takes nothing from that body. `TestPHPBuiltinContentEffects` passes unchanged.
   `PHPBuiltinContentEffect` knows `array_shift` and `strrpos` and no other name. `TestPHPDeclaredCallCarries`.
10. *[08b]* **The other consumers.** An SQL operand built with `intval`, `md5` or `sha1` states the same operand fact
    as at the base. The same call with a function of the project of that name states none, as at the base. A
    helper whose witness holds `htmlspecialchars` gives the caller's record the entry.
    `TestPHPDeclaredCallConsumers`, and the tests of `sql_facts_test.go` and `summary_witness_test.go` unchanged.
11. *[08a, 08b]* **The arms and the rows agree.** For every row of `encodes`, and from 08b of `independent`, of
    the group `php`, a
    generated call of that symbol is credited through an arm. Every name that an arm credits through
    `declaredCall` has a row of that kind. The word `numeric` appears only for a row of `ClassNumber`.
    `TestPHPDeclaredCallArmsMatchRows`, which reads `analysispacks.DeclaredFacts()`.
12. *[08a, 08b]* **Conformance.** `TestDeclaredFactsConformance` runs the three programs of D-11 for each of the 33 rows,
    with the expectations of that table: 6 rows and 18 different projects in 08a, 33 and 99 in 08b.
13. *[08a, 08b]* **The summary.** A scan of a PHP project that calls one of the 33 builtins has `declared_fact_table` with
    the constant, the digest of this build and the number of rows (6 in 08a, 33 in 08b), and no `misses`. In 08a
    the project calls one of the six names; a project that calls only `md5` has no summary there. A scan of a project in which no reader
    asked the table has no summary. A saved report of each passes the saved reader of 03. A test in
    `scan/internal/pipeline`, and one in `langphp`.
14. *[08a, 08b]* **The baseline.** `TestArchitectureBaseline` passes with `scan/cli/testdata/architecture-baseline.json`
    unchanged. In 08a, with either of the two lines of D-9 taken out, it fails for a PHP fixture. 08b runs it
    again and edits nothing.
15. *[08a, 08b]* **Nothing else moves, on fixtures and samples.** `go test ./scan/... -count=1` passes with no edited
    expectation except those of D-9. `TestCompareDeclaredFacts`, base against head, on every PHP fixture and on
    the eight samples of 09, lists each record that differs, with a class of D-7 that belongs to that pull request. None is lost, and none
    loses a dependency. Each record goes into the checkpoint table "after 08a" or "after 08b" of the evaluation page of 09:
    the sample, the place, the family, the protection before and after, the row or the reason.
    `TestCompareDeclaredFactsLines` passes.
16. *[08a, 08b]* **The sample case.** `TestDeclaredFactSamples` passes with the changed `expected.json` of the PHP case of
    09. Its diff has the entries of that pull request's names, and any record of its repairs, and nothing else. If
    the case has no `strip_tags` (08a) or no call of a hash (08b), that builder adds one case that has, within the limits of S12 and from a sample
    that [decision 31](implementation-plan.md#decisions-for-the-owner) allows.
17. *[08a, 08b]* **Each condition is needed.** 08a: all but the literal `false` and `operandValue`, which are
    08b's. Taken out once each, with a named test that fails: the proof in
    `declaredCall`; "every position is in `From` or `Free`"; "every slot of `From` is present"; the answer "as
    today" for a named argument; the reading of the literal `false`; the reading of the literally empty
    argument; the contexts of the row at the place of use; the reference on the path; the union of the
    references in `phpMergeDeps`; the references in `linkStorage`; the write to the record; the fact in
    `operandValue`; "asked" before the summary; each of the two lines of D-9. The list is in the pull request.
18. *[08a, 08b]* **The documents.** The entries of the list read as D-13 says. In 08a the standard names the PHP reader as the first consumer, `analyzers.md` has the paragraph on what
    Protected needs, and `docs/scan/README.md` links the generated page. In 08b the standard marks
    `independent` and `carries` as built. `go run ./tools/mdlint` and `go test ./tools/docguard` pass.

## 7. Test strategy

- **Rows:** the tests of 01, with new refusing cases only for the new fields (criterion 1).
- **Truth of a row:** the script, not `go test` (criteria 3 and 4).
- **The reader:** one table by row line (criterion 5), one by family (6), one of the repairs with their
  controls (7), one of the kept credits (8), one for `carries` (9), one of consumers (10), one that ties arms
  to rows (11). The conformance test covers "defined by the project" and "another origin" for all 33, so those
  are not written again by hand.
- **The writer:** the summary (13) and the baseline (14).
- **No change elsewhere:** the comparison (15) and the sample case (16).
- **Not tested:** each of 33 symbols in each family. One symbol of each row line shows the wiring.
- **No name of a sample** in a row, in runtime code or in a generated program. The sample case keeps the names
  of its sample: that is what S12 allows.

Commands:

```sh
go test ./scan/internal/analysispacks/... -count=1
go test ./scan/internal/langphp ./scan/internal/pipeline -count=1
go test ./scan/cli -run 'TestArchitectureBaseline|TestDeclaredFactSamples|TestCompareDeclaredFactsLines' -count=1
go test ./scan/... ./agent/... -count=1
gofmt -l scan tools && go vet ./scan/... ./tools/...
go run ./tools/mdlint -all .zazz docs/scan && go test ./tools/docguard
```

The script, in 08b: `php tools/factcheck/php.php --export scan/internal/analysispacks/testdata/declared-facts.json`. The folder of the samples for
`TestCompareDeclaredFacts` is the one that 09 names.

## 8. Execution sequence

**08a**

1. **Run first.** All tests at the base. Check [the seam](#the-seam-with-01-and-03). Write
   `TestCompareDeclaredFacts` and its line test, and save the lines of the PHP fixtures and of the samples.
2. **The failing tests.** R-2, R-3 and the kept credits of `htmlspecialchars` and `strip_tags` (criteria 7, 8).
3. **`declaredCall`,** then the six arms of `encodes` with the contexts. Run the package tests after each.
4. **The references** on the path and in the record (criteria 5 and 6).
5. **The writer:** the summary and its constant, then the two baseline lines (criteria 13 and 14).
6. **`factstest` and conformance** (criteria 11 and 12).
7. **Compare** (criteria 15 and 16). Stop on any halt condition.
8. **Mutations,** the list, the standards, the guides, the checkpoint table, the draft with its alert.

**08b,** after the review passes of 08a

1. **Run first.** All tests at the base, which is 08a. Save the comparison lines.
2. **The script and the rows.** Extend the script, run it for each of the 27 candidate rows, then write the
   kinds and the rows with the date of the run. Criteria 1 to 4.
3. **The failing tests.** R-1 and K-2 (criteria 7 and 8).
4. **`carries`** at the fallback, then the arms of `independent`, with the reading of the literal `false`.
5. **The consumers** (criterion 10). Conformance and the agreement of arms and rows now cover 33 rows.
6. **Compare** (criteria 15 and 16). Stop on any halt condition.
7. **Mutations,** the list, the standard, the checkpoint table, the draft. Tell the lead that the tip is ready
   for the judged checkpoint.

## 9. Definition of done

For each pull request:

- [ ] Its criteria pass, each with its named test or evidence.
- [ ] The comparison lists each record that differs by class of D-7, its checkpoint table is filled, and the
      owner has accepted the list.
- [ ] No withdrawn credit is right against the source.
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
- [ ] The issue for a named `binary: true` is filed.
- [ ] The lead has been told that the tip is ready for the judged checkpoint.

## 10. Open questions

All are for the owner, and all are decisions of the [plan](implementation-plan.md#decisions-for-the-owner).

1. **Decision 22:** the 29 selectors stay in the reader (D-3).
2. **Decisions 6, 17 and 25:** the two baseline lines with their alert in 08a, no pin, the count table in 08b.
3. **Decision 39:** a row of the language applies at any PHP version.
4. **Decision 44:** a named `binary: true` keeps the wrong credit of today, and the entries of the 33 names
   stay on the list with a note (D-2, D-13).
5. **The classes of [D-7](#d-7--the-changes-that-the-owner-accepts),** which no decision of the plan names as a
   whole: three repairs withdraw, two corrections add, and three forms are kept as today without an entry.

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

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-08a-php-first-consumer, created by
the lead from scan-declared-facts-03-saved-fields, with 09, 07, 01 and 02 below it. Verify with pwd,
git branch --show-current and git status before any edit. Use no other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind
   this change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/08-php-builtin-rows.md, end to end. It is the
   contract. Section 3 says which parts are 08a.
3. In the same directory: "The core, to build now" of implementation-plan.md, the contracts 01, 02, 03, 07
   and 09 for the names that you build on, and D-6, D-7 and D-10 of 04, which is deferred.
4. Issue #860 (gh issue view 860).
5. The code of the table "Code to trace".

Do: check the seam first. Build declaredCall with its three answers (D-2), let the six arms of encodes ask it
(D-3), apply the contexts (D-4), carry the references to the record (D-5), write the summary and its constant
(D-10), build factstest and the conformance test (D-11), the comparison (D-12) and the two test lines (D-9).
Prove every criterion marked 08a. Follow the sequence of section 8 for 08a.

The owner's rule: no right credit is lost. In 08a only R-2 and R-3 of D-7 withdraw a credit.

Do not: add a row or a kind; change a row of 01; touch the arms of the 27 names of 08b, operandValue or
PHPBuiltinContentEffect; put a condition or a reader's word into a row; add a map of names to the reader;
build a collector of misses, a package step or a lock-file reader; change the lookup, a saved field or the
golden file; edit an existing test beyond the two lines; open an answer key of a sample; run a scan with a
decision model; make a download or an install.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against scan-declared-facts-03-saved-fields that starts
with the test change alert, with the comparison (each record that differs and its class of D-7), the
mutation list and the commands with their results. Do not merge.
```

**08b**

```text
You implement pull request 08b of the initiative "Declared facts" in Zazzles (Code Scan, two kinds of
declared facts and 27 rows for builtins of PHP). You are an Opus agent. You have not read the proposal.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-08-php-builtin-rows, created by the
lead from scan-declared-facts-08a-php-first-consumer after its review. Verify with pwd,
git branch --show-current and git status before any edit. Use no other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind
   this change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/08-php-builtin-rows.md, end to end. It is the
   contract. Section 3 says which parts are 08b.
3. In the same directory: "The core, to build now" of implementation-plan.md, and the contracts 01 and 07.
4. Issue #861 (gh issue view 861).
5. The code of 08a on your base: declared_call.go and its tests, factstest, the conformance test.

Do: extend tools/factcheck/php.php and run it for each candidate row before you write the row. Build the
kinds independent and carries (D-1), the 27 rows, the arms of independent and the fallback for carries (D-3),
the reading of the literal false in the hash arm (D-2, D-7), and the consumers (D-6). Prove every criterion
marked 08b. Follow the sequence of section 8 for 08b.

The owner's rule: no right credit is lost. In 08b only R-1 of D-7 withdraws a credit.

Do not: change declaredCall beyond what the 27 names need; change a row of 01, the summary, the comparison,
the conformance test or the baseline lines; give a row to a name of "the names that stay"; repair
array_search; edit an existing test beyond the count table; open an answer key of a sample; run a scan with a
decision model (the lead runs the judged checkpoint); make a download or an install.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and
list every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against scan-declared-facts-08a-php-first-consumer,
with the output of the script, the row counts, the comparison (each record that differs and its class of
D-7), the mutation list and the commands with their results. Do not merge.
```

## 13. Implementation and review change log

No changes recorded.
