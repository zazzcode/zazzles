# Read the remediation plan

[Dependency Audit](../README.md) · [Recommendations](recommendations.md) · [The plan's record](../reference/records.md#remediation-plan)

`remediation-plan.html` shows the plan in pull requests: what to decide, what each pull
request changes and what the plan leaves open. The examples here are mostly from the
audit of [Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs), a pnpm project.

[Words](#words-the-page-uses) · [Get the page](#get-the-page) · [Stage 1](#what-stage-1-means) ·
[Forms of a plan](#the-forms-of-a-plan) · [Sections](#the-seven-sections) ·
[Inside the folds](#inside-the-folds) · [Where to stop](#where-you-can-stop) ·
[Runtime](#the-runtime-the-plan-was-worked-out-on) · [Approvals](#approvals) ·
[Warnings](#warnings-that-need-your-eye) · [Recommendation](#the-recommendation) ·
[Projects](#projects-without-a-plan-and-several-projects) · [Not there yet](#what-the-page-does-not-have-yet)

## Words the page uses

| Word | Meaning |
|---|---|
| Stack | Pull requests, each made on the one below. You merge from the bottom |
| Place to stop | A point on the stack up to which you can merge and go no further |
| End | A place to stop, or after every planned pull request. The page counts what stays open at an end only where that was worked out |
| Version line | Releases with the same major number, and before 1.0 the same minor number too. For Python, version numbers do not say which releases are compatible |
| Major upgrade | A pull request with a step that leaves its version line |
| Forced version | A version that the project imposes on a library that does not ask for it |
| "Common pull requests:", "Only for Option A:", "Only for Option B:" | Which pull requests a number or a list is about. "Only for Option B" is not the whole of Option B, which includes the common pull requests |
| Credit, "in Audit's own order" | Audit counts its steps one after another. A step's credit is what it clears after the steps before it. It is not what merging only that step would clear |

## Get the page

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --out ./audit-results
```

[First steps](../README.md#first-steps) says how to set `$TARGET` and `./bin/audit`. `--out`
must be new or an empty folder. A second run into the same folder stops with
`audit: output directory is not empty; use --replace only for an audit run`.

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

Under "What you must decide", each project's part says which form its plan has.

| The page says | What you see |
|---|---|
| "One recommended plan." | One stack of pull requests, merged from the bottom |
| "One recommended plan with one option: a place to stop below the major upgrades." | One stack with a place to stop below the major upgrades |
| "Two separate plans that share their first pull requests. You merge one of them." | Option A and Option B side by side, each marked "Merge only one stack" |
| "No plan." | The reason, and where to look |

For two plans, the page names what the options decide differently and what each has that
the other lacks.

A plan with one option is one stack with two places to stop. The page says: "Option A and
Option B name the two places to stop on this one stack, not two stacks." A plan without an
option has one column, headed "One stack", or "Option B" when the plan is a major upgrade
alone, and names no place to stop.

## The seven sections

A project with a plan has sections 1 to 5 in its part. A project
[without one](#projects-without-a-plan-and-several-projects) has no sections 2, 3 and 5.
Sections 6 and 7 stand once, at the end.

**1 What you must decide.** The form of the plan, a column for each end, the
[recommendation](#the-recommendation) and what [asks for your word](#approvals). A column lists
Steps, Leaves open, Costs and Risks.

**2 The picture of the plan.** A tree of the pull requests from the base up. Forced versions are
drawn beside the pull request they stand on. A runtime raise that no step is known to need is
drawn with "No step is known to need it, so it stands beside the stack." Bars show the severities
today and at each end that was worked out. Each affected copy or package counts once.

An end that was not worked out has no count and no bar. For the first place to stop on
`vuln-nextjs`, the page says "After the first place to stop: not worked out for this part alone."
Under "What you must decide", that place shows "Not worked out for this part alone." and the
[credit](#words-the-page-uses): "Audit credits these steps with 4 affected copies, in Audit's own
order."

**3 Each pull request.** A table of what each changes, what it clears, its size and its state.
"PR 1" is for tests. A name such as "B, 1 of 1" belongs to one option. "Beside" is a runtime
raise or forced versions on which nothing stands. Open the [fold](#inside-the-folds) to see
the steps and the values they write.

**4 Warnings that need your eye.** See [the list below](#warnings-that-need-your-eye).

**5 What stays open after everything, and why.** The packages that no planned step clears,
with their advisories, the [reason](#inside-the-folds) and what would go on. `vuln-nextjs` says:
"Nothing of what Audit found, when every planned pull request is merged and holds. Run Audit again
after the work to confirm."

**6 Where it came from.** The versions behind the page, the advisory sources, the limits of
the run, and what was and was not checked.

**7 References.** The releases that the steps write and the schedule of support of each runtime.

## Inside the folds

| You see | What it is |
|---|---|
| `(pkg:.:refresh:cross-spawn)` or `(dep:package.json:next)` after a step | The name of the step's row in `dependencies.jsonl` |
| `(plan.actions[1])` after a step | The step's place in the plan in `remediation.json` |
| "As Audit prints it:" | The commands that Audit gives for the step. The page says so when a command changes more than the step |
| "For 2 of 2 steps:" before a note | A note that holds for that many steps. After "Where to look:" it names the place to check |
| "Stands for 7 planned pull requests." | One row for several forced versions. Each is a pull request of its own on the same one below |
| "peer context unbound", "alternate route" | Why Audit's search stopped or left something open |

The last kind are Audit's [reason codes](../reference/rules/reasons.md) written as words: look a
phrase up with underscores for spaces. A detail can follow a colon, as in
"runtime unbound: composer-runtime-api". Nine phrases have another code:

| Phrase | Code |
|---|---|
| "candidate evidence incomplete" | `action_evidence_incomplete` |
| "search limit reached" | `recommendation_limit` |
| "becomes another installed copy once the plan is applied" | `becomes_locked_copy` |
| "installed again by a planned upgrade" | `selected_again` |
| "missing dependency selector" | `unavailable_range` |
| "public registry provenance unavailable" | `registry_ineligible` |
| "removed by the target" | `removed_by_target` |
| "conflicts with an earlier pick" | `conflict` |
| "adds no coverage" | `no_added_coverage` |

## Where you can stop

`vuln-nextjs` has one option, so these two places to stop:

| Place | What the page says |
|---|---|
| "First place to stop · Option A (derived)" | "Not worked out for this part alone." |
| "Second place to stop · Option B" | "10 of 10 affected copies cleared when every planned pull request is merged, with the 2 forced versions" |

**"Derived"** means: "These are the steps of Audit's plan that stay inside their line. Audit
did not search again with that limit, so a smaller or a forced step inside a line can be
missing."

A [credit](#words-the-page-uses) ends "in Audit's own order": "Audit credits these steps with 4
affected copies, in Audit's own order." It does not say what stopping there would clear.

## The runtime the plan was worked out on

Where Audit looked at a runtime, the page can say on which line it worked out the plan.
`vuln-symfony` says: "Worked out on php 8.6.x, not on the runtime that the project states today.
What the plan clears was worked out on that line only. It was not worked out for the runtime of
today." Where today's line is not known, it says for example: "Whether that is the runtime that
the project uses today is not known: which line it uses today is not in the saved data."

A raise can still be drawn beside the stack, with "No step is known to need it, so it stands
beside the stack." This does not say that the cleared count holds without the raise.

## Approvals

### A major upgrade

A **major upgrade** takes at least one step out of its version line. The remediation Agent's
cards call it a migration. It has its own tag, "Major upgrade", and the page says: "You approve
it by merging its pull requests." In `vuln-nextjs` the two steps are `next` and
`mongodb-memory-server`. Under "Risks" the page says: "2 steps leave their version line, so code
changes are likely. That is a hint from the version numbers."

### Needs your word

Only two changes ask for your word: a **forced version** and a **runtime raise**. A pull
request that stands on one carries the same tag. Under "Needs your word", a forced version that
stands on a major upgrade says, for example: "Merged only with the major upgrade that it stands
on: B, 1 of 1." The page also says what happens today:

- "Today the remediation Agent does not ask before it applies a forced version, unless stricter
  instructions apply. Its pull request does not carry this mark."
- "Today the remediation Agent does not ask before it raises a runtime, unless stricter
  instructions apply. Its pull request does not carry this mark."

There is no way to answer in a file yet: "How to answer in a file, and what happens without
an answer: not on this page yet."

## Warnings that need your eye

Each project's part shows the labels that apply to it.

| Label | What it tells you |
|---|---|
| Across a line | Which steps and moved packages leave their version line |
| Runtime | The runtime today, or that it is not in the saved data, the suggested line and when support ends. For a planned raise it names the raise and points to section 1, which has these facts |
| Limits of this plan | Audit's search for repairs is partial, with its reasons |
| What the plan cannot see | It does not say that the project installs, builds or runs |
| Tests | Audit did not look for tests |
| New advisories | Not known at this stage whether a new version brings some |
| A does not lead to B | Two plans only: nobody checked that B can be reached after A |
| Forced versions | How many, and how much of the cleared count is credited to them |
| Known to be exploited | Advisories on the known-exploited list, and whether the plan clears them. The list may not have answered for all: "The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it." |
| Under the minimum age | Which releases were passed over as too young, or whether an age was applied |
| Size | The size of each pull request is not known at this stage |
| Other versions than asked for | How many forced versions there are, or "What Audit saved about versions that do not fit together:", which can stand without any forced version |

## The recommendation

A fixed rule writes the sentence under "Recommendation at this stage". For `vuln-nextjs`:
"Go up as far as the trials hold: first the upgrades inside their line, then the major upgrade."
Read the limits that the page prints under it:

> A fixed rule makes this sentence from the plan's numbers. It compares what clears
> advisories. It does not count being on a newer version as a benefit, it counts no forced
> version, and it does not know how much work a major upgrade is.

For two separate plans, the rule compares what stays open, forced versions included. The text
under the recommendation says so, also when the page gives no recommendation.

## Projects without a plan, and several projects

A project without a plan says "No plan." and why. For example: "Audit found fixed releases for
single pinned packages and no order for them. What must move together is not known." It has no
picture, no pull request table and no list of what stays open. The
[record's reasons](../reference/records.md#remediation-plan) explain each case.

In that example the page lists pinned packages and releases with a fix. **The list can be
short of the count.** The page says "This counts every affected package that Audit found, listed
below or not." and, above the table: "This table lists only the affected packages for which
Audit's search found a release with a fix. An affected package without one is not in it, and it
can be the most severe of all." The page does not name such a package today. `findings.json` does: see each
project's `libraries` and their advisories.

Such a part can also show warnings, for example "Which line of python the project uses today is
not in the saved data." under Runtime.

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
