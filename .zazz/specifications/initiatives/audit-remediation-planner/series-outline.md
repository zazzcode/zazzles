# Audit remediation planner: outline of the series

**Proposed on 2026-12-27, revised on 2026-12-28 for the owner's change of scope. The owner has not approved it.** For
the [initiative](index.md). It follows [the proposal](../../../proposals/remediation-plan-for-the-owner.md) and its
review of 2026-12-27, which is kept with the session's notes and is not tracked. File names are proposals. No size is
estimated: each specification gets its estimate from a trial diff just before it is written. The pull requests that
build the series follow the size settings of Zazzles itself (`pull_request_size` in `.zazz/settings.yaml`).

**What the revision changed.** The series ships the plan for npm, pnpm, Yarn, Python and PHP. No specification builds
or tests anything for Maven or Gradle. Java is held as [requirements on the structure](java-requirements.md) and
tested with one record written by hand. The page made by hand for verademo stays a mockup, and no generator has to
reproduce it.

## Before the series

| What | Why first | State |
|---|---|---|
| The specification `agent/owner-decisions.md` | The page shows held decisions with its entries | Merged (#761). Not built |
| The card change "an option may be a stack; aim 50 files" | Without it a stack of an option contradicts the card | Merged (#754) |
| An independent review of the proposal, by a reviewer that did not write it | Four reviews of the Java plan pages each found a flaw of a new kind after the design was written | Not done |
| The owner's answers to questions 1 to 5 of the proposal | They fix the place of a runtime unit, the shapes, the definition of the options and the unit of the numbers | Open |
| Which specifications release 1.0.0 needs | It decides where the series may stop for the release | Open. [A proposal](#what-release-100-needs) is below |

Audit's report for the three Java samples was a condition of 2026-12-27. It is met: a baseline was made from `stage`.
It is no longer a condition, because the series generates nothing for Java.

## The specifications, in the order to write them

| # | Specification | Delivers | Needs first |
|---:|---|---|---|
| 0 | No specification: **a measurement on saved bundles** | For one npm, one PHP and one Python plan: the places and the units, derived by hand. Whether the saved evidence gives what the steps inside the line clear alone. Which of the five shapes each plan has, and whether any shipped ecosystem gives a fork. A page of results under `.zazz/evaluation/` | Nothing. It reads saved bundles, with no network |
| 1 | `01-plan-record-and-order.md` · The record of a plan and the order of its pull requests | The types and one function in Go: steps in; places, shape and units out. The closed set of reasons for "open", each with where to look. The balance check: a step without a place fails. Tests on saved bundles of three shipped ecosystems, and on the record written by hand that holds rows 1 to 8 of the [requirements](java-requirements.md#the-record-of-a-plan) | 0 |
| 2 | `02-compatible-plan.md` · What Option A alone clears, for an engine that makes one plan | For npm, pnpm, Yarn and PHP: the counts after the steps inside the line, by a second judgment of the saved evidence. If the measurement shows that this needs a new search, it stops and asks the owner | 0, 1 |
| 3 | `03-page-stage-1.md` · The page from a saved bundle | A command that draws the page, with no script and no network. Pages for an npm sample, a PHP sample, a Python sample and a project without a plan, with the sections, order, labels and colors of the accepted page. The page of a fork only if step 0 found one | 1; questions 6, 8, 9, 10 |
| 4 | `04-held-decisions.md` · What a merge cannot answer, on the page | The data block of the preferences file is read. Each held decision shows its entry, the fallback and the exact line. A block that cannot be read counts as "not decided" | 3; the reading of the preferences block, which `owner-decisions.md` specifies and nobody has built |
| 5 | `05-agent-notes.md` · The Agent's notes and stage 2 | The notes record. A note that contradicts Audit's record is refused. The page is drawn again, and each version is kept with what changed | 3; the owner's approval of what the Agent must record |
| 6 | `06-plan-pull-request.md` · The plan's pull request | Its text from the same records: the decisions, the tree as text, the held decisions. Where the page stands in it, and how a new version updates it | 4, 5; question 7 |
| 7 | `07-failed-target.md` · A failed target goes back to the planner | The list of failed targets as an input of a run, for every planner. Two tries for one value. Replay gives equal bytes | 1 |
| 8 | `08-agent-builds-the-stacks.md` · The Agent works from the units | The Agent's intake reads places and units, and its check of a stack knows an option. The texts, each with the owner's approval: the card for the plan's pull request, the rule of two options stated once, the guide for the owner | 1, 5, 6; the review of the framework's documents |
| 9 | `09-unattended-rounds.md` · Proof with nobody attending | Rounds with a fresh agent on scratch copies of one npm, one PHP and one Python sample. The cases that must fail. The gate before the texts of 8 are merged | All above |

**Java joins after release 1.0.0, without a specification of this series.** The
[Java series](../../audit/38-java-remediation/README.md) is paused. When it resumes, it supplies plan A and plan B
for a Maven project as rows of the record of specification 1
([how Java joins later](java-requirements.md#how-java-joins-later)).

## What release 1.0.0 needs

**A proposal. The owner has not decided it.** The series can stop after any row below and leave something that works.

| Stop after | What a user of release 1.0.0 has | What is missing |
|---:|---|---|
| 3 | The plan's page for an npm, pnpm, Yarn, PHP or Python project, made by a command from a saved run. It shows the order of the pull requests, the two places to stop and what each clears | The page does not show the owner's standing answers. The Agent does not read the plan's units |
| 4 | The same, with each held decision and the line that answers it | The Agent still builds its stack as today |
| 6 | The plan as a pull request that the owner can answer in | The Agent's notes at stage 2 are needed for it, so 5 comes with it |
| 9 | The Agent builds the pull requests from the plan's units in a run that nobody attends, and the rounds prove it | Nothing of this series |

**Recommended: stop after 4 for the release, and build 5 to 9 after it.** Rows 0 to 4 change no existing output of
Audit and no behavior of the Agent, so they carry little risk for a release. Rows 5 to 9 change what the Agent does,
and row 9 is their proof.

## The first pull request

**Specification 1, with its code.**

- It needs nothing that is not built. It reads plans that Audit saves today.
- It changes no output and no existing test: a new function, new tests, fixtures from saved bundles.
- It proves "one rule for every ecosystem" on npm, PHP and Python, and on the record written by hand, before a page
  is drawn. If the rule does not hold, it shows here, where a change is cheap.
- The page, the plan's pull request and the Agent all read what it makes. Without it each would work out the units in
  its own way.

Step 0 comes before it and is no pull request. If step 0 shows that the saved plans do not give a place for every
step, specification 1 is written for what they do give, and the rest is marked open.

## What can run side by side

| Lane | First | Then |
|---|---|---|
| Record and page | 0, 1, 3 | 4, 6 |
| Audit's engine | 2 | 7 |
| Agent | The notes record by hand for one round | 5, 8, 9 |
