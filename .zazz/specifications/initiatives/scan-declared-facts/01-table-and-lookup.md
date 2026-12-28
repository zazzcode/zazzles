# Declared facts 01 — The table and the lookup

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-01-table`
**Initiative:** [Declared facts](index.md), deliverable 01 of the
[implementation plan](implementation-plan.md#01--the-table-and-the-lookup)
**Milestone:** none assigned
**Deliverable:** the row type, the kind `writes`, the lookup `FactFor`, seven checked rows, the row tests, the
generated page, the JSON export and the check script
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree. This is the bottom layer: one branch, one pull request
**Base of the pull request:** `scan-declared-facts-plan` while the documentation pull request is open, `stage` after it merged
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable)
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "01" · **Tracking:** the run log only
**Implementation:** one lead (Opus); [section 5](#5-agent-implementation-rules) says what it may delegate
**Review:** Fable, because every later deliverable rests on the lookup
([specifications to write](implementation-plan.md#specifications-to-write))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [types](#d-1--what-01-builds-of-the-types) · [lookup](#d-2--the-lookup-step-by-step) ·
[versions](#d-3--versions-and-ranges) · [rows](#d-4--the-seven-rows) · [validity](#d-5--what-a-row-may-not-hold) ·
[export](#d-6--the-export-the-digest-and-the-page) · [check script](#d-7--the-check-script) ·
[the folders](#the-folders-of-the-check) ·
[seam](#the-seam-what-later-deliverables-rely-on) · [conditionals](#language-specific-conditionals) ·
[five questions](#the-five-questions) · [5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) ·
[7 Tests](#7-test-strategy) · [8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) ·
[10 Open questions](#10-open-questions) · [11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout at `fb85dfe7b`. *New*: a name that this deliverable
creates; none exists in `scan/`, `agent/`, `internal/`, `cmd/` or `tools/` today (searched with `rg`). *Not verified*:
said by the proposal and not checked for this contract.

## 0. Capability

### Why we need this

`callWrite` in `scan/internal/langphp/twig_write.go` (*code*) credits ten names by their spelling, in one `case` arm with
the comment "always a string or a number". Nobody recorded a check of them, and the check of 2026-12-27 found three of the
ten wrong ([what the checks found](../../../proposals/unread-code-facts-implementation.md#what-the-checks-found)). A
checked statement about code that the scanner does not read has no home: no place where the name stands with its package,
its checked versions and its source. Every later deliverable needs that place.

### What changes

A typed table of rows exists in `scan/internal/analysispacks`, with one lookup. A reader hands in what it has for a name:
the language group, the namespace, the symbol, the proof, and one function about the packages of the owning project. The
lookup returns the row and the origin of the name, or one of six reasons for nothing, and for three of them the
package that it failed on. Seven rows of the kind `writes`
are in the table, each checked again against the real library. A generated page lists them for a person who does not
read Go, and a JSON export feeds the check script.

**No reader asks the table. No scan output changes.** That is acceptance criterion 14.

## 1. Required reading

Read in this order. A cited section governs where this page sums it up.

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.**
- The plan: [S1](implementation-plan.md#s1--the-types), [S2](implementation-plan.md#s2--the-lookup),
  [S3](implementation-plan.md#s3--the-safety-rule), [S4](implementation-plan.md#s4--a-miss-is-never-silent),
  [S10](implementation-plan.md#s10--the-evidence-of-a-row), [01](implementation-plan.md#01--the-table-and-the-lookup),
  [decisions 1 to 5 and 13](implementation-plan.md#decisions-for-the-owner),
  [language-specific conditionals](implementation-plan.md#language-specific-conditionals-in-shared-code).
- The design: [rules for the builder](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder),
  [the types](../../../proposals/unread-code-facts-implementation.md#the-types),
  [files and names](../../../proposals/unread-code-facts-implementation.md#files-and-names),
  [`writes`](../../../proposals/unread-code-facts-implementation.md#writes),
  [what a row may not hold](../../../proposals/unread-code-facts-implementation.md#what-a-row-may-not-hold),
  [from a name to its row](../../../proposals/unread-code-facts-implementation.md#from-a-name-to-its-row),
  [the tests](../../../proposals/unread-code-facts-implementation.md#the-tests),
  [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not).
- The rule: [the safety rule](../../../proposals/unread-code-facts.md#the-safety-rule).

| Standard | What it governs here |
| --- | --- |
| [Design principles](../../../standards/design-principles.md) | General before specific, one rule for every language, nothing fragile, the five questions |
| [General detection](../../../standards/general-detection.md) | A table that names packages: the general rule comes first |
| [Scan design](../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) | What a fact may claim |
| [Code structure](../../../standards/code-structure.md) | Package layout, no unused exports, file size, determinism |
| [Testing](../../../standards/testing.md#evidence-for-readers-and-shared-decisions) | Proof of coverage by taking a condition out; existing tests are protected |
| [Spec hygiene](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | The conditionals, the count, the review passes |
| [Agent execution](../../../standards/agent-execution.md), [project preferences](../../../standards/project-preferences.md#models-for-each-role) | The session, the models, a known gap gets an issue |

`.zazz/standards/index.yaml` also matches `decision-model-requests.md` for the path `scan/internal/analysis/`. Nothing of
this deliverable is sent to the decision model, so that standard adds no rule here. Before writing code, look the file
list of section 3 up in the [index](../../../standards/index.yaml) again.

**Code to read** (*code*):

| Question | Where |
| --- | --- |
| The form to follow: typed rows, a digest, a generated page, one `-update` flag | `scan/internal/analysispacks/protection_forms.go` (`ProtectionForms`, `ProtectionCatalogDigest`) and `protection_forms_test.go` (`updateDocs`, `TestProtectionFormsDocCurrent`, `renderProtectionForms`) |
| Building a list once | The variable `Foundation` in `internal/sensitivefields/load.go`, with `sync.OnceValue` |
| The evidence type of a line | `Evidence` in `scan/internal/analysis/analysis.go`, `Span` in `scan/internal/analysis/routes.go` |
| The names that the rows replace later | The arm of `callWrite` in `scan/internal/langphp/twig_write.go`. Read only: 01 does not touch it |
| The import direction | `analysispacks` imports `analysis`. `analysis` does not import `analysispacks` |

## 2. Invariants

1. **The reference holds no package.** The lookup finds the rows from the group, the namespace, the symbol and the kind,
   and asks `ref.Package` about the package of each row.
2. **The lookup has no branch on a language, an ecosystem name or a package name.** The group is a part of the key.
3. **The lookup is a pure function.** It reads no file, keeps no count, and gives the same answer for the same input.
4. **No proof, no fact. No version, no credit.** A crediting row applies only with a locked or exact version inside its
   checked range, for its package and for each package in `Also` that counts.
5. **Two packages of the project with a row for one name give no fact.** The lookup never guesses.
6. **A row holds data, never logic:** no pattern, no condition, no name of a sample application.
7. **Nothing asks the table.** No file outside `scan/internal/analysispacks` and its tests calls `FactFor`,
   `DeclaredFacts` or `DeclaredFactsDigest`. No saved report, request, view or existing test changes.
8. **A check that refuses a row changes the row.** The row is never kept against its check.

## 3. Scope

**Review shape: one pull request, the bottom of the stack.** The slice table of the whole stack is in the plan's
[pull requests](implementation-plan.md#pull-requests). This layer:

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 01 | `scan-declared-facts-01-table` | `scan-declared-facts-plan` | 13 (the plan says 14) | The plan and this contract are approved. [Start gates](#start-gates) | `TestFactFor` returns the row and the origin for a locked package, and each reason for nothing | The table and its page exist. Nothing asks the table. No scan output changes |

**The other order.** If the owner has 07 built first ([decision 19](implementation-plan.md#decisions-for-the-owner)), the
base is `scan-declared-facts-07-php-builtin-proof`, as [the plan](implementation-plan.md#pull-requests) says. Nothing
else of this contract changes.

| Path | | Reason |
| --- | --- | --- |
| `scan/internal/analysis/name_origin.go` | New | `NameRef`, `LockedPackage`, `NameOrigin`, `PackageAt` and the saved words ([D-1](#d-1--what-01-builds-of-the-types)) |
| `scan/internal/analysis/name_origin_test.go` | New | The saved form of an origin |
| `scan/internal/analysispacks/declared_facts.go` | New | The row type, the kind, `FactMiss`, `FactFor`, `DeclaredFacts`, `DeclaredFactsDigest`, the validation, the list of row files |
| `scan/internal/analysispacks/declared_facts_versions.go` | New | The range and the version comparison ([D-3](#d-3--versions-and-ranges)). It may stay in `declared_facts.go` if that file stays below the [review range](../../../standards/code-structure.md#2-file-size-thresholds) |
| `scan/internal/analysispacks/declared_facts_php_twig.go` | New | Four rows of `twig/twig` |
| `scan/internal/analysispacks/declared_facts_php_symfony.go` | New | Three rows of `symfony/twig-bridge` |
| `scan/internal/analysispacks/declared_facts_test.go` | New | `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent`, `TestDeclaredFactsDigest`, and the renderer of the page |
| `scan/internal/analysispacks/declared_facts_lookup_test.go` | New | `TestFactFor` |
| `scan/internal/analysispacks/testdata/declared-facts.json` | New, a fixture | The export. Written by the test under `-update` |
| `tools/factcheck/composer.php` | New | The check of the Composer rows of `writes` against the real packages |
| `tools/factcheck/README.md` | New | How to run the check, what it proves and what it does not |
| `docs/scan/declared-facts.md` | New, generated | The page. Declared in the pull request as generated output ([D-6](#d-6--the-export-the-digest-and-the-page)) |
| `.zazz/specifications/index.md`, `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | The state of deliverable 01 |
| This page | Modified | The change log, when the contract changes |

