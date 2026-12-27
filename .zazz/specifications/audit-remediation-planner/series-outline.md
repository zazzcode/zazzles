# Audit remediation planner: outline of the series

**Proposed on 2026-12-27. The owner has not approved it.** For `.zazz/specifications/audit-remediation-planner/`. It follows
[the proposal](../../proposals/remediation-plan-for-the-owner.md) and its review of 2026-12-27, which is kept with the session's notes and is not tracked. File names are proposals. No
size is estimated: each specification gets its estimate from a trial diff just before it is written. The pull requests
that build the series follow the size settings of Zazzles itself (`pull_request_size` in `.zazz/settings.yaml`).

## Before the series

| What | Why first | State |
|---|---|---|
| Audit's report complete and tested for the three Java samples | The owner's order of 2026-12-27 | 37g on draft #759; 37h slice 1 built, not merged |
| The specification `agent/owner-decisions.md` | The page shows held decisions with its entries | Draft #761, not built |
| The card change "an option may be a stack; aim 50 files" | Without it two option stacks contradict the card | Draft #754, no review pass |
| An independent review of the proposal, by a reviewer that did not write it | Four reviews of the Java plan pages each found a flaw of a new kind after the design was written | Not done |
| The owner's answers to questions 1 to 5 | They fix the place of a runtime unit, the shapes, the definition of the options and the unit of the numbers | Open |

## The specifications, in the order to write them

| # | Specification | Delivers | Needs first |
|---:|---|---|---|
| 0 | No specification: **a measurement on saved bundles** | For one npm, one PHP and one Maven plan: the places and the units, derived by hand. Whether the saved evidence gives what the steps inside the line clear alone. A page of results under `.zazz/evaluation/` | Nothing. It reads saved bundles, with no network |
| 1 | `01-plan-record-and-order.md` · The record of a plan and the order of its pull requests | The types and one function in Go: steps in; places, shape and units out. The closed set of reasons for "open", each with where to look. The balance check: a step without a place fails. Tests on saved bundles of three ecosystems and on a fork written by hand | 0 |
| 2 | `02-compatible-plan.md` · What plan A alone clears, for an engine that makes one plan | For npm, pnpm, Yarn and PHP: the counts after the steps inside the line, by a second judgment of the saved evidence. If the measurement shows that this needs a new search, it stops and asks the owner | 0, 1 |
| 3 | `03-page-stage-1.md` · The page from a saved bundle | A command that draws the page, with no script and no network. The check against the accepted page for verademo, with the listed differences. Pages for an npm sample, a PHP sample and a project without a plan | 1; questions 6, 8, 9, 10 |
| 4 | `04-held-decisions.md` · What a merge cannot answer, on the page | The data block of the preferences file is read. Each held decision shows its entry, the fallback and the exact line. A block that cannot be read counts as "not decided" | 3; owner-decisions merged |
| 5 | `05-agent-notes.md` · The Agent's notes and stage 2 | The notes record. A note that contradicts Audit's record is refused. The page is drawn again, and each version is kept with what changed | 3; the owner's approval of what the Agent must record |
| 6 | `06-plan-pull-request.md` · The plan's pull request | Its text from the same records: the decisions, the tree as text, the held decisions. Where the page stands in it, and how a new version updates it | 4, 5; question 7 |
| 7 | `07-failed-target.md` · A failed target goes back to the planner | The list of failed targets as an input of a run, for every planner. Two tries for one value. Replay gives equal bytes | 1 |
| 8 | `08-agent-builds-the-stacks.md` · The Agent works from the units | The Agent's intake reads places and units, and its check of a stack knows an option. The texts, each with the owner's approval: the card for the plan's pull request, the rule of two options stated once, the guide for the owner | 1, 5, 6; draft #754; the review of the framework's documents |
| 9 | `09-unattended-rounds.md` · Proof with nobody attending | Rounds with a fresh agent on scratch copies of one npm, one PHP or Python and one Java sample. The cases that must fail. The gate before the texts of 8 are merged | All above |

**Maven joins without a specification of this series.** The [Java series](../audit/38-java-remediation/README.md)
supplies plan A and plan B for a Maven project, behind its own gate. Until then verademo's plan stands in as a record
written by hand, as the accepted page was made.

## The first pull request

**Specification 1, with its code.**

- It needs nothing that is not built. It reads plans that Audit saves today.
- It changes no output and no existing test: a new function, new tests, fixtures from saved bundles.
- It proves "one rule for every ecosystem" on npm, PHP and a Maven fork before a page is drawn. If the rule does not
  hold, it shows here, where a change is cheap.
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
