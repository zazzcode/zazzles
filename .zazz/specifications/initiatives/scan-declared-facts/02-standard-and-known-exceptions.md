# Declared facts 02 — The standard and the list of known exceptions

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-02-standard`
**Initiative:** [Declared facts](index.md), deliverable 02 of the
[implementation plan](implementation-plan.md#the-existing-contracts)
**Milestone:** none assigned
**Deliverable:** the standard `declared-facts.md`, the list of known exceptions in two parts, the rewritten
sentences of two standards and the short additions to eight more documents
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree. This deliverable is one branch and one pull request
**PR base:** `scan-declared-facts-01-table`, with 09 and 07 below it
([the core](implementation-plan.md#the-existing-contracts)) · **Integration branch:** `stage` · **Merge policy:** human review
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved. Nothing here is built
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "02" · **Tracking:** the run log only
**Implementer:** Opus · **Reviewer:** Fable, as the [plan](implementation-plan.md#specifications-to-write) gives them

[Status: superseded](#status-superseded) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions) · [5 The wording](#5-the-wording) ·
[6 The list](#6-the-list-and-how-it-is-made) · [7 Rules](#7-agent-implementation-rules) ·
[8 Acceptance](#8-acceptance-criteria) · [9 Checks](#9-test-strategy) · [10 Sequence](#10-execution-sequence) ·
[11 Done](#11-definition-of-done) · [12 Open questions](#12-open-questions) · [13 Run log](#13-run-log) ·
[14 Prompt](#14-agent-implementation-prompt) · [15 Changes](#15-implementation-and-review-change-log)

**How statements are marked.** *Checked*: looked up in this checkout at `fb85dfe7b` with a search, on
2026-12-28. *Plan*: taken from the plan or the proposal and not checked again. A name that does not exist
yet is marked **new**.

## Status: superseded

**Superseded by the new plan on 2026-12-28.** Written for the earlier plan, which is in git at commit `e5306342e`.

The list of known exceptions is not built: the unverified rows and a test that stops the count from
rising replace it. The rewritten sentences of the standards move to T2-1.
See [the existing contracts](implementation-plan.md#the-existing-contracts) in the new plan.

The owner decided on one rows file for each language (`declared_facts_php.go` and so on).
File names in the body below are from the earlier plan.

## 0. Capability

### Why we need this

Two standards say that code which was not read never leads to Protected. The scanner does it at many
places: `callValues` credits `intval` and forty more names of PHP, and nobody recorded a check. After
deliverable 01 a checked table exists, with six rows for builtins of PHP, and the standards still forbid
its use. A reviewer has no list of
the places that credit today, so a new name in a reader looks like every old one.

### What changes

- One new standard says what a declared fact is, what a row may hold, how a name is bound and what a
  crediting row needs.
- One page beside it lists every known place where the scanner uses a name of unread code and a credit
  can follow. Part 1 is closed. Part 2 holds what no kind of the table can express.
- `tracing.md` and `scan-design.md` say one rule in place of the old one: what unread code does leads to
  Protected through a declared fact or at a listed place, and in no other way.
- Eight more documents get a short addition with a link.

No code changes. No status of any record changes.

### What it does not do

It checks no listed place against its library. It moves no name. It does not say that a listed place is
right: the list says "not yet proven".

## 1. Required reading

Read these before the first edit. Sections are named, so that nobody loads a whole page for one rule.

| Document | Sections |
| --- | --- |
| [AGENTS.md](../../../../AGENTS.md) | All of it |
| [Design principles](../../../standards/design-principles.md) | All of it. The four principles and the five questions bind this work |
| [Agent execution](../../../standards/agent-execution.md) | Worktree location, delegated agents, execution records, halt conditions |
| [Implementation plan](implementation-plan.md) | [Decisions for the owner](implementation-plan.md#decisions-for-the-owner), [S3](implementation-plan.md#the-existing-contracts), [S8](implementation-plan.md#the-existing-contracts), [S9](implementation-plan.md#the-standards), [02](implementation-plan.md#the-existing-contracts), [pull requests](implementation-plan.md#pull-requests) |
| [Proposal: implementation plan](../../../proposals/unread-code-facts-implementation.md) | [Glossary](../../../proposals/unread-code-facts-implementation.md#glossary), [rules for the builder](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder), [the ten kinds](../../../proposals/unread-code-facts-implementation.md#the-ten-kinds) (the meaning of each), [what a row may not hold](../../../proposals/unread-code-facts-implementation.md#what-a-row-may-not-hold), [from a name to its row](../../../proposals/unread-code-facts-implementation.md#from-a-name-to-its-row), [moving a name](../../../proposals/unread-code-facts-implementation.md#moving-a-name-out-of-a-reader), [the tests](../../../proposals/unread-code-facts-implementation.md#the-tests), [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not), [proposed wording](../../../proposals/unread-code-facts-implementation.md#proposed-wording-for-standards-and-architecture-documents) |
| [Proposal](../../../proposals/unread-code-facts.md) | [The safety rule](../../../proposals/unread-code-facts.md#the-safety-rule), [decisions for the owner](../../../proposals/unread-code-facts.md#decisions-for-the-owner) |
| [Inventory](../../../evaluation/unread-code-facts-inventory.md) | [How it was counted](../../../evaluation/unread-code-facts-inventory.md#how-it-was-counted), and all of [every place that can credit](../../../evaluation/unread-code-facts-inventory.md#every-place-that-can-credit-from-a-name-of-unread-code) |
| [Markdown structure](../../../standards/markdown-structure.md) | One topic per standard, document length, recording an exception |
| [Docs hygiene](../../../standards/docs-hygiene.md) | Voice, paired examples, cross-document linking, working-doc identifiers |
| [Contextual split](../../../standards/contextual-split.md#maintenance-rules) | Maintenance rules, with the catalog check |
| [PR process](../../../standards/pr-process.md) | Review passes run in series, review before stacking, Zazzles checks for the PR skills |
| [PR slices](../../../standards/pr-slices.md) | Count each draft against its pinned base |
| Skill `standard-builder` (`.agents/skills/standard-builder/SKILL.md`) | Standard shape, drafting rules, halt conditions |
| Deliverable 01, `01-table-and-lookup.md` in this directory, and its merged code | The names that the wording uses |

## 2. Invariants

1. **No file outside the scope table changes.** Nothing under `scan/`, `agent/`, `internal/`, `audit/`,
   `cmd/`, `tools/` or `docs/` is touched.
2. **The owner's wording is not rewritten by the builder.** Each block of [section 5](#5-the-wording) lands
   word for word. A block that turns out false of the scanner stops the work.
3. **Every sentence that lands is true of the scanner at the reading commit,** and stays true while the
   later deliverables land.
4. **Every place of the three tables of the inventory is accounted for:** listed in part 1, listed in part
   2, or left out with a recorded reason. **Every crediting arm that the search reads is accounted for
   too,** not only every function.
5. **The list never calls a place checked.**
6. **No count is copied from the inventory into the list.** The names of a place are read in the code at
   the reading commit.

## 3. Scope

### Files

The diff may touch only these paths. "Counted" follows the [counter](../../../standards/pr-slices.md#count-each-draft-against-its-pinned-base).

| # | Path | New or modified | Reason |
| ---: | --- | --- | --- |
| 1 | `.zazz/standards/declared-facts.md` | **New** | The standard |
| 2 | `.zazz/standards/declared-facts-known-exceptions.md` | **New** | The list, in two parts ([decision 16](implementation-plan.md#decisions-for-the-owner)) |
| 3 | `.zazz/standards/index.yaml` | Modified | Two entries: the standard and the list page |
| 4 | `.zazz/standards/README.md` | Modified | Two links in the row "Design and project preferences" of the table "Types" |
| 5 | `.zazz/standards/tracing.md` | Modified | Point 4 of "How far to trace", and one paragraph at the end of "Following more code only adds records" |
| 6 | `.zazz/standards/scan-design.md` | Modified | Two sentences and one new paragraph in "Facts are true of the lines they cite" |
| 7 | `.zazz/standards/general-detection.md` | Modified | One paragraph in "the general rule first", and step 4 with the renumbered step 5 |
| 8 | `.zazz/standards/design-principles.md` | Modified | Sentences in principle 1, one paragraph in principle 2 |
| 9 | `.zazz/standards/code-structure.md` | Modified | One item in "Shared decisions and readers" with its count word, one rule in "1. Package layout" |
| 10 | `.zazz/standards/analyzers.md` | Modified | One sentence in "Unknown names are never silent", one item in "Add a form" |
| 11 | `.zazz/standards/testing.md` | Modified | One item in "Evidence for readers and shared decisions" |
| 12 | `.zazz/standards/spec-hygiene.md` | Modified | One paragraph at the end of "Scope and exclusions are explicit" |
| 13 | `.zazz/architecture/README.md` | Modified | One row in "Analyzer terminology", one row and one sentence in "Where a rule belongs", two rows in "Packages" |
| 14 | `AGENTS.md` | Modified | One row in "Load context by task" |
| 15 | `.zazz/proposals/unread-code-facts.md` | Modified | The section "Outcome": the owner's answers, with dates and links |
| 16 | `.zazz/proposals/proposals.imdex.md` | Modified | The row of the proposal: the outcome and a link to this initiative |
| 17 | `.zazz/evaluation/declared-facts-known-exceptions-search.md` | **New** | The record of the search that made the list ([section 6](#6-the-list-and-how-it-is-made)) |
| 18 | `.zazz/specifications/index.md` | Modified | The state of the initiative |
| 19 | `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | The state of deliverable 02 |
| 20 | This file | Modified | Only its change log, and only through the change protocol |

