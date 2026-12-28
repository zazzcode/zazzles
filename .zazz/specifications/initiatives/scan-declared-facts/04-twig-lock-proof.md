# Declared facts 04 — The lock-file proof in the Twig reader

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-04-twig-lock-proof`
**Initiative:** [Declared facts](index.md), deliverable 04 of the
[implementation plan](implementation-plan.md#04--the-lock-file-proof-in-the-twig-reader)
**Milestone:** none assigned
**Deliverable:** the reader of `composer.lock`, the reference for a Twig name, the lookup in `callWrite`, the rows
in the records of a render, the collector of misses, the conformance programs, the two lines of
`TestArchitectureBaseline`, and the offline arms N, S and T of the trial
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one layer of a [stacked review lane](implementation-plan.md#pull-requests): one branch, one
draft pull request. **PR base:** `scan-declared-facts-03-saved-fields`
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). **Deferred** on 2026-12-28: see [the status](#status-deferred)
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "04" · **Tracking:** the run log only
**Implementation:** one lead (Opus). **Reviewer:** Fable, as the
[plan](implementation-plan.md#specifications-to-write) gives it

[Status: deferred](#status-deferred) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions): [lock file](#d-1--the-reader-of-composerlock) ·
[reference](#d-2--the-one-function-that-fills-the-reference) · [lookup](#d-3--callwrite-asks-the-table-first) ·
[records](#d-4--the-rows-of-a-render-reach-its-records) · [misses](#d-5--the-collector-of-misses) ·
[conformance](#d-6--the-conformance-programs) · [test lines](#d-7--the-two-lines-of-testarchitecturebaseline) ·
[no status changes](#d-8--the-proof-that-no-status-changes) · [trial](#d-9--the-offline-arms-of-the-trial) ·
[comparison](#d-10--the-comparison-of-records) ·
[differences](#where-this-contract-differs-from-the-plan) · [five questions](#the-five-questions) ·
[conditionals](#language-specific-conditionals-in-shared-code) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout, on `stage` at `fb85dfe7b`. *New*: a name that this
contract proposes and that does not exist. *From 01* or *from 03*: a name that an earlier deliverable of this
initiative builds. It does not exist at `fb85dfe7b`, and its final form is that of the merged deliverable.
*Expected*: not measured.

## Status: deferred

**Deferred by the owner's decision of 2026-12-28.** Nothing of this contract is built now. The owner approved a
small core (09, 07, 01, 02, 03, 08), and the lock-file path of the Twig reader is not in it
([the core](implementation-plan.md#the-core-to-build-now), [deferred](implementation-plan.md#deferred)).

**Why.** 04 changes no status. The verified census gives the Twig rows no measured gain on the samples.

**The measurement that reopens it.** The baseline of 09 shows Twig pages on samples, other than vuln-symfony, on
which a checked row would give a field its place. Or [#864](https://github.com/zazzcode/zazzles/issues/864) is
built: then 04 and 06 are what its gain needs.

**Stale, to redo before this contract is built.** The body below is kept as it was written and is not corrected.

- **01 no longer ships what this contract uses.** In the core, 01 has the kind `encodes` and six rows of PHP. The
  package step and the version step of the lookup, the ranges, `Also`, `LockedPackage`, the function `Package`
  of the reference, `FactMissDetail`, the kind `writes` and the seven Twig rows move into the deferred work
  ([what the core changes](implementation-plan.md#what-the-core-changes-in-the-contracts)). The first deliverable with a row of a
  package builds them.
- **08 has taken over the shared parts:** the writer of the run summary in `pipeline.go`, the constant of its
  version, `factstest` with the conformance test of `langphp`, the two lines of `TestArchitectureBaseline`, and
  the comparison of records. The collector of misses is not built in the core.
- **The base and the gates change:** the stack is 09, 07, 01, 02, 03, 08. The branch, the parent, the start
  gates and the prompt are set again when the contract is reopened.
- **What this contract then owns again, or takes from 08 as built:** it adds the package rows and the Twig
  generator to what 08 left, and it builds the collector of misses, because a row of a package can miss.

## 0. Capability

### Why we need this

After 01 to 03 the table exists, the standards allow its use, and both saved readers accept the two fields. No
scan asks the table. `callWrite` in `scan/internal/langphp/twig_write.go` still credits seven names by their
spelling, and nothing in `scan/` reads `composer.lock` (*code*). The owner needs a count before the seven names
may leave the reader ([decision 7](implementation-plan.md#decisions-for-the-owner)).

### What changes

For the page `{{ items|length }}<p>{{ q }}</p>` in a Symfony project whose `composer.lock` has `twig/twig` at
`v3.21.1`:

| | Before 04 | After 04 |
| --- | --- | --- |
| The record of `q` | `encoded` in `html_text` | The same |
| `declared_facts` of that record | Absent | One entry: the row of the filter `length`, the proof `locked`, the version `3.21.1` and the line of the lock file |
| The same project without `composer.lock` | `encoded` in `html_text` | The same, from the reader's arm. No entry. `misses` of `declared_fact_table` counts the lookup |

**No status, context, protection or gap of any record changes.** The proof of that is
[decision D-8](#d-8--the-proof-that-no-status-changes), and it is the centre of this contract. The deliverable
also makes the count for decision 7, with [arm T of the trial](#d-9--the-offline-arms-of-the-trial).

## 1. Required reading

- `AGENTS.md`, [design principles](../../../standards/design-principles.md) (required: its four principles and
  five questions bind this work) and [agent execution](../../../standards/agent-execution.md).
- The plan: [S2](implementation-plan.md#s2--the-lookup), [S3](implementation-plan.md#s3--the-safety-rule),
  [S4](implementation-plan.md#s4--a-miss-is-never-silent), [S5](implementation-plan.md#s5--the-saved-fields),
  [S6](implementation-plan.md#s6--how-a-row-reaches-the-record-of-a-twig-field),
  [S7](implementation-plan.md#s7--binding-in-a-reader), [S9](implementation-plan.md#s9--the-standards-wording),
  [S10](implementation-plan.md#s10--the-evidence-of-a-row), [S11](implementation-plan.md#s11--existing-tests),
  [deliverable 04](implementation-plan.md#04--the-lock-file-proof-in-the-twig-reader),
  [the trial](implementation-plan.md#the-trial) and
  [what is measured](implementation-plan.md#what-is-measured-before-and-after).
- The design, in the proposal's implementation plan:
  [what the reader hands in](../../../proposals/unread-code-facts-implementation.md#what-the-reader-hands-in),
  [what the lookup does](../../../proposals/unread-code-facts-implementation.md#what-the-lookup-does),
  [binding in PHP](../../../proposals/unread-code-facts-implementation.md#php),
  [`writes`](../../../proposals/unread-code-facts-implementation.md#writes),
  [how a row reaches the record of a Twig field](../../../proposals/unread-code-facts-implementation.md#how-a-row-reaches-the-record-of-a-twig-field),
  [the tests](../../../proposals/unread-code-facts-implementation.md#the-tests),
  [slice 1](../../../proposals/unread-code-facts-implementation.md#slice-1-the-table-the-lookup-and-the-lock-file-proof)
  and [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not).
- The contracts below this one: `01-table-and-lookup.md`, `02-standard-and-known-exceptions.md` and
  `03-saved-fields-and-readers.md` in this directory (written on the same branch as this page), as merged.
- Standards: [scan design](../../../standards/scan-design.md), [tracing](../../../standards/tracing.md),
  [analyzers](../../../standards/analyzers.md), [general detection](../../../standards/general-detection.md),
  [code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md),
  [PR process](../../../standards/pr-process.md#test-change-alert), [PR slices](../../../standards/pr-slices.md),
  [project preferences](../../../standards/project-preferences.md), and what
  [the index](../../../standards/index.yaml) matches for the final file list.
- [Saved results](../../../architecture/saved-results.md) and
  [experiment method](../../../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on).
- Code: `scan/internal/langphp/twig_write.go`, `twig.go`, `twig_layout.go`, `twig_template.go`, `twig_expr.go`,
  `twig_functions.go`, `twig_given.go`, `symfony_project.go`, `symfony_yaml.go`, and the tests
  `twig_emitted_html_test.go`, `twig_known_test.go`, `twig_generated_test.go`, `twig_fields_test.go`.
  `scan/cli/architecture_baseline_test.go` and `scan/cli/compare_applications_test.go`.
  `scan/internal/langphp/symfony_controller.go` for the index that `renderTwig` gets.

## 2. Invariants

Restate these in the pull request body.

1. **No status changes.** The status, the context, the protection, the paths and the gaps of every record are
   those of the tip of `scan-declared-facts-03-saved-fields`, on every fixture and every sample. The only new
   content of a saved report is `declared_facts` and `declared_fact_table`.
2. **The reader never names a package.** No package name and no name of a row stands in `scan/internal/langphp`
   as a result of this change. The reader hands in the namespace, the symbol and the proof.
3. **No proof, no question.** Where the project can define the name, the reader asks nothing.
4. **The arms stay.** `twigMarkupFunctions` and every arm of `callWrite` answer as before where no row binds.
5. **`twig_layout.go` and `twig_template.go` do not change.** `twigWrite` gets no field.
6. **Nothing is sent to the decision model.** No request byte, Finding ID or Use ID changes.
7. **No existing test, helper, fixture or expected output changes,** apart from the two lines of
   [D-7](#d-7--the-two-lines-of-testarchitecturebaseline).

## 3. Scope

The diff may touch `scan/internal/langphp/`, `scan/internal/analysispacks/factstest/`, the one place of
`scan/internal/pipeline/pipeline.go` that [writes the summary](#d-5--the-collector-of-misses), the two test files
of `scan/cli` in the table,
`tools/factcheck/`, and the documents below. Nothing else.

| Path | New / modified | Reason |
| --- | --- | --- |
| `scan/internal/langphp/composer_lock.go` | New | The reader of `composer.lock` and the function that answers `ref.Package` ([D-1](#d-1--the-reader-of-composerlock)) |
| `scan/internal/analysispacks/declared_facts_version.go` | New | The constant of the summary's version, with the value 1 ([D-5](#d-5--the-collector-of-misses)) |
| `scan/internal/langphp/twig_facts.go` | New | The origin function, and the two small methods that keep a fact and a miss ([D-2](#d-2--the-one-function-that-fills-the-reference) to [D-5](#d-5--the-collector-of-misses)) |
| `scan/internal/langphp/twig_write.go` | Modified | `callWrite` calls the origin function and the lookup before its arms |
| `scan/internal/langphp/twig.go` | Modified | `twigRender` keeps the rows of the render. `settle` writes them to the record |
| `scan/internal/langphp/twig_expr.go` | Modified, one line | The call of `callWrite` passes the evidence of the tag ([difference 1](#where-this-contract-differs-from-the-plan)) |
| `scan/internal/langphp/modules.go` or the file that declares `phpSet` | Modified | The lock files and the counts of the scan are state of `phpSet` |
| `scan/internal/langphp/composer_lock_test.go`, `twig_facts_test.go`, `declared_facts_conformance_test.go` | New | The tests of [section 7](#7-test-strategy) |
| `scan/internal/analysispacks/factstest/` | New | The generator of the three programs for a Twig function and a Twig filter ([D-6](#d-6--the-conformance-programs)) |
| `scan/internal/pipeline/pipeline.go`, and a *new* test beside `sensitive_fields_test.go` | Modified | The counts of the readers reach `declared_fact_table`. Contract 03 leaves this place to 04 |
| `scan/cli/declared_facts_compare_test.go` | New | `TestCompareDeclaredFacts` and the test of its comparison ([D-10](#d-10--the-comparison-of-records)) |
| `scan/internal/langphp/twig_fact_trial_test.go` | New | `TestTwigFactMisses`: one printed line for each miss of one application ([D-10](#d-10--the-comparison-of-records)) |
| `scan/cli/architecture_baseline_test.go` | Modified, two lines | [D-7](#d-7--the-two-lines-of-testarchitecturebaseline). **An existing test: the test change alert applies** |
| `tools/factcheck/` | New file | The comparison of generated pages with the real Twig, for arm T |
| `docs/scan/detection-capabilities/twig.md` | Modified | Which names are rows, and that a record names the row |
| `docs/scan/README.md` | Modified | The link to `docs/scan/declared-facts.md` |
| `.zazz/standards/analyzers.md` | Modified | The paragraph of "What Protected needs" that [S9](implementation-plan.md#s9--the-standards-wording) gives to 04 |
| `.zazz/standards/index.yaml` | Modified | The entry of 02 gets the name `factstest/` |
| `.zazz/architecture/analysis-packs.md`, or the page that 03 chose for declared facts | Modified | The design with the measured result |
| `.zazz/evaluation/declared-facts-twig-results.md` | New | Every arm, passed or failed, and the count for decision 7 |
| `index.md` of this directory and `.zazz/specifications/index.md` | Modified | The state |

**Estimate:** 24 counted files, against 18 in the [plan's stack table](implementation-plan.md#pull-requests).
See [difference 3](#where-this-contract-differs-from-the-plan). No exception is planned.

**Out of scope.**

- Removing any name from an arm of `callWrite`: [05](05-twig-names-leave-the-reader.md).
- `twigMarkupFunctions` and the two Encore names: [06](06-encore-rows.md).
- A gap on a record for a miss. In 04 a miss costs no credit, so no record gets a gap. 05 adds it.
- Any entry of the list of known exceptions. 04 removes none: the arm still credits the seven names by spelling
  where no row binds ([S9](implementation-plan.md#s9--the-standards-wording)).
- A row, a kind, a type of `analysis` or `analysispacks`, a saved reader, the report views.
- `config/bundles.php`, the members `replace` and `provide` of a lock entry, and `vendor/`.
- Arm M of the trial, any paid request, any download.
- A new directory under a tree that `architectureFixtures` reads.

## 4. Decisions

### D-1 · The reader of `composer.lock`

**Decision.** One *new* file reads `composer.lock` of the project that owns a file, once for each project and
scan, and answers the function `Package` of the reference (*from 01*: `analysis.NameRef`,
`analysis.LockedPackage`).

- **The owning project** is the one that `symfonyProjectOf` returns (*code*, `symfony_project.go`): the nearest
  `composer.json` above the file. The lock file is `composer.lock` in that directory and no other. A lock file
  of another project in the repository is never asked. So there is no case in which two projects can own a file.
- **What is read.** The lists `packages` and `packages-dev`, and of each entry the members `name` and `version`.
  Nothing else.
- **The answer for a package,** in this order:

| The project's files | `Package` returns |
| --- | --- |
| The lock file has exactly one entry of that name | The version as the lock file writes it, and the evidence of the entry: kind `dependency_declaration`, the line of its `name` member |
| The lock file has more than one entry of that name, in one list or in both, with the same version or with different ones | The package, no version. The reader accepts the one form that Composer writes: one entry for a name |
| No readable lock entry, and `requires` of the project has the name with one exact version: up to three numbers, with or without a leading `v` | That version, and the evidence of `composer.json` |
| No readable lock entry, and `requires` has the name with anything else | The package, no version |
| Neither file names it | `false` |

- **A range is no version.** `^6.4`, `~3.21`, `>=3.21.1`, `3.*`, `dev-main` and a list of alternatives give no
  version. The reader accepts the one exact form and nothing else. It is not a parser of Composer constraints.
- **The limit.** The file is read through the input recorder with a bound of 16 MiB, in a *new* constant of
  `langphp`. It has the value of `maxPackageFileBytes` in `scan/internal/langjs/package_manifest.go` (*code*). A
  language package does not import another one, so the value is stated twice. `readSymfonyConfig` stops at 1 MiB
  (*code*, `symfonyConfigLimit`) and is not used for the lock file.
- **A lock file that is not read** (absent, over the limit, no regular file, invalid JSON) gives no lock entry.
  The input recorder has the failure, as for any file that a reader starts to read. The manifest answers then.
- **The role of the input** is an existing role word. No new role is invented.
- **Names** are compared as they are written.

**Why.** A crediting row needs a locked or exact version ([S3](implementation-plan.md#s3--the-safety-rule)). The
lookup decides about ranges and packages. The reader only says what the two files state.

### D-2 · The one function that fills the reference

**Decision.** One *new* method on `twigScope` returns the reference for a function or a filter node, or says
that there is no proof. It is the origin function of [S7](implementation-plan.md#s7--binding-in-a-reader) for
Twig names. `callWrite` is its only caller in 04.

It gives **no proof** in exactly the two cases in which `callWrite` returns nothing today (*code*):

1. The node is a function and the template imports macros (`t.imported`).
2. `twigDeclared` has the name for that kind, or has a declaration of that kind whose name was not read.

Otherwise it returns: the group `php`, the namespace `template_function` or `template_filter`, no module, the
symbol `node.text`, the proof `locked`, and the function of [D-1](#d-1--the-reader-of-composerlock) for the
project of the flow (`t.flow.symfony`).

The two checks move from `callWrite` into this method. They are not copied.

**Why.** These two conditions are the forms that the reader reads today. The function adds no form and no list
of ways to hide a name. `twigDeclared` looks at every scanned file, not only at the owning project: that is
stricter than the rule asks, and it stays as it is.

**The stated limit.** A package without a row can register the same name. The reader cannot see that. 04 files
it as an issue ([plan](implementation-plan.md#pull-requests), "a known gap gets an issue").

### D-3 · `callWrite` asks the table first

**Decision.** The order in `callWrite` becomes:

1. The origin function. No proof: return the zero `twigWrite`, as today.
2. `analysispacks.FactFor(ref, analysispacks.FactWrites)` (*from 01*). It has four results: the row, the origin,
   the reason of a miss, and the miss detail (`FactMissDetail`). On every miss the row is the zero value.
3. A fact with `WritesText`: keep the row for the render ([D-4](#d-4--the-rows-of-a-render-reach-its-records))
   and return `twigWrite{plain: true}`. A fact with an output that the reader does not know counts as no fact.
4. A miss with any reason but `no_row`: count it ([D-5](#d-5--the-collector-of-misses)).
5. Everything that `callWrite` does today, unchanged and in today's order: `twigMarkupFunctions`, then the
   `switch`.

The method that turns a fact into a `twigWrite` has one case for each value of `WritesOutput` that exists. In 04
that is one.

**Why this order.** For the seven names the arm returns `twigWrite{plain: true}` for any arguments (*code*). The
fact returns the same value. So the result of `callWrite` is the same for every input, whether a row binds or
not. That equality is tested directly ([criterion 12](#6-acceptance-criteria)).

**Why the arm stays.** A project without a lock file, or with a version outside the checked range, has credits
through these names today. Taking them away is the owner's decision 7, made with the count of this deliverable.

### D-4 · The rows of a render reach its records

**Decision.** As [S6](implementation-plan.md#s6--how-a-row-reaches-the-record-of-a-twig-field) says, in three
places:

| Place | Change |
| --- | --- |
| `twigRender` in `twig.go` | One *new* field: the references (*from 03*: `analysis.DeclaredFactRef`) of the rows that gave a fact in this render, one for each row |
| `callWrite` | On a fact it adds the reference, unless the render has that row already. The first call wins |
| `settle` in `twig.go` | For a field with `f.placed`, it adds the references of the render to `DeclaredFacts` of the record: each row once, sorted by ID |

- **`at` of a reference** is the span of the output or the tag that holds the call. A `twigNode` has no position
  of its own (*code*, `twig_expr.go`), so the span is that of the tag.
- **Two renders into one record** (the same action renders a page twice): each `settle` adds its rows. A row that
  the record has already is not added again, and its first `at` stays.
- **A field without a place: no entry.**
- **A render of one block: no entry.** `renderBlock` passes the index 2, and `render` and `renderView` pass 1
  (*code*, `symfony_controller.go`). `renderTwig` runs the layout only for the index 1, the whole page
  (*code*). So with any other index no field has a place, and `settle` adds nothing. No condition on the index
  is added: the rule "only a field with a place" does it.
- **Fields that have no record** (no request value) need nothing: `settle` runs only for recorded fields.

**Why by render.** The design's reasons hold: a name can carry the result of a call to any later output, and a
list by render is complete without following values. `twigFrame.end` compares two `twigWrite` values with `!=`
(*code*, `twig_template.go`), so a list in `twigWrite` would not compile, and any other field there could change
which names count as changed.

**What the field says and does not say** is in the
[design](../../../proposals/unread-code-facts-implementation.md#how-a-row-reaches-the-record-of-a-twig-field). The
Twig page of the user guide says it in two sentences.

### D-5 · The collector of misses

**Decision.** The PHP reader keeps, in `phpSet`, for the scan:

- that it asked the table at least once;
- for each lookup that found a row and gave no fact: the template file, the span of the tag, the namespace,
  the symbol, the saved word of the reason, and the miss detail of the lookup (*from 01*). 04 only prints the
  detail. 05 builds its gap from it.

A lookup with `no_row` is not kept. A lookup that gave a fact is not a miss.

The counts by reason go to `misses` of `declared_fact_table` (*from 03*). 03 defines the type and its members,
and leaves the writer to 04. 04 adds no member.

- **The version** of the summary is a *new* constant with the value 1. 03 defines the member and its meaning,
  and 04, the first writer, defines the constant ([S4](implementation-plan.md#s4--a-miss-is-never-silent)). It
  stands beside the digest in `scan/internal/analysispacks`, in its own small file, so that every reader writes
  the same number.
- **The reader** puts its summary into the report of its own runner: that version, the digest and the number
  of rows from `analysispacks` (*from 01*), and its counts. It does so only when it asked the table at least once.
- **The pipeline** writes the summary of the assembled report in `scan/internal/pipeline/pipeline.go`, after
  `parse.Assemble` and beside the summary of the sensitive-field list (*code*). It takes the summaries of the
  runner reports and adds their counts by reason. No runner asked: no summary. The code there names no reader
  and no language.
- **"Asked"** means at least one call of the lookup, whatever its answer
  ([S4](implementation-plan.md#s4--a-miss-is-never-silent)).

The list with the template and the name is not saved. The trial prints it, one line for each miss
([D-9](#d-9--the-offline-arms-of-the-trial)).

**Each call counts.** A template that is rendered by two actions is read twice, and its misses count twice. The
count says how often a lookup missed, not how many names.

**Why in the reader.** The lookup is a pure function and cannot count
([S4](implementation-plan.md#s4--a-miss-is-never-silent)). The language runners work at the same time (*code*,
`pipeline.go`), so each reader keeps its own counts, and one place sums them.

**What 08 keeps.** 08 counts the misses of PHP builtins into the same state of `phpSet`. It adds no second
collector.

### D-6 · The conformance programs

**Decision.** A *new* test helper package `scan/internal/analysispacks/factstest` holds one generator for the
namespaces `template_function` and `template_filter`. It takes a row and returns three small projects as maps of
files, in the form that `phpFixture` takes (*code*, `php_test.go`), each with the page
`{{ <the call> }}<p>{{ q }}</p>`.

| Program | The project | Expected in 04 |
| --- | --- | --- |
| **Bound** | `composer.lock` has the package of the row at the lowest version of its range | The record of `q` has the entry of the row |
| **Project** | The same, and a class of the project declares a function or a filter of that name | No entry |
| **Other** | `composer.lock` has another package and not that of the row | No entry |

One *new* test in `langphp`, `TestDeclaredFactsConformance`, takes **every** row of the group `php` from
`analysispacks.DeclaredFacts()`, with no filter on the namespace, and runs the three programs of each. A row of a
namespace without a generator fails the test with the message "build the binding first". The test hashes each
generated project and asserts that the number of different ones is three times the number of rows. It states
that number: 21 for seven rows. The assertion is computed and not a literal, so that a deliverable which adds a
row edits no test here.

The helper imports no language package. It returns files and expectations. The reader's test runs them.

**Why the expectations are about entries only.** In 04 the arm still credits "Other". 05 adds the expectation
`unknown` there.

### D-7 · The two lines of `TestArchitectureBaseline`

**Decision.** `scan/cli/architecture_baseline_test.go` gets two lines, beside the two that clear the fields of
the sensitive-field list (*code*: `report.SharedCode, report.SensitiveFields = nil, nil`, and
`report.Uses[i].SensitiveFieldEntries = nil`):

1. `report.DeclaredFactTable` is set to nothing before the report digest.
2. `DeclaredFacts` of each use is set to nothing before the report digest.

The golden file `scan/cli/testdata/architecture-baseline.json` does not change by one byte. The owner approves
this edit with [decision 6](implementation-plan.md#decisions-for-the-owner). The pull request body starts with
the [test change alert](../../../standards/pr-process.md#test-change-alert) "🚨 Existing tests changed —
additional review required", and names the two lines, that no expectation changes, and decision 6.

**What can fail here, and what cannot.** No fixture under the trees of `architectureFixtures` has a
`composer.lock` (*code*: searched). So on the fixtures no row binds, and no record gets an entry. Line 1 can fail:
without it the report digest changes for each fixture whose Twig pages make the reader ask the table.
`symfony/coverage` calls `asset` and `symfony/twig` calls the filter `date` (*code*). Line 2 cannot fail in 04,
because no fixture has an entry. It fails first in 08, whose builtin rows need no lock file, and 08 has its mutation check. Both lines land
here all the same: the plan settled that, so that one approved edit of the existing test leaves out both new
fields from the day the first writer exists.

### D-8 · The proof that no status changes

Five pieces of evidence. Each is a criterion of [section 6](#6-acceptance-criteria).

| # | Evidence | What it shows | What it cannot show |
| ---: | --- | --- | --- |
| 1 | **The value is the same.** For each row that the reader binds, the `twigWrite` of the fact equals the `twigWrite` of the arm for the same node | A bound name and an unbound name give `callWrite` the same result | Nothing about a row whose name has no arm. 04 has none |
| 2 | **With and without a lock file.** Generated pages, each with calls of the seven names, are read in a project with a lock file inside the ranges and in the same project without it. The records are equal once `declared_facts` is cleared | The lookup path and the arm path give the same records, over many page shapes | Shapes that the generator does not make |
| 3 | **The fixtures.** `TestArchitectureBaseline` passes with its golden file unchanged, and no request digest or signature digest differs | Every fixture record and every request is as before. The fixtures have no lock file, so this is the miss path | The bound path |
| 4 | **The whole suite.** `go test ./scan/... ./agent/...` passes, and `git diff` against the base shows no edit of an existing test file but the two lines | No existing expectation moved | |
| 5 | **The samples.** `TestCompareDeclaredFacts` ([D-10](#d-10--the-comparison-of-records)) on vuln-symfony as it is, on the copy that requires the Encore bundle, and on a second Symfony application: no record is gone or new, and every record is equal to the base once `declared_facts` is cleared | Real projects with a lock file, which is the bound path | |

Evidence 2 is the one that reaches the bound path on many shapes. It is a *new* test and uses the generator of
`TestTwigGeneratedPages` without changing it ([section 7](#7-test-strategy)).

**If any of the five shows a difference, the work stops** ([halt condition 1](#5-agent-implementation-rules)).
A difference is not repaired by a change of an expectation.

### D-9 · The offline arms of the trial

The rule, the arms and the pass rule are the [plan's](implementation-plan.md#the-trial). This contract adds how
they are run.

| Arm | The local change | Committed? |
| --- | --- | --- |
| **S** | None: the head of this branch | Yes |
| **T** | The seven names are taken out of the arm "always a string or a number". `path`, `url` and the function `date` stay | No |
| **N** | The lookup, `twigMarkupFunctions`, the arm of the ten names and the arm of the eighteen names answer nothing. `raw`, `e` and `escape` stay: they are the language of Twig | No |

- **Before the first run** the builder writes into the run log: the pass rule, and for the copy that requires the
  Encore bundle how many of its 2 credited fields are expected to be lost in arm T. The lead names the second
  Symfony application, and its expectation is written down before it is scanned.
- **The samples:** vuln-symfony as it is, a copy whose `composer.json` requires the Encore bundle, and the second
  application. The lead gives their places. No sample is copied into the repository.
- **What is counted** for each arm and sample: escaped Twig fields that are `encoded` and that are `unknown`, raw
  fields, records, records with an entry, and the misses by reason, one printed line for each miss.
- **How.** The two commands of [D-10](#d-10--the-comparison-of-records). The base is run first, then each arm
  against it. They need no model. `TestCompareApplications` is not used: it hashes the whole record, so a record
  that rightly gains an entry would count as gone, and it prints no protection and no context (*code*,
  `recordDigest` in `scan/cli/compare_applications_test.go`).
- **The count for decision 7** is every record whose protection, context or gaps differ between arm S and arm
  T, one by one, for each sample and for the generated pages, in the classes of the table below. The owner
  decides with all of them, not only with the first. It is a handoff to
  [05](05-twig-names-leave-the-reader.md).

| Class | Arm S | Arm T |
| --- | --- | --- |
| **A · leaves `encoded`** | `encoded` in a known context | `unknown` in `unknown`, with the gap `twigUnplaced` |
| **B · context lost** | `unknown` in a known context such as `script` or `url` | `unknown` in `unknown`, with the gap `twigUnplaced` |
| **C · raw, context changed** | `raw` in the context of the page, such as `script` | `raw` in the context that the text before the field shows, such as `html_text` |
| **D · anything else** | | Any other difference. None is expected. One is a finding to explain before the count is given to the owner |

- **What is known already.** The review of this contract ran arm T on the 800 pages of the generator of
  `TestTwigGeneratedPages`, with one call of `length`, `asset` or `csrf_token` put before each page and no lock
  file: of 2143 records, 228 left `encoded` (class A), 78 lost their context (class B), and 2 raw records
  changed their context (class C). So classes B and C are real, and a count of class A alone would understate
  what 05 withdraws. The builder repeats this run with the committed test of criterion 13 and states its own
  numbers.
- **The pages against the real Twig** (arm T: no credit at a wrong place, no changed raw record) need a
  `vendor/` folder with `twig/twig`. The comparison is a *new* script under `tools/factcheck/`, beside the
  script of 01. It takes the path of that folder and never installs a package. It prints the number of
  different pages. Two such folders are on this computer, with the two checked versions: the review of 01 found
  them, and the lead gives their places. One is scratch of another worktree and may be gone. If a folder is
  missing, [decision 20](implementation-plan.md#decisions-for-the-owner) allows the download as a fallback.
  Without a folder and without that decision this measurement is not made, and arm T is recorded as "not
  judged".
- **Time and memory:** one scan of vuln-symfony at the head, elapsed time and peak memory, beside the numbers
  taken before 01 if there are any. A signal to look, not a limit.
- **Every result** goes to `.zazz/evaluation/declared-facts-twig-results.md`, passed or failed, with the commit
  of each arm's base and the text of each local change.

### D-10 · The comparison of records

**Decision.** Two *new* tests that are skipped unless a folder is named. They are development tools without a
model, in the form of `TestCompareApplications` (*code*). 05 and 06b use them too.

**`TestCompareDeclaredFacts`, in `scan/cli`.** It scans every application of a folder through the pipeline and
writes one line for each record:

```text
<application> <record ID> <kind> <file>:<line> <protection> <context> <gaps> <digest without declared_facts> <entry IDs>
```

- `<gaps>` is the sorted list of the kinds of the record's gaps, with a short digest of their details.
- `<digest without declared_facts>` is the digest of the whole record after `DeclaredFacts` is cleared.
- `<entry IDs>` is printed and never compared.
- After the records of an application it writes the summary: the counts of misses by reason.
- With the file of an earlier run it matches the records by their ID and prints each record that differs, with
  its class A, B, C or D ([D-9](#d-9--the-offline-arms-of-the-trial)), and the number of each class.
- It **fails** on a record that is gone or new. With `ZAZZLES_FACTS_EQUAL=1` it also fails on any record whose
  digest without `declared_facts` differs. That is the mode of arm S.
- The variables: `ZAZZLES_FACTS_APPS`, `ZAZZLES_FACTS_OUT`, `ZAZZLES_FACTS_WITH`, `ZAZZLES_FACTS_EQUAL`.

If a record's ID turns out to depend on its protection or its context, the match is by kind, entry and the span
of the sink, and the builder records that.

**The comparison is tested itself.** `TestCompareDeclaredFactsLines`, which always runs, gives the comparing
function hand-made records: two that differ only in `declared_facts` are equal; one changed protection is found
and fails the equal mode; one example of each class gets its class; a gone record fails.

**`TestTwigFactMisses`, in `scan/internal/langphp`.** For one application folder
(`ZAZZLES_FACTS_APP`), it prints one line for each miss that the collector kept: the template, the line, the
namespace, the symbol and the reason. The list is state of the reader and is not saved, so it is printed from
inside the package.

**Why new tests and not a change of `TestCompareApplications`.** That test is existing, and its meaning, "any
changed record is a gone line", is right for a change that only adds records.

### Where this contract differs from the plan

| # | The plan says | This contract | Why |
| ---: | --- | --- | --- |
| 1 | `twig_expr.go` must not change | One line changes: the call of `callWrite` passes the evidence `at` | The saved reference needs the place of the call. `callWrite` has the node and no position, and a `twigNode` holds none. The only other way is a field on `twigScope` that `eval` sets, which also edits `twig_expr.go` |
| 2 | Removing the two lines "fails `TestArchitectureBaseline` for `symfony/coverage` and `symfony/twig`" | Only the line for the summary can fail in 04 | No fixture has a `composer.lock`, so no fixture record has an entry ([D-7](#d-7--the-two-lines-of-testarchitecturebaseline)) |
| 3 | 18 counted files | 24 | The list of [section 3](#3-scope), counted. Two of them are the comparison of [D-10](#d-10--the-comparison-of-records) |
| 4 | The measurement uses the comparison of saved applications | Two new tests, [D-10](#d-10--the-comparison-of-records) | `TestCompareApplications` counts a record that gains an entry as gone, and prints no protection, context or miss |
| 5 | The count for decision 7 is "the credits that are lost" | Every record whose protection, context or gaps differ, in four classes | A measured run showed records that lose their context without leaving `encoded`, and raw records whose context changes ([D-9](#d-9--the-offline-arms-of-the-trial)) |

### If a decision of the owner is a no

- **Decision 3 is a no:** the lookup has no version step. Criteria 3 and 4 and the row of D-1 on a range are
  revised before 04 starts: a range in `composer.json` then binds.
- **Decision 6 is a no:** 04 stops before it starts ([plan](implementation-plan.md#decisions-for-the-owner)).
- **Decision 2 or 5 is a no:** 04 is dropped. Its shared parts move to 08, as the
  [plan](implementation-plan.md#decisions-for-the-owner) states: the collector of misses, `factstest` with the
  conformance test of `langphp`, the two lines of decision 6, the paragraph of `analyzers.md`, and the link from
  `docs/scan/README.md`.
- **Decision 7 is a no** (do not wait for the count): 04 and 05 are one pull request, and the measurement is
  that of 05.

### The five questions

1. **Which pattern is this?** A template calls a name that no file of the project defines and that no import
   binds. What the call writes decides where the next field stands.
2. **Which rule finds it, and which three cases show that?** The reader proves that the project does not define
   the name, and asks the table. A row applies when the project's own lock file has the row's package at a
   checked version. Three cases: a filter of the template engine; a function of a bridge package that also rests
   on a second package; the same spelling declared by the project, which gets no question.
3. **Does it hold in every supported language?** The lookup, the proof and the saved fields are shared and name
   no language. Reading `composer.lock` and reading where a Twig name can be defined are language-specific
   reading, and they stay in `scan/internal/langphp`. Only this reader follows what a page writes through a call
   of a package today ([conditionals](#language-specific-conditionals-in-shared-code)).
4. **What is the simplest version, and what would be lost?** Keep the arm and add no lookup: the credit still
   rests on a spelling, and no record says what it rests on. The next simplest is this deliverable. Simpler
   inside it: a list by template in the report only. It loses the link from a row to its records.
5. **How does it fail, and does somebody see it?** A row that does not bind is counted in every run and printed
   by the trial. A wrong binding fails one of the three programs of the row. A changed status fails the baseline
   test or the comparison of [D-8](#d-8--the-proof-that-no-status-changes). A lock file that is not read is in
   the input record of the run.

### Language-specific conditionals in shared code

**This deliverable introduces none.** Its code is in `scan/internal/langphp`, in the test helper `factstest`, and
at the one place where the counts are summed, which treats every reader alike.

It is the first use of three conditionals that 01 justifies: the kind `writes` with `Output`, the namespaces
`template_function` and `template_filter`, and the proof `locked`
([plan, rows 1 to 3](implementation-plan.md#language-specific-conditionals-in-shared-code)). The generator in
`factstest` is for two namespaces that only Twig names use today. That is the same fact, and the same rationale
covers it: a second reader that follows template output adds its generator beside it.

If the builder finds that the summing place needs to know which reader counted, that is a new conditional: stop
([halt condition 6](#5-agent-implementation-rules)).

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-04-twig-lock-proof`, started from the tip of
  `scan-declared-facts-03-saved-fields` after its review passes ended. Push that branch only. Never merge, never
  force-push.
