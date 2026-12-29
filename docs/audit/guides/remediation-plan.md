# Read the remediation plan

[Dependency Audit](../README.md) · [Recommendations](recommendations.md) · [The plan's record](../reference/records.md#remediation-plan)

`remediation-plan.html` shows the plan in pull requests: what to decide, what each pull
request changes, where you can stop and what stays open. The examples here are from the
audit of [Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs), a pnpm project.

[Get the page](#get-the-page) · [Stage 1](#what-stage-1-means) · [Forms of a plan](#the-forms-of-a-plan) ·
[Sections](#the-seven-sections) · [Where to stop](#where-you-can-stop) · [Approvals](#approvals) ·
[Warnings](#warnings-that-need-your-eye) · [Recommendation](#the-recommendation) ·
[Projects](#projects-without-a-plan-and-several-projects) · [Not there yet](#what-the-page-does-not-have-yet)

## Get the page

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --out ./audit-results
```

Open `audit-results/remediation-plan.html` in a browser. It is one file with no script.
Without [`--remediation-facts`](recommendations.md#read-candidate-recommendations), the plan has no
ordered steps.

The page is drawn from [`remediation-plan.json`](../reference/records.md#remediation-plan)
and nothing else. `run`, `ingest` (also `--raw`), `enrich` and `report` write both files.
To draw the page again from a saved run folder that has `raw/`:

```bash
./bin/audit report --out ./audit-results
```

`report` changes the folder, so copy it first to keep the original. Without `raw/`, `report`
leaves an existing record and page as they are and draws no new page. `enrich` on such a folder
removes both. `audit query validate` checks the record, not the page.

## What stage 1 means

The page opens with a box:

> **Stage 1: from Audit's data alone.** Nothing was installed, built or tested, and no pull
> request exists. The grouping into pull requests is a proposal.
>
> The remediation Agent does not work from this page yet. It takes its steps and their order
> from Audit's other files, so its pull requests can be grouped and ordered in another way
> than here. Read what each one says it stands on before you merge it.

## The forms of a plan

Each project's part says first which form its plan has.

| The page says | What you see |
|---|---|
| "One recommended plan." | One stack of pull requests, merged from the bottom |
| "One recommended plan with one option: a place to stop below the major upgrades." | One stack with a place to stop below the major upgrades |
| "Two separate plans that share their first pull requests. You merge one of them." | Option A and Option B side by side, each marked "Merge only one stack" |
| "No plan." | The reason, and where to look |

For two plans, the page names what the options decide differently and what each has that
the other lacks.

## The seven sections

Sections 1 to 5 stand in each project's part. Sections 6 and 7 stand once, at the end.

**1 What you must decide.** The form of the plan, a column for each place to stop, the
[recommendation](#the-recommendation) and what [asks for your word](#approvals). A column lists
Steps, Leaves open, Costs and Risks.

**2 The picture of the plan.** A tree of the pull requests from the base up. A pull request
on which nothing stands, such as a forced version, is drawn beside the one it stands on. Bars
show the severities today and at each end. Each affected copy or package counts once.

**3 Each pull request.** A table of what each changes, what it clears, its size and its state.
"PR 1" is for tests. A name such as "B, 1 of 1" belongs to one option. "Beside" is a runtime
raise on which nothing stands. Open the fold to see the steps and the values they write.

**4 Warnings that need your eye.** See [the list below](#warnings-that-need-your-eye).

**5 What stays open after everything, and why.** The packages that no planned step clears,
with their advisories, the reason and what would go on. `vuln-nextjs` says: "Nothing, when
every planned pull request is merged and holds. Run Audit again after the work to confirm."

**6 Where it came from.** The versions behind the page, the advisory sources, the limits of
the run, and what was and was not checked.

**7 References.** The releases that the steps write and the schedule of support of each runtime.

## Where you can stop

With one option, the page has two places to stop. In `vuln-nextjs` they are:

| Place | What the page says |
|---|---|
| "First place to stop · Option A (derived)" | "Not worked out for this part alone." |
| "Second place to stop · Option B" | "10 of 10 affected copies cleared when every planned pull request is merged, with the 2 forced versions" |

**"Derived"** means: "These are the steps of Audit's plan that stay inside their line. Audit
did not search again with that limit, so a smaller or a forced step inside a line can be
missing."

**"In Audit's own order"** marks a credit: "Audit credits these steps with 4 affected copies,
in Audit's own order." It is not a result. It does not say what stopping there would clear.

## Approvals

### A major upgrade

A **major upgrade** takes at least one step out of its version line. The remediation Agent's
cards call it a migration. It has its own tag, "Major upgrade", and the page says: "You approve
it by merging its pull requests." In `vuln-nextjs` the two steps are `next` and
`mongodb-memory-server`.

### Needs your word

Only two changes ask for your word: a **forced version**, which gives a library a version it
does not ask for, and a **runtime raise**. A pull request that stands on one carries the same
tag. The page says what happens today:

- "Today the remediation Agent does not ask before it applies a forced version, and its pull
  request does not carry this mark."
- "Today the remediation Agent does not ask before it raises a runtime, and its pull request
  does not carry this mark."

There is no way to answer in a file yet: "How to answer in a file, and what happens without
an answer: not on this page yet."

## Warnings that need your eye

A part with a plan shows the labels that apply to it.

| Label | What it tells you |
|---|---|
| Across a line | Which steps and moved packages leave their version line |
| Runtime | The runtime today, the suggested line and when support ends |
| Limits of this plan | Audit's search for repairs is partial, with its reasons |
| What the plan cannot see | It does not say that the project installs, builds or runs |
| Tests | Audit did not look for tests |
| New advisories | Not known at this stage whether a new version brings some |
| A does not lead to B | Two plans only: nobody checked that B can be reached after A |
| Forced versions | How many, and how much of the cleared count is credited to them |
| Known to be exploited | Advisories on the known-exploited list, and whether the plan clears them |
| Under the minimum age | Which releases were passed over as too young, or whether an age was applied |
| Size | The size of each pull request is not known at this stage |
| Other versions than asked for | Where a library gets a version it does not ask for |

## The recommendation

A fixed rule writes the sentence under "Recommendation at this stage". For `vuln-nextjs`:
"Go up as far as the trials hold: first the upgrades inside their line, then the major upgrade."
Read the limits that the page prints under it:

> A fixed rule makes this sentence from the plan's numbers. It compares what clears
> advisories. It does not count being on a newer version as a benefit, it counts no forced
> version, and it does not know how much work a major upgrade is.

For two separate plans, the rule compares what stays open, forced versions included, and the
sentence under the box says so.

## Projects without a plan, and several projects

A project without a plan says "No plan." and why. For example: "Audit found fixed releases for
single pinned packages and no order for them. What must move together is not known." It has no
picture and no pull request table. It lists the pinned packages and releases with a fix.
The [record's reasons](../reference/records.md#remediation-plan) explain each case.

A repository with several projects has one page. A table at the top lists each project's plan,
affected count and cleared count. "The numbers of two projects are not added up."

`report.html` [still shows the plan too](results.md#read-the-first-screen), in its own form,
for now.

## What the page does not have yet

- Links to pull requests: "No pull request exists yet, so the column “State” has no link."
- Sizes: "At least 2 files. The rest is not known at this stage."
- A file in which you answer what asks for your word.

If Audit cannot draw the page, only the page is missing. Standard error has
`plan page: not written: <reason>`, the other files are published and the command exits 3.
[Troubleshoot it](troubleshooting.md).
