# Audit remediation planner 03 — The plan's page, stage 1

**Worktree / branch:** `audit-remediation-planner` · `planner-03-page`
**Feature:** [Audit remediation planner](index.md), slice 03 of the
[implementation plan](implementation-plan.md#the-specifications)
**Milestone:** none assigned; the plan names release 1.0.0 as the target
**Deliverable:** `remediation-plan.html`, drawn from the plan's record, and the values that the record needs for it
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one deliverable, one branch, one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Opus) · **State:** being built since 2026-12-29 on top of 02, which is not merged yet
([#903](https://github.com/zazzcode/zazzles/pull/903)); draft pull request [#928](https://github.com/zazzcode/zazzles/pull/928)
**Run log:** `.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "03" · **Tracking:** the run log only
**Implementation:** one lead; [section 5](#5-agent-implementation-rules) says what it may delegate

**Changed on 2026-12-29:** [03b](03b-page-form.md#what-ends-of-contract-03) replaces the form of the page: the sections, the
words of the recommendation and the pictures. All else here holds.

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions): [who writes it](#d-1--who-writes-the-page-and-from-what) ·
[`beside`](#d-2--what-the-record-gets-for-the-page) · [the sections](#d-3--the-page-section-by-section) ·
[open](#d-4--what-an-open-value-prints) · [states](#d-5--the-states) · [recommendation](#d-6--the-recommendation) ·
[pictures](#d-7--the-pictures) · [styling](#d-8--styling-and-accessibility) · [references](#d-9--references) ·
[later](#d-10--places-for-later-slices) · [Against the accepted page](#against-the-accepted-page) ·
[Disagreements](#where-the-sources-disagree) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in the code at `6f7de7973`. *Accepted page*: taken from the page made by
hand. *Trial*: the sketch of 2026-12-28 did it on the saved outputs of step 0 ([what the trial is](#the-trial)).
*Of 02*: taken from [specification 02](02-record-in-the-bundle.md), as it was built. Anything else is a decision of this
page.

## 0. Capability

### Why we need this

After 02 the plan is one JSON file. The owner who merges cannot read it. In `vuln-nextjs` the owner still sees "The plan
covers all 10 affected copies" in `report.html`, and not that three of the ten depend on forced versions, that two steps
are a major upgrade, or that there is a place to stop before it.

### What changes

Every command that writes the record also writes `remediation-plan.html` beside it. The page follows the sections, order,
labels and colors of the [accepted page](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html).
Where the record has no value, the page says so and why. For `vuln-nextjs` it opens with (*trial*):

```text
One recommended plan with one option: a place to stop below the major upgrades.
You decide how far up to merge.
First place to stop · Option A (derived)      Not worked out for this part alone. Audit credits 4 affected copies.
Second place to stop · Option B               10 of 10 affected copies cleared, with the 2 forced versions
Needs your word                               2 forced versions
Major upgrade                                 2 steps leave their version line. You approve them by merging.
```

This is [checkpoint 2](implementation-plan.md#the-checkpoints): the plan stands in `report.html` and on the page.

## 1. Required reading

- This page, then the plan: [the design](implementation-plan.md#the-design-in-a-few-rules),
  [data change trace](implementation-plan.md#data-change-trace), [checkpoints](implementation-plan.md#the-checkpoints).
- [Specification 01](01-plan-record-and-order.md): [the record](01-plan-record-and-order.md#d-1--the-record),
  [open](01-plan-record-and-order.md#d-2--what-open-means), [the function](01-plan-record-and-order.md#d-3--the-one-function),
  [the hand records](01-plan-record-and-order.md#the-records-written-by-hand).
- [Specification 02](02-record-in-the-bundle.md): [who writes the record](02-record-in-the-bundle.md#d-1--who-writes-the-record-and-when),
  [the proof](02-record-in-the-bundle.md#d-4--how-validate-proves-it), [the schema](02-record-in-the-bundle.md#d-6--the-published-schema).
- The [accepted page](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html), opened in a browser,
  and the mockup of one stack with two places to stop, which the [approved pages](mockups/README.md) replaced on 2026-12-29.
- [Java requirements](java-requirements.md#the-page), rows 3, 5, 8, 10 to 14 and 16.
- [What a page at stage 1 can state](../../../evaluation/audit-remediation-planner-step-0.md#q6-what-a-page-at-stage-1-can-state).
- [Owner's decisions, D-1 and D-2](../../agent/owner-decisions.md#the-entries-d-1): what "needs your word" means.

| Standard | What it governs here |
|---|---|
| [Design principles](../../../standards/design-principles.md) | One rule for every ecosystem; the five questions |
| [HTML reports](../../../standards/html-reports.md) | Colors, contrast, offline use, print, script-free reading |
| [Code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md) | Packages; mutation checks; existing tests stay |
| [Spec hygiene](../../../standards/spec-hygiene.md), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | This contract, the count, the review |
| [Docs hygiene](../../../standards/docs-hygiene.md), [Markdown structure](../../../standards/markdown-structure.md) | The new guide |
| [Agent execution](../../../standards/agent-execution.md), [project preferences](../../../standards/project-preferences.md) | The session; models and review roles |

Before writing code, look the file list of section 3 up in the [index](../../../standards/index.yaml) again.

**Code to trace** (*code*)

| Question | Where |
|---|---|
| Who writes `report.html` | `renderAt` in `audit/cli/evidence_output.go`. It has three callers: the publisher of `run`, `ingest` and `enrich` (`audit/cli/manifest.go`), `writeFindingsBundle` (`audit/cli/enrich.go`, a bundle without `raw/`) and `reportCommand` (`audit/cli/report.go`) |
| Which names a bundle owns | `managed`, `publish` in `audit/cli/output.go`. `publish` rolls back when a name is missing that its list of optional names does not hold |
| How the report is one safe file | `audit/internal/report/html.go`: `html/template`, embedded CSS, a content security policy with the hash of one script. The page of a comparison, `comparison_evidence.html`, has the same policy and no script |
| How a test proves it | `TestReportNoExternalResources`, `TestReportHostileText` in `audit/internal/report/report_test.go` |
| What the two products share | `internal/reportview`: `Styles()` (`base.css`) and the templates `icon` and `brand` |

## 2. Invariants

1. **The page is a function of the decoded record.** It reads no other file, no clock, no network and no setting.
2. **The page states nothing that the record does not hold.** An open value prints "not known" or "not worked out",
   the reason and where to look.
3. **Every number names its unit, and no number adds two units.**
4. **Nothing is cut, neither a list nor a text.** Long lists fold. When the saved data itself was cut, the page prints how
   many are missing, or that something is.
5. **The page never says that the Agent prepares, opens or built something of this plan.** Everything is "planned". What
   the Agent does today stands in three places only: the text of checkpoint 2, the
   [sentence beside each of the two marks](#what-the-agent-does-with-a-mark-today) that ask for a word, `forced_version` and
   `runtime`, and the line below the tree that points to those sentences. Each is true while it stands there.
6. **No ecosystem's name decides anything** in the page or in the shared package. The name is printed as a label.
7. **No byte changes in `report.html`, `digest.md`, `summary.md` or `run.json`,** and none on the console, except when a
   page could not be drawn.
8. **A page that cannot be drawn costs the page and nothing else** ([decision P](implementation-plan.md#decisions-for-the-owner)).

## 3. Scope

**Review shape: one pull request.** The values in the record and the page that shows them are judged together.
*Rejected:* a slice for the values alone; nobody can see whether they are enough.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks | `stage` after its merge |
|---|---|---|---:|---|---|---|
| 03 | `planner-03-page` | `planner-02-bundle-record` | 46 | 02 reviewed, and not merged; the decisions that [block 03](implementation-plan.md#answer-before), all confirmed | Criteria 1 to 27 | Checkpoint 2: the plan in both places |

**The stack is the owner's permission of 2026-12-28:** the owner does not merge during the run, so 02 stands on 01's reviewed branch
and 03 on 02's (run log, "Owner's answers"). 01 is merged since ([#890](https://github.com/zazzcode/zazzles/pull/890)). When 02 is
merged, the base of 03 becomes `stage`.

The number is a sketch: `tools/prsize` counted a throwaway repository with the paths below, 38 counted, 13 fixtures and
one mirror. Added by hand since: `audit/cli/plan_output.go` and three fixtures in review pass 1, `audit/cli/manifest.go` in
review pass 2, six guides in review pass 3. **46 counted, 16 fixtures, 1 mirror.**

| Path | | Reason |
|---|---|---|
| `internal/planpage/page.go`, `view.go`, `words.go`, `groups.go`, `decide.go`, `picture.go`, `rows.go`, `warnings.go`, `stays.go`, `page.html`, `page.css` | New | The page: `Write(w io.Writer, r remediationplan.Record) error`. `groups.go` names the pull requests; `decide.go`, `picture.go`, `rows.go` and `warnings.go` are sections 1 to 4; `stays.go` is section 5 and the references |
| `internal/planpage/page_test.go`, `states_test.go`, `values_test.go`, `words_test.go`, `made_test.go`, `numbers_test.go`, `lists_test.go`, `recount_test.go`, `retell_test.go`, `random_test.go`, `testdata/records/` | New | Section 7; one record for each sample. `made_test.go` has the made-up plans. `numbers_test.go` (sections 1 to 3) and `lists_test.go` (4 to 7) tell the whole page a second time from the record, with the numbers of `recount_test.go` and the texts and the tree of `retell_test.go`; `random_test.go` makes records at random |
| `internal/remediationplan/beside.go`, `beside_test.go` | New | The types of [D-2](#d-2--what-the-record-gets-for-the-page) and their check |
| `internal/remediationplan/recommend.go`, `recommend_test.go` | New | The rule of [D-6](#d-6--the-recommendation) |
| `internal/remediationplan/record.go`, `check.go` | Modified | The optional fields; `algorithm` 2; `Record.Check`, which the page asks before it draws |
| `internal/remediationplan/saved.go` | Modified | The strict reader refuses `null` for `run` and `beside`, as the published schema does (review pass 2, finding 2a-3). Nothing else of the reader changes. Outside the first file table; [waits for the owner](#what-waits-for-the-owner) |
| `internal/remediationplan/testdata/records/` | Modified | One number in each of five files, only if the owner approves it ([OQ-3](#10-open-questions)). Not changed |
| `internal/remediationplan/build_test.go` | **Modified, existing test** | Thirteen names in the list of closed sets of `TestDraftSchemaHasTheFieldsOfTheTypes`; no expectation. One line in `handRecord` ([approved](#what-waits-for-the-owner)) |
| `audit/cli/query_test.go` | **Modified, existing test** | One line in `TestQueryGoldens` ([approved](#what-waits-for-the-owner)) |
| `internal/remediationplan/testdata/`, 01's draft schema | Modified | The optional fields. 02's `TestPublishedPlanSchemaIsTheDraft` keeps it equal to the published schema ([OQ-3](#10-open-questions)) |
| `audit/testdata/remediation-plan/expected/2/` | New | The record's bytes under algorithm 2, beside those of 1 ([02, D-4](02-record-in-the-bundle.md#what-guards-the-number)). No file of 02 changes |
| `audit/internal/plansteps/beside.go`, `found.go`, `beside_test.go`, `found_test.go`, `severity_test.go`, `random_test.go` | New | Fills the values from the rows, `remediation.json` and `findings.json`. `found.go` reads `findings.json` and has the one key by which a finding is joined; it is a split of `beside.go` for its size. `severity_test.go` holds the record's severities to those of the rows. `random_test.go` makes projects at random and counts the adapter's values a second time, copy by copy |
| `audit/internal/plansteps/plansteps.go`, `audit/cli/plan_output.go` | Modified | Calls it; one more typed fact of the ecosystem, `ReleasePage` |
| `audit/internal/model/ecosystems.go` | Modified | One column, `ReleasePage` ([D-9](#d-9--references)) |
| `audit/internal/model/reason_text.go`, `audit/internal/report/recommendations.go` | New, modified | `candidateReasonLabel` moves to `model`, so that the record and the report use one text. Same output |
| `audit/cli/plan_page.go`, `plan_page_test.go`, `plan_beside_test.go` | New | Decodes the written record, draws, and says why a page is missing. `plan_beside_test.go` holds the list of exploited advisories and an alias through the real commands |
| `audit/cli/evidence_output.go`, `output.go`, `manifest.go`, `enrich.go`, `report.go` | Modified | The call, the new name in the lists, and the notice on its way to `finishWith`: `renderAt` gets the summary that the command prints and adds the notice to its lines about the plan. `publishWith` in `manifest.go` is its caller for `run`, `ingest` and `enrich` |
| `audit/schema/zazzles.audit.remediation-plan.v1.schema.json` and its copy in `docs/audit/schema/` | Modified | The optional fields |
| `docs/audit/guides/remediation-plan.md` | New | [The guide](#the-user-guide) |
| `docs/audit/guides/results.md`, `recommendations.md`, `docs/audit/README.md`, `docs/remediation/README.md`, `docs/audit/reference/records.md`; on the files of a run `docs/audit/how-it-works.md`, `docs/audit/reference/commands.md`, `reference/rules/evidence.md`, `reference/manifest.md`, `docs/audit/guides/troubleshooting.md`, `guides/ci.md`, `docs/audit/query.md`, `findings-schema.md`, `docs/automation.md` | Modified | A pointer each; the new fields; the page beside the record |
| `.zazz/standards/html-reports.md`, `index.yaml` | Modified | The rule of [D-8](#d-8--styling-and-accessibility); the path `internal/planpage/` |
| `.zazz/architecture/README.md`, this page, both indexes | Modified | Package map; state |
| `.zazz/architecture/sca-design.md`, `audit/cli/digest_output.go` | Modified | One line each: the list of a run's files gets the page, and a comment says that a missing page sets the same flag as a missing record. Found at the build and added by the lead; [waits for the owner](#what-waits-for-the-owner) |
| `audit/cli/safety_test.go` | Modified | One added name, `internal/planpage`, in the list of packages that Audit may import (`TestNoForbiddenImports`), under the owner's approval of names in lists |

The diff touches these paths and nothing else. Compare by full path: two packages have a `random_test.go` and a `beside_test.go`.

**Guides on the files of a run.** Where a guide names `remediation-plan.json` as a file of the folder, as an output of a
command, as a name that `--replace` owns or as a cause of exit 3, 03 adds the page there. These guides are among those that
02 changed; after 02 a text search under `docs/` for that name and for "exit 3" finds any other. Known now, all under
`docs/`: `audit/how-it-works.md`, `audit/reference/commands.md`, `audit/reference/rules/evidence.md`,
`audit/guides/troubleshooting.md`, `audit/guides/ci.md` and `automation.md`. One more that the search finds is in the scope:
it is logged and counted, and is no halt.

**Out of scope**

- The plan's section in `report.html`, the rows in `digest.md` and `summary.md` (05). A link from the report to the page.
- Any text under `agent/` (04, 06). The published samples (05c).
- A second evaluation, counts for a part, new advisories, whether A leads to B (07). Held decisions with their entries
  (08). Notes and stage 2 (09). The plan's pull request (10).
- A command that draws the page alone, a script on the page, a view selector, a dark theme. Java, Maven, Gradle.

**How we know that nothing else changes** (*code*, read and not run). `audit query validate`, the Agent's capture and its
comparison read named files and not a folder. `sameRun` in `audit/cli/maven_replay_test.go` compares every file of a run
with its replay; the page is in both. `TestLargeGraphBundleBudget` limits a whole bundle to 10 MB; the largest page of the
trial has 58 KB. The other tests of `audit/cli/` that walk a folder look for secrets or walk their input. Criterion 22
proves it with the full run.

## 4. Decisions

### D-1 — Who writes the page, and from what

**Decision.** `renderAt` writes `remediation-plan.html` at the top level of the bundle, after the record of 02 is in the
staged folder. It reads that file back, decodes it with 02's strict reader and calls `planpage.Write`. So `run`,
`ingest`, `enrich` and `report` write the page, and no other command does. One page for a repository, with a part for
each project in the record's order.

- **The page follows the record.** Written with it, taken away with it, left with it. When 02 takes an older record away,
  the older page goes too. When `report` runs without `raw/`, 02 leaves the record as it is and stages none; the page is
  then left as it is too, and its name is not in the list that `report` gives to `publish`. No page is drawn from a
  record that this run did not make. The console notice is 02's.
- **A page that cannot be drawn does not stop the publish.** It is not written, and an older one is taken away. The record,
  the report and all other files are published. Standard error has one line, `plan page: not written: ` and the error, and
  **the command ends with exit 3**, as for a record that could not be written
  ([02, D-1](02-record-in-the-bundle.md#when-it-cannot-be-made), with what the commands do today). *Why:* the page is the
  least of the outputs. A sentence that is missing for one code must not cost the findings of a run that took a minute and
  the network. *Rejected:* an error of the command, as for `report.html`.
- **The line about the page is the last on standard error,** directly after 02's lines about the plan. When the record itself
  is missing there is no page either, and only the record's line is said.
- **A page that was drawn and that the disk refuses ends the command,** as every other staged file does
  ([02, D-1](02-record-in-the-bundle.md#when-it-cannot-be-made)): `audit: operation failed: `, exit 3, and nothing is
  published. An older folder stays whole, with its older page.
- **The console stays as it is otherwise.** It prints the path of `report.html` only, until 05 changes that line.

**Why read the file back:** the page in the run and the page from the file are then one path, and cannot differ.
**Why `internal/planpage` at the module root:** the Agent draws stage 2 with the same code (09) and cannot import
`audit/internal/`. For the same reason the compiler refuses an import of Audit's data here. *Rejected:*
`audit/internal/report`, which has every other file of the run within reach.

*Of 02:* the record is written before `renderAt` runs, wherever a command writes one, and `remediationplan.Decode` is the
strict reader. If 02 is built in another way, the call moves; the rule stays.

### D-2 — What the record gets for the page

[01](01-plan-record-and-order.md#fields-that-are-there-for-a-later-slice) owns the shape of the record and the rule by
which it grows. **This section owns two optional objects.** Rules R1 to R14 of 01 never read them, so they can change no
place, unit, order or count.

The tables have the form of [01, D-1](01-plan-record-and-order.md#d-1--the-record). "Req." means that the key is always
written when its object is there. A list is `[]` when it is empty. **`null` has one meaning: the saved data does not have
the value.** The page then prints "Not known". It needs no open entry, because the reason would always be that one. What
is open for another reason has an entry in the project's `open`, as in 01. **An address** is saved when it is absolute, `http`
or `https`, and without a user name. Any other is `null`. The page links only `https` ([D-9](#d-9--references)).

**`run`**, at the top of the record. Read by section 6 and the header.

| Field | Req. | Type | Meaning |
|---|---|---|---|
| `assessed_at` | Yes | Time, or `null` | `candidate_assessed_at` of `run.json`: when the evidence for the recommendations was assessed. `null` when the run had none |
| `audit_version` | Yes | Text | The version of Audit that made the run. The build that wrote the record is `identity.build` |
| `scope` | Yes | `all`, `prod` or `dev` | The scope of the run |
| `sources` | Yes | List of `name`, `statuses` (texts) | The advisory sources that the run selected, each with [the states that Audit saved for the advisories](#what-the-words-about-the-run-rest-on). `statuses` is `[]` when none is saved |
| `limits` | Yes | Texts | The limits of the run, in Audit's words |

*Why not `generated_at`:* `ingest --raw` writes a new one, so a run and its replay could not give equal records (criterion
2 of 02). *Trial of 02:* `candidate_assessed_at` was equal in four of four replays. A replay also keeps the saved
`audit_version` (*code*, `normalize` in `audit/cli/manifest.go`).

**`beside`**, in each project. "Read by" names the section of the page, or the slice that reads the field too.

| Field | Req. | Type | Meaning | Read by |
|---|---|---|---|---|
| `severity` | Yes | List of [rows](#the-objects-of-beside) | One for `today` and one for each entry of `ends`. `[]` without affected dependencies | 1, 2; `Recommend`; 10 |
| `stays_open` | Yes | List of [lines](#the-objects-of-beside) | What stays open, and why. `[]` without a plan | 1, 5; 10 |
| `exploited` | Yes | `list` ([`read` or `not_read`](#when-the-list-counts-as-read)), `entries` | The advisories on the known-exploited list | 4; 10 |
| `limits` | Yes | `state` (`complete` or `partial`), `reasons` (list of `code`, `text`); or `null` | Whether the planner reached a limit. `null` when nothing was evaluated | 4 |
| `judged_on` | Yes | `name`, `line` (text or `null`), `is_today` (`yes`, `no`, `not_known`); or `null` | The runtime on which the plan was worked out. `null` when no runtime was looked at | 1 |
| `support` | Yes | List of [entries](#the-objects-of-beside) | The end of support for each runtime | 1, 4, 7 |
| `release_age` | Yes | `state` (`applied`, `not_applied`, `not_known`), `minutes` (number or `null`), `source` (text or `null`), `passed_over` (list of `package`, `version`), `new_unchecked` (true or false) | The minimum age, the releases that were passed over as too young, and whether new packages went unchecked | 4 |
| `targets` | Yes | List of `place`, `step`, `package`, `version`, `published` (time or `null`), `url` (address or `null`) | Each release that a step writes. `place` and `step` name it, because an ID is unique only within its place | 3, 7 |
| `fit` | Yes | List of `code`, `text` | The planner's own facts on versions that a library did not ask for | 4 |
| `pins` | Yes | List of `package`, `today`, `fixed` | Only without an order: a pinned package and a release with a fix. Else `[]` | 1 |
| `checks` | Yes | `done`, `not_done` (texts) | What was checked and what was not, in the planner's words | 6 |

#### The objects of `beside`

| Object | Field | Type and closed set |
|---|---|---|
| A row of `severity` | `at` | `today`, `common`, `option_a` or `option_b`: the `place` of the end |
| | `critical`, `high`, `moderate`, `low`, `unknown` | Numbers, in the unit of `affected` |
| A line of `stays_open` | `source` | The ID of the row, or the location in `plan.remaining` |
| | `packages`, `packages_more` | List of `name`, `version`, `count`; how many the saved list left out |
| | `count`, `severity` | A number; the worst of the five words above |
| | `advisories`, `advisories_more` | List of `id`, `url` (address or `null`); how many the saved list left out |
| | `reason` | `code`, `text` |
| | `way` | `action`, `package` and `target` (text or `null`), `text`. **`action`:** `upgrade`, `refresh`, `override`, `replace`, `blocked` or `none` |
| | `open_at` | The places of the ends at which it is open |
| An entry of `exploited` | `id`, `url`, `package`, `version` | Texts; `url` can be `null` |
| | `at` | List of `place` and `state` (`cleared`, `open`, `not_known`), one for each entry of `ends`; `[]` without a plan |
| An entry of `support` | `runtime` | The ID in `runtimes`, or `null` when no raise is planned |
| | `name` | Text |
| | `today`, `suggested`, `fallback` | Each `line`, `status` (`supported`, `ending`, `eol`, `unknown`) and `end` (a day `2027-04-30`, a month `2027-04`, or `null`); or `null` |
| | `declared_in` | Repository paths |
| | `schedule_url`, `schedule_read` | The address of the schedule and the day on which it was read, or `null` |

#### When the list counts as read

**`read` rests on proof that a source was read, and never on the word of a state alone.** A word can be saved without what it
seems to say: the shared cache also keeps a "not found", and an offline run then says `cached`. A state of `fetched` or
`cached` is needed too, but it is not enough.

Audit asks the known-exploited list by CVE. The CVEs of an advisory are those among its IDs, its aliases and the ID of its OSV
record. `exploited.list` is `read` only when each advisory of the project has one of these proofs:

| The advisory | Proof | Why it is one |
|---|---|---|
| Has CVEs | Each CVE has an entry in `enrichment.kev` with a `catalog_version` | Only a catalog that was read gives a version. After a "not found" the entry has an empty one |
| Has none | `enrichment.osv` is there, the state of the list is `not_applicable`, and the run asks the list | Only a record that was read, and that names the advisory, is saved there. After a "not found" there is none |

Else it is `not_read`, also for a state that the code does not know and for a project without an advisory. So `not_read` says
that the list is not known to have answered **for every advisory**. It can have answered for some, and `entries` has what it
listed. The proof covers the CVEs that the saved data names. When OSV failed, a CVE that only OSV knows is not among them.
Nor is one that only the record of an alias names: Audit reads that record for its releases and does not save its CVEs.

#### What the words about the run rest on

**A word about the whole run never stands for what a source or a check did.** Where the proof is missing, nothing is claimed.

| Value | Saved or concluded | What it rests on |
|---|---|---|
| `run.assessed_at`, `run.audit_version`, `run.scope`, `run.limits` | Saved | The same values in `run.json` and `findings.json`. `null` when no time is saved |
| `run.sources[].name` | Saved | The sources that the run selected |
| `run.sources[].statuses` | Saved | `enrichment.status` of each advisory of the run, each state once and sorted, with or without recommendations. `advisory_details` is not read. `failed`, `not_found` and `skipped` are written as `unavailable (…)`. A state is Audit's word for the lookup: `cached` can also stand for a saved "not found" |
| `exploited.list` | Concluded | [The proofs above](#when-the-list-counts-as-read) |
| `limits.state` | Saved | `candidates[].status`: only `computed` is `complete`. `null` when nothing was evaluated |
| `release_age.state` | `applied` is saved, the others are concluded | `applied`: `candidates[].release_age`. `not_applied`: the project was evaluated and has no such record. The evaluator writes one whenever it applies a minimum, since the first version that has a minimum. `not_known`: nothing was evaluated |
| `checks` | Concluded | [The table below](#what-checks-says). "The installed versions were compared" needs a project that did not fail and of which no limit of the run leaves something unchecked |

#### How a finding is joined

A finding can name a package by an alias. What stays open is tied to its finding by the same key that counts it as affected:
`record` of the installed copy, or the name and version of the copy where there is none. An exploited entry has the finding's
name, and a line of `stays_open` has the name of the copies. When the copies give no finding for a package that stays open, or
more than one, then:

- The line's advisories are not complete. `open` gets an entry about `beside.stays_open` with `list_cut`, and `look` names the
  package.
- No exploited entry is `cleared`: it is `open` where that is known, and else `not_known`.

`cleared` needs three things: the version is counted today, all that stays open is known, and no installed copy that can be of
this version has a status other than `affected` or `clear`. Audit did not judge such a copy. It can lack the finding's key, so
it is also known by the name of the finding's other copies, and one without a version can be any version of its package.

#### What `checks` says

The sentences follow from what the run saved, not from the ecosystem. "Not done" always has that the project installs, builds,
runs or passes its tests, except for a project that was not audited.

| State | Done | Not done, besides |
|---|---|---|
| `project_not_audited` | Nothing | The packages of this project |
| `nothing_affected` | Compared with the advisories | |
| `recommendations_not_computed`, `evaluation_unsupported` | Compared | Which releases clear them |
| `no_step_found` | Compared; looked for releases | |
| `evidence_incomplete` | Compared | A whole search for releases |
| `pins_without_order` | Compared; looked for releases | What must move together |
| `plan_not_placed`, `digest_unbalanced` | Compared; the steps judged together, and those after the plan | In which order the steps can be merged; the two of a plan |
| A plan | The same | What a part clears alone; who publishes the build of a runtime |

A project can fail and keep the findings of a part of its audit. "Compared" is then "Installed versions were compared with the
advisories.", and "Not done" begins with "That every installed version was compared: a part of this project's audit failed."
The same limited sentence stands when a limit of the run leaves something of the project unchecked. "Not done" then names it in the
words of the digest, before the rest: "The packages that the listed ones bring in, if the requirements files do not list them."

"Judged together" needs a plan that moves a package, and "judged after that plan" a next step for a copy that stays open. With
`digest_unbalanced` and no such plan, the search is said as for the two reasons above it.

**Where the adapter gets each** (*code*, *trial*)

| Field | From |
|---|---|
| `severity` | Rows: affected copies joined with `findings.json`, minus `clears.by_band` of the rows. Plan actions: `covered` and `remaining` |
| `stays_open` | `residual` of the declared rows and the `residual-group` records; `plan.remaining` for plan actions. `way.action` puts Audit's words into the six: `bump`, `major`, `parent-led`, `parent-upgrade` and `manifest-edit` are `upgrade`; `refresh-in-range` is `refresh`; `owner-override` is `override`; `upgrade-blocked` is `blocked`. A word without a place in the six fails criterion 25 |
| `exploited` | `enrichment.kev` with `listed` and `catalog_version`; the advisory's IDs, `enrichment.aliases` and `enrichment.osv`; the states of both sources; the sources that the run asks |
| `limits` | `candidates[].status` (`computed` is `complete`), `reasons` |
| `judged_on`, `support` | `candidates[].runtime` (`evaluated`, `current`, `recommended`, `fallback`, `schedule`), `findings.runtimes` |
| `release_age` | `candidates[].release_age`, `evaluated[].held` with `release_too_new` |
| `targets` | `target.published` of a declared row; the pattern of [D-9](#d-9--references) |
| `fit` | `unmet_peers`; the `conflicting_dependency` of a blocked step |
| `pins`, `checks` | `candidates[].groups`; fixed sentences of Audit's planner; the project's limits in `findings.json`, in the words of the digest |

**One project, written by hand.** Four affected copies, three of them cleared at the end; the names are made up.

```json
"beside": {
  "severity": [
    {"at": "today", "critical": 1, "high": 2, "moderate": 1, "low": 0, "unknown": 0},
    {"at": "option_b", "critical": 0, "high": 1, "moderate": 0, "low": 0, "unknown": 0}
  ],
  "stays_open": [{
    "source": "dep:package.json:old-template",
    "packages": [{"name": "old-template", "version": "1.3.0", "count": 1}], "packages_more": 0,
    "count": 1, "severity": "high",
    "advisories": [{"id": "EXAMPLE-0001", "url": null}], "advisories_more": 0,
    "reason": {"code": "no_clearing_release", "text": "No release clears it."},
    "way": {"action": "replace", "package": "old-template", "target": null, "text": "Replace the package."},
    "open_at": ["option_b"]
  }],
  "exploited": {"list": "read", "entries": []},
  "limits": {"state": "complete", "reasons": []},
  "judged_on": {"name": "node", "line": "24", "is_today": "yes"},
  "support": [{
    "runtime": null, "name": "node",
    "today": {"line": "24", "status": "supported", "end": "2028-04-30"}, "suggested": null, "fallback": null,
    "declared_in": ["package.json"], "schedule_url": null, "schedule_read": "2026-12-12"
  }],
  "release_age": {"state": "applied", "minutes": 1440, "source": "default", "passed_over": [], "new_unchecked": false},
  "targets": [{
    "place": "option_b", "step": "dep:package.json:oak-forms", "package": "oak-forms", "version": "5.0.2",
    "published": "2026-10-08T18:26:16Z", "url": null
  }],
  "fit": [],
  "pins": [],
  "checks": {"done": ["All steps were judged together."], "not_done": ["That the project installs or runs."]}
}
```

**`text` comes from the planner.** The page has words for the closed sets of 01 and of this section, and none for Audit's
codes. A later planner, such as Java's, brings its own, and the page does not change (rows 11 and 14). **The price:** these
texts are bytes of the record, so correcting a word of Audit's planner raises `algorithm`. The test of 02 says so.

**The check.** It refuses each value that the published schema refuses: a word outside its closed set, a number below its
least value, an end of support in another form, and `null` for `run` or `beside`, which are left out when they are not there. Then it adds. The rows of `severity` add up to `affected`, and to affected minus cleared at each end. The counts of
`stays_open` that are open at an end add up to the same number. Each entry of `targets` names a step of the plan by
`place` and `step`. Each entry of `exploited` has one state for each entry of `ends`, and none without a plan; its
package need not stand in a step, because it can stay open. **When one of these does not hold, the project keeps its
plan and has no `beside`:** its `open` gets an entry with `about` `beside`, the reason `beside_not_balanced` and the
failed sum in `look`. The other projects keep theirs. *Trial:* both sums held for all eight projects with a plan in
seven bundles, from 6 to 182 affected.

**Text is cleaned by the writer, and never cut** (invariant 4). `audit/internal/plansteps` passes every text of `run` and
`beside` through `model.CleanTextUnbounded`. It takes out characters that do not print and absolute local paths, and has no
limit of length. **Two kinds of values are not cleaned.** Identifiers must match another value and are kept as they were
saved: `stays_open[].source`, `targets[].step`, `support[].runtime`. Addresses have their own rule, above: `url` and
`schedule_url`. A record over the size limit of 02 is not written, and the command says so with exit 3. The page escapes everything again and removes characters that do not print, because a record can come
from a file.

**`algorithm` becomes 2.** `algorithm` goes up whenever the same saved evidence gives other bytes, also for a new optional
field ([01, D-6](01-plan-record-and-order.md#d-6--what-makes-a-new-version)). Then a record of 02's build is "valid with a
notice" and `audit report` writes it new, and it is not a `plan_mismatch`
([the order of the checks](02-record-in-the-bundle.md#d-4--how-validate-proves-it)).

### D-3 — The page, section by section

The header, the box and sections 6 and 7 stand once. Sections 1 to 5 stand in each project's part, under the heading
"Project `dir` (ecosystem)" and the line "Every number in this part counts affected copies that Audit found, where it names nothing else."
(or "affected packages").
With more than one project, a table under the box lists them: project, plan in words, affected, cleared. It has no sum. The line on
the unit stands in every part that has a number, also in one without a plan.

**When a saved count of 0 is no zero.** Of the nine reasons for no plan only `project_not_audited` says that nobody counted. The table then
says "not known: Audit did not audit this project", and the part has no count. For the other eight the project was audited, so its
count is real: `nothing_affected` is a real zero, and with the rest something is affected. A count without a value prints "not worked out" in the table, and
in the part "Not known: how many are affected today was not worked out." The count of an end can be larger than that of today, when the
two were taken in two ways. Then the end has its count without "of N", and what stays open is "Not known: more is counted as cleared than
is affected today."

**Of two options only one is merged, so no number and no list takes in both.** Each belongs to one place to stop, which it names, or to
one part of the plan, and then it begins with "Common pull requests:", "Only for Option A:" or "Only for Option B:". A plan that is one
stack has one part and none of these words, and a column that holds one part does not name it before what Audit credits. The common part and what only one option has are together what section 1 counts up to the
end of that option. So Option B includes the common pull requests, and "Only for Option B" does not.

**No sentence says more than Audit found.** Coverage can be partial ([section 6](#d-3--the-page-section-by-section) has the limits), so "every", "none" and "nothing"
speak of the packages and advisories that Audit found.

**A technical identifier stands in a `code` element:** a path, a version, a package, a step's identifier, an advisory's ID, the revision, a
command. The planner's own sentences are printed as they are. With several projects the name of each region that scrolls ends with its project.

**The folder of a project** stands in a `code` element, and no sentence of the page ends on it. A place to look says "the project at
the top of the repository (.)" for the folder `.`. A place to look that the record names is printed unchanged, in a `code` element and
without a full stop.

**A fold names what it counts:** "All 12 steps", "All 8 files".

**Header.** "Zazzles · Dependency Audit · Remediation Plan"; the title is `identity.target` alone; then revision, "evidence
assessed" with `run.assessed_at`, scope; links to the sections, or to the projects when there are several.

**Box.** "**Stage 1: from Audit's data alone.** Nothing was installed, built or tested, and no pull request exists. The
grouping into pull requests is a proposal." Then the text of checkpoint 2, word for word, in an element of its own:

> The remediation Agent does not work from this page yet. It takes its steps and their order from Audit's other files, so
> its pull requests can be grouped and ordered in another way than here. Read what each one says it stands on before you
> merge it.

It names no ecosystem and no file, because Audit's order stands in different files: in `digest.md` for npm, pnpm and Yarn,
and in `remediation.json` for Python and PHP. **Slice 04 removes this text,** its element and its test, and nothing else on
the page.

#### What the Agent does with a mark today

The record's `marks` say what kind of change is in a unit or below it: `runtime`, `forced_version` or `migration`. **Two of
them ask for the owner's word, `forced_version` and `runtime`,** and the page tags such a unit "Needs your word". This is the lead's
recommendation for [decision 2](use-cases-and-objectives.md#decisions-for-the-owner); not decided by the owner. The contract of
that phrase is `owner-decisions.md`, which is not built. Until it is, the Agent does not ask. So wherever a unit has one of the
two marks, the page prints beside it what is true today, one sentence for each:

| `marks` | The page prints | What the cards say today (`agent/assets/remediate/references/`, read and not changed) |
|---|---|---|
| `forced_version` | "Today the remediation Agent does not ask before it applies a forced version, unless stricter instructions apply. Its pull request does not carry this mark." | `dependencies.md`, "Apply a plan row", at "Sets" and in the paragraph on overrides: "Unless stricter project instructions apply", they apply "without an owner decision". `strategy.md` says the same of the override set |
| `runtime` | "Today the remediation Agent does not ask before it raises a runtime, unless stricter instructions apply. Its pull request does not carry this mark." | `dependencies.md`, "Apply a plan row": the runtime row comes first. `runtimes.md`: "without waiting for owner approval unless stricter instructions apply" |

- **A major upgrade asks for no word.** A unit marked `migration` is tagged "Major upgrade", in violet, and its sentence is: "A
  major upgrade: at least one step leaves its version line. You approve it by merging its pull requests." It has no sentence on
  what the Agent does today, because the Agent's cards and the page agree on it. **Two other sentences stand in its place** when no
  ordinary step of Option B is known to leave its line. For at least one step it is not known: "Treated as a major upgrade: whether its steps
  leave their version line is not known from the versions. You approve it by merging its pull requests." For no step is that open, which
  only a given Option A can show: "Treated as a major upgrade only because it stands in Option B alone. You approve it by merging its pull
  requests." It holds for a step that Option A lacks and for one that Option A writes in another way.
- **A mark can come from below.** A unit that stands on a marked raise has the raise's mark, as the record says. The page tags it
  "Needs your word" and adds: "The mark comes from the change of the runtime that it stands on." For an inherited mark `migration` it adds:
  "The mark comes from the major upgrade that it stands on."
- **Where:** in section 1 under each entry of "Needs your word", and in section 3 in the row of each unit with one of the two
  marks, under the tag. In section 1 the sentence of a major upgrade stands under the label "Major upgrade" only, and in section 3
  in the row of each unit with that mark. When a unit asks for a word, one line for the whole picture stands below the tree: "The remediation Agent does not know the mark "needs your word"
  yet: see section 1."
- **A unit with several marks** has all its tags and the sentence of each in section 3. Under "Needs your word" it has the sentences
  of `runtime` and `forced_version` only, its own or inherited. When it stands on a major upgrade, one sentence of its own says so:
  "Merged only with the major upgrade that it stands on: B, 1 of 1." An unmarked unit prints none, so a page without a mark has no such
  sentence.
- The Agent merges nothing. The sentences do not say so, because it is no difference.
- **The two sentences on what the Agent does today stay after slice 04.** Slice 04 gives the Agent the units and their order
  and leaves the cards on asking as they are. The build of [`owner-decisions.md`](../../agent/owner-decisions.md)
  (checkpoint 6) replaces the sentences and the line, with their tests, when the cards change. From then until 08 the page
  says instead: "An answer in your preferences file is not read by this page yet." 08 removes that sentence.

**1 What you must decide**

**The first line says which form the plan has,** before the sentence on what to decide:

| Shape | First line |
|---|---|
| `one_stack`, `migration_alone` | "One recommended plan." |
| `migration_on_top` | "One recommended plan with one option: a place to stop below the major upgrades." |
| `fork` | "Two separate plans that share their first pull requests. You merge one of them." |
| `none` | "No plan." |

**One stack with two places to stop then says what the letters are:** "Option A and Option B name the two places to stop on this one
stack, not two stacks." A fork does not have the sentence, because its letters are two stacks.

Then the sentence on what to decide, and the columns:

| Shape | Sentence | Columns |
|---|---|---|
| `fork` | "One decision: which option stack is merged." | Option A, Option B |
| `migration_on_top` | "You decide how far up to merge." | "First place to stop · Option A", with "(derived)" only when `option_a` is `derived`; "Second place to stop · Option B" |
| `migration_alone` | "One decision: whether the major upgrade is merged." | One, Option B. With an evaluated Option A, two, as `migration_on_top` |
| `one_stack` | "Nothing to decide: there is one stack." With marked units: "No option to choose: there is one stack." | One, "One stack" |
| `none` | None: the first line says it | None; the reason and what Audit has instead |

- A column has a large number and the lines Steps, Leaves open, Costs, Risks. The number is the count of an end:
  "10 of 10 affected copies cleared when every planned pull request is merged, with the 2 forced versions". An end always
  names the forced versions in it, because 01's count includes them. With two ends it says "every planned pull request up to here".
  The noun fits the count of today: "1 of 1 affected package cleared".
- **A part that was not evaluated has no large number.** It prints "Not worked out for this part alone", and under it
  "Audit credits these steps with 4 affected copies, in Audit's own order.", one line for each part. Where the column has more than one part,
  as in a fork, each line begins with the part: "Common pull requests: Audit credits …". Its forced
  versions follow: "Audit credits the 2 forced versions beside them with 3 …", or "beside it" after one step.
- **"Derived"** is explained in the column: "These are the steps of Audit's plan that stay inside their line. Audit did
  not search again with that limit, so a smaller or a forced step inside a line can be missing."
- **A fork names its question in plain words.** For each entry of `written_by_both`: the value, its file, what Option A writes
  and what Option B writes; and for an entry with `forces`, that it is a forced version and not a declaration. Then what each
  plan has that the other lacks: the number of its own steps, with their names in a fold. A fork without such an entry has the
  second part only.
- When `judged_on` is not today's runtime: "Worked out on *name line*, not on the runtime that the project states today. What the plan
  clears was worked out on that line only. It was not worked out for the runtime of today."
- **Without an order,** the count of today says "This counts every affected package that Audit found, listed below or not." when there are `pins`. Above
  their table stands: "This table lists only the affected packages for which Audit's search found a release with a fix. An affected
  package without one is not in it, and it can be the most severe of all. Where to look: `findings.json`". The record has neither the
  names nor the number of the others.
- Then the [recommendation](#d-6--the-recommendation).
- **What belongs to one place says so in words,** in the box, in the row and under "Needs your word". A forced version of an option has
  the title "1 forced version, only for Option B" (or A). Where one stack has two places to stop, a raise or a forced version of
  Option A adds "Only if you stop here. Leave it out if you go on to the major upgrade.", and one of Option B that does not stand on
  the major upgrade adds "Belongs to the second place to stop (Option B). Leave it out if you stop at the first." No two groups of a part have the same name and title.
- **Risks:** "2 steps leave their version line, so code changes are likely. That is a hint from the version numbers." A step of which the
  line is not known is counted apart from a forced version: "Whether 2 steps leave their version line is not known." It says "2 more steps"
  only after a line that names others of its kind.
- **"Needs your word"** lists each matter with the mark `runtime` or `forced_version`, each with its
  [sentence on today](#what-the-agent-does-with-a-mark-today): a runtime with its line, status, end and the steps that wait for
  it, those of each part for themselves, or "No step is known to need it, so it stands beside the stack". A raise that steps wait for has its pull request in brackets: "Raise node from 20 to 24 (PR 3)", and names
  the pull requests that have its mark, those of each part for themselves; the forced versions of each part, counted.
  Its last line is "How to answer in a file, and what happens without an answer: not on this page yet."
- **"Major upgrade"** stands beside it under its own label, when a unit has the mark `migration`. It says "Only for Option B" (not above the
  sentence on a step that stands in Option B alone, which says it itself) and counts
  the steps that leave their version line, those of which that is not known, and the others ("1 other step: parser"), each with their names. Then
  the [sentence of a major upgrade](#what-the-agent-does-with-a-mark-today).

**2 The picture of the plan:** the tree and the bars ([D-7](#d-7--the-pictures)).

**3 Each pull request:** a table with the columns of the accepted page: pull request, what it changes, what it clears,
size, state. Above it: "All are planned. No pull request exists yet, so the column “State” has no link."

- One row for each unit, in the record's order. **The forced versions of one part that stand on the same pull request share one row,** with a fold that lists
  each. The row says how many pull requests it stands for. This is always so, not above a number.
- Names: "PR 1", "PR 2" on the common trunk; "A, 1 of 2" and "B, 1 of 2" in an option; "Beside" for a runtime on which
  nothing stands, and "Beside PR 2" for the forced versions that stand on PR 2. Each names what it stands on.
- The steps stand in a fold: the step's name with its identifier from the saved files in brackets, value, version before and after, file, credit, "leaves its line", what it also moves, the
  command as Audit prints it. `after` that is open prints the release and "the package manager writes the text".
- Open reasons are grouped below the steps: "For 45 of 52 steps: …", with the names in a fold.
- Size: "At least N files", counted from the files that the edits name, and "The rest is not known at this stage."
- State: "planned"; "needs your word" where `marks` has `runtime` or `forced_version`; "major upgrade" where it has
  `migration`. Each with its [sentence](#what-the-agent-does-with-a-mark-today). At stage 1 no pull request exists, so the column
  has no link ([D-10](#d-10--places-for-later-slices)).
- A forced version whose `forced` is `not_known` stands with the forced ones and says: "Whether a library accepts this
  version is not known: its range could not be read."
- In `one_stack` a forced version can leave its line. It then stands on the common trunk, and nothing in the part is
  called Option A or B.

**4 Warnings that need your eye.** The closed set of twelve, in
[its order](../../../proposals/remediation-plan-for-the-owner.md#warnings-a-closed-set). Amber needs the eye, gray informs: "Size" is
always gray; "Runtime", "Known to be exploited" and "Under the minimum age" are gray when they found nothing to look at; the others are amber.
A label without something to say is left out. **A part without a plan has only Runtime, Limits of this plan and Known to be exploited,**
because the others speak of a plan. "With a plan" in the table means that the label then always stands.

| Label | At stage 1 |
|---|---|
| Across a line | Steps with `line: leaves`, "so code changes are likely (a hint from the version numbers)", and apart from them "2 packages move across a version line as part of a step", each with its step. By [part](#d-3--the-page-section-by-section) |
| Runtime | Each runtime: line, status in words, end, suggested line, and the files that name it ("2 files name python: …"). A planned change is named and points to its facts: "Raise php from 8.1.x to 8.6.x: see section 1." When the plans of more than one project raise the same runtime: "2 parts of this page raise it. Whether that is one change is not in the saved data", with their number; a change of the build is no raise. In a part without a plan: "Raise php from 8.1.x to 8.6.x: in no plan, so no pull request is planned for it.", with its facts |
| Limits of this plan | `limits` is `partial`: the reasons in a fold. Then each entry of the project's `open`, but those about `beside.stays_open`, which section 5 says |
| What the plan cannot see | With a plan |
| Tests | With a plan: "Audit did not look for tests" |
| New advisories | With a plan: "Not known at this stage" (row 12) |
| A does not lead to B | Only for a fork: "Not checked" (row 13) |
| Forced versions | How many in each part, and how much of the cleared count is credited to them |
| Known to be exploited | Each entry, and whether it is cleared at each end. None: "None of the advisories that Audit found for this project is on the list." `not_read`, with or without entries: "The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it." An entry that is open and that section 5 does not have by its name and version: "Section 5 has no package of this name and version. It can stand there under the name of the installed copy." |
| Under the minimum age | Three results (row 10): releases passed over are named; none was; or "Audit applies no minimum age here. Nobody checked the age of a target" |
| Size | With a plan: "not known at this stage" |
| Other versions than asked for | In each part, for the forced versions that are `yes`: "2 forced versions. Each gives at least one library another version than it asks for." ("It gives" for one). For those that are `not_known`: "Whether a library accepts 2 forced versions is not known, because its range could not be read." Then the facts of `fit`. No sum across projects (row 11) |

**5 What stays open after everything, and why.** A table: package, count, worst severity, advisories with links in a fold,
reason, what would go on. Then what is open at one end only. For a first place to stop that was not evaluated: "Not
worked out for this part alone." Nothing open: "Nothing of what Audit found, when every planned pull request is merged and holds. Run Audit
again after the work to confirm."; at one of two ends: "After Option B: nothing of what Audit found." When the plan was worked out on the runtime of today and a package that stays open has a step that waits
for a change of that runtime: "What stays open was worked out on python 3.9.x, the runtime of today. For these the plan also has a step
that waits for the change of python: …", the second sentence for each part.

**6 Where it came from.** Stage; Audit's version and the plan's evaluator; the record's file name; advisory sources with
their states, and for a source without one "no state is saved for this run's advisories"; limits of the run; "What was checked" and "What was not checked" (row 14).

**7 References** ([D-9](#d-9--references)). The releases that the steps write stand in one fold for each part, with their number: "Only for Option A:
The releases that the steps write: 3". A release that two parts write stands in the fold of each. "No step writes a release." stands only where the steps of a plan write none. Steps that write one
which `targets` does not have are counted: "Steps that write a release which the list of this record does not have: 2 of 5.", in each part. A
project with nothing to print has no card.

### D-4 — What an open value prints

The page prints the sentence, then "Where to look:" with the entry's `look`.

| `reason` | Sentence |
|---|---|
| `package_manager_decides` | Not known before the package manager runs. |
| `value_not_read` | The text that stands in the file today is not in the saved data. |
| `line_not_stated` | Whether this leaves the line is not known from the two versions. |
| `runtime_not_stated` | Which runtime the project uses today is not in the saved data. |
| `runtime_requirement_unknown` | The runtime that the release needs was not read. |
| `runtime_requirement_not_saved` | Audit judged the release on the suggested runtime and saved nothing for today's. |
| `runtime_above_target` | The release needs a newer runtime than the suggested one. |
| `publisher_not_read` | The publisher of the build is not read. |
| `clears_unconfirmed` | Not confirmed: an affected version can still be installed after the step. |
| `planned_releases_refuse_each_other` | Not confirmed: this version and the planned one of another step refuse each other, so the package manager does not take both. |
| `judged_with_whole_plan` | Judged with all steps of the plan in place, also those that leave their line. |
| `range_not_read` | Whether a library accepts this version is not known: its range could not be read. |
| `list_cut` | The saved list is cut, so this is not complete. |
| `beside_not_balanced` | Severity, open entries and dates are left out for this project: their sums did not hold. |
| `range_judged_before_plan` | Compared with what the libraries accept today, not after the plan. |
| `command_covers_more` | The printed command changes more than this step. |
| `declaration_covers_override` | There is no command: the package manager refuses to force a version on copies that your own declaration covers, and Audit does not write that declaration. Change it by hand, so that it no longer covers the old version. |
| `count_not_worked_out` | Not worked out for this part alone. |

Some values can be open without an entry of their own, or say more than their reason:

| Value | Sentence | Where to look |
|---|---|---|
| Exploited entries with the state `not_known`, once below them | Where the state is not known, the saved data does not say whether that version stays open. | The `look` of the entries about `beside.stays_open`; without one `dependencies.jsonl`, the rows of the packages |
| `judged_on.is_today` is `not_known` | Worked out on *name line*. Whether that is the runtime that the project uses today is not known: which line it uses today is not in the saved data. What the plan clears was worked out on that line only. | `remediation.json`, the runtime of the project |
| `support[].today` is `null` and no raise is planned | Which line of *name* the project uses today is not in the saved data. 2 files name *name*: … | The files that it names |
| `judged_on.line` is `null` | Worked out on *name*, on a line that is not known: Audit saved no version for it. | The same |
| `release_age.state` is `not_known` | Whether Audit applied a minimum age is not known: nothing is saved about it. | `remediation.json`, the release age of the project |
| An entry about `beside.stays_open` with `list_cut` | The counts have all that Audit found, but the list does not: a package that stays open can be missing by name, or without its advisories. | The `look` of each such entry, in one line |

| `no_plan.reason` | Sentence |
|---|---|
| `project_not_audited` | Audit did not audit this project. |
| `evaluation_unsupported` | Audit cannot work out recommendations for this project. |
| `recommendations_not_computed` | This run has no recommendations. Run Audit with `--remediation-facts` to ask for them. |
| `digest_unbalanced` | Audit wrote no rows for this project: a count did not add up, or a record was too large. The smaller plan in `remediation.json` is not shown in its place. |
| `nothing_affected` | No affected dependency was found, so there is nothing to plan. |
| `pins_without_order` | Audit found fixed releases for single pinned packages and no order for them. What must move together is not known. |
| `no_step_found` | Audit looked for repairs and found none. |
| `plan_not_placed` | Audit found steps for this project and could not put them into an order that holds. This concerns this project only. |
| `evidence_incomplete` | The saved data was not enough for a plan. |

After `plan_not_placed` the page names the failed check: `input` "A step is not complete.", `runtime` "Steps need two
different runtimes.", `units` "A step needs two pull requests that do not stand on each other.", `needs` "A step would
stand where something that it needs is missing.", `balance` "A step or a count is missing or was counted twice."

**The open fields by name.** Below the steps of a row each reason stands once, with what it is about: "For 2 of 3 steps: … This concerns
the release and what else moves." A field that is not in this table is printed as the record has it.

| `about` | Name | `about` | Name |
|---|---|---|---|
| `forced` | whether a library accepts it | `moves.line` | the version line of what it moves |
| `line` | its version line | `installed_after.file` | the lockfile |
| `edits.file` | the file | `installed_after.digest` | what is installed afterwards |
| `edits.before` | the text that stands there today | `runtime` | whether today's runtime is enough |
| `edits.after` | the text that is written | `runtime.requires` | the runtime that it needs |
| `edits.target` | the release | `clears` | what it clears |
| `moves` | what else moves | | |

`beside` absent without an entry, as in a hand record: "Not in this record." A code without a sentence is an error of the
page: the page is then not written (D-1), and criterion 6 finds it before that.

### D-5 — The states

| # | State | Record that shows it | What the page must do | Check |
|---:|---|---|---|---|
| S1 | One stack, two places to stop | `vuln-nextjs`, both of `juice-shop`, `capital` `frontend` | Two columns; no large number in the first; "derived" explained | `TestStateTwoStops` |
| S2 | One stack, lines stated, none left | `vuln-symfony`, both `vuln-yarn` | One column. Neither "Option A" nor "Option B" stands in the part. The picture stands | `TestStateOneStack` |
| S3 | One stack, versions state no line | `python-eol-plan`, made up | One column; "The versions of this project state no line, so the plan cannot say which step is likely to need a code change". The picture stands | `TestStateOneStack` |
| S4 | No ordered plan | `capital` `.`; N; a table with all nine reasons | The reason, where to look, the pins, and the warning "Known to be exploited" when `exploited` has an entry, or when `list` is `not_read` and something is affected; no picture, rows or empty section | `TestStateNoPlan` |
| S5 | A fork | F1, F2 | Two stacks side by side; "Merge only one stack"; the question of [section 1](#d-3--the-page-section-by-section): each value that both options write differently, with what each writes, and what each plan has that the other lacks; no sentence on what the Agent does but the two texts of D-3 | `TestStateFork` |
| S6 | A migration alone | M2 | One column in violet; the runtime beside | `TestStateMigrationAlone` |
| S7 | Two projects, two units | M1; `capital` | Each count with its unit; the table without a sum | `TestEveryNumberNamesItsUnit` |
| S8 | Forced versions | `vuln-nextjs`, `juice-shop`, M1 | One row and one box for those of a part that stand on the same pull request; how many; counted apart; beside the trunk | `TestForcedVersionsAreCountedApart` |
| S9 | A runtime below what needs it, and one beside | `juice-shop` (`.` and `frontend`), F1, M2 | On the trunk with the waiting steps above it; or in the side column with "No step is known to need it" | `TestRuntimeStandsWhereTheRecordSays` |
| S10 | A count that is not an evaluation | All with rows | "Audit credits …, in Audit's own order", or "Not worked out for this part alone"; never as cleared | `TestCreditIsNeverAResult` |
| S11 | An empty project | A made-up record with `nothing_affected` and one with `project_not_audited` | Heading, "No plan." and the reason with where to look; no section | `TestStateNoPlan` |
| S12 | A very large plan | `capital` (74 steps); a made-up record with 400 steps, 200 of them forced | Every step is in the page once; steps are inside folds; the tree has one box for each trunk unit and one for each group | `TestLargePlanFoldsAndLosesNothing` |
| S13 | One stack with a forced version that leaves its line | A made-up record; `vuln-yarn-berry` is one major version away from it | As S2: one column, one stack. The forced version is marked, on the common trunk, and a warning says that it crosses a line. The picture stands | `TestStateForcedLeavesItsLine` |
| S14 | An evaluated Option A with a forced version of its own, below a migration | A made-up record; real ones come with 07 | Two columns, the first with its count and without "derived". The forced version stands before the first place to stop, with "Only if you stop here. Leave it out if you go on to the major upgrade." The first column counts it, the second does not | `TestStateForcedOnlyInA` |
| S15 | One project that could not be placed, beside one with a plan | A made-up record with `plan_not_placed`, once for each check | The reason, the check and where to look. The other project's part is complete. The table of projects says "no plan: see below" for the first | `TestStateNotPlaced` |

By [01's table of shapes and places](01-plan-record-and-order.md#the-shape-and-the-places-agree) there is no other
combination. A record that breaks the table is refused by the page: `Write` asks `Record.Check`, which takes the record apart, builds it
again and compares, and nothing is written when that fails.

**How large a page gets** (*trial*). The largest saved plan is that of NodeGoat: 182 affected copies, 73 steps, 41 units,
36 of them forced versions. Its page has 58 KB and seven rows in section 3. `capital` has 41 KB, `juice-shop` 48 KB. There
is no size limit and no "first 20 rows": a hidden step is a pull request that the owner does not expect.

### D-6 — The recommendation

**What the owner confirmed** on 2026-12-28 (question 9): at stage 1 a fixed, printed rule recommends. **What is open** is
[decision 4](use-cases-and-objectives.md#decisions-for-the-owner): what the rule prefers. The owner's later direction reopened it. Keeping the
seven rules below is the lead's recommendation for that decision; not decided by the owner.

`remediationplan.Recommend(project)` gives the answer of the first rule that
fits. It is a function and not a field, so that 10 can use it and no saved value can differ from it.

| # | When | The box says |
|---:|---|---|
| 1 | No ordered plan | Nothing. The part says "No plan." once, with its reason |
| 2 | `one_stack` | "Merge the stack from the bottom, as far as its trials hold." |
| 3 | `migration_on_top`, and Option B's ordinary steps are credited with at least one | "Go up as far as the trials hold: first the upgrades inside their line, then the major upgrade." |
| 4 | The same with a credit of 0 | "Stop at the first place, if its trial holds. Audit credits the major upgrade with nothing." |
| 5 | `migration_alone`, and the credit of Option B's ordinary steps is worked out (else rule 7) | "Merge the major upgrade, if its trial holds." With a credit of 0: "Do not merge the major upgrade. Audit credits it with nothing.", or the sentence of 4 when there is a first place to stop |
| 6 | `fork`, with both ends evaluated and their severities known | The option that leaves fewer critical open; then fewer high; then fewer in all; else Option A, because it leaves no line. "Option B, if its trial holds. Option A if it does not.", or "Option A, if its trial holds." |
| 7 | Anything else | "No recommendation at this stage. The rule compares what the parts clear, and Audit has not worked that out." For a fork with an end that was not evaluated: "No recommendation at this stage. The rule for two plans compares two ends that were each judged with all their steps in place, and here at least one was not." For a fork with both ends evaluated and no severities: "No recommendation at this stage. The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them." |

Under it stand the numbers that decided, and: "A fixed rule makes this sentence from the plan's numbers. It compares what
clears advisories. It does not count being on a newer version as a benefit, it counts no forced version, and it does not know
how much work a major upgrade is." Every sentence of 2 to 6 that says to merge something ends with "if its trial holds" or
holds the same condition in its own words.

**For a fork the sentence is another,** with rule 6 and with rule 7, because an end includes its forced versions: "A fixed rule makes this sentence from the
plan's numbers. It compares what stays open at the end of each plan, forced versions included. It does not count being on a
newer version as a benefit, and it does not know how much work a major upgrade is." Rule 1 has no such sentence: there are no
numbers.

**Why the credit can decide rule 3 and no more:** it says that the major upgrade has something to clear after the steps below
it, in Audit's order. It does not say how much is open at the first place, and the page does not say so either.

### D-7 — The pictures

**The tree is an ordered list in HTML,** styled with CSS as boxes and lines. The trunk runs down. Forced versions, and
a change of a runtime on which nothing stands, are in a second column, dashed, beside the unit they stand on. A fork is one list item with two lists side by side, green
and violet, each with "Merge only one stack". Below 820 px everything is one column in reading order.

- **The tree follows the order of the record:** the common units, then those of Option A, then those of Option B. A place to stop stands after
  the last unit that is merged up to it, whatever stands on what. So a plan with two places to stop always shows both, and each
  column counts what the picture has up to its place. In a fork each option has its own units and its end.
- **A box says what it stands on when that is not the box above it:** "Stands on PR 2." What stands beside a unit of an earlier part has
  no box to its left, and its name says it: "Beside PR 2".
- **The tree stands for every ordered plan,** also for a simple sequence with one stack. It begins with "Base: 10 affected copies today", or
  "Base: how many are affected today was not worked out".
- *Why not the SVG of the accepted page:* its positions were set by hand. Text in an SVG does not wrap, and a generated
  package name has any length. A list also is its own text equivalent: order, parent and mark are read as text.
- A box has the unit's name, its title, "planned", the mark, and one line: the number of steps and the first four names,
  "and N more".

**The bars are inline SVG,** made from numbers and fixed labels only. One bar for today and one for each end. *Why SVG:*
browsers print its colors, and leave out CSS backgrounds unless told otherwise.

- A place without a severity row gets no bar but the sentence "After the first place to stop: not worked out for this part
  alone." So a shipped ecosystem has two bars and a fork three: today and its two ends.
- `role="img"` with an accessible name that holds each total. The table behind the fold has every number. A number stands
  in a bar only where it fits.
- "Each affected copy counts once, by its highest severity today."
- With no affected dependency there is no bar: "0 affected packages today, so there is no bar."
- Every bar lies inside the drawing with its label before it, its total after it and each number in the middle of its piece. Nothing covers
  another thing.

### D-8 — Styling and accessibility

**Shared:** `reportview.Styles()` and the template `icon`, as `report.html` uses them. **The page's own,** in `page.css`:
the elements of the accepted page (box, options, tags, tree, bars, warnings). Nothing is taken from
`audit/internal/report/report.css`, and neither shared file changes.

**Colors** (question 10, confirmed by the owner on 2026-12-28): those of the accepted page. Severity is one blue from dark to light, and gray for
unknown. Warnings are amber (`#e2b93b`), those that only inform gray (`#9fb4ba`). Option A is green (`#165f52`), Option B violet (`#5b3f8f`). A test
reads which color each class has. Two values differ from the accepted page:

| | Accepted | Generated | Why |
|---|---|---|---|
| High | `#257de0` | `#2272cf` | White numbers on it have a contrast of 4.13 to 1. The standard asks for 4.5; the new value has 4.8 |
| Low | None: "Low" is not on the page | `#c9e0fa`, dark number, thin outline | The shipped samples have low severities |

**The standard gets one section** (decision O of the plan, [OQ-5](#10-open-questions)), "The remediation plan's page": it is a page for a decision and not a full report, so it
has no view selector and not the two disclosures of a report; its box and sections 4 and 6 hold the limits; severity
is one blue in its bars; amber marks its warnings, while a flag in a report keeps its palette. Without question 10's yes,
`page.css` takes the four severity colors of `report.css` and the flag palette, and this section is shorter.

**Accessibility and output**

- Headings: one `h1`; `h2` for a project and for sections 6 and 7; `h3` for sections 1 to 5; none skipped. Every link
  of the navigation leads to a heading. IDs have the project's number, so that they are unique.
- Tables have `th` with `scope`. Folds are `details` and work with the keyboard. The focus outline is the shared one.
- No color carries a meaning alone: each option, severity, mark and warning has its word. The one difference that only a color shows is amber
  or gray of a warning, which says how much a label needs the eye and nothing that its text does not say.
- Below 820 px the columns stack. A wide table or the bars scroll inside their own box, never the page.
- Print shows the content of every fold and breaks no box.
- `<meta>` policy: `default-src 'none'; img-src data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'`.
  No `script-src`, so no script can run. The one `data:` address is the embedded icon. Links are the only outside
  addresses, `https` only, and nothing is loaded from them.

### D-9 — References

- **A release.** `model.Ecosystem` gets the column `ReleasePage`, a pattern with the package and the version. The caller
  gives the pattern to the adapter as one more typed fact ([01, D-5](01-plan-record-and-order.md#d-5--where-versions-state-a-line-is-set)),
  the adapter fills in `targets[].url`, and the page prints it. It is data in the
  [one table of ecosystems](../../../../audit/internal/model/ecosystems.go), and an empty cell gives no link. No
  condition on a name is needed. Proposed: `https://www.npmjs.com/package/{name}/v/{version}` for npm, pnpm and Yarn;
  `https://pypi.org/project/{name}/{version}/` for Python; `https://packagist.org/packages/{name}#{version}` for PHP.
  The pattern of npm was opened on 2026-12-29, with a release of `next`. **Those of PyPI and Packagist are from memory and were not
  opened** (criterion 23). No page prints an address of either today.
- **Only for a package of the public registry.** The rows know it from the saved copy (`public`). For another source, or
  when it is not known, there is no link: a private package can share a name with a public one.
- **A support page** only where the saved data names one: the schedule of a runtime, with the day on which it was read.
- **An advisory** links the address that `findings.json` saved. The known-exploited list links its catalog.
- **A link** needs `https`, a host and no user name. Any other address prints only the ID or the name. No release of Python or PHP has an
  address in today's records, because their saved data does not say that a package is public.
- The section begins with: "An address that the registry's rule gives was not opened."

### D-10 — Places for later slices

| Place on the page | Now | Filled by |
|---|---|---|
| The box | "Stage 1", and the text of checkpoint 2. "No pull request exists" | 04 removes the text; 09 writes stage 2; 10 puts the link to the plan's own pull request here |
| Sections 1 to 3, the sentences on what the Agent does with a mark | One for each of the two marks that ask for a word | The build of `owner-decisions.md` replaces them with one sentence on the preferences file, which 08 removes |
| Section 1, "Needs your word", last line | "… not on this page yet." | 08: each entry, its fallback, the exact line |
| Section 1, recommendation | The fixed rule | 09 puts the Agent's beside it |
| Section 1, first column's number; section 2, a bar; section 5, the open list of one end | "Not worked out for this part alone" | 07, by filling `parts`, `ends` and `severity`; no change of the page |
| Section 3, size and state | "Not known at this stage", "planned" | 09. The column "State" is where it puts the link and the state of each pull request |
| Section 4, New advisories; A does not lead to B; Tests | "Not known", "Not checked", "Audit did not look" | 07, 07, 09 |

There is no empty section and no "coming soon" for the plan's pull request (10): it carries the page and is no part of it.

### Against the accepted page

| Element of the accepted page | On a generated page |
|---|---|
| Header line, title | Generated: fixed text, `identity.target` |
| Project, commit, date | `projects[]`, `identity.revision`, `run.assessed_at`. **Added:** a part for each project |
| "First version, made by hand" | **Changed:** "Stage 1", and the text of checkpoint 2. The proposal also wants a version of the page with what changed. One run writes one page, so that waits for the plan's pull request (10) |
| "One decision", the sentence for the shape | Generated from `shape` |
| Option titles, "stay on Spring Boot 2 and Java 8" | **Changed:** fixed titles. The writer's summary is in no record |
| "13 of 33", "25 of 33" | The last end: `ends`. The first place to stop: not worked out, until 07 |
| Fixes, in words; the cleared packages with their severity in each row | **Changed:** a count. Section 3 names the packages that a step moves. **Which packages a step clears is not in the record:** a step can clear copies of others. `audit query dep` shows it for a row |
| "6 of them critical" | From `severity` at an end. For the first place: not worked out |
| "No code change is expected" | Generated as a hint, from `line`. Not for a project without lines |
| "Moves 35 packages, none across a major line" | From `moves`: only what Audit forecasts, and "not known before the package manager runs" |
| "It brings 8 advisories" | Not known at this stage |
| "It is not a step toward Option B" | Not checked. Values that both options write: `written_by_both` |
| The recommendation in words | **Changed:** the fixed rule of D-6 |
| The Java raise: its publisher, its support | Line, status and end: generated. **Publisher: not read** for every shipped ecosystem |
| "The Agent does not do this without your word" | **Changed:** "Needs your word", and beside it that the Agent does not ask today. The raise and each forced version are planned as pull requests of their own (`owner-decisions.md`, D-1). The page does not say that the Agent prepares them |
| Forced versions "left out" | **Changed:** they are units, marked and counted apart |
| The tree | Generated. **Changed:** an HTML list. **Added:** removals |
| "Beside the stack: a fix under 24 hours old" | **Changed:** not a box. No unit of the record is one; a young release that was passed over is a warning |
| Bars: today, after PR 1 and 2, after A, after B | Today and each end. **Added:** Low |
| "What must hold for B" under the recommendation | **Changed:** no list. "If its trial holds", and the runtime with the steps that wait for it under "Needs your word". The Agent's list comes with 09 |
| "One commit for each step" | Not shown. It is a rule of the Agent and not a value of the plan |
| "No pull request is above the aim of 50 files", "Sliced if it passes 50 files" | Not shown. The size is not known at this stage (09) |
| "Today 5 libraries do not get the version … After A: 4. After B: 3" | **Changed:** the forced versions, counted, and the facts of `fit`. The number before and after is in no saved data |
| The version of an open package today and after Option A | Today: section 5. After Option A: not worked out for this part alone |
| The footer | **Changed:** "One file, no script, no network." |
| "Advisories on them" in the table | Not shown: the saved lists of rows are cut at 20 |
| Rows: changes, clears, size, state | Generated; size "At least N files" |
| "The code changes that are expected", imports, JSP pages | Not known at this stage (09) |
| Eleven warnings | Twelve labels; two say "not known", one "not checked" |
| What stays open, with the forced version that would clear it | Reason and what would go on. The forced versions of the plan are steps already |
| "12 more stay open only if Option A is merged" | For a fork with two evaluated ends. Else not worked out |
| Sources, checked, not checked | `run`, `identity`, `checks` |
| References linked by hand | By D-9. **Not shown:** support pages of a framework, an API's new name |

### Where the sources disagree

**The plan and 01 took over rows 1 to 4, 10 and 11 on 2026-12-28.** "Says" is the text before that.

| # | Source | Says | Found | This page |
|---:|---|---|---|---|
| 1 | Plan, rule 3 | "What the page needs, the record holds" | The record of 01 has no severity, no list of what stays open, no ages, sources or reasons | D-2 adds them, as 01 announces. The plan's table names both objects |
| 2 | 01, D-6; plan's table of states | `algorithm` goes up when a place, unit, order or count changes; a new optional field does not raise it | A new field changes the bytes, so 02's comparison would call an older record changed by hand | `algorithm` goes up when the same evidence gives other bytes. D-6 of 01 has that sentence |
| 3 | Plan, checkpoint 2 and row 03 | "None expected" for changed saved outputs of 03 | Row 2 changes one number in 01's five hand records, and D-2 changes 01's draft schema | [OQ-3](#10-open-questions) |
| 4 | Plan, "each with what it clears" | Two places to stop with counts | 01's `ends` has one entry unless Option A was evaluated, and it includes the forced versions. 01 says both now | The first place has no count. The second names the forced versions in it |
| 5 | Standard for HTML reports | Every full report has a view selector and two disclosures | The accepted page has neither | The standard's new section (D-8, OQ-5) |
| 6 | Standard; accepted page | 4.5 to 1 | White on the blue of High has 4.13 | Another blue |
| 7 | Proposal, "The pictures" | The tree is drawn like the accepted page's SVG | Generated names do not fit fixed positions | A list (D-7) |
| 8 | Proposal, default | The box "Beside the stack: none" is shown | 01 has no unit for a young release | A warning. When a slice adds such a unit, the tree has the side column for it |
| 9 | Proposal's difference list, "Prepared as a pull request marked …" | The page says "prepared" | At checkpoint 2 the Agent does not do that | "Planned" and "needs your word" |
| 10 | [Step 0](../../../evaluation/audit-remediation-planner-step-0.md#the-runtime) | juice-shop, capital and vuln-symfony were judged on the **suggested** runtime | 01 lets the raise stand beside, and its count does not name the runtime | `judged_on` and its sentence in section 1. The plan's table names it. Otherwise "22 of 29" would seem to hold on PHP 8.1 |
| 11 | Plan | About 25 counted files | 38 in the sketch, 40 after two review passes, 46 after three | The slice table |

### Is a mockup needed?

Yes, one. The accepted page has a fork, and no shipped project does. The
mockup of 2026-12-28, now replaced by the [approved pages](mockups/README.md), showed S1, S4, S7, S8 and S9 with made-up names: two places to stop, forced
versions beside the trunk, a runtime below one step, and a project without a plan. It was made with the trial's script,
it is labeled as an illustration, and this page decides where they differ: it lacks `judged_on`, commands and
publish times. Its fixed sentences are those of 2026-12-28, before the owner's direction and the build, so it still says "migration" and lets one ask for a word; the new states S13 to S15 are not in it. The fork needs none; the accepted page is its picture.

### If the owner decides otherwise

The full list, with the recommendations, is [in the plan](implementation-plan.md#decisions-for-the-owner).

| Question | Changes here |
|---|---|
| 01's OQ-1, decisions A to F and I | B without `derived`: no first place to stop before 07, S1 disappears. F: more forks, S5 on real data. The page itself does not change |
| 01's OQ-2, one draft for the forced versions of a part | The row says "1 marked pull request with N forced versions". It is decided with slice 04, which then changes the row |
| 01's OQ-3, a forced version across a line on the common trunk | Its box moves; no code changes |
| P, a page that cannot be drawn | It stops the command, as `report.html` does, or it keeps the exit code |
| S, `owner-decisions.md` built before checkpoint 3 | The sentences on the marks go with it, earlier |
| Decision 2 of [use cases](use-cases-and-objectives.md#decisions-for-the-owner), open: a forced version or a raise asks for no word | Its row in the table of marks, its tag and its entry under "Needs your word" leave; without both also the line below the tree |
| Decision 4 of the same list, open: being on a newer version counts as a benefit | The rules of D-6 and the sentence below the box |
| 5, units | The lines that name the unit; nothing else could replace them |
| 6, what "the same page" means | The table above is the list to approve, with the first generated page |
| 9, no recommendation at stage 1 | `recommend.go` is left out, and the box says that the Agent recommends at stage 2 |
| 10, the report's colors | D-8 says what `page.css` takes |

### The five questions

1. **Which pattern?** A record with known and open values, shown to a person who must decide.
2. **Which rule, and which three cases?** A value is printed with its unit and basis, or its reason is. Cases: a pnpm
   project with two places to stop, a PHP project counted in packages, a Python project without a plan. A fourth, the
   fork F1, is made up.
3. **Every language, and which package owns it?** Yes; `internal/planpage`. No form needs language-specific reading.
   One new column in the table of ecosystems is data.
4. **The simplest version?** The record printed as tables. Lost: the picture and the first sentence, which are what the
   owner asked for.
5. **How does it fail?** A page that cannot be drawn is missing, with a line on standard error and exit 3, and everything
   else is published. Sums that do not hold cost one project its `beside`. A missing value prints its reason. A new code
   without words fails a test.

## 5. Agent implementation rules

- Work in the worktree `audit-remediation-planner`, on `planner-03-page`. Push that branch only; never merge.
- **May be adapted:** helper names, files inside `internal/planpage`, CSS details, test layout. **May not:** the
  invariants, the fields of D-2, the sentences of D-3 to D-6, the order of the sections, the scope, the meaning of a test.
- The lead writes the values of D-2 and the page's Go code. A second agent (Sonnet) may write the CSS and the template
  after the view types exist, and the guide after the page exists. Each agent has an explicit model, shown in the run log.
- Commit at green points. Count with `tools/prsize` before the draft is opened.

**Halt, and tell the owner, when:**

1. A decision that [blocks 03](implementation-plan.md#answer-before) has no answer, or 02 is not reviewed or has no strict
   reader. The owner allowed the stack on 02's branch (section 3).
2. The page needs a value that the record does not have, or a condition on an ecosystem's name.
3. The sums of D-2 do not hold for a saved sample. Do not add a case for the sample.
4. An existing test or saved output changes, apart from what the owner approved: the optional fields in
   01's draft schema ([OQ-3](#10-open-questions)) and missing names in lists ("Yes, names in lists", 2026-12-28: `build_test.go` and
   `safety_test.go`). Or a file outside section 3 is needed.
5. The same test fails three times without a clear next step, or a standard matches that section 1 does not name.

## 6. Acceptance criteria

Tests are in `internal/planpage` unless a package is named.

| # | Row | Criterion | Test or check |
|---:|---:|---|---|
| 1 | — | A run's page equals, byte for byte, `Write` of that run's decoded `remediation-plan.json` in a folder that holds nothing else. After `findings.json`, `remediation.json`, `digest.md` and `raw/` are deleted, the result is the same | `TestPlanPageFromRecordAlone` (`audit/cli`) |
| 2 | — | `go list -deps ./internal/planpage` names no package under `audit/`, `agent/` or `scan/` | Command |
| 3 | — | `run`, `ingest --raw`, `enrich` with and without `raw/`, and `report` each write the page where they write the record. When they take the record away, the older page is gone. `report` without `raw/` leaves the bytes of both, and draws none where there is none | `TestCommandsWriteThePlanPage` (`audit/cli`) |
| 4 | — | The page has no `script`, `iframe`, `link` but the icon, `src`, `@import` or `url(`, and no event attribute; the policy has `default-src 'none'` and no `script-src`; every outside address is an `https` link | `TestPageLoadsNothing` |
| 5 | — | A record whose every text has markup, a `javascript:` address, a 5,000-character name and characters that reverse the text gives a page without any of them active | `TestPageHostileText` |
| 6 | — | Each reason of 01's D-2, each check of `plan_not_placed` and each word of `marks` has its sentence, and an unknown one is an error | `TestEveryOpenReasonHasWords` |
| 7 | — | The sections stand in the order of D-3, headings do not skip a level, IDs are unique, and every inner link has a target | `TestPageStructure` |
| 8 | — | States S1 to S15, each as D-5 says | The tests of D-5 |
| 9 | — | The text of checkpoint 2 stands once, word for word, in its own element | `TestPageSaysAgentIsBehind` |
| 10 | — | Without the text of checkpoint 2 and the sentences on the marks, no record's page says that the Agent prepares, prepared, opened or built something | `TestPageClaimsNoWorkOfTheAgent` |
| 11 | 3 | A step lists the packages that it moves; an empty list prints its reason; a move across a line is a warning and leaves the step's place | `TestStepShowsWhatItMoves` |
| 12 | 5 | M2: "change the build, keep the line", with both statuses. A shipped record: "The publisher of the build is not read" | `TestRuntimeShowsLineAndPublisher` |
| 13 | 8 | Nine reasons, nine sentences, no picture and no rows | `TestStateNoPlan` |
| 14 | 10 | Releases passed over are named; none; or nobody checked. The minimum and its source are named | `TestReleaseAgeHasThreeResults` |
| 15 | 11 | One label, the planner's own text, no sum over projects | `TestFitIsNotAddedUp` |
| 16 | 12, 13 | "Not known at this stage" for every project with an ordered plan; "Not checked" on a fork only | `TestStageOneSaysWhatIsNotKnown` |
| 17 | 14 | The two lists are the planner's sentences, unchanged | `TestChecksAreThePlannersWords` |
| 18 | 16 | A public package gets its registry's address, another gets none; an ecosystem with an empty cell gets none; a scoped name and a version with `v` are right | `TestReleaseAddressIsData` (`plansteps`) |
| 19 | — | The sums of D-2 hold. With a count raised by one, that project keeps its plan, has no `beside` and says `beside_not_balanced`; the other project keeps its own. **An exploited package that no step names, and one in a project without an order, keep their `beside`,** and the page shows the warning for both | `TestBesideAddsUp`, `TestExploitedNeedsNoStep` (`internal/remediationplan`); `TestStateNoPlan` |
| 20 | — | The seven rows of D-6; a tie; a count that is open | `TestRecommend` (`internal/remediationplan`) |
| 21 | — | Every text color of `page.css` has 4.5 to 1 on its background | `TestPageColorsAreReadable` |
| 22 | — | `go test ./... -count=1` passes. `git diff --name-status` shows no existing `_test.go` and no existing file under `testdata/` but those that the owner approved: 01's draft schema (OQ-3), one list each in `build_test.go` and `safety_test.go` ("Yes, names in lists"), and one line each in `build_test.go` and `query_test.go` ("Yes, split them"). Swapping the ecosystem label changes the label on the page and nothing else | Commands; `TestLabelDecidesNothing` |
| 23 | — | **A rendered look** at one page for npm, pnpm, Yarn, PHP and Python, and at F1: 1280 px and 375 px wide, 200 % zoom, keyboard only, print preview, scripts off, network off. One release address of each registry opened | A table in the pull request, with pictures; who looked |
| 24 | — | The [guide](#the-user-guide) followed step by step on a real page by somebody who did not write it | Each difference in the run log, repaired |
| 25 | — | Every field, type, required key and closed set of D-2 is in the published schema and in the Go types, and nothing else is. The example of D-2 is valid. Each word of Audit that `way.action` is made from has its place | `TestBesideFitsTheSchema` (`internal/remediationplan`), `TestWayOfAnOpenEntry` (`plansteps`) |
| 26 | — | A page that cannot be drawn is not written, and an older one is gone. The record and every other file are those of the run without the failure, standard error has one line `plan page: not written: …`, and the exit code is 3 | `TestPageNotWrittenIsSaid` (`audit/cli`) |
| 27 | — | Each marked unit has the sentence of each of its marks, in sections 1 and 3, and an unmarked one has none. Only `runtime` and `forced_version` give "Needs your word" and a sentence on what the Agent does today. The line below the tree stands when a unit has one of the two | `TestMarksSayWhatTheAgentDoes` |

## 7. Test strategy

**Data.** The hand records of 01, drawn as they are: they have no `beside`, so they also show "Not in this record".
`made_test.go` adds values to a copy of F1 for the three bars. `testdata/records/` has one record for each sample of 01,
written by `AUDIT_PLAN_BUNDLES="$DIR" go test ./audit/internal/plansteps -run TestSampleRecords -update` from the bundles
that 01 made. A person compares each first record with its `digest.md`.

**No saved HTML pages.** A test asks for a sentence, a number or an order. A saved page would change with every style edit,
and nobody reads such a difference. The rendered look covers what a test cannot.

**The whole page twice.** The tests tell each page a second time, straight from the record, with no function and no table of the view, and
compare it with the whole page: `TestWholePageIsRetold`. They do so for every sample, hand record and made-up record, **and for 400 records
that `random_test.go` makes at random, with values beside them.** So nothing can stand on the page that no test compares.

- **What is compared** is all that a reader gets: each text in its order, and in a written form what stands beside it. That is the target
  of each link and each place that a link can lead to, every class, every attribute (also those for a keyboard and a screen reader), the
  level of each head, each fold, each numbered list, and the head of the column of each cell.
- **A drawing is compared as the eye reads it:** line by line and from the left, each piece with its number and each text. What does not lie
  in the drawing's box, or covers something, is marked, and the second computation never has such a mark.
- **What is left out** stands in one list in the test, `outside`: the numbers of the places in a drawing, and nothing else. `TestBarsHaveTheirShareOfTheLongest`
  computes each of them again. The element names that say nothing by themselves are not told either; what stands above the text, such as the language, is
  read by `TestPageStructure`, and which color a class has by `TestPageColorsAreReadable`.
- **A failure stays short:** the first three pages that differ are shown, and the others counted.
- **The words are the test's own:** a copy of the sentences of [D-3](#d-3--the-page-section-by-section) and [D-4](#d-4--what-an-open-value-prints),
  and its own table of the labels that are amber. `TestEveryOpenReasonHasWords` compares the copies with the page's tables.
- **Two parts of a page agree:** `TestWarningsAgreeWithTheColumns` reads only the page and adds what section 4 says of the common part and of
  one option. The sum is what section 1 says of that option. `TestNoListTakesInBothOptions` reads the page of a fork of which no two parts share a
  word, and no piece of it may name something of both options.
- **Every condition of the page is decided by a record.** A program changed each condition, number and text of the page's code once
  ([the result](#13-implementation-and-review-change-log), 3b-2).
- **The adapter's values are counted twice too:** `TestRandomProjectsAreCountedTwice` in `audit/internal/plansteps/random_test.go` makes projects at random and
  counts severities, what stays open with the texts of `reason` and `way`, the exploited advisories, `judged_on`, `support`, `fit`, `pins`
  and `targets` a second time, copy by copy.

A new sentence, link, color or number on the page fails until the second computation has it too.

**Mutation checks.** Each is switched off once, alone, and the named test must fail:

| Switched off | Must fail |
|---|---|
| The unit beside a number | `TestEveryNumberNamesItsUnit` |
| The split of credit and result | `TestCreditIsNeverAResult` |
| "with the N forced versions" at an end | `TestForcedVersionsAreCountedApart` |
| The sum of `severity`, of `stays_open` | `TestBesideAddsUp` |
| The order of the severities in rule 6 | `TestRecommend` |
| Only public packages get an address | `TestReleaseAddressIsData` |
| The page decodes the file, not the value in memory | `TestPlanPageFromRecordAlone`, with a writer that changes one text of the file |
| Folded steps are complete | `TestLargePlanFoldsAndLosesNothing` |
| A page that cannot be drawn stays a matter of the page · its exit code | `TestPageNotWrittenIsSaid` |
| The sentence beside a mark | `TestMarksSayWhatTheAgentDoes` |

**Left out on purpose.** No test of places, units or order; 01 holds them. No timing: the page is drawn once from a file
of at most about 84 KB in the trial.

### The trial

In `<container>/_test-findings/audit-remediation-planner/spec-03/`: a script that adds `beside` to the records of 01's
sketch from step 0's saved outputs, and one that draws a page from one record file. It ran on seven bundles; three pages were
looked at in Chrome (NodeGoat, vuln-symfony, the mockup wide and narrow). **It is a probe.** It draws no fork, it uses a table of addresses
inside the script, and nobody reviewed it. The build does not start from it.

### The user guide

`docs/audit/guides/remediation-plan.md` answers: how do I read the plan, what does each warning mean, where can I stop?
It has: how to get the page (`--remediation-facts`), the seven sections, the two places to stop and "derived", "in Audit's
own order", "needs your word", "major upgrade" (it says once that the Agent's cards call it a migration), each warning in one line, a project without a plan, and that `report.html` has the plan
too, for now. The other pages get one sentence with a link, and the guides on the files
of a run what [section 3](#3-scope) says. Its example is `vuln-nextjs`.

## 8. Execution sequence

**First failing test:** `TestCreditIsNeverAResult`, on `vuln-nextjs`.

1. **The values.** Why: the page can only show what the record has. `beside.go` with its check, then the adapter, the
   schema and `algorithm`. Run: `go test ./internal/remediationplan ./audit/internal/plansteps -count=1`.
2. **The words and the view.** Why: every sentence is part of the contract, and is testable without HTML. `words.go`,
   `view.go`, `recommend.go`. Run: `go test ./internal/planpage -count=1`.
3. **The page.** Template, CSS, bars; then the states S1 to S15.
4. **The commands.** `plan_page.go`, the names, criteria 1 and 3. Run: `go test ./audit/... -count=1`.
5. **The look,** the standard, the guide and its check, mutation checks, the full run, the count.

```go
// internal/planpage
func Write(w io.Writer, r remediationplan.Record) error

// internal/remediationplan
type Beside struct{ … } // the tables of D-2, with these JSON names, types and closed sets
func (p Project) WithBeside(b Beside) Project // no Beside and an open entry when the sums do not hold
func (r Record) Check() error                 // asked by planpage.Write
func Recommend(p Project) Recommendation      // Rule, Place, Credit, OptionA, OptionB, NotJudged, NoSeverities

// audit/internal/plansteps
func RunOf(f model.Findings, assessedAt string) remediationplan.Run
func FoundIn(f model.Findings, p model.Project) Found
func WithBeside(r remediationplan.Record, run remediationplan.Run, sources []Source) remediationplan.Record

// audit/cli
// writePlanPage reads remediation-plan.json in stage. No file, no page. The notice says why a page is
// missing; the error is that of a page that the disk refuses.
func writePlanPage(stage string) (notice string, err error)
func renderAt(…, said *digestSummary) error // calls it last, and adds the notice to said
```

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every decision that [blocks 03](implementation-plan.md#answer-before) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 27 hold, each with its evidence in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] `go test ./... -count=1`, `go vet ./...`, `gofmt -l audit agent scan cmd tools internal`, `docguard` and `mdlint`
      are clean.
- [ ] The diff has the files of section 3 only. The count of `tools/prsize` stands in the pull request beside 46.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The owner saw the first generated page beside the accepted one, with the [list of differences](#against-the-accepted-page).
- [ ] The requests for 04 and 05 are with the owner, so that checkpoint 2 stays short.

## 10. Open questions

The [list in the plan](implementation-plan.md#decisions-for-the-owner) has every decision for the owner once, and its column
"Blocks" says [what must be answered before 03](implementation-plan.md#answer-before). OQ-1 is its rows
Q5, Q6, Q9 and Q10, OQ-3 its row M, OQ-4 its row N, OQ-5 its row O. Its rows P (a failure costs only what it concerns) and
S (the page says what the Agent does with a mark) are the lead's answers to review pass 1, built in here. **The owner confirmed all of
these rows on 2026-12-28, as recommended** (run log, "Owner's answers").

### What waits for the owner

None of these has an answer yet. Pull request [#928](https://github.com/zazzcode/zazzles/pull/928) asks for each, with the lead's recommendation.

**Answered on 2026-12-29: the existing tests** (requests 1 to 3 of the pull request). Asked "May I change the eight tests, split between
#903 and #928?", the owner answered "Yes, split them". The tests of 02 that held the number of the rules as a literal take it from
the constant, in #903. Here, one line in the helper `handRecord` (`internal/remediationplan/build_test.go`) gives a hand record the
number of today, and one line in `TestQueryGoldens` (`audit/cli/query_test.go`) removes the record that was made from the findings
before the test changed them. No case is removed and no saved output changes.

| | What waits | Why it needs the owner |
|---|---|---|
| H-1 | An affected package without a fixed release, in a project without an order, is not in the record | Halt condition 2 |
| H-2 | Which line each file names that states a runtime, and its support, is not in the record | Halt condition 2 |
| Scope | Existing files outside the first file table: `.zazz/architecture/sca-design.md` (one line), `audit/cli/digest_output.go` (one line of a comment), `internal/remediationplan/saved.go` (**behavior:** `null` for `run` or `beside` is refused, as the published schema does). New product file outside it: `audit/internal/plansteps/found.go`, a split of `beside.go` for its size | Halt condition 4 |
| Sentences | The sentences of D-3 to D-6 that were corrected at the build, the verification and the reviews. [Section 13](#13-implementation-and-review-change-log) has the old and the new words | [Section 5](#5-agent-implementation-rules): an agent may not adapt them |
| Decision 2 | A forced version and a raise of a runtime ask for the owner's word | Taken as the lead recommends ([list](use-cases-and-objectives.md#decisions-for-the-owner)) |
| Decision 4 | What the rule of [D-6](#d-6--the-recommendation) prefers | The same |
| Criterion 23 | The rest of the rendered look: a print preview, a real 200 % zoom, a full keyboard walk and a screen reader. [The table of the look](https://github.com/zazzcode/zazzles/pull/928#issuecomment-8184197466) has what was done | A person does it |

**The other files that the first table did not name need no word.** `build_test.go` and `safety_test.go` have the owner's approval for names in
lists. `docs/audit/findings-schema.md`, `docs/audit/query.md` and `docs/audit/reference/manifest.md` are guides that the search of [section 3](#3-scope) finds.
The files inside `internal/planpage` and the new test files (`plan_beside_test.go` in `audit/cli`; `found_test.go`, `random_test.go` and
`severity_test.go` in `audit/internal/plansteps`) are what [section 5](#5-agent-implementation-rules) lets an agent adapt: files inside that package, and the test layout.

**OQ-1, confirmed by the owner on 2026-12-28: questions 5, 6, 9 and 10 of the proposal.** The recommendations of the plan are built in here:
units always named; "the same page" means sections, order, labels and colors with the list above; a fixed rule recommends;
the accepted page's colors, with two values changed. What that rule prefers is open ([D-6](#d-6--the-recommendation)). The owner sees the
first generated page beside the list.

**OQ-2, inherited from 01: its OQ-1 to OQ-3.** They do not stop this slice once 01 is built. The
[table](#if-the-owner-decides-otherwise) says what changes.

**OQ-3, answered by the owner on 2026-12-28: may 03 change files that 01 adds under `testdata/`?** The pull request begins with the
alert for changed tests. There are two cases:

1. *`algorithm` in the five hand records.* The recommendation was to avoid it in 01. 01 is built and merged, and its
   tests hold the number, so this case has no approval yet: the files are not changed, and the request is in the pull request.
2. *The draft schema,* which must stay equal to the published one. **Approved** (row M (2)): fields are only added.

**OQ-4, confirmed by the owner on 2026-12-28 (yes): may the first place to stop be recommended without its true count?** Rule 3 rests on Audit's
credit, and the sentence promises no number. The other way is rule 7 for every project with two
places to stop, until 07. The answer covers the missing count. Whether the rule should prefer what clears advisories at all is
[decision 4](#d-6--the-recommendation), and open.

**OQ-5, confirmed by the owner on 2026-12-28 (yes): may 03 add the section of [D-8](#d-8--styling-and-accessibility) to the HTML standard?** A page
without a view selector and without the two disclosures breaks the standard as it was. The section is in this pull
request, so that the rule and the page that needs it are judged together.

## 11. Run log

`.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "03", appended and never rewritten: standards checked,
answers to section 10, phase results, deviations, mutation checks, the look, the guide's check, the verifier's report,
each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for slice 03 of the Audit remediation planner in the Zazzles repository.
Worktree: audit-remediation-planner. Branch: planner-03-page, from the reviewed head of
planner-02-bundle-record, which is not merged (the owner allowed the stack). Verify both, and git status.

Contract: .zazz/specifications/initiatives/audit-remediation-planner/03-page-stage-1.md. Read it end to end, then
section "03" of .zazz/ephemeral/audit-remediation-planner-run-log.md, then what section 1 names. Open the accepted page
and the mockup in a browser.

1. Stop if a row of the plan's list whose column "Blocks" names 03 has no answer. Log the answers.
2. Check what this page takes from 02 against the code of its branch. Report a difference before you write code.
3. Look the file list of section 3 up in .zazz/standards/index.yaml.
4. Work through section 8 in order, test first. Tracking is the run log only.
5. You may give the template and CSS, and later the guide, to one agent (model: Sonnet). Put the model in brackets at
   the start of its description. Give it other files than yours.
6. The page reads the record and nothing else. A value that is missing is a halt, not a second file.
7. No ecosystem's name in a condition. No file outside section 3. Halt on any condition of section 5.
8. Run the mutation checks of section 7, the look of criterion 23 and the checks of section 9.
9. Start a verifier (model: Opus) that did not write the code:
   "Verify slice 03 against its specification, section 6. Run the test or command of each criterion yourself. Open the
   pages of criterion 23. Compare each number of one npm and one PHP page with the record. Compare the diff with
   section 3. Change nothing. Return PASS or FAIL for each criterion with evidence."
10. Open a draft pull request to planner-02-bundle-record with the evidence for each criterion and the count. Do not merge.
```

## 13. Implementation and review change log

**A later block holds over an earlier one.** The sections above have the last form of each sentence.

**2026-12-28, before approval and before any build** (editor, model: Opus). 03 was brought into agreement with 01, 02 and
the plan.

| Section | Change | Reason |
|---|---|---|
| D-1, criterion 3 | The page follows the record, also when `report` leaves the record in place | 02 keeps the record without `raw/`; 03 would have removed the page |
| D-2, D-3 | `run.assessed_at` instead of `run.generated_at` | `generated_at` changes at each replay (02, D-2) |
| D-2 | This section owns `run` and `beside`; 01 owns the shape. The sentence on `algorithm` is the one of 01 and 02 | One owner, one wording |
| D-4, S4, criterion 13 | Eight reasons for no plan. The sentence for a run without recommendations promises no plan | 01 has the new reason `evaluation_unsupported` |
| 3, criterion 22, OQ-3 | 01's draft schema is in the scope | 02 has a test that it equals the published schema, which 03 changes |
| D-8, OQ-5 | The section of the HTML standard is a question of its own | It changes a standard |
| 1 to 5 | "Assumed of 02" is replaced by references to 02 | 02 is written |
| 10 | Pointer to the one list of decisions | One list for the owner |

**2026-12-28, review pass 1** (two independent reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
reviewer nor author). Before approval and before any build.

| Finding | Section | Change | Reason |
|---|---|---|---|
| Plan rock 1 | D-3, the mockup | The text of checkpoint 2 names no file and no stack | It was false for PHP and Python, whose plan is not in `digest.md` |
| Plan rock 2 | Invariant 5, D-3, D-10, criteria 10 and 27 | One sentence beside each mark on what the Agent does today, until `owner-decisions.md` is built | The Agent applies forced versions without asking until checkpoint 6. The lead's decision S |
| 03-A | Invariants 7 and 8, D-1, D-2, criteria 19 and 26 | A page that cannot be drawn costs the page, with exit 3. Sums that do not hold cost one project its `beside` | A missing sentence threw the audit away. The lead's decision P |
| 03-B | D-2, criterion 25 | Tables with names, types, required keys, closed sets and readers; an example | A published contract was prose |
| 01-B | D-5, S13 and S14 | Two states | The page had none for them |
| 01-C | D-4, S15 | `plan_not_placed` and its checks | 01 has the new reason |
| 01-D | D-9, scope | The pattern of a release page is a typed fact | The adapter looks nothing up by name |
| 01-E, 01-F | D-3, D-4 | Sentences for `not_known`, `range_not_read` and `list_cut` | 01 has them |
| 02-C | D-2, scope | A corrected word raises `algorithm`; `expected/2/` | Said, and guarded by the test of 02 |
| 03-C, 03-D | Against the accepted page | What a step clears is only a count; six rows added | The owner approves this list |
| 03-E | The mockup | Its fixed sentences are those of this page | One sentence of it was false |

**2026-12-28, review pass 2** (two fresh independent reviewers, model: Opus; repaired by a fixer, model: Opus, that is no
reviewer and not the fixer of pass 1). Before approval and before any build.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 03-F | D-2 (the check), S4, criterion 19 | An exploited package need not stand in a step | A project whose exploited package has no repair would have lost its `beside` and the warning |
| 03-G, plan 11 | 3, 9, disagreement 11 | `audit/cli/manifest.go` is in the scope; 40 counted | The notice passes through it, and a file outside the scope is a halt |
| 03-H | D-3, S14 | "(derived)" only when Option A is derived; two columns for a migration alone with an evaluated Option A | The title was false for an evaluated Option A |
| 03-I | D-5 | The table of states is one table | An empty line cut S13 to S15 off |
| Plan 6 | D-3, D-10 | One sentence stands between the build of `owner-decisions.md` and 08 | The page does not read the entries before 08 |
| Plan 1 | D-2 | Pointer to the one order of the reader's checks | One place states it |
| Plan 3 | 3, 5, 9, 10, 12 | What blocks 03 stands in the plan's list only | It stood in several places, and they differed |

**2026-12-28, review pass 3** (one fresh independent reviewer, model: Opus; repaired by a fixer, model: Opus, that is neither
the reviewer nor an earlier fixer). Before approval and before any build. The number is that of the finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 1 | 3, 7 (the user guide), 9, disagreement 11 | A rule completes the list of guides that name the files of a run. Six are known; 46 counted | The page adds a file, a managed name and a cause of exit 3, and the scope had none of these guides |

**2026-12-29, the owner's direction during the build** (recorded by the lead, model: Claude Fable 5.2).

The owner gave this direction on 2026-12-28, after this page was drafted. Its record is
[use cases and objectives](use-cases-and-objectives.md), which the owner merged, with rows 5, 6, 8 and 10 of
[where today's documents differ](use-cases-and-objectives.md#where-todays-documents-differ) naming this slice. **Where a
sentence above differs from a row below, the row holds.** The sections above were brought in line with it at the build.

| # | What changes | Where | Why |
|---:|---|---|---|
| C-1 | The unit's field is `marks`, with the words `runtime`, `forced_version` and `migration`. It was `needs_word` | Everywhere this page named the field | Slice 01 as built and merged: the record states the fact, and which mark asks for a word is policy (row 8) |
| C-2 | **A major upgrade does not ask for the owner's word.** A unit marked `migration` is not listed under "Needs your word" and carries no such tag. It is tagged "Major upgrade", in violet as before, and its sentence is: "A major upgrade: at least one step leaves its version line. You approve it by merging its pull requests." | D-3: sections 1 and 3, the line below the tree, the opening example | The owner: the approval is which set of pull requests the owner merges (objective 4, row 5) |
| C-3 | The sentence "Today the remediation Agent does not ask before it prepares a migration, and its pull request does not carry this mark" is gone. The table of [what the Agent does with a mark today](#what-the-agent-does-with-a-mark-today) keeps its rows for `forced_version` and `runtime` | D-3; criteria 6 and 27 | With C-2 the Agent's cards and the page agree on a major upgrade, so there is no difference to print |
| C-4 | **A forced version and a runtime raise keep "Needs your word",** with their sentences on today. A unit that stands on a marked raise carries the raise's mark, as the record says, and the page says that the mark comes from the raise | D-3 | The lead's recommendation for [decision 2](use-cases-and-objectives.md#decisions-for-the-owner), which the owner has not decided: a library's publisher does not accept the forced version, and a raise changes where the application runs. If the owner decides otherwise, two rows of the table and two tags leave |
| C-5 | **Each project's part opens by saying which form its plan has,** in the owner's words, before the sentence on what to decide: `one_stack` and `migration_alone`: "One recommended plan." `migration_on_top`: "One recommended plan with one option: a place to stop below the major upgrades." `fork`: "Two separate plans that share their first pull requests. You merge one of them." `none`: "No plan." | D-3, section 1, as the first line of its table of shapes | [The forms of a plan](use-cases-and-objectives.md#the-forms-of-a-plan): one plan, one plan with a few options, or two plans |
| C-6 | **A fork names its question in plain words.** For each entry of `written_by_both`: the value, its file, what Option A writes and what Option B writes, and for an entry with `forces` that it is a forced version and not a declaration. Then what each plan has that the other lacks: the number of its own steps and their names in a fold. A fork without such an entry has the second part only | D-3, section 1; state S5 | The owner's example: the only big question was the line of the framework and of the runtime, and the rest were simple version changes |
| C-7 | **The words on the page are "major upgrade"** wherever this page's sentences say "migration". The record's values `migration_on_top`, `migration_alone` and `migration` stay. The guide says once that the Agent's cards call a major upgrade a migration | D-3 to D-6, the guide | The owner's word for it, and that of the merged use cases page |
| C-8 | **The picture stands for a simple sequence too.** D-7 already draws the tree for every ordered plan; the tests of S2, S3 and S13 now assert it, and the rendered look judges it | D-5, D-7, criterion 8 | The owner: "and still want the flow diagram for a simple sequence" |
| C-9 | **The recommendation says what it is about.** D-6 keeps its seven rows. The sentence under the box becomes: "A fixed rule makes this sentence from the plan's numbers. It compares what clears advisories. It does not count being on a newer version as a benefit, it counts no forced version, and it does not know how much work a major upgrade is." For rules 6 and 7 of a fork it is the sentence of B-1 below | D-6 | Row 6. Keeping the seven rules is the lead's recommendation for [decision 4](use-cases-and-objectives.md#decisions-for-the-owner); not decided by the owner. Being more current is a benefit that this rule does not see, and the page must not hide that |
| C-10 | **The place of the links to the pull requests is named.** At stage 1 no pull request exists, and the page says so. The column "State" of section 3 is where slice 09 puts each pull request's link and state, and the box is where slice 10 puts the link to the plan's own pull request | D-10 | Objective 7 and row 10: the owner steps through the pull requests from the page. No link is drawn in this slice |

Not changed: the invariants, the fields of D-2, the states of D-5 except S5's question, the order of the sections, the
scope and the checkpoint text. Invariant 5 now names the sentence beside each of the two marks that ask for a word.

**2026-12-29, the build of the page** (B-1 to B-4 decided by the lead, model: Claude Fable 5.2; the others are the smallest
corrections of the builder, model: Opus, where a sentence could not be built as written). The sections above say it already.

| # | Section | Change | Reason |
|---:|---|---|---|
| B-1 | D-6, C-9 | A fork (rules 6 and 7) has its own sentence, which says that forced versions are included | A fork compares what is open at each end, and an end includes its forced versions |
| B-2 | D-4 | Sentences for an exploited entry, `judged_on` and `release_age` that are not known, and for a cut list of what stays open | They had none |
| B-3 | D-9 | An address is a link only when it is `https`, with a host and without a user name. Any other prints the ID or the name. No Python or PHP release has an address in today's records | Criterion 4; D-9 asks for a saved copy that says `public` |
| B-4 | D-5 | `Write` refuses a record that `Record.Check` refuses, and writes nothing then. `Check` takes a record apart, builds it again with `Build` and compares, and asks `WithBeside` about the values beside the plan. It does not ask for the number of the algorithm, which `Decode` does | One rule for what holds, in the package that owns it |
| B-5 | D-3 | "Every number in this part counts affected copies, where it names nothing else." | Steps, files and pull requests are counted too, each with its noun |
| B-6 | D-3 | "up to here" in the count of an end when there are two ends | "Every planned pull request" was false for Option A |
| B-7 | D-3, S8 | Forced versions share a row and a box when they are of one part and stand on the same pull request | One row for two parents would give a false parent and false marks. In every sample it is one row for a part |
| B-8 | D-3 | An inherited mark `migration` adds "The mark comes from the major upgrade that it stands on." | A runtime or a forced version has no step that is the major upgrade |
| B-9 | D-3 | When no ordinary step of Option B is known to leave its line: "Treated as a major upgrade: whether its steps leave their version line is not known from the versions. You approve it by merging its pull requests." Where that is open for no step, 4b-1 below holds | "At least one step leaves its version line" would say more than the record |
| B-10 | D-3, section 4 | "N packages move across a version line as part of a step", each with the step | "By another step" was false for a package that comes with its own upgrade |
| B-11 | D-3, section 4 | A project without a plan has only the labels Runtime, Limits, and Known to be exploited, each when it has something to say. A list of exploited advisories that was not read counts as something | The others speak of a plan; no empty section (S4) |
| B-12 | D-5, S11 | An empty project also has the line "No plan." | C-5 |
| B-13 | D-6 | Rules 4, 5 and 6 have their words for each result. Rule 1 has no sentence on the fixed rule | D-6 asks for the trial in each sentence; "as 3 or 4" was no sentence |
| B-14 | D-7 | A fork has three bars | An end is Option A or Option B, so a fourth place never has a row |
| B-15 | Criterion 16 | For every project with an ordered plan | S4 and S11 leave the label out |
| B-16 | D-3, section 3; C-10 | Above the table: "All are planned. No pull request exists yet, so the column "State" has no link." The box is as D-3 has it | The place is named, and nothing is announced |

**2026-12-29, the build of the commands** (builder, model: Opus). The sections above say it already.

| # | Section | Change | Reason |
|---:|---|---|---|
| K-1 | D-1 | The line about the page is the last on standard error, after the lines about the plan. Without a record only the record's line is said | The lead's choice. One cause has one line |
| K-2 | D-1 | A page that the disk refuses while it is staged ends the command, and nothing is published. One that cannot be read back or drawn is a notice | The rule of 02 for every staged file |
| K-3 | 3, 8 | `renderAt` calls `writePlanPage` for every command and gets the summary that the command prints. The notice joins the lines about the plan and sets the same mark for exit 3 | One call and one way to the console, so that no command can drop a notice. `main.go` does not change, and `digest_output.go` only in one comment |
| K-4 | D-2, 3 | The severity of an advisory is `digest.NormalBand`, and `beside.go` has no mapping of its own. `TestSeveritiesAreThoseOfTheRows` holds the counts to those of the real digest | The two mappings differed for a word in capitals, such as "High": the counts then fell below 0 and the project lost its `beside` |
| K-5 | 3 | The table names `severity_test.go` and the existing `build_test.go` | They are in the diff |

**2026-12-29, verification** (verifier, model: Opus; guide follower, model: Sonnet; repaired by a fixer, model: Opus, that is neither
builder, guide writer, verifier nor follower). The sections above say it already. **No field was added to the record.**

| Finding | Section | Old words | New words, or what changed |
|---|---|---|---|
| V-1, G-4 | D-3, section 1 | "4 affected packages today: 1 critical and 3 moderate." and a table that did not say what it leaves out | After the count: "This counts every affected package, listed below or not." Above the table: "This table lists only the affected packages for which Audit's search found a release with a fix. An affected package without one is not in it, and it can be the most severe of all. Where to look: findings.json" **Open, halt condition 2:** the name, version, severity and advisories of a package without a pin are not in the record |
| V-2 | D-4; D-3, section 4 | "The project does not say which runtime it uses." and "Named in 2 files: …" | "Which line of python the project uses today is not in the saved data. 2 files name python: …" For an entry with `runtime_not_stated`: "Which runtime the project uses today is not in the saved data." **Open, halt condition 2:** which line each file names, and its support |
| V-2 | D-4, `judged_on` | "… is not known: no runtime of today is saved." | "… is not known: which line it uses today is not in the saved data." |
| V-3 | D-3, marks | Under "Needs your word" also: "A major upgrade: … The mark comes from the major upgrade that it stands on." | That sentence stands under "Major upgrade" and in section 3 only. Under "Needs your word": "Merged only with the major upgrade that it stands on: B, 1 of 1." |
| V-4 | D-3 | "Where to look: remediation.json, the groups of project ." | The same text of the record in a `code` element, without an added full stop. The page's own: "the project at the top of the repository (.)". The record keeps its text, because the existing `TestPlanOnRealBundles` asserts it |
| V-5 | D-6 | Rule 7 for F1 and F2: "The rule compares what the parts clear, and Audit has not worked that out." | "The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them." Below it stands the sentence of a fork, not the one of rules 2 to 5 |
| V-6 | 7 | Tests of single sentences | Every number twice, see section 7 |
| V-8 | Both indexes | "not built" | The state of 02 and 03 |
| V-9 | D-3, sections 1 and 4 | "2 steps leave their version line. Expect code changes." | In section 1: "2 steps leave their version line, so code changes are likely. That is a hint from the version numbers." In section 4, before the names: "2 steps leave their version line, so code changes are likely (a hint from the version numbers):" |
| V-9 | D-3 | "All 12" | "All 12 steps", with the noun of the list |
| V-9 | D-7 | "1 of 1 affected packages cleared" | "1 of 1 affected package cleared" |
| V-9 | D-3, marks | "… does not ask before it raises a runtime, and its pull request does not carry this mark." The same for a forced version | "… does not ask before it raises a runtime, unless stricter instructions apply. Its pull request does not carry this mark." |
| G-5 | D-3, section 1 | "Worked out on php 8.6.x, not on the runtime that the project states today." | The same, and: "What the plan clears was worked out on that line only. It was not worked out for the runtime of today." When today's runtime is not known, only the first of the two |
| G-6 | D-3, section 1 | "No option to choose" above columns named Option A and Option B | Before it: "Option A and Option B name the two places to stop on this one stack, not two stacks." |
| G-7 | D-3, section 3 | The list of what a step shows did not name its identifier | Named: the identifier is the row's name in the saved files, which "Where to look" names. The lead's decision; the page did not change |

**2026-12-29, review pass 1, part a** (reviewer, model: Opus; repaired by a fixer, model: Opus, that is neither builder,
verifier, earlier fixer nor reviewer). No field, type, required key or closed set changed, and `algorithm` stays 2.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 1a-1 | D-2, [when the list counts as read](#when-the-list-counts-as-read) | `exploited.list` is `read` only when the list answered for every advisory, or provably had nothing to answer. `not_applicable` alone is no answer | After a failed OSV lookup the page said "None of this project's advisories is on the list", and nobody had asked the list |
| 1a-2 | D-2, [how a finding is joined](#how-a-finding-is-joined) | One key joins findings with copies, rows and entries of the plan. Without a sure join nothing is `cleared` | A package that the report names by its alias was "cleared" and stayed open |
| 1a-3 | D-2, [what `checks` says](#what-checks-says) | The two lists follow from what the run saved, with a test for each of the nine reasons | One pair of sentences claimed a search for projects that had none |
| 1a-4 | Invariant 4, D-2 | Texts are cleaned without a limit of length | A reason and a path were cut at 200 characters, and nothing said so |
| 1a-5 | D-2 (the check, addresses) | The check refuses what the published schema refuses. An address that is no plain web address is `null`. Tests for the 22 surviving mutants | Rules of the contract had no test |
| 1a-6 | D-6, rule 5 | "and the credit … is worked out (else rule 7)" | The code and `TestRecommend` had it, the table did not |
| 1a-7 | None | None | The existing test needs its entries, and the second comparison costs nothing |
| 1a-8 | None | The rule "no severity grows from today to an end" is not added | It is not sound. A package without a sure finding counts as `unknown` at an end, also when none is `unknown` today, and the project would lose its `beside`. `Build` also takes ends from a planner whose step brings in a new affected version |

**2026-12-29, review pass 1, parts b and c** (two reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
builder, verifier, earlier fixer nor reviewer). The sections above say it already. No field and no byte of the record changed.

| Finding | Section | Old words | New words, or what changed |
|---|---|---|---|
| 1b-1 | D-3, D-7 | Two entries "Beside PR 2 · 1 forced version" before the first place to stop, one of them Option B's | "1 forced version, only for Option B", drawn after the first place to stop, with "Belongs to the second place to stop (Option B). Leave it out if you stop at the first." One function says it in the box, the row and the matter. A raise under "Needs your word" has its pull request in brackets |
| 1b-2 | D-7 | Two branches "Also on PR 2", and no first place to stop | One rule: the record's order, and each place to stop after its last unit. "Stands on PR 2." where the box above is another one. "Also on …" is gone |
| 1b-3 | D-3 | "0 affected packages" for a project that was not audited | "not known: Audit did not audit this project" |
| 1b-4 | 7 | The second computation ran on chosen records | It runs on 400 records made at random too, and tells whole texts again. All 22 surviving mutants fail a test; none is equivalent |
| 1b-5 | D-6 | For a fork with credited ends: "The rule compares what the parts clear, and Audit has not worked that out." | "The rule for two plans compares two ends that were each judged with all their steps in place, and here at least one was not." `Recommendation` has the field `NotJudged`; it is not saved |
| 1b-6 | D-3, section 4 | "Two parts of this plan raise it." | "3 parts of this page raise it.", counting planned raises only. Without a plan: "Raise kiln from 7 to 9: in no plan, so no pull request is planned for it." |
| 1b-7 | D-4 | "No other project of this page is affected." | "This concerns this project only." |
| 1b-8 | D-3, section 7 | "No step writes a release." for an empty list | The same only where no step writes one. Else "Steps that write a release which the list of this record does not have: 2 of 5." |
| 1b-9, 1c-2 | D-3 | "Every number in this part counts affected packages." | "…, where it names nothing else." in every part with a number |
| 1b-10 | D-3, section 1 | "Whether 2 steps more leave their version line is not known." | "Whether 2 more steps leave …", or "Whether 2 steps leave …" when none was named before. Forced versions apart |
| 1b-11, 1c-8 | D-3 | Identifiers in prose type | In `code`, by one template |
| 1b-12 | D-9 | `https://:443/x` was a link | Text: the host name is asked |
| 1b-13 | None | The comment on `beside` | It says what the code does |
| 1b-14 | D-3, D-6 | "There is no plan to decide on.", "No recommendation: there is no plan.", the facts of a raise in section 4, "No step writes a release." without a plan | Gone. Section 4: "Raise php from 8.1.x to 8.6.x: see section 1." D-3 and D-6 had asked for the repetition |
| 1b-15 | None | None | Left: the Agent's cards speak of a runtime upgrade and say nothing of a change that keeps the line |
| 1b-15, found beside it | D-3, marks | "The mark comes from the runtime raise that it stands on." | "The mark comes from the change of the runtime that it stands on." A change of the build is no raise |
| 1b-16 | D-3 | "Each pull request" as the name of two regions | "Each pull request, project web (npm)" with several projects |
| After 1a-1 | D-3, section 4 | "The list of known-exploited advisories was not read, so whether an advisory of this project is on it is not known.", and "… whether another one is on it …" beside entries | "The list of known-exploited advisories did not answer for every advisory of this project, so one that is not named here can still be on it." |
| After 1a-2 | D-4 | "Whether it is cleared is not known: the saved lists do not say whether this version stays open." | "Where the state is not known, the saved data does not say whether that version stays open.", once, with the place to look from the record |
| After 1a-2 | D-4 | "The saved list of packages is cut. The counts are complete, but a package that stays open can be missing by name, with its advisories." | "The counts are complete, but the list is not: a package that stays open can be missing by name, or without its advisories." |
| After 1a-2 | D-3, section 4 | None | "Section 5 has no package of this name and version. It can stand there under the name of the installed copy." |
| `python-eol-plan` | D-3, section 5 | None | "What stays open was worked out on python 3.9.x, the runtime of today. For these the plan also has a step that waits for the change of python: zz-tool 1.0.0, zz-web 1.0.0" |
| Found by the random records | D-3, D-7 | A count of today that is not known: "Base: not worked out today" and "not worked out for this part alone"; an evaluated Option A without a step: two ends "everything"; no affected dependency: bars without a bar; entries of the exploited list lost when nothing is counted; "The planned build is from …" without a plan | "how many are affected today was not worked out"; two places to stop; "0 affected packages today, so there is no bar."; the entries are printed; "The new build is from …" |
| 1c-1 | 3, 5, 6, 10, 12, D-6, D-8 | Questions "for the owner", "to confirm", "01 is not built", "02 merged" | The owner's answers of 2026-12-28, the real base and the approval for names in lists |
| 1c-2 | Invariant 5, D-3, D-6, 8, K-3 | Sentences that differed from the page or the diff | Brought in line |
| 1c-3 | D-3, C-9, the table of other decisions | The rules read as the owner's | "The lead's recommendation; not decided by the owner", and a row for decisions 2 and 4 |
| 1c-9 | C-9, B-1 | Rule 6 | Rules 6 and 7 of a fork |

**2026-12-29, review pass 2, parts b and c** (two reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
builder, verifier, earlier fixer nor reviewer). No field and no byte of the record changed by this repair. **The approach of the page's
tests changed:** the tests compared the plain text of chosen places, and three times a review found something that stood outside. Now they
tell the whole page a second time, with what a reader gets beside the text, and nothing can stand on it that is not compared.

| Finding | Section | Old words | New words, or what changed |
|---|---|---|---|
| 2b-1 | 7, D-4, D-8 | The second computation read plain text of chosen places, and shared four tables of words with the page | [The whole page twice](#7-test-strategy). D-4 names the open fields, which only the page did. D-8 says what the amber of a warning adds |
| 2b-2 | D-3, sections 1 to 5 and 7 | In a fork "4 forced versions." where Option A has 1 and Option B 3; "3 steps wait for it: `sail`, `sail`, `mast`" | One rule: every number and list belongs to a place to stop or to one part. "Only for Option A: 1 forced version. …", "Only for Option B: 3 forced versions. …". It holds for Across a line, Forced versions, Other versions than asked for, the steps that wait for a runtime (section 1, the box and the row), the credits of a place that was not worked out, the step that waits in section 5, and the releases that the list lacks. The label "Forced versions" said "Option A: " before |
| 2b-3 | D-3, marks; B-9 | "… whether its steps leave their version line is not known from the versions." also when all stay inside | "Treated as a major upgrade only because Option A does not have it: none of its steps leaves its version line. You approve it by merging its pull requests." |
| 2b-4 | D-4 | `--remediation-facts` and `remediation.json` in prose type | In `code`. The test has no exception for these sentences |
| 2b-5 | D-3 | "This counts every affected package, listed below or not." | "This counts every affected package that Audit found, listed below or not." |
| 2b-5, the other sentences | D-3, D-4 | "Every number in this part counts affected copies, where it names nothing else." | "Every number in this part counts affected copies that Audit found, where it names nothing else." |
| The same | D-3, section 5 | "Nothing, when every planned pull request is merged and holds. …" and "After Option B: nothing." | "Nothing of what Audit found, when every planned pull request is merged and holds. …" and "After Option B: nothing of what Audit found." |
| The same | D-3, section 4 | "None of this project's advisories is on the list." | "None of the advisories that Audit found for this project is on the list." |
| The same | D-4 | "The counts are complete, but the list is not: …" | "The counts have all that Audit found, but the list does not: …" |
| 2b-6 | None | A branch that nothing reaches | Gone. Every statement of the page's code is run by a test |
| 2b-7 | D-3, section 1 | "Audit credits the 1 forced version beside them …" after one step | "… beside it …"; without a line on the steps, "the 1 forced version" alone |
| 2b-7 | D-3, section 1 | "1 step that needs one of these, or that only Option B holds:" | Under "Only for Option B": "1 step does not leave its version line:" |
| 2b-7, found beside it | D-3, section 4 | "For 1 forced version this is not known, because a library's range could not be read." and "1 forced version. Each gives …" | "Whether a library accepts 1 forced version is not known, because its range could not be read." and "1 forced version. It gives …" |
| After the change of [D-2](#when-the-list-counts-as-read) in the same pass | D-3, section 4 | "The list of known-exploited advisories did not answer for every advisory of this project, …" | "The list of known-exploited advisories is not known to have answered for every advisory of this project, …" |
| 2b-8 | None | The error says "project yard: project yard, …" | The check returns each error with the project named once. Prepared by the fixer of the page, applied by the lead in `internal/remediationplan/check.go` |
| Note of the page's reviewer | D-3 | "5 of 3 affected packages cleared" and "-2 affected packages" for a record that clears more than is affected today | "5 affected packages cleared", and "Not known: more is counted as cleared than is affected today." |
| Found beside 2b-6 | D-3 | A change of the build of which the line is not known: "keep the line: line of kiln is …" | "Change the build, keep the line." The entry in `open` says the rest |
| 2c-2 | D-6, OQ-1, OQ-4 | The rule as confirmed by the owner | Confirmed: a fixed, printed rule recommends. Open: decision 4, what it prefers |
| 2c-3 | D-3, D-5, D-7, D-9, the mockup | Sentences that differed from the page and from rows above | Every row of this section was compared with its section, and the section has the last form |
| 2c-4 | None | `docs/audit/reference/records.md`: `read` without the condition that the run asks the list | The sentence follows [when the list counts as read](#when-the-list-counts-as-read) |
| 2c-5 | 3, 10 | Nothing said that the scope and the sentences wait | [What waits for the owner](#what-waits-for-the-owner) |
| 2c-6 | 13 | None | The first line of this section |

**2026-12-29, review pass 2, part a** (reviewer, model: Opus; repaired by a fixer, model: Opus, that is neither builder,
verifier, earlier fixer nor reviewer). Two approaches changed: what the list answered now rests on proof in the saved data
and not on the word of a state, and the adapter's values are counted a second time on projects made at random, copy by copy.
No field, type, required key or closed set changed, `algorithm` stays 2, and no saved record changed.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 2a-1 | D-2, [when the list counts as read](#when-the-list-counts-as-read) | `read` needs an entry with the version of a catalog for each CVE, or the OSV record that names none | A saved "not found" of the catalog is `cached` in an offline run, and the page said that no advisory is on the list |
| 2a-2 | None | `TestRandomProjectsAreCountedTwice`. Of the 23 surviving mutants 21 fail a test, and two change nothing | Cases chosen by hand did not cover the joins, for the second time |
| 2a-3 | D-2 (the check) | `null` for `run` or `beside` is refused | The schema refuses it, and the reader took it |
| 2a-4 | D-2, [how a finding is joined](#how-a-finding-is-joined) | A version with a copy that Audit did not judge is `not_known`, not `cleared` | A false all-clear, as soon as a run with such a copy has a plan |
| 2a-5 | None | An open entry about `beside.stays_open` stands once | Two equal entries stood in `open` |
| 2a-6 | D-2 (text) | Which values are identifiers and which are addresses. `run.assessed_at` is cleaned too | "Every text" was not true |
| Note of the page's reviewer | None | The rule "no end clears more than is affected today" is not added | It is not sound. A project without counted copies counts packages today and covered locations at an end. A Python project with one package in two lockfiles has 1 affected and 2 cleared, and the whole page would be refused. Its `beside` is refused already |

**2026-12-29, review pass 3, parts b and c** (two reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
builder, verifier, earlier fixer nor reviewer). No field and no byte of the record changed by this repair. **The list of exceptions of the
whole-page comparison is nearly empty now:** it was the fourth time that something stood outside, so the list was shortened instead of
adding a test for each entry.

| Finding | Section | Old words | New words, or what changed |
|---|---|---|---|
| 3b-1 | 7, D-7 | `outside` had classes for size and place, `role`, `tabindex`, `scope`, `aria-hidden` and the places in a drawing. One assertion of `TestPageStructure` could never fail | Only the numbers of the places in a drawing are left out, and `TestBarsHaveTheirShareOfTheLongest` computes each again. All else is compared, and a drawing as the eye reads it. Six checks that could read nothing without failing now ask that there is something to read. Five class names without a style are gone from the page, and a release heads its row in section 7 |
| 3b-2 | 7 | No record decided some rules | Records for a runtime of today without a planned change, in each state; a value that is both declared and forced; one entry left out; texts of today that are not known; two whole plans; pieces at the edge of what a bar can show; and an address that cannot be parsed. Each condition, number and text of the page's code was changed once by a program; what survives changes nothing on the page. Conditions that no record can decide are gone |
| 3b-3 | D-3, marks; B-9 | "Treated as a major upgrade only because Option A does not have it: none of its steps leaves its version line. …" under "Only for Option B" | "Treated as a major upgrade only because it stands in Option B alone: none of its steps leaves its version line. You approve it by merging its pull requests." The card has no "Only for Option B" then, because the sentence says it |
| 3b-4 | D-3, section 7 | "The releases that the steps write: 8" for a fork | "Common pull requests: The releases that the steps write: …", "Only for Option A: …" and "Only for Option B: …", each with its own number and list |
| 3b-4, found beside it | D-3, section 1 | Under a raise: "PR 3, A, 1 of 1 and B, 1 of 1: The mark comes from the change of the runtime that it stands on." | One line for each part: "Common pull requests: PR 3: The mark …", "Only for Option A: A, 1 of 1: The mark …", "Only for Option B: B, 1 of 1: The mark …" |
| 3b-5 | D-8 | The colors had no value on this page | D-8 names them, and `TestPageColorsAreReadable` reads which color each class has. The severities are four blues and a gray |
| 3b-6 | 7 | One changed sentence gave 231 KB of failures | Three pages, and how many more differ |
| 3b-7 | D-3, section 1; the opening example | "No option to choose: you decide how far up to merge." | "You decide how far up to merge." The other "No option to choose: there is one stack." stands below "One recommended plan." and stays |
| 3b-7 | D-3, section 1 | "Common pull requests: Audit credits these steps with 4 affected copies, …" in a first column that holds nothing else | "Audit credits these steps with 4 affected copies, …" A column with several parts still names each |
| After 3a-1 | D-3, section 6 | "Dust List: no state is saved" | "Dust List: no state is saved for this run's advisories" |
| 3c-2 | 3, 10 | "Two files outside the first file table" | The row "Scope" names `saved.go`, with its behavior, and `found.go`; below the list stands why the other files need no word |
| 3c-3 | 3, 7 | The adapter's `random_test.go` was not named | Named with what it holds. Every path of the diff was compared with section 3 |
| 3c-5 | None | The guide did not explain the words of the parts, nor that the list may not have answered for all | One row, and one sentence |

**2026-12-29, review pass 3, part a** (reviewer, model: Opus; repaired by a fixer, model: Opus, that is neither builder,
verifier, earlier fixer nor reviewer). No field, type, required key or closed set changed, `algorithm` stays 2, and no saved
record changed.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 3a-1 | D-2, `run.sources` and [what the words about the run rest on](#what-the-words-about-the-run-rest-on) | The states are those saved for the advisories, with and without recommendations. Without a saved state the list is empty. The names are the same in both cases: `CISA KEV`, not `kev` | "fetched" stood beside a source that failed, and beside a list that nobody asked: the third form of a word about the run taken as proof |
| Found beside 3a-1 | D-2, [what `checks` says](#what-checks-says) | A project that failed in part does not say that the installed versions were compared | The same assumption. One of two lockfiles can fail, and the findings of the other one stay |
| 3a-2 | None | `TestRandomProjectsAreCountedTwice` also counts `fit`, `support` and the texts of `reason` and `way`. Cases for a state at a place where the plan does not end, and for the project's name in each error of the check | Rules of these values could be lost without a failing test, for the third time |
| 3a-3 | D-2, [when the list counts as read](#when-the-list-counts-as-read) | The limit names a CVE that only the record of an alias has | Such a CVE is not saved, so nobody asks the list about it |
| 3a-4 | None | The test writes out the rule that an empty text is `null` | Its comment said that it calls no function of the adapter |
| 3a-5 | None | Stays | The second reading of the document finds the two nulls, and costs nothing that counts |

**2026-12-29, review pass 4** (three reviewers, model: Opus; repaired once, as the owner allowed for this slice, by a fixer, model:
Opus, that is neither builder, verifier, earlier fixer nor reviewer). No field, type, required key or closed set changed, and
`algorithm` stays 2. The records of three of the nine real folders changed: two sentences of `checks`, and `facts_sha256` with them.

| Finding | Section | Old words | New words, or what changed |
|---|---|---|---|
| 4a-1 | D-2, [what `checks` says](#what-checks-says) | "The installed versions were compared with the advisories." for each project that did not fail | "Installed versions were compared with the advisories." where a limit of the run leaves something of the project unchecked. "Not done" names it: "The packages that the listed ones bring in, if the requirements files do not list them." The words are those of the digest |
| 4a-2 | None | No case for copies that stay open and have no next step | One case in `TestChecksAreThoseThatWereMade`. Two more rows: a failed project with a lockfile, and one with a saved state |
| 4a-3 | None | Stays | It errs on the safe side, and the saved status does not tell the two cases apart |
| 4a-4 | None | Stays | A file of its own for the generator would add to the counted files |
| 4b-1 | D-3, section 1 | "1 step does not leave its version line: parser", "2 steps do not leave their version line: …" | "1 other step: parser", "2 other steps: …". The step's own package can move across a line |
| 4b-1 | D-3, marks; B-9 | "Treated as a major upgrade only because it stands in Option B alone: none of its steps leaves its version line. You approve it by merging its pull requests." | "Treated as a major upgrade only because it stands in Option B alone. You approve it by merging its pull requests." |
| 4b-2 | None | No test for a sentence in `code`, nor for the character set | One line each in `TestIdentifiersStandInCode` and `TestPageStructure` |
| 4b-3 | None | Two texts that no page can have, a comment on another function, and a count of 12 beside 15 packages | The texts are gone, the comment says what `rowsOf` does, and the two numbers agree |
| 4b-4 | None | Stays | The title speaks of the lines of the steps as 01 defines them, and the amber warning names the package |
| 4c-1 | None | Stays here | It is about the description of the pull request, which the lead writes |
| 4c-2 | 7, 8 | `RunOf` with `candidates`; the random test "counts severities, what stays open and the exploited advisories" | `RunOf` as built; the sentence names all that the test counts |
| 4c-3 | None | `records.md`: "each with its `name` and the saved `statuses`" | The states saved for the run's advisories, each once, and an empty list when none is saved |
| 4c-4 | None | The guide: "A plan without an option has one column, headed "One stack", and names no place to stop." | It also names the heading "Option B", for a plan that is a major upgrade alone |
| 4c-5 | 10, D-9 | "From memory, not opened. The build opens one of each by hand" | D-9 says which pattern was opened, and section 10 lists the rest of the look |
| 4c-6 | None | Stays | The contents line leads a later builder to D-2, D-3 and D-10 |
