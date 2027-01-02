# Audit remediation planner · Implementation plan

[Initiative](index.md) · 2026-12-28 · Dependency Audit and the remediation Agent · By the planner (model: Opus).
**A plan, not a contract.** What is built and merged stands in the [index](index.md#specifications), which has the only
list of states. The plan was brought into agreement with specifications 01, 02 and 03 on 2026-12-28 ([what changed](#what-the-first-three-specifications-changed-here)). The
others are written later, one at a time. Review passes 1 and 2 of 2026-12-28 are [taken in](#review-record).

**For the owner, first:** with the recommended answers to A, E and F together, **no measured project gets two option
stacks.** Each gets one stack with one or two places to stop. Decision A is what decides this.
[What that means, and the choice about slice 06](#what-a-e-and-f-do-together).

[Why](#why-we-need-this) · [Work bundle](#work-bundle) · [Decided](#what-is-decided) ·
[Lead's decisions](#what-the-lead-decided-from-the-measurement) · [Today](#what-exists-today) ·
[Where the code differs](#where-the-code-differs-from-a-decision) · [The design](#the-design-in-a-few-rules) ·
[Data change trace](#data-change-trace) · [Five questions](#the-five-questions) · [Checkpoints](#the-checkpoints) ·
[Specifications](#the-specifications) · [Pull requests](#pull-requests) · [User guides](#user-documentation) ·
[Tests](#tests-and-evidence) · [Costs](#costs) · [Decisions for the owner](#decisions-for-the-owner) ·
[Found on the way](#found-on-the-way) · [Not in this plan](#what-this-plan-does-not-do) · [Risks](#risks)

## Why we need this

The owner approves the repair of a project's dependencies and merges the pull requests. Today Audit shows the repair as
one list in its own order. The list does not say where the owner can stop.

**One real example.** The saved run of `vuln-nextjs` (pnpm, evaluator 13), shortened. `report.html` opens with "The plan
covers all 10 affected copies." Its section "Proposed remediation plan" and the table "Actions in order" in `digest.md`
have the same eight rows. Five of them clear something:

| # | Row | Step | Clears | Leaves its line? |
|---:|---|---|---:|---|
| 1 | `set:.:refresh` | refresh `cross-spawn` and `dompurify` | 2 | No |
| 4 | `dep:targets/react2shell/package.json:next` | `next` 15.0.4 → 15.5.31 | 2 | No |
| 5 | `dep:package.json:next` | `next` 13.4.19 → 15.5.31 | 2 | **Yes** |
| 6 | `dep:package.json:mongodb-memory-server` | 11.4.0 → 12.0.0 | 1 | **Yes** |
| 7 | `set:.:override` | force `postcss` 8.4.31 → 8.5.35 and `minimatch` 9.0.3 → 11.0.20 | 3 | **One of the two** |

What is missing for the owner:

- **Where to stop.** Rows 1 and 4 need no change of a major version. Rows 5 and 6 are migrations. Nothing says that the
  work has two parts, or what is still open after the first.
- **What is mixed.** Row 7 is one step to Audit. It holds a small move and a move across two major versions.
- **What needs the owner's word.** A forced version is a version that the parent did not ask for. It stands in the list
  like any other row.
- **Which pull requests come,** and on what each stands.

Without this, the owner learns the shape of the work from the pull requests, after the Agent made them.

| Today | After the change | Who benefits |
|---|---|---|
| The plan is a section of the audit report, a table in `digest.md` and `summary.md`, and a list in `remediation.json` | One record of the plan, one page drawn from it. The audit report says what is wrong and links the page | The owner |
| The Agent's guidance reads the rows of `digest.md`. Its Go code reads another, smaller list | Both read the one record | The Agent, and who reviews its work |
| No place to stop is named | Two stopping points or two options, each with what it clears, or "not known" | The owner |

## Work bundle

**Outcome:** every shipped ecosystem gets a remediation plan as one record and one page. The Agent builds from that
record. The audit report keeps what is wrong. **Owner:** the project owner. **Source of approval:** the owner's words
of 2026-12-28, [below](#what-is-decided). No milestone is assigned; release 1.0.0 is the target that the owner named.

| Review question | Where to look |
|---|---|
| What do we know today? | [What exists today](#what-exists-today); the [results of step 0](../../../evaluation/audit-remediation-planner-step-0.md), reviewed in part |
| What must the record be able to hold? | [Java requirements](java-requirements.md), rows 1 to 20; the records written by hand |
| What will the owner see? | The [accepted page for verademo](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html): sections, order, labels, colors. It is a mockup of a Java plan. A generated page follows its form, not its numbers |
| Why was it designed so? | The [proposal](../../../proposals/remediation-plan-for-the-owner.md). Its three notes at the top hold before its body |
| How does the owner answer what a merge cannot? | [`agent/owner-decisions.md`](../../agent/owner-decisions.md), merged, not built |
| What came before this plan? | The [outline](series-outline.md). [What changed against it](#what-changed-against-the-outline) |

## What is decided

By the owner on **2026-12-28**, and O8 on **2026-12-30**. A specification that contradicts a row stops and asks.

| # | Decision |
|---:|---|
| O1 | Release 1.0.0 ships no Java support. The series builds the plan for npm, pnpm, Yarn, Python and PHP (Composer). Java is the mockup and the requirements page. Each specification names the requirement rows that it holds and tests them. No Maven or Gradle code. No condition on an ecosystem's name in shared code |
| O2 | Every shipped ecosystem gets the plan as an HTML page and as agent-facing data. Options A and B are offered where versions state a line. Python gets one stack |
| O3 | One record of the plan in the bundle is the agent-facing data. The page is drawn from that record and from nothing else. The Agent reads that record |
| O4 | The audit report stays, for what is wrong: findings, coverage, runtimes, sources. The plan moves out of `report.html` and out of the rows of `digest.md`. **This plan must complete the move.** The state in which the plan stands in both places is allowed once, as [checkpoint 2](#the-checkpoints). At the end there are two documents, each with one job. The report keeps a short summary and a link |
| O5 | Several checkpoints. After each, `stage` works and something is usable. The whole plan is built, not a cut |
| O6 | The series is built in the worktree `audit-remediation-planner`. A remediation run works unattended; the Agent merges nothing; nothing waits |
| O7 | A change of an existing test or saved expected output needs the owner's approval. The pull request then begins with "🚨 Existing tests changed — additional review required". The move has its own slices |
| O8 | Two files, each with one job. `remediation-plan.json` says what to do, and nobody changes it after Audit wrote it. `remediation-work.json` says what became of it, and the Agent writes it. The page is drawn from both, and the list in the page takes the format of the work file ([the rules](#two-files-each-with-one-job)) |

Older decisions that stay: two options and not more, the order tests, removals, common steps, options (2026-12-26);
a held decision and its fallback (2026-12-26 and 2026-12-27, `owner-decisions.md`, D-1 and D-2).

## What the lead decided from the measurement

**To be confirmed by the owner.** Taken on 2026-12-28 on the owner's word "take your recommendation, I want a working
baseline, we adjust after".

| # | Decision | Reason | If the owner decides otherwise |
|---|---|---|---|
| A | **Option B is today's plan:** the nearest line that clears. This reverses the recommendation of the outline, which was written before the measurement | It exists in every bundle with recommendations. "Clears the most" cleared 9 against 10 copies by rows in vuln-nextjs, needed package data that two bundles lack, and makes both plans new. It stays recorded as a later option | Specification 07 evaluates two plans and not one. More forks appear by rows: 2 of 7 projects by ordinary steps, and 5, not 3, when forced versions count too |
| B | **Option A in two steps.** First derived from the saved plan: the steps whose declared value stays in its line, without those that leave it and those that exist only because of them. Later Audit evaluates it, and the record says "evaluated". Today's recommendation is kept where its own target is in line; a new search runs only where it leaves the line | The first step needs no new search. The second gives a true answer. A search with the bound alone gave `next` 15.5.29 against 15.5.31, which is no real choice | Without the first step the page has no stopping point before checkpoint 5. Without the second, no count of a part is ever known |
| C | **The plan is the layer that the Agent works from:** the rows, and the plan actions where a project has no rows | In capital's `frontend` the rows plan 90 of 94 copies and `candidates[].plan` covers 24 | With plan actions only, the page would leave out most of the repair of capital |
| D | **A step leaves its line** when `change_size` is `major`, or `minor` while the current major number is 0. The place follows the declared value: a child that its parent's range moves belongs to the parent's step. A runtime change is no step of an option and stands directly below the work that needs it. "Versions state no line" is a separate fact | `refactor_required` misses 4 of 12 | With the strict reading of a child, A loses the patch of `cookie-parser` and `cookie` stays open |
| E | **Two stacks** exist when some steps are only in A and some only in B. With A and the first half of B, A lies inside B: one stack with two places to stop. The record and the function hold a fork from the start, tested on records written by hand. For a fork the page says whether a value is written differently by the two options | Merging the lower part of one stack excludes nothing | With "one value, two versions" as the test, fewer forks are drawn |

## What exists today

Read in the code at `5a26543a7`, unless a row says "guide".

### Who writes the plan

| Data | Written by | Holds |
|---|---|---|
| `remediation.json`, `candidates[].plan` | `ConsolidatedPlan` in `audit/internal/facts/recommendation_types.go`, built in `recommendation_consolidate.go`; evaluator 14 (`audit/cli/recommendation_inputs.go`) | Actions, the recommendations each serves, covered and remaining copies. The next steps of open copies stand in `plan.remaining[]` |
| `remediation.json`, `candidates[].groups` | `audit/internal/facts/candidate_groups.go` | Python with flat requirements: a target for one pin, with no order |
| `dependencies.jsonl` | `depdigest.Build` (`audit/internal/digest/build.go`), called in `audit/cli/digest_output.go` | The rows: plan actions **and** next steps of open copies, as forced versions and parent moves. Order, target, commands, credited copies |
| `digest.md` | `Render` in `audit/internal/digest/markdown.go` | The same rows as tables: "Actions in order", "Commands and notes", the sets, "Left open" |
| `report.html` | `audit/internal/report/` (`results.html`, `report.html`, `results.go`, `package_plan.go`, `decisions.go`) | "Proposed remediation plan", "Proposed changes", "Needs a decision", "Actions", "Left open". For Composer and Python: the plan actions |
| `summary.md` | `audit/internal/report/summary.go`, from the sections that `digest.md` uses | The verdict, the action tables and "Left open" again |

**No rows for Composer and Python.** `Build` skips a project whose installed copies were not computed
(`projectState`, `stateNoCopies`). The two Symfony replays have an empty `dependencies.jsonl`.

### Who reads the plan

| Reader | Reads | Where |
|---|---|---|
| `audit report` | Stored rows, and the header built again | `planReportDigest` in `audit/cli/report.go` |
| `audit query deps`, `dep`, `copy`, `why`, `residual` | The stored rows, or rows built in memory. The totals also from `digest.md` | `audit/cli/query_bundle.go`, `query_views.go`, `ParseTotals` in `digest/copystate.go` |
| `audit query validate` | Every named file against its schema; `evidence.json` by building it again | `audit/internal/schema/bundle.go`, `audit/cli/query_release.go` |
| The Agent's Go code: `remediate inspect` and `coverage` | **Only `candidates[].plan` and `groups`.** It copies the files that `run.json` names, validates and replays them, and compares | `agent/internal/intake/capture.go`, `recommendations.go` |
| The Agent's comparison | Copies `dependencies.jsonl` because Audit validates it | `agent/internal/comparison/snapshot_manifest.go` |
| The Agent's guidance | npm, pnpm, Yarn: the **rows** in `digest.md` and `dependencies.jsonl`. Composer, Python: `remediation.json` | `agent/assets/remediate/references/dependencies.md` ("Run Audit", "Apply a plan row"), `recommendations.md` |
| The Agent's stack check | A list of branches and parents. It knows no option and no place | `agent/internal/intake/stack.go` |

**Taken from the guides, not traced in the code:** when Audit forces a version (only where a parent's range excludes
every clearing release, `docs/audit/reference/rules/planning.md`, "Route preference for a left copy"), which refresh
gets no row of its own, and how a target is chosen. Specification 01 checked the first one in the code
([D-4](01-plan-record-and-order.md#d-4--from-audits-data-to-steps)) and has a rule for an action without a row.

So a machine reader and a guidance reader see two different plans today. [Issue
478](https://github.com/zazzcode/zazzles/issues/478) is open for the missing rows in Go.

### How a bundle names its files

`raw/run.json` names `digest.md` and `dependencies.jsonl` with their SHA-256. It does not name `evidence.json`:
`audit query validate` builds that file again and compares (code comment in `audit/cli/output.go`). Bundles of the four
fixtures under `audit/testdata/agent-intake/` hold a saved `raw/run.json` that a test compares byte by byte.

## Where the code differs from a decision

| # | What was found | What this plan does |
|---:|---|---|
| 1 | **Decision C is no single layer.** Rows exist only where installed copies were computed. The Agent's text reads rows; its Go code does not. **The two sources do not hold the same things:** rows also hold next steps of open copies, plan actions do not | One rule that names no ecosystem: *the steps are the project's rows when Audit computed its copies, else the actions of `candidates[].plan`, else there is no ordered plan and the record says why.* The record names the source. A project without rows gets no step from a next step of an open package. In vuln-symfony that leaves out one refresh, `symfony/dom-crawler` v6.4.19 → v6.4.53; the package stays open, and the page names the refresh as its way on |
| 2 | **Decision B's "7 of 7" is not for the layer of decision C.** On the rows, the derived A clears fewer copies than the evaluated one in 3 of 7 projects: 6 against 7 in vuln-nextjs, 8 against 9 in juice-shop's `frontend`, 52 against 68 in NodeGoat ([table](../../../evaluation/audit-remediation-planner-step-0.md#option-a-read-off-the-digests-rows)) | The record says "derived" and "a forced or smaller step inside the line may be missing". Specification 07 is not optional |
| 3 | **A forced version cannot be an ordinary common step.** `owner-decisions.md`, D-1: without an answer it is a marked draft, never below work that does not need it. By decision D alone, `postcss` 8.5.35 would stand among the common steps | A step has two facts: its option, and whether it is a forced version. Forced versions get marked units on top of their part and are counted apart (requirement row 17) |
| 4 | **Counts hold in one order only.** `Clears` and `Open` hold in Audit's canonical order. The plan's order differs: a forced version in line stands after the major steps there | The record gives the total at the end of the plan, **with the forced versions in it**, and for a part the sum of credits with its basis. The first place to stop has no total: the page says "not worked out for this part alone" until specification 07 |
| 5 | **`summary.md` repeats the action table.** Decision O4 names `report.html` and `digest.md` only | It is part of the move. With it left out the plan would still stand in two places |
| 6 | **An evaluated A makes forks out of forced versions.** By decision E's test, 3 of 7 projects with rows are a fork: vuln-nextjs, juice-shop's `frontend` and NodeGoat. In each, every step that only A has is a forced version. In vuln-nextjs the evaluated A forces `mongodb`, which B moves through its parent. In juice-shop's `frontend` the two differ only in `ws` 8.23.4 against 8.23.1 | Proposed: only ordinary steps count in the test of decision E. [Decision F](#decisions-for-the-owner) |
| 7 | **Three of six saved bundles do not replay** on today's code: vuln-symfony and both vuln-yarn | Fixtures for PHP, Yarn 4 and Yarn 1 (`vuln-yarn-classic`) need a fresh run. The [cause](#found-on-the-way) is a repaired reader, so a fresh run is enough |

## The design in a few rules

```text
Audit's evaluation ──> rows or plan actions ──> steps ──> [one function] ──> remediation-plan.json
                                                                                │
                                      remediation-plan.html <── drawn from it ──┤
                                      audit query plan, for the Agent <── reads ┤
                                      report.html: one summary line and a link ─┘
```

1. **One record.** `remediation-plan.json` stands at the top level of the bundle, beside `findings.json`. Its schema is
   `zazzles.audit.remediation-plan/v1`, published under `docs/audit/schema/`. One file for a repository, with a part for
   each project.
2. **One function gives places, shape, units and order.** It takes neutral steps and returns the plan. It reads no
   ecosystem name. **A failure costs only what it concerns:** a project whose steps cannot be placed says so in its part,
   and the others keep their plans.
3. **The page is drawn from the decoded record only.** The function that draws takes the record as its one argument.
   What the page needs, the record holds. No script, no network.
4. **The Agent reads the same record.** It asks `audit query plan` ([04a](04a-plan-query.md)), which proves the saved file and
   prints one planned pull request at a time. A file that is not proven is refused.
5. **The report points to the page.** It keeps the counts of affected, covered and open copies, and a link.
6. **Open stays open.** Each value is known, or has a reason from a closed set and a place to look.

### What the record holds

| Part | Content | Rows |
|---|---|---|
| Identity | Schema, algorithm, target, revision and evaluator (`null` when the run recorded none), **the build that wrote the record**, SHA-256 of `remediation.json` and `dependencies.jsonl`, and one of the facts taken from `findings.json` and `run.json`. **Not of `findings.json` itself:** each replay writes a new time into it, so a run and its replay could not give equal bytes | 4 |
| Project | Directory, ecosystem as a label for people, unit of its counts, source of its steps, "versions state a line": yes or no, and for no ordered plan the reason | 7, 8 |
| Step | ID, the row or action that it comes from, option (`common`, `option_a`, `option_b`), forced: yes, no or not known, kind | 1, 17 |
| Its edits | One or more: file, value, text now or "not there", target, command where Audit has one. They are applied together | 2, 4 |
| What it moves | The packages that Audit forecasts, or "not known before the package manager runs" | 3 |
| What it needs | The steps without which this one does not hold | 1 |
| Its runtime | A measured requirement, or "not verified"; whether it waits, and why | 5, 6 |
| Unit | One planned pull request: its steps, its parent, its mark "needs your word" for a runtime, a forced version or a migration | 1, 5 |
| Counts | For the end of the plan, forced versions included, and for each part: value, unit, basis (`evaluated`, `credited_in_audit_order`, `not_known`) | 7, 9 |
| Option A | `derived` or `evaluated`, or `not_stated` for a project without lines | 1 |
| What the page shows beside | Two optional objects that 03 adds. `run`: when the evidence was assessed, version, scope, sources, limits. `beside`, for each project: severity, what stays open, known-exploited marks, the runtime on which the plan was judged, runtime support, release ages, conflicts, addresses, checks | 10 to 14, 16 |

**Who specifies what.** [01](01-plan-record-and-order.md#d-1--the-record) owns the shape of the record and the rule by
which it grows. [03](03-page-stage-1.md#d-2--what-the-record-gets-for-the-page) owns the content of `run` and `beside`.

### From steps to units

| Question | Rule |
|---|---|
| What is a step? | A row with an action of its own, or a member of a set. **A member is split by side** when its installed versions would stand in different places: in NodeGoat four members have one version inside the line and one outside |
| Which option? | The declared value or the forced version decides, by decision D. A refresh writes no declared value. It needs a declared step when **every** recommendation that its action names has one, and stands where that step stands; else it is common. The link is read from `plan.actions`, because a row saves only its first recommendation |
| Which order? | Tests (named, not planned by Audit), removals, common steps, Option A or B, then forced versions of that part, each a marked unit |
| Which order inside a unit? | Audit's order, but a step comes after the steps that it needs. Audit puts the refreshes first, also one that only a later upgrade makes possible |
| Where does the runtime stand? | Directly below the lowest unit whose step is known to need it. When no step is known to need it, it stands beside the stack. A step that waits only because the runtime is unknown gets a warning and no runtime unit below it ([decision I](#decisions-for-the-owner)) |
| How much of this is known? | It differs much. Audit saves no runtime requirement for a next step that is a refresh or a forced version, and a project may not state its runtime. "Not verified" are 67 of 74 steps in capital's `frontend`, 13 of 35 in juice-shop's `.` and none in vuln-nextjs. In the PHP sample the one step that waits has no known requirement, so the raise stands beside the stack |
| Which units need the owner's word? | A runtime raise, a forced version and a migration ([D-1](../../agent/owner-decisions.md#the-entries-d-1)), and what stands on them |
| No line stated | One stack. No option, no stopping point from the version |

### Where the code lives

The record's types, its reader and the function go into one package at the module root, proposed as
`internal/remediationplan`. **Why there:** the Agent cannot import `audit/internal/`, and two copies of a shared
contract drift. `internal/reportversion` and `internal/scanmeaning` are the precedent. Audit's side, which turns rows
and actions into steps, stays under `audit/`.

### Why the manifest does not name the record

`run.json` does not name it, as with `evidence.json`. A reader proves the record by building it again.

- **Why.** A digest shows that a file was not changed. Building it again also shows that it is right. And no saved
  `run.json` changes, so no existing expected output does.
- **Rejected:** a digest in `run.json`. It changes the run schema, the two snapshot readers of the Agent, and up to
  eight saved manifests, for a weaker proof.
- **What a difference means.** The bytes also depend on shared code, so an honest record of an older build can differ. The
  record names the build that wrote it. Another build whose bytes differ gives a notice; equal bytes are proof, whichever
  build wrote them. `plan_mismatch` is said only for the same build, algorithm and evidence, in words that blame nobody
  ([decision R](#decisions-for-the-owner)).
- **Cost:** a reader without `raw/` cannot prove the record. `audit report` then leaves the record and its page as they
  are and says "not checked against the evidence". The Agent refuses to plan from it, as it refuses such a bundle today.
- **One existing test changes all the same,** in slice 02: the list of published schemas in `TestSchemaKeywordSubset`
  needs one more name. A new schema does that wherever the manifest stands on the record.

## Data change trace

**Writer:** `run`, `ingest`, `enrich` and `report`, through one function, after the rows are built and before the page.

| Reader or output | What it does with the record |
|---|---|
| `remediation-plan.html` | Drawn from it |
| `audit query validate` | Schema and identity, then built again and compared. Silent when equal, as for `evidence.json` |
| `audit query plan` ([04a](04a-plan-query.md)) | Proven as in `validate`, then its units, or one of them with its steps. Nothing is printed when it is not proven |
| `remediate inspect` and `coverage` | Not a reader (draft 04 of 2026-12-31). The old list `recommendation_evidence.plan` leaves their output in 04 |
| The Agent's guidance | Steps, units and order come from it, through `audit query plan` |
| `report.html`, `digest.md`, `summary.md`, the console line | After the move: a summary and a link, with numbers from the same record |
| `dependencies.jsonl`, `audit query deps` | Not a reader. It stays the evidence for one dependency. Each step names its row |
| `audit compare` | Not a reader. It judges the state after the work, not the plan |

The order in which a reader checks a record stands once, in
[02, D-4](02-record-in-the-bundle.md#d-4--how-validate-proves-it): it compares first, and asks for the build only when the
bytes differ.

The column "The Agent" follows 04a, which is merged, and 04, which is specified and not built. **"Refused: the way on"** means: the query
prints no plan, the Agent runs `audit report` once, and if that does not help it makes a new audit in a new folder.

| State of the bundle | Audit | The Agent |
|---|---|---|
| Written before this series | `audit report` writes the record from the saved rows and `remediation.json`. The record names the evaluator that made them | `plan_absent`: the way on. An older evaluator is refused as today (`candidate_evaluator_outdated`) |
| Run without `--remediation-facts` | The record says `recommendations_not_computed`. The page says how to ask for recommendations | "Missing", as today |
| Run with it, for a project that Audit cannot evaluate | The record says `evaluation_unsupported`, from the saved status and not from a name | No plan for that project |
| `audit report` without `raw/` | An older record and its page stay as they are, "not checked against the evidence" | Refused, as today |
| Digest not written (`digest_unbalanced`) | No ordered plan for the rows' projects, with that reason. The smaller plan is not shown in its place | Planning held |
| One project cannot be placed | Its part says `plan_not_placed`, with the failed check. The other projects keep their plans. One line on standard error; the exit code stays | No plan for that project |
| The whole record, or the page, could not be written | It is missing. Everything else is published. One line on standard error, and exit 3 | Record: `plan_absent`, the way on. Page: not a reader |
| The record names another audit run | `validate` fails: `plan_other_run`. `audit report` writes it new | Refused: the way on |
| Same build, algorithm and evidence, other bytes | `validate` fails: `plan_mismatch`, "differs from what this build writes from the same evidence" | Refused: the way on |
| The record was written by another build, and its bytes are equal but for the build's name | Valid, no line | Uses it: equal bytes are the proof |
| The record was written by another build, and its bytes differ | Valid with the notice `plan_other_build`, which names that build. `audit report` writes it new | Refused: the way on |
| The replay of the evidence is refused, because a reader of Audit was repaired since | `audit report` and `validate` work on the saved files | Refused as today, before it looks at the record. Decision R does not change this |
| The record names other evidence: the folder was refreshed by an older build, or the record was changed **with its identity** | Valid with the notice `plan_stale`. The record is not proven. `audit report` writes it new | Refused: the way on |
| Another algorithm of the same schema | Valid with the notice `plan_algorithm_differs`. `audit report` writes it new, but not when the work has begun | Refused: the way on |
| A future schema version | Not read; the message names both versions | Refused: the way on |
| Too large, not JSON, unknown field | Invalid, with the place | Refused |

**A reader that plans uses the saved record, and only when it is proven** (2026-12-31, 04a). So the page and the Agent have one plan.
A notice does not fail `validate`, because another build of Audit leaves such a folder in ordinary use. It means that the
record was not proven, so the query refuses it.

**`algorithm` goes up whenever the same saved evidence gives other bytes, also for a new optional field.** The schema stays
`v1` for a new optional field. `TestPlanBytesChangeOnlyWithAlgorithm` (02) guards the sentence: it compares the bytes of
evidence that no other test regenerates with saved ones and fails with "the bytes changed: raise `algorithm`".

**The check that consumers agree:** page and query read the same saved file. `TestPlanPageFromRecordAlone` draws the page from the file alone, and
`TestQueryPlanAsSaved` compares the query with its bytes. `TestQueryPlanRefuses` changes one target in the saved record: the query, which uses the check of `validate`, must refuse it.
05 and 07 add what they change.

**Where meaning can be lost:** `minor` is a move inside the line for `next` 15.0.4 → 15.5.31 and across it for
`fastapi` 0.79.0 → 0.109.1. The record saves the answer "leaves its line", not only `change_size`.

## The five questions

The [design principles](../../../standards/design-principles.md#before-you-build-five-questions) ask them.

1. **Which pattern?** A list of repairs whose parts differ in risk, where some exclude others, and a person who was not
   there must choose.
2. **Which rule, and which three cases?** Two facts that are read give the place: does the written value leave its line,
   and which plans hold the step. A pnpm project with two stopping points (vuln-nextjs), a PHP project with one stack
   and a runtime raise beside it (vuln-symfony), a fork written by hand (F1). A fourth: flat Python requirements, no plan.
3. **Every language, and which package owns it?** Yes; `internal/remediationplan`. Reading differs before it, in the
   code that exists. "States no line" is a fact beside the version. The contract of specification 01 names where that
   fact is set, and justifies it.
4. **The simplest version?** Today's list with a line drawn in it. Lost: forced versions, units and forks have no place,
   and the Agent still reads two plans.
5. **How does it fail?** A failure costs only what it concerns. A project whose steps cannot be placed says so in the
   record and on the page. A record or a page that cannot be written is missing, with a line on standard error and exit
   3, and everything else is published. A record that differs although the same build and evidence made it is refused by
   both tools.

## The checkpoints

A checkpoint is a state of `stage` after its slices merged. The build can pause after each.

| # | Name | What works for a user | State of `stage` | Slices | Proof (planned) |
|---:|---|---|---|---|---|
| 1 | **The record** | Every run writes `remediation-plan.json` for all shipped ecosystems. A script can read one plan | Report, digest and Agent unchanged. One line of one existing test changed, with the owner's approval | 01, 02 | `TestPlanRecordReplays`: a run and its replay give equal bytes; `validate` refuses a changed record of the same build |
| 2 | **The plan stands in both places** (the one allowed intermediate state) | The owner opens `remediation-plan.html` for npm, pnpm, Yarn, Python and PHP | The plan is in the audit report **and** on the page. Both come from the same saved run | 03 | `TestPlanPageFromRecordAlone`, and a rendered look at one page for each ecosystem |
| 3 | **The Agent works from the record** | `audit query plan` gives units, steps and order from the proven file. The guidance uses it | The report still has the plan. Nothing in the Agent needs it any more | 04a, 04 | `TestQueryPlanAsSaved`: the query prints the bytes of the file. `TestPlanPageFromRecordAlone`: the page is drawn from the same file. One round with a fresh agent on scratch copies |
| 4 | **Two documents** | The audit report says what is wrong and links the page. The page says what to do | **The double state ends** | 05a, 05b, 05c | `TestReportHoldsNoPlan` over `report.html`, `digest.md` and `summary.md`; the guide walked through on real output |
| 5 | **Option A is evaluated** | The count after each part is known. A fork is drawn where there is one, and the Agent prepares both stacks | The record says `evaluated` | 06, 07 | The replayed samples give the counts of step 0, or the difference is explained |
| 6 | **Held decisions, notes and the plan's pull request** | The page shows what only the owner can answer, with the line to add, and what the Agent found | The plan is a pull request of its own in the target repository | Build of `owner-decisions.md`, 08, 09, 10, 11 | The acceptance criteria of `owner-decisions.md`; a second run updates the same pull request |
| 7 | **Proof with nobody attending** | An overnight run on one npm, one pnpm or Yarn, one PHP and one Python sample | The whole plan is built | 12 | Rounds with a fresh agent, and the cases that must fail |

#### Where the page is ahead of the Agent

This is the first plan. The page prints none of these sentences any more: [03b](03b-page-form.md) took away those beside the marks,
and the owner the one at the top (2026-12-30). The user guide says it.

| Checkpoint | What the page shows that the Agent does not do | What the page prints about it |
|---:|---|---|
| 1 | No page yet. The record has the units and marks, and nothing of the Agent reads it | — |
| 2 | The steps, their grouping, their order and the places to stop. The mark "needs your word" on a forced version, a runtime raise and a migration | Nothing. The user guide has the text of checkpoint 2 |
| 3, 4, 5 | The mark only. The Agent has the record's units and order (slice 04), and two stacks from slice 06 on. Its cards still let it apply a forced version, raise a runtime and prepare a migration without asking | The sentence beside each mark |
| 6, from the build of `owner-decisions.md` until 08 | Nothing. **The page is behind:** an owner's entry can already have answered a mark, and the page does not read entries | "An answer in your preferences file is not read by this page yet", in place of the sentences beside the marks |
| 6, from 08 on | Nothing | Nothing |

- **The text of checkpoint 2:** *"The remediation Agent does not work from this page yet. It takes its steps and their order
  from Audit's other files, so its pull requests can be grouped and ordered in another way than here. Read what each one
  says it stands on before you merge it."* It is true for every ecosystem: Python and PHP have no rows in `digest.md`.
  **The page no longer prints it** (owner, 2026-12-30: it reads like hedging). The user guide says it, and slice 04 removes it there.
- **The sentence beside a mark,** for a forced version: *"Today the remediation Agent does not ask before it applies a forced
  version, and its pull request does not carry this mark."* The cards say so: `dependencies.md` ("Apply a plan row") and
  `strategy.md` under `agent/assets/remediate/references/` apply the override set "without an owner decision". The three
  sentences and their sources are in [03, D-3](03-page-stage-1.md#what-the-agent-does-with-a-mark-today). **The build of
  `owner-decisions.md` replaces them,** because it changes those cards, and 08 removes the last one.
- **The other way** is to build `owner-decisions.md` directly after 04 ([decision S](#decisions-for-the-owner)).

**No fork is shown that nobody prepares.** Slice 06 teaches the Agent two stacks before slice 07 can make a fork. No
measured project has one ([decision T](#what-a-e-and-f-do-together)).

**What checkpoint 2 can say.** The second place to stop has a total, with the forced versions in it. The first one has
none until slice 07. In some projects most steps say that their runtime is not verified.

**Checkpoint 2 must be short.** Checkpoint 3 needs the owner's approval of card texts, and checkpoint 4 the approval of
changed tests. Both requests go to the owner while slice 03 is in review, so that no slice waits for a first look.

## The specifications

[01](01-plan-record-and-order.md), [02](02-record-in-the-bundle.md) and [03](03-page-stage-1.md) are written; for these
the specification is the contract and the row here a summary. The others are outlines, and `spec-builder` writes the full
text just before the slice starts. "Rows" are those of the
[requirements page](java-requirements.md), whose column "Held by" has the numbers of this table.

| # | Specification | Why we need this | Delivers | Needs first | Rows | Accepted when |
|---:|---|---|---|---|---|---|
| 01 | `01-plan-record-and-order.md` | Today each reader would work out places and order in its own way | Types, schema draft and the one function. Steps from rows and from plan actions. The balance check. The five records written by hand. No output | The decisions that [block it](#the-list); fresh evidence of the samples, [below](#fixtures) | 1 to 8 | Every row 1 to 8 has a named test, and with equal typed facts another ecosystem label changes no result |
| 02 | `02-record-in-the-bundle.md` | A plan that is only in memory helps no reader | The file from `run`, `ingest`, `enrich`, `report`; the published schema; `validate`; old and damaged bundles; the guard of `algorithm` | 01; the decisions that [block it](#the-list) | 4, 7, 8 on real bundles | All states of the [trace](#data-change-trace) have a test. No existing expected output changes, and one line of one existing test does |
| 03 | `03-page-stage-1.md` | The owner reads a page, not JSON | `run` and `beside` in the record, and `remediation-plan.html` drawn from it in the form of the accepted page. One stack, two stopping points, no plan; a fork from the record F1. **A section of the [HTML standard](../../../standards/html-reports.md) for this page** | 02; the decisions that [block it](#the-list) | 3, 5, 8, 10, 11, 14, 16; 12 and 13 as "not known" | The page is equal when it is drawn from the file alone, and opens with scripts off and no network |
| 03b | [`03b-page-form.md`](03b-page-form.md) | The owner decides from one page, and the first form was hard to read | The page in the form that the owner approved on 2026-12-29: phases or options, what each fixes and costs, a path with a box for each planned pull request | 03 | — | The page is told a second time from the record alone, and the two are equal |
| 03c | [`03c-one-upgrade-one-request.md`](03c-one-upgrade-one-request.md) | The owner wants to merge or close each major upgrade by itself: "if there are interdependencies then the same PR" (2026-12-29) | The grouping of the record: each major upgrade has a planned pull request of its own, and those that need each other share one. **A runtime that several parts take from one file has one planned pull request,** and those that need it stand on it, in each part ("can we do the node upgrade inn its own PR and stack on that", 2026-12-29). Today each part has its own. An update that does not need the new runtime MUST NOT wait for it. The specification says on what the shared one stands. `algorithm` rises | 03b; **the owner's go, because existing tests and saved outputs change** | — | No two independent major upgrades share a planned pull request, and none is apart from one that it needs. Two parts with one Dockerfile have one runtime pull request that names both; with two Dockerfiles, two |
| 03d | `03d-audit-data.md` | The page can only say what Audit saved, and today it leaves out or blurs facts that the owner needs | The [data that the page is missing](#the-data-that-the-page-is-missing) | 03b; **the owner's go for each existing test and saved output that changes** | — | On the saved samples, each of the five facts stands in the record, or the record says why not |
| 03e | [`03e-audit-run-identity.md`](03e-audit-run-identity.md) | Nobody can say which audit run a plan is from, or prove it | A UUIDv7 for each run, its time, the target repository and one hash of the audit data: in the saved data, the report and the plan, and compared by `query validate` | 03b; **the owner's go for each existing test and saved output that changes** | — | A plan of another run and a plan of changed data are each reported as that |
| 03f | [`03f-runtime-sources.md`](03f-runtime-sources.md) | The plan says "not known" although a Dockerfile names the version, and it raises a runtime that needs no raise | One order of places for the runtime version. The plan raises a runtime when a step needs it or its support ends within `runtime.upgrade_months_before_eol`, 6 by default for every language. It is a normal step right after the updates | 03d-2; **the owner's go for each existing test and saved output that changes** | — | capital has no step that is not known; juice-shop has no Node step |
| 04a | [`04a-plan-query.md`](04a-plan-query.md). Merged, [#1060](https://github.com/zazzcode/zazzles/pull/1060) | The Agent would have to read a file of over 100 KB, and could not prove it (owner, 2026-12-31: a query tool, in Go, in the `audit` program) | `audit query plan`: proves the saved record, then prints its planned pull requests, or one of them with its steps. No text under `agent/` changes | 02, 03 | — | Each step of the file is printed once with the bytes of the file, and a record that is not proven prints nothing |
| 04 | [`04-agent-reads-the-record.md`](04-agent-reads-the-record.md). In a new shape since 2026-12-31. The owner approved the texts and the test changes on that day, the 14 passages that changed since on 2027-01-01, and the passages for the plans folder on the same day. Built on 2027-01-01 on top of [00a](../scan-remediation/00-plans-folder.md), in review | The Agent's text and its Go code see two plans | The cards name the record as the plan and take it from `audit query plan`. The old list leaves the output of `inspect` and `coverage`. The answer to issue 478's first part | 02, 03, 04a; approval of the card texts and of the tests that change; the decisions that [block it](#the-list) | 4, 5, 6 at the Agent | The acceptance of the specification. A fresh Agent names the same pull requests as the plan |
| 04b | [`04b-plan-and-work-files.md`](04b-plan-and-work-files.md) | The Agent makes pull requests, and the page cannot show them, because nothing writes `remediation-work.json`. The list in the page has a second format for the same facts | 04b-1: the list takes the format of the work file ([O8](#two-files-each-with-one-job)). 04b-2: the Agent writes the work file after each pull request and draws the page again. Taken out of 09, which keeps the notes | 04b-1: 09a, 09b. 04b-2: 04 and the card texts; approval of each changed test | — | After a run on a sample, the work file, the list and the page name the same pull requests with the same states and tests |
| 05 | [`05-two-documents.md`](05-two-documents.md) | One plan in two places will differ one day | The plan leaves `report.html`, `digest.md` and `summary.md`. Summary and link stay. Samples made again | 04; approval of each changed test; the decisions that [block it](#the-list) | — | No plan row in the three files; every number of the summary equals the record |
| 06 | `06-agent-prepares-two-options.md` | An option that nobody prepares is no choice | The stack check knows place and option. Titles such as "OPTION A, 2 of 3 (merge only one stack)". The rule of two options stated once | 04; approval of the card texts; the decisions that [block it](#the-list) | 1 at the Agent | From F1 and F2 the check accepts two stacks from one base and refuses a mixed one |
| 07 | `07-option-a-evaluated.md` | A derived A misses steps, and no part has a true count | A second evaluation in `audit/internal/facts/`, given as Option A only where Option B has an ordinary step of its own ([01, R4](01-plan-record-and-order.md#the-shape-and-the-places-agree)), which plan is given when neither holds the other (row X), a new evaluator version, counts for common, A and B, new advisories of a step, "A leads to B" or "not checked" | 01, 02, 06; approval of changed outputs; [the cost check](#costs); the decisions that [block it](#the-list) | 1, 9, 12, 13 | On the samples of step 0 the counts match, or each difference has its reason |
| — | [`agent/owner-decisions.md`](../../agent/owner-decisions.md), exists | A decision that a merge cannot answer has no place | Its own contract, unchanged: the entries, their reader, the card texts. **With it one sentence on the preferences file replaces those beside the marks on the page.** Its list of paths does not name `internal/planpage/` yet; the build asks for that one line | 04; approval of the texts | 17 to 19 | Its own criteria |
| 08 | `08-held-decisions.md` | The page and the Agent must state the same fallback | Each held decision on the page with its entry, the fallback and the exact line. An unreadable block is "not decided". The sentence that the page does not read the file yet goes | 03 and the row above | 17, 18, 19 | The line that the page prints, put into the file, changes the next page |
| 09 | `09-agent-notes.md` | Audit cannot know whether anything builds | The notes record and stage 2 of the page. A note adds and never replaces a number of Audit. [How the page follows the merges](#the-page-after-the-work). Which planned pull request became which real one is 04b | 03, 04b; approval of what the Agent records | 15 | A note that contradicts the record is refused |
| 10 | `10-plan-pull-request.md` | The owner needs one place in the morning | The text of the plan's pull request from the same records; how a new run updates it | 08, 09; the decisions that [block it](#the-list) | — | Two runs, one pull request, no lost commit of the owner |
| 11 | `11-failed-target.md` | A target that failed would be planned again | A list of failed targets as an input of a run, at most two tries for a value | 07 | 20 | A replay with the list gives equal bytes and never the failed target |
| 12 | `12-unattended-rounds.md` | Parts that work alone can fail together | Rounds with nobody attending, and the guides walked through | All above | 18, 19 in a run | Each sample ends with a plan, its drafts, nothing merged, and a page that agrees with them |
| 13 | [`13-python-version-set.md`](13-python-version-set.md) | A Python project with a flat `requirements.txt` gets no ordered plan | One set of versions that fit together, as one planned pull request. In three slices: the data, plan and page, and one evaluation for Python lockfiles. 13-1, 13-2 and 13-3 are built | 03d-1, 03f-1; the owner's decisions in the file | — | Each of the three Python samples gets a set, or the page says why not |
| Docs | No contract file of its own; [the task is below](#user-guide-and-workflow-documentation) | Nobody can use a plan whose way from audit to merge is not written down (owner, 2026-12-29) | The user guide of the plan and the workflow from audit to merge | 04, and the page in the form of its [standard](../../../standards/remediation-plan-page.md) | — | A reader who knows only the guides takes one sample from audit to a decision on each pull request |

### What is left of 06 to 12

Written by the lead on 2027-01-01, **not yet seen by the owner**. These outlines are older than the [plans folder](../scan-remediation/00-plans-folder.md), the
[work file](04b-plan-and-work-files.md) that the Agent writes, and the carrying over of the work to a new plan. Each row says what those three already do, and what the lead recommends.
Nothing of it is built.

| # | What is done already | What is left | Recommendation |
|---|---|---|---|
| 06, two options | The Agent takes the order from the plan, and the page can show two options | The cards say how to prepare two stacks. The stack check does not know the options, and nobody tried it on a real project | **Wait for a real case.** [None of eight measured projects](#what-a-e-and-f-do-together) has two options as the rules stand. This is decision T, the owner's |
| 07, Option A evaluated | The page says to run Audit again after a part to get its exact number, and a new audit keeps the progress | The number before the merge, in the page | **Last, or never.** It costs a second evaluation for each project, about 35 files and a new evaluator number, for a number that one more audit gives today |
| Owner decisions, and 08 | The page marks what needs a decision. The Agent prepares and tests it, and the owner merges or closes it | An answer that holds for later runs, such as "never raise Node by yourself", and the page that reads it | **Next.** It is the only one of these that the owner cannot get in another way today |
| 09, notes of the Agent | The state, the tests and one line of `note` for each planned pull request stand in the work file and on the page. Each session first reads the states from the host | A refresh without an Agent, from CI (Q11) | **Leave it** until somebody works without an Agent |
| 10, the plan's pull request | The plan, its page and the progress are three files in the project, and a new audit updates them in place | Nothing that a second pull request would add. The overview of the Agent links its drafts | **Drop it.** Q7 is then only: does the team commit the folder? The guide says what speaks for it |
| 11, a target that failed | `not_made` with its reason stays when a new audit plans the same change, so the Agent does not try it again | Audit offers the same version again and does not look for another | **Wait for a real case** |
| 12, rounds with nobody attending | Runs on scratch copies of vuln-symfony and juice-shop, from "repair the dependencies" to drafts | The same after each larger change | **Keep it as a habit,** not as a slice |

### What changed against the outline

| Change | Why |
|---|---|
| New: 02, the record as a file of the bundle | Decision O3 |
| New: 05, the move out of the report | Decision O4. The outline changed no existing output |
| The outline's 8, "the Agent builds the stacks", is 04 and 06, and comes early | The Agent must stop reading the report's rows before they leave |
| The outline's 2, "two plans", is now 07 and comes after the page | Decision B: derived first |
| Option B is the nearest line, not the most copies | Decision A |
| Held decisions, notes, plan pull request, failed target, rounds are 08 to 12 | Order kept, numbers moved |
| The user guides are no specification of their own, and the workflow has a task and a pull request | Each slice changes the guide of what it changes; 05 and 12 walk through them. The [workflow](#user-guide-and-workflow-documentation) goes across the slices, so none of them would write it (owner, 2026-12-29) |
| The proposed cut for the release, "stop after 3", is gone | Decision O5 |

### What the first three specifications changed here

Taken over on 2026-12-28. Each was checked in the code or in the saved trials before it was taken over.

| Change of this plan | From |
|---|---|
| A member of a set is split by side. A refresh asks for every recommendation. A step follows what it needs | 01, D-3 and D-4 |
| The runtime raise of the PHP sample stands beside the stack. A migration carries the mark too | 01, D-3 |
| The record names `remediation.json` and `dependencies.jsonl`, and not `findings.json` | 02, D-2 |
| One existing test changes in 02. A record with changed `inputs` is only stale. Ten guides change, not four | 02, D-4, D-5 and its guides |
| `algorithm` goes up for every change of the bytes | 02, D-6 and 03, D-2 |
| `run` and `beside`, the section of the HTML standard, and the draft schema that 03 extends | 03, D-2 and D-8 |
| The sizes of the three slices | Their sketches |
| **Review pass 1:** a failure costs only what it concerns; the build in the record's identity and the guard of `algorithm`; the sentence beside each mark; what A, E and F do together; typed facts for the adapter | The two reviewers' findings, and the lead's decisions P, R to X |
| **Review pass 2:** a reader compares first and asks for the build only when the bytes differ; decision A decides about real option stacks; one place says what blocks a slice; both ways for the drafts of forced versions | The findings of two other reviewers |

## Pull requests

**The numbers of 01, 02 and 03 are sketches:** `tools/prsize` counted a throwaway repository with the planned paths, and
no code. **The others are estimates without a trial diff.** Each specification replaces its number with one from a trial.
"Counted" follows [PR slices](../../../standards/pr-slices.md#count-each-draft-against-its-pinned-base); files under
`testdata/` are fixtures. One worktree, one active branch at a time, and each slice is [reviewed before the next stands
on it](../../../standards/pr-process.md#review-before-stacking).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks | `stage` after its merge |
|---|---|---|---:|---|---|---|
| This plan | `audit-remediation-planner-plan` | `audit-remediation-planner` (#874) | 10 (5 planned; 01 to 03 and a mockup came in) | #874 | `mdlint`, `docguard`, a review | Documents only |
| 01 | `planner-01-record-order` | `stage` | 19 (sketch), 34 fixtures | The decisions that [block it](#the-list); fresh evidence | Rows 1 to 8, each a test | A function that nothing calls. Three existing Go files of Audit changed, with the same output |
| 02 | `planner-02-bundle-record` | `stage` | 37 (35 in the sketch, two guides added by hand), 42 fixtures, 1 mirror | 01; the decisions that [block it](#the-list) | Run and replay equal; no old expected output changed | Checkpoint 1 |
| 03 | `planner-03-page` | `stage` | 46 (38 in the sketch, eight added by hand), 16 fixtures, 1 mirror | 02; the decisions that [block it](#the-list) | Page from the file alone | Checkpoint 2 |
| 03b | `planner-page-form` | `planner-03-page` | 44 | 03 | The page retold from the record | Checkpoint 2 |
| 03c-1 | `planner-one-upgrade` | 13-1 | 57, 22 fixtures | 03f-6, 13-1, the owner's go for the tests | Each major upgrade alone, unless a saved fact links it. Each box has one of two labels | Checkpoint 2 |
| 03c-3 | `shared-runtime-request` | 03f-3, the last slice before it | 38, 17 fixtures, built | 03c-1, 03f-1 | One runtime pull request for two directories | Checkpoint 2 |
| 03d-1 | `planner-audit-data-record` | the branch before it | 37, 11 fixtures, 1 mirror | 03b, 03d-2; the owner's go: given | Facts 1 to 4 of the samples in the record and on the page | Checkpoint 2 |
| 03d-2 | `planner-audit-data-evaluator` | 03b | 13 | 03b; the owner's go: given. Built first | Fact 5 for npm, pnpm and Yarn; replays of the samples | Checkpoint 2 |
| 03f-0 to 03f-6 | [six branches](03f-runtime-sources.md#the-slices) | the branch before each | 10 to 38 | 03d-2; for the page 03c; the owner's go | A new run replays to its own bytes. An old run that differs is refused with a clear message | Checkpoint 2 |
| 03e | `planner-audit-run-identity` | the branch before it | 41, 1 fixture, 3 mirrors | 03b, the owner's go | A replay keeps ID and hash; old folders stay valid | Checkpoint 2 |
| 04a | `planner-04a-plan-query` | `stage` | 11 | 03 | The query prints what the file has, and refuses what is not proven. No existing test changes | A command that the Agent's cards do not name yet |
| 04 | `planner-04-agent-reads` | `stage` | 32 | 04a, card texts and changed tests approved, the decisions that [block it](#the-list) | Consumers agree | Checkpoint 3 |
| 04b-1 | `planner-one-work-format` | `stage` | 28 | 09a, 09b, tests approved | The list can be saved as the work file and gives the same page | One form for the work |
| 04b-2 | `planner-04b-agent-writes` | `stage` | Not estimated | 04, card texts approved | The work file, the list and the page agree | The page follows the work of the Agent |
| 05a | `planner-report-one-plan` | the branch before it | [counted in the contract](05-two-documents.md#files) | Tests approved. Built before 04, because no Agent reads `report.html` | No plan section in `report.html` for a project that has steps on the page | The report links the page; `digest.md` still has rows |
| [05b](05b-digest-and-summary.md) | `planner-05b-digest-summary` | `stage` | 41 | 05a. Its tests were decided by the lead on 2027-01-01, not yet seen by the owner | No action table in `digest.md` or `summary.md` for a project with steps on the page | The move is complete in the product |
| 05c | None | | 0 | | [Met already](05-two-documents.md#what-is-left-of-05c): the gallery has the plan pages since 2026-12-30, and a test compares each page with its command's output | Checkpoint 4 |
| 06 | `planner-06-agent-options` | `stage` | 25 | 04, card texts approved, the decisions that [block it](#the-list) | Two stacks from F1 and F2 | The Agent can build a fork; none is made yet. Built before 07 only so that no fork is shown that nobody prepares |
| 07 | `planner-07-option-a` | `stage` | 35 | 06, cost check, tests approved, the decisions that [block it](#the-list) | Counts against step 0 | Checkpoint 5 |
| Owner decisions | `owner-decisions-build` | `stage` | 25 | 04, texts approved | Its own criteria | Entries are read and followed |
| 08 | `planner-08-held-decisions` | `stage` | 15 | Owner decisions | The printed line works | The page shows held decisions |
| 09 | `planner-09-agent-notes` | `stage` | 25 | 04b-2 | A contradicting note is refused | Stage 2 of the page |
| 10 | `planner-10-plan-pr` | `stage` | 20 | 08, 09, the decisions that [block it](#the-list) | Two runs, one pull request | The plan's pull request |
| 11 | `planner-11-failed-target` | `stage` | 25 | 07 | Equal bytes with the list | Checkpoint 6 |
| 12 | `planner-12-rounds` | `stage` | 10 | All | The rounds | Checkpoint 7 |
| Docs | `docs-remediation-workflow` | `stage` | 7 | 04b-2, 00b, 05b | Every command in the guides was run; `mdlint`, `docguard` | The whole workflow is documented |

- **Size.** No slice reaches `warn_files_per_pr` of [`.zazz/settings.yaml`](../../../settings.yaml), and no fixture count
  reaches its own warning. So none of the three specifications proposes a split. But the first estimates of these
  three were too low by a quarter to a half. By the same measure 05b and 07 would come to about the warning. Their
  specifications make the trial first and plan a split by review concern if it is needed: 07 by evaluation and output. 05b came to 43 counted files and is one slice.
- **What 01 edits.** `LeavesLine` in `facts/recommendation_after.go` gives the existing rule a name that another package
  can call. The [table of ecosystems](../../../../audit/internal/model/ecosystems.go) gets one field, "versions state a
  line". `digest/classes.go` reads that field and no longer asks for `python` by name. No output changes.
- **Why 05 has three slices.** The three files have different readers and tests. 05c holds output that a command writes
  again; what is generated is declared, with the command. Between 05a and 05b the plan stands in `digest.md` and in the
  record. This is still checkpoint 3, not a new state for a user of the page.
- **While a parent waits for the owner's merge,** the next slice can stand on the parent's branch after its review. Its
  base is then that branch, and it is counted against it. The column "Base" shows the state after the parent merged.
- **Independent work.** 05a, 06 and the owner decisions each need only 04. They are built one after another in this
  worktree. When the approval for one is open, the next of them can start from `stage`. 05 goes first when nothing is
  open, because it ends the double state. 09 needs nothing from 05 to 08. 11 can move behind 12.
- **Backing out.** 01 to 04 add. Reverting one leaves the report as it was. After 05b, a revert goes from the top:
  05c, 05b, 05a.

### Who owns each shared contract

| Contract | Owner | Later slices |
|---|---|---|
| **The schema of the record** | **01 writes it, 02 publishes it** | Add optional fields only, each owned by the specification that adds it, and raise `algorithm`. 03 adds `run` and `beside`. A change of meaning needs a new schema version and a change of 01's contract. Fields for notes (09) go into the notes record |
| Whether copies were computed, and what a project has today | 02 (`digest.AffectedCopies`), which fills the input that 01 defines | — |
| Places, shape, units, order | 01 | No later slice works out a place |
| Building the record again, its notices and its refusals | 02 | 04a uses the same function |
| The saved bytes for each `algorithm` | 02 (`audit/testdata/remediation-plan/expected/`) | A slice that raises the number adds a folder and changes none |
| What a failure costs, and exit 3 | 02 for the record, 03 for the page | — |
| The labels and the text of the page | 03 | 08 and 09 fill places that 03 names |
| The plan evaluator's version | 07, the only change of it in this series, with 11 if its input needs one | — |
| The words for a held decision | `owner-decisions.md` | 08 quotes them |

## User documentation

A guide changes with the behavior that it describes, and not before.

| Slice | Pages | The question that the guide must answer |
|---|---|---|
| 02 | Ten pages. `docs/automation.md` (exit 3), and nine under `docs/audit/`: `reference/records.md`, `findings-schema.md`, `query.md` (validate, schema), `how-it-works.md` (list of files), `reference/manifest.md`, `reference/commands.md`, `reference/rules/evidence.md`, `guides/troubleshooting.md`, `guides/ci.md` (exit 3) | What is this file, and can I trust a copy of it? What does a difference mean? |
| 03 | New `docs/audit/guides/remediation-plan.md`; a pointer in `guides/results.md`, `guides/recommendations.md`, `docs/audit/README.md`; `docs/remediation/README.md`; the new fields in `docs/audit/reference/records.md`; and the six guides that name the files of a run or exit 3 | How do I read the plan, what does each warning mean, where can I stop? It says that the report has the plan too, for now |
| 04a | `docs/audit/query.md`, `docs/audit/reference/records.md`, `docs/audit/agents/README.md` | How does a program read the plan, and what does a refusal mean? |
| 04 | The ten pages in its table ["Files"](04-agent-reads-the-record.md#files), such as `docs/agent/how-it-works.md` and `docs/agent/running-a-remediation.md` | What does the Agent take from the plan? |
| 05a, 05b | `guides/results.md` ("Read the first screen", "Read the digest", the worked example), `guides/recommendations.md`, `guides/saved-audits.md`, `guides/ci.md`, `query.md`, `reference/records.md`, `reference/rules/planning.md`, `docs/dependency-remediation-flow.md`, `docs/remediation/audit/choosing-an-upgrade.md`, the root `README.md` where it names `digest.md` | Which document answers which question? |
| 05c | `docs/samples/README.md`, `docs/samples/dependency-audit/README.md` | Where is a real example of each? |
| 06, 07 | The plan guide; `docs/remediation/audit/choosing-an-upgrade.md`; `docs/agent/planning-review-units.md`; `reference/candidate-data.md` | How do I choose between two options? |
| Owner decisions, 08 to 10 | `docs/agent/owner-decisions.md`, `docs/remediation/shared/pull-requests.md`, the plan guide | How do I answer what a merge cannot? |

**The check that follows a guide.** In 03, 05b and 12 a person or an agent that did not write the guide opens the
output of a real run and follows the page step by step. It writes down each place where the output and the text differ.
05b does it for one npm, one PHP and one Python project, because these three have the three sources of steps.

### The data that the page is missing

The owner asked for this piece on 2026-12-29, to be built after the page. What Phase 1 fixes by itself is not in it: that is slice 07.

| # | Fact | Today | Pull request |
|---:|---|---|---|
| 1 | Which library asks for the old version of a forced package | **Built.** Before: Audit reads the asked ranges when it finds that a version is forced, and does not save them in the record. It can name the library and its range for all 39 forced versions of the samples | 03d-1 |
| 2 | Python: the package whose fix is missing or not complete | **Built.** Before: the record has only the pins with a full fix, so the page says "1 more" without a name. In all three Python samples it is `pyjwt`: 2.15.0 fixes its advisories but one, `CVE-2025-45768` | 03d-1 |
| 3 | Python: the listed packages that must move with a fix | **Built.** Before: Audit can ask PyPI (`requires_moves`, [specification 33](../../audit/33-python-pins-to-move.md)). The record does not take it, and the saved samples were made without it | 03d-1 |
| 4 | "No release with a fix" | **Built.** Before: it can be lost on the way: for `elliptic` 6.6.1 in juice-shop another recommendation has the answer `no_clearing_release`, and the plan says `requires_resolution` | 03d-1 |
| 5 | Whether today's runtime is enough for an update or a forced version | **Built.** Before: not saved for many steps, 67 of 74 in capital's `frontend` | 03d-2, 03f-0 |

**Which run it is.** The owner added on 2026-12-29 that a plan must be tied to one audit run: a UUIDv7, the time, the target
repository and a hash. That is [03e](03e-audit-run-identity.md). It does not depend on the facts above.

**The order of building** (owner, 2026-12-29: "prioritize the audit data bundle, since the remediation plan builds on that"). First what
the bundle saves: 03e, 03d-1, 03f-0, 03f-1 (built, [waits for the owner](03f-runtime-sources.md#existing-tests-and-saved-outputs)), 03f-4 and 03f-6 (built, wait for the same). Then [13](13-python-version-set.md) (owner, 2026-12-29: "do spec 13 right after the
two runtime slices"). Then the plan and its page: 03c-1 (built, waits for the same), 03f-2, 03f-5, 03c-3. Last 03f-3.

**What stays open for Python.** A flat `requirements.txt` does not say which package brought in which. Fact 3 says what must move
together; it does not give the order or the parent. The specification decides whether that is enough for an ordered plan. It is not.
[Specification 13](13-python-version-set.md) finds one set of versions that fit together. It comes right after 03f-4.

### The page after the work

The page is a file. It does not change by itself when a pull request is merged (owner, 2026-12-29). Slice 04b owns point 1, and slice 09 the others:

1. **What became of the plan.** The remediation saves which planned pull request became which real one, in a record of its own.
   The page is then drawn again from both records, with links and states, by the
   [rules of the page](../../../standards/remediation-plan-page.md#after-the-work). The record's form and the page are built in
   [09a](09a-page-after-the-work.md). The Agent writes the record from 04b-2 on. For links and states alone, the page has
   [one list](09b-pull-request-list.md) that a person can change in the page itself (owner, 2026-12-30). The Agent writes
   the record and not the list ([O8](#two-files-each-with-one-job)).
2. **A refresh after a merge.** Proposed by the lead: one command that a person or CI runs. It reads the states of the saved
   pull requests, saves them with the time, and draws the page again. It needs no model. The page says when the states were read.
3. **What is really fixed** comes from a new audit and not from the states.

Open, in the list below as [Q11](#the-list): whether point 2 is that command, and whether CI runs it after each merge.

### Two files, each with one job

Decided by the owner on 2026-12-30 (O8). The question was whether one JSON structure can define the plan's options, so that
the page and the Agent both use it. For the plan it exists: `remediation-plan.json`. The Agent reads it from 04 on.

| File | Written by | Says | Changes |
|---|---|---|---|
| `remediation-plan.json` | Audit | What to do: steps, commands, order, the place of each step (common, Option A, Option B) | Never. A new audit makes a new plan |
| `remediation-work.json` | The Agent, from 04b-2 on. By hand until then | What became of each planned pull request: state, number, address, tests, and why one was not made | After each pull request |

- **The Agent** reads the first file and writes the second. It never edits the HTML page.
- **The page** is drawn from both, by `audit plan draw` in the plans folder and by `audit report` in a run folder, and is only a view. It does not read the work file by itself, so the Agent
  runs `audit plan draw` after it wrote the file.
- **Why not one file:** the work file names the plan by its SHA-256. Progress inside the plan would change that hash after
  the first pull request, and nobody could show that the plan is still the one that Audit made.
- **The list in the page does not replace the work file.** It would lose the test results, the time of reading, and what the
  choice between two options needs. It becomes a copy of the work file in the same format. Without a work file, a person can
  still change the list by hand, and `audit report` keeps the change.

**One format for both.** 09a and 09b had two. [Specification 04b](04b-plan-and-work-files.md) settles one set of keys, with these limits:

1. No field of the work file is lost. Tests stay a field and do not become text in a note.
2. A page that was saved with today's list is still read, or `audit report` says why not and leaves it.
3. One reader in Go checks both. The script of the page asks for the same rules.
4. The plan record, its schema and its `algorithm` do not change.

### User guide and workflow documentation

The owner asked for this task on 2026-12-29. It is one pull request, after slice 04. **Written on 2027-01-01** by the lead, not yet seen by the owner.
The guide for the owner was already rewritten with the page and its slices, so only the page on the whole way and the links were missing. The slices in the table above still
correct each fact that they change. This task writes what goes across them: the way from an audit to a merge.

| Page | Today | What the task writes |
|---|---|---|
| [From audit to fixed dependencies](../../../../docs/dependency-remediation-flow.md) | Does not name the remediation plan | The workflow with a diagram: run Audit, read the plan, let the Agent prepare and test every pull request, merge or close each one, run Audit again |
| [Read the remediation plan](../../../../docs/audit/guides/remediation-plan.md) | Describes the first form of the page | A guide for the owner: phases and options, the path, what a merge and a close lead to, what stays open. The pull request that changes the page corrects the words that the guide quotes; this task rewrites it as a guide |
| [Running a remediation](../../../../docs/agent/running-a-remediation.md) | Does not say how to work through the pull requests of a plan | How to review them in order, and which later ones to close with a closed one |
| The indexes of `docs/`, Audit and the Agent, and the README | No link to the workflow with a plan | One link each |

- **Independent or stacked** (owner, 2026-12-29: "make sure it gets documented in 'How it works' and the user-facing docs"). The pull
  request of 03c MUST bring [How Audit works](../../../../docs/audit/how-it-works.md#the-dependency-remediation-plan) and the owner's
  guide up to date: the two labels, why some must be stacked, how to merge a stack on GitHub with `gh-stack` and by hand on a host
  without stacks, such as Azure DevOps, and what to do when one in the middle is closed.
- The guides MUST describe only what is built. That the page links to the real pull requests was built in 09a, and that the Agent
  writes their record in 04b.
- Screenshots and examples come from a sample application, never from a private project.

## Tests and evidence

### Fixtures

| Case | Source | State |
|---|---|---|
| npm, two projects, a runtime step | juice-shop | Replays today |
| pnpm, workspace, forced versions of both kinds | vuln-nextjs | Replays today |
| Yarn 1 beside Python without a plan | capital | Replays today |
| PHP, one stack, a runtime raise beside it | vuln-symfony | **Refused today.** Needs a fresh run |
| Yarn 4 and Yarn 1, a child across a line under a patch of its parent | vuln-yarn-berry, vuln-yarn-classic | **Refused today.** The same |
| Python and PHP in Git, as whole small folders (02) | ThreatByte, DVWA | Replay today. ThreatByte's saved text has a stranger's local path, which must not be committed ([decision V](#decisions-for-the-owner)) |
| Python with an ordered plan | `audit/testdata/agent-intake/python-eol-plan` | Made up. No real one is known |
| Fork, fork without common steps, migration on top, migration alone, no plan | Records F1, F2, M1, M2, N, [written by hand](java-requirements.md#how-it-is-checked-now) | To be written in 01 |

A fixture for 01 is small: the rows of a project and its plan, not the whole bundle. The published samples cannot serve.
They hold no rows, and they are from evaluator 13, without `plan.unconfirmed`. Fresh runs need the network and no paid
model.

### Which existing tests and saved outputs change

| Slice | Changes | Basis |
|---|---|---|
| 01 | **None.** Three existing Go files are edited and give the same output | Read. Shown by the full test run in 01, criterion 19 |
| 02 | **One existing test:** the list of schemas in `TestSchemaKeywordSubset` (`audit/internal/schema/schema_test.go`) gets one name, and the assertion stays exact. No saved output changes: the record is a new file at the top level, and `run.json`, `report.html`, `digest.md` and `summary.md` keep their bytes | The test was read. The author of 02 ran the tests of `audit`, `agent`, `internal` and `tools` with a placeholder file |
| 03 | No existing test and no output of Audit. **Files that 01 adds under `testdata/`:** the draft schema gets the new optional fields, and five hand records get another `algorithm` unless [decision M](#decisions-for-the-owner) avoids it. The record's saved bytes of 02 stay; those of algorithm 2 stand beside them | Read in the three specifications |
| 04 | Five guidance tests in `agent/install/` pin sentences with the old order. [04 lists them](04-agent-reads-the-record.md#existing-tests-that-change) with the proposed phrases | Tried in a copy, and approved by the owner on 2026-12-31 |
| 05a | `audit/testdata/golden/vuln-nextjs.report.html`, `audit/testdata/enrich/vuln-nextjs.enriched.report.html`; tests in `report_decisions_test.go`, `audit_views_test.go` and `audit/internal/report/`, among them `scope_note_test.go`, which looks for the plan line and "Actions in order" | Found by text search |
| 05b | `golden/*.digest.md` and `*.summary.md` with rows; `enrich/vuln-nextjs.enriched.summary.md`; the seven folders of `audit/testdata/digest/`; `digest.md` and `raw/run.json` of `agent-intake/`, because the manifest names the digest; tests in `audit/internal/digest/`; the two guidance tests. **Read these too:** `audit/cli/saved_vendored_test.go` and `audit/cli/unsupported_projects_test.go` name sections. They and the six files of `audit/testdata/maven/golden/` stay when "Left open" stays, as [proposed](#which-sections-leave-in-05) | Found by text search |
| 05c | `docs/samples/dependency-audit/` | Generated |
| 07 | A new evaluator version. Saved outputs that name it or hold a plan, such as `agent-intake/` | By analogy with earlier versions. To be listed in 07 |

`audit/testdata/runtime/pre-target/` and `recommendations/` hold saved bundles that tests read as inputs. They stay as
they are, because they show that an old bundle is still read. Specification 05 checks the use of each. Every pull request that changes an existing test or
saved output, so 02, 05, 07 and perhaps 03 and 04, begins
with the test change alert, lists each file and case, and waits as a draft for the owner's approval.

#### Which sections leave in 05

Proposed, so that the slice can be estimated and the owner can approve its tests. Specification 05 confirms it against the
code. The test for a section: does it say what is wrong and what the run saw (it stays), or what to do and in which order
(it leaves)?

| File | Leaves | Becomes the summary line and the link | Stays |
|---|---|---|---|
| `digest.md` | "Actions in order", "Commands and notes", the refresh, parent and override sets, "Python pins that have to move with a recommended release" | One line for each project with a plan | "Verdict", "Run conditions" (with the wheels, the floors and "Fixes too new to install"), "Support ends within twelve months or is unknown", "Left open", "Selected copies of …", workspace members, publisher advisories, "Not shown" |
| `summary.md` | "Actions in order", "Python pins that have to move with a recommended release" | The same line | "Verdict", "Run conditions", "Left open", "Coverage", "Selected copies of …", workspace members, support dates, runtime lifecycle, "Run evidence", "Failure threshold", publisher advisories |
| `report.html` | "Actions", "Proposed remediation plan", "Proposed changes", "Python pins that have to move with a recommended release" | The same line, in the "Remediation overview" | "Left open", "Needs a decision" (why a copy remains), "Selected copies of …", everything on findings, coverage, runtimes, sources, and **the runtimes that are at their end.** They stand today as "Phase 0" inside the section that leaves, and move to "Runtime lifecycle" |

**05b is built in another way in two points:** a section leaves only for a project whose steps stand on the page, and [the list of Python pins stays](05b-digest-and-summary.md#d-3--the-list-of-python-pins-stays) in `digest.md` and `summary.md`.

*Why the Python pins leave:* they say what must move together, so what to do. The record must hold that first; until it does,
the section stays.

*Why "Left open" stays:* what stays open is also what is wrong. The Agent's cards read more than the plan in `digest.md`:
`cooldown.md` the young fixes, `strategy.md` the support dates, `runtimes.md` the wheels and floors. `audit query` reads its
totals from "Verdict" and "Run conditions" (`ParseTotals`). All of these stay, so none of these readers changes.

### New rules that need a mutation check

Each is switched off once in isolation, and a named test must fail:

- the minor number below 1.0, in the rule for leaving a line
- the split of a member whose versions have two places
- the refresh that needs a declared step only when every recommendation has one
- a step that stands after what it needs
- the mark and place of a forced version
- the runtime unit below the lowest step that needs it
- the balance check, and that what a step needs is below it
- a failure that stays with the project, the record or the page that it concerns
- the comparison with the record built again, and the build that is asked only when the bytes differ

## Costs

**What may cost:** the second evaluation of slice 07. The record and the page are small beside it: the largest saved
`dependencies.jsonl` is about 129 KB.

| Bundle | Saved live run, total | Of it `candidate_evaluation` | Replay today | Replay with the bounded search |
|---|---:|---:|---:|---:|
| juice-shop | 33.1 s | 15.4 s | 1.9 s | 1.6 s |
| capital | 49.8 s | 3.4 s | 0.5 s | 0.5 s |
| vuln-nextjs | 16.5 s | 9.8 s | 1.1 s | 0.9 s |
| NodeGoat (182 copies) | not looked up | not looked up | 2.6 s | 2.2 s |

From `raw/run.json` of the saved runs and of step 0. One run each, so they show a size and no more. The replay with the
bounded search runs today's search for each controller, and a second one where the target leaves its line, as decision B
says. It makes one plan and not two, so the second consolidation and the second set of next steps are not in the number.
Slice 07 can cost up to about as much as `candidate_evaluation` again: about 15 s of 33 s for juice-shop.

**Investigation threshold, proposed:** look for repeated work when `candidate_evaluation` grows by more than half, or
the whole run by more than a quarter, on any of the four. It is no hard limit. **How to measure:** the same saved
inputs, before and after, offline, five times each, the middle value; peak memory; vuln-symfony as a control in which A
equals B; then one live run of juice-shop for new requests, because step 0 saw one missing package there and one in
vuln-nextjs. The first thing to try is to use the trials of the first search again in the second.

## Decisions for the owner

**One list for the plan and for specifications 01, 02 and 03. None is decided.** Each row is a recommendation, and says
whose. The specifications point here for what they inherit. P and R to X came with review pass 1. Q1 to Q10 are questions of the
[proposal](../../../proposals/remediation-plan-for-the-owner.md).

### What A, E and F do together

**With all three as recommended, no measured project gets two stacks.** Not one of the seven with rows, and not the PHP one.
With Option B as today's plan (A), a fork needs a step that only Option A has (E). In every measured project such a step is
a forced version, and forced versions do not count (F). Each project gets one stack, with one or two places to stop.

| Decided | Measured projects with two stacks |
|---|---|
| A, E and F as recommended | **0 of 7** with rows, 0 of 1 without |
| F the other way: forced versions count | 3 of 7: vuln-nextjs, juice-shop's `frontend`, NodeGoat, each only through forced versions |
| Option B "clears the most" (A the other way), F as recommended | **2 of 7**, made of ordinary steps: vuln-nextjs (`next` 15.0.4 to 15.5.31 or to 16.4.6) and capital's `frontend` (in A `cypress` and `superagent` stay, with `tmp`, `cookiejar`, `form-data` and `qs` refreshed; in B `cypress` 16.6.0 and `superagent` 10.4.2). Only the first writes two versions into one value |
| F the other way, and Option B "clears the most" | 5 of 7 |

**So decision A decides whether there are real option stacks, and F only whether forced versions make one.**

- **What the owner gives up with A as recommended:** the two real choices of the third row. In vuln-nextjs the page
  would not offer `next` 16.4.6, and in capital it offers `cypress` 13.0.0 and no upgrade of `superagent`.
- **Why the lead still recommends it:** in vuln-nextjs "clears the most" cleared 9 copies, where today's plan clears 10. Two
  saved bundles, juice-shop and vuln-nextjs, each lack the data of one package for it. It makes both plans new, so 07 has
  two new evaluations and not one. It stays recorded and can come later.

From the
[saved rows of step 0](../../../evaluation/audit-remediation-planner-step-0.md#forks-on-the-rows-with-nodegoat). Two reviewers derived the
counts again; `forks.py`, named there, prints all four. Seven projects, most of them built to be vulnerable, do not show
how often a fork is met.

**What it means for the build.** The owner asked for two option stacks that the Agent prepares both. Slice 06 (about 25
files) and the fork of 07 are built and tested on forks written by hand (F1, F2), until a real project gives one.

**The choice, decision T. It is the owner's, and nobody has made it.** With A the other way, 07 would show real forks, and 06
is then needed before it.

| | 06 before 07, as the plan stands | 06 behind 07, built when 07 shows a real fork |
|---|---|---|
| For | No fork is ever shown that nobody prepares. The Agent is ready on the first day | No slice for a case that nobody has met yet. A real fork then shows what 06 must do |
| Cost | About 25 files and one approval of card texts, proven on hand-written records only | Between 07 and 06 a fork can be shown that the Agent does not prepare. The page must say so there, and 06 then comes under pressure. The rule "no fork is shown that nobody prepares" is given up for that time |
| Checkpoint 5 | Also has "the Agent prepares both stacks" | Without it, until 06 |

### Answer before

**The column "Blocks" of [the list](#the-list) says what a slice waits for, and no other text does.** This table is a view of
it, sorted by the first slice that waits. If the two differ, the column holds.

| Answer before | Rows |
|---|---|
| 01 | A to F, I, M (1), P, R, U, X, Q1. One "confirm all" is enough |
| 02 | G, L. Not needed for 02, but cheap to change only until it is merged: W, and the units of J in the record |
| 03 | M (2), N, O, S, Q5, Q6, Q9, Q10 |
| Later | H before 05, T before 06, Q7 before 10 |
| Nothing waits | K, W; V is for information |

### The list

| # | Decision | Recommendation | Blocks | If decided otherwise |
|---|---|---|---|---|
| A | Option B is today's plan, the nearest line that clears | Lead: confirm, with [what it does together with E and F](#what-a-e-and-f-do-together) | 01 (its start; its rules do not change), 07 | 07 evaluates two plans. 2 of 7 projects then get two stacks of ordinary steps |
| B | Option A in two steps: derived from the saved plan first, evaluated later | Lead: confirm | 01, 03, 07 | No first place to stop before 07 |
| C | The plan is the project's rows when Audit computed its copies, else its plan actions ([row 1](#where-the-code-differs-from-a-decision)) | Lead: confirm | 01, 02 | With plan actions only, capital's plan covers 24 copies and not 90. **As recommended,** a project without rows gets no step from a next step of an open package: one refresh in vuln-symfony, `symfony/dom-crawler`. The other way is that plan actions are read with their next steps |
| D | A step leaves its line by `change_size`, and the place follows the declared value | Lead: confirm | 01 | With a strict reading a child takes its parent out of Option A |
| E | Two stacks only when some steps are only in A and some only in B | Lead: confirm | 01 | The rule for the shape changes. With "one value, two versions" fewer forks are drawn |
| F | Do forced versions count when two options are compared? | Lead: no. Only ordinary steps make a fork. Otherwise 3 of 7 projects get two stacks, one of them for `ws` 8.23.1 against 8.23.4 | 01, 07 | The rule for the shape counts them, and more projects get two stacks |
| G | The record is not named in `run.json` and is proven by building it again (02, OQ-2) | Lead, checked by the author of 02: confirm | 02 | The run schema, two readers of the Agent and saved manifests change. 02 is specified again |
| H | `summary.md` loses its action table too, and [these sections](#which-sections-leave-in-05) leave the three files. `dependencies.jsonl` stays as evidence for one dependency, and the guidance no longer takes an order from it | Lead: confirm | 05 | The plan stays in a second place |
| I | A step waits only because the project does not say which runtime it uses (15 of 24 plan actions in capital). Does a runtime raise stand below it? | Lead: no. The page warns, and the Agent measures the runtime first. Today the Agent's code holds such a step until the runtime is verified | 01, 04 | Most of capital's plan stands on the raise |
| J | **Settled: way 1, one for each.** The [page standard](../../../standards/remediation-plan-page.md#a-decision) and the page show it so, and 04 follows them. The question was: How many marked draft pull requests does the Agent open for forced versions? (01, OQ-2) **(1) One for each:** 36 in NodeGoat, 20 in capital's `frontend`, 11 and 4 in juice-shop, 2 in vuln-nextjs, 1 in each vuln-yarn. **(2) One for the forced versions of a part:** at most 2 for a project, one on the common steps and one on Option B, and at most 3 once Option A is evaluated (07) | **The owner's choice.** Lead: keep one unit for each in the record, because it is the data, and decide in 04, which builds the Agent's side. `owner-decisions.md`, D-1, says literally "in a marked draft of its own", which is way 1 | 04. Not 01: the record is the same in both ways | Way 2 needs D-1 of `owner-decisions.md` changed with the owner's approval, and the owner's merge then answers for all versions in the draft at once. Joined units in the record itself would change R8 of 01 and, after 02 merged, raise `algorithm` |
| K | A forced version that crosses a line stands on Option B's trunk, also when it does not need the migration (01, OQ-3) | Author of 01: keep it until 07 judges the parts | Nothing | It stands on the common trunk with the same mark |
| L | May 02 add one name to the list in the existing test `TestSchemaKeywordSubset`? (02, OQ-1) | Author of 02: approve | 02 | The schema cannot be published, and 02 cannot be built as specified |
| M | May 03 change files that 01 adds under `testdata/`? (03, OQ-3) (1) `algorithm` in five hand records. (2) The draft schema, which must equal the published one, gets the optional fields | Author of 03 for (1): avoid it; 01's test compares `algorithm` with the constant. Editor of this list for (2): approve, as fields are only added | 01 for (1), 03 for (2) | (1) 03, and each later slice that raises `algorithm`, changes five saved files. (2) The draft must be kept outside `testdata/`, which changes 01 and 02 |
| N | May the first place to stop be recommended without its true count? (03, OQ-4) | Author of 03: yes, the sentence promises no number | 03 | "No recommendation at this stage" for every project with two places to stop, until 07 |
| O | May 03 add a section on this page to the [HTML standard](../../../standards/html-reports.md)? It would say: no view selector, not the two disclosures of a report, one blue for severity, amber warnings | Author of 03: yes, short, in the same pull request | 03 | The page needs a view selector and both disclosures, or the standard changes in a pull request of its own first |
| P | A failure costs only what it concerns. A project that cannot be placed says so, and the others keep their plans. A record or a page that cannot be written does not stop the publish: a line on standard error, and exit 3. **A project that cannot be placed does not change the exit code:** a CI job sees 0 and one line on standard error, and the record, the page and later the report say it | Lead: confirm. The run is unattended, and one project of thirty must not take the plan from the rest. Exit 3 is what `run` gives today for a folder in which one project failed | 01, 02, 03 | Without exit 3, as for a digest that was not written today, a missing file is one line on the console and nothing else. With exit 3, a CI job that only wants the gate fails for a missing plan. Exit 3 goes before the threshold's 1, as today; the lines `threshold met:` still stand on standard error. For a project that cannot be placed, the other way is exit 3 there too |
| R | The record names the build that wrote it, in the form of `run.build` in `run.json`. Another build is a notice, not a fault, and only when the bytes differ ([the order of the checks](02-record-in-the-bundle.md#d-4--how-validate-proves-it)). `plan_mismatch` needs the same build, algorithm and evidence. A test pins the bytes | Lead: confirm. A one-line repair of a text cleaner already makes today's replay check refuse a bundle that nobody touched. R does not repair that refusal | 01, 02 | Without the build, an honest older record is called wrong each time when `algorithm` was forgotten |
| S | Until `owner-decisions.md` is built (checkpoint 6), the page says beside each mark that the Agent does not ask today | Lead: confirm | 03 | "Owner decisions" is built directly after 04. The sentences then change at checkpoint 3, and its approval of card texts stands before the move of 05 |
| T | Is 06 built before 07, or deferred until 07 shows a real fork? | **None. The owner's choice**; [both ways and their cost](#what-a-e-and-f-do-together) | 06, 07 | — |
| U | Audit offers a forced version also when a library's range could not be read. The record then says "not known" | Lead: treat it as forced, a marked unit of its own. `owner-decisions.md`, D-1, decides by the range and does not say what holds without one. No saved sample has the case | 01 | It is an ordinary step, and a version that a library may not accept stands below other work |
| V | For information: the saved output of ThreatByte has a stranger's local path, inside the text of a published advisory | Lead: it is not committed. Another sample, or the path replaced as Audit's own cleaning does, with every digest that depends on it corrected. One test shows that no new fixture, a compressed one after it is unpacked, has a path of a home folder, another that each replays | Nothing | — |
| W | Two projects raise the same runtime, such as juice-shop's two parts from Node.js 22 to 26. One pull request or two? | Lead: two in the record, because no saved data says where the runtime is set, with the page's sentence. The Agent joins them when it finds one file | Nothing | A unit can belong to two projects, and the record needs a level above projects. That is cheap only before 02 |
| X | There is a second option only when Option B has an ordinary step of its own. Without one, forced versions that leave their line stand on the common trunk with their mark, and an Option A that holds all of B and more is given as the one plan. **Open for 07:** when neither plan holds the other. Option B's only own steps are then forced versions, and Option A has a step that B lacks, or solves by an ordinary step what B forces. 07 must say which plan is given, and name what it leaves out. No measured project has this | Lead: confirm. So the shape and the places cannot contradict each other | 01, 07 for the last part | One more word for the shape, and a page with "Option A" beside one stack |
| Q1 | A runtime that is at its end only through who publishes the build: an early pull request that changes the build and keeps the line? | Lead: yes, as one rule. No shipped ecosystem reads the publisher yet, so only the record M2 holds it | 01 | M2 and the rule for a runtime that no step needs change |
| Q5 | Affected copies where Audit counts copies, packages elsewhere, always named? | Lead: yes | 03 | The lines that name the unit change |
| Q6 | "The same page" means the same sections, order, labels and colors, with a list of differences? | Lead: yes. The [list](03-page-stage-1.md#against-the-accepted-page) is approved with the first generated page | 03 | The list and the page change |
| Q7 | Does the plan's pull request stand beside the stack, and is the page a file in it? | Lead: beside it. Decide with it whether the page is a tracked file: a merged file keeps a list of open weaknesses in the history (`owner-decisions.md`, D-3, leaves this open). The proposal recommends a file | 10 | Only 10 changes |
| Q9 | Does stage 1 give a recommendation? | Lead: yes, by a fixed rule that is printed, with "if its trial holds" | 03 | The rule is left out, and the box says that the Agent recommends at stage 2 |
| Q10 | Colors: the accepted page or the standard for HTML reports? | Lead: the accepted page. Author of 03: with two values changed. "High" becomes `#2272cf`, because white on the accepted `#257de0` has a contrast of 4.13 to 1 and the standard asks for 4.5; "Low" gets a color | 03 | The page takes the severity and flag colors of `report.html` |
| Q11 | How does the page follow the merges, because it is a file on the owner's machine? | Lead: [one refresh command](#the-page-after-the-work) that a person or CI runs | 09 | The other way is that only a new audit draws the page again |

Questions 4 and 8 of the proposal are answered by decisions O2 and O3. Question 3 is answered when the owner confirms E.
Question 2 is answered by
`owner-decisions.md`, D-1: nothing that does not need the raise stands on it.

### Approvals that the build will ask for

| Slice | What |
|---|---|
| 04, 06, owner decisions, 09, 10 | The text of each changed card under `agent/assets/` and `agent/install/` |
| 02 | One line of one existing test (decision L) |
| 03 | The section of the HTML standard (decision O); files of 01 under `testdata/` (decision M) |
| 05a, 05b, 07, 04 | Each changed existing test and saved output |

## Found on the way

Observations. None is repaired here.

- **Today's unchanged code refuses to replay three saved bundles:** vuln-symfony and both vuln-yarn. No file was
  damaged; each time a reader was repaired after the bundle was made
  ([traced](../../../evaluation/audit-remediation-planner-step-0.md#the-three-refused-bundles)). For vuln-symfony it was
  commit `18f2d1de3`, which changed one regular expression in `audit/internal/model/clean.go`. In both vuln-yarn the
  saved advisory of `path-to-regexp` has no `url`, and today's reading gives one; that was not traced to a commit. So
  `audit report` can still write the record of such a bundle from its saved rows and plan, and `validate` accepts it.
  Only the replay is refused: nobody can evaluate the bundle again, and the Agent refuses it whole. It deserves an issue
  about old bundles of every user. For the fixtures a fresh run is enough.
- When no later line exists and coverage is partial, the search keeps the first release and not the highest of the
  line, which the guide promises (step 0, not checked again).
- **"No fix available" could read as "not known"** (repaired with 03d-1). In `frontend` of juice-shop, another recommendation answers `no_clearing_release` for
  `elliptic` 6.6.1, but the plan's `remaining` entry says `requires_resolution`. The page could then not say "The package has
  no release with a fix", as it does for `elliptic` 6.5.4 in capital. The [specification 03d](03d-audit-data.md) takes the saved answer
  into the record, without a change of the evaluator. `releases_exhausted` is no proof: it says only that today's route has
  no release.

## What this plan does not do

- No Java, Maven or Gradle code. The [requirements page](java-requirements.md) says how Java joins later.
- No "clears the most" for Option B. It is recorded under decision A.
- Flat Python requirements without a set of versions that fits together have no order. Their page says why ([specification 13](13-python-version-set.md)).
- No statement that an application compiles, starts or passes its tests before the Agent tried it.
- No model plans, and no model writes a part of the page. The Agent merges nothing.
- No signed route for forced versions and removals (the rest of issue 478).
- No change of how Audit finds the steps, apart from slice 07.
- This plan alone starts no implementation.

## Risks

| Risk | What limits it |
|---|---|
| Checkpoint 2 lasts, because two approvals stand between it and checkpoint 4 | Both requests go out during the review of 03. The user guide says that the page is ahead of the Agent |
| A derived Option A is read as the best that is possible inside the line | "Derived" stands beside the option. 07 is part of the plan and not a wish |
| The page shows few counts for parts until 07, and looks weak beside the mockup | It is true. The whole plan's count is there from the start |
| The record grows a second set of meanings beside the rows | Each step names its row, and the test that consumers agree compares them |
| Two sources of steps, rows and plan actions, drift | One type of step; the same tests run on both |
| Step 0 is reviewed in part only, and later slices rest on it | Pass 1 derived the read numbers and two of seven replays again, and pass 2 the counts of forks. The rest is reviewed before 07. 01 to 06 rest only on what was read in the code and derived again |
| A change in shared code alters the record's bytes, and nobody raises `algorithm` | The test of 02 fails, **but only for evidence like that of its three fixtures.** Elsewhere the number stays. A record of an older build then still gets a notice and no accusation. Two builds without a recorded revision, or with local changes, cannot be told apart; `plan_mismatch` can then come from the code |
| 06 and the fork of 07 are proven on hand-written records only | Decision T is put to the owner before 06 |
| A sentence on what the Agent does today outlives the card that it describes | Each stands in one table with its source, and the slice that changes the card names the sentence that goes |
| The move breaks a user's script that reads the table in `digest.md` | The release notes name it, and the record is the stable data for scripts |
| The estimates are wrong; those of 01 to 03 were too low | Each specification makes a trial diff first; 05b and 07 plan a split by review concern when the trial comes to the warning |
| No real Python plan and no PHP project that can change its line was found | Both are tested on made-up data and named as such |

## Review record

| Review | State |
|---|---|
| Before the review | On 2026-12-28 one editor (model: Opus) made the plan and 01 to 03 agree with each other. That was no review |
| **Pass 1,** 2026-12-28, pull request #879 at `d8f699359` | Two independent reviewers (model: Opus), neither an author. One read this plan and the measurement: 4 rocks, 12 pebbles, 2 sand. One read 01, 02 and 03: 7 rocks, 12 pebbles, 1 sand. Together 11 rocks, 24 pebbles, 3 sand, no boulder. Repaired by a fixer (model: Opus) that was neither reviewer nor author. The decisions P and R to X are the lead's |
| **Pass 2,** 2026-12-28, at `59c7fe6f4` | Two fresh independent reviewers (model: Opus), neither of pass 1, an author or a fixer. Of the 38 earlier findings, 29 were repaired and 9 in part or with a gap left. New: one read this plan and the measurement: 2 rocks, 9 pebbles, 2 sand. One read 01, 02 and 03: 2 rocks, 7 pebbles, 2 sand. Together 4 rocks, 16 pebbles, 4 sand, no boulder. Repaired by a fixer (model: Opus) that was no reviewer and not the fixer of pass 1 |
| Pass 3 and later | Their findings and outcomes are comments on pull request #879 |
| The results of step 0 | Read in pass 1, [in part](../../../evaluation/audit-remediation-planner-step-0.md): what was derived again and what was not stands at its top |
| The scope and the requirements, pull request #874 | Three passes; their notes for this plan are taken up in 01 (row 2, record M2) and 07 (units and ties) |
