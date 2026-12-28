# Declared facts 05 — The seven Twig names leave the reader

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-05-twig-names-leave`
**Initiative:** [Declared facts](index.md), deliverable 05 of the
[implementation plan](implementation-plan.md#05--the-seven-twig-names-leave-the-reader)
**Milestone:** none assigned
**Deliverable:** seven names leave the arm of `callWrite`; a field that loses its credit gets a gap with the name
and the reason; the list of the records that leave Protected
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one layer of a [stacked review lane](implementation-plan.md#pull-requests): one branch, one
draft pull request. **PR base:** `scan-declared-facts-04-twig-lock-proof`
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Start gate:** the count of 04, and the owner's yes to
[decision 7](implementation-plan.md#decisions-for-the-owner) made with that count
**Drafted:** 2026-12-28 (model: Fable). **Deferred** on 2026-12-28: see [the status](#status-deferred)
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "05" · **Tracking:** the run log only
**Implementation:** one lead (Opus). **Reviewer:** Opus, as the
[plan](implementation-plan.md#specifications-to-write) gives it

[Status: deferred](#status-deferred) · [0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions): [the arm](#d-1--the-seven-names-leave-the-arm) ·
[the gap](#d-2--which-record-gets-the-gap) · [its text](#d-3--the-text-of-the-gap) ·
[tests of 04](#d-4--the-tests-of-04-that-state-the-old-behavior) · [the list](#d-5--the-records-that-leave-protected) ·
[`apply`](#d-6--the-names-that-stay-in-apply) ·
[differences](#where-this-contract-differs-from-the-plan) · [five questions](#the-five-questions) ·
[conditionals](#language-specific-conditionals-in-shared-code) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout, on `stage` at `fb85dfe7b`. *New*: a name that this
contract proposes. *From 01*, *from 03*, *from 04*: built by that deliverable, not there at `fb85dfe7b`.
*Expected*: not measured.

## Status: deferred

**Deferred by the owner's decision of 2026-12-28.** Nothing of this contract is built now
([the core](implementation-plan.md#the-core-to-build-now), [deferred](implementation-plan.md#deferred)).

**Why.** 05 only withdraws credits, and some of them are right. On 800 generated pages it costs 228 `encoded`
records, and without [#864](https://github.com/zazzcode/zazzles/issues/864) nothing comes back for them.

**The measurement that reopens it.** 04 is built, and its count for decision 7 is small.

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
- **In this contract:** the gap text rests on `FactMissDetail`, and the list of records on the comparison of
  04's D-10. Both are then where the reopened 04 and 08 leave them.

## 0. Capability

### Why we need this

After 04 the seven names `date`, `length`, `number_format`, `url_encode` (filters) and `asset`, `absolute_url`,
`csrf_token` (functions) are checked rows. Where a row binds, the record names it. Where no row binds, the arm of
`callWrite` still credits the name by its spelling: in a project without a lock file, at a version that nobody
checked, and when two packages have a row. That is the credit that
[the safety rule](implementation-plan.md#s3--the-safety-rule) forbids: a row never credits on a range.

### What changes

For the page `{{ items|length }}<p>{{ q }}</p>`:

| The project | After 04 | After 05 |
| --- | --- | --- |
| `composer.lock` has `twig/twig` inside the checked range | `encoded` in `html_text`, with the entry | The same |
| No `composer.lock`, or the version is outside the range | `encoded` in `html_text`, from the arm | `unknown`, with the gap of today and one more gap that names the filter, the reason and the package |
| The project declares a filter `length` | As a filter of the project | The same |

`path`, `url` and the function `date` stay in the arm. The check refused them as rows
([what the checks found](../../../proposals/unread-code-facts-implementation.md#what-the-checks-found), rows 1
and 2). They stay on the list of known exceptions.

**This is the first deliverable of the initiative that moves records away from Protected.** No record is lost,
no record moves toward Protected, and a raw record keeps the protection `raw`. Records also lose their context
without leaving `encoded`, and a raw record can change its context: [D-5](#d-5--the-records-that-leave-protected)
has every class.

## 1. Required reading

- `AGENTS.md`, [design principles](../../../standards/design-principles.md) (required: its four principles and
  five questions bind this work) and [agent execution](../../../standards/agent-execution.md).
- The plan: [S3](implementation-plan.md#s3--the-safety-rule), [S4](implementation-plan.md#s4--a-miss-is-never-silent),
  [S9](implementation-plan.md#s9--the-standards-wording), [S11](implementation-plan.md#s11--existing-tests),
  [deliverable 05](implementation-plan.md#05--the-seven-twig-names-leave-the-reader) and
  [what is measured](implementation-plan.md#what-is-measured-before-and-after).
- The design: [slice 2](../../../proposals/unread-code-facts-implementation.md#slice-2-the-twig-names-leave-the-reader),
  [what the lookup does](../../../proposals/unread-code-facts-implementation.md#what-the-lookup-does) ("a miss is
  never silent") and
  [how a row reaches the record](../../../proposals/unread-code-facts-implementation.md#how-a-row-reaches-the-record-of-a-twig-field).
- [Contract 04](04-twig-lock-proof.md) as merged, with its results page
  `.zazz/evaluation/declared-facts-twig-results.md` (*from 04*).
- Standards: [testing](../../../standards/testing.md#protect-existing-tests-during-a-repair),
  [PR process](../../../standards/pr-process.md#test-change-alert), [tracing](../../../standards/tracing.md),
  [scan design](../../../standards/scan-design.md), [analyzers](../../../standards/analyzers.md),
  [PR slices](../../../standards/pr-slices.md), the standard `declared-facts.md` with its list of known
  exceptions (*from 02*), and what [the index](../../../standards/index.yaml) matches for the final file list.
- Code: `scan/internal/langphp/twig_write.go`, `twig.go` (`twigField`, `output`, `settle`), `twig_layout.go`
  (`output`, `context`, `loop`, `other`, `block`), `twig_template.go` (`twigFrame.end`), and the tests of 04.

## 2. Invariants

Restate these in the pull request body.

1. **No record is lost.** Every record of the base is there, with its request values and its span.
2. **No record moves toward Protected.** A raw record keeps the protection `raw`. Its context can change.
3. **A record changes only where its place rested on one of the seven names without a bound row.** Every record
   whose protection, context or gaps differ is in the list of [D-5](#d-5--the-records-that-leave-protected), in
   its class.
4. **A project with a lock file inside the checked ranges gets the records of 04,** byte for byte.
5. **`callWrite` holds none of the seven names,** and no list stands in for them in `twig_write.go` or
   `twig_facts.go`. `apply` in `twig_functions.go` keeps its names: [D-6](#d-6--the-names-that-stay-in-apply).
6. **`twigWrite` gets no field.** `twigFrame.end` compares two of its values with `!=` (*code*).
7. **No test, helper, fixture or expected output that existed before 04 changes.**

## 3. Scope

The diff may touch `scan/internal/langphp/`, one function in `scan/internal/analysispacks/`, and the documents
below. Nothing else.

| Path | New / modified | Reason |
| --- | --- | --- |
| `scan/internal/langphp/twig_write.go` | Modified | The seven names leave the arm |
| `scan/internal/langphp/twig.go` | Modified | A field keeps the misses of its own expression. `settle` writes the gap |
| `scan/internal/langphp/twig_layout.go` | Modified | The layout notes the first output at which a known place is lost at a miss |
| `scan/internal/langphp/twig_facts.go` (*from 04*) | Modified | The text of the gap |
| `scan/internal/analysispacks/declared_facts.go` (*from 01*) and its test | Modified | One sentence for each reason of a miss, built from the miss detail and shared by every reader ([D-3](#d-3--the-text-of-the-gap)) |
| `scan/internal/langphp/twig_facts_test.go`, `declared_facts_conformance_test.go` (*from 04*) | Modified | New expectations, and the new cases. **Tests of 04 change: the test change alert applies** |
| `docs/scan/detection-capabilities/twig.md` | Modified | Without a lock file the field is `unknown`, and what to do |
| The list of known exceptions (*from 02*) | Modified | The entry of the arm of `callWrite` is shortened to `path`, `url` and the function `date` |
| `.zazz/architecture/`, the page that 04 wrote | Modified | The design with the measured result |
| `.zazz/evaluation/declared-facts-twig-results.md` (*from 04*) | Modified | The list of records, and the result |
| `index.md` of this directory and `.zazz/specifications/index.md` | Modified | The state |

**Estimate:** 13 counted files, against 8 in the [plan's stack table](implementation-plan.md#pull-requests). See
[difference 2](#where-this-contract-differs-from-the-plan). No exception is planned.

**Out of scope.** `twigMarkupFunctions` and the Encore names ([06](06-encore-rows.md)). `path`, `url` and the
function `date`. The eighteen names of the arm whose output is that of their arguments. `raw`, `e` and
`escape`. A row, a kind, the lookup. A reason carried through a name of the template
([the stated limit](#d-2--which-record-gets-the-gap)). Any other reader.

## 4. Decisions

### D-1 · The seven names leave the arm

**Decision.** The arm "always a string or a number" of `callWrite` (*code*) keeps three cases: `function path`,
`function url` and `function date`. The four filters and the three functions are deleted from it. Nothing
replaces them.

After that, `callWrite` works as 04 left it. The lookup is asked first. A fact gives `twigWrite{plain: true}`.
A miss is counted, and the name falls through `twigMarkupFunctions` and the `switch` to the zero `twigWrite`:
the output is not read, and the layout loses the place.

**Why nothing replaces them.** A reader that keeps the names to know which call "should have had a row" binds
by spelling again. The lookup already says it: a miss with a reason other than `no_row` means that a row exists.

### D-2 · Which record gets the gap

**The rule.** A record gets the gap of [D-3](#d-3--the-text-of-the-gap) when all of these hold:

1. An output of the render has, in its own expression, a call for which the lookup gave a miss with a row. A
   miss in another template, which the expression includes or renders, is not a miss of this output.
2. That output is not read, and **a bound row would have kept the place there**: the engine escapes with the
   `html` strategy, and escaped text at the place before the output leaves a known place. With another
   strategy, with autoescaping off, inside a tag and in an unquoted attribute value, a bound row would not keep
   the place either, and the call cost nothing.
3. At that output the layout loses the place. It is the first such output of the render.
4. The field of the record is escaped, has no place after the whole render was laid out, and the layout reached
   it without a known place after that output. A field whose records cannot show their place for another reason
   (`hidden`, or a template that is written inside itself) does not get the gap.

So a field before the call keeps its place and its record. A field whose place was lost before the call keeps
its record as it is. A raw field is not touched.

**The mechanism: three places.**

| Place | Change |
| --- | --- |
| `output` on `twigReader` in `twig.go` (*code*) | Of the misses that the collector (*from 04*) got while `t.eval` ran, it keeps in a *new* field of `twigField` those whose tag is this output: the same file and span as the field. The collector has the tag of each miss (*from 04*) |
| `twigLayout.output` in `twig_layout.go` (*code*) | In its last case, where the place is lost: when the field has misses, its strategy is `html`, a copy of the place before the output is still known after `Escaped()`, and the render has no such output yet, it notes this field in a *new* field of `twigRender` |
| `twigLayout.context` in `twig_layout.go` (*code*) | When the place is not known, the layout is not `hidden`, the file is not inside itself, and the render has that output: it marks the field in a *new* boolean of `twigField` |

`settle` then writes the gap where it writes `twigUnplaced` today (*code*: the field is not placed, is escaped,
and its protection is not `raw`), and only for a marked field. The record keeps the gap `twigUnplaced` as well.

**Why these places.** The note is with the render, through the pointer `read` that every copy of a layout
shares (*code*). So the copies in `loop`, `block` and `other` need no change, and a copy that is thrown away
loses nothing. Nothing is carried through `twigWrite` or through the data of a name. That is the form that
[S6](implementation-plan.md#s6--how-a-row-reaches-the-record-of-a-twig-field) chose for the rows, for the same
reason.

**Why "would have kept" and not "was known".** `HTMLPlacement.Context()` reports a known place inside a tag
and in an unquoted attribute value, and `Escaped()` loses the place there (*code*, `html_placement.go`). In
`<a {{ items|length }}><p>{{ q }}</p>`, `q` is `unknown` at the base already, with a bound row or without. The
test is made on a copy of the place, with the two methods that exist. `Lose()` is permanent on a walk (*code*),
so "the first such output" is well defined.

**Three stated limits.** Each has a test that fixes what happens, and each is in the results page.

| Limit | What happens | Why it is accepted |
| --- | --- | --- |
| **A reason through a name.** `{% set n = items\|length %}{{ n }}<p>{{ q }}</p>`: the place is lost at `{{ n }}`, which has no call | `q` is `unknown` with the gap of today, and without the gap that names the filter. The miss is in `misses` of the run and in the trial's output | Carrying a reason through a name means a field in `twigWrite` or in the data of a name, through `open`, `branch`, `close`, `forget` and `loop`. The design refused that for the rows. The plan states it as a limit ([S4](implementation-plan.md#s4--a-miss-is-never-silent)), and 05 files the issue |
| **A second cause in the same expression.** `{{ (items\|length) ~ mystery() }}`: the output would not be read with a bound row either | The fields after it get the gap. Its text says that the output was not read and that the lookup missed. It does not say that the miss is the only cause | Telling the two apart needs a second evaluation of the expression |
| **A second cause later.** `{{ items\|length }}{{ mystery() }}<p>{{ q }}</p>` | `q` was `unknown` at the base, because of `mystery()`. It gains the gap. A lock file does not bring a credit there | The gap is true: the first place where the page lost its place is that call. The list shows such a record in a class of its own |

The plan's sentence "a record changes only where a credit changes" does not hold as it stands. A record also
changes where it loses its context without a credit, where a raw record changes its context, and where a record
that was `unknown` for a later cause gains the gap. [D-5](#d-5--the-records-that-leave-protected) lists each
class.

### D-3 · The text of the gap

**Decision.** The gap has the kind `render_protection_unresolved` (*code*: the kind of `twigUnplaced`) and stands
at the field. Its detail is built from three parts:

```text
The output at <template file>:<line> was not read. No declared fact for the Twig <filter|function> `<name>`: <sentence of the reason>.
```

An example, for a project whose `composer.json` requires `twig/twig` with a range and that has no lock file:

```text
The output at templates/list.html.twig:4 was not read. No declared fact for the Twig filter `length`: the project has no locked or exact version of `twig/twig`. The checked range is `>=3.21.1 <3.31.2`.
```

With several misses in that output, the detail names each once, in the order of the template.

**The sentence of a reason is shared.** One *new* function in `scan/internal/analysispacks` returns it from the
reason and from the miss detail of 01, D-2 (*from 01*: `FactMissDetail`, the fourth result of `FactFor`), so that
the PHP builtins of 08 and every later reader use the same words. On a miss the lookup returns no row. The
detail has the ecosystem, the failing package, its checked range, and the locked version when there is one. The
failing package can be a package of `Also`, such as `symfony/form`.

| Reason | Sentence |
| --- | --- |
| `not_locked`, with a detail | The lock file and the manifest of the project do not name `<Package>`. The checked range is `<Versions>` |
| `not_locked`, with a zero detail: more than one row has the name | The lock file and the manifest of the project name none of the packages that have a checked row for this name |
| `no_version` | The project has no locked or exact version of `<Package>`. The checked range is `<Versions>` |
| `outside_range` | The project locks `<Package>` at `<Locked>`, outside the checked range `<Versions>` |
| `ambiguous` | Two packages of the project have a checked row for this name |
| `no_proof` | The reader could not prove where the name comes from |

A test of `analysispacks` asserts that every reason but `MissNone` and `no_row` has a sentence, that a sentence
with a detail names the package, the range and the locked version from it, and that a zero detail gives a
sentence without an empty name.

**The reader still names no package.** The name in the gap comes from the lookup's answer, never from a string
of the reader.

**Why the same kind.** The record is unresolved for the same reason as with `twigUnplaced`: the place is not
known. A new kind of gap would be a new saved word for the same fact. The detail carries the reason.

### D-4 · The tests of 04 that state the old behavior

**The first step is to run it.** Take the seven names out of the arm, change nothing else, and run
`go test ./scan/... ./agent/... -count=1`. List every failing test in the run log.

- **Expected to fail:** only tests that 04 added. They are in the table below.
- **If a test that existed before 04 fails,** or `TestArchitectureBaseline` would change its golden file: stop.
  That change gets a draft of its own with the test change alert, and the owner decides it
  ([S11](implementation-plan.md#s11--existing-tests)).

That no older expectation changes was read and not run. The seven names stand at three places of the tests and
fixtures of `scan/` (*code*, searched at `fb85dfe7b`), and the
[design](../../../proposals/unread-code-facts-implementation.md#slice-2-the-twig-names-leave-the-reader) says for
each why nothing changes: `templates/tw.html.twig` of the fixture `symfony/coverage`, the first case of
`TestTwigFieldAlone`, and `templates/tw11.html.twig` of the fixture `symfony/twig`.

**The tests of 04 that change,** all approved with decision 7, all named in the alert of the pull request:

| Test of 04 | Today's expectation | New expectation |
| --- | --- | --- |
| `TestTwigFactInRecord`, cases "no lock", "range", "outside", "other project" (criteria 3, 4 and 5 of 04) | `encoded` in `html_text`, from the arm | `unknown` in `unknown`, with `twigUnplaced` and the gap of D-3 with the reason of the case. The counts of misses stay |
| `TestTwigFactInRecord`, the case of `csrf_token` with `symfony/form` outside its range (criterion 10 of 04) | `encoded`, no entry | `unknown`, with the gap and the reason `outside_range` |
| `TestDeclaredFactsConformance`, the program "Other" | No entry | No entry, and `q` is `unknown` with the gap |
| `TestTwigFactEqualsArm` (criterion 12 of 04) | The fact equals the arm | Removed. Its subject, the arm for these names, is gone |
| `TestTwigFactsChangeNoRecord` (criterion 13 of 04) | Equal records with and without the lock file | With the lock file as before. Without it: every record is there, none is closer to Protected, and every raw record has the protection `raw`. The test counts the records of each class of D-5 and asserts that classes A, B and C are not empty. It keeps its count of different pages |

The alert is "🚨 Existing tests changed — additional review required". Below it: this table, decision 7 with its
link, and the replacement coverage of [section 7](#7-test-strategy).

### D-5 · The records that leave Protected

**Decision.** The pull request and the results page list every record whose protection, context or gaps differ
from the base, one by one, on every fixture of `scan/`, on the generated pages and on the samples of 04. The
tool is `TestCompareDeclaredFacts` (*from 04*, its D-10), which matches records by their ID.

| Class | At the base | After 05 |
| --- | --- | --- |
| **A · leaves `encoded`** | `encoded` in a known context | `unknown` in `unknown`, with `twigUnplaced` and the gap of D-3 |
| **B · context lost** | `unknown` in a known context, such as `script`, `url` or `style` | `unknown` in `unknown`, with `twigUnplaced` and the gap of D-3 |
| **C · raw, context changed** | `raw` in the context of the page, such as `script` | `raw` in the context that the text before the field shows, such as `html_text`. No gap of D-3: `settle` writes none for a raw field |
| **E · gap only** | `unknown` in `unknown` already, for a cause after the call | The same, and the gap of D-3 |
| **D · anything else** | | None is expected. One stops the work |

Each line of the list has: the sample, the template and the line of the field; the protection and the context
before and after; the call and the reason of the miss; the class.

- **Classes A, B and C must equal the count of 04.** Arm T of 04 is this change without the gap. A record that
  is in one list and not in the other, in these three classes, is a finding: stop and explain it before
  anything else. Class E is new in 05, because arm T has no gap.
- **What a class costs.** A is a credit that is withdrawn. B and C are no credits: the record says less about
  where the value stands, and a raw record in a script is then shown as raw in HTML text. The owner saw all
  three in the count of 04 before decision 7.
- **Known from the review of this contract,** on 800 generated pages with one of three calls before each page
  and no lock file, of 2143 records: 228 in class A, 78 in class B, 2 in class C. The builder states its own
  numbers from `TestTwigFactsChangeNoRecord`.
- **Expected on the samples** ([plan](implementation-plan.md#what-is-measured-before-and-after)): on the fixtures
  none. On vuln-symfony as it is none: the place is lost at the Encore call before every field. On the copy that
  requires the Encore bundle the numbers that 04 stated before its run.
- **No record moves toward Protected,** and none is lost: the comparison fails on a record that is gone or new.

### D-6 · The names that stay in `apply`

`apply` in `scan/internal/langphp/twig_functions.go` (*code*) reads the value of a call, and it holds names too.
All seven names are among them, and 05 does not change that function.

| What `apply` does | Names of the seven | The effect on the field's own record |
| --- | --- | --- |
| It carries the request values of the arguments, and the output counts as escaped by the engine | `url_encode`, `number_format` | `<p>{{ q\|url_encode }}</p>` is `encoded` in `html_text` without a lock file, before and after 05. A filter that `apply` does not know gives `unknown` |
| It drops the request values of the arguments | `date`, `length`, `csrf_token` | `<p>{{ q\|length }}</p>` has no field record at all |
| It keeps the prefix of the first argument | `asset`, `absolute_url` | The address of a link can count as local |

**This is a credit by spelling that 05 leaves in place.** It is about the field's own value, not about the
place of a later field. The same function holds about thirty more names that are no rows (`upper`, `trim`,
`join` and the others), so taking seven of them out would leave the function as it is for the rest.

**Decision for 05.** `apply` is not changed. The limit is stated here and in the Twig page of the user guide. A
test fixes what happens today. The pull request files an issue for it, with these examples
([a known gap has an issue](../../../standards/project-preferences.md#specifications-and-review)). Whether
`apply` is on the list of known exceptions is 02's: see [OQ-3](#10-open-questions).

### Where this contract differs from the plan

| # | The plan says | This contract | Why |
| ---: | --- | --- | --- |
| 1 | "Its design is settled." The gap goes to a field "only where the call is the first place at which the page loses a place that was known before" | The rule is made exact in [D-2](#d-2--which-record-gets-the-gap), with a mechanism and three stated limits | Neither the plan nor the design says how a field learns which call lost its place. The plain reading leaves out a call whose result a name carries |
| 2 | 8 counted files | 13 | `twig_layout.go` and the shared sentence are needed for the gap, and the list of section 3 was counted |
| 3 | Two tests of 04 change | Five places in four tests of 04 change, and one test is removed | The proof of 04 that no status changes rests on the equality of the fact and the arm. 05 ends that equality |
| 4 | "A record changes only where a credit changes", and the list is of "records that leave Protected" | Five classes, [D-5](#d-5--the-records-that-leave-protected) | A measured run showed records that lose their context without a credit, and raw records whose context changes |
| 5 | The seven names "leave the reader" | They leave `callWrite`. They stay in `apply`, which credits the field's own value | [D-6](#d-6--the-names-that-stay-in-apply) |

### The five questions

1. **Which pattern is this?** A credit rests on a name whose origin and version the scanner did not prove.
2. **Which rule finds it, and which three cases show that?** A name credits only as a bound row. Without one the
   output is not read, the place is lost, and the record says why. Three cases: a project without a lock file; a
   locked version outside the checked range; a project whose lock file has the package inside the range, which
   keeps its credit.
3. **Does it hold in every supported language?** The rule is the shared safety rule. The sentence of a reason is
   in `analysispacks`, for every reader. Which output loses its place is reading of the Twig layout, in
   `scan/internal/langphp`.
4. **What is the simplest version, and what would be lost?** Delete the seven names and add no gap: the record
   is `unknown` with the gap of today, and a person who lost a credit does not learn that a lock file would bring
   it back. The next simplest is this one. A reason through every name is more exact and touches six places of
   the reader.
5. **How does it fail, and does somebody see it?** A lost record fails the comparison of the samples. A record
   that leaves Protected and is not in the list of 04 stops the work. A gap at a wrong record fails the cases of
   criterion 4. A miss without a gap is still counted in every run.

### Language-specific conditionals in shared code

**One addition to shared code, with no conditional.** The method on `FactMiss` that returns the sentence of a
reason is the same for every language and has no branch on a group, an ecosystem or a namespace. The words
"lock file" and "manifest" are those of every ecosystem. Everything else of this deliverable is in
`scan/internal/langphp`.

## 5. Agent implementation rules

- Work in the worktree `scan-app-iteration`, on `scan-declared-facts-05-twig-names-leave`, started from the tip
  of `scan-declared-facts-04-twig-lock-proof` after its review passes ended. Push that branch only. Never merge,
  never force-push.
- **Start gates:** the results page of 04 has the count, and the owner's yes to decision 7 is recorded with its
  date. Decision 3 is a yes. Before the branch starts, the lowest open draft still merges with `stage`.
- **If decision 3 is a no,** this contract is not built as written: the lookup has no version step, and 05
  shrinks as the [plan](implementation-plan.md#decisions-for-the-owner) says. It is revised first.
- **May be adapted:** names of new fields, where the text is put together, how a test is laid out. **May not:**
  the invariants, the rule of D-2, the sentences of D-3 without the lead's word, the classes of D-5, the scope.
- Every agent has an explicit model, with the model at the start of its description. No Fable agent unless the
  lead of the initiative says so. The run log lists each agent with its model.
- Count with `go run ./tools/prsize -base <tip of the parent branch>` before the draft is opened.

**Halt, and tell the lead, when:**

1. A test that existed before 04 fails, or a fixture or the golden file of `TestArchitectureBaseline` would
   change.
2. A record is lost, a record moves toward Protected, a raw record gets another protection, or a record
   differs in a way that is no class of D-5.
3. Classes A, B and C of D-5 differ from the count of 04 in a record.
4. A record of a project with a lock file inside the ranges differs from 04.
5. The gap would need a field in `twigWrite` or in the data of a name.
6. A third review pass finds one more case in which the gap is at a wrong record. The answer is then the
   simplest version of question 4: no gap with a reason, and the miss only in the run summary.
7. The same test fails three times without a clear next step.

## 6. Acceptance criteria

"The base" is the tip of `scan-declared-facts-04-twig-lock-proof`. Projects are written inline, as in 04. `q` is
a request value. "No lock" is a project without `composer.lock` whose `composer.json` does not name `twig/twig`.

| # | Criterion | Verified by |
| ---: | --- | --- |
| 1 | The arm of `callWrite` has `function path`, `function url` and `function date` and no other case. `twig_write.go` and `twig_facts.go` hold none of the seven names as a string. `apply` in `twig_functions.go` (*code*) keeps its names: it reads the value of a call and gives no credit for a place | Reading of the two files, and a search for each of the seven names in them |
| 2 | No lock, `{{ items\|length }}<p>{{ q }}</p>`: `q` is `unknown` in `unknown`, with `twigUnplaced` and one gap of D-3 that names the file, the line, "filter", `length` and the sentence of `not_locked` | `TestTwigFactInRecord`, case "no lock" |
| 3 | The same page for `no_version` (a range in `composer.json`), `outside_range`, and the other project's lock file: `unknown`, each with its sentence | The same test, three cases |
| 4 | The gap is at the right records and at no other. One table: (a) a field before the call keeps `encoded` and has no gap; (b) `{{ mystery() }}{{ items\|length }}<p>{{ q }}</p>`: the record of `q` equals the base; (c) the call inside `{% autoescape false %}`: equals the base; (d) a field in an included template that starts inside an attribute: equals the base; (e) a loop `{% for i in rows %}<p>{{ q }}</p>{{ i\|length }}{% endfor %}`: `q` is `unknown` with the gap; (f) an include after the call: its field is `unknown` with the gap; (g) a raw field after the call: the protection is `raw`, and no gap of D-3; (h) the call inside a tag, `<a {{ items\|length }}><p>{{ q }}</p>`: equals the base, no gap of D-3; (i) the call as an unquoted attribute value, `<a title={{ items\|length }}><p>{{ q }}</p>`: equals the base, no gap of D-3; (j) `{{ include('part.html.twig')\|upper }}<p>{{ q }}</p>` where the part has `{{ items\|length }}`: the outer output has no miss of its own, so no gap names it | `TestTwigMissGap` (*new*) |
| 4a | Classes B and C, with the pages that the review ran: `{{ items\|length }}<script>var a='{{ q }}';</script>` goes from `unknown` in `script` to `unknown` in `unknown`, with `twigUnplaced` and the gap of D-3; `{{ items\|length }}<a href="/x/{{ q }}">` goes from `encoded` in `url` to `unknown` in `unknown`; `{{ '<script>' }}{{ items\|length }}{{ q\|raw }}</script>` goes from `raw` in `script` to `raw` in `html_text`, with no gap of D-3 | The same test, three cases |
| 4b | `apply` is unchanged: without a lock file, `<p>{{ q\|url_encode }}</p>` and `<p>{{ q\|number_format }}</p>` are `encoded` in `html_text`, and `<p>{{ q\|length }}</p>` has no field record. These are the results of the base | `TestTwigApplyNamesStay` (*new*) |
| 4c | The gap names the failing package from the miss detail: with `symfony/form` outside its range, the gap for `csrf_token` names `symfony/form`, its range and its locked version | `TestTwigFactInRecord`, the case of criterion 10 of 04 |
| 5 | The three limits of D-2, each as a case with the stated result: a reason through a name gives `unknown` without the gap of D-3 and one counted miss; a second cause in the expression gives the gap; a second cause later gives the gap | The same test, three cases |
| 6 | Two misses in one output: the detail names both once, in the order of the template | The same test |
| 7 | With the lock file inside the ranges, every case of `TestTwigFactInRecord` and `TestTwigFactByRender` of 04 that had a lock file passes unchanged | Those tests |
| 8 | A project filter or function with the name of a row, and a template with macros: as the base. No lookup, no gap | `TestTwigFactInRecord`, cases "project filter" and "macros", unchanged |
| 9 | `path`, `url` and the function `date` before a field: as the base | The same test, unchanged cases |
| 10 | Every reason but `MissNone` and `no_row` has a sentence | The test in `scan/internal/analysispacks` |
| 11 | Generated pages: without the lock file every record of the run with the lock file is there, none is closer to Protected, and every raw record has the protection `raw`. The numbers of classes A, B and C are stated, and each is asserted to be above zero. The number of different pages is stated and asserted | `TestTwigFactsChangeNoRecord`, with its new expectation |
| 12 | The program "Other" of each of the seven rows gives `unknown` with the gap. "Bound" and "Project" are as in 04 | `TestDeclaredFactsConformance` |
| 13 | Every test that existed before 04 passes without an edit. `TestArchitectureBaseline` passes, and its golden file is unchanged | `go test ./scan/... ./agent/... -count=1`, and `git diff --stat <base of 04>` over test files and `testdata` |
| 14 | On every fixture, on the generated pages and on the samples of 04, each record whose protection, context or gaps differ from the base is in the list of D-5, with its class. Classes A, B and C equal the count of 04. No record is gone or new, and none is in class D | `TestCompareDeclaredFacts` (*from 04*), and the results page |
| 15 | The entry of the arm of `callWrite` in the list of known exceptions names `path`, `url` and the function `date` only | Reading, and `go run ./tools/mdlint` |
| 16 | The Twig page of the user guide says: which names need a locked version, what the record shows without one, and that `composer.lock` in the scanned folder brings the credit back. Its example is the lockless form of the test project of 04 | Markdown lint, the documentation guard, and reading |
| 17 | Each mutation check of section 7 fails its named test | The list in the pull request |

## 7. Test strategy

**New tests:** `TestTwigApplyNamesStay` for criterion 4b, and `TestTwigMissGap` in `scan/internal/langphp`, one
table for criteria 4 to 6. Each case names the
files, the page, and for each record of `q` the expected protection, context and whether the gap of D-3 is
there with which name. Cases (b), (c), (d), (h) and (i) compare the whole record with the one of the base, written into
the test.

**Changed tests of 04:** the table of [D-4](#d-4--the-tests-of-04-that-state-the-old-behavior).

**Replacement coverage for the removed `TestTwigFactEqualsArm`:** criterion 7 (a bound row still gives the
records of 04) and criterion 11.

**Existing coverage reused, unchanged:** `TestTwigMarkupFunctions`, `TestTwigGeneratedPages`,
`TestTwigFieldAlone`, `TestTwigOutput`, `TestSymfonyCoverageTwig`, `TestArchitectureBaseline`.

**Mutation checks.**

| Condition | Where | The test that fails |
| --- | --- | --- |
| The seven names are not in the arm | `callWrite` | Criterion 2: `q` is `encoded` |
| A bound row would have kept the place | `twigLayout.output` | Criterion 4 (b), (h) and (i): the record differs from the base. With the condition weakened to "the place before was known", (h) and (i) fail |
| Only a miss of the output's own tag counts | `output` on `twigReader` | Criterion 4 (j) |
| The strategy of the output is `html` | `twigLayout.output` | Criterion 4 (c) |
| Only the first such output of the render is noted | `twigLayout.output` | Criterion 6, or a case with two calls in two outputs: the gap names the second |
| A hidden field is not marked | `twigLayout.context` | Criterion 4 (d) |
| Only a marked field gets the gap | `settle` | Criterion 4 (a) or (b) |
| The field is escaped and not raw | `settle` | Criterion 4 (g) |

**Commands.**

```bash
go test ./scan/internal/langphp -run 'TestTwigFact|TestTwigMissGap|TestDeclaredFactsConformance' -count=1
go test ./scan/internal/analysispacks/... -count=1
go test ./scan/cli -run TestArchitectureBaseline -count=1
go test ./scan/... ./agent/... -count=1
go vet ./scan/... && gofmt -l scan
go run ./tools/mdlint -all docs/scan .zazz/standards .zazz/architecture .zazz/evaluation .zazz/specifications/initiatives/scan-declared-facts
go test ./tools/docguard
ZAZZLES_FACTS_APPS=<folder> ZAZZLES_FACTS_OUT=<file> ZAZZLES_FACTS_WITH=<file of the base> \
  go test ./scan/cli -run TestCompareDeclaredFacts -count=1 -v
