# Audit remediation planner 04 — The Agent works from the plan

**Feature:** [Audit remediation planner](index.md), slice 04 · **Branch of the build:** `plans-04-agent-reads`, on [00a](../scan-remediation/00-plans-folder.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29, written again on 2026-12-31 (model: Claude Opus 5.6) · **State:** built on 2027-01-01, in review. The owner approved the
[texts for the Agent](04-card-texts.md) and the [tests that change](#existing-tests-that-change) on 2026-12-31. The passages that review passes 5 and 6 changed are marked there, and the owner approved them on 2027-01-01
**Follows:** [O8, two files](implementation-plan.md#two-files-each-with-one-job), [03c](03c-one-upgrade-one-request.md), [13](13-python-version-set.md)

[Capability](#capability) · [What changed since the first draft](#what-changed-since-the-first-draft) · [Decisions](#decisions) ·
[Tests that change](#existing-tests-that-change) · [Files](#files) · [Five questions](#the-five-questions) · [Acceptance](#acceptance) · [Not verified](#not-verified)

## Capability

The remediation Agent takes its pull requests, their steps and their order from `remediation-plan.json`. That is the file from which the owner's page is
drawn. So the Agent prepares what the owner saw.

Today it does not. Its cards send it to the rows of `digest.md` for npm, pnpm and Yarn, and to `remediation.json` for Python and PHP. Its commands `inspect` and
`coverage` give a third list. **One real example:** the plan of juice-shop's `frontend` has 9 planned pull requests, and each of its 5 forced versions is one of them.
An Agent that follows `digest.md` applies the 5 as one set, in one pull request. The page then has four boxes that nobody makes.

The owner, 2026-12-30: "so the HTML can be driven from the JSON, and the agent instructions use the same JSON". On 2026-12-31: "Also, we will need to provide
the remediation agent the schema and how to read the JSON."

| In | Not in |
|---|---|
| The cards name the plan and explain its fields; one rule for what a draft stands on | The query itself: [04a](04a-plan-query.md) |
| The old list leaves the output of `inspect` and `coverage` | Writing `remediation-work.json`: [04b-2](04b-plan-and-work-files.md#slices) |
| The guides say how the Agent uses the plan | The plan in `digest.md` and `summary.md`: 05b, 05c. After 04 nothing of the Agent needs it there |
| | Checking place and option in `remediate stack`: 06. What a nightly run does with older open pull requests: 10 |

Nothing changes in what the Agent asks, signs, merges or closes. It merges nothing.

## What changed since the first draft

The first draft had four review passes and stayed open with one finding, on where one kind of draft stands. The planner has changed since, and most of that draft was about cases
that no longer exist. It stands in the history of this branch at `de20a3d3b`.

| The first draft | Now | Why |
|---|---|---|
| The Agent built a second copy of the plan and went on with it when the saved one could not be proven | It works from the saved file, and only when it is proven | With two copies the owner's page can show another plan than the Agent follows. The work file names the plan by its hash, so there must be one |
| `inspect` and `coverage` return the plan | A query gives one planned pull request at a time | The file of juice-shop has 121 KB. One major upgrade has about 1 KB |
| Ten decisions on what a draft stands on, for a runtime that could stand anywhere | One sentence and eight short rules | Since 03c the runtime stands right on the updates, and each major upgrade has a pull request of its own |
| Open: one pull request for all forced versions, or one for each (decision J) | One for each | The [page standard](../../../standards/remediation-plan-page.md#a-decision) and the page show it so |
| Open: hold a step that turns out to need the new runtime, or plan again (question 6) | Neither. The step moves onto the runtime draft | It loses nothing below it there, because the runtime stands on the updates |
| A Python project with flat requirements has no plan | It has one, when Audit finds a set that fits | Slice 13 |

## Decisions

### D-1 — One plan, the saved one, and only when it is proven

**Changed on 2027-01-01 for the [plans folder](../scan-remediation/00-plans-folder.md).** The Agent saves the plan of its first audit in the project with `audit plan save`, which proves it
once. After that `audit query plan` reads it from there, and refuses it when it was changed since. So a later session, or one on another computer, goes on without the folder of the run. What follows
is about the proof, which now belongs to `save`.

The Agent asks [`audit query plan`](04a-plan-query.md). Each call proves the file against the evidence before it prints anything. When it refuses, the Agent runs `audit report` once,
which writes the plan again. When it still refuses, the Agent audits again into a new folder and follows that plan.

- **An update of Audit alone does not stop a run.** A plan that another build wrote is proven when this build writes the same bytes. Tried.
- **When the work has begun on a plan with older rules,** `audit report` leaves that plan alone, so only the new audit helps. The drafts that exist stay. Tried.
- *Rejected:* go on with a plan that is not proven, and name that in the pull request. Nobody could then say whether page and work agree.

### D-2 — Which text explains the plan

One section of `dependencies.md` has the two commands and a table of the fields that the Agent needs. For everything else it names `audit query schema remediation-plan`, which prints the
published schema and exists today. *Rejected:* a copy of the schema among the cards. It would be a second one that can become old.

### D-3 — What a draft stands on

`stack.md` says it once: a draft stands on the draft of its unit's `parent`. Eight rules add what the plan cannot know, such as a held unit, a removal that the Agent finds, or an update
that runs only on the new runtime. **The [text](04-card-texts.md#stackmd-5-what-a-draft-stands-on-the-one-rule) is the rule, and this page does not repeat it.** Other cards point to it.

**Checked** by a script on the ten published plans, five records written by hand and one made-up plan. It took each step alone as failed, each as one that needs the new runtime, and each unit as empty. It also put in a removals draft that the Agent finds, and a test tool that moves with the runtime: 571 cases. In each
one every draft has one base without a loop, all steps that a step needs are below it, and so is the runtime when its `runtime.state` is `needed`. Without the clause "move that too" the script finds two errors, both in the made-up plan. No real plan has that case today.

**Found in review pass 5:** the first text moved the drafts on a held runtime onto the old one. In `capital`, `frontend`, that were 8 drafts whose packages do not support it. What needs a held runtime is now held with it.
The script did not compare the runtime then. The script does not cover the rules on shared runtimes, on other drafts that need each other, on the full list of Python and on young releases. The rule on a shared runtime is that of [03c, D-5](03c-one-upgrade-one-request.md).

### D-4 — When a step fails

First the ways on that the cards have today, then the move onto a draft whose change it needs, and only then the hold. With a step, only those are held that name it in `needs`, and with a runtime those that need it. A draft whose
tests fail is never offered (owner, 2026-12-29).

### D-5 — New tests only where the risk is

The owner decided it on 2026-12-29: "For rework, a refactor, or something not recommended by the author, we need to add tests. But if we follow the recommended and supported version upgrade, then
I don't think we need to add tests." The page says it on each pull request since 03b. The card still asks for tests for each package that changes. `tests.md` 3 brings both together. **The lead's addition:** a project
without any test gets two for its start and its main pages in every case, because otherwise nothing shows that an update works.

**Where they go:** into the pull request of that change, as its first commit. The page marks "new tests" on that box. The first pull request has what makes the tests work, and the first tests of a project without any.

### D-6 — Python with flat requirements

The plan puts the updates before the new Python, because Audit chose them for today's version. The card has the Python version first. With a plan, the plan's order holds, and
the full list of installed packages comes last. Each update changes what that list must name.

**How a fix is proven then** (found in review pass 6): `audit compare` can prove a fix across a runtime upgrade only when the runtime stands below it. For Python and PHP the card asked for that order, so with the updates first each of
their fixes would be reported as undecided. Tried with the comparator: the step from the baseline to the updates says `remediated`, and the whole stack says `unverified`. The card now proves such a fix on its own draft, and it
stays fixed above as long as its version stays. *Rejected for now:* teach `audit compare` the new order. That changes Audit, and the evidence that it needs is there already.

### D-7 — A runtime near its end

Audit plans the upgrade when support ends within the months of the project's setting. The Agent's own `runtime_layer.state` reads only the move that Audit saved among the actions, and can say `none`. The card
then follows the plan. The field stays: it says how to raise a runtime, and it covers projects without a finding, which have no plan.

### D-8 — What leaves the output

`inspect` and `coverage` no longer print `recommendation_evidence.plan`, the list with `layer`. The Go code still reads it, for `runtime_layer` and for `plan_prerequisite_invalid`. Everything else in the output stays.
A script outside Zazzles that reads this field loses it, and the release notes say so.

**What stays** (found in review pass 1): for npm, pnpm and Yarn, `inspect` shows Audit's whole assessment in `strategy[].candidates`, as `remediation.json` has it, and its `plan.actions` are a list
too. It explains a step, and no card takes an order from it. [How the Agent works](../../../../docs/agent/how-it-works.md) says that this order is not the plan. *Rejected:* cutting the list out. Then the
output would no longer be what Audit saved, and an existing test holds that it is.

## Existing tests that change

> **🚨 Test change requested — approved by the owner on 2026-12-31**
>
> The approval covers these five tests with these phrases. Another change of an existing test needs a new one.

All five read the installed cards and look for fixed phrases. Those phrases give the order of today.

| Test, under `agent/install/` | What it looks for today | Proposed |
|---|---|---|
| `TestInstallRuntimeLifecycleGuidance` | In `dependencies.md`: "`runtime` layer first", "`independent` actions on the base" | "one rule says what each draft stands on" with its link |
| `TestInstallTestsFirst` | In six cards, that work goes on the base, on the tests draft or on the last of the tests and removals drafts | The link to the one rule in each card, and in `stack.md` three phrases of the rule itself. One more phrase for D-5 |
| `TestInstallFindUnusedPackages` | "base every later draft on this one"; "it takes the place of the tests draft as the base" | The link to the rule; "\*\*removals that you found\*\* go into the unit `removals`", with the bold marks of the card |
| `TestInstallReviewUnitGuidance` | "runtime prerequisite first"; "sibling on the original base" | "a first part of the runtime draft"; the link to the rule |
| `TestInstallUnattendedRun` | "use audit's override set only for what is left after …" | "use the plan's forced versions only for what is left after …" |

- **Risk:** the tests then hold that a card points to the rule, and no longer that it repeats the order. The rule itself is held by its phrases and by a new test.
- **Left alone:** `TestInstallUnattendedRun` also holds the order of `SKILL.md`, "The order of a run". The steps keep their numbers, and step 6 says that with a plan the updates come first.
- **Tried** in a copy outside the checkout: with the new texts and the tests of today exactly these five fail. With the proposed phrases all 147 tests of `agent/install` pass, also with the passages that review passes 5 and 6 changed. `TestInstallPythonPHPProof` holds phrases of the section on proof, and they all stay. The tests of `agent/internal/intake` and `agent/cli` pass
  unchanged, also with D-8.
- **Two public guides are held too, and need no change of a test.** `TestGuidesPutTestsFirst` reads `running-a-remediation.md` and `planning-review-units.md`. Its phrases stay, and the sentences around them change: a planned
  pull request stands on its `parent`. The first one, and work that is not in the plan, stands "on the original base, or on the last of the drafts with the working tests and the removals". Tried in the same copy: the test passes unchanged.

## Files

About 32 counted files, an estimate. One pull request: the cards and the output that they describe are judged together.

| Path | Change |
|---|---|
| Twelve cards under `agent/assets/remediate/` | The [texts](04-card-texts.md), word for word |
| The five test files above; `agent/install/plan_guidance_test.go`, new | The phrases; the acceptance below, in both installed copies |
| `agent/internal/intake/recommendations.go`, `recommendations_plan_test.go` beside it, new | D-8 |
| `docs/agent/how-it-works.md`, `running-a-remediation.md`, `planning-review-units.md` | How the Agent uses the plan. The text on `layer` goes. No sentence sends an `independent` step of the plan to the tests draft: it stands on its `parent` |
| `docs/audit/guides/remediation-plan.md`, `docs/audit/how-it-works.md`, `docs/audit/reference/records.md`, `docs/remediation/README.md`, `docs/remediation/audit/before-an-upgrade.md`, `docs/remediation/audit/choosing-an-upgrade.md`, `README.md` | The sentences that give the old order, and those that say that the Agent does not follow the plan yet. In `before-an-upgrade.md` also where new tests go (D-5): the first draft makes the tests work and has the basic ones, and new tests for a forced version or for changed code stand in that draft. That nobody writes the work file for the user stays true until 04b-2 |
| This page, the texts, the plan, the indexes | State |

No byte of a plan, a report or a page changes, and `algorithm` stays.

## The five questions

1. **Pattern:** one saved plan with two readers, a person and an Agent.
2. **Rule:** both read the same proven file. Cases: npm with major upgrades and forced versions, PHP with a runtime on top, Python with one set.
3. **Every language:** yes. The cards speak of units, places and steps. What one package manager needs stays in its card. No conditional on a language is added.
4. **Simplest version:** this one. Less would be a card that says "read the file". Then nobody proves it, and `inspect` still prints another list.
5. **How it fails:** the query refuses and says why, and the card has the next step for each refusal. A project without an order is held alone and named in the pull request.

## Acceptance

| # | What holds | Test |
|---:|---|---|
| 1 | The cards name `audit query plan` as the source of the plan, and none sends the Agent to `digest.md` or `remediation.json` for an order. The guides say the same | `TestInstallPlanIsTheSource` and `TestGuidesNameOnePlan`, new. **In the cards, the start page, `README.md`, `docs/agent/` and `docs/remediation/`** they hold every sentence that may name one of the two files, so a new one fails. In `docs/audit/` they hold only some old phrases. An order that is told in other words, without a file name, is found by no test. There the comparison with the approved texts and a review have to find it |
| 2 | Each `kind` that the query prints is in the table of the card, and each field named there is in the schema. The exceptions are `plan_sha256`, `run` and `proven`, which the query adds | `TestInstallPlanFields`, new. Fails when a field is renamed |
| 3 | `stack.md` has the rule on what a draft stands on. Each card that had a sentence of the old rule links to it, and none of these sentences is left. The test lists the cards and the sentences | `TestInstallPlanIsTheSource` |
| 4 | Each error of the query, and each reason of `no_plan`, has a next step in `recommendations.md`. Three reasons fall under "another reason": `project_not_audited`, `evaluation_unsupported`, `recommendations_not_computed` | `TestInstallPlanStates`, new. It reads the reasons from `internal/remediationplan` and names these three, so a new reason fails |
| 5 | The `recommendation_evidence` of `inspect` and `coverage` has no `plan`, and all else is as before. The guide says that the actions in `strategy[].candidates` are not the plan | `TestNoPlanInTheOutput` in `agent/internal/intake` and `TestGuidesNameOnePlan`, new. Fails when the field or the old sentence comes back |
| 6 | The texts are those that the owner approved | The reviewer compares them with the page |
| 7 | The cards say: one draft for each planned pull request, also for each forced version; what needs a held runtime is held with it; new tests only for a forced version or changed code, in that draft; without a `fork` there is no option; what stands on a removals draft that the Agent finds; how a fix below the runtime is proven | `TestInstallPlanRules`, new. Fails when one of these sentences is taken out |
| 8 | On scratch copies of juice-shop (npm, many drafts side by side), `capital` (Yarn and Python) and `vuln-symfony` (PHP), a fresh Agent names the same planned pull requests, parents and order as the plan file. For one fix of `vuln-symfony` it says how it is proven in the final result | One round, before the pull request is ready. It opens nothing on GitHub. The lead compares its list with `audit query plan`. **Done on 2027-01-01** with one Agent (Claude Sonnet 5.6) for each application: all three named the planned pull requests, parents and order of their plan |

## Not verified

- The three Agents of row 8 worked with the cards before the corrections of 2027-01-01. No Agent has followed those corrections yet.
- No Agent has made a repair with these texts yet: row 8 is about the plan that it names.
- Whether the commands of 22 refreshes, one after another, leave the same lockfile as one command for all. The round looks at it.
- A plan with two options: no sample has one before 07.
