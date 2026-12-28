# Declared facts 03 — The saved fields, both readers and the report

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-03-saved-fields`
**Initiative:** [Declared facts](index.md), the fifth deliverable of [the core](implementation-plan.md#the-existing-contracts)
**Milestone:** none assigned
**Deliverable:** the saved fields `declared_facts` and `declared_fact_table`, accepted and checked by both saved readers,
shown by the HTML and text views, described in the schema, the user pages and the architecture pages
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree: 09, 07, 01, 02, 03, 08. One branch, one pull request
**Base of the pull request:** `scan-declared-facts-02-standard`
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Brought to the core on 2026-12-28
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "03" · **Tracking:** the run log only
**Implementation:** one lead (Opus); [section 5](#5-agent-implementation-rules) says what it may delegate
**Review:** Opus, because the work follows the form of the sensitive-field fields, which exists
([specifications to write](implementation-plan.md#specifications-to-write))

[Status: deferred](#status-deferred) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [types](#d-1--the-saved-types) · [reader checks](#d-2--what-both-readers-check) ·
[where the checks live](#d-3--where-the-checks-live) · [the line](#d-4--the-line-in-the-report) ·
[what stays](#d-5--what-does-not-change) · [documents](#d-6--the-documents) · [data trace](#the-trace-of-the-data) ·
[seam](#the-seam-what-08-and-later-rely-on) · [conditionals](#language-specific-conditionals) ·
[five questions](#the-five-questions) · [5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) ·
[7 Tests](#7-test-strategy) · [8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) ·
[10 Open questions](#10-open-questions) · [11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout at `fb85dfe7b`. *New*: a name that this deliverable
creates. *From 01*: a name that [deliverable 01](01-table-and-lookup.md) creates (unmerged, on
`scan-declared-facts-01-table`).

## Status: deferred

**Deferred by the new plan on 2026-12-28.** Written for the earlier plan, which is in git at commit `e5306342e`.

It waits until a reader of a report needs the row named in the record. No such user exists yet.
See [the existing contracts](implementation-plan.md#the-existing-contracts) in the new plan.

## 0. Capability

### Why we need this

From deliverable 08 on, a credit of the PHP reader comes from a row of the table. A person who reads a report must see
that: which row, with which proof, at which call. That needs a saved field. `findings.json` has two readers, the
scanner's own and the installed Agent's, and they share no Go type of the report
([the two readers](../../../architecture/saved-results.md#the-two-readers)). A field that only one of them knows is a
broken contract: the other lets it pass unseen.

### What changes

A record may carry `declared_facts`, and a report may carry `declared_fact_table`. Both saved readers accept them and
check their structure by the same rules, held equal by one shared corpus. The HTML and text views show one line for each
declared fact of a record. The schema, the two user pages and the two architecture pages describe the members.

**No scan writes the fields in 03.** The tests build their reports by hand. So no saved report, request, ID, SARIF file
or existing test changes. That is acceptance criterion 12.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.**
- [01](01-table-and-lookup.md): [D-1](01-table-and-lookup.md#d-1--what-01-builds-of-the-types),
  [D-5](01-table-and-lookup.md#d-5--the-export-the-digest-and-the-page) and
  [the seam](01-table-and-lookup.md#the-seam-what-02-03-07-and-08-rely-on).
- The plan: [S1](implementation-plan.md#the-row-and-the-table), [S4](implementation-plan.md#the-existing-contracts),
  [S5](implementation-plan.md#deferred), [S9](implementation-plan.md#the-standards) (the table
  "which deliverable lands which block"), [03](implementation-plan.md#the-existing-contracts),
  [user documentation](implementation-plan.md#user-documentation).
- The design: [the saved result, the report and the Agent](../../../proposals/unread-code-facts-implementation.md#the-saved-result-the-report-and-the-agent),
  and the proposed wording for
  [`saved-results.md` and `decisions.md`](../../../proposals/unread-code-facts-implementation.md#zazzarchitecturesaved-resultsmd-and-decisionsmd),
  [the user documents](../../../proposals/unread-code-facts-implementation.md#user-documents-under-docsscan) and
  [`code-structure.md`](../../../proposals/unread-code-facts-implementation.md#zazzstandardscode-structuremd).
- [Saved results](../../../architecture/saved-results.md): versions, reading a saved report, the two readers with
  [what the readers check](../../../architecture/saved-results.md#what-the-readers-check), list of sensitive field names,
  what must not break.

| Standard | What it governs here |
| --- | --- |
| [Design principles](../../../standards/design-principles.md) | One rule for every language; nothing fragile; the five questions |
| [Scan design](../../../standards/scan-design.md#saved-records-are-contracts) | Both readers change together; an open saved string is kept; `scan-run.json` stays closed; request bytes and IDs stay |
| [HTML reports](../../../standards/html-reports.md) | The line on a record: untrusted text, a label, no new color |
| [Testing](../../../standards/testing.md#9-evidence-expected-on-a-pr) | Both readers on old and new reports; existing tests are protected |
| [Code structure](../../../standards/code-structure.md) | File sizes, no unused exports, determinism |
| [Docs hygiene](../../../standards/docs-hygiene.md), [Markdown structure](../../../standards/markdown-structure.md) | The pages that 03 edits |
| [Spec hygiene](../../../standards/spec-hygiene.md), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | This contract, the count, the review passes |
| [Agent execution](../../../standards/agent-execution.md), [project preferences](../../../standards/project-preferences.md#models-for-each-role) | The session and the models |

`.zazz/standards/index.yaml` also matches `decision-model-requests.md` for `scan/internal/analysis/`. 03 sends nothing,
and criterion 12 proves it. Before writing code, look the file list of section 3 up in the
[index](../../../standards/index.yaml) again.

**Code to trace** (*code*). The two fields follow `sensitive_field_entries` and `sensitive_fields` at every place.

| Question | Where |
| --- | --- |
| The fields of a record and of a report | `CandidateUse.SensitiveFieldEntries` and `AnalysisReport.SensitiveFields` in `scan/internal/analysis/analysis.go` |
| The scanner's reader: the relations | `ValidateSaved` in `scan/internal/analysis/saved.go`, which calls `ValidateSettingScopes` and `ValidateFunctions` |
| The scanner's reader: the bytes | `savedRequired` and `savedFieldRequired` in `scan/internal/analysis/saved_wire.go`. The second returns true for a key that must not be `null` when it is present |
| The scanner's check of every span and evidence | `validateSavedEvidence` in `scan/internal/analysis/saved_evidence.go`, which walks the report by reflection |
| The Agent's types | `scanUse` and `report` in `agent/internal/codescan/wire_scan.go` (757 lines), with `span` and `evidence` |
| The Agent's reader | `index` in `wire_report.go`; `nativeNonNullIfPresent` and the required members in `wire_native.go`; `validateNativeEvidence` and `evidenceLedger.walk` in `wire_evidence.go`; `isHex` and `safeLabel` in `wire.go` |
| A reader rule in a file of its own | `agent/internal/codescan/wire_setting_scope.go`, `scan/internal/analysis/setting_scope.go` |
| One corpus for both readers | `scan/cli/testdata/prefix-unread/mutations.json`, with `TestPrefixUnreadReaders` in `scan/internal/analysis/prefix_unread_readers_test.go` and in `agent/internal/codescan/prefix_unread_readers_test.go` |
| The schema and its checker | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`; `readSchemaJSON` and `checkSchemaValue` in `scan/internal/analysis/saved_schema_test.go` |
| The line of a record in the views | `textRecord` in `scan/internal/report/text.go`; the template `review-assessment-evidence` in `scan/internal/report/report.html` |
| Which records a card prints as "same as" | `recordBlocks` in `scan/internal/report/homes_evidence.go`: its key `assessment` holds `u.SensitiveFieldEntries` |
| The views of a saved report | `PrepareSaved`, `HTMLSaved`, `TextPrepared`, `SARIFPrepared` in `scan/internal/report` |
| What SARIF copies of a use | `scan/internal/report/sarif.go` builds its `scan.` properties member by member. It does not copy the use |
| What a request holds | `Preview` in `scan/internal/judge/trace.go`, `EquivalenceSignature` in `scan/internal/judge/equivalence.go` |