- **Start gates:** 01, 02 and 03 are reviewed. The owner said yes to decisions 1, 2, 3, 5, 6 and 12. Decision 3
  is needed because criteria 3 and 4 expect the reasons `no_version` and `outside_range`, which only the version
  step of the lookup gives. Decision 20 is needed only if a `vendor/` folder with the checked packages is
  missing. Before the
  branch starts, the lowest open draft still merges with `stage`.
- **If 01 changed the origin after 03 was reviewed,** the reader tests of 03 run again on the combined head
  first ([plan](implementation-plan.md#the-combined-check)).
- **May be adapted:** names of new functions, fields and files inside the scope, and how a test is laid out.
  **May not:** the invariants, decisions D-1 to D-8, the scope, the meaning of a test, the pass rule of the trial.
- The local changes of arms T and N are never committed. Each is undone before the next commit, and
  `git status` is shown clean in the run log.
- Every agent has an explicit model, with the model at the start of its description. A subagent is not Fable
  unless the lead of the initiative says so. The run log lists each agent with its model.
- Count with `go run ./tools/prsize -base <tip of the parent branch>` before the draft is opened and after each
  push.

**Halt, and tell the lead, when:**

1. A status, a context, a protection, a path or a gap of any record differs from the base.
2. An existing test fails, or an existing test, helper, fixture or expected output would have to change, beyond
   the two lines.
3. The golden file `architecture-baseline.json` would change.
4. The reference needs more than the two lists of `composer.lock` and `requires`, such as `config/bundles.php`.
5. A name of 01 or 03 that this contract uses is not there, or means something else.
6. Shared code would need a condition on a language or on a reader.
7. `twig_layout.go` or `twig_template.go` would have to change, or `twigWrite` would need a field.
8. A check or a measurement needs a package that is not on the computer, and decision 20 has no yes.
9. A third review pass finds one more form of the same problem. The answer is then to accept fewer forms.
10. The same test fails three times without a clear next step.

## 6. Acceptance criteria

"As before" means the result at the tip of `scan-declared-facts-03-saved-fields`. Read it there and write it into
the test. Every project is written inline in the test, as `twigPageReport` writes its projects (*code*,
`twig_emitted_html_test.go`): a name that starts with `/` is a file of the project. `q` is a request value.
"The lock file" lists `twig/twig` and `symfony/twig-bridge` at versions inside the ranges of their rows. The
tests are in `scan/internal/langphp` unless another place is named.

| # | Criterion | Verified by |
| ---: | --- | --- |
| 1 | With the lock file, the page `{{ items\|length }}<p>{{ q }}</p>`: the record of `q` is `encoded` in `html_text`, and has one entry with the ID of the row, the kind `writes`, the proof `locked`, the version without a leading `v`, and `locked` evidence in `composer.lock` at the line of the entry | `TestTwigFactInRecord`, case "bound" |
| 2 | The same project, and a class of the project declares a filter `length`: no entry, the record as before, and no miss counted | The same test, case "project filter" |
| 3 | The same project without `composer.lock`: no entry, `encoded` in `html_text` as before, and the reader's counts have one miss. The reason is `not_locked` when `composer.json` does not name the package, and `no_version` when it names it with a range | The same test, cases "no lock" and "range" |
| 4 | The lock file has `twig/twig` at a version outside the range: no entry, as before, one miss `outside_range` | The same test, case "outside" |
| 5 | Two Composer projects in one repository. Only the other one's lock file lists the package: no entry, one miss | The same test, case "other project" |
| 6 | A template that imports macros and calls a function with the name of a row: no entry, `unknown` as before, no miss counted | The same test, case "macros" |
| 7 | `{% autoescape false %}{{ items\|length }}{% endautoescape %}<p>{{ q }}</p>`: `q` is `unknown` as before and has no entry | The same test, case "autoescape off" |
| 8 | A page with `path`, `url` or the function `date` before a field: as before, and no entry names them | The same test, three cases |
| 9 | The cases 2 to 10 of [the design's table](../../../proposals/unread-code-facts-implementation.md#how-a-row-reaches-the-record-of-a-twig-field): a name, a loop, an include, two renders, a block of a parent, a name that is no row, a field before the call, two rows sorted by ID, a field without a place. And one more: the page of criterion 1 rendered with `renderBlock` gives no entry | `TestTwigFactByRender`, ten cases |
| 10 | `csrf_token` in a project whose lock file has `symfony/form` outside its range: no entry. Without `symfony/form`: the entry is there | `TestTwigFactInRecord`, two cases |
| 11 | The reader of the lock file: each row of the table of [D-1](#d-1--the-reader-of-composerlock), with two entries of one name once at the same version and once at different ones; a file over the limit, invalid JSON and a file that is no regular file give no lock entry; an entry in `packages-dev` counts; a range in `composer.json` gives no version | `TestComposerLock` |
| 12 | For every row that the reader binds, the `twigWrite` that the fact gives equals the one that the arm gives for the same node and arguments. The test also asserts that the call with the lock file put the row into the render, and that the call without it put none and counted a miss. Without that, the test would pass when the lookup never binds | `TestTwigFactEqualsArm` |
| 13 | Generated pages with calls of the seven names give equal records with and without the lock file, once `declared_facts` is cleared. The test states and asserts the number of different pages, and that at least a quarter of the pages have a record with an entry | `TestTwigFactsChangeNoRecord` |
| 14 | The three programs of each row of the group `php` give the expectations of [D-6](#d-6--the-conformance-programs). The number of different projects is three times the number of rows: 21 | `TestDeclaredFactsConformance` |
| 15 | A scan of a project with misses has `declared_fact_table` with the version, the digest, the number of rows and the counts by reason. A scan of a project whose only Twig call is `{{ mystery() }}`, a name without a row, has the summary and no `misses`. A scan of a project without a Twig function or filter has no summary. A scan of a PHP project together with a JavaScript project keeps the summary | `TestDeclaredFactTableSummary` (*new*) in `scan/internal/pipeline` |
| 16 | `TestArchitectureBaseline` passes. `git diff` shows no change of `scan/cli/testdata/architecture-baseline.json`. No request digest and no signature digest differs | `go test ./scan/cli -run TestArchitectureBaseline -count=1` |
| 17 | Every existing test passes. The only edit of an existing test file is the two lines | `go test ./scan/... ./agent/... -count=1`, and `git diff --stat <base> -- '*_test.go' '*/testdata/*'` |
| 18 | Each mutation check of [section 7](#7-test-strategy) fails its named test for the stated reason | The list in the pull request |
| 19 | On the three samples, arm S against the base: no record is gone or new, and every record is equal once `declared_facts` is cleared. The run is shown to have records with an entry, so the bound path was compared. The misses are printed, one line each | `TestCompareDeclaredFacts` with `ZAZZLES_FACTS_EQUAL=1`, `TestTwigFactMisses`, and the results page |
| 20 | Arms T and N are run and recorded with the counts of [D-9](#d-9--the-offline-arms-of-the-trial). The list for decision 7 names each record that differs between arm S and arm T, on each sample and on the generated pages, with its class A, B, C or D and the number of each class | `TestCompareDeclaredFacts`, and the results page |
| 20a | The comparing function finds one changed protection, ignores `declared_facts`, and gives each class its name | `TestCompareDeclaredFactsLines` |
| 21 | A saved report of criterion 1 validates against the JSON schema that 03 extended | The schema test of 03, or `scan/cli` with that report |
| 22 | The Twig page of the user guide says which names are rows, that a record names the row, and what the field does not say. It does not say that a project without a lock file loses a credit. `docs/scan/README.md` links the generated page | `go run ./tools/mdlint -all docs/scan`, `go test ./tools/docguard`, and reading |

## 7. Test strategy

**New tests, all in `scan/internal/langphp` unless named.**

- `TestComposerLock`: one table. It tests the reader alone, with files in a temporary directory.
- `TestTwigFactInRecord`: one table of inline projects. Each case names the files, the page, the expected
  protection and context, the expected entry IDs, and the expected counts of misses by reason.
- `TestTwigFactByRender`: the nine cases of the design and the case of `renderBlock`. In cases 2 to 6 the
  result of `q` is that of the base.
- `TestTwigFactEqualsArm`: for each row of `analysispacks.DeclaredFacts()` in the two Twig namespaces, it calls
  `callWrite` in a scope with the lock file and in one without, and compares the two values with `==`.
- `TestTwigFactsChangeNoRecord`: it takes the pages of `generateTwigPage` (*code*, `twig_generated_test.go`),
  and adds to each page one call of one of the seven names before the text and one after, chosen by the random
  source. It does not change `generateTwigPage`, `generatedTwigUses` or any piece: those belong to an existing
  test. It hashes each page and asserts the number of different ones.
- `TestDeclaredFactsConformance`, with `factstest`.
- `TestDeclaredFactTableSummary` in `scan/internal/pipeline`: four inline projects, through the whole pipeline.

**Existing coverage reused.** `TestTwigMarkupFunctions`, `TestTwigGeneratedPages`, `TestTwigFieldAlone`,
`TestTwigOutput`, `TestSymfonyCoverageTwig` and `TestArchitectureBaseline` run unchanged and prove the arm path.
The lookup itself is proven by 01, and the saved readers by 03: they are not tested again here.

**Mutation checks.** Take each condition out once, see the named test fail for that reason, put it back. Keep
the suite unchanged during the check. Record the list in the pull request.

| Condition | Where | The test that fails |
| --- | --- | --- |
| The lookup is asked | `callWrite` | Criterion 1: the entry is missing |
| The reader's arm answers when the lookup gives nothing | `callWrite` | Criterion 3: `q` is `unknown` without a lock file. This is arm T |
| A definition of the project wins | The origin function | Criterion 2, and "Project" of criterion 14 |
| A function in a template with macros gives no proof | The origin function | Criterion 6: a miss is counted |
| The lock file is that of the owning project | The function of D-1 | Criterion 5 |
| A range in `composer.json` is no version | The function of D-1 | Criterion 3, case "range": the entry appears |
| The rows of a render reach only a record whose field has a place | `settle` | Criterion 9, the case without a place |
| Each row once, the first call wins | `callWrite`, `settle` | Criterion 9, two renders |
| `no_row` is not counted | The collector | Criterion 15, the project with `{{ mystery() }}`: `misses` has `no_row` |
| Every row of the group is taken, with no filter on the namespace | `TestDeclaredFactsConformance` | With a row of another namespace added to the rows by a local change, the test fails with "build the binding first". With the filter put in, it passes: that is the mutation |
| The comparison clears only `declared_facts` | `TestCompareDeclaredFacts` | `TestCompareDeclaredFactsLines`, the case of one changed protection |
| The summary is cleared before the report digest | `architecture_baseline_test.go`, line 1 | Criterion 16. Line 2 cannot fail here ([D-7](#d-7--the-two-lines-of-testarchitecturebaseline)) |

The condition "the reader keeps the place after `WritesText` only with the `html` strategy" is existing code in
`twigLayout.output` and is not changed. Criterion 7 covers it.

**Commands.**

```bash
go test ./scan/internal/langphp -run 'TestComposerLock|TestTwigFact|TestDeclaredFactsConformance' -count=1
go test ./scan/internal/analysispacks/... -count=1
go test ./scan/cli -run TestArchitectureBaseline -count=1
go test ./scan/... ./agent/... -count=1
go vet ./scan/... && gofmt -l scan tools
go run ./tools/mdlint -all docs/scan .zazz/standards .zazz/architecture .zazz/evaluation .zazz/specifications/initiatives/scan-declared-facts
go test ./tools/docguard
ZAZZLES_FACTS_APPS=<folder> ZAZZLES_FACTS_OUT=<file> ZAZZLES_FACTS_WITH=<file of the base> ZAZZLES_FACTS_EQUAL=1 \
  go test ./scan/cli -run TestCompareDeclaredFacts -count=1 -v
ZAZZLES_FACTS_APP=<one application> go test ./scan/internal/langphp -run TestTwigFactMisses -count=1 -v
```

## 8. Execution sequence

1. **The base.** Run `go test ./scan/... ./agent/... -count=1` at the base and keep the result. Write the two tests of
   [D-10](#d-10--the-comparison-of-records) first, run `TestCompareDeclaredFacts` on the three samples at the
   base and keep the files. Write the expectations of
   [D-9](#d-9--the-offline-arms-of-the-trial) into the run log.
2. **The first failing test:** `TestTwigFactInRecord`, case "bound". Then `TestComposerLock`.
3. **The lock file** ([D-1](#d-1--the-reader-of-composerlock)), until `TestComposerLock` passes.
4. **The origin function and the lookup** ([D-2](#d-2--the-one-function-that-fills-the-reference),
   [D-3](#d-3--callwrite-asks-the-table-first)). Run the whole suite: nothing may differ yet but the new tests.
5. **The rows in the records** ([D-4](#d-4--the-rows-of-a-render-reach-its-records)), then the two lines of
   [D-7](#d-7--the-two-lines-of-testarchitecturebaseline) as a commit of their own.
6. **The collector** ([D-5](#d-5--the-collector-of-misses)) and the test of the summary.
7. **`factstest` and the conformance test** ([D-6](#d-6--the-conformance-programs)).
8. **The proof** ([D-8](#d-8--the-proof-that-no-status-changes)): criteria 12, 13, 16, 17 and 19.
9. **The mutation checks.**
10. **The arms T and N** ([D-9](#d-9--the-offline-arms-of-the-trial)). Undo each local change.
11. **The documents:** the Twig page, the link, the paragraph of `analyzers.md`, the name in `index.yaml`, the
    design in `.zazz/architecture/` with the measured result, the results page, the two indexes.
12. **The issue** for the limit of [D-2](#d-2--the-one-function-that-fills-the-reference), with a small example
    that was checked with the scanner.
13. **The draft pull request** to `scan-declared-facts-03-saved-fields`, with the alert as its first line, the
    invariants, the evidence of each criterion, the mutation list, the count of `tools/prsize` beside the
    estimate, and the number of rows for each kind and group.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] The start gates of section 5 hold, and the answers are in the run log.
- [ ] Criteria 1 to 22 and 20a hold, each with its evidence in the pull request.
- [ ] The five pieces of evidence of D-8 are in the pull request, each with its command and result.
- [ ] Every mutation check was made and is listed.
- [ ] `go test ./scan/... ./agent/... -count=1`, `go vet` and `gofmt -l` are clean. Markdown lint and the
      documentation guard pass.
- [ ] The diff has the files of section 3 only. `git status` shows no rest of arm T or N.
- [ ] The results page has every arm, and the list for decision 7.
- [ ] The issue for the stated limit is filed and linked.
- [ ] The pull request is a draft. Its first line is the test change alert. Both indexes name the state.
- [ ] A reviewer that did not write the code finished its passes, and no finding is open.

## 10. Open questions

None of these stops the build. The contract has an answer for each.

**OQ-1, for the owner: the decisions that block 04.** Decisions 1, 2, 3, 5, 6 and 12 of the
[plan](implementation-plan.md#decisions-for-the-owner), and decision 20 as a fallback. *Recommendation:* yes to
each, as the plan assumes.

**OQ-2, for the lead: the second Symfony application** for the measurement, and where the samples and the two
`vendor/` folders are on the computer.

**OQ-3, for the owner: classes B and C in the count for decision 7.** The count now shows records that lose
their context while they stay `unknown`, and raw records whose context changes
([D-9](#d-9--the-offline-arms-of-the-trial)). They are no lost credits, and they are a loss of what the record
says. *Recommendation:* decide 7 with all classes on the table, as this contract reports them.

**Settled by the plan:** both lines of D-7 land in 04, and "asked the table" means any call of the lookup.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "04", appended and never rewritten: the standards
checked, the answers to section 10, the base results, the expectations written before the trial, each phase with
its commit, the mutation checks, the local changes of the arms and their removal, deviations, the reviewer's
reports, each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 04 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Branch: scan-declared-facts-04-twig-lock-proof, started from the tip of
scan-declared-facts-03-saved-fields. Verify the path, the branch and git status first.

Contract: .zazz/specifications/initiatives/scan-declared-facts/04-twig-lock-proof.md. Read it end to end, then
section "04" of .zazz/ephemeral/scan-declared-facts-run-log.md, then what its section 1 names.
.zazz/standards/design-principles.md is required reading: its four principles and five questions bind this work.
You have not read the proposal. The contract links the sections that you need.

The one thing that must hold: no status, context, protection, path or gap of any record changes. The only new
content of a saved report is declared_facts and declared_fact_table.

1. Stop if a start gate of section 5 does not hold. Log the owner's answers.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first.
4. The reader names no package and no row. It hands in the namespace, the symbol and the proof.
5. Do not change twig_layout.go or twig_template.go. Give twigWrite no field. Change twig_expr.go in one line.
6. Change no existing test, helper, fixture or expected output, apart from the two lines in
   scan/cli/architecture_baseline_test.go. Add no directory under a testdata tree.
7. Never commit the local changes of arms T and N. Make no paid request and no download.
8. Halt on any condition of section 5, and tell the lead of the initiative.
9. Any agent that you start gets an explicit model, and its description starts with the model in brackets,
   such as "[sonnet] fixture writer". Do not use Fable for an agent unless the lead of the initiative says so.
   List every agent with its model in the run log and in your report.
10. Run the mutation checks of section 7 and the checks of section 9.
11. Open a draft pull request to scan-declared-facts-03-saved-fields. Its first line is the test change alert.
    Do not merge. The review is done by another agent (model: Fable), in at least two passes.
```

## 13. Implementation and review change log

No changes recorded.
