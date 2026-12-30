# Audit remediation planner 01 — The record of a plan, and its order

**Worktree / branch:** `audit-remediation-planner` · `planner-01-record-order`
**Feature:** [Audit remediation planner](index.md), slice 01 of the
[implementation plan](implementation-plan.md#the-specifications)
**Milestone:** none assigned; the plan names release 1.0.0 as the target
**Deliverable:** the types of the plan's record, the one function that gives places, shape, units and order, and the
code that makes Audit's rows and plan actions into steps
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one deliverable, one branch, one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Opus) · **State:** built on 2026-12-28, merged with [#890](https://github.com/zazzcode/zazzles/pull/890) on 2026-12-29; the owner approved the [one line in an existing test](#13-implementation-and-review-change-log) on 2026-12-28
**Run log:** `.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "01" · **Tracking:** the run log only
**Implementation:** one lead; [section 5](#5-agent-implementation-rules) says what it may delegate

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions): [the record](#d-1--the-record) · [open](#d-2--what-open-means) ·
[the function](#d-3--the-one-function) · [from Audit's data to steps](#d-4--from-audits-data-to-steps) ·
[lines](#d-5--where-versions-state-a-line-is-set) · [versions of the record](#d-6--what-makes-a-new-version) ·
[Differences](#where-the-code-and-the-measurement-differ-from-the-plan) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in the code at `618acbbc2`. *Guide*: taken from a guide, not traced.
*Trial*: the sketch of 2026-12-28 did it on the saved outputs of step 0 ([what the trial is](#the-trial)). An
assumption is named as one.

## 0. Capability

### Why we need this

The owner approves a repair without seeing where it can stop. In the saved run of `vuln-nextjs`, row 7 of the plan holds
a small move of `postcss` and a move of `minimatch` across two major versions as one step
([example](implementation-plan.md#why-we-need-this)). Each reader that wants to separate them, the page or the Agent,
would have to work out the places and the order itself, and two readers would soon differ.

### What changes

One package holds the record of a plan and one function. The function takes neutral steps and returns each step's place
(`common`, `option_a`, `option_b`), the shape of the plan, the planned pull requests ("units") with what each stands on,
and their order. A second package makes the steps from what Audit already saves. **Nothing calls either yet:** no file,
page, command or report changes. Specification 02 writes the record into the bundle.

For `vuln-nextjs` the trial gives, from the saved rows:

```text
tests
└─ common             cross-spawn, dompurify, next 15.0.4 → 15.5.31           clears 4 copies
   ├─ forced:common   postcss 8.4.31 → 8.5.35                                 clears 2 · forced version
   └─ option_b        next 13.4.19 → 15.5.31, mongodb-memory-server → 12.0.0  clears 3 · major upgrade
      └─ forced       minimatch 9.0.3 → 11.0.20                               clears 1 · forced version, on a major upgrade
```

## 1. Required reading

- This page, then the plan: [the design](implementation-plan.md#the-design-in-a-few-rules),
  [the lead's decisions](implementation-plan.md#what-the-lead-decided-from-the-measurement),
  [where the code differs](implementation-plan.md#where-the-code-differs-from-a-decision) and
  [fixtures](implementation-plan.md#fixtures).
- [What the plan must hold for Java](java-requirements.md): rows 1 to 8, and "How it is checked now".
- [Results of step 0](../../../evaluation/audit-remediation-planner-step-0.md): Q2, Q3, "The runtime", "Added".
- [How the owner answers a decision](../../agent/owner-decisions.md#the-entries-d-1), D-1 and the rule for an unattended
  run in D-2. This page follows them and changes nothing there.
- Guides: [digest rows](../../../../docs/audit/reference/rules/planning.md#digest-rows),
  [joint rows](../../../../docs/audit/reference/rules/planning.md#joint-rows),
  [prerequisite links](../../../../docs/audit/reference/rules/runtime.md#prerequisite-links),
  [record fields](../../../../docs/audit/reference/records.md#digest-and-dependency-records).

| Standard | What it governs here |
|---|---|
| [Design principles](../../../standards/design-principles.md) | One rule for every ecosystem; nothing fragile; the five questions |
| [Code structure](../../../standards/code-structure.md) | Shared decisions and readers; file sizes; no unused exports |
| [Testing](../../../standards/testing.md) | Existing tests stay; a mutation check for each new rule |
| [Spec hygiene](../../../standards/spec-hygiene.md), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | This contract, the count, the review |
| [Agent execution](../../../standards/agent-execution.md), [run artifacts](../../../standards/run-artifacts.md) | The session; which evidence is committed |
| [Project preferences](../../../standards/project-preferences.md) | Models and review roles |

Before writing code, look the file list of section 3 up in the [index](../../../standards/index.yaml) again.

**Code to trace**, under `audit/internal/` unless a path is given:

| Question | Where |
|---|---|
| A row and a member of a set | `digest/types.go` (`Record`, `Action`, `PackageMove`, `Cleared`), `digest/records.go` (`dependencyRecord`, `packageRecord`) |
| How a plan action becomes a row, and which one gets none | `digest/place.go` (`placePlan`, `selectedByPlanMove`), `digest/place_remaining.go` |
| Whether copies were computed | `digest/build.go` (`projectState`), `digest/header.go` (`ProjectHeader.CopiesComputed`) |
| The plan and its actions | `facts/recommendation_types.go` (`ConsolidatedPlan`, `PlanAction`, `RecommendationStep`) |
| Leaving a line | `facts/recommendation_after.go` (`refactorChange`) |
| Waiting for a runtime | `audit/cli/recommendation_runtime_evidence.go` (`linkPrerequisites`), `digest/targets.go` (`runtimeStatus`) |
| The table of ecosystems | `model/ecosystems.go` (`Ecosystem`, `EcosystemOf`, `VersionsOf`) |
| A package that both tools use | `internal/reportversion`, `internal/scanmeaning`; the [package map](../../../architecture/README.md#packages) |

## 2. Invariants

1. **No ecosystem's name decides anything** in either new package. The function copies the name and never reads it.
2. **Every step has one place and stands in one unit, and what it needs is below it.** A project for which this
   cannot be done has no plan and says which check failed. **It costs no other project its plan**
   ([decision P](implementation-plan.md#decisions-for-the-owner)).
3. **In a project with an ordered plan, nothing is lost.** Every row with an action of its own, every member of a set and
   every action of the plan is in the plan as a step, or as an edit or a move of a step. The one exception is an upgrade that a
   removal replaces, with what comes with it alone. The credits of the steps add up to the credits of the rows.
4. **Open stays open.** What the saved data does not decide has a reason from a closed set and a place to look.
5. **The same input gives equal bytes.**
6. **No output of Audit or of the Agent changes, and no existing test or saved output is edited.** One line of one existing
   test is the exception, [by the owner's approval](#13-implementation-and-review-change-log); nothing else.

## 3. Scope

**Review shape: one pull request.** The types, the function and the adapter are reviewed together, because a rule of the
function can only be judged on real steps. *Rejected:* a slice for the function alone. It would be tested only on data
that was written for it.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks | `stage` after its merge |
|---|---|---|---:|---|---|---|
| 01 | `planner-01-record-order` | `stage` | 19 | This page and the plan merged; the decisions that [block 01](implementation-plan.md#answer-before); [fresh evidence](#fresh-evidence) | Criteria 1 to 24 | A function that nothing calls |

The number is from a sketch: `tools/prsize` counted a throwaway repository with the files below, 19 counted and 34
fixtures.

| Path | | Reason |
|---|---|---|
| `internal/remediationplan/record.go` | New | The types of [D-1](#d-1--the-record) and the closed sets |
| `internal/remediationplan/build.go`, `check.go`, `place.go`, `units.go` | New | The function of [D-3](#d-3--the-one-function) |
| `internal/remediationplan/build_test.go`, `check_test.go`, `place_test.go`, `units_test.go`, `recount_test.go` | New | Rows 1 to 8, the five records, the rules: the input in `check_test.go`, the units in `units_test.go`. `recount_test.go` works the counts of every tested record out a second time and makes the random plans |
| `internal/remediationplan/testdata/` | New | F1, F2, M1, M2, N, and the draft schema |
| `audit/internal/plansteps/plansteps.go`, `rows.go`, `actions.go`, `words.go` | New | [D-4](#d-4--from-audits-data-to-steps). `words.go` has the [table of action words](#the-action-words) |
| `audit/internal/plansteps/plansteps_test.go`, `rows_test.go`, `digest_rows_test.go`, `chain_test.go`, `step_facts_test.go`, `samples_test.go`, `testdata/` | New | The adapter's rules, in one file each for a project as a whole, for how rows become steps, for what the digest decides (its rows come from `digest.Build`), for projects that run from Audit's evaluator to the record, and for the line, runtime and forced version of a step; the saved samples |
| `audit/internal/facts/recommendation_after.go` | Modified | `LeavesLine` and `SelectorRange`, exported names for two rules that exist. `refactorChange` stays, because an existing test calls it |
| `audit/internal/model/ecosystems.go` | Modified | One field of the table ([D-5](#d-5--where-versions-state-a-line-is-set)) |
| `audit/internal/digest/classes.go` | Modified | Reads that field where it asks for `python` by name today. Same output ([checked](#d-5--where-versions-state-a-line-is-set)) |
| `audit/cli/safety_test.go` | **Modified, existing test** | One name in one list, `internal/remediationplan` in `TestNoForbiddenImports`, [by the owner's approval](#13-implementation-and-review-change-log) |
| `.zazz/architecture/README.md` | Modified | Two rows of the package map |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |

The diff touches these paths and nothing else.

**Out of scope**

- A file in the bundle, the published schema, a reader of the record, `validate` (02). A page (03). The Agent (04, 06).
- A second evaluation (07). The function takes a second plan from the start; only hand-written input has one.
- Severity, known-exploited marks, release ages, conflicts, sources, held decisions, notes. [Who adds
  them](#fields-that-are-there-for-a-later-slice).
- Any change of how Audit finds a step, orders its rows or prints a command. Java, Maven and Gradle.

**How we know that nothing changes.** Both packages are new. The three edits of existing Go files add two names, add a
field, and replace one comparison by the field that holds the same answer. Criterion 19 proves it: the import lists of the
shipped programs do not name the new packages, and the full test run passes. One line of one existing test was edited, by
approval, and no other test and no saved output.

## 4. Decisions

### D-1 — The record

**Decision.** The record is `zazzles.audit.remediation-plan/v1`, one for a repository, with a part for each project. The
tables give every field. "Req." means that the key is always written. A list is written as `[]` when it is empty.

**Record:** `schema`, `algorithm` (a number, 1), `identity`, `projects`; all required.

**`identity`,** which the caller fills ([02, D-2](02-record-in-the-bundle.md#d-2--what-it-is-made-from)):

| Field | Req. | Meaning |
|---|---|---|
| `target` | Yes | The name of the audited project |
| `revision`, `evaluator` | Yes | `null` when the run recorded none; that needs no open entry |
| `build` | Yes | The build of the tool that **wrote this record**: `audit_version`, and `vcs_revision` and `vcs_modified` when the build carries them. It is the form that `run.json` has in `run.build` today (`RunBuild` in `audit/internal/model/run_record.go`), and no new version scheme |
| `inputs` | Yes | `remediation.json` and `dependencies.jsonl`, each `path` and `sha256`. Not `findings.json` |
| `facts_sha256` | Yes | The SHA-256 of the facts that were taken from `findings.json` and `run.json` |

**Project**

| Field | Req. | Meaning |
|---|---|---|
| `dir`, `ecosystem` | Yes | Which project. `ecosystem` is a label for people |
| `source` | Yes | Where the steps come from: `rows`, `plan_actions`, `planner` (a planner that gives steps itself) or `none` |
| `versions_state_lines` | Yes | Whether the order of versions states which releases are compatible |
| `no_plan` | | Only without an ordered plan: one [open](#d-2--what-open-means) entry. `steps`, `parts` and `units` are then empty |
| `shape` | Yes | `fork`, `migration_on_top`, `migration_alone`, `one_stack` or `none` |
| `option_a` | | How Option A was found: `derived`, `evaluated` or `not_stated`. Absent without a plan |
| `affected` | Yes | A count: what the project has today |
| `ends` | Yes | `{place, cleared}`: what is cleared when every planned pull request up to there is merged, **with the forced versions** (R14). A first place to stop that is only derived has no entry, because its count is not worked out |
| `parts` | Yes | For each place that has steps: `clears` (ordinary steps) and `forced_clears`, counted apart |
| `written_by_both` | Yes | `{file, value, forces}` that both options write differently: with another text, or with another release where a text is open (R13). `forces` as in an edit |
| `steps`, `runtimes`, `units` | Yes | Below. `units` stand in reading order; a parent stands before its children |
| `open` | Yes | What is open for the project as a whole |

**Step**

| Field | Req. | Meaning |
|---|---|---|
| `id` | Yes | Unique within its place. The same `id` in `option_a` and `option_b` is one matter that each option solves in its own way |
| `place` | Yes | `common`, `option_a` or `option_b`. The function sets it |
| `source` | Yes | The row's ID, or `plan.actions[n]` |
| `kind` | Yes | `remove`, `change` (writes a value that a person keeps in a file) or `refresh` (moves only what is installed) |
| `name` | Yes | What a person calls it: the package or the value |
| `forced` | Yes | Whether it is a version that a library did not ask for: `yes`, `no`, or `not_known` with an open entry (`range_not_read`). **Every rule treats `not_known` as `yes`** |
| `line` | Yes | What its version does to the line of the one that it replaces: `inside`, `leaves`, `not_stated`, or `no_value` when the step writes none |
| `needs` | Yes | IDs of the steps without which this one does not hold |
| `edits` | Yes | One or more, applied together. Each: `file`, `value`, `absent`, `removes`, `forces`, `before` (the text that stands there today), `after` (the text that is written, when the planner fixes it), `target` (the release). `absent`, `removes` and `forces` are always written. `absent` is true only when the planner knows that the value is not there today; a `before` that is open says nothing about it. `removes` is its counterpart: the step removes the value from the file, so it is not there afterwards. Such an edit writes nothing, has no `after` and no `target`, and needs no open entry for them. In every other edit a missing `after` or `target` is not known. `forces` says which kind of value it is: an entry that forces a version on the libraries, such as an override of the project, and not the declaration of a dependency. It does not follow from the step's `forced`: the step says whether its version is one that a library did not ask for, the edit says what kind of value in the file it touches. Two values of one file can have one name and differ in `forces` |
| `commands` | Yes | As Audit prints them |
| `moves` | Yes | Packages that the step moves, as far as worked out: `name`, `from`, `to`, `line` |
| `installed_after` | Yes | What must be installed after the step: `form` (`lockfile` or `package_digest`), `file`, `digest` |
| `runtime` | Yes | `state` (`met`, `needed`, `not_verified`), `runtime` (an ID of `runtimes`, when needed), `requires` (the text that was read) |
| `clears` | Yes | A count |
| `open` | Yes | What is open for this step |

**IDs.** A step from a row or a member has the ID of that record; from a plan action it is the action's word, a colon and its
location. A unit is `tests`, `removals`, `runtime:` and the runtime's ID, the place (`common`, `option_a`, `option_b`), the
place with `-on-runtime`, or `forced:`, the place, a colon and the step's ID. A runtime's ID is its name. *Why here:* they are
bytes of the record, and a position such as `plan.actions[n]` would never be equal in two plans, whose IDs R3 compares.

**Runtime:** `id`, `name`, `change` (`raise` the line, or `build`: change who publishes it and keep the line), `line`,
`line_status`, `target_line`, `publisher`, `publisher_status`, `target_publisher`, `source`, `open`. The two statuses
use the words of Audit's runtime rows: `supported`, `ending`, `eol`, `unknown`.

**Unit:** `id`, `kind` (`tests`, `removals`, `runtime`, `steps`, `forced`), `place`, `parent` (absent for the first),
`steps`, `runtime`, `marks` (none or more of `runtime`, `forced_version`, `migration`). **`marks`: what a reader shows on the
unit. Which mark asks for the owner's word is decided in [`agent/owner-decisions.md`](../../agent/owner-decisions.md#the-entries-d-1),
not in the record.** A unit is one planned pull request. The Agent may split a unit that is too large, by its own rules. It joins units in two cases only: the same runtime of
two projects that is set in one file (row W of the [plan's list](implementation-plan.md#the-list)), and the forced versions of
one part, if the owner decides so (row J).

**Count:** `value` (a number, or `null`), `of` (`affected_copies` or `packages`), `basis` and, without a value, `open`.

| `basis` | Meaning |
|---|---|
| `evaluated` | Judged on the project with all steps of that plan in place |
| `credited_in_audit_order` | The sum of what Audit credits to each step in its own order. It is not what a part clears when it stands alone |
| `not_known` | Not worked out |

**Why.** The fields are those that rows 1 to 8 and the function need. *Rejected:* one flat `place` with a value
`runtime` or `forced`. A forced version belongs to a part and is marked; one field cannot say both.

#### Fields that are there for a later slice

| Field | For whom | Why now |
|---|---|---|
| `ends` with two entries, `written_by_both`, `option_a: evaluated` | 03 draws a fork, 06 prepares it, 07 fills it | Row 1. Adding a second plan later would change the shape |
| `publisher` and its status, `change: build` | A later reader of publishers, Java | Row 5. No shipped ecosystem reads a publisher, so the adapter writes it as open |
| `installed_after.digest`, form `package_digest` | Java | Row 4 |
| `marks` | 06 (titles), 08 (the line that answers) | The order depends on what they name |
| `identity` | 02 | It stays empty in 01's tests of real data |

**How the record grows.** This page owns the shape of the record. A later slice adds optional fields only, its own
specification owns their content, rules R1 to R14 never read them, and `algorithm` goes up ([D-6](#d-6--what-makes-a-new-version)).
Announced: the objects `run` and `beside`, what the page shows beside the plan
([03, D-2](03-page-stage-1.md#d-2--what-the-record-gets-for-the-page)); which library asks for a forced package and what
it accepts (08); which advisories a step brings and whether A leads to B (07). *Why not here:* 01 has no reader that
could show whether they are enough.

### D-2 — What "open" means

**Decision.** An entry has `about` (the field that is open), `reason` and `look` (a file and an ID, or what will answer
it). Both reasons are closed sets. A value without its entry is an error of the input. In `no_plan`, `about` is `plan`,
or the failed check when the reason is `plan_not_placed`.

| `reason` | Said when | Where to look |
|---|---|---|
| `package_manager_decides` | The text that a command writes, other packages that move, the state of the lockfile | The difference after the step |
| `value_not_read` | The file, or the text that stands there now, is not in the saved data: for a forced version always the text, and the file without a printed command; the text of an edited declaration without a row | The row |
| `line_not_stated` | The size of the change is not known, in an ecosystem whose versions state lines | Both version texts |
| `runtime_not_stated` | The project does not say which runtime it uses | The runtime row |
| `runtime_requirement_unknown` | The requirement of the release was not read or cannot be matched | The release in its registry |
| `runtime_requirement_not_saved` | Audit judged the release on the target runtime and saved no requirement for the current one | The release in its registry |
| `runtime_above_target` | The release needs a newer runtime than the suggested one | The release, the runtime row |
| `publisher_not_read` | Nobody read who publishes the runtime | The project's images and setup steps |
| `clears_unconfirmed` | Audit says so (`clears.unconfirmed`) | The package that Audit names, in the lockfile |
| `planned_releases_refuse_each_other` | The planned release and the one of another step do not go together ([14, D-9](14-fixed-releases-that-do-not-fit.md#d-9--one-state-after-the-last-move-decides)) | The other step |
| `judged_with_whole_plan` | The step comes from a next step, and the plan has steps that leave their line, or whose line is `not_stated` where versions state lines. Audit judged it with those in place | The remaining entry in `remediation.json` |
| `range_not_read` | `forced` is `not_known`: Audit offered a forced version, and no saved range of a library is known to exclude it, because one could not be read | The libraries' ranges in the entry of `remediation.json` |
| `list_cut` | A list of the row was cut, and the missing entries are not in the plan's own data either | The row, `remediation.json` |
| `beside_not_balanced` | From 03 on: what the page shows beside the plan did not add up for this project and is left out | The failed sum |
| `range_judged_before_plan` | A forced version that is an action of the plan: the ranges compared are those of today | The action |
| `command_covers_more` | A member was split, and its command changes both halves | The member's record |
| `declaration_covers_override` | A forced version without a command: the project's own declaration covers its copies, and Audit cannot write that text | The member's record |
| `count_not_worked_out` | The credit of a plan action, of a split that the saved IDs do not decide, or of a part with such a step | `remediation.json` |

| `no_plan.reason` | Said when |
|---|---|
| `project_not_audited` | The project was excluded, or Audit does not audit it |
| `nothing_affected` | The project was audited, and nothing is affected |
| `evaluation_unsupported` | The run asked for recommendations, and Audit saved the candidate status `unsupported` for the project. `look` names `candidates` in `findings.json` and the project's reasons |
| `recommendations_not_computed` | The run had no `--remediation-facts`, or no evaluation was saved. A removal comes from the usage scan and can have a row all the same: `look` then names the removal rows |
| `digest_unbalanced` | Audit wrote no rows because a copy had no row, or a record was too large. The plan actions are **not** used in their place |
| `pins_without_order` | There are fix targets for single pins (`candidates[].groups`) and no order |
| `no_step_found` | Audit evaluated the project and found nothing to do |
| `plan_not_placed` | There are steps, and a check of this page failed for this project. `about` names the check, `look` the step or the row with its file. The smaller plan of `candidates[].plan` is **not** shown in its place |
| `evidence_incomplete` | Anything else. `look` names the project's reasons in `remediation.json` |

**What the `look` of a refusal by `Build` names.** `Build` does not know in which saved file a step stands. It names the
project's folder first; then, when a step fails, the step's ID, its source and the first file that it is known to edit. A
sum has no step at fault: `look` then has the project and both numbers.

The first that fits is said, in this order. *Why closed:* a reader can then have words for each, and a new one is seen.
*Why `nothing_affected` stands early:* a clean project needs no advice to run Audit with another option.

**The checks that `about` can name** for `plan_not_placed`, also a closed set:

| `about` | What failed |
|---|---|
| `input` | R1, or the refusal in R4: a step or a value that breaks the form of D-1 |
| `runtime` | Steps need two different runtimes (R6) |
| `units` | A step needs two units that do not stand on each other (R6, R8) |
| `needs` | What a step needs is not below it (R12) |
| `balance` | A step, a row or a credit is missing or counted twice (R12, and the adapter's own balance), or [nobody decided](#the-action-words) what an action becomes |

### D-3 — The one function

**Decision.** `remediationplan.Build` takes, for each project, the facts of D-1 without places and units, the steps of
the plan in its planner's order, and optionally a second list of steps, Option A.

**A failure costs only the project that it concerns.** When a rule refuses a project, that project gets `no_plan` with
`plan_not_placed`, and the others keep their plans. `Build` returns an error, and no record, only for an input that is
wrong for the whole record: the same project given twice. *Why:* one project of thirty that needs two runtimes would
otherwise take the plan from the other 29. Its rules, each with its test:

| # | Rule | Test |
|---:|---|---|
| R1 | **Check.** An ID that is missing or used twice, a step without an edit, a value outside a closed set, a missing value without an open entry, a need that names no step, two counts of one project with different units: refused, `input`. **A removing edit:** one with `removes` that has an `after` or a `target`, or is also `absent`, is refused. A step is of kind `remove` when every edit of it has `removes`, and only then: a step of another kind can hold a removing edit beside one that writes. The `line` of a removal is `no_value`. | `TestBuildRefusesInput`, `TestMissingValueNeedsAnEntry`, `TestBuildRefusesFactsOfAProject` |
| R2 | **Option A.** Given by the planner: `evaluated`. Else, where versions state lines, it is the plan without each step whose `line` is `leaves` or `not_stated` and without each step that needs one of those: `derived`. Else `not_stated`, and every step is common | `TestOptionAIsReadOff` |
| R3 | **Place.** A step is common when both plans hold its ID with the same edits, compared as a set and each edit with all its fields, and every step that it needs is common. Any other step stands in the option whose plan holds it. **When Option B then has no ordinary step of its own, the options do not differ:** every step of its plan is common, also a forced version that leaves its line. Its `line` stays `leaves` | `TestCommonNeedsEveryEdit`, `TestShapeAgreesWithPlaces` |
| R4 | **Shape,** from ordinary steps only. Some only in A and some only in B: `fork`. Some only in B, with common ones: `migration_on_top`. Without: `migration_alone`. Else `one_stack`. An Option A that the planner gave while Option B has no ordinary step of its own is refused, `input` ([why](#the-shape-and-the-places-agree)) | `TestShapeIgnoresForcedVersions`, `TestShapeAgreesWithPlaces` |
| R5 | **Trunk.** Tests, then removals, then the ordinary common steps, then each option on the common ones. Tests are always named, with no step: Audit does not plan them. An empty unit is left out, and the next stands on what is below | `TestUnitsStandInOrder` |
| R6 | **Runtime.** A step waits when its runtime is `needed`, or when it needs a step that waits. The runtime unit stands on the trunk of the part that has waiting steps, and those stand on it in a unit of their own. When more than one part has some, it stands on the common trunk, and the waiting steps of an option take along what they need of that option. **A step of that option that needs a step taken along goes with it,** until nothing changes. **What a unit stands on,** for every unit: the highest of its floor, the units that its steps need, and the units that the forced versions above it need, other than itself and what stands on it. The floor is the runtime for waiting steps and the trunk of its part for the others. So the waiting steps of an option stand on the common waiting steps when one of them needs one of those, and else directly on the runtime | `TestRuntimeStandsBelowWhatNeedsIt` |
| R7 | **A runtime that no step is known to need** stands on the removals, or on the tests, and nothing stands on it. `not_verified` puts no runtime below a step | `TestUnneededRuntimeStandsBeside` |
| R8 | **Forced version.** Each step whose `forced` is `yes` or `not_known` is a unit of its own. R6 says on what it stands. Nothing stands on it but another forced version that needs it | `TestForcedVersionsStandApart` |
| R9 | **Mark.** A runtime unit has `runtime`, a forced unit has `forced_version`, and a unit of ordinary steps of Option B has `migration`. A mark is a fact about the unit and asks for nothing by itself (D-1). A unit also has every mark of the one below it. So a forced version of Option B has `migration` only when it stands on a unit of Option B | `TestMarksAreInherited` |
| R10 | **Order in a unit.** The planner's order, but a step comes after the steps that it needs. Steps that need each other keep the planner's order | `TestStepFollowsWhatItNeeds` |
| R11 | **Counts.** A part has the sum of its credits, ordinary and forced apart; `not_known` when one credit is. When all steps have one place and none is forced, the part has the plan's own count | `TestPartsSayHowTheyWereCounted` |
| R12 | **Balance.** Every step stands in exactly one unit. **Every step that a step needs stands before it in the same unit, or in a unit below it;** steps that need each other stand in one unit. When every credit is known and the plan's count is a sum of credits, the two are equal. Else refused: `needs` for the second sentence, `balance` for the others | `TestUnbalancedPlanIsRefused`, `TestNeedsAreBelow` |
| R13 | **Written by both.** `written_by_both` lists a `file`, `value` and `forces` when a step of `option_a` and a step of `option_b` both write that value and are known to write it differently: with another text when both texts are known, else with another release when both releases are known. Every pair of a step of A and a step of B is asked. **Two edits whose `before` texts are both known and differ are not two writes of one value:** a lockfile can have one name in several versions. *Limit:* one installed version that goes to two releases at two locations is listed also when both options write the two alike. The declaration of a package and an entry that forces it are two values, by `forces`: when one option writes the first and the other the second, nothing is listed, and when both options write both differently, both are. An edit that removes has neither (R1), so it never puts a value on the list ([the four cases](#a-value-that-one-option-removes)). A value whose file is open is not listed. Sorted by file, then value, then `forces` (`false` first), each once | `TestTwoPlansWriteOneValue`, `TestRemovedValueIsNotWrittenByBoth`, `TestWrittenByBothListsEachValueOnce`, `TestCountsWorkedOutTwice` |
| R14 | **Ends.** Without a plan none. Else one with the plan's own count, for `option_b` when an ordinary step stands there and for `common` when none does. When the planner gave Option A, an entry for `option_a` with that plan's count stands before it | `TestEndsSayWhereTheyStand` |

Units stand in this order: tests, removals, unneeded runtimes, then for `common`, `option_a`, `option_b`: trunk, runtime,
waiting steps, forced versions. Projects are sorted by directory, then ecosystem.

**Ties.** Nothing is sorted by a score. The planner's list is the order, and an ID is unique in it, so there is no tie.
No Go map is walked for output.

#### A value that one option removes

One option removes value `x` of file `f`, and the other writes it. The answer is the same whatever is known of the text and the
release, whichever option removes, and whether the two steps have one ID or two:

| `after` of the option that writes | Its `target` | `written_by_both` |
|---|---|---|
| Known | Known | Does not list `x` |
| Open | Known | Does not list `x` |
| Known | Open | Does not list `x` |
| Open | Open | Does not list `x` |

The two steps stand in the two options, and the `removes` of the one says what a reader needs. Among edits that write, one with
its text and its release open is not known to differ from anything, so it lists nothing either.

#### The shape and the places agree

A reader may rely on this table. `TestShapeAgreesWithPlaces` holds it for every record that a test makes.

| `shape` | Ordinary steps stand in | Forced versions can stand in |
|---|---|---|
| `one_stack` | `common` only | `common` only |
| `migration_on_top` | `common` and `option_b` | `common`, `option_b`, and `option_a` when Option A was evaluated |
| `migration_alone` | `option_b` only | The same |
| `fork` | `option_a` and `option_b`, perhaps `common` | The same |

- **A forced version alone makes no migration.** When only forced versions leave their line, they stand on the common
  trunk with the mark `forced_version`, and `line: leaves` gives the warning. `vuln-yarn-berry` is one major version of
  `path-to-regexp` away from this.
- **When Option B has no ordinary step of its own,** the planner gives one plan and no Option A. This covers an A that
  equals B, one that holds all of B and more, and one that differs from B in forced versions only or solves by an ordinary
  step what B forces. Which of the two plans it gives in the last two cases is for specification 07, which owns that
  question; no planner can give an Option A before it. `Build` refuses the input, because a planner that gives both has not
  decided it. *Rejected:* one more word for the shape.
- **A forced version only in Option A** (07: `mongodb` in vuln-nextjs) belongs to the first place to stop and not to the
  stack above it. The page says so ([03, S14](03-page-stage-1.md#d-5--the-states)).

**Limits.** These forms are not placed, and give `plan_not_placed`. No sample has one, and the adapter gives no step the need
of a forced version. The units are asked before the needs, so a plan with a form of both says `units`.

| Form | Check |
|---|---|
| Steps that need two different runtimes | `runtime` |
| A forced version that has to stand on two units that do not stand on each other: the three cases below | `units` |
| An ordinary step that needs a forced version. The owner's contract allows such an upgrade; the rule for it comes with the first planner that can give one | `needs` |
| Forced versions that need each other. R8 gives each a unit of its own, and R12 wants them in one | `needs` |

**The second form.** A branch can stand on one other branch only. What a forced version needs is asked through every other
step, so a need that already follows from others changes nothing. A project is refused with `units`, whichever way its needs
are written, when a forced version `f` needs a forced version `g`, which does not need `f`, and one of these holds:

- `f` waits for the runtime, and `g` stands below the raise. The raise is the floor of `f` and not a step that it needs, so R6
  does not put it below `g`. `g` stands below the raise when all of this holds: it does not wait; R6 does not take it along with
  a waiting step of its option; and no forced version that needs `g`, or a forced version below `g`, needs an ordinary step above
  the raise. *So an unrelated step can decide:* when `f` and `g` are of one option and another part waits too, the raise moves to
  the common trunk, R6 takes `g` along with `f`, and the plan is placed.
- `f` belongs to an option and has to stand on one of its units, and `g` is common. `f` has to when it needs an ordinary step of
  the option, or when it does not wait and the option has ordinary steps below the raise. A common unit comes before the units of
  the options and never stands on one.
- `f` needs two forced versions, and neither needs the other (R8).

The `look` names `f`, the step that needs both. *Checked on 2026-12-28* (fixer of the pull request's review pass 2, model: Opus):
of 1,350,000 random plans with such needs, 390,416 are refused as `input` before this. Of the others, every refused one has
a form of this table, with the check that the table names, and no placed one has any. The script is in
`<container>/_test-findings/audit-remediation-planner/slice-01/fix-3/`.

**A second plan that disagrees about a common step.** Equal edits do not mean the same step: one plan can refresh what the other
changes, or know that a version is forced where the other does not. To remove a value and to write one that is not known are
different edits, by `removes`. To change a declaration and to force the package are different edits too, by `forces`, so each option
then has a step of its own. When the text and the release of an edit are open in both plans, nothing is known to differ, and the
edits count as the same. **A step that both plans hold with the same edits is one step only when every
fact of it that a rule of this section reads, to place it or to group it into a unit, is the same in both:** its `kind`, its
`forced`, its runtime state and its runtime. Else the project is refused with `input`, and the `look` names the step and both
values. *Why:* a common step has one set of facts, so one of the two would be lost, and with it perhaps the mark of a forced
version or its place with the removals. As in R4, a planner that gives both has not decided it. The code has these facts in one
list, and a test names each field of a step as compared or as read by no such rule. The others (`source`, `name`, `line`,
`commands`, `moves`, `installed_after`, `runtime.requires`, `clears`, `open`) are those of Option B. Specification 07, the first
planner that gives a second plan, says what holds for them. A step that stands in each option keeps the facts of each.

*Tried on 2026-12-28* (fixer of review pass 1, model: Opus): R3, R4, R6 and the second sentence of R12 in a copy of the
sketch. Of 100,000 random plans of one to six steps, every refused one had one of these limits. Without the new sentence
of R6, plans without any of them were refused too. The seven saved plans give the same units as before. The script is in
`<container>/_test-findings/audit-lane-reviews/planner-plan/fix-pass1/scripts/`.

*Tried again on 2026-12-28* (reviewer of pass 2, repeated by its fixer; both model: Opus), with "what a unit stands on" in the
same copy. 200,000 random seeds, half of them with an evaluated Option A, in which no step needs a forced version: only the
refusal of R4 is left. Without the rule 1,536 plans were refused as "two units", although each has a place. The seven saved
plans keep their units, byte for byte. The scripts are in `pass2/scripts-specs/` beside the folder above.

*Tried a third time on 2026-12-28,* on the built package (fixer of the pull request's review pass 1, model: Opus), against a
model of R5 to R8 that its reviewer wrote separately. The model got one correction: a forced version comes after the forced
versions that it needs, whatever the planner's order. 200,000 random plans of one to six steps, half with a given Option A, in
which forced versions may need forced versions. The code before the repair refused 34 plans that the model places; asking for
all needs in place of the direct ones left 3 of another set of 200,000. The function now decides the members of every unit
first and then derives each parent from all needs. On two seeds, and on two more sets of 200,000 in which no step needs a
forced version, it places and refuses the same plans as the model, with the same parents: no difference in 800,000, apart from
those that R4 refuses before. For another 200,000 plans the needs were written in two other ways, 123,277 times with a need
more that already follows: every result had the same bytes, but for the needs themselves. Before the repair 13,026 differed. A
search over every possible tree finds one for some of the refused plans, by putting `g` on a unit that R6 does not name for it.
The seven saved plans and the five hand records keep their bytes. The scripts are in
`<container>/_test-findings/audit-remediation-planner/slice-01/fix-2a/`.

**Why these rules.** They follow from one sentence of
[D-2 of the owner's decisions](../../agent/owner-decisions.md#the-order-of-the-three-ways-d-2): nothing stands on a
marked draft but work that needs it.
**Why `needs` and not a list of recommendations:** it is one relation for a refresh with its upgrade, for packages that
move together and for a Java parent with its property. *Rejected:* a place given by the planner. Every planner would
then hold these rules.

### D-4 — From Audit's data to steps

**Decision.** `audit/internal/plansteps` makes the input of a project from the stored rows (`dependencies.jsonl`), the
project's candidates (`remediation.json`) and a few typed facts that the caller gives (`Source` in
[section 8](#8-execution-sequence)). **The adapter looks nothing up by an ecosystem's name**
([D-5](#d-5--where-versions-state-a-line-is-set)). It uses saved files only, so a stored bundle and a fresh run give the
same steps. *Rejected:* the placement in memory (`digest.CopyState`). It is exact, but `audit
report` can only build it again, and it can then differ from the stored rows (`Mismatch` in `audit/cli/report.go`).

**Which source.** The rows when Audit computed the project's copies (`CopiesComputed`). Else the actions of
`candidates[].plan`. Else no ordered plan, with the reason of D-2. No ecosystem is named.

**`CopiesComputed` and `Affected` do not come from the digest's header.** *Code:* `Build` in `digest/build.go` returns at
the first project that it cannot balance, and `CopiesComputed` is set only after that. So the flag is false for that
project and for each one after it, and the smaller plan would be shown. The header's count is 0 for a project whose copies
were not computed and whose saved libraries carry no count of copies, although it has affected packages. This page defines
the two fields. [Specification 02](02-record-in-the-bundle.md#d-2--what-it-is-made-from) fills them, with
`digest.AffectedCopies`: copies where they were computed, else the packages of `findings.json` that have an advisory.

**From rows**

| Audit has | It becomes |
|---|---|
| A `dependency` row with class `remove-unused` | A `remove` step. Its one edit has `removes` |
| A `dependency` row with a target of its own | A `change` step. One edit for its declaration and one for each in `action.edits` |
| A member (`package` record) of the refresh or the parent set | A `refresh` step |
| A member of the override set | A `change` step that is `forced`. Each of its edits has `forces` |
| A `dependency` row of class `override`, `refresh-in-range`, `replace` or `none` | No step. Its copies are counted elsewhere or stay open |
| The `runtime` row | An entry of `runtimes` with `change: raise`, from `candidates[].runtime`, never a step |
| A plan action that has no row and no member | A move of the step that [carries it](#which-step-carries-an-action). An action that edits a manifest is never a move, also beside a removal: it fails the balance |
| The plan action `remove-override`, which never has a row | An edit with `removes` and `forces`, in the step that carries it: `file` and `value` are the manifest and the name that Audit saved for the project's own override, `before` is its text. Without such a step a `remove` step of its own ([below](#an-override-of-the-projects-own)) |

#### The action words

One table in the adapter (`words.go`) has every word that Audit writes into `plan.actions` and into `plan.remaining[].next_steps`.
**A word that it lacks gives `plan_not_placed` with `balance`, and `look` names the word:** nobody decided what it becomes. Next
steps are asked only where the rows are the source, because the other source does not read them. The words are data of the plan and
no ecosystem's name. A test compares the table with the two lists of the published schema
(`zazzles.audit.remediation/v1`).

| Word in `plan.actions` | It becomes |
|---|---|
| `range-refresh`, `direct-upgrade`, `parent-upgrade`, `bundle-owner-upgrade` | The upgrade that its recommendation **is about**: a step |
| `intermediate-refresh`, `child-refresh` | What comes with it: a step, or a move of one |
| `dependency-resolution` | The same. It has no release, so it is always a move whose `to` is open |
| `runtime-upgrade` | An entry of `runtimes`, no step |
| `remove-override` | An edit that removes an entry that forces |

| Word in `next_steps` | It becomes |
|---|---|
| `refresh` | A copy of a member of the refresh set |
| `override`, `owner-override` | A copy of a member of the override set |
| `manifest-edit`, `parent-upgrade`, `owner-upgrade` | Nothing by itself: the row of the declaration that it changes is the step |
| `replace`, `upgrade-blocked` | Nothing: it says why there is no release to go to, and the copy stays open |

What a property already decides is not in the table: whether an action edits a manifest, has a release or is about a declared copy.
`ancestor-upgrade` and `published-fix` are words of the first list of candidates only, which the adapter does not read.

#### What a recommendation is about

**A recommendation is about one declared dependency, and the action with one of the first four words moves that dependency's own
copy** (*code:* `planFor` in `facts/recommendation_plan.go`, `memberActions` in `facts/joint_trial.go`; a joint recommendation is
about each of its members). Everything else that the recommendation asks for comes with it, also when a manifest declares that too.
Both sources use this one definition (`about` in `words.go`):

- **A removal takes the place of the upgrade that is about its declaration, and of no other action.** When another package's
  recommendation moves the copy as well, that move is still stated. The declaration goes, and the copy stays where the other
  package asks for it.
- A move without a credit stands with the declaration that its recommendation is about.
- From plan actions, a refresh needs the steps that its recommendations are about.

From rows, a refresh needs more: **every declared row of the plan that holds an action of its recommendation.** The new release of
such a row can be the one that asks for the refresh, whoever the recommendation is about.

#### Which step carries an action

The first of these that exists:

1. Of the steps that hold an action of one of its recommendations, the one whose row Audit credits with the copy. So a move and
   its credit stand together. A row without a shared recommendation can have the credit too, because its upgrade takes the copy
   away; it does not make the move and does not state it.
2. The step that moves the declaration which a recommendation is about: one of the plan, else one of a next step.
3. The first step of a recommendation that no removal replaced.

Without one, the action is left out when a removal took the place of an action of **each** recommendation that asks for it: the
removed row was the step, and nothing applies the rest. Audit then credits no step of these recommendations with the copy. Every
other action that nobody carries fails the balance.

#### An override of the project's own

*Code:* the evaluator lists `remove-override` when the project's own override holds an affected copy at a release that an upgrade
would replace (`removalAction` in `facts/recommendation_plan.go`). The recommendation can be in the plan for its other copies. The
held copy usually stays among the remaining ones with `override_removal_requires_resolution`, and the step that carries the removal
is credited with it only when its upgrade takes the copy away. So that upgrade holds without the removal.

**A limit: another step can need the removal, and the record does not say so.** Audit also offers and credits an upgrade of a declared
package that the project's own override holds, although the override forbids it
([issue 900](https://github.com/zazzcode/zazzles/issues/900)). The record states that step as Audit saved it. It can stand below the
step that removes the override, when that one leaves its line, or in a plan without the removal. Its count then says
`judged_with_whole_plan` only where every step from a next step says it: when the plan has a step that leaves its line. The adapter adds
no need, because it would reach the rare part only. `TestStepOfAHeldPackageCanStandBelowTheRemoval` holds today's result.

- The edit stands in the step that carries the action. A `refresh` that gets it is a `change`, because it now changes a file that a
  person keeps.
- One override can hold several copies, and the plan then has an action for each. The value is removed once.
- Where a removal replaced the upgrade, no step may be left to carry it. It is then a `remove` step of its own that needs nothing. It
  clears 0 from rows, and its count is open from plan actions.
- **`forces` tells it from a declaration.** Both can be a value `x` of one manifest, and one step can change the declaration and
  remove the override.
- The edit's `file` is the one that Audit saved for the override. Audit saves `package.json` for each, also for one of pnpm that
  stands in `pnpm-workspace.yaml`, and it saves no path inside the file.
- What else moves is open, as for every step.

#### Details

- **A member is split by side.** One member can hold several installed versions. It is split where its versions would
  stand in different places: one leaves its line and another does not, they need different steps, or only one needs the
  runtime. Else it stays one step with an edit for each installed version. A split step gets the member's ID with `@` and
  its versions.
- **Credits of a split** come from `clears.refs`: the plan gives the location of each ID (`covered` with
  `covered_copies`, `remaining[].copy`), and the location gives the version. An ID that has no location in the member, or
  a list that was cut (`clears.more`), leaves the counts of the split open.
- **`needs` of a refresh.** Each location is looked up in `plan.actions` by package and location. The refresh needs a
  declared step when **every** recommendation that the action names has one. When they name different ones, it needs all
  of them; no sample has that. A refresh that comes from a next step needs nothing.
- **Every step from a next step** says `judged_with_whole_plan` when the plan has a step that leaves its line: a refresh, a
  forced version, and a declared row whose basis is `step` (*code:* `stepOwnAction` in `digest/place_remaining.go`).
  **That basis has a second origin:** a row of the plan has it when its target rests on a projected tree with an unmet peer
  (*code:* `dependencyRecord` in `digest/records.go`). So a row is one of the plan when a plan action gives its declaration's
  copy that target, whatever its basis. A step of the plan whose line is `not_stated` counts too, where versions state
  lines: R2 keeps it out of a derived Option A.
- **A declared copy that the plan moves and a next step moves higher.** *Code, and the output of `digest.Build`:* the digest saves
  one release for the copy, the highest, in one place. `contradicts` (`digest/place_remaining.go`) lets a next step stand beside
  the plan's action only when its release is higher. `reconcileOwnMoves` (`digest/place.go`) then takes the location out of the
  refresh or the parent set, and **the member goes when that was its only location;** its credits go to the row. When the set's
  release is as high as the row's or higher, the member keeps the copy and the row has no action of its own. So a row stands for
  every action of the plan on its declaration's copy:
  - The row of a next step holds the plan's action as the step itself. The lower release is not stated, because the record would
    then give one copy two releases.
  - No other step needs that row. A refresh that shares its recommendation holds with the plan alone.
  - What has no row or member and comes with that copy is a move of that row. The digest credits it there too, unless the member
    is still there for another location.
  - The step that the row replaces was in place when Audit judged the next steps. When it left its line, they say
    `judged_with_whole_plan`.
- **A list that was cut.** The digest cuts `action.edits`, `package.moves` and `ecosystem_detail.locations` at 20, and
  again when a record is too large (*code:* `digest/caps.go`). The adapter reads the missing locations from `plan.actions`
  and `plan.remaining`. What is still missing is open with `list_cut`, and a refresh whose locations are not all known
  needs every declared step that the known ones name. No saved bundle has one of these three cuts.
- **`needs` of packages that move together** (`action.with`): each needs the others.
- **An edit.** `file` is the manifest of the declaration, `before` its declared text, `target` the release. `after` stays
  empty: `npm install x@1.2.3` writes a range that npm chooses. `removes` is true for a removal row and for an override that goes,
  and false in every other edit; one that removes has no `target`, and nothing is open about its text.
  `forces` is true for a forced version and for an override that goes, and false in every other edit. For a refresh, `file` is
  the lockfile and `before` the installed version. For a forced version, `file` is the manifest only when Audit printed the
  command; else it is open. Each edit of it has `forces`, also where the file is open. Its `before` is always open with
  `value_not_read`, because nobody read what stands there; the installed version is in `moves[].from`.

**From plan actions.** Each package action is a step, `change` when `manifest_edit` is true, else `refresh`. The action
`runtime-upgrade` is no step: it gives an entry of `runtimes`, as the runtime row does. `remove-override` is an edit, as from rows.
`needs` is found by what the recommendations [are about](#what-a-recommendation-is-about). No action has a credit, so each count is
open. The plan's own count is `plan.covered`, `evaluated`, in packages. `Affected` equals covered and remaining together in the three such plans that were looked at (DVWA,
vuln-symfony, `python-eol-plan`). A plan action never forces a version here: the override rows
come from next steps, which this source does not read.

**`line`**

| Step | `line` |
|---|---|
| The ecosystem's versions state no line | `not_stated`; `no_value` for a removal and for a child |
| A declared dependency's own step, also when its range admits the target and no manifest changes | By `facts.LeavesLine`: `leaves` for `major`, and for `minor` while the current major number is 0. An unknown size is `not_stated`. Else `inside` |
| A forced version | The same, with its installed version |
| A child that its parent's range moves | `no_value`. Its own move says whether it crosses a line, and the reader shows that as a warning |

The size is the saved `change_size`; for a member with several versions, `Versions.Change` of the `Source` for each pair,
which is how the row's own size was made. Without a version scheme the size is unknown.

**`runtime`**

| Saved | State |
|---|---|
| The plan has no runtime action | `met`: everything was judged on the current runtime |
| A declared row: `met_by_current` | `met` |
| A declared row: `needs_recommended`, and the current runtime is known | `needed` |
| The same, and the current runtime is not known | `not_verified`, `runtime_not_stated` |
| A declared row: `exceeds_recommended` or `unknown` | `not_verified`, `runtime_above_target` or `runtime_requirement_unknown` |
| A plan action without `prerequisite` | `met` |
| With `prerequisite` and no reason | `needed` |
| With `prerequisite_reason` | `not_verified`: `current_runtime_unknown` is `runtime_not_stated`, `release_requirement_unknown` is `runtime_requirement_unknown` |
| A next step that is a refresh or a forced version | `not_verified`, `runtime_requirement_not_saved` |

"Known" means that the saved baseline has a `current` and that its basis is not `unbound`. A declared row is asked before
its action, because the row also compares every line of the schedule.

**A forced version** is a member of the override set. *Code:* `clearingSteps` offers an override when the range of at
least one library does not accept the target **or could not be read**: `checkSelector` in `facts/candidate_routes.go` then
answers `unknown`, and `excluding` keeps the library in both cases. So the adapter asks again. The saved step has the
ranges in `selectors`. **Two forms are read, by Audit's own function** (`registryConstraint` in `facts/candidates.go`,
exported as `facts.SelectorRange`): a plain range, and the alias `npm:name@range`, as the range behind the last `@`, when
`name` is a name that Audit accepts. **What the range is about must be the moved package,** as `checkSelector` asks: the name of
the alias, else the name of the saved edge. Every other text, such as `jsr:`,
`workspace:`, `patch:`, `github:` or an address, is a range that nobody read:

| The saved ranges, read with the matcher of the `Source` | `forced` |
|---|---|
| At least one excludes the target | `yes` |
| None is known to exclude it | `not_known`, with `range_not_read` |

*Checked in the saved outputs of step 0:* all 108 saved override steps, in seven projects, have a range that excludes the
target. So `not_known` is on no real sample, and hand-made rows show it. `placePlan` can also put a plan action into the
set, judged by today's ranges; it is asked in the same way and says `range_judged_before_plan`.

**How a `not_known` one is treated.** [D-1 of the owner's decisions](../../agent/owner-decisions.md#what-a-library-accepts)
decides by the library's range and does not say what holds when nobody could read it. The careful side is taken: a marked
unit of its own ([decision U](implementation-plan.md#decisions-for-the-owner)).

**Balance.** Every row with an action, every member and every plan action is used once, but for what a removal replaces. The
credits of a set's steps add up to the set's, and all of them to the sum of the rows. Else the adapter gives the project `plan_not_placed` with
`balance`, and names the row.

### D-5 — Where "versions state a line" is set

**Decision.** `model.Ecosystem` gets one field, `VersionLine`, true for npm, pnpm, Yarn and PHP. **The caller reads the
table once and gives the adapter facts, not a name to look up:**

| Field of `Source` | Fact | Where the caller gets it |
|---|---|---|
| `VersionsStateLines` | Whether versions state a line | `model.EcosystemOf(...).VersionLine` |
| `Versions` | The scheme that measures a change; `nil` when Audit has none | `model.VersionsOf(...)` |
| `Ranges` | The matcher that reads a library's range; `nil` when there is none | `versionPolicy(...).Match` in `audit/cli/recommendation_inputs.go`, with which the evaluation judged the same ranges |

`digest/classes.go`, which asks for `python` by name today to say `versioning_not_semantic`, reads the field.

**Why there.** It is a fact about an ecosystem's versions, beside `Versions` in the
[one table of ecosystems](../../../../audit/internal/model/ecosystems.go), and it gets one owner. Text cannot supply it:
`2.0.0` looks the same in npm and in Python. *Rejected:* a field of `VersionScheme`. Python's row shares that value with
npm's. *Rejected:* the opposite, `NoVersionLine`, true for Python. In that table an empty cell means "Audit cannot do
that", so Maven, Gradle and an unknown name would claim lines although nobody decided it. With `VersionLine` they get one
stack, which is the careful answer.

**The output of `classes.go` stays.** An ecosystem with an empty cell now says `versioning_not_semantic` there. Only rows
reach that branch, and Maven and Gradle have none. *Tried:* with the field and the one changed line in a scratch copy of
`d8f699359`, all tests of `./audit/...` pass.

**Justification that [design principle
2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language) and [spec
hygiene](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles) ask for.** Neither
new package has a conditional on an ecosystem, or a lookup by its name. The one lookup by name is at the caller, in one
function (`planFacts` in `audit/cli/plan_output.go`, slice 02; in 01 one helper of the tests). It chooses data and no
behavior. The rules that the data changes are R2 (without lines there is no Option A), the table "`line`" (`Versions`)
and `forced` (`Ranges`), which R8 reads. `versionPolicy` is the existing choice of a matcher by ecosystem; it is used as
it is. `facts.SelectorRange` reads the alias from the text of the range, for every source alike, and the literal stays in
its one place in Audit. A range or a version that cannot be read is open, in every ecosystem. For equal facts the result is equal,
whatever the name; criterion 2 tests it for the adapter too. The branch in `classes.go` loses its name and keeps its
result.

### D-6 — What makes a new version

**Decision.** `algorithm` goes up whenever the same saved evidence gives other bytes, also for a new optional field.
The schema stays `v1` for a new optional field and for a new word in a closed set. A new schema version is needed when a
field is removed, renamed or becomes required, or when a field or a word changes its meaning.
**Why.** `validate` builds the record again and compares the bytes. Without a new number, nobody could tell a rule that
changed from a record that is wrong. The sentence is only as good as its guard: from 02 on,
`TestPlanBytesChangeOnlyWithAlgorithm` compares the bytes with saved ones
([02, D-4](02-record-in-the-bundle.md#what-guards-the-number)). The table of [states](implementation-plan.md#data-change-trace) treats the two differently: another
algorithm is valid with a notice, another schema is not read. Until 02 publishes the schema, 01's draft can change freely.

### Where the code and the measurement differ from the plan

The plan took over every row on 2026-12-28. The column "The plan says" is its first text; the table keeps the reasons.

| # | The plan says | Found | This page |
|---:|---|---|---|
| 1 | A set is split into its members | *Trial:* one member can hold two sides. In NodeGoat `form-data`, `lodash`, `minimist` and `qs` have an installed version inside the line and one outside. Step 0 counted a member by its largest change, so its table says 9 and 42 forced copies there; split by side it is 18 and 33 | Split by side (D-4) |
| 2 | A refresh goes with the declared step that shares its recommendation | *Code:* a row and a member save only the **first** recommendation (`packageRecord`). *Trial:* one refresh of juice-shop has two recommendations, and only one has a declared step | Read the plan action, and ask for every recommendation (D-4) |
| 3 | The canonical order of the rows is a fair order inside a part | Audit puts the refresh set first. In juice-shop's `frontend` the refresh of `ws` belongs to `ethers`. The [guide](../../../../docs/audit/reference/rules/planning.md#copies-that-come-back) says that a refresh before its upgrade does nothing | R10 |
| 4 | A runtime stands below the lowest step that is **known** to need it | *Code:* no requirement is saved for a next step that is a refresh or an override. *Trial:* 67 of 74 steps in capital's `frontend` and 13 of 35 in juice-shop's `.` are not verified; one step in all shipped samples is known to need a raise (`sanitize-html`) | `not_verified` with its reason. Saving the requirement is a change of Audit for a later slice |
| 5 | PHP: one stack, "a runtime at its end" | The one step that waits has `release_requirement_unknown`, so it is not known to need the raise | The raise stands beside (R7) |
| 6 | A unit is marked for a runtime or a forced version | [D-1 of the owner's decisions](../../agent/owner-decisions.md#the-entries-d-1) also makes a migration a marked draft | A third mark, `migration` (R9). The record names the fact; whether it asks for a word is decided there |
| 7 | A refresh writes no declared value, so it is common or goes with a declared step | A declared dependency can move across a line without an edit, when its range is open (`>=1`). The project's own code uses it | It follows its version (D-4). No sample in an ecosystem with lines has it |
| 8 | The record gives the total of the whole plan | For rows that total is a sum of credits: Audit judged the plan together and each next step alone | The basis says so |
| 9 | About 15 counted files | 19 in the sketch | The slice table |

### If the owner decides otherwise

The full list, with the recommendations, is [in the plan](implementation-plan.md#decisions-for-the-owner).

| Decision of the plan | What changes in 01 |
|---|---|
| A, Option B is today's plan | Nothing. The function takes any plan as B |
| B, Option A in two steps | R2 loses `derived`. Until 07 every plan has all its steps common, and no stopping point |
| C, the rows are the plan | `rows.go` is left out. In capital the plan then covers 24 copies and not 90 |
| D, what leaves a line | The table "`line`" of D-4. A strict reading of a child gives it a `line` of its own, and it takes its parent along |
| E, what makes a fork | R4 |
| P, a failure costs one project | `Build` and the adapter return an error, and no record is written for the repository |
| U, a range that nobody could read | `not_known` makes an ordinary step in place of a marked one: R4, R8, R9 |
| X, when there is a second option | The last sentences of R3 and R4 |
| F, forced versions do not make a fork | R4 counts them too |
| G, the record is not named in `run.json`; H, `summary.md` | Nothing; they belong to 02 and 05 |
| I, a runtime that is not stated is no reason for a raise below | R6 takes `not_verified` with `runtime_not_stated` as waiting. In capital most of the plan then stands on the raise |
| R, the build in the record | `identity.build` leaves D-1. No rule changes |
| Q1, a runtime at its end through its publisher | Record M2, and R7 for it |

### The five questions

1. **Which pattern?** Steps that depend on each other, where some are safe to take and some need a person's word.
2. **Which rule, and which three cases?** Two facts give the place: which plans hold the step, and what it needs. Cases:
   a pnpm project with a migration on top (`vuln-nextjs`), a PHP project with one stack (`vuln-symfony`), a fork written
   by hand with another file and other names (F1).
3. **Every language, and which package owns it?** Yes; `internal/remediationplan`. No form needs language-specific
   reading. One fact is new in the table of ecosystems (D-5).
4. **The simplest version?** Only `line`, without `needs`. Lost: the refresh of `ws` would stand below `ethers`, which
   alone lets it move.
5. **How does it fail?** One project says `plan_not_placed`, with the failed check and the step or row. The others keep
   their plans. 02 says how a run shows it.

## 5. Agent implementation rules

- Work in the worktree `audit-remediation-planner`, on `planner-01-record-order`. Push that branch only; never merge.
- **May be adapted:** helper names, files inside the two packages, how a test is laid out. **May not:** the invariants,
  the names and meanings of D-1 and D-2, rules R1 to R14, the scope, the meaning of a test.
- The lead writes the function and the adapter in this order and reviews every line. A second agent (Sonnet) may write
  the hand records and the fixtures; they are other files. Every agent has an explicit model, shown in the run log.
- One coherent green commit, or more at green points. Count with `tools/prsize` before the draft is opened.

**Halt, and tell the owner, when:**

1. A decision that [blocks 01](implementation-plan.md#answer-before) has no answer, or the [fresh
   evidence](#fresh-evidence) for PHP or for both Yarn samples cannot be made.
2. A rule needs an ecosystem's name, or a row of the requirements needs a field that D-1 does not have.
3. A saved sample gives `plan_not_placed`. Do not add a case for the sample.
4. A third kind of link beside `needs` seems necessary.
5. An existing test or saved output changes, or a file outside section 3 is needed.
6. The same test fails three times without a clear next step, or a standard matches that section 1 does not name.

## 6. Acceptance criteria

Tests of `internal/remediationplan` are marked *shared*, those of `audit/internal/plansteps` *adapter*.

**The rows of the requirements page**

| # | Row | Criterion | Test |
|---:|---:|---|---|
| 1 | — | Each of the five records, taken apart into its steps and given to `Build`, comes back byte for byte | `TestRecordsWrittenByHand` (shared) |
| 2 | — | With every typed fact held constant, another ecosystem label changes that label and no other byte, also a name that is in no table. **Control:** the same rows with `VersionsStateLines` switched give one stack | `TestSwappingTheEcosystemLabelChangesNoResult` (shared and adapter) |
| 3 | 1 | F1 and F2: both options write another text into the same value. The two steps have one ID and two places, both option units stand on the same parent, the shape is `fork`, and `written_by_both` names the value. With an open `after` and two targets it is named too; with equal targets it is not, and neither is a value that one option removes, nor one that one option declares and the other forces. The entry of each has `forces: false` | `TestTwoPlansWriteOneValue`, `TestRemovedValueIsNotWrittenByBoth`, `TestWrittenByBothListsEachValueOnce` (shared) |
| 4 | 2 | F1: a step adds a value that is not there; a step has two edits and no command. A step whose edits come in another order in the second plan is still common. **Two steps that share one edit and differ in the other are not common:** each stands in its option, whole | `TestCommonNeedsEveryEdit` (shared) |
| 5 | 3 | F2: one step names one value and lists six packages that it moves; for another the list is empty and says `package_manager_decides`. A list that is empty without that entry is refused. A declared step of `vuln-nextjs` lists its own package and `sharp`, and says that others are not known | `TestStepSaysWhatItMoves` (shared and adapter) |
| 6 | 4 | F2: every step has `package_digest`, and no lockfile is named in the record. A step from rows has `lockfile`, its path and an open digest | `TestWhatIsInstalledAfter` (shared and adapter) |
| 7 | 5 | F1: a raise stands on Option B's trunk, below the step that needs it, and no other unit stands on it. M2: a unit changes the publisher, keeps the line, has both statuses, and nothing stands on it | `TestRuntimeStandsBelowWhatNeedsIt`, `TestUnneededRuntimeStandsBeside` (shared) |
| 8 | 6 | F1: one step has `needed` with the text that was read; another has `not_verified` with a reason and stands on no raise | `TestRuntimeNeedIsReadOrOpen` (shared) |
| 9 | 7 | M1: two projects, one in `affected_copies` and one in `packages`; every count names its unit. Two units inside one project are refused | `TestEveryCountNamesItsUnit` (shared) |
| 10 | 8 | N: no steps, no units, shape `none`, one reason with a place to look. Steps beside a reason are refused | `TestNoOrderedPlanSaysWhy` (shared) |

**The rules and the adapter**

| # | Criterion | Test |
|---:|---|---|
| 11 | R1 to R14 hold, each with its own test, with made-up names | The tests named in D-3 (shared) |
| 12 | Building twice, and with the projects given in another order, gives equal bytes, and `Build` leaves the caller's input as it was | `TestEqualInputGivesEqualBytes` (shared); the input also for every record that a test makes |
| 13 | A member with one version inside the line and one outside gives two steps, with the credits of each and no command. With an ID that has no location, both counts are open. A member with two versions on one side gives one step with two edits. With `locations_more`, the missing ones are read from the plan; one that stands nowhere gives `list_cut` | `TestMemberIsSplitBySide`, `TestCutListsAreSaid` (adapter) |
| 14 | A refresh with two recommendations, one without a declared step, needs nothing. With one that has a declared step, it needs that step and follows it into its place. A next step needs nothing and says `judged_with_whole_plan` only when the plan has a step that leaves its line, or whose line is `not_stated` where versions state lines. So do a forced version and a declared row that comes from a next step; a row of the plan with basis `step` does not, and counts as a step of the plan. With rows of `digest.Build`: a row of a next step holds the plan's lower action on its copy, nothing needs it, and it carries what comes with that copy. A row is found by its manifest and name, also where two manifests declare one name | `TestRefreshNeedsItsUpgrade`, `TestRowOfThePlanWithTheBasisOfAStep`, `TestRowOfANextStepStandsForWhatThePlanDoesToItsCopy`, `TestRowOfANextStepCarriesWhatComesWithItsCopy`, `TestRowIsFoundByItsManifestAndName` (adapter) |
| 15 | Every line of the two tables "`line`" and "`runtime`" in D-4 | `TestLineOfAStep`, `TestRuntimeOfAStep` (adapter) |
| 16 | Every reason for no plan in D-2, in its order. A project with `digest_unbalanced` and a saved plan gives the reason and not the plan. A clean project in a run without the option says `nothing_affected` | `TestNoPlanReasons` (adapter) |
| 17 | A row whose credit is raised by one, and a plan action that no step holds, each give `plan_not_placed` with `balance`, and `look` names it, also when a removal shares its recommendation. A word that no table has does the same and is named. **From Audit's own evaluator:** random projects run through the evaluator, the digest, the adapter and `Build`, with overrides, removals, two manifests, second copies and a raise. Every action, row and member is accounted for from the saved data alone, no project says `plan_not_placed`, and a move stands at the step that is credited with its copy. An override that holds a copy is removed by one edit that also `forces`; a removal leaves the move of another recommendation in its place | `TestNothingIsLost`, `TestEveryActionWordHasAnOutcome`, `TestNothingIsLostFromTheEvaluatorToTheRecord`, `TestOverrideIsRemovedByAnEdit`, `TestOverrideOfADeclaredPackageIsRemoved`, `TestStepOfAHeldPackageCanStandBelowTheRemoval`, `TestOverrideIsRemovedOnce`, `TestRemovalTakesTheUpgradeOfItsOwnDeclaration` (adapter) |
| 18 | Each [sample](#fixtures-from-saved-bundles) gives its saved steps and units, and the facts listed there | `TestSamplePlans` (adapter) |
| 19 | `go list -deps ./audit/cmd/audit ./agent/cmd/remediate ./scan/cmd/scan` names neither new package. `go test ./... -count=1` passes, and `git diff --name-status` against the base shows no existing file under `testdata/` and one existing `_test.go`, `audit/cli/safety_test.go`, with the one line that the owner approved | Commands in the pull request |
| 20 | Every hand record and every record of a sample is valid against the draft schema, and the schema has exactly the fields of the Go types. Format, vet, `docguard` and `mdlint` are clean | `TestRecordFitsTheDraftSchema` (adapter); commands |

**Added in review pass 1**

| # | Criterion | Test |
|---:|---|---|
| 21 | Two projects, one of which cannot be placed: that one has no steps and `plan_not_placed`, with the check and the step; the other's part is equal, byte for byte, to the one that it has alone. One case for each word of `about`. The same project twice is an error and no record | `TestOneProjectCostsNoOther` (shared) |
| 22 | A common step waits; `a` leaves its line; `r1` needs `a` and waits; `r2` needs `a` and does not. `a`, `r1` and `r2` stand in one unit on the raise. A unit list with `r2` beside it is refused with `needs`. **What a unit stands on:** a common step `c` waits, and `p`, which differs in the two options, needs `c`: each option's waiting unit stands on the common waiting unit. A forced version needs the waiting `c` and a waiting step `a` of Option B: `a` stands on the common waiting unit, and the forced version on `a`'s | `TestRuntimeStandsBelowWhatNeedsIt`, `TestNeedsAreBelow` (shared) |
| 23 | The [table of shapes and places](#the-shape-and-the-places-agree) holds for each hand record, each sample and three more cases: only a forced version leaves its line; an Option A that holds all of B and one step more; an Option A with a forced version of its own | `TestShapeAgreesWithPlaces` (shared) |
| 24 | An override whose saved ranges cannot be read is `not_known` with `range_not_read`, has a marked unit of its own and does not count for the shape. With one range more that excludes the target it is `yes`. Of texts with a prefix only the alias of the same package is read, and a plain range only when its edge names the package | `TestForcedIsReadOrOpen` (adapter), `TestForcedVersionsStandApart` (shared) |

## 7. Test strategy

**Mutation checks.** Each rule is switched off once, alone, and the named test must fail for that reason. The pull request
lists them. *Trial:* the ten marked with * were done on the sketch, and each made its test fail.

| Switched off | Must fail |
|---|---|
| The minor number below 1.0, in `LeavesLine` | `TestLineOfAStep` |
| `not_stated` counts as leaving* · a step that needs a leaving one also leaves* | `TestOptionAIsReadOff` |
| Every edit is compared, not only the first* · a common step needs common steps* | `TestCommonNeedsEveryEdit` |
| Forced versions do not count for the shape* | `TestShapeIgnoresForcedVersions` |
| The runtime stands on the part that needs it* · an unneeded one stands beside* | `TestRuntimeStandsBelowWhatNeedsIt`, `TestUnneededRuntimeStandsBeside` |
| A forced version has a unit of its own* · marks are inherited | `TestForcedVersionsStandApart`, `TestMarksAreInherited` |
| A step follows what it needs* | `TestStepFollowsWhatItNeeds` |
| The balance* | `TestUnbalancedPlanIsRefused` |
| A step goes with what was taken along · a unit asks what the forced versions above it need · what a step needs is below it | `TestRuntimeStandsBelowWhatNeedsIt`, `TestNeedsAreBelow` |
| Every step is common when Option B has no ordinary step of its own | `TestShapeAgreesWithPlaces` |
| One project's refusal stays with that project | `TestOneProjectCostsNoOther` |
| `not_known` is treated as forced · an unread range is not taken for one that excludes | `TestForcedVersionsStandApart`, `TestForcedIsReadOrOpen` |
| Only the alias of the same package is read · the `before` of a forced version is open | `TestForcedIsReadOrOpen` |
| A row of the plan with basis `step` counts as one of the plan | `TestRowOfThePlanWithTheBasisOfAStep` |
| A row of a next step holds the plan's action on its copy · nothing needs that row · the release that it replaces counts as leaving | `TestRowOfANextStepStandsForWhatThePlanDoesToItsCopy` |
| A row of a next step carries what comes with its copy, after a row of the plan and before a refresh | `TestRowOfANextStepCarriesWhatComesWithItsCopy` |
| A row is found by its manifest, not by its name alone | `TestRowIsFoundByItsManifestAndName` |
| A plain range is about the package that its edge names | `TestForcedIsReadOrOpen` |
| Each check of an edit or a move reads every one of the list, not only the first or the last · what a removing edit has and which steps are removals | `TestBuildRefusesInput`, `TestMissingValueNeedsAnEntry` |
| Each check of R1 asks every step, every need and every open entry, wherever it stands | `TestBuildRefusesInput` |
| `parts`, `ends` and `written_by_both`, each clause of R11, R13 and R14 | `TestCountsWorkedOutTwice` |
| An open text or release is not known to differ · a declaration and a forced entry are two values · two known texts of today are two values · every field of an edit is compared | `TestTwoPlansWriteOneValue`, `TestWrittenByBothListsEachValueOnce`, `TestEveryFactOfACommonStepIsComparedOrPlacesNothing` |
| `kind`, `forced`, the runtime state and the runtime of a common step are compared | `TestCommonStepHasTheSameFactsInBothPlans`, `TestEveryFactOfACommonStepIsComparedOrPlacesNothing` |
| A forced version that waits only through a need stands above the raise | `TestRuntimeStandsBelowWhatNeedsIt` |
| A place with a forced version only has a part · `change: build` keeps the line · an empty list is `[]` | `TestPartsSayHowTheyWereCounted`, `TestBuildRefusesFactsOfAProject`, `TestEqualInputGivesEqualBytes` |
| A step waits when one of its releases does · every manifest edit of a plan action is an edit · a next step for a declared dependency's own copy has a line | `TestRuntimeOfAStep`, `TestLineOfAStep` |
| An edit beside a removal is not dropped · another recommendation carries the move | `TestNothingIsLost` |
| `remove-override` is an edit that removes the name that Audit saved, once, of the step that carries it, else a step of its own · a refresh that gets it is a change | `TestOverrideIsRemovedByAnEdit`, `TestOverrideOfADeclaredPackageIsRemoved`, `TestOverrideIsRemovedOnce` |
| Each word of the table · a word that is not in it | `TestEveryActionWordHasAnOutcome` |
| A removal replaces only what is about its declaration · what nothing applies is left out | `TestRemovalTakesTheUpgradeOfItsOwnDeclaration` |
| Each rule of "Which step carries an action" | `TestNothingIsLostFromTheEvaluatorToTheRecord`, `TestActionWithoutATargetIsAMove`, `TestRowSpeaksForTheRecommendationAboutItsDeclaration`, `TestRowOfANextStepCarriesWhatComesWithItsCopy` |
| A move of the step that shares its recommendation, without rows · a raise without a baseline · where a step without rows looks | `TestActionWithoutATargetIsAMove`, `TestRuntimeOfAStep`, `TestLineOfAStep` |
| The split by side · every recommendation is asked · the credits of a set | `TestMemberIsSplitBySide`, `TestRefreshNeedsItsUpgrade`, `TestNothingIsLost` |

### The records written by hand

Each is one JSON file of the **record**, in `internal/remediationplan/testdata/records/`, so that 03 and 06 can use it. The
test takes it apart (places, units, shape and parts removed) and builds it again. A person writes places and units
before the function runs; the files are never written by it. No file names a build tool, a package manager or a package of
verademo, and `ecosystem` is `made-up`.

| Record | Content | Shape and units |
|---|---|---|
| **F1** | A service in `billing/`, counted in packages. Common: a value `pdf.version` that is **not there** in `versions.toml`; a step with **two edits**, a base version in `project.cfg` and a value beside it. Both options write `platform.version`: 3.4.1 to 3.4.9 in A, to 4.1.0 in B. B's needs line 17 of a runtime that is on 11, read as "17". B has a second step whose need is not verified | `fork`: tests, common, A; B (the second step), raise, B's platform |
| **F2** | A catalog file with one value, no common step. A writes 2.3.0 to 2.3.8 and moves six listed packages. B writes 3.0.0, and what it moves is not known. After each step a package digest, no lockfile | `fork`, both options on the tests |
| **M1** | Two projects. `web/` in affected copies: a removal, two common steps, a leaving step, a refresh that needs it and stands **before** it in the planner's order, a forced version on each side. `jobs/` in packages, versions without lines, two steps | `migration_on_top` and `one_stack` |
| **M2** | One leaving step and no other. The runtime's line is supported, its publisher has ended it: `change: build`, same line, another publisher | `migration_alone`; the runtime unit beside |
| **N** | A project with `evidence_incomplete` | `none` |

### Fixtures from saved bundles

A fixture is small: for one project its rows, its candidates cut down to `plan`, `runtime`, `groups` and `reasons`, its
`Source` facts (for a project without computed copies, `Affected` is counted from `findings.json`), and the expected
steps and units. `AUDIT_PLAN_BUNDLES="$DIR" go test ./audit/internal/plansteps -run
TestSamplePlans -update` cuts them from a folder of bundles. Without the variable the test reads the saved ones and is
never skipped. The first expected files are read by a person against the facts below, which the test also states in
words.

| Fixture | Project | Must show |
|---|---|---|
| `juice-shop` | `.` and `frontend`, npm | Two plans, each `migration_on_top`. `sanitize-html` alone stands on the raise. `ws` follows `ethers` into Option B. `frontend`'s raise stands beside |
| `vuln-nextjs` | `.`, pnpm | `next` is common in one manifest and in Option B in the other. `postcss` and `minimatch` are forced on different sides. `sharp` is a move that crosses a line. No command |
| `capital` | `frontend`, Yarn 1; `.`, Python | A raise beside, with most steps not verified. `pins_without_order` |
| `vuln-symfony` | `.`, PHP | Source `plan_actions`, `one_stack`, counts of steps open, the count of the part known, the raise beside |
| `vuln-yarn-berry`, `vuln-yarn-classic` | `.`, Yarn 4 and Yarn 1 | A removal of its own. `cookie` crosses a line as a move of `cookie-parser`, which is common. In the first, one step with two manifests |
| `python-eol-plan` | From `audit/testdata/agent-intake/`, made up | `not_stated`, `one_stack`; two steps stand on the raise and one below it |

Real plans have no fork, no parent set and no split member with two sides. Hand-made rows in `rows_test.go` show the
last two. **No real ordered Python plan is known.**

### Fresh evidence

The full bundles on this machine are from evaluator 13; today's is 14. A record made from them would miss
`plan.unconfirmed` ([Q8](../../../evaluation/audit-remediation-planner-step-0.md#q8-are-the-samples-older-than-the-code)).

| Bundles | What 01 needs | Network |
|---|---|---|
| juice-shop, vuln-nextjs, capital | A replay with today's build: `audit ingest --raw … --reevaluate`. It works today | No |
| vuln-symfony, vuln-yarn-berry, vuln-yarn-classic | **A new run each**, because today's build refuses to replay the saved ones: `audit run --target … --out … --no-input --remediation-facts`, on the pinned revision of the sample | Yes; no model, nothing paid |

- **Who and when:** the build session, before phase 3. The bundles go to `<container>/_test-findings/`, and only the
  cut fixtures are committed. The run log names the commit of the build and of each sample.
- **A new run can give another plan** than step 0 saw. The facts in the table above are then checked first. When a fact
  is gone, say so in the pull request and find it in the other Yarn sample or in hand-made rows.
- **When a bundle is missing:** one of the two Yarn samples is enough, and the pull request names the one that is
  missing. Without PHP there is no real plan from the source `plan_actions`, and without both Yarn samples no child across
  a line under a common parent: halt condition 1. The outputs of step 0 for these three are **no** substitute. They were
  made with a check switched off.
- **On the cause.** No file was damaged; a reader was repaired
  ([traced](../../../evaluation/audit-remediation-planner-step-0.md#the-three-refused-bundles)). So a new run is enough
  for the fixtures. Old bundles of a user are not part of 01.

**Left out on purpose.** No test of commands or of how Audit finds a step; the digest's own tests hold that. No timing:
the largest sample has 74 steps.

### The trial

A sketch of the shared package (about 800 lines of Go with its first tests) and a script with the adapter's rules, in
`<container>/_test-findings/audit-remediation-planner/spec-01/`. It ran on step 0's saved outputs of seven bundles and on
three bundles of `audit/testdata/agent-intake/`. The sums of ordinary and forced credits equal step 0's table in every
project, but for the split in NodeGoat. **It is a probe.** Its checks (R1) are incomplete, it writes no open entries, and
nobody reviewed it. The build does not start from it.

## 8. Execution sequence

**First failing test:** `TestCommonNeedsEveryEdit`, with two steps that share one edit.

1. **Types and records.** Why: the record is the contract, so it exists before the code that fills it. Write
   `record.go`, the draft schema and the five records, places and units by hand. Run: the schema test.
2. **The function.** Why: every later part needs its answers. `check.go`, `place.go`, `units.go`, `build.go`, one rule at
   a time with its test. Run: `go test ./internal/remediationplan -count=1`.
3. **Fresh evidence** and the cut fixtures.
4. **The adapter.** Why: the rules are only proven on real steps. The table field and `LeavesLine` first, then
   `actions.go`, then `rows.go`. Run: `go test ./audit/... -count=1`.
5. **Mutation checks,** the package map, the indexes, the full test run, the count.

```go
// internal/remediationplan
// Build returns an error only for an input that is wrong for the whole record. A project that a rule refuses has no plan.
func Build(in Input) (Record, error)

type Input struct {
	Identity Identity
	Projects []ProjectInput
}
type ProjectInput struct {
	Dir, Ecosystem, Source string
	VersionsStateLines     bool
	NoPlan                 *Open
	Affected               Count
	Runtimes               []Runtime
	Plan                   PlanInput  // Option B, or the only plan
	OptionA                *PlanInput // nil: read off Plan
	Open                   []Open
}
type PlanInput struct {
	Steps   []Step // in the planner's order; Place is empty
	Cleared Count
}

// audit/internal/plansteps
type Source struct {
	Dir, Ecosystem, Manifest, Lockfile string
	Audited, CopiesComputed            bool
	Affected                           int
	Limit                              string // why no rows were written
	Records                            []digest.Record
	Candidates                         *facts.ProjectCandidates

	// Typed facts of the ecosystem. The caller reads them; nothing here is looked up by Ecosystem.
	VersionsStateLines bool
	Versions           *model.VersionScheme
	Ranges             model.RangeMatcher
}

// Project gives the steps, or the reason why there are none, also when its own balance fails.
func Project(s Source) remediationplan.ProjectInput
```

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every decision that [blocks 01](implementation-plan.md#answer-before) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 24 hold, each with its evidence in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] `go test ./... -count=1`, `go vet ./...`, `gofmt -l audit agent scan cmd tools internal` and `go test -race` for
      the two packages are clean.
- [ ] The diff has the files of section 3 only. The count of `tools/prsize` stands in the pull request beside 19.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] Both indexes name the state. The pull request is a draft and links this page.

## 10. Open questions

The [list in the plan](implementation-plan.md#decisions-for-the-owner) has every decision for the owner once, and its
column "Blocks" says [what must be answered before 01](implementation-plan.md#answer-before). OQ-2 is its row J and OQ-3
its row K. Its rows P (a failure costs one project), U (a range that nobody could read) and X (when there is a second
option) are the lead's answers to review pass 1. They are built in here.

**OQ-1, answered: every row of the plan's list whose column "Blocks" names 01.** The owner confirmed them all on 2026-12-28
("confirm all the decisions for slice 01"): A to F, I, M (1), P, R, U, X and Q1, each as recommended. The
[table above](#if-the-owner-decides-otherwise) says what another answer would have changed here.

**OQ-2, for the owner: how many marked drafts for forced versions?** The contract says "a marked draft of its own" for a
forced version, and a merge is the owner's word for that draft alone. So R8 makes one unit for each. *Trial:* that is 2 in
vuln-nextjs, 11 and 4 in juice-shop, 20 in capital's `frontend` and 36 in NodeGoat. There are two ways: the Agent opens one
draft for each, or one draft for the forced versions of a part. *Recommendation* (the lead's): keep one unit for each in the
record, because it is the data; units can be put together later, and a joined one cannot be taken apart. Which way the Agent
goes is decided with slice 04, which builds its side. The second way needs `owner-decisions.md`, D-1, changed with the
owner's approval. R8 and its test stay in both.

**OQ-3, for the owner: a forced version that crosses a line stands on Option B's trunk,** as part of that option. This is
the usual case; R6 decides. It then cannot be merged without the migration, even when it does not need it; whether it does
is not saved. *Recommendation:*
keep it until 07 judges the parts. The other way is a place on the common trunk, with the same mark. When Option B has no
ordinary step, there is no such trunk, and the forced version stands on the common one (R3). When all ordinary steps of
Option B wait for the runtime, the forced version stands on the common steps, below the raise, and can be merged without the
migration.

OQ-2 and OQ-3 are still open and do not stop the build: this page has an answer that follows the merged contract.

**Row M of the plan's list touches criterion 1.** Specification 03 raises `algorithm`, so the five hand records would
change. The author of 03 recommends that `TestRecordsWrittenByHand` compares every field but `algorithm` with the file, and
that one with the constant. *Answered:* the owner confirmed row M (1) with the others on 2026-12-28, and the test does so.

## 11. Run log

`.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "01", appended and never rewritten: standards checked,
answers to section 10, the evidence with its commits, phase results, deviations, mutation checks, the verifier's report,
each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for slice 01 of the Audit remediation planner in the Zazzles repository.
Worktree: audit-remediation-planner. Branch: planner-01-record-order, from stage. Verify both, and git status, first.

Contract: .zazz/specifications/initiatives/audit-remediation-planner/01-plan-record-and-order.md. Read it end to end,
then section "01" of .zazz/ephemeral/audit-remediation-planner-run-log.md, then what section 1 names.

1. Stop if a row of the plan's list whose column "Blocks" names 01 has no answer. Log the answers.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first. Tracking is the run log only.
4. You may give the hand records and the cut fixtures to one agent (model: Sonnet). Put the model in brackets at the
   start of its description. Check every record by hand. Never let the function write them.
5. No ecosystem's name in a condition, and no lookup by it in the two packages. No existing test or saved output changes. No file outside section 3.
6. Halt on any condition of section 5.
7. Run the mutation checks of section 7 and the checks of section 9.
8. Start a verifier (model: Opus) that did not write the code:
   "Verify slice 01 against its specification, section 6. Run the test or command of each criterion yourself. Read the
   two packages for a condition on an ecosystem's name. Compare the diff with section 3. Change nothing. Return PASS or
   FAIL for each criterion with evidence."
9. Open a draft pull request to stage with the evidence for each criterion and the count. Do not merge.
```

## 13. Implementation and review change log

**2026-12-28, before approval and before any build** (editor, model: Opus). 01 was brought into agreement with 02, 03 and
the plan. No rule R1 to R12 changed.

| Section | Change | Reason |
|---|---|---|
| D-1 | `revision` and `evaluator` can be `null`. `inputs` are named | Saved folders have no revision or no evaluator. `findings.json` gets a new time at each replay (02, D-2) |
| D-1 | `ends`: with the forced versions, and none for a derived first place to stop | 03 prints these words |
| D-1 | The rule by which the record grows; `run` and `beside` belong to 03 | The shape needs one owner |
| D-2 | New reason `evaluation_unsupported` | A project whose ecosystem or lockfile Audit cannot evaluate has no plan with the option either, so "run with `--remediation-facts`" was wrong advice. The rule reads the saved status and no name |
| D-4 | `CopiesComputed` and `Affected` are not taken from the digest's header; 02 fills them | The flag is wrong after an unbalanced digest, and the count is 0 for flat requirements |
| D-6 | `algorithm` goes up for every change of the bytes | Older records would fail as `plan_mismatch` (02, D-6; 03, D-2) |
| 3 | `refactorChange` stays beside `LeavesLine` | An existing test calls it |
| 10 | Pointer to the one list of decisions; Q1; row M | One list for the owner |

**2026-12-28, review pass 1** (two independent reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
reviewer nor author). Before approval and before any build. The number is that of the finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 01-A | R6, R12, criterion 22 | A step goes with what was taken along; what a step needs is below it | A refresh could stand on a branch that lacks its upgrade, and no rule saw it |
| 01-B | R3, R4, the table of shapes and places, criterion 23 | Without an ordinary step of its own Option B is no option, and its forced versions are common. An Option A that holds all of B is refused as a second plan | `one_stack` could have a step in an option |
| 01-C | Invariants 2 and 3, D-2, D-3, D-4, section 8, criteria 17 and 21 | `plan_not_placed` for one project in place of an error for all | One project took the plan from the whole repository. The lead's decision P |
| 01-D | D-4, D-5, section 8, criterion 2 | The adapter gets typed facts. The caller reads the table once | A lookup by name inside the adapter made criterion 2 impossible |
| 01-E | D-1, D-2, D-4, R8, criterion 24 | `forced` is `yes`, `no` or `not_known`; new reason `range_not_read` | Audit also offers an override when a range could not be read |
| 01-F | D-2, D-4, criterion 13 | Cut lists are completed from the plan, or say `list_cut` | A cut list gave fewer edits without a word |
| 01-G | D-4, criterion 14 | Every step from a next step can say `judged_with_whole_plan` | It was set for a refresh only |
| 01-H | R13, R14 | Rules for `written_by_both` and `ends` | They were computed by no rule |
| 01-I | D-5 | The field is `VersionLine`, true where lines are stated | An empty cell claimed lines |
| 01-J | D-2, invariant 3 | `nothing_affected` stands early; removal rows are named without an evaluation | Wrong advice for a clean project |
| 01-K | D-4 | The plan action `runtime-upgrade` is no step | The page did not say it |
| 02-A, plan rock 3 | D-1, D-6 | `identity` has `build` and `facts_sha256`. `algorithm` has a test | Decision R of the plan; [02](02-record-in-the-bundle.md#13-implementation-and-review-change-log) |
| Plan pebble 3 | 7, fresh evidence | The cause of the refused bundles | It was traced |

**2026-12-28, review pass 2** (two fresh independent reviewers, model: Opus; repaired by a fixer, model: Opus, that is no
reviewer and not the fixer of pass 1). Before approval and before any build.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 01-L | R6, "Tried", criterion 22 | One sentence says what any unit stands on. A unit also asks what the forced versions above it need | It was told case by case, and a plan that has a place was refused |
| 01-M | The shape and the places | The refusal is told by its condition, "Option B has no ordinary step of its own". 07 owns which plan is then given | The reason covered one of four cases |
| 01-N | R9, OQ-3 | A forced version of Option B has `migration` only on a unit of Option B | Its marks had two readings |
| 01-O | D-1 | How the IDs are made | They are bytes of a published record |
| 01-P | D-5 | The justification names all three effects of the facts | It named one |
| 01-Q | D-4 | An alias range is read | Its text said that the range could not be read |
| Plan 9 | D-1, OQ-2 | When the Agent may join units; the two ways as the owner's choice | The plan said that forced versions are grouped, and this page said never |
| Plan 3 | 3, 5, 9, 10, 12 | What blocks 01 stands in the plan's list only | It stood in several places, and they differed |

**2026-12-28, review pass 3** (one fresh independent reviewer, model: Opus; repaired by a fixer, model: Opus, that is neither
the reviewer nor an earlier fixer). Before approval and before any build. The number is that of the finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 4 | R6, R8, OQ-3 | R6 alone says on what a forced version stands, and a unit does not ask for itself or what stands on it. OQ-3 names the usual case | R8 said the place in its own words, and they did not fit when a common step waits |
| 6 | "If the owner decides otherwise" | A row for R | OQ-1 points to the table for every row that blocks 01 |

**2026-12-28, the build** (two builders, model: Opus). No rule R1 to R14, no field and no word of a closed set changed.
What the page left open, or what the code and the fresh evidence showed, was read as follows.

| Section | Reading | Reason |
|---|---|---|
| R2, R3 | An ordinary step of Option B that needs a common forced version is refused with `needs` | It is the third limit of "The shape and the places agree". A run over random plans showed that it was placed |
| D-4, from rows | The declaration that a plan action moves is found by its manifest and name, and the manifest path is joined with the project's folder | *Code:* an action names it from the project's folder, a row from the root. juice-shop's `frontend` showed it: without the join `ws` did not follow `ethers` |
| D-4, from rows | An action that edits a manifest and has no row is a failed balance, never a move of another step. One that shares its recommendation only with a forced version is a move of that | The first would hide a lost upgrade. The second has no other step |
| D-4, a member is split | Between versions, never within one | The ID of a part is made of its versions, and the saved credits lead to a version |
| D-4, from plan actions | A "declared step" is one whose action has a declared text. An action without a target is a move, as in the rows | A child that a manifest also declares is not what the recommendation is about. Two such actions can have one location, so an ID made from it would not be unique |
| D-4, `judged_with_whole_plan` | Said when a step **of the plan** leaves its line or may leave it. Next steps do not count | Audit judged a next step with the plan in place, and not with the other next steps. In capital only next steps leave their line, so no step says it |
| D-4, "`runtime`" | A step whose move waits for the runtime waits too | The need would be lost with the action |
| D-1, runtime | `line` has the form of the suggested line: 22.x beside 26.x, 3.9.x beside 3.15.x | The saved value is a version, such as the floor 22.0.0 |
| D-2 | `digest_unbalanced` is asked only of a project whose copies were computed. `no_step_found` needs an evaluation without a saved reason; with one it is `evidence_incomplete` | The limit is one for the run, and a PHP project beside it has no rows. An evaluation that lacked evidence cannot say that nothing is there |
| D-4, balance | Beside the sums, a credit must be equal to the number of copy IDs that the row names and cut | The credit of a declared row stands in no other sum |
| Fixtures, vuln-symfony | The new run has 23 steps, covers 23 of 30 packages, and two steps have a requirement that is not known. Step 0 saw 22, 22 and one | The facts of the table hold |
| 7, criterion 23 | The shared test reads the saved plans of the samples | The table is held in one place |

**Halt condition 5, lifted by the owner on 2026-12-28.** The build needed one added line in an existing test.
`TestNoForbiddenImports` (`audit/cli/safety_test.go`) lists the shared packages that `./audit/...` may import, and
`internal/remediationplan` was not in the list, so `go test ./...` failed in this one test. The lead asked: "may I add one name,
`"github.com/zazzcode/zazzles/internal/remediationplan",`, to the list of shared packages in `TestNoForbiddenImports`
(`audit/cli/safety_test.go`)?" The owner answered in the session: "yes - you can". **The approval covers that one name in that
one list,** and nothing else of that test, no other existing test and no saved output. It is commit `c8c1ad588`. The assertion
stays exact, as for `internal/mavenlayout`.

**2026-12-28, verification** (verifier, model: Opus; repaired by a fixer, model: Opus, that is neither a builder nor the
verifier). No rule R1 to R14, no field and no word of a closed set changed. V-1 is halt condition 5 above.

| Finding | Section | Change | Reason |
|---|---|---|---|
| V-2 | Criterion 4 | None here. `TestCommonNeedsEveryEdit` reads F1 | The clause had no assertion |
| V-3 | Criteria 15 and 16 | None here. Three cases more in `TestRuntimeOfAStep` and `TestNoPlanReasons` | Two rules could be switched off without a failing test |
| V-4 | D-2, R1 | Where versions state lines, a move with the line `not_stated` needs an entry about `moves.line`, usually `line_not_stated` | D-2 asks for an entry for each missing value, and a move has its own line. The adapter wrote the entry already |
| V-5 | D-2, D-4, criterion 14 | A step of the plan whose line is `not_stated` counts for `judged_with_whole_plan`. The row of D-2 says so too (the lead's choice, for the owner to confirm with this pull request) | Audit judged the next step with every plan step in place, whatever its line. R2 takes this one out of Option A, so the credit was not judged there |
| V-6 | D-2 | What the `look` of a refusal by `Build` names | A sum named no place, and a step no file |
| V-7 | D-4, from rows | None here. The file and the name of another edited declaration come from its row; the ID is read only when that row is missing | A name can hold a colon |
| V-8 | 3 | Two more test files, `rows_test.go` and `step_facts_test.go`. The tests were moved unchanged | `plansteps_test.go` had 908 lines |

**2026-12-28, review pass 1 of the pull request** (two reviewers, model: Opus; repaired by fixers, model: Opus, that are neither
builders, verifier, earlier fixers nor reviewers). No rule R1 to R14, no field and no word of a closed set changed. The number
is that of the finding. "Reading" is what the code does and this page did not say.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 1a-1 | D-3, R6, limits, "Tried" | The members of every unit are decided first, then what it stands on, and both from all needs, direct or through others. The limits name the forms that stay refused. The `look` names the step whose need cannot be met | A plan was refused or placed depending on whether a need that already follows was written. It was the fourth finding about what a unit stands on, so the approach changed and not the one form |
| 1a-2 | D-3, limits | A step that would be common, with the same edits and another `forced`, runtime state or runtime in the two plans, is refused with `input` (the lead's choice, for the owner to confirm with this pull request) | It took Option B's value without a word, so a forced version could lose its mark |
| 1a-3 | R1, R3, R6, R13 | None here. Cases in `TestCommonNeedsEveryEdit`, `TestRuntimeStandsBelowWhatNeedsIt`, `TestBuildRefusesInput`, `TestNoOrderedPlanSaysWhy` and `TestTwoPlansWriteOneValue` | These clauses could be switched off without a failing test |
| 1a, reading | R5 | A removal that needs anything but other removals stands with the ordinary steps, or above the raise when it waits, and not with the removals | What it needs has to be below it |
| 1a, reading | R3 | A common step gets the needs of both plans | Both plans must find below it what they need for it |
| 1a, reading | R1, D-1 | A `change` with the line `no_value` is accepted | D-4 gives it to a child that a manifest also declares: the parent's range chose the version, and the child's own move says whether it crosses a line. A refusal would cost such a project its plan |
| 1a, reading | R1, D-1 | A removal with an `after`, a `target` or another line than `no_value` is refused. No planner gives one | By D-1 `after` is the text that is written, `target` the release, and `no_value` stands when a step writes none. A removal writes none |
| 1b-1 | D-4, criterion 14, 7 | A row with basis `step` is one of the plan when a plan action gives its declaration's copy that target. *Corrected in pass 2 (2b-1):* a row of a next step stands for the plan's lower action on its copy, because the digest saves no member for it, and no other step needs that row | The basis has two origins. Such a row did not count as a step of the plan and named a remaining entry that does not exist. And a refresh of a declared copy was made to need the later row of a next step, and went into Option B with it |
| 1b-2 | D-4, D-5, 3, criterion 24, 7 | Only a plain range and the alias of the same package are read, by Audit's own function under the exported name `facts.SelectorRange` | Text behind any colon was read, so a range that Audit did not read gave `forced: yes` |
| 1b-3 | D-4, criterion 17, 7 | An action that edits a manifest is never dropped for a removal. A move is left out only when a removal replaced every recommendation that asks for it | Both were lost without a word |
| 1b-4 | D-1, D-2, D-4, record M1 | The `before` of a forced version is open with `value_not_read`. `absent` is true only when the planner knows it (the lead's choice, for the owner to confirm with this pull request) | The record said that a manifest holds the installed version. Nobody read that |
| 1b-5 | D-4, 7 | None in the rules. A case for each rule of the reviewer's table and for the other survivors. Five branches are removed, because the code or the data that they were for does not exist: a declaration found by `manifest_edits` alone, a manifest edit without its list, a target asked twice, the version of the remaining entry, an empty version | These clauses could be switched off without a failing test |
| 1b-6 | 10 | The owner's answers of 2026-12-28 and what stays open | The page said that nothing was confirmed |
| Halt condition 5 | State, invariant 6, 3, criterion 19, 13 | Lifted: one line of one existing test, commit `c8c1ad588` | The owner's approval of 2026-12-28 |

**2026-12-28, `needs_word` becomes `marks`, by the owner's direction of that day.** A major upgrade is no longer planned as a pull
request that needs the owner's word: the approval is which set of pull requests the owner merges.

| Section | Change | Reason |
|---|---|---|
| 0, D-1, "Fields that are there for a later slice", R9, 7 and the draft schema | The unit's field `needs_word` is named `marks`. Its three words, their rule R9 and their inheritance stay | Whether a mark asks for the owner's word is policy and belongs to [`agent/owner-decisions.md`](../../agent/owner-decisions.md). The record states the fact. The schema is not published before 02, so the name can change ([D-6](#d-6--what-makes-a-new-version)) |

**2026-12-28, review pass 2** (two fresh reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither builder,
verifier, earlier fixer nor reviewer). No rule R1 to R14, no field and no word of a closed set changed. The number is that of the
finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 2b-1 | 3, D-4, criterion 14, 7 | A row stands for every plan action on its declaration's copy, also the row of a next step. No other step needs such a row, and it carries what comes with the copy. D-4 says what the digest saves. The tests of this rule take their rows from `digest.Build`, and the hand-made case that the digest never gives is gone | The repair of 1b-1 took it that the plan's lower refresh keeps a member. The digest removes it, so nobody held the action and the project lost its plan |
| 2b-2 | D-4, criterion 24, 7 | The name of the saved edge is compared with the package, as `checkSelector` does | A plain range under another name gave `forced: yes` without evidence |
| 2b-3 | Criterion 14, 7 | None in the rules. `TestRowIsFoundByItsManifestAndName`: one name in two manifests, a copy each | The manifest could be left out without a failing test |
| 2b-4 | 7 | The file of the hand-made rows is `rows_test.go` | The tests were moved under V-8 |
| 2a-1 | D-3, limits, 7 | One rule in place of a list of cases: a step is common only when every fact that places or groups it is the same in both plans. `kind` joins `forced` and the runtime, and a test names every field of a step | An open text equals the text of a removal, so a `remove` and a `change` became one step with the kind of Option B. It was the second form of 1a-2 |
| 2a-2 | D-3, limits | The refused forms are one table with their checks. Forced versions that need each other are named, and the first case of `units` says when `g` stands below the raise | One refused form was not named, and one named form could be placed |
| 2a-3 | 7 | None in the rules. A case each in the tests that the table of section 7 names | Four clauses could be switched off without a failing test |
| 2a-4 | R1 | `TestBuildRefusesInput` is three tests, moved as they were | It had 117 lines |

**2026-12-28, review pass 3 (two fresh reviewers, model: Opus; the approach changed by the stop rule; repaired by fixers, model: Opus,
that are neither builder, verifier, earlier fixer nor reviewer).** Both findings of part a were third forms of an earlier problem, so
no form was repaired. The number is that of the finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| D-1: `removes` | D-1, R1, the draft schema, the hand records F1, F2, M1 and M2 | An edit has one field more, `removes`, always written. **The lead's decision, for the owner to confirm with this pull request.** It is free now, because the schema is not published before 02 ([D-6](#d-6--what-makes-a-new-version)) | An empty `after` stood for "the step writes none" and for "not known". Three findings came from that: 1a-2, 2a-1 and 3a-1 |
| D-1: `forces` | D-1, R1, R3, R13, D-4, the draft schema, the hand records F1, F2, M1 and M2, criteria 3 and 17, 7 | An edit has a second new field, `forces`, always written: the value is an entry that forces a version, and not a declaration. **The lead's decision, for the owner to confirm with this pull request.** It is free until 02 publishes the schema | An override and a declaration of one name in one file looked the same, so a reader could take the removal of the one for the removal of the other. One real evaluator run had both in one step |
| `written_by_both`: `forces` | D-1, R13, criterion 3, the draft schema, the hand records F1 and F2 | An entry of the list has `forces` too, always written. **The lead's decision, for the owner to confirm with this pull request** | Two writes were paired by `file`, `value` and `forces`, and the entry did not say which kind of value it means |
| 3a-1 | R1, R3, R13, [a value that one option removes](#a-value-that-one-option-removes), criterion 3, 7 | The edit itself says what it does to its value, by `removes`, `after` and `target`. R1 holds that one that removes has no text and no release. R13 compares the texts when both are known, else the releases when both are, and R3 compares whole edits. So an edit that removes never puts a value on the list, and a text or a release that is open is not known to differ. A step is a removal when every edit of it removes, and only then | Whether a removal against a change was listed depended on whether the release of the change was known. So did an edit with nothing known against one that writes |
| 3a-2 | 3, criterion 12, 7 | None in the rules. Two general tests in place of a case for each clause: each flaw of an edit or a move stands once in the first and once in the last of two, and `parts`, `ends` and `written_by_both` are worked out a second time in test code for every record that a test makes, also for random plans. Every such record also checks that `Build` leaves its input as it was | Two passes added a case for each clause that a reviewer named, and the next pass found others |
| 3b-1 | Invariant 3, D-2, D-4 ([an override](#an-override-of-the-projects-own)), 3, criterion 17, 7 | The action `remove-override` is an edit that removes, of the step that carries it, or a removal of its own | It has no row and edits a manifest, so the balance took it for a lost upgrade, and the project lost its whole plan |
| 3b-1: the approach | D-2, D-4 ([the action words](#the-action-words)), `words.go`, 7 | One table says what each action word becomes, and a word that it lacks is said. It replaces the conditions on words that stood in three files | The adapter took every word that it did not know for an upgrade. Nobody had listed them |
| 3b-2 | D-4 ([what a recommendation is about](#what-a-recommendation-is-about), [which step carries an action](#which-step-carries-an-action)), criterion 17, 7 | One definition of what a recommendation is about, for both sources. A removal replaces that upgrade and nothing else. A move stands at the step that Audit credits with its copy | It was the third form of "which row stands for an action on a declared copy". A removal took every recommendation that moved its copy, and what those moved was gone. A move could also stand at another step than its credit |
| 3b-3 | 7 | None in the rules. A case each in `TestActionWithoutATargetIsAMove`, `TestRuntimeOfAStep` and `TestLineOfAStep` | Three rules could be switched off without a failing test |
| 3b-2: the tests | 3, criterion 17, 7 | `chain_test.go` runs projects through Audit's own evaluator and accounts for every action without the adapter's balance | Cases picked by hand had missed 3b-1 and 3b-2. Made-up rows can also say what Audit never saves |
| W-1, W-3, W-4 (verification of the round) | R13, criteria 3 and 17, 7 | None in the rules. W-1: `TestOverrideOfADeclaredPackageIsRemoved`, with a held package whose own row changes its declaration. W-3: the test of R13 is three tests, moved as they were. W-4: the chain test asks that a project without a plan has nothing to do, meets the form of 3b-2, and says what its generator does not make | An action's release keeps an override apart from the declaration of the same name, and no test failed without that. The test of R13 had 125 lines. A plan that is given up without need, and the form of 3b-2, passed the chain test |

**2026-12-28, review pass 4, the last (two fresh reviewers, model: Opus; one repair by the owner's authorization, by a fixer, model:
Opus, that is neither builder, verifier nor reviewer).** No field and no word of a closed set changed. The number is that of the
finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 4a-1 | R13, 7 | Two edits whose known texts of today differ are not two writes of one value. One limit is named | A refresh of two installed versions of one name, equal in both options, was listed. It is a form of real data |
| 4a-2 | R1, D-1, 7 | The sentences that tied `forces` to the step's `forced` are gone, with their check | They are two facts. An ordinary step can raise an entry that forces a version, to a release that the libraries accept, and such a project lost its plan |
| 4a-3 | 7 | None in the rules. The flawed step stands first and last in `TestBuildRefusesInput`, and so do a flawed need and a flawed open entry | Six checks could be asked of one step, need or entry only, without a failing test |
| 4a-4 | D-1, the draft schema | The descriptions of `edits` and `written_by_both` say what R1 and R13 say. The schema test has a helper | An edit can remove a value, and R13 also compares releases |
| 4b-1 | D-4 ([an override](#an-override-of-the-projects-own)) | "No step needs the removal" is corrected, and the case is a named limit with a test | Audit offers an upgrade that the project's own override forbids ([issue 900](https://github.com/zazzcode/zazzles/issues/900)). The step can stand below the removal |
| 4b-2 | 7 | None in the rules. Each word of a next step is compared with its outcome, and an override can have another name than its package | Two rules could be changed without a failing test |
| 4b-3 | – | The pull request's text | Its rows for criteria 3 and 17 were behind this page |
| 4b-4 | – | The accounting of the chain test knows an upgrade that a joint recommendation is about, and that a removal replaced | It called one right record wrong |