**Estimate: 20 counted files.** The plan estimates 18. The two more are the search record and this file's
change log. Both figures are far below `warn_files_per_pr`. No exception and no generated output is planned.

### Out of scope

- The blocks that land with other deliverables. With 03: `saved-results.md`, `decisions.md`, the clause of
  `code-structure.md` on the saved reference to a row, and the user pages for the fields. With 08, which
  is the first writer in [the core](implementation-plan.md#the-existing-contracts): the
  paragraph of `analyzers.md` in "What Protected needs", the name `factstest/` in the purpose of the
  index entry, and the link to the generated page from `docs/scan/README.md`. With the deferred 04: the
  Twig page. With the first row of `operation`: step 3 of "When something is not detected".
- Any change to a reader, to the table of 01, to a test or to a tool.
- Checking a listed place against its library, and repairing #860, #861 or #862.
- A test in `tools/docguard` that each entry names a file and a declaration that exist. The lead files a
  Feature issue for it before the draft is ready, and the pull request links it.
- The inventory. It stays as the record of its reading. The list supersedes its three tables, and the list
  page says so.
- The copies of point 4 of "How far to trace" in dated specifications, for example nine files under
  `.zazz/specifications/report-shared-code-middleware/` (*checked*). Dated records keep their wording.
- `docs/scan/interpreting-results.md`, point 5 of its list ("Code that was not read is a limit. A finding
  with such a limit is never Protected.") (*checked*). It speaks of a recorded limit and stays true. 03
  owns that page.

## 4. Decisions

### D-1 — The whole text of the new standard is in this contract

The proposal gives an outline of eight sections for the standard and the exact text of one. This contract
gives the text of every section ([section 5](#the-new-standard)). **Why:** the owner approves rules, not an
outline, and approves them once, with this contract. The alternative, a text first seen in the pull
request, moves the owner's decision into a review of a diff.

### D-2 — The kinds table says which kinds are built

The standard names all ten kinds and marks which the table has. On the day 02 lands that is `encodes`
only, with rows of one language's own library and the proof `language`. The standard states the rules for
a row of a package, for a version and for a lock file as rules, and says in one paragraph that none of
that is built. **Why:** "every sentence must be true on the day it lands". A list of ten kinds without the mark
would say that the scanner knows facts that it cannot yet hold. The deliverable that builds a kind changes
its mark in the same pull request ([handoff](#what-later-deliverables-keep)).

### D-3 — The list names the commit at which it was read

The list page states one commit, the **reading commit**. **Why:** "no name is added to a place" needs a
state to compare with. With the commit, any reviewer can run `git diff <commit> -- <file>` and see a new
name. Without it the rule rests on the memory of a count.

### D-4 — Part 1 lists every name, part 2 the count and the first names

**Why:** part 1 is closed, so its names are the reference for every later review. Part 2 may lawfully gain
a name, and its entry is then updated by that change, so a count with examples is enough. The alternative,
all names everywhere, adds about a thousand words of framework vocabulary that nobody compares.

### D-5 — A place found later is listed only with proof that it is old

The proposed wording says both "the list is closed" and "the change that finds a missed place lists it".
This contract adds one clause that makes the two agree: a missed place is listed with the proof that it
stood in the code at the reading commit ([block L](#the-section-known-exceptions-not-yet-proven)).
**Why:** otherwise "I found it" is a way to add a new crediting place to a closed part. The owner decides
it as [decision 21](implementation-plan.md#decisions-for-the-owner).

### D-6 — The search is recorded in a tracked page

The plan says that the pull request records the search. The record has several hundred lines, so it is a
page under `.zazz/evaluation/`, beside the inventory, and the pull request body links it and states its
totals. **Why:** the next person who doubts the list needs the commands, and a pull request body is not
found from the standard.

### D-7 — The list page has its own entry in the catalog and in the index

The [catalog check](../../../standards/contextual-split.md#maintenance-rules) fails when a file in
`.zazz/standards/` has no entry in both lists (*checked*: the check compares the sorted file names). The
plan names one entry. This contract adds the second, selected by activity only, so that an agent who adds
a row does not load the list. [S9](implementation-plan.md#the-standards) now names both.

### D-8 — The search accounts for each crediting arm, not for each function

A place is a function together with one thing that it credits. A large function has many arms. `call` in
`scan/internal/langpy/calls.go` is on the inventory four times, and one more arm of it gives `non_content`
for `get_param_as_bool`, a name that the inventory does not have (*checked*). A search that ticks off
functions passes over such an arm. So the unit of the search is the **credit site**: one statement that
writes a credit. **Why this over a longer word list:** a list of words finds functions, and the miss was
inside a function that was found.

### D-9 — The seeds of the search come from what the policies read

The inventory looked for the words of a credit that its author knew. `digitGuard` with `phpDigitPatterns`
in `scan/internal/langphp/sql_digit_guard.go` uses none of them: it turns a `preg_match` of the language
into the fact `digit_pattern_value` (*checked*), and neither function is on the inventory. So the seeds
are taken from the consumer: everything that a rule for Protected in `scan/internal/judge` reads.
**Why:** a credit that no policy reads moves no record, and a credit that a policy reads has a name there.

### D-10 — One sort rule, by what the place is

The inventory's last column was written for the proposal's slices and sorts the same word two ways: `die`
"stays" in `callValues` and has "no slice yet" in `terminatingCall`. This contract sorts by what the place
is ([which part](#which-part)). **Why:** two builders must make the same list.

### The five questions

1. **Which pattern is this?** A rule of the project says "never", and the product does it at known places.
   The rule is rewritten to say what is allowed, and every existing case is listed.
2. **Which rule finds it, and which three cases show that?** A credit from unread code is lawful as a
   checked row or at a listed place. Three cases: `htmlspecialchars` of PHP (a row of 01); the arm
   of `callValues` for `intval` (part 1, to become a row in 08); `isRoleGuard` in
   `scan/internal/langphp/authorization_guards.go` (part 2, an access rule of a framework).
3. **Does it hold in every supported language?** Yes. The standard and the list rules name no language.
   The list is sorted by package only so that a reader finds a file. No rule differs by language. No
   language-specific reading is added.
4. **What is the simplest version, and what would be lost with it?** One sentence, "a declared fact may
   credit", without a list. The standards would then be false for every credit of today, and a reviewer
   could not tell a new name from an old one.
5. **How does it fail, and does somebody see it?** A place that credits and is not listed. The search
   reduces it, two known misses of the inventory are its control, and the reviewer draws a sample from
   the code. No step proves that the list is complete, and the list page says so. A later change that finds such a place must list
   it or remove the credit.

### Language-specific conditionals in shared code

None. This deliverable changes no code. The paragraph that it adds to design principle 2 states a rule
whose justification is in the contract of deliverable 01
([plan, row 5](implementation-plan.md#language-specific-conditionals-in-shared-code)).

### What later deliverables keep

| Contract | Who relies on it |
| --- | --- |
| The anchor `declared-facts.md#known-exceptions-not-yet-proven` | Six other standards link it |
| The headings of the standard as [section 5](#the-new-standard) gives them | 03 and 08 add to named sections |
| One entry of the list is one table row, found by package, file, declaration and what it credits | 08 removes or shortens entries |
| The note of a bound entry reads "origin proven by" and the name of the function in backticks | 02 writes it for the entries that 07 bound. No other wording is used for it |
| The column "In the table" of the kinds table, and the paragraph "What is built" under it | The deliverable that builds a kind, a proof or the package step changes both. 08 sets `independent` and `carries`, so the standard is in its file list |
| The sentence on what a row names has no module | The first deliverable that builds `Module` adds it there |
| The reading commit is updated only when the whole list is read again | Every later review compares against it |

A later deliverable that needs one of these changed stops and asks for an update of this contract.

### Which deliverable removes which entry

An entry leaves the list only with the change that ends its credit by spelling.

| Deliverable | State | Entries |
| --- | --- | --- |
| 07 · The builtin proof for PHP | Core, below 02 | None removed. Its entries of `callValues` and `guards.go` carry the note "origin proven by" |
| 08 · The builtins of PHP as rows | Core | The names of `callValues` that become rows: 6 of `encodes`, 23 of `independent`, 4 of `carries`. An arm that still answers for a call whose arguments the reader cannot map keeps an entry, with a note. The names that stay keep theirs. The same for `phpPlainCalls`, `operandValue`, `phpWitnessBuiltin` and `PHPBuiltinContentEffect`, name by name |
| 04 · The lock-file proof for Twig | Deferred | None |
| 05 · The Twig names leave the reader | Deferred | The seven names in `callWrite`. The same seven in `apply` of `twig_functions.go` stay unless 05 takes them |
| 06b · The Encore rows | Deferred | `twigMarkupFunctions` |
| 10 and 11 · The origin function and the first rows of JavaScript | Deferred | `nativeCall` in `js_summary_witness.go`, `verifiedOutputProtection`, `constantPathValue` and `coreModuleReference`, for the names that pass their check |
| 12 and 13 · Trusted markup and render calls | Deferred | None. They are adding kinds, and the list holds crediting places |
| 14 and 15 · The roots of Flask and of `sendFile` | Deferred | `pathCall` in `langpy/path.go`, `attachImplicitGuards` with `sendRootOption`, and the names of `pythonExitCalls`, `verifiedSanitizers` and `pyConstantPath` that fit a kind |
| 16 · The receiver of a path transformation | Deferred | `pathTransformKinds`, `pathOperationNames` and `pathReceivers` in `parse/path_claims.go`, or a note that the receiver is bound |
| 17 · The rows that the census ranks | Deferred | Not known before the census |

The column "What is planned" of the list says "Deferred" with a link for an entry of a deferred
deliverable. Every entry stays listed until then.

## 5. The wording

Each block lands word for word. Line breaks may differ. A name of 01 that was changed in its review is
written as 01 merged it, and the run log records each such difference.

**The blocks that differ from the proposed wording,** so that the owner sees them in one place:

| Block | Differs by | Decided by |
| --- | --- | --- |
| The first bullet of the list section | Two parts | [Decision 15](implementation-plan.md#decisions-for-the-owner), text in S9 |
| `code-structure.md`, last sentence of the layout rule | Part 2 is allowed | Decision 15, text in S9 |
| `tracing.md`, point 4 | Part 2 is allowed | Decision 15, text in S9 |
| `general-detection.md`, the new paragraph | Part 2 is allowed | Decision 15, text in S9 |
| `code-structure.md`, layout rule | The clause on the saved reference is left out | S9: it lands with 03 |
| `code-structure.md`, "Keep three responsibilities distinct" | "three" becomes "four" | Decision 15, as S9 says |
| The fourth bullet of the list section | The proof that a missed place is old | [Decision 21](implementation-plan.md#decisions-for-the-owner) |
| The second bullet of the list section, and "Part 2 is for good" | Follow the two parts | Decision 15, as S9 says |
| The opening of the list section, the classes of its third bullet, and its fourth bullet on a place with names that stay | They say what the list holds, which classes part 2 has, what a mixed place is, and that the list is not proven complete | [Open question 1](#12-open-questions), with decision 26 |
| `scan-design.md`, the new paragraph | It allows a listed place, and a name of the language that has no line | [Open question 2](#12-open-questions) |
| `general-detection.md`, step 4, and the item of `testing.md` | A row of the language needs no version range and has no package | [Open question 3](#12-open-questions) |

### The new standard

`.zazz/standards/declared-facts.md`. The text below is the whole page, except the examples, which
[the table after it](#the-examples-of-the-standard) assigns.

````markdown
---
last_updated_at: <the date of the edit>
---

# Declared facts: what Code Scan may state about code it does not read

This standard governs facts about code that Code Scan does not read: a function of a package, a class of
a framework, a builtin of the language. Read it before you add or change such a fact, and before you write
reader code that names one. It holds for every language. Apply
[the general rule first](general-detection.md#frameworks-and-libraries-the-general-rule-first) before
this standard. What Protected may rest on is in [how far to trace](tracing.md#how-far-to-trace) and in
[scan design](scan-design.md#facts-are-true-of-the-lines-they-cite).

## What a declared fact is

A **declared fact** is one checked statement of a closed kind about one symbol that the scanner does not
read. It is one **row** of the table in `scan/internal/analysispacks`. It applies only together with a
proof of where the name at that place comes from (owner decision, <date and link>).

- **A kind has one meaning for every language.** No kind says "safe". A kind states what the code does,
  and the shared rule of the family decides what follows.
- **An adding kind** can only add a record, a dependency or a `raw`. **A crediting kind** can remove a
  dependency, a gap or an uncertainty, so that a record can move toward Protected.
- **The list of kinds is closed.** A kind is built only with its first row. A new kind is a change of the
  design: it needs the owner's decision and a contract of its own, and it MUST show its pattern in at
  least two languages or say which reader comes second and why.

| Kind | What a row of it states | Adds or credits | In the table |
| --- | --- | --- | --- |
| `operation` | A call on a value of this origin is an operation of one family, and the named argument is its operand | Adds | Not yet |
| `render` | The call renders a template: one argument is the template, one is the data | Adds | Not yet |
| `trusted_markup` | An escaping output of the named engine writes a value of this origin as it is | Adds | Not yet |
| `carries` | The result holds the content of the named arguments and of nothing else. Any protection that the value had becomes unknown | Credits | Not yet |
| `encodes` | The result is the content of one argument, encoded or sanitized so that it cannot leave the named places of use | Credits | Yes |
| `independent` | The result holds no text of its arguments beyond one class, such as a number or a digest | Credits | Not yet |
| `writes` | What a call in a template writes to the page | Credits | Not yet |
| `contains` | The call refuses an operand that leaves the directory in another argument | Credits | Not yet |
| `settled` | The value is decided before a request arrives | Credits | Not yet |
| `stops` | The call does not return to the statement after it | Credits | Not yet |

**What is built.** The table has rows of a language's own library, and the lookup applies them with the
proof `language`. Nothing is built for a row of a package: no proof `import` or `locked`, no version, no
range, no reading of a lock file. This standard still states the rules for them, so that the first such
row has its rules. A change that builds a kind, a proof or the package step changes the table above and
this paragraph. The rows themselves are on the generated page
[`docs/scan/declared-facts.md`](../../docs/scan/declared-facts.md).

## When a row is allowed

- **The general rule comes first.** A row is allowed only where the steps of
  [when something is not detected](general-detection.md#when-something-is-not-detected) cannot give the
  result without a name. SQL is found from the statement text and needs no row for a driver.
- **A missing row costs precision, never a record.** Without a row the record is still there, with
  `unknown` and a gap that names the callee, unless a place of the list of
  [known exceptions](#known-exceptions-not-yet-proven) names it.
- **A row follows a gap that a scan showed.** The contract names the scan and lists the rows
  ([scope and exclusions](spec-hygiene.md#scope-and-exclusions-are-explicit)).
- **No row is for one application.** A helper of a project is project code: it is read, or it stays
  unknown. No row, fixture or test of a row names a sample application.
- **A row that a model or a scan proposes is a proposal** until its check is recorded.

## What a row holds, and may not hold

A row names its ecosystem, the namespace of the thing, the symbol, the kind and the fields of that kind.
A crediting row also names its source and its check. A row of a package MUST also name the package as the
manifest writes it and the versions that its check covered.

**A row holds data, never logic.** It MUST NOT hold:

1. A pattern or a wildcard. A symbol is one plain name.
2. A bare spelling without an origin. A row of a package names the package.
3. A credit without a source and a check.
4. Anything of one application: a file, a route, a project name.
5. A list of the forms of a call.
6. A verdict or a status.
7. A field of another kind.

The compiler or `TestDeclaredFactsValid` in `scan/internal/analysispacks` refuses each of these that the
row type of today can express. When no kind can express what a library does, stop: that is a question for
a new kind.

## Binding: by where a name comes from, never by its spelling

A name gets a fact only where the reader proved, at that place, where the name comes from.

| Proof | The reader shows | Built |
| --- | --- | --- |
| `language` | Nothing at this place binds the name: no declaration of the project, no import, no local name. So it can only be the language's own | Yes |
| `import` | An import that the reader resolved binds the name to a module outside the project, and nothing binds it again before this place | Not yet |
| `locked` | The language has no import for this name. The reader read every place where the project can define such a name, and none defines it | Not yet |

- **One function in each reader** says what the reader has for a name at a place. Every use of a declared
  fact in that reader calls it.
- **Only the binding forms that the reader reads give a proof.** Every other form gives none. Do not write
  a list of the ways in which a name can be hidden.
- **Precedence.** A definition of the project wins, and the reader reads it. A nearer binding wins. No
  proof, no fact.
- **A spelling may deny a credit. It MUST NOT give one.**

**For a row of a package,** when one is built:

- The reader MUST NOT name a package. It hands in the name, its proof and one function that answers for
  the packages of the owning project. The lookup finds the row and asks about the row's package. A reader
  that looks into the table to build its question binds by spelling again.
- The lock file and the manifest are those of the project that owns the file. When two projects can own
  it, there is no proof. A range in a manifest is no version.
- Two packages of the project with a row for one name: no fact.

## The safety rule

A declared fact only adds precision.

| The row | The proof | What the row needs |
| --- | --- | --- |
| Crediting, of the language itself | `language`, or `import` of a module of the language's own library | The generated programs of [evidence](#evidence), a source, and a run against the language |
| Crediting, of a package | `import` or `locked`, and a locked or exact version inside the checked range | The same, with a check against the real library at both ends of the range |
| Adding | Any of the three. With `locked`, the project locks or requires the package | The generated programs |

Only the first line has rows today.

- **No declared fact comes from a model answer at scan time, or from a file of the scanned project.**
- **A crediting row of a kind that is about arguments names the arguments that its check covered.** A
  call with another argument gets no fact.
- **A fact of a package can rest on a second package.** The row MUST then name it with its own range. A
  project that has that package must lock it inside the range. The row says whether a project without it
  still gets the fact.
- **A crediting row moves records toward Protected.** The change that adds it lists each such record with
  the row off and on, and the owner accepts the list
  ([following more code](tracing.md#following-more-code-only-adds-records)).
- **A miss is never silent.** When a row exists for a name and does not bind, the lookup gives the reason,
  and a reader that asks the table MUST show it in the gap of the record where the miss costs a credit.
  A count of the misses of a run comes with the first row of a package.
- **Stated limits of a row of a package.** A package without a row can provide the same name as a package
  with a row where the language has no import for the name. A check reads one version at each end of a
  range, and not the versions between them.

## Moving a name out of a reader

**No table moves as a whole.** A name table of a reader does not always mean what a kind means. For each
name:

1. Say what the name means today. Read the code that consults the table, not its name.
2. Compare that with the meaning of the kind.
3. Check it against the library or the language, by a run where a run can decide it.
4. A name that fits becomes a row. A record that it credited before is still credited, or the change
   lists it as moving away from Protected.
5. A name that does not fit stays where it is, and the contract gives the reason.

## Known exceptions, not yet proven

<block L, below>

## Evidence

- **The rows.** `TestDeclaredFactsValid` holds every rule of what a row may not hold.
  `TestDeclaredFactsCount` holds the number of rows for each kind and language group, so that growth
  shows in review. `TestDeclaredFactsDocCurrent` and `TestDeclaredFactsExportCurrent` hold the generated
  page and the export.
- **The binding.** For each row and each reader that can bind it, three generated programs: the name
  bound, the name defined by the project, and the same spelling from another origin. Only the first gets
  the fact ([testing](testing.md#evidence-for-readers-and-shared-decisions)).
- **The check of a crediting row** against the real language or library is made with a script under
  `tools/factcheck/` and recorded in the row. A script MUST NOT install a package.
- **Each condition, taken out once.** For each condition of the lookup and of a reader's function, remove
  it, see a named test fail for that reason, and put it back. The pull request lists them.
- **A generated comparison** hashes each case and states the number of different ones.
- **Off and on.** No record is lost. Each record that moves toward Protected is listed.

## When to stop and ask the owner

- No kind can express what the library does.
- A check against the library does not confirm the row. The row changes or is dropped. The name stays
  where it was.
- An existing test, fixture or expectation would have to change
  ([test change alert](pr-process.md#test-change-alert)).
- A third review pass finds one more form in which a name is bound or hidden
  ([stop rule](design-principles.md#4-nothing-fragile)). Accept fewer forms.

## Related standards

[General detection](general-detection.md) · [Tracing](tracing.md) · [Scan design](scan-design.md) ·
[Analyzers](analyzers.md) · [Code structure](code-structure.md#1-package-layout) ·
[Testing](testing.md#evidence-for-readers-and-shared-decisions)
````

**Notes on this text.**

- `<date and link>` is the owner's answer to decision 1, as the lead recorded it.
- The four test names and `tools/factcheck/` are **new** in 01 (*plan*). The builder checks each with a
  search at the base. A name that 01 did not build is not written: the sentence is reported, not adapted.
- The page names no saved field, no helper `factstest/` and no function of a reader. Those land with 03
  and 08. The rule that a miss is shown binds a reader from the day it asks the table, which is 08.
- **What 01 builds in the core** decides what the page may state as a fact: the kind `encodes`, six rows
  of PHP, steps 1 and 2 of the lookup with the reasons `no_row` and `no_proof`, and the proof `language`
  ([the core](implementation-plan.md#the-existing-contracts)). A rule for a row of a
  package may stand as a rule. A sentence that says what the scanner does with a package, a version or a
  lock file may not. The reviewer reads every sentence of the page against that line.
- The page names no module of a row: 01 builds none
  ([S1](implementation-plan.md#the-row-and-the-table)).

#### The examples of the standard

Each of these sections gets one Desired and one Not desired example
([paired examples](../../../standards/docs-hygiene.md#paired-desired-and-not-desired-examples)). A Desired
example is copied from code that exists at the base, with its path. A Not desired example is taken from the
proposal's [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not) or from
[what the checks found](../../../proposals/unread-code-facts-implementation.md#what-the-checks-found). The
examples are illustrations. They add no rule.

| Section | Desired | Not desired |
| --- | --- | --- |
| What a row holds | One row of 01, as merged, from its row file | "A crediting row without a source and a check" |
| Binding | The reference with the proof `language`, from the lookup test of 01 | "A credit from a spelling": a function of the project with the name of a builtin, [#809](https://github.com/zazzcode/zazzles/issues/809) |
| The safety rule | A row whose check names the version of the language and its date | "An argument that the check did not cover" (`md5` with raw output) |
| Moving a name | None exists yet. Leave it out and say so in the pull request | "A table of today, moved as a whole" (`jsIndependentResults`) |
| When a row is allowed | SQL found from the statement text, with the path the design principles cite | "A row for one sample application" |

The page stays below 300 lines.

### The section "Known exceptions, not yet proven"

**Block L.** The section of the standard. It holds the rules. The entries are on the list page.

```markdown
## Known exceptions, not yet proven

A place on the [list](declared-facts-known-exceptions.md) uses the name of a function, a class or a method
that the scanner does not read, so that a record can move toward Protected. It is not a declared fact.
Nobody checked it against its library, and many of these places do not prove where the name comes from.
Every such place that was found is listed, so that "what Protected may rest on" has no case that is known
and not shown. The list page says how it was made and what that does not make sure.

- **The list has two parts.** In part 1 the names of a place fit a kind of the table. Part 1 is
  closed: no place is added to it, no name is added to a place of it, and a new name that
  credits MUST be a row. When the table does not have its kind yet, the kind is built first,
  with its first row. In part 2 no kind of the table can hold what the place does. A new name
  there, or a new place of that part, is specific code: its specification says why a row cannot
  hold it, and the same change adds or updates the entry.
- **A place leaves the list** when a change makes its names rows, or when its credit is removed. A change
  that does either removes the entry in the same pull request. A change that leaves a credit by spelling
  in place leaves its entry.
- **Part 2 is for good.** Such a place is no kind of the table: what a check accepts, the language of a
  template, a word of the language that a project cannot declare, an input, an entry, an access rule or a
  data model of a framework, or a meaning that no kind states, which the entry then names. The places for
  frameworks are listed whole: most of them only add a record or an input, and some credit.
- **A place of part 1 can hold names that do not fit a kind.** They stay there when its other names become
  rows, and the entry then names what is left and why.
- **A place that credits and is not listed is a defect of this list.** The change that finds it removes
  the credit, or lists the place with the proof that it stood in the code at the commit that the list
  names. A place that was made after that commit is never listed in part 1.
- **Not unread code, and so not listed:** the meaning of syntax that a reader parses, such as a
  cast, a comparison or a type that the language enforces; and the contract of the dangerous
  call itself, such as a bound parameter
  ([how far to trace, point 1](tracing.md#how-far-to-trace)).
```

The first and the last bullet are the plan's and the proposal's text. The others, and the opening, differ
from the proposal as [the table above](#5-the-wording) says. If the owner answers no to decision 21, the
proposal's bullet lands in its place.

### The list page

`.zazz/standards/declared-facts-known-exceptions.md`. [Section 6](#6-the-list-and-how-it-is-made) says how
its entries are made. Its fixed text:

```markdown
---
last_updated_at: <the date of the edit>
---

# Declared facts: the list of known exceptions, not yet proven

This page lists the places in a reader or in shared code that use a name of code that the scanner does not
read, so that a record can move toward Protected. It has every such place that was found. The places for
the inputs, entries, access rules and data models of frameworks are listed whole, and most of them only
add a record or an input. The rules of the list are in
[declared facts](declared-facts.md#known-exceptions-not-yet-proven). Load this page when you change a
listed place, add a name to a reader, or review such a change.

**Read at commit `<the reading commit>`.** Every entry was looked up in the code at that commit. To see
whether a name was added to a place since then, compare its file with that commit.

**This list is not proven complete.** A place that credits and is not here is a defect of the list.

**No place here is checked against its library.** An entry says what the code does, not that it is right.

**How the list was made, and what that does not make sure.** The
[search record](../evaluation/declared-facts-known-exceptions-search.md) has the commands and the counts.
<the limits that the record states, as bullets, in plain words>

## Part 1 · Names that fit a kind of the table

Closed. No place and no name is added.

## Part 2 · No kind of the table can hold it

A new name or a new place here is specific code that its specification justifies.
```

Under each part, one table for each package, in this order: `scan/internal/langjs`, `langphp`, `langpy`,
`langjava`, `parse`, `analysispacks`. A package without a place has no table.

| Part | Columns |
| --- | --- |
| 1 | File and function or table · What it credits · Names · Note · What is planned |
| 2 | File and function or table · What it does · Names · Why no kind holds it · Note |

- **File and function or table:** the file name and the declaration, without a line number.
- **What it credits:** the words of the inventory, such as "a result without content". In part 2 for a
  place of the third table: its group, such as "a request input".
- **Names:** in part 1, every name, as the code writes it at the reading commit. In part 2, the number and
  the first five.
- **Note:** an issue that says the place is wrong for some calls, and "origin proven by" with the function
  where a change proved it. Empty otherwise.
- **What is planned:** a link to the deliverable or the outline of the
  [plan](implementation-plan.md) that moves the names, or "No plan yet". No slice number of the proposal.

If the page has more than 600 lines, its front matter gets the `length_exception` of decision 16, with the
owner's login, the date, the link to the decision and the limit, all taken from the lead. The builder
invents none of them. From 500 lines the page says in one sentence why it belongs together: a reviewer
searches one page for a file name.

### The index and the catalog

`.zazz/standards/index.yaml`, two entries after the entry of `tracing.md`. The first is the proposed one,
with the purpose of S9:

```yaml
  - file: declared-facts.md
    applies_to:
      paths:
        - scan/internal/analysispacks/
        - docs/scan/declared-facts.md
        - tools/factcheck/
      activities:
        - adding or changing a fact about a library, a framework, a package or a builtin, in any language
        - writing reader code that names a library, a framework, a package or a builtin
        - reviewing a change that credits a protection from code that the scanner does not read
    purpose: >-
      Code Scan. Facts about code that is not read: the closed kinds, what a row may hold, binding
      by where a name comes from, the proof that a crediting row needs, and the tests of a row.
      In scan/internal/analysispacks it applies to the files declared_facts*.go.

  - file: declared-facts-known-exceptions.md
    applies_to:
      paths: []
      activities:
        - adding a name of a library, a framework, a package or a builtin to a reader or to shared code
        - changing or removing a place that credits a protection from the name of code that is not read
        - moving names out of a reader into rows of the declared-fact table
    purpose: >-
      Code Scan. The list of every place that credits today from a name of unread code and is no
      declared fact: part 1, closed, and part 2, which no kind of the table can hold. Read with
      declared-facts.md, which has the rules of the list.
```

The builder checks at the base how another entry writes an empty list of paths, and follows it.

`.zazz/standards/README.md`, table "Types", row "Design and project preferences": two more links, after
`tracing.md`.

```markdown
[`declared-facts.md`](declared-facts.md), [`declared-facts-known-exceptions.md`](declared-facts-known-exceptions.md)
```

### `tracing.md`

**"How far to trace", point 4.** Today (*checked*):

```markdown
4. **Code that was not read is shown as a limit**, and the result is then never Protected.
```

It becomes:

```markdown
4. **Code that was not read is shown as a limit.** What such code does leads to Protected in
   two ways only. A [declared fact](declared-facts.md) says what a function of the language or
   of a package does, where the reader proved at that place where the name comes from. Or the
   place in the reader is a
   [known exception, not yet proven](declared-facts.md#known-exceptions-not-yet-proven): that
   standard lists every place that credits such a function today. A new name that credits MUST
   be a declared fact, unless it stands at a place of part 2 of that
   list, which no kind of the table can hold. In every other case the result is never Protected. A name
   that only looks like a known function is code that was not read.
```

**"Following more code only adds records".** New paragraph at the end of the section, before its Desired
example:

```markdown
A row that credits a protection is a change of the other kind: it moves records toward
Protected. The change that adds it MUST list each such record with the row off and on, and
the owner accepts the list.
```

### `scan-design.md`

**"Facts are true of the lines they cite".** These sentences stand in the first paragraph today
(*checked*; the line breaks differ from the proposal's quotation):

```markdown
A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a
record toward safe. Protected needs evidence the scanner read: code the scanner could not follow is shown to the model
and bars Protected.
```

They become:

```markdown
A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a
record toward safe beyond what its evidence shows. Protected needs evidence the scanner read.
What a function of the language or of a package does, which the scanner cannot read, counts in
two ways only: as a [declared fact](declared-facts.md), applied where the scanner proved at the
call where the name comes from, or at a place that the same standard lists as a
[known exception, not yet proven](declared-facts.md#known-exceptions-not-yet-proven). Any
other code that the scanner could not follow is shown to the model and bars Protected.
```

The sentence that follows today, "A limit of the scanner is not a limit of a reader", and the citations
after it stay as they are. One new paragraph follows the first paragraph of the section:

```markdown
A **declared fact** states what code does that the scanner did not read. The record cites what
the scanner did read: the call, and the line that proves where the name comes from, where there is
one: an import, an entry of a lock file, or both. A name of the language itself has no such line:
its proof is that nothing at that place binds the name. The statement about the library comes from a
checked row, and the record names that row. Without that proof there is no declared fact. The record
then says unknown, unless the place is a listed known exception.
```

This differs from the proposed paragraph in two points, and is [open question 2](#12-open-questions).
The proposed text says "the lines that prove where the name comes from, which are an import, an entry of
a lock file, or both": in the core every row is of the language, and the proof `language` has no such
line. It also says
"without that proof … the record says unknown": that contradicts the sentence above it, because
`callValues` records `encoded` for `htmlspecialchars` at a listed place without any proof.

"The record names that row" is true while no record has a declared fact, which is until 08. The reviewer
checks this reading and no stronger one.

### `general-detection.md`

**"Frameworks and libraries: the general rule first".** New paragraph after the two questions, before
"This holds for connectors too":

```markdown
**A new name is a declared fact, where the table has its kind.** When the two answers show that
the name of a library, a framework or a builtin adds precision, and the
[declared-fact table](declared-facts.md) has a kind for what the name adds, a new name MUST be
a row of that table, bound by where the name comes from. It MUST NOT be a new string in a
comparison, a `case` or a map of a reader. A new name that credits a protection MUST be a row: when the
table does not have its kind yet, the kind is built first. The one exception is a place of part 2 of the
list of [known exceptions](declared-facts.md#known-exceptions-not-yet-proven), which no kind can hold. A
place in a reader that credits today stays as a
[known exception](declared-facts.md#known-exceptions-not-yet-proven), and the standard lists
every such place. Code names a library only where a
reader reads a form of that library, such as an entry or a registration, and the specification
says why a row cannot hold it.
```

**"When something is not detected".** A new step 4. The old step 4 becomes step 5, and its first sentence
says "steps 1 to 4". The rest of the old step, from "Accepted reasons", stays.

```markdown
4. **A declared fact about one symbol.** A row says what one function, class or filter of a
   package or of the language does, in one of the closed kinds that the
   [declared-fact table](declared-facts.md) has. Use it for what MUST NOT come from a model
   answer: a fact that credits a protection. Such a row needs a proven origin and a recorded check
   against the real language or library. A row of a package also needs a checked version range.
5. **Specific code for one framework, library or database.** The specification MUST say why
   steps 1 to 4 do not do it.
```

The last two sentences of step 4 differ from the proposed "Such a row needs a proven origin, a checked
version range and a check against the real library." A row of the language has no version range, in the
core and in the whole design ([S2](implementation-plan.md#the-lookup-and-its-cost), step 2). This is
[open question 3](#12-open-questions).

Step 3 keeps "A package costs one table line and no list of its methods." No other page names this step
by its number (*checked*: a search of `.zazz/standards`, `.zazz/architecture`, `.zazz/docs`, `docs`,
`.agents` and `AGENTS.md` for "steps 1 to 3" finds only this line).

### `design-principles.md`

**Principle 1.** New sentences after "Finding the weakness MUST NOT depend on that name.":

```markdown
Where a name adds precision and the [declared-fact table](declared-facts.md) has a kind for
it, a new name is a row with its origin. A new name written into a reader function is the form
to avoid.
```

**Principle 2.** New paragraph after the paragraph that starts "A plain registration entry is data.":

```markdown
A row of the [declared-fact table](declared-facts.md) for one package, or for one language's
own library, is data. Its selection rule, "a row applies only to a name of its language
group", is justified once, in the contract of the table. The lookup has no branch on a
language. A row MUST NOT bring a behavior of its own: the effect of a kind is defined once for
every language.
```

### `code-structure.md`

**"Shared decisions and readers".** New item at the end of the list of responsibilities. The sentence
before the list, "Keep three responsibilities distinct.", becomes "Keep four responsibilities distinct."

```markdown
- **Finding where a name comes from.** This is reading. A Code Scan language package that uses
  declared facts has one function that says what it has for a name at a place, and every
  consumer of a declared fact in that package uses it. The result has one type,
  `analysis.NameRef`, in every language, and it names no package. What the named code does is
  not decided there: it is a row of the [declared-fact table](declared-facts.md).
```

**"1. Package layout".** New rule at the end of the list "Rules":

```markdown
- Declared facts live in `scan/internal/analysispacks`: the row type, the kinds and the lookup
  in `declared_facts.go`, and the rows in `declared_facts_<group>_<family>.go`. What a reader
  hands to the lookup and the origin of a name live in
  `scan/internal/analysis`. `analysispacks` imports no language package and not `parse`. A
  language package MUST NOT add a table of names of its own for a kind that the table has, and
  MUST NOT add a name that credits, except as specific code of part 2 of the list of
  [known exceptions](declared-facts.md#known-exceptions-not-yet-proven).
```

At `fb85dfe7b`, `analysispacks` imports `internal/scanmeaning`, `internal/scanreceipt` and, under
`scan/internal`, `analysis`, `guidelines` and `lang` (*checked* with `go list`). `lang` holds the language
names and is no language package. The builder runs the same command at the base.

### `analyzers.md`

**"Unknown names are never silent".** New sentence at the end:

```markdown
A package or a symbol that has no row, and that no place of the list of
[known exceptions](declared-facts.md#known-exceptions-not-yet-proven) names, is such a name:
the record stays, with `unknown` and a gap that names the callee.
```

**"Add a form".** New item in the checklist, after the item on `protection_forms*.go`:

```markdown
- [ ] A new name of a library, a framework or a builtin, of a kind that the declared-fact table
  has, is a row in `analysispacks/declared_facts_*.go`, not a string in the reader. A row that
  credits has its source and its check. Its page `docs/scan/declared-facts.md` is generated.
```

### `testing.md`

**"Evidence for readers and shared decisions".** New item at the end of the list:

```markdown
- **Declared facts.** For each row and each reader that can bind it, run three generated
  programs: the name bound to its origin, the name defined by the project, and the same
  spelling from another origin. Only the first gets the fact. A row that credits also needs a
  check against the real language or library, recorded in the row. A generated comparison states
  how many of its cases are different.
```

Two phrases differ from the proposed item: "bound to its origin" for "bound to the package", and "the
real language or library" for "the real library". The rows of the core have no package. This is a part
of [open question 3](#12-open-questions).

### `spec-hygiene.md`

**"Scope and exclusions are explicit".** New paragraph at the end:

```markdown
A contract that adds or changes rows of the [declared-fact table](declared-facts.md) lists
them: the ID, the kind, the scan that showed the gap, why the general steps do not close it,
and for a crediting row the versions and the kind of its check. A contract that moves names
out of a reader lists each name with what it means today, and each name that stays with the
reason.
```

### `.zazz/architecture/README.md`

**"Analyzer terminology".** New row after "Contract, API model":

```markdown
| Declared fact | A checked statement of a closed kind about a symbol of a package or of the language's own library. It applies only after the reader proved where the name comes from |
```

**"Where a rule belongs".** New row at the end of the table, and one sentence under the table:

```markdown
| Declared facts | What a symbol of a library or of the language does, as rows of closed kinds | All languages |

The language layer proves where a name comes from. What the named code does is a declared
fact, and its effect is defined once.
```

**"Packages", Code Scan.** Two rows change. Today they end with "shared code" and "answer meanings"
(*checked*):

```markdown
| `scan/internal/analysis` | The shared records, their validation, saved reports, run manifest, shared code, the origin of a name |
| `scan/internal/analysispacks` | Families, components, contracts, questions, strategies, answer meanings, declared facts |
```

### `AGENTS.md`

One new row in "Load context by task", after the row that starts "Support a framework, library or driver":

```markdown
| Add or change a fact about a library, a framework or a builtin, in any language | [Declared facts](.zazz/standards/declared-facts.md), after [the general rule first](.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) |
```

### The proposal and its index

- `.zazz/proposals/unread-code-facts.md`, section "Outcome": one line for each of the decisions 1 to 19,
  with the owner's answer, the date and the link that the lead gives. "Open" is removed. A decision that
  the owner has not answered is written "not decided". The table "Decisions for the owner" of the proposal
  is not edited.
- `.zazz/proposals/proposals.imdex.md`: in the row of the proposal, the cell "Next decision" says what was
  decided and links [this initiative](index.md) and the standard. The summary cell is not rewritten.

### Standards that carry `last_updated_at`

Each edited standard that has the field gets the date of the edit
([front matter](../../../standards/markdown-structure.md#yaml-front-matter)).

## 6. The list and how it is made

This section is the method. Its result is the list page and the search record.

### What a place is

A **place** is one function or one table in a Go file that is no test, together with one thing that it
does with a name of unread code. A function that credits in two ways is two places, as in the inventory:
`callValues` in `scan/internal/langphp/calls.go` has four. An entry is found by package, file, declaration
and what it credits.

A **credit site** is one statement that writes something a rule for Protected reads: a protection word, a
guard, a fact for the model. A place has one or more credit sites. The search accounts for credit sites
([D-8](#d-8--the-search-accounts-for-each-crediting-arm-not-for-each-function)).

### What goes on the list

| The place | On the list? |
| --- | --- |
| It is in the first or the second table of the inventory, and it still credits from a name of unread code | Yes |
| It is in one of those tables, and at the reading commit it no longer credits from a name | No. The search record says what was read |
| It is in the third table: an input, an entry, an access rule or a data model of a framework | Yes, in part 2, whether it credits or only adds. The search does not sort these 293 one by one, and the page says so. It is left out only when its declaration is gone |
| The search finds it, and it credits from a name of unread code | Yes |
| The search finds it, and it only adds a record, a dependency or a `raw` | No. Only crediting places are searched for |

### What is known before the work starts

*Checked* on 2026-12-28 at `fb85dfe7b`, by a word search for the declaration in the named file:

- The three tables of the inventory have 150, 19 and 293 rows: 462.
- For all 462, the named file exists and holds the named declaration. This shows that nothing was renamed
  or removed. It does not show that the names inside a place are the same.
- The plan expects 109 entries in part 1 and 353 in part 2, by the inventory's last column
  ([S9](implementation-plan.md#the-standards)). [The sort rule](#which-part) of this contract
  moves the three places whose only names are `die` to part 2, so the expectation here is 106 and 356,
  before the places that the search adds.
- The inventory took its names at `f726a044b`. That commit is an ancestor of `fb85dfe7b`. Since it, 65 Go
  files that are no test changed in the seven packages that the inventory searched: 18 in `langjava`, 9
  in `langphp`, 37 in `langpy`, 1 in `parse`.
- **Two places that the inventory missed,** found by the review of this contract:
  `get_param_as_bool` in `call` of `scan/internal/langpy/calls.go`, which gives `non_content`, and
  `digitGuard` with `phpDigitPatterns` in `scan/internal/langphp/sql_digit_guard.go`, which gives the fact
  `digit_pattern_value` for a `preg_match`. They are the control of the search: see step 7.
- `twigMarkupFunctions` in `scan/internal/langphp/twig_write.go` has no row of its own in the inventory.
  It is named inside the row of `callWrite`.
- **Three more places from the reviews of the other contracts** (*checked* that each declaration exists):
  `apply` in `scan/internal/langphp/twig_functions.go`, which is on the inventory as giving the value of a
  Twig call, and where the seven Twig names also credit the field's own value by their spelling; the arm
  for `fopen`, `readfile`, `file`, `file_put_contents` and `unlink` in `callValues`, which returns a value
  without the sources of its arguments; and `accountCall` in
  `scan/internal/langphp/recovery_delivery.go`, which takes `random_bytes`, `random_int` and
  `openssl_random_pseudo_bytes` for a strong secret by their names. What each credits was not read
  further for this contract.
- **The base has 09, 07 and 01 below it.** 07 changes `callValues` and `guards.go`, so step 2 reads them
  again. 01 adds the table. 09 adds tests and fixtures only (*plan*).

These numbers are an expectation. The builder makes them again at the reading commit.

### The reading commit

The reading commit is the tip of `scan-declared-facts-01-table` from which the branch of 02 starts. 02
changes nothing under `scan/`, so the code at the head of 02 is the code at the reading commit. If a merge
of the parent or of `stage` brings a change under `scan/internal/` into the branch, steps 2 to 6 are
repeated for the merged range, and the page names the new commit.

**Before the draft is marked ready,** the builder fetches `stage` and runs steps 2 to 6 once more for the
files that differ between the reading commit and `origin/stage`. A crediting place that another pull
request brought to `stage` in that time is no breach: the rule was not in force. It is reported to the
lead, who has the lowest open branch merged with `stage`, so that the place is in the code of this branch
and gets its entry here.

### The seven steps

Scripts are written in the scratch directory, are not committed, and their text goes into the search
record. No model is asked. Nothing is downloaded.

1. **From the inventory to the code.** For each of the 462 rows, find the declaration at the reading
   commit by its declaration line or with `gopls`, not by a word in the file. Read the whole declaration,
   not only the arm that the row names. Give the row one outcome:

   | Outcome | What the builder does |
   | --- | --- |
   | Found, and it still does what the row says | An entry |
   | Found, and it credits something else, or no longer credits from a name | By [what goes on the list](#what-goes-on-the-list). The record says what was read |
   | Moved or renamed | An entry under the new file and name. The record names the commit |
   | Gone | Left out. The record names the commit that removed it and where its credit went. A successor that credits is an entry |
   | Not decidable | Stop for this place and ask the lead |

   Each arm of the declaration that credits from a name and that no row of the inventory covers is a new
   place.
2. **From the changed code to the places.** List the Go files that are no test and that changed since
   `f726a044b`, in `scan/internal/langjs`, `langpy`, `langphp`, `langjava`, `parse`, `analysispacks` and
   `judge`. In each function and table that was added or changed, read each comparison with a name, each
   `case` and each list of names. A place that credits from a name of unread code is an entry. The files
   that 01 added for the table are the table and are no place.
3. **From the policies to the seeds.** In `scan/internal/judge`, and in the two saved readers that repeat
   the rule for Protected, list everything that a rule reads on the way to Protected: each protection
   word, each guard and key constant, each fact for the model that a rule or a question treats as a
   protection, such as `digit_pattern_value`. Add the words that the inventory names: the protection
   words of each reader, the modes of the JavaScript XSS reader, and the constants `analysis.PathGuard…`,
   `analysis.Guard…`, `analysis.Key…` and `analysis.CommandValue…`. The record has the seed list and says
   where each seed was taken from.
4. **From the seeds to the credit sites.** In the seven packages, find every statement that writes a seed.
   Each is a credit site. For each one, say what decides it:

   | What decides the credit site | Result |
   | --- | --- |
   | A quoted name of outside code, the text of a callee, or a table of such names, here or in what this statement consults | A place. Its names for this credit are an entry, or a part of one |
   | Syntax that the reader parses, or code of the project that was read | No place. One line in the record |
   | A credit that is passed on, compared or judged by a policy | No place. One line in the record |

   "What this statement consults" goes one step inward: the functions and tables of the scanner that the
   statement, or the condition that guards it, calls or reads directly. This is where a place answers with
   a boolean or a table is read elsewhere. The step goes one call deep and no further. The record gives
   the number of credit sites, and the number of each result. The inventory found 135 declarations with a
   credit word. The record gives the number of declarations too and explains the difference.
5. **From the protection catalog to the places.** Each form in
   `scan/internal/analysispacks/protection_forms*.go` names its recognizer. Each recognizer is on the list.
6. **The places that the contracts found.** The PHP reader credits a builtin by its name outside
   `callValues` and `guards.go`: in `authorization_guards.go`, `deserialization_guards.go`,
   `log_content.go`, `mass_assignment.go` and `upload.go`
   ([S9](implementation-plan.md#the-standards)). Each of these files has rows in the inventory.
   The builder reads each file whole and confirms that every such arm is an entry. The reading of the
   flags of `htmlspecialchars` for an attribute in the PHP reader is an entry of its own in part 1.
   `twigMarkupFunctions` is an entry of its own in part 1. The three places from the reviews are read:
   `apply` in `twig_functions.go` gets a note that seven of its names credit the field's own value; the
   file arm of `callValues` and `accountCall` each get an entry for what the reading shows that they
   credit. If the reading shows no credit, the record says what was read.
7. **The control, then sort and write.** Before any entry is written by hand, check that steps 1 to 4
   found the two known misses on their own: an entry that holds `get_param_as_bool`, and one for
   `digitGuard` with `phpDigitPatterns`. If a step that should have found one did not, the step is
   changed and run again. The entry is not simply added. Then sort by the rule below, read the names of
   each place of part 1 in the code, and write the entries.

### Which part

The rule sorts by what the place is. The inventory's last column is a hint, not the rule.

| The place | Part |
| --- | --- |
| A row of the inventory's third table | 2 |
| What a check accepts: a membership test, a pattern, a validation library, a signature check | 2 |
| The language of a template: its own escaping, its own variables | 2 |
| Its only names are words of the language that a project cannot declare, such as `die`, `exit`, `isset` and `empty` of PHP | 2, wherever the place is. `callValues`, `terminatingCall`, `authzExits` and `phpExitCall` are sorted alike |
| The inventory says that no kind states what the place means, such as `jsIndependentResults`, `conversionCallees` and `phpTextFunctions` | 2, with that meaning in the entry |
| Some or all of its names fit a kind: an encoder, a result without content, a result that carries an argument, a call that stops, a settled value, a root that a framework enforces, what a call in a template writes | 1. A name of the place that the plan keeps in the reader is named in the entry with its reason |
| In doubt | 1. It is the stricter part |

The builder lists for the reviewer, in the pull request, each place whose part differs from the
inventory's last column.

### The notes

- [#860](https://github.com/zazzcode/zazzles/issues/860), [#861](https://github.com/zazzcode/zazzles/issues/861)
  and [#862](https://github.com/zazzcode/zazzles/issues/862) stand in the note of the entries that they
  are about. The builder reads each issue with `gh issue view` and names the entry from the issue, not
  from this contract. [#809](https://github.com/zazzcode/zazzles/issues/809) stands in the note of the
  entries of `callValues` that credit a function, while it is open.
- **07 is below this branch.** The entries whose arms ask the proof of 07 get the note "origin proven by"
  with the name of that function in backticks, as 07 merged it. The builder finds those entries from the
  diff of 07, not from this contract, and checks that
  `scan-declared-facts-07-php-builtin-proof` is an ancestor of the base. No entry is removed for that
  reason: a real builtin keeps its credit without a row until 08. The other PHP places that credit a
  builtin by name, in the five files of step 6, get no such note unless the diff of 07 shows the proof
  there.
- **The six names that are rows since 01** (`htmlspecialchars`, `htmlentities`, `urlencode`,
  `rawurlencode`, `escapeshellarg`, `strip_tags`) stay in their entry of `callValues`. No reader asks the
  table before 08, so the arm still credits them by its own code. The note says "a row exists".

### The search record

`.zazz/evaluation/declared-facts-known-exceptions-search.md`, **new**. It holds:

- The reading commit, the date and the model that did the work.
- For each step: the commands or the script, and the counts.
- Step 1: the number for each outcome, one line for every row whose outcome is not "found, and it still
  does what the row says", and each arm that became a new place.
- Step 2: each file, the declarations read, and the places found.
- Step 3: the seed list, with the source of each seed.
- Step 4: every credit site with its file, its declaration, its seed and its result. This is the long
  table of the record.
- Steps 5 and 6: each recognizer and each file, with its entries.
- Step 7: which step found each of the two known misses.
- The totals: entries of part 1 and of part 2 for each package, places added, places left out.
- **What this does not make sure,** in the builder's own words. At least these four. The list is not
  proven complete. A credit whose seed is not in the seed list is not found. A name that decides a credit
  more than one call away from the credit site is not found. The 293 places for frameworks were not
  sorted into those that credit and those that only add, and their names were not read one by one.
- The reviewer's sample and its result ([check C-7](#9-test-strategy)).

### A place that is found later

| When | What happens |
| --- | --- |
| During 02, by any step or by the review | It is added in this pull request, to the part that the rule gives. After 02, part 1 does not grow |
| It reached `stage` from another pull request after the reading commit and before 02 merged | It is no breach. If [the last run](#the-reading-commit) saw it, it has its entry. If not, the first change that finds it lists it with the proof that it was on `stage` before the merge commit of 02, and the lead tells the owner |
| After 02, and it stood in the code at the reading commit | It is a defect of the list. The change that finds it removes the credit, or lists it with the output of `git show <reading commit>:<file>` that shows the place. The pull request says so in its first paragraph |
| After 02, and it was made after the reading commit, with names that fit a kind | It is a breach of the rule. The names become rows, or the credit is removed. It is never listed |
| After 02, and it is specific code of part 2 | Its specification justifies it, and the same change lists it |

When the review of 02 finds a missed place, the builder first says which step should have found it. When
a second pass finds one more by the same route, the builder does not add that place. It changes the step
that missed both, runs it again and records the change
([stop rule](../../../standards/design-principles.md#4-nothing-fragile)).

## 7. Agent implementation rules

- Work only in the lane worktree, on `scan-declared-facts-02-standard`, started from the reviewed tip of
  `scan-declared-facts-01-table`. Verify the path, the branch and the status before the first edit.
- Commit and push the branch. Open a draft with the base `scan-declared-facts-01-table`. Do not merge, do
  not force push, do not mark the draft ready: the lead does that after the
  [review and fix loop](../../../standards/pr-process.md#zazzles-checks-for-the-pr-skills).
- Title label `[DOC]`. The body gives the counter's summary line with its base, beside the estimate of 20.
- One implementer. It may start a helper for steps 1 to 6 of [section 6](#the-seven-steps), with an explicit
  model that is not Fable, the model at the start of the helper's description, and the helper named with
  its model in the report. A helper edits no tracked file.
- The reviewer did not write the change. It edits nothing. At least two passes and at most four.
- Append to the run log after each phase: commands, counts, deviations, questions.
- No paid model call, no download, no secret in a tracked file, no tool memory note.

### Halt conditions

Stop the affected work and tell the lead when:

1. A start gate is not met: 01 is not reviewed, or the owner's answer to decision 1, 12, 14, 15, 21 or 26
   is not recorded. A no to decision 21 is no halt: the proposal's bullet lands. A no to decision 16 is no halt: the list is then two pages, one for each part, each with its
   own entry in the index and the catalog.
2. A block of [section 5](#5-the-wording) is false of the scanner at the reading commit, or names
   something that 01 did not build.
3. A place of step 1 is not decidable.
4. The search adds more than twenty places to part 1. Report the count and the routes before going on:
   the inventory is then weaker than this contract assumes, and the owner may want to see the list first.
   The same holds when step 7 shows that a step had to be changed twice.
5. The list page would pass 600 lines and the lead has no recorded approval.
6. The work would need a change outside the [scope table](#files).
7. A second review pass finds a missed place by a route that the first pass already showed.
8. An open question of [section 12](#12-open-questions) is not answered and the work reaches the block
   that it is about.

## 8. Acceptance criteria

| # | Criterion | Verified by |
| ---: | --- | --- |
| 1 | Only paths of the scope table changed, and nothing under `scan/`, `agent/`, `internal/`, `audit/`, `cmd/`, `tools/` or `docs/` | C-1 |
| 2 | No status of a record can differ: the code trees at the base and at the head are identical | C-1 |
| 3 | Each block of section 5 is in its document, word for word, at the named place. The text around it is unchanged | C-2 and the reviewer's word-by-word comparison |
| 4 | The old point 4 of `tracing.md` and the old sentence "code the scanner could not follow is shown to the model and bars Protected" of `scan-design.md` no longer stand in a standard | C-3 |
| 5 | Every identifier, path and test name that the new text writes as code exists at the reading commit | C-4 |
| 5a | No sentence of the standard or of a wording block says that the scanner reads a lock file, knows a version, applies a row of a package or has a kind other than `encodes`. Each such thing stands as a rule for a later row or is marked "not yet" | The reviewer reads each sentence against [what 01 builds in the core](implementation-plan.md#the-existing-contracts) and against the code at the base |
| 6 | Every one of the 462 rows of the inventory has an outcome in the search record, and the outcomes sum to 462 | The search record, step 1 |
| 7 | Every entry of the list page names a file that exists and a declaration that is found in it at the reading commit | C-5 |
| 8 | Every entry of part 1 has its names, and each name stands in the place at the reading commit | C-5 and the reviewer's sample of 15 entries |
| 9 | Every file of step 2 has a line in the search record. The seed list names the source of each seed. Every credit site of step 4 has a result: a place with its entry, or one line that says why it is no place | The search record, and the reviewer's sample of 20 credit sites, read in the code |
| 10 | Every recognizer of the protection catalog is an entry. Every crediting arm of the five PHP files of step 6 is an entry. `twigMarkupFunctions` is an entry of its own. The three places from the reviews each have an entry, a note, or a line in the record that says why not | The search record, steps 5 and 6 |
| 10a | The list has an entry that holds `get_param_as_bool` and one for `digitGuard` with `phpDigitPatterns`, and the record says which step found each without help | The search record, step 7 |
| 10b | No word is sorted two ways: every place whose only names are `die` or `exit` is in the same part | Reading the list |
| 10c | The last run against `origin/stage` is recorded with the commit of `stage`, and each place it found has an entry or is reported | The search record |
| 11 | Each new place that the steps found is in the list, and the pull request names them | The pull request body against the search record |
| 12 | The notes name #860, #861 and #862 at the entries that the issues are about. The entries that 07 bound say "origin proven by" with the function, and no other entry does | The reviewer reads the three issues and the diff of 07 |
| 13 | The list page states the reading commit, says that no place is checked, says that the list is not proven complete, and says what the search does not make sure | Reading |
| 14 | The standard has fewer than 300 lines. The list page has at most 600, or carries a `length_exception` whose fields the lead supplied | `wc -l`, and the lead's record |
| 15 | The catalog and the index both name every standard, the two new ones included | C-6 |
| 16 | Markdown lint and the documentation guard pass, and every link and anchor of the changed files resolves | C-8 |
| 17 | The reviewer's sample from the code finds no place that is missing from the list | C-7 |
| 18 | The proposal's outcome has one line for each decision 1 to 19, and the index row links the initiative | Reading against the lead's record of the owner's answers |
| 19 | The search for sentences that contradict the new rule is recorded, with a decision for each hit | C-3 |

## 9. Test strategy

No Go test is added: no code changes. Each check below proves a criterion. The commands run from the
repository root.

| Check | What it proves | Command |
| --- | --- | --- |
| C-1 | Criteria 1 and 2 | `git diff --name-only origin/scan-declared-facts-01-table...HEAD` against the scope table, and `git diff --stat origin/scan-declared-facts-01-table...HEAD -- scan agent internal audit cmd tools docs`, which prints nothing |
| C-2 | Criterion 3 | For each block: the reviewer compares the block of this contract with the added lines of `git diff`, after joining lines. A script may normalize spaces. It may not ignore a word |
| C-3 | Criteria 4 and 19 | `rg -n -i 'not read is shown as a limit\|bars Protected\|never Protected\|lean a record toward safe' .zazz/standards .zazz/architecture .zazz/docs docs AGENTS.md .agents scan/internal/guidelines`. Each hit is recorded as: rewritten here, about a recorded limit and still true, or reported to the lead. No hit outside the scope table is edited |
| C-4 | Criterion 5 | For each name in backticks in the new text: `rg` on its declaration, or `ls` for a path |
| C-5 | Criteria 7 and 8 | A script of the search record reads the list page and looks up each entry at the reading commit with `git show`. It prints the number of entries checked and the number that failed, which is 0 |
| C-6 | Criterion 15 | The Ruby catalog check of [maintenance rules](../../../standards/contextual-split.md#maintenance-rules). Today it prints "23 standards in both lists" (*checked*: 23 files and 23 index entries at `fb85dfe7b`), and after the change 25 |
| C-7 | Criterion 17 | The reviewer, without the search record open, picks 15 places from the code: five each in `langjs`, `langphp` and `langpy`. It starts from a test that expects a protection and follows the credit back to the name that gives it. Each of the 15 is on the list. A miss is a `[rock]` |
| C-8 | Criterion 16 | `go run ./tools/mdlint -all .zazz/standards .zazz/architecture .zazz/proposals .zazz/evaluation .zazz/specifications/initiatives/scan-declared-facts` and `go run ./tools/mdlint AGENTS.md`, then `go test ./tools/docguard` |
| C-9 | The size | `go run ./tools/prsize -base "$(git rev-parse origin/scan-declared-facts-01-table)"` |

**The control for C-5.** Before the script is trusted, change one entry of a copy of the page to a
declaration that does not exist, and see the script report it.

**Existing tests.** None changes, so no [test change alert](../../../standards/pr-process.md#test-change-alert)
is needed. The builder still runs `go test ./tools/...` once, because `tools/docguard` reads Markdown.

**What is not verified by any check.** That the list is complete. Section 6 says what was done and what
stays open, and the list page repeats it.

## 10. Execution sequence

1. **Gates.** Confirm the branch, the base and the recorded decisions. Run C-6 and C-8 on the untouched
   base, so that a later failure is known to be new.
2. **The names of 01.** Run C-4 for the names of section 5 against the base. Record differences. Stop on
   halt condition 2.
3. **The search.** Steps 1 to 6 of [section 6](#the-seven-steps), then the control of step 7. Write the search record as the steps run,
   not after.
4. **The list page.** The sorting and writing of step 7. Run C-5 with its control. Count the lines.
5. **The standard.** Write it from section 5. Add the examples. Add the two entries of the index and the
   two links of the catalog. Run C-6.
6. **The two rewritten rules.** `tracing.md` and `scan-design.md`. Run C-3.
7. **The additions.** The other standards, the architecture README and `AGENTS.md`, one commit for each
   document or for a group that a reviewer reads together.
8. **The proposal.** Its outcome and its index row, from the lead's record.
9. **The indexes.** The state of 02 in the two specification indexes.
10. **The last run against `stage`,** as [the reading commit](#the-reading-commit) says. It is repeated
    just before the lead marks the draft ready.
11. **Checks and draft.** C-1, C-8 and C-9. Open the draft. The body has: the size line, the totals of the
    search, the places added, the places whose part differs from the inventory's last column, each
    difference from the names of this contract, and what is not verified.
12. **Review.** The reviewer runs C-2 and C-7 itself, in each pass.

## 11. Definition of done

- [ ] Every criterion of [section 8](#8-acceptance-criteria) is met, with its evidence in the run log.
- [ ] The search record is committed and linked from the list page and the pull request.
- [ ] The open questions are answered, and each answer is in the change log of this file.
- [ ] The Feature issue for the check of the list in `tools/docguard` is filed and linked.
- [ ] The review passes ended as the [PR process](../../../standards/pr-process.md#review-passes-run-in-series)
      says.
- [ ] Each limit that the pull request names and does not fix has an issue
      ([a known gap](../../../standards/project-preferences.md#specifications-and-review)).
- [ ] The lead told the writers of 03 and 08, and of each deferred contract, what
      [later deliverables keep](#what-later-deliverables-keep).

## 12. Open questions

The owner was not present when this contract was drafted. Four earlier questions are now decisions of the
plan: a missed place of the list is [decision 21](implementation-plan.md#decisions-for-the-owner), the
text of the standard is decision 26, the fields of a `length_exception` are part of decision 16, and the
edits that follow from the two parts are covered by decision 15. Three questions are open: two from the
review of this contract, and one from the core. Each changes wording that the owner approves.

| # | Question | Recommendation | If the answer is no |
| ---: | --- | --- | --- |
| 1 | The list section of the standard says more than the proposal and S9 give. May it say that a listed place uses a name "so that a record can move toward Protected", that the places for frameworks are listed whole although most only add, that part 2 also holds a word of the language and a meaning that no kind states, that a place of part 1 can keep names that do not fit, and that the list is not proven complete? | Yes. The proposal's opening says that every listed place "credits a protection today". That is false for most of the 293 places for frameworks, by the inventory's own words. Its classes of part 2 do not cover `jsIndependentResults` or `die` | The proposal's opening and its bullet on "Stays" land. The builder then lists only the places of the third table that credit, which means sorting all 293 one by one, and the places without a class go to part 1 |
| 2 | May the new paragraph of `scan-design.md` differ from the proposed one, as [section 5](#scan-designmd) gives it? | Yes. The proposed paragraph says that the record says unknown without a proof, which is false at every listed place, and that the proof is always a line, which is false for every row of the core | The proposed paragraph lands, and it is false of the first record that names a row, in 08 |
| 3 | May step 4 of `general-detection.md` say that only a row of a package needs a checked version range, and may the item of `testing.md` say "bound to its origin" and "the real language or library"? | Yes. Every row of the core is a row of the language, with no package and no range. The proposed sentences are false of all six | The proposed sentences land, and the standards ask of each row of the core what it cannot have |

**For the lead.** Decision 26 should name the three questions, because the owner approves the text of section
5 as a whole. If the plan takes them in, S9 gets three more amended blocks: `scan-design.md`, step 4 of
`general-detection.md` and the item of `testing.md`.

## 13. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, ignored by Git, shared by the stack, with one section
for each deliverable. Append only. At the start of a session read the section "02" and `git log` of the
branch. Record the checks of standards, the answers to the open questions, each phase with its commands
and counts, each deviation, and the reviewer's findings.

## 14. Agent implementation prompt

```text
You implement deliverable 02 of the Zazzles initiative "Declared facts": the standard and the
list of known exceptions. You change documents only. You change no code and no test.

Contract (read it end to end first):
.zazz/specifications/initiatives/scan-declared-facts/02-standard-and-known-exceptions.md

Worktree: the lane worktree you are started in. Branch: scan-declared-facts-02-standard,
started from the reviewed tip of scan-declared-facts-01-table. Draft pull request base:
scan-declared-facts-01-table. Integration branch: stage. You never merge and never force push.
Verify the path, the branch and a clean status before the first edit.

Required reading, before any edit: AGENTS.md, .zazz/standards/design-principles.md (its four
principles and five questions bind this work), .zazz/standards/agent-execution.md, and the
table in section 1 of the contract. Then read the run log,
.zazz/ephemeral/scan-declared-facts-run-log.md, section "02".

What you build:
1. The search of section 6 of the contract, in its seven steps, and its record in
   .zazz/evaluation/declared-facts-known-exceptions-search.md.
2. The list page .zazz/standards/declared-facts-known-exceptions.md, in two parts.
3. The standard .zazz/standards/declared-facts.md, with the text of section 5.
4. The wording blocks of section 5 in the other documents, word for word.
5. The proposal's outcome and the index rows, from the owner's answers that the lead gives you.

Rules that are not yours to bend:
- The wording is the owner's. Land each block as written. If a block is false of the code at
  the reading commit, or names something that deliverable 01 did not build, stop and report.
  Do not rewrite it.
- Read the names of a place in the code. Copy no count from the inventory.
- Account for every credit site, not for every function. Read a listed function whole.
- Do not add the two known misses by hand. Step 7 says what to do when a step did not find them.
- Never say that the list is complete. Say what the search did and what it cannot show.
- Deliverables 09, 07 and 01 are below your branch. The table has the kind encodes, six rows of
  PHP and the proof language, and nothing for a package, a version or a lock file. State
  nothing as built that is not. Write the note "origin proven by" for the entries that 07 bound.
- Look up a place by its declaration, not by a word in a file.
- Touch only the paths of the scope table in section 3.
- Follow the halt conditions of section 7. Follow the order of section 10.
- Never call a listed place checked.

If you start a helper agent: give it an explicit model, not Fable. Put the model at the start
of its description, for example "[sonnet] step 1 lookup". It edits no tracked file. Your report
lists each helper with its model.

No paid model call. No download. No secret in a tracked file. No tool memory note.

Checks before the draft: C-1, C-3, C-4, C-5 with its control, C-6, C-8 and C-9 of section 9.
Put each command and its result in the run log.

Report to the lead: the files changed, the totals of the search, each place added, each
difference from the names in the contract, the result of each check, what is not verified, and
the exact model that ran. The reviewer is a different agent and runs C-2 and C-7 itself.
```

## 15. Implementation and review change log

Accepted steering, review findings and answers to the open questions update the sections above in place.
This section records what changed and why.

No changes recorded. Delete this line when adding the first entry.
