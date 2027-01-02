# Audit remediation planner 05 — Two documents, one plan

**Worktree / branch:** `audit-remediation-planner` · `planner-report-one-plan` · **Base:** the branch before it in the
[implementation plan](implementation-plan.md)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-30 (model: Claude Opus 5.6) · **State:** 05a is built with [its changed tests and saved files](#existing-tests-and-saved-outputs),
and reviewed four times. The fourth found only sentences to correct, and the owner allowed that without a fifth review (2026-12-30)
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
| [05b](05b-digest-and-summary.md) | The action tables leave `digest.md` and `summary.md` for each project with steps on the page | Built, not merged. Its decisions were decided by the lead on 2027-01-01, not yet seen by the owner |
| 05c | The published samples in `docs/samples/dependency-audit/` are made again, with the page of the plan | [Nothing is left](#what-is-left-of-05c) |

Not in any of them: Maven and Gradle plans, and a change of the plan's record or page.

## What is left of 05c

Nothing. The lead checked it on 2027-01-01, and the owner has not seen this decision yet. The gallery was made again on 2026-12-30, from live
audits, and has the page of the plan for ten projects. `report.html` there has no plan section since 05a. `digest.md` and `summary.md`, which 05b
changes, were never published. `TestAuditPlanningGallery` compares each published report and plan page with what the command writes today, so a
later change of a page brings its samples with it.

## The rule

**A project has no plan of its own in the report when the page beside the report has steps for it. Every other project keeps what the
report shows today.**

**For a project with steps the report states facts, and what it says stays open comes
from the record that the page is drawn from.** Nothing in the report works out for itself what such a plan does or leaves.

- The record of the plan decides, for each project: it has steps when `no_plan` is missing. No code asks for a language, a tool or a kind of project.
- The page MUST stand in the folder when the command ends. If it could not be drawn, or nothing wrote a plan, the report has no link and is as before.
- A page that the command leaves as it is counts only when its record names the hash of these findings
  ([`data_sha256`](03e-audit-run-identity.md#d-3--one-new-hash-and-the-existing-digests-stay)) and the page has it too. A page that the command draws itself needs no such check.

- A plan with two places to stop leaves open what is open at the last one. Today every entry is open at each of them.
- A record without the list of what stays open counts as no page. The report then keeps what it had.

*Why the record and not the digest:* the digest counts copies for npm, pnpm and Yarn only. "Needs a decision" was empty for a set of Python versions
that leaves a package open, and other parts named a release that the plan does not have. One source makes both impossible.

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

A run with `--member` follows the same rule. Its plan is of the whole project, and the sentence with the link says so.

## What leaves and what stays

For a project with steps on the page:

| Leaves | Stays |
|---|---|
| "Proposed remediation plan" with its phases, "Proposed changes", the table "Actions" | Every finding, advisory and installed copy, with severity, path and scope |
| "Covered by proposed plan", "Remaining after proposed changes", "Refactor likely", "Planned: …", "Decision set: …", "… of … covered" | The lowest fixed release of each finding, and the check of each planned release against the affected ranges ("plan installs …"). It stands nowhere else, and its rows are those of the record |
| "Consolidated plan" and the cards of the controllers under "Per-dependency detail" | "Needs a decision" and "Left open", with the packages, numbers and reasons of the record |
| "Phase 0" with "Upgrade an unsupported runtime first", with the runtime's target there | The state of each runtime, which moves to "Runtime lifecycle". Its rows, the baseline and the run conditions name the one target where an upgrade is planned. Where none is, they give the line for later and say why there is no upgrade, in the words of the page |
| "Python pins that have to move", when the steps move them | The same list for every other plan, because the record does not hold it there |
| "Audit's recommendations are in …", and under "Left open" that everything is still open; "Assumes every proposed step succeeds. Changes are unverified." | The condition of the plan, in the words of the page, wherever the report says what the plan leaves open. How many advisories are open today, and whether the count of copies is complete, in "Remediation overview" |
| "Proposed …" in the support dates | The dates of the installed, the lowest fixed and the newest release |
| | Where the code uses a dependency and its release notes, under "Saved dependency records" |
| | Images, coverage, limits, sources and what was not checked |

"Per-dependency detail" is not in the [table of the plan](implementation-plan.md#which-sections-leave-in-05). It leaves because it holds the actions of the
same older plan, and its links go to the cards that leave. `remediation.json` has the same evidence.

When only some projects have steps, what the report keeps stands under "Recommendations for the other projects". Beside a page without steps the heading
is "Package recommendations", not "Proposed remediation plan". Single assessments have no order, so beside a page they are "recommendation 1" and in no
phase. The other projects keep their "Phase 0", and "… of … covered" counts their copies only.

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
| 3 | "Needs a decision" and the page name the same open packages, equally often, whoever made the plan | `TestReportAndPageLeaveTheSameOpen` over the seven saved plans of the page; `TestReportAndPageOfARunLeaveTheSameOpen` for counted copies, packages, several projects and a set of Python versions |
| 4 | Of several projects, exactly those without steps keep their recommendations, and the link names the others | `TestEveryProjectHasOnePlan`, `TestReportLeavesTheStepsToThePlanPage` |
| 5 | No page, no record, a page of another run or of unknown findings, or findings alone: no link, and the recommendations stay | `TestReportWithoutPageKeepsItsPlan`, `TestWhatTheReportKnowsOfThePage`, `TestPageOfAnotherRunIsNotLinked` |
| 6 | A plan of this run that `report` leaves as it is, and a page with the work, are linked | `TestReportWithoutPageKeepsItsPlan` |
| 7 | The pins that must move leave only when the steps move them | `TestPinsLeaveOnlyWithTheirSteps`, `TestWhatTheReportKnowsOfThePage` |
| 8 | No link in a report with steps on the page points to a part that it does not have | The helpers of both test files check every report above |
| 9 | A report without a page keeps its bytes, with two exceptions: a deprecated release without a link now has its version (`TestDeprecatedReleaseIsNamed`), and a runtime without a planned upgrade has the words of rows 13 and 15 | The published samples, which `TestAuditPlanningGallery` compares |
| 10 | `report` on an unchanged folder gives the same bytes | `TestReportHoldsNoPlan`; replays of saved runs |
| 11 | For a project with steps the report names no proposed release, coverage or sequence of its own, and it keeps the facts | `TestReportStatesOnlyFactsBesideThePage`, `TestWhatStaysOpenKeepsItsFacts`, `TestUsesStayBesideThePage` |
| 12 | The other projects of the same report keep their runtime prerequisites and their count, and single assessments are no steps | `TestReportStatesOnlyFactsBesideThePage`, `TestCoveredCountsOnlyTheOtherProjects`, `TestNoStepsWithoutAnOrder` |
| 13 | Where no upgrade of the runtime is planned, no view has a target, and each gives the line for later in the same words. A set of versions that is found is an order | `TestOneRuntimeTargetInEveryView`, `TestRuntimeBesideASetOfVersions` |
| 14 | What the plan leaves open stands with the condition of the plan, in the words of the page | `TestReportGivesTheConditionOfThePlan`, `TestConditionIsThatOfThePage` |
| 15 | "No change is planned" stands only for a supported runtime. For one that ended, the page and the reports say that the upgrade is needed. They name the missing order only where that is the saved reason | `TestWhyThereIsNoUpgrade`, `TestNoFalseReasonWithoutADigest`, `TestPhaseTwoOfAnUnknownRuntime` |

## Existing tests and saved outputs

Those in the table are in the branch, in a commit of their own. The repair after the first review needed three more, which are in the branch too:

- `support_test.go` reads the report that the same folder gets without the page, because "Proposed …" leaves the other one.
- `runtime_one_target_test.go` no longer takes the "Fix target" of two packages for a line of the runtime.
- The saved report of vuln-symfony in `docs/samples/` names the version of a deprecated release. A command makes it.

For the words of a runtime that stays (second repair), these changed too:

- `runtime_one_target_test.go`, `runtime_target_test.go`, `runtime_report_test.go`, `audit_views_test.go` in `audit/cli`, and `retell_test.go`, `lists_test.go` in
  `internal/planpage` ask for the line for later where no upgrade is planned.
- `digest.md` and its hash in `raw/run.json` of the bundle in `audit/testdata/recommendations/`, and six sample reports in `docs/samples/dependency-audit/`. Commands make them.

For the reason why there is no upgrade (third repair), these change again, and they wait for the owner's word: `audit_views_test.go`, `lists_test.go`,
`plan_open_test.go` and `plan_page_test.go` for the condition of the plan,
the same bundle, and the sample reports of Damn-Vulnerable-GraphQL-Application, ThreatByte and capital.

For the saved reason of an ended runtime (fourth repair), `lists_test.go`, `numbers_test.go` and `runtime_ended_test.go` change, and they wait for the owner's word too.

Without them `TestOneRuntimeTargetInEveryView`, `TestRuntimeTargetViewsKeepBoundEvaluation`, `TestRuntimeLifecycleParity`, `TestAuditPythonBesideYarnSample`,
`TestAuditPlanningGallery`, `TestRecommendationFixtureBundle` and `TestWholePageIsRetold` fail. With them every test passes.

| What | Change |
|---|---|
| Four saved reports, made by a command: `golden/vuln-nextjs.report.html`, `enrich/vuln-nextjs.enriched.report.html`, `maven/golden/supplied.report.html`, `maven/golden/probe.report.html` | One new line each: the sentence with the link |
| `report_decisions_test.go`, the helper `reportDoc` | It reads the report that the same folder gets without the page. The tests of the older tables keep their checks |
| `audit_views_test.go` | One test reads the written report and not that helper |
| `bundle_replay_test.go`, `publisher_report_test.go`, `recommendation_report_test.go` | They read the report through that helper |
| `plan_failure_test.go`, `plan_page_test.go` | A run without a page has another report than a run with one. The tests now ask for that |

## Files

73 counted files with the tests. The eleven saved reports and two saved files of a bundle come on top.

| File | Why |
|---|---|
| `audit/cli/plan_page.go`, `plan_output.go`, `evidence_output.go`; one argument in `enrich.go`, `manifest.go`, `report.go` | The page is written before the report, and the record says which projects have steps |
| `audit/internal/model/plan_page.go`, new; `findings.go` | What the report has to know of the page |
| `audit/internal/report/plan_page.go`, new | The sentence with the link, and what leaves for a project |
| `audit/internal/report/`: `results.go`, `package_plan.go`, `decisions.go`, `runtime_checks.go`, `advisory_view.go`, `html.go`, `results.html`, `report.html` | The parts that leave |
| `audit/internal/digest/outcome.go` | A paragraph says apart where the recommendations are. The digest keeps its bytes |
| `audit/cli/report_one_plan_test.go`, `report_open_test.go`; `audit/internal/report/plan_page_test.go`, `plan_open_test.go`, new | The tests above |
| The guides and reference pages of Audit that said that the report shows the plan too | They were false |
| `internal/remediationplan/next_line.go`, new; `internal/planpage/warnings.go`; `audit/internal/digest/header.go`, `build.go`, `input.go`; `audit/internal/report/runtimes.go`, `recommendations.go`, `summary.go`; `audit/internal/model/remediation.go`, `audit/internal/facts/candidate_types.go`; `audit/cli/runtime_notes.go`, `digest_output.go`, `recommendation_report.go`; `runtime_stays_test.go`, `runtime_ended_test.go`, `runtime_reason_test.go`, new | The words for a runtime that stays, once for the page and the reports, and the true reason beside a set of versions |
| `internal/remediationplan/condition.go`, new; `internal/planpage/words.go`, `stays.go`, `view.go`; `audit/internal/report/plan_condition_test.go`, new | The condition of the plan, once for the page and the report |

**Not touched:** the record, its schema and every text of the Agent. `digest.md`, `summary.md` and the page of the plan change only what they say of a runtime that stays.

## What is known

- **Almost no old code can go yet.** The older cards, tables, styles and scripts still serve the projects without a plan. They can be deleted when
  each kind of project has its steps on the page, or when the owner decides that such a project gets one sentence.
- `digest.md` and `summary.md` had their action tables until [05b](05b-digest-and-summary.md), so two plans stood in the folder until then.
- **For 05b: some facts of the action tables stood nowhere else as a whole.** The report has the places where the code uses a dependency and the links to its
  release notes, for projects with steps too. Only `digest.md` and `dependencies.jsonl` have the status of the search ("not found", "not assessed"), the
  guards of a hint, the class of the change and the other releases that were tried. [05b names the place of each](05b-digest-and-summary.md#where-each-fact-is-afterwards).
- The record does not save why the rule chose the line for later. When the support of every line of a runtime ends within the limit and today's version is not
  known, the page and the reports still write "enough support".
- Support that ends within the limit, in a project without an order: the page and the reports say that support ends soon and that the plan has no upgrade. No view
  says whether the upgrade is due already. The run conditions of the reports name the missing order, due or not. The page does not, because the record does not save that limit.
- The approved mockups still have "Suggested" for a runtime that stays. Their test does not compare that line. The next approved update changes it.
- An older report without a page can have links that lead nowhere. A saved report of juice-shop has three. This slice did not cause them.
- No Go code of the Agent reads `report.html`.

## For the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | "Per-dependency detail" leaves too for a project with steps. Is that right? | Yes. It is the older plan again, for each dependency |
| 2 | Should the page of the plan link back to the report? | Yes, in the next change that touches its mockups anyway |
