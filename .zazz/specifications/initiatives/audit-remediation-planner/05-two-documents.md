# Audit remediation planner 05 — Two documents, one plan

**Worktree / branch:** `audit-remediation-planner` · `planner-report-one-plan` · **Base:** the branch before it in the
[implementation plan](implementation-plan.md)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-30 (model: Claude Opus 5.6) · **State:** 05a is built, not reviewed, and waits for the owner's word on
[its changed tests and saved files](#existing-tests-and-saved-outputs)
**Belongs to:** [milestone 4, two documents](implementation-plan.md)

[Capability](#capability) · [The rule](#the-rule) · [Who has no plan](#which-projects-have-no-plan-on-the-page) ·
[What leaves and stays](#what-leaves-and-what-stays) · [The link](#the-link) · [Five questions](#the-five-questions) ·
[Acceptance](#acceptance) · [Tests](#existing-tests-and-saved-outputs) · [Files](#files) · [Known](#what-is-known) ·
[For the owner](#for-the-owner)

## Capability

A reader of an audit gets one answer to "what do I do?". `report.html` says what is wrong and links the plan. `remediation-plan.html`
says what to do and in which order.

The owner, 2026-12-29, about the older plan in the report: "Yes, remove it".

| Slice | What it does | State |
|---|---|---|
| **05a, this contract** | The older plan leaves `report.html` | Built |
| 05b, later | The action tables leave `digest.md` and `summary.md`. An Agent reads them today | Not written |
| 05c, later | The published samples in `docs/samples/dependency-audit/` are made again, with the page of the plan | Not written |

Not in any of them: Maven and Gradle plans, and a change of the plan's record or page.

## The rule

**A project has no plan of its own in the report when the page beside the report has steps for it. Every other project keeps what the
report shows today.**

- The record of the plan decides, for each project: it has steps when `no_plan` is missing. No code asks for a language, a tool or a kind of project.
- The page MUST stand in the folder when the command ends. If it could not be drawn, or nothing wrote a plan, the report has no link and is as before.
- A page that the command leaves as it is counts only when its record names the hash of these findings
  ([`data_sha256`](03e-audit-run-identity.md#d-3--one-new-hash-and-the-existing-digests-stay)). A page that the command draws itself needs no such check.

*Why for each project and not for each run:* one repository can have a Yarn project with a plan and a list of Python pins without one.
A rule for the run would take the only advice for the pins away.

*Rejected:* the older plan leaves every report. It is less code, because the older cards, their styles and their functions could be deleted.
But [these projects](#which-projects-have-no-plan-on-the-page) would lose the only thing that says what to change, and more tests and all eight published samples would change.
*Rejected:* a switch or a setting. Both plans would live on.

## Which projects have no plan on the page

| Case | What the record says | What the report shows |
|---|---|---|
| Maven, Gradle or another kind without recommendations | `evaluation_unsupported` | As before: fix targets, no plan |
| A run without `--remediation-facts` | `recommendations_not_computed` | As before. For npm, pnpm and Yarn it is an order of the audit tool's fixes |
| Python pins without a set of versions | `pins_without_order` | As before: single recommendations |
| The steps could not be placed, or the digest did not add up | `plan_not_placed`, `digest_unbalanced`, `evidence_incomplete` | As before: the report has the only plan |
| No step was found, nothing is affected, the project was not audited | `no_step_found`, `nothing_affected`, `project_not_audited` | As before |
| The record or its page could not be written | No page | As before, no link |
| `enrich` on a folder without `raw/` | It removes the plan | As before, no link |
| `report` on an older or changed folder, whose plan stays as it is | A page of unknown findings | As before, no link. With the hash of these findings: the link, and no older plan |
| `report` with a record of the work | The page shows the work | The link, and no older plan. With a record of the work that cannot be used the page stays, and so does the link |

A run with `--member` follows the same rule. Its plan is of the whole project, also when the report shows only the selected copies.

## What leaves and what stays

For a project with steps on the page:

| Leaves | Stays |
|---|---|
| "Proposed remediation plan" with its phases, "Proposed changes", the table "Actions" | Every finding, advisory and installed copy, with severity, path and scope |
| "Covered by proposed plan", "Remaining after proposed changes", "Refactor likely", "Planned: …", "Decision set: …", "… of … covered" | The lowest fixed release of each finding, and the check whether the planned release is outside every affected range |
| "Consolidated plan" and the cards of the controllers under "Per-dependency detail" | "Needs a decision" and "Left open": why a copy stays affected |
| "Phase 0" with "Upgrade an unsupported runtime first", and the runtime's target | The state of each runtime. It moves to "Runtime lifecycle" |
| "Python pins that have to move", when the steps move them | The same list for every other plan, because the record does not hold it there |
| | Support dates, images, coverage, limits, sources and what was not checked |

"Per-dependency detail" is not in the [table of the plan](implementation-plan.md#which-sections-leave-in-05). It leaves because it holds the actions of the
same older plan, and its links go to the cards that leave. `remediation.json` has the same evidence.

When only some projects have steps, what the report keeps stands under "Recommendations for the other projects". Beside a page without steps the heading
is "Package recommendations", not "Proposed remediation plan".

## The link

- One link in the whole report, in "Remediation overview": the name of the file and no path. It works when the folder is moved, and with scripts off.
- With steps for all: "What to do, and in which order: remediation plan." With steps for some, it names them and says that the page has the reason for the rest. With
  steps for none: "The remediation plan has no steps, and says why."
- **The page does not link back yet.** That changes the saved mockups of the page, so it is [left for later](#for-the-owner).

## The five questions

1. **Pattern:** one fact is shown by two documents that are made by different code.
2. **Rule and cases:** the document that owns the fact shows it, and the other one links it. Steps for all (npm, Composer, Python with a set), steps for
   some (capital: Yarn with steps beside pins), steps for none (Maven, no `--remediation-facts`).
3. **Every language:** yes. `audit/cli` reads the record and `audit/internal/report` gets a list of projects. No language-specific conditional is added.
4. **Simplest version:** the older plan leaves every report. Lost would be the only advice for the [projects without a plan](#which-projects-have-no-plan-on-the-page).
5. **Failure:** towards showing more. A record that is missing, unread or of other findings gives a report with its own recommendations. The command already
   says on standard error that the plan or the page was not written.

## Acceptance

| # | Criterion | Evidence |
|---:|---|---|
| 1 | A run whose projects all have steps gives a report without any part in the left column above, and with exactly one link to a page that is there | `TestReportHoldsNoPlan`, for counted copies and for packages; `TestReportLeavesTheStepsToThePlanPage` |
| 2 | That report has every advisory and every fixed release of `findings.json` | `TestReportHoldsNoPlan` |
| 3 | It has as many entries under "Needs a decision" as the record leaves open | `TestReportHoldsNoPlan` |
| 4 | Of several projects, exactly those without steps keep their recommendations, and the link names the others | `TestEveryProjectHasOnePlan`, `TestReportLeavesTheStepsToThePlanPage` |
| 5 | No page, no record, a page of another run or of unknown findings, or findings alone: no link, and the recommendations stay | `TestReportWithoutPageKeepsItsPlan`, `TestWhatTheReportKnowsOfThePage` |
| 6 | A plan of this run that `report` leaves as it is, and a page with the work, are linked | `TestReportWithoutPageKeepsItsPlan` |
| 7 | The pins that must move leave only when the steps move them | `TestPinsLeaveOnlyWithTheirSteps`, `TestWhatTheReportKnowsOfThePage` |
| 8 | No link in the report points to a part that it does not have | The helpers of both test files check every report above |
| 9 | A report without a page keeps its bytes | The published samples, which `TestAuditPlanningGallery` compares |
| 10 | `report` on an unchanged folder gives the same bytes | `TestReportHoldsNoPlan`; replays of saved runs |

## Existing tests and saved outputs

They wait for the owner's word and are not in the branch. Until then 18 tests of `audit/cli` fail.

| What | Change |
|---|---|
| Four saved reports, made by a command: `golden/vuln-nextjs.report.html`, `enrich/vuln-nextjs.enriched.report.html`, `maven/golden/supplied.report.html`, `maven/golden/probe.report.html` | One new line each: the sentence with the link |
| `report_decisions_test.go`, the helper `reportDoc` | It reads the report that the same folder gets without the page. The tests of the older tables keep their checks |
| `audit_views_test.go` | One test reads the written report and not that helper |
| `bundle_replay_test.go`, `publisher_report_test.go`, `recommendation_report_test.go` | They read the report through that helper |
| `plan_failure_test.go`, `plan_page_test.go` | A run without a page has another report than a run with one. The tests now ask for that |

## Files

30 counted files, and 37 with the changed tests. The four saved reports come on top.

| File | Why |
|---|---|
| `audit/cli/plan_page.go`, `plan_output.go`, `evidence_output.go`; one argument in `enrich.go`, `manifest.go`, `report.go` | The page is written before the report, and the record says which projects have steps |
| `audit/internal/model/findings.go` | What the report has to know of the page |
| `audit/internal/report/plan_page.go`, new | The sentence with the link, and what leaves for a project |
| `audit/internal/report/`: `results.go`, `package_plan.go`, `decisions.go`, `runtime_checks.go`, `html.go`, `results.html`, `report.html` | The parts that leave |
| `audit/cli/report_one_plan_test.go`, `audit/internal/report/plan_page_test.go`, new | The tests above |
| The guides and reference pages of Audit that said that the report shows the plan too | They were false |

**Not touched:** the record, its schema, the page of the plan, `digest.md`, `summary.md`, and every text of the Agent.

## What is known

- **Almost no old code can go yet.** The older cards, tables, styles and scripts still serve the projects without a plan. They can be deleted when
  each kind of project has its steps on the page, or when the owner decides that such a project gets one sentence.
- **For pins without an order the report still numbers its recommendations.** It did so before, and the page says that there is no order.
- `digest.md` and `summary.md` still have their action tables until 05b, so two plans stand in the folder until then.
- With `--member` the report does not say that the page is of the whole project. It names both counts, as before.
- The support dates still name the release that the plan proposes. The saved text of the findings has it.
- No Go code of the Agent reads `report.html`.

## For the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | May the [tests and saved reports](#existing-tests-and-saved-outputs) change? | Yes. No check of the findings is dropped |
| 2 | "Per-dependency detail" leaves too for a project with steps. Is that right? | Yes. It is the older plan again, for each dependency |
| 3 | Should the page of the plan link back to the report? | Yes, in the next change that touches its mockups anyway |
