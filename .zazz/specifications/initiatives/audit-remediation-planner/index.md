# Audit remediation planner

[Specification history](../../index.md#audit-remediation-planner) · Audit and Remediation · Started 2026-12-27

**State:** started on 2026-12-27. Nothing is specified or built yet. The [proposals](#where-the-design-is-today) are the
source until the first specification is written here. **Branch:** `audit-remediation-planner`, on top of the proposals of
draft pull request #734. **Owner:** the project owner. No implementation plan exists yet; the
[proposed outline](series-outline.md) is not approved.

## What it is

After an audit, Zazzles plans the repair of a project's dependencies as pull requests and shows the whole plan to the
owner on one page. This series specifies how that plan is generated, for every ecosystem that Audit supports.

**Why it is a series of its own.** The plan was first worked out for Java. Its design is not about Java: the order of
the pull requests, the two options, the page and the way the owner answers are the same for npm, pnpm, Yarn, Python,
PHP, Maven and Gradle. An ecosystem differs only in how its upgrade steps are found.

| Part | Owner |
|---|---|
| The plan for every ecosystem: its record, the pull requests, the two options, the page, the unattended run | This series |
| How the upgrade steps of a Maven project are found | [Java recommendations](../../audit/38-java-remediation/README.md) |
| How the upgrade steps of the other ecosystems are found | The [Audit series](../../audit/README.md), as built |
| How the owner answers a decision that a merge cannot answer | The specification `agent/owner-decisions.md`, on draft pull request #761 |

## What the owner gets

1. **A plan made by Go code in Audit.** It is deterministic and replays without a network. No model plans.
2. **Pull requests in one order:** tests that can fail, then the runtime where it must change, then the upgrades that
   both options hold, then two option stacks from that base.
3. **Two options, A and B, where they differ in benefit or risk.** The remediation Agent prepares both, also in a run
   that nobody attends, such as overnight. The owner looks at both afterward and merges one. The Agent merges nothing.
4. **One page** with the tree of pull requests, what each option clears and leaves open, and what the owner must
   decide. The page is made in two stages: from Audit's data, then with what the Agent found in the project.

## Rules that hold for every specification here

- One rule for every ecosystem. A part that reads one ecosystem's files is small and separate, and it never judges
  ([design principles](../../../standards/design-principles.md)).
- A statement is made only when what was read decides it. Otherwise the plan says what is open and where.
- Every statement about support, age or a fix links its source.

## Where the design is today

| Page | What it has |
|---|---|
| [The remediation plan as a page for the owner](../../../proposals/remediation-plan-for-the-owner.md) | The page for every ecosystem, and its questions |
| [The first page, made by hand for verademo](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html) | The reference for content and styling that the owner accepted on 2026-12-26. A generator must reproduce it for that run |
| [Java remediation plans](../../../proposals/audit-java-remediation-plan.md) | The search for Maven, the workflow, the tests and the decisions of 2026-12-26. Its parts that hold for every ecosystem move here |
| [How the remediation framework's documents are organized](../../../proposals/remediation-framework-documents.md) | Where a rule such as "two options, two pull requests" is stated once |

## Specifications

None yet. The [proposed outline](series-outline.md) lists nine specifications in the order to write them, with a
measurement on saved bundles before the first. The owner has not approved it.

## Documents by date

| First recorded | Document |
| --- | --- |
| 2026-12-27 | [Proposed outline of the series](series-outline.md) (an outline; not approved) |