```

## 8. Execution sequence

1. **The base.** Run the whole suite and `TestCompareDeclaredFacts` on the samples of 04 at the base. Keep both.
2. **Run it** ([D-4](#d-4--the-tests-of-04-that-state-the-old-behavior)): take the seven names out, run the
   suite, list what fails. Stop if a test from before 04 fails.
3. **The first failing test of the new behavior:** `TestTwigFactInRecord`, case "no lock", with its new
   expectation. Then `TestTwigMissGap`.
4. **The sentence of a reason** in `analysispacks`, with its test.
5. **The gap** ([D-2](#d-2--which-record-gets-the-gap), [D-3](#d-3--the-text-of-the-gap)): the field, the
   layout, `settle`.
6. **The other tests of 04,** as the table of D-4 says.
7. **The mutation checks.**
8. **The list** ([D-5](#d-5--the-records-that-leave-protected)), compared with the count of 04.
9. **The documents:** the Twig page, the entry of the list of known exceptions, the design in
   `.zazz/architecture/` with the measured result, the results page, the two indexes.
10. **The two issues:** for the limit "a reason through a name", and for the names of `apply`
    ([D-6](#d-6--the-names-that-stay-in-apply)), each with examples that were checked with the scanner
    ([a known gap has an issue](../../../standards/project-preferences.md#specifications-and-review)).
11. **The draft pull request** to `scan-declared-facts-04-twig-lock-proof`: the alert first, then the
    invariants, the list of records, the evidence of each criterion, the mutation list and the count of
    `tools/prsize` beside the estimate.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] The start gates hold: the count of 04 and the owner's decision 7 are in the run log.
- [ ] The result of the first run (step 2) is in the run log.
- [ ] Criteria 1 to 17, with 4a to 4c, hold, each with its evidence in the pull request.
- [ ] Classes A, B and C of the list equal the count of 04. The owner saw the list, with every class.
- [ ] Every mutation check was made and is listed.
- [ ] `go test ./scan/... ./agent/... -count=1`, `go vet` and `gofmt -l` are clean. Markdown lint and the
      documentation guard pass.
- [ ] The diff has the files of section 3 only. The count stands in the pull request beside the estimate.
- [ ] The two issues are filed and linked: a reason through a name, and the names of `apply`.
- [ ] The pull request is a draft with the alert as its first line. Both indexes name the state.
- [ ] A reviewer that did not write the code finished its passes, and no finding is open.

## 10. Open questions

**OQ-1, for the owner: decision 7,** with the count of 04 in all its classes. *Recommendation:* the plan's.

**OQ-2, for the owner: classes B and C.** Without a bound row a record can lose its context while it stays
`unknown`, and a raw record can be shown in the context of HTML text although it stands in a script
([D-5](#d-5--the-records-that-leave-protected)). *Recommendation:* accept both with decision 7. The context that
is shown before 05 rests on the same unproven name as the credit does. Keeping it would mean two rules for one
name.

**OQ-3, for the owner: the names of `apply`** ([D-6](#d-6--the-names-that-stay-in-apply)). After 05,
`{{ q|url_encode }}` and `{{ q|number_format }}` still credit the field's own value by the spelling, in a project
without a lock file, and `{{ q|length }}` still has no record. *Recommendation:* 05 leaves `apply` as it is, and
`apply` is listed in part 1 of the known exceptions, with an issue. Its names fit the kinds `writes`,
`carries` and `independent`, and a deliverable of its own moves them, name by name, with its own count. The
other way is to let `apply` ask the lookup for these names in 05. Then 05 withdraws more credits than the
count of 04 shows, and the thirty other names of that function still credit by spelling.

**Settled by the plan:** the gap names the package, from the miss detail of 01. "A reason through a name" is a
stated limit of [S4](implementation-plan.md#s4--a-miss-is-never-silent), and 05 files the issue for it.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "05", appended and never rewritten: the standards
checked, the owner's decision 7 with the count it was made with, the result of the first run, each phase with
its commit, the mutation checks, the list of records, deviations, the reviewer's reports, each agent with its
model.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 05 of the initiative "Declared facts" in the Zazzles repository.
Worktree: scan-app-iteration. Branch: scan-declared-facts-05-twig-names-leave, started from the tip of
scan-declared-facts-04-twig-lock-proof. Verify the path, the branch and git status first.

Contract: .zazz/specifications/initiatives/scan-declared-facts/05-twig-names-leave-the-reader.md. Read it end to
end, then section "05" of .zazz/ephemeral/scan-declared-facts-run-log.md, then what its section 1 names, with
contract 04 and its results page. .zazz/standards/design-principles.md is required reading: its four principles
and five questions bind this work. You have not read the proposal. The contract links what you need.

1. Stop unless the run log has the count of 04 and the owner's yes to decision 7.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Step 2 of section 8 comes first: take the seven names out and run the whole suite. If a test that existed
   before 04 fails, stop and report. Do not edit it.
4. Then work through section 8 in order, test first.
5. Keep no list of the seven names in the reader. Give twigWrite no field. Carry nothing through the data of a
   template name.
6. No record may be lost, none may move toward Protected, and a raw record keeps the protection raw. Do not
   change apply in twig_functions.go.
7. List every record whose protection, context or gaps differ from the base, with its class, and compare
   classes A, B and C with the count of 04. Stop on a difference.
8. Halt on any condition of section 5, and tell the lead of the initiative.
9. Any agent that you start gets an explicit model, and its description starts with the model in brackets,
   such as "[sonnet] record lister". Do not use Fable for an agent unless the lead of the initiative says so.
   List every agent with its model in the run log and in your report.
10. Run the mutation checks of section 7 and the checks of section 9. Make no paid request and no download.
11. Open a draft pull request to scan-declared-facts-04-twig-lock-proof. Its first line is the test change
    alert, with the table of D-4 below it. Do not merge. The review is done by another agent (model: Opus), in
    at least two passes.
```

## 13. Implementation and review change log

No changes recorded.
