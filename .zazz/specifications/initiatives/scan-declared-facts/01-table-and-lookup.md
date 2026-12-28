# Declared facts 01 — The table and the lookup

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-01-table`
**Initiative:** [Declared facts](index.md), the third deliverable of [the core](implementation-plan.md#the-existing-contracts)
**Milestone:** none assigned
**Deliverable:** the row type, the kind `encodes`, the lookup `FactFor` for a row of the language, six checked rows of
PHP, the row tests, the generated page, the JSON export and the check script for PHP
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree: 09, 07, 01, 02, 03, 08. One branch, one pull request
**Base of the pull request:** `scan-declared-facts-07-php-builtin-proof`
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Rewritten for the core on 2026-12-28
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "01" · **Tracking:** the run log only
**Implementation:** one lead (Opus); [section 5](#5-agent-implementation-rules) says what it may delegate
**Review:** Fable, because every later deliverable rests on the lookup
([specifications to write](implementation-plan.md#specifications-to-write))

[Status: superseded](#status-superseded) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [types](#d-1--what-01-builds-of-the-types) · [lookup](#d-2--the-lookup) ·
[rows](#d-3--the-six-rows) · [validity](#d-4--what-a-row-may-not-hold) ·
[export](#d-5--the-export-the-digest-and-the-page) · [check script](#d-6--the-check-script) ·
[seam](#the-seam-what-02-03-07-and-08-rely-on) · [deferred design](#deferred-design) ·
[conditionals](#language-specific-conditionals) · [five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout at `fb85dfe7b`. *New*: a name that this deliverable
creates; none exists in `scan/`, `agent/`, `internal/`, `cmd/` or `tools/` today (searched with `rg`). *Not verified*:
said by the proposal and not checked for this contract.

## Status: superseded

**Superseded by the new plan on 2026-12-28.** Written for the earlier plan, which is in git at commit `e5306342e`.

The first slice of the new plan replaces this contract, and a new contract is written for it.
The kinds, proofs and check script here are a reference for the first `checked` rows.
See [the existing contracts](implementation-plan.md#the-existing-contracts) in the new plan.

The owner decided on one rows file for each language (`declared_facts_php.go` and so on).
File names in the body below are from the earlier plan.

## 0. Capability

### Why we need this

`callValues` in `scan/internal/langphp/calls.go` (*code*) credits `htmlspecialchars`, `strip_tags`, `urlencode` and
forty more builtins from the name in a `switch`. Nobody recorded a check of them, and the check of 2026-12-27 found
some of them wrong for some calls: `strip_tags($x, '<a>')` keeps the tag with all its attributes
([#860](https://github.com/zazzcode/zazzles/issues/860)). A checked statement about code that the scanner does not read
has no home: no place where the name stands with what was checked, on which version and from which source.

### What changes

A typed table of rows exists in `scan/internal/analysispacks`, with one lookup. A reader hands in what it has for a name:
the language group, the namespace, the symbol and the proof. The lookup returns the row and the origin of the name, or
one of two reasons for nothing. Six rows of the kind `encodes` are in the table, each checked by a run on PHP 8.6.0. A
generated page lists them for a person who does not read Go, and a JSON export feeds the check script.

**No reader asks the table in 01. No scan output changes.** That is acceptance criterion 10. The consumer is the PHP
reader, in [08](08-php-builtin-rows.md), three layers above. Every type, field and function of 01 has a user in 02, 03
or 08, and [the seam](#the-seam-what-02-03-07-and-08-rely-on) names it.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.**
- The plan: [the core](implementation-plan.md#the-existing-contracts), all of it, and there
  [what the core changes in the contracts](implementation-plan.md#the-existing-contracts);
  [the state of the decisions](implementation-plan.md#decisions-for-the-owner);
  [S1](implementation-plan.md#the-row-and-the-table), [S2](implementation-plan.md#the-lookup-and-its-cost) steps 1 and 2,
  [S3](implementation-plan.md#the-existing-contracts), [S10](implementation-plan.md#the-existing-contracts). Where a
  shared section and the core differ, the core holds.
- The design: [rules for the builder](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder),
  [the types](../../../proposals/unread-code-facts-implementation.md#the-types),
  [files and names](../../../proposals/unread-code-facts-implementation.md#files-and-names),
  [`encodes`](../../../proposals/unread-code-facts-implementation.md#encodes),
  [what a row may not hold](../../../proposals/unread-code-facts-implementation.md#what-a-row-may-not-hold),
  [the PHP lists, name by name](../../../proposals/unread-code-facts-implementation.md#the-php-lists-name-by-name),
  [the tests](../../../proposals/unread-code-facts-implementation.md#the-tests),
  [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not). The sketches there hold the
  whole design. 01 builds the part that this page lists and nothing more.
- The rule: [the safety rule](../../../proposals/unread-code-facts.md#the-safety-rule).
- The neighbours: [07](07-php-builtin-proof.md), which gives the proof `language`, and [08](08-php-builtin-rows.md),
  which asks the table.

| Standard | What it governs here |
| --- | --- |
| [Design principles](../../../standards/design-principles.md) | General before specific, one rule for every language, elegant before complex, nothing fragile, the five questions |
| [General detection](../../../standards/general-detection.md) | A table of names: the general rule comes first |
| [Code structure](../../../standards/code-structure.md) | Package layout, no unused exports, file size, determinism |
| [Testing](../../../standards/testing.md#evidence-for-readers-and-shared-decisions) | Proof of coverage by taking a condition out; existing tests are protected |
| [Spec hygiene](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | The conditionals, the count, the review passes |
| [Agent execution](../../../standards/agent-execution.md), [project preferences](../../../standards/project-preferences.md#models-for-each-role) | The session, the models, a known gap gets an issue |

`.zazz/standards/index.yaml` also matches `decision-model-requests.md` for the path `scan/internal/analysis/`. Nothing of
this deliverable is sent to the decision model. Before writing code, look the file list of section 3 up in the
[index](../../../standards/index.yaml) again.

**Code to read** (*code*):

| Question | Where |
| --- | --- |
| The form to follow: typed rows, a digest, a generated page, one `-update` flag | `scan/internal/analysispacks/protection_forms.go` (`ProtectionForms`, `ProtectionCatalogDigest`, `XSSOutputContexts`) and `protection_forms_test.go` (`updateDocs`, `TestProtectionFormsDocCurrent`, `renderProtectionForms`) |
| Building a list once | The variable `Foundation` in `internal/sensitivefields/load.go`, with `sync.OnceValue` |
| The names that the rows describe | The arms of `callValues` in `scan/internal/langphp/calls.go`. Read only: 01 does not touch it |
| PHP's own list of builtins | `scan/internal/langphp/php_builtins.txt`. All six names of [D-3](#d-3--the-six-rows) are in it, as `name()` |
| The word of a shell operand | `CommandSlotShell` in `scan/internal/analysis/command.go` |
| The import direction | `analysispacks` imports `analysis`. `analysis` does not import `analysispacks` |

## 2. Invariants

1. **The lookup has no branch on a language or on a name.** The group is a part of the key.
2. **The lookup is a pure function.** It reads no file, keeps no count, and gives the same answer for the same input.
3. **No proof, no fact. With any miss the row and the origin are their zero values,** so a caller that ignores the
   reason cannot credit.
4. **A row names the arguments that its check covered,** in `From` and `Free`, and the places of use that its check
   showed, in `Contexts`. A context that the check did not show is not in the row.
5. **A row holds data, never logic:** no pattern, no condition, no name of a sample application.
6. **Nothing asks the table in 01.** No file outside `scan/internal/analysispacks` and its tests calls `FactFor`,
   `DeclaredFacts` or `DeclaredFactsDigest`. No saved report, request, view or existing test changes.
7. **A check that refuses a row changes the row.** The row is never kept against its check.
8. **Nothing is built for a need that the core does not have**
   ([elegant before complex](../../../standards/design-principles.md#3-elegant-before-complex)). A type, a field or a
   test without a user in 02, 03 or 08 is a finding.

## 3. Scope

**Review shape: one pull request, the third layer of the core's stack.**

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 01 | `scan-declared-facts-01-table` | `scan-declared-facts-07-php-builtin-proof` | 11 | 07 finished its review passes. [Start gates](#start-gates) | `TestFactFor` returns the row and the origin for a name with the proof `language`, and each reason for nothing | The table and its page exist. Nothing asks the table. No scan output changes |

| Path | | Reason |
| --- | --- | --- |
| `scan/internal/analysis/name_origin.go` | New | `NameRef`, `NameOrigin` and the saved words ([D-1](#d-1--what-01-builds-of-the-types)) |
| `scan/internal/analysis/name_origin_test.go` | New | The saved form of an origin |
| `scan/internal/analysispacks/declared_facts.go` | New | The row type, the kind, the slot, `FactMiss`, `FactFor`, `DeclaredFacts`, `DeclaredFactsDigest`, the validation, the list of row files |
| `scan/internal/analysispacks/declared_facts_php_builtins.go` | New | Six rows |
| `scan/internal/analysispacks/declared_facts_test.go` | New | `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent`, `TestDeclaredFactsDigest`, and the renderer of the page |
| `scan/internal/analysispacks/declared_facts_lookup_test.go` | New | `TestFactFor` |
| `scan/internal/analysispacks/testdata/declared-facts.json` | New, a fixture | The export. Written by the test under `-update` |
| `tools/factcheck/php.php` | New | The check of the rows of the ecosystem `php` on the interpreter of this computer |
| `tools/factcheck/README.md` | New | How to run the check, what it proves and what it does not |
| `docs/scan/declared-facts.md` | New, generated | The page. Declared in the pull request as generated output ([D-5](#d-5--the-export-the-digest-and-the-page)) |
| `.zazz/specifications/index.md`, `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | The state of deliverable 01 |
| This page | Modified | The change log, when the contract changes |

