# Read the remediation plan

[Dependency Audit](../README.md) · [Recommendations](recommendations.md) · [The plan's record](../reference/records.md#remediation-plan)

`remediation-plan.html` shows how to repair a project's dependencies in pull requests: what to decide, in which order to
merge, and what stays open. The examples here are from the audit of
[Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs), a pnpm project.
Some are from earlier audits, so a published sample can show other numbers.

[Get the page](#get-the-page) · [Keep it in your project](#keep-the-plan-in-your-project) · [What it is](#what-the-page-is-and-is-not) · [Phases and options](#phases-and-options) ·
[Cards](#the-cards) · [Path](#the-path-step-by-step) · [Stacked](#independent-or-stacked) · [Decision required](#decision-required) ·
[Counts](#how-to-read-the-counts) · [What stays open](#what-stays-open) · [Details](#the-details) ·
[Two files](#two-files-behind-the-page) · [States](#write-the-states-into-the-page) · [After the work](#after-the-work) · [Several directories, or no plan](#several-directories-or-no-plan)

## Get the page

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --out ./audit-results
```

[First steps](../README.md#first-steps) says how to set `$TARGET` and `./bin/audit`. `--out`
must be new or an empty folder. A second run into the same folder stops with
`audit: output directory is not empty; use --replace only for an audit run`.

Open `audit-results/remediation-plan.html` in a browser. It is one file.
Its one script shows the [states](#write-the-states-into-the-page) that you write into it, and loads and sends nothing.
Without [`--remediation-facts`](recommendations.md#read-candidate-recommendations), the plan has no
ordered steps.

The page is drawn from [`remediation-plan.json`](../reference/records.md#remediation-plan)
and, after the work began, from what was written about its pull requests. `run`, `ingest` (also `--raw`), `enrich` and `report` write both files.
To draw the page again from a saved run folder that has `raw/`:

```bash
./bin/audit report --out ./audit-results
```

`report` changes the folder, so copy it first to keep the original. Without `raw/`, `report`
leaves an existing record and page as they are and draws no new page. `enrich` on such a folder
removes both. `audit query validate` checks the record, not the page.

## Keep the plan in your project

A run folder is for one audit. To work on the plan over days, or with others, put it into your project:

```bash
./bin/audit plan save --bundle ./audit-results --target "$TARGET"
```

This writes three files into `.zazzles/plans/audit/` of the project and prints the path of the page:

| File | What it is |
|---|---|
| `remediation-plan.json` | The plan of that run, byte for byte. `save` proves it first, as [`audit query plan`](../query.md#plan) does |
| `remediation-work.json` | [What became of each pull request](../reference/records.md#the-record-of-the-work). It begins without entries. A plan without a pull request has such a file only when [an earlier plan](#when-work-on-an-earlier-plan-has-begun) left something in it |
| `remediation-plan.html` | The page of both |

Commit the folder if your team shares the plan. Anybody with a clone can then read it with `audit query plan --target "$TARGET"`,
without the run folder. After each change of `remediation-work.json`, draw the page again:

```bash
./bin/audit plan draw --target "$TARGET"
```

**`audit run` never changes these files.** Only you know which audit is the one to work from, so `save` is a step of its own. The saved
files do not count as a change of your checkout in the next audit, when they lie in the default folder or in the one that
[your settings name](#choose-another-folder).

**`save` refuses** a run with a `--scope` other than `all`, a plan that is not proven, and a run in which no project has an order of pull
requests or is clean. It then changes nothing and exits 3. A run in which only some projects failed is saved. When nothing is left to
fix, save that last audit too: the page then says so.

<a id="when-work-on-an-earlier-plan-has-begun"></a>**When work on an earlier plan has begun,** `save` carries it over to the new plan, and says in one line how many entries still fit and how many do not:

- **The new plan has the same pull request:** the entry stays as it is. Two are the same when they make the same change: the same packages, files and target versions, or
  the same change of a runtime in the same file. The name that the plan gives them does not count.
- **The new plan does not have it:** the entry goes into the list `earlier` of the work file. The page shows it under "Pull requests of an earlier plan", with its link, its state and
  the reason. Audit closes and changes no pull request: closing one is your decision.
- **Two entries have the same place in the new plan,** such as when two directories share one upgrade now: one that is open, ready or merged keeps its place before one that is
  closed or not made. The other goes into `earlier`, and the page says that the plan has another pull request in its place.
- **A later plan has it again:** the entry goes back. That also happens after an audit in which one project failed. Only one that is listed as `done`, because it was merged or not made, stays there, apart from the tests: the new plan needs it again, so it begins without an entry.
- **It is merged or not made, and the new plan still asks for it:** the entry stays, and `save` names it. See whether the commit that Audit read has the merge. If not, audit one that has it. If it has, the change was lost again or did not help.
  For one that was not made, see whether its note still holds.

An entry that somebody began is only left out when a newer entry names the same pull request, by its number and its address.
For all this `save` needs the old plan. When it was changed or is missing, `save` changes nothing and exits 3: take the plan from Git or save its run again, and then save the new one.

**Do not edit `remediation-plan.json`.** The work file has the SHA-256 of the plan, so Audit refuses a plan that was changed since. To get the
right file back, take it from Git, or save the same run again. That keeps the work file.

**When a command was stopped while it wrote,** the folder `.audit-publish` stays there. `save`, `draw` and `audit query plan` then
change nothing and say so. Delete that folder and run the stopped command again. It makes its files again and keeps what you wrote.

### Choose another folder

Name the folder in `.zazzles/settings.yaml` of the project:

```yaml
version: 1
plans:
  audit_folder: docs/plans
```

- **A folder in the project** is used as it is.
- **A folder outside,** such as `~/plans` or `../plans`, gets a folder with the name of the project below it. Two projects whose folders have the same
  name would share it, so give each its own setting.
- **`--plans DIR` wins** over the setting for `plan save`, `plan draw` and `query plan`. It names the exact folder.
  The next audit knows only the settings. So with `--plans` and another folder in your project, it counts the saved files as a change, and can
  take a package that they name for a used one. `save` reminds you of it each time. To avoid it, name the folder in the settings.
- **Refused:** in the settings, a folder that is the project itself or holds it. Everywhere, a path with a symbolic link, and for `save` the folder of an audit run.
- **Older tools** stop at a setting that they do not know. Update all installed Zazzles tools first.

`scan_folder` beside it is the folder for the plan of Code Scan. `remediate scan-plan make` writes there.
Give each tool its own folder, because their plans have the same file name. When the plan of another tool lies in the folder, `save`, `draw` and
`audit query plan` change nothing and say so.

## What the page is and is not

The page opens with this sentence:

> This is a plan: nothing has been installed or tested, and no pull request exists yet.

The remediation Agent saves the plan of its first audit [in your project](#keep-the-plan-in-your-project) and works from it, through [`audit query plan`](../query.md#plan). It is the same file as that of the page. The Agent can still move or hold a step when
a trial shows that it does not work as planned, or add tests and removals that Audit cannot know. Read what each real pull request says it stands on before you merge it. The page is a file and does not change
when you merge. It can [show the real pull requests](#write-the-states-into-the-page) once somebody wrote them into it. [Run Audit again](#get-the-page) to see what is still open.

The header names the audit run that the plan is from: its ID, its time, and whether the checkout had uncommitted changes. The
"Data hash" in "Where the plan came from" names the data. See [which run is it](saved-audits.md#which-run-is-it).

## Phases and options

| The page says | What you decide |
|---|---|
| "One plan, in two phases." | How far to merge. Phase 2 builds on Phase 1, and you can stop after Phase 1 |
| "One plan. There is nothing to choose between." | Which pull requests to merge, in one order |
| "One plan, and it is a major upgrade." | Whether to take the upgrade. The plan has no smaller step |
| "Two separate plans." | Option A or Option B. Both write the same value in another version, so you merge one of them |

**Phase 1** has the updates that stay in their major version. **Phase 2** has the major upgrades, one pull request for each, and what stands on them.
Below 1.0, a new second number counts as a major version, such as 0.2 to 0.3.

Below the cards stands a recommendation with its trade. For `vuln-nextjs`:

> **Recommended:** merge Phase 1 first. Then go on with Phase 2 as far as its tests pass. **The trade:** Phase 2 fixes
> 4 more, and costs likely code changes.

The trade also says that a phase or an option "makes future upgrades and maintenance easier", but only when it moves the
project from a runtime whose support ended or ends soon to a supported one.

A fixed rule writes it from the plan's numbers. It does not know how much work a major upgrade is. When the numbers
do not allow a recommendation, the page says "No recommendation yet." and why.

## The cards

Each phase or option has a card:

| Row | What it tells you |
|---|---|
| Rework | Whether code changes are likely. This is a hint from the version numbers. A new runtime version can need code changes too, and then the row says so |
| Runtime | Whether Node, Python or PHP must change, and why: its support ends, or a package needs it. Then the version of today and the file that states it |
| To review | How many pull requests you look at |
| Decision required | The forced versions and runtime changes. The link goes to the first one on the path |
| If you stop | On Phase 1: what is missing without Phase 2 |
| Still open | What the plan does not fix, by severity, and the planned versions that an advisory does not settle |

The Runtime row can end with "For 5 of 21 steps it is not known whether today's runtime is enough." Audit saved
no answer for those steps. [Every pull request](#the-details) names them and the releases to look at.

The row also says from where the version of today comes:

| You see | What it means, and what to do |
|---|---|
| "Node 18.5.0, from `frontend/dockerfile`." | The plan is based on this version. Is it not the one that you run? Then correct the file, or name the version in [a place that counts more](maintenance.md#where-audit-looks-for-the-runtime-version), and run Audit again |
| "Node 18.0.0 is the lowest version that `package.json` allows. Which one runs is not known." | No file says which version you run, and the plan is made for the lowest one. Name the running version in a version file such as `.nvmrc`, or measure it and pass it with `--runtime-evidence`. Then run Audit again. The range in `package.json` can stay as it is |
| "These files name different versions, and Audit takes none of them: `3.11` in `.python-version` and `3.12` in `Pipfile.lock`." | The version is not known. Write the version that you run in both, and run Audit again |
| "`Dockerfile` names `php:8-apache`, which is no exact version line." | The file says too little. Write the version there, such as `php:8.3-apache` |

The [warnings](#the-details) also list each file that does not fit the version of today: it names another version, or a range that does
not allow this one.

## The path, step by step

The path goes from today to the end of the plan. Each step has a box for each planned pull request, and you merge
from the top. "You can stop here" marks the end of Phase 1.

A new runtime version comes right after the updates. Problems with it then show before a major upgrade can hide them. Major
upgrades of which one needs the other share one pull request, and every other one has its own.

Composer changes only the packages that a command names. When another one has to move too, the page has a sentence with the
options that let it follow. [Every pull request](#the-details) names those packages under "Moves".

Each box says which tests come with it:

| Label | When |
|---|---|
| "tests of the application" | The first pull request. It makes the tests work before anything changes |
| "existing tests" | An update in its major version, or a removal |
| "new tests" | A forced version |
| "new tests if code changes" | A major upgrade or a new runtime |

### Independent or stacked

Each box also says on what its pull request stands:

| The box says | What it means |
|---|---|
| "Independent" | It stands on no other pull request, so you can merge it at any time. Before the work only the first one, for the tests, is independent |
| "Stacked on pull request 2" | Its branch starts from the branch of pull request 2. So it shows only its own change, and you merge it after that one |

**Why not make all of them independent?** Sometimes a change needs the one below it: a release that runs only on the new
runtime cannot start without it. And all pull requests of a directory change one lockfile. On the same updates, each one is tested as
it will be merged. The step says which reason holds: "because it needs the new version", "by choice of the plan", or "as a
precaution" when Audit does not know whether one needs the other.

**How to merge them:**

1. Merge the first ones in the order that the page names. They are the tests, the removals and the updates.
2. Point the others at the main branch. Some hosts do it by themselves after a merge. Elsewhere change the target branch of each pull request by hand.
3. Merge the others in any order, but each after the one that it names. After each merge, bring the next one up to date with the main
   branch, let the package manager write the lockfile again, and run the tests again.

**When you close one in the middle,** those stacked on it cannot be merged as they are, because their branches have its
change too. Build each one again without it, or close it too when it needs that one. The page names them. All others stay as they are.

## Decision required

With two options, you first choose one: merge its pull requests, and close those of the other.

Two changes ask you for a decision. Open "Decision required" to see the trade. The pull request is prepared and
tested first, so your answer is to merge it or to close it without merging.

- **A forced version.** Another library asks for the old version, and the project installs the fixed one in spite of
  that. The box names the library and what it asks for, such as "`hbs` asks for `4.7.9`." If the tests fail, there is no pull request. If you close it, the old version stays. When a later pull request
  stands on it, the page says which one to close too.
- **A new runtime version.** Your builds and servers run on it after the merge. All tests of the application run on it first, and
  you do not merge when they fail. The page says until when the new version gets security fixes, and the newest one when that is another.
  When you close it, you stay on the version of today. The page says until when that one gets security fixes, and which pull requests to
  close too because they need the new version.

A step with the mark **recommended** is a new runtime version that is due: the support of today's version has ended, or ends within
[the months that you set](maintenance.md#when-audit-plans-an-upgrade-of-the-runtime). When the support ends within a year but not yet within
those months, the plan has no upgrade. The [warnings](#the-details) then say when Audit adds it.

The mark is missing when Audit knows only the lowest version that you allow. The step then says what to do first: find out which version
runs. Perhaps you need no upgrade.

A major upgrade needs no separate answer. You decide by merging or closing it. Look at its code changes first.

## How to read the counts

- npm, pnpm and Yarn count **installed copies**: a package in two vulnerable versions counts twice. Python and PHP
  count **packages**. The page says which one it uses.
- "10 of 10" is what is fixed at the end, when every planned pull request is merged and passes its tests.
- "6 of the plan's 10 fixes" is the share of a phase or a step. With two options it reads "3 of Option A's 9 fixes".
  Audit counts it with the whole plan merged. Merged alone, a step can fix fewer, so run Audit again after a part to get
  the exact number.
- "1 planned version not decided" stands beside a count, or below the number of a card, when an advisory does not say clearly whether it names a version of
  the plan. The count takes that version for fixed. "What stays open" names it with the advisory. Read the advisory.
- "But the package manager can refuse the plan" stands in the same places when Audit found no set of versions that all go together. The sentence below
  names each pair, such as "a 1.4.0 refuses b 1.4.0", and so does the step. Look at that pair: try its steps with the package manager, or look
  for another release of one of the two. A step that needs neither of them can go ahead. The count holds only when the whole plan can be installed.
- "1 step not confirmed" stands there when Audit cannot tell what a new package brings with it. The step names the package to look up in the lockfile.
- "How much it fixes was not worked out" stands where Audit has no number. The page never guesses one.

## What stays open

This table lists each package that the plan does not fix, the most severe first: its advisories, why it stays, and
what could be done. In `frontend` of the sample application capital:

| Package | Severity | Why | What could be done |
|---|---|---|---|
| `elliptic 6.5.4` | Critical | No release fixes all advisories. 6.6.1 would remove 6 of 7 advisories. This one stays: GHSA-848j-6mx2-7j84 (moderate). | Replace elliptic. |
| `react-router 6.3.0` | High | Whether the packages beside it accept the fixed version is not known. 7.18.5 would remove all 3 advisories of today's version. | The upgrade of react-router to 7.18.5 is blocked. |

The page says what the best newer version would change, as facts. The package still counts as open. When that version has an
advisory of its own, the page says "It has one of its own" and names it. You decide whether the trade is worth it.

No update fixes the first one completely: another package has to do its job, or the library that brings it in has to go.
"No known step. Left for a follow-up." means that Audit found nothing to propose. An advisory
that attackers already use stands above the plan in red, with where its fix is.

"Why" can have two sentences: "The package has no release with a fix. Which version the package manager then installs is
not known." The first one decides: no update of the package helps. The second one is about the plan's other steps, which change
who brings the package in.

## The details

At the end of each part, folded:

| Fold | What it has |
|---|---|
| Every pull request | Its version changes, the values it writes and the commands |
| What Option A and Option B write differently | Only when two options, or two phases, write one value in different versions |
| Warnings requiring attention | What the plan cannot see, the runtime with its end of support and the files that do not fit its version, releases that are too young |
| What was checked | What Audit compared, and what nobody tried |
| References | The releases that the steps write, and the schedule of support of each runtime |

"Where the plan came from" at the end of the page has the versions, the data hash, the advisory sources and the limits of the run.

### Words inside the folds

| You see | What it is |
|---|---|
| `(pkg:.:refresh:cross-spawn)` or `(dep:package.json:next)` after a step | The name of the step's row in `dependencies.jsonl` |
| `(plan.actions[1])` after a step | The step's place in the plan in `remediation.json` |
| "As Audit prints it:" | The commands that Audit gives for the step. The page says so when a command changes more than the step |
| "For 2 of 2 steps:" before a note | A note that holds for that many steps. After "Where to look:" it names the place to check |
| "Audit credits these steps with 4 vulnerable package copies, in Audit's own order." | Audit counts its steps one after another. This is what the steps fix after the ones before them, and not what merging only them would fix |
| "leaves its line" | The step goes to a new major version |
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

## Two files behind the page

The page is a view of two JSON files. Each has one job:

| File | Who writes it | What it says | When it changes |
|---|---|---|---|
| `remediation-plan.json` | Audit | **What to do:** the steps, the commands, their order, and which option each belongs to | `enrich` and a new audit always make a new plan. `report` can write it again [until the work began](#when-the-plan-file-stays) |
| `remediation-work.json` | Whoever makes the pull requests. `audit plan save` begins it without entries | **What became of it:** for each planned pull request its state, number, address, tests and a note | After each pull request. `audit plan save` [carries it over](#when-work-on-an-earlier-plan-has-begun) to a new plan |

```text
remediation-plan.json  ─┐
                        ├─ audit plan draw ─→ remediation-plan.html
remediation-work.json  ─┘
```

1. Audit writes the plan and draws the page. Every box says "planned".
2. Somebody makes a pull request from the plan and writes its state into `remediation-work.json`.
3. `audit plan draw` draws the page again from both files [in your project](#keep-the-plan-in-your-project). In a run folder `audit report` does
   it. Both then leave the plan as it is, and never change the work file.
4. After a new audit, `audit plan save` [carries the work file over](#when-work-on-an-earlier-plan-has-begun) to the new plan.

The work file names the plan by its SHA-256, a fingerprint of the file. So Audit notices when the two do not belong together.
That is also why the states are not in the plan: each change there would give it another fingerprint.

<a id="when-the-plan-file-stays"></a>**When the plan file in a run folder stays.** `audit report` leaves the plan alone as soon as `remediation-work.json` is there or the list in the page
has a change. Before that it writes the plan again, and another build of Audit can give the file another fingerprint. So take the
SHA-256 when you write the work file for the first time, and not earlier. `enrich` and `--replace` make a new plan at any time, also after the work
began. The work file then belongs to the old plan, and `report` refuses it: put a new audit into a new folder.

**The remediation Agent writes the entries of the work file,** in [your project](#keep-the-plan-in-your-project), and draws the page again after each change.
Without the Agent, you or your own tool write them. When you merge or close a pull request while no Agent works, the page shows it only after the next
run of the Agent, or after you change the entry.
[The record of the work](../reference/records.md#the-record-of-the-work) has each field and an example.

There are two ways to say what became of a pull request:

| Way | Use it when |
|---|---|
| [In the page itself](#write-the-states-into-the-page) | You want links and states quickly, with an editor and without a command |
| [In `remediation-work.json`](#after-the-work) | A tool writes the states, or you want to choose between two options on the page |

## Write the states into the page

This is for a page in a run folder. The page [in your project](#keep-the-plan-in-your-project) has a work file beside it, and that file decides.

`remediation-plan.html` begins with a list of all planned pull requests, in JSON. The list has the form of `remediation-work.json`. Open the
page in a text editor, change the entry of the pull request, save the file and load the page again. You need no command. A planned one looks like this:

```json
{
  "unit": "forced:common:pkg:.:override:postcss",
  "name": "Pull request 3 of 6",
  "title": "Forced version of postcss",
  "state": "planned",
  "url": "not created yet",
  "tests": "not_run",
  "note": ""
}
```

After you opened the pull request and its tests passed:

```json
{
  "unit": "forced:common:pkg:.:override:postcss",
  "name": "Pull request 3 of 6",
  "title": "Forced version of postcss",
  "state": "ready",
  "url": "https://git.example/app/pull/123",
  "tests": "passed",
  "note": "Reviewed by the shop team."
}
```

The box then has the link "PR #123", "ready for your decision", "tests passed" and your note. The top of the page counts the states, such as
"1 of 6 merged, 2 open". When one was closed or not made, it also says that fewer packages can be fixed than the plan below says.

- **Change only `state`, `url`, `tests` and `note`.** `name` is the name of the box on the page, and `unit` its ID in the plan.
- **`state`** is `planned`, `open`, `ready`, `merged`, `closed` or `not_made`. The [table below](#after-the-work) says what they mean.
- **`url`** is a plain `https` address: only ASCII characters without a space (write `%20`), and no user, query or fragment. With `planned` and `not_made` it stays `not created yet`.
- **The number** comes from the end of the address. When the address does not end with it, add a key such as `"number": 123`.
- **`tests`** is `passed`, `failed` or `not_run`. A pull request can only be `ready` when its tests passed.
- **`note`** is one line of your own, of at most 500 characters. With `not_made` it has to say why.
- **Write `<` as `\u003c`.** A text with `</script>` would end the list there, so write `\u003c/script>`.

**With a mistake in what a box shows, the page uses nothing of the list.** It shows the plan, and a message at the top names each wrong
entry by its `unit`, `dir` and `ecosystem`. Without a script, the page shows the plan and says that the states need one.

**The page does not find every mistake.** One that changes no box, such as a key of your own, shows no message. `audit report` checks the whole
list and refuses it, so run it after you changed the list.

**`audit report` keeps what you wrote** and does not write the plan again. When the list is about another plan or has a
mistake, `report` leaves the plan and the page as they are, writes its other files, and exits 3 with one line that begins with
`list: the pull requests in remediation-plan.html were not carried over`. Commands that make a new plan do not keep the list:
`run --replace`, `ingest --replace` and `enrich`. Put a new audit into a new folder.

**A page of an earlier build** has another form of the list. `audit report` draws it again when nobody changed its list. A list with
changes stays as it is, with the same line and exit 3: write its values into `remediation-work.json`.

## After the work

In your project, write the entries into the `remediation-work.json` that `audit plan save` made, and run
[`audit plan draw`](#keep-the-plan-in-your-project). If you work in a run folder instead, write
[that file](../reference/records.md#the-record-of-the-work) there, beside the plan. It then
decides alone, and the list in the page is a copy of it. Both have the same form, so you can also save the list of the page as that
file: fill in `read_at`, the time when you read the states. The [record's page](../reference/records.md#write-it-by-hand) shows how. Then draw the page again:

```bash
./bin/audit report --out ./audit-results
```

Each box then has the number of its pull request as a link, its tests ("tests passed", "tests failed" or "tests not run") and its state:

| State | What it means |
|---|---|
| "open" | The work on it goes on |
| "ready for your decision" | It is finished and its tests passed. Merge it or close it |
| "merged", "closed" | It is decided |
| "not made" | There is no pull request, and the box says why: the work failed, the Agent holds it, or there was nothing to do |
| "planned" | Nobody began it |

**With two options, choose one on the page.** The choice stands directly above the two options when the work of that
directory is finished and both options have pull requests. Then:

- The page lists which pull requests to merge, in order, and which to close.
- The other option turns grey. Its links keep their color, because you still have to close its pull requests.
- "What stays open" shows what stays open with the option that you chose.

The choice only changes what you see. It is not saved, and it merges and closes nothing. A browser that cannot follow the
choice shows both options in full, as before the work.

**The numbers are still the plan's.** The page says "planned to be fixed", because a merge is no proof. When a pull
request was closed or not made, the page says that fewer can be fixed, and that more can stay open. Run Audit again to
see what is fixed. **Put that audit into a new folder**: with `--replace` it writes a new plan, and the record of the work is
about the old one.

**After a merge,** the page is as old as the time that it names. Change the states and `read_at` in the file, and draw the page
again.

**While the file is there, `audit report` does not write the plan again.** The record names the exact plan that it
follows. When the two do not fit, or the file has a fault, `report` leaves the plan and the page as they are, writes
its other files, and exits 3 with one line, such as:

```text
work: remediation-work.json was not used: it is about plan 1a2b3c4d5e6f, and remediation-plan.json is 6f5e4d3c2b1a
```

## Several directories, or no plan

A repository with several directories that have their own dependencies, such as a backend and a frontend, has one page.
Each directory has its own part, with links at the top. The page does not add up their numbers.

**Directories that take their runtime from one file share its upgrade.** An example is a backend and a frontend that run in the image
of one `Dockerfile`. When Audit knows that file and both move to the same version, the plan has one pull request for it:

- **It has a box in each directory,** with one name: "Pull request 3 of `.`, also for `frontend`". It counts only in the directory that
  the name begins with. In the plan, the box of the other one has the link "See its state at `.`". After the work both boxes show the state.
- **The tests of each must pass on the new version.** So the first pull request of the second directory is stacked on the
  updates of the first one, and the upgrade is stacked on the updates of the last. The path of each later directory says so.
- **Closing it counts in both.** "Decision required" names what you must close in each directory, and how many of its fixes are missing.
- **Stopping early in one directory does not stop the upgrade.** Its card then says: "The Node version changes here too when pull request 3 is merged for `frontend`."
- **For different versions there are two pull requests.** The higher version is stacked on the lower one, because both change the same line.
  Each of them changes the version for all these directories, and its step names the others. When you close the higher one, you stay on the lower
  version if that one is merged, or else on today's.
- **With two options,** "Review and merge, in this order" also has the pull requests of other directories that come first, such as "#12 of `frontend`".

If Audit does not know the file, each directory has an upgrade of its own. That is so too when you gave Audit a
[measured release](maintenance.md#where-audit-looks-for-the-runtime-version), because it comes from no file. "Warnings requiring attention" then says that several
parts raise it.

A part without a plan says "No ordered plan." and why. The [record's reasons](../reference/records.md#remediation-plan)
explain each case.

### Pinned Python packages

A `requirements.txt` does not say which package brought in which. With `--remediation-facts` Audit looks for one set of versions
that takes the fixes and fits together. A found set is the plan, as one planned pull request:

| What the page says | What it means for you |
|---|---|
| "These versions fit together on Python `3.10`. Take them together or not at all." | Audit checked the versions with each other, not a part of them |
| "`requirements-fixed.txt` and `requirements.txt` are not installed together, because they have different versions of `django`." | Audit looked at each of these files alone, with the files that it includes. The one pull request changes each file that needs it |
| "The versions of each file that installs a new one fit together on Python `3.13`. … Audit did not check whether the other files can be installed." | You can install each changed file. Another file can be broken today, and Audit does not say so |
| "The first version number of these changes, so code can need changes: …" | Look at these first when a test fails. In the details each has the mark "large step" |
| "It moves because `flask 3.1.3` needs `itsdangerous >=2.2.0`." | Why a package without an advisory changes too. It stands in the details |
| "As far as Audit could read, these versions fit together on Python `3.10`, but the package manager can refuse them because of `promise 2.3`, which Audit could not check." | Audit does not know what this package needs. Try the install first. If pip refuses the set, its message names the package |
| "Audit read what `sqlalchemy 1.4.44` needs, but the package manager has to build it on Python `3.13`, which can fail." | The versions fit, but this release has no wheel for your Python. Try the install first |
| "As far as Audit could read, these versions fit together on Python `3.10`." | A release has no wheel at all. Audit read its needs in its source archive, and a build can need something else. Try the install first |
| "Fixes all 13", and below it "If the package manager accepts the set" | The set has one of these two kinds of parts. "What can stop the install" in the details lists each of them with its reason |
| "Each new version of a listed package was at least 1440 minutes (24 hours) old when Audit looked." | The minimum age of `--min-release-age` |
| "The package manager chooses the packages that no file lists on the day of the install. Audit did not check them for advisories." | Run Audit again on what was installed |
| "`requirements.txt` has the hashes of today's version. Write those of the new one." | The install refuses the new version without its hashes |
| "Whether `flask 3.1.3` has advisories of its own is not known: …" | The set has the release, because it fixes the advisories of today. The page does not count it as fixed |

A fix that is not in the set stands under "What the whole plan leaves open", with what keeps it out: "`requests 2.33.0` is not in
the set: it needs Python `>=3.10`, and Audit looked for a set on Python `3.9`." When files are not installed together, a fix can be in
one and not in another: "The set puts `web 2` in `requirements.txt`. `requirements-dev.txt` keeps `web 1`, because `tool 1` needs `web <2`.
`web` counts as still open." After a limit or a missing answer the page says
"Audit does not know whether … fits". For a few packages every release that Audit could take has a known advisory. Then no version
helps today, and the page says so.

When the support of your Python has ended, its upgrade is a pull request of its own. It comes after the set, because the set is for
the Python of today. When only the new Python has a set, the upgrade comes first.

**Without a set** the page says "No ordered plan." It says "No set of versions fits together with any of the fixes." only after a
complete search. Else it says "Audit does not know whether a set fits together", with the reason. When Audit tried the fixes, the table
"What is in the way of each fix" has each package with its advisories, the release with a fix, and why it does not fit. When Audit does not
know the answer, or there was no search, the page also has these parts for what it knows:

| Part | What it tells you |
|---|---|
| "Releases with a fix" | The pinned packages with a release that fixes them |
| "Without a complete fix" | The other vulnerable packages, and what is known about each: no release with a fix, a release that is not known to fix all of it, or one that Audit could not confirm |
| "What must move together" | Which other pins a release needs |

For the sample application ThreatByte the last part says:

> `flask 3.1.3` needs `werkzeug >=3.1.0`. The pin of today is `3.0.6`.
>
> For these no other pin must move: `pyjwt 2.15.0`, `werkzeug 3.1.9`, `requests 2.33.0`

So change `flask` and `werkzeug` in one pull request. **This is no order, and not the whole answer:** it does not say what the
moved packages need in turn, or whether the other pins accept the new releases. Install the changed file and run your
tests.

"Whether other pins must move with these is not known, because …" names the releases for which the answer has a gap. One of them
can still have a line above with a pin that must move.

The last part needs `--remediation-facts` and an answer from PyPI. Without it the page says "What must move together is not
known." A record of an earlier build has no names for the packages without a fix. The page then says how many are missing, and
`findings.json` names them in each project's `libraries`.

`report.html` links this page and has [only the findings](results.md#read-the-first-screen), also for a project that has no
steps here. What Audit recommends for such a project is in `remediation.json`.

If Audit cannot draw the page, only the page is missing. Standard error has
`plan page: not written: <reason>`, the other files are published and the command exits 3.
`report.html` then has no link and says so. The recommendations are in `remediation.json`.
[Troubleshoot it](troubleshooting.md).
