# Audit remediation planner

[Specification history](../../index.md#audit-remediation-planner) · Audit and Remediation · Started 2026-12-27

**State:** started on 2026-12-27, scope changed on 2026-12-28. The [implementation plan](implementation-plan.md) and
[01, 02 and 03](#specifications) are merged ([#874](https://github.com/zazzcode/zazzles/pull/874),
[#879](https://github.com/zazzcode/zazzles/pull/879)) after four review passes. The owner confirmed the
[decisions](implementation-plan.md#answer-before) that block 01, 02 and 03 on 2026-12-28. 01 is merged
([#890](https://github.com/zazzcode/zazzles/pull/890), 2026-12-29). 02 is built, reviewed and marked ready on
`planner-02-bundle-record` ([#903](https://github.com/zazzcode/zazzles/pull/903)); it is not merged. 03 is being built on
`planner-03-page`, on top of 02: draft [#928](https://github.com/zazzcode/zazzles/pull/928).
For the other slices the plan and the [proposals](#where-the-design-is-today) are the source.
**Branch:** `planner-03-page`, from 02's reviewed head.
**Owner:** the project owner.

## What it is

After an audit, Zazzles plans the repair of a project's dependencies as pull requests and shows the whole plan to the
owner on one page. This series specifies how that plan is generated.

## Scope

**Changed by the owner on 2026-12-28.** Release 1.0.0 does not ship Java support. The series builds and ships the plan
for the ecosystems whose repairs Zazzles supports today. Java stays a requirement on the structure, and is not built.

| | What this series does |
|---|---|
| npm, pnpm, Yarn, Python, PHP (Composer) | A real plan and a real page, generated from the run's saved data |
| Java (Maven, Gradle) | Not generated. The [page made by hand for verademo](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html) stays as a mockup of what a Java plan will show |
| The record of a plan, the order of its pull requests, the page | Must be able to hold a Java plan without a change of its structure: [what the plan must hold for Java](java-requirements.md) |

**Why Java still counts.** The plan was first worked out for Java, and Java asks for things that no shipped ecosystem
shows today: a step that is a value in a file and not a command, a runtime with a publisher, no lockfile. A record
made only for what npm needs today would have to change its shape when Java comes. The shipped ecosystems have needs
of their own, such as commands, several copies of one package and packages that must move together. Specification 1
takes those from the saved plans.

**What "ready for Java" means here, and how it is checked.** No Maven or Gradle code is written in this series. Each
row of the [requirements page](java-requirements.md) is stated without a Java word and names the specification that
holds it. It is tested there on real data where a shipped ecosystem has the case, and on
[records written by hand](java-requirements.md#how-it-is-checked-now) otherwise. Shared code gets no condition on an
ecosystem's name
([one rule for every programming language](../../../standards/design-principles.md#2-one-rule-for-every-programming-language)).

| Part | Owner |
|---|---|
| The plan for the shipped ecosystems: its record, the pull requests, the options, the page, the unattended run | This series |
| How the upgrade steps of the shipped ecosystems are found | The [Audit series](../../audit/README.md), as built |
| How the owner answers a decision that a merge cannot answer | The specification [`agent/owner-decisions.md`](../../agent/owner-decisions.md), merged and not built |
| How the upgrade steps of a Maven project are found | [Java recommendations](../../audit/38-java-remediation/README.md). Paused on 2026-12-28; not part of release 1.0.0 |

## What the owner gets

1. **A plan made by Go code in Audit.** It is deterministic and replays without a network. No model plans.
2. **Pull requests in one order:** tests that can fail, then removals of unused packages, then the upgrades that
   both options hold, then what the options add. A change of the runtime stands directly below the work that needs
   it. Nothing else stands on it, unless the owner answered that the runtime is raised first
   ([owner's decisions, D-1](../../agent/owner-decisions.md)).
3. **Two options, A and B, where they differ in benefit or risk.** Option A writes no version outside the line of the
   version that it replaces. Option B has no such bound. The remediation Agent prepares both, also in a run that
   nobody attends, such as overnight. The owner looks at both afterward and merges. The Agent merges nothing.
4. **One page** with the tree of pull requests, what each option clears and leaves open, and what the owner must
   decide. The page is made in two stages: from Audit's data, then with what the Agent found in the project.

**What the two options are in the shipped ecosystems.** Option A is defined by its bound. Option B has no bound, and
**what it prefers where several releases clear is not decided**: the nearest line that clears, or the release that
clears the most. This page does not retell how Audit chooses a release today; the guide has it
([how a route is chosen](../../../../docs/audit/how-it-works.md#how-a-route-is-chosen),
[evidenced routes first](../../../../docs/audit/reference/rules/candidates.md#evidenced-routes-first)). What matters
here is read from saved samples: a plan can hold a step for which a later line is saved as an alternative that covers
more copies. In the pnpm sample, the step for `next` covers 2 copies, and a release of the next line covers 3. So
two stacks side by side are possible in a shipped ecosystem. Open, and not verified:

- **What Option B prefers.** The owner decides. The measurement works out each project in both ways first, and says
  for each project whether today's plan equals one of them.
- **How often the two plans differ** after each is worked out whole. The
  [first step of the outline](series-outline.md#the-specifications-in-the-order-to-write-them) measures it.

Where Option A lies inside Option B, the owner gets one stack with two places to stop, which is question 3 of the
proposal. A Python version states no line, so a Python project gets one stack.

## Rules that hold for every specification here

- One rule for every ecosystem. A part that reads one ecosystem's files is small and separate, and it never judges
  ([design principles](../../../standards/design-principles.md)).
- A statement is made only when what was read decides it. Otherwise the plan says what is open and where.
- Every statement about support, age or a fix links its source.
- A specification names the rows of the [requirements page](java-requirements.md) that it holds, and tests each.
- **"Flexible but not overly complex"** (the owner's motto, 2026-12-28). A project gets one recommended plan, one
  with a few options, or two separate plans. The [use cases and objectives](use-cases-and-objectives.md) record the
  owner's direction and where today's documents differ from it.

## Where the design is today

| Page | What it has |
|---|---|
| [The remediation plan as a page for the owner](../../../proposals/remediation-plan-for-the-owner.md) | The page for every ecosystem, and its questions. Written before the change of scope; a note at its top says what holds |
| [The first page, made by hand for verademo](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html) | The reference for content and styling that the owner accepted on 2026-12-26, and the mockup of a Java plan. A generated page for a shipped ecosystem follows its sections, order, labels and colors |
| [What the plan must hold for Java](java-requirements.md) | The requirements that Java puts on the structure, each without a Java word |
| [Use cases and objectives](use-cases-and-objectives.md) | The owner's direction of 2026-12-28 on the dependency remediation process: a plan made at every run, prepared unattended, approved by merging. The use cases, what happens to a major upgrade, where today's documents differ, and the decisions that are open. Requirements, no contract |
| [Java remediation plans](../../../proposals/audit-java-remediation-plan.md) | The search for Maven, the workflow, the tests and the decisions of 2026-12-26. Its parts that hold for every ecosystem move here |
| [How the remediation framework's documents are organized](../../../proposals/remediation-framework-documents.md) | Where a rule such as "two options, two pull requests" is stated once |

## Specifications

| # | Specification | State |
|---:|---|---|
| 01 | [The record of a plan, and its order](01-plan-record-and-order.md) | Built; merged with [#890](https://github.com/zazzcode/zazzles/pull/890) on 2026-12-29 |
| 02 | [The record in the bundle](02-record-in-the-bundle.md) | Merged with [#903](https://github.com/zazzcode/zazzles/pull/903) on 2026-12-29 |
| 03 | [The plan's page, stage 1](03-page-stage-1.md) | Merged with [#928](https://github.com/zazzcode/zazzles/pull/928) on 2026-12-29. 03b replaced its form of the page |
| 03b | [The page in the owner's form](03b-page-form.md) | Merged with [#951](https://github.com/zazzcode/zazzles/pull/951) on 2026-12-29 |
| 03c | [One upgrade, one pull request](03c-one-upgrade-one-request.md) | 03c-1 and 03c-2 are merged with [#993](https://github.com/zazzcode/zazzles/pull/993), [#999](https://github.com/zazzcode/zazzles/pull/999) on 2026-12-30. 03c-3, the shared runtime, is a draft. The owner approved the [mockup](mockups/runtime-near-eol-maple-shop.html) on 2026-12-29 |
| 03d | [The facts that the page is missing](03d-audit-data.md) | Merged with [#952](https://github.com/zazzcode/zazzles/pull/952), [#958](https://github.com/zazzcode/zazzles/pull/958) on 2026-12-29 |
| 03e | [Which audit run a plan belongs to](03e-audit-run-identity.md) | Merged with [#954](https://github.com/zazzcode/zazzles/pull/954) on 2026-12-29 |
| 03f | [Where Audit looks for the runtime version](03f-runtime-sources.md) | 03f-0, 03f-1, 03f-4 and 03f-6 are merged with [#960](https://github.com/zazzcode/zazzles/pull/960), [#972](https://github.com/zazzcode/zazzles/pull/972), [#990](https://github.com/zazzcode/zazzles/pull/990), [#991](https://github.com/zazzcode/zazzles/pull/991) on 2026-12-29 and 2026-12-30. The rest is a draft, tried on nine saved runs. The owner decided the order of the places, one plan, and the limit of 6 months for every language on 2026-12-29. The tests and saved outputs that change wait for the owner |
| 04a | [A query for the plan](04a-plan-query.md) | Built, draft [#1060](https://github.com/zazzcode/zazzles/pull/1060), not reviewed. The owner decided on 2026-12-31 that it is a part of the `audit` program, in Go |
| 04 | [The Agent works from the plan](04-agent-reads-the-record.md), with the [texts for the Agent](04-card-texts.md) | Not built. The owner approved the texts and five tests that change on 2026-12-31. Needs 04a |
| 04b | [The plan file and the work file](04b-plan-and-work-files.md) | 04b-1 and 04b-1b are merged with [#1024](https://github.com/zazzcode/zazzles/pull/1024), [#1027](https://github.com/zazzcode/zazzles/pull/1027) on 2026-12-31. 04b-2, the Agent, is not started. The owner asked for it on 2026-12-30 |
| 05 | [Two documents, one plan](05-two-documents.md) | 05a is merged with [#998](https://github.com/zazzcode/zazzles/pull/998) on 2026-12-30. 05b and 05c are not written |
| 09a | [The page after the work](09a-page-after-the-work.md) | Merged with [#953](https://github.com/zazzcode/zazzles/pull/953) on 2026-12-29. The owner approved the pages of the product on that day |
| 09b | [The list of pull requests in the page](09b-pull-request-list.md) | Built, reviewed twice and merged with [#1013](https://github.com/zazzcode/zazzles/pull/1013) on 2026-12-30. The owner asked for it on 2026-12-30 |
| 13 | [Python: one set of versions that fit together](13-python-version-set.md) | 13-1, 13-2, 13-4 and 13-5 are merged with [#992](https://github.com/zazzcode/zazzles/pull/992), [#994](https://github.com/zazzcode/zazzles/pull/994), [#1000](https://github.com/zazzcode/zazzles/pull/1000), [#1002](https://github.com/zazzcode/zazzles/pull/1002) on 2026-12-30. 13-3, lockfiles, is not started |
| 14 | [Fixed releases that do not fit today](14-fixed-releases-that-do-not-fit.md) | Built, reviewed and merged with [#1011](https://github.com/zazzcode/zazzles/pull/1011) on 2026-12-30 |
| 15 | [The audit report shows only findings](15-report-with-findings-only.md) | Merged with [#1018](https://github.com/zazzcode/zazzles/pull/1018), [#1019](https://github.com/zazzcode/zazzles/pull/1019), [#1020](https://github.com/zazzcode/zazzles/pull/1020), [#1021](https://github.com/zazzcode/zazzles/pull/1021), [#1022](https://github.com/zazzcode/zazzles/pull/1022) on 2026-12-31. The owner asked for it on 2026-12-30 |

The [implementation plan](implementation-plan.md#the-specifications) lists them in the order to write
them, with seven checkpoints. It replaces the order and the numbers of the [earlier outline](series-outline.md). The
measurement before the first one is done: [results of step 0](../../../evaluation/audit-remediation-planner-step-0.md),
reviewed in part. The owner wants the whole plan built (2026-12-28).

**Mockups:** [the approved pages](mockups/README.md), only the latest version of each: a complex Java upgrade with two
options, juice-shop in two phases before and after the work, and capital with packages that no release fixes. They
replace the mockup of 2026-12-28 with two places to stop.

## Documents by date

| First recorded | Document |
| --- | --- |
| 2026-12-30 | [04b — The plan file and the work file](04b-plan-and-work-files.md) (04b-1 and 04b-1b built, reviewed and repaired) |
| 2026-12-30 | [15 — The audit report shows only findings](15-report-with-findings-only.md) (built, reviewed and repaired) |
| 2026-12-30 | [14 — Fixed releases that do not fit today](14-fixed-releases-that-do-not-fit.md) (merged with [#1011](https://github.com/zazzcode/zazzles/pull/1011) on 2026-12-30) |
| 2026-12-30 | [09b — The list of pull requests in the page](09b-pull-request-list.md) (merged with [#1013](https://github.com/zazzcode/zazzles/pull/1013) on 2026-12-30) |
| 2026-12-30 | [05 — Two documents, one plan](05-two-documents.md) (05a built and reviewed four times) |
| 2026-12-29 | [Mockups: the approved pages](mockups/README.md) |
| 2026-12-29 | [13 — Python: one set of versions that fit together](13-python-version-set.md) (draft) |
| 2026-12-29 | [03f — Where Audit looks for the runtime version](03f-runtime-sources.md) (draft) |
| 2026-12-29 | [03c — One upgrade, one pull request](03c-one-upgrade-one-request.md) (03c-1 built, not reviewed) |
| 2026-12-29 | [03d — The facts that the page is missing](03d-audit-data.md) (draft) |
| 2026-12-29 | [03e — Which audit run a plan belongs to](03e-audit-run-identity.md) (built, not reviewed) |
| 2026-12-29 | [09a — The page after the work](09a-page-after-the-work.md) (built, not reviewed) |
| 2026-12-29 | [03b — The page in the owner's form](03b-page-form.md) (being built) |
| 2026-12-28 | [01 — The record of a plan, and its order](01-plan-record-and-order.md) (merged with [#890](https://github.com/zazzcode/zazzles/pull/890) on 2026-12-29) |
| 2026-12-28 | [02 — The record in the bundle](02-record-in-the-bundle.md) (built and reviewed; [#903](https://github.com/zazzcode/zazzles/pull/903) is marked ready and not merged) |
| 2026-12-28 | [03 — The plan's page, stage 1](03-page-stage-1.md) (being built; draft [#928](https://github.com/zazzcode/zazzles/pull/928)) |
| 2026-12-28 | [Implementation plan](implementation-plan.md) (a plan; four review passes taken in) |
| 2026-12-28 | [What the plan must hold for Java](java-requirements.md) (requirements; no contract) |
| 2026-12-28 | [Dependency remediation: use cases and objectives](use-cases-and-objectives.md) (requirements and use cases; no contract) |
| 2026-12-27 | [Proposed outline of the series](series-outline.md) (an outline; its order is replaced by the plan) |