**The diff may touch only these paths.** `scan/internal/analysispacks` and `scan/internal/analysis` get new files only:
no existing Go file changes.

**Out of scope, and where it is built.**

| Not in 01 | Where |
| --- | --- |
| Any call of `FactFor` outside the tests; the reference that the PHP reader fills; `factstest/` and the conformance test of `langphp` | 08 |
| The kinds `independent` and `carries`, `ResultClass`, and their 27 rows | 08 |
| `DeclaredFactRef`, `DeclaredFactTable`, the two saved fields, both saved readers, the report line | 03 |
| The standard `declared-facts.md`, the list of known exceptions, every change to a standard or to `.zazz/architecture/` | 02 |
| A link to `docs/scan/declared-facts.md` from any guide | 08, when the first scan uses a row |
| A sample excerpt under `scan/testdata/declared-fact-samples/` ([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)) | 08. In 01 no record can differ, so an excerpt would show nothing |
| Rows of a package, and all that only they need | [Deferred](#deferred-design) |

### Start gates

01 starts only when all of these hold. The lead records each answer in the run log.

- The owner approved the plan and this contract. The core itself is decided
  ([the state after the pivot](implementation-plan.md#decisions-for-the-owner)).
- [Decision 1](implementation-plan.md#decisions-for-the-owner) is a yes: a checked row may credit from code that was
  not read. All six rows credit.
- [Decision 13](implementation-plan.md#decisions-for-the-owner) is a yes: 07 and 08 are two deliverables.
- 07 finished its review passes, and this branch starts from its tip
  ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).
- `php --version` on the computer prints 8.6.0. If it prints another version, the builder tells the lead before the
  check: the rows then carry the version that ran.

Decisions 2, 3, 5 and 20 are not needed: the core has no row of a package, its first kind has names in three
languages, and its check needs no download.

## 4. Decisions

### D-1 · What 01 builds of the types

**Decision.** 01 builds the part of [the types](../../../proposals/unread-code-facts-implementation.md#the-types) that
six rows of the language and their users in the core need. All names are *new*.

**Why.** A field, a constant or a branch that no row and no user reaches cannot be reviewed or tested, and the owner
asked for a small core.

In `scan/internal/analysis/name_origin.go`:

| Name | Saved word | Its user in the core |
| --- | --- | --- |
| `GroupPHP` | `php` | The key of the lookup; the reference that 08 fills |
| `EcosystemPHP` | `php` | The rows; the origin |
| `NamespaceFunction` | `function` | The rows; the reference |
| `ProofLanguage` | `language` | Step 2 of the lookup; the proof that 07 gives |
| `NameRef` with `Group`, `Namespace`, `Symbol`, `Proof` | Not saved | 08 fills it, `FactFor` reads it |
| `NameOrigin` with `Ecosystem`, `Namespace`, `Symbol`, `Proof` | `ecosystem`, `namespace`, `symbol`, `proof` | `FactFor` returns it, 03 saves it |

In `scan/internal/analysispacks/declared_facts.go`:

| Name | Its user in the core |
| --- | --- |
| `FactKind` with `FactEncodes` and `String` (`encodes`) | The rows; the saved word of 03; 08 adds two kinds |
| `FactSlot`, `Arg(position int) FactSlot` and the method `Position() int` | `From` and `Free` of the rows; 08 maps the arguments of a call to the slots |
| `CheckHow` with `CheckRun` (`run`); `FactCheck` with `How`, `Versions`, `Date` | The rows; the page |
| `DeclaredFact` with `Ecosystem`, `Namespace`, `Symbol`, `Kind`, `From`, `Free`, `Contexts`, `Source`, `Check`, `Limit`, and the method `ID` | The rows; 08 applies `From`, `Free` and `Contexts` |
| `FactMiss` with `MissNone`, `MissNoRow`, `MissNoProof`, and `String` | 08 decides between its arm and no credit; 03 defines `misses` by these words |
| `FactFor`, `DeclaredFacts`, `DeclaredFactsDigest` | 08 (the reader, the run summary, `factstest`); 03 (the report line) |
| `declaredFactFiles`, `factsPHPBuiltins` | The index |

- `ID` joins the ecosystem, the namespace, the symbol and the word of the kind with `/`:
  `php/function/htmlspecialchars/encodes`. Nobody types an ID.
- **The numbered types start at 1.** The zero value of a kind or a check is "not set", and `TestDeclaredFactsValid`
  refuses it. The zero `FactSlot` is "not set" too: `Arg` sets it.
- **`From` and `Free`** are as the design gives them: `From` has the arguments that the fact is about, `Free` those that
  the check showed cannot change the fact. A call with any other argument gets no fact. That rule is applied by 08.
- **`Contexts`** uses words that exist: those of `XSSOutputContexts()` (*code*) and `analysis.CommandSlotShell`
  (*code*).
- **No method `Credits`.** Every kind of the core credits. The first adding kind builds the difference, with the rows
  that need it.

### D-2 · The lookup

`FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss)` builds steps 1 and 2 of
[S2](implementation-plan.md#the-lookup-and-its-cost), as
[the core](implementation-plan.md#the-existing-contracts) says.

| Step | Rule | Result when it fails |
| ---: | --- | --- |
| 1 | Find the row whose group, namespace, symbol and kind equal those of the reference. The group of a row is that of its file in `declaredFactFiles`. [D-4](#d-4--what-a-row-may-not-hold) allows one row for a key | `no_row` |
| 2 | The row applies with the proof `language` | With any other proof, the empty one included: `no_proof` |
| | Return the row and the origin: the ecosystem of the row, and the namespace, the symbol and the proof of the reference | |

- **With a miss the row and the origin are their zero values** ([invariant 3](#2-invariants)).
- **The order of the reasons is fixed:** a name without a row gives `no_row`, whatever its proof.
- **The symbol is compared as it is written.** PHP function names ignore case, and the PHP reader lowers a name before
  it asks, as `callValues` does today (*code*). That is reading, and it stays in the language package.
- **The proof `import` is not accepted yet,** although the design accepts it for a row of the language. No reader of
  the core gives it. The first reader that does adds the word and its case.

**The index.** The rows are put into a map once, with `sync.OnceValue`. The test of the lookup runs the same steps on
rows of its own: one unexported function takes the list of files and returns the index, and one takes an index, the
reference and the kind. `FactFor` is that second function on the index of the shipped rows. The helper names are the
builder's.

### D-3 · The six rows

Each row has `Ecosystem: analysis.EcosystemPHP`, `Namespace: analysis.NamespaceFunction` and `Kind: FactEncodes`. The
values are those of the proposal's run of 2026-12-27
([the PHP lists](../../../proposals/unread-code-facts-implementation.md#the-php-lists-name-by-name),
[`encodes`](../../../proposals/unread-code-facts-implementation.md#encodes)) and of the row table of
[08](08-php-builtin-rows.md), which listed these six before the core moved them here. **They are the starting
point, not the result:** the builder runs [the check](#d-6--the-check-script) first, and each row carries the date and
the PHP version of that run.

| Symbol | `From` | `Free` | `Contexts` | `Limit` | What the proposal's run showed |
| --- | --- | --- | --- | --- | --- |
| `htmlspecialchars` | `Arg(0)` | `Arg(1)`, `Arg(2)`, `Arg(3)` | `html_text` | A quoted attribute needs flags that convert the quote. The reader reads the flags | 8,192 calls over the flags, the encodings and the last argument leave no `<`, no `>` and no bare `&`. With `ENT_NOQUOTES` both quotes stay |
| `htmlentities` | `Arg(0)` | `Arg(1)`, `Arg(2)`, `Arg(3)` | `html_text` | The same | The same, said for both names |
| `urlencode` | `Arg(0)` | | `html_text`, `html_attribute`, `unquoted_attribute`, `url` | | `urlencode("<>&\"' /:~+")` gives `%3C%3E%26%22%27+%2F%3A%7E%2B`. **The run named no context.** The four are the contexts in which the reader credits the name today |
| `rawurlencode` | `Arg(0)` | | The same four | | The same |
| `escapeshellarg` | `Arg(0)` | | `analysis.CommandSlotShell` | It is one argument of a command, not a command | It gives one quoted argument: `'a -o b'\'';x'` |
| `strip_tags` | `Arg(0)` | | `html_text` | Quotes stay, and a `<` that starts no tag stays | With one argument no complete tag is left. With a second argument the named tags stay with their attributes, so that argument is not free |

- **The source** of a row is the address of its page of the PHP manual, such as
  `https://www.php.net/manual/en/function.htmlspecialchars.php`. The builder opens each one.
- **The comment above a row** says what the run showed, with the number of different inputs.
- **`urlencode` and `rawurlencode` need their contexts shown.** A context that the run refuses is not in the row
  ([invariant 4](#2-invariants)). 08 would then lose a credit that the reader gives today, and its contract allows
  three repairs only. So a refused row or a refused context is a [halt](#5-agent-implementation-rules).
- **All six names are in `php_builtins.txt`** (*code*), so the proof of 07 can hold for each.
- **No record moves toward Protected in 01,** because nothing asks the table. The list that
  [S3](implementation-plan.md#the-existing-contracts) asks of a change that adds a crediting row is made by 08.

### D-4 · What a row may not hold

`TestDeclaredFactsValid` runs one validation function on the shipped rows, which must pass, and on bad rows and bad
file lists of the test, each of which must be refused with a message that names its rule. The rules are those of
[what a row may not hold](../../../proposals/unread-code-facts-implementation.md#what-a-row-may-not-hold), for the
fields that 01 builds:

| # | Rule | A bad case of the test |
| ---: | --- | --- |
| 1 | The ecosystem and the namespace are constants of `analysis` that this build has | The ecosystem `any` |
| 2 | The kind and the check are constants of their type, and are set | `Kind: 0`; `Kind: 99`; `Check.How: 0` |
| 3 | A row has a symbol. It has only letters, digits, `_`, `.`, `:`, `\` and `$` | `html.*`; the empty symbol |
| 4 | A row of `encodes` has at least one slot in `From` and at least one word in `Contexts`. Each word is one of `XSSOutputContexts()` or `analysis.CommandSlotShell`, and stands once | No `From`; no `Contexts`; the context `safe` |
| 5 | Each slot of `From` and `Free` is set by `Arg` with a position of 0 or more. No slot stands twice, in one list or in both | `Free` and `From` with `Arg(0)`; a zero `FactSlot` |
| 6 | A row has a source, and a check with `How`, `Versions` and a date of the form `YYYY-MM-DD` | No `Source`; no `Check` |
| 7 | No two rows have the same ID | Two rows for one name |
| 8 | Every row of a file has an ecosystem of the file's language group | A row with another ecosystem in a `php` file |
| 9 | The files of `declaredFactFiles` are sorted by group and name, and no file is listed twice | Two files out of order; a file twice |

Rule 6 holds for every row, because every kind of the core credits. The rules for a package, a range and `Also` come
with the first row of a package ([deferred](#deferred-design)).

### D-5 · The export, the digest and the page

**The export.** `scan/internal/analysispacks/testdata/declared-facts.json` is one JSON array of the rows, sorted by ID,
indented with two spaces, with one line feed at the end. Each row is an object with these members, in this order. A
member with an empty value is left out.

| Member | Value |
| --- | --- |
| `id` | `DeclaredFact.ID()` |
| `group` | The group of the row's file |
| `ecosystem`, `namespace`, `symbol` | As the row has them |
| `kind` | The word of the kind |
| `from`, `free` | Lists of slots, each `{"position": 0}` |
| `contexts` | The list of words |
| `source`, `limit` | As the row has them |
| `check` | `{"how": "run", "versions": "8.6.0", "date": "…"}` |

These member names are a contract with the scripts under `tools/factcheck/`, which never parse Go. A later kind or a
later form of a slot adds members and changes none.

**The digest.** `DeclaredFactsDigest()` is the lowercase hexadecimal SHA-256 of the compact JSON encoding of the same
value, without the indentation and the last line feed. So it changes when any exported field of any row changes, and
with nothing else.

**`DeclaredFacts()`** returns every row, sorted by ID, as a deep copy: a caller that changes a `Free` list changes no
later answer.

**The page.** `docs/scan/declared-facts.md` is written by the renderer in `declared_facts_test.go`, as
`renderProtectionForms` writes its page. It has, in this order:

1. The title, the navigation line of the pages under `docs/scan/`, and a sentence that the page is generated from
   `scan/internal/analysispacks/declared_facts*.go` and is not edited by hand.
2. What a declared fact is, in sentences that are true on every day: a row is a checked statement about code that Code
   Scan does not read; it has an effect only where a reader proved where the name comes from at that place; a row of
   the language was checked on the version that it names, and applies whatever version the project runs.
3. The digest of the table.
4. One section for each language group. For each row: the symbol and its namespace, the kind with its meaning in one
   sentence, what the row states in words ("the result is argument 1, encoded for HTML text"), the arguments that may
   be passed without a change of the fact, the source, the kind and the date of the check with its version, and the
   limit.

- **The page does not say that a scan uses the rows,** and no guide links it before 08. Its sentences name no reader,
  so 08 need not change them.
- **The sentence of what a row states** is written once, in non-test code of `analysispacks`, unexported. The page uses
  it now, and `DescribeDeclaredFact` of 03 returns the same text.
- **Declared as generated output** in the `pr-size` block of the pull request
  ([declarations](../../../standards/pr-slices.md#declare-generated-output-and-exceptions)):

````markdown
```pr-size
{
  "generated": [
    {
      "path": "docs/scan/declared-facts.md",
      "command": "go test ./scan/internal/analysispacks -run TestDeclaredFactsDocCurrent -update",
      "check": "TestDeclaredFactsDocCurrent passes without -update"
    }
  ]
}
```
````

**One flag.** The package has the flag `-update` already (`updateDocs` in `protection_forms_test.go`, *code*). The new
tests read that variable. They declare no second flag and do not edit that file.

### D-6 · The check script

**Decision.** One script for the ecosystem, `tools/factcheck/php.php`, checks each row of `php` on the interpreter that
runs it. It reads the export. It installs nothing and opens no network connection
([S10](implementation-plan.md#the-existing-contracts)).

**Why a script and not a Go test.** The check needs the real function, in PHP. `go test` stays without PHP.
`TestDeclaredFactsValid` proves that a check is recorded. The script is how that record is made.

```text
php tools/factcheck/php.php --export scan/internal/analysispacks/testdata/declared-facts.json [--controls]
```

**What it checks for a row of `encodes`:**

| # | Property |
| ---: | --- |
| P1 | The function exists and is the interpreter's own (`ReflectionFunction::isInternal`). It has a parameter at each position that `From` and `Free` name, and every parameter that the function requires is in `From` or `Free` |
| P2 | For generated values of the argument in `From`, and **every** value of each argument in `Free`, nothing in the result can leave a context that the row names. The table below says what that means for each word |
| P3 | The generated values hold every character that can leave a named context, alone and in pairs, at the start, in the middle and at the end, and the forms that a filter is known to miss: an open tag without its end, a tag inside a tag, a comment, a NUL byte, bytes that are no valid UTF-8. The script hashes each call with its arguments and prints the number of different ones |

| Context word | Nothing in the result may be |
| --- | --- |
| `html_text` | A `<` that starts a tag: one followed by a letter, `/`, `!` or `?`, or a `<` at the end of the result |
| `html_attribute` | A `"` or a `'` |
| `unquoted_attribute` | A `"`, a `'`, a `<`, a `>`, a `=`, a backtick or white space |
| `url` | A `:`, a `\`, a `"`, a `'`, a `<`, a `>`, white space or a control character. So the result can start no scheme and end no attribute |
| `shell_command` | Outside one quoted word of a POSIX shell. After every `'\''` is taken out, the result is `'`, text without `'`, and `'`. The script checks the text and runs no shell. On a system that is not POSIX it exits with 2 for this word |

- **The values of a free argument:** both values for a boolean; for the flags of `htmlspecialchars` and `htmlentities`
  every combination of the flag constants that the manual names; for an encoding, the encodings that the manual lists
  for the function. Which values a free argument can take is knowledge of the check, and stands in the script.
- **The table of the context words is the contract.** The builder may make a row of it stricter and reports that. It
  may not weaken one. 08 uses the same table for its rows.
- **The output** is one line for each row: `ok`, `FAIL` with the property, the context and the first failing call, or
  `not checked` with the reason; then the row's ID. The first line gives the PHP version, and the last the counts.
- **The exit code** is 0 when every row of `php` was `ok`, 1 when any property failed, and 2 when a row was not
  checked, when the script has no property for a row's kind, when the export cannot be read or when the interpreter is
  older than 8.0. Each has a clear message.
- **Controls.** With `--controls` the script checks three rows that are no rows of the table and must fail:
  `strip_tags` with `Arg(1)` in `Free` (P2: the named tags stay with their attributes), `htmlspecialchars` with the
  context `html_attribute` (P2: with `ENT_NOQUOTES` the quotes stay), and `escapeshellcmd` with `shell_command` (P2:
  `a -o b` comes back as it is). It exits with 0 only when all three fail for the stated reason. A check that cannot
  fail proves nothing. The three are the proposal's own findings.
- **What the script does not prove:** another version of PHP, and a function of that name that a project or an
  extension declares. The first is a stated limit of a row of the language. The second is the proof of 07.
  `tools/factcheck/README.md` says both.

### The seam: what 02, 03, 07 and 08 rely on

Fixed by 01. A change needs the owner's word and an entry in section 13 of this page.

| Fixed | Used by |
| --- | --- |
| `analysis.NameRef{Group, Namespace, Symbol, Proof string}` | 08: the origin function of 07 fills it |
| `analysis.NameOrigin{Ecosystem, Namespace, Symbol, Proof string}` with the saved words `ecosystem`, `namespace`, `symbol`, `proof` | 03 (both readers, the schema), 08 (the entry of a record) |
| `analysis.GroupPHP`, `EcosystemPHP`, `NamespaceFunction`, `ProofLanguage` and their words | 02 (the standard names the proof), 08 |
| `FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss)`. The row is empty with a miss | 08 |
| `FactKind`, `FactEncodes`, `(FactKind).String()` | 03 (the saved word), 08 (two more kinds) |
| `FactSlot`, `Arg(position int) FactSlot`, `(FactSlot).Position() int`; `DeclaredFact.From`, `Free`, `Contexts` | 08 |
| `FactMiss`, `MissNone`, `MissNoRow`, `MissNoProof`, `(FactMiss).String()` with `no_row` and `no_proof` | 08; 03 for the keys of `misses` |
| `(DeclaredFact).ID()` and its form | 03, 08 |
| `DeclaredFacts() []DeclaredFact`, `DeclaredFactsDigest() string`, and the unexported sentence of a row | 03 (`DescribeDeclaredFact`, the report line), 08 (the run summary, `factstest`) |
| The member names of the export, and the table of the context words in the script | 08 (its rows in `tools/factcheck/php.php`) |
| `TestDeclaredFactsCount` and the rules of [D-4](#d-4--what-a-row-may-not-hold) | 08. It edits the table of counts: [decision 25](implementation-plan.md#decisions-for-the-owner) |

**07 needs nothing of 01.** It is below 01 and gives a proof as a yes or a no. 08 makes the same function fill the
`NameRef`.

**What 08 adds, and must not change:** the kinds `independent` and `carries` with their fields and validation, 27 rows,
and their properties in the script. Every field, word and row of `encodes` stays.

### Deferred design

The first version of this contract specified the lookup for rows of a package, and its first review was resolved. That
work is not lost and is not built: no row of the core has a package
([deferred](implementation-plan.md#deferred)). **The text is in Git, in this file at `4e034b377`.** The first
deliverable that has a row of a package takes it from there, as its own contract.

| Deferred | Where it stands at `4e034b377` | What reopens it |
| --- | --- | --- |
| Steps 3 to 5 of the lookup: the package step, `ambiguous`, `not_locked`, the version step, `no_version`, `outside_range` | D-2 | 04, or the first row of a package |
| `LockedPackage`, `PackageAt`, the function `Package` of the reference; `package`, `version`, `locked` and `also` of the origin | D-1 | The same |
| `FactMissDetail`, the fourth result of `FactFor`: the package that a lookup failed on, with its range and its locked version | D-2 | The same. The rule that the row is empty with a miss holds already |
| Versions and ranges: one syntax, the leading `v`, a version of another form | D-3 | The same |
| `FactPackage` with `Also`, `Checked` and `IfLocked`, and the rule that the ends of a range are the checked ends | D-1, D-5 rule 8 | The same |
| The kind `writes`, `WritesText`, the seven Twig rows | D-4 | 04 |
| The check script for Composer, with `preserves_safety`, the `raw` form and its four controls, and the two folders of the check | D-7 | 04 |
| The proofs `import` and `locked`; `CheckSource`; `Credits` | D-1 | Their first row |

### Language-specific conditionals

[Design principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language) asks for each
conditional in shared code that only one language can reach. There is no `if` on a language name. 01 introduces one
selection rule:

| What | The language difference | Why shared code makes the choice | What stays the same |
| --- | --- | --- | --- |
| A row applies only to a name of its language group: the group is a part of the key, and `declaredFactFiles` gives each file its group | A row of a PHP builtin is never right for a Python name of the same spelling | A registration entry is data. The rule is justified here, once | The key has the same form for every group |

**No field that only one language can set.** `encodes`, `From`, `Free` and `Contexts` have names in three languages:
`htmlspecialchars` of PHP, `html.escape` of Python and `escape-html` of JavaScript
([`encodes`](../../../proposals/unread-code-facts-implementation.md#encodes)). Only PHP has rows in the core. That is
the order of the work, and the page shows it: one group. So the exception that the first plan recorded for `writes`,
with decision 5, is not needed. Rows 1 to 4 and 6 of the plan's
[table](implementation-plan.md#language-specific-conditionals-in-shared-code) belong to deferred parts.

### The five questions

1. **Which pattern is this?** A result depends on what a named piece of code does, and the scanner does not read that
   code. A checked statement about it needs one home, with what was checked.
2. **Which rule finds it, and which three cases show that?** The key is what the reader has, and the row applies only
   with a proof. A name with a row and the proof `language` gives the row and the origin. The same name without a
   proof gives nothing and `no_proof`: a function of the project may hide it. A name without a row gives nothing and
   `no_row`.
3. **Does it hold in every supported language?** Yes. `scan/internal/analysispacks` owns the rows and the lookup, and
   `scan/internal/analysis` owns the reference and the origin. The lookup has no branch on a language. No form needs
   language-specific reading in 01: it has no reader.
4. **What is the simplest version, and what would be lost?** The `switch` of today: a name and a word. Lost: the
   proof, the arguments that the check covered, the contexts, the source and the date. This contract is already the
   small version of the design: it leaves out every step that only a package needs.
5. **How does it fail, and does somebody see it?** A row that is not true fails the check script before the merge, and
   the controls show that the script can fail. A row that breaks a rule fails `TestDeclaredFactsValid`, and the scanner
   reads no fact file at run time. A lookup that gives nothing gives a reason and no row. A stale page or export fails
   its test. A table that grows shows in `TestDeclaredFactsCount`.

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-01-table`, created from the tip of
  `scan-declared-facts-07-php-builtin-proof`. Verify `pwd`, `git branch --show-current`, `git status --short --branch`
  and `git worktree list` first. No other worktree, clone or copy.
- Push that branch only. Open a **draft** pull request against the branch of 07. Never merge, never force-push.
- **May be adapted:** the names of unexported helpers, the layout of the tests, how the script generates its values.
  **May not:** the invariants, the exported names and saved words of [D-1](#d-1--what-01-builds-of-the-types), the
  steps and reasons of [D-2](#d-2--the-lookup), the rules of [D-4](#d-4--what-a-row-may-not-hold), the member names of
  the export, the properties, the table of context words and the controls of the script, the scope, the meaning of a
  test.
- **Add nothing that this page does not list.** A field or a constant of the design's sketch that is not in
  [D-1](#d-1--what-01-builds-of-the-types) is not built here.
- The lead writes the types, the lookup and the rows. It may give the script, or the renderer of the page, to one agent
  (Sonnet) after `TestFactFor` is green. Every agent that is started gets an explicit model, its description starts
  with the model in brackets, its brief names [design principles](../../../standards/design-principles.md) as required
  reading, and the run log and the report list each agent with its model. No subagent gets a checkout of its own.
- No comment in Go names this specification, an issue or a pull request
  ([comment discipline](../../../standards/code-structure.md#7-comment-and-naming-discipline)).
- One coherent green commit, or more at green points. Count with `go run ./tools/prsize` before the draft is opened and
  after each push, and put the summary line beside the estimate.
- The pull request title starts with `[ANALYSIS+DOC]`. Its body links this page, gives the evidence for each criterion,
  the script's output, the mutation list, the count of rows by kind and group, and the `pr-size` block.
- **Review:** at least two passes and at most four, each by a fresh independent agent on Fable that did not write or fix
  the change ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)). Recommended human review:
  Standard, by the owner, with attention on the six rows and their contexts.
- No paid model call and no download. 01 has no checkpoint of
  [the core](implementation-plan.md#the-checkpoints): nothing that a scan sees changes.

**Halt, and tell the owner through the lead, when:**

1. A [start gate](#start-gates) has no answer.
2. The check refuses a row, or a context of a row. 08 is written for these six rows and these contexts.
3. An existing test fails, or an existing test, fixture, golden file or Go file would have to change.
4. A file outside [section 3](#3-scope) is needed, or the lookup seems to need a branch on a language or on a name.
5. Something of the [deferred design](#deferred-design) seems necessary.
6. A review finds a third form of the same problem. The approach changes; the form is not repaired.
7. The same test fails three times without a clear next step, or a standard matches that section 1 does not name.

## 6. Acceptance criteria

"The test rows" are rows that the test builds, of invented names. No test row and no shipped row names a sample
application.

| # | Criterion | Test or check |
| ---: | --- | --- |
| 1 | The constants and words of [D-1](#d-1--what-01-builds-of-the-types) exist. A `NameOrigin` with every field set, encoded as JSON, equals a literal of the test with the members `ecosystem`, `namespace`, `symbol` and `proof`, in that order | `TestNameOriginSavedForm` in `scan/internal/analysis` |
| 2 | **The shipped row.** The reference `{GroupPHP, NamespaceFunction, "htmlspecialchars", ProofLanguage}` with the kind `FactEncodes` gives the row with the ID `php/function/htmlspecialchars/encodes`, `From` with position 0, `Free` with positions 1, 2 and 3, and `Contexts` `html_text`; the origin `{php, function, htmlspecialchars, language}`; and `MissNone` | `TestFactFor` |
| 3 | **`no_row`.** A symbol without a row; the symbol of a row with another namespace; the symbol of a row with another group; the symbol of a row with another kind; the symbol of a row in other letter case. Each gives `no_row`, also with the proof `language`. The row and the origin are their zero values | `TestFactFor`. The cases of another group and another kind use test rows |
| 4 | **`no_proof`.** The reference of criterion 2 with the empty proof, and with a word that is no proof of this build, gives `no_proof`. The row and the origin are their zero values | `TestFactFor` |
| 5 | Two calls with the same input give equal results. Many calls at once pass under the race detector | `TestFactFor`, with `go test -race` |
| 6 | `DeclaredFacts()` is sorted by ID and is a deep copy: a changed `Free` or `Contexts` of one answer is not in the next. `DeclaredFactsDigest()` has 64 lowercase hexadecimal characters, equals the SHA-256 of the compact export value, and differs for a copy of the rows in which one field of one row is changed, for each exported field | `TestDeclaredFactsDigest` |
| 7 | The shipped rows pass every rule of [D-4](#d-4--what-a-row-may-not-hold). Each bad case of the test is refused, with a message that names its rule. Each rule has at least one bad case | `TestDeclaredFactsValid` |
| 8 | The table of counts in the test has one line, `php` and `encodes`: 6. A row more or less fails the test with a message that says to change the table | `TestDeclaredFactsCount` |
| 9 | `docs/scan/declared-facts.md` and `testdata/declared-facts.json` are what the rows generate, with the parts and members that [D-5](#d-5--the-export-the-digest-and-the-page) lists. A stale file fails, and the message gives the command | `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent` |
| 10 | **Nothing asks the table.** `rg -n 'FactFor\|DeclaredFacts\b\|DeclaredFactsDigest' --glob '*.go' scan agent cmd internal tools` finds only files under `scan/internal/analysispacks`. `git diff --name-status <tip of 07>...HEAD` shows only added files under `scan/`, `tools/` and `docs/`, the two index pages and this page as modified, and no existing Go file, test, fixture or golden file. `rg -n 'declared-facts.md' docs` finds no link to the page. `go test ./scan/... ./agent/... -count=1` passes | The three commands and the test run, in the pull request |
| 11 | **The six rows are true on the interpreter.** The script exits with 0 on the committed export, and prints the PHP version and, for each row, the number of different calls. Each row's `Check.Versions` and `Check.Date` are the version and the day of that run. Each of the six names stands in `scan/internal/langphp/php_builtins.txt` | The script's output and `rg -n -w` on the list, in the pull request |
| 12 | With `--controls` the script fails its three control rows, each for the reason that [D-6](#d-6--the-check-script) names, and exits with 0. With an export that is no JSON, and with an export that has a row of a kind without a property, it exits with 2 and says why. It fetches and installs nothing: `rg -n 'curl\|https\?://\|fsockopen\|shell_exec\|proc_open\|system\(' tools/factcheck/php.php` finds no call | The output, and the search, in the pull request |
| 13 | **Each condition is covered.** Each line of the [mutation table](#7-test-strategy) was taken out once, alone, and the named case failed for that reason | The list in the pull request |
| 14 | **Nothing beyond the core.** `rg -n 'Package\|Also\|Locked\|FactMissDetail\|Writes\|Credits\|ProofImport\|ProofLocked\|Module\|Bound' scan/internal/analysis/name_origin.go scan/internal/analysispacks/declared_facts*.go` finds no declaration. No row and no test names a sample: `rg -n -i 'vuln-\|juice\|dvwa\|goof' scan/internal/analysispacks/declared_facts*.go scan/internal/analysis/name_origin*.go tools/factcheck` finds nothing | The two commands |
| 15 | `gofmt -l` on the changed Go files prints nothing. `go vet ./scan/internal/analysis ./scan/internal/analysispacks`, `go test -race ./scan/internal/analysis ./scan/internal/analysispacks -count=1`, `php -l tools/factcheck/php.php`, `go run ./tools/mdlint -base <tip of 07>`, `go test ./tools/docguard -count=1` and `go run ./tools/prsize -base <tip of 07> -body <body file>` are clean, and the count is at or near 11 | The commands |

## 7. Test strategy

Every test proves a criterion, an invariant or a condition of the lookup. All of them are new files: no existing test is
edited, so the pull request has no test change alert, and its verification section names the tests as new coverage.

| Test | Layer | What it proves |
| --- | --- | --- |
| `TestFactFor` | Unit, one table | Criteria 2 to 5. Its test rows are one row in a file of an invented group, and one row of an invented second kind, built through the unexported index of [D-2](#d-2--the-lookup) |
| `TestDeclaredFactsValid` | Unit, one table | Criterion 7 |
| `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent`, `TestDeclaredFactsDigest` | Unit | Criteria 6, 8, 9 |
| `TestNameOriginSavedForm` | Unit | Criterion 1 |
| The check script | Against the real interpreter, by hand | Criteria 11 and 12. It is not a part of `go test` |

**Reference data.** The test rows are written in the test. The expected origin and export are literals in the tests or
the committed export. The interpreter is the `php` of the computer.

**Left out on purpose.** No test of a reader, of a saved report or of a scan: nothing asks the table, and criterion 10
shows that. No conformance programs and no sample excerpt: 08 builds them with the reader. No test of the argument
rule "a call with another argument gets no fact": the lookup does not see a call, and 08 applies and tests that rule.

**Mutation checks.** Each condition is taken out once, alone. The named case must fail for that reason, and passes again
with the condition restored. The suite stays unchanged during the check
([proof of coverage](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).

| Taken out | Must fail |
| --- | --- |
| The namespace in the key · the group in the key · the kind in the key | `TestFactFor`, the cases of criterion 3 |
| The proof is required | Criterion 4 |
| The row is empty with a miss | Criteria 3 and 4 |
| `DeclaredFacts` copies deeply | Criterion 6 |
| Rule 4 of the validation: a known context · rule 5: `Free` and `From` share no slot | `TestDeclaredFactsValid`, their bad rows |
| In the script: the values of a free argument are all tried | Criterion 12, the control of `htmlspecialchars` with `html_attribute` |

## 8. Execution sequence

**First failing test:** `TestFactFor`, the shipped row (criterion 2).

1. **The check comes first.** Why: a row may change, and everything after it copies the rows. Write the script against
   a hand-written export of the six rows of [D-3](#d-3--the-six-rows), run it, then with `--controls`. Record the
   output in the run log. Stop on [halt 2](#5-agent-implementation-rules).
2. **The reference and the origin.** `name_origin.go` and `TestNameOriginSavedForm`.
   Run: `go test ./scan/internal/analysis -run TestNameOriginSavedForm -count=1`.
3. **The row and the lookup.** Test first: `TestFactFor` with its test rows.
   Run: `go test ./scan/internal/analysispacks -run TestFactFor -count=1`.
4. **The rows and their rules.** The row file with the checked values, `declaredFactFiles`, the validation,
   `TestDeclaredFactsValid`, `TestDeclaredFactsCount`.
5. **The export, the digest and the page.** Write them with
   `go test ./scan/internal/analysispacks -run 'TestDeclaredFactsDocCurrent|TestDeclaredFactsExportCurrent' -update`,
   then run the tests without the flag. Run the script once more, now on the committed export.
6. **The proof.** The mutation checks, the commands of criteria 10, 14 and 15, the indexes, the count, the draft.

```go
// scan/internal/analysis/name_origin.go
package analysis

const (
	GroupPHP          = "php"
	EcosystemPHP      = "php"
	NamespaceFunction = "function"
	ProofLanguage     = "language" // no declaration of the project and no import can be meant here
)

// NameRef is what a reader hands to the lookup for a name at a place. It is not saved.
type NameRef struct {
	Group     string
	Namespace string
	Symbol    string
	Proof     string
}

// NameOrigin says where a name at a place comes from. It is saved.
type NameOrigin struct {
	Ecosystem string `json:"ecosystem"`
	Namespace string `json:"namespace"`
	Symbol    string `json:"symbol"`
	Proof     string `json:"proof"`
}
```

```go
// scan/internal/analysispacks/declared_facts.go
package analysispacks

type FactKind uint8

const FactEncodes FactKind = iota + 1

func (k FactKind) String() string // "encodes"

// FactSlot names one argument of a call by its position.
type FactSlot struct {
	set      bool
	position int
}

func Arg(position int) FactSlot
func (s FactSlot) Position() int

type CheckHow uint8

const CheckRun CheckHow = iota + 1

type FactCheck struct {
	How      CheckHow
	Versions string // "8.6.0"
	Date     string // "2026-12-28"
}

type DeclaredFact struct {
	Ecosystem string
	Namespace string
	Symbol    string
	Kind      FactKind
	From      []FactSlot // the arguments that the fact is about
	Free      []FactSlot // the arguments that the check showed cannot change the fact
	Contexts  []string   // the places of use that the check showed
	Source    string
	Check     FactCheck
	Limit     string
}

func (f DeclaredFact) ID() string

type FactMiss uint8

const (
	MissNone    FactMiss = iota // there is a fact
	MissNoRow                   // "no_row"
	MissNoProof                 // "no_proof"
)

func (m FactMiss) String() string

func FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss)
func DeclaredFacts() []DeclaredFact
func DeclaredFactsDigest() string

var declaredFactFiles = []struct {
	group string
	name  string
	rows  []DeclaredFact
}{
	{analysis.GroupPHP, "builtins", factsPHPBuiltins},
}
```

The skeletons fix the shapes. The bodies and the helper names are the builder's.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every [start gate](#start-gates) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 15 hold, each with its evidence in the pull request.
- [ ] The script's output, and its output with `--controls`, is in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only. The summary line of `tools/prsize` stands beside the estimate, with the
      `pr-size` block for the generated page.
- [ ] The number of rows for each kind and group is stated: `encodes`, `php`: 6.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The review passes ended as [review passes](../../../standards/pr-process.md#review-passes-run-in-series) says.
- [ ] Both indexes name the state. The pull request is a draft and links this page.

## 10. Open questions

**OQ-1, for the lead: the contexts of `urlencode` and `rawurlencode`.** The proposal's run showed the output of one call
and named no context. This contract takes the four contexts in which the reader credits the names today, as the row
table of 08 had them, and defines what "leave" means for each word in [D-6](#d-6--the-check-script). The run of the
builder decides. *The question:* is the table of the context words in D-6 accepted as the meaning of the check?
*Recommendation:* yes. It is stricter than the proposal's words, and a refusal halts before 08 is built.

**OQ-2, for the lead: a row of the language has no version.** A row checked on PHP 8.6.0 applies to a project that runs
any PHP. The design says so ("it needs no version"), and the page says on which version the row was checked.
*Recommendation:* confirm as a stated limit. 08 files the issue for it with the first scan that uses a row.

The questions of the first version are settled or deferred with their parts
([deferred design](#deferred-design)).

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "01", appended and never rewritten: the standards that were
checked, the answers to the start gates and to section 10, the PHP version, the script's output, the phase results with
their commands, deviations, the mutation checks, the verifier's report, and each agent with its model. A session starts
by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 01 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Branch: scan-declared-facts-01-table, created from the tip of
scan-declared-facts-07-php-builtin-proof. Verify pwd, the branch, git status and git worktree list first. Use no
other worktree, clone or copy.

Contract: .zazz/specifications/initiatives/scan-declared-facts/01-table-and-lookup.md. Read it end to end. You have
not read the proposal: the contract links the sections that you need, and section 1 lists them in order.
Required reading before any code: AGENTS.md, .zazz/standards/design-principles.md (its four principles and five
questions bind this work), .zazz/standards/agent-execution.md, then section 1 of the contract, with the section
"The core, to build now" of the implementation plan. Then read section "01" of
.zazz/ephemeral/scan-declared-facts-run-log.md, if it exists.

1. Stop if a start gate of section 3 has no answer. Log the answers and the output of php --version.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first. The check on the PHP of this computer comes first. Tracking is the
   run log only.
4. You build a small table and a lookup that nothing calls yet. Change no existing Go file, test, fixture or golden
   file. The lookup has no branch on a language or on a name. A row holds data only. Build nothing that the contract
   does not list: the design's sketch is larger than this deliverable, and the section "Deferred design" says what
   waits.
5. You may give the check script, or the renderer of the page, to one agent (model: Sonnet) after TestFactFor is
   green. Pass the model explicitly, start the agent's description with "[sonnet]", name
   .zazz/standards/design-principles.md as required reading in its brief, give it no checkout of its own, and list
   every agent you started with its model in the run log and in your report.
6. No paid model call. No download. No force push. Do not merge.
7. Halt on any condition of section 5 and report it. A row or a context that the check refuses is a halt.
8. Run the mutation checks of section 7 and the checks of section 9.
9. Start a verifier (model: Opus) that did not write the code, with the description "[opus] verifier 01":
   "Verify deliverable 01 of Declared facts against section 6 of its specification. Required reading:
   .zazz/standards/design-principles.md and the specification. Run the test or command of each criterion yourself,
   the check script and its controls included. Take one condition of FactFor out in a scratch copy of the function,
   see the named case fail, and restore it. Compare the diff with section 3, and look for anything that the section
   'Deferred design' names. Change nothing in the checkout. Return PASS or FAIL for each criterion with evidence."
10. Open a draft pull request against scan-declared-facts-07-php-builtin-proof. Title:
    "[ANALYSIS+DOC] Declared facts 01: the table and the lookup". Give the evidence for each criterion, the script's
    output, the mutation list, the row count and the pr-size block. The independent review passes (model: Fable) are
    started by the lead of the initiative, not by you.
```

## 13. Implementation and review change log

**2026-12-28, review pass 1 and the reconciled plan** (one independent reviewer, model: Opus; repaired by the author,
model: Fable, on the lead's instruction). Before approval and before any build. The findings S1A-01 to S1A-05 concerned
the lookup for a package, the Twig rows and their check script. Their resolutions are in this file at `4e034b377` and
are [deferred](#deferred-design) with those parts. One principle of S1A-05 stays in force: with a miss the row is empty.

**2026-12-28, the core** (the author, model: Fable, on the lead's instruction, after the owner approved
[the core](implementation-plan.md#the-existing-contracts)). Before approval and before any build.

| Section | Change | Reason |
| --- | --- | --- |
| Header, 3, 5, 12 | The base is the branch of 07. The start gates are decisions 1 and 13 | The order of the core: 09, 07, 01, 02, 03, 08 |
| 0, D-1, D-3 | The first kind is `encodes`, with six rows of PHP of the language. `FactSlot`, `From`, `Free`, `Contexts` | The first rows are those of the first consumer, 08 |
| D-2 | Steps 1 and 2 only, the proof `language`, two reasons, three results | No row of the core has a package |
| D-4, D-5 | The rules and the export for these fields | The same |
| D-6 | A script for PHP, on the interpreter of the computer, with a table of what each context word means and three controls | No package is needed, so no folder and no download |
| Deferred design | New: what the first version specified and the core does not build, with the commit that holds it | The work of the first review is kept |
| Language-specific conditionals | One selection rule. No recorded exception | `encodes` has names in three languages |
| 6, 7, 8 | 15 criteria in place of 24 | The smaller scope |
| 10 | Two questions for the lead | The contexts of two rows were not shown by the proposal's run |
