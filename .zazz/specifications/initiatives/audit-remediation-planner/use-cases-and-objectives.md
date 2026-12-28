# Dependency remediation: use cases and objectives

[Initiative](index.md) · [Implementation plan](implementation-plan.md) · 2026-12-28 · Dependency Audit and the
Remediation Framework

**Requirements and use cases. No contract, and nothing here is built by this page.** It records the owner's direction of
2026-12-28, given while slice 01 was built, in one place and in order. Every specification of this series is checked against
it. Where a merged document says something else, [the table of differences](#where-todays-documents-differ) names the
document and the slice that changes it. Until that slice, the merged document holds for what the tools do.

[Motto](#the-motto) · [Objective](#the-objective) · [Who does what](#who-does-what) · [Objectives](#the-objectives) ·
[Three forms](#the-three-forms-of-a-plan) · [Major upgrades](#what-happens-to-a-major-upgrade) ·
[Use cases](#use-cases) · [Recurring runs](#a-run-every-night-or-every-week) · [Urgent plan](#an-urgent-plan) ·
[Differences](#where-todays-documents-differ) · [Decisions](#decisions-for-the-owner) ·
[Skills and standards](#skills-and-standards-of-the-remediation-framework) · [Not in this initiative](#not-in-this-initiative)

## The motto

**"Flexible but not overly complex."** The owner's words for the remediation planner. A specification that adds an option,
a mode or a kind of plan says which use case below needs it. Without one, it is left out.

## The objective

A production application is never repaired once. Its dependencies are checked every night or every week, for as long as
it runs. Each run makes a plan and prepares the repair as pull requests, with nobody attending. In the morning the owner
reads one page, steps through the pull requests and merges what they accept. **Merging is the approval.**

```text
schedule ──> Audit runs ──> the plan (a record and a page) ──> the remediation Agent prepares stacked pull requests
                                                                        │
              the owner, in the morning: reads the page, follows its links, merges one set ──> the next run sees the result
```

## Who does what

| Who | Does | Never does |
|---|---|---|
| Dependency Audit | Reports what is affected. Makes the plan from its own saved data, by Go code, the same for the same evidence | Judges whether the application builds or its tests pass |
| The plan | One record in the audit bundle and one page drawn from it. It is given to the remediation Agent as it is | Holds a third plan |
| The remediation Agent, one or more | Prepares the plan's pull requests in their order, tries each upgrade, sorts each major upgrade by what the trial shows, and reports its pull requests back | Merges, or plans in another order than the record's |
| The owner | Merges one set of pull requests, or a part of it from the bottom. Answers what a merge cannot answer in the preferences file | Has to answer anything before the run can go on |

## The objectives

"State" says where each stands on 2026-12-28. Slice numbers are those of the
[plan's table](implementation-plan.md#the-specifications).

| # | Objective | What it means | State |
|---:|---|---|---|
| 1 | **Ongoing maintenance** | The plan is made again at every run, from the project's state of that run. No run needs the plan of an earlier one | The record of slice 01 has this property: equal evidence gives equal bytes |
| 2 | **Unattended** | Audit and the preparation of the pull requests run with nobody there. Nothing waits for an answer. The Agent merges nothing | Decided on 2026-12-28 (plan, O6). Proven in slice 12 |
| 3 | **One best plan, or two** | A project gets one recommended plan, one recommended plan with a few options, or two separate plans. Never more | The shapes of slice 01; [the three forms](#the-three-forms-of-a-plan) |
| 4 | **Merging is the approval** | The owner decides by which set of pull requests they merge. A major upgrade asks for no separate word | **Differs today:** [row 1 of the differences](#where-todays-documents-differ) |
| 5 | **Get current, not minimal** | In a recurring run the lowest release that clears an advisory rarely makes sense: the same dependency comes back. The plan prefers the latest release of the line, and a newer line where its trial holds. The minimal step is for an [urgent plan](#an-urgent-plan), or where nothing else exists | **Differs today:** row 3 |
| 6 | **No high-risk refactor by default** | A major upgrade that needs a large or risky change of the application's code is not prepared. Its dependencies stay open, are named with what the upgrade would clear, and go to the owner as the start of a follow-on specification or initiative | **Differs today:** rows 1 and 2 |
| 7 | **One page with links** | The page shows the plan and links each prepared pull request, in the order to merge, with the places to stop | The page without links is slice 03. The links need the Agent's report: slices 09 and 10 |
| 8 | **The plan is given to the Agent** | The Agent works from the plan's record and from nothing else for steps, grouping and order | Slice 04 |
| 9 | **One rule for every ecosystem** | npm, pnpm, Yarn, Python and PHP get the plan. Java joins later without a change of the shared code | Slices 01 to 03; [Java requirements](java-requirements.md) |
| 10 | **Deterministic** | Go code plans. No model plans, and no model writes a part of the page | Plan, "What the owner gets" |
| 11 | **The Remediation Framework grows with it** | The Agent's skills and the standards that it installs are extended for this process, each text approved by the owner | [Below](#skills-and-standards-of-the-remediation-framework) |

## The three forms of a plan

| The owner's words | The record's shape | What the owner sees in the morning |
|---|---|---|
| One recommended plan | `one_stack` | One stack of pull requests, merged from the bottom |
| One recommended plan with a few options | `migration_on_top`, `migration_alone` | One stack with a place to stop below the major upgrades. Beside it: forced versions and a runtime raise |
| Two separate plans | `fork` | Two stacks that share a trunk. The owner merges one of them |

- **Two plans are drawn only when they write different things.** The rule is in
  [slice 01](01-plan-record-and-order.md#the-shape-and-the-places-agree). With today's data none of seven measured
  projects has two ([measured](implementation-plan.md#what-a-e-and-f-do-together)).
- **The page names the question.** A fork usually has one big question. In the Java application that started this work it
  was the line of the framework, and with it the line of the runtime; everything else was a simple version change. The
  record lists the values that the two plans write differently, so the page says the question in plain words and not only
  "Option A or Option B". The hand-written record F1 of slice 01 is this case with other names.
- **The few options stay few:** the part with the major upgrades, the forced versions, and a runtime raise. How many pull
  requests the forced versions become is [open](#decisions-for-the-owner).

## What happens to a major upgrade

Audit knows that a step crosses a major line. It does not know what the upgrade asks of the application's code. The Agent
learns that when it tries the upgrade. So the Agent sorts, and the page shows the result after the Agent's run.

| The trial shows | The upgrade becomes | Approval |
|---|---|---|
| The application builds and its tests pass with no change of its code, or a trivial one | Part of the recommended plan | The owner merges it with the rest |
| A small refactor of low risk is needed | Plan B: the upper part of the stack, or the second stack of a fork | The owner merges that set, or stops below it |
| A large or risky refactor is needed | Not prepared. Listed as left for the owner, with what it would clear and what the trial showed | A follow-on specification or initiative |

**"No change needed" is only as good as the application's tests.** The page says for each pull request what was checked.
The measure and the limit between the second and the third row are [not decided](#decisions-for-the-owner).

## Use cases

| # | Situation | What the run does | What the owner sees |
|---:|---|---|---|
| 1 | Routine run, simple upgrades only | One recommended plan; one stack | The page, a short stack, links. Merge from the bottom |
| 2 | Some upgrades cross a major line | One stack. The upgrades inside their line below, the major upgrades on top, each sorted by its trial | A place to stop below the major upgrades, with what is still open there |
| 3 | One big question, such as a framework line that needs a newer runtime | Two stacks on one trunk. The runtime raise stands directly below the work that needs it | The question in plain words, and what each answer clears and leaves open |
| 4 | A major upgrade needs a large refactor | Prepares the rest. Names the upgrade as left for the owner | The dependency under "left for you", every run, until a follow-on takes it |
| 5 | Nothing changed since the last run | Sees that the plan is the same and opens nothing | Last run's page and pull requests, unchanged |
| 6 | The owner merged the lower part of a stack | Plans from the new state. What was merged is no longer in the plan | A shorter plan |
| 7 | New advisories or releases since the last run, with pull requests still open | Updates the open pull requests where the plan changed. Does not move a target without a gain | The same pull requests, and one line on what changed |
| 8 | A critical advisory in a core library, already exploited | [An urgent plan](#an-urgent-plan): only the steps that clear it, in one pull request | One pull request to merge today |
| 9 | A project of the repository cannot be audited or placed | Says so for that project. The other projects keep their plans | The reason on the page, and a failed check before the run where a tool is missing |
| 10 | The owner answered a standing question in the preferences file | Follows the answer and cites it | Pull requests without the question |
| 11 | A target failed in an earlier run | Does not plan the same target again | The failed target, named |

## A run every night or every week

| What recurring runs need | State |
|---|---|
| Each run plans from the state of that run | Holds: Audit reads the project as it is |
| A run in which nothing changed is seen, and costs no pull request | The record gives equal bytes for equal evidence (slice 01, proven on bundles in slice 02). The Agent's side is not specified |
| The same step keeps its name from run to run | Holds in the record: an ID comes from the dependency and its file, not from a position |
| A new run updates the open pull requests and opens no second set | Slice 10 says it for the plan's own pull request. **Not specified** for the pull requests of the stack |
| A target is not moved under an open pull request without a gain | **Not specified.** Today's rule is about choosing between two releases, not about an open pull request |
| A dependency that was left for a follow-on is listed at every run and not tried again | **Not specified.** The list of failed targets (slice 11) holds failures, not decisions to leave something |
| The page says what changed since the last run | **Not specified.** Proposed: one line, no new section |
| A tool upgrade between two runs is no fault | Holds for the record: another build is a notice ([decision R](implementation-plan.md#the-list)) |
| A schedule starts Audit and then the Agent, and a check before the run fails loudly when a project would not be audited | **Not specified.** On 2026-12-28 a run of a PHP sample first reported the project as not audited, exit 3: its package manager stood in a folder that Audit does not trust |

## An urgent plan

Proposed, not specified. A second **kind** of plan, and no second planner.

- **When:** an advisory that Audit marks as known to be exploited, or one that the owner names.
- **What:** only the steps that clear that advisory, each at the lowest release that clears it, in one pull request. This is
  the one case where the minimal step is right: the change is small and can be merged the same day.
- **The one exception:** it may take a release that is younger than the waiting period, with a clear mark. For npm, pnpm
  and Yarn the waiting period is 24 hours by default, and the ordinary plan keeps it: the newest release every night is
  also the one that nobody has looked at yet.
- **Same machinery:** the same record, the same function and the same page. What differs is which steps the planner gives.

Two kinds, maintenance and urgent, and no third.

## Where today's documents differ

Each row is work to do. None is done by this page.

| # | Today | The owner's direction | Who changes it |
|---:|---|---|---|
| 1 | [The owner's decisions, D-1](../../agent/owner-decisions.md#the-entries-d-1), "Migration across a major line": without an answer the Agent prepares every migration as a draft marked "needs your word". A limit of size applies only after the first measured migrations set one, and none is set | A major upgrade asks for no word. It is sorted by its trial into the recommended plan, plan B, or left for the owner | The build of `owner-decisions.md`, with the owner's approval of the changed text. Until then the page of slice 03 says what the Agent does today |
| 2 | No measure and no limit says what a "high-risk refactor" is. Audit has a hint that a change of the code is likely, unlikely or unknown, from its scan of usage, for npm, pnpm and Yarn only | The Agent does not take one on | A decision of the owner, then the same build |
| 3 | [Decision A](implementation-plan.md#the-list), confirmed on 2026-12-28: Option B is today's plan, the nearest line that clears. Audit's search aims at clearing advisories; being current is not one of its goals ([how a route is chosen](../../../../docs/audit/how-it-works.md#how-a-route-is-chosen)) | Prefer getting current over the minimal step | Slice 07, which builds the second evaluation. It first measures on the samples how often today's target is already the latest of its line |
| 4 | The record named a unit's marks `needs_word` | The record states the fact; whether a mark asks for the owner's word is policy | Done in slice 01: the field is `marks`. Specification 03 and `owner-decisions.md` still use the old name and change with their builds |
| 5 | Specification 03 prints, beside a major upgrade, that the Agent does not ask before it prepares one | That sentence describes what is now wanted | Slice 03, at its build |
| 6 | The record has one planned pull request for each forced version: 36 in one sample, 20 in another | Not many | [Decision J](implementation-plan.md#the-list), before slice 04 |
| 7 | The page is drawn before any pull request exists, and no specification asks for links to them | The page links each pull request | Slices 09 and 10: an explicit requirement |
| 8 | The Agent prepares two stacks only from slice 06 on. "Two worktrees" is written nowhere | Two sets may be prepared side by side | Slice 06. Two stacks exist only for a fork |
| 9 | No urgent plan | [An urgent plan](#an-urgent-plan) | A specification of its own, proposed after slice 07 |
| 10 | Nothing says how a dependency that was left becomes a follow-on specification | The owner works it as a follow-on | The plan's pull request (slice 10) carries the list. The form of the follow-on is open |
| 11 | [The public page on the flow](../../../../docs/dependency-remediation-flow.md) does not mention a plan | — | Each slice changes the guide of what it changes; slice 03 adds the plan guide |
| 12 | A bundle that an older build wrote can be refused by the replay, and the Agent then refuses it whole ([issue 889](https://github.com/zazzcode/zazzles/issues/889)) | A recurring run uses the bundle of its own run, so it is not affected. A plan from an older bundle is | The issue |

## Decisions for the owner

New with this page. Each has the lead's recommendation. The list of the plan gets a row for each when this page merges.

| # | Decision | Recommendation |
|---:|---|---|
| 1 | What makes a refactor too large or too risky to prepare, and who measures it | The Agent measures after its trial: the number of the application's files that it had to change, and whether the tests that cover them pass. A provisional limit, set by the owner as a number, until measured migrations give a better one. `owner-decisions.md` already has the answer "prepare the migration up to a size"; it becomes the rule without an answer |
| 2 | Do a forced version and a runtime raise still ask for the owner's word? | Yes. A library's publisher says that it does not accept the forced version, and a runtime raise changes where the application runs. Both stay marked drafts. Only the major upgrade changes |
| 3 | How many pull requests for forced versions (decision J of the plan) | One for the forced versions of each part of the plan. That changes the wording of D-1 |
| 4 | What Option B prefers (decision A of the plan, reopened) | Keep today's plan for this baseline. Decide in specification 07, after its measurement |
| 5 | Is the urgent plan built, and when | Yes, as a small specification after slice 07 |
| 6 | What a run does with an open stack when the plan changed | Update in place where the step is the same; close a pull request whose step left the plan, with one line of why. Never open a second set |

## Skills and standards of the Remediation Framework

The Agent's guidance is text that ships to the owner's projects, under `agent/assets/` and `agent/install/`. Each change of
it needs the owner's approval of the exact text. A specification proposes the text; the build installs it.

| Needed for | What the Agent's guidance must say | Proposed in |
|---|---|---|
| Objective 8 | The plan's record is the plan: steps, grouping and order come from it | Specification 04 |
| Objectives 4 to 6 | How a major upgrade is tried and sorted, what "no change needed" must show, and when to stop and leave it | The build of `owner-decisions.md` |
| Objective 3 | How two stacks are prepared and named, and that only one is merged | Specification 06 |
| Objective 7 | What the Agent reports back so that the page can link its pull requests | Specifications 09 and 10 |
| Recurring runs | What to do with open pull requests of an earlier run, and with a left or failed target | Specifications 10 and 11 |
| An urgent plan | One pull request, the minimal step, the mark for a young release | Its own specification |

## Not in this initiative

Recorded so that it is not lost. None of it is planned, specified or built here.

| Future functionality | What it would be | Why not now |
|---|---|---|
| **Repair before a fixed release exists** | For a critical advisory without a patch: change the application's own code so that it no longer uses the vulnerable library, or no longer calls the vulnerable function of it | The owner, 2026-12-28: document it, and do not take it on in this initiative. It is a change of source code and not of a dependency's version, so it needs evidence that this series does not have: where the application calls the library, and which function the advisory is about. The plan of this series has no step for it; a dependency without a fixed release stays open and is named |
| **Getting current as a goal of Audit's search** | The search prefers a newer line for its own sake, also where no advisory asks for it | Objective 5 is taken up in slice 07 as far as the advisories go. A search for freshness alone is a larger change of Audit |
| **Java** | A plan for Maven and Gradle projects | Paused on 2026-12-28. The [requirements](java-requirements.md) keep the structure ready |
