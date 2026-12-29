# Audit remediation planner 04 — The Agent reads the record

**Worktree / branch:** `audit-remediation-planner` · `planner-04-agent-reads`
**Feature:** [Audit remediation planner](index.md), slice 04 of the
[implementation plan](implementation-plan.md#the-specifications)
**Milestone:** none assigned; the plan names release 1.0.0 as the target
**Deliverable:** `inspect` and `coverage` return the plan's record, and the Agent's cards name it as the plan
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one deliverable, one branch, one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-29 (model: Opus) · **State:** specified, not approved, not built. It waits for the owner's approval of the
[card texts](04-card-texts.md) and for [decision J](#decision-j-how-many-drafts-for-forced-versions)
**Run log:** `.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "04" · **Tracking:** the run log only
**Implementation:** one lead; [section 5](#5-agent-implementation-rules) says what it may delegate

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) · [4
Decisions](#4-decisions): [trust](#d-1--how-the-agent-trusts-the-record) · [what is
returned](#d-2--what-inspect-and-coverage-return) · [each state](#d-3--what-the-agent-does-in-each-state) · [units to
drafts](#d-4--from-units-to-drafts) · [not in the record](#d-5--what-the-record-does-not-hold) ·
[runtime](#d-6--the-runtime) · [marks](#d-7--the-marks) · [forced versions](#d-8--the-forced-versions) · [two
plans](#d-9--two-plans) · [recurring runs](#d-10--the-recurring-run) · [page and guides](#d-11--the-page-and-the-guides) ·
[The card texts](#the-card-texts) · [Test change alert](#test-change-alert) · [Outline and
code](#where-the-outline-differs-from-the-code) · [Five questions](#the-five-questions) · [5
Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) · [8
Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) · [11 Run
log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in the code at `379682687`. The Agent's code and its cards are the same at
`36f2b0fe0`, where review pass 1 and its repair read the code of the record and the page. *Plan*: the
[implementation plan](implementation-plan.md). *Owner*: the owner's words, from the
[use cases page](use-cases-and-objectives.md) or the run log. *Of 03*: the page as slice 03 builds it
([#928](https://github.com/zazzcode/zazzles/pull/928), not merged). *Trial*: tried on 2026-12-29 in a copy outside the tree
([what the trial is](#the-trial)). Anything else is a decision of this page. **What the owner has not decided is called open,
also where a recommendation stands beside it.**

## 0. Capability

### Why we need this

Two plans reach the Agent today. Its cards send it to the rows of `digest.md` for npm, pnpm and Yarn, and to `remediation.json`
for Python and PHP. Its Go code returns a third list, the actions of `candidates[].plan`. The owner reads the record's plan on
`remediation-plan.html`, which says of itself that the Agent does not work from it (*code*, *of 03*).

**One real example,** juice-shop's `frontend` (*code*, the record in `internal/planpage/testdata/records/`; the row in the
saved bundle of slice 01). The row for the refresh set has one command, and it moves `ws` with five other packages. In the
record the refresh of `ws` stands in Option B, because it holds only with the major upgrade of `ethers`. An Agent that runs
the row moves `ws` in the first pull request. The page shows it in a later one.

### What changes

The Agent takes its steps, its planned pull requests, their order and their places from `remediation-plan.json`, for every
package manager. `inspect` and `coverage` return that record for each project. They build it again from the saved evidence, and
they refuse a saved one that is wrong. The cards name the record as the plan. The page loses the sentence that says that the
Agent does not work from it.

This is [checkpoint 3](implementation-plan.md#the-checkpoints). The report still has the plan too, until 05.

## 1. Required reading

- This page and [the card texts](04-card-texts.md). Then the plan: [the
  design](implementation-plan.md#the-design-in-a-few-rules), [data change trace](implementation-plan.md#data-change-trace),
  [where the page is ahead of the Agent](implementation-plan.md#where-the-page-is-ahead-of-the-agent).
- [Use cases and objectives](use-cases-and-objectives.md), whole.
- [01: the record](01-plan-record-and-order.md#d-1--the-record), [open](01-plan-record-and-order.md#d-2--what-open-means),
  [the function](01-plan-record-and-order.md#d-3--the-one-function).
- [02: the proof](02-record-in-the-bundle.md#d-4--how-validate-proves-it), [the
  states](02-record-in-the-bundle.md#the-states-of-a-bundle).
- [03: what the Agent does with a mark today](03-page-stage-1.md#what-the-agent-does-with-a-mark-today),
  [places for later slices](03-page-stage-1.md#d-10--places-for-later-slices).
- [Owner's decisions, D-1 and D-2](../../agent/owner-decisions.md#the-entries-d-1). Not built; 04 builds nothing of it.
- [Java requirements](java-requirements.md), rows 4, 5 and 6: this slice holds them at the Agent.

| Standard | What it governs here |
|---|---|
| [Design principles](../../../standards/design-principles.md) | One rule for every ecosystem; the five questions |
| [Remediation skill authoring](../../../standards/remediation-skill-authoring.md) | The cards under `agent/assets/`. The [standard for development skills](../../../standards/zazz-framework-skill-authoring.md) sends shipped skills there |
| [Agent execution](../../../standards/agent-execution.md) | The session. A shipped instruction changes only after the owner approved its text |
| [Code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md) | Packages; mutation checks; existing tests stay |
| [Spec hygiene](../../../standards/spec-hygiene.md), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | This contract, the count, the alert, the review |
| [Docs hygiene](../../../standards/docs-hygiene.md), [Markdown structure](../../../standards/markdown-structure.md) | The guides |
| [Scan design](../../../standards/scan-design.md), [HTML reports](../../../standards/html-reports.md), [project preferences](../../../standards/project-preferences.md) | Matched by path: `agent/assets/remediate/`, `internal/planpage/`, `agent/`. Nothing of Code Scan changes |

Before writing code, look the file list of section 3 up in the [index](../../../standards/index.yaml) again.

**Code to trace** (*code*)

| Question | Where |
|---|---|
| How a bundle is taken in | `loadCapture` in `agent/internal/intake/capture.go`: `copyEvidence` copies the files that `raw/run.json` names into a private folder, `replay` runs `audit query validate` there and then `audit ingest --raw` into a second private folder |
| What is returned for a project | `evidence` in `agent/internal/intake/recommendations.go`; `layered` gives each action its `layer` |
| The two commands | `inspect` in `intake.go`, with `InspectCommitted` in `yarn_gate.go`; `ReadCoverage` in `source_diagnostic.go`; `Run` in `agent/cli/cli.go`, where `--require-recommendations` gives exit 2 |
| Whether a runtime is raised | `readRuntimeLayer` in `lifecycle.go`. It reads the baseline, the lifecycle rows and whether the saved plan has `runtime-upgrade` |
| What `validate` says about the record | `validatePlan` in `audit/cli/query_plan.go` |
| The record, its reader, its check | `Decode` in `internal/remediationplan/saved.go`, `Record.Check` in `check.go` |
| A record in the comparison of two bundles | None: `agent/internal/comparison/snapshot_manifest.go` copies named files, and the record is not one. It judges the state after the work. No change |

## 2. Invariants

1. **One order.** The steps, their grouping and their order come from the record. No card and no command gives another list as
   the plan.
2. **The Agent plans from the record that its own replay built,** never from the saved one.
3. **A saved record that is wrong is refused.** One that is only not proven is named, and the work goes on.
4. **A failure costs only what it concerns.** One project without an order takes no plan from another.
5. **No ecosystem's name decides anything** in what 04 adds.
6. **Nothing changes in what the Agent asks, signs, merges or closes.** It merges nothing. What it holds changes in two
   places only: a step whose runtime nobody verified is no longer held ([D-6](#d-6--the-runtime)), and the upgrades of a
   project without an order are (rows 16 to 18 of [D-3](#d-3--what-the-agent-does-in-each-state)).
7. **No card text changes without the owner's approval,** and no byte of the record, of `report.html`, `digest.md`,
   `summary.md` or `run.json` changes. `algorithm` stays 2.
8. **The page says nothing about the Agent that is false** after this slice.

## 3. Scope

**Review shape: one pull request.** The output of the commands and the cards that read it are judged together. *Rejected:*
the Go code first and the cards later. `inspect` would then return a plan that no card names, beside cards that name
another.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks | `stage` after its merge |
|---|---|---|---:|---|---|---|
| 04 | `planner-04-agent-reads` | `stage` | 34 with answer 1 to J, 40 with answer 2 | 03 merged; the [card texts](04-card-texts.md) approved; [decision J](#decision-j-how-many-drafts-for-forced-versions) answered; the [test changes](#test-change-alert) approved | Criteria 1 to 24 | Checkpoint 3: the Agent works from the record |

**The number is from a trial:** `tools/prsize` counted a throwaway repository with the paths below: 34 counted and no fixture,
or 40. The plan's estimate is 30. The two specification pages, which the count includes, may be merged before the build. **Not a
promise:** 03 was planned with 46 and stood at 61 when it was built (run log). *Where to split* if the count passes
`warn_files_per_pr`: by reader. First the Go code with its tests and the guides on the output, then the cards, the guidance
tests and the page. The page's sentence goes with the cards, because until then it is true.

| Path | | Reason |
|---|---|---|
| `agent/internal/intake/plan.go`, `plan_test.go` | New | Takes the saved record in, reads the replay's record, gives each project its plan ([D-1](#d-1--how-the-agent-trusts-the-record), [D-2](#d-2--what-inspect-and-coverage-return)) |
| `agent/internal/intake/capture.go` | Modified | Three calls into `plan.go`; `validate`'s output is read and no longer thrown away |
| `agent/internal/intake/recommendations.go` | Modified | The fields of D-2 |
| `agent/cli/plan_test.go` | New | The consumers agree; a changed record is refused |
| `agent/assets/remediate/SKILL.md`, and under `references/`: `dependencies.md`, `recommendations.md`, `stack.md`, `runtimes.md`, `tests.md`, `strategy.md`, `control.md`, `ecosystems/pnpm.md`, `ecosystems/python.md` | Modified | [The card texts](04-card-texts.md), word for word |
| `agent/install/plan_guidance_test.go` | New | Holds the new sentences, in both installed copies |
| `internal/planpage/words.go`, `view.go`, `page.html`, `page_test.go` | Modified | [The text of checkpoint 2 leaves](#d-11--the-page-and-the-guides) |
| `internal/planpage/rows.go`, `picture.go`, `decide.go`, `numbers_test.go`, `recount_test.go`, `states_test.go` | Modified, **only with answer 2 to J** | [One pull request for a group](#decision-j-how-many-drafts-for-forced-versions) in the row, the box and the count of section 1 |
| `docs/audit/agents/README.md`, `docs/audit/how-it-works.md`, `docs/audit/guides/remediation-plan.md`, `docs/audit/reference/records.md`, `docs/audit/reference/rules/reasons.md`, `docs/agent/how-it-works.md`, `docs/agent/running-a-remediation.md`, `docs/agent/planning-review-units.md`, `docs/remediation/README.md` | Modified | [The guides](#the-guides) |
| `.zazz/architecture/README.md` | Modified | One sentence: the Agent calls `internal/remediationplan` too |
| This page, `04-card-texts.md`, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |

The diff touches these paths and nothing else.

**Out of scope**

- The plan in `report.html`, `digest.md` and `summary.md` (05). The check of place and option in `remediate stack` (06). A
  second evaluation (07).
- The entries of the preferences file, their reader, a mark in a pull request, a limit for the size of a refactor
  ([`owner-decisions.md`](../../agent/owner-decisions.md)). Held decisions on the page (08).
- What the Agent reports back, and links on the page (09). The plan's pull request, and what a run does with the pull requests
  of an earlier run (10). Failed targets (11).
- A field of the record. The signed steps, and the routes of [issue 478](https://github.com/zazzcode/zazzles/issues/478),
  parts 2 and 3.
- Java, Maven, Gradle.

## 4. Decisions

### D-1 — How the Agent trusts the record

**Decision.** `inspect` and `coverage` do both things that [02, D-4](02-record-in-the-bundle.md#d-4--how-validate-proves-it)
names: they let `audit query validate` judge the saved record, and they plan from a record that is built again. Both
programs run in `loadCapture` today. In this order:

1. When the bundle has `remediation-plan.json`, it is read as a regular file within `remediationplan.FileLimit` and copied
   beside the evidence in the private folder. `raw/run.json` does not name it, so nothing copies it today.
2. `audit query validate` judges it there, with every other file. Exit 3 refuses the capture, as for any file. A notice is kept.
3. `audit ingest --raw` replays the evidence, as today. Since 02 it writes the record too. **That file is the Agent's plan.**
4. The Agent reads it with `remediationplan.Decode`, asks `Record.Check`, and gives each project its part by ecosystem and
   folder.

- **Why both.** The replay gives the plan. `validate` says whether the owner's page can show another one.
- **Why not `Decode` on the saved file.** It accepts a record in which a required list is `null` or missing (review 3a of 02).
  *Trial:* with `written_by_both` set to `null`, `Decode` gave no error, and `validate` said `plan_invalid`. So `validate`,
  which asks the schema, judges every file from outside. `Decode` alone reads only what the same program has just written.
- **Why the saved record is not used when it is proven.** There would be two ways to a plan, and one of them rarely taken.
- *Rejected:* that the Agent makes the steps itself. The adapter is `audit/internal/plansteps`, which the compiler does not let
  the Agent import. The Agent imports `internal/remediationplan` and `audit/cli`, as today, and nothing under `audit/internal/`.

*Trial:* seven saved folders for npm, PHP and Python replayed with exit 0 and a record that `Decode` and `Check` accept. Put
beside its evidence, each was proven.

### D-2 — What `inspect` and `coverage` return

**Decision.** Two fields are new, one leaves, and one list gets a word. All stand in the project's row. "Req." means that the
key is always written.

**`recommendation_evidence`,** for each project: in `inspect.coverage[]` for npm, pnpm and Yarn, in `coverage.projects[]`
for Python and Composer.

| Field | Req. | Type | Meaning |
|---|---|---|---|
| `remediation_plan` | | [Project](01-plan-record-and-order.md#d-1--the-record) of the record | **New.** The project's part, with every field that 01 and [03, D-2](03-page-stage-1.md#d-2--what-the-record-gets-for-the-page) define, unchanged: `steps`, `units`, `runtimes`, `shape`, `ends`, `parts`, `open`, `beside`, or `no_plan`. Absent when the Agent may not plan from it: a held Yarn project, another evaluator, a scope that could not be read |
| `plan_record` | | The table below | **New.** What is known of the record of the capture that this row comes from |
| `plan` | | — | **Leaves the output.** It was the list of `candidates[].plan` with a `layer` for each action |
| `reasons` | Yes | Texts | Gets `no_ordered_plan:` and the reason, for `plan_not_placed`, `digest_unbalanced` and `evidence_incomplete` |
| `status`, `recovery`, `runtime`, `recommendations`, `groups`, `lifecycle`, `runtime_layer`, `capture_scope`, `companion_sha256`, `candidate_evaluation_version` | | As today | Not changed. A new word in `reasons` makes the status `partial`, so the strict check holds, as for every reason |

**`plan_record`,** beside `remediation_plan` in the same row. It is absent when the row has no capture behind it: the scope
could not be read (`scope_unavailable`), or the capture does not have the project (`project_missing`).

| Field | Req. | Type | Meaning |
|---|---|---|---|
| `algorithm` | | Number | The rules of the record that is returned. Absent when none was read, because the evaluator is another one |
| `saved` | Yes | `proven`, `not_proven` or `absent` | What `validate` found about the saved file |
| `notice` | | `plan_stale`, `plan_other_build` or `plan_algorithm_differs` | Only with `not_proven` |
| `written_by` | | As `validate` prints it | Only with `plan_other_build`: the version and the revision that the saved record names |

- **Why in the row and not at the top.** `inspect` has two rows for a project, one for each scope, and with one capture for each
  scope they come from two records. A field at the top could name one of them. So a notice of the production capture would
  have no place, and no value would fit when the `all` capture was not read. In the row each capture speaks for itself, as
  `capture_scope` and `companion_sha256` do today. *Rejected:* one field at the top with the value of the `all` scope.
- **Both rows have the plan of the capture that they come from,** as `plan` has today. The cards say to plan from the `all`
  scope.
- *Trial* (repair of review pass 1): with a stale record in the production capture, only its row has the notice. Without the
  `all` bundle, or with a refused one, the rows of that scope say `scope_unavailable` and have no `plan_record`, and the
  production rows keep theirs.
- **What stays inside.** `RecommendationEvidence.Plan` stays a field of the Go type and is no longer written as JSON.
  `readRuntimeLayer` and the check `plan_prerequisite_invalid` read it. *Why:* they judge Audit's saved baseline and give no
  order. *Trial:* no existing test of the Agent had to change.
- **What still shows Audit's saved list:** `strategy[].candidates` of `inspect`, which is the companion's entry as it was
  saved. It is evidence, like the file, and the cards say to take no order from it.
- **What the Go code no longer takes from `digest.md`:** nothing. It never read it. It copies the file because
  `raw/run.json` names it.

**The Go types that change** are `capture` and `RecommendationEvidence`. `planRecord` is new.

### D-3 — What the Agent does in each state

**Decision.** "Refused" means that the command returns no evidence from this bundle, as for any wrong file today: `inspect`
names the reason in `reasons` and reports the scope as unavailable, and `coverage` ends with exit 1 and the reason. **No row
waits for a person.**

| # | State | What the tool does | What the Agent does |
|---:|---|---|---|
| 1 | The saved record is proven | Returns its own, `saved: proven` | Plans |
| 2 | No saved record: a bundle from before 02, or a record that could not be written | Returns its own, `saved: absent` | Plans. The owner has no page for this folder |
| 3 | `plan_stale` | Returns its own, with the notice | Plans, and writes the notice in the work record |
| 4 | `plan_other_build` | The same, with `written_by` | The same |
| 5 | `plan_algorithm_differs` | The same | The same |
| 6 | `plan_mismatch` | Refused: `plan_record_mismatch: ` and the text of `validate` | Captures again into a new folder. If the new one is refused too, records a capability hold |
| 7 | `plan_invalid`: damaged, too large, a key twice, a required value missing or `null`, an unknown field, a link or a folder | Refused: `plan_record_invalid: ` | The same |
| 8 | `plan_version_unsupported` | Refused: `plan_record_invalid: ` | The same |
| 9 | `plan_not_rebuilt` | Refused: `plan_record_invalid: ` | The same |
| 10 | No `raw/` | Refused, as today | Captures again, as today |
| 11 | The replay of the evidence is refused, also because a reader of Audit was repaired since ([issue 889](https://github.com/zazzcode/zazzles/issues/889)) | Refused, as today | The same. A recurring run reads the bundle of its own run |
| 12 | The replay wrote no record | Refused: `plan_record_missing: ` and Audit's line `plan: not written: …` | The same |
| 13 | An older evaluator | No plan; `candidate_evaluator_outdated`, as today | `reevaluate_copy`, as today. The new folder has a record |
| 14 | A newer evaluator | No plan; `candidate_evaluator_newer`, as today | `recapture`, as today |
| 15 | A run without `--remediation-facts` | The plan has `no_plan`, `recommendations_not_computed`. The status is `missing`, as today | `enrich_copy`, as today |
| 16 | One project with `plan_not_placed` | Its plan has `no_plan` with the failed check. `reasons` has the word, the status is `partial` | Holds the upgrades of this project, names it with `look` under "Not fixed, and why". Builds no order from another file. Tests, unused packages and the runtime go on, and so do the other projects |
| 17 | A project with `digest_unbalanced` | The same | The same |
| 18 | A project with `evidence_incomplete` | The same | The same. Affected packages remain here too, so also as in row 20a |
| 19 | A project with `pins_without_order` | `no_plan`, and `groups` as today | Works from `groups`, one pin at a time, as today |
| 20 | `nothing_affected` | `no_plan` without a new word | No upgrade to make. The runtime is checked all the same ([D-6](#d-6--the-runtime)) |
| 20a | `no_step_found` | The same. The status can be `available` | **Affected packages remain, and no step repairs them.** Reads them in the saved files ([D-5](#an-affected-package-in-a-project-without-an-order)), replaces the library or lists it under "Not fixed, and why". They stay listed as open |
| 21 | `evaluation_unsupported` or `project_not_audited` | `no_plan`; the status says it, as today | Follows `recovery`, as today |
| 22 | A held Yarn project | No plan, as today | A capability hold, as today |

- **Why 6 to 9 refuse the whole capture and not the plan alone.** [02](02-record-in-the-bundle.md#what-guards-the-number)
  and the [plan](implementation-plan.md#data-change-trace) say so: the same build and the same evidence gave other bytes, so
  something about the folder is not understood. The way on needs nobody: a new capture, as the plan says. A recurring run
  has a bundle of its own.
  *Dropped after review pass 1:* a private copy with `audit report`. `inspect` takes the request of `inventory` and not a
  folder, so the copy also needed a new request.
- **Why 3 to 5 go on.** Another build of Audit leaves such a folder in ordinary use (02), and the Agent does not use the saved
  file. [Open question 4](#10-open-questions) puts it to the owner.
- **Why the rows that say "as today" stay in the table** (10, 11, 13 to 15, 19, 21, 22). Criteria 7 and 9 name most of them as
  the cases of a test, and the cards have an answer for each.
- *Trial:* rows 1 to 8 gave these results. Of row 7 a damaged file and a `null` were tried. Row 3 was made by another
  `facts_sha256`: `validate` ends with 0 and `plan_stale` (reviewer 1a, and again with other steps in the repair).

### D-4 — From units to drafts

**Decision.** A unit of the record is one draft pull request. The cards say how:

| Question | Rule | From |
|---|---|---|
| Which drafts, in which order | One for each unit, in the record's order | [01, D-1](01-plan-record-and-order.md#d-1--the-record) |
| What a draft stands on | [One rule](#what-a-draft-stands-on), in `stack.md`, for a draft with a unit and for one without | This page |
| May the Agent split a unit | Yes, by its rules on size. Each part names the unit. In juice-shop's `.` one unit of Option B has five major upgrades | 01, D-1 |
| May it join units | When they cannot stand apart: one runtime that two projects set in one file (row W of the plan's list), a test tool or a package that has to move together with the runtime, or no smaller change that installs and passes its checks. And the forced versions of a part, by [decision J](#decision-j-how-many-drafts-for-forced-versions) | 01, D-1, names the first and the last. The others are rules of `stack.md`, `tests.md` and `python.md` today, and 04 keeps them |
| A step fails its trial | [The ways on of today's cards come first](#when-a-step-fails-its-trial). Then it leaves the draft, with the steps that need it. The others stay | The ways on: today's cards. That the others stay: this page, because a common unit can hold dozens of steps |
| A whole draft fails | What stands on it is held. The rest goes on | Today's rule for a hold |
| The trial asks for another version than the target | The step keeps its unit. The draft names both versions and the reason | `strategy.md` keeps the look at a newer line, as [decision 4](use-cases-and-objectives.md#decisions-for-the-owner) asks of slice 04 |
| The words `dependent` and `independent`, which stand in five cards | A step is `dependent` when its unit stands on the runtime unit. Else it is `independent` | This page. `layer` was made from the prerequisite of an action |

#### What a draft stands on

**Decision.** `stack.md` states the rule once, in a section of its own, and every other card points there:

| Draft | Stands on | What then stands on it |
|---|---|---|
| Installation of Zazzles, step 0, a first lockfile | Below everything, as today | Everything |
| Of a unit | The draft of the unit's `parent`. For `tests` and `removals`: the last of the tests and removals drafts | What the record puts on the unit |
| Of a unit without a change, or whose change already stands further down | It gets none | What the record puts on it stands on its parent |
| **Without a unit: a removal that the Agent found** | It is one of the tests and removals drafts | What the record puts on `tests` or `removals` |
| **A runtime that has to come earlier than its unit,** with the test tool or for two projects | It counts as one of the tests and removals drafts | The same. What the record put on the raise stands on the raise's `parent` |
| **Without a unit: the full lists of Python** | The runtime draft, else the last of the tests and removals drafts | What would stand on that draft |
| **Without a unit: anything else,** such as a raise that the record does not have or a package pinned to a commit | The last of the tests and removals drafts. A replaced library: the runtime draft, when there is one | No unit |
| **A step that turns out to need the new runtime** | The runtime draft | The steps that need it |

- **New decisions of this page** are the rows in bold. The record has no unit for what the Agent finds itself.
- **Why a found removal goes below the upgrades.** It is the place that [01,
  R5](01-plan-record-and-order.md#d-3--the-one-function) gives to the unit `removals`: after the tests, before the upgrades.
  So the stack is the one that the record would have with that removal in it, and today's rule "removals before upgrades"
  holds.
- **Why the rest stands beside the plan.** Nothing in the plan needs it, so merging the plan does not wait for it.
- **Why the lists of Python differ.** Today's card builds the upgrades on them, because they change with each upgrade. An
  upgrade beside them is not in them, so the card says to make them again where the drafts are integrated.
- **Without units** (no order for the project) the cards order the drafts as today.
- *Checked:* juice-shop's `.` and `python-eol-plan`, each with and without a found removal, get one base from every sentence of
  the changed and the unchanged cards, by reading ([the walk](#the-walk-through-the-cards)).

#### When a step fails its trial

**Decision.** 04 weakens no rule. A trial fails when the install, the build or the tests fail, or when a copy stays affected. A
red build alone takes no step out of a draft. The five ways on that the cards have stay, and the new text names them first:

| Way on, today | Where | How the new text stands to it |
|---|---|---|
| The upgrade breaks callers: migration work | `dependencies.md`, loop, step 3; `migration.md` | First. A major upgrade whose first build fails because of one caller is still prepared |
| Another class or target, with both proposals recorded | `dependencies.md`, "Keep one plan for the stack" | Named and linked |
| The lower major version when the higher one needs more rework | `strategy.md` | Named |
| The `fallback` action of a removal | `dependencies.md`, removals | Named |
| A stronger model after two different attempts | `recovery.md` | Named, as the last one |

Only after these the step leaves the draft and is listed under "Not fixed, and why". For a forced version, a release of its
parent comes before that too. *Owner's direction:* a major upgrade that needs a refactor of low risk is still prepared.

### D-5 — What the record does not hold

**Decision.** The Agent needs no new field. Each value has its place:

| The Agent needs | The record has | Where the Agent takes it |
|---|---|---|
| The folder in which a command runs | No `cwd` | The project's `dir`. *Code:* every row's `cwd` is the project's folder (`dir()` in `audit/internal/digest/`) |
| Class, notes, `command_reason`, `alternatives`, `fallback`, support dates | `source`, which names the row | The row, with `audit query dep ID`, which also takes the ID of a set's member (*code*, `dep` in `query_views.go`) |
| A command where Audit prints none | `commands: []` | The card of the package manager, as today. All of pnpm, PHP and Python, and Yarn's refreshes in capital |
| A command that moves only this step, when Audit's one command moves both halves of a split package | `commands: []`, and `command_covers_more` in `open` | There is none. The card forbids the row's command and has the Agent move only the versions in the step's `edits`, by a targeted trial, or hold the step. In NodeGoat: `form-data`, `lodash`, `minimist` and `qs` ([01](01-plan-record-and-order.md)) |
| A command for an edit that removes an override | `removes` and `forces` in the edit, inside a step or as a `remove` step of its own whose `source` is a plan action | There is none. The card has the entry deleted where the installed version reads it. No package is removed |
| `conflicts`, `excluded`, and why an action has a prerequisite | `runtime.state`, `open`, `beside.fit` | `candidates[].plan` in `remediation.json`, as evidence |
| The advisories, and the copies that a step clears | A count | `findings.json`, the row |
| **H-1:** the affected packages of a project without an order | A count, and no name: `beside.stays_open` is empty without a plan (halt of 03) | [The saved files](#an-affected-package-in-a-project-without-an-order). **The Agent needs them for this,** until the record names such packages |
| **H-2:** what a file that names a runtime says of the version | The file's path only (halt of 03) | `lifecycle` and `runtime_layer`, which 04 leaves as they are, and `audit query runtime`. **The Agent does not need it from the record** |

#### An affected package in a project without an order

*Code:* `noStep` in `audit/internal/plansteps/plansteps.go` is asked only after `nothing_affected`. So `no_step_found` and
`evidence_incomplete` always mean that something is affected and that no step repairs it. `staysOpen` in `beside.go` returns an
empty list when the plan has no `ends`, so such a project names no package and no `way`.

| Package manager | Where the Agent reads the packages, today and after 04 | What starts the replacement |
|---|---|---|
| npm, pnpm, Yarn | `audit query residual` (what stays open, and why) and `audit query deps --decision` (the rows), from `dependencies.jsonl` | The class `replace` of the row leads to `substitution.md` |
| Composer, Python | `fix.target` and `fix.unresolved` in `findings.json`, where `recommendations.md` sends the Agent today | No release that repairs: `substitution.md` |

Where that card says not to start, the package stands under "Not fixed, and why". In both cases it stays listed as open.

*Trial:* `audit/testdata/runtime/pre-target/expired/node-ordering`, evaluated again offline, has one affected copy of
`zz-server` and one row, of class `replace`. The record says `no_step_found`, `affected` 1 and `stays_open: []`, and the
project's status is `available` without a reason. Both queries name `zz-server`.

#### Commands of a set

**A command of a set is never run.** The record has the packages of a set as steps of their own, and they can stand in different
units ([the example](#why-we-need-this)). *Not verified:* that the commands of the members, one after another, leave the same
lockfile as the command of the set. The round of criterion 21 looks at it.

### D-6 — The runtime

**Decision.** `runtime_layer.state` says whether a runtime is raised and how. The record's unit says where the draft stands.

- **Why two sources.** They answer two questions, and the record cannot answer the first. *Trial:* in a project without a
  finding on an end-of-life Node.js, the state is `required`, and the record has no unit (`nothing_affected`). For
  `node-floor-observed` the state is `floor_only`, where only the declared floor is raised, and the record plans a raise.
- **A raise without a unit** stands on the last of the tests and removals drafts, and no unit stands on it.
- **An upgrade that does not need the raise can stand below it.** The record puts the raise directly below the lowest unit
  that is known to need it ([01, R6 and R7](01-plan-record-and-order.md#d-3--the-one-function)). In juice-shop's `.` it
  stands above 23 steps. Eight of today's cards say "the runtime first", or put `independent` steps on the base. **Each such
  sentence changes:** it agrees with [the one rule](#what-a-draft-stands-on), or it says that it holds only where the plan
  has no units. The table below names them.
- **A step whose runtime is `not_verified` stays in its unit** ([decision I](implementation-plan.md#the-list), confirmed by
  the owner on 2026-12-28, run log). The Agent measures the runtime and tries the step on it. **This changes what happens
  today:** the Agent's code calls such an action `dependent` and holds it until the raise is verified (*code*, `layered`).
  In capital's `frontend` 67 of 74 steps are not verified. This is the exception that invariant 6 names.
- **`change: build`** keeps the line and changes who publishes the runtime (row 5). No shipped ecosystem gives it. The card
  names it.

| Card | [Passages](04-card-texts.md) that place a runtime, an `independent` step or a base |
|---|---|
| `SKILL.md` | 1 (order of a run, step 6), 3 (prerequisites) |
| `dependencies.md` | 2 (loop, step 2), 5 (base after the removals), 7 (order of the plan) |
| `recommendations.md` | 6 (plan layers) |
| `stack.md` | 2 (tests draft), 3 (end-of-life release), 4 (independent migrations), 5 (the rule), 6 (runtime prerequisite), 7 (two options) |
| `runtimes.md` | 1 and 2 (the states `required` and `none`), 3 (carry out the upgrade) |
| `tests.md` | 1 (test tool with the runtime), 2 (deliver the tests) |
| `strategy.md` | 1 (the base of a trial) |
| `ecosystems/python.md` | 1 (order of a run), 2 (the full lists) |

### D-7 — The marks

**Decision.** A mark changes nothing in what the Agent prepares, and 04 puts no mark into a pull request.

- **A major upgrade (`migration`)** is prepared without asking and approved by merging. *Owner:* "would not require approval
  but the approval would be which set of PR the project owner decided to approve and merge" (run log, spelling corrected).
  **The cards already say so.** `SKILL.md`, `migration.md` and `runtimes.md` have the Agent implement "without waiting for
  owner approval", and `dependencies.md` leaves only "the size of a refactor" as a question, which waits for no answer. So
  no card changes for it.
- **What the later build of [`owner-decisions.md`](../../agent/owner-decisions.md) owns, and not 04:** its own sentence that
  a migration is a draft marked "needs your word" ([row 1](use-cases-and-objectives.md#where-todays-documents-differ)); the
  three outcomes of a trial and the high-risk refactor that is left out (rows 2 and 4).
- **A forced version and a runtime raise** carry `forced_version` and `runtime`. Today the cards apply both without asking.

#### Decision 2: do two marks ask for the owner's word

**Open.** It is [decision 2](use-cases-and-objectives.md#decisions-for-the-owner) of the use cases page.

| | Way 1: both stay marked "needs your word" | Way 2: neither asks; merging is the approval, as for a major upgrade |
|---|---|---|
| The cards in 04 | No change | No change |
| The cards later | The build of `owner-decisions.md` has the Agent put the mark on these drafts, and on what stands on them | That build leaves the mark out for both entries |
| The page in 04 | The two sentences on what the Agent does today stay | They stay true. The two tags and the two sentences go in the slice that carries out the answer (03, C-4) |
| A major upgrade that stands on a raise | Has the raise's mark, and the page says where the mark comes from | Asks for nothing |

*Recommendation of the lead:* way 1. A library's publisher does not accept the forced version, and a raise changes where the
application runs. **The answer changes no text of 04, so it does not block this slice.** *If the owner wants the mark on the
drafts from 04 on,* the cards get one more sentence, and the half sentence "Its pull request does not carry this mark"
leaves the page. Then the answer blocks 04.

**A unit that stands on a marked unit** is prepared like any other, on its parent's draft. When the parent's trial fails, or
the owner does not merge it, the unit has nothing to stand on: the Agent lists it with the parent and does not move it to
another base.

### D-8 — The forced versions

A forced version is an override: a version that a library did not ask for. The record has one unit for each:
`forced:<place>:<id>`. In every saved record each stands directly on the trunk of its part (*code*, the seven records of 03).

#### Decision J: how many drafts for forced versions

**Open. It blocks the build,** because the card texts and the page differ.

| | (1) One draft for each forced version | (2) One draft for the forced versions of a part |
|---|---|---|
| How many, today | 36 in NodeGoat, 20 in capital's `frontend`, 11 and 4 in juice-shop, 2 in vuln-nextjs, 1 in each vuln-yarn | At most 2 for a project in the saved records: one on the common steps and one on Option B. That is what they show and no bound: a forced version that waits for the runtime adds one, and so can Option A (07) |
| The record | No change | No change. The units stay one for each, because they are the data. The Agent joins them by [the rule of the page](#one-rule-for-the-groups) |
| The cards | [Two passages](04-card-texts.md), text 1 | The same two passages, text 2: one commit for each, and one that fails is taken out |
| The page | No change. A row says "Stands for 8 planned pull requests." | The row and its box are there already, one for each group. The row says "One planned pull request with 8 forced versions." and no longer "each on". The box says "8 forced versions: …" and not "8 planned pull requests: …". The number of planned pull requests in section 1 counts the group once |
| The tests | None | The expected sentences and the count in three test files of 03 ([alert](#test-change-alert)) |
| `owner-decisions.md`, D-1 | Its words: "in a marked draft of its own" | Its wording changes, with the owner's approval, in its own build |
| What the owner reviews in the morning | Can take one and leave another by merging. In NodeGoat 36 of 41 planned pull requests are forced versions. In npm each changes `package.json` and the lockfile, so after one merge the others must be made again (expected, not tried) | One pull request for a part, with a list. The merge answers for all versions in it. To leave one out, the owner says so and the commit goes |

*Recommendation of the lead:* (2). *Owner,* on the number of plans: "we just don't want to become over complicated" (run
log, spelling corrected). That sentence speaks of options and does not decide J.

#### One rule for the groups

With answer 2 the card groups the forced versions as the page does today (*code*, `group` in `internal/planpage/groups.go`):

- Those of one `place` that stand on the same planned pull request share one draft.
- One whose `parent` is another forced version counts as standing on what that one stands on. So it joins that group when
  both have the same `place`.
- One that waits for the runtime stands on the raise. It shares no draft with those that stand below the raise.

*Trial:* a hand-made project with all three forms gives the same groups by the words of the card and by `group`.

### D-9 — Two plans

**Decision.** For `shape: fork` the Agent prepares both stacks, by the rule that `stack.md` has today: sibling drafts from
the same parent, "merge only one stack" in each title, a recommendation, and neither closed. 04 adds one sentence that says
which units the two options are, and that each begins on the draft of the `parent` of its first unit. "The last common unit"
would be wrong: a forced version or an unneeded raise can be the last common one, and no option stands on those.

| | 04 | 06 |
|---|---|---|
| The units of both options, in the output | Yes | — |
| Both stacks as drafts | By today's card, unchecked | `remediate stack` knows place and option, and refuses a mixed stack |
| Two worktrees | Not named | To be decided there. *Owner:* "to implement (possibly in two worktrees) the plans with stacked branch prs" |

**No shipped project gives a fork before 07** (*plan*: 0 of 7 measured), so nothing is prepared unchecked on real data. That
is all that [decision T](implementation-plan.md#what-a-e-and-f-do-together) (06 before 07, or behind it) has to do with 04:
either answer leaves this slice as it is.

### D-10 — The recurring run

*Owner:* the check runs "every night or once a week". What a second run does with the open pull requests of the first is
[decision 6](use-cases-and-objectives.md#decisions-for-the-owner), **open,** and belongs to slice 10. 04 only must not make
it harder:

- Each draft's row in its unit table names the unit, its steps by ID, and the audit folder. A later run can so tell what an open
  pull request holds. IDs of rows stay from run to run; those of plan actions and members can change
  ([what recurring runs need](use-cases-and-objectives.md#a-run-every-night-or-every-week)).
- A run keeps the plan of its baseline capture to its end, as today. A newer folder does not replace it midway.
- The card adds no rule for a pull request whose step left the plan. Without an answer the Agent does what it does today:
  `stack.md` has it "check existing drafts and branch ownership" and never close one.

### D-11 — The page and the guides

**What leaves `internal/planpage`** (*of 03*):

| Place | Change |
|---|---|
| `words.go` | The constant `agentIsBehind` and its comment |
| `view.go` | The field `Agent` of `pageView`, and `Agent: agentIsBehind` in `view` |
| `page.html` | The line `<p id="agent-is-behind">{{.Agent}}</p>` |
| `page_test.go` | `TestPageSaysAgentIsBehind`, and in `TestPageClaimsNoWorkOfTheAgent` the line that takes the text out before it looks |

**What stays:** the box "Stage 1 … no pull request exists. The grouping into pull requests is a proposal." The two sentences
on the marks stay word for word, and the line below the tree too ([03,
D-3](03-page-stage-1.md#what-the-agent-does-with-a-mark-today)): after 04 the Agent still does not ask, and its pull request
still carries no mark. `TestPageClaimsNoWorkOfTheAgent` then proves that no other sentence names the Agent. With answer 2 to
J, `rows.go`, `picture.go` and `decide.go` get what D-8 says.

#### The guides

| Page | The question that it answers after 04 | What goes |
|---|---|---|
| `docs/agent/how-it-works.md` | What does the Agent take from the plan? Steps, planned pull requests, order and places from the record; the runtime's state from the evidence; details from the row. What does `plan_record` say? | "Audit's digest rows are the plan"; `layer` as a field; that the runtime move "comes first". What a draft stands on is [the one rule](#what-a-draft-stands-on) |
| `docs/agent/running-a-remediation.md` | Where do I see the plan in the output, and what do I do when the record is refused? | "The `coverage` rows give the candidate plan's actions", and that issue 478 tracks the reading of the rows. `independent` actions stand on the base or the last of the tests and removals drafts only where the plan has no units; `TestGuidesPutTestsFirst` keeps its phrase |
| `docs/agent/planning-review-units.md` | Where does the unit table begin? | "From Audit's runtime layer and actions" |
| `docs/audit/agents/README.md` | I read an audit as an agent. Which file is the plan? | — |
| `docs/audit/how-it-works.md` | "What the Agent consumes": the record too | — |
| `docs/audit/guides/remediation-plan.md` | Does the Agent work from this page? From the same record. It still does not ask for a mark | The quoted text of checkpoint 2. With answer 2 to J also the row on "Stands for 7 planned pull requests." |
| `docs/audit/reference/rules/reasons.md`, ["Agent intake reasons and recovery"](../../../../docs/audit/reference/rules/reasons.md#agent-intake-reasons-and-recovery) | What does a new code in `reasons` or in an error mean, and what is the next step? A row each for `no_ordered_plan:<reason>`, `plan_record_mismatch`, `plan_record_invalid` and `plan_record_missing` | In the row for `partial`: "Recommendations and the plan are still passed through". The recommendations and `remediation_plan` are, and with `no_ordered_plan` the plan has no steps. In the row for `plan_prerequisite_invalid`: "read the plan in `remediation.json`". That file is evidence, and no longer the plan |
| `docs/audit/reference/records.md` | Who reads the record? | "The remediation Agent does not read either file yet" |
| `docs/remediation/README.md` | The same | "The agent does not work from that page yet" |

### The card texts

**They stand in [04-card-texts.md](04-card-texts.md), word for word, each with the text of today before it.** 41 passages in
ten cards: 14 in `dependencies.md`, 7 each in `recommendations.md` and `stack.md`, 3 each in `SKILL.md` and `runtimes.md`, 2
each in `tests.md` and `python.md`, one each in `strategy.md`, `control.md` and `pnpm.md`. They are a page of their own, so
that the owner can read and approve them alone.

*Checked:* both sets of texts, one for each answer to J, pass `mdlint` with the rules for shipped cards. `dependencies.md`
grows from 373 to 416 lines with answer 1 to J and 421 with answer 2, and `stack.md` from 333 to 364 and 365.

#### The walk through the cards

Each sentence that places a draft, with the base that it gives. "Tests line" is the last of the tests and removals drafts: the
tests draft, or the draft of a removal that the Agent found.

| Card and passage | juice-shop `.`: `common`, `option_b`, `runtime:node`, `option_b-on-runtime` | `python-eol-plan`: `common`, `runtime:python`, `common-on-runtime` |
|---|---|---|
| The record's parents | `tests`, `common`, `option_b`, `runtime:node` | `tests`, `common`, `runtime:python` |
| `stack.md` 5, the rule | Tests line, `common`, `option_b`, `runtime:node` | Tests line, `common`, the raise; with full lists: the lists, which stand on the raise |
| `SKILL.md` 1 and 3; `runtimes.md` 1; `stack.md` 3 and 6 | The raise is below what depends on it. Its own base: the rule | The same |
| `dependencies.md` 2 (loop), `runtimes.md` 3 | The plan has units: the rule. `dependent` (`option_b-on-runtime`) on the raise | The same; `common-on-runtime` on the raise |
| `dependencies.md` 5; `tests.md` 2; `stack.md` 2 | `common` directly on the tests line; the others through it | The same |
| `dependencies.md` 7; `recommendations.md` 6 | The `parent`; the lowest on the tests line | The same |
| `strategy.md` 1, `runtimes.md` 2 | A trial on what the draft stands on | The same |
| `python.md` 1 and 2 | — | `common` below the raise; the lists on the raise; `common-on-runtime` on the lists |
| Not changed: `stack.md` (removals take the place of the tests draft), `dependencies.md` ("Put the removals …", a pinned Git commit), `tests.md` (the base is the tests draft), `substitution.md` (a runtime upgrade first), `supervised-trials.md` (capture the runtime layer before what stands on it) | Agree with the rule | Agree with the rule |

### Test change alert

> **🚨 Test change requested — owner approval required**
>
> Approval pending. The build edits none of these before the owner approved it.

| Test | Today | Proposed | Why, and what replaces it |
|---|---|---|---|
| `TestPageSaysAgentIsBehind`, `internal/planpage/page_test.go` | Every page has the text of checkpoint 2 once, in its element | Removed | The sentence is false after 04. The plan and 03 name this removal. `TestPageClaimsNoWorkOfTheAgent` fails if the text stays |
| `TestPageClaimsNoWorkOfTheAgent`, same file | Takes the text of checkpoint 2 and the sentences on the marks out, then looks for "Agent" | Without the one line for the text of checkpoint 2 | The constant is gone. The test gets stricter |
| Only with answer 2 to J: `TestForcedVersionsAreCountedApart` in `states_test.go`, `TestRowsHaveTheNumbersOfTheRecord` in `numbers_test.go` | "Stands for N planned pull requests." and "each on" | "One planned pull request with N forced versions." and "on" | One draft, and not N. The number N stays asserted |
| The same: `TestLargePlanFoldsAndLosesNothing` in `states_test.go`, `TestPictureHasTheNumbersOfTheRecord` in `numbers_test.go` | The box: "200 planned pull requests: …" | "200 forced versions: …" | The same |
| The same: `costsText` in `recount_test.go`, which `TestColumnsHaveTheNumbersOfTheRecord` uses | Counts each forced unit as a planned pull request | Counts the forced units of one group once, by [the rule for the groups](#one-rule-for-the-groups) | The same. It stays a second computation, straight from the record |

**No guidance test needs a change.** The tests of `agent/install/` ran on both sets of texts, in an exported copy of the
repository at `36f2b0fe0`, and passed with no test changed. These pinned phrases stand in a passage that changes, and the new
text keeps them. **Four of them place the runtime or the base.** They stay true because the sentence around them now says when
they hold:

| Test | Pinned phrases, in lower case |
|---|---|
| `skill_index_guidance_test.go`, `TestInstallAuditCommand` | "open `digest.md` in the output folder first", "`findings.json`", "`dependencies.jsonl`" |
| `recommendation_guidance_test.go`, `TestInstallRecommendationEvidenceGuidance` | "digest.md", "remediation.json", "ordered actions", "`layer`", "`basis`", "`prerequisite`", "`conflicts`", "`excluded`", "`dependent`", "`independent`" |
| `runtime_guidance_test.go`, `TestInstallRuntimeLifecycleGuidance` | In `dependencies.md`: "make the runtime upgrade the first implementation layer" (now "for affected work: what needs the new runtime stands on it"); "`runtime` layer first" and "`independent` actions on the base" (now "Only where the plan has no units"); "only `dependent` actions". In `runtimes.md`: "first implementation layer" |
| `review_units_guidance_test.go`, `TestInstallReviewUnitGuidance` | In `stack.md`: "runtime prerequisite first" (now "Of the work that needs a new runtime"), "dual-runtime caller changes" |
| `tests_first_guidance_test.go`, `TestInstallTestsFirst` | In `recommendations.md`, `dependencies.md`, `runtimes.md` and `strategy.md`: `or on the last of the [tests and removals drafts](stack.md#choose-review-units) when there is one`. In `stack.md`: "that draft is then the base for the runtime layer" (now "directly or through the drafts that they stand on"). In `tests.md`: "base the independent units on it too. In that case the removals of unused packages come first" |
| `draft_guidance_test.go` | In `stack.md`: "upgrade the runtime before the packages" |
| `python_php_planning_guidance_test.go`, `TestInstallFindUnusedPackages` | "base every later draft on this one"; the heading "Apply a plan row"; "before all of them, [find out"; "removals come first" |
| `choose_version_guidance_test.go`, `TestInstallVersionCorrections` | "also when its range already admits it", "`action.edits_more`", "without a command never means that there is nothing to do" |
| `first_run_rules_guidance_test.go`, `TestInstallFirstRunRules` | "where the installed version reads it", "one plan for the whole stack", "same copy, another class or target" |
| `review_units_guidance_test.go`, `TestInstallReviewUnitGuidance` | "before implementing, plan the review units", "repeat each unit's row", "unit table" |
| `python_php_planning_guidance_test.go`, `TestInstallPythonOrder` | The order of the steps in `python.md` |
| `skill_index_guidance_test.go` | In `python.md`: "the full lists get a draft of their own, after the runtime draft" |

A guidance test that fails all the same at the build is [halt condition 3](#5-agent-implementation-rules).

### Where the outline differs from the code

| # | The plan, or the task for this page, says | Found | This page |
|---:|---|---|---|
| 1 | The Agent's text and its Go code see two plans | *Code:* they see different lists, and the text has two sources of its own | One list for all |
| 2 | The Agent builds the record again | *Code:* since 02 its replay writes it already, and nobody reads it | It is read. No second build |
| 3 | A changed record is refused | *Code:* today a saved record is not even copied, so `validate` in the Agent never sees it | It is copied (D-1) |
| 4 | Three guides change | Nine say something that 04 makes false or incomplete | D-11 |
| 5 | Guidance tests can change | None has to. Two tests of 03 do, and with answer 2 to J five more places in its tests | The alert |
| 6 | The check that consumers agree compares the summary line of the report too | That line comes with 05 | Record, page, `inspect` and `coverage`. 05 adds the line |
| 7 | A future version is refused with "capture again with this build" | **No difference any more.** The first version of this page put a copy and `audit report` before the capture | As the plan says, for every refused record |
| 8 | `strategy.md` changes ([row 4](use-cases-and-objectives.md#where-todays-documents-differ) names 04) | Its sentences on a row and on the choice of a version stay true, because a step names its row. One sentence on the base of a trial does not | That sentence only |
| 9 | The answer to issue 478's first part | It asks for class, `cwd`, `clears.via` and the finding keys that a row clears | The output has steps, commands, edits, targets, removals and forced versions. Class and `clears.via` are in the row that a step names. **The mapping to finding keys is not built:** only the signed steps need it. The issue stays open for it, and a comment says so |
| 10 | The runtime comes first | The record can put upgrades below the raise, and can have no unit for a raise that is required | D-6 |
| 11 | The cards follow the standard for development skills | That standard sends shipped skills to `remediation-skill-authoring.md` | Section 1 |
| 12 | About 30 counted files | 34, or 40 | Section 3 |

### The five questions

1. **Which pattern?** One saved plan with two readers, where the second one acts on it and did not make it.
2. **Which rule, and which three cases?** Build it again, refuse a saved one that is wrong, and follow units, parents and
   steps. An npm project with a raise in the stack, a PHP project counted in packages with a raise beside it, a Python
   project without an order.
3. **Every language, and which package owns it?** Yes. `agent/internal/intake` attaches a project's part by its ecosystem
   and folder, which are its key, and asks no name. The cards speak of units, places and marks. What one package manager
   needs stays in its card. **Java:** a planner that gives steps itself (`source: planner`) reaches the Agent through the
   same field, with `edits` in place of commands, `installed_after` in place of a lockfile and `change: build`. Two existing
   conditions by name stay as they are, and 04 adds none: the list of ecosystems whose assessment `evidence` reads, and the
   hold on every Maven project in `source_maven.go`. Both are about the evidence and not about the plan. The slice that
   brings Java's evidence changes them.
4. **The simplest version?** Only the cards change and tell the Agent to open the file. Lost: nobody checks the file, and
   `inspect` still prints another list.
5. **How does it fail?** A wrong record refuses the capture with its reason, and the card has the way on. A project without
   an order is held alone and named in the pull request, and so is an affected package that no step repairs. A notice stands
   in the output and in the work record.

## 5. Agent implementation rules

- Work in the worktree `audit-remediation-planner`, on `planner-04-agent-reads`. Push that branch only; never merge.
- **May be adapted:** helper names, files inside `agent/internal/intake`, the layout of tests. **May not:** the invariants,
  the fields of D-2, the table of D-3, an approved card text, the scope, the meaning of a test.
- The lead writes the Go code and puts the approved texts into the cards. A second agent (Sonnet) may write the guides after
  the code is green. Each agent has an explicit model, shown in the run log.
- Commit at green points. Count with `tools/prsize` before the draft is opened.

**Halt, and tell the owner, when:**

1. A card text is not approved, or the build needs another word than the approved one.
2. Decision J has no answer, or 03 is not merged. If the owner wants marks on the drafts from 04 on, decision 2 too.
3. An existing test or saved output changes that the [alert](#test-change-alert) does not name, or that the owner did not
   approve.
4. The Agent needs a value that the record does not have, and [D-5](#d-5--what-the-record-does-not-hold) names no place for
   it. H-1 and H-2 are such values of 03, and D-5 names the place for both.
5. A condition on an ecosystem's name would be needed in what 04 adds, or any code for Maven or Gradle.
6. A saved sample is refused as `plan_record_mismatch` although nobody touched it. Do not add a case for the sample.
7. A file outside section 3 is needed, a standard matches that section 1 does not name, or the same test fails three times
   without a clear next step.

## 6. Acceptance criteria

Tests are in `agent/internal/intake` unless a package is named. "Row" is that of the [requirements page](java-requirements.md).

| # | Row | Criterion | Test or check |
|---:|---:|---|---|
| 1 | — | For one npm, one PHP and one Python bundle, `remediation_plan` of each project equals, as JSON, that project in the record that `audit ingest --raw` writes from the same evidence | `TestPlanComesFromTheReplay` |
| 2 | — | For one bundle with an order, the steps, their order, the units with their parents and the totals are the same in the record, on the page that `planpage.Write` draws from it, and in `inspect` (npm) or `coverage` (PHP) | `TestPlanConsumersAgree` (`agent/cli`) |
| 3 | — | With one target changed in the saved record and its identity kept, `audit query validate` exits 3 with `plan_mismatch`, and both commands refuse with `plan_record_mismatch`. Without the change both accept it as `proven`. `inspect` on `node-ordering`; `coverage` on `DVWA`, [prepared](#the-data) | `TestChangedPlanIsRefused` (`agent/cli`) |
| 4 | — | Rows 1 to 9 of D-3, each with the fields or the prefix of the table. The invalid cases include a required list that is `null`, a key given twice, a link and a file over the limit. Two cases with one capture for each scope: a stale production record gives its notice in the production rows only; without a readable `all` capture its rows have no `plan_record`, and the production rows keep theirs | `TestPlanRecordStates` |
| 5 | — | With a stale record whose steps differ, the returned steps are those of the replay | `TestStaleRecordIsNotThePlan` |
| 6 | — | Row 12: a replay without a record is refused, with Audit's line | `TestReplayWithoutARecordIsRefused` |
| 7 | — | Rows 13, 14 and 22: no `remediation_plan`, and status, reasons and recovery as today | `TestNoPlanWhereEvidenceIsHeld` |
| 8 | — | Rows 16 to 18: the project has `no_ordered_plan:` with its reason and is `partial`; `--require-recommendations` exits 2; another project of the bundle keeps its plan and its status | `TestNoOrderHoldsOneProject` |
| 9 | — | Rows 19, 20, 20a and 21: `no_plan` with its reason, and no new word in `reasons` | `TestNoPlanWithoutANewReason` |
| 10 | — | No `recommendation_evidence` has a key `plan`. `runtime_layer` has the values of today for the four folders of `agent-intake` | `TestOnePlanInTheOutput`, and the existing `TestRuntimeLayerBasis` |
| 11 | 4 | `installed_after` reaches the output in both forms, from hand record F2 and from a shipped one | `TestPlanKeepsWhatJavaNeeds` |
| 12 | 5 | A runtime with `change: build`, its publisher and its status reach the output, from M2 | The same |
| 13 | 6 | A step with `needed`, one with `met` and one with `not_verified` and its reason reach the output, from F1 | The same |
| 14 | — | With another ecosystem label in a record and in the project's key, the attached plan is the same but for the label | `TestLabelDecidesNoPlan` |
| 15 | — | `go list -deps ./agent/...` names nothing new under `audit/internal/`, and `agent/internal/intake` imports `internal/remediationplan` | Command |
| 16 | — | The cards equal the approved texts. In both installed copies: the record is named as the plan; no card sends the reader to `digest.md`, `remediation.json` or `dependencies.jsonl` for an order; each state of D-3 that a card decides has its row; the rule of [what a draft stands on](#what-a-draft-stands-on) stands in `stack.md` once, no card keeps today's wording of a passage that D-6 names; the loop limits "the `runtime` layer first" to a plan without units | `TestInstallPlanIsTheRecord`, `TestInstallPlanStates` (`agent/install`); a comparison with 04-card-texts.md by the verifier |
| 17 | — | "without an owner decision" and "never mark ready, enable auto-merge, merge or close a pr" stand where they stood | `TestInstallPlanIsTheRecord` |
| 18 | — | The page has neither the text of checkpoint 2 nor its element. The two sentences on the marks and the line below the tree are unchanged. With answer 2 to J the row, the box and the count of section 1 say one pull request for a group | `TestPageClaimsNoWorkOfTheAgent`, `TestMarksSayWhatTheAgentDoes`; the tests of the [alert](#test-change-alert) (`internal/planpage`) |
| 19 | — | `go test ./... -count=1` passes. `git diff --name-status` shows no existing `_test.go` and no file under `testdata/` but those of the alert | Commands |
| 20 | — | A search under `docs/` finds no sentence that says that the Agent does not read the record or takes its order from the digest | Command; somebody who did not write the guides follows them on a real bundle |
| 21 | — | **One round with a fresh agent** on a scratch copy of juice-shop and of one PHP sample, unattended, with drafts as local branches: each branch names its unit, stands on the branch of the unit's parent, by [the rule](#what-a-draft-stands-on), and holds the steps of that unit. Drafts without a unit stand where the rule puts them. The refresh of `ws` in `frontend` is not in the common branch. Every difference has its reason in the overview. The lockfile after the refreshes is compared with the one that the set's command gives | The unit table beside the record, in the pull request |
| 22 | — | `mdlint -all agent/assets`, `docguard` and the installer's tests pass | Commands |
| 23 | — | **A project whose only affected package has no repair:** `audit/testdata/runtime/pre-target/expired/node-ordering`, evaluated again into a temporary folder. `inspect` gives `no_step_found`, `affected` 1 and an empty `stays_open`. `audit query residual` and `audit query deps --decision` name `zz-server`, with the class `replace`. In the card, the row for `no_step_found` says that affected packages remain, and its text leads to `substitution.md` and to "Not fixed, and why" | `TestAffectedPackageWithoutAStep` (`agent/cli`); `TestInstallPlanStates` |
| 24 | — | Only with answer 2 to J: a project written by hand, with a forced version that needs another one and one that waits for the runtime, gives [the groups of the rule](#one-rule-for-the-groups) on the page, counted by the words of the card | A case of `TestForcedVersionsAreCountedApart` (`internal/planpage`) |

## 7. Test strategy

### The data

The four folders of `audit/testdata/agent-intake/`, `DVWA` and `ThreatByte` of `audit/testdata/remediation-plan/`, and the
replace-only folder of criterion 23, read and never written. A test copies a folder to a temporary one, runs `audit report`
there and changes one thing. Hand records F1, F2 and M2 give the forms that no shipped ecosystem has. They enter behind the
replay, because no command writes them. No new fixture.

| Command | Folder | Preparation |
|---|---|---|
| `inspect` | `node-ordering`, and the others for npm | None for the record: a bundle without a revision is read, and `reasons` says that the revision differs |
| `coverage` | `DVWA` (PHP) and `ThreatByte` (Python) | They name a commit of another repository, and `coverage` refuses one that its repository does not hold. The test makes a throwaway repository with one commit, writes that commit in place of the saved one into `findings.json` and `raw/run.json`, and the new digest of `findings.json` into `raw/run.json` |
| `coverage` | **Not** `python-eol-plan` or another folder of `agent-intake` | They record no revision, and `coverage` ends with "the Audit run records no Git revision". Their plan is read below the command, as the tests of `agent/internal/intake` do today |

*Trial* (repair of review pass 1): so prepared, `DVWA` and `ThreatByte` validate with exit 0, and `coverage` reads both.
With the prototype a record made by `audit report` is `proven`, and one changed target is refused with
`plan_record_mismatch`.

**Mutation checks.** Each is switched off once, alone, and the named test must fail:

| Switched off | Must fail |
|---|---|
| The saved record is copied into the private folder | `TestChangedPlanIsRefused` |
| The notice is read from `validate` | `TestPlanRecordStates` |
| The plan comes from the replay and not from the saved file | `TestStaleRecordIsNotThePlan` |
| `Record.Check` on the replay's record | `TestReplayWithoutARecordIsRefused`, with a record that fails the check |
| No plan for another evaluator, or for a held Yarn project | `TestNoPlanWhereEvidenceIsHeld` |
| The word `no_ordered_plan:` for each of the three reasons | `TestNoOrderHoldsOneProject` |
| `plan` stays out of the output | `TestOnePlanInTheOutput` |
| `plan_record` stands in the row of its own capture | `TestPlanRecordStates` |

**Left out on purpose.** No test of places, units or order; 01 holds them. No test of what `validate` finds beyond the
states; 02 holds that. No timing: the replay already writes the record, and reading it is new. The largest saved record has
about 108 KB.

### The trial

In `<container>/_test-findings/audit-remediation-planner/spec-04/probe/`, on 2026-12-29 at `379682687`. Nothing was written
into the tree: the Go code ran through `go test -overlay`.

- **A probe** replayed seven saved folders, put the replay's record beside the evidence and changed it in five ways.
- **A prototype** of D-1 and D-2 in four files of `agent/internal/intake`. With it `go test ./agent/... -count=1` passes,
  with no test changed. It has no tests of its own and nobody reviewed it. The build does not start from it.
- **A script** put the card texts into copies of the cards outside `agent/`, compared every string of the guidance tests,
  and ran `mdlint`.
- **In the repair of review pass 1,** at `36f2b0fe0` in an exported copy that was removed afterwards: the prototype with
  `plan_record` in the row, with which `go test ./agent/... -count=1` passes with no test changed; a stale record; two
  captures; the prepared folders; the replace-only project; the groups of forced versions; the guidance tests on both sets of
  card texts. What is left of it is in `fix-1/` beside the folder above.

*Not tried:* a round with an agent.

## 8. Execution sequence

**First failing test:** `TestChangedPlanIsRefused`. Its first case is `inspect` on a copy of `node-ordering` with a record from
`audit report` in which one value is changed: today `inspect` reads it and says nothing of the record. The case for `coverage`
uses the [prepared](#the-data) `DVWA`, which `coverage` reads today in the same way.

1. **Trust.** Why: a plan that nobody checked is no plan. `plan.go`, the calls in `capture.go`, criteria 3 to 7.
   Run: `go test ./agent/internal/intake -count=1`.
2. **The output.** Why: the cards can only name what the commands return. The fields of D-2, criteria 1, 2, 8 to 15 and 23.
   Run: `go test ./agent/internal/... ./agent/cli -count=1`.
3. **The cards.** The approved texts word for word, then criteria 16, 17 and 22.
   Run: `go test ./agent/install -count=1` and `go run ./tools/mdlint -all agent/assets`.
4. **The page,** with the approved test changes in a commit of their own. Run: `go test ./internal/planpage -count=1`.
5. **The guides** and their check, the round of criterion 21, mutation checks, the full run, the count, the comment on issue
   478.

```go
// agent/internal/intake/plan.go

// planRecord says how the bundle's saved record compares with the one that the replay built.
type planRecord struct {
	Algorithm int             `json:"algorithm,omitempty"`
	Saved     string          `json:"saved"` // proven, not_proven or absent
	Notice    string          `json:"notice,omitempty"`
	WrittenBy json.RawMessage `json:"written_by,omitempty"`
}

// copyPlan puts the saved record beside the evidence that audit query validate reads.
func (s *capture) copyPlan(root *os.Root, snapshot string) error
// planNotice keeps the notice that validate printed about it.
func (s *capture) planNotice(report []byte)
// readPlan reads the record that the replay wrote and keeps each project's part.
func (s *capture) readPlan(output, said string) error

// RecommendationEvidence
RemediationPlan *remediationplan.Project `json:"remediation_plan,omitempty"`
PlanRecord      *planRecord              `json:"plan_record,omitempty"`
Plan            *recommendedPlan         `json:"-"`
```

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] The owner approved the card texts, the test changes and an answer to J. All three are quoted in the run log.
- [ ] Criteria 1 to 24 hold, each with its evidence in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] `go test ./... -count=1`, `go vet ./...`, `gofmt -l audit agent scan cmd tools internal`, `docguard` and `mdlint` are
  clean.
- [ ] The diff has the files of section 3 only. The count of `tools/prsize` stands in the pull request beside 34 or 40.
- [ ] The pull request begins with the test change alert.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] Both indexes name the state.

## 10. Open questions

For the owner. None is decided.

| # | Question | Blocks 04? | Recommendation | If decided otherwise |
|---:|---|---|---|---|
| 1 | **Decision J:** one draft for each forced version, or one for those of a part? ([D-8](#decision-j-how-many-drafts-for-forced-versions)) | **Yes** | One for a part (lead) | Text 1 of two card passages, the page stays, six files fewer |
| 2 | **Decision 2:** do a forced version and a runtime raise still ask for your word? ([D-7](#decision-2-do-two-marks-ask-for-the-owners-word)) | No | Both stay marked (lead) | Nothing in 04. The page's two tags and sentences go later. Only "marks on the drafts from 04 on" changes 04 |
| 3 | **A fork's two stacks:** in one worktree or in two? ([D-9](#d-9--two-plans)) | No | Leave it to 06. No shipped project has a fork before 07, and the card asks for two sibling stacks, which one checkout can make one after the other (author) | One sentence more in `stack.md`, with 04 or 06 |
| 4 | **`plan_stale`,** and the two other notices: go on, or refuse? ([D-3](#d-3--what-the-agent-does-in-each-state)) | No | Go on with the record that the Agent built, and name the notice (plan, author) | Refused like a mismatch. A tool upgrade between two runs would then stop a night's work until a new capture was made |
| 5 | **H-1:** should the record name an affected package without a fix in a project without an order? ([D-5](#d-5--what-the-record-does-not-hold)) | No | Yes, for the page and for the Agent. The record gives only their count. **The Agent does need the names:** until the record has them, it reads the saved files for this one case ([where](#an-affected-package-in-a-project-without-an-order)). It raises `algorithm`, so it belongs in a slice of its own (lead at the halt of 03, author) | 04 stays as it is, and the Agent goes on reading the saved files |

**Approvals that this page asks for:** the [card texts](04-card-texts.md), and the [test changes](#test-change-alert).

## 11. Run log

`.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "04", appended and never rewritten: standards checked, the
owner's answers and approvals in their words, phase results, deviations, mutation checks, the round of criterion 21, the
guides' check, the verifier's report, each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for slice 04 of the Audit remediation planner in the Zazzles repository.
Worktree: audit-remediation-planner. Branch: planner-04-agent-reads, from stage after 03 merged. Verify both, and git status.

Contract: .zazz/specifications/initiatives/audit-remediation-planner/04-agent-reads-the-record.md and 04-card-texts.md
beside it. Read both end to end, then section "04" of .zazz/ephemeral/audit-remediation-planner-run-log.md, then what
section 1 names.

1. Stop if the run log does not quote the owner's approval of the card texts and of the test changes, and an answer to J.
2. Compare the "today" text of each passage with the card on stage. A card that changed since 379682687 is a halt.
3. Check what this page takes from 03 against the merged code. Report a difference before you write code.
4. Look the file list of section 3 up in .zazz/standards/index.yaml.
5. Work through section 8 in order, test first. Tracking is the run log only.
6. Put the approved texts into the cards word for word. Improve nothing on the way.
7. No ecosystem's name in a condition. No file outside section 3. Halt on any condition of section 5.
8. You may give the guides to one agent (model: Sonnet) after the code is green. Put the model in brackets at the start
   of its description. The agent of criterion 21 is fresh, has a model of its own in the table, and gets no hint about units.
9. Run the mutation checks of section 7 and the checks of section 9.
10. Start a verifier (model: Opus) that did not write the code:
    "Verify slice 04 against its specification, section 6. Run the test or command of each criterion yourself. Compare
    each changed card with 04-card-texts.md word for word. Change one target in a saved record and run validate and
    inspect. Compare the diff with section 3. Change nothing. Return PASS or FAIL for each criterion with evidence."
11. Open a draft pull request to stage. Begin it with the test change alert. Give the evidence for each criterion and the
    count. Do not merge.
```

## 13. Implementation and review change log

| Date | Change |
|---|---|
| 2026-12-29 | Drafted by the author of 04 (model: Opus) at `379682687`, before 03 merged. Not reviewed, not approved |

**2026-12-29, review pass 1** (two fresh reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither author nor
reviewer). Every claim was checked again, and every one is true.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 1a-1 | D-3 (rows 18, 20, 20a), D-5, section 10, criterion 23; `recommendations.md` 7, `dependencies.md` 8 and 11 | `no_step_found` has a row of its own: affected packages remain, where to read them, and the way to a replacement. H-1 says that the Agent needs the saved files for it | An affected package that no release repairs looked like a clean project |
| 1a-2, 1b-1 | [What a draft stands on](#what-a-draft-stands-on), D-6, [the walk](#the-walk-through-the-cards), criteria 16 and 21; 15 new passages, and three cards more | One rule in `stack.md`, also for a draft without a unit. Every sentence that places a draft agrees with it or is limited to a plan without units | Unchanged sentences put the runtime first and `independent` steps on the base |
| 1b-2 | [When a step fails its trial](#when-a-step-fails-its-trial); `dependencies.md` 7 and 9 | The ways on of today's cards come first, for a forced version too | The Agent could have dropped a major upgrade at the first red build |
| 1a-3 | [One rule for the groups](#one-rule-for-the-groups), criterion 24; `dependencies.md` 9, text 2 | The card groups forced versions as the page does. "At most 2" is what the saved records show | Card and page differed for a forced version that needs another one |
| 1a-4 | Section 3, D-11, the counts | `reasons.md` is in the scope | It lists every code of the intake |
| 1a-5 | D-2, criterion 4 | `plan_record` stands in each project's row and not at the top. `intake.go` and `source_diagnostic.go` leave the scope | One field at the top could not speak for two captures |
| 1a-6 | [The data](#the-data), criterion 3, section 8 | A folder and a preparation for each command | `coverage` reads none of the folders as they are |
| 1a-7 | Invariant 6 | It names the two changes in what is held | It contradicted D-6 |
| 1a-8 | D-3 | Row 3 is marked as tried | It was tried |
| 1b-3 | D-5; `dependencies.md` 7 | What to do with `command_covers_more` | The row's command would have moved the other half too |
| 1b-4 | D-5; `dependencies.md` 6, 8 and 10 | An edit that removes an override has its own words | It read like the removal of a package |
| 1b-5 | D-9; `stack.md` 7 | Each option begins on the `parent` of its first unit | The last common unit can be a forced version |
| 1b-6 | D-4; `stack.md` 1 | Units are joined when they cannot stand apart | The sentence forbade joins that the same cards ask for |
| 1b-7 | D-3 (rows 6 to 9, 12), outline row 7; `recommendations.md` 7 | A refused record leads straight to a new capture | The copy also needed a new request, and the plan asks for the capture |
| 1b-8 | Test change alert | The quoted link stands in code marks | It rendered as a broken link |
| 1b-9 | D-3 | The rows stay, and the page says why | Criteria 7 and 9 name them as test cases |