**The diff may touch only these paths.** The package directory `scan/internal/analysispacks` and `scan/internal/analysis`
get new files only: no existing Go file changes.

**Out of scope, and where it is built.**

| Not in 01 | Where |
| --- | --- |
| Any reader, any call of `FactFor` outside the tests, the reader of `composer.lock` | 04 |
| `DeclaredFactRef`, `DeclaredFactTable`, the two saved fields, both saved readers, the report line | 03 |
| The standard `declared-facts.md`, the list of known exceptions, every change to a standard or to `.zazz/architecture/` | 02 |
| Any other kind, `WritesBalancedMarkup`, `FactSlot`, `Free`, `From`, `ResultClass`, `TemplateForm` | 06, 08 and later |
| `Module` on the row and on the reference, `Bound` on the reference and the origin | The first deliverable with an import proof that names a module: the JavaScript outline |
| The exception of step 3 for an adding kind with the proof `import` | The deliverable that builds the first adding kind ([S2](implementation-plan.md#s2--the-lookup)) |
| `factstest/` and the conformance test of `langphp` | 04 |
| A link to `docs/scan/declared-facts.md` from any guide | 04, when the first scan uses a row |
| The names `path`, `url` and the function `date` | Never rows: the check refused them. They stay in the reader |

### Start gates

01 starts only when all of these hold. The lead records each answer in the run log.

- The owner approved the plan and this contract.
- [Decisions 1, 2, 3, 4, 5 and 13](implementation-plan.md#decisions-for-the-owner) are answered with yes. Decision 1
  blocks 01 because all seven rows credit.
- [Decision 25](implementation-plan.md#decisions-for-the-owner) blocks nothing here: 01 creates the table of
  `TestDeclaredFactsCount`. It decides how each later row edits that table.
- [The folders of the check](#the-folders-of-the-check) are on the computer with the versions named there. If one is
  missing, [decision 20](implementation-plan.md#decisions-for-the-owner) is answered with yes before the download.

**If decision 2 or 5 is a no,** this contract is not built as written. The plan then says: the order becomes 07, 01, 02,
03, 08, and 01 keeps the types, the lookup and the row tests and takes its first rows, of the kind `encodes`, from the
list of 08 ([decisions 2 and 5](implementation-plan.md#decisions-for-the-owner)). That is a new version of this page,
which the owner approves. It is not designed here.

## 4. Decisions

### D-1 · What 01 builds of the types

**Decision.** 01 builds the part of [the types](../../../proposals/unread-code-facts-implementation.md#the-types) that
its seven rows and the rows of the lookup test use, as [S1](implementation-plan.md#s1--the-types) says. All names are
*new*.

**Why.** A field, a constant or a branch that no row and no test reaches cannot be reviewed or tested
([anti-slop rules](../../../standards/code-structure.md#4-anti-slop-rules)).

In `scan/internal/analysis/name_origin.go`:

| Name | Built in 01 | Saved word |
| --- | --- | --- |
| `GroupPHP` | Yes | `php` |
| `EcosystemComposer`; `EcosystemPHP` for the language row of the lookup test and for the rule "a language row has no package" | Yes | `composer`, `php` |
| `NamespaceTemplateFunction`, `NamespaceTemplateFilter`; `NamespaceFunction` for the language row of the lookup test | Yes | `template_function`, `template_filter`, `function` |
| `ProofLanguage`, `ProofImport`, `ProofLocked` | Yes, all three: steps 2 and 3 compare all three | `language`, `import`, `locked` |
| `LockedPackage` with `Version` and `At` | Yes | Not saved |
| `NameRef` with `Group`, `Namespace`, `Symbol`, `Proof`, `Package` | Yes. Without `Module` and `Bound` | Not saved |
| `PackageAt` with `Package`, `Version`, `At` | Yes | `package`, `version`, `at` |
| `NameOrigin` with `Ecosystem`, `Package`, `Namespace`, `Symbol`, `Version`, `Proof`, `Locked`, `Also` | Yes. Without `Module` and `Bound` | `ecosystem`, `package`, `namespace`, `symbol`, `version`, `proof`, `locked`, `also` |
| The other groups, ecosystems and namespaces | No. Each comes with its first row | |

In `scan/internal/analysispacks/declared_facts.go`:

| Name | Built in 01 |
| --- | --- |
| `FactKind` with `FactWrites`, its `String` (`writes`) and `Credits` | Yes. `Credits` returns true for `FactWrites`. The lookup asks it in step 4, so that the first adding kind changes no line of the version step |
| `WritesOutput` with `WritesText` | Yes. Its word in the export is `text` |
| `CheckHow` with `CheckRun` and `CheckSource`; `FactCheck` | Yes. The words are `run` and `source` |
| `FactPackage` with `Package`, `Versions`, `Checked`, `IfLocked` | Yes. `Checked` has the versions of that package that the check covered, in the form of `FactCheck.Versions`. It is this contract's addition to the sketch: without it rule 8 could not cover an `Also` range |
| `DeclaredFact` with `Ecosystem`, `Package`, `Versions`, `Also`, `Namespace`, `Symbol`, `Kind`, `Output`, `Source`, `Check`, `Limit`, and the method `ID` | Yes |
| `FactMiss` with `MissNone`, `MissNoRow`, `MissNoProof`, `MissNotLocked`, `MissNoVersion`, `MissOutsideRange`, `MissAmbiguous`, and `String` | Yes |
| `FactMissDetail` with `Ecosystem`, `Package`, `Versions`, `Locked` | Yes ([D-2](#d-2--the-lookup-step-by-step)) |
| `FactFor`, `DeclaredFacts`, `DeclaredFactsDigest` | Yes |
| `declaredFactFiles`, `factsPHPTwig`, `factsPHPSymfony` | Yes |

`ID` joins the ecosystem, the package, the namespace, the symbol and the word of the kind with `/`, without the empty
parts: `composer/twig/twig/template_filter/length/writes`. Nobody types an ID.

**The numbered types start at 1.** The zero value of a kind, an output or a check is "not set", and
`TestDeclaredFactsValid` refuses it.

### D-2 · The lookup, step by step

`FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss, FactMissDetail)` follows
[S2](implementation-plan.md#s2--the-lookup). This table is the contract of each step in 01. **With any miss the row and
the origin are their zero values,** so a caller that ignores the miss cannot credit. With `MissNone` the detail is its
zero value.

| Step | Rule | Result when it fails |
| ---: | --- | --- |
| 1 | Find the rows whose group, namespace, symbol and kind equal those of the reference. The group of a row is that of its file in `declaredFactFiles` | `no_row` |
| 2 | **A row of the language itself** is a row without a package. It applies with the proof `language` or `import`, needs no version, and is returned with an origin that has the ecosystem, the namespace, the symbol and the proof | With any other proof: `no_proof` |
| 3a | **Rows of packages** apply with the proof `import` or `locked` | With any other proof, the empty one included: `no_proof` |
| 3b | Ask `ref.Package(ecosystem, package)` once for each row. Keep the rows whose package the project has. A `nil` function has no package | None kept: `not_locked`. More than one kept: `ambiguous` |
| 4a | When `kind.Credits()`: the kept package has a version | `no_version` |
| 4b | The version is inside the row's `Versions` | `outside_range` |
| 4c | For each entry of `Also`, ask `ref.Package`. An entry with `IfLocked` that the project does not have is skipped. Every other entry needs a version (`no_version`) inside its own range (`outside_range`) | As named. An entry without `IfLocked` that the project does not have: `no_version` |
| 5 | Return the row and the origin: the ecosystem and the package of the row; the namespace, the symbol and the proof of the reference; the version without a leading `v`; `Locked` is the `At` of the answer; `Also` has one `PackageAt` for each entry that was checked, in the order of the row, each with its version without a leading `v` | |

- **The order of the reasons is fixed** by the order of the steps. A reference with the proof `language` for a package
  row gets `no_proof`, whatever the project locks.
- **`not_locked` covers three cases that the lookup cannot tell apart:** the reader reads no manifest (`nil`), no
  manifest names the package, and two projects can own the file, where the reader answers `false`
  ([S7](implementation-plan.md#s7--binding-in-a-reader)).
- **A key with a language row and a package row at once** cannot exist: [D-5](#d-5--what-a-row-may-not-hold) refuses it.
- **The exception of step 3 for an adding kind is not built** ([S2](implementation-plan.md#s2--the-lookup)).
- **A missing `Also` package without `IfLocked` gives `no_version`,** as [S2](implementation-plan.md#s2--the-lookup)
  settles. No shipped row of 01 reaches the case: the only `Also` entry has `IfLocked`.

**The detail of a miss.** A reader must be able to say which package a credit failed on, without a table of its own.

```go
// FactMissDetail names the package that a lookup failed on. It is no fact.
type FactMissDetail struct {
	Ecosystem string // of the failing package
	Package   string // the row's package, or a package of its Also list
	Versions  string // the checked range of that package
	Locked    string // what the project locks, without a leading v; "" when it has no version
}
```

| Reason | Detail |
| --- | --- |
| `no_row`, `no_proof`, `ambiguous` | The zero value |
| `not_locked` | With exactly one row for the key: its package and range, `Locked` empty. With more rows: the zero value, because no one package failed |
| `no_version` | The package that has no version: the row's own, or the `Also` entry. `Locked` is empty |
| `outside_range` | The package whose version is outside, with its own range, and `Locked` as the project has it. For `csrf_token` in a project that locks `symfony/form` outside its range, the detail names `symfony/form`, not the bridge |

- **This differs from the plan's [S2](implementation-plan.md#s2--the-lookup) as committed at `5c0e1aa4b`,** which returns
  the candidate row with these three reasons. The lead ruled on 2026-12-28 that the row stays empty and a detail is
  returned, and the plan is brought into agreement. A full crediting row beside a miss is one ignored return value away
  from a wrong credit, and the row cannot say which of its packages failed.
- The detail carries no kind, no output and no origin. Nothing can be credited from it.

**The index.** The rows are put into a map once, with `sync.OnceValue`. The test of the lookup must be able to run the
same steps on rows of its own: one unexported function takes the list of files and returns the index, and one takes an
index, the reference and the kind. `FactFor` is that second function on the index of the shipped rows. The names of the
two functions are the builder's.

### D-3 · Versions and ranges

**Decision.** One syntax and one comparison for every ecosystem, in `analysispacks`.

- A **version** is one, two or three decimal numbers joined by dots, after one leading `v` is dropped. A missing number
  counts as 0, so `3.21` equals `3.21.0`. Anything else is no version: `4.3.1.RELEASE`, `2.0.0-beta1`, `1.2.3.4`, `^3.21`,
  `dev-main`, the empty text.
- A **range** is `>=A <B` or `=A`, where `A` and `B` are versions of that form and `A` is below `B`.
- A locked version that is no version is **outside every range**: `outside_range`. An empty version is `no_version`.

**Why.** A comparison that tried to understand pre-releases, build marks or the tags of each ecosystem would be a list of
forms. A version that the comparison does not read gives no fact, which is the safe side
([nothing fragile](../../../standards/design-principles.md#4-nothing-fragile)).

**The reader, not the lookup, decides what a locked version is.** `ref.Package` returns the version as the lock file
writes it, or the empty text for a requirement with a range. The lookup only drops the `v` and compares.

### D-4 · The seven rows

Each row has `Kind: FactWrites` and `Output: WritesText`. The values below are those that the proposal recorded on
2026-12-27 ([`writes`](../../../proposals/unread-code-facts-implementation.md#writes),
[example files](../../../proposals/unread-code-facts-implementation.md#example-files)). **They are the starting point,
not the result:** the builder runs [the check](#d-7--the-check-script) again first, and each row carries the date of
that run.

| File | Package | Range | Namespace | Symbol | `Also` | Check recorded by the proposal |
| --- | --- | --- | --- | --- | --- | --- |
| `declared_facts_php_twig.go` | `twig/twig` | `>=3.21.1 <3.31.2` | `template_filter` | `date` | | Source and run, 3.21.1 and 3.31.1 |
| | `twig/twig` | `>=3.21.1 <3.31.2` | `template_filter` | `length` | | Source and run, both versions |
| | `twig/twig` | `>=3.21.1 <3.31.2` | `template_filter` | `number_format` | | Source and run, both versions |
| | `twig/twig` | `>=3.21.1 <3.31.2` | `template_filter` | `url_encode` | | Source and run, both versions |
| `declared_facts_php_symfony.go` | `symfony/twig-bridge` | `>=6.4.22 <6.4.52` | `template_function` | `asset` | | Source, 6.4.22 and 6.4.51 |
| | `symfony/twig-bridge` | `>=6.4.22 <6.4.52` | `template_function` | `absolute_url` | | Source, both versions |
| | `symfony/twig-bridge` | `>=6.4.22 <6.4.52` | `template_function` | `csrf_token` | `symfony/form`, `>=6.4.22 <6.4.53`, `Checked` `6.4.22, 6.4.52`, `IfLocked` | Source, both versions; `symfony/form` at 6.4.22 and 6.4.52 |

- **The source** of a row is the public address of the tagged file that registers the name. The proposal wrote its
  addresses from the package names and did not open them. The builder checks each against the file in the package folder
  and writes the address of the highest checked version.
- **The comment above a row** says what the check showed: the return type, that the registration has no `is_safe`
  option, and for `csrf_token` both registrations.
- **A check that refuses a row** changes or removes it ([invariant 8](#2-invariants)). A removed row is a
  [halt](#5-agent-implementation-rules): 04 and 05 are written for these seven names.
- **No record moves toward Protected in 01,** because nothing asks the table. The list that
  [S3](implementation-plan.md#s3--the-safety-rule) asks of a change that adds a crediting row is made by 04, the first
  deliverable in which a row can have an effect. The pull request of 01 says so.

### D-5 · What a row may not hold

`TestDeclaredFactsValid` runs one validation function on the shipped rows, which must pass, and on a table of bad rows
of the test, each of which must be refused with a message that names its rule. The rules are those of
[what a row may not hold](../../../proposals/unread-code-facts-implementation.md#what-a-row-may-not-hold), for the
fields that 01 builds:

| # | Rule | A bad row of the test |
| ---: | --- | --- |
| 1 | The ecosystem and the namespace are constants of `analysis` that this build has | The ecosystem `any` |
| 2 | The kind, the output and the check are constants of their type, and are set | `Kind: 0`; `Kind: 99`; `Output: 0` on a row of `writes` |
| 3 | A row of a registry ecosystem has a package. A row of a language ecosystem has none | `composer` without a package; `php` with one |
| 4 | A row has a symbol. It has only letters, digits, `_`, `.`, `:`, `\` and `$` | `encore_entry_.*_tags`; the empty symbol |
| 5 | A row sets the fields of its kind and no other | A row of `writes` without `Output` |
| 6 | A crediting row has a source and a check with `How`, `Versions` and a date of the form `YYYY-MM-DD` | A row of `writes` without `Source`; one without `Check` |
| 7 | A crediting row of a package has a range that parses and that holds every version of its check | `>=3.21.1 <3.31.2` with the check `3.20.0` |
| 8 | **The ends of the range are the checked ends.** With `>=A <B`: `A` is the lowest checked version, and `B` is the highest checked version with its last number raised by one. With `=A`: `A` is the one checked version. The rule holds for the row's own range with `Check.Versions`, and for each `Also` entry with its `Checked` | `>=3.21.1 <4.0.0` with the check `3.21.1, 3.31.1`; an `Also` entry `>=6.4.22 <7.0.0` with `Checked` `6.4.22, 6.4.52` |
| 9 | Each entry of `Also` has a package, a range that parses and `Checked`, and names another package than the row | An entry without a range; an entry without `Checked` |
| 10 | No two rows have the same ID. Two rows have the same group, namespace, symbol and kind only when both are of a registry and of different packages | Two rows of one package for one name |
| 11 | Every row of a file has an ecosystem of the file's language group | A row of another group in a `php` file |
| 12 | The files of `declaredFactFiles` are sorted by group and name, and no file is listed twice | A list of the test with two files out of order; one with a file twice |

**Rule 8 makes the test hold what [S3](implementation-plan.md#s3--the-safety-rule) asks:** a check at both ends of the
range. [S2](implementation-plan.md#s2--the-lookup) confirms it. Without it a range could be written wider than its
check, and only a reviewer would see it. It covers each `Also` entry too, through the field `Checked`: the range of
`symfony/form` under `csrf_token` is as much a part of the credit as the bridge's own.

Rules 4 and 5 of the proposal's list that need `Module`, `Free` or another kind come with those fields.

### D-6 · The export, the digest and the page

**The export.** `scan/internal/analysispacks/testdata/declared-facts.json` is one JSON array of the rows, sorted by ID,
indented with two spaces, with one line feed at the end. Each row is an object with these members, in this order. A
member with an empty value is left out, except `credits`.

| Member | Value |
| --- | --- |
| `id` | `DeclaredFact.ID()` |
| `group` | The group of the row's file |
| `ecosystem`, `package`, `versions`, `namespace`, `symbol` | As the row has them |
| `also` | A list of `{"package", "versions", "checked", "if_locked"}`; `if_locked` only when true |
| `kind` | The word of the kind |
| `credits` | `true` or `false` |
| `output` | The word of the output: `text` |
| `source`, `limit` | As the row has them |
| `check` | `{"how": "run" or "source", "versions": "…", "date": "…"}` |

These member names are a contract with the scripts under `tools/factcheck/`, which never parse Go. A later kind adds
members and changes none.

**The digest.** `DeclaredFactsDigest()` is the lowercase hexadecimal SHA-256 of the compact JSON encoding of the same
value, without the indentation and the last line feed. So the digest changes when any exported field of any row
changes, and with nothing else.

**`DeclaredFacts()`** returns every row, sorted by ID, as a deep copy: a caller that changes an `Also` list changes no
later answer.

**The page.** `docs/scan/declared-facts.md` is written by the renderer in `declared_facts_test.go`, as
`renderProtectionForms` writes its page. It has, in this order:

1. The title, the navigation line of the pages under `docs/scan/`, and a sentence that the page is generated from
   `scan/internal/analysispacks/declared_facts*.go` and is not edited by hand.
2. What a declared fact is, in three or four sentences that are true on every day: a row is a checked statement about
   code that Code Scan does not read; it has an effect only where a reader proved where the name comes from at that
   place; a crediting row also needs a locked or exact version of the project inside the checked range; a version
   between the two checked ends was not read.
3. The digest of the table.
4. One section for each language group and package. For each row: the symbol and its namespace, the kind with its
   meaning in one sentence, what the row states in words, whether it adds or credits, the checked range, the other
   packages it rests on, the source, the kind and the date of the check with its versions, and the limit.

- **The page does not say that a scan uses the rows,** and no guide links it before 04
  ([01 in the plan](implementation-plan.md#01--the-table-and-the-lookup)). Its sentences name no reader, so 04 need not
  change them.
- **The sentence of a kind and of an output** is written once, in non-test code of `analysispacks`, unexported. The page
  uses it now, and the report line of 03 uses the same text.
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
tests read that variable. They do not declare a second flag, and they do not edit that file.

### D-7 · The check script

**Decision.** One script for the ecosystem, `tools/factcheck/composer.php`, checks each crediting row of `composer`
against a folder that has the package. It reads the export. It never installs a package and opens no network
connection ([S10](implementation-plan.md#s10--the-evidence-of-a-row)).

**Why a script and not a Go test.** The check needs the real engine, in PHP, and packages that are not in the
repository. `go test` stays offline and needs no PHP. `TestDeclaredFactsValid` proves that a check is recorded. The
script is how that record is made.

```text
php tools/factcheck/composer.php --export scan/internal/analysispacks/testdata/declared-facts.json \
    --vendor <folder with vendor/autoload.php> [--vendor <another folder>] [--controls]
```

**What it checks for a row of `writes` with the output `text`,** in each folder whose installed version of the row's
package is one of the row's checked versions:

| # | Property | Applies to |
| ---: | --- | --- |
| P1 | **Every** registration of the name in the package, as a filter or as a function by the row's namespace, has no option that lets its output pass unescaped: no `is_safe` and no `preserves_safety` that names `html` or `all`, and no `is_safe_callback`. The script asks the registration object for each, so that an option counts however it was set. The script finds the registrations by loading every extension class of the package. A name with no registration fails | Every row |
| P2 | The declared return type of each registered callable is `string`, `int` or `float`, and nothing else | Every row |
| P3 | With the `html` strategy, a template that applies the name is rendered with generated values and arguments that hold `<`, `>`, `"`, `'` and `&`. No output holds `<`, `>`, `"` or `'`. For a filter, each case is rendered twice: on the plain value, and on the value after `\|raw`, which the engine holds as safe. The second form is what shows a filter that keeps the safety of its input. The script hashes each generated template with its values and prints the number of different cases | Rows whose check is `run` |
| P4 | For each `also` entry whose package the folder has: the installed version must be one of the entry's `checked` versions, and P2 holds for the callable that lives in that package | Rows with `also` |

- **The output** is one line for each row and version: `ok`, `FAIL` with the property and the reason, or `not checked`
  with the reason, then the row's ID, the package and the installed version. The last line gives the counts.
- **The exit code** is 0 when every Composer row was `ok` at each of its checked versions, **and each `also` entry at
  each of its `checked` versions,** over the folders given. It is 1 when any property failed. It is 2 when a row, a
  checked version of a row or a checked version of an `also` entry was not reached, when the export cannot be read or
  when PHP or a folder is missing. Each has a clear message that names what was not reached. So folders without
  `symfony/form` cannot give 0.
- **The versions come from `vendor/composer/installed.json`,** which the script reads first, before it loads any class.
  It prints the three versions of each folder.
- **Controls.** With `--controls` the script runs four names that are no rows and must fail: the function `path` of
  `symfony/twig-bridge` (P1, an `is_safe_callback`), the filter `nl2br` of `twig/twig` (P1, `is_safe` for `html`), the
  function `date` of `twig/twig` (P2, it returns an object), and a filter that the script registers itself with
  `preserves_safety` for `html` and nothing else, which returns its input (P1, and P3 on the `|raw` form). It exits
  with 0 only when all four fail for the stated property. A review ran such a filter on `twig/twig` 3.31.1:
  `{{ x|raw|keep }}` wrote `<b>` unescaped. A check that cannot fail proves nothing. The three are the proposal's own findings
  ([what the checks found](../../../proposals/unread-code-facts-implementation.md#what-the-checks-found), rows 1 and 2,
  and [`writes`](../../../proposals/unread-code-facts-implementation.md#writes), "not allowed").
- **How the script loads an extension, reads a registration and reflects a return type is the builder's.** The classes
  and options of Twig named here are *not verified*: the packages are not on the computer where this contract was
  written. The four properties and the four controls are the contract.
- **What the script does not prove:** the versions between the two checked ends, and a package without a row that
  registers the same name. `tools/factcheck/README.md` says both.

### The folders of the check

The packages are on this computer at the needed versions. A review read each `vendor/composer/installed.json` on
2026-12-28, and this contract read them again:

| Folder | `twig/twig` | `symfony/twig-bridge` | `symfony/form` |
| --- | --- | --- | --- |
| `<development folder>/vuln-symfony-regression-2026-12-11/vendor` | 3.31.1 | 6.4.51 | 6.4.52 |
| `<development folder>/zazzles/remediation-agent-sca-mvp/.zazz/ephemeral/regression-round-20261211/vuln-symfony/scratch/dryrun/app/vendor` | 3.21.1 | 6.4.22 | 6.4.22 |

`<development folder>` is the folder that holds the Zazzles container on the owner's computer. The lead gives the
builder the two absolute paths in the brief and in the run log: a tracked page holds no path of a machine
([portable paths](../../../standards/spec-hygiene.md#paths-are-repository-relative-never-absolute)).

- **Both folders are read only.** The script opens files there and writes nothing. The builder copies, moves and
  deletes nothing in them.
- **The second folder is scratch of another worktree and may vanish.** The first step of the work is to read both
  `installed.json` files and compare the six versions with the table. If a folder is gone or a version differs, the
  builder halts, and [decision 20](implementation-plan.md#decisions-for-the-owner) is the fallback: one download with
  Composer into a folder outside the repository, only after the owner's yes.
- The samples are named here because a measurement may name a sample. No row, test or fixture names one.

### The seam: what later deliverables rely on

Fixed by 01. A change needs the owner's word and an entry in section 13 of this page.

| Fixed | Used by |
| --- | --- |
| The signature of `FactFor`, and the fields of `NameRef`, `LockedPackage`, `NameOrigin` and `PackageAt` that [D-1](#d-1--what-01-builds-of-the-types) lists | 03, 04 |
| `FactMissDetail` and the table of what each reason returns. The row is empty with every miss | 04, 05, 06, 08 (the text of a gap) |
| The saved words of [D-1](#d-1--what-01-builds-of-the-types), the six words of `FactMiss.String`, and the form of an ID | 03 (the readers, the schema), 04 (the gap and `misses`) |
| The order of the reasons in [D-2](#d-2--the-lookup-step-by-step) | 04, 05 |
| `DeclaredFacts`, `DeclaredFactsDigest`, and the unexported sentence of a row | 03 (the report line), 04 (the run summary) |
| The member names of the export | 06, 08 (the scripts) |
| `TestDeclaredFactsCount` and the rules of [D-5](#d-5--what-a-row-may-not-hold) | Every deliverable that adds a row. It edits the table of counts, which is an existing test from then on: [decision 25](implementation-plan.md#decisions-for-the-owner) says whether that needs the alert each time |

**What a later deliverable adds, and must not change:**

| Addition | Built with | It keeps |
| --- | --- | --- |
| A new kind, its fields and its validation | 06, 08 | Every field and word of `writes` |
| `Module` in the key of step 1, on the row, the reference and the origin; `Bound` | The first import proof that names a module | A PHP row has no module, and its key is unchanged |
| The exception of step 3 for an adding kind | The first adding kind | Steps 1 to 5 for a crediting kind |
| More groups, ecosystems and namespaces | Their first row | The words that exist |

### Language-specific conditionals

[Design principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language) asks for each
conditional in shared code that only one language can reach. 01 introduces rows 1 to 6 of the plan's
[table](implementation-plan.md#language-specific-conditionals-in-shared-code). There is no `if` on a language name.

| # | What | The language difference | Why shared code makes the choice | What stays the same |
| ---: | --- | --- | --- | --- |
| 1 | The kind `writes` and the field `Output` on `DeclaredFact` | Only the PHP reader follows what a page writes through a call of a package. So only rows of the group `php` can set `Output` today | The meaning names no language: "what a call in a template writes". Its consumer is shared: `parse.HTMLPlacement`, which `scan/internal/langjs/xss_templates.go` uses too. A field in `langphp` would be a second table | The same `Output` gives the same place in every reader that hands it on |
| 2 | The namespaces `template_function` and `template_filter` | Only Twig names use them today | As 1: a filter or a global of another template engine is the same thing | The words |
| 3 | The proof `locked`, and step 3 of the lookup | Only a name without an import needs it. In this plan only the PHP reader has such a name | The lookup branches on the proof, never on the group. Any reader may hand in `locked` for a name that its language cannot import | Step 3 and step 4 for every group |
| 4 | `ref.Package` may be `nil` | A reader that reads no manifest, as the Java reader today, has no function | It is a capability check on the reference, not on the language. Any reference without the function gets `not_locked` for a package row | The reason word |
| 5 | A row applies only to a name of its language group | A row of a Python package is never right for a PHP name | The group is a part of the key, and `declaredFactFiles` gives each file its group. A registration entry is data, and this row is its one justification | The key has the same form for every group |
| 6 | A leading `v` of a version is dropped | `composer.lock` writes `v3.21.1` | The rule runs for every ecosystem, so it is no branch. It is named because one ecosystem is its reason | `3.21.1` and `v3.21.1` are one version everywhere |

**Rows 1 and 2 are a recorded exception, with the owner's [decision 5](implementation-plan.md#decisions-for-the-owner).**

| | |
| --- | --- |
| Scope | The kind `writes`, its field `Output` and the two template namespaces have rows of one language group |
| Affected consumers | None in 01. From 04: the Twig reader in `langphp` |
| Evidence | The [checklist for a new kind](../../../proposals/unread-code-facts-implementation.md#checklist-add-a-kind) asks for three packages in two languages. `writes` has three packages in one |
| Reason | The need is open now, the meaning names no language, and the consumer is shared |
| Owner decision | Decision 5 of the plan. It is a [start gate](#start-gates) |
| Exit condition | The Python reader follows what a page writes through a filter or a global of Jinja, and gets its first row of `writes`. Until then the generated page shows rows of `writes` for one group only |

### The five questions

1. **Which pattern is this?** A result depends on what a named piece of code does, and the scanner does not read that
   code. A checked statement about it needs one home, and one way to find it that does not start from the package.
2. **Which rule finds it, and which three cases show that?** The key is what the reader has; the lookup finds the
   package and asks the project about it. A name of a package that the project locks inside the checked range gives the
   row and the origin. The same name, when two locked packages have a row for it, gives nothing and `ambiguous`. The same
   name with a version outside the range, or with a range in place of a version, gives nothing and its reason.
3. **Does it hold in every supported language?** Yes. `scan/internal/analysispacks` owns the rows and the lookup, and
   `scan/internal/analysis` owns the reference and the origin. The lookup has no branch on a language. No form needs
   language-specific reading in 01: it has no reader. The six conditionals are [above](#language-specific-conditionals).
4. **What is the simplest version, and what would be lost?** A map from a spelling to a value, which is what the reader
   has today. Lost: the origin, the version, the check and the reason for nothing. One step less, the version step,
   would let a row credit a version that nobody checked ([decision 3](implementation-plan.md#decisions-for-the-owner)).
5. **How does it fail, and does somebody see it?** A row that is not true fails the check script before the merge. A row
   that breaks a rule fails `TestDeclaredFactsValid`, and the scanner reads no fact file at run time. A lookup that gives
   nothing gives a reason. A stale page or export fails its test. A table that grows shows in `TestDeclaredFactsCount`.
   A wrong condition of the lookup is found by taking it out once ([section 7](#7-test-strategy)).

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-01-table`, created from the tip of the base that
  [section 3](#3-scope) names. Verify `pwd`, `git branch --show-current`, `git status --short --branch` and
  `git worktree list` first. No other worktree, clone or copy.
- Push that branch only. Open a **draft** pull request against the base. Never merge, never force-push.
- **May be adapted:** the names of unexported helpers, the split between the two Go files, the layout of the tests, how
  the script loads a package. **May not:** the invariants, the exported names and saved words of
  [D-1](#d-1--what-01-builds-of-the-types), the steps and reasons of [D-2](#d-2--the-lookup-step-by-step), the rules of
  [D-5](#d-5--what-a-row-may-not-hold), the member names of the export, the four properties and four controls of the
  script, the scope, the meaning of a test.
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
  Standard, by the owner, with attention on [D-2](#d-2--the-lookup-step-by-step) and the seven rows.
- No paid model call. No download without the owner's yes to decision 20.

**Halt, and tell the owner through the lead, when:**

1. A [start gate](#start-gates) has no answer.
2. A [folder of the check](#the-folders-of-the-check) is missing or has another version, and decision 20 has no yes.
3. The check refuses a row so that it must be removed, or changes a range so that `3.21.1`, the version of the plan's
   [combined check](implementation-plan.md#the-combined-check), is outside it.
4. An existing test fails, or an existing test, fixture, golden file or Go file would have to change.
5. A file outside [section 3](#3-scope) is needed, or the lookup seems to need a branch on a language, an ecosystem name
   or a package name.
6. A review finds a third form of the same problem. The approach changes; the form is not repaired.
7. The same test fails three times without a clear next step, or a standard matches that section 1 does not name.

## 6. Acceptance criteria

"The test rows" are rows that the test builds, of invented packages. No test row and no shipped row names a sample
application.

| # | Criterion | Test or check |
| ---: | --- | --- |
| 1 | The constants and words of [D-1](#d-1--what-01-builds-of-the-types) exist. A `NameOrigin` with every field set, encoded as JSON, equals a literal of the test with the members `ecosystem`, `package`, `namespace`, `symbol`, `version`, `proof`, `locked` and `also`, each `also` entry with `package`, `version` and `at`. An origin of a language row has no `package`, `version`, `locked` or `also` member | `TestNameOriginSavedForm` in `scan/internal/analysis` |
| 2 | **The shipped row.** The reference `{GroupPHP, NamespaceTemplateFilter, "length", ProofLocked}` with a function that answers `twig/twig` with `v3.21.1` and an evidence `E`, and the kind `FactWrites`: the row has the ID `composer/twig/twig/template_filter/length/writes` and `Output: WritesText`; the origin is `{composer, twig/twig, template_filter, length, 3.21.1, locked}` with `Locked` equal to `E`; the miss is `MissNone` | `TestFactFor`, case "a locked package" |
| 3 | **`no_row`.** A symbol without a row. The symbol of a row in the other template namespace. The symbol of a row with another group. Each gives `no_row`, and `ref.Package` is not called | `TestFactFor` |
| 4 | **Step 2.** A test row of the language itself applies with the proof `language` and with `import`, with a `nil` function, and its origin has no package and no version. With the proof `locked` and with the empty proof it gives `no_proof` | `TestFactFor` |
| 5 | **`no_proof` for a package row.** The proof `language`, the empty proof and a word that is no proof each give `no_proof`, also when the project locks the package inside the range | `TestFactFor` |
| 6 | **`not_locked`.** A `nil` function, and a function that answers `false`, each give `not_locked` | `TestFactFor` |
| 7 | **`ambiguous`.** Two test rows of different packages for one name. Both packages in the project: `ambiguous`. Only one in the project: that row, with its package in the origin | `TestFactFor` |
| 8 | **`no_version`.** The project has the package with the empty version | `TestFactFor` |
| 9 | **`outside_range`,** as one table: below the lower end; equal to the upper end, which is excluded; above it; `4.3.1.RELEASE`; `2.0.0-beta1`; `1.2.3.4`. Inside: the lower end; the highest version below the upper end; `v` before the version; `3.25`, which counts as `3.25.0`. A row with `=A` applies at `A` and at no other version | `TestFactFor`, `TestVersionRange` |
| 10 | **`Also`.** With `IfLocked`: a project without the second package gets the row, and `origin.Also` is empty; with it inside its range, `origin.Also` has its package, version and line; with it outside its range, `outside_range`; with it at a range only, `no_version`. Without `IfLocked`: a project without the second package gets `no_version`. The shipped row of `csrf_token` shows the first three cases with `symfony/form`. An answer `v6.4.52` for the second package is saved as `6.4.52` in `origin.Also` | `TestFactFor` |
| 10a | **The row is empty with every miss, and the detail names the failing package.** For each reason the row and the origin are their zero values. The detail is as the table of [D-2](#d-2--the-lookup-step-by-step) says: for `csrf_token` with the bridge at `6.4.30` and `symfony/form` at `v7.0.1`, the reason is `outside_range` and the detail is `{composer, symfony/form, >=6.4.22 <6.4.53, 7.0.1}`; with the bridge at `7.0.1` it names the bridge and its range; `not_locked` for one row names its package with an empty `Locked`, and for two rows of the test the detail is zero; `no_version` names the package without a version; `no_row`, `no_proof` and `ambiguous` have a zero detail | `TestFactFor` |
| 11 | **The lookup asks only what it needs.** A function that records its questions is asked exactly `("composer", "twig/twig")` for `length`, and exactly the bridge and `symfony/form` for `csrf_token`, each once. Two calls with the same input give equal results. Many calls at once pass under the race detector | `TestFactFor`, with `go test -race` |
| 12 | `DeclaredFacts()` is sorted by ID and is a deep copy: a changed `Also` entry of one answer is not in the next. `DeclaredFactsDigest()` has 64 lowercase hexadecimal characters, equals the SHA-256 of the compact export value, and differs for a copy of the rows in which one field of one row is changed, for each exported field | `TestDeclaredFactsDigest` |
| 13 | The shipped rows pass every rule of [D-5](#d-5--what-a-row-may-not-hold). Each bad row of the test is refused, with a message that names its rule. Each rule has at least one bad row | `TestDeclaredFactsValid` |
| 14 | **Nothing asks the table.** `rg -n 'FactFor\|DeclaredFacts\b\|DeclaredFactsDigest' --glob '*.go' scan agent cmd internal tools` finds only files under `scan/internal/analysispacks`. `git diff --name-status <base>...HEAD` shows only added files under `scan/`, `tools/` and `docs/`, the two index pages and this page as modified, and no existing Go file, test, fixture or golden file. `rg -n 'declared-facts.md' docs` finds no link to the page. `go test ./scan/... ./agent/... -count=1` passes | The three commands and the test run, in the pull request |
| 15 | The table of counts in the test has one line, `php` and `writes`: 7. A row more or less fails the test with a message that says to change the table | `TestDeclaredFactsCount` |
| 16 | `docs/scan/declared-facts.md` is what the rows generate, with the parts that [D-6](#d-6--the-export-the-digest-and-the-page) lists. It names every shipped row, its range and its source, and starts its table part with the digest. A stale page fails, and the message gives the command | `TestDeclaredFactsDocCurrent` |
| 17 | `testdata/declared-facts.json` is what the rows generate, with the members of [D-6](#d-6--the-export-the-digest-and-the-page) in their order. A stale file fails, and the message gives the command | `TestDeclaredFactsExportCurrent` |
| 18 | **The seven rows are true of the checked versions.** The script exits with 0 over the two [folders of the check](#the-folders-of-the-check): `twig/twig` 3.21.1 and 3.31.1, `symfony/twig-bridge` 6.4.22 and 6.4.51, and `symfony/form` 6.4.22 and 6.4.52. With the first folder alone it exits with 2 and names each version that was not reached, among them `symfony/form` 6.4.22. Each row's `Check.Date` is the day of that run. If the check moved a range, the row, the comment and this page's change log say so | The script's output, in the pull request |
| 19 | With `--controls` the script fails `path`, `nl2br`, the function `date` and its own filter with `preserves_safety`, each for the property that [D-7](#d-7--the-check-script) names, and exits with 0. Without a folder, with a folder that lacks a checked version, and with an export that is no JSON, it exits with 2 and says why. It installs nothing and opens no connection: `rg -n 'curl\|http\|composer (require\|install\|update)\|file_get_contents\(.https' tools/factcheck/composer.php` finds no call that fetches | The output, and the search, in the pull request |
| 20 | **Each condition of the lookup is covered.** Each line of the [mutation table](#7-test-strategy) was taken out once, alone, and the named case failed for that reason | The list in the pull request |
| 21 | No row and no test names a sample application. `rg -n -i 'vuln-symfony\|juice\|dvwa\|goof' scan/internal/analysispacks/declared_facts*.go scan/internal/analysis/name_origin*.go tools/factcheck` finds nothing | The command |
| 22 | The known gap has an issue, of the type Feature with the labels `enhancement` and `code scan`: the versions between the two ends of a checked range were not read. The pull request and the page's intro name the limit | The linked issue |
| 23 | `gofmt -l` on the changed Go files prints nothing. `go vet ./scan/internal/analysis ./scan/internal/analysispacks`, `go test -race ./scan/internal/analysis ./scan/internal/analysispacks -count=1`, `php -l tools/factcheck/composer.php`, `go run ./tools/mdlint -base <base>`, `go test ./tools/docguard -count=1` and `go run ./tools/prsize -base <base tip> -body <body file>` are clean, and the count is at or near 13 | The commands |

## 7. Test strategy

Every test proves a criterion, an invariant or a condition of the lookup. All of them are new files: no existing test is
edited, so the pull request has no test change alert, and its verification section names the tests as new coverage.

| Test | Layer | What it proves |
| --- | --- | --- |
| `TestFactFor` | Unit, one table | Criteria 2 to 11, with 10a. Its test rows are one row of the language itself (`EcosystemPHP`, `NamespaceFunction`), two rows of invented packages for one name, one row with an `Also` entry with `IfLocked` and one without, and one row with `=A`. The shipped rows are used for criteria 2 and 10 |
| `TestVersionRange` | Unit, one table | [D-3](#d-3--versions-and-ranges): the forms that are versions, those that are not, the ends |
| `TestDeclaredFactsValid` | Unit, one table | Criterion 13 |
| `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent`, `TestDeclaredFactsDigest` | Unit | Criteria 12, 15, 16, 17 |
| `TestNameOriginSavedForm` | Unit | Criterion 1 |
| The check script | Against the real packages, by hand | Criteria 18 and 19. It is not a part of `go test` |

**Reference data.** The test rows are written in the test. The expected origin and export are literals in the tests or
the committed export. The real packages come from [the folders of the check](#the-folders-of-the-check).

**Left out on purpose.** No test of a reader, of a saved report or of a scan: nothing asks the table, and criterion 14
shows that. No conformance programs: `factstest` is built in 04, with the first reader that binds. No test of the
adding exception of step 3: it is not built.

**Mutation checks.** Each condition is taken out once, alone. The named case must fail for that reason, and passes again
with the condition restored. The suite stays unchanged during the check
([proof of coverage](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).

| Taken out | Must fail |
| --- | --- |
| The namespace in the key · the group in the key · the kind in the key | `TestFactFor`, the three cases of criterion 3 |
| A language row refuses the proof `locked` | Criterion 4 |
| A package row refuses the proof `language` and the empty proof | Criterion 5 |
| The package must be locked or required | Criterion 6 |
| Exactly one package of the project may have a row for the name | Criterion 7 |
| The version is required for a crediting row | Criterion 8 |
| The version is inside the range · the upper end is excluded · another form is outside | Criterion 9, one case each |
| Each `Also` package is inside its range · one with `IfLocked` is skipped only when the project lacks it | Criterion 10 |
| The leading `v` is dropped, for the package · for an `Also` package | Criterion 2 · criterion 10 |
| The row is empty with a miss | Criterion 10a |
| The detail names the `Also` package when that one fails | Criterion 10a, the case of `symfony/form` |
| `DeclaredFacts` copies deeply | Criterion 12 |
| Rule 8 of the validation, for the row · for an `Also` entry | `TestDeclaredFactsValid`, its two bad rows |

## 8. Execution sequence

**First failing test:** `TestFactFor`, case "a locked package" (criterion 2).

1. **The check comes first.** Why: a row may change, and everything after it copies the rows. Read both `installed.json` files of [the folders of the check](#the-folders-of-the-check)
   and compare the versions. Write the script against a hand-written export of the seven rows of
   [D-4](#d-4--the-seven-rows), run it over both versions of both packages, then with `--controls`. Record the output in
   the run log. Stop on [halt 3](#5-agent-implementation-rules).
2. **The reference and the origin.** `name_origin.go` and `TestNameOriginSavedForm`.
   Run: `go test ./scan/internal/analysis -run TestNameOriginSavedForm -count=1`.
3. **The row, the versions and the lookup.** Test first: `TestVersionRange`, then `TestFactFor` with its test rows.
   Run: `go test ./scan/internal/analysispacks -run 'TestFactFor|TestVersionRange' -count=1`.
4. **The rows and their rules.** The two row files with the checked values, `declaredFactFiles`, the validation,
   `TestDeclaredFactsValid`, `TestDeclaredFactsCount`.
5. **The export, the digest and the page.** Write them with
   `go test ./scan/internal/analysispacks -run 'TestDeclaredFactsDocCurrent|TestDeclaredFactsExportCurrent' -update`,
   then run the tests without the flag. Run the script once more, now on the committed export.
6. **The proof.** The mutation checks, the commands of criteria 14, 21 and 23, the issue of criterion 22, the indexes,
   the count, the draft.

```go
// scan/internal/analysis/name_origin.go
package analysis

type LockedPackage struct {
	Version string   // the locked version, or a requirement that is one exact version; "" for a range
	At      Evidence // the entry of the lock file or of the manifest
}

// NameRef is what a reader hands to the lookup for a name at a place. It is not saved.
type NameRef struct {
	Group     string
	Namespace string
	Symbol    string
	Proof     string
	// Package answers for the project that owns the file. It is nil when the
	// reader reads no manifest of that ecosystem.
	Package func(ecosystem, name string) (LockedPackage, bool)
}

type PackageAt struct {
	Package string   `json:"package"`
	Version string   `json:"version,omitempty"`
	At      Evidence `json:"at"`
}

type NameOrigin struct {
	Ecosystem string      `json:"ecosystem"`
	Package   string      `json:"package,omitempty"`
	Namespace string      `json:"namespace"`
	Symbol    string      `json:"symbol,omitempty"`
	Version   string      `json:"version,omitempty"`
	Proof     string      `json:"proof"`
	Locked    *Evidence   `json:"locked,omitempty"`
	Also      []PackageAt `json:"also,omitempty"`
}
```

```go
// scan/internal/analysispacks/declared_facts.go
package analysispacks

type FactKind uint8

const FactWrites FactKind = iota + 1

func (k FactKind) String() string // "writes"
func (k FactKind) Credits() bool  // true for FactWrites

type DeclaredFact struct {
	Ecosystem string
	Package   string
	Versions  string
	Also      []FactPackage
	Namespace string
	Symbol    string
	Kind      FactKind
	Output    WritesOutput // FactWrites
	Source    string
	Check     FactCheck
	Limit     string
}

func (f DeclaredFact) ID() string

func FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss, FactMissDetail)
func DeclaredFacts() []DeclaredFact
func DeclaredFactsDigest() string

var declaredFactFiles = []struct {
	group string
	name  string
	rows  []DeclaredFact
}{
	{analysis.GroupPHP, "symfony", factsPHPSymfony},
	{analysis.GroupPHP, "twig", factsPHPTwig},
}
```

The skeletons fix the shapes. The bodies, the other types of [D-1](#d-1--what-01-builds-of-the-types) and the helper
names are the builder's.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every [start gate](#start-gates) and open question is answered, and the answers are in the run log.
- [ ] Criteria 1 to 23 and 10a hold, each with its evidence in the pull request.
- [ ] The script's output over both versions of both packages, and with `--controls`, is in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only. The summary line of `tools/prsize` stands beside the estimate, with the
      `pr-size` block for the generated page.
- [ ] The number of rows for each kind and group is stated: `writes`, `php`: 7.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The review passes ended as [review passes](../../../standards/pr-process.md#review-passes-run-in-series) says.
- [ ] The issue of criterion 22 is linked. Both indexes name the state. The pull request is a draft and links this page.

## 10. Open questions

The plan has [every decision for the owner](implementation-plan.md#decisions-for-the-owner) once. Those that block 01 are
its [start gates](#start-gates). These questions are this contract's own.

**None is open.** Three questions of the first draft are settled:

| Question | Settled by |
| --- | --- |
| The packages for the check | They are on the computer: [the folders of the check](#the-folders-of-the-check). A download is [decision 20](implementation-plan.md#decisions-for-the-owner), the fallback only |
| Rule 8 of the validation | Confirmed in [S2](implementation-plan.md#s2--the-lookup). Extended to `Also` entries after review pass 1 |
| The reason for a missing `Also` package | `no_version`, in [S2](implementation-plan.md#s2--the-lookup) |

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "01", appended and never rewritten: the standards that were
checked, the answers to the start gates and to section 10, the folders used for the check with the installed versions,
the script's output, the phase results with their commands, deviations, the mutation checks, the verifier's report, and
each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 01 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Branch: scan-declared-facts-01-table, created from the tip of scan-declared-facts-plan
(or from the base that section 3 of the contract names, if the lead of the initiative says that 07 was built first).
Verify pwd, the branch, git status and git worktree list first. Use no other worktree, clone or copy.

Contract: .zazz/specifications/initiatives/scan-declared-facts/01-table-and-lookup.md. Read it end to end. You have
not read the proposal: the contract links the sections that you need, and section 1 lists them in order.
Required reading before any code: AGENTS.md, .zazz/standards/design-principles.md (its four principles and five
questions bind this work), .zazz/standards/agent-execution.md, then section 1 of the contract. Then read section "01"
of .zazz/ephemeral/scan-declared-facts-run-log.md, if it exists.

1. Stop if a start gate of section 3 has no answer. The lead gives you the two absolute paths of the folders of the
   check: read both vendor/composer/installed.json files first and compare the versions with the contract. Use the
   folders read only. Log the answers.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first. The check against the real packages comes first. Tracking is the run
   log only.
4. You build a table and a lookup that nothing calls yet. Change no existing Go file, test, fixture or golden file.
   The lookup has no branch on a language, an ecosystem name or a package name. A row holds data only.
5. You may give the check script, or the renderer of the page, to one agent (model: Sonnet) after TestFactFor is
   green. Pass the model explicitly, start the agent's description with "[sonnet]", name
   .zazz/standards/design-principles.md as required reading in its brief, give it no checkout of its own, and list
   every agent you started with its model in the run log and in your report.
6. No paid model call. No download unless the owner said yes to decision 20. No force push. Do not merge.
7. Halt on any condition of section 5 and report it.
8. Run the mutation checks of section 7 and the checks of section 9.
9. Start a verifier (model: Opus) that did not write the code, with the description "[opus] verifier 01":
   "Verify deliverable 01 of Declared facts against section 6 of its specification. Required reading:
   .zazz/standards/design-principles.md and the specification. Run the test or command of each criterion yourself.
   Take one condition of FactFor out in a scratch copy of the function, see the named case fail, and restore it.
   Compare the diff with section 3. Change nothing in the checkout. Return PASS or FAIL for each criterion with
   evidence."
10. Open a draft pull request against the base. Title: "[ANALYSIS+DOC] Declared facts 01: the table and the lookup".
    Give the evidence for each criterion, the script's output, the mutation list, the row count and the pr-size
    block. The independent review passes (model: Fable) are started by the lead of the initiative, not by you.
```

## 13. Implementation and review change log

**2026-12-28, review pass 1 and the reconciled plan** (one independent reviewer, model: Opus; repaired by the author,
model: Fable, on the lead's instruction). Before approval and before any build.

| Finding | Section | Change | Reason |
| --- | --- | --- | --- |
| S1A-01 | D-7, criterion 19 | P1 refuses `preserves_safety`; P3 renders the `raw` form; a fourth control | A filter with that option alone wrote markup unescaped on `twig/twig` 3.31.1 |
| S1A-02 | D-1, D-4, D-5 rules 8 and 9, D-6, D-7, criterion 18 | `FactPackage.Checked`; rule 8 covers `Also`; the script exits with 2 when a checked version of an `Also` entry is not reached | The range of `symfony/form` could go unchecked without a failing test |
| S1A-03 | Start gates, the folders of the check, halt 2, section 10 | The two folders are the source of the check, read only; decision 20 is the fallback | The packages are on the computer. Verified again from both `installed.json` files |
| S1A-04 | D-2 step 5, criterion 10 | The version of an `Also` package loses its `v` too | Two builders could have saved different words |
| S1A-05, the lead's ruling | D-1, D-2, the seam, criterion 10a, section 8 | `FactFor` has a fourth result, `FactMissDetail`. The row is empty with every miss | 05 must name the failing package, and a row beside a miss could be credited by mistake |
| S1A-10 | D-5 rule 12, the seam, start gates | A bad list for rule 12; decision 25 for the table of counts | Each rule has a bad case |
| The reconciled plan | Section 10 | No open question | S2 settles two, the folders the third |
