# Declared facts 06 — The two Encore rows

**Worktree / branches:** `scan-app-iteration` · `scan-declared-facts-06a-encore-test-lock`, then
`scan-declared-facts-06b-encore-rows`
**Initiative:** [Declared facts](index.md), deliverable 06 of the
[implementation plan](implementation-plan.md#06--the-two-encore-rows)
**Milestone:** none assigned
**Deliverable:** 06a gives two existing tests a `composer.lock`. 06b makes the two Encore names checked rows with
`WritesBalancedMarkup`, removes `twigMarkupFunctions`, and lists the records that leave Protected
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** two layers of a [stacked review lane](implementation-plan.md#pull-requests): two branches,
two draft pull requests ([slices](#the-slices))
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branches only
**Start gate:** the owner's yes to [decisions 3, 8 and 9](implementation-plan.md#decisions-for-the-owner), and to
decision 25 for 06b
**Drafted:** 2026-12-28 (model: Fable). **Deferred** on 2026-12-28: see [the status](#status-deferred)
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, sections "06a" and "06b" · **Tracking:** the run log only
**Implementation:** one lead (Opus). **Reviewer:** Opus, as the
[plan](implementation-plan.md#specifications-to-write) gives it

[Status: deferred](#status-deferred) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope): [slices](#the-slices) · [06a](#files-of-06a) · [06b](#files-of-06b) ·
[4 Decisions](#4-decisions): [the check first](#d-1--the-check-comes-first) ·
[the lock file of the tests](#d-2--06a-the-lock-file-of-two-existing-tests) · [the rows](#d-3--06b-the-two-rows) ·
[the reader](#d-4--06b-the-reader) · [the loss](#d-5--06b-the-credit-that-is-withdrawn) ·
[the sample](#d-6--the-sample-as-a-target) · [differences](#where-this-contract-differs-from-the-plan) ·
[five questions](#the-five-questions) · [conditionals](#language-specific-conditionals-in-shared-code) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout, on `stage` at `fb85dfe7b`. *New*: a name that this
contract proposes. *From 01*, *from 04*, *from 05*: built by that deliverable, not there at `fb85dfe7b`.
*Expected*: not measured. *Not verified*: said from the design or from memory, and the check decides.

## Status: deferred

**Deferred by the owner's decision of 2026-12-28.** Nothing of this contract is built now, neither 06a nor 06b
([the core](implementation-plan.md#the-core-to-build-now), [deferred](implementation-plan.md#deferred)).

**Why.** Like 05, 06b only withdraws credits, and the Twig rows have no measured gain on the samples. Its check
also needs a download.

**The measurement that reopens it.** 04 is built. With
[#864](https://github.com/zazzcode/zazzles/issues/864), 04 and 06 are what its gain needs.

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
- **In this contract:** `WritesBalancedMarkup` is the second value of a kind that 01 no longer builds, and the
  field `Checked` of an `Also` entry is deferred with `Also`.

## 0. Capability

### Why we need this

`twigMarkupFunctions` in `scan/internal/langphp/twig_write.go` holds two names of
`symfony/webpack-encore-bundle`: `encore_entry_link_tags` and `encore_entry_script_tags` (*code*). `callWrite`
credits them when `composer.json` of the project requires the bundle, at any version, with a range (*code*:
`t.flow.symfony.requires[f.composer] != nil`). Nobody recorded a check against the bundle. After 05 they are the
only names of a package in the Twig reader that credit without a locked version and without a check, apart from
`path`, `url` and the function `date`, which the list of known exceptions names.

### What changes

For a base template with `{{ encore_entry_script_tags('app') }}` in its head and `<p>{{ q }}</p>` in its body:

| The project | Before 06b | After 06b |
| --- | --- | --- |
| Requires the bundle and locks it at a checked version | `q` is `encoded` in `html_text` | The same, and the record names the row |
| Requires the bundle with a range, no lock entry | `q` is `encoded` in `html_text` | `q` is `unknown`. The run counts the miss `no_version` |
| Does not name the bundle | `q` is `unknown` | The same |

**06b takes credits away, and says so.** The owner accepts that loss with decision 8. 06b lists every such
record. 06a changes no result at all: it only gives two tests a lock file, so that their six crediting cases
still describe a project that deserves the credit.

## 1. Required reading

- `AGENTS.md`, [design principles](../../../standards/design-principles.md) (required: its four principles and
  five questions bind this work) and [agent execution](../../../standards/agent-execution.md).
- The plan: [S1](implementation-plan.md#s1--the-types), [S3](implementation-plan.md#s3--the-safety-rule),
  [S8](implementation-plan.md#s8--no-table-moves-as-a-whole), [S9](implementation-plan.md#s9--the-standards-wording),
  [S10](implementation-plan.md#s10--the-evidence-of-a-row), [S11](implementation-plan.md#s11--existing-tests),
  [deliverable 06](implementation-plan.md#06--the-two-encore-rows) and
  [what is measured](implementation-plan.md#what-is-measured-before-and-after).
- The design: [`writes`](../../../proposals/unread-code-facts-implementation.md#writes),
  [slice 3](../../../proposals/unread-code-facts-implementation.md#slice-3-the-two-encore-rows),
  [the sample as a target](../../../proposals/unread-code-facts-implementation.md#the-sample-vuln-symfony-as-a-target),
  [checklist: add a library](../../../proposals/unread-code-facts-implementation.md#checklist-add-a-library),
  [moving a name](../../../proposals/unread-code-facts-implementation.md#moving-a-name-out-of-a-reader) and the
  last example of [do and do not](../../../proposals/unread-code-facts-implementation.md#do-and-do-not).
- Contracts `01-table-and-lookup.md` and [04](04-twig-lock-proof.md) as merged, and
  [05](05-twig-names-leave-the-reader.md) if it is below this branch.
- Standards: [testing](../../../standards/testing.md#protect-existing-tests-during-a-repair),
  [PR process](../../../standards/pr-process.md#test-change-alert),
  [PR slices](../../../standards/pr-slices.md#declare-generated-output-and-exceptions),
  [general detection](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
  [analyzers](../../../standards/analyzers.md), the standard `declared-facts.md` (*from 02*), and what
  [the index](../../../standards/index.yaml) matches for the final file list.
- Code: `scan/internal/langphp/twig_write.go`, `twig_layout.go` (`output`, the case for `elements`),
  `twig_known_test.go` (`twigEncoreComposer`, `TestTwigMarkupFunctions`), `twig_generated_test.go`
  (`generatedTwigUses`, `TestTwigGeneratedPages`).

## 2. Invariants

Restate these in the pull request bodies.

1. **06a changes no product code and no expectation.** Its diff is test files only. Every case of both tests
   passes with the expectation that it has today, and `twigMarkupFunctions` is unchanged.
2. **06b edits no test that existed before this initiative.** The two tests that 06a changed pass in 06b
   without one more edit. Of the tests of this initiative, 06b edits one thing: the number in the table of
   `TestDeclaredFactsCount`, which [decision 25](implementation-plan.md#decisions-for-the-owner) approves once.
   `TestDeclaredFactsConformance` computes its number from the rows (*from 04*) and is not edited.
3. **No record is lost, and none moves toward Protected.** A raw record keeps the protection `raw`. Its context
   can change.
4. **A record changes in 06b only for a project that names the bundle and does not lock it at a checked
   version.** Every record whose protection, context or gaps differ is listed, in its class.
5. **A row is what its check allows.** No version is in a range that the check did not cover at both ends. A row
   that the check refuses is not written.
6. **The reader names no package after 06b.** `twigMarkupFunctions` and its line in `callWrite` are gone, and
   nothing stands in for them.

## 3. Scope

### The slices

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| 06a | `scan-declared-facts-06a-encore-test-lock` | The top of the stack then: the branch of 04, or of 05 if 05 is reviewed | 3 | Decisions 3, 8 and 9. The check of [D-1](#d-1--the-check-comes-first) has named a checked version | Both tests pass with the lock file, with `twigMarkupFunctions` unchanged and no expectation edited |
| 06b | `scan-declared-facts-06b-encore-rows` | `scan-declared-facts-06a-encore-test-lock` | 13 | 06a reviewed. The check passed for both rows. Decision 25 | The six crediting cases of `TestTwigMarkupFunctions` keep their credit. A project that requires without a lock entry loses it, record by record |

`stage` after 06a alone: two tests have a lock file, and nothing else differs. `stage` after 06b: see
[what changes](#what-changes). 06b can be reverted alone: the table of the reader comes back, and the lock file
in the tests does no harm.

### Files of 06a

| Path | New / modified | Reason |
| --- | --- | --- |
| `scan/internal/langphp/twig_known_test.go` | Modified. **An existing test** | A *new* constant with the text of a `composer.lock`. `TestTwigMarkupFunctions` adds it as `/composer.lock` to the files of every case that passes `twigEncoreComposer` |
| `scan/internal/langphp/twig_generated_test.go` | Modified. **An existing test** | `generatedTwigUses` adds the same entry to its files |
| `index.md` of this directory, with the root index | Modified | The state |

### Files of 06b

| Path | New / modified | Reason |
| --- | --- | --- |
| `scan/internal/analysispacks/declared_facts.go` (*from 01*) | Modified | `WritesBalancedMarkup`, its saved word, its validation, its sentence on the generated page |
| `scan/internal/analysispacks/declared_facts_php_symfony.go` (*from 01*) | Modified | Two rows |
| `scan/internal/analysispacks/declared_facts_test.go` (*from 01*) | Modified | The count of `TestDeclaredFactsCount`: two more rows of `writes` in the group `php`. An edit of a test of this initiative, approved by decision 25 |
| `scan/internal/analysispacks/testdata/declared-facts.json` | Regenerated | A fixture. The export |
| `docs/scan/declared-facts.md` | Regenerated | Declared as generated output in the pull request body, with its command and `TestDeclaredFactsDocCurrent` |
| `tools/factcheck/` | Modified or new file | The check of a row with `WritesBalancedMarkup` |
| `scan/internal/langphp/twig_write.go` | Modified | `twigMarkupFunctions` and its line in `callWrite` are removed |
| `scan/internal/langphp/twig_facts.go` (*from 04*) | Modified | The second value of `writes` becomes `twigWrite{elements: true}` |
| `scan/internal/langphp/twig_facts_test.go` (*from 04*) | Modified, new cases only | [Section 7](#7-test-strategy) |
| `docs/scan/detection-capabilities/twig.md` | Modified | The Encore names are rows and need a locked version |
| The list of known exceptions (*from 02*) | Modified | The entry of `twigMarkupFunctions` is removed |
| `.zazz/architecture/`, the page that 04 wrote, and `.zazz/evaluation/declared-facts-twig-results.md` (*from 04*) | Modified | The design with the measured result, the check, the list of records |
| `index.md` of this directory and `.zazz/specifications/index.md` | Modified | The state |

No exception to the size rule is planned.

**Out of scope.** `importmap`, the `form_…` functions, `path` and `url`: each needs a check that nobody made
([other unread output](../../../proposals/unread-code-facts-implementation.md#the-sample-vuln-symfony-as-a-target)).
[#864](https://github.com/zazzcode/zazzles/issues/864) and the row for `Twig\Markup`. `config/bundles.php`. A
change of `twigLayout.output`. A gap of its own for an Encore miss ([D-5](#d-5--06b-the-credit-that-is-withdrawn)).
Any fixture directory. Arm M of the trial.

## 4. Decisions

### D-1 · The check comes first

**Decision.** Before any file changes, the builder checks the two names against the source of
`symfony/webpack-encore-bundle`, at two versions that become the two ends of the range. The result goes into
the run log and the results page. Only then 06a is written, with a version inside that range.

- **The source is a download.** It is not on the computer where the plan was written. The owner allows it with
  decision 9. Nothing is installed into the repository, and the scripts never install a package.
- **What the check must show** for each name, at both versions:

| Question | A row needs |
| --- | --- |
| How is the function registered? | The registration is safe for `html`, so the engine writes the result as it is |
| What does it return? | Always zero or more complete elements, and nothing between or after them |
| Can a value of the project reach the text between the tags? | No: the content of each attribute is escaped, and no text of the project stands outside an attribute |
| Can configuration or a listener of the project change the output so that it is no longer complete elements? | No. *Not verified:* the bundle lets a project add attributes to the tags by configuration and by an event. The check must read that path. If a project can write anything but an escaped attribute there, the row is refused |
| Does the result rest on the code of a second package? | If yes, that package is in `Also` with its checked range |

- **How.** By reading the tagged source at both versions (`CheckSource`). A run against the real engine, with the
  property "the HTML parser is in the same state after the output", is made too if it needs no further download.
  The row records which of the two was done.
- **The range is what the check allows.** Where two versions were checked and the fact holds at both, the range
  is those two ends. Where it holds at one, the range is that one version.
- **If the check refuses a row,** that name stays in the reader as `path` and `url` did, and 06 stops for the
  owner: the outcome is then that of a no to decision 8 for that name.

**Why first.** The lock file of 06a needs a version. If 06a picked one before the check, a range that leaves it
out would force a second edit of the same two existing tests.

### D-2 · 06a: the lock file of two existing tests

**Decision.** One *new* constant in `twig_known_test.go`, beside `twigEncoreComposer` (*code*), holds a
`composer.lock` with one entry in `packages`: `symfony/webpack-encore-bundle` at the lower checked version.

| Test | The edit | What must stay |
| --- | --- | --- |
| `TestTwigMarkupFunctions` | Where the loop adds `/composer.json` for a case with `twigEncoreComposer`, it also adds `/composer.lock` | All 29 cases with the expectation `credited` that each has today. The six that expect a credit: "in text", "without autoescaping", "escaped", "other function of the project", "filter of the project with the name", "filter class derived from the one of Twig". The case "without the package" gets no lock file |
| `TestTwigGeneratedPages` | `generatedTwigUses` adds `/composer.lock` to its files | No failing page, and at least 200 credited outputs, as the test asserts today |

**The pull request body starts with** "🚨 Existing tests changed — additional review required". Below it: the two
tests, that only an input file is added and no expectation is edited, why (the six cases must describe a
project that keeps its credit after 06b), the evidence (both tests pass before and after, and the number of
credited outputs of `TestTwigGeneratedPages` before and after is equal), the risk (none for results: the reader
does not use the entry yet), and the link to decision 8.

**Why a draft of its own.** [Protect existing tests](../../../standards/testing.md#protect-existing-tests-during-a-repair):
a fixture that gets a lock file "so that the old expectation still holds" is exactly the edit that must not hide
inside a change of behavior. Alone, with the table of the reader still in place, it shows that the lock file
changes nothing.

### D-3 · 06b: the two rows

**Decision.** `WritesOutput` gets its second value `WritesBalancedMarkup` (*new*; the design's
[types](../../../proposals/unread-code-facts-implementation.md#the-types)), and the file of the Symfony family
gets two rows.

| Field | Value |
| --- | --- |
| Ecosystem, package | `composer`, `symfony/webpack-encore-bundle` |
| Namespace, symbols | `template_function`; `encore_entry_link_tags` and `encore_entry_script_tags` |
| Kind, output | `writes`, `WritesBalancedMarkup` |
| Versions, source, check | From [D-1](#d-1--the-check-comes-first) |
| `Also` | What the check finds, or nothing. An entry has its package, its checked range, and its checked versions in the field `Checked` (*from 01*), which the validity rule of 01 holds against the range as it does for the row's own check |
| Limit | One sentence: what the fact does not say, such as "the place is kept only in HTML text" |

- **Each name is classified again** ([S8](implementation-plan.md#s8--no-table-moves-as-a-whole)). What the table
  of the reader means today: "the result is any number of complete elements, or none" (*code*, the field
  `elements` of `twigWrite`). That is the meaning of `WritesBalancedMarkup`. The check decides whether it is true.
- **The validation** refuses a value of `Output` outside the two constants, as for the first value.
- **`TestDeclaredFactsCount`** changes its number for `writes` in the group `php`. The design made this table to
  be changed by a pull request that adds a row, and decision 25 approves that edit once, without the test change
  alert. The pull request body states the counts. If decision 25 is a no, the pull request of 06b carries the
  alert for that one line.
- **The page and the export** are written by the tests of 01 under `-update`.

### D-4 · 06b: the reader

**Decision.** Two edits, in two commits, so that each can be judged alone.

1. **The fact gets its value.** The method of 04 that turns a fact into a `twigWrite` gets the case
   `WritesBalancedMarkup`: `twigWrite{elements: true}`. That is the value of the table today (*code*). With the
   table still in place, the whole suite passes, and in the tests of 06a the records now name the row.
2. **The table goes.** `twigMarkupFunctions`, its comment and its line in `callWrite` are removed. The whole
   suite passes again, without an edit of a test.

Where the place is kept is not decided here. `twigLayout.output` keeps it for `elements` only in plain text and
with the strategy `html` or `off` (*code*), and that code does not change.

**Why the reader needs nothing else.** The origin function of 04 already refuses a function when the template
imports macros and when the project declares the name. Those are the conditions of the table's line today.

### D-5 · 06b: the credit that is withdrawn

**Decision.** A project whose `composer.json` requires the bundle, and whose lock file does not have it inside
the checked range, gets no fact for the two names. The output is not read, and the place after it is lost.

| The project's files | Reason of the miss |
| --- | --- |
| `composer.json` requires the bundle with a range, no lock entry | `no_version` |
| The lock file has it outside the checked range | `outside_range` |
| Neither file names it | `not_locked`. This project had no credit before either |

- **What the record shows.** The miss is counted in every run (*from 04*). If 05 is below this branch, the gap
  of 05 names the function, the reason and the bundle with its checked range, from the miss detail of the
  lookup (*from 01*), by its own rule and without a change here. That rule gives the gap
  only where the engine escapes with the `html` strategy. So an Encore call inside `{% autoescape false %}` that
  misses is counted and gets no gap. 06b adds no rule of its own for that case. If 05 is not below this
  branch, the record is `unknown` with the gap of today, and the reason is in the count only.
- **The list.** The pull request and the results page name every record whose protection, context or gaps
  differ from the base, on every fixture, on the generated pages of `TestTwigGeneratedPages` read without the
  lock file of 06a, and on the samples of [D-6](#d-6--the-sample-as-a-target): the template and the line, the
  protection and the context before and after, the reason, and the class. The tool is
  `TestCompareDeclaredFacts` (*from 04*), which matches records by their ID and clears `declared_facts`.

| Class | At the base | After 06b |
| --- | --- | --- |
| **A · leaves `encoded`** | `encoded` in a known context | `unknown` in `unknown` |
| **B · context lost** | `unknown` in a known context | `unknown` in `unknown` |
| **C · raw, context changed** | `raw` in the context of the page | `raw` in the context that the text before the field shows |
| **D · anything else** | | None is expected. One stops the work |

- **Why three classes.** Removing a place withdraws more than credits. A run for the seven names of 05 showed
  all three classes on generated pages ([05, D-5](05-twig-names-leave-the-reader.md#d-5--the-records-that-leave-protected)).
  06b removes places in the same way. That was read and not run for the Encore names.
- *Expected:* on the fixtures none, because no fixture names the bundle (*code*: searched). On the copy that
  requires the bundle without a lock entry: both of its 2 credited fields in class A, and the numbers of classes
  B and C as the run gives them.
- **The owner sees the list before the merge,** with every class.

### D-6 · The sample as a target

The lead gives the places of the samples. No sample is copied into the repository. All of it is offline, with
`TestCompareDeclaredFacts` (*from 04*).

| Sample | Counted, before and after 06b | Expected |
| --- | --- | --- |
| vuln-symfony as it is | Escaped fields `encoded` and `unknown`, raw fields, records, records with an entry | 0 of 15, 3 and 22. No difference |
| A copy that requires the Encore bundle, without a lock entry | The same, and each record that differs, in its class | 2 of 15 before, 0 of 15 after |
| A copy that requires the bundle and has a lock entry at a checked version | The same, and for each escaped field without a credit the reason | 2 of 15 before and after. The 2 records name the row |

The reasons for the 13 other fields are those of the
[design](../../../proposals/unread-code-facts-implementation.md#the-sample-vuln-symfony-as-a-target): the builder
states for each field which of them holds, from the saved gaps. The lock entry of the third copy is written by
hand. Running Composer would be a download.

### Where this contract differs from the plan

| # | The plan says | This contract | Why |
| ---: | --- | --- | --- |
| 1 | "The records that leave Protected" | Three classes of records that change ([D-5](#d-5--06b-the-credit-that-is-withdrawn)) | A removed place also costs a context, and can change the context of a raw record |
| 2 | 12 counted files for 06b | 13, plus the generated page and the export | The list of section 3, counted |
| 3 | After 06b a project without a locked version loses the credit "and the gap says why" (the table of today and after) | The reason is on the record only if 05 is below, and only with the `html` strategy | 06 does not need 05, and the gap is 05's |

### If a decision of the owner is a no

- **Decision 8 or 9 is a no:** 06 is dropped. The two names stay in `twigMarkupFunctions` for good, bound by a
  requirement in `composer.json`, as a known exception ([plan](implementation-plan.md#decisions-for-the-owner)).

### The five questions

1. **Which pattern is this?** A template calls a function of a package that writes finished markup. Where the
   next field stands depends on whether that markup is complete.
2. **Which rule finds it, and which three cases show that?** The same lookup as for every Twig name: the reader
   proves that the project does not define the name, and a row applies when the project locks the row's package
   at a checked version. The row says "complete elements", and the layout keeps the place only in plain text.
   Three cases: the call in the head of a base template, with a lock entry; the same call in an attribute, where
   the place is lost; the same project with a range and no lock entry, which gets no fact.
3. **Does it hold in every supported language?** The value `WritesBalancedMarkup` names no language. Only the
   PHP reader can use it today ([conditionals](#language-specific-conditionals-in-shared-code)). The reader
   change is one case in `scan/internal/langphp`.
4. **What is the simplest version, and what would be lost?** Leave the two names in the reader. It costs
   nothing, and it keeps a credit that rests on a range and on a reading that nobody recorded. The next simplest
   is this one. No Encore names at all would lose every field after the call: 15 of 15 on the sample.
5. **How does it fail, and does somebody see it?** A wrong row is refused by its check before it is written. A
   project that loses a credit has the miss in every run, and in the list of the pull request. A wrong binding
   fails the three generated programs of the row. A row with a range that the check did not cover fails
   `TestDeclaredFactsValid`.

### Language-specific conditionals in shared code

**One, and it is row 7 of the [plan's table](implementation-plan.md#language-specific-conditionals-in-shared-code).**

| What | Where | Why it is language-specific | What stays the same |
| --- | --- | --- | --- |
| The value `WritesBalancedMarkup` of the field `Output` | `scan/internal/analysispacks`, the row type | Only the PHP reader follows what a page writes through a call of a package, so only a PHP row can set it today. It is the same case as the first value, which 01 justifies with the owner's decision 5 and its exit condition | The meaning names no language: "zero or more complete elements, written as they are". The lookup treats both values alike. A second reader that follows template output uses the same value |

The lookup, the validation and the generated page get no branch on a language for it.

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, one branch at a time. 06a is reviewed, in its passes, before the
  branch of 06b starts. Push the two branches only. Never merge, never force-push.
- **Start gates:** the owner's yes to decisions 3, 8 and 9, each recorded with its date, before 06a, and to
  decision 25 before 06b. 04 is reviewed. Decision 3 is needed because the reasons `no_version` and
  `outside_range` of [D-5](#d-5--06b-the-credit-that-is-withdrawn) come from the version step of the lookup. If
  it is a no, a range in `composer.json` binds, 06b withdraws no credit for it, and this contract is revised
  first. Before
  each branch starts, the lowest open draft still merges with `stage`.
- **The download** of decision 9 is made once, into a folder outside the repository that the lead names. The
  run log has what was fetched, from where, and the two versions.
- **May be adapted:** names of new constants and test cases. **May not:** the invariants, the order check, 06a,
  06b, the two commits of D-4, the scope.
- Every agent has an explicit model, with the model at the start of its description. No Fable agent unless the
  lead of the initiative says so. The run log lists each agent with its model.
- Count each branch with `go run ./tools/prsize -base <tip of its parent>` before its draft is opened.

**Halt, and tell the lead, when:**

1. The check refuses a row, or cannot be made at two versions.
2. In 06a a case of either test fails, or needs another expectation, or the number of credited outputs of
   `TestTwigGeneratedPages` differs.
3. In 06b a test fails, or would need an edit other than the number of `TestDeclaredFactsCount`. The answer is
   not a second edit of a test.
4. A record is lost, a record moves toward Protected, a raw record gets another protection, or a record differs
   in a way that is no class of D-5.
5. A record changes in a project that locks the bundle inside the checked range.
6. The check shows that the fact rests on something that a row cannot say, such as a setting of the project.
   That is a question for the owner, not a special case in the reader.
7. The same test fails three times without a clear next step.

## 6. Acceptance criteria

"The base" of 06a is the tip of its parent. "The base" of 06b is the tip of 06a. Projects of new cases are
written inline. `q` is a request value.

**06a.**

| # | Criterion | Verified by |
| ---: | --- | --- |
| A1 | The diff has two test files and the indexes. No file outside `_test.go` under `scan/` changes | `git diff --stat <base>` |
| A2 | `TestTwigMarkupFunctions` passes. No `credited` value and no case of its table is edited: the diff of the table is empty | `go test ./scan/internal/langphp -run TestTwigMarkupFunctions -count=1`, and the diff |
| A3 | `TestTwigGeneratedPages` passes. The number of credited outputs is the same before and after, stated in the pull request | The test, run at the base and at the head with the number printed by a local, uncommitted line |
| A4 | The whole suite passes, and `TestArchitectureBaseline` with its golden file unchanged | `go test ./scan/... ./agent/... -count=1` |
| A5 | The version in the lock file is one that the check of D-1 covered | The results page |
| A6 | The first line of the pull request body is the alert, and the text below it matches the diff | The reviewer compares them |

**06b.**

| # | Criterion | Verified by |
| ---: | --- | --- |
| B1 | Each of the two rows has a package, a range, a source and a check whose versions are both ends of the range | `TestDeclaredFactsValid` |
| B2 | The check of D-1 is recorded for both names at both versions, with the answer to each of its five questions | The results page, and the script under `tools/factcheck/` where a run was made |
| B3 | `rg twigMarkupFunctions scan/` finds nothing. `rg 'webpack-encore' scan/internal/langphp --glob '!*_test.go'` finds nothing | The two commands |
| B4 | `TestTwigMarkupFunctions` and `TestTwigGeneratedPages` pass as 06a left them, with no edit. In the six crediting cases the record of `q` has the entry of the row | The tests, the diff of the two files, and one new assertion in a new test |
| B5 | New cases, one table: requires with a range and no lock entry gives no credit and the miss `no_version`; a lock entry outside the range gives none and `outside_range`; a lock entry in `packages-dev` inside the range gives the credit and the entry | `TestTwigEncoreRows` (*new*) |
| B6 | The three programs of each of the two rows pass. The conformance test is not edited and counts three times nine rows: 27 different projects | `TestDeclaredFactsConformance` |
| B7 | `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent` and `TestDeclaredFactsExportCurrent` pass | `go test ./scan/internal/analysispacks -count=1` |
| B8 | After the first commit of D-4, with the table still in place, the whole suite passes. After the second it passes again | The two results in the pull request |
| B9 | Every test passes. The diff of test files has new cases, and one edited line: the number of `TestDeclaredFactsCount`. `TestArchitectureBaseline` passes with its golden file unchanged | `go test ./scan/... ./agent/... -count=1`, and `git diff --stat <base>` over test files and `testdata` |
| B10 | On every fixture, on the generated pages and on the three samples of D-6, each record whose protection, context or gaps differ from the base is listed with its reason and its class A, B or C. None is gone or new, none moves toward Protected, and none is in class D | `TestCompareDeclaredFacts` (*from 04*), and the results page |
| B11 | On the copy that requires and locks the bundle: the count of credited escaped fields before and after, and the reason for each field without a credit | The results page |
| B12 | The entry of `twigMarkupFunctions` is gone from the list of known exceptions. The Twig page of the user guide says that the two names need a locked, checked version | Markdown lint, the documentation guard, and reading |
| B13 | Each mutation check of section 7 fails its named test | The list in the pull request |

## 7. Test strategy

**06a** adds no test. Its evidence is that two existing tests pass with one more input file.

**06b, new:** `TestTwigEncoreRows` in `scan/internal/langphp`, one table for B5 and for the entry of B4. The
places where the layout loses the place (an attribute, a script, a title, a tag, another strategy) are cases of
`TestTwigMarkupFunctions` already and are not written again.

**Existing coverage reused, unchanged in 06b:** `TestTwigMarkupFunctions` (29 cases), `TestTwigGeneratedPages`
(800 pages), `TestDeclaredFactsConformance`, `TestArchitectureBaseline`.

**Mutation checks of 06b.**

| Condition | Where | The test that fails |
| --- | --- | --- |
| The value `WritesBalancedMarkup` gives `elements` | The method of 04 that turns a fact into a `twigWrite` | The six crediting cases of `TestTwigMarkupFunctions`, after the table is gone |
| The value gives `elements` and not `plain` | The same | The case "in a script" or "in an attribute": a credit appears |
| A requirement with a range is no version | The function of 04 that answers `ref.Package` | B5, first case: the credit stays |
| A definition of the project wins | The origin function of 04 | The cases "attribute of the project" and "extension of the project" of `TestTwigMarkupFunctions` |

**Commands.**

```bash
go test ./scan/internal/langphp -run 'TestTwigMarkupFunctions|TestTwigGeneratedPages|TestTwigEncoreRows|TestDeclaredFactsConformance' -count=1
go test ./scan/internal/analysispacks/... -count=1
go test ./scan/internal/analysispacks -run 'TestDeclaredFactsDocCurrent|TestDeclaredFactsExportCurrent' -update
go test ./scan/cli -run TestArchitectureBaseline -count=1
go test ./scan/... ./agent/... -count=1
go vet ./scan/... && gofmt -l scan tools
go run ./tools/mdlint -all docs/scan .zazz/standards .zazz/architecture .zazz/evaluation .zazz/specifications/initiatives/scan-declared-facts
go test ./tools/docguard
ZAZZLES_FACTS_APPS=<folder> ZAZZLES_FACTS_OUT=<file> ZAZZLES_FACTS_WITH=<file of the base> \
  go test ./scan/cli -run TestCompareDeclaredFacts -count=1 -v
```

## 8. Execution sequence

1. **The gates.** Decisions 3, 8 and 9 are in the run log, and decision 25 before 06b.
2. **The check** ([D-1](#d-1--the-check-comes-first)), with no file of the repository changed. Its result goes
   into the run log. Stop if a row is refused.
3. **06a.** The branch, the two edits of [D-2](#d-2--06a-the-lock-file-of-two-existing-tests), criteria A1 to
   A6, the draft with the alert, and its review passes.
4. **06b, the base.** Run the suite and `TestCompareDeclaredFacts` on the three samples at the tip of 06a.
5. **The first failing test:** `TestTwigEncoreRows`, the case with a range and no lock entry.
6. **The rows** ([D-3](#d-3--06b-the-two-rows)): the value, the validation, the two rows, the count, the page and
   the export.
7. **The reader, commit 1** ([D-4](#d-4--06b-the-reader)): the value of the fact. Run the suite.
8. **The reader, commit 2:** the table goes. Run the suite.
9. **The mutation checks.**
10. **The lists and the sample** ([D-5](#d-5--06b-the-credit-that-is-withdrawn),
    [D-6](#d-6--the-sample-as-a-target)).
11. **The documents:** the Twig page, the list of known exceptions, the design in `.zazz/architecture/` with the
    measured result, the results page, the two indexes.
12. **The draft pull request** to `scan-declared-facts-06a-encore-test-lock`: the invariants, the rows with
    their check, the list of records, the evidence of each criterion, the `pr-size` block for the generated
    page, the count beside the estimate, and the number of rows for each kind and group.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for each final file list.
- [ ] Decisions 3, 8, 9 and 25 are in the run log. The check is recorded for both names at both versions.
- [ ] 06a: criteria A1 to A6 hold, and its review passes ended before 06b started.
- [ ] 06b: criteria B1 to B13 hold, each with its evidence in the pull request.
- [ ] The owner saw the list of the records that change, with every class.
- [ ] Every mutation check was made and is listed.
- [ ] `go test ./scan/... ./agent/... -count=1`, `go vet` and `gofmt -l` are clean. Markdown lint and the
      documentation guard pass.
- [ ] Each diff has the files of its list only. Each count stands in its pull request beside the estimate.
- [ ] Both pull requests are drafts. 06a has the alert as its first line. Both indexes name the state.
- [ ] A reviewer that did not write the code finished its passes on each draft, and no finding is open.

## 10. Open questions

**OQ-1, for the owner: decisions 8 and 9,** and decision 25 for 06b. A yes to decision 8 also accepts the
loss of [D-5](#d-5--06b-the-credit-that-is-withdrawn), in all three classes. *Recommendation:* the plan's.

**OQ-2, for the lead: which two versions of the bundle** are the ends of the range. *Recommendation:* the oldest
version that satisfies `^2.1`, which the tests require today, and the newest one of that major line on the day
of the check. The check decides whether both hold.

**OQ-3, for the lead: where the three samples are,** and who writes the lock entry of the third copy.

**Settled by the plan:** decisions 8 and 9 and the check come before 06a. 06 does not need 05, and the reason is
on the record only with 05 below.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, sections "06a" and "06b", appended and never rewritten: the
owner's decisions, the download and the check, the standards checked, each phase with its commit, the two suite
results of D-4, the mutation checks, the lists of records, deviations, the reviewer's reports, each agent with
its model.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 06 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Two branches, one after the other: scan-declared-facts-06a-encore-test-lock, from
the top of the stack that the lead of the initiative names, then scan-declared-facts-06b-encore-rows, from the
tip of 06a. Verify the path, the branch and git status first.

Contract: .zazz/specifications/initiatives/scan-declared-facts/06-encore-rows.md. Read it end to end, then
sections "06a" and "06b" of .zazz/ephemeral/scan-declared-facts-run-log.md, then what its section 1 names.
.zazz/standards/design-principles.md is required reading: its four principles and five questions bind this work.
You have not read the proposal. The contract links what you need.

1. Stop unless the run log has the owner's yes to decisions 3, 8 and 9. 06b also needs decision 25.
2. Make the check of D-1 before you change a file. The source of the bundle is fetched once, outside the
   repository, where the lead of the initiative says. Install nothing. Stop if the check refuses a row.
3. 06a changes two test files and nothing else under scan/. It edits no expectation. Its pull request body
   starts with the test change alert. Finish its review passes before you start 06b.
4. 06b edits no test from before this initiative, and of the others only the number in TestDeclaredFactsCount.
   Work through section 8 in order, test first, with the two commits of D-4.
5. The range of a row is what the check covered at both ends, and nothing more.
6. After 06b the reader names no package. Put nothing in the place of twigMarkupFunctions.
7. List every record whose protection, context or gaps differ from the base, with its class. None may be lost,
   and none may move toward Protected.
8. Look each file list of section 3 up in .zazz/standards/index.yaml.
9. Halt on any condition of section 5, and tell the lead of the initiative.
10. Any agent that you start gets an explicit model, and its description starts with the model in brackets,
    such as "[sonnet] source reader". Do not use Fable for an agent unless the lead of the initiative says so.
    List every agent with its model in the run log and in your report.
11. Run the mutation checks of section 7 and the checks of section 9. Make no paid request.
12. Open each draft pull request against its parent branch. Do not merge. Each review is done by another agent
    (model: Opus), in at least two passes.
```

## 13. Implementation and review change log

No changes recorded.
