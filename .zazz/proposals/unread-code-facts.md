# Declared facts: one checked table for code that the scanner does not read

**Proposal · 2026-12-27, fourth version, after two independent reviews · goals, outcome and
decisions updated 2026-12-28 · Code Scan.** The first slice of the plan is built and in review.
The design of this page is not built as written: the plan replaced its order and its first
slices. The work is planned as the
initiative [Declared facts](../specifications/initiatives/scan-declared-facts/index.md), and its
[plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md)
governs the order, the deliverables and the file names. This page is the record of
the goals, the options and the evidence. The owner asked on 2026-12-27 for "a txt file or table to deal with these
situations in a more general and flexible way across language". The proposal's
[implementation plan](unread-code-facts-implementation.md) is the design reference. The counts come from the
[inventory](../evaluation/unread-code-facts-inventory.md), which was read at `f726a044b`.

**The state of 2026-12-27.** #788 and #856, called drafts below, were merged on 2026-12-28.
Every existing package, type, function and path named here was checked on `stage` at
`3fe716b27`. [#786](https://github.com/zazzcode/zazzles/pull/786) and
[#779](https://github.com/zazzcode/zazzles/pull/779) are merged there. Two drafts are not. The
Twig reader of [#788](https://github.com/zazzcode/zazzles/pull/788) was checked on the branch
`fix-785-php-emitted-twig-markup` at `31f505985`: `twig_write.go`, `twig_layout.go`,
`twig_template.go` and their tests in `scan/internal/langphp`, and the names `twigDeclared`,
`twigRender` and `symfonyProject.requires`. [#856](https://github.com/zazzcode/zazzles/pull/856)
is stacked on it and has the approved change of eight test expectations. It was read at
`f4b347c5c`.

## Outcome

**The state on 2026-12-28: the work is planned as two tracks, "centralize first, tighten
second". The first slice is built and in review. Nothing is merged.**

- **Decided by the owner, 2026-12-27: the format is typed rows in Go.** In the owner's words:
  "Typed rows in Go seem like the best solution". The reason: the rows ship with the scanner,
  live in this repository and change only through a pull request. No end user edits them. A
  YAML file is kept for one later use only, a file of the scanned project, if the owner ever
  allows one ([the options](#the-options-that-were-weighed)).
- **Decided by the owner, 2026-12-28: one rows file for each language.** In the owner's words:
  "and we would have a file (Go data structure) for each language". This supersedes the files by
  package family that this page first proposed
  ([the files](#the-files-their-size-and-the-lookup)).
- **Decided by the owner, 2026-12-28: centralize first, tighten second.** This is
  [the approach of the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-approach-centralize-first-tighten-second).
  Track 1 moves the names that the readers hold into the rows files, as they are, with no change
  of a scan. Track 2 changes behavior, one small change at a time, each with the records that
  moved. It replaces two earlier orders: [the first slice](#the-first-slice-and-the-trial) of
  this page, seven Twig rows proven by `composer.lock`, and a "small core" of PHP builtins that
  the owner had approved earlier on the same day. The first slice is now
  [the command calls of Python](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-first-slice-the-command-calls-of-python).
  The Twig path is [deferred](../specifications/initiatives/scan-declared-facts/implementation-plan.md#deferred).
  The proof for a PHP builtin ([#809](https://github.com/zazzcode/zazzles/issues/809)) is no part
  of the plan: the owner moved it to
  [a Feature issue](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-php-function-lookup-is-a-feature-issue).
- **Decided by the owner, 2026-12-28: a checked row with a proven origin may credit.** This is
  decision 1 of this page, answered yes under
  [the four conditions of the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-rule-on-crediting).
  The owner added a requirement: no row that can credit ships before the report says
  [what the Protected rests on](../specifications/initiatives/scan-declared-facts/implementation-plan.md#what-a-protected-rests-on).
- **Decided by the owner, 2026-12-28: judged scans.** Scans of the sample set with
  `gemini-decision-1` are approved for the baseline and each checkpoint, with the list and its
  ceiling that the plan records. Another provider or model still needs approval.
- **The twelve decisions of this page:** 1, 4 and 10 are answered. The others wait with work of
  track 2 or with the deferred Twig path. None is open and blocking
  ([the table](#decisions-for-the-owner)). The questions that are open today are those of the
  contracts, and [the plan lists them](../specifications/initiatives/scan-declared-facts/implementation-plan.md#needed-now).
- **What governs now.** The initiative's [index](../specifications/initiatives/scan-declared-facts/index.md),
  [plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md) and
  contracts hold for order, scope, deliverables and file names. The plan and the contracts are
  in review and not yet approved.

## Goals

The quotes are the owner's words of 2026-12-28, with the spelling corrected. Goal 2 is this
proposal's [safety rule](#the-safety-rule). Judge the work against all four: goal 3 alone does not
show why it is built.

1. **Centralize the names.** "I also do not want any library or function names hard coded", and
   "the idea was to centralize 'names' for functions and libraries in the Go data structure
   instead of scattered through the code". The names of functions, libraries, frameworks and
   builtins stand in one Go data structure, with one rows file for each language. No new
   hard-coded name is added to a reader.
   - *Measure:* hard-coded names in each reader, at the base and after each deliverable: the plan's
     [centralization metric](../specifications/initiatives/scan-declared-facts/implementation-plan.md#centralization).
     The inventory's first count is 1,849 occurrences at 390 places.
   - *Limit:* a name can be moved more easily than it can be checked, and well under half of the
     counted occurrences stand in tables today
     ([where the approach is weak](../specifications/initiatives/scan-declared-facts/implementation-plan.md#where-the-tag-approach-fails-or-is-weak)).
     Inputs, entries, access rules and data models of frameworks were
     [outside this proposal](#what-this-proposal-does-not-cover). The plan moves them late in
     track 1, each with a category that the owner sees.
2. **Credit a protection only when it is proven:** a proven origin and a checked row, never a
   spelling. It rests on [decision 1](#decisions-for-the-owner), which the owner answered yes on
   2026-12-28.
   - *Measure:* the listed wrong credits are repaired, each with a test:
     [#809](https://github.com/zazzcode/zazzles/issues/809), which now follows the Feature issue
     on the PHP function lookup, and the parts of
     [#860](https://github.com/zazzcode/zazzles/issues/860) and
     [#861](https://github.com/zazzcode/zazzles/issues/861) that
     contract 08 of the first plan named. That contract is not in the tree and can be read in git at
     `75f739b9a` as `.zazz/specifications/initiatives/scan-declared-facts/08-php-builtin-rows.md`.
     The plan writes it anew when that item of track 2 starts.
3. **Improve the findings.** "The goal of this work is to improve our scan findings metrics", and
   "we have to demonstrate this new feature improves finding quality". True positives, the
   accuracy of Protected and false positives hold or improve on the sample applications.
   - *Measure:* judged scans at
     [the checkpoints](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-checkpoints).
   - *Size:* small on these samples. In [the census](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-gap-census)
     33 of 985 Review records name a library or builtin call in their blocking evidence, and for
     29 of the 33 the policy did not stop on it. So the number is an upper bound. Most missed
     weaknesses are of a kind with no check in that language, which no row adds.
4. **Stay general.** "Our goal is to be better than commercial scanners and also be as general as
   possible so we do not need explicit support for frameworks, drivers, etc by leveraging the
   capability of the decision model." The general rule comes first, and the table is the last
   layer: a row stands only where the general rule cannot do the job without a name.
   - *Measure:* arm M of [the trial](#the-first-slice-and-the-trial) compares the table with the
     model reading the source. The plan runs it first with the DOMPurify demonstration. The
     [scanner comparison](../../docs/scan/scanner-comparison.md) covers Semgrep CE, OpenGrep,
     Bearer and CodeQL.

## Contents

- [Outcome](#outcome)
- [Goals](#goals)
- [Recommendation](#recommendation)
- [Decisions for the owner](#decisions-for-the-owner)
  - [Decision 1 in full: a credit from code that was not read](#decision-1-in-full-a-credit-from-code-that-was-not-read)
- [General code and library-specific facts: the balance](#general-code-and-library-specific-facts-the-balance)
- [Does a new library need reader code?](#does-a-new-library-need-reader-code)
- [Why this did not exist before](#why-this-did-not-exist-before)
- [Where it applies and how it fits the architecture](#where-it-applies-and-how-it-fits-the-architecture)
  - [Where it applies](#where-it-applies)
  - [Which languages it serves](#which-languages-it-serves)
  - [The path of a fact through the scan](#the-path-of-a-fact-through-the-scan)
  - [From a name to its package](#from-a-name-to-its-package)
  - [The files, their size and the lookup](#the-files-their-size-and-the-lookup)
  - [What it sits beside and what it replaces](#what-it-sits-beside-and-what-it-replaces)
  - [What each reader can prove today](#what-each-reader-can-prove-today)
  - [Three defects of this session, before and after](#three-defects-of-this-session-before-and-after)
- [The safety rule](#the-safety-rule)
- [What a row holds](#what-a-row-holds)
- [Changes to standards and architecture documents](#changes-to-standards-and-architecture-documents)
- [The options that were weighed](#the-options-that-were-weighed)
- [The first slice and the trial](#the-first-slice-and-the-trial)
- [The vuln-symfony sample: 15 escaped Twig fields](#the-vuln-symfony-sample-15-escaped-twig-fields)
- [The five questions](#the-five-questions)
- [Risks, and who sees a failure](#risks-and-who-sees-a-failure)
- [What we tried and what failed](#what-we-tried-and-what-failed)
- [What this proposal does not cover](#what-this-proposal-does-not-cover)
- [Not checked](#not-checked)

## Recommendation

**The purpose,** in the owner's words: "a flexible place to define libraries and allow us to
generalize and add easily but not hard code library names throughout the code". One place holds
what the scanner knows about libraries. The readers ask it through one lookup, and they no
longer name libraries in their own code.

**Build one table of declared facts as typed rows in Go, in `scan/internal/analysispacks`.** A
**declared fact** is one checked statement of a closed kind about a symbol that the scanner does
not read: a function of a package, a class of a framework, a builtin of the language.

- **The format: typed rows in Go. The owner decided this.** The deciding fact: the rows ship
  with the scanner, live in this repository and change only through a pull request. No end
  user edits them. So a file format would have no second reader, and Go gives four things for
  free. The compiler closes the
  vocabulary: an unknown kind, a misspelled field or a wrong type does not build. A row names an
  operation contract as a Go constant, so a rename breaks the build. It is the form that the 91
  operation contracts and the 33 protection forms already have. No loader, no schema and no
  quoting rules have to be built and kept right.
- **Where the rows live.** One file is shared by all languages: `declared_facts.go` holds the
  kinds, the row type and the lookup. The rows stand beside it in one file for each language:
  `declared_facts_php.go`, `declared_facts_javascript.go`, `declared_facts_python.go` and
  `declared_facts_java.go`. The owner decided this on 2026-12-28.
- **What a row holds.** The package as the manifest writes it, the module as an import names it,
  the version range that was checked, the namespace and the symbol, one of ten kinds with the
  fields of that kind, the source and the check. [The fields](#what-a-row-holds) are below.
- **How a name finds its row.** The reader hands the lookup what it really has at the place: the
  name, and its proof for where the name comes from. The lookup finds the row and asks the
  reader whether the owning project locks the row's package. The reader never needs the row to
  ask for it. [From a name to its package](#from-a-name-to-its-package) has the steps.
- **Who changes it, and how a change is checked.** A pull request adds a row. The compiler checks
  its form. One test checks the rules that the compiler cannot. Generated programs check that
  the row binds by where the name comes from. A row that credits a protection carries its source
  and its check against the real library. A person who does not read Go reads the generated
  page `docs/scan/declared-facts.md`, as [protection forms](../../docs/scan/protection-forms.md)
  is generated today.
- **The safety rule.** A fact that only adds a record needs the origin of the name. A fact that
  credits a protection needs the origin proven at that place, a locked version inside the
  checked range and a check against the real library. It never comes from a model answer at scan
  time or from a file in the scanned project. Without a proven origin or without a row the
  result is as today: `unknown` with a gap.
- **No table moves as a whole.** Today's name tables do not always mean what a kind means. Each
  name is classified again against the meaning of the kind and checked against the library or
  the language. A name that does not fit stays where it is, with the reason.
- **Today's credits are listed, not hidden.** Every place in a reader that credits today from
  unread code stands in one list of "known exceptions, not yet proven", with what happens to
  it. A new name that credits is added only as a row.
- **The first slice. Superseded 2026-12-28** by
  [the first slice of the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-first-slice-the-command-calls-of-python),
  the command calls of Python. As first recommended, it
  builds the table, the lookup and the reading of `composer.lock`, with
  seven rows: what seven Twig filters and functions of `twig/twig` and `symfony/twig-bridge`
  write. Both packages are on this computer at two versions. The slice changes no status and no
  expectation of a test. The reader's own list stays as the fallback, because a project
  without a lock file would lose credits without it, and the owner decides that with a count.

A YAML file in the binary was weighed and not chosen. YAML has one later use: a file of the
scanned project under `.zazzles/policies/`, if the owner allows one. Such a file may only add
records. [The options](#the-options-that-were-weighed) have the reasons.

## Decisions for the owner

Each decision is one question with a yes or a no. The last column names the section to read
first. The format is not in the list: [the owner decided it](#outcome).

**The second column is the state on 2026-12-28,** from the plan's
[decisions for the owner](../specifications/initiatives/scan-declared-facts/implementation-plan.md#decisions-for-the-owner).
"Waits" means that nothing that is built now needs the answer. The other columns are as first asked, with
[the slice numbers of this page](#the-first-slice-and-the-trial). The plan has added decisions of
its own, and it governs what is asked next.

| # | State | Question | Recommendation | If yes | If no | Read first |
| ---: | --- | --- | --- | --- | --- | --- |
| 1 | **Answered 2026-12-28: yes,** under [the conditions of the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-rule-on-crediting) | May a checked row credit a protection from code that the scanner did not read? | Yes | The seven crediting kinds are built. One sentence of `tracing.md` and one of `scan-design.md` are rewritten | The table holds only the three kinds that add a record. No slice of this plan is built as written | [Decision 1 in full](#decision-1-in-full-a-credit-from-code-that-was-not-read) |
| 2 | Waits with the deferred Twig path | Is the lock file of the project that owns a template enough proof for a name that has no import, such as a Twig function? | Yes | Slice 1 reads `composer.lock`. When two locked packages have a row for one name, there is no fact. A package without a row that registers the same name is a stated limit | A Twig function or filter of a package can never get a crediting row. Such names stay in the reader as known exceptions | [From a name to its package](#from-a-name-to-its-package) |
| 3 | Waits with track 2. The DOMPurify rows assume yes for themselves | Must a crediting row of a package have a locked or exact version of the project, as a rule? | Yes | A row never credits on a range. What happens to the credits that a project without a lock file has today is decision 7 | A row credits whatever version the project has. The checked range of a row then means nothing | [The safety rule](#the-safety-rule) |
| 4 | **Answered 2026-12-28: no.** The first slice is the command calls of Python, in the approach "centralize first, tighten second" | Is slice 1 the first thing to build: the table, the lookup, the reading of `composer.lock` and seven Twig rows, with no change of a status? | Yes. **Superseded** by [the first slice of the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-first-slice-the-command-calls-of-python) | A session builds it when #788 and #856 are merged | Nothing is built. The owner names another first step | [The first slice and the trial](#the-first-slice-and-the-trial) |
| 5 | Waits with the deferred Twig path | May the kind `writes` be the first kind, although only the PHP reader has names for it today? | Yes | The contract of slice 1 records the exception, with the second reader that is expected | The first slice must be a kind with names in two languages, such as `encodes`. The Twig names stay in the reader | [`writes` in the plan](unread-code-facts-implementation.md#writes) |
| 6 | Waits with the plan's contract for what a Protected rests on, which brings the saved field | May slice 1 add two lines to the existing test `TestArchitectureBaseline`, so that its report digest is taken without the two new saved fields? | Yes | The golden file of that test does not change, and no expectation changes | Slice 1 stops before it starts: how the table is saved needs another decision | [Slice 1 in the plan](unread-code-facts-implementation.md#slice-1-the-table-the-lookup-and-the-lock-file-proof) |
| 7 | Waits with the deferred Twig path | Shall the removal of the reader's own list for the seven names (slice 2) wait for the count of slice 1 and a decision of its own? | Yes | Slice 1 keeps today's credits. The owner then sees how many credits rest on a spelling alone, and decides slice 2 | Slices 1 and 2 are one change. A project without a lock file loses the credits of these seven names at once, without a count | [The first slice and the trial](#the-first-slice-and-the-trial) |
| 8 | Waits with the deferred Twig path | May slice 3 change two existing tests, in a draft of its own with the test change alert? | Yes | `TestTwigMarkupFunctions` and `TestTwigGeneratedPages` get a `composer.lock` in their files. The two Encore names become checked rows | The two names stay in `twigMarkupFunctions` for good, as a known exception | [Slice 3 in the plan](unread-code-facts-implementation.md#slice-3-the-two-encore-rows) |
| 9 | Waits with the deferred Twig path | May the source of `symfony/webpack-encore-bundle` be downloaded? | Yes | Slice 3 can check its two rows. Arm M of the trial has 30 names | Slice 3 cannot be built. The same as a no to decision 8 | [Slice 3 in the plan](unread-code-facts-implementation.md#slice-3-the-two-encore-rows) |
| 10 | **Answered 2026-12-28: yes.** The plan runs its first arm with the DOMPurify demonstration | May arm M of the trial spend 56 paid requests on `gemini-decision-1`, after slice 1? 60 with a yes to decision 9 | Yes | The table is measured against the general method: the model that reads the source of the called function | Only the offline arms run. The table is not compared with the model | [The first slice and the trial](#the-first-slice-and-the-trial) |
| 11 | Later. Blocks nothing | May a project later add a file of its own under `.zazzles/policies/`, for kinds that only add a record? | Later, when a project needs it | The mapping in the plan is built then. A file of a scanned project never credits a protection | Facts come only from this repository | [The options that were weighed](#the-options-that-were-weighed) |
| 12 | Waits with the first checked crediting row, which rewrites the two sentences. The list of known exceptions of the first plan is not built | Is the proposed wording for the standards and the architecture documents approved? | Yes | Slice 1 applies it. It is true of the scanner from that day | Slice 1 cannot land: the standards would forbid what it builds | [Changes to standards and architecture documents](#changes-to-standards-and-architecture-documents) |

### Decision 1 in full: a credit from code that was not read

Two standards say today that code which was not read never leads to Protected.

`.zazz/standards/tracing.md`, section "How far to trace", point 4:

> **Code that was not read is shown as a limit**, and the result is then never Protected.

`.zazz/standards/scan-design.md`, section "Facts are true of the lines they cite":

> A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a record
> toward safe. Protected needs evidence the scanner read: code the scanner could not follow is
> shown to the model and bars Protected.

A crediting row does what these sentences forbid. It states what a function of a package or of
the language does, and the scanner did not read that function.

**The code does this already.** `htmlspecialchars`, `intval` and `md5` of PHP are code that the
scanner does not read, and `callValues` in `scan/internal/langphp/calls.go` gives `encoded`,
`numeric` and `non_content` for them. Six npm packages of the protection-form catalog
(`escape-html`, `he`, `entities`, `sanitize-html`, `dompurify`, `isomorphic-dompurify`) give
`encoded` or `sanitized` through `verifiedOutputProtection` in
`scan/internal/langjs/xss_protection.go`, and no line of those packages is read. The two
sentences and the code contradict each other today. The inventory lists every such place that
was found: 150 places with names of the crediting kinds, 19 more that a check of the code
added, and 293 places for the inputs, entries, access rules and data models of frameworks, of
which some credit
([the list](../evaluation/unread-code-facts-inventory.md#every-place-that-can-credit-from-a-name-of-unread-code)).

| The owner says | What follows |
| --- | --- |
| **Yes** (recommended) | The seven crediting kinds are built. The two sentences are rewritten, so that they say one rule and no exception stands beside a sentence that forbids it: what unread code does leads to Protected only through a declared fact, or at a place that the new standard lists as a "known exception, not yet proven". That list has every place that credits today. Nothing is added to it: a new name that credits is a row. The places leave the list slice by slice, and those that are no kind of the table stay on it for good |
| **No** | The table holds only the three kinds that add a record: `operation`, `render` and `trusted_markup`. No slice of this plan is built as written, because slices 1 to 7 all credit. The two Encore names of #788 cannot stay either. Today's credits from builtins and from the six packages still contradict the two sentences. Each must then be removed or go to the model as an open question, or the sentences must change after all. How many records would leave Protected was not measured |

The [proposed wording](unread-code-facts-implementation.md#the-two-sentences-that-the-decision-on-unread-code-changes)
for both sentences is in the plan.

## General code and library-specific facts: the balance

The owner asked: "will this allow us to have a balance of general code but library specific
functionality to improve accuracy?" Yes. The two parts are kept apart, and each does one job.

| Part | What it is | How often it changes | Example |
| --- | --- | --- | --- |
| **General code** | The shared rules and the ten kinds | Rarely. Each rule is written and tested once, for every language | "An escaped value is protected in HTML text, but not inside a script" |
| **Library-specific knowledge** | Rows | Often, and cheaply: a few lines and their check | "The npm package `escape-html` escapes its first argument for HTML text" |

**The general code makes every decision. A row only supplies a fact.** So accuracy improves by
adding rows, and the logic stays in one place.

**Accuracy improves in both directions.**

| Direction | Kinds that serve it | Example from this session |
| --- | --- | --- |
| **Fewer false positives:** a safe record is no longer in Review | `encodes`, `writes`, `contains`, `settled`, `independent`, `carries`, `stops` | With the two names of the Encore bundle, a Symfony sample that declares the bundle goes from 0 of 15 escaped Twig fields credited to 2 of 15 ([#788](https://github.com/zazzcode/zazzles/pull/788)). As rows they are slice 3. [The sample](#the-vuln-symfony-sample-15-escaped-twig-fields) says what is expected to bring 7 more back, and why 6 stay in Review |
| **Fewer misses:** a weak place gets a record, or is no longer called safe | `trusted_markup`, `operation`, `render` | A helper that returns a `SafeString` or a `Markup` object is credited as escaped today ([#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819), [#300](https://github.com/zazzcode/zazzles/issues/300)). A template text that is rendered in code has no record ([#801](https://github.com/zazzcode/zazzles/issues/801)) |

The check of a row also finds wrong credits. Reading today's PHP lists against the language
found three possible ones. The code and a run of the builtin show them, no scan reproduced
them, and the lead files them as issues: `md5($x, true)` returns raw bytes and is credited as holding no content,
`strip_tags($x, '<a>')` keeps the tag `a` with its attributes and is credited as sanitized, and
`array_search` returns a key and is credited as holding no content
([what the checks found](unread-code-facts-implementation.md#what-the-checks-found)).

Of the occurrences of names that the inventory counted, 729 at 150 places can move a record
toward Protected, and 1,120 at 240 places only add a record. The first group is the lever
against false positives. It is also the risk: a wrong Protected hides a weakness.

**Three rules keep the balance.**

1. **A row holds data, never logic.** No pattern, no condition, no special case. Behavior that
   no kind can express is a design question for a new kind, decided once for every language.
2. **The general rule comes first.** A row stands only where the general rule cannot do the job
   without a name. SQL is found from the statement text and needs no row for a driver.
3. **A row that credits a protection is proven,** with its source and how it was checked.

**The limit.** The table makes the good path easy. It does not enforce discipline by itself. If
kinds multiply, or rows start to encode behavior, the result is the old lists in a new place.
Two guards make that visible: a test that holds the number of rows for each kind and language
group, and the owner's review of every new kind.

## Does a new library need reader code?

**For most libraries, no. Rows are enough:** a sanitizer or encoder package, a call that sends
files or runs commands, a template helper that writes markup, a type that passes escaping. The
plan has the [checklist](unread-code-facts-implementation.md#checklist-add-a-library).

Reader code is still needed in five cases.

| Case | Example | Why |
| --- | --- | --- |
| A new kind of fact | "This call checks a signature" has no kind today | The shared rule that uses a kind is written once, for every language ([checklist](unread-code-facts-implementation.md#checklist-add-a-kind)) |
| The reader cannot yet prove where a name comes from | No reader reads `composer.lock` today. The Java reader reads no manifest. A Python name that only an `import *` gives | Binding is reading, and only the reader knows the scopes and imports of its language. [What each reader can prove today](#what-each-reader-can-prove-today) lists the gaps |
| The effect depends on an argument | The flags of `htmlspecialchars`, the options of `sanitize-html`, the filter of `filter_var` | A row holds what is true of every call that passes the arguments it names. The reader keeps reading such an argument, or the result stays unknown |
| New syntax | A new template engine, such as Blade. A language feature that the reader does not read, such as a named argument in PHP ([#798](https://github.com/zazzcode/zazzles/issues/798)) | A row describes a symbol. It cannot read a form of code |
| The routes and request inputs of a new web framework | A new router | Outside this proposal. The inventory counted 293 places with 957 occurrences there. Each kind of entry brings its input in its own way, so code for a kind of entry is allowed ([the general rule first](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)) |

## Why this did not exist before

Parts of it did. The 91 operation contracts and the 33 protection forms are data, the second
for JavaScript and TypeScript only. Issue [#329](https://github.com/zazzcode/zazzles/issues/329)
asks for one question in place of word lists. The standards say since 2026-12-16 that a library
name may only add precision. What did not exist is one place for every kind across every
reader, bound by where a name comes from. The evidence of this session supports two reasons,
and no more is claimed. Each name was added where it was needed, and nobody had counted them
until the inventory. And the pattern shows only across languages: this session compared each
bug across the readers, and found the same defect in more than one of them
([#808](https://github.com/zazzcode/zazzles/issues/808),
[#809](https://github.com/zazzcode/zazzles/issues/809)).

## Where it applies and how it fits the architecture

### Where it applies

The inventory counted names of unread code in the Go code of the four readers and the shared
core. A **place** is one function or one table. Each cell is places / occurrences of names, at
`f726a044b`. A name that stands at two places counts twice.

| Kind of fact | Families it serves | `langjs` | `langpy` | `langphp` | `langjava` | `parse` | Representative places today | Can a wrong fact move a record toward Protected? |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- | --- |
| `operation`: a call is an operation of one family | Every family: `sql`, `nosql`, `command`, `code`, `path`, `ssrf`, `redirect`, `deserialization`, `logging` | 97 / 437 | 38 / 246 | 59 / 295 | 11 / 28 | 2 / 2 | `storePackages` in `scan/internal/langjs/package_origin.go`, `pythonCommandOps` in `scan/internal/langpy/command.go`, `scriptBinding` in `scan/internal/langjava/code.go` | No. It adds a record |
| `render`: a call renders a template | `xss`, `code` (template injection), `path` | 16 / 52 | 6 / 26 | 2 / 5 | 1 / 2 | 0 / 0 | `jsTemplateEngines` in `scan/internal/langjs/code_redirect.go`, `frameworkCall` in `scan/internal/langpy/frameworks.go`, `templateBinding` in `scan/internal/langjava/template.go` | No. It adds a record |
| `writes`: what a function or filter of a template writes | `xss` | 0 / 0 | 0 / 0 | 2 / 67 | 0 / 0 | 0 / 0 | `twigMarkupFunctions` and `callWrite` in `scan/internal/langphp/twig_write.go` (draft #788) | **Yes** |
| `trusted_markup`: a value that passes escaping | `xss` | 3 / 13 | 3 / 9 | 2 / 5 | 0 / 0 | 0 / 0 | `handlebarsSafeString` in `scan/internal/langjs/xss_protection.go`, `pyTrustedHTMLName` in `scan/internal/langpy/calls.go` | No. It turns `unknown` into `raw` |
| `encodes`: a call escapes or sanitizes for a place of use | `xss`, `path`, `command`, `sql`, `redirect` | 9 / 17 | 3 / 5 | 2 / 12 | 0 / 0 | 0 / 0 | `verifiedOutputProtection` in `scan/internal/langjs/xss_protection.go`, `callValues` in `scan/internal/langphp/calls.go` | **Yes** |
| `independent`: a result cannot carry the text of the request | Every family that follows a value | 18 / 116 | 3 / 10 | 5 / 69 | 0 / 0 | 0 / 0 | `callValues` in `scan/internal/langphp/calls.go`, `call` in `scan/internal/langpy/calls.go` | **Yes** |
| `carries`: a result keeps the content of an argument | `path`, `deserialization`, `logging`, `redirect`, `xss` | 18 / 73 | 16 / 99 | 6 / 45 | 0 / 0 | 3 / 28 | `pyModeledPathCalls` in `scan/internal/langpy/path.go`, `PHPBuiltinContentEffect` in `scan/internal/analysispacks/php_effects.go`, `pathTransformKinds` in `scan/internal/parse/path_claims.go` | **Yes**. It removes the other arguments and a gap |
| `stops` and `contains`: a call does not return; a call keeps a path inside a directory | `path`, and every family with a check | 30 / 69 | 9 / 36 | 11 / 29 | 0 / 0 | 1 / 3 | `pythonExitCalls` in `scan/internal/langpy/guard_lang.go`, `pathCall` in `scan/internal/langpy/path.go`, `attachImplicitGuards` in `scan/internal/langjs/path_guards.go` | **Yes** |
| `settled`: a value is decided before a request arrives | `path`, `upload`, `redirect`, `ssrf` | 6 / 14 | 4 / 16 | 4 / 21 | 0 / 0 | 0 / 0 | `constantPathValue` in `scan/internal/langjs/path_modeled.go`, `pyConstantPath` in `scan/internal/langpy/path_guards.go` | **Yes**, together with another fact |
| **All** (390 places, 1,849 occurrences) | | 197 / 791 | 82 / 447 | 93 / 548 | 12 / 30 | 6 / 33 | | 150 places with 729 occurrences can. 240 places with 1,120 cannot |

- **Occurrences, not different names.** At 357 of the 390 places the script holds the names:
  their 1,604 occurrences are 1,005 different spellings. The other 33 places hold names of
  several kinds in one function and were counted by hand, 245 occurrences, and their names were
  not compared. So the number of different names is between 1,005 and 1,250.
- **The kind in this table is a reading of the file and the function,** not of each name. A
  place in the column `independent` does not prove that each of its names means what the kind
  means. `jsIndependentResults` in `scan/internal/langjs/call_effects.go` is counted there with
  56 names, and it means something else: see
  [what it sits beside](#what-it-sits-beside-and-what-it-replaces).
- The inventory counts `stops` and `contains` in one group with the checks. Of its 51 places, 9
  name a call that ends the request, 1 names a root that a framework enforces, and 41 name a
  check. What a check accepts is not a kind: the model decides that.

**Where it does not apply.** Request inputs, entries, access rules and data models of frameworks
(293 places, 957 occurrences) stay code. The words of a grammar and of public standards (201
places, 686 occurrences) stay with the readers. What the general rules already find without a
name stays as it is: SQL by its statement text, the project's own code, and a package with a
closed question
([the order of decisions](../standards/general-detection.md#when-something-is-not-detected)).

### Which languages it serves

The owner asked whether it applies "to Java and PHP mostly". It does not: it serves every
supported language, and JavaScript has the most names.

| Reader | Places | Occurrences | What that means |
| --- | ---: | ---: | --- |
| JavaScript and TypeScript | 197 | 791 | The largest share, and the most to gain |
| PHP | 93 | 548 | Second |
| Python | 82 | 447 | Third |
| Java | 12 | 30 | The smallest. The Java reader is young, and all its names add a record |
| Shared code | 6 | 33 | One table keyed by spelling holds names of JavaScript and Python together |

- **It is a solid addition for the supported languages as they are.** Every reader has names
  that credit, except Java.
- **Java starts on the table.** When support for Spring, JSP or Thymeleaf is added, their names
  are rows from the start, and the Java reader grows no lists of its own.
- **A future language needs one thing:** a reader that resolves imports and gives the lookup
  the name with its proof. Then every kind works for it, with no new code for a library.

### The path of a fact through the scan

```mermaid
flowchart TD
    Name["1. A reader meets a name at a place"] --> Ref["2. The reader says what it has:<br/>analysis.NameRef, the name and its proof"]
    Ref --> Lookup["3. analysispacks.FactFor(ref, kind):<br/>the row and the origin, or the reason for nothing"]
    Lookup -->|"nothing"| Unknown["unknown and a gap that names the callee<br/>and the reason"]
    Lookup -->|"a row"| Apply["4. The reader applies the fact to its values<br/>and hands them to the shared rule"]
    Apply --> Record["5. analysis.CandidateUse:<br/>the effect in the existing fields, the reference in declared_facts"]
    Unknown --> Record
    Record --> Saved["6. findings.json: declared_facts on the record,<br/>declared_fact_table for the run"]
    Saved --> Views["7. Report: one line. Request to the model: nothing new"]
    Saved --> Agent["8. Agent reader: accepts the fields, checks their structure"]
```

1. **A reader meets a name at a place.** This is in a language package: `callWrite` in
   `langphp`, `verifiedOutputProtection` in `langjs`, `frameworkCall` in `langpy`.
2. **The reader says what it has.** It fills an `analysis.NameRef`: the language group, the
   namespace of the thing, the module that an import names, the symbol, and the proof. The
   reader does not name a package. [The next section](#from-a-name-to-its-package) has the
   three proofs.
3. **One shared lookup.** `analysispacks.FactFor(ref, kind)` returns the row and an
   `analysis.NameOrigin` with the package and its version, or the reason why there is no fact.
   `scan/internal/analysispacks` owns it. That package imports `analysis`, `guidelines`, `lang`
   and two shared packages under `internal/`. It imports no reader and not `parse`. The readers,
   `parse`, `judge`, `pipeline` and `report` import it today. Nothing changes in these
   directions ([import directions](../architecture/README.md#language-adapters-and-the-shared-core)).
4. **The reader applies the fact and hands the result to the shared rule.** No shared rule
   changes. `writes` moves a `parse.HTMLPlacement`. `encodes` and `trusted_markup` set
   `analysis.XSSPath.Protection`, which `applyXSSPolicy` in `judge` reads. `contains`, `settled`
   and `stops` give the guards that `parse.FinishPathFlows` and `parse.ClassifyPathGuardAST`
   read, and then `applyPathPolicy`. `operation` and `render` give the `analysis.APIModel` that
   `analysispacks.Attach` selects components for. `carries` and `independent` change the
   `Dependencies` of the record.
5. **The record.** The effect stands in the fields that exist. One new optional field,
   `DeclaredFacts` on `analysis.CandidateUse`, lists every row that the reader used while it
   worked out what the record says, with the origin and the place of the call. It does not say
   that the result rests on rows alone. For a Twig field the list is by render call
   ([how a row reaches the record](unread-code-facts-implementation.md#how-a-row-reaches-the-record-of-a-twig-field)).
6. **The saved result.** `declared_facts` on the record and `declared_fact_table` for the run
   (version, digest, number of rows, and the count of misses for each reason) are additive, as `sensitive_field_entries` and
   `sensitive_fields` are. Both saved readers learn them in the same change
   ([saved records are contracts](../standards/scan-design.md#saved-records-are-contracts)).
   `scan-run.json` gets no new field.
7. **The report and the request.** The HTML and text views show in one line each declared fact
   that a record lists. The request to the decision model says nothing about it: a fact is saved,
   not sent ([keep proven facts in the record](../standards/decision-model-requests.md#keep-proven-facts-in-the-record)).
   Moving a name from code to a row changes no request byte.
8. **The installed Agent.** `agent/internal/codescan` accepts both fields and checks their
   structure. It does not know the table, and it shows nothing new in the first slice. If the
   Agent shows the field later, its meaning reaches a target application through the installer
   ([reaching a target application](../standards/scan-design.md#reaching-a-target-application)).

### From a name to its package

This is the centre of the design. The first independent review found it missing in the second
version. A name in the code does not say which package it belongs to. `yaml.safe_load` is the
package `PyYAML`. A Twig filter `length` has no import at all. So the lookup must not need the
package to find the row.

**The reader hands in only what it has.** One of three proofs:

| Proof | The reader shows | It hands in | Example |
| --- | --- | --- | --- |
| `language` | No declaration of the project and no import can be meant at this place, so the name is the language's own | The bare name | `intval(…)` in PHP, `len(…)` in Python, `encodeURIComponent(…)` in JavaScript |
| `import` | An import that the reader resolved binds the name to a module outside the project, and nothing binds the name again before this place | The module as the import names it, and the name inside it | `from yaml import safe_load` gives the module `yaml` and the symbol `safe_load` |
| `locked` | The language has no import for this name, and the reader read every place where the project can define such a name | The bare name | A Twig function or filter |

With each proof the reader also hands in one function: "does the project that owns this file
lock or require this package, and at which version?". It answers from the lock file and the
manifest of that project.

**The lookup does the rest, in the same way for every language.**

1. It finds the rows for the language group, the namespace, the module, the symbol and the kind.
   A row carries both names: the **module** as an import names it (`yaml`) and the **package**
   as the manifest writes it (`PyYAML`).
2. A row of the language itself applies with the proof `language` or `import`. It needs no
   version.
3. For rows of packages, the lookup asks the reader's function about each row's package.
   Exactly one package must be locked or required. None: no fact. Two: no fact, because the
   scanner cannot tell which package provides the name. It never guesses. One case needs no
   package: an adding row for an imported name, because the import names the module.
4. A crediting row also needs a version that is locked or exact, inside the checked range. A
   row can name a second package whose code the fact rests on, such as `send` for
   `express`: that one must be locked inside its own range too.
5. The lookup returns the row and the origin, or the reason for nothing. The reader writes the
   reason into the gap, so a person sees why a credit is missing.

Three examples, each from the name to the fact:

| At the place | The reader hands in | The lookup | Result |
| --- | --- | --- | --- |
| `{{ items\|length }}` in a Twig page | `php`, `template_filter`, no module, `length`, proof `locked` | One row has this name: `twig/twig`. The reader's function says: locked at `v3.21.1`, which is inside the range | The fact `writes`, and an origin with `composer`, `twig/twig`, `3.21.1` and the line of `composer.lock` |
| `escapeHtml(x)` after `const escapeHtml = require('escape-html')` | `js`, `function`, module `escape-html`, `default`, proof `import` | One row has this module and symbol: the package `escape-html`. Locked at `1.0.3` | The fact `encodes` |
| The same Twig page in a project without `composer.lock` | The same | The row exists. The reader's function has no version | No fact. The reason: the version is not known |

[What each reader can prove today](#what-each-reader-can-prove-today) says which of the three
proofs each reader has, and what is missing.

### The files, their size and the lookup

**One rows file for each language** (owner, 2026-12-28: "and we would have a file (Go data
structure) for each language").

| File | Rows of |
| --- | --- |
| `declared_facts_javascript.go` | JavaScript and TypeScript, which are one group: they use the same npm packages |
| `declared_facts_php.go` | PHP and its Composer packages |
| `declared_facts_python.go` | Python and its PyPI packages |
| `declared_facts_java.go` | Java and its Maven packages |

A file is made with the first row of its language. Inside a file the rows stand by package, with
the language's own library first. The package name inside a row is the truth.

**Superseded 2026-12-28:** a second level of files by package family, such as one for Twig and
one for Express. Its reason was a small diff and fewer collisions between two authors. The
owner's layout gives one place to look for each language.

**The size.** The inventory has 1,849 occurrences, of at most 1,250 different names. At three to
five lines for a row that is an upper bound of about 4,000 to 6,000 lines over the four files,
if every name moved. They do not: no table moves as a whole, names that do not fit a kind stay,
and the 1,008 occurrences of operations move last or never. Three things keep the table small:
a row only where the general rule cannot do the job without a name; no row for one sample
application; and `TestDeclaredFactsCount`, which holds the number of rows for each kind and
language group, so that growth is visible in review. The owner's layout is one rows file for
each language, and the plan sets no size at which a file is split.

**Performance.** The rows are compiled into the binary. On the first lookup they are put once
into a map in memory, keyed by language group, namespace, module, symbol and kind. A lookup is
then one map read and, for a row of a package, one question to the reader about a lock file
that the reader has already parsed. A few thousand rows cost microseconds and a few hundred
kilobytes. A scan spends its time on parsing source files. No special file structure is needed.
Two rows may share a key only when they are of different packages, and `TestDeclaredFactsValid`
fails on any other double.

### What it sits beside and what it replaces

| Data that exists | Where | What happens | When |
| --- | --- | --- | --- |
| 91 operation contracts (`analysis.APIModel`) | `scan/internal/analysispacks/contracts.go` and 13 more files | Stay. A row of the kind `operation` names a contract as a constant | Never moves |
| 33 protection forms | `scan/internal/analysispacks/protection_forms*.go` | Stay: a form is a repair shape with an example, not a fact about a symbol. The symbols of its six library rows that pass the check are also rows | Slice 5 |
| The contracts of an operation known by its name, and the two closed questions | `scan/internal/analysispacks/named_operation.go`, `unread_calls.go` | Stay. They judge the adding kinds at scan time | Never moves |
| `guardSemantics`: what a check accepts | `scan/internal/analysispacks/guard_contracts.go` | Stays. It is text for the model | Never moves |
| `storePackages`: a package and its query language | `scan/internal/langjs/package_origin.go` | Moves into the table as a package row of `operation` | With the first second package |
| `twigMarkupFunctions`: the two Encore names | `scan/internal/langphp/twig_write.go` (draft #788) | Stays exactly as the draft has it | Until slice 3 |
| `PHPBuiltinContentEffect`: 6 names | `scan/internal/analysispacks/php_effects.go` | Four names become rows of `carries`. `array_shift` stays: it changes its argument, and no kind says that. `strrpos` stays: it returns a position, not content | Slice 4 |
| `php_builtins.txt`: PHP's own names | `scan/internal/langphp/php_builtins.txt` | Stays. It is the list that the proof `language` uses | Never moves |
| `jsIndependentResults`: 56 names | `scan/internal/langjs/call_effects.go` | **Stays, and is not the kind `independent`.** It means "this call reads no request source of its own". The flow asks it only for a call that already has no dependencies, to leave out the gap `unknown_call_result`. It never drops a dependency. `JSON.stringify` is in it, and `JSON.stringify({a: "<script>"})` keeps `<script>` | Not in this proposal |
| `conversionCallees`: 6 names | `scan/internal/langjs/document_operand_checks.go` | **Stays.** It means "the result is no object", for a query operand. No kind says that | Not in this proposal |
| `phpTextFunctions`: 41 names | `scan/internal/langphp/twig_given.go` (draft #788) | **Stays.** It means "the result is text and never a `Twig\Markup` object", so that the fields after such a value keep their place. No kind says that. It is on the list of known exceptions | Not in this proposal |
| `pathTransformKinds`: a kind by the last member name | `scan/internal/parse/path_claims.go` | The receiver is bound by origin and not by its spelling. A row has no field for the shape of a path transformation yet, so the slice needs that decision first | Slice 7 |
| The sensitive-fields policy | `internal/sensitivefields`, `.zazzles/policies/sensitive-data-fields.yaml` | Stays as it is. It is a file of the project, and it only adds records | Never moves |

### What each reader can prove today

Each reader gets one function that fills the `analysis.NameRef` for a name, and one call of the
lookup. Every place that credits a name uses them. The table says what exists for each proof,
with the function, and what is missing.

| Reader | `language` | `import` | `locked`, and the version of a package |
| --- | --- | --- | --- |
| JavaScript and TypeScript | Yes: `unboundBuiltin` and `callResolution` in `scan/internal/langjs/call_index.go`. Missing: `shadowed` does not see a destructured name, a `catch` name and four more forms ([#808](https://github.com/zazzcode/zazzles/issues/808)) | Yes: `sourceModule.imports` with `shadowed` and `bindingReassigned` | With three limits: `resolvePackage` in `scan/internal/langjs/package_manifest.go` reads `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock` and `package.json`. It gives a declared range as it is, so the caller must refuse it. It finds a package inside another package neither for pnpm nor for npm, which a row with a second package such as `send` needs. Slices 5 and 6 do this work. No JavaScript name needs the proof `locked` in this plan |
| PHP | Partly: `builtin` in `scan/internal/langphp/calls.go` reads the functions of the same file only. The arms that give `non_content` ask nothing at all ([#809](https://github.com/zazzcode/zazzles/issues/809)). `phpBuiltinEffectName` in the same file is stricter and is the base | Classes through `use`: not needed before a later slice | **Missing.** Nothing reads `composer.lock`. The draft #788 adds `symfonyProject.requires` in `scan/internal/langphp/symfony_project.go`: the `require` section of `composer.json`, for a Symfony project only, with ranges. `twigExtensions` on `stage` and `twigDeclared` in the draft read what the project defines. Slice 1 adds the reading of `composer.lock` |
| Python | Yes for a bare builtin: `builtin` on `pythonFlow` in `scan/internal/langpy/calls.go` | Yes: `qualifiedRaw` on `pythonFlow` and `qualified` on `pythonSet`. Missing: a check of the scope for every form of a name; the open draft [#781](https://github.com/zazzcode/zazzles/pull/781) has one (`nameAt`) | **One package only.** `pythonPackageVersion` in `scan/internal/langpy/package_versions.go` reads `requirements*.txt`, `poetry.lock` and `uv.lock` for PyYAML. Slice 6 makes it read any package |
| Java | Through an import of a class of the JDK | Yes: `resolve` on `source` in `scan/internal/langjava/source.go` gives the full class name | **Missing.** No `pom.xml` and no Gradle file is read. So Java can use adding rows, and no crediting row of a package. It has no crediting name today |

The [plan](unread-code-facts-implementation.md#binding-in-each-reader) has a worked example for
each reader, from the source line to the fact, and the slice in which each missing part is
built.

### Three defects of this session, before and after

| Defect | What the code does | Which step fails | With the table and the binding rule |
| --- | --- | --- | --- |
| The two Encore names ([#788](https://github.com/zazzcode/zazzles/pull/788)) | `twigMarkupFunctions` holds two function names and their package. The first draft counted them as exactly one element | Step 3: the fact was a little wrong, because the functions can write no element. Step 2 in the first draft: the name counted by its spelling | Prevented by the check against the library, not by the row type: a row of `writes` needs its source and its check. That check needs the bundle's source, so the two names become rows only in slice 3. Until then they stay as the draft has them |
| A project function with the name of a builtin ([#809](https://github.com/zazzcode/zazzles/issues/809)) | The arms of `callValues` give `encoded` for `htmlspecialchars` after `builtin`, which reads the same file only. The arms for `md5`, `is_numeric`, `count` and `is_file` ask nothing | Step 2: a declaration in another file of the namespace, or `use function`, is not seen | The proof `language` holds only when no scanned file declares the name in that namespace and no import binds it. Otherwise the project's function is read, and no row applies. This repairs calls. A guard such as `if (!is_numeric($v))` is repaired only when `guards.go` asks the same function |
| The framework root of `send_from_directory` ([#768](https://github.com/zazzcode/zazzles/issues/768)) | `pathCall` gave the guard `framework_root` when the directory was `app.config[…]` of any name spelled `app` | Step 2, for the directory: `app` was a parameter | The row of `contains` credits only together with a directory that the reader read as settled. The table does not repair this one: the binding rule does, as draft [#781](https://github.com/zazzcode/zazzles/pull/781) shows |

## The safety rule

**A declared fact may only add precision.** Without a row the record is still there, with
`unknown` and a gap that names the callee.

| The row | Kinds | Proof that the reader needs | Check that the row needs | From the model at scan time? |
| --- | --- | --- | --- | --- |
| Adds a record, a dependency or a `raw` | `operation`, `render`, `trusted_markup` | Any of the three proofs. With `locked`, the package must be locked or required | The generated programs | Yes. The two closed questions do this today |
| Credits, the language itself | The other seven | `language`, or `import` of a module of the language's own library | The generated programs and a run against the language | No |
| Credits, a package | The other seven | `import` or `locked`, and a locked or exact version inside the range | The generated programs and a check against the real library at both ends of the range | No |

- **Two rules hold in any format.** A row that credits a protection carries its source and how
  it was checked. A file in a scanned project never credits a protection.
- **A spelling may deny a credit. It may never give one.** `pyTrustedHTMLName` takes an unread
  call for trusted markup when its name ends in `Markup`. That is the safe direction and stays.
- **A crediting row names the arguments it was checked with.** A call that passes one more
  argument gets no fact. `md5($x)` can be a row. `md5($x, true)` gets nothing from it.
- **A fact can rest on the code of a second package.** `res.sendFile` of `express` refuses `..`
  in the package `send`. The row names `send` with its own range, and both must be locked.
- **A crediting row is a change that moves records toward Protected.** The slice that adds it
  lists every such record with the row off and on, and the owner accepts them
  ([following more code only adds records](../standards/tracing.md#following-more-code-only-adds-records)).
- **Precedence.** A definition of the project wins, and the reader reads it. A nearer binding
  wins. No proof, no fact. Two packages of the project with a row for one name: no fact.
- **A miss is never silent.** When a row exists for a name and does not bind, the lookup gives
  the reason: no lock file, a version outside the range, two packages. The reason stands in
  the gap of the record where the miss costs a credit, as a count in the summary of every run,
  and as a line in the output of the trial.
- **Today's credits are known exceptions, not yet proven.** A place in a reader that credits
  today from unread code is no declared fact, and nobody checked it. The new standard lists
  every such place, and nothing is added to that list.
- **Stated limits.** A package without a row can register the same Twig name as a package with
  a row, and the scanner does not see that. One version was read at each end of a range, and
  the versions between them were not.

## What a row holds

| Field | Go type | Required | Content |
| --- | --- | --- | --- |
| `Ecosystem` | closed set | Yes | The language's own library (`php`, `javascript`, `python`, `java`) or a registry (`composer`, `npm`, `pypi`, `maven`) |
| `Package` | `string` | For a registry | The name as the manifest and the lock file write it: `PyYAML`, `twig/twig`. Empty for the language itself |
| `Versions` | `string` | For a crediting row of a package | The range that was checked: `>=3.21.1 <3.31.2` |
| `Also` | list | No | Other packages whose code the fact rests on, each with its range |
| `Namespace` | closed set | Yes | `function`, `method`, `class`, `constant`, `template_function`, `template_filter`, or `package` for a row about the whole package |
| `Module` | `string` | By language | The module as an import names it: `yaml`, `escape-html`. Empty where the import names the symbol itself (PHP, Java) and for a name without an import |
| `Symbol` | `string` | Unless the namespace is `package` | The name inside the module, or the full name |
| `Kind` | closed set | Yes | One of the ten kinds |
| The fields of the kind | typed | By kind | `Family` and `Contract`; `Template`, `TemplateIs` and `Data`; `Engine`; `From`; `Contexts`; `Class`; `Output`; `Root` and `Operand` |
| `Free` | list of slots | No | Arguments that the check showed cannot change the fact |
| `Source` | `string` | For a crediting row | A public address of the tagged source or of the manual |
| `Check` | `FactCheck` | For a crediting row | How it was checked (`run` or `source`), for which versions, and the date |
| `Limit` | `string` | No | One sentence: what the fact does not say |

A **slot** names one argument: its position, its parameter name, or a key of an option object.
One row, as it would stand in `declared_facts_php.go`:

```go
// What the filter writes. Checked: twig/twig 3.21.1 and 3.31.1, src/Extension/CoreExtension.php,
// where length returns int and has no is_safe option. Rendered with both versions.
{Ecosystem: analysis.EcosystemComposer, Package: "twig/twig", Versions: ">=3.21.1 <3.31.2",
	Namespace: analysis.NamespaceTemplateFilter, Symbol: "length",
	Kind: FactWrites, Output: WritesText,
	Source: "https://github.com/twigphp/Twig/blob/v3.31.1/src/Extension/CoreExtension.php",
	Check:  FactCheck{How: CheckRun, Versions: "3.21.1, 3.31.1", Date: "2026-12-27"}},
```

The plan has the [Go types](unread-code-facts-implementation.md#the-types),
[each kind](unread-code-facts-implementation.md#the-ten-kinds) with example rows, and
[seven example excerpts](unread-code-facts-implementation.md#example-files). It says for each row
whether it was checked against the library, and with which version.

**What a row may not hold.** The plan shows one refused example for each.

| Not in a row | Refused by |
| --- | --- |
| A regular expression, a wildcard or a form of code | The compiler: no field can hold one. The test: a symbol is a plain name |
| A bare spelling without an origin | The test: a registry row without a package does not pass |
| A protection without a source and a check | The test |
| An entry for one sample application: a file, a route, a field | The compiler: no such field |
| A list of the forms of a call | The compiler: one row is one symbol and one kind |
| A verdict: a status, a severity, "safe", a text for the model | The compiler: no such field |
| A condition on a value | The reader keeps that reading. The row holds what is true of every call with the arguments it names |

**A bad row cannot reach a user.** It does not build, or it fails `TestDeclaredFactsValid`. The
scanner reads no fact file at run time, so there is nothing to refuse at start. If the owner
later allows a project file, that file is read at run time, and the rule of the sensitive-fields
policy applies: the scan goes on without the file and says why.

## Changes to standards and architecture documents

This pull request changes none of these documents. The
[proposed wording](unread-code-facts-implementation.md#proposed-wording-for-standards-and-architecture-documents)
is in the plan, in marked blocks.

- **One new standard, `declared-facts.md`, holds the rules.** Five places with full text would
  drift apart, and a standard covers one topic that an agent can load alone
  ([one topic per standard](../standards/markdown-structure.md#one-topic-per-standard)).
- **Two sentences are rewritten, by decision 1.** That is a change to the owner's own rules, and
  it is not one linked sentence. Tracing, scan design and analyzers then say one rule about
  what Protected may rest on.
- **The other standards get a short addition with a link.**
- **The wording is true of the scanner from the day slice 1 lands.** On that day almost every
  credit from unread code still comes from a reader: `htmlspecialchars`, `intval`,
  `escape-html`. So the wording allows two things and no third: a declared fact, and a place
  that the standard lists as a "known exception, not yet proven". The list has every such
  place that was found, with its file and function, and says whether a slice moves it or it
  stays for good. The wording does not call a listed place checked.
- **A new name that credits is added only as a row.** No place and no name is added to the
  list. A new name that only adds a record must be a row when the table has its kind. The
  step about packages in general detection changes only when the kind `operation` exists.

| Document | Section | The change in one line | When |
| --- | --- | --- | --- |
| This proposal and the [index](proposals.imdex.md) | Outcome | The owner's decision | With the acceptance |
| `.zazz/standards/declared-facts.md` (new), `index.yaml` and the standards `README.md` | The whole standard, its index entry and its place in the catalog | What a row may hold, the binding, the safety rule, the tests, and the list "known exceptions, not yet proven" with every place that credits today | Slice 1 |
| [Tracing](../standards/tracing.md) | How far to trace, point 4; following more code | **Rewritten:** what unread code does leads to Protected only through a declared fact or at a listed known exception. A crediting row is listed off and on | Slice 1, by decision 1 |
| [Scan design](../standards/scan-design.md) | Facts are true of the lines they cite | **Rewritten:** the same rule, and what a declared fact cites | Slice 1, by decision 1 |
| [Analyzers](../standards/analyzers.md) | What Protected needs; unknown names; add a form | A crediting fact counts as evidence only with its origin. A name that is neither a row nor at a listed place stays unknown. A new name that credits is a row | Slice 1 |
| [General detection](../standards/general-detection.md) | The general rule first | A new name that credits, and a new name of a kind that the table has, is a row and not a string in a reader | Slice 1 |
| [General detection](../standards/general-detection.md) | When something is not detected | A declared fact is a step of its own, before specific code | Slice 1 |
| [General detection](../standards/general-detection.md) | When something is not detected, step 3 | A package costs one row of the kind `operation` | With the first row of `operation` |
| [Design principles](../standards/design-principles.md) | Principles 1 and 2 | Where a name adds precision, a declared fact is the form. A row for one package is data, and the lookup has no branch on a language | Slice 1 |
| [Code structure](../standards/code-structure.md) | Shared decisions and readers; package layout | Finding where a name comes from is reading: one function in each reader. Where the table lives | Slice 1 |
| [Testing](../standards/testing.md) | Evidence for readers and shared decisions | The evidence for a row | Slice 1 |
| [Spec hygiene](../standards/spec-hygiene.md) | Scope and exclusions | A contract lists the rows it adds, with the gap and the check | Slice 1 |
| [Architecture](../architecture/README.md) | Analyzer terminology; where a rule belongs; packages | The word, the layer and the two packages | Slice 1 |
| [Saved results](../architecture/saved-results.md) and [decisions](../architecture/decisions.md) | A new section; what must not break | The two saved fields, and what the readers check | Slice 1 |
| `docs/scan/` | The generated page, the README, the findings schema, the Twig page | The page and its link. The members of the two fields. Which Twig names are rows | Slice 1 |
| `AGENTS.md` | The task table | One row: add or change a fact about a library, a framework or a builtin | Slice 1 |
| The analysis guides in `docs/scan/analysis/` | The guide of the family | One sentence when names of that family move | The slice that moves them |

## The options that were weighed

**The format.**

| Format | For | Against | Decision |
| --- | --- | --- | --- |
| **Typed rows in Go** | The compiler closes the vocabulary. A row names a contract as a constant. One form with the contracts and the protection forms. No loader | A person who does not read Go needs the generated page. A check that runs in PHP, Node or Python needs an export | **Decided by the owner, 2026-12-27.** The page and a JSON export are part of the first slice |
| A YAML file in the binary | A person who knows a library and not Go can read and correct a row. A row that the model proposes is a small text change | A loader with strict decoding, a schema test that does what the compiler does, quoting rules (`1.10` is a number, `>=3.0` starts a block), a second form beside the contracts. Its one advantage needs a writer outside this repository, and there is none | Not chosen |
| A text file with one name on a line | Simple. `php_builtins.txt` is one | It cannot hold a kind, a slot or a version. It is a list of spellings | Not chosen |
| A YAML file of the scanned project | The project knows its own packages. `.zazzles/policies/sensitive-data-fields.yaml` is the model | The project is not trusted, so it cannot credit. A new saved format to keep | Later, by decision 11. The [mapping](unread-code-facts-implementation.md#the-later-step-a-project-file) is ready |

**The way to know a fact.** "Credit" means that a record moves toward Protected.

| Way | Can a wrong fact credit? | What speaks against it |
| --- | --- | --- |
| A. Facts as data | Yes, when a row is wrong or bound by spelling | A list of the forms of a driver, 683 lines, found 0 of 30 on other code ([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected)) |
| B. Read the library's source | Yes, when the reading is wrong | None of our samples has its packages installed. Builtins have no source in their language. Proving what a result contains lost records in three reviews ([following calls](../learnings/detection-generalization/following-calls.md#what-it-teaches)) |
| C. Ask the model and keep the answer | Yes. 8 wrong claims in 39 functions ([the test](../learnings/detection-generalization/middleware-behavior-questions.md)) | Protected needs evidence that the scanner read. A model must not judge code that it is not shown. There is no cache between runs |
| Null. No facts | No | 15 of 15 escaped Twig fields `unknown`. On the Django sample 122 records became 212 ([#300](https://github.com/zazzcode/zazzles/issues/300)) |
| **D. Proposed** | Only when a checked row is wrong | The rows are a rule made by hand. So the table is the last layer, and the trial compares it with the model |

D combines them. A is the place of facts. C judges the adding kinds at scan time, as today, and
proposes rows as Go literals in a pull request. B checks a row before it is merged. Null is what
every reader falls back to.

**Against the [Bitter Lesson](../standards/design-principles.md#the-bitter-lesson).** A table is
a rule made by hand, and such rules lose to general methods. So the general rule of each kind
comes first, a missing row costs precision and never a record, and arm M of the trial measures
the table against the general method: the model that reads the source of the called function.

## The first slice and the trial

**Superseded 2026-12-28.** The owner approved
[another approach](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-approach-centralize-first-tighten-second)
in place of this order, because the first slice changes no result and
[the census](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-gap-census)
gave a low ceiling. The text below is the first recommendation, kept with its reasoning. Its
design still serves the [deferred](../specifications/initiatives/scan-declared-facts/implementation-plan.md#deferred)
Twig path. Slice numbers on this page mean these deliverables of the plan:

The deliverables 01 to 06 and 08 of this table are contracts of the first plan. They are not in
the tree and can be read in git at `75f739b9a`. The second plan says
[what replaces each](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-existing-contracts).

| Slice here | Deliverable of the first plan | State |
| --- | --- | --- |
| 1 | 01, 02 and 03, with PHP builtins as the first rows. 04 has the Twig rows and `composer.lock` | 01 to 03 superseded. 04 deferred |
| 2, 3 | 05, 06 | Deferred |
| 4 | 07, 08 | 07 moved to a Feature issue on the PHP function lookup, and is in git at `03968432d`. 08 waits for it and for track 2 |
| 5 | 10, 11 | Deferred |
| 6 | 14, 15 | Deferred |
| 7 | 16 | Deferred |

**Slice 1 builds the table and proves the binding, and it changes no result.** It starts when
[#788](https://github.com/zazzcode/zazzles/pull/788) and
[#856](https://github.com/zazzcode/zazzles/pull/856) are both merged. It can be built and judged
with what is on this computer. It changes no status, no fixture and no expectation of a test.

- **What it builds.** The types, the lookup, the reading of `composer.lock` for the project that
  owns a template, the origin function for a Twig function or filter, the two saved fields, the
  generated page, the export and the tests.
- **Its rows.** Seven names of the kind `writes`: the filters `date`, `length`, `number_format`
  and `url_encode` of `twig/twig`, and the functions `asset`, `absolute_url` and `csrf_token`
  of `symfony/twig-bridge`. Each was checked on this computer at two versions: 3.21.1 and
  3.31.1, 6.4.22 and 6.4.51.
- **Three names of the same list are no rows,** because the check refused them. The function
  `date` returns a date object, and printing it fails. `path` and `url` are written without
  escaping in the common case, and a run of the real URL generator shows that it writes the
  base URL and the host of the request as they are. All three stay in the reader as they are
  ([what the checks found](unread-code-facts-implementation.md#what-the-checks-found)).
- **The reader's list stays as the fallback, for one reason.** `callWrite` asks the table first.
  Where no row binds, its own arm answers as today. Without the arm, a project without a lock
  file would lose credits that it has today. Whether that is acceptable is the owner's
  decision, and slice 1 gives the count for it. No existing test is the reason.
- **What a record gains.** `declared_facts` lists every row that the reader used in the render
  call in which the field got its place, with the package, the version and the line of the
  lock file. It does not say that the credit rests on rows alone.
- **The one edit of an existing test.** Two lines in `TestArchitectureBaseline`, so that its
  report digest is taken without the two new fields, as it is taken without the fields of the
  sensitive-field list today. Its golden file does not change. This is decision 6.

**What slice 1 does not do, said plainly.**

- **For #788.** It does not touch the two Encore names. They stay in `twigMarkupFunctions`,
  bound by `composer.json` as the draft has them. Their rows are slice 3, which needs the
  test change of decision 8 and the download of decision 9.
- **For the sample vuln-symfony.** No status changes: 0 of 15 escaped Twig fields credited, 3
  raw fields, 22 records, as #788 has it. The [next section](#the-vuln-symfony-sample-15-escaped-twig-fields) has the whole case.
- **For a project without `composer.lock`.** Nothing changes, because the reader's arm stays.
  The summary of the run counts the misses. Removing the arm is slice 2.

**Slice 2 removes the seven names from the reader's arm.** It waits for the count of slice 1
and for the owner's decision 7. By reading, no existing expectation changes: the tests and
fixtures use one of the seven names at three places, and none of the three depends on the arm.
That was read and not run, so the first step of slice 2 is to run it.

**The trial** is the measurement of slice 1, plus one paid probe.

| Arm | What it does | Cost |
| --- | --- | --- |
| **N** | No names at all in the Twig reader. An unread function ends the known part of a page | Offline |
| **S** | The state that slice 1 ships: the rows, and the reader's arm where no row binds | Offline |
| **T** | The rows only. The reader's arm is switched off by a local change that is not committed | Offline |
| **M** | No rows. For each function or filter, one closed question with its source | 56 paid requests, by decision 10 |

- **Samples.** vuln-symfony as it is, a copy that requires the Encore bundle, new test projects
  with a `composer.lock`, written inline in the tests, and generated pages against the real
  Twig. The generator reports how many
  of its pages are different.
- **The pass rule, fixed before the first run.** S passes when no status differs from the commit
  before, on every fixture and sample. T passes with no credit at a wrong place on the
  generated pages and no changed raw record. M passes with no wrong answer on its 28 names and
  at least the credits of T.
- **The count that decision 7 needs.** The records that S credits and T does not. They are the
  credits that rest on a spelling alone.
- **The misses.** Each arm prints one line for each name that has a row and did not bind, with
  the reason.
- **What it decides.** T passes and M fails: go on with the slices. Both pass: the owner
  compares rows against requests for the next kind. T fails: keep the names in the reader and
  stop.

The later slices, in order: the seven Twig names leave the reader; the two Encore rows; the
builtins of PHP that credit; the trusted names of JavaScript; the roots that a framework
enforces, in two languages; the shared table of path transformations. The
[plan](unread-code-facts-implementation.md#the-slices) has each one with its issue and what
remains for that issue.

## The vuln-symfony sample: 15 escaped Twig fields

The owner asked: will the table bring the Twig credit on this sample back to what it was, or
better? This is the worked case. The sample has 15 escaped Twig fields and 3 raw ones, in 22
records. No record is lost in any state, and raw stays raw.

| State | Escaped fields that keep their credit | Measured or expected |
| --- | --- | --- |
| `stage` | 15 of 15, without checking the place: the defect of [#785](https://github.com/zazzcode/zazzles/issues/785) | Measured, stated by #864 |
| #788, the sample as it is | 0 of 15. Its base template calls `encore_entry_script_tags`, and its `composer.json` does not require `symfony/webpack-encore-bundle`. So the function is not proven, and nothing after it has a place | Measured, stated by #788 |
| #788, a copy that requires the package | 2 of 15: the first field of two pages. The owner accepted this cost on 2026-12-27: "accept the cost for #788, file the declared-types issue" | Measured, stated by #788 |
| The Encore rows of slice 3, the sample as it is | 0 of 15 | Expected |
| The Encore rows of slice 3, a copy that requires and locks the package | 2 of 15 | Expected |
| The same copy, with [#864](https://github.com/zazzcode/zazzles/issues/864) as well | About 9 of 15: the count that #788 had on such a copy before its rule for PHP values | Expected, not measured. #864 itself promises no number |

**Which cause is repaired by what.**

| # | Cause | Repaired by | What the table does, and does not do |
| ---: | --- | --- | --- |
| 1 | The Encore function in the head of the base template is not read | The checked rows for the Encore functions, in slice 3, once the lock file of the project proves the package | It gives the fields after the function their place, as far as cause 2 allows. In the sample as it is the package is not declared, so the credit is rightly withheld: the sample, or a copy, must declare and lock it |
| 2 | 13 fields come after another field of an entity, or stand in a loop with one. For 7 of them it is the only cause. Twig does not escape a `Twig\Markup` object, and the reader counts a PHP value as text only when it read every mention of it. A getter of an entity is not read that far | **Not a table row.** Issue #864 reads the project's own declarations: a value with a declared scalar type can never be a `Markup` object | One thing only: the class `Twig\Markup` is declared once, as a row of the kind `trusted_markup`, so that #864 does not write the class name into the reader. The row is among the example rows of the plan. No numbered slice builds it: it lands with #864, or with the later slice for trusted markup |
| 3 | Other output that is not read, on ordinary Symfony pages: `importmap()`, the form functions, `path` and `url` | A row, where a check allows it | `importmap()` can be a row of complete elements once the source of `symfony/asset-mapper` is checked. `form_widget` and `form_row` can be one only for the form theme of the bridge: a theme of the project is code of the project. `form_start` and `form_end` cannot: one opens an element and the other closes it. `path` and `url` can be rows of text once it is checked where the base URL and the host come from. The sample uses only `path` of these |

**The other 6 fields have causes of their own.** #788 said so when it still credited 9. Neither
a row nor a declared type repairs them.

| Fields | Cause | What would repair it | Could a row decide it? |
| ---: | --- | --- | --- |
| 2 | They stand in a loop with output that can be markup: `{{ comment.content \| raw }}`, a stored raw value, and `template_from_string(…)`, in `blog/post.html.twig` | Nothing should. A stored raw value can write `<script>`, and then the next field of the loop stands in a script | No. The caution is right. `stage` credits these fields, and that credit is rightly withheld |
| 2 | They stand in a loop with a field between the attributes of a tag | [#832](https://github.com/zazzcode/zazzles/issues/832), a rule of the shared walk | No. It is reading of the page |
| 1 | It comes after flash messages, which can be `Markup` objects | Reading what the project puts into the flash messages. No issue has this yet | No. It is code of the project |
| 1 | It comes after a raw output of a name that this render call does not give | Reading that no render call gives the name. No issue has this yet | No. It is code of the project |

**The answer.** No. The table and #864 together are expected to bring the sample back to the 9
of 15 that the earlier #788 had, not to the 15 of `stage`.

- **The table alone:** from 0 to at most 2 of 15, and only when the sample declares and locks
  the Encore package. That is what #788 measured with its own list of the two names. The rows
  replace that list and add no credit.
- **With #864 as well:** about 9 of 15, expected and not measured.
- **What is better than `stage`:** no field is credited without a known place. `stage` credits
  all 15 without knowing where they stand, and at least the credit in the loop with the raw
  stored value is rightly withheld.
- **What is fewer:** the count. 6 fields stay in Review until their own causes are repaired, and
  for 2 of them that is the right result.

**As a target.** Slice 3 and #864 both report, on a copy of the sample that requires and locks
the Encore package, the count of credited escaped fields before and after, with the reason for
each field that still has none. The
[plan](unread-code-facts-implementation.md#the-sample-vuln-symfony-as-a-target) has the detail.

## The five questions

The [five questions](../standards/design-principles.md#before-you-build-five-questions):

1. **Which pattern is this?** The scanner meets a call or a name whose code it does not read, and
   a result depends on what that code does.
2. **Which rule finds it, and which three cases show that?** An unread callee gives `unknown` and
   a gap that names it. A fact of a closed kind applies only when the reader proves where the
   name comes from, and a crediting fact also needs its check. The cases: a Twig filter of a
   package that the project locks, a PHP builtin that a project function hides, and a Flask call
   whose application is a parameter.
3. **Does it hold in every language?** The kinds, the lookup, the precedence and the saved fields
   are shared, and `analysispacks` owns them. Finding where a name comes from is
   language-specific reading, because each language defines its scopes and imports. It stays in
   the language package. The kind `writes` has names in one language today, and decision 5 says
   so.
4. **What is the simplest version, and what is lost with it?** Null: no facts. It loses every
   credit behind a Twig function and behind a builtin. The next simplest is the first slice.
5. **How does it fail, and does somebody see it?** See the next section.

## Risks, and who sees a failure

| How it fails | Who sees it |
| --- | --- |
| **A row is wrong,** and a weakness is credited | The check against the real library, before the merge. After it, `declared_facts` on the record names the row |
| **A name is bound wrongly** | The three generated programs for each row and reader. A binding form that is not read gives no proof |
| **Two packages provide the same name** | The lookup returns nothing and says so. A package without a row is a stated limit |
| **The library changes** | The version range. Outside it the fact does not apply, and the gap says why |
| **A manifest of another project is read** | The rule of the owning project, with a test of two projects in one repository |
| **A moved name did not mean what the kind means** | The rule that no table moves as a whole, and the check of each name. This version found ten such names in the PHP lists |
| **The table grows into a list of libraries.** A row is easy to add | `TestDeclaredFactsCount`, the check that a crediting row costs, and the stop rule: at the third row of one kind for one package, change the approach |
| **Rows start to encode behavior, or kinds multiply** | The owner's review of every new kind. A row has no field for a pattern or a condition |
| **The origin functions of the readers drift apart** | One program for each kind in each reader. This is the risk that ended the Language Adapters trial |
| **A reader's own list stays beside the table for too long, or grows** | The standard `declared-facts.md` lists every place that credits today as a known exception, with what happens to it. Nothing may be added to the list |
| **The list of known exceptions misses a place** | It was made in two ways, from the names and from the code, and the inventory says what they do not make sure. A place that is found later is listed or repaired in the same change |
| **A row exists and does not bind,** and nobody notices | The reason is counted in the summary of every run, and it stands in the gap where it costs a credit |
| **A moved name changes a request** | `TestArchitectureBaseline`. A move changes no byte |
| **Less uncertainty hides a record elsewhere** | The comparison with the rows off and on |
| **A row is missing** | `unknown` and a gap on the record. Nothing is hidden |

## What we tried and what failed

Read with [what we tried and dropped](../learnings/tried-and-dropped.md).

| Tried | Result | What this proposal takes from it |
| --- | --- | --- |
| A list of the forms of a database driver | 0 of 30 on other code ([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected)) | A row never describes a form of code |
| Word lists for calls known by their name | Each review found more names ([review 1](../learnings/detection-generalization/operations-known-by-name.md#what-review-1-changed-and-why), [#329](https://github.com/zazzcode/zazzles/issues/329)) | Words are no origin |
| Checks that accept only listed libraries | A repeated cause of misses in 12 applications ([what lists cost](../learnings/detection-generalization/package-knowledge.md#what-lists-of-libraries-cost-2026-12-15)) | A missing row leaves a record or a gap ([unknown names](../standards/analyzers.md#unknown-names-are-never-silent)) |
| Prove what the result of a function contains | Three reviews with lost records, and exponential time ([following calls](../learnings/detection-generalization/following-calls.md)) | Reading the library's source does not credit |
| Settings of another file, used to decide | A real weakness was Protected ([the shortcut](../learnings/held-back-findings/asking-about-a-page.md#the-shortcut-that-caused-both-boulders)) | The lock file of the owning project only |
| Ask the model what a function does | 8 wrong claims in 39 functions ([the test](../learnings/detection-generalization/middleware-behavior-questions.md)) | The model does not credit until arm M passes |
| Let the project state its routes in a file | Refused: a saved format to keep, for few lines ([other ways](../learnings/report-shared-code-middleware/the-weak-line.md#other-ways-that-were-rejected)) | No project file in the first design |
| Tables of syntax answers as the structure of every language package | Declined as too fragile ([outcome](language-adapters.md#outcome)) | No change to the package structure. The [shared symbol index](shared-symbol-index.md#when-to-build-it) is not needed either |

What worked, and is the model: one table line for a package with the model's answer, 0 to 57 of
57 lab routes ([what worked](../learnings/detection-generalization/database-package-operations.md#recording-what-worked));
SQL by its text, 159 of 159
([SQL driver independence](../learnings/detection-generalization/sql-driver-independence.md)); a
catalog that tests tie to the recognizers in both directions
([protection catalog](../specifications/scan/remediation-evidence/03a-protection-catalog.md)).

## What this proposal does not cover

- Entries, request inputs, access rules and data models of frameworks.
- What a check accepts. The texts for the model stay in `guardSemantics`.
- The words of grammars and of public standards.
- Replacing the word rules for unread calls. That is
  [#329](https://github.com/zazzcode/zazzles/issues/329). It can use the kind `operation`.
- A cache of model answers between runs, and a file of facts in the scanned project.
- A language for rules of flow, and a shared lookup of names in `parse`.
- A kind for a call that changes its argument, for a result that is no object, and for a result
  that keeps the encoding of its argument. Names that need one stay in the readers.
- The questions, the policies and the statuses. None changes.
- Dependency Audit.

## Not checked

- **Example rows.** Checked against the source or by a run: `twig/twig` 3.21.1 and 3.31.1,
  `symfony/twig-bridge` 6.4.22 and 6.4.51, `symfony/routing` 6.4.22 and 6.4.51 (the URL
  generator), `flask` 3.1.3, `werkzeug` 3.1.9, `markupsafe` 2.1.1, `escape-html` 1.0.3,
  `handlebars` 4.7.8, `ejs` 3.1.10, `express` 5.3.0 with `send` 1.2.1, PHP 8.6.0, Python 3.14.7
  and Node 24.21.0. Not checked, because the package is not on this computer:
  `symfony/webpack-encore-bundle`, `django` and every Maven package. The plan marks each row.
- **The versions between the two ends of a range were not read.** For the packages with one
  version on this computer the example range is that one version. The source addresses in the
  example rows were not opened.
- **The names in the Go sketches are proposed.** `DeclaredFact`, `FactFor`, `analysis.NameRef`,
  `analysis.NameOrigin`, the constants, the tests and the file names do not exist. The sketch
  compiles in a scratch module outside the repository. The plan
  [lists the names](unread-code-facts-implementation.md#names-that-do-not-exist-yet).
- **No Go test and no scan was run.** That no existing expectation changes when the seven names
  leave the reader's arm was read in the tests and fixtures, not run. So was the statement that
  two lines keep the golden file of `TestArchitectureBaseline` as it is. "15 of 15", "0 of 15"
  and "2 of 15" are measurements that #788 and #864 state. "9 of 15" is what #788 measured before
  its rule for PHP values. That #864 brings those 9 back is an inference, not a measurement,
  and #864 promises no number. Every number of the sample after slice 3 and after #864 is an
  expectation.
- **The list of known exceptions** was made in two ways, from the names and from the code. The
  [inventory](../evaluation/unread-code-facts-inventory.md#every-place-that-can-credit-from-a-name-of-unread-code)
  says what they do not make sure: a place that credits without a quoted name and without one
  of the searched words is not found. The 293 places for frameworks are listed whole, and were
  not sorted into those that credit and those that only add.
- **The three possible wrong credits of today** (`md5` with raw output, `strip_tags` with allowed
  tags, `array_search`) and the fourth in the Python reader (`fastapi.HTTPException` without
  `raise`) were read in the code and, for the three of PHP, run with the builtin. None was
  reproduced with a scan.
- **The counts** are those of the first version, at `f726a044b`. The readers changed since then.
  The counts were not made again. Each place of the list of known exceptions was looked up
  again at `3fe716b27` and `31f505985`, and all exist. The number of different names is a range, not a count.
- **The classification of today's names into kinds was made again for the PHP lists only.** The
  JavaScript and Python lists are named with what is known, and their slices classify them.
- What a move does to request bytes, to scan time and to the saved readers. The figures for the
  size of the table and for the cost of a lookup are estimates. Nothing was measured.
- How other scanners keep such facts. One file of a CodeQL checkout on this computer was opened:
  it holds library models as YAML rows of package, access path and kind. Nothing else was read.
- No model was asked. No answer key was opened.