## 2. Invariants

1. **Both readers change in this one pull request, and by the same rules.** One corpus holds them equal.
2. **The fields are additive and optional.** `schema_version` and `presentation_version` stay. A report without the
   fields is read exactly as before.
3. **A reader checks structure, not truth.** It does not know the table, does not look a row up to accept an entry, and
   accepts every report that a scanner of this build can write
   ([what the readers check](../../../architecture/saved-results.md#what-the-readers-check)).
4. **A word that a reader does not know is kept:** a kind, an ecosystem, a namespace, a proof, a reason of a miss.
5. **Nothing is sent to the decision model.** No request byte, equivalence signature, Use ID or Finding ID depends on
   the fields. `scan-run.json` gets no key. SARIF gets no member.
6. **No view changes a status, a count or a color.** The line is a fact on the record.
7. **The line never states more than the saved entry and this build's table support.** A row of another table is not
   described with this build's words.
8. **No language decides anything.** The readers, the line and the documents have no condition on a language.
9. **No writer.** Nothing under `scan/` or `agent/` sets either field outside a test.

## 3. Scope

**Review shape: one pull request.** The type, both readers, the schema and the corpus prove each other. *Rejected:* the
Agent's reader in a pull request of its own. Between the two merges one reader would let the field pass unseen, which is
what the [data rule](../../../standards/scan-design.md#saved-records-are-contracts) forbids.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 03 | `scan-declared-facts-03-saved-fields` | `scan-declared-facts-02-standard` | 27 (the plan says 23) | 02 finished its review passes. 01 below it. [Start gates](#start-gates) | The same hand-made report through both readers gives the same entries | Both readers accept the fields. No scan writes them |

| Path | | Reason |
| --- | --- | --- |
| `scan/internal/analysis/declared_facts.go` | New | `DeclaredFactRef`, `DeclaredFactTable`, `ValidateDeclaredFacts` |
| `scan/internal/analysis/analysis.go` | Modified | The two fields, after `SensitiveFieldEntries` and after `SensitiveFields` |
| `scan/internal/analysis/saved.go` | Modified | One call in `ValidateSaved` |
| `scan/internal/analysis/saved_wire.go` | Modified | The required members of the new types; the two keys that must not be `null` |
| `scan/internal/analysis/declared_facts_readers_test.go` | New | `TestDeclaredFactsReaders`, the scanner's side of the corpus, with the schema |
| `scan/cli/testdata/declared-facts/mutations.json`, `entries.json` | New, fixtures | The corpus, and the entries that both readers must return for each valid case |
| `agent/internal/codescan/wire_declared_facts.go` | New | The Agent's types and `validateDeclaredFacts`. `wire_scan.go` is above the review range already |
| `agent/internal/codescan/wire_scan.go` | Modified | The two fields on `scanUse` and `report` |
| `agent/internal/codescan/wire_native.go` | Modified | The required members; the two keys that must not be `null` |
| `agent/internal/codescan/wire_report.go` | Modified | One call in `index` |
| `agent/internal/codescan/declared_facts_readers_test.go` | New | `TestDeclaredFactsReaders`, the Agent's side with the same expected entries, and `TestDeclaredFactsShowNothing` |
| `scan/internal/analysispacks/declared_facts.go` | Modified (*from 01*) | One exported function that describes a row by its ID ([D-4](#d-4--the-line-in-the-report)) |
| `scan/internal/analysispacks/declared_facts_describe_test.go` | New | Its test |
| `scan/internal/report/declared_facts.go` | New | The lines of a record |
| `scan/internal/report/text.go`, `report.html`, `html.go`, `homes_evidence.go` | Modified | The line in both views; the key of a record's block. `html.go` only if the template needs a function |
| `scan/internal/report/declared_facts_test.go` | New | `TestDeclaredFactLines` |
| `scan/cli/declared_facts_test.go` | New | `TestDeclaredFactsChangeNoRequest` |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | Modified | The two properties and their definitions |
| `docs/scan/findings-schema.md` | Modified | The section "Declared facts" |
| `docs/scan/interpreting-results.md` | Modified | Two sentences |
| `.zazz/architecture/saved-results.md`, `.zazz/architecture/decisions.md` | Modified | The section and the item of the proposed wording |
| `.zazz/standards/code-structure.md` | Modified | One clause ([D-6](#d-6--the-documents)) |
| `.zazz/specifications/index.md`, `.zazz/specifications/initiatives/scan-declared-facts/index.md`, this page | Modified | The state; the change log |

**The diff may touch only these paths.** 27 counted files and two fixtures: the table lists 28 paths, and `html.go` changes only if the template needs a function. The plan's 23 left out the three index and contract pages and one file of the views. 27 is far below `warn_files_per_pr`. No exception is planned.

**Out of scope, and where it is built.**

| Not in 03 | Where |
| --- | --- |
| A writer of either field; the summary in `scan/internal/pipeline/pipeline.go`; the constant of `version` | 08 |
| The collector of misses | The first row of a package ([deferred](implementation-plan.md#deferred)) |
| The members `package`, `version`, `locked` and `also` of an origin, with their rules and their cases of the corpus | The same. The first version of this page specified them: this file at `4e034b377`, D-1 and D-2 |
| The two lines in `scan/cli/architecture_baseline_test.go` | 08, with [decision 6](implementation-plan.md#decisions-for-the-owner) |
| A pin of the entries in `TestArchitectureBaseline` | [Decision 17](implementation-plan.md#decisions-for-the-owner): not now |
| Anything that the Agent shows, compares or puts into a packet; `docs/agent/code-scan-evidence.md` | Not planned. If a later deliverable lets the Agent show a fact, the meaning goes into the installed guidance ([reaching a target application](../../../standards/scan-design.md#reaching-a-target-application)) |
| SARIF | It does not change |
| The link to the generated page, the paragraph of `analyzers.md` on what Protected needs | 08 |
| The published samples under `docs/samples/` | No scan writes the fields, so none changes |

### Start gates

- The owner approved the plan and this contract.
- 01 and 02 finished their review passes, and this branch starts from the tip of 02
  ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).
- [Decision 1](implementation-plan.md#decisions-for-the-owner) is a yes. Without it 01 is not built, and 03 has nothing
  to refer to. The core itself is decided ([the state after the pivot](implementation-plan.md#decisions-for-the-owner)).
- **If 01 changed `NameOrigin`, the saved words or the form of an ID in its review,** sections
  [D-1](#d-1--the-saved-types) and [D-2](#d-2--what-both-readers-check) of this page are brought into agreement first,
  with an entry in section 13.

03 does not depend on decisions 6 and 17: they block 08, the first writer. If the owner says no to decision 6, the plan
says that 03 waits for another decision on how the fields are saved
([decision 6](implementation-plan.md#decisions-for-the-owner)).

## 4. Decisions

### D-1 · The saved types

**Decision.** Two types in `scan/internal/analysis/declared_facts.go` (*new*), as
[the types](../../../proposals/unread-code-facts-implementation.md#the-types) sketch them. The origin is
`analysis.NameOrigin` *from 01*, with the four members that 01 builds.

```go
// DeclaredFactRef names one row that the reader used while it worked out what a record says.
type DeclaredFactRef struct {
	ID     string     `json:"id"`
	Kind   string     `json:"kind"`
	Origin NameOrigin `json:"origin"`
	At     Span       `json:"at"` // the call or the name that the fact was applied to
}

// DeclaredFactTable says which table a scan used, and how often a row was there for a name and did not bind.
type DeclaredFactTable struct {
	Version int            `json:"version"`
	SHA256  string         `json:"sha256"`
	Rows    int            `json:"rows"`
	Misses  map[string]int `json:"misses,omitempty"`
}

// in CandidateUse, after SensitiveFieldEntries. Never sent to the decision model.
DeclaredFacts []DeclaredFactRef `json:"declared_facts,omitempty"`

// in AnalysisReport, after SensitiveFields
DeclaredFactTable *DeclaredFactTable `json:"declared_fact_table,omitempty"`
```

**What each member means.** This is the contract that 08 writes to and that the documents state.

| Member | Meaning |
| --- | --- |
| `uses[].declared_facts` | Every row that the reader used while it worked out what the record says. It does not say that the result rests on rows alone. Each row stands once in a record |
| `id` | The ID of the row, such as `php/function/htmlspecialchars/encodes` |
| `kind` | The saved word of the kind, such as `writes` |
| `origin` | Where the name comes from: `ecosystem`, `namespace`, `symbol` and `proof`. A row of a package will add its package, its version and the line of the lock file. No row of [the core](implementation-plan.md#the-existing-contracts) has a package, so those members do not exist yet |
| `at` | The call or the name that the fact was applied to |
| `declared_fact_table` | Which table the scan used. Absent in a scan that never asked the table |
| `version` | The version of the form of this summary and of the table's export. It is 1. The first writer, 08, defines the constant and sets it |
| `sha256` | `DeclaredFactsDigest()` of the scanner that wrote the report |
| `rows` | The number of rows of that table |
| `misses` | For each reason, how often in this run a row was there for a name and gave no fact. A lookup that finds no row is not counted. Absent when nothing was counted. **No scan of the core writes it:** a row of the language cannot miss for a package, and the collector comes with the first row of a package. 03 defines the member so that both readers know it from the first day |

**Why two fields and not one.** The record says which rows it used. The report says which table that was. A line of the
report needs both ([D-4](#d-4--the-line-in-the-report)).

**Why no constant for `version` in 03.** No code of 03 would read it: the readers accept any positive number. 08, the
first writer, adds it beside the code that sets it.

### D-2 · What both readers check

**Decision.** The same rules in both readers, each with a rule name that the corpus uses. They are structure only
([S5](implementation-plan.md#deferred)).

"A saved word" is a text of 1 to 256 bytes in which no character is a control character: none below U+0020, not
U+007F, and none from U+0080 to U+009F. The limit keeps one entry on one line of the text view and keeps a damaged file
from putting a page of text into a label. The readers count bytes. The schema's `maxLength` counts characters, so it is
the weaker check, and the readers decide.

**Every text member of an entry is required.** After the core an origin has four members, and each has text. So no
member is optional, and the question of an empty optional text does not arise. It comes back with the first optional
member, with the answer of the first review: an empty text is read as absent.

| Rule | What is refused |
| --- | --- |
| `null` | `declared_facts: null`, `declared_fact_table: null`, `misses: null`. A writer leaves the key out |
| `type` | A value of the wrong JSON type: an entry that is no object, a list that is no list, a count that is no integer |
| `missing_member` | An entry without `id`, `kind`, `origin` or `at`. An origin without `ecosystem`, `namespace`, `symbol` or `proof`. A table without `version`, `sha256` or `rows` |
| `fact_word` | `id`, `kind`, `origin.ecosystem`, `origin.namespace`, `origin.symbol` or `origin.proof` that is no saved word |
| `fact_place` | What the new function decides, on a span that the existing walk let pass: an `at` that is all zero, or an `at` with a file and `start_line` 0 |
| `source_evidence` | The existing check of every span, unchanged, which reaches `at` because it uses the existing type: a span that is not valid, with lines and no file, or past the end of a file that `files` lists |
| `fact_twice` | Two entries of one record with the same `id` |
| `table_shape` | `version` below 1, `rows` below 0, `sha256` that is not 64 lowercase hexadecimal characters |
| `miss_count` | A key of `misses` that is no saved word, or a count below 1 |

**What is accepted, on purpose.**

- A `kind`, an `ecosystem`, a `namespace`, a `proof` or a reason of a miss that this build does not know. It is kept and
  read as not judged ([saved records](../../../standards/scan-design.md#saved-records-are-contracts)).
- A record with entries in a report without `declared_fact_table`, and a table without any entry. The readers tie the
  two fields to each other by no rule: fewer rules, and [D-4](#d-4--the-line-in-the-report) handles the first case.
- An `id` that no row of this build has, and a `sha256` of another table. A reader does not know the table.
- An entry whose `id` does not fit its `origin`. A reader does not build IDs and does not know the table. Such an
  entry is a mixed-up record, so no view describes it: [D-4](#d-4--the-line-in-the-report) gives it the plain line.
- An empty `declared_facts` list and an empty `misses` object. A writer writes neither.
- A key that this build does not write, such as `package` or `version` in an origin. Both readers ignore an unknown
  key, here as elsewhere. So a report of a later build with a row of a package is read, and its entry is shown with the
  plain line when the table differs.

**Which check answers first, and with which error.** In both readers the walk over every span and evidence runs before
the new function. So a damaged span is refused by the walk, and `fact_place` sees only what the walk accepts. The Agent's
walk has one error for all its cases ("saved source evidence disagrees with file inventory", *code*:
`validateNativeEvidence`). The scanner's walk has several. That is why the corpus has one rule, `source_evidence`, for
all of them: each reader's test maps that rule to the set of errors of its own walk, and every other rule to one error.

**No message holds a part of the file,** as for every other check: the field and the reason only.

### D-3 · Where the checks live

**Decision.** One function for each reader, in a file of its own, called at one place.

| | Scanner | Agent |
| --- | --- | --- |
| Types | `analysis.DeclaredFactRef`, `DeclaredFactTable`, `NameOrigin` | Unexported copies in `wire_declared_facts.go`, with the Agent's `span` type |
| The bytes: `null`, `type`, `missing_member` | `savedRequired` gets the required members of the three types. `savedFieldRequired` gets `declared_fact_table` for the report, `declared_facts` for a use and `misses` for the table | The required members and `nativeNonNullIfPresent` in `wire_native.go`, with the same keys |
| The rules of the table above | `ValidateDeclaredFacts(r *AnalysisReport) error`, called in `ValidateSaved` after the check of the sensitive-field entries. Its errors start with `declared_fact_table.` or `uses[i].declared_facts[j].` | `validateDeclaredFacts(r report) error`, called in `index` after the check of the sensitive-field summary. Its errors start with `invalid_schema:` |
| `source_evidence` | `validateSavedEvidence`, unchanged | `validateNativeEvidence`, unchanged |

**Why the Agent's types are copies.** The installed tools read a bundle without the scanner, so the Agent shares no type
of the report ([the two readers](../../../architecture/saved-results.md#the-two-readers)). Only a module-root package
that imports neither tool may be shared. The rules here are ten lines of structure. A shared package for them would be
an abstraction for one use. The corpus keeps the copies equal.

**Why a new file in the Agent.** `wire_scan.go` has 757 lines, above the
[review range](../../../standards/code-structure.md#2-file-size-thresholds). It gets two fields only.

**The existing walk must reach `at`.** That holds when the Agent's copy uses the type `span` and the scanner's uses
`Span`. The corpus case "lines past the end of the file" proves it, under the rule `source_evidence`.

### D-4 · The line in the report

**Decision.** The HTML and text views show one line on a record for each entry of `declared_facts` that they can
describe, and one plain line for each entry that they cannot describe. The words about what a row states
come from the row of this build ([S5](implementation-plan.md#deferred)).

**A report of another table gets the plain line,** as [S5](implementation-plan.md#deferred) now says. A saved report can come from a build whose
table differs: a row was added, or a row changed after a new check. `schema_version` does not change with the
table. Describing such an entry with this build's row would state a check that the scan did not rest on
([invariant 7](#2-invariants)). So the line has two forms:

| The report's `declared_fact_table.sha256` | The entry's `id` | The line |
| --- | --- | --- |
| Equals `DeclaredFactsDigest()` of this build | A row of this build, **and the entry fits it:** the row's ecosystem, namespace, symbol and kind word equal the entry's `origin.ecosystem`, `origin.namespace`, `origin.symbol` and `kind` | **Described:** the namespace and the symbol, what the row states, the version that the row was checked on, and the place `at`. All but the statement and the checked version come from the saved entry |
| Equals it | A row of an adding kind | None exists: every kind of the core credits, so every described entry gets a line. The first adding kind decides its line with its contract |
| Differs, or the report has no `declared_fact_table`, or no row has the ID, or the entry does not fit the row of its ID | Any | **Plain:** the saved `id` and the place, and the words "from another table of declared facts; this build does not describe it" |

*Rejected:* saving the statement in every entry. It would copy the row into each record, and the plan says
that the text comes from the row. *Rejected:* a described line whenever a row has the ID. It is wrong for a report
whose table had another row for that ID.

**One function describes an entry.** `scan/internal/analysispacks` gets one exported function (*new*; the name is the
builder's, `DescribeDeclaredFact` here) that takes a saved entry and returns what its row states in one sentence, the
version that the row was checked on, and whether this build has a row with that ID that the entry fits. The
comparison of the entry with the row stands there, once, beside the code that builds an ID. Without it a changed `id`
would join one row's statement to another name's symbol ([invariant 7](#2-invariants)). It uses the unexported sentence that the generated page of 01
uses, so the page and the report say the same words. `scan/internal/report` imports `analysispacks` already (*code*:
`strategy.go`).

**The words of both lines are in one place,** `scan/internal/report/declared_facts.go` (*new*): one function gives the
lines of a use, and the text view and the template both print them.

| View | Form |
| --- | --- |
| Text | In `textRecord`, after the line `sensitive-field-entries=`: one line for each entry, `declared-fact=<id> at=<file>:<line>` followed by ` states="<statement>" checked="<version>"` for a described line and by ` described=no` for a plain one |
| HTML | In `review-assessment-evidence`, after the paragraph of the sensitive-field entries: one `<p class="technical" data-declared-fact="<id>">` for each entry, with `data-described="yes"` or `"no"`. A described line reads, for the example: "Declared fact: the PHP function `htmlspecialchars`: the result is argument 1, encoded for HTML text. Checked on PHP 8.6.0. Used at `public/search.php:12`." Every saved value goes through `html/template` as text |

- **The exact sentence of a row is 01's.** The example shows the form, not the words.
- **The order of the lines is the order of the entries** in the saved list. No map order reaches a view.
- **A record with other entries is another record.** The key `assessment` of `recordBlocks` in `homes_evidence.go`
  gets `u.DeclaredFacts` beside `u.SensitiveFieldEntries`, and `present.assessment` is true when the list has an entry.
  Without that, a card would print "same as" for a record whose facts differ, and the line of the second record would
  be lost.
- **The line is no gap, no reason and no evidence block.** It adds no count, no badge and no color, and it is not in
  the summary of a finding ([HTML reports](../../../standards/html-reports.md)).
- **The report-level summary gets no line in a view.** `declared_fact_table` is read in `findings.json`. The console
  line of a run with misses comes with the collector.

### D-5 · What does not change

| Consumer | Why it does not change | Proof |
| --- | --- | --- |
| The request to the decision model, the equivalence signature | The judge builds its request member by member and never reads the field | `TestDeclaredFactsChangeNoRequest` |
| Use IDs and Finding IDs | Both are made from the entry, the place and the kind | The same test |
| SARIF | `sarif.go` builds its properties member by member | `TestDeclaredFactLines`: the SARIF of the hand-made report equals the SARIF of the same report without the fields |
| `scan-run.json` | No key is added, and no manifest code is touched | The file list of the diff |
| The Agent's packets, cards, comparison and installed guidance | The Agent reads the fields into its report and uses them nowhere | `TestDeclaredFactsShowNothing` |
| `TestArchitectureBaseline` and every fixture | No scan writes the fields | The existing test, unchanged, with its golden file unchanged |
| The existing rebuild tests of the views | `TestHomeRebuiltRecords` and `TestTextRebuiltRecords` (*code*) build their reports by hand, without the fields | They pass unchanged. 03 adds its own test and does not edit them |

### D-6 · The documents

Each block lands as [S9](implementation-plan.md#the-standards) assigns it to 03. Every sentence must be true
on the day 03 merges: the fields are accepted, and no scan writes them yet.

| Document | Change |
| --- | --- |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | `declared_fact_table` at the top level and `declared_facts` on a use, each with a `$ref` to a new definition. The definitions state the required members and the forms of [D-2](#d-2--what-both-readers-check) that the schema's keyword subset can state. `kind`, `ecosystem`, `namespace` and `proof` are plain strings, not an `enum`: a word that a build does not know is kept. No definition is closed with `additionalProperties: false` |
| `docs/scan/findings-schema.md` | A section "Declared facts" after "List of sensitive field names": the two fields, a table of the members as [D-1](#d-1--the-saved-types) gives them, one complete example entry, what the readers check, and that a word a reader does not know is kept. It says that the fields are absent in a report of a scan that used no row |
| `docs/scan/interpreting-results.md` | Two sentences in "Locations and evidence": a record lists the declared facts that the scanner used for it, and the report shows a line for each. The list does not say that the result rests on them alone. A link to the section of the schema page. No link to `docs/scan/declared-facts.md`: 04 adds the first link to that page |
| `.zazz/architecture/saved-results.md` | The section "Declared facts" after "List of sensitive field names", with the [proposed text](../../../proposals/unread-code-facts-implementation.md#zazzarchitecturesaved-resultsmd-and-decisionsmd), and after it: the two functions of [D-3](#d-3--where-the-checks-live), the corpus, and the two forms of the line with the reason |
| `.zazz/architecture/decisions.md` | The item of the proposed text in "What must not break". It is true on the day of 03: no reader uses a row yet, so no entry is owed |
| `.zazz/standards/code-structure.md` | In "1. Package layout", in the rule on declared facts that 02 landed: the sentence "What a reader hands to the lookup and the origin of a name live in `scan/internal/analysis`" gets the saved reference, as the proposed text has it: "What a reader hands to the lookup, the origin of a name and the saved reference to a row live in `scan/internal/analysis`." Nothing else of that rule changes. The builder reads the sentence as 02 left it |

**The example of the schema page is a complete entry.** Both readers require all five members of a span. The page shows
the example entry of the corpus in full, and a test holds the two equal.

**The guide is checked by a reader who did not write it.** One agent that did not write the pages takes the hand-made
report of `TestDeclaredFactLines`, opens its HTML and its JSON, and answers from the two user pages alone: which row,
with which proof, at which call, and what the line does not say. Its answers go into the pull request.

### The trace of the data

As [saved records are contracts](../../../standards/scan-design.md#saved-records-are-contracts) asks.

| Stage | Who | In 03 |
| --- | --- | --- |
| Writer | The PHP reader for the entries, and `scan/internal/pipeline/pipeline.go` for the summary | None. 08 is the first |
| Reader 1 | `analysis.ReadSaved` | Accepts and checks |
| Reader 2 | The Agent's `decodeReport` and `index` | Accepts and checks by the same rules |
| View | HTML and text, fresh and saved | One line for each entry, described or plain |
| View | SARIF | Unchanged |
| The decision model | | Nothing is sent |
| An old report | Has neither field | Read as before |
| A report of another table | Entries whose row this build does not have, or has in another form | Accepted. Shown with the plain line |
| A report of a future build | A kind, a proof or a reason that this build does not know | Accepted and kept |
| **The test of disagreement** | The same bytes through both readers | Each valid case of the corpus gives the same entries in both. Each invalid case is refused by both, by the rule that the case names |

### The seam: what 08 and later rely on

| Fixed by 03 | Used by |
| --- | --- |
| The two field names, the member names of [D-1](#d-1--the-saved-types) and their meaning | 08, and every later writer |
| The rules of [D-2](#d-2--what-both-readers-check). A writer must pass them: each row once in a record, a place with a file and a line, a count of at least 1 | 08 |
| The two forms of the line, and the text keys `declared-fact=`, `at=`, `states=`, `checked=`, `described=` | 08 (its guide and its tests) |
| The corpus `scan/cli/testdata/declared-facts/mutations.json` | A deliverable that adds a member adds its cases there |

**What later deliverables keep** ([S5](implementation-plan.md#deferred)): a deliverable that writes entries
from a new place adds no member and changes the meaning of none. A new kind is a new word, which both readers accept
already. A new member of an origin, such as `module`, is added to both readers, the schema and the corpus in one change.

### Language-specific conditionals

**None.** The two types, both readers, the function that describes a row, the line and the documents have no condition
on a language, on a language group or on an ecosystem, and no field that only one language can set. `origin.ecosystem`
and `origin.namespace` are saved words that the readers do not interpret. The plan's
[table](implementation-plan.md#language-specific-conditionals-in-shared-code) lists none for 03. If the builder finds
that one seems necessary, that is a [halt](#5-agent-implementation-rules).

### The five questions

1. **Which pattern is this?** A fact that one stage records must be read by two programs that share no type, and shown
   to a person, without either reader being able to check that it is true.
2. **Which rule, and which three cases show that?** Both readers check the same structure, held equal by one corpus, and
   a view describes only what its own build knows. A report with one entry is accepted by both and shown with the row's
   words. The same report with one field made invalid is refused by both, by the same rule. A report whose table has
   another digest is accepted by both and shown with the plain line.
3. **Does it hold in every supported language?** Yes. `scan/internal/analysis` owns the saved types and the scanner's
   check, `agent/internal/codescan` owns the Agent's copy, `scan/internal/report` owns the line. No form needs
   language-specific reading, and there is no conditional on a language.
4. **What is the simplest version, and what would be lost?** Add the two Go fields and nothing else: both readers ignore
   an unknown key today. Lost: a cut-off or mixed-up entry passes unseen, and the person who reads the report sees no
   line. The next simpler version leaves out the plain line: then a report of another table is described with words
   that its scan did not use.
5. **How does it fail, and does somebody see it?** A reader that drifts from the other fails the corpus test of its own
   side. A writer that breaks a rule is refused when its own report is read back
   ([publication order](../../../architecture/saved-results.md#run-manifest)), so 08 sees it in its first test. A line
   that describes a row of another table fails `TestDeclaredFactLines`. A field that reaches a request fails
   `TestDeclaredFactsChangeNoRequest`.

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-03-saved-fields`, created from the tip of
  `scan-declared-facts-02-standard`. Verify `pwd`, `git branch --show-current`, `git status --short --branch` and
  `git worktree list` first. No other worktree, clone or copy.
- Push that branch only. Open a **draft** pull request against `scan-declared-facts-02-standard`. Never merge, never
  force-push. A fix that belongs to 01 or 02 goes to that branch and is carried up by a merge.
- Checks and formatting stay inside this layer: do not format or repair files of the layers below.
- **May be adapted:** helper names, the name of the function that describes a row, the layout of the tests, the split of
  the Agent's file, the HTML words around the saved values. **May not:** the invariants, the field and member names, the
  rules and rule names of [D-2](#d-2--what-both-readers-check), the two forms of the line and the text keys, the scope,
  the meaning of a test.
- The lead writes the types and both readers. It may give the documents to one agent (Sonnet) after the readers are
  green, and the walk through the guide to another agent that did not write the pages. Every agent that is started gets
  an explicit model, its description starts with the model in brackets, its brief names
  [design principles](../../../standards/design-principles.md) as required reading, and the run log and the report list
  each agent with its model. No subagent gets a checkout of its own. Overlapping files are edited one agent at a time.
- No comment in Go names this specification, an issue or a pull request.
- Count with `go run ./tools/prsize -base <tip of 02>` before the draft is opened and after each push.
- The pull request title starts with `[ANALYSIS+REPORT+AGENT+DOC]`. Its body links this page and gives the evidence for
  each criterion. **It has no test change alert, because no existing test, fixture or expectation changes.** If one
  must change, that is a halt.
- **Review:** at least two passes and at most four, each by a fresh independent agent on Opus that did not write or fix
  the change. Recommended human review: Standard, by the owner. The saved report is an external contract, so the
  reviewer reads both readers side by side.
- No paid model call and no download.

**Halt, and tell the owner through the lead, when:**

1. A [start gate](#start-gates) has no answer, or 01 as merged into this stack differs from what
   [D-1](#d-1--the-saved-types) assumes.
2. An existing test fails, or an existing test, fixture, capture, golden file or published sample would have to change.
3. A saved report of an existing fixture changes by one byte, or a request, a signature, an ID or a SARIF file differs.
4. A rule of [D-2](#d-2--what-both-readers-check) cannot be the same in both readers, or a reader would need the table.
5. A condition on a language, a group or an ecosystem seems necessary.
6. A file outside [section 3](#3-scope) is needed, among them `scan-run.json` code, the pipeline or a language reader.
7. A review finds a third form of the same problem. The approach changes; the form is not repaired.
8. The same test fails three times without a clear next step, or a standard matches that section 1 does not name.

## 6. Acceptance criteria

"The example entry" is an entry for the row `php/function/htmlspecialchars/encodes`: the kind `encodes`, the origin
`{php, function, htmlspecialchars, language}`, and a place in a PHP file of the capture.
The reports are made by hand from an existing capture, `scan/cli/testdata/setting-scope/capture-php.json` (*code*), by a
helper of the test that adds the fields at a line that the capture has.

| # | Criterion | Test or check |
| ---: | --- | --- |
| 1 | The two types and the two fields exist with the member names of [D-1](#d-1--the-saved-types). A report with neither field encodes to the same bytes as before: the capture, read and written again, is byte-equal with and without this change | `TestDeclaredFactsReaders` (scanner), case "no fields" |
| 2 | **Both readers accept** each valid case of the corpus: the example entry; two entries of different rows in one record; entries in two records; a table with and without `misses`; an entry whose `kind`, `ecosystem`, `namespace` and `proof` are words that no build knows; a miss reason that no build knows; entries without a table; a table without entries; an `id` that no row has; an `id` of one row with the origin of another; an origin with the members `package` and `version`, which this build does not know; an unknown key inside an entry | `TestDeclaredFactsReaders` in `scan/internal/analysis` and in `agent/internal/codescan` |
| 3 | **Both readers refuse** each invalid case, one changed field at a time, by the rule that the case names: every rule of [D-2](#d-2--what-both-readers-check) has at least one case, and `missing_member` has one for each required member. Each reader's test maps a rule to the error of its own check, and `source_evidence` to the set of errors of its own walk. It fails when a case is refused by an error of another rule, or a rule has no case | The same two tests |
| 4 | `source_evidence` has a case of an `at` past the end of a file that `files` lists, and a case of an `at` with lines and no file. Both readers refuse each. `fact_place` has two cases: an `at` that is all zero, and an `at` with a file and `start_line` 0 | The same two tests |
| 5 | **The readers agree on the entries.** For each valid case, each reader's test writes what its reader returned in one canonical JSON form: for each record its entries in order, with `id`, `kind`, every member of `origin` and `at`, and the table with its `misses`. Both compare it with the one file `scan/cli/testdata/declared-facts/entries.json`. So the two readers return the same entries, and a reader that drops or changes a member fails its own test | `TestDeclaredFactsReaders` in both packages |
| 6 | **The schema.** The published schema accepts every valid case and refuses every invalid case that the corpus marks with `"schema": "reject"`. The cases that only a reader can refuse (`fact_twice`, the bounds of a file, a digest that differs from the file's, a word that is too long in bytes only) are not marked. `TestSavedReportSchema` passes unchanged | `TestDeclaredFactsReaders` (scanner), with `checkSchemaValue` |
| 7 | **The described line.** For a report whose table has `DeclaredFactsDigest()` and whose record has the example entry, the text view has the line `declared-fact=php/function/htmlspecialchars/encodes at=<file>:<line> states="…" checked="8.6.0"`, where the statement and the version are those of the row, and the HTML has one paragraph with `data-declared-fact` equal to the ID and `data-described="yes"`, which holds the symbol, the statement, the checked version and the place. The same holds through `Text` and `HTML` of a fresh report and through `PrepareSaved` | `TestDeclaredFactLines` |
| 8 | **The plain line.** With another `sha256` in the table, with no table, with an `id` that no row has, and with the ID of the row of `htmlspecialchars` on an entry whose origin has the symbol `strip_tags`, each view has the line with `described=no` and `data-described="no"`, the saved ID and the place, and no statement and no checked version of this build | `TestDeclaredFactLines` |
| 9 | **Untrusted text.** An entry whose `id` and `origin.symbol` hold `<script>` and `"` is accepted by both readers, and the HTML holds them only escaped. The text view keeps the entry on one line | `TestDeclaredFactLines` |
| 10 | **No record stands for another.** On a card with two records that are equal except for their declared facts, each record prints its own line, and neither is printed as "same as" the other. Two records with equal lists still fold as before | `TestDeclaredFactLines` |
| 11 | The function that describes an entry returns, for an entry made from each row of `DeclaredFacts()`, a statement that is not empty and the row's checked version. It returns "no row" for an unknown ID, and for an entry whose ecosystem, namespace, symbol or kind differs from the row of its ID, one member at a time. The statement of each shipped row stands word for word in `docs/scan/declared-facts.md` | `TestDescribeDeclaredFact` in `scan/internal/analysispacks` |
| 12 | **Nothing else changes.** For each use with components of one scanned fixture, `Preview` and `EquivalenceSignature` give the same bytes with and without entries on the use. The Use IDs and, after `Enrich`, the Finding IDs are equal. The SARIF of the hand-made report equals the SARIF without the fields, byte for byte. `rg -n 'DeclaredFacts\s*=\|DeclaredFactTable\s*=\|DeclaredFacts:\|DeclaredFactTable:' --glob '*.go' --glob '!*_test.go' scan agent internal cmd` finds no place that sets a field. `git diff --name-status <tip of 02>...HEAD` shows no existing test file, no existing file under a `testdata/` folder and no file under `docs/samples/` | `TestDeclaredFactsChangeNoRequest`, `TestDeclaredFactLines`, the two commands |
| 13 | **The Agent shows nothing new.** For the capture with and without the fields, the Agent's index of records and the packets that it builds are byte-equal | `TestDeclaredFactsShowNothing` in `agent/internal/codescan` |
| 14 | The documents say what [D-6](#d-6--the-documents) lists. Each member name in `docs/scan/findings-schema.md` is a member of the schema and of the Go type, and the other way round. The first `json` block of the section "Declared facts" equals the example entry that the test helper builds, which both readers accept inside the capture. The walk through the guide gave the four answers | `TestDeclaredFactsReaders` (scanner) for the example; review against D-6; the walk's answers in the pull request |
| 15 | `go test ./... -count=1` passes with no golden file changed. `go test -race ./scan/internal/analysis ./scan/internal/analysispacks ./scan/internal/report ./scan/cli ./agent/internal/codescan -count=1`, `go vet ./...`, `gofmt -l` on the changed Go files, `go run ./tools/mdlint -base <tip of 02>` and `go test ./tools/docguard -count=1` are clean. `go run ./tools/prsize -base <tip of 02>` is at or near 27 | The commands |
| 16 | **Each condition is covered.** Each line of the [mutation table](#7-test-strategy) was taken out once, alone, and the named case failed for that reason | The list in the pull request |
| 17 | **The combined head.** If 01 changed after this contract was written, the tests of criteria 2 to 5 ran again on the head that has that change, before 08 starts | The run log |

## 7. Test strategy

Every test is in a new file. No existing test, helper, fixture or expectation is edited, so the pull request has no test
change alert and names its tests as new coverage.

| Test | Layer | What it proves |
| --- | --- | --- |
| `TestDeclaredFactsReaders`, scanner | Reader, corpus | Criteria 1 to 6, and the example of criterion 14 |
| `TestDeclaredFactsReaders`, Agent | Reader, the same corpus and the same expected entries | Criteria 2 to 5. Go's rule for `internal` packages keeps one test from importing both readers, so the shared file is what joins them |
| `TestDeclaredFactLines` | Views, on hand-made reports | Criteria 7 to 10, and SARIF of 12 |
| `TestDescribeDeclaredFact` | Unit | Criterion 11 |
| `TestDeclaredFactsChangeNoRequest` | A scanned fixture with entries added in memory | Criterion 12 |
| `TestDeclaredFactsShowNothing` | The Agent on the capture | Criterion 13 |

**The corpus** follows `scan/cli/testdata/prefix-unread/mutations.json`: the capture, a list `valid` and a list
`invalid`, each case with a name and one change (`set`, `delete`, `value`), and for an invalid case its `rule` and,
where it holds, `"schema": "reject"`. A case names where it applies: an entry, its origin or the table. The helper that puts the example entry into the capture exists once for each reader, as `mutatePrefixUnread`
does (*code*).

**Reference data.** The capture `scan/cli/testdata/setting-scope/capture-php.json` exists and is not changed. The
example entry is written in the helpers. The expected lines are literals, except the statement, which the test takes
from the function that describes a row.

**Left out on purpose.** No end-to-end scan with the fields: there is no writer, and 08 owns that test. No test of the
run manifest: no manifest code changes. The two existing rebuild tests of the views are not extended: they are existing
tests, and criterion 10 covers the fold with a report of its own.

**Mutation checks.** Each is taken out once, alone, and the named case must fail for that reason.

| Taken out | Must fail |
| --- | --- |
| Each rule of [D-2](#d-2--what-both-readers-check), in the scanner's reader | `TestDeclaredFactsReaders` (scanner), the case of that rule |
| Each rule, in the Agent's reader | `TestDeclaredFactsReaders` (Agent), the case of that rule |
| A key in the non-null list of one reader | The `null` case of that reader |
| The Agent's copy uses another type than `span` for `at` | Criterion 4, the Agent's side |
| The comparison of the table's digest in the line | Criterion 8, "another `sha256`" |
| The comparison of the entry with its row | Criteria 8 and 11, the entry with another symbol |
| `u.DeclaredFacts` in the key of `recordBlocks` | Criterion 10 |

## 8. Execution sequence

**First failing test:** `TestDeclaredFactsReaders` of the scanner, the invalid case "no id" (`missing_member`): today the
reader accepts it, because it ignores the unknown key.

1. **The corpus and the scanner's reader.** Why: the corpus is the contract of both readers, so it comes before either.
   Write `mutations.json` with every case of criteria 2 to 4, then the types, the fields, `ValidateDeclaredFacts` and
   the two edits in `saved_wire.go`. Run: `go test ./scan/internal/analysis -run TestDeclaredFactsReaders -count=1`.
2. **The schema.** Add the definitions until the same test accepts and refuses as the corpus marks.
   Run it again, and `go test ./scan/internal/analysis -run TestSavedReportSchema -count=1`.
3. **The Agent's reader.** Why second: it must match rules that already stand. `wire_declared_facts.go`, the fields, the
   two edits in `wire_native.go`, the call in `index`.
   Run: `go test ./agent/internal/codescan -run 'TestDeclaredFacts' -count=1`. It must pass against the `entries.json` that the
   scanner's side wrote, unchanged.
4. **The line.** The function that describes a row with its test, `scan/internal/report/declared_facts.go`, the two
   views, the key of `recordBlocks`. Run: `go test ./scan/internal/analysispacks ./scan/internal/report -count=1`.
5. **What must not change.** `TestDeclaredFactsChangeNoRequest`, `TestDeclaredFactsShowNothing`, then
   `go test ./... -count=1` and the two commands of criterion 12.
6. **The documents,** the walk through the guide, the mutation checks, the indexes, the count, the draft.

```go
// scan/internal/analysis/declared_facts.go

// ValidateDeclaredFacts checks the structure of declared_fact_table and of every entry of
// declared_facts. It does not know the table.
func ValidateDeclaredFacts(r *AnalysisReport) error

// agent/internal/codescan/wire_declared_facts.go
type savedDeclaredFact struct {
	ID     string          `json:"id"`
	Kind   string          `json:"kind"`
	Origin savedNameOrigin `json:"origin"`
	At     span            `json:"at"`
}

type savedNameOrigin struct {
	Ecosystem string `json:"ecosystem"`
	Namespace string `json:"namespace"`
	Symbol    string `json:"symbol"`
	Proof     string `json:"proof"`
}

type savedDeclaredFactTable struct {
	Version int            `json:"version"`
	SHA256  string         `json:"sha256"`
	Rows    int            `json:"rows"`
	Misses  map[string]int `json:"misses"`
}

func validateDeclaredFacts(r report) error

// scan/internal/analysispacks/declared_facts.go

// DescribeDeclaredFact says what the row of a saved entry states and on which version it was
// checked. ok is false when this build has no row with the entry's ID, or the entry's
// ecosystem, namespace, symbol or kind is not that row's.
func DescribeDeclaredFact(entry analysis.DeclaredFactRef) (states, checked string, ok bool)

// scan/internal/report/declared_facts.go

// declaredFactLine is one line of a record: the saved words, and the row's words when this
// build's table is the one that the report names.
type declaredFactLine struct {
	ID, Namespace, Symbol, File string
	Line                                          int
	Described                                     bool
	States, Checked                               string
}

func declaredFactLines(r *analysis.AnalysisReport, u analysis.CandidateUse) []declaredFactLine
```

The skeletons fix the shapes. Bodies and helper names are the builder's.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every [start gate](#start-gates) and open question is answered, and the answers are in the run log.
- [ ] Criteria 1 to 17 hold, each with its evidence in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only. The summary line of `tools/prsize` stands beside the estimate.
- [ ] No existing test, fixture, capture, golden file or published sample changed.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The review passes ended as [review passes](../../../standards/pr-process.md#review-passes-run-in-series) says.
- [ ] Both indexes name the state. The pull request is a draft and links this page.

## 10. Open questions

The plan has [every decision for the owner](implementation-plan.md#decisions-for-the-owner) once. Those that block 03 are
its [start gates](#start-gates).

**None is open.** The three questions of the first draft are settled in the plan as this page has them:

| Question | Settled by |
| --- | --- |
| The line for a report of another table: plain, not described | [S5](implementation-plan.md#deferred) |
| No rule ties the two fields to each other | [S4](implementation-plan.md#the-existing-contracts) and S5 |
| The first writer writes the summary and defines the constant of `version`, which is 1. In the core that is 08 | S4, S5 and [the core](implementation-plan.md#the-existing-contracts) |

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "03", appended and never rewritten: the standards that were
checked, the answers to the start gates and to section 10, the tip of 02 that the branch started from, the phase results
with their commands, deviations, the mutation checks, the walk through the guide, the verifier's report, and each agent
with its model. A session starts by reading this page, [01](01-table-and-lookup.md) and sections "01" and "03" of the
log.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 03 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Branch: scan-declared-facts-03-saved-fields, created from the tip of
scan-declared-facts-02-standard. Verify pwd, the branch, git status and git worktree list first. Use no other
worktree, clone or copy.

Contract: .zazz/specifications/initiatives/scan-declared-facts/03-saved-fields-and-readers.md. Read it end to end.
You have not read the proposal: the contract links the sections that you need.
Required reading before any code: AGENTS.md, .zazz/standards/design-principles.md (its four principles and five
questions bind this work), .zazz/standards/agent-execution.md, section 1 of the contract, the contract of 01
(.zazz/specifications/initiatives/scan-declared-facts/01-table-and-lookup.md, D-1, D-5 and the seam), and
.zazz/architecture/saved-results.md. Then read sections "01" and "03" of
.zazz/ephemeral/scan-declared-facts-run-log.md.

1. Stop if a start gate of section 3 has no answer. Compare analysis.NameOrigin as 01
   built it with D-1 of the contract. If they differ, stop and report. Log the answers.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first: the corpus, the scanner's reader, the schema, the Agent's reader,
   the line, what must not change, the documents. Tracking is the run log only.
4. You add two saved fields that no scan writes yet. Both readers get the same rules in this one pull request. A
   reader checks structure and does not know the table. Nothing is sent to the decision model. No condition names a
   language. Change no existing test, fixture, capture, golden file or published sample.
5. You may give the documents to one agent (model: Sonnet) after the readers are green, and the walk through the
   guide of D-6 to another agent (model: Sonnet) that did not write the pages. Pass each model explicitly, start each
   description with "[sonnet]", name .zazz/standards/design-principles.md as required reading in each brief, give no
   agent a checkout of its own, edit a shared file one agent at a time, and list every agent you started with its
   model in the run log and in your report.
6. No paid model call. No download. No force push. Do not merge.
7. Halt on any condition of section 5 and report it.
8. Run the mutation checks of section 7 and the checks of section 9.
9. Start a verifier (model: Opus) that did not write the code, with the description "[opus] verifier 03":
   "Verify deliverable 03 of Declared facts against section 6 of its specification. Required reading:
   .zazz/standards/design-principles.md and the specification. Run the test or command of each criterion yourself.
   Take one saved report of the corpus, make one field of an entry invalid by hand, and give it to both readers.
   Compare the diff with section 3, and check that no existing test or fixture changed. Change nothing in the
   checkout. Return PASS or FAIL for each criterion with evidence."
10. Open a draft pull request against scan-declared-facts-02-standard. Title:
    "[ANALYSIS+REPORT+AGENT+DOC] Declared facts 03: the saved fields, both readers and the report". Give the evidence
    for each criterion, the mutation list and the count. The independent review passes (model: Opus) are started by
    the lead of the initiative, not by you.
```

## 13. Implementation and review change log

**2026-12-28, review pass 1 and the reconciled plan** (one independent reviewer, model: Opus; repaired by the author,
model: Fable, on the lead's instruction). Before approval and before any build.

| Finding | Section | Change | Reason |
| --- | --- | --- | --- |
| S1A-06 | D-2, criterion 2 | An empty optional text is read as absent; a valid case for it | Both readers decode to a plain text and cannot tell the two apart |
| S1A-07 | D-2, D-3, criteria 3, 4 and 6 | One rule `source_evidence` for the existing walk; `fact_place` is only what the new function decides | The Agent's walk has one error for all its cases, and it runs first |
| S1A-08 | D-2, D-4, criteria 8 and 11, section 8 | The function takes the entry and describes it only when it fits its row | A changed `id` would have joined one row's words to another name |
| S1A-09 | D-6, criterion 14 | The schema page shows a complete entry, held equal to the corpus by a test | The proposal's example would be refused by both readers |
| S1A-10 | Section 3, criterion 15, D-2 | 27 counted files; a control character and the byte limit are defined | The first count left out four files |
| The reconciled plan | D-4, start gates, section 10 | No open question | S4 and S5 settle all three |

**2026-12-28, the core** (the author, model: Fable, on the lead's instruction, after the owner approved
[the core](implementation-plan.md#the-existing-contracts)). Before approval and before any build.

| Section | Change | Reason |
| --- | --- | --- |
| D-1, D-2, D-3, section 8 | An origin has `ecosystem`, `namespace`, `symbol` and `proof`, all required. The members and rules for a package, a version and a lock entry are deferred, with the commit that holds them | No row of the core has a package |
| D-4, criteria 7, 8, 11 | The line shows the checked version of a row of the language, not a range and a locked version. `DescribeDeclaredFact` has three results | Every kind of the core credits, and a row of the language has no range |
| 0, 3, D-1, the trace, the seam | The first writer is 08, for the entries, the summary and the constant | 04 is deferred |
| 6, 7 | The example entry is `php/function/htmlspecialchars/encodes`. The corpus has no case for `locked` or `also` | The same |
| S1A-06 | D-2 | No optional text member is left, so the rule on an empty one waits with the first optional member | The same |
