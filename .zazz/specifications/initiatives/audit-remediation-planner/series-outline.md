# Audit remediation planner: outline of the series

> **Replaced in part on 2026-12-28.** The [implementation plan](implementation-plan.md) sets the order, the numbers and
> the checkpoints now, and says [what changed against this page and why](implementation-plan.md#what-changed-against-the-outline).
> Step 0 is done ([results](../../../evaluation/audit-remediation-planner-step-0.md)). The recommendations below on what
> Option B prefers and on where release 1.0.0 stops no longer hold. The text below stays as the record.

**Proposed on 2026-12-27, revised on 2026-12-28 for the owner's change of scope. The owner has not approved it.** For
the [initiative](index.md). It follows [the proposal](../../../proposals/remediation-plan-for-the-owner.md) and its
review of 2026-12-27, which is kept with the session's notes and is not tracked. File names are proposals. No size is
estimated: each specification gets its estimate from a trial diff just before it is written. The pull requests that
build the series follow the size settings of Zazzles itself (`pull_request_size` in `.zazz/settings.yaml`).

**What the revision changed.** The series ships the plan for npm, pnpm, Yarn, Python and PHP. No specification builds
or tests anything for Maven or Gradle. Java is held as [requirements on the structure](java-requirements.md) and
tested with a small set of records written by hand. The page made by hand for verademo stays a mockup, and no generator has to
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
| 0 | No specification: **a measurement on saved bundles** | For the [bundles named below](#the-bundles-of-step-0): the places and the units, derived by hand. What Option A is for each project by its bound, and what Option B is by each of the two preferences [below](#the-bundles-of-step-0), read from the plan's actions and from its alternatives (`full_coverage`, `within_line`), leaving out an alternative that was refused (its reason is `introduces_affected` or `advisory_scope_partial`), and from what was evaluated. Whether a run's saved evidence, with its `raw/` folder, gives both without a new search. Which of the five shapes each project has, and how often it is a fork. A page of results under `.zazz/evaluation/` | One new run of each named project at the commit of its sample, with `--remediation-facts` and its `raw/` folder kept. The runs need the network; the measurement after them does not |
| 1 | `01-plan-record-and-order.md` · The record of a plan and the order of its pull requests | The types and one function in Go: steps in; places, shape and units out. The closed set of reasons for "open", each with where to look. The balance check: a step without a place fails. Tests on saved bundles of the shipped ecosystems, and on the [records written by hand](java-requirements.md#how-it-is-checked-now) that cover rows 1 to 8 of the requirements | 0 |
| 2 | `02-two-plans.md` · Option A and Option B, for an engine that makes one plan | For npm, pnpm, Yarn and PHP: Option A by its bound and Option B by the preference that the owner chose, each whole, and what each clears, from the saved evidence and its alternatives. If the measurement shows that this needs a new search, it stops and asks the owner. Python is left out: its versions state no line, so it has one stack | 0, 1; the owner's decision on what Option B prefers |
| 3 | `03-page-stage-1.md` · The page from a saved bundle | A command that draws the page, with no script and no network. Pages for an npm, a pnpm, a Yarn and a PHP sample, a Python project and a project without a plan, with the sections, order, labels and colors of the accepted page. The page of a fork if step 0 found one in a shipped ecosystem | 1, 2; questions 6, 8, 9, 10 |
| 4 | `04-held-decisions.md` · What a merge cannot answer, on the page | The data block of the preferences file is read. Each held decision shows its entry, the fallback and the exact line. A block that cannot be read counts as "not decided" | 3; the reader of the preferences block, which `owner-decisions.md` specifies and nobody has built. It is part of the cost of this row |
| 5 | `05-agent-notes.md` · The Agent's notes and stage 2 | The notes record. A note that contradicts Audit's record is refused. The page is drawn again, and each version is kept with what changed | 3; the owner's approval of what the Agent must record |
| 6 | `06-plan-pull-request.md` · The plan's pull request | Its text from the same records: the decisions, the tree as text, the held decisions. Where the page stands in it, and how a new version updates it | 4, 5; question 7 |
| 7 | `07-failed-target.md` · A failed target goes back to the planner | The list of failed targets as an input of a run, for every planner. Two tries for one value. Replay gives equal bytes | 1 |
| 8 | `08-agent-builds-the-stacks.md` · The Agent works from the units | The Agent's intake reads places and units, and its check of a stack knows an option. The texts, each with the owner's approval: the card for the plan's pull request, the rule of two options stated once, the guide for the owner | 1, 4, 5, 6; `owner-decisions.md` built; the review of the framework's documents |
| 9 | `09-unattended-rounds.md` · Proof with nobody attending | Rounds with a fresh agent on scratch copies of one npm, one pnpm or Yarn, one PHP and one Python sample. The cases that must fail. The gate before the texts of 8 are merged | All above |

**Java joins after release 1.0.0, without a specification of this series.** The
[Java series](../../audit/38-java-remediation/README.md) is paused. When it resumes, it supplies plan A and plan B
for a Maven project as rows of the record of specification 1
([how Java joins later](java-requirements.md#how-java-joins-later)).

### The bundles of step 0

All are under `docs/samples/dependency-audit/`. They hold the public files and no `raw/` folder, and can be older than
today's code. What a sample holds is read first, with no network. Then each project is run again with
`--remediation-facts` and its `raw/` folder kept, and step 0 says where the new plan differs from the sample.

| Ecosystem | Bundle | Why this one |
|---|---|---|
| npm | `juice-shop` | The largest saved plan |
| pnpm | `vuln-nextjs` | It has an alternative across a line that covers more than the plan's step |
| Yarn | `capital`, its frontend project | The same, for two packages |
| PHP | `vuln-symfony` | A plan inside the line and a runtime at its end |
| Python | No saved sample has a plan: the Python projects of the samples have fix targets without an order | Step 0 says so. A plan from a lockfile needs a new run, or the small made-up bundle `audit/testdata/agent-intake/python-eol-plan`, named as made up |

**Three rules that step 0 must settle before specification 1.**

1. **What Option B prefers** where several releases clear: the nearest line that clears, or the release that clears
   the most. Step 0 works out each project in both ways, and the owner decides. Recommended: the release that clears
   the most, because the two options then differ in what the owner weighs, risk against benefit.
2. **Which saved field says that a step leaves its line.** `change_size` and `refactor_required` differ in the saved
   plans, and a refresh that a parent's range admits is not marked.
3. **A step that exists only because another step crosses a line** leaves a plan together with that step.

## What release 1.0.0 needs

**A proposal. The owner has not decided it.** The series can stop after each row below and leave something that works.

| Stop after | What a user of release 1.0.0 has | What is missing |
|---:|---|---|
| 3, with 0 to 2 | The plan's page for an npm, pnpm, Yarn or PHP project, made by a command from a saved run. It shows the order of the pull requests, the two options or the two places to stop, and what each clears. For Python: one stack, with no stopping point stated from the version | The page does not show the owner's standing answers. The Agent does not read the plan's units and builds one stack from Audit's plan, as today. So the page can show an option that Audit's report does not have and that the Agent does not prepare, and the page must say so |
| 4 | The same, with each held decision, its fallback and the line that answers it | It needs the reader of the preferences block. The fallbacks shown are the specified ones: the Agent does not follow them until `owner-decisions.md` is built, so the page would state one behavior and the Agent would do another |
| 9 | The Agent builds the pull requests from the plan's units in a run that nobody attends, and the rounds prove it | Nothing of this series. It needs `owner-decisions.md` built |

Rows 5 to 8 are no stopping points. The plan's pull request of row 6 is opened by the Agent's card of row 8, and the
owner's answers in it are read by what `owner-decisions.md` specifies.

**Recommended: stop after 3 for the release.** Rows 0 to 3 change no existing output of Audit and no behavior of the
Agent, so they carry little risk for a release. This holds if step 0 shows that a run's saved evidence gives both
plans. If it does not, the owner chooses: a new search in Audit before the release, or a page with today's one plan
and no options. Build row 4 together with `owner-decisions.md`, so that the page and
the Agent agree. Rows 5 to 9 change what the Agent does, and row 9 is their proof.

## The first pull request

**Specification 1, with its code.**

- It needs nothing that is not built. It reads plans that Audit saves today.
- It changes no output and no existing test: a new function, new tests, fixtures from saved bundles.
- It proves "one rule for every ecosystem" on npm, pnpm, Yarn and PHP, and on the records written by hand, before a
  page is drawn. If the rule does not hold, it shows here, where a change is cheap. For Python it has what step 0
  found.
- The page, the plan's pull request and the Agent all read what it makes. Without it each would work out the units in
  its own way.

Step 0 comes before it and is no pull request. If step 0 shows that the saved plans do not give a place for every
step, specification 1 is written for what they do give, and the rest is marked open.

## What can run side by side

| Lane | First | Then |
|---|---|---|
| Record and page | 0, 1, then 3 when 2 is merged | 4, 6 |
| Audit's engine | 2, after 1 | 7 |
| Agent | The notes record by hand for one round | 5, 8, 9 |
