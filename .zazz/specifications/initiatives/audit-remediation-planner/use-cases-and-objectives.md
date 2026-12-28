# Dependency remediation: use cases and objectives

[Initiative](index.md) · [Implementation plan](implementation-plan.md) · 2026-12-28 · Dependency Audit and the
Remediation Framework

**Requirements and use cases. No contract, and nothing here is built by this page.** It records the owner's direction of
2026-12-28, given while slice 01 was built, in one place and in order. Where a merged document says something else,
[the table of differences](#where-todays-documents-differ) names the document and the slice that changes it. Until that
slice, the merged document holds for what the tools do.

**Whose words.** A sentence marked *Owner* gives the owner's direction. A sentence marked *Lead*, "proposed" or
"recommendation" is the reading or the proposal of the lead who wrote this page, and nobody decided it.
"Holds" is said only of what is built or merged; a target that nothing builds yet says "not specified" or names its slice.

[Motto](#the-motto) · [Objective](#the-objective) · [Who does what](#who-does-what) · [Objectives](#the-objectives) ·
[Forms](#the-forms-of-a-plan) · [Major upgrades](#what-happens-to-a-major-upgrade) ·
[Use cases](#use-cases) · [Recurring runs](#a-run-every-night-or-every-week) · [Urgent plan](#an-urgent-plan) ·
[Differences](#where-todays-documents-differ) · [Decisions](#decisions-for-the-owner) ·
[Skills and standards](#skills-and-standards-of-the-remediation-framework) · [Not in this initiative](#not-in-this-initiative)

## The motto

*Owner:* **"Flexible but not overly complex."** It is the motto for the remediation planner.

*Lead, proposed as the way to apply it:* a specification that adds an option, a mode or a kind of plan says which
use case below needs it.

## The objective

*Owner.* A production application is never repaired once. Its dependencies are checked every night or once a week, as
ongoing maintenance. Audit runs; from its report and its data a dependency remediation plan is made; the plan is given
to the remediation Agent, one or more; the Agent prepares the plan as stacked pull requests, with nobody attending. In
the morning the owner reviews and merges. The plan's page links the pull requests, so that the owner can step through
them. **Which set of pull requests the owner merges is the approval.**

```text
schedule ──> Audit runs ──> the plan (a record and a page) ──> the remediation Agent prepares stacked pull requests
                                                                        │
              the owner, in the morning: reads the page, follows its links, merges one set ──> the next run sees the result
```

## Who does what

| Who | Does | Never does |
|---|---|---|
| Dependency Audit | Reports what is affected. Makes the plan from its own saved data, by Go code | Judges whether the application builds or its tests pass |
| The plan | One record in the audit bundle and one page drawn from it. It is given to the remediation Agent | Holds more than two plans for a project |
| The remediation Agent, one or more | Prepares the plan's pull requests, tries each upgrade, and reports its pull requests back | Merges |
| The owner | Merges one set of pull requests, or a part of it from the bottom. Answers what a merge cannot answer in the preferences file | Has to answer anything before the run can go on |

## The objectives

"State" says where each stands on 2026-12-28. Slice numbers are those of the
[plan's table](implementation-plan.md#the-specifications).

| # | Objective | What it means | State |
|---:|---|---|---|
| 1 | **Ongoing maintenance** | *Owner:* it is never one-and-done for a production application; the check runs every night or once a week | Audit reads the project as it is at each run. What a run needs to know of the run before it is [not specified](#a-run-every-night-or-every-week) |
| 2 | **Unattended** | *Owner:* Audit and the creation of the stack of pull requests run unattended over night; the owner reviews and merges in the morning | Decided on 2026-12-28 ([plan](implementation-plan.md#what-is-decided), O6). Proven in slice 12 |
| 3 | **Not many plans** | *Owner:* one recommended plan, or one recommended plan with a few options, or two separate plans | The shapes of slice 01; [the forms](#the-forms-of-a-plan). **Differs today:** row 9 |
| 4 | **Merging is the approval** | *Owner:* a major upgrade with high benefit, one that gets the application more current so that fewer piecewise repairs follow, is the best plan when it needs no rework or refactor, and a plan B when it needs a refactor. It asks for no separate approval: the approval is which set of pull requests the owner merges | **Differs today:** [rows 1, 4, 5, 6, 8 and 12 of the differences](#where-todays-documents-differ) |
| 5 | **Not the minimal step** | *Owner:* with a recurring run it will rarely make sense to do the minimal version bump, unless that is all that is available or an immediate zero-day is patched | Inside a line Audit's rule already takes the highest compatible release ([the guide](../../../../docs/audit/reference/rules/planning.md#highest-compatible-target); the plan notes [one exception](implementation-plan.md#found-on-the-way)). **What differs** is the choice of a newer line: rows 3, 6 and 7 |
| 6 | **No high-risk refactor by default** | *Owner:* the default is not to take on high-risk, complex refactors in the plan. Those dependencies stay unresolved for the owner to review and to work as a follow-on specification or initiative | **Differs today:** rows 1, 2, 4 and 14 |
| 7 | **One page with links** | *Owner:* the plan's page links the pull requests, for the owner to step through, review and merge | The page without links is slice 03. The links need the Agent's report: slices 09 and 10, where no specification asks for them yet (row 10) |
| 8 | **The plan is given to the Agent** | *Owner:* the plan is given to the remediation Agent or Agents, which implement it, possibly in two worktrees, as stacked pull requests | Slice 04 for steps, grouping and order; slice 06 for two stacks. **Differs today:** rows 4 and 11 |
| 9 | **One rule for every ecosystem** | npm, pnpm, Yarn, Python and PHP get the plan. Java joins later without a change of the shared code | Decided (plan, O1 and O2). Slices 01 to 03; [Java requirements](java-requirements.md) |
| 10 | **Deterministic** | Go code plans. No model plans, and no model writes a part of the page | [Initiative](index.md#what-the-owner-gets) |
| 11 | **The Remediation Framework grows with it** | *Owner:* skills and standards for the Remediation Framework are built, to improve and extend what it can do | [Below](#skills-and-standards-of-the-remediation-framework) |

## The forms of a plan

| The owner's words | The record's shape | What the owner sees in the morning |
|---|---|---|
| One recommended plan | `one_stack` | One stack of pull requests, merged from the bottom |
| | `migration_alone` | One stack too, in which no ordinary step is common: all of them stand in Option B. As a rule nothing stands below it to stop at |
| One recommended plan with a few options | `migration_on_top` | One stack with a place to stop below the major upgrades |
| Two separate plans | `fork` | Two stacks that share a trunk. The owner merges one of them |
| — | `none` | No plan, with the reason |

- *Owner:* where a plan has two legs, one is the more conservative and the other the more aggressive in getting the
  application up on new versions of its dependencies. *Lead:* today's Option B is the nearest line that clears an
  advisory, which is less than that (row 3, decision 4).
- **Beside any plan** can stand forced versions and a runtime raise. The measured PHP sample is one stack with a raise
  beside it.
- **Two plans are drawn only when each has an ordinary step that the other lacks.** The rule is in
  [slice 01](01-plan-record-and-order.md#the-shape-and-the-places-agree). With today's data none of seven measured
  projects has two ([measured](implementation-plan.md#what-a-e-and-f-do-together)).
- **The big question.** *Owner:* in the Java application the only big question was the line of the framework and of the
  runtime, and all the rest were simple version changes. The hand-written record F1 of slice 01 is this case with other
  names. Where the two plans write one value differently, the record lists that value, and the page can say the question in
  plain words (*Lead:* a requirement for slice 03). A fork can also differ in steps that write different values; the page
  then names what each plan has that the other lacks.
- **How many pull requests the forced versions become** is [open](#decisions-for-the-owner).

## What happens to a major upgrade

*Owner:* one with high benefit is the best plan when it needs no rework or refactor, a plan B when it needs one, and
not taken on when the refactor is high-risk and complex.

Audit knows that a step crosses a major line. It does not know what the upgrade asks of the application's code. A trial
shows that. *Lead, proposed:* a major upgrade of high benefit is tried (decision 1 says what that is), the Agent sorts it
by its trial, and the page shows the result after the Agent's run.

| The trial shows | The upgrade becomes | Approval |
|---|---|---|
| The application builds and its tests pass with no rework | Part of the recommended plan | The owner merges it with the rest |
| A refactor of low risk is needed | Plan B | The owner merges that set, or the other |
| A high-risk, complex refactor is needed | Not prepared. Left for the owner, with what it would clear | A follow-on specification or initiative |

Open, and not decided:

- **What "high benefit" is measured by,** and what separates the second row from the third
  ([decision 1](#decisions-for-the-owner)).
- **How the sorting meets the record.** The record puts the ordinary steps of Option B into one planned pull request, or
  into two when some wait for a runtime ([slice 01, R5 and R6](01-plan-record-and-order.md#d-3--the-one-function)). Three
  major upgrades with three outcomes need that unit split, one step moved and one left out. Who regroups, and in which
  record the result stands, is not specified (decision 7).
- **"No rework needed" is only as good as the application's tests.** *Lead, proposed:* the page says for each pull request
  what was checked.

## Use cases

**The column "What the run does" is the target as the lead reads the direction.** A case that rests on a decision that is
open names it. What exists today stands in [the next table](#a-run-every-night-or-every-week) and in
[the differences](#where-todays-documents-differ).

| # | Situation | What the run does | What the owner sees |
|---:|---|---|---|
| 1 | Routine run, simple upgrades only | One recommended plan; one stack | The page, a short stack, links. Merge from the bottom |
| 2 | Some upgrades cross a major line | The upgrades inside their line below, the major upgrades on top, each sorted by its trial (decisions 1 and 7) | A place to stop below the major upgrades, with what is still open there |
| 3 | One big question, such as a framework line that needs a newer runtime | Two stacks on one trunk. The runtime raise stands directly below the work that needs it. How often there are two stacks rests on decision 4 | The question in plain words, and what each answer clears and leaves open |
| 4 | A major upgrade needs a high-risk refactor | Prepares the rest. Names the upgrade as left for the owner (decision 1) | The dependency under "left for you", at every run, until a follow-on takes it |
| 5 | Nothing changed since the last run | Sees that the steps are the same and opens nothing (not specified; proposed for slice 10) | Last run's page and pull requests |
| 6 | The owner merged the lower part of a stack | Plans from the new state | A shorter plan |
| 7 | New advisories or releases since the last run, with pull requests still open | Updates the open pull requests where the plan changed (decision 6) | The same pull requests, and what changed |
| 8 | A critical zero-day in a core library | [An urgent plan](#an-urgent-plan), proposed (decision 5) | One pull request to merge today |
| 9 | A project of the repository cannot be audited or placed | Says so for that project. The other projects keep their plans | The reason on the page |
| 10 | The owner answered a standing question in the preferences file | Follows the answer and cites it | Pull requests without the question |
| 11 | A target failed in an earlier run | Does not plan the same target again (slice 11) | The failed target, named |
| 12 | The owner closed a pull request without merging it | **Open:** when merging is the approval, closing is a likely refusal (decision 8) | — |
| 13 | The owner merged one stack of a fork | **Open:** what becomes of the other stack (decision 6) | — |
| 14 | A run stops midway, with some pull requests open and nobody there | The Agent's card `recovery.md` under `agent/assets/remediate/references/` ("Resume an unsigned run") has the rule today: read the work record, list the branches and drafts, run the checks of each unit again, and go on with the first unfinished one; without a record, take the state from the branches and drafts. **Open:** what holds when the next run starts from a new Audit run of another night, whose plan can differ (slice 12) | — |
| 15 | An advisory has no fixed release | The dependency stays open and is named | The dependency under what is left open. Repairing it in the code is [not in this initiative](#not-in-this-initiative) |

## A run every night or every week

| What recurring runs need | State |
|---|---|
| Each run plans from the state of that run | Holds: Audit reads the project as it is |
| A run in which nothing changed is seen, and costs no pull request | **Not specified.** Equal bytes are promised for a run and its replay of the same evidence (slices 01 and 02). Two runs of different nights differ in bytes also when no step changed: the record names the revision and the build, and from slice 03 on the time at which the evidence was assessed. So two runs must be compared by their steps, targets and order. *Lead, proposed:* slice 10 owns it |
| The same step keeps its name from run to run | In part ([slice 01, how IDs are made](01-plan-record-and-order.md#d-1--the-record)). The ID of a row comes from its manifest and its name. A step from a plan action has the action's word and its location, and a member of a set has the set in its ID; both change when Audit chooses another kind of action for the same package |
| A new run updates the open pull requests and opens no second set | The plan's outline says it for the plan's own pull request (slice 10). **Not specified** for the pull requests of the stack |
| A target is not moved under an open pull request without a gain | **Not specified,** and "a gain" is not defined. When a newer release counts as one, an open pull request can move every night |
| A dependency that was left for a follow-on is listed at every run and not tried again | **Not specified.** The list of failed targets (slice 11) holds failures, not decisions to leave something |
| What a run remembers of earlier runs, and where | **In part.** Places that a document names today: the preferences file on the default branch and on the branch of the plan's open pull request, and the comments on that pull request ([the owner's decisions, D-3](../../agent/owner-decisions.md#the-pull-request-of-the-plan-d-3)); the Agent's work record (`recovery.md`); the list of failed targets (slice 11, not built). **Not specified:** which of them holds a line on what changed, a dependency that was left, and a refusal by closing |
| The page says what changed since the last run | **Not specified.** *Lead, proposed:* one line, no new section |
| A tool upgrade between two runs is no fault | Decided for the record: another build is a notice ([decision R](implementation-plan.md#the-list)). Built in slice 02 |
| A schedule starts Audit and then the Agent, and a check before the run fails loudly when a project would not be audited | **Not specified.** On 2026-12-28 a run of a PHP sample reported the project as not audited until its package manager and its runtime stood in folders that Audit trusts |

## An urgent plan

*Owner:* there may be separate plan logic for a critical zero-day in a core library, and patching an immediate zero-day is
where the minimal step is right.

*Lead, proposed, not specified.* A second kind of plan, and no second planner:

- **What:** only the steps that clear that advisory, each at the lowest release that clears it, in one pull request, so that
  the change is small and can be merged the same day.
- **When:** the owner's conditions are "critical", "zero-day" and "a core library". A trigger that a run can read is not
  decided. Audit marks an advisory that is known to be exploited; which library is "core" is saved nowhere.
- **What exists already.** A release must be older than a waiting period, 24 hours by default. Audit applies it for npm,
  pnpm and Yarn. For Python and Composer Audit applies none, so its own target can be too young; the Agent's card
  `cooldown.md` under `agent/assets/remediate/references/` has the Agent keep the limit in every package manager's
  commands. The same card ("When the only fix is younger") already has a rule for a fix that is younger than the limit, in
  any run. An urgent plan adds the limit to one advisory and
  the minimal step; it does not add the exception.
- **Same machinery:** the same record, the same function and the same page. What differs is which steps the planner gives.
- **Open:** whether a run with an urgent plan also makes the maintenance plan, how the urgent pull request stands to an
  open stack that holds the same step, and how the two are counted against "not many plans" (decision 5).

## Where today's documents differ

Each row is work to do. None is done by this page.

| # | Today | The owner's direction | Who changes it |
|---:|---|---|---|
| 1 | [The owner's decisions, D-1](../../agent/owner-decisions.md#the-entries-d-1), "Migration across a major line": without an answer the Agent prepares every migration as a draft marked "needs your word". A limit of size applies only after the first measured migrations set one, and none is set | Objectives 4 and 6 | The build of `owner-decisions.md`, with the owner's approval of the changed text |
| 2 | No measure and no limit says what a high-risk refactor is. Audit's digest has a hint for a code change, for npm, pnpm and Yarn: "likely" when a step crosses a major line, "unlikely" inside the line, else "unknown". It says that a step is a major upgrade, and nothing about the size of a refactor | Objective 6 | A decision of the owner (decision 1), then the same build |
| 3 | [Decision A](implementation-plan.md#the-list): Option B is today's plan, the nearest line that clears. The owner confirmed it on 2026-12-28, before this direction; the plan's list on `stage` still says that none is decided. How a release is chosen stands in the guide ([how a route is chosen](../../../../docs/audit/how-it-works.md#how-a-route-is-chosen), [highest compatible target](../../../../docs/audit/reference/rules/planning.md#highest-compatible-target)): a new major line is never chosen to be more current | Objective 5, and the more aggressive leg of [the forms](#the-forms-of-a-plan) | Slice 07, which builds the second evaluation (decision 4) |
| 4 | The Agent's card `strategy.md` under `agent/assets/remediate/references/` ("Choose the major version before you build the stack") already tries a major upgrade against a higher version and compares the rework. It also says not to stop at the row's target | Objectives 4, 6 and 8: the sorting has three outcomes, and the Agent takes its steps from the record | The build of `owner-decisions.md`, and slice 04 for the record as the plan |
| 5 | Specification 03 lists a migration under "Needs your word" on the page, and prints beside it that the Agent does not ask before it prepares one and that its pull request does not carry the mark ([D-3](03-page-stage-1.md#d-3--the-page-section-by-section)) | Objective 4 | Slice 03, at its build |
| 6 | Specification 03's rule for the recommendation ([D-6](03-page-stage-1.md#d-6--the-recommendation)) decides by what clears advisories: "Stop at the first place" when the migration is credited with nothing, and Option A for a tie in a fork | Objectives 4 and 5: being more current is a benefit too | Slice 03, at its build, or the owner (decision 4) |
| 7 | Audit's search aims at clearing advisories | Objective 5 | Decision 9: whether a search for currency is part of this series |
| 8 | In slice 01 as built (#890, not merged) the unit's field is `marks`; it was `needs_word`. Specification 01 on `stage` and specification 03 have the old name. `owner-decisions.md` has the phrase "needs your word", which is the policy | Objective 4: the record states the fact; which mark asks for a word is policy | Slice 01 for the field; slice 03 for its page |
| 9 | The record has one planned pull request for each forced version: 36 in one sample, 20 in another | Objective 3 | [Decision J](implementation-plan.md#the-list), before slice 04 (decision 3) |
| 10 | The page is drawn before any pull request exists, and no specification asks for links to them | Objective 7 | Slices 09 and 10: an explicit requirement |
| 11 | The Agent's card `stack.md` in the same folder ("Compare mutually exclusive options") already prepares Option A and Option B as sibling drafts or stacks, titled "merge only one stack", and says never to close the unselected pull request. "Two worktrees" is written nowhere | Objective 8 | Slice 06 adds the check of place and option. Decision 6 for the unselected stack |
| 12 | By D-1, work that stands on a marked runtime raise carries the raise's mark. A major upgrade that needs the raise would so still ask for a word | Objective 4 | Decision 2 |
| 13 | No urgent plan | [An urgent plan](#an-urgent-plan) | A specification of its own (decision 5) |
| 14 | Nothing says how a dependency that was left becomes a follow-on specification | Objective 6 | The plan's pull request (slice 10) carries the list. The form of the follow-on is open |
| 15 | [The public page on the flow](../../../../docs/dependency-remediation-flow.md) does not mention a plan | — | Each slice changes the guide of what it changes; slice 03 adds the plan guide |
| 16 | A bundle that an older build wrote can be refused by the replay, and the Agent then refuses it whole ([issue 889](https://github.com/zazzcode/zazzles/issues/889)) | A recurring run uses the bundle of its own run. A plan from an older bundle is affected | The issue |

## Decisions for the owner

Each has the lead's recommendation. None is decided. Decisions 3 and 4 are rows J and A of the
[plan's list](implementation-plan.md#the-list); the others are new, and the list gets a row for each when this page merges.

| # | Decision | Recommendation |
|---:|---|---|
| 1 | What "high benefit" is, what makes a refactor too large or too risky to prepare, and who measures it | **Benefit,** a first proposal only: a major upgrade has high benefit when it clears something that stays open without it, or when it leaves a line whose security support ends within twelve months, which is the test that `strategy.md` uses today. One with neither is not prepared for its own sake. **Rework:** the Agent measures after its trial: the number of the application's files that it had to change, and whether the tests that cover them pass. A provisional limit, set by the owner as a number. `owner-decisions.md` has the answer "prepare the migration up to a size"; it becomes the rule without an answer |
| 2 | Do a forced version and a runtime raise still ask for the owner's word, and does a major upgrade that stands on a raise carry the raise's mark? | A forced version and a raise stay marked: a library's publisher says that it does not accept the forced version, and a raise changes where the application runs. And yes: a major upgrade that stands on a raise carries the raise's mark, so row 12 stays as it is, and the page says that the mark comes from the raise |
| 3 | How many pull requests for forced versions (row J) | One for the forced versions of each part of the plan. That changes the wording of D-1 |
| 4 | What Option B prefers, and what the page recommends (row A, reopened) | Three parts. **Inside a line** nothing is to decide: the highest compatible release is the rule. **A newer line:** keep today's Option B, the nearest line that clears, for this baseline. That stays below the more aggressive leg that the owner described, and a real choice between two stacks then stays rare: none of seven measured projects has one, and two would have one with an Option B that clears the most ([measured](implementation-plan.md#what-a-e-and-f-do-together)). Specification 07, which builds the second evaluation, decides whether Option B goes to a newer line, after it measured on the samples what a newer line clears and what it costs. Until then the look at a newer line stays where it is today, with the Agent: `strategy.md` has it try the newest release of the newest supported line and take the higher version when the rework is similar. Slice 04 must keep that when the record becomes the plan, as the Agent's sorting (decision 7). **The page's rule** (specification 03, D-6): slice 03 keeps it as a rule about advisories and says so in its sentences. Where it says to stop, it says that being more current is a benefit that the rule does not count |
| 5 | Is the urgent plan built, when, and how does it stand beside the maintenance plan | A small specification after slice 07. One urgent pull request beside the maintenance plan, which leaves that step out. It is a kind of its own and is not counted as a third plan |
| 6 | What a run does with open pull requests when the plan changed, and with the other stack of a fork after one was merged | Update in place where the step is the same. Never open a second set. For a pull request whose step left the plan, and for the unselected stack: one line on the pull request, and it stays open for the owner to close, as `stack.md` asks today |
| 7 | How the Agent's sorting of major upgrades changes the record's planned pull requests | The record stays as Audit wrote it. The Agent records its sorting in its notes record (slice 09), and the page's second stage draws it |
| 8 | Is a pull request that the owner closed a refusal that later runs remember | Yes, for that target, until the owner says otherwise in the preferences file. One rule says when a closing is no refusal: the Agent's own text asked for it, or another pull request took its place. That covers the unselected one of two options or stacks, a pull request whose step left the plan (decision 6), and a draft that smaller slices replaced. Their targets can be planned again |
| 9 | Is a search that prefers a newer line for its own sake, also where no advisory asks for it, part of this series | No: a later initiative. Within this series objective 5 is met as far as the advisories go, and by the sorting of major upgrades |

## Skills and standards of the Remediation Framework

The Agent's guidance is text that ships to the owner's projects, under `agent/assets/` and `agent/install/`. Each change of
it needs the owner's approval of the exact text. A specification proposes the text; the build installs it.

| Needed for | What the Agent's guidance must say | Proposed in |
|---|---|---|
| Objective 8 | The plan's record is the plan: steps, grouping and order come from it | Specification 04 |
| Objectives 4 to 6 | How a major upgrade is tried and sorted, what "no rework needed" must show, and when to stop and leave it | The build of `owner-decisions.md`; `strategy.md` |
| Objective 3 | How two stacks are prepared and named, and that only one is merged | Specification 06; `stack.md` |
| Objective 7 | What the Agent reports back so that the page can link its pull requests | Specifications 09 and 10 |
| Recurring runs | What to do with open pull requests of an earlier run, and with a left, a closed or a failed target | Specifications 10 and 11 |
| An urgent plan | One pull request, the minimal step | Its own specification; `cooldown.md` |

## Not in this initiative

| Future functionality | What it would be | Who left it out |
|---|---|---|
| **Repair before a fixed release exists** | For a zero-day without a patch: rework the application's code so that it no longer uses the vulnerable library, or the specific function of it | The owner, 2026-12-28: document it, and do not take it on in this initiative. *Lead:* it is a change of source code and not of a dependency's version, and the plan of this series has no step for it; such a dependency stays open and is named (use case 15) |
| **Java** | A plan for Maven and Gradle projects | The owner, 2026-12-28 ([plan](implementation-plan.md#what-is-decided), O1). The [requirements](java-requirements.md) keep the structure ready |
