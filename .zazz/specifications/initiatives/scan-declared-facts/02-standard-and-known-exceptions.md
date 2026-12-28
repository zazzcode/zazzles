# Declared facts 02 — The standard and the list of known exceptions

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-02-standard`
**Initiative:** [Declared facts](index.md), deliverable 02 of the
[implementation plan](implementation-plan.md#02--the-standard-and-the-list-of-known-exceptions)
**Milestone:** none assigned
**Deliverable:** the standard `declared-facts.md`, the list of known exceptions in two parts, the rewritten
sentences of two standards and the short additions to eight more documents
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree. This deliverable is one branch and one pull request
**PR base:** `scan-declared-facts-01-table` · **Integration branch:** `stage` · **Merge policy:** human review
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved. Nothing here is built
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "02" · **Tracking:** the run log only
**Implementer:** Opus · **Reviewer:** Fable, as the [plan](implementation-plan.md#specifications-to-write) gives them

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions) · [5 The wording](#5-the-wording) ·
[6 The list](#6-the-list-and-how-it-is-made) · [7 Rules](#7-agent-implementation-rules) ·
[8 Acceptance](#8-acceptance-criteria) · [9 Checks](#9-test-strategy) · [10 Sequence](#10-execution-sequence) ·
[11 Done](#11-definition-of-done) · [12 Open questions](#12-open-questions) · [13 Run log](#13-run-log) ·
[14 Prompt](#14-agent-implementation-prompt) · [15 Changes](#15-implementation-and-review-change-log)

**How statements are marked.** *Checked*: looked up in this checkout at `fb85dfe7b` with a search, on
2026-12-28. *Plan*: taken from the plan or the proposal and not checked again. A name that does not exist
yet is marked **new**.

## 0. Capability

### Why we need this

Two standards say that code which was not read never leads to Protected. The scanner does it at many
places: `callValues` credits `htmlspecialchars` by its spelling, and nobody recorded a check. After
deliverable 01 a checked table exists, and the standards still forbid its use. A reviewer has no list of
the places that credit today, so a new name in a reader looks like every old one.

### What changes

- One new standard says what a declared fact is, what a row may hold, how a name is bound and what a
  crediting row needs.
- One page beside it lists every place that credits today from a name of unread code. Part 1 is closed.
  Part 2 holds what no kind of the table can express.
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
| [Implementation plan](implementation-plan.md) | [Decisions for the owner](implementation-plan.md#decisions-for-the-owner), [S3](implementation-plan.md#s3--the-safety-rule), [S8](implementation-plan.md#s8--no-table-moves-as-a-whole), [S9](implementation-plan.md#s9--the-standards-wording), [02](implementation-plan.md#02--the-standard-and-the-list-of-known-exceptions), [pull requests](implementation-plan.md#pull-requests) |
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
   2, or left out with a recorded reason.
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

- The blocks that [S9](implementation-plan.md#s9--the-standards-wording) gives to other deliverables: the
  paragraph of `analyzers.md` in "What Protected needs" (04), `saved-results.md` and `decisions.md` (03),
  the clause of `code-structure.md` on the saved reference to a row (03), the user pages (03 and 04),
  the name `factstest/` in the purpose of the index entry (04), and step 3 of "When something is not
  detected" (the first row of `operation`).
- Any change to a reader, to the table of 01, to a test or to a tool.
- Checking a listed place against its library, and repairing #860, #861 or #862.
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

The standard names all ten kinds and marks which the table has. On the day 02 lands that is `writes`
only. **Why:** "every sentence must be true on the day it lands". A list of ten kinds without the mark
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
**Why:** otherwise "I found it" is a way to add a new crediting place to a closed part. This clause is new
wording, so it is [open question 1](#12-open-questions).

### D-6 — The search is recorded in a tracked page

The plan says that the pull request records the search. The record has several hundred lines, so it is a
page under `.zazz/evaluation/`, beside the inventory, and the pull request body links it and states its
totals. **Why:** the next person who doubts the list needs the commands, and a pull request body is not
found from the standard.

### D-7 — The list page has its own entry in the catalog and in the index

The [catalog check](../../../standards/contextual-split.md#maintenance-rules) fails when a file in
`.zazz/standards/` has no entry in both lists (*checked*: the check compares the sorted file names). The
plan names one entry. This contract adds the second, selected by activity only, so that an agent who adds
a row does not load the list. This is reported to the lead as a gap of the plan.

### The five questions

1. **Which pattern is this?** A rule of the project says "never", and the product does it at known places.
   The rule is rewritten to say what is allowed, and every existing case is listed.
2. **Which rule finds it, and which three cases show that?** A credit from unread code is lawful as a
   checked row or at a listed place. Three cases: the filter `length` of `twig/twig` (a row of 01); the arm
   of `callValues` for `htmlspecialchars` (part 1, to become rows); `isRoleGuard` in
   `scan/internal/langphp/authorization_guards.go` (part 2, an access rule of a framework).
3. **Does it hold in every supported language?** Yes. The standard and the list rules name no language.
   The list is sorted by package only so that a reader finds a file. No rule differs by language. No
   language-specific reading is added.
4. **What is the simplest version, and what would be lost with it?** One sentence, "a declared fact may
   credit", without a list. The standards would then be false for every credit of today, and a reviewer
   could not tell a new name from an old one.
5. **How does it fail, and does somebody see it?** A place that credits and is not listed. The four ways of
   the inventory and the two that this contract adds reduce it, and the reviewer draws a sample from the
   code. What stays unproven is written on the list page. A later change that finds such a place must list
   it or remove the credit.

### Language-specific conditionals in shared code

None. This deliverable changes no code. The paragraph that it adds to design principle 2 states a rule
whose justification is in the contract of deliverable 01
([plan, row 5](implementation-plan.md#language-specific-conditionals-in-shared-code)).

### What later deliverables keep

| Contract | Who relies on it |
| --- | --- |
| The anchor `declared-facts.md#known-exceptions-not-yet-proven` | Six other standards link it |
| The headings of the standard as [section 5](#the-new-standard) gives them | 03, 04 and 08 add to named sections |
| One entry of the list is one table row, found by package, file, declaration and what it credits | 05, 06b and 08 remove or shorten entries. 07 changes only the note |
| The column "In the table" of the kinds table | The deliverable that builds a kind sets it. 08 sets `encodes`, `independent` and `carries` |
| The reading commit is updated only when the whole list is read again | Every later review compares against it |

A later deliverable that needs one of these changed stops and asks for an update of this contract.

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
| `code-structure.md`, "Keep three responsibilities distinct" | "three" becomes "four" | [Open question 2](#12-open-questions) |
| The fourth bullet of the list section | The proof that a missed place is old | [Open question 1](#12-open-questions) |
| The second and third bullet of the list section, and the lines above the list | Follow the two parts and the list page | [Open question 3](#12-open-questions) |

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
| `encodes` | The result is the content of one argument, encoded or sanitized so that it cannot leave the named places of use | Credits | Not yet |
| `independent` | The result holds no text of its arguments beyond one class, such as a number or a digest | Credits | Not yet |
| `writes` | What a call in a template writes to the page | Credits | Yes |
| `contains` | The call refuses an operand that leaves the directory in another argument | Credits | Not yet |
| `settled` | The value is decided before a request arrives | Credits | Not yet |
| `stops` | The call does not return to the statement after it | Credits | Not yet |

A change that builds a kind sets its mark here. The rows themselves are on the generated page
[`docs/scan/declared-facts.md`](../../docs/scan/declared-facts.md).

## When a row is allowed

- **The general rule comes first.** A row is allowed only where the steps of
  [when something is not detected](general-detection.md#when-something-is-not-detected) cannot give the
  result without a name. SQL is found from the statement text and needs no row for a driver.
- **A missing row costs precision, never a record.** Without a row the record is still there, with
  `unknown` and a gap that names the callee.
- **A row follows a gap that a scan showed.** The contract names the scan and lists the rows
  ([scope and exclusions](spec-hygiene.md#scope-and-exclusions-are-explicit)).
- **No row is for one application.** A helper of a project is project code: it is read, or it stays
  unknown. No row, fixture or test of a row names a sample application.
- **A row that a model or a scan proposes is a proposal** until its check is recorded.

## What a row holds, and may not hold

A row names its ecosystem, its package as the manifest writes it, the namespace of the thing, the module
as an import names it, the symbol, the kind and the fields of that kind. A crediting row also names its
checked versions, its source and its check.

**A row holds data, never logic.** It MUST NOT hold:

1. A pattern or a wildcard. A symbol is one plain name.
2. A bare spelling without an origin. A row of a package names the package.
3. A credit without a source and a check.
4. Anything of one application: a file, a route, a project name.
5. A list of the forms of a call.
6. A verdict or a status.
7. A field of another kind.

The compiler or `TestDeclaredFactsValid` in `scan/internal/analysispacks` refuses each of these. When no
kind can express what a library does, stop: that is a question for a new kind.

## Binding: by where a name comes from, never by its spelling

A name gets a fact only where the reader proved, at that place, where the name comes from.

| Proof | The reader shows |
| --- | --- |
| `language` | Nothing at this place binds the name: no declaration of the project, no import, no local name. So it can only be the language's own |
| `import` | An import that the reader resolved binds the name to a module outside the project, and nothing binds it again before this place |
| `locked` | The language has no import for this name. The reader read every place where the project can define such a name, and none defines it |

- **The reader names no package.** It hands in the name, its proof and one function that answers for the
  packages of the owning project. The lookup finds the row and asks about the row's package. A reader
  that looks into the table to build its question binds by spelling again.
- **One function in each reader** says what the reader has for a name at a place. Every use of a declared
  fact in that reader calls it.
- **Only the binding forms that the reader reads give a proof.** Every other form gives none. Do not write
  a list of the ways in which a name can be hidden.
- **The lock file and the manifest are those of the project that owns the file.** When two projects can
  own it, there is no proof. A range in a manifest is no version.
- **Precedence.** A definition of the project wins, and the reader reads it. A nearer binding wins. No
  proof, no fact. Two packages of the project with a row for one name: no fact.
- **A spelling may deny a credit. It MUST NOT give one.**

## The safety rule

A declared fact only adds precision.

| The row | The proof | What the row needs |
| --- | --- | --- |
| Adding | Any of the three. With `locked`, the project locks or requires the package | The generated programs of [evidence](#evidence) |
| Crediting, of the language itself | `language`, or `import` of a module of the language's own library | The same, and a run against the language |
| Crediting, of a package | `import` or `locked`, and a locked or exact version inside the checked range | The same, a source, and a check against the real library at both ends of the range |

- **No declared fact comes from a model answer at scan time, or from a file of the scanned project.**
- **A crediting row names the arguments that its check covered.** A call with another argument gets no
  fact.
- **A fact can rest on a second package.** The row names it with its own range, and both must be locked.
- **A crediting row moves records toward Protected.** The change that adds it lists each such record with
  the row off and on, and the owner accepts the list
  ([following more code](tracing.md#following-more-code-only-adds-records)).
- **A miss is never silent.** When a row exists for a name and does not bind, the lookup gives the reason,
  and a reader that asks the table MUST show it: in the gap of the record where the miss costs a credit,
  and as a count in the summary of the run.
- **Stated limits.** A package without a row can provide the same name as a package with a row where the
  language has no import for the name. One version was read at each end of a range, and the versions
  between them were not.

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
- **The check of a crediting row** against the real library or language is made with a script under
  `tools/factcheck/` and recorded in the row. A script never installs a package.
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
- The page says nothing about `factstest/`, the saved fields or a reader that asks the table. Those land
  with 03 and 04.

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
| Binding | The reference without a package, from the lookup test of 01 | "A reader that names the package", or "a credit from a spelling" |
| The safety rule | A row whose check names its versions and date | "An argument that the check did not cover" (`md5` with raw output) |
| Moving a name | None exists yet. Leave it out and say so in the pull request | "A table of today, moved as a whole" (`jsIndependentResults`) |
| When a row is allowed | SQL found from the statement text, with the path the design principles cite | "A row for one sample application" |

The page stays below 300 lines.

### The section "Known exceptions, not yet proven"

**Block L.** The section of the standard. It holds the rules. The entries are on the list page.

```markdown
## Known exceptions, not yet proven

A place on the [list](declared-facts-known-exceptions.md) credits a protection today from the name of a
function, a class or a method that the scanner does not read. It is not a declared fact. Nobody checked it
against its library, and many of these places do not prove where the name comes from. Each one is listed,
so that "what Protected may rest on" has no hidden case.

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
  template, an input, an entry, an access rule or a data model of a framework.
- **A place that credits and is not listed is a defect of this list.** The change that finds it removes
  the credit, or lists the place with the proof that it stood in the code at the commit that the list
  names. A place that was made after that commit is never listed in part 1.
- **Not unread code, and so not listed:** the meaning of syntax that a reader parses, such as a
  cast, a comparison or a type that the language enforces; and the contract of the dangerous
  call itself, such as a bound parameter
  ([how far to trace, point 1](tracing.md#how-far-to-trace)).
```

The first and the last bullet are the plan's and the proposal's text. The second, third and fourth differ
from the proposal as [the table above](#5-the-wording) says. If the owner answers no to an open question,
the proposal's bullet lands in its place.

### The list page

`.zazz/standards/declared-facts-known-exceptions.md`. [Section 6](#6-the-list-and-how-it-is-made) says how
its entries are made. Its fixed text:

```markdown
---
last_updated_at: <the date of the edit>
---

# Declared facts: the list of known exceptions, not yet proven

This page lists every place in a reader or in shared code that credits a protection today from a name of
code that the scanner does not read. The rules of the list are in
[declared facts](declared-facts.md#known-exceptions-not-yet-proven). Load this page when you change a
listed place, add a name to a reader, or review such a change.

**Read at commit `<the reading commit>`.** Every entry was looked up in the code at that commit. To see
whether a name was added to a place since then, compare its file with that commit.

**No place here is checked against its library.** An entry says what the code does, not that it is right.

**How the list was made, and what that does not make sure.** The
[search record](../evaluation/declared-facts-known-exceptions-search.md) has the commands and the counts.
<three to five bullets: the limits that the record states>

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
the scanner did read: the call, and the lines that prove where the name comes from, which are
an import, an entry of a lock file, or both. The statement about the library comes from a
checked row, and the record names that row. Without that proof there is no declared fact, and
the record says unknown.
```

Until 04 no scan applies a row, so no record exists that this paragraph could be false of. The reviewer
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
   answer: a fact that credits a protection. Such a row needs a proven origin, a checked
   version range and a check against the real library.
5. **Specific code for one framework, library or database.** The specification MUST say why
   steps 1 to 4 do not do it.
```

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
  programs: the name bound to the package, the name defined by the project, and the same
  spelling from another origin. Only the first gets the fact. A row that credits also needs a
  check against the real library, recorded in the row. A generated comparison states how many
  of its cases are different.
```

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
credits. A function that credits in two ways is two places, as in the inventory: `callValues` in
`scan/internal/langphp/calls.go` has four. An entry is found by package, file, declaration and what it
credits.

### What is known before the work starts

*Checked* on 2026-12-28 at `fb85dfe7b`, by a word search for the declaration in the named file:

- The three tables of the inventory have 150, 19 and 293 rows: 462.
- For all 462, the named file exists and holds the named declaration. This shows that nothing was renamed
  or removed. It does not show that the names inside a place are the same.
- Sorted by the last column of the inventory: 104 rows of the first table and 5 of the second name a slice
  or "no slice yet", so 109 go to part 1. 46 rows of the first table and 14 of the second say "Stays", and
  with the 293 of the third table 353 go to part 2.
- The inventory read its places at `3fe716b27`, and the Twig files at `31f505985`. Both are ancestors of
  `fb85dfe7b`. Since `3fe716b27`, 41 Go files that are no test changed in the seven packages that the
  inventory searched, with 3,631 lines added and 317 removed: 9 in `langjava`, 11 in `langphp`, 20 in
  `langpy`, 1 in `parse`. Since `31f505985`, five of the Twig files changed again.

These numbers are an expectation. The builder makes them again at the reading commit.

### The reading commit

The reading commit is the tip of `scan-declared-facts-01-table` from which the branch of 02 starts. 02
changes nothing under `scan/`, so the code at the head of 02 is the code at the reading commit. If a merge
of the parent or of `stage` brings a change under `scan/internal/` into the branch, steps 2 to 5 are
repeated for the merged range, and the page names the new commit.

### The six steps

Scripts are written in the scratch directory, are not committed, and their text goes into the search
record. No model is asked. Nothing is downloaded.

1. **From the inventory to the code.** For each of the 462 rows, find the declaration at the reading
   commit by its declaration line or with `gopls`, not by a word in the file. Read the place. Give it one
   outcome:

   | Outcome | What the builder does |
   | --- | --- |
   | Found, and it still credits as the row says | An entry. Part by the rule below |
   | Found, and it credits something else, or no longer credits | An entry with what it does now, or left out. The record says what was read |
   | Moved or renamed | An entry under the new file and name. The record names the commit |
   | Gone | Left out. The record names the commit that removed it and where its credit went. A successor that credits is an entry |
   | Not decidable | Stop for this place and ask the lead |

2. **From the changed code to the places.** List the Go files that are no test and that changed since the
   inventory read them, in `scan/internal/langjs`, `langpy`, `langphp`, `langjava`, `parse`, `analysispacks`
   and `judge`: from `3fe716b27` for all, and from `31f505985` for the Twig files of step 4 of the
   inventory. In each function and table that was added or changed, read each comparison with a name,
   each `case` and each list of names. A place that credits from a name of unread code is an entry. The
   files that 01 added for the table are the table and are no place.
3. **From the words of a credit to the places.** Make the inventory's second way again at the reading
   commit. Take every top-level declaration of the seven packages. Keep those whose text has a word that
   states a credit. The builder takes the words from the code, not from memory: the protection words of
   each reader, the modes of the JavaScript XSS reader, and the constants `analysis.PathGuard…`,
   `analysis.Guard…`, `analysis.Key…` and `analysis.CommandValue…`. The record has the word list. The
   inventory found 135 such declarations. Each declaration is on the list, or the record says in one line
   why it is no place: it passes a credit on, compares it or applies a policy. A difference from 135 is
   explained by the files of step 2.
4. **From the protection catalog to the places.** Each form in
   `scan/internal/analysispacks/protection_forms*.go` names its recognizer. Each recognizer is on the list.
5. **One step inward from each credit.** The inventory says what its ways do not see: a place that answers
   with a boolean, or a table that is read elsewhere. So for each declaration of step 3 that writes a
   credit, list the functions and tables of the scanner that it calls or reads directly. Keep those that
   hold a quoted name of outside code or compare the text of a callee. Each is on the list, or is added, or
   the record says why it is no place. The step goes one call deep and no further. The record says how
   many declarations it read and how many places it added.
6. **Sort and write.** Part 1 or part 2, by the rule below. Read the names of each place of part 1 in the
   code. Write the entry.

### Which part

- **Part 2:** a row that the inventory marks "Stays", for any reason that it gives, and every row of its
  third table. A new place that steps 2 to 5 find goes to part 2 only when it is one of the classes that
  the section of the standard names: what a check accepts, the language of a template, an input, an
  entry, an access rule or a data model of a framework.
- **Part 1:** every other place. In doubt, part 1: it is the stricter part.
- A row that the inventory marks "Stays" for a reason outside those classes, such as "no kind says that
  the result is no object" or "`die` and `exit` are syntax", goes to part 2 with that reason in its own
  words. The builder lists each such row for the reviewer in the pull request.

### The notes

- [#860](https://github.com/zazzcode/zazzles/issues/860), [#861](https://github.com/zazzcode/zazzles/issues/861)
  and [#862](https://github.com/zazzcode/zazzles/issues/862) stand in the note of the entries that they
  are about. The builder reads each issue with `gh issue view` and names the entry from the issue, not
  from this contract. [#809](https://github.com/zazzcode/zazzles/issues/809) stands in the note of the
  entries of `callValues` that credit a function, while it is open.
- **If 07 was built first** ([decision 19](implementation-plan.md#decisions-for-the-owner)): the branch
  `scan-declared-facts-07-php-builtin-proof` is then an ancestor of the base. The entries whose arms ask
  the proof of 07 get the note "origin proven by" with the name of that function, as 07 merged it. The
  builder finds those entries from the diff of 07. No entry is removed for that reason.

### The search record

`.zazz/evaluation/declared-facts-known-exceptions-search.md`, **new**. It holds:

- The reading commit, the date and the model that did the work.
- For each step: the commands or the script, and the counts.
- Step 1: the number for each outcome, and one line for every row whose outcome is not "found, and it
  still credits as the row says".
- Step 2: each file, the declarations read, and the places found.
- Steps 3 to 5: each declaration that is no place, with its one line, and each place that was added.
- The totals: entries of part 1 and of part 2 for each package, places added, places left out.
- **What this does not make sure,** in the builder's own words. At least: a place that credits without a
  quoted name and without a word of a credit, more than one call away from the credit; and whether the
  names of a place of part 2 are complete.
- The reviewer's sample and its result ([check C-7](#9-test-strategy)).

### A place that is found later

| When | What happens |
| --- | --- |
| During 02, by any step or by the review | It is added in this pull request, to the part that the rule gives. After 02, part 1 does not grow |
| After 02, and it stood in the code at the reading commit | It is a defect of the list. The change that finds it removes the credit, or lists it with the output of `git show <reading commit>:<file>` that shows the place. The pull request says so in its first paragraph |
| After 02, and it was made after the reading commit, with names that fit a kind | It is a breach of the rule. The names become rows, or the credit is removed. It is never listed |
| After 02, and it is specific code of part 2 | Its specification justifies it, and the same change lists it |

When the review of 02 finds missed places by the same route in two passes, the builder does not add the
third place. It changes the step that missed them, runs it again and records the change
([stop rule](../../../standards/design-principles.md#4-nothing-fragile)).

## 7. Agent implementation rules

- Work only in the lane worktree, on `scan-declared-facts-02-standard`, started from the reviewed tip of
  `scan-declared-facts-01-table`. Verify the path, the branch and the status before the first edit.
- Commit and push the branch. Open a draft with the base `scan-declared-facts-01-table`. Do not merge, do
  not force push, do not mark the draft ready: the lead does that after the
  [review and fix loop](../../../standards/pr-process.md#zazzles-checks-for-the-pr-skills).
- Title label `[DOC]`. The body gives the counter's summary line with its base, beside the estimate of 20.
- One implementer. It may start a helper for steps 1 to 5 of [section 6](#the-six-steps), with an explicit
  model that is not Fable, the model at the start of the helper's description, and the helper named with
  its model in the report. A helper edits no tracked file.
- The reviewer did not write the change. It edits nothing. At least two passes and at most four.
- Append to the run log after each phase: commands, counts, deviations, questions.
- No paid model call, no download, no secret in a tracked file, no tool memory note.

### Halt conditions

Stop the affected work and tell the lead when:

1. A start gate is not met: 01 is not reviewed, or the owner's yes to decision 1, 12, 14 or 15 is not
   recorded. A no to decision 16 is no halt: the list is then two pages, one for each part, each with its
   own entry in the index and the catalog.
2. A block of [section 5](#5-the-wording) is false of the scanner at the reading commit, or names
   something that 01 did not build.
3. A place of step 1 is not decidable.
4. Steps 2 to 5 add more than ten places. Report the count and the routes before going on: the method of
   the inventory is then weaker than this contract assumes.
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
| 6 | Every one of the 462 rows of the inventory has an outcome in the search record, and the outcomes sum to 462 | The search record, step 1 |
| 7 | Every entry of the list page names a file that exists and a declaration that is found in it at the reading commit | C-5 |
| 8 | Every entry of part 1 has its names, and each name stands in the place at the reading commit | C-5 and the reviewer's sample of 15 entries |
| 9 | Every file of step 2 has a line in the search record. Every declaration of steps 3 and 5 is an entry or has its reason | The search record |
| 10 | Every recognizer of the protection catalog is an entry | The search record, step 4 |
| 11 | Each new place that the steps found is in the list, and the pull request names them | The pull request body against the search record |
| 12 | The notes name #860, #861 and #862 at the entries that the issues are about. If 07 is below, its entries say "origin proven by" | The reviewer reads the three issues and the diff of 07 |
| 13 | The list page states the reading commit, says that no place is checked, and says what the search does not make sure | Reading |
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
3. **The search.** Steps 1 to 5 of [section 6](#the-six-steps). Write the search record as the steps run,
   not after.
4. **The list page.** Step 6. Run C-5 with its control. Count the lines.
5. **The standard.** Write it from section 5. Add the examples. Add the two entries of the index and the
   two links of the catalog. Run C-6.
6. **The two rewritten rules.** `tracing.md` and `scan-design.md`. Run C-3.
7. **The additions.** The other standards, the architecture README and `AGENTS.md`, one commit for each
   document or for a group that a reviewer reads together.
8. **The proposal.** Its outcome and its index row, from the lead's record.
9. **The indexes.** The state of 02 in the two specification indexes.
10. **Checks and draft.** C-1, C-8 and C-9. Open the draft. The body has: the size line, the totals of the
    search, the places added, the rows that went to part 2 for a reason outside the named classes, each
    difference from the names of this contract, and what is not verified.
11. **Review.** The reviewer runs C-2 and C-7 itself, in each pass.

## 11. Definition of done

- [ ] Every criterion of [section 8](#8-acceptance-criteria) is met, with its evidence in the run log.
- [ ] The search record is committed and linked from the list page and the pull request.
- [ ] The open questions are answered, and each answer is in the change log of this file.
- [ ] The review passes ended as the [PR process](../../../standards/pr-process.md#review-passes-run-in-series)
      says.
- [ ] Each limit that the pull request names and does not fix has an issue
      ([a known gap](../../../standards/project-preferences.md#specifications-and-review)).
- [ ] The lead told the writers of 03, 04, 05, 06b, 07 and 08 what
      [later deliverables keep](#what-later-deliverables-keep).

## 12. Open questions

The owner was not present when this contract was drafted. The lead takes these to the owner with the plan.

| # | Question | Recommendation | If the answer is no |
| ---: | --- | --- | --- |
| 1 | May the fourth bullet of the list section say that a missed place is listed only with the proof that it stood in the code at the commit that the list names, and that a newer place is never listed in part 1? | Yes. Without it "part 1 is closed" and "the change that finds a place lists it" contradict each other | The proposal's bullet lands: "The change that finds it lists it or removes the credit." The contradiction is recorded as a known limit |
| 2 | May "Keep three responsibilities distinct" in `code-structure.md` become "four"? | Yes. The proposed item is a fourth entry of that list, and the count word would be false | The new item lands as a paragraph after the list |
| 3 | May the second and third bullet of the list section follow the two parts: "A change that leaves a credit by spelling in place leaves its entry", and "Part 2 is for good" in place of "'Stays' means for good"? | Yes. The first is the plan's S9 in one sentence. The second names the part, because the page no longer has a column that says "Stays" | The proposal's two bullets land, and the list page gets a column "Stays" |
| 4 | Is the text of the new standard in [section 5](#the-new-standard) approved as the rules of declared facts? Decision 12 approves the proposed wording, which for this page was an outline | Yes | The owner marks what to change, and this contract is updated before the work starts |
| 5 | Shall a test in `tools/docguard` hold that each entry of the list names a file and a declaration that exist? It would fail when a listed function is renamed or removed without its entry | Yes, but as a pull request of its own after 02. It is code, and the plan says that 02 changes none | The list is kept right by review alone. The lead files a Feature issue for the check |
| 6 | Which login, date and link go into a `length_exception`, if the list page passes 600 lines? | The owner's comment on the plan pull request that answers decision 16 | The list is two pages |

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
1. The search of section 6 of the contract, in its six steps, and its record in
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
